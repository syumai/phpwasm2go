package p44

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p38"
	"unsafe"
)

func Fn181(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, af, ag, bu, ah, f, bv, ai, bw, bx, by, bz, bA, aj, bB, bC int32
	var ak, bD, bE, bF, bG, bH, al, am, bI, bJ, bK, an, ao, ap, bL, bM int32
	var bN, bO, bP, bQ, aq, bR, bS, bT, ar, c, d, as, bU, bV, bW, bX int32
	var bY, at, bZ, b0, b1, b2, b3, au, b4, b5, b6, B, av, b7, aw, ax int32
	var C, b8, b9, ca, cb, cc, cd, ce, t, cf, cg, n, ch, ay, D, ci int32
	var j, az, cj, ck, E, F, cl, aA, G, aB, u, v, cm, aC, cn, co int32
	var aD, H, aE, I, J, K, cp, aF, cq, aG, cr, cs, ct, cu, aH, L int32
	var N, cv, O, w, P, cw, Q, aI, aJ, aK, aL, cx, aM, aN, cy, cz int32
	var e, R, aO, aP, cA, aQ, cB, cC, cD, cE, cF, cG, aR, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aS, cY int32
	var aT, aU, cZ, aV, c0, c1, c2, aW, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, S, dd, de, df, q, T, dg, dh, di, dj, dk, aX, dl, dm int32
	var dn, do, aY, dp, dq, dr, ds, dt, du, dv, aZ, dw, a0, dx, dy, dz int32
	var dA, dB, dC, a1, dD, dE, dF, a2, U, dG, V, dH, x, dI, dJ, a3 int32
	var o, dK, a4, a5, r, g, W, X, k, Y, y, dL, dM, a6, a7, Z int32
	var dN, dO, l, dP, a8, aa, s, a9, ba, dQ, ab, z, ac, dR, dS, bb int32
	var bc, dT, bd, be, dU, dV, bf, bg, bh, h, i, dW, dX, dY, dZ, d0 int32
	var d1, bi, d2, bj, bk, bl, ad, p, d3, d4, bm, d5, d6, bn, d7, d8 int32
	var d9, bo, bp, A, bq, br, ea, ae, bs int32
	var eb, ec int64
	_ = cj
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bt != 1 {
		goto A
	}
B:
	m.StepsLeft = b
	return
A:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if af&1 != 0 {
		goto C
	}
	aj = af
D:
	if aj&4 == 0 {
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bB&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn89(m, 46098316, 48, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bD = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != bD {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if al != am {
		goto G
	}
	ao = al
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	if ap != bL {
		goto I
	}
	aq = ao
J:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bR | 33554432
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bS + base.B2i32(bT != -1)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = ar
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(ar+aq*28) {
		goto L
	}
	a2 = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = dH << 2
	if 32769 <= uint32(x) {
		goto M
	}
	a3 = a2 - (x+15)&-16
	m.G0 = a3
	o = a3
N:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = dK << 2
	if a4 != 0 {
		goto O
	}
P:
	a5 = U*28 + dG
	r = U
	g = a5
	W = U + 1
	X = a5 + 16
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(bf) < 2 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bh = 12
	h = bg + bf*bh - bh
	i = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(h) {
		goto T
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = 12
	bk = d2*bj - bj
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ad = bk
	p = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bk+bl) <= uint32(p) {
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if uint32(d4) < uint32(d3) {
		goto V
	}
	bn = 12
	ad = ad - bn
	p = p + bn
	goto U
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ah = ag + bu*28
	f = ag
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(f) < uint32(ah)) {
		bA = *(*int32)(unsafe.Add(a, _consts[0]))
		aj = bA
		goto D
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if bv != 101 {
		goto j
	}
	ai = f + 28
	if uint32(ai) < uint32(ah) {
		goto W
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bz)
j:
	f = f + 28
	goto i
W:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if bw != 101 {
		by = *(*int32)(unsafe.Add(a, uint32(f)+48))
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = by
		goto j
	}
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bx)
	f = ai
	goto i
b:
	m.StepsLeft = b
	return
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bF = Fn5031(m, bE, ak<<2)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bF
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[2])) = bH
	goto F
G:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	bJ = Fn5031(m, bI, am*28)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bJ
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[3])) = an
	ao = an
	goto H
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	bN = Fn5031(m, bM, ap<<4)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[4])) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bN
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = bQ
	goto J
L:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch d - 253 {
	case 0:
		goto X
	case 1, 2:
		goto Y
	default:
	}
	as = 2
	if base.B2i32(uint32(d-43) < uint32(as))|base.B2i32(uint32(d-46) < uint32(as)) != 0 {
		goto d
	}
	switch d - 62 {
	case 0:
		goto k
	case 1:
		goto a
	case 2:
		goto Z
	default:
	}
	switch d - 77 {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	switch d - 107 {
	case 0:
		goto aa
	case 1, 2, 3:
		goto a
	case 4:
		goto k
	default:
	}
	switch d - 125 {
	case 0:
		goto d
	case 1:
		goto l
	default:
	}
	switch d - 151 {
	case 0:
		goto ab
	case 1:
		goto d
	default:
	}
	if uint32(d-187) < 2 {
		goto m
	}
	switch d - 195 {
	case 0:
		goto m
	case 1, 2:
		goto a
	case 3:
		goto d
	default:
	}
	if d == 42 {
		goto g
	}
	if d == 162 {
		goto ac
	}
	if base.B2i32(d == 169)|base.B2i32(d == 203) != 0 {
		goto d
	}
	if d != 208 {
		goto a
	}
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU + bV*28
a:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aX == 1 {
		goto ad
	}
	if aX&6 == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (dn+do)<<4 + 48
n:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aY == 1 {
		goto ae
	}
	if aY&6 == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (dr+ds)<<4 + 48
o:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if dt&6 != 0 {
		goto af
	}
ag:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6]))))
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(a0+aZ<<2)+2)))
	if dx&128 == 0 {
		goto p
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if uint32(dz) <= uint32(dy) {
		goto p
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(dB)
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(dA)
	ec = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(ec, int64(32))
p:
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	a1 = 2
	dD = *(*int32)(unsafe.Add(a, uint32(a0+dw<<(uint(a1)%32))))
	m.StepsLeft = b - 1
	dE = Fn4399(m, dD, c)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(dC+dE<<(uint(a1)%32))))
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	c = c + 28
	goto K
m:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	db = *(*int32)(unsafe.Add(a, uint32(da)+124))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(db+dc<<4)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)+8))
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	df = *(*int32)(unsafe.Add(a, uint32(S)+20))
	q = de
	T = df
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto ai
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj + dk*28 - c
	goto a
k:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if c8&1 == 0 {
		goto a
	}
	c9 = 161
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(c9)
	goto a
aa:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if c5&1 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c6 + c7*28
	goto a
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3 + c4*28 - c
	goto a
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = cY * 28
	aU = aS + aT
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU-4))))
	if cZ == 103 {
		goto aj
	}
	aV = -28
ak:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aV)+27)))
	if c0 != 0 {
		goto al
	}
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aW = c2
am:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + aT
	goto a
g:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cW + cX*28
	goto a
X:
	ce = m.G0
	t = ce - 16
	m.G0 = t
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = cf + cg<<4
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = base.I32_div_s(c-ch, int32(28))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az == 0 {
		goto an
	}
	E = az
ao:
	F = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(F+(cl|E)<<2)))
	if aA == -1 {
		goto r
	}
	G = aA + F
	aB = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aB == j {
		I = G
		goto s
	}
	u = G
	v = aB
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(cm != E) != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aC != cn {
		goto t
	}
	m.StepsLeft = b - 1
	co = Fn23700(m, v+16, j+16, aC)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		I = u
		goto s
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aD == -1 {
		goto r
	}
	H = aD + F
	aE = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aE != j {
		u = H
		v = aE
		goto ap
	}
	I = H
s:
	J = I
aq:
	if J == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if cp == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	cq = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4982(m, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	aH = c + 16
	L = ci
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cu == N {
		goto as
	}
	if N == -1 {
		goto at
	}
	aN = ct + N*20
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	aH = aN + 12
	L = L + (cy^-1)>>31
	goto ar
Y:
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = b6
	av = c + 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = b5 + b7*20
	if 2 <= B {
		goto av
	}
	if d == 254 {
		goto aw
	}
	ax = 4
ax:
	C = *(*int32)(unsafe.Add(a, uint32(aw+ax)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if b8&128 != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	cc = 42
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cd + C*28
	goto a
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b2+b3<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b4 + au*28
	goto a
Z:
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bX + bY<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bZ != 11 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = (b0 + 7) & -8
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b1 + 16
	goto a
av:
	B = B - 1
	av = aw + 12
	goto au
aw:
	ax = 8
	goto ax
ay:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ca = base.I32_div_s(c-b9, int32(28))
	m.StepsLeft = b - 1
	Fn183(m, l0, ca, C)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	goto az
aA:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cR&128 == 0 {
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cT = base.I32_div_s(c-cS, int32(28))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn183(m, l0, cT, cU)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	goto g
at:
	*(*int32)(unsafe.Add(a, _consts[9])) = l0
	cO = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[13])) = cP
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8746952, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[9])) = l0
	cK = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, _consts[13])) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8996398, t)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	cj = Fn4536(m, j)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = ck
	goto ao
r:
	J = 0
	goto aq
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 42
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	e = c - 28
	R = w
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto aD
	}
	m.G0 = t + 16
	goto aA
v:
	goto aB
as:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	O = cv
	w = L
	P = 12
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Q = cw + P
	aI = *(*int32)(unsafe.Add(a, uint32(Q-12)))
	if uint32(ay) < uint32(aI) {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	aK = 0
	if base.B2i32(aJ == aK)|base.B2i32(uint32(aJ-1) <= uint32(ay)) == aK {
		goto aF
	}
	aM = w
aG:
	O = O - 1
	w = aM
	P = P + 16
	goto aE
aF:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	aM = w - (base.B2i32(uint32(aL) < uint32(aI)) | base.B2i32(uint32(cx) < uint32(aL)))
	goto aG
aD:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = -1
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aO
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[6]))))
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aP<<2)+2)))
	if cB&128 == aO {
		goto w
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if uint32(cD) <= uint32(cC) {
		goto w
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(cE)
	eb = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = base.I64_rotl(eb, int64(32))
w:
	cG = *(*int32)(unsafe.Add(a, _consts[8]))
	aR = 2
	cH = *(*int32)(unsafe.Add(a, uint32(aQ+cA<<(uint(aR)%32))))
	m.StepsLeft = b - 1
	cI = Fn4399(m, cH, e)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(cG+cI<<(uint(aR)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	e = e - 28
	R = R - 1
	goto aC
aj:
	aV = -56
	goto ak
al:
	aW = aS
	goto am
ai:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if dg != 0 {
		goto aH
	}
aI:
	q = q + (dd<<1&8 ^ 24)
	T = T - 1
	goto ah
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dh + di*28 - c
	goto aI
ad:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dl + dm<<4
	goto n
ae:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dp + dq<<4
	goto o
af:
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = (du+dv)<<4 + 48
	goto ag
M:
	m.StepsLeft = b - 1
	dI = Fn5030(m, x)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	o = dI
	goto N
O:
	base.MemoryFill(m, o, int32(255), a4)
	goto P
e:
	bs = 28
	r = k
	g = g - bs
	W = W - 1
	X = X - bs
	goto Q
c:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	if d8&6 == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g-20)))
	bo = int32(uint32(d9)>>4) - V - 3
	bp = o + bo<<2
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(bq != 126)&base.B2i32(bq != 78) == 0 {
		goto aJ
	}
	if A != -1 {
		goto e
	}
	ae = k
x:
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae
	goto e
aK:
	switch l - 98 {
	case 0, 3:
		goto c
	case 1, 2:
		goto aL
	default:
	}
	if base.B2i32(l == 48)|base.B2i32(l == 155) != 0 {
		goto c
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(aa))) = k - base.B2i32(l == 137)
	goto c
R:
	k = r - 1
	Y = g - 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if y == 156 {
		goto e
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	if base.B2i32(dL&6 == 0)|base.B2i32(y == 55)|(base.B2i32(y == 72)|base.B2i32(y == 147)) != 0 {
		goto y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g-16)))
	a6 = int32(uint32(dM)>>4) - V - 3
	a7 = o + a6<<2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	if Z == -1 {
		goto y
	}
	if Z != r {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(a7))) = -1
y:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	if dO&6 == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dP = *(*int32)(unsafe.Add(a, uint32(g-24)))
	a8 = int32(uint32(dP)>>4) - V - 3
	aa = o + a8<<2
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	if s == -1 {
		goto aO
	}
	ba = base.B2i32(l == 127)
	if base.B2i32(ba == 0)&base.B2i32(l != 70) != 0 {
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g-12))))
	if dQ&1 == 0 {
		goto c
	}
	ab = W
	z = X
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if base.B2i32(ac != 127)&base.B2i32(ac != 70) != 0 {
		goto z
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dR&1 == 0 {
		goto z
	}
	ab = ab + 1
	z = z + 28
	goto aP
aM:
	m.StepsLeft = b - 1
	Fn177(m, l0, a6, k, Z)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	goto aN
aO:
	a9 = l - 167
	if base.B2i32(30 < uint32(a9))|base.B2i32(int32(1)<<(uint(a9)%32)&1882193921 == 0) != 0 {
		goto aK
	}
	goto c
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bb = dS + s*28
	bc = base.B2i32(ac == 124) + ab
	if s != bc {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	bd = g - 20
	be = s - k
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if dU&1 == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dV + be
	goto c
z:
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn178(m, l0, a8, ba, bc, s)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	goto aS
f:
	if 32769 <= uint32(x) {
		goto aT
	}
aU:
	m.G0 = a2
	goto B
T:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dY
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d0
	bi = 12
	h = h - bi
	i = i + bi
	goto S
V:
	bm = 12
	d5 = base.I32_div_s(ad, bm)
	m.StepsLeft = b - 1
	Fn83(m, p, d5+1, bm, 46, 47)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	goto f
aT:
	m.StepsLeft = b - 1
	Fn4982(m, o)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	goto aU
aJ:
	if A == -1 {
		goto e
	}
	br = -1
	if A == r {
		ae = br
		goto x
	}
	m.StepsLeft = b - 1
	Fn177(m, l0, bo, k, A)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	ae = br
	goto x
}
func Fn233(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, q, F, f, G, c, H, I, J, r, K, d, s, t, u, k int32
	var L, N, O, g, h, P, l, Q, v, R, S, T, w, U, e, x int32
	var y, z, n, V, W, X, i, Y, o, A, B, C, Z, p, D, aa int32
	var j, ab int32
	var ac int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn228(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J == 0 {
		g = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r == 0 {
		goto h
	}
	k = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn222(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if h == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if P&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if v&65280 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
b:
	m.StepsLeft = b - 1
	Fn224(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if T == 0 {
		i = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if w == 0 {
		goto j
	}
	n = w
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if V != 0 {
		i = n
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn222(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Y == 0 {
		goto c
	}
	o = i + 56
	A = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if A&65280 == 0 {
		j = o
		goto f
	}
	if A&255 == 10 {
		goto l
	}
	p = o
m:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	j = p
f:
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != 0 {
		d = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if t != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	k = d
	goto i
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	n = e
	goto k
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto s
l:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if Z == 0 {
		j = C
		goto f
	}
	p = C
	goto m
}
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, c, f, ao, bx, by, bz, ap, aq, ar, h, bA, bB, as, bC, bD int32
	var bE, F, at, au, av, bF, bG, bH, bI, G, bJ, H, bK, aw, I, J int32
	var K, ax, bL, bM, bN, ay, bO, bP, bQ, bR, u, bS, L, v, bT, bU int32
	var az, bV, bW, aA, i, w, bX, aB, x, y, aC, N, aD, bY, z, aE int32
	var aF, O, bZ, b0, aG, aH, b1, b2, aI, b3, b4, P, aJ, aK, aL, b5 int32
	var b6, b7, b8, Q, R, b9, aM, aN, S, T, U, aO, aP, j, aQ, aR int32
	var ca, aS, aT, cb, cc, cd, aU, ce, cf, cg, ch, A, ci, aV, V, cj int32
	var ck, B, aW, aX, cl, cm, W, aY, cn, co, aZ, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, C, X, cz, k, cA, cB, cC, cD, a0, cE, a1 int32
	var a2, a3, cF, cG, cH, cI, l, Y, cJ, cK, cL, cM, a4, cN, cO, cP int32
	var n, Z, cQ, aa, cR, cS, cT, cU, a5, a6, ab, cV, cW, cX, cY, o int32
	var ac, cZ, p, e, ad, a7, c0, a8, ae, a9, D, E, c1, ba, c2, c3 int32
	var bb, af, bc, ag, bd, c4, c5, c6, c7, c8, c9, da, q, be, ah, bf int32
	var bg, ai, g, db, r, dc, aj, dd, bh, de, bi, bj, bk, df, s, dg int32
	var dh, di, dj, dk, dl, dm, bl, dn, bm, do, dp, dq, dr, bn, ds, dt int32
	var bo, bp, du, dv, dw, bq, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var bs, dG, dH, t, ak, dI, dJ, dK, dL, bt, d, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, al, eh, ei, ej, ek, el int32
	var em, en, eo, ep, am, bu, an, eq int32
	var er, es, bv, et, eu int64
	_ = c4
	bw = m.G0
	c = bw - 96
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao&1 != 0 {
		goto s
	}
	if f&268435491 == 0 {
		goto g
	}
	if f&268435456 != 0 {
		goto t
	}
	if f&32 != 0 {
		goto u
	}
	if f&3 != 0 {
		goto v
	}
g:
	ap = 65536
	aq = ao & ap
	ar = f & ap
	if aq == ar {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dt
	if ar != 0 {
		goto x
	}
	bo = 8399115
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8399128
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8827080, c+16)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if br == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn4575(m, l0+44, dE+br, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if l2 != 0 {
		goto B
	}
	bs = 125
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	t = dH
	ak = dG * 24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if dI != 0 {
		goto E
	}
F:
	bt = 24
	t = t + bt
	ak = ak - bt
	goto D
t:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8828861, c - -64)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dy
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8827500, c+48)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dv
	if f&1 != 0 {
		goto G
	}
	bq = 8451007
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8827840, c+32)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if f&1 != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8827680, c+80)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
w:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bA&64 != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	as = bB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bE | 131072
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if P == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto K
	}
	aU = P << 4
	if aJ == 1 {
		goto L
	}
	m.StepsLeft = b - 1
	cg = Fn5030(m, aU)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	A = cg
M:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	aV = A
	V = A + ci<<4
N:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = B + (cj + ck<<4)
	aX = aW - 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aW-8))))
	if cl == 12 {
		goto P
	}
	W = aX
Q:
	aY = V + B
	*(*int32)(unsafe.Add(a, uint32(aY-16))) = W
	*(*int32)(unsafe.Add(a, uint32(aY-8))) = 12
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cn == 11 {
		goto R
	}
S:
	aZ = B - 16
	if V+aZ != aV {
		B = aZ
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cp + cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cr != 0 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cs != 1 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+76)))
	if cu != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	cv = Fn4527(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cv
b:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = cy
	X = cx * 24
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != 0 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if a3 == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4575(m, l0+88, cF+a3, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	l = cI
	Y = cH * 24
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto j
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if cJ != 0 {
		goto W
	}
X:
	a4 = 24
	l = l + a4
	Y = Y - a4
	goto V
I:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au != 0 {
		goto Y
	}
	ay = F << 4
	if at == 1 {
		goto Z
	}
	m.StepsLeft = b - 1
	bQ = Fn5030(m, ay)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = bQ
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	L = u
	v = u + bS<<4
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = bT + bU<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV != bW {
		goto ac
	}
	x = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + az
	aC = 16
	N = *(*int32)(unsafe.Add(a, uint32(y-aC)))
	aD = 12
	bY = *(*int32)(unsafe.Add(a, uint32(y-aD)))
	z = x + v
	aE = 8
	aF = z - aE
	O = *(*int32)(unsafe.Add(a, uint32(y-aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = O
	*(*int32)(unsafe.Add(a, uint32(z-aD))) = bY
	*(*int32)(unsafe.Add(a, uint32(z-aC))) = N
	if O&65280 != 0 {
		goto ae
	}
	aG = O
af:
	aH = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(y-aH)))
	*(*int32)(unsafe.Add(a, uint32(z-aH))) = b1
	if aG&255 == 11 {
		goto ag
	}
ah:
	aI = x - 16
	if v+aI != L {
		x = aI
		goto ad
	}
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b3 + b4
	goto J
Y:
	av = (F + au) << 4
	if at == 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	bH = Fn5030(m, av)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = bH
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = 4
	I = bK << (uint(aw) % 32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I - 16
	K = J + (G + bJ<<(uint(aw)%32))
	ax = I + (H - 16)
	er = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(K))) = es
	if J != 0 {
		I = J
		goto al
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bL == 1 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4982(m, H)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
an:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = bN
	v = K
	goto ab
aj:
	m.StepsLeft = b - 1
	bF = Fn4980(m, av)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	G = bF
	goto ak
am:
	m.StepsLeft = b - 1
	Fn23726(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn4980(m, ay)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = bO
	goto aa
ac:
	aA = 16
	i = v - aA
	w = az - aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = bv
	et = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	if base.I32_wrap_i64(bv)&255 == 11 {
		goto ap
	}
aq:
	aB = 16
	if base.B2i32(L == i) == 0 {
		i = i - aB
		w = w - aB
		goto ao
	}
	goto ai
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bX&-33558529 | 33554432
	goto aq
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = b0
	goto af
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b2&-33558529 | 33554432
	goto ah
K:
	aL = (P + aK) << 4
	if aJ == 1 {
		goto ar
	}
	m.StepsLeft = b - 1
	b7 = Fn5030(m, aL)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Q = b7
as:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = 4
	S = aM << (uint(aN) % 32)
	T = R
	U = Q + b9<<(uint(aN)%32)
	aO = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = T + S
	j = 16
	eu = *(*int64)(unsafe.Add(a, uint32(aP-j)))
	aQ = U + S
	aR = 8
	ca = *(*int32)(unsafe.Add(a, uint32(aP-aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ-aR))) = ca
	*(*int64)(unsafe.Add(a, uint32(aQ-j))) = eu
	aS = U - j
	aT = aO + j
	if S != aT {
		T = T - j
		U = aS
		aO = aT
		goto at
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cb == 1 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4982(m, R)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
av:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = cd
	V = aM<<4 + aS
	goto N
ar:
	m.StepsLeft = b - 1
	b5 = Fn4980(m, aL)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Q = b5
	goto as
au:
	m.StepsLeft = b - 1
	Fn23726(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn4980(m, aU)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = ce
	goto M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = cm
	goto Q
R:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = co&-67112961 | 67108864
	goto S
U:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if cz == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cA != l0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cB&16 != 0 {
		goto aw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a0 == -1 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a1 = cE<<4 + a0
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
d:
	a2 = 24
	C = C + a2
	X = X - a2
	goto T
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = cC + cD
	goto ax
j:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if cN == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = cP
	Z = cO * 24
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto k
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if cQ == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if cR != l0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	if cS == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	m.StepsLeft = b - 1
	Fn361(m, l0, aa, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
e:
	a5 = 24
	n = n + a5
	Z = Z - a5
	goto ay
W:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	cL = *(*int32)(unsafe.Add(a, uint32(l+20)))
	m.StepsLeft = b - 1
	Fn374(m, cK, cL, l0)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto X
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if a6 == 0 {
		goto h
	}
	ab = l0 + 132
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn4575(m, ab, cV+a6, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	o = cY
	ac = cX * 24
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if cZ == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad+(a7|c0)<<2)))
	if a8 == -1 {
		goto l
	}
	ae = a8 + ad
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a9 == e {
		ag = ae
		goto m
	}
	D = ae
	E = a9
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(c1 != a7) != 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ba != c2 {
		goto n
	}
	m.StepsLeft = b - 1
	c3 = Fn23700(m, E+16, e+16, ba)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		ag = D
		goto m
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bb == -1 {
		goto l
	}
	af = bb + ad
	bc = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bc != e {
		D = af
		E = bc
		goto aA
	}
	ag = af
m:
	bd = ag
aB:
	if bd != 0 {
		goto aC
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if c6&4 != 0 {
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if c7 != 11 {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c8&-16781313 | 16777216
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+16)))
	if da&128 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 40 <= uint32(be-ah) {
		goto aD
	}
	bf = 56
	bg = be - q
	if uint32(bg) <= uint32(bf) {
		goto aE
	}
	ai = bg
aF:
	m.StepsLeft = b - 1
	g = Fn5030(m, ai)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + ai
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 56
	r = g + 16
aG:
	base.MemoryCopy(m, r, p, int32(40))
	dc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dc | 8
	aj = r
aH:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dd != 1 {
		goto aI
	}
	m.StepsLeft = b - 1
	bh = Fn4980(m, 40)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.MemoryCopy(m, bh, aj, int32(40))
	bi = bh
aJ:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bj + 1
	bk = bj * 24
	df = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	s = bk + df
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dg&64 != 0 {
		goto aK
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = dh & -17
	di = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if di&64 == 0 {
		goto aL
	}
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == 0 {
		dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		dm = Fn4537(m, e+16, dl)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = dm
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bl
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bm = (bl | dn) << 2
	do = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dp = *(*int32)(unsafe.Add(a, uint32(bm+do)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(dq+bm))) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dr + 1
f:
	bn = 24
	o = o + bn
	ac = ac - bn
	goto az
l:
	bd = 0
	goto aB
aC:
	m.StepsLeft = b - 1
	c4 = Fn375(m, l0, p, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto f
o:
	aj = p
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 40
	r = ah
	goto aG
aE:
	ai = bf
	goto aF
aI:
	bi = aj
	goto aJ
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dj + 1
	goto aM
x:
	bo = 8399238
	goto y
z:
	bp = 8399247
	goto A
G:
	bq = 8732173
	goto H
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if dN == 0 {
		goto aN
	}
aO:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if dP == 0 {
		goto aP
	}
aQ:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if dR == 0 {
		goto aR
	}
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if dT == 0 {
		goto aT
	}
aU:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dV == 0 {
		goto aV
	}
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if dX == 0 {
		goto aX
	}
aY:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if dZ == 0 {
		goto aZ
	}
a0:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d1 == 0 {
		goto a1
	}
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if d3 == 0 {
		goto a3
	}
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if d5 == 0 {
		goto a5
	}
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if d7 == 0 {
		goto a7
	}
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if d9 == 0 {
		goto a9
	}
ba:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if eb == 0 {
		goto bb
	}
bc:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if ed == 0 {
		goto bd
	}
be:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ef == 0 {
		goto bf
	}
bg:
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eh != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = al
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if em != 1 {
		goto bi
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if eo != 0 {
		goto bj
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am&16 == 0 {
		an = am
		goto r
	}
	bu = am | 64
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu
	an = bu
r:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an | eq&1612759296
	m.G0 = c + 96
	m.StepsLeft = b
	return
B:
	bs = 113
	goto C
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(t+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn376(m, dJ, dK, l0, 0, bs)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto F
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = dO
	goto aO
aP:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = dQ
	goto aQ
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = dS
	goto aS
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = dU
	goto aU
aV:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = dW
	goto aW
aX:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = dY
	goto aY
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d0
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d2
	goto a2
a3:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d4
	goto a4
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d6
	goto a6
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = d8
	goto a8
a9:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ea
	goto ba
bb:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ec
	goto bc
bd:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ee
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = eg
	goto bg
bh:
	if al == 0 {
		goto p
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ei&32 == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(c))) = ej
	m.StepsLeft = b - 1
	Fn4517(m, 1, 8983903, c)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = en
	goto r
bj:
	m.StepsLeft = b - 1
	Fn377(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	h := m.StepsLeft
	a := m.M
	var da, k, bD, B, s, t, bE, bF, u, bG, bH, bI, bJ, bK, bL, bM int32
	var v, w, bN, bO, x, bP, bQ, bR, bS, bT, bU, bV, C, bW, i, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, D int32
	var cd, j, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, y, z, cv, cw, A, cx, cy, cz, cA, cB, cC, cD int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var E, cE, b, d, e, F, dr, l, G, cF, H, n, I, J, o, K int64
	var L, cG, N, ds, O, cH, P, Q, R, S, T, U, V, cI, W, dt int64
	var X, cJ, Y, Z, aa, ab, ac, ad, cK, ae, du, af, cL, ag, ah, ai int64
	var aj, ak, al, am, cM, an, cN, ao, ap, aq, ar, as, at, au, cO, av int64
	var cP, aw, ax, ay, az, aA, aB, cQ, aC, cR, aD, aE, aF, aG, aH, cS int64
	var aI, cT, aJ, cU, c, f, g, aK, dv, p, aL, cV, aM, q, aN, aO int64
	var r, aP, aQ, cW, aR, dw, aS, cX, aT, aU, aV, aW, aX, aY, aZ, cY int64
	var a0, dx, a1, cZ, a2, a3, a4, a5, a6, a7, c0, a8, dy, a9, c1, ba int64
	var bb, bc, bd, be, bf, bg, c2, bh, c3, bi, bj, bk, bl, bm, bn, bo int64
	var c4, bp, c5, bq, br, bs, bt, bu, bv, c6, bw, c7, bx, by, bz, bA int64
	var bB, c8, bC, c9, dz, dA, dB, dC, dD, dE, dF, dG int64
	da = m.G0
	k = da - 2048
	m.G0 = k
	bD = 1024
	B = k + bD
	base.MemoryCopy(m, B, l1, bD)
	s = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		t = B + s
		bE = 1024
		bF = t + bE
		db = *(*int64)(unsafe.Add(a, uint32(bF)))
		u = l0 + s
		dc = *(*int64)(unsafe.Add(a, uint32(u+bE)))
		*(*int64)(unsafe.Add(a, uint32(bF))) = db ^ dc
		bG = 1032
		bH = t + bG
		dd = *(*int64)(unsafe.Add(a, uint32(bH)))
		de = *(*int64)(unsafe.Add(a, uint32(u+bG)))
		*(*int64)(unsafe.Add(a, uint32(bH))) = dd ^ de
		bI = 1040
		bJ = t + bI
		df = *(*int64)(unsafe.Add(a, uint32(bJ)))
		dg = *(*int64)(unsafe.Add(a, uint32(u+bI)))
		*(*int64)(unsafe.Add(a, uint32(bJ))) = df ^ dg
		bK = 1048
		bL = t + bK
		dh = *(*int64)(unsafe.Add(a, uint32(bL)))
		di = *(*int64)(unsafe.Add(a, uint32(u+bK)))
		*(*int64)(unsafe.Add(a, uint32(bL))) = dh ^ di
		bM = s + 32
		if bM != 0 {
			s = bM
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, k, B, int32(1024))
	if l3 != 0 {
		v = -1024
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			w = k + v
			bN = 1024
			bO = w + bN
			dj = *(*int64)(unsafe.Add(a, uint32(bO)))
			x = l2 + v
			dk = *(*int64)(unsafe.Add(a, uint32(x+bN)))
			*(*int64)(unsafe.Add(a, uint32(bO))) = dj ^ dk
			bP = 1032
			bQ = w + bP
			dl = *(*int64)(unsafe.Add(a, uint32(bQ)))
			dm = *(*int64)(unsafe.Add(a, uint32(x+bP)))
			*(*int64)(unsafe.Add(a, uint32(bQ))) = dl ^ dm
			bR = 1040
			bS = w + bR
			dn = *(*int64)(unsafe.Add(a, uint32(bS)))
			do = *(*int64)(unsafe.Add(a, uint32(x+bR)))
			*(*int64)(unsafe.Add(a, uint32(bS))) = dn ^ do
			bT = 1048
			bU = w + bT
			dp = *(*int64)(unsafe.Add(a, uint32(bU)))
			dq = *(*int64)(unsafe.Add(a, uint32(x+bT)))
			*(*int64)(unsafe.Add(a, uint32(bU))) = dp ^ dq
			bV = v + 32
			if bV != 0 {
				v = bV
				continue
			}
			break
			break
		}
	} else {
	}
	C = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		bW = 1024
		i = k + bW + C
		bX = i + 56
		E = *(*int64)(unsafe.Add(a, uint32(bX)))
		bY = i + 24
		cE = *(*int64)(unsafe.Add(a, uint32(bY)))
		b = 1
		d = 8589934590
		e = 4294967295
		F = E + cE + cE<<(uint(b)%64)&d*(E&e)
		bZ = i + 120
		dr = *(*int64)(unsafe.Add(a, uint32(bZ)))
		l = 32
		G = base.I64_rotl(F^dr, l)
		b0 = i + 88
		cF = *(*int64)(unsafe.Add(a, uint32(b0)))
		H = G + cF + cF<<(uint(b)%64)&d*(G&e)
		n = 40
		I = base.I64_rotl(H^E, n)
		J = I + F + I&e*(F<<(uint(b)%64)&d)
		o = 48
		K = base.I64_rotl(J^G, o)
		b1 = i + 40
		L = *(*int64)(unsafe.Add(a, uint32(b1)))
		b2 = i + 8
		cG = *(*int64)(unsafe.Add(a, uint32(b2)))
		N = L + cG + cG<<(uint(b)%64)&d*(L&e)
		b3 = i + 104
		ds = *(*int64)(unsafe.Add(a, uint32(b3)))
		O = base.I64_rotl(N^ds, l)
		b4 = i + 72
		cH = *(*int64)(unsafe.Add(a, uint32(b4)))
		P = O + cH + cH<<(uint(b)%64)&d*(O&e)
		Q = base.I64_rotl(P^L, n)
		R = Q + N + Q&e*(N<<(uint(b)%64)&d)
		S = base.I64_rotl(R^O, o)
		T = S + P + S&e*(P<<(uint(b)%64)&d)
		U = base.I64_rotl(T^Q, b)
		b5 = i + 32
		V = *(*int64)(unsafe.Add(a, uint32(b5)))
		cI = *(*int64)(unsafe.Add(a, uint32(i)))
		W = V + cI + cI<<(uint(b)%64)&d*(V&e)
		b6 = i + 96
		dt = *(*int64)(unsafe.Add(a, uint32(b6)))
		X = base.I64_rotl(W^dt, l)
		b7 = i - -64
		cJ = *(*int64)(unsafe.Add(a, uint32(b7)))
		Y = X + cJ + cJ<<(uint(b)%64)&d*(X&e)
		Z = base.I64_rotl(Y^V, n)
		aa = Z + W + Z&e*(W<<(uint(b)%64)&d)
		ab = U + aa + U&e*(aa<<(uint(b)%64)&d)
		ac = base.I64_rotl(K^ab, l)
		b8 = i + 48
		ad = *(*int64)(unsafe.Add(a, uint32(b8)))
		b9 = i + 16
		cK = *(*int64)(unsafe.Add(a, uint32(b9)))
		ae = ad + cK + cK<<(uint(b)%64)&d*(ad&e)
		ca = i + 112
		du = *(*int64)(unsafe.Add(a, uint32(ca)))
		af = base.I64_rotl(ae^du, l)
		cb = i + 80
		cL = *(*int64)(unsafe.Add(a, uint32(cb)))
		ag = af + cL + cL<<(uint(b)%64)&d*(af&e)
		ah = base.I64_rotl(ag^ad, n)
		ai = ah + ae + ah&e*(ae<<(uint(b)%64)&d)
		aj = base.I64_rotl(ai^af, o)
		ak = aj + ag + aj&e*(ag<<(uint(b)%64)&d)
		al = ac + ak + ac&e*(ak<<(uint(b)%64)&d)
		am = base.I64_rotl(al^U, n)
		cM = am + ab + am&e*(ab<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(i))) = cM
		an = base.I64_rotl(cM^ac, o)
		*(*int64)(unsafe.Add(a, uint32(bZ))) = an
		cN = an + al + an&e*(al<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(cb))) = cN
		*(*int64)(unsafe.Add(a, uint32(b1))) = base.I64_rotl(am^cN, b)
		ao = K + H + K&e*(H<<(uint(b)%64)&d)
		ap = base.I64_rotl(ak^ah, b)
		aq = ap + R + ap&e*(R<<(uint(b)%64)&d)
		ar = base.I64_rotl(aa^X, o)
		as = base.I64_rotl(aq^ar, l)
		at = ao + as + ao<<(uint(b)%64)&d*(as&e)
		au = base.I64_rotl(at^ap, n)
		cO = au + aq + au&e*(aq<<(uint(b)%64)&d)
		av = base.I64_rotl(cO^as, o)
		*(*int64)(unsafe.Add(a, uint32(b6))) = av
		*(*int64)(unsafe.Add(a, uint32(b2))) = cO
		cP = av + at + av&e*(at<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b0))) = cP
		*(*int64)(unsafe.Add(a, uint32(b8))) = base.I64_rotl(cP^au, b)
		aw = base.I64_rotl(ao^I, b)
		ax = aw + ai + aw&e*(ai<<(uint(b)%64)&d)
		ay = base.I64_rotl(ax^S, l)
		az = ar + Y + ar&e*(Y<<(uint(b)%64)&d)
		aA = ay + az + ay&e*(az<<(uint(b)%64)&d)
		aB = base.I64_rotl(aA^aw, n)
		cQ = aB + ax + aB&e*(ax<<(uint(b)%64)&d)
		aC = base.I64_rotl(cQ^ay, o)
		*(*int64)(unsafe.Add(a, uint32(b3))) = aC
		*(*int64)(unsafe.Add(a, uint32(b9))) = cQ
		cR = aC + aA + aC&e*(aA<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b7))) = cR
		*(*int64)(unsafe.Add(a, uint32(bX))) = base.I64_rotl(cR^aB, b)
		aD = base.I64_rotl(az^Z, b)
		aE = J + aD + J<<(uint(b)%64)&d*(aD&e)
		aF = base.I64_rotl(aE^aj, l)
		aG = aF + T + aF&e*(T<<(uint(b)%64)&d)
		aH = base.I64_rotl(aG^aD, n)
		cS = aH + aE + aH&e*(aE<<(uint(b)%64)&d)
		aI = base.I64_rotl(cS^aF, o)
		*(*int64)(unsafe.Add(a, uint32(ca))) = aI
		*(*int64)(unsafe.Add(a, uint32(bY))) = cS
		cT = aG + aI + aI&e*(aG<<(uint(b)%64)&d)
		*(*int64)(unsafe.Add(a, uint32(b4))) = cT
		*(*int64)(unsafe.Add(a, uint32(b5))) = base.I64_rotl(aH^cT, b)
		cc = C + 128
		if cc != bW {
			C = cc
			continue
		}
		break
		break
	}
	D = 0
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		cd = k + 1024
		j = cd + D
		ce = j + 392
		aJ = *(*int64)(unsafe.Add(a, uint32(ce)))
		cf = j + 136
		cU = *(*int64)(unsafe.Add(a, uint32(cf)))
		c = 1
		f = 8589934590
		g = 4294967295
		aK = aJ + cU + cU<<(uint(c)%64)&f*(aJ&g)
		cg = j + 904
		dv = *(*int64)(unsafe.Add(a, uint32(cg)))
		p = 32
		aL = base.I64_rotl(aK^dv, p)
		ch = j + 648
		cV = *(*int64)(unsafe.Add(a, uint32(ch)))
		aM = aL + cV + cV<<(uint(c)%64)&f*(aL&g)
		q = 40
		aN = base.I64_rotl(aM^aJ, q)
		aO = aN + aK + aN&g*(aK<<(uint(c)%64)&f)
		r = 48
		aP = base.I64_rotl(aO^aL, r)
		ci = j + 264
		aQ = *(*int64)(unsafe.Add(a, uint32(ci)))
		cj = j + 8
		cW = *(*int64)(unsafe.Add(a, uint32(cj)))
		aR = aQ + cW + cW<<(uint(c)%64)&f*(aQ&g)
		ck = j + 776
		dw = *(*int64)(unsafe.Add(a, uint32(ck)))
		aS = base.I64_rotl(aR^dw, p)
		cl = j + 520
		cX = *(*int64)(unsafe.Add(a, uint32(cl)))
		aT = aS + cX + cX<<(uint(c)%64)&f*(aS&g)
		aU = base.I64_rotl(aT^aQ, q)
		aV = aU + aR + aU&g*(aR<<(uint(c)%64)&f)
		aW = base.I64_rotl(aV^aS, r)
		aX = aW + aT + aW&g*(aT<<(uint(c)%64)&f)
		aY = base.I64_rotl(aX^aU, c)
		cm = j + 256
		aZ = *(*int64)(unsafe.Add(a, uint32(cm)))
		cY = *(*int64)(unsafe.Add(a, uint32(j)))
		a0 = aZ + cY + cY<<(uint(c)%64)&f*(aZ&g)
		cn = j + 768
		dx = *(*int64)(unsafe.Add(a, uint32(cn)))
		a1 = base.I64_rotl(a0^dx, p)
		co = j + 512
		cZ = *(*int64)(unsafe.Add(a, uint32(co)))
		a2 = a1 + cZ + cZ<<(uint(c)%64)&f*(a1&g)
		a3 = base.I64_rotl(a2^aZ, q)
		a4 = a3 + a0 + a3&g*(a0<<(uint(c)%64)&f)
		a5 = aY + a4 + aY&g*(a4<<(uint(c)%64)&f)
		a6 = base.I64_rotl(aP^a5, p)
		cp = j + 384
		a7 = *(*int64)(unsafe.Add(a, uint32(cp)))
		cq = 128
		cr = j + cq
		c0 = *(*int64)(unsafe.Add(a, uint32(cr)))
		a8 = a7 + c0 + c0<<(uint(c)%64)&f*(a7&g)
		cs = j + 896
		dy = *(*int64)(unsafe.Add(a, uint32(cs)))
		a9 = base.I64_rotl(a8^dy, p)
		ct = j + 640
		c1 = *(*int64)(unsafe.Add(a, uint32(ct)))
		ba = a9 + c1 + c1<<(uint(c)%64)&f*(a9&g)
		bb = base.I64_rotl(ba^a7, q)
		bc = bb + a8 + bb&g*(a8<<(uint(c)%64)&f)
		bd = base.I64_rotl(bc^a9, r)
		be = bd + ba + bd&g*(ba<<(uint(c)%64)&f)
		bf = a6 + be + a6&g*(be<<(uint(c)%64)&f)
		bg = base.I64_rotl(bf^aY, q)
		c2 = bg + a5 + bg&g*(a5<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(j))) = c2
		bh = base.I64_rotl(c2^a6, r)
		*(*int64)(unsafe.Add(a, uint32(cg))) = bh
		c3 = bh + bf + bh&g*(bf<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(ct))) = c3
		*(*int64)(unsafe.Add(a, uint32(ci))) = base.I64_rotl(bg^c3, c)
		bi = aP + aM + aP&g*(aM<<(uint(c)%64)&f)
		bj = base.I64_rotl(be^bb, c)
		bk = bj + aV + bj&g*(aV<<(uint(c)%64)&f)
		bl = base.I64_rotl(a4^a1, r)
		bm = base.I64_rotl(bk^bl, p)
		bn = bi + bm + bi<<(uint(c)%64)&f*(bm&g)
		bo = base.I64_rotl(bn^bj, q)
		c4 = bo + bk + bo&g*(bk<<(uint(c)%64)&f)
		bp = base.I64_rotl(c4^bm, r)
		*(*int64)(unsafe.Add(a, uint32(cn))) = bp
		*(*int64)(unsafe.Add(a, uint32(cj))) = c4
		c5 = bp + bn + bp&g*(bn<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(ch))) = c5
		*(*int64)(unsafe.Add(a, uint32(cp))) = base.I64_rotl(c5^bo, c)
		bq = base.I64_rotl(bi^aN, c)
		br = bq + bc + bq&g*(bc<<(uint(c)%64)&f)
		bs = base.I64_rotl(br^aW, p)
		bt = bl + a2 + bl&g*(a2<<(uint(c)%64)&f)
		bu = bs + bt + bs&g*(bt<<(uint(c)%64)&f)
		bv = base.I64_rotl(bu^bq, q)
		c6 = bv + br + bv&g*(br<<(uint(c)%64)&f)
		bw = base.I64_rotl(c6^bs, r)
		*(*int64)(unsafe.Add(a, uint32(ck))) = bw
		*(*int64)(unsafe.Add(a, uint32(cr))) = c6
		c7 = bw + bu + bw&g*(bu<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(co))) = c7
		*(*int64)(unsafe.Add(a, uint32(ce))) = base.I64_rotl(c7^bv, c)
		bx = base.I64_rotl(bt^a3, c)
		by = aO + bx + aO<<(uint(c)%64)&f*(bx&g)
		bz = base.I64_rotl(by^bd, p)
		bA = bz + aX + bz&g*(aX<<(uint(c)%64)&f)
		bB = base.I64_rotl(bA^bx, q)
		c8 = bB + by + bB&g*(by<<(uint(c)%64)&f)
		bC = base.I64_rotl(c8^bz, r)
		*(*int64)(unsafe.Add(a, uint32(cs))) = bC
		*(*int64)(unsafe.Add(a, uint32(cf))) = c8
		c9 = bA + bC + bC&g*(bA<<(uint(c)%64)&f)
		*(*int64)(unsafe.Add(a, uint32(cl))) = c9
		*(*int64)(unsafe.Add(a, uint32(cm))) = base.I64_rotl(bB^c9, c)
		cu = D + 16
		if cu != cq {
			D = cu
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l2, k, int32(1024))
	y = -1024
	for {
		h--
		if h < 0 {
			h = base.StepsOut(m, h)
		}
		z = l2 + y
		cv = 1024
		cw = z + cv
		dz = *(*int64)(unsafe.Add(a, uint32(cw)))
		A = cd + y
		dA = *(*int64)(unsafe.Add(a, uint32(A+cv)))
		*(*int64)(unsafe.Add(a, uint32(cw))) = dz ^ dA
		cx = 1032
		cy = z + cx
		dB = *(*int64)(unsafe.Add(a, uint32(cy)))
		dC = *(*int64)(unsafe.Add(a, uint32(A+cx)))
		*(*int64)(unsafe.Add(a, uint32(cy))) = dB ^ dC
		cz = 1040
		cA = z + cz
		dD = *(*int64)(unsafe.Add(a, uint32(cA)))
		dE = *(*int64)(unsafe.Add(a, uint32(A+cz)))
		*(*int64)(unsafe.Add(a, uint32(cA))) = dD ^ dE
		cB = 1048
		cC = z + cB
		dF = *(*int64)(unsafe.Add(a, uint32(cC)))
		dG = *(*int64)(unsafe.Add(a, uint32(A+cB)))
		*(*int64)(unsafe.Add(a, uint32(cC))) = dF ^ dG
		cD = y + 32
		if cD != 0 {
			y = cD
			continue
		}
		break
		break
	}
	m.G0 = k + 2048
	m.StepsLeft = h
	return
}
func Fn2994(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dj, c, bt, aC, dk, aD, dl, dm, bu, bv, dn, bw, aE, aF, do int32
	var z, dp, dq, dr, A, aG, aH, ds, dt, du, dv, dw, bx, dx, B, aI int32
	var by, dy, bz, aJ, bA, V, W, dz, bB, dA, dB, bC, aK, bD, aL, C int32
	var bE, bF, bG, dC, dD, D, aM, bH, dE, bI, aN, bJ, X, Y, dF, bK int32
	var dG, dH, bL, aO, bM, aP, E, bN, bO, bP, F, Z, aQ, bQ, dI, s int32
	var g, dJ, aR, dK, dL, dM, G, aS, aa, bR, bS, dN, bT, dO, aT, aU int32
	var l, bU, bV, bW, ab, dP, aV, H, n, aW, bX, bY, bZ, b0, dQ, aX int32
	var dR, b1, b2, dS, b3, b4, b5, aY, dT, dU, dV, e, I, aZ, b6, b7 int32
	var dW, dX, t, b8, a0, dY, ac, b9, dZ, d0, ca, d1, d2, cb, d3, d4 int32
	var d5, cc, ad, d6, d7, cd, d8, J, d9, ce, ea, a1, h, eb, ec, ed int32
	var o, cf, cg, ch, a2, d, K, f, ci, ee, ef, eg, a3, eh, ei, L int32
	var cj, ck, j, ae, ej, af, a4, ag, ek, ah, a5, ai, el, cl, aj, a6 int32
	var ak, em, cm, p, q, N, en, al, a7, eo, cn, co, cp, cq, a8, cr int32
	var a9, u, v, am, cs, ep, ct, cu, an, O, cv, cw, ao, ap, eq, er int32
	var es, cx, cy, aq, cz, cA, cB, cC, ba, ar, bb, bc, cD, cE, bd, cF int32
	var cG, cH, cI, cJ, cK, et, cL, eu, be, ev, as, ew, ex, ey, cM, cN int32
	var ez, P, cO, at, bf, cP, cQ, bg, bh, bi, cR, cS, cT, eA, eB, eC int32
	var cU, cV, eD, cW, r, eE, eF, eG, bj, cX, bk, eH, cY, eI, cZ, c0 int32
	var c1, eJ, c2, eK, eL, eM, eN, bl, eO, eP, c3, eQ, eR, eS, eT, au int32
	var i, eU, eV, c4, w, bm, Q, R, eW, c5, eX, c6, av, c7, aw, eY int32
	var eZ, S, ax, e0, e1, e2, c8, e3, c9, e4, da, db, ay, e5, e6, x int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, az, fh, fi, fj, fk, fl int32
	var fm, fn, T, fo, fp, fq, fr, fs, aA, ft, dc, fu, fv, dd, de, bn int32
	var bo, df, fw, fx, y, dg, fy, fz, aB, fA, fB, dh, fC, U, bp, bq int32
	var br, bs, fD, di int32
	_, _, _, _ = dC, fa, fe, fk
	k = 0
	dj = m.G0
	c = dj - 48
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aC-4) <= 4294967292 {
		goto M
	}
	aD = l0 + 48
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dl == 6 {
		goto N
	}
	bu = 1
	m.StepsLeft = b - 1
	bv = Fn708(m, aD, bu)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if bv != 0 {
		bw = bv
		goto q
	}
	bp = 9
	bq = 4
	br = aD
	bs = bu
r:
	m.StepsLeft = b - 1
	Fn691(m, bp, bs, 0, bq, br)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn690(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk == 0 {
		bp = bt
		bq = k
		br = k
		bs = k
		goto r
	}
a:
	m.StepsLeft = b
	return
q:
	aE = 1
	if aC == aE {
		goto O
	}
	aF = l0 - -64
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if do != 7 {
		goto P
	}
	if aC != 3 {
		A = aF
		aG = aE
		aH = k
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dp = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if dp != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4699(m, z+8)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
R:
	A = aF
	aG = 0
	aH = l0 + 80
s:
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ds != 7 {
		goto S
	}
T:
	bx = *(*int32)(unsafe.Add(a, _consts[16]))
	dx = *(*int32)(unsafe.Add(a, _consts[17]))
	B = *(*int32)(unsafe.Add(a, uint32(dx)+200))
	aI = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	by = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aI+(by|dy)<<2)))
	if bz == -1 {
		goto t
	}
	aJ = bz + aI
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bA == B {
		aL = aJ
		goto u
	}
	V = aJ
	W = bA
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if base.B2i32(W == 0)|base.B2i32(dz != by) != 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bB != dA {
		goto v
	}
	m.StepsLeft = b - 1
	dB = Fn23700(m, W+16, B+16, bB)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		aL = V
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bC == -1 {
		goto t
	}
	aK = bC + aI
	bD = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bD != B {
		V = aK
		W = bD
		goto U
	}
	aL = aK
u:
	C = aL
V:
	if C != 0 {
		goto W
	}
X:
	dC = 46101656
	dD = *(*int32)(unsafe.Add(a, _consts[17]))
	D = *(*int32)(unsafe.Add(a, uint32(dD)+200))
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dE = *(*int32)(unsafe.Add(a, _consts[19]))
	bI = *(*int32)(unsafe.Add(a, uint32(aM+(bH|dE)<<2)))
	if bI == -1 {
		goto w
	}
	aN = bI + aM
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bJ == D {
		aP = aN
		goto x
	}
	X = aN
	Y = bJ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if base.B2i32(Y == 0)|base.B2i32(dF != bH) != 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bK != dG {
		goto y
	}
	m.StepsLeft = b - 1
	dH = Fn23700(m, Y+16, D+16, bK)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		aP = X
		goto x
	}
y:
	bL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bL == -1 {
		goto w
	}
	aO = bL + aM
	bM = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bM != D {
		X = aO
		Y = bM
		goto Y
	}
	aP = aO
x:
	E = aP
Z:
	if E == 0 {
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bN != 12 {
		F = E
		Z = bN
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	if bP == 0 {
		goto k
	}
	F = bO
	Z = bP
l:
	if Z != 7 {
		goto aa
	}
	aQ = bw + 16
	bQ = 0
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	s = *(*int32)(unsafe.Add(a, uint32(dI)+24))
	m.StepsLeft = b - 1
	g = Fn5033(m, 4, s+1, bQ)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	G = dL
	aS = dM
	aa = bQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		goto ac
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g+s<<2))) = bT
	m.StepsLeft = b - 1
	dO = Fn23713(m, aQ)
	a = m.M
	b = m.StepsLeft
	aT = dO
	aU = aQ
	l = bT
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	ab = Fn5033(m, 12, l, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aV = l * 12
	if aV != 0 {
		goto af
	}
ag:
	H = ab
	n = aQ
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bX = 255
	if base.B2i32(25 < uint32((aW&-33-65)&bX))&base.B2i32(10 <= uint32((aW-48)&bX)) == 0 {
		goto ai
	}
	if A == 0 {
		goto aj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)+24))
	m.StepsLeft = b - 1
	b2 = Fn5035(m, ab, 12, l+b1+1, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b3 = 12
	b4 = b2 + l*b3
	b5 = b1 * b3
	if b5 != 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	dT = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	e = b4
	I = dU
	aZ = dV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		a1 = e
		h = b2
		goto z
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if b6 != 6 {
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	t = 0
	b8 = dX
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	a0 = Fn5039(m, b8+16)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0
	m.StepsLeft = b - 1
	ac = Fn23713(m, a0)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto f
	}
	b9 = ac + a0 - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if dZ != 58 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d0 + ca
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(d1)
	if ac == ca {
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = d2 + ac - 2
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if d3 != 58 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d4 + 1
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d5)
f:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cc)
	ad = e + 12
	if t == cc {
		J = ad
		goto g
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if d6&64 != 0 {
		J = ad
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		J = ad
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, t)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	J = ad
g:
	e = J
	I = I + (dT<<1&8 ^ 24)
	aZ = aZ - 1
	goto am
N:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	bw = dm
	goto q
O:
	A = 0
	aG = aE
	aH = k
	goto s
P:
	bp = 9
	bq = 6
	br = aF
	bs = 2
	goto r
Q:
	m.StepsLeft = b - 1
	Fn797(m, z, 1)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto R
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
S:
	dt = *(*int32)(unsafe.Add(a, _consts[17]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+292))
	m.StepsLeft = b - 1
	dv = Fn4821(m, du)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto k
	}
	goto T
t:
	C = 0
	goto V
W:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bE != 12 {
		F = C
		Z = bE
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+8)))
	if bG != 0 {
		F = bF
		Z = bG
		goto l
	}
	goto X
w:
	E = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	G = G + (dK<<1&8 ^ 24)
	aS = aS - 1
	aa = U
	goto ab
A:
	m.StepsLeft = b - 1
	fy = Fn5039(m, dg+16)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aa<<2))) = fy
	aB = aa + 1
	if y == 0 {
		U = aB
		goto c
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fA&64 != 0 {
		U = aB
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(y)))
	dh = fB - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		U = aB
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, y)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	U = aB
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = 0
	eb = 45
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eb)
	m.StepsLeft = b - 1
	ec = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ec
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = -1
	o = c + 40
	if o != 0 {
		goto ap
	}
aq:
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	cg = 0
	if base.B2i32(cf == cg)|base.B2i32(cf == o) == cg {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[21])) = o
	a2 = -1
	d = c + 36
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if s <= K {
		au = a2
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(g+K<<2)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if ee == 0 {
		goto at
	}
	if ci != 45 {
		goto C
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eh != 45 {
		goto C
	}
au:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ei == 0 {
		goto av
	}
	L = f + 2
	m.StepsLeft = b - 1
	cj = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	ck = 3
	j = cj - ck
	ae = 0
	if base.B2i32(L&ck == ae)|base.B2i32(j == ae) == ae {
		goto aw
	}
	p = L
	q = j
	N = base.B2i32(j != ae)
h:
	if N == 0 {
		goto D
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(61 == en)|base.B2i32(uint32(q) < 4) == 0 {
		goto ax
	}
	cr = p
	a9 = q
ay:
	if a9 == 0 {
		goto D
	}
	u = cr
	v = a9
d:
	am = u
	cs = v
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if 61 == ep {
		goto aA
	}
	ct = 1
	cu = cs - ct
	if cu != 0 {
		am = am + ct
		cs = cu
		goto az
	}
D:
	an = 0
aB:
	if an != 0 {
		goto aC
	}
	O = cj - 2
aD:
	if an != 0 {
		goto aE
	}
	cv = 2
aF:
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
	ao = cw + 1
	ap = cw*12 + h + 20
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ao
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ap-8))))
	if eq == 45 {
		goto aH
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = 2
	cB = *(*int32)(unsafe.Add(a, uint32(g+cz<<(uint(cA)%32))))
	if O == 0 {
		goto aI
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cA))))
	if cC == 0 {
		goto aJ
	}
	ba = cB + 3
	ar = aq
	bb = O - 1
	bc = cC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 0
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(bb == cD)|(base.B2i32(bc != cE)|base.B2i32(cE == cD)) != 0 {
		cH = ar
		cI = bc
		goto aL
	}
	bd = 1
	cF = ar + bd
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cG != 0 {
		ba = ba + bd
		ar = cF
		bb = bb - bd
		bc = cG
		goto aK
	}
	cH = cF
	cI = 0
aL:
	cJ = cH
	cK = cI
aM:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	cL = cK - et
aN:
	if cL != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	eu = Fn23713(m, aq)
	a = m.M
	b = m.StepsLeft
	if eu != O {
		goto n
	}
	be = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(be)
	*(*int32)(unsafe.Add(a, _consts[23])) = be
	P = ao
	cO = cz
	at = be
	bf = O + cv
aO:
	if P < 0 {
		goto aP
	}
	cW = P
	r = cO
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(h+cW*12)+4))
	if eE != 0 {
		goto aR
	}
	if bf < 2 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if eO == 45 {
		goto aS
	}
aT:
	c3 = at + 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl+c3))))
	if eQ == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = c3
F:
	eS = *(*int32)(unsafe.Add(a, _consts[20]))
	eT = int32(*(*int8)(unsafe.Add(a, uint32(h+eS*12))))
	au = eT
m:
	i = au
b:
	switch i + 2 {
	case 0:
		goto B
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	if i == 1 {
		goto aX
	}
	c4 = i
aY:
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(c4)
	w = c + 46
aZ:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bm != 0 {
		goto a0
	}
	c6 = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c6
	m.StepsLeft = b - 1
	av = Fn23713(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(c7 == 48)&base.B2i32(1 < uint32(av))|base.B2i32(57 < base.I32_extend8_s(c7)) != 0 {
		goto G
	}
	aw = 0
	m.StepsLeft = b - 1
	eY = Fn4704(m, w, av, c+12, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != 4 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if e0&4 != 0 {
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	da = c9 + (e4|ax)<<2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db == -1 {
		goto o
	}
	ay = db + c9
	e5 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ax == e5 {
		goto a4
	}
a5:
	da = ay + 12
	goto a3
aj:
	m.StepsLeft = b - 1
	ce = Fn5031(m, ab, aV+12)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a1 = ce + l*12
	h = ce
	goto z
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	y = 0
	dg = d9
	goto A
ac:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(G+8))))
	if bR == 6 {
		goto a6
	}
	if bR == 0 {
		U = aa
		goto c
	}
	m.StepsLeft = b - 1
	bS = Fn4723(m, G)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	y = bS
	dg = bS
	goto A
ae:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bV = 255
	bW = 1
	aT = aT - bW
	aU = aU + bW
	l = l + (base.B2i32(uint32((bU-48)&bV) < 10) | base.B2i32(uint32((bU&223-65)&bV) < 26))
	goto ad
af:
	base.MemoryFill(m, ab, int32(0), aV)
	goto ag
ai:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aW)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = 0
	bZ = H + 4
	b0 = 58
	*(*int32)(unsafe.Add(a, uint32(bZ))) = base.B2i32(bY == b0)
	if bY != b0 {
		aX = n + 1
		goto H
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if dQ != 58 {
		aX = n + 2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	aX = n + 3
H:
	H = H + 12
	n = aX
	goto ah
ak:
	base.MemoryFill(m, b4, int32(0), b5)
	goto al
an:
	if b6 == 0 {
		J = e
		goto g
	}
	m.StepsLeft = b - 1
	b7 = Fn4723(m, I)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	t = b7
	b8 = b7
	goto ao
aV:
	if aG != 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(aH)))
	fo = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if fo != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4699(m, T+8)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 4
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = fs
I:
	if h == 0 {
		goto J
	}
	aA = h
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if ft == 45 {
		goto J
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if dc != 0 {
		goto a9
	}
ba:
	aA = aA + 12
	goto a8
aW:
	eU = *(*int32)(unsafe.Add(a, _consts[20]))
	eV = *(*int32)(unsafe.Add(a, uint32(h+eU*12)+8))
	w = eV
	goto aZ
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto aq
ar:
	ch = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ch)
	*(*int32)(unsafe.Add(a, _consts[23])) = ch
	goto as
K:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f+as))))
	if ew == 58 {
		goto bb
	}
	ez = *(*int32)(unsafe.Add(a, _consts[20]))
	P = ez
	cO = K
	at = as
	bf = as + 1
	goto aO
C:
	ev = *(*int32)(unsafe.Add(a, _consts[23]))
	as = ev
	goto K
at:
	if ci != 45 {
		au = a2
		goto m
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ef == 0 {
		au = a2
		goto m
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eg == 45 {
		goto au
	}
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[23])) = a3
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(a3)
	as = a3
	goto K
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	i = -1
	goto b
aw:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ej == 61 {
		goto bc
	}
	af = j - 1
	a4 = 0
	di = 3
	ag = f + di
	if base.B2i32(ag&di == a4)|base.B2i32(af == a4) != 0 {
		p = ag
		q = af
		N = base.B2i32(af != a4)
		goto h
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ek == 61 {
		u = ag
		v = af
		goto d
	}
	ah = j - 2
	a5 = 0
	ai = f + 4
	if base.B2i32(ai&3 == a5)|base.B2i32(ah == a5) != 0 {
		p = ai
		q = ah
		N = base.B2i32(ah != a5)
		goto h
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if el == 61 {
		u = ai
		v = ah
		goto d
	}
	cl = 3
	aj = j - cl
	a6 = 0
	ak = f + 5
	if base.B2i32(ak&cl == a6)|base.B2i32(aj == a6) != 0 {
		p = ak
		q = aj
		N = base.B2i32(aj != a6)
		goto h
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if em == 61 {
		u = ak
		v = aj
		goto d
	}
	cm = j - 4
	p = f + 6
	q = cm
	N = base.B2i32(cm != 0)
	goto h
bc:
	u = L
	v = j
	goto d
ax:
	al = p
	a7 = q
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(al)))
	cn = eo ^ 1027423549
	co = -2139062144
	if (16843008-cn|cn)&co != co {
		u = al
		v = a7
		goto d
	}
	cp = 4
	cq = al + cp
	a8 = a7 - cp
	if 3 < uint32(a8) {
		al = cq
		a7 = a8
		goto bd
	}
	cr = cq
	a9 = a8
	goto ay
aA:
	an = am
	goto aB
aC:
	O = an - L
	goto aD
aE:
	cv = 3
	goto aF
aH:
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = er + 1
	es = m.G0
	cx = 48
	cy = es - cx
	m.G0 = cy
	m.G0 = cy + cx
	i = -2
	goto b
n:
	ao = ao + 1
	ap = ap + 12
	goto aG
aI:
	cL = 0
	goto aN
aJ:
	cJ = aq
	cK = 0
	goto aM
bb:
	ex = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(ex)
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	ey = m.G0
	cM = 48
	cN = ey - cM
	m.G0 = cN
	m.G0 = cN + cM
	i = -2
	goto b
aP:
	cP = 12
	cQ = P
	bg = P*cP + h + cP
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cQ + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(g+bi<<2)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cS == 45 {
		goto bf
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(at+cR))))
	if eD != cS {
		cQ = bh
		bg = bg + 12
		goto be
	}
	cW = bh
	r = bi
	goto aQ
bf:
	cT = at + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cR+cT))))
	if eA == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = cT
bh:
	eC = m.G0
	cU = 48
	cV = eC - cU
	m.G0 = cV
	m.G0 = cV + cU
	i = -2
	goto b
bg:
	eB = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
	goto bh
aR:
	eF = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(g+r<<2)))
	bj = eG + bf
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cX != 61 {
		goto bi
	}
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj + c2
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + c2
i:
	eM = *(*int32)(unsafe.Add(a, _consts[20]))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(h+eM*12))))
	i = eN
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
	goto i
bi:
	if cX != 0 {
		goto bj
	}
	bk = r + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	eH = *(*int32)(unsafe.Add(a, _consts[20]))
	cY = *(*int32)(unsafe.Add(a, uint32(h+eH*12)+4))
	if bk == s {
		goto bk
	}
	if cY != 1 {
		goto i
	}
	c1 = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = r + c1
	eJ = *(*int32)(unsafe.Add(a, uint32(g+bk<<(uint(c1)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = eJ
	goto i
bk:
	if cY != 1 {
		goto i
	}
	eI = m.G0
	cZ = 48
	c0 = eI - cZ
	m.G0 = c0
	m.G0 = c0 + cZ
	i = -2
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto F
aS:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if eP == 45 {
		goto E
	}
	goto aT
aU:
	eR = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(eR)
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto F
aX:
	c4 = 45
	goto aY
a0:
	m.StepsLeft = b - 1
	Q = Fn23713(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn5030(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	c5 = R + 16
	if Q != 0 {
		goto bl
	}
bm:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+c5))) = uint8(eX)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	c6 = 262
	goto a1
bl:
	base.MemoryCopy(m, c5, bm, Q)
	goto bm
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto B
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	az = Fn4552(m, fg, w, av)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto bn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4597(m, fm, w, av, c+16)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto j
bo:
	if x != 0 {
		goto bp
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	fe = Fn4601(m, fc, fd, c+16)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto j
p:
	goto bo
o:
	x = 0
	goto p
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if uint32(e1) <= uint32(ax) {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	c8 = e2 + ax<<4
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+8)))
	if e3 != 0 {
		x = c8
		goto p
	}
	goto o
a4:
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if e6 == 0 {
		x = ay
		goto p
	}
	goto a5
bp:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if e7 != 7 {
		goto bq
	}
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	fa = Fn4603(m, e9, c+16)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto j
bq:
	m.StepsLeft = b - 1
	Fn4721(m, x)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto br
bn:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if fh != 7 {
		goto bs
	}
bt:
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	fk = Fn4603(m, fj, c+16)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto j
bs:
	m.StepsLeft = b - 1
	Fn4721(m, az)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto bt
a7:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn797(m, T, fp)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	dd = 0
	if dd < s {
		goto bu
	}
	de = dd
bv:
	bn = de
	bo = g
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn != 0 {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto e
a9:
	m.StepsLeft = b - 1
	Fn4982(m, dc)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto ba
bu:
	de = s
	goto bv
bx:
	df = *(*int32)(unsafe.Add(a, uint32(bo)))
	if df != 0 {
		goto by
	}
L:
	bn = bn - 1
	bo = bo + 4
	goto bw
by:
	m.StepsLeft = b - 1
	Fn4982(m, df)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto L
	goto L
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, h, cB, ab, c, s, l, aU, aV, J, cC, cD, cE, cF, ac, K int32
	var ad, aW, cG, aX, aY, cH, aZ, a0, a1, L, t, a2, cI, a3, ae, cJ int32
	var cK, a4, a5, cL, cM, a6, a7, cN, cO, a8, a9, cP, ba, cQ, i, bb int32
	var bc, cR, cS, af, bd, cT, be, bf, o, cU, ag, B, cV, cW, cX, cY int32
	var cZ, c0, c1, f, g, N, ah, c2, ai, bg, c3, aj, bh, bi, c4, c5 int32
	var bj, ak, bk, al, c6, c7, bl, C, c8, bm, am, an, O, ao, bn, P int32
	var c9, ap, da, bo, db, dc, bp, bq, dd, Q, de, p, D, aq, ar, br int32
	var as, df, dg, bs, R, dh, di, dj, dk, dl, dm, dn, at, E, bt, au int32
	var u, do, bu, dp, dq, dr, av, bv, aw, v, ds, bw, dt, du, dv, d int32
	var F, dw, bx, by, ax, w, dx, dy, ay, S, az, bz, dz, bA, bB, dA int32
	var bC, bD, bE, T, x, bF, dB, bG, aA, dC, dD, bH, bI, dE, dF, bJ int32
	var bK, dG, dH, bL, bM, dI, bN, bO, dJ, dK, dL, dM, aB, bP, q, aC int32
	var dN, bQ, bR, U, dO, dP, bS, dQ, dR, bT, r, G, aD, bU, dS, bV int32
	var bW, dT, bX, bY, dU, V, dV, bZ, dW, b0, b1, dX, b2, H, b3, dY int32
	var b4, aE, dZ, d0, aF, d1, d2, aG, b5, W, d3, j, k, b6, aH, b7 int32
	var X, y, b8, aI, Y, z, aJ, Z, b9, d4, aK, I, d5, aL, ca, d6 int32
	var cb, d7, aM, d8, cc, cd, d9, ea, eb, ec, ce, ed, ee, ef, cf, cg int32
	var eg, eh, aN, aO, ch, ei, ej, ci, ek, cj, el, aa, em, ck, en, eo int32
	var ep, eq, cl, cm, n, er, es, cn, aP, co, et, cp, cq, eu, aQ, aR int32
	var A, cr, ev, cs, aS, ew, ex, ct, cu, ey, ez, cv, cw, eA, eB, cx int32
	var cy, eC, cz, aT, e int32
	_ = c2
	cA = m.G0
	h = cA - 16
	m.G0 = h
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 < ab {
		goto x
	}
	b7 = ab
y:
	X = 0
	if base.B2i32(l4 == X)|base.B2i32(b7 == X) != 0 {
		e = X
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if y <= 0 {
		e = X
		goto c
	}
	b8 = 0
	aI = b8 - y
	Y = b8
	z = y
	aJ = y << 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = z - 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b9 <= 0 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = *(*int32)(unsafe.Add(a, uint32(d4+Z<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = d5
	ca = b9
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	cb = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if I != d7 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+56))
	if aM != d8 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aM == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	d9 = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn5088(m, d9, aM)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn5088(m, eb, 8389348)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if I == 0 {
		cg = ce
		goto j
	}
	m.StepsLeft = b - 1
	ee = Fn5088(m, ce, I)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aN = ee
C:
	aO = aN
	ch = aN
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	Fn5880(m, h+12, l0, cc)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ci = Fn5088(m, ej, 8574722)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ci
	m.StepsLeft = b - 1
	cj = Fn5088(m, ci, 9053335)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cj
	aa = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 1, 3086, cc, aa, cj, ch, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ck != 0 {
		goto E
	}
F:
	if aO != 0 {
		goto G
	}
H:
	cl = -1
	cm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cm == 0 {
		e = cl
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if n < z {
		e = cl
		goto c
	}
	if n == 1 {
		goto I
	}
	if n != z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
g:
	aT = 1
	if aT < z {
		aI = aI + aT
		Y = Y + aT
		z = Z
		aJ = aJ - 4
		goto z
	}
	e = 0
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	goto w
x:
	c = 0
	s = ab
	l = base.B2i32(cB != 0)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	aV = c << 2
	J = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	cC = *(*int32)(unsafe.Add(a, uint32(J)))
	switch cC - 2000 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		j = c
		k = l
	}
d:
	b6 = j + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b6 < aH {
		c = b6
		s = aH
		l = k
		goto K
	}
	b7 = aH
	goto y
h:
	b2 = c - 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b3 < H {
		goto N
	}
	if H <= 0 {
		goto O
	}
	if 536870911 < uint32(H) {
		goto k
	}
	b4 = 1
	aE = int32(uint32(H+b4)>>(uint(b4)%32)) + H
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	d0 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aF = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, dZ, aE<<2)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if aF == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
	d2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aG = d2
	b5 = aF
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b5+aG<<2))) = J
	j = b2
	k = l
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if F == 0 {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	by = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if by != 0 {
		goto S
	}
	ax = bx
T:
	if ax == 0 {
		goto U
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if w <= c {
		e = -1
		goto c
	}
	if w == 1 {
		goto V
	}
	ay = w - 1
	if ay == c {
		goto W
	}
	if ay <= c {
		goto l
	}
	S = (w + (c ^ -1)) & 3
	if S != 0 {
		goto X
	}
	bD = c
Y:
	if uint32(w-c-2) < 3 {
		goto l
	}
	bE = 2
	T = S << (uint(bE) % 32)
	x = c << (uint(bE) % 32)
	bF = bD ^ -1 + w
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	bG = dB + T + x
	aA = 4
	dC = *(*int32)(unsafe.Add(a, uint32(bG+aA)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = dD + T + x
	bI = 8
	dE = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	*(*int32)(unsafe.Add(a, uint32(bH+aA))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	bJ = dF + T + x
	bK = 12
	dG = *(*int32)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ+bI))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	bL = dH + T + x
	bM = 16
	dI = *(*int32)(unsafe.Add(a, uint32(bL+bM)))
	*(*int32)(unsafe.Add(a, uint32(bL+bK))) = dI
	bN = bF - aA
	if bN != 0 {
		x = x + bM
		bF = bN
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ay
	j = c - 1
	k = d
	goto d
m:
	bt = E
	au = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	if u == 0 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if do != 0 {
		bt = u
		au = u
		goto aa
	}
	if au != 0 {
		goto ac
	}
	bu = E
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
ab:
	av = 1
	if at == 0 {
		d = av
		goto b
	}
	bv = E
	aw = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	if v == 0 {
		d = av
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ds != at {
		bv = v
		aw = v
		goto ae
	}
	if aw != 0 {
		goto af
	}
	bw = E
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dt
	du = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = av
	goto b
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	dm = Fn6006(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == -1 {
		e = -1
		goto c
	}
	at = dl
	E = bo
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto h
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cQ != 16 {
		j = c
		k = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i == 0 {
		goto aj
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bb&1 != 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if bc == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bb | 1
	m.StepsLeft = b - 1
	cR = Fn5923(m, l0, i, i+40, bc, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == -1 {
		e = -1
		goto c
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if af == 0 {
		d = l
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd == 0 {
		goto ak
	}
	if l == 0 {
		goto al
	}
	f = bd
	g = af
am:
	N = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c2 = base.B2i32(N != ah)
	if N != ah {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bg = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if base.B2i32(ai == bg) == base.B2i32(c3 != bg) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if base.B2i32(aj == bh) == base.B2i32(bi != bh) {
		goto f
	}
	if aj != 0 {
		goto an
	}
ao:
	bj = 1
	if ai == 0 {
		d = bj
		goto b
	}
	ak = ai
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = g + 32
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	if al == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if c6 != c7 {
		bk = al
		goto aq
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bl != 0 {
		ak = bl
		goto ap
	}
	d = bj
	goto b
M:
	if l4 == 0 {
		goto ar
	}
	if s == 1 {
		goto as
	}
	ac = s - 1
	if ac == c {
		goto ai
	}
	if ac <= c {
		goto p
	}
	K = (s + (c ^ -1)) & 3
	if K != 0 {
		goto at
	}
	a0 = c
au:
	if uint32(s-c-2) < 3 {
		goto p
	}
	a1 = 2
	L = K << (uint(a1) % 32)
	t = c << (uint(a1) % 32)
	a2 = a0 ^ -1 + s
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = cI + L + t
	ae = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+ae)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a4 = cK + L + t
	a5 = 8
	cL = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	*(*int32)(unsafe.Add(a, uint32(a4+ae))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	a6 = cM + L + t
	a7 = 12
	cN = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	*(*int32)(unsafe.Add(a, uint32(a6+a5))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	a8 = cO + L + t
	a9 = 16
	cP = *(*int32)(unsafe.Add(a, uint32(a8+a9)))
	*(*int32)(unsafe.Add(a, uint32(a8+a7))) = cP
	ba = a2 - ae
	if ba != 0 {
		t = t + a9
		a2 = ba
		goto av
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ac
	goto h
ar:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8496564, 8736437)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		e = -1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
as:
	cE = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, aU)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto h
at:
	ad = aV
	aW = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	aX = cG + ad
	aY = 4
	cH = *(*int32)(unsafe.Add(a, uint32(aX+aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cH
	aZ = aW - 1
	if aZ != 0 {
		ad = ad + aY
		aW = aZ
		goto aw
	}
	a0 = c + K
	goto au
aj:
	e = -1
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	d = l
	goto b
al:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bf - 2 {
	case 0, 19, 20, 21, 22:
		goto ax
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		ag = be
		goto q
	case 2, 3, 12:
		o = 36
		goto e
	case 4, 5, 6:
		goto ay
	case 13:
		goto az
	case 14:
		goto aA
	case 15, 23:
		goto aB
	case 24:
		goto aC
	default:
	}
	if bf != 2000 {
		ag = be
		goto q
	}
aC:
	o = 20
e:
	cU = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	ag = cU
q:
	m.StepsLeft = b - 1
	B = Fn5991(m, l0, cT, 21, ag)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if B == 0 {
		goto aD
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	cX = Fn6006(m, l0, B, cW)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		e = -1
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	f = B
	g = c1
	goto am
aA:
	o = 32
	goto e
ay:
	o = 16
	goto e
aB:
	o = 24
	goto e
ax:
	o = 12
	goto e
az:
	o = 52
	goto e
aD:
	e = -1
	goto c
aE:
	m.StepsLeft = b - 1
	dj = Fn6006(m, l0, f, g)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == -1 {
		e = -1
		goto c
	}
	d = 1
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if C != 0 {
		goto aF
	}
aG:
	bm = f + 32
	am = *(*int32)(unsafe.Add(a, uint32(f)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if an == 0 {
		goto aH
	}
	if am != 0 {
		bp = an
		bq = bm
		goto r
	}
	O = 1
	if C == 0 {
		d = O
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bn = 0
	P = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if base.B2i32(ao == bn)|base.B2i32(ao == P)|base.B2i32(P == bn) != 0 {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	ap = 0
	m.StepsLeft = b - 1
	Fn5887(m, l0, c9, 1793, 2, ap, ap, ap, 9052104, h)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	d = O
	goto b
o:
	if N == 0 {
		goto f
	}
	if N != ah {
		goto aE
	}
	goto f
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if c4 != c5 {
		goto f
	}
	goto ao
aI:
	if ao|base.B2i32(P == 0) != 0 {
		d = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = P
	d = O
	goto b
aH:
	Q = 1
	if am == 0 {
		d = Q
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if de == 0 {
		d = Q
		goto b
	}
	D = am
	ar = 0
	p = D
	aq = ar
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = g + 32
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(br)))
	if as == 0 {
		goto aK
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if df != dg {
		br = as
		goto aJ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		D = bs
		ar = p
		p = D
		aq = ar
		goto s
	}
	d = Q
	goto b
r:
	dd = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	at = dd
	E = bq
	goto m
aL:
	bo = f + 32
	db = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if db == 0 {
		goto ah
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bp = dc
	bq = bo
	goto r
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if c8 != 0 {
		goto aL
	}
	goto aG
aM:
	d = Q
	goto b
aK:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = R
aO:
	dh = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if R != 0 {
		D = R
		p = D
		goto s
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bm))) = R
	goto aO
ac:
	bu = au
	goto ad
af:
	bw = aw
	goto ag
W:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	j = c - 1
	k = d
	goto d
S:
	bO = 2
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bx+c<<(uint(bO)%32)))) = dK
	if by < bO {
		j = c
		k = d
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aB = dL
	bP = c
	q = dM
	aC = 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	bQ = *(*int32)(unsafe.Add(a, uint32(dN+aC<<2)))
	if aB < q {
		goto aQ
	}
	if q <= 0 {
		goto aR
	}
	if 536870911 < uint32(q) {
		goto t
	}
	bR = 1
	U = int32(uint32(q+bR)>>(uint(bR)%32)) + q
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	dP = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	bS = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, dO, U<<2)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bS == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l3))) = bS
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bT = U
	r = dR
aT:
	G = bP + 1
	if r <= G {
		goto aU
	}
	aD = r << 2
	bU = r
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = dS + aD
	bW = 4
	dT = *(*int32)(unsafe.Add(a, uint32(bV-bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dT
	bX = bU - 1
	if G < bX {
		aD = aD - bW
		bU = bX
		goto aV
	}
	bY = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bY
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dU+G<<2))) = bQ
	b0 = bY
aW:
	b1 = aC + 1
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if b1 < dX {
		aB = b0
		bP = G
		q = bT
		aC = b1
		goto aP
	}
	j = G
	k = d
	goto d
R:
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ax = dw
	goto T
U:
	e = -1
	goto c
V:
	dx = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[dx].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	j = c - 1
	k = d
	goto d
X:
	az = c << 2
	bz = S
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = dz + az
	bB = 4
	dA = *(*int32)(unsafe.Add(a, uint32(bA+bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dA
	bC = bz - 1
	if bC != 0 {
		az = az + bB
		bz = bC
		goto aX
	}
	bD = c + S
	goto Y
aU:
	bZ = r + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bZ
	dW = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dW+r<<2))) = bQ
	b0 = bZ
	goto aW
t:
	V = 0
	m.StepsLeft = b - 1
	Fn5532(m, V, V, V, 16, V)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = -1
	goto c
aQ:
	bT = q
	r = aB
	goto aT
aR:
	U = 20
	goto aS
k:
	W = 0
	m.StepsLeft = b - 1
	Fn5532(m, W, W, W, 16, W)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	j = b2
	k = l
	goto d
N:
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = b3
	b5 = dY
	goto Q
O:
	aE = 2
	goto P
aY:
	m.StepsLeft = b - 1
	eg = Fn5088(m, cg, 8979373)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aN = eg
	goto C
j:
	goto aY
i:
	cf = ca - 1
	if cf != 0 {
		aL = aL + 4
		ca = cf
		goto A
	}
	goto g
B:
	cd = 0
	if I != 0 {
		aO = cd
		ch = I
		goto D
	}
	cg = cd
	goto j
E:
	en = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[en].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto F
G:
	ep = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[ep].(func(*base.Module, int32))(m, aO)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto H
I:
	er = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[er].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
J:
	if (n+(Y-y))&3 != 0 {
		goto aZ
	}
	aR = Z
a0:
	if uint32(y-(Y+n)) <= 4294967292 {
		goto a1
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - 1
	goto g
aZ:
	cn = 0
	aP = aJ
	co = cn
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	cp = et + aP
	cq = 4
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp-cq))) = eu
	aQ = co - 1
	if cn-(aI+n)&3 != aQ {
		aP = aP + cq
		co = aQ
		goto a2
	}
	aR = aQ ^ -1 + z
	goto a0
a1:
	A = aR << 2
	cr = aR ^ -1 + n
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	cs = ev + A
	aS = 4
	ew = *(*int32)(unsafe.Add(a, uint32(cs+aS)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l4)))
	ct = ex + A
	cu = 8
	ey = *(*int32)(unsafe.Add(a, uint32(ct+cu)))
	*(*int32)(unsafe.Add(a, uint32(ct+aS))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	cv = ez + A
	cw = 12
	eA = *(*int32)(unsafe.Add(a, uint32(cv+cw)))
	*(*int32)(unsafe.Add(a, uint32(cv+cu))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l4)))
	cx = eB + A
	cy = 16
	eC = *(*int32)(unsafe.Add(a, uint32(cx+cy)))
	*(*int32)(unsafe.Add(a, uint32(cx+cw))) = eC
	cz = cr - aS
	if cz != 0 {
		A = A + cy
		cr = cz
		goto a3
	}
	goto u
	goto u
}
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, x, h, bN, aD, R, bO, bP, bQ, bR, S, T, bS, bT, aE, Y int32
	var aF, aG, aH, Z, aI, E, aJ, bU, aK, bV, bW, aL, aa, aM, aN, U int32
	var bX, bY, aO, c, f, u, F, aP, aQ, ab, bZ, b0, y, b1, G, ac int32
	var b2, b3, b4, ad, b5, aR, b6, aS, aT, ae, b7, af, b8, b9, aU, aV int32
	var ca, j, cb, aW, cc, cd, ce, aX, cf, cg, aY, aZ, ag, ch, ah, ci int32
	var cj, ck, a0, a1, cl, a2, a3, k, l, cm, a4, cn, co, cp, a5, cq int32
	var cr, a6, a7, ai, cs, aj, ct, cu, a8, a9, cv, ba, cw, bb, cx, cy int32
	var H, bc, cz, cA, cB, bd, cC, cD, be, bf, ak, cE, al, cF, cG, bg int32
	var bh, cH, z, e, cI, cJ, cK, bi, cL, I, cM, bj, cN, cO, cP, bk int32
	var cQ, cR, bl, bm, am, cS, an, cT, cU, bn, bo, cV, bp, cW, cX, J int32
	var ao, cY, cZ, c0, ap, c1, c2, bq, br, aq, c3, ar, c4, c5, bs, bt int32
	var g, K, c6, as, at, au, L, c7, c8, c9, da, av, V, bu, db, dc int32
	var N, bv, dd, de, df, bw, dg, dh, bx, by, aw, di, ax, dj, dk, bz int32
	var bA, dl, n, ay, dm, dn, do, A, dp, dq, dr, O, ds, bB, W, dt int32
	var p, du, P, dv, dw, dx, dy, bC, bD, az, dz, bE, dA, dB, aA, dC int32
	var dD, bF, dE, dF, dG, dH, dI, dJ, X, q, bG, bH, bI, v, w, B int32
	var C, D, r, s, dK, i, o, dL, Q, dM, dN, dO, dP, dQ, dR, bJ int32
	var bK, aB, dS, aC, dT, dU, bL, bM, dV, d int32
	_ = c6
	t = 0
	x = m.G0
	h = x + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = l2
	if l2 == t {
		d = t
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bN&8 != 0 {
		goto w
	}
	aD = 20
x:
	if aD <= l6 {
		goto y
	}
	if l3 == 0 {
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if bP&8 != 0 {
		goto z
	}
	if l7 == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if T != 0 {
		goto A
	}
B:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T != 0 {
		goto C
	}
	Y = l0 + 468
D:
	aF = -1
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	aH = bR + aG
	if uint32(aH) < uint32(aG) {
		goto E
	}
	Z = aH
F:
	aI = Z + 20
	if uint32(aI) < uint32(Z) {
		goto G
	}
	E = aI
H:
	*(*int32)(unsafe.Add(a, uint32(Y))) = E
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(aJ == 0)|base.B2i32(uint32(E) < 1000001) != 0 {
		goto g
	}
	if E != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 9051710
	U = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 114, 3, U, U, U, U, 8524179, x+-32)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = t
b:
	m.G0 = h - -64
	m.StepsLeft = b
	return d
w:
	aD = 40
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8777346
	R = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 114, 3, R, R, R, R, 8524179, x+-16)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO == 0 {
		d = t
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < bY {
		d = t
		goto b
	}
	aO = l6 + 1
	c = 0
	f = t
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+60))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if F != 38 {
		goto L
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cx == 35 {
		goto M
	}
	if c <= 0 {
		n = c
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dc-N) < uint32(c) {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(de-N) {
		goto O
	}
	if uint32(N^2147483647) <= uint32(c) {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = 240
	by = (c + N) << 1
	if uint32(by) <= uint32(bx) {
		goto Q
	}
	aw = by
R:
	di = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	ax = m.T0[di].(func(*base.Module, int32, int32) int32)(m, dh, aw)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if ax == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = dk
	bA = ax
T:
	if c != 0 {
		goto U
	}
V:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dl + c
W:
	n = 0
h:
	m.StepsLeft = b - 1
	ay = Fn6123(m, l0, x+-4)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if ay == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	A = Fn6124(m, l0, ay, 1)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if A == 0 {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if ds == 6 {
		goto Z
	}
	if O == 0 {
		goto aa
	}
	if l3 == 0 {
		goto ab
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dG | 8
	m.StepsLeft = b - 1
	dH = Fn6114(m, l0, l1, O, A, l4, l5, aO, l7)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+72)) = dJ & -9
	r = n
	s = dH | f
e:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dK < 2 {
		c = r
		f = s
		goto K
	}
	i = r
	o = s
n:
	if i <= 0 {
		d = o
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(dL-Q) < uint32(i) {
		goto ac
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+60))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(dO-Q) {
		goto ad
	}
	if uint32(Q^2147483647) <= uint32(i) {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = 240
	bK = (Q + i) << 1
	if uint32(bK) <= uint32(bJ) {
		goto af
	}
	aB = bK
ag:
	dS = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aC = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, dR, aB)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if aC == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = dU
	bM = aC
ai:
	if i != 0 {
		goto aj
	}
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dV + i
	d = o
	goto b
z:
	m.StepsLeft = b - 1
	Fn6066(m, l0, 89, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = t
	goto b
A:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+72)))
	if bS&2 != 0 {
		goto g
	}
	goto B
C:
	Y = T + 76
	goto D
E:
	Z = aF
	goto F
G:
	E = aF
	goto H
I:
	bU = base.I32_div_u_s(E, aJ)
	aK = -1
	bV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aL = aE + (bV - bW)
	if uint32(aL) < uint32(aE) {
		goto al
	}
	aa = aL
am:
	aM = aa + bT
	if uint32(aM) < uint32(aa) {
		goto an
	}
	aN = aM
ao:
	if uint32(bU) <= uint32(aN) {
		goto g
	}
	goto J
al:
	aa = aK
	goto am
an:
	aN = aK
	goto ao
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = u + 1
	r = B
	s = D
	goto e
o:
	B = 0
	C = y
	D = 1
	goto f
d:
	B = v
	C = w
	D = f
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	v = k
	w = bI
	goto d
L:
	if F == 0 {
		i = c
		o = f
		goto n
	}
	aP = 0
	if base.B2i32(l3 == aP)|base.B2i32(F != 60) == aP {
		goto ap
	}
	if uint32(F) <= 32 {
		goto aq
	}
	v = c + 1
	w = 0
	goto d
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	ab = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 38, 3, aQ, ab, ab, ab, 9025782, h)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = c
	o = f
	goto n
aq:
	if l4 == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if b0 == 0 {
		goto q
	}
	y = 1
	if c <= 0 {
		B = c
		C = y
		D = y
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b1-G) < uint32(c) {
		goto ar
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(b3-G) {
		goto as
	}
	if uint32(c) < uint32(G^2147483647) {
		goto at
	}
	ad = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b5 == ad {
		aR = ad
		goto r
	}
	B = ad
	C = y
	D = 1
	goto f
q:
	if F != 32 {
		goto au
	}
	bb = 1
	v = c + bb
	w = bb
	goto d
s:
	if c != 0 {
		goto av
	}
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ca + c
	goto o
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = 240
	aT = (c + G) << 1
	if uint32(aT) <= uint32(aS) {
		goto ax
	}
	ae = aT
ay:
	b7 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	af = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b6, ae)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if af == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = b9
	aV = af
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	B = aR
	C = y
	D = 1
	goto f
ar:
	ac = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b2 == ac {
		aR = ac
		goto r
	}
	B = ac
	C = y
	D = 1
	goto f
as:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = G
	aV = b4
	goto s
ax:
	ae = aS
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto o
av:
	base.MemoryCopy(m, aU+aV, u-c, c)
	goto aw
au:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c <= 0 {
		k = c
		l = j
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(cb-j) < uint32(c) {
		goto aA
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(cd-j) {
		goto aB
	}
	if uint32(j^2147483647) <= uint32(c) {
		goto aC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = 240
	aZ = (c + j) << 1
	if uint32(aZ) <= uint32(aY) {
		goto aD
	}
	ag = aZ
aE:
	ch = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	ah = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, cg, ag)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ah == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = ck
	a1 = ah
aG:
	if c != 0 {
		goto aH
	}
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = cl + c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	a3 = a2
aJ:
	k = 0
	l = a3
i:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == cm {
		goto aK
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(co-l) {
		goto aL
	}
	if l&-2 == 2147483646 {
		goto aM
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = 240
	a7 = l<<1 + 2
	if uint32(a7) <= uint32(a6) {
		goto aN
	}
	ai = a7
aO:
	cs = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aj = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, cr, ai)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aj == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = cu
	a9 = aj
aQ:
	cv = 32
	*(*uint8)(unsafe.Add(a, uint32(a8+a9))) = uint8(cv)
	ba = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cw + ba
	v = k
	w = ba
	goto d
aA:
	aW = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cc != 0 {
		k = aW
		l = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	k = aW
	l = j
	goto i
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = j
	a1 = ce
	goto aG
aC:
	aX = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cf != 0 {
		k = aX
		l = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	k = aX
	l = j
	goto i
aD:
	ag = aY
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = cj
	goto aJ
aH:
	base.MemoryCopy(m, a0+a1, u-c, c)
	goto aI
aK:
	a4 = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cn != 0 {
		v = k
		w = a4
		goto d
	}
	bI = a4
	goto p
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = l
	a9 = cp
	goto aQ
aM:
	a5 = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cq == 0 {
		bI = a5
		goto p
	}
	v = k
	w = a5
	goto d
aN:
	ai = a6
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	v = k
	w = 1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = bG
	r = z
	s = bH
	goto e
c:
	bG = q
	bH = f
	goto t
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	q = X
	goto c
M:
	if c <= 0 {
		z = c
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cy-H) < uint32(c) {
		goto aR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(cA-H) {
		goto aS
	}
	if uint32(H^2147483647) <= uint32(c) {
		goto aT
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = 240
	bf = (c + H) << 1
	if uint32(bf) <= uint32(be) {
		goto aU
	}
	ak = bf
aV:
	cE = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	al = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, cD, ak)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if al == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = cG
	bh = al
aX:
	if c != 0 {
		goto aY
	}
aZ:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cH + c
a0:
	z = 0
j:
	m.StepsLeft = b - 1
	e = Fn6122(m, l0, x+-4)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if e != 32 {
		goto a1
	}
	if l4 != 0 {
		goto a2
	}
a3:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I == cM {
		goto a4
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(cO-I) {
		goto a5
	}
	if I&-2 == 2147483646 {
		goto a6
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = 240
	bm = I<<1 + 2
	if uint32(bm) <= uint32(bl) {
		goto a7
	}
	am = bm
a8:
	cS = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	an = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, cR, am)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if an == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = an
	bo = cU
ba:
	cV = 32
	*(*uint8)(unsafe.Add(a, uint32(bn+bo))) = uint8(cV)
	bp = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cW + bp
	q = bp
	goto c
aR:
	bc = 0
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cz != 0 {
		z = bc
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	z = bc
	goto j
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = H
	bh = cB
	goto aX
aT:
	bd = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cC != 0 {
		z = bd
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	z = bd
	goto j
aU:
	ak = be
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto a0
aY:
	base.MemoryCopy(m, bg+bh, u-c, c)
	goto aZ
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(cX-J) <= 3 {
		goto bc
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 <= uint32(cZ-J) {
		goto bd
	}
	if 2147483643 <= J {
		goto be
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = 240
	br = J<<1 + 8
	if uint32(br) <= uint32(bq) {
		goto bf
	}
	aq = br
bg:
	c3 = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	ar = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c2, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if ar == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = c5
	bt = ar
bi:
	g = bs + bt
	if uint32(e) <= 127 {
		goto bj
	}
	K = 0
	if base.B2i32(g == K)|base.B2i32(e < K) != 0 {
		av = K
		goto u
	}
	if 128 <= uint32(e) {
		goto bk
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	av = 1
u:
	V = av
m:
	bu = V
bl:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bu + db
bm:
	q = 0
	goto c
a1:
	if e != 0 {
		goto bb
	}
	if l3 != 0 {
		cJ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		cK = 0
		*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(cK)
		d = f
		goto b
	}
	d = f
	goto b
a2:
	bi = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cL != 0 {
		bG = bi
		bH = bi
		goto t
	}
	goto a3
a4:
	bj = 1
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cN != 0 {
		q = bj
		goto c
	}
	X = bj
	goto l
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = cP
	bo = I
	goto ba
a6:
	bk = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cQ == 0 {
		X = bk
		goto l
	}
	q = bk
	goto c
a7:
	am = bl
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	q = 1
	goto c
bc:
	ao = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cY == ao {
		X = ao
		goto l
	}
	q = ao
	goto c
bd:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = J
	bt = c0
	goto bi
be:
	ap = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c1 == ap {
		X = ap
		goto l
	}
	q = ap
	goto c
bf:
	aq = bq
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto bm
bj:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	bu = 1
	goto bl
bk:
	c6 = base.B2i32(uint32(e) < 2048)
	if uint32(e) < 2048 {
		goto bn
	}
	if uint32(e) < 65536 {
		goto bo
	}
	if 1114111 < uint32(e) {
		av = 0
		goto u
	}
	as = 240
	at = 18
	au = 1
	L = 12
v:
	c7 = as | int32(uint32(e)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c7)
	c8 = int32(uint32(e)>>(uint(L)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(c8)
	if uint32(e) < 2048 {
		goto bp
	}
	c9 = int32(uint32(e)>>(uint(L-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(c9)
	if au == 0 {
		goto bq
	}
	da = int32(uint32(e)>>(uint(L-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(da)
	V = g + 4 - g
	goto m
bn:
	as = 192
	at = 6
	au = K
	L = 0
	goto v
bo:
	as = 224
	at = 12
	au = K
	L = 6
	goto v
bp:
	V = g + 2 - g
	goto m
bq:
	V = g + 3 - g
	goto m
N:
	bv = 0
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dd != 0 {
		n = bv
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	n = bv
	goto h
O:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = N
	bA = df
	goto T
P:
	bw = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dg != 0 {
		n = bw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	n = bw
	goto h
Q:
	aw = bx
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto W
U:
	base.MemoryCopy(m, bz+bA, u-c, c)
	goto V
X:
	if l3 != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(l3)+40))
		do = 0
		*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
		d = f
		goto b
	}
	d = f
	goto b
Y:
	r = n
	s = f
	goto e
Z:
	if O == 0 {
		goto br
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+44))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(du-P) < uint32(p) {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(dw-P) <= uint32(p) {
		goto bt
	}
	aA = P
bu:
	if p != 0 {
		goto bv
	}
	bF = aA
bw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bF + p
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	r = n
	s = f
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 9022815
	bB = 1
	W = 0
	m.StepsLeft = b - 1
	Fn6063(m, l0, bB, bB, 3, W, W, W, W, 8524179, x+-48)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = f
	goto b
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dv != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
bt:
	if uint32(P^2147483647) <= uint32(p) {
		goto bx
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = 240
	bD = (P + p) << 1
	if uint32(bD) <= uint32(bC) {
		goto by
	}
	az = bD
bz:
	dz = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	bE = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, dy, az)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bE == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = dB
	goto bu
bx:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dx != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	goto k
by:
	az = bC
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto k
bv:
	if p != 0 {
		goto bB
	}
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = dD
	goto bw
bB:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, dC+aA, O, p)
	goto bC
aa:
	r = n
	s = f
	goto e
ab:
	m.StepsLeft = b - 1
	dE = Fn6114(m, l0, l1, O, A, l4, l5, aO, l7)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	r = n
	s = dE | f
	goto e
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dM != 0 {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	d = o
	goto b
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = Q
	bM = dP
	goto ai
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dQ != 0 {
		d = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 114
	d = o
	goto b
af:
	aB = bJ
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	d = o
	goto b
aj:
	base.MemoryCopy(m, bL+bM, dN-i, i)
	goto ak
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, dH, H, D, dI, dJ, N, dK, dL, br, dM, O, dN, c, s, d int32
	var e, P, z, Q, ae, dO, dP, dQ, x, dR, E, dS, dT, bs, dU, dV int32
	var dW, dX, af, bt, ag, ah, ai, R, bu, aj, ak, dY, t, dZ, d0, d1 int32
	var d2, d3, u, d4, d5, bv, bw, I, al, d6, d7, d8, f, S, am, bx int32
	var an, ao, ap, T, by, aq, ar, d9, bz, ea, eb, ec, bA, ed, ee, ef int32
	var eg, eh, bB, bC, bD, bE, bF, ei, ej, ek, J, el, em, en, bG, eo int32
	var ep, eq, er, es, et, eu, bH, ev, bI, ew, ex, ey, bJ, ez, as, eA int32
	var eB, eC, bK, eD, bL, eE, eF, eG, eH, eI, bM, eJ, bN, bO, bP, bQ int32
	var bR, bS, bT, eK, eL, eM, bU, eN, eO, eP, eQ, eR, v, eS, eT, eU int32
	var bV, eV, eW, eX, eY, eZ, F, e0, e1, e2, bW, e3, bX, e4, e5, e6 int32
	var bY, e7, y, e8, e9, fa, bZ, fb, fc, b0, K, at, fd, fe, ff, w int32
	var g, G, au, b1, av, aw, ax, U, b2, ay, az, k, q, r, b3, b4 int32
	var fg, aA, b5, b6, b7, aB, V, aC, aD, b8, b9, aE, ca, cb, cc, cd int32
	var ce, cf, fh, cg, ch, aF, W, aG, aH, ci, cj, aI, ck, cl, cm, cn int32
	var co, cp, fi, fj, fk, fl, cq, cr, aJ, X, aK, aL, cs, ct, aM, cu int32
	var cv, cw, cx, cy, cz, fm, cA, cB, aN, Y, aO, aP, cC, cD, aQ, cE int32
	var cF, cG, cH, cI, cJ, fn, cK, cL, aR, Z, aS, aT, cM, cN, aU, cO int32
	var cP, cQ, cR, cS, cT, fo, h, i, j, aV, fp, fq, fr, cU, fs, aW int32
	var ft, fu, fv, fw, fx, cV, fy, aX, cW, aY, aZ, a0, aa, cX, a1, a2 int32
	var cY, a3, fz, fA, fB, cZ, fC, fD, a4, c0, c1, fE, fF, fG, fH, fI int32
	var c2, fJ, a5, c3, a6, a7, a8, ab, c4, a9, ba, c5, bb, fK, fL, fM int32
	var c6, fN, fO, c7, c8, l, fP, fQ, c9, fR, fS, da, fT, fU, fV, fW int32
	var fX, fY, fZ, db, L, bc, f0, f1, f2, bd, f3, be, f4, f5, f6, dc int32
	var f7, dd, f8, de, f9, ga, df, gb, gc, gd, ge, dg, gf, gg, gh, gi int32
	var gj, dh, gk, di, bf, gl, gm, gn, gp, dj, gq, gr, gs, gt, dk, dl int32
	var gu, dm, gv, gw, gx, gy, gz, dn, gA, gB, gC, do, gD, gE, gF, gG int32
	var gH, dp, gI, dq, gJ, gK, gL, dr, gM, gN, bg, gO, gP, gQ, gR, gS int32
	var bh, gT, gU, gV, gW, ds, gX, bi, dt, bj, bk, ac, du, dv, dw, gY int32
	var gZ, g0, g1, g2, dx, g3, g4, g5, dy, g6, n, o, p, g7, g8, bl int32
	var dz, bm, bn, bo, dA, dB, dC, dD, dE, dF, g9, ha, hb, dG, hc, A int32
	var B, C, hd, he, bp, bq int32
	ad = 0
	dH = m.G0
	H = dH - 208
	m.G0 = H
	m.StepsLeft = a - 1
	D = Fn8502(m, l2)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if D == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(D)))
	N = dJ
v:
	if D == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	O = Fn6263(m, N)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if O != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dG = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, dG, dG)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	A = H
	B = D
	C = O
e:
	m.StepsLeft = a - 1
	Fn6276(m, B, 3456)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, C, 3467)
	b = m.M
	a = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	bp = A
	bq = 0
h:
	m.G0 = bp + 208
	m.StepsLeft = a
	return bq
a:
	m.StepsLeft = a
	return 0
u:
	N = -1
	goto v
w:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	br = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524322, br, br)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bp = H
	bq = ad
	goto h
x:
	if 0 < N {
		goto y
	}
	dD = H
	dE = D
	dF = O
z:
	m.StepsLeft = a - 1
	Fn6276(m, dE, 3456)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bp = dD
	bq = dF
	goto h
y:
	c = H
	s = l1
	d = D
	e = O
	P = N
	z = ad
	Q = ad
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	if base.B2i32(d == ae)|base.B2i32(z < ae) != 0 {
		x = ae
		goto i
	}
	dO = *(*int32)(unsafe.Add(b, uint32(d)))
	if dO <= z {
		x = 0
		goto i
	}
	dP = *(*int32)(unsafe.Add(b, uint32(d)+4))
	dQ = *(*int32)(unsafe.Add(b, uint32(dP+z<<2)))
	x = dQ
i:
	dR = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if dR == 0 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bs = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 134, bs, bs)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(b, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(b, uint32(x)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = dW
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8911766
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = dV
	*(*int32)(unsafe.Add(b, uint32(c))) = 8911815
	m.StepsLeft = a - 1
	Fn11748(m, 4, c)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	A = c
	B = d
	C = e
	goto e
D:
	dD = bl
	dE = bm
	dF = bn
	goto z
E:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	bt = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if base.B2i32(af == 0)|base.B2i32(af != bt) != 0 {
		aj = af
		ak = bt
		goto j
	}
	ag = E + 1
	ah = 8638068
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if R == 0 {
		aj = R
		ak = ai
		goto j
	}
	bu = 1
	if R == ai {
		ag = ag + bu
		ah = ah + bu
		goto F
	}
	aj = R
	ak = ai
j:
	if aj-ak == 0 {
		goto G
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if dY == 64 {
		goto H
	}
	m.StepsLeft = a - 1
	bg = Fn6575(m, E, 0)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if bg == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	bh = Fn6600(m, 45646312)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if bh == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(bh))) = bg
	bi = c
	dt = s
	bj = bh
	bk = d
	ac = e
	du = P
	dv = z
	dw = Q
K:
	m.StepsLeft = a - 1
	gY = Fn6273(m, ac, bj)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		bl = bi
		dz = dt
		bm = bk
		bn = ac
		bo = du
		dA = dv
		dB = dw
		goto k
	}
	m.StepsLeft = a - 1
	Fn6652(m, bj, 45646312)
	b = m.M
	a = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dx = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, dx, dx)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	A = bi
	B = bk
	C = ac
	goto e
B:
	E = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if E != 0 {
		goto E
	}
	goto C
k:
	dC = dA + 1
	if dC != bo {
		c = bl
		s = dz
		d = bm
		e = bn
		P = bo
		z = dC
		Q = dB
		goto A
	}
	goto D
G:
	bl = c
	dz = s
	bm = d
	bn = e
	bo = P
	dA = z
	dB = 1
	goto k
c:
	m.StepsLeft = a - 1
	Fn6652(m, u, 45646312)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7789(m, s, t)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	A = n
	B = o
	C = p
	goto e
L:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	dy = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, dy, dy)
	b = m.M
	a = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
H:
	m.StepsLeft = a - 1
	t = Fn7788(m, s, E+1)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if t == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	u = Fn6600(m, 45646312)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if u == 0 {
		goto L
	}
	if t == 0 {
		goto N
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(t)))
	bv = d5
O:
	if 0 < bv {
		goto P
	}
Q:
	gJ = *(*int32)(unsafe.Add(b, uint32(u)))
	if gJ == 0 {
		goto R
	}
	m.StepsLeft = a - 1
	Fn7789(m, s, t)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	bi = c
	dt = s
	bj = u
	bk = d
	ac = e
	du = P
	dv = z
	dw = Q
	goto K
M:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d2
	m.StepsLeft = a - 1
	Fn11752(m, 34, 135, 8524179, c+16)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	A = c
	B = d
	C = e
	goto e
N:
	bv = -1
	goto O
P:
	if Q != 0 {
		goto S
	}
	bw = 26
T:
	I = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 0
	if base.B2i32(t == al)|base.B2i32(I < al) != 0 {
		f = al
		goto l
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(t)))
	if d6 <= I {
		f = 0
		goto l
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(t)+4))
	d8 = *(*int32)(unsafe.Add(b, uint32(d7+I<<2)))
	f = d8
l:
	S = *(*int32)(unsafe.Add(b, uint32(f)+4))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bx = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if base.B2i32(am == 0)|base.B2i32(am != bx) != 0 {
		aq = am
		ar = bx
		goto m
	}
	an = S + 1
	ao = 8544523
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if T == 0 {
		aq = T
		ar = ap
		goto m
	}
	by = 1
	if T == ap {
		an = an + by
		ao = ao + by
		goto V
	}
	aq = T
	ar = ap
m:
	if aq-ar == 0 {
		goto W
	}
	bB = 8833996
	m.StepsLeft = a - 1
	bC = Fn23713(m, bB)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bD = Fn23715(m, S, bB, bC)
	b = m.M
	a = m.StepsLeft
	if bD != 0 {
		goto X
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(S+bC))))
	bF = base.B2i32(bE != 46) & base.B2i32(bE != 0)
Y:
	if bF == 0 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(b, uint32(f)+4))
	bO = 8730504
	m.StepsLeft = a - 1
	bP = Fn23713(m, bO)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bQ = Fn23715(m, bN, bO, bP)
	b = m.M
	a = m.StepsLeft
	if bQ != 0 {
		goto aa
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(bN+bP))))
	bS = base.B2i32(bR != 46) & base.B2i32(bR != 0)
ab:
	if bS == 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	do = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 138, do, do)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(b, uint32(f)))
	gF = *(*int32)(unsafe.Add(b, uint32(f)+4))
	gG = *(*int32)(unsafe.Add(b, uint32(f)+8))
	*(*int32)(unsafe.Add(b, uint32(c+180))) = gG
	*(*int32)(unsafe.Add(b, uint32(c+176))) = 8912859
	*(*int32)(unsafe.Add(b, uint32(c)+172)) = gF
	*(*int32)(unsafe.Add(b, uint32(c)+168)) = 8913019
	*(*int32)(unsafe.Add(b, uint32(c)+164)) = gE
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = 8912663
	m.StepsLeft = a - 1
	Fn11748(m, 6, c+160)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
S:
	bw = 22
	goto T
f:
	dp = I + 1
	if t == 0 {
		goto ad
	}
	gI = *(*int32)(unsafe.Add(b, uint32(t)))
	dq = gI
ae:
	if dp < dq {
		I = dp
		goto U
	}
	goto Q
W:
	d9 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	bz = Fn6575(m, d9, 0)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if bz != 0 {
		goto af
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bA = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 110, bA, bA)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(b, uint32(f)))
	ef = *(*int32)(unsafe.Add(b, uint32(f)+4))
	eg = *(*int32)(unsafe.Add(b, uint32(f)+8))
	*(*int32)(unsafe.Add(b, uint32(c+52))) = eg
	*(*int32)(unsafe.Add(b, uint32(c+48))) = 8912859
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = ef
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 8913019
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = ee
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8912663
	m.StepsLeft = a - 1
	Fn11748(m, 6, c+32)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
af:
	*(*int32)(unsafe.Add(b, uint32(u))) = bz
	goto f
X:
	bF = bD
	goto Y
Z:
	ei = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if ei == 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	J = Fn6600(m, 45646392)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if J == 0 {
		goto ai
	}
	ep = *(*int32)(unsafe.Add(b, uint32(u)+4))
	m.StepsLeft = a - 1
	eq = Fn6273(m, ep, J)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto aj
	}
	m.StepsLeft = a - 1
	bI = Fn6571(m, 164)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(J))) = bI
	if bI == 0 {
		goto ak
	}
	m.StepsLeft = a - 1
	as = Fn6432(m, 22)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = as
	if as == 0 {
		goto al
	}
	bL = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	eE = Fn23713(m, bL)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	eF = Fn6427(m, as, bL, eE)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bM = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bM, bM)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
ag:
	m.StepsLeft = a - 1
	ej = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = ej
	goto ah
ai:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bG, bG)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
aj:
	m.StepsLeft = a - 1
	Fn6652(m, J, 45646392)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, bH, bH)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
ak:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bJ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 786691, bJ, bJ)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
al:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bK = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bK, bK)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
aa:
	bS = bQ
	goto ab
ac:
	bT = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if eK != 64 {
		goto am
	}
	m.StepsLeft = a - 1
	v = Fn7788(m, s, bT+1)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if v == 0 {
		goto an
	}
	m.StepsLeft = a - 1
	F = Fn6600(m, 45646392)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if F == 0 {
		goto ao
	}
	m.StepsLeft = a - 1
	bX = Fn6571(m, 165)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(F))) = bX
	if bX == 0 {
		goto ap
	}
	m.StepsLeft = a - 1
	y = Fn6600(m, 45646472)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if y == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = y
	if v == 0 {
		goto ar
	}
	fc = *(*int32)(unsafe.Add(b, uint32(v)))
	b0 = fc
as:
	if 0 < b0 {
		goto at
	}
au:
	bf = *(*int32)(unsafe.Add(b, uint32(y)))
	if bf == 0 {
		goto n
	}
	gl = *(*int32)(unsafe.Add(b, uint32(bf)+4))
	if gl != 0 {
		goto av
	}
aw:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 142, dj, dj)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn6652(m, F, 45646392)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7789(m, s, v)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
am:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bU = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 137, bU, bU)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(b, uint32(f)))
	eP = *(*int32)(unsafe.Add(b, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(b, uint32(f)+8))
	*(*int32)(unsafe.Add(b, uint32(c+148))) = eQ
	*(*int32)(unsafe.Add(b, uint32(c+144))) = 8912859
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = eP
	*(*int32)(unsafe.Add(b, uint32(c)+136)) = 8913019
	*(*int32)(unsafe.Add(b, uint32(c)+132)) = eO
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8912663
	m.StepsLeft = a - 1
	Fn11748(m, 6, c+128)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
an:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bV = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 135, bV, bV)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(b, uint32(f)))
	eX = *(*int32)(unsafe.Add(b, uint32(f)+4))
	eY = *(*int32)(unsafe.Add(b, uint32(f)+8))
	*(*int32)(unsafe.Add(b, uint32(c+84))) = eY
	*(*int32)(unsafe.Add(b, uint32(c+80))) = 8912859
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = eX
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 8913019
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = eW
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8912663
	m.StepsLeft = a - 1
	Fn11748(m, 6, c - -64)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
n:
	m.StepsLeft = a - 1
	Fn7789(m, s, v)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if dk == 0 {
		goto ax
	}
	dm = dk
ay:
	m.StepsLeft = a - 1
	gv = Fn6273(m, dm, F)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6652(m, F, 45646392)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	dn = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, dn, dn)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
ao:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bW = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bW, bW)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto d
ap:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bY = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 786691, bY, bY)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto d
aq:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bZ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, bZ, bZ)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto d
ar:
	b0 = -1
	goto as
at:
	K = 0
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 0
	if base.B2i32(v == at)|base.B2i32(K < at) != 0 {
		w = at
		goto o
	}
	fd = *(*int32)(unsafe.Add(b, uint32(v)))
	if fd <= K {
		w = 0
		goto o
	}
	fe = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ff = *(*int32)(unsafe.Add(b, uint32(fe+K<<2)))
	w = ff
o:
	g = *(*int32)(unsafe.Add(b, uint32(w)+8))
	G = *(*int32)(unsafe.Add(b, uint32(w)+4))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	b1 = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if base.B2i32(au == 0)|base.B2i32(au != b1) != 0 {
		ay = au
		az = b1
		goto p
	}
	av = G + 1
	aw = 8421917
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if U == 0 {
		ay = U
		az = ax
		goto p
	}
	b2 = 1
	if U == ax {
		av = av + b2
		aw = aw + b2
		goto aA
	}
	ay = U
	az = ax
p:
	if ay-az == 0 {
		goto aB
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(aX == 0)|base.B2i32(aX != cW) != 0 {
		a1 = aX
		a2 = cW
		goto q
	}
	aY = G + 1
	aZ = 8579004
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if aa == 0 {
		a1 = aa
		a2 = a0
		goto q
	}
	cX = 1
	if aa == a0 {
		aY = aY + cX
		aZ = aZ + cX
		goto aC
	}
	a1 = aa
	a2 = a0
q:
	if a1-a2 == 0 {
		goto aD
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	c3 = int32(*(*uint8)(unsafe.Add(b, _consts[30])))
	if base.B2i32(a5 == 0)|base.B2i32(a5 != c3) != 0 {
		a9 = a5
		ba = c3
		goto r
	}
	a6 = G + 1
	a7 = 8483936
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if ab == 0 {
		a9 = ab
		ba = a8
		goto r
	}
	c4 = 1
	if ab == a8 {
		a6 = a6 + c4
		a7 = a7 + c4
		goto aE
	}
	a9 = ab
	ba = a8
r:
	if a9-ba == 0 {
		goto aF
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dg = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 138, dg, dg)
	b = m.M
	a = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(b, uint32(w)+4))
	gh = *(*int32)(unsafe.Add(b, uint32(w)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+124)) = gh
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = 8911766
	*(*int32)(unsafe.Add(b, uint32(c)+116)) = gg
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8911815
	m.StepsLeft = a - 1
	Fn11748(m, 4, c+112)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto d
g:
	dh = K + 1
	if v == 0 {
		goto aG
	}
	gk = *(*int32)(unsafe.Add(b, uint32(v)))
	di = gk
aH:
	if dh < di {
		K = dh
		goto az
	}
	goto au
aB:
	k = 26
	q = 0
	r = 1
	b3 = 58
	m.StepsLeft = a - 1
	b4 = Fn23705(m, g, b3)
	b = m.M
	a = m.StepsLeft
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	if fg == b3 {
		goto aI
	}
	aA = q
aJ:
	if aA == 0 {
		h = r
		i = k
		j = q
		goto b
	}
	b5 = aA - g
	if b5 == -1 {
		h = r
		i = k
		j = q
		goto b
	}
	switch b5 - 3 {
	case 0:
		goto aK
	case 1:
		goto aL
	default:
		h = r
		i = k
		j = q
	case 4:
		goto aM
	case 6:
		goto aN
	case 7:
		goto aO
	case 10:
		goto aP
	}
b:
	m.StepsLeft = a - 1
	aV = Fn6432(m, i)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = aV
	if aV == 0 {
		goto aQ
	}
	if h != 0 {
		goto aR
	}
	aW = g + j + 1
aS:
	m.StepsLeft = a - 1
	ft = Fn23713(m, aW)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fu = Fn6427(m, aV, aW, ft)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cV = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, cV, cV)
	b = m.M
	a = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto d
aI:
	aA = b4
	goto aJ
aP:
	cK = 8868121
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cL == 0 {
		goto aT
	}
	aR = g + 1
	Z = cK
	aS = 12
	aT = cL
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cM = 0
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if base.B2i32(aS == cM)|(base.B2i32(aT != cN)|base.B2i32(cN == cM)) != 0 {
		cQ = Z
		cR = aT
		goto aV
	}
	aU = 1
	cO = Z + aU
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if cP != 0 {
		aR = aR + aU
		Z = cO
		aS = aS - aU
		aT = cP
		goto aU
	}
	cQ = cO
	cR = 0
aV:
	cS = cQ
	cT = cR
aW:
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	if cT-fo != 0 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = k
	j = 13
	goto b
aM:
	cA = 8877767
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cB == 0 {
		goto aX
	}
	aN = g + 1
	Y = cA
	aO = 6
	aP = cB
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = 0
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if base.B2i32(aO == cC)|(base.B2i32(aP != cD)|base.B2i32(cD == cC)) != 0 {
		cG = Y
		cH = aP
		goto aZ
	}
	aQ = 1
	cE = Y + aQ
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if cF != 0 {
		aN = aN + aQ
		Y = cE
		aO = aO - aQ
		aP = cF
		goto aY
	}
	cG = cE
	cH = 0
aZ:
	cI = cG
	cJ = cH
a0:
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(cI))))
	if cJ-fn != 0 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = k
	j = 7
	goto b
aN:
	cq = 8868041
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cr == 0 {
		goto a1
	}
	aJ = g + 1
	X = cq
	aK = 8
	aL = cr
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = 0
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if base.B2i32(aK == cs)|(base.B2i32(aL != ct)|base.B2i32(ct == cs)) != 0 {
		cw = X
		cx = aL
		goto a3
	}
	aM = 1
	cu = X + aM
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if cv != 0 {
		aJ = aJ + aM
		X = cu
		aK = aK - aM
		aL = cv
		goto a2
	}
	cw = cu
	cx = 0
a3:
	cy = cw
	cz = cx
a4:
	fm = int32(*(*uint8)(unsafe.Add(b, uint32(cy))))
	if cz-fm != 0 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = 30
	j = 9
	goto b
aK:
	fj = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if fj != 66 {
		h = r
		i = k
		j = q
		goto b
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if fk != 77 {
		h = r
		i = k
		j = q
		goto b
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if fl != 80 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = 30
	j = 3
	goto b
aO:
	cg = 8645881
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ch == 0 {
		goto a5
	}
	aF = g + 1
	W = cg
	aG = 9
	aH = ch
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = 0
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if base.B2i32(aG == ci)|(base.B2i32(aH != cj)|base.B2i32(cj == ci)) != 0 {
		cm = W
		cn = aH
		goto a7
	}
	aI = 1
	ck = W + aI
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if cl != 0 {
		aF = aF + aI
		W = ck
		aG = aG - aI
		aH = cl
		goto a6
	}
	cm = ck
	cn = 0
a7:
	co = cm
	cp = cn
a8:
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(co))))
	if cp-fi != 0 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = 12
	j = 10
	goto b
aL:
	b6 = 8916343
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if b7 == 0 {
		goto a9
	}
	aB = g + 1
	V = b6
	aC = 3
	aD = b7
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = 0
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if base.B2i32(aC == b8)|(base.B2i32(aD != b9)|base.B2i32(b9 == b8)) != 0 {
		cc = V
		cd = aD
		goto bb
	}
	aE = 1
	ca = V + aE
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if cb != 0 {
		aB = aB + aE
		V = ca
		aC = aC - aE
		aD = cb
		goto ba
	}
	cc = ca
	cd = 0
bb:
	ce = cc
	cf = cd
bc:
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(ce))))
	if cf-fh != 0 {
		h = r
		i = k
		j = q
		goto b
	}
	h = 0
	i = 12
	j = 4
	goto b
a9:
	ce = b6
	cf = 0
	goto bc
a5:
	co = cg
	cp = 0
	goto a8
a1:
	cy = cq
	cz = 0
	goto a4
aX:
	cI = cA
	cJ = 0
	goto a0
aT:
	cS = cK
	cT = 0
	goto aW
aQ:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cU = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, cU, cU)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto d
aR:
	aW = g
	goto aS
aD:
	cY = *(*int32)(unsafe.Add(b, uint32(y)))
	if cY == 0 {
		goto bd
	}
	a4 = g
	c0 = cY
be:
	c1 = *(*int32)(unsafe.Add(b, uint32(c0)))
	*(*int32)(unsafe.Add(b, uint32(c1)+4)) = bw
	m.StepsLeft = a - 1
	fE = Fn23713(m, a4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	fF = Fn6427(m, c1, a4, fE)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c2 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, c2, c2)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto d
bd:
	m.StepsLeft = a - 1
	a3 = Fn6600(m, 45646552)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if a3 != 0 {
		*(*int32)(unsafe.Add(b, uint32(y))) = a3
		fD = *(*int32)(unsafe.Add(b, uint32(w)+8))
		a4 = fD
		c0 = a3
		goto be
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, cZ, cZ)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto d
s:
	m.StepsLeft = a - 1
	Fn6276(m, l, 3456)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(b, uint32(y)))
	if c5 != 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	bb = Fn6600(m, 45646552)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if bb == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(b, uint32(y))) = bb
	fO = *(*int32)(unsafe.Add(b, uint32(w)+8))
	c7 = bb
	c8 = fO
bh:
	m.StepsLeft = a - 1
	l = Fn8502(m, c8)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if l != 0 {
		goto bi
	}
bj:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	da = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 141, da, da)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(b, uint32(w)+4))
	fV = *(*int32)(unsafe.Add(b, uint32(w)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = fV
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = 8911766
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = fU
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8911815
	m.StepsLeft = a - 1
	Fn11748(m, 4, c+96)
	b = m.M
	a = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, l, 3456)
	b = m.M
	a = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto d
bk:
	fY = *(*int32)(unsafe.Add(b, uint32(c7)+4))
	if l == 0 {
		goto bl
	}
	fZ = *(*int32)(unsafe.Add(b, uint32(l)))
	db = fZ
bm:
	if db <= 0 {
		goto s
	}
	L = 0
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = 0
	if base.B2i32(l == bc)|base.B2i32(L < bc) != 0 {
		bd = bc
		goto t
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(l)))
	if f0 <= L {
		bd = 0
		goto t
	}
	f1 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	f2 = *(*int32)(unsafe.Add(b, uint32(f1+L<<2)))
	bd = f2
t:
	f3 = *(*int32)(unsafe.Add(b, uint32(bd)+4))
	m.StepsLeft = a - 1
	be = Fn8498(m, f3)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if be == 0 {
		de = 140
		goto bo
	}
	m.StepsLeft = a - 1
	f5 = Fn6273(m, fY, be)
	b = m.M
	a = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 != 0 {
		goto bp
	}
	m.StepsLeft = a - 1
	Fn6430(m, be)
	b = m.M
	a = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	de = 524303
bo:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8485597)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	df = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, de, df, df)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6276(m, l, 3456)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto d
bf:
	c7 = c5
	c8 = g
	goto bh
bg:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577426)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	c6 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, c6, c6)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto d
bi:
	if l == 0 {
		goto bq
	}
	fQ = *(*int32)(unsafe.Add(b, uint32(l)))
	c9 = fQ
br:
	if c9 != 0 {
		goto bk
	}
	goto bj
bq:
	c9 = -1
	goto br
bl:
	db = -1
	goto bm
bp:
	dc = L + 1
	if l == 0 {
		goto bs
	}
	f7 = *(*int32)(unsafe.Add(b, uint32(l)))
	dd = f7
bt:
	if dd <= dc {
		goto s
	}
	L = dc
	goto bn
bs:
	dd = -1
	goto bt
aG:
	di = -1
	goto aH
av:
	gm = *(*int32)(unsafe.Add(b, uint32(bf)))
	if gm != 0 {
		goto n
	}
	goto aw
ax:
	m.StepsLeft = a - 1
	dl = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = dl
	dm = dl
	goto ay
ad:
	dq = -1
	goto ae
R:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8577298)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 139, dr, dr)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	n = c
	o = d
	p = e
	goto c
I:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(b, uint32(x)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+192)) = gR
	m.StepsLeft = a - 1
	Fn11752(m, 34, 110, 8524179, c+192)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	A = c
	B = d
	C = e
	goto e
J:
	m.StepsLeft = a - 1
	Fn6561(m, bg)
	b = m.M
	a = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8613377)
	b = m.M
	a = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, ds, ds)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	A = c
	B = d
	C = e
	goto e
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bN, c, ay, bO, bP, bQ, bR, bS, bT, bU, bV, bW, az, k, bX int32
	var bY, bZ, i, aA, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, aB, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, aC, cv, aD, h, j, cw, cx, Q, R, cy, cz, cA int32
	var d, cB, cC, cD, cE, cF, aE, cG, aF, l, S, T, cH, cI, cJ, t int32
	var cK, cL, aG, cM, cN, cO, cP, cQ, cR, aH, cS, cT, cU, cV, cW, cX int32
	var aI, aJ, cY, aK, aL, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, u, db, aM, dc, aN, dd, U, V, de, df, dg, W, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, aO, dq, aP, n, dr, X, Y, ds, dt, du int32
	var Z, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, aQ, dF, aR, dG, aS int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, aa, dY, dZ, d0, d1, d2, d3, d4, aT, d5, d6, d7, d8, d9, aU int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ab, ej, aV, ek, aW, el, ac int32
	var ad, em, en, eo, ae, ep, eq, er, es, et, aX, eu, aY, ev, ew, o int32
	var ex, af, ag, ey, ez, eA, ah, eB, eC, eD, eE, eF, eG, aZ, eH, a0 int32
	var eI, a1, e, v, a2, eJ, a3, eK, w, eL, eM, x, a4, eN, a5, eO int32
	var y, eP, eQ, z, a6, eR, a7, eS, A, B, a8, eT, a9, eU, C, D int32
	var ba, eV, bb, eW, E, F, bc, eX, bd, eY, G, eZ, e0, H, be, e1 int32
	var bf, e2, I, e3, e4, e5, e6, J, bg, e7, bh, e8, K, e9, fa, fb int32
	var fc, L, bi, fd, bj, fe, N, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var ai, fo, bk, fp, bl, fq, aj, ak, fr, fs, ft, al, fu, fv, fw, fx int32
	var fy, fz, bm, fA, bn, fB, fC, p, fD, am, an, fE, fF, fG, ao, fH int32
	var fI, fJ, fK, fL, fM, fN, bo, fO, bp, fP, bq, ap, br, O, q, aq int32
	var r, bs, fQ, bt, fR, P, fS, fT, fU, fV, fW, bu, bv, ar, fX, fY int32
	var fZ, f0, f1, bw, f2, bx, as, at, f3, f4, f5, au, f6, f7, f8, f9 int32
	var by, ga, bz, s, av, aw, gb, gc, gd, ax, ge, gf, gg, gh, gi, gj int32
	var bA, bB, gk, bC, bD, bE, gl, bF, gm, gn, f int32
	var gp, bG, bH, bI, bJ, gq, bK, gr, gs, gt, bL, gu, bM, gv, gw int64
	g = 0
	bN = m.G0
	c = bN - 400
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay != 0 {
		goto O
	}
P:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < bS {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 9059171
	m.StepsLeft = b - 1
	bV = Fn6354(m, l2, 9050450, c+352)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 0 < bV {
		goto v
	}
	f = g
c:
	m.G0 = c + 400
	m.StepsLeft = b
	return f
O:
	m.StepsLeft = b - 1
	bO = Fn6634(m, c+384, ay)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 1 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l3
	gp = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 9059171
	m.StepsLeft = b - 1
	bQ = Fn6354(m, l2, 9050929, c+368)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ <= 0 {
		f = g
		goto c
	}
	goto P
a:
	m.StepsLeft = b
	return 0
v:
	az = l3 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	switch bX {
	case 0:
		goto R
	case 1:
		goto S
	default:
		f = g
		goto c
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 9059171
	m.StepsLeft = b - 1
	bT = Fn6354(m, l2, 9050431, c+336)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if 0 < bT {
		goto v
	}
	f = g
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 9059171
	m.StepsLeft = b - 1
	ct = Fn6354(m, l2, 9050639, c+320)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct <= 0 {
		f = g
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aC == 0 {
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cv
U:
	if 0 < aD {
		goto V
	}
W:
	m.StepsLeft = b - 1
	gm = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	f = gm
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9059171
	m.StepsLeft = b - 1
	bY = Fn6354(m, l2, 9016961, c+16)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY <= 0 {
		f = g
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b0 != 0 {
		goto X
	}
	if aA != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cp = Fn6342(m, l2, 8977296)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp <= 0 {
		f = g
		goto c
	}
i:
	m.StepsLeft = b - 1
	cr = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	f = cr
	goto c
X:
	if aA != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cb = Fn6342(m, l2, 9012272)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		f = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ce = Fn7107(m, l2, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		f = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	m.StepsLeft = b - 1
	ci = Fn6354(m, l2, 8511424, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 < ci {
		goto i
	}
	f = g
	goto c
Z:
	m.StepsLeft = b - 1
	b1 = Fn6342(m, l2, 9012791)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		f = g
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	b4 = Fn7107(m, l2, b3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	b6 = Fn6342(m, l2, 9013893)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		f = g
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	b9 = Fn7107(m, l2, b8)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto i
	}
	f = g
	goto c
Y:
	m.StepsLeft = b - 1
	ck = Fn6342(m, l2, 9012957)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		f = g
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	cn = Fn7107(m, l2, cm)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto i
	}
	f = g
	goto c
T:
	aD = -1
	goto U
V:
	h = l3 + 12
	j = g
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cw = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		f = 0
		goto c
	}
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = 0
	if base.B2i32(Q == R)|base.B2i32(j < R) != 0 {
		d = R
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cy <= j {
		d = 0
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+j<<2)))
	d = cA
w:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 9059171
	m.StepsLeft = b - 1
	cB = Fn6354(m, l2, 9050528, c+304)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB <= 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if cD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 9059171
	m.StepsLeft = b - 1
	cE = Fn6354(m, l2, 9050226, c+288)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE <= 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cG
ad:
	if aF <= 0 {
		goto x
	}
	l = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 0
	if base.B2i32(S == T)|base.B2i32(l < T) != 0 {
		t = T
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if cH <= l {
		t = 0
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+l<<2)))
	t = cJ
y:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 9059171
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l3 + 16
	m.StepsLeft = b - 1
	cK = Fn6354(m, l2, 8511513, c+272)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if aG != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cO = Fn6342(m, l2, 8956890)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		goto b
	}
ag:
	m.StepsLeft = b - 1
	cQ = Fn6342(m, l2, 9017678)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aH != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cU = Fn6342(m, l2, 8913675)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		goto b
	}
ai:
	m.StepsLeft = b - 1
	cW = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto b
	}
	aI = l + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		goto aj
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cY
ak:
	if aI < aK {
		l = aI
		goto ae
	}
x:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL != 0 {
		goto al
	}
am:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto an
	}
ao:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fl != 0 {
		goto ap
	}
aq:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fZ == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9059171
	m.StepsLeft = b - 1
	f0 = Fn6354(m, l2, 9016012, c - -64)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 <= 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bw == 0 {
		goto ar
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = f2
as:
	if bx <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = 0
	if base.B2i32(as == at)|0 != 0 {
		au = at
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if f3 <= at {
		au = 0
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+0)))
	au = f5
z:
	m.StepsLeft = b - 1
	f6 = Fn6634(m, c+392, au)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gv
	m.StepsLeft = b - 1
	f8 = Fn6354(m, l2, 8739996, c+48)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 <= 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if by == 0 {
		goto at
	}
	ga = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = ga
au:
	if bz < 2 {
		goto j
	}
	s = 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = 0
	if base.B2i32(av == aw)|base.B2i32(s < aw) != 0 {
		ax = aw
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if gb <= s {
		ax = 0
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+s<<2)))
	ax = gd
A:
	m.StepsLeft = b - 1
	ge = Fn6634(m, c+392, ax)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	gg = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg == 0 {
		goto b
	}
	gw = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gw
	m.StepsLeft = b - 1
	gi = Fn6354(m, l2, 8739996, c+32)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi <= 0 {
		goto b
	}
	bA = s + 1
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bB == 0 {
		goto aw
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = gk
ax:
	if bA < bC {
		s = bA
		goto av
	}
j:
	bD = j + 1
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bE == 0 {
		goto ay
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = gl
az:
	if bD < bF {
		j = bD
		goto aa
	}
	goto W
b:
	f = 0
	goto c
ac:
	aF = -1
	goto ad
af:
	m.StepsLeft = b - 1
	cM = Fn7760(m, aG, l2)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		goto ag
	}
	goto b
ah:
	m.StepsLeft = b - 1
	cS = Fn7760(m, aH, l2)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto ai
	}
	goto b
aj:
	aK = -1
	goto ak
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cZ == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 9059171
	m.StepsLeft = b - 1
	c9 = Fn6354(m, l2, 9016002, c+256)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 <= 0 {
		goto b
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	switch db {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		goto b
	}
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 != 0 {
		goto aE
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c3 != 0 {
		goto aF
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c6 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 9059171
	m.StepsLeft = b - 1
	c7 = Fn6354(m, l2, 9016485, c+208)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if 0 < c7 {
		goto h
	}
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 9059171
	m.StepsLeft = b - 1
	c1 = Fn6354(m, l2, 9016761, c+240)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if 0 < c1 {
		goto h
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 9059171
	m.StepsLeft = b - 1
	c4 = Fn6354(m, l2, 9016795, c+224)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 < c4 {
		goto h
	}
	goto b
e:
	m.StepsLeft = b - 1
	d8 = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto b
	}
	goto am
aD:
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	switch dL {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		goto b
	}
aC:
	dH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	dI = Fn7761(m, l2, dH)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto e
	}
	goto b
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aM == 0 {
		goto aL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dc
aM:
	if aN <= 0 {
		goto e
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	V = 0
	if base.B2i32(U == V)|0 != 0 {
		W = V
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if de <= V {
		W = 0
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+0)))
	W = dg
B:
	m.StepsLeft = b - 1
	dh = Fn6634(m, c+392, W)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+392))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dj != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = bG
	m.StepsLeft = b - 1
	dn = Fn6354(m, l2, 8740058, c+192)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn <= 0 {
		goto b
	}
aO:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if aO == 0 {
		goto aP
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = dq
aQ:
	if aP < 2 {
		goto e
	}
	n = 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	Y = 0
	if base.B2i32(X == Y)|base.B2i32(n < Y) != 0 {
		Z = Y
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if ds <= n {
		Z = 0
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt+n<<2)))
	Z = du
C:
	m.StepsLeft = b - 1
	dv = Fn6634(m, c+392, Z)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dx = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+392))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dz != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = bI
	m.StepsLeft = b - 1
	dD = Fn6354(m, l2, 8740058, c+176)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD <= 0 {
		goto b
	}
aT:
	aQ = n + 1
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if aR == 0 {
		goto aU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = dG
aV:
	if aQ < aS {
		n = aQ
		goto aR
	}
	goto e
aL:
	aN = -1
	goto aM
aN:
	bH = bG - 1
	if 6 < uint64(bH) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH)<<2)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	dl = Fn6342(m, l2, dk)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		goto aO
	}
	goto b
aP:
	aP = -1
	goto aQ
aS:
	bJ = bI - 1
	if 6 < uint64(bJ) {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	dB = Fn6342(m, l2, dA)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		goto aT
	}
	goto b
aU:
	aS = -1
	goto aV
f:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch dY {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		goto b
	}
aK:
	m.StepsLeft = b - 1
	dU = Fn6342(m, l2, 9015033)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		goto b
	}
	goto f
aJ:
	m.StepsLeft = b - 1
	dS = Fn6342(m, l2, 9015025)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto f
	}
	goto b
aI:
	m.StepsLeft = b - 1
	dQ = Fn6342(m, l2, 9015439)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto f
	}
	goto b
aH:
	m.StepsLeft = b - 1
	dO = Fn6342(m, l2, 9015446)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		goto f
	}
	goto b
aG:
	m.StepsLeft = b - 1
	dM = Fn6342(m, l2, 9014311)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto f
	}
	goto b
aX:
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	d6 = Fn7761(m, l2, d5)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		goto b
	}
	goto e
aW:
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	d0 = Fn6634(m, c+392, dZ)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 == 0 {
		goto b
	}
	gq = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bK = gq - 1
	if uint64(bK) <= 6 {
		goto aY
	}
	aT = 0
aZ:
	if aT != 0 {
		goto e
	}
	goto b
aY:
	d2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	d3 = Fn6342(m, l2, d2)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aT = d3
	goto aZ
an:
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ea == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 9059171
	m.StepsLeft = b - 1
	eh = Fn6354(m, l2, 9016047, c+160)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh <= 0 {
		goto b
	}
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch ej {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto b
	}
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eb != 0 {
		goto a4
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ee == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 9059171
	m.StepsLeft = b - 1
	ef = Fn6354(m, l2, 9016507, c+128)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if 0 < ef {
		goto k
	}
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 9059171
	m.StepsLeft = b - 1
	ec = Fn6354(m, l2, 9016818, c+144)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if 0 < ec {
		goto k
	}
	goto b
d:
	m.StepsLeft = b - 1
	fj = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		goto b
	}
	goto ao
a3:
	e = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = 0
	if base.B2i32(e == v)|0 != 0 {
		w = v
		goto l
	}
	a2 = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if eJ <= a2 {
		w = v
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 0 {
		w = v
		goto l
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2))))
	w = int32(uint32(eK)>>7) & 1
l:
	if w != 0 {
		goto a5
	}
	z = 0
	if base.B2i32(e == z)|0 != 0 {
		A = z
		goto m
	}
	a6 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if eR <= a6 {
		A = z
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 == 0 {
		A = z
		goto m
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a6))))
	A = int32(uint32(eS)>>6) & 1
m:
	if A != 0 {
		goto D
	}
	B = 0
	if base.B2i32(e == B)|0 != 0 {
		C = B
		goto n
	}
	a8 = 0
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if eT <= a8 {
		C = B
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a9 == 0 {
		C = B
		goto n
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+a8))))
	C = int32(uint32(eU)>>5) & 1
n:
	if C != 0 {
		goto E
	}
	D = 0
	if base.B2i32(e == D)|0 != 0 {
		E = D
		goto o
	}
	ba = 0
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if eV <= ba {
		E = D
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bb == 0 {
		E = D
		goto o
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb+ba))))
	E = int32(uint32(eW)>>4) & 1
o:
	if E != 0 {
		goto F
	}
	F = 0
	if base.B2i32(e == F)|0 != 0 {
		G = F
		goto p
	}
	bc = 0
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if eX <= bc {
		G = F
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bd == 0 {
		G = F
		goto p
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bd+bc))))
	G = int32(uint32(eY)>>3) & 1
p:
	if G == 0 {
		goto d
	}
a6:
	m.StepsLeft = b - 1
	fh = Fn6342(m, l2, 8620775)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto b
	}
	goto d
a7:
	o = 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ag = 0
	if base.B2i32(af == ag)|base.B2i32(o < ag) != 0 {
		ah = ag
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(af)))
	if ey <= o {
		ah = 0
		goto G
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+o<<2)))
	ah = eA
G:
	m.StepsLeft = b - 1
	eB = Fn6634(m, c+392, ah)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eD = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gs
	m.StepsLeft = b - 1
	eF = Fn6354(m, l2, 8740058, c+96)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto b
	}
	aZ = o + 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if a0 == 0 {
		goto a9
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = eI
ba:
	if aZ < a1 {
		o = aZ
		goto a8
	}
	goto d
a1:
	m.StepsLeft = b - 1
	ev = Fn6342(m, l2, 8859081)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev != 0 {
		goto d
	}
	goto b
a2:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aV == 0 {
		goto bb
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ek
bc:
	if aW <= 0 {
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(el)+4))
	ad = 0
	if base.B2i32(ac == ad)|0 != 0 {
		ae = ad
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if em <= ad {
		ae = 0
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en+0)))
	ae = eo
H:
	m.StepsLeft = b - 1
	ep = Fn6634(m, c+392, ae)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	gr = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = gr
	m.StepsLeft = b - 1
	er = Fn6354(m, l2, 8740058, c+112)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if aX == 0 {
		goto bd
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = eu
be:
	if aY < 2 {
		goto d
	}
	goto a7
bb:
	aW = -1
	goto bc
bd:
	aY = -1
	goto be
a9:
	a1 = -1
	goto ba
I:
	L = 0
	if base.B2i32(e == L)|0 != 0 {
		N = L
		goto q
	}
	bi = 0
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	if fd <= bi {
		N = L
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj == 0 {
		N = L
		goto q
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bi))))
	N = int32(uint32(fe)>>3) & 1
q:
	if N == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ff = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto b
	}
	goto a6
F:
	m.StepsLeft = b - 1
	fb = Fn6342(m, l2, 8629341)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb == 0 {
		goto b
	}
	goto I
J:
	J = 0
	if base.B2i32(e == J)|0 != 0 {
		K = J
		goto r
	}
	bg = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e7 <= bg {
		K = J
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bh == 0 {
		K = J
		goto r
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bg))))
	K = int32(uint32(e8)>>4) & 1
r:
	if K == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	e9 = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 0 {
		goto b
	}
	goto F
E:
	m.StepsLeft = b - 1
	e5 = Fn6342(m, l2, 8733999)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		goto b
	}
	goto J
K:
	H = 0
	if base.B2i32(e == H)|0 != 0 {
		I = H
		goto s
	}
	be = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e1 <= be {
		I = H
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bf == 0 {
		I = H
		goto s
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+be))))
	I = int32(uint32(e2)>>5) & 1
s:
	if I == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	e3 = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		goto b
	}
	goto E
D:
	m.StepsLeft = b - 1
	eZ = Fn6342(m, l2, 8738439)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		goto b
	}
	goto K
a5:
	m.StepsLeft = b - 1
	eL = Fn6342(m, l2, 8423020)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		goto b
	}
	x = 0
	if base.B2i32(e == x)|0 != 0 {
		y = x
		goto t
	}
	a4 = 0
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if eN <= a4 {
		y = x
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == 0 {
		y = x
		goto t
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a5+a4))))
	y = int32(uint32(eO)>>6) & 1
t:
	if y == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	eP = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		goto b
	}
	goto D
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 9059171
	m.StepsLeft = b - 1
	fm = Fn6354(m, l2, 9016058, c+80)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm <= 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	switch fo {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	default:
		goto b
	}
g:
	m.StepsLeft = b - 1
	fX = Fn6342(m, l2, 9059145)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX == 0 {
		goto b
	}
	goto aq
bh:
	ap = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	br = 0
	O = br
	q = br
	aq = 45655024
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(ap == r)|base.B2i32(q < r) != 0 {
		P = r
		goto u
	}
	bs = int32(uint32(q) >> 3)
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if fQ <= bs {
		P = r
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bt == 0 {
		P = r
		goto u
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bt+bs))))
	P = int32(uint32(fR)>>(uint((q^-1)&7)%32)) & 1
u:
	if P != 0 {
		goto bj
	}
	bu = O
bk:
	bv = q + 1
	if bv != 12 {
		O = bu
		q = bv
		aq = aq + 4
		goto bi
	}
	ar = 1
L:
	if ar == 0 {
		goto b
	}
	goto g
bl:
	p = 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	an = 0
	if base.B2i32(am == an)|base.B2i32(p < an) != 0 {
		ao = an
		goto M
	}
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if fE <= p {
		ao = 0
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+p<<2)))
	ao = fG
M:
	m.StepsLeft = b - 1
	fH = Fn6634(m, c+392, ao)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fJ = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bM = gu - 1
	if 11 < uint64(bM) {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM)<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	fM = Fn6342(m, l2, fL)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto b
	}
	bo = p + 1
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if bp == 0 {
		goto bn
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = fP
bo:
	if bo < bq {
		p = bo
		goto bm
	}
	goto g
bf:
	m.StepsLeft = b - 1
	fB = Fn6342(m, l2, 8859081)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB != 0 {
		goto g
	}
	goto b
bg:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bk == 0 {
		goto bp
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = fp
bq:
	if bl <= 0 {
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	ak = 0
	if base.B2i32(aj == ak)|0 != 0 {
		al = ak
		goto N
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fr <= ak {
		al = 0
		goto N
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+0)))
	al = ft
N:
	m.StepsLeft = b - 1
	fu = Fn6634(m, c+392, al)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu == 0 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(c)+392))
	bL = gt - 1
	if 11 < uint64(bL) {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[32])))
	m.StepsLeft = b - 1
	fx = Fn6342(m, l2, fw)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if bm == 0 {
		goto br
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = fA
bs:
	if bn < 2 {
		goto g
	}
	goto bl
bp:
	bl = -1
	goto bq
br:
	bn = -1
	goto bs
bn:
	bq = -1
	goto bo
bt:
	ar = 0
	goto L
bj:
	if O <= 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fS = Fn6342(m, l2, 9017866)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS == 0 {
		ar = 0
		goto L
	}
bu:
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	fV = Fn6342(m, l2, fU)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		goto bt
	}
	bu = O + 1
	goto bk
ar:
	bx = -1
	goto as
at:
	bz = -1
	goto au
aw:
	bC = -1
	goto ax
ay:
	bF = -1
	goto az
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, hW, Z, ds, dt, hX, hY, du, hZ, h0, bn, bo, bp, h1, dv, h2 int32
	var bq, an, dw, dx, dy, br, dz, dA, bs, bt, dB, dC, bu, bv, dD, bw int32
	var bx, dE, by, bz, dF, dG, dH, dI, dJ, dK, dL, dM, h3, bA, dN, dO int32
	var bB, dP, bC, bD, dQ, bE, bF, dR, bG, bH, dS, dT, bI, dU, dV, h4 int32
	var dW, h5, dX, h6, dY, h7, dZ, h8, d0, h9, d1, ia, d2, ib, d3, ic int32
	var d4, id, d5, ie, d6, ig, d7, ih, d8, ii, d9, ij, ea, ik, eb, il int32
	var ec, im, in, ed, ee, io, ip, iq, ef, ir, c, is, ao, it, iu, iv int32
	var B, C, iw, ix, eg, iy, iz, iA, eh, iB, iC, ei, iD, iE, ap, iF int32
	var K, iG, H, iH, iI, iJ, ej, ek, iK, bJ, iL, el, iM, em, en, bK int32
	var iN, eo, iO, iP, iQ, iR, iS, iT, iU, ep, iV, iW, iX, eq, iY, er int32
	var iZ, i0, i1, i2, v, i3, i4, i5, i6, i7, i8, i9, es, ja, et, bL int32
	var jb, aq, bM, ar, bN, eu, bO, ev, jc, jd, bP, bQ, ew, bR, je, jf int32
	var bS, jg, jh, ex, ey, bT, aa, ab, ez, eA, bU, as, ji, at, eB, au int32
	var eC, eD, jj, eE, jk, eF, eG, av, bV, eH, jl, jm, D, jn, w, jo int32
	var eI, jp, eJ, bW, jq, aw, bX, ax, bY, eK, bZ, eL, jr, js, b0, b1 int32
	var eM, b2, jt, ju, b3, jv, jw, eN, eO, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, eP, eQ, b4, ay, jI, az, eR, aA, eS, eT, jJ, eU int32
	var jK, eV, eW, aB, b5, eX, jL, eY, b6, jM, aC, b7, aD, b8, eZ, b9 int32
	var e0, jN, jO, ca, cb, e1, cc, jP, jQ, cd, jR, jS, e2, e3, jT, jU int32
	var e4, jV, e5, jW, e6, ce, jX, aE, cf, aF, cg, e7, ch, e8, jY, jZ int32
	var ci, cj, e9, ck, j0, j1, cl, j2, j3, fa, fb, cm, aG, cn, co, j4 int32
	var fc, j5, cp, j6, fd, j7, fe, j8, j9, ff, ka, fg, kb, kc, kd, fh int32
	var ke, kf, fi, fj, cq, kg, fk, kh, fl, ki, r, kj, t, k, p, kk int32
	var f, kl, km, e, kn, ko, L, kp, I, kq, x, kr, fm, N, ac, fn int32
	var O, P, fo, cr, cs, ct, cu, fp, fq, fr, ks, kt, fs, ku, ft, cv int32
	var kv, cw, kw, kx, fu, ky, E, fv, cx, kz, cy, kA, F, fw, cz, kB int32
	var cA, kC, aH, kD, fx, kE, fy, y, kF, cB, kG, fz, kH, fA, kI, fB int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, aI, kS, kT, fC, s, fD, kU int32
	var kV, kW, fE, z, o, fF, cC, fG, cD, cE, kX, kY, kZ, aJ, cF, aK int32
	var q, k0, cG, cH, cI, cJ, cK, fH, n, fI, cL, k1, k2, Q, ad, aL int32
	var fJ, ae, cM, cN, k3, k4, k5, cO, cP, af, fK, fL, cQ, aM, k6, aN int32
	var fM, aO, fN, fO, k7, fP, k8, fQ, fR, aP, cR, fS, aQ, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, cS, ly, fT, lz, fU, lA, lB, lC, lD, fV int32
	var lE, lF, aR, lG, lH, fW, lI, fX, fY, lJ, aS, fZ, cT, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, lT, lU, cU, lV, lW, f0, lX, lY, f1, f2 int32
	var f3, f4, f5, l, f6, f7, f8, ag, ah, f9, ga, cV, aT, lZ, aU, gb int32
	var aV, gc, gd, l5, ge, l6, gf, gg, aW, cW, l7, l8, R, cX, gh, gi int32
	var l9, gj, ma, gk, cY, mb, mc, md, me, mf, mg, mh, mi, mj, mk, gl int32
	var gm, ai, cZ, ml, mm, mn, aj, mo, mp, mq, mr, ms, mt, mu, gn, mv int32
	var mw, mx, my, mz, mA, mB, J, c0, gp, gq, mC, gr, mD, gs, c1, mE int32
	var S, c2, gt, gu, mF, gv, mG, gw, c3, mH, T, c4, gx, gy, mI, gz int32
	var mJ, gA, c5, U, c6, gB, gC, mK, gD, mL, gE, c7, V, c8, gF, gG int32
	var mM, gH, mN, gI, c9, gJ, gK, ak, da, mO, mP, mQ, al, W, db, gL int32
	var gM, mR, gN, mS, gO, aX, mT, mU, mV, mW, X, dc, gP, gQ, mX, gR int32
	var mY, gS, aY, mZ, m0, m1, m2, gT, Y, dd, gU, gV, m3, gW, m4, gX int32
	var aZ, m5, m6, m7, m8, gY, gZ, m9, g, d, h, i, j, na, nb, nc int32
	var nd, g0, ne, g1, nf, g2, g3, ng, g4, de, nh, a0, df, a1, dg, g5 int32
	var dh, g6, ni, nj, di, dj, g7, dk, nk, nl, dl, nm, nn, g8, g9, no int32
	var np, ha, nq, hb, nr, A int32
	var hc, dm, dn, a2, hd, he, a3, hf, hg, a4, hh, hi, a5, hj, hk, a6 int64
	var hl, hm, a7, hn, ho, a8, hp, hq, a9, hr, hs, ba, ht, hu, bb, hv int64
	var hw, bc, hx, hy, bd, hz, hA, be, hB, hC, bf, hD, hE, bg, hF, hG int64
	var bh, hH, hI, bi, hJ, hK, do, hL, G, dp, am, hM, hN, hO, bj, dq int64
	var hP, hQ, hR, bk, hS, bl, hT, hU, bm, hV, dr, ns, nt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik
	_, _, _, _, _, _, _, _ = il, im, in, kS, ld, ll, mU, ns
	u = 0
	hW = m.G0
	Z = hW - 32
	m.G0 = Z
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if dt != 0 {
		goto av
	}
	du = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	if du != 0 {
		goto aw
	}
	if base.B2i32(l2 != 2)|base.B2i32(l1 < 2048) == 0 {
		goto ax
	}
	if l1 <= 511 {
		goto ay
	}
	if l3 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ff = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ff, 8601406)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	fg = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 101, fg, fg)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	A = ff
c:
	m.G0 = Z + 32
	m.StepsLeft = b
	return A
av:
	m.StepsLeft = b - 1
	hX = m.T0[dt].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY == 0 {
		A = hX
		goto c
	}
a:
	m.StepsLeft = b
	return 0
aw:
	if l2 != 2 {
		A = 0
		goto c
	}
	m.StepsLeft = b - 1
	hZ = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	A = hZ
	goto c
o:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	ha = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ha, 8601406)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	hb = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 178, hb, hb)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	A = ha
	goto c
aA:
	m.StepsLeft = b - 1
	r = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if r == 0 {
		goto aB
	}
	t = -1
	k = 1
	m.StepsLeft = b - 1
	p = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	f = Fn6265(m, 0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	e = Fn6440(m, km)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if e == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6445(m, e)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn6447(m, e)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6447(m, e)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn6447(m, e)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if x == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fm = l2 & 3
	N = base.I32_div_u_s(l1, l2)
	ac = l1 - N*l2
	fn = 0
	if 4 <= uint32(l2) {
		goto aD
	}
	cs = fn
aE:
	ct = cs
	cu = Z + cs<<2
	fp = fm
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = N + base.B2i32(ct < ac)
	fq = 1
	fr = fp - fq
	if fr != 0 {
		ct = ct + fq
		cu = cu + 4
		fp = fr
		goto aF
	}
aG:
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ks + 1
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if kt == 0 {
		goto aH
	}
aI:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ft != 0 {
		cw = ft
		goto q
	}
	m.StepsLeft = b - 1
	cv = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cv
	if cv != 0 {
		cw = cv
		goto q
	}
	g = t
	d = e
	h = r
	i = f
	j = k
b:
	m.StepsLeft = b - 1
	Fn6261(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6261(m, p)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6261(m, i)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if j != 0 {
		goto aJ
	}
	g2 = g
aK:
	if d != 0 {
		goto aL
	}
r:
	m.StepsLeft = b - 1
	Fn6444(m, d)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	A = g2
	goto c
s:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fk = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, fk, 8601406)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fl = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 165, fl, fl)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	A = fk
	goto c
t:
	if l1 < 1024 {
		goto aM
	}
	if uint32(l1) < 4096 {
		goto aN
	}
	if uint32(l1) < 8192 {
		goto aO
	}
	fj = 5
aP:
	cq = fj
u:
	if l2 <= cq {
		goto aA
	}
	goto s
az:
	m.StepsLeft = b - 1
	ke = Fn6542(m, l3)
	a = m.M
	b = m.StepsLeft
	if ke == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	kf = Fn6528(m, l3, 45600040)
	a = m.M
	b = m.StepsLeft
	fi = base.B2i32(0 < kf)
aR:
	if fi == 0 {
		goto o
	}
	if l2 < 2 {
		goto s
	}
	goto t
aS:
	m.StepsLeft = b - 1
	kc = Fn6542(m, l3)
	a = m.M
	b = m.StepsLeft
	if kc == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	kd = Fn6528(m, l3, 45600040)
	a = m.M
	b = m.StepsLeft
	fh = base.B2i32(0 < kd)
aU:
	if fh != 0 {
		goto t
	}
	goto o
ax:
	if l3 != 0 {
		goto aV
	}
aW:
	if l1 <= 6143 {
		goto aX
	}
	if l1 <= 8191 {
		goto aY
	}
	if l1 == 8192 {
		goto d
	}
	if l1 != 15360 {
		goto g
	}
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ee = Fn11564(m, ed, 5)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if ee != 0 {
		goto aZ
	}
	ef = 0
a0:
	if ef == 0 {
		cp = u
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn6440(m, ir)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	if c == 0 {
		cp = u
		goto v
	}
	if l3 != 0 {
		B = l3
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if ao == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	iu = Fn6518(m, ao, 65537)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if iu != 0 {
		B = ao
		goto h
	}
	cn = ao
	co = u
w:
	m.StepsLeft = b - 1
	Fn6511(m, cn)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fc = co
a2:
	m.StepsLeft = b - 1
	Fn6444(m, c)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	cp = fc
v:
	A = cp
	goto c
aV:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bp = bo - 1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if h1&4 != 0 {
		goto a3
	}
	if bo == 0 {
		goto a4
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = *(*int32)(unsafe.Add(a, uint32(h3+bp<<2)))
	dN = 0
	dO = 16
	bB = int32(uint32(bA) >> (uint(dO) % 32))
	if bB != 0 {
		goto a5
	}
	dP = dN
a6:
	if bB != 0 {
		goto a7
	}
	bC = bA
a8:
	bD = int32(uint32(bC) >> 8)
	if bD != 0 {
		goto a9
	}
	dQ = 0
ba:
	if bD != 0 {
		goto bb
	}
	bE = bC
bc:
	bF = int32(uint32(bE) >> 4)
	if bF != 0 {
		goto bd
	}
	dR = 0
be:
	if bF != 0 {
		goto bf
	}
	bG = bE
bg:
	bH = int32(uint32(bG) >> 2)
	if bH != 0 {
		goto bh
	}
	dS = 0
bi:
	if bH != 0 {
		goto bj
	}
	dT = bG
bk:
	bI = bp<<5 | base.B2i32(bA != dN) | dP | dQ | dR | dS + base.B2i32(1 < uint32(dT))
x:
	if bI < 17 {
		goto aS
	}
	goto aW
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < dv {
		goto bl
	}
	dL = bn
bm:
	if bo != 0 {
		goto bn
	}
	dM = 0
bo:
	bI = dM
	goto x
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bq = h2
	an = bp
	dw = bn
	dx = dv
	dy = bn
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an != 0 {
		goto bq
	}
	br = -1
br:
	dz = 0
	dA = 16
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = int32(uint32(bs) >> (uint(dA) % 32))
	if bt != 0 {
		goto bs
	}
	dB = dz
bt:
	dC = 0
	if bt != 0 {
		goto bu
	}
	bu = bs
bv:
	bv = int32(uint32(bu) >> 8)
	if bv != 0 {
		goto bw
	}
	dD = dC
bx:
	if bv != 0 {
		goto by
	}
	bw = bu
bz:
	bx = int32(uint32(bw) >> 4)
	if bx != 0 {
		goto bA
	}
	dE = 0
bB:
	if bx != 0 {
		goto bC
	}
	by = bw
bD:
	bz = int32(uint32(by) >> 2)
	if bz != 0 {
		goto bE
	}
	dF = 0
bF:
	if bz != 0 {
		goto bG
	}
	dG = by
bH:
	if an != 0 {
		goto bI
	}
	dH = dB | base.B2i32(bs != dC) | dD | dE | dF + base.B2i32(1 < uint32(dG))
bJ:
	dI = (br^-1)&32 + dw + dH
	dJ = 1
	dK = dx - dJ
	if dK != 0 {
		bq = bq + 4
		an = an - dJ
		dw = dI
		dx = dK
		dy = br
		goto bp
	}
	dL = dI
	goto bm
bq:
	br = dy
	goto br
bs:
	dB = dA
	goto bt
bu:
	bu = bt
	goto bv
bw:
	dD = 8
	goto bx
by:
	bw = bv
	goto bz
bA:
	dE = 4
	goto bB
bC:
	by = bx
	goto bD
bE:
	dF = 2
	goto bF
bG:
	dG = bz
	goto bH
bI:
	dH = dz
	goto bJ
bn:
	dM = dL
	goto bo
a4:
	bI = 0
	goto x
a5:
	dP = dO
	goto a6
a7:
	bC = bB
	goto a8
a9:
	dQ = 8
	goto ba
bb:
	bE = bD
	goto bc
bd:
	dR = 4
	goto be
bf:
	bG = bF
	goto bg
bh:
	dS = 2
	goto bi
bj:
	dT = bH
	goto bk
g:
	if 687736 < l1 {
		goto d
	}
	if l1 < 8 {
		goto d
	}
	hc = base.I64_extend_i32_u(l1) * 181704
	dm = hc
	dU = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = dU + 262144
	dn = int64(uint64(dm) >> 1)
	if 1048575 < uint64(dm) {
		dm = dn
		dU = dV
		goto bK
	}
	a2 = dn * dn
	h4 = base.B2i32(137438953471 < uint64(a2))
	if 137438953471 < uint64(a2) {
		goto bL
	}
	dW = 0
bM:
	if 137438953471 < uint64(a2) {
		goto bN
	}
	hd = 18
bO:
	he = int64(uint64(a2) >> (uint(hd) % 64))
	a3 = he * he
	h5 = base.B2i32(137438953471 < uint64(a3))
	if 137438953471 < uint64(a3) {
		goto bP
	}
	dX = 0
bQ:
	if 137438953471 < uint64(a3) {
		goto bR
	}
	hf = 18
bS:
	hg = int64(uint64(a3) >> (uint(hf) % 64))
	a4 = hg * hg
	h6 = base.B2i32(137438953471 < uint64(a4))
	if 137438953471 < uint64(a4) {
		goto bT
	}
	dY = 0
bU:
	if 137438953471 < uint64(a4) {
		goto bV
	}
	hh = 18
bW:
	hi = int64(uint64(a4) >> (uint(hh) % 64))
	a5 = hi * hi
	h7 = base.B2i32(137438953471 < uint64(a5))
	if 137438953471 < uint64(a5) {
		goto bX
	}
	dZ = 0
bY:
	if 137438953471 < uint64(a5) {
		goto bZ
	}
	hj = 18
b0:
	hk = int64(uint64(a5) >> (uint(hj) % 64))
	a6 = hk * hk
	h8 = base.B2i32(137438953471 < uint64(a6))
	if 137438953471 < uint64(a6) {
		goto b1
	}
	d0 = 0
b2:
	if 137438953471 < uint64(a6) {
		goto b3
	}
	hl = 18
b4:
	hm = int64(uint64(a6) >> (uint(hl) % 64))
	a7 = hm * hm
	h9 = base.B2i32(137438953471 < uint64(a7))
	if 137438953471 < uint64(a7) {
		goto b5
	}
	d1 = 0
b6:
	if 137438953471 < uint64(a7) {
		goto b7
	}
	hn = 18
b8:
	ho = int64(uint64(a7) >> (uint(hn) % 64))
	a8 = ho * ho
	ia = base.B2i32(137438953471 < uint64(a8))
	if 137438953471 < uint64(a8) {
		goto b9
	}
	d2 = 0
ca:
	if 137438953471 < uint64(a8) {
		goto cb
	}
	hp = 18
cc:
	hq = int64(uint64(a8) >> (uint(hp) % 64))
	a9 = hq * hq
	ib = base.B2i32(137438953471 < uint64(a9))
	if 137438953471 < uint64(a9) {
		goto cd
	}
	d3 = 0
ce:
	if 137438953471 < uint64(a9) {
		goto cf
	}
	hr = 18
cg:
	hs = int64(uint64(a9) >> (uint(hr) % 64))
	ba = hs * hs
	ic = base.B2i32(137438953471 < uint64(ba))
	if 137438953471 < uint64(ba) {
		goto ch
	}
	d4 = 0
ci:
	if 137438953471 < uint64(ba) {
		goto cj
	}
	ht = 18
ck:
	hu = int64(uint64(ba) >> (uint(ht) % 64))
	bb = hu * hu
	id = base.B2i32(137438953471 < uint64(bb))
	if 137438953471 < uint64(bb) {
		goto cl
	}
	d5 = 0
cm:
	if 137438953471 < uint64(bb) {
		goto cn
	}
	hv = 18
co:
	hw = int64(uint64(bb) >> (uint(hv) % 64))
	bc = hw * hw
	ie = base.B2i32(137438953471 < uint64(bc))
	if 137438953471 < uint64(bc) {
		goto cp
	}
	d6 = 0
cq:
	if 137438953471 < uint64(bc) {
		goto cr
	}
	hx = 18
cs:
	hy = int64(uint64(bc) >> (uint(hx) % 64))
	bd = hy * hy
	ig = base.B2i32(137438953471 < uint64(bd))
	if 137438953471 < uint64(bd) {
		goto ct
	}
	d7 = 0
cu:
	if 137438953471 < uint64(bd) {
		goto cv
	}
	hz = 18
cw:
	hA = int64(uint64(bd) >> (uint(hz) % 64))
	be = hA * hA
	ih = base.B2i32(137438953471 < uint64(be))
	if 137438953471 < uint64(be) {
		goto cx
	}
	d8 = 0
cy:
	if 137438953471 < uint64(be) {
		goto cz
	}
	hB = 18
cA:
	hC = int64(uint64(be) >> (uint(hB) % 64))
	bf = hC * hC
	ii = base.B2i32(137438953471 < uint64(bf))
	if 137438953471 < uint64(bf) {
		goto cB
	}
	d9 = 0
cC:
	if 137438953471 < uint64(bf) {
		goto cD
	}
	hD = 18
cE:
	hE = int64(uint64(bf) >> (uint(hD) % 64))
	bg = hE * hE
	ij = base.B2i32(137438953471 < uint64(bg))
	if 137438953471 < uint64(bg) {
		goto cF
	}
	ea = 0
cG:
	if 137438953471 < uint64(bg) {
		goto cH
	}
	hF = 18
cI:
	hG = int64(uint64(bg) >> (uint(hF) % 64))
	bh = hG * hG
	ik = base.B2i32(137438953471 < uint64(bh))
	if 137438953471 < uint64(bh) {
		goto cJ
	}
	eb = 0
cK:
	if 137438953471 < uint64(bh) {
		goto cL
	}
	hH = 18
cM:
	hI = int64(uint64(bh) >> (uint(hH) % 64))
	bi = hI * hI
	il = base.B2i32(137438953471 < uint64(bi))
	if 137438953471 < uint64(bi) {
		goto cN
	}
	ec = 0
cO:
	if 137438953471 < uint64(bi) {
		goto cP
	}
	hJ = 18
cQ:
	hK = int64(uint64(bi) >> (uint(hJ) % 64))
	do = 18
	hL = base.I64_div_u_s(base.I64_extend_i32_u(dV|(dW|dX|dY|dZ|d0|d1)+d2+d3+d4+d5+d6+d7+d8+d9+ea+eb+ec+base.B2i32(137438953471 < uint64(hK*hK)))<<(uint(do)%64), int64(378193))
	G = 63
	dp = 0
	am = int64(uint64(int64(uint64(hL*hc)>>(uint(do)%64))*hL) >> (uint(do) % 64))
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = 1
	hN = dp << (uint(hM) % 64)
	hO = hN | hM
	bj = dp * hO * 6
	im = base.B2i32(uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))))
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cS
	}
	dq = hN
cT:
	hP = 1
	hQ = dq << (uint(hP) % 64)
	hR = hQ | hP
	bk = dq * hR * 6
	hS = -1
	bl = G - 3
	hT = 0
	if uint64(bj) < uint64(int64(uint64(am)>>(uint(G)%64))) {
		goto cU
	}
	hU = hT
cV:
	bm = hU + am
	in = base.B2i32(uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))))
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cW
	}
	hV = hT
cX:
	if uint64(bk) < uint64(int64(uint64(bm)>>(uint(bl)%64))) {
		goto cY
	}
	dr = hQ
cZ:
	if 5 < G {
		G = G - 6
		dp = dr
		am = hV + bm
		goto cR
	}
	ns = base.I64_div_u_s(int64(uint64(dr*2064801792)>>18)-1229455, int64(181704))
	goto d
aX:
	if l1 == 2048 {
		goto d
	}
	if l1 == 3072 {
		goto d
	}
	if l1 != 4096 {
		goto g
	}
	goto d
aY:
	if l1 == 6144 {
		goto d
	}
	if l1 != 7680 {
		goto g
	}
	goto d
bL:
	dW = 131072
	goto bM
bN:
	hd = 19
	goto bO
bP:
	dX = 65536
	goto bQ
bR:
	hf = 19
	goto bS
bT:
	dY = 32768
	goto bU
bV:
	hh = 19
	goto bW
bX:
	dZ = 16384
	goto bY
bZ:
	hj = 19
	goto b0
b1:
	d0 = 8192
	goto b2
b3:
	hl = 19
	goto b4
b5:
	d1 = 4096
	goto b6
b7:
	hn = 19
	goto b8
b9:
	d2 = 2048
	goto ca
cb:
	hp = 19
	goto cc
cd:
	d3 = 1024
	goto ce
cf:
	hr = 19
	goto cg
ch:
	d4 = 512
	goto ci
cj:
	ht = 19
	goto ck
cl:
	d5 = 256
	goto cm
cn:
	hv = 19
	goto co
cp:
	d6 = 128
	goto cq
cr:
	hx = 19
	goto cs
ct:
	d7 = 64
	goto cu
cv:
	hz = 19
	goto cw
cx:
	d8 = 32
	goto cy
cz:
	hB = 19
	goto cA
cB:
	d9 = 16
	goto cC
cD:
	hD = 19
	goto cE
cF:
	ea = 8
	goto cG
cH:
	hF = 19
	goto cI
cJ:
	eb = 4
	goto cK
cL:
	hH = 19
	goto cM
cN:
	ec = 2
	goto cO
cP:
	hJ = 19
	goto cQ
cS:
	dq = hO
	goto cT
cU:
	hU = (bj ^ hS) << (uint(G) % 64)
	goto cV
cW:
	hV = (bk ^ hS) << (uint(bl) % 64)
	goto cX
cY:
	dr = hR
	goto cZ
aZ:
	m.StepsLeft = b - 1
	ip = Fn8535(m, ed, ee)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ef = ip
	goto a0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 0
	if l1 <= 2047 {
		goto c0
	}
	m.StepsLeft = b - 1
	iz = Fn6542(m, B)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	iA = Fn6528(m, B, 45600040)
	a = m.M
	b = m.StepsLeft
	eh = base.B2i32(0 < iA)
c2:
	if eh == 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if base.B2i32(ap == 0)|base.B2i32(K == 0)|base.B2i32(H == 0) != 0 {
		v = C
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = iI | 4
	iJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = iJ | 4
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ej == 0 {
		goto c4
	}
	bJ = ej
c5:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if iL == 0 {
		goto c6
	}
	if bJ != 0 {
		bK = bJ
		goto y
	}
	v = C
e:
	m.StepsLeft = b - 1
	Fn6516(m, K)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6516(m, H)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6516(m, ap)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if v == 0 {
		goto c7
	}
c8:
	if c != 0 {
		goto c9
	}
z:
	bT = v
A:
	if bT == 0 {
		aG = u
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab != 0 {
		goto da
	}
	ez = 0
db:
	if ez == 0 {
		goto dc
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bU != 0 {
		goto dd
	}
	as = 1
de:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bU != ji {
		av = as
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if eB < at {
		av = as
		goto i
	}
	if eB <= at {
		goto df
	}
dg:
	if bU != 0 {
		goto dh
	}
	eG = -1
di:
	av = eG
i:
	bV = av
C:
	if bV < 0 {
		goto dj
	}
dk:
	m.StepsLeft = b - 1
	eH = Fn7876(m, l0, l1, B, c)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if eH < 0 {
		aG = u
		goto B
	}
	if eH == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if w == 0 {
		goto dl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = jx | 4
	m.StepsLeft = b - 1
	jy = Fn6518(m, w, 2)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jC = Fn6926(m, D, w, jA, jB, c)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC == 0 {
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	jG = Fn6926(m, D, D, jE, jF, c)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto f
	}
	if D != 0 {
		goto dm
	}
	eP = 0
dn:
	if eP == 0 {
		goto do
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b4 != 0 {
		goto dp
	}
	ay = 1
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if b4 != jI {
		aB = ay
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eR < az {
		aB = ay
		goto j
	}
	if eR <= az {
		goto dr
	}
ds:
	if b4 != 0 {
		goto dt
	}
	eW = -1
du:
	aB = eW
j:
	b5 = aB
D:
	if b5 != 0 {
		goto f
	}
	if c != 0 {
		goto dv
	}
E:
	cm = 1
F:
	aG = cm
B:
	if l3 != 0 {
		fc = aG
		goto a2
	}
	cn = B
	co = aG
	goto w
a1:
	cn = 0
	co = u
	goto w
c0:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8503054)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 120, eg, eg)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	bT = 0
	goto A
c1:
	eh = 0
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8503054)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ei = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 178, ei, ei)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bT = 0
	goto A
c4:
	m.StepsLeft = b - 1
	ek = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ek
	bJ = ek
	goto c5
y:
	iN = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = iN | 4
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = iO | 4
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	iQ = Fn7872(m, iP, K, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ == 0 {
		v = C
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	iT = Fn7872(m, iS, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT == 0 {
		v = C
		goto e
	}
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ep = Fn7875(m, ap, K, H, l1)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if ep < 0 {
		v = C
		goto e
	}
	if ep == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	eq = Fn7875(m, ap, iW, iX, l1)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if eq < 0 {
		v = C
		goto e
	}
	if eq == 0 {
		goto G
	}
	er = 1
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = iZ + er
	v = er
	goto e
c6:
	m.StepsLeft = b - 1
	el = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	en = 0
	if base.B2i32(em == en)|base.B2i32(el == en) != 0 {
		v = C
		goto e
	}
	bK = em
	goto y
dx:
	v = C
	goto e
G:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	i1 = Fn7872(m, i0, H, l1, B, c, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 != 0 {
		goto dw
	}
	goto dx
c7:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn6509(m, i6)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6509(m, i8)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c8
c9:
	es = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if es != 0 {
		goto dy
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+24))
	et = ja - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(jb+et<<2)))
	if uint32(bL) <= uint32(aq) {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bL - aq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM - ar
	bN = 1
	eu = (bM - bN) & 15
	if ar&bN == 0 {
		bP = ar
		bQ = eu
		goto I
	}
	bO = 1
	ev = ar - bO
	if bM&15 != bO {
		bP = ev
		bQ = eu - bO
		goto I
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jd
	bP = ev
	bQ = 15
I:
	if bL == aq+bN {
		goto H
	}
	ew = bP
	bR = bQ
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR == 0 {
		goto dA
	}
	bS = bR - 1
dB:
	if bS != 0 {
		goto dC
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jh
	ex = 15
dD:
	ey = ew - 2
	if ey != 0 {
		ew = ey
		bR = ex
		goto dz
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	goto z
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = es - 1
	goto z
dA:
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jf
	bS = 15
	goto dB
dC:
	ex = bS - 1
	goto dD
da:
	ez = aa
	goto db
dc:
	if aa != 0 {
		goto dE
	}
	eA = base.B2i32(ab != 0)
dF:
	bV = eA
	goto C
dE:
	eA = -1
	goto dF
dd:
	as = -1
	goto de
df:
	au = at<<2 - 4
	eC = at + 1
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = eC - 1
	if eD <= 0 {
		goto dH
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aa)))
	eE = *(*int32)(unsafe.Add(a, uint32(jj+au)))
	jk = *(*int32)(unsafe.Add(a, uint32(ab)))
	eF = *(*int32)(unsafe.Add(a, uint32(jk+au)))
	if uint32(eF) < uint32(eE) {
		av = as
		goto i
	}
	if uint32(eF) <= uint32(eE) {
		au = au - 4
		eC = eD
		goto dG
	}
	goto dg
dH:
	bV = 0
	goto C
dh:
	eG = 1
	goto di
dj:
	nt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(nt, int64(32))
	goto dk
dl:
	if c != 0 {
		goto dI
	}
J:
	cm = 0
	goto F
dI:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eI != 0 {
		goto dJ
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eJ = jp - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eJ
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(jq+eJ<<2)))
	if uint32(bW) <= uint32(aw) {
		goto K
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = bW - aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX - ax
	bY = 1
	eK = (bX - bY) & 15
	if ax&bY == 0 {
		b0 = ax
		b1 = eK
		goto L
	}
	bZ = 1
	eL = ax - bZ
	if bX&15 != bZ {
		b0 = eL
		b1 = eK - bZ
		goto L
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = js
	b0 = eL
	b1 = 15
L:
	if bW == aw+bY {
		goto K
	}
	eM = b0
	b2 = b1
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == 0 {
		goto dL
	}
	b3 = b2 - 1
dM:
	if b3 != 0 {
		goto dN
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jw
	eN = 15
dO:
	eO = eM - 2
	if eO != 0 {
		eM = eO
		b2 = eN
		goto dK
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	goto J
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eI - 1
	goto J
dL:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ju
	b3 = 15
	goto dM
dN:
	eN = b3 - 1
	goto dO
f:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8427885)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 177, e4, e4)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if c != 0 {
		goto dP
	}
M:
	cm = 0
	goto F
dm:
	eP = w
	goto dn
do:
	if w != 0 {
		goto dQ
	}
	eQ = base.B2i32(D != 0)
dR:
	b5 = eQ
	goto D
dQ:
	eQ = -1
	goto dR
dp:
	ay = -1
	goto dq
dr:
	aA = az<<2 - 4
	eS = az + 1
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = eS - 1
	if eT <= 0 {
		goto dT
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(w)))
	eU = *(*int32)(unsafe.Add(a, uint32(jJ+aA)))
	jK = *(*int32)(unsafe.Add(a, uint32(D)))
	eV = *(*int32)(unsafe.Add(a, uint32(jK+aA)))
	if uint32(eV) < uint32(eU) {
		aB = ay
		goto j
	}
	if uint32(eV) <= uint32(eU) {
		aA = aA - 4
		eS = eT
		goto dS
	}
	goto ds
dT:
	b5 = 0
	goto D
dt:
	eW = 1
	goto du
dv:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eX != 0 {
		goto dU
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eY = jL - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(jM+eY<<2)))
	if uint32(b6) <= uint32(aC) {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = b6 - aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7 - aD
	b8 = 1
	eZ = (b7 - b8) & 15
	if aD&b8 == 0 {
		ca = aD
		cb = eZ
		goto O
	}
	b9 = 1
	e0 = aD - b9
	if b7&15 != b9 {
		ca = e0
		cb = eZ - b9
		goto O
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	ca = e0
	cb = 15
O:
	if b6 == aC+b8 {
		goto N
	}
	e1 = ca
	cc = cb
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == 0 {
		goto dW
	}
	cd = cc - 1
dX:
	if cd != 0 {
		goto dY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jS
	e2 = 15
dZ:
	e3 = e1 - 2
	if e3 != 0 {
		e1 = e3
		cc = e2
		goto dV
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	goto E
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eX - 1
	goto E
dW:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jQ
	cd = 15
	goto dX
dY:
	e2 = cd - 1
	goto dZ
dP:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e5 != 0 {
		goto d0
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e6 = jW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e6
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(jX+e6<<2)))
	if uint32(ce) <= uint32(aE) {
		goto P
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = ce - aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf - aF
	cg = 1
	e7 = (cf - cg) & 15
	if aF&cg == 0 {
		ci = aF
		cj = e7
		goto Q
	}
	ch = 1
	e8 = aF - ch
	if cf&15 != ch {
		ci = e8
		cj = e7 - ch
		goto Q
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jZ
	ci = e8
	cj = 15
Q:
	if ce == aE+cg {
		goto P
	}
	e9 = ci
	ck = cj
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == 0 {
		goto d2
	}
	cl = ck - 1
d3:
	if cl != 0 {
		goto d4
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j3
	fa = 15
d5:
	fb = e9 - 2
	if fb != 0 {
		e9 = fb
		ck = fa
		goto d1
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	goto M
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5 - 1
	goto M
d2:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j1
	cl = 15
	goto d3
d4:
	fa = cl - 1
	goto d5
ay:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fd = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, fd, 8601406)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fe = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 120, fe, fe)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	A = fd
	goto c
aT:
	fh = 0
	goto aU
aQ:
	fi = 0
	goto aR
aM:
	cq = 2
	goto u
aN:
	cq = 3
	goto u
aO:
	fj = 4
	goto aP
aB:
	A = 0
	goto c
p:
	g = t
	d = u
	h = r
	i = 0
	j = k
	goto b
aC:
	g = t
	d = 0
	h = r
	i = f
	j = k
	goto b
aD:
	O = fn
	P = Z
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = N + base.B2i32(O < ac)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = N + base.B2i32(O+3 < ac)
	*(*int32)(unsafe.Add(a, uint32(P+8))) = N + base.B2i32(O+2 < ac)
	fo = 4
	*(*int32)(unsafe.Add(a, uint32(P+fo))) = N + base.B2i32(O+1 < ac)
	cr = O + fo
	if cr != l2&-4 {
		O = cr
		P = P + 16
		goto d6
	}
	if fm == 0 {
		goto aG
	}
	cs = cr
	goto aE
aH:
	m.StepsLeft = b - 1
	fs = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fs
	if fs == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	goto aI
q:
	kw = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = kw | 4
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kx != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	fu = Fn6265(m, 1)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fu
	if fu == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
d7:
	E = l0 + 32
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if fv != 0 {
		cy = fv
		goto R
	}
	m.StepsLeft = b - 1
	cx = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		cy = cx
		goto R
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
R:
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	*(*int32)(unsafe.Add(a, uint32(cy)+16)) = kA | 4
	F = l0 + 36
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fw != 0 {
		cA = fw
		goto S
	}
	m.StepsLeft = b - 1
	cz = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cz
	if cz != 0 {
		cA = cz
		goto S
	}
	g = t
	d = e
	h = r
	i = f
	j = k
	goto b
S:
	kC = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = kC | 4
	if l2 != 2 {
		goto d8
	}
	s = u
	fD = u
d9:
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	kV = Fn6514(m, kU, l3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fE = 0
	z = fE
	o = r
	fF = fE
	cC = fD
	fG = u
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch z {
	case 0:
		cF = E
		aK = cC
		goto T
	case 1:
		goto eb
	default:
	}
	cD = z - 2
	cE = 0
	if base.B2i32(s == cE)|base.B2i32(cD < cE) != 0 {
		aJ = cE
		goto U
	}
	kX = *(*int32)(unsafe.Add(a, uint32(s)))
	if kX <= cD {
		aJ = 0
		goto U
	}
	kY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cD<<2)))
	aJ = kZ
U:
	cF = aJ
	aK = aJ
T:
	q = *(*int32)(unsafe.Add(a, uint32(cF)))
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k0 | 4
	cG = *(*int32)(unsafe.Add(a, uint32(Z+z<<2)))
	cH = cG + fG
	cI = 0
	cJ = fF
	cK = cI
	fH = cI
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = -1
	fI = cK + cG
	cL = 0
	m.StepsLeft = b - 1
	k1 = Fn7254(m, q, fI, cL, cL, cL, l4, e)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	Q = cJ
	ad = cK
	aL = fH
	fJ = fI
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z <= cI {
		goto V
	}
	ae = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ae {
	case 0:
		cP = E
		goto X
	case 1:
		goto ee
	default:
	}
	cM = ae - 2
	cN = 0
	if base.B2i32(s == cN)|base.B2i32(cM < cN) != 0 {
		cO = cN
		goto Y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if k3 <= cM {
		cO = 0
		goto Y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4+cM<<2)))
	cO = k5
Y:
	cP = cO
X:
	af = *(*int32)(unsafe.Add(a, uint32(cP)))
	if af != 0 {
		goto ef
	}
	fK = 0
eg:
	if fK == 0 {
		goto eh
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cQ != 0 {
		goto ei
	}
	aM = 1
ej:
	k6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cQ != k6 {
		aP = aM
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if fM < aN {
		aP = aM
		goto k
	}
	if fM <= aN {
		goto ek
	}
el:
	if cQ != 0 {
		goto em
	}
	fR = -1
en:
	aP = fR
k:
	cR = aP
Z:
	if cR != 0 {
		goto eo
	}
	aQ = 0
	m.StepsLeft = b - 1
	k9 = Fn7254(m, q, fJ, aQ, aQ, aQ, l4, e)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 0 {
		ae = aQ
		goto W
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	aH = Fn6263(m, l2-2)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if aH == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fx != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aH
	fy = l2 - 2
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn11755(m, 20, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if y != 0 {
		goto es
	}
et:
	aI = 0
eu:
	if aI == 0 {
		g = t
		d = e
		h = r
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	kS = Fn6273(m, aH, aI)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	fC = fy - 1
	if fC != 0 {
		fy = fC
		goto er
	}
	s = aH
	fD = aI
	goto d9
ep:
	m.StepsLeft = b - 1
	Fn6276(m, fx, 3727)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto eq
es:
	m.StepsLeft = b - 1
	cB = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fz = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fz
	if fz == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fA = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fA
	if fA == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fB = Fn6265(m, 9)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	if fB != 0 {
		aI = y
		goto eu
	}
l:
	m.StepsLeft = b - 1
	Fn6511(m, cB)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	Fn6511(m, kL)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	Fn6511(m, kN)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	Fn6511(m, kP)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	goto et
aa:
	m.StepsLeft = b - 1
	Fn6509(m, gZ)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ev:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if ah != 0 {
		goto ew
	}
	f9 = 0
ex:
	if f9 == 0 {
		goto ey
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cV != 0 {
		goto ez
	}
	aT = 1
eA:
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cV != lZ {
		aW = aT
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if gb < aU {
		aW = aT
		goto m
	}
	if gb <= aU {
		goto eB
	}
eC:
	if cV != 0 {
		goto eD
	}
	gg = -1
eE:
	aW = gg
m:
	cW = aW
ab:
	if 0 <= cW {
		goto ac
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(E)))
	l8 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l8
	*(*int32)(unsafe.Add(a, uint32(F))) = l7
	R = 0
	if base.B2i32(l == R)|0 != 0 {
		cY = R
		goto ad
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX <= R {
		cY = R
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = gh + 0
	l9 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if cX-1 != R {
		goto eF
	}
	gk = R
eG:
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	cY = l9
ad:
	m.StepsLeft = b - 1
	mb = Fn6267(m, l, cY, 1)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb != 0 {
		goto ac
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
eb:
	cF = F
	aK = cC
	goto T
ae:
	f8 = f5 + 1
	if f8 < l2 {
		z = f8
		o = l
		fF = f6
		cC = aK
		fG = f7
		goto ea
	}
	goto ev
af:
	f5 = f2
	l = f3
	f6 = f1
	f7 = f4
	goto ae
eH:
	if 2 <= z {
		goto eI
	}
eJ:
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lR = Fn6514(m, lQ, I)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	lT = Fn7253(m, l4, 3, z)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cU = Fn6513(m, q)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if cU == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	if o == 0 {
		goto eK
	}
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	f0 = lW
eL:
	m.StepsLeft = b - 1
	lX = Fn6267(m, o, cU, f0)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		gZ = cU
		goto aa
	}
	f1 = Q
	f2 = z
	f3 = o
	f4 = cH
	goto af
eM:
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
V:
	m.StepsLeft = b - 1
	lb = Fn6477(m, x, q, 45600040)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ld = Fn6322(m)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = lf | 4
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	lh = Fn6494(m, I, x, lg, e)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		goto eN
	}
	switch z {
	case 0:
		goto eO
	case 1:
		goto eP
	default:
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lu = Fn6465(m, I, lt, q, e)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 0 {
		goto ag
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ee:
	cP = F
	goto X
ef:
	fK = q
	goto eg
eh:
	if q != 0 {
		goto eQ
	}
	fL = base.B2i32(af != 0)
eR:
	cR = fL
	goto Z
eQ:
	fL = -1
	goto eR
ei:
	aM = -1
	goto ej
ek:
	aO = aN<<2 - 4
	fN = aN + 1
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = fN - 1
	if fO <= 0 {
		goto eT
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(q)))
	fP = *(*int32)(unsafe.Add(a, uint32(k7+aO)))
	k8 = *(*int32)(unsafe.Add(a, uint32(af)))
	fQ = *(*int32)(unsafe.Add(a, uint32(k8+aO)))
	if uint32(fQ) < uint32(fP) {
		aP = aM
		goto k
	}
	if uint32(fQ) <= uint32(fP) {
		aO = aO - 4
		fN = fO
		goto eS
	}
	goto el
eT:
	cR = 0
	goto Z
em:
	fR = 1
	goto en
eo:
	fS = ae + 1
	if fS == z {
		goto V
	}
	ae = fS
	goto W
eN:
	m.StepsLeft = b - 1
	lj = Fn11744(m)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 25165932 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	ll = Fn6323(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ln = Fn7253(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if ln != 0 {
		cJ = Q + 1
		cK = ad
		fH = aL
		goto ec
	}
	g = n
	d = e
	h = o
	i = f
	j = k
	goto b
ag:
	m.StepsLeft = b - 1
	lC = Fn6471(m, x, I, cH-4)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 1 < fV {
		goto eU
	}
	if fV != 1 {
		goto eV
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	aR = lF
ah:
	if 4294967288 < uint32(aR-16) {
		goto eH
	}
	m.StepsLeft = b - 1
	lG = Fn7253(m, l4, 2, Q)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fW = Q + 1
	if base.B2i32(l2 < 5) == 0 {
		goto eW
	}
	if aL != 4 {
		aS = ad
		goto n
	}
	m.StepsLeft = b - 1
	Fn6276(m, o, 3728)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fX = 0
	m.StepsLeft = b - 1
	fY = Fn6265(m, fX)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if fY != 0 {
		f1 = fW
		f2 = -1
		f3 = fY
		f4 = fX
		goto af
	}
	g = n
	d = e
	h = 0
	i = f
	j = k
	goto b
eO:
	m.StepsLeft = b - 1
	lw = Fn7253(m, l4, 3, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	cS = Fn6513(m, q)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if cS == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	fT = 0
	if o == fT {
		goto eX
	}
	lz = *(*int32)(unsafe.Add(a, uint32(o)))
	fU = lz
eY:
	m.StepsLeft = b - 1
	lA = Fn6267(m, o, cS, fU)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if lA != 0 {
		f5 = fT
		l = o
		f6 = cJ
		f7 = cH
		goto ae
	}
	gZ = cS
	goto aa
eP:
	lp = *(*int32)(unsafe.Add(a, uint32(E)))
	lq = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	lr = Fn6465(m, I, lp, lq, e)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto ag
eX:
	fU = -1
	goto eY
eU:
	aR = -1
	goto ah
eV:
	aR = 0
	goto ah
n:
	fZ = aS + cG
	cT = 0
	m.StepsLeft = b - 1
	lK = Fn7254(m, q, fZ, cT, cT, cT, l4, e)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK != 0 {
		Q = fW
		ad = aS
		aL = aL + 1
		fJ = fZ
		goto ed
	}
	goto eM
eZ:
	aS = ad - 1
	goto n
eW:
	if 8 < uint32(aR) {
		goto eZ
	}
	aS = ad + 1
	goto n
eI:
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	lO = Fn6514(m, lM, lN)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		g = n
		d = e
		h = o
		i = f
		j = k
		goto b
	}
	goto eJ
eK:
	f0 = -1
	goto eL
ac:
	md = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	me = Fn6477(m, I, md, 45600040)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if me == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	mh = Fn6477(m, x, mg, 45600040)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if mh == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mj = Fn6465(m, L, I, x, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	if l2 == 2 {
		goto ai
	}
	gl = 3
	if l2 <= gl {
		goto e0
	}
	gm = l2
e1:
	ai = 0
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 0
	if base.B2i32(s == cZ)|base.B2i32(ai < cZ) != 0 {
		aj = cZ
		goto aj
	}
	ml = *(*int32)(unsafe.Add(a, uint32(s)))
	if ml <= ai {
		aj = 0
		goto aj
	}
	mm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm+ai<<2)))
	aj = mn
aj:
	mo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	mq = Fn6477(m, mo, mp, 45600040)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	mt = Fn6465(m, L, L, ms, e)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if mt != 0 {
		goto e3
	}
	g = n
	d = e
	h = l
	i = f
	j = k
	goto b
ew:
	f9 = ag
	goto ex
ey:
	if ag != 0 {
		goto e4
	}
	ga = base.B2i32(ah != 0)
e5:
	cW = ga
	goto ab
e4:
	ga = -1
	goto e5
ez:
	aT = -1
	goto eA
eB:
	aV = aU<<2 - 4
	gc = aU + 1
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = gc - 1
	if gd <= 0 {
		goto e7
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ge = *(*int32)(unsafe.Add(a, uint32(l5+aV)))
	l6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	gf = *(*int32)(unsafe.Add(a, uint32(l6+aV)))
	if uint32(gf) < uint32(ge) {
		aW = aT
		goto m
	}
	if uint32(gf) <= uint32(ge) {
		aV = aV - 4
		gc = gd
		goto e6
	}
	goto eC
e7:
	cW = 0
	goto ab
eD:
	gg = 1
	goto eE
eF:
	gj = (cX + -1) << 2
	if gj != 0 {
		goto e8
	}
e9:
	ma = *(*int32)(unsafe.Add(a, uint32(l)))
	gk = ma - 1
	goto eG
e8:
	base.MemoryCopy(m, gi, gh+4, gj)
	goto e9
ai:
	mv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = mv | 4
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	my = Fn6494(m, mw, mx, L, e)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	m.StepsLeft = b - 1
	mA = Fn7882(m, l0, l, p, f)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		g = n
		d = e
		h = l
		i = f
		j = k
		goto b
	}
	J = 0
	if base.B2i32(l == J)|0 != 0 {
		c1 = J
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c0 <= J {
		c1 = J
		goto ak
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = gp + 0
	mC = *(*int32)(unsafe.Add(a, uint32(gq)))
	if c0-1 != J {
		goto fa
	}
	gs = J
fb:
	*(*int32)(unsafe.Add(a, uint32(l))) = gs
	c1 = mC
ak:
	m.StepsLeft = b - 1
	Fn6509(m, c1)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	S = 0
	if base.B2i32(l == S)|0 != 0 {
		c3 = S
		goto al
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c2 <= S {
		c3 = S
		goto al
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = gt + 0
	mF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if c2-1 != S {
		goto fc
	}
	gw = S
fd:
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	c3 = mF
al:
	m.StepsLeft = b - 1
	Fn6509(m, c3)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	T = 0
	if base.B2i32(p == T)|0 != 0 {
		c5 = T
		goto am
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c4 <= T {
		c5 = T
		goto am
	}
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gy = gx + 0
	mI = *(*int32)(unsafe.Add(a, uint32(gy)))
	if c4-1 != T {
		goto fe
	}
	gA = T
ff:
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	c5 = mI
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c5
	U = 0
	if base.B2i32(p == U)|0 != 0 {
		c7 = U
		goto an
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6 <= U {
		c7 = U
		goto an
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = gB + 0
	mK = *(*int32)(unsafe.Add(a, uint32(gC)))
	if c6-1 != U {
		goto fg
	}
	gE = U
fh:
	*(*int32)(unsafe.Add(a, uint32(p))) = gE
	c7 = mK
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c7
	V = 0
	if base.B2i32(f == V)|0 != 0 {
		c9 = V
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= V {
		c9 = V
		goto ao
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = gF + 0
	mM = *(*int32)(unsafe.Add(a, uint32(gG)))
	if c8-1 != V {
		goto fi
	}
	gI = V
fj:
	*(*int32)(unsafe.Add(a, uint32(f))) = gI
	c9 = mM
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c9
	if l2 == 2 {
		goto fk
	}
	gJ = 3
	if l2 <= gJ {
		goto fl
	}
	gK = l2
fm:
	ak = 0
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 0
	if base.B2i32(s == da)|base.B2i32(ak < da) != 0 {
		al = da
		goto ap
	}
	mO = *(*int32)(unsafe.Add(a, uint32(s)))
	if mO <= ak {
		al = 0
		goto ap
	}
	mP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+ak<<2)))
	al = mQ
ap:
	W = 0
	if base.B2i32(l == W)|0 != 0 {
		aX = W
		goto aq
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db <= W {
		aX = W
		goto aq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gM = gL + 0
	mR = *(*int32)(unsafe.Add(a, uint32(gM)))
	if db-1 != W {
		goto fo
	}
	gO = W
fp:
	*(*int32)(unsafe.Add(a, uint32(l))) = gO
	aX = mR
aq:
	mT = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	mU = Fn6514(m, mT, aX)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, aX)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	X = 0
	if base.B2i32(p == X)|0 != 0 {
		aY = X
		goto ar
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if dc <= X {
		aY = X
		goto ar
	}
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gQ = gP + 0
	mX = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if dc-1 != X {
		goto fq
	}
	gS = X
fr:
	*(*int32)(unsafe.Add(a, uint32(p))) = gS
	aY = mX
ar:
	mZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m0 = Fn6514(m, mZ, aY)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, aY)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	gT = 1
	if m0 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	Y = 0
	if base.B2i32(f == Y)|0 != 0 {
		aZ = Y
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if dd <= Y {
		aZ = Y
		goto as
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = gU + 0
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if dd-1 != Y {
		goto fs
	}
	gX = Y
ft:
	*(*int32)(unsafe.Add(a, uint32(f))) = gX
	aZ = m3
as:
	m5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	m.StepsLeft = b - 1
	m6 = Fn6514(m, m5, aZ)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6509(m, aZ)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m6 == 0 {
		g = n
		d = e
		h = l
		i = f
		j = gT
		goto b
	}
	gY = ak + 1
	if gK-2 != gY {
		ak = gY
		goto fn
	}
	g = 1
	d = e
	h = l
	i = f
	j = 0
	goto b
e0:
	gm = gl
	goto e1
e3:
	gn = ai + 1
	if gm-2 == gn {
		goto ai
	}
	ai = gn
	goto e2
fa:
	gr = (c0 + -1) << 2
	if gr != 0 {
		goto fu
	}
fv:
	mD = *(*int32)(unsafe.Add(a, uint32(l)))
	gs = mD - 1
	goto fb
fu:
	base.MemoryCopy(m, gq, gp+4, gr)
	goto fv
fc:
	gv = (c2 + -1) << 2
	if gv != 0 {
		goto fw
	}
fx:
	mG = *(*int32)(unsafe.Add(a, uint32(l)))
	gw = mG - 1
	goto fd
fw:
	base.MemoryCopy(m, gu, gt+4, gv)
	goto fx
fe:
	gz = (c4 + -1) << 2
	if gz != 0 {
		goto fy
	}
fz:
	mJ = *(*int32)(unsafe.Add(a, uint32(p)))
	gA = mJ - 1
	goto ff
fy:
	base.MemoryCopy(m, gy, gx+4, gz)
	goto fz
fg:
	gD = (c6 + -1) << 2
	if gD != 0 {
		goto fA
	}
fB:
	mL = *(*int32)(unsafe.Add(a, uint32(p)))
	gE = mL - 1
	goto fh
fA:
	base.MemoryCopy(m, gC, gB+4, gD)
	goto fB
fi:
	gH = (c8 + -1) << 2
	if gH != 0 {
		goto fC
	}
fD:
	mN = *(*int32)(unsafe.Add(a, uint32(f)))
	gI = mN - 1
	goto fj
fC:
	base.MemoryCopy(m, gG, gF+4, gH)
	goto fD
fk:
	g = 1
	d = e
	h = l
	i = f
	j = J
	goto b
fl:
	gK = gJ
	goto fm
fo:
	gN = (db + -1) << 2
	if gN != 0 {
		goto fE
	}
fF:
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	gO = mS - 1
	goto fp
fE:
	base.MemoryCopy(m, gM, gL+4, gN)
	goto fF
fq:
	gR = (dc + -1) << 2
	if gR != 0 {
		goto fG
	}
fH:
	mY = *(*int32)(unsafe.Add(a, uint32(p)))
	gS = mY - 1
	goto fr
fG:
	base.MemoryCopy(m, gQ, gP+4, gR)
	goto fH
fs:
	gW = (dd + -1) << 2
	if gW != 0 {
		goto fI
	}
fJ:
	m4 = *(*int32)(unsafe.Add(a, uint32(f)))
	gX = m4 - 1
	goto ft
fI:
	base.MemoryCopy(m, gV, gU+4, gW)
	goto fJ
aJ:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	g0 = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, g0, 8601406)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	g1 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 4, 524291, g1, g1)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	g2 = g0
	goto aK
aL:
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if g3 != 0 {
		goto fK
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g4 = ng - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g4
	de = *(*int32)(unsafe.Add(a, uint32(d)+32))
	nh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(nh+g4<<2)))
	if uint32(de) <= uint32(a0) {
		goto at
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = de - a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df - a1
	dg = 1
	g5 = (df - dg) & 15
	if a1&dg == 0 {
		di = a1
		dj = g5
		goto au
	}
	dh = 1
	g6 = a1 - dh
	if df&15 != dh {
		di = g6
		dj = g5 - dh
		goto au
	}
	ni = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nj
	di = g6
	dj = 15
au:
	if de == a0+dg {
		goto at
	}
	g7 = di
	dk = dj
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto fM
	}
	dl = dk - 1
fN:
	if dl != 0 {
		goto fO
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nn
	g8 = 15
fP:
	g9 = g7 - 2
	if g9 != 0 {
		g7 = g9
		dk = g8
		goto fL
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a0
	goto r
fK:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g3 - 1
	goto r
fM:
	nk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+320))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = nl
	dl = 15
	goto fN
fO:
	g8 = dl - 1
	goto fP
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dV, c, bD, dW, i, dX, bE, dY, dZ, d0, bF, d1, bG, d2, d3, d4 int32
	var d5, q, v, d6, d7, d8, d9, ea, eb, ec, ed, bH, ee, ef, ah, L int32
	var eg, eh, w, ai, aj, ak, ei, bI, ej, al, N, bJ, bK, bL, am, bM int32
	var bN, an, ao, bO, bP, ap, aq, bQ, ar, as, bR, at, au, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, ek, av, b0, b1, aw, b2, ax, ay, b3, az, aA int32
	var b4, aB, aC, b5, b6, aD, b7, aE, aF, el, em, b8, b9, en, ca, eo int32
	var ep, aG, D, eq, er, es, et, eu, cb, ev, ew, ex, aH, O, ey, ez int32
	var aI, E, eA, aJ, cc, cd, eB, ce, eC, aK, eD, eE, eF, F, eG, aL int32
	var G, eH, eI, eJ, eK, aM, H, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var cf, aN, eU, eV, eW, eX, eY, x, eZ, aO, aP, r, cg, e0, ch, ci int32
	var cj, I, ck, cl, cm, P, aQ, aR, aS, e1, cn, co, cp, e2, e3, e4 int32
	var cq, e5, J, aT, e6, e7, e8, e9, fa, cr, cs, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ct, ft, fu int32
	var fv, fw, fx, cu, cv, cw, fy, fz, cx, fA, cy, fB, fC, fD, cz, fE int32
	var fF, fG, cA, cB, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, cC, fZ, f0, f1, f2, f3, y, f4, Q, f5 int32
	var K, g, f6, cD, z, f7, h, cE, f8, f9, cF, ga, cG, aU, A, cH int32
	var cI, cJ, aV, cK, gb, cL, cM, j, gc, gd, ge, gf, gg, cN, aW, cO int32
	var gh, gi, gj, cP, gk, gl, gm, aX, cQ, gn, cR, gp, gq, gr, s, aY int32
	var aZ, a0, gs, cS, gt, a1, R, cT, cU, cV, a2, cW, cX, a3, a4, cY int32
	var cZ, a5, a6, c0, a7, a8, c1, a9, ba, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, gu, bb, da, db, bc, dc, bd, be, dd, bf, bg, de, bh, bi, df int32
	var dg, B, dh, gv, bj, bk, gw, gx, di, gy, gz, gA, dj, gB, dk, gC int32
	var e, dl, dm, f, gD, gE, dn, do, gF, gG, gH, dp, S, dq, gI, gJ int32
	var dr, ds, dt, du, dv, t, dw, gK, T, gL, dx, gM, gN, dy, gO, gP int32
	var dz, gQ, gR, dA, dB, dC, dD, dE, bl, bm, U, V, bn, dF, bo, bp int32
	var W, X, bq, dG, Y, br, Z, aa, bs, dH, bt, dI, l, o, n, C int32
	var gS, bu, ab, ac, bv, dJ, bw, dK, dL, bx, ad, by, ae, dM, dN, dO int32
	var bz, bA, af, dP, bB, dQ, dR, bC, p, u, dS, gT, gU, gV, gW, gX int32
	var k, gY, gZ, g0, g1, dT, g2, g3, g4, ag, g5, g6, g7, g8, g9, dU int32
	var ha, hb, d int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int64
	_ = gF
	dV = m.G0
	c = dV - 128
	m.G0 = c
	m.StepsLeft = b - 1
	bD = Fn8170(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bD <= 0 {
		d = bD
		goto b
	}
	i = 1
	switch l0 {
	case 0, 8:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	case 4:
		goto y
	case 5:
		d = i
		goto b
	case 7:
		aT = i
		goto l
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bE = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bE, 8495031)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	m.StepsLeft = b - 1
	Fn11752(m, 6, 786689, 8809377, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = bE
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Q = Fn8431(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	f6 = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	cD = c + 108
	z = 0
	f7 = m.G0
	h = f7 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if base.B2i32(K == z)|base.B2i32(Q == z) != 0 {
		ag = z
		goto j
	}
	cE = 1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f8 != 104 {
		aU = z
		A = cE
		goto m
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if f9 != 101 {
		aU = z
		A = cE
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ga = base.B2i32(cF != 120)
	if cF != 120 {
		goto z
	}
	cG = 3
A:
	aU = cG
	A = ga
m:
	cH = aU + y
	cI = 0
	if base.B2i32(Q == cI)|base.B2i32(cH == cI) != 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cJ == 0 {
		goto n
	}
	aV = Q
	cK = cJ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gb = Fn23706(m, cH, cK)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto C
	}
	cL = aV + 20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM != 0 {
		aV = cL
		cK = cM
		goto B
	}
n:
	j = 0
D:
	if cD != 0 {
		goto E
	}
F:
	if j == 0 {
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gc - 1 {
	case 0, 1:
		goto G
	default:
		e = 0
	case 3:
		goto H
	case 4:
		goto I
	}
f:
	dl = 1
	if uint32(e) <= uint32(dl) {
		goto J
	}
	dm = e
K:
	m.StepsLeft = b - 1
	f = Fn11755(m, dm, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if e == 0 {
		goto L
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch gE - 1 {
	case 0, 1:
		goto M
	default:
		k = e
	case 3:
		goto N
	case 4:
		goto O
	}
d:
	hq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(K))) = hq
	gY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6511(m, gY)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ag = 1
j:
	m.G0 = h + 16
	if ag == 0 {
		goto P
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = hb
	d = 1
	goto b
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f3 == 7 {
		goto R
	}
S:
	d = aT
	goto b
T:
	switch l0 {
	case 0, 8:
		goto U
	default:
		d = J
		goto b
	}
l:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch e6 - 1 {
	case 0:
		goto Q
	case 1:
		goto V
	default:
		d = aT
		goto b
	}
v:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 != 7 {
		goto T
	}
	aT = J
	goto l
y:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aN
	eU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eU != 2 {
		goto W
	}
	if l1 == 0 {
		y = cf
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = x
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eZ == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 7890280
	aO = l2 + 40
	aP = 50
	r = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = aO + r
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if e0 == 0 {
		goto Z
	}
	ch = r + 1
	if aP != ch {
		r = ch
		goto Y
	}
	cn = 0
	co = x
	cp = aP
aa:
	m.StepsLeft = b - 1
	e2 = Fn23713(m, co)
	a = m.M
	b = m.StepsLeft
	if 3 < uint32(e2+(cn+cp)) {
		y = aO
		goto i
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8495031)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 786691, cq, cq)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	d = -1
	goto b
x:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eP != 1 {
		d = i
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if eQ&-4 != 4 {
		d = i
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = eS
	d = i
	goto b
w:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bF == 0 {
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d5 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if v&49648 != 0 {
		goto ac
	}
ad:
	if v&2048 != 0 {
		goto ae
	}
af:
	if v&1536 != 0 {
		goto ag
	}
ah:
	if v&12288 != 0 {
		goto ai
	}
aj:
	if v&6 != 0 {
		goto ak
	}
al:
	if v&8 == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eb != 0 {
		goto k
	}
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8495031)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, bH, bH)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = -2
	goto b
ab:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bG, 8495031)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d3
	m.StepsLeft = b - 1
	Fn11752(m, 6, 524556, 8809377, c+16)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d = bG
	goto b
k:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch ef - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
		d = i
		goto b
	case 3:
		goto ao
	case 4:
		goto ap
	case 5:
		goto aq
	case 6:
		goto ar
	}
ac:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d6 == 0 {
		goto g
	}
	goto ad
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d7 == 0 {
		goto g
	}
	goto af
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d8 == 0 {
		goto g
	}
	goto ah
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if d9 == 0 {
		goto g
	}
	goto aj
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ea == 0 {
		goto g
	}
	goto al
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	H = c + 108
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = eN
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	eO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = eO
	ho = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aM))) = hp
	d = i
	goto b
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	G = c + 108
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(G))) = eH
	eK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = eK
	hm = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aL))) = hn
	d = i
	goto b
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	F = c + 108
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	eG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = eG
	hk = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aK))) = hl
	d = i
	goto b
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	E = c + 108
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cd = 0
	if base.B2i32(aJ == cd)|cc == cd {
		goto as
	}
	ce = cc
at:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	eC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = eC
	hi = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aI))) = hj
	d = i
	goto b
an:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	O = c + 108
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = ez
	hg = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aH))) = hh
	d = i
	goto b
am:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = c + 108
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = eh
	hc = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(ah))) = hd
	d = i
	goto b
au:
	if bF == 2 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, cb, 8495031)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ew
	m.StepsLeft = b - 1
	Fn11752(m, 6, 524556, 8616484, c+32)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = cb
	goto b
av:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = aj - 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ei&4 != 0 {
		goto aw
	}
	if aj == 0 {
		goto ax
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(ek+ak<<2)))
	b0 = 0
	b1 = 16
	aw = int32(uint32(av) >> (uint(b1) % 32))
	if aw != 0 {
		goto ay
	}
	b2 = b0
az:
	if aw != 0 {
		goto aA
	}
	ax = av
aB:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto aC
	}
	b3 = 0
aD:
	if ay != 0 {
		goto aE
	}
	az = ax
aF:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto aG
	}
	b4 = 0
aH:
	if aA != 0 {
		goto aI
	}
	aB = az
aJ:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto aK
	}
	b5 = 0
aL:
	if aC != 0 {
		goto aM
	}
	b6 = aB
aN:
	aD = ak<<5 | base.B2i32(av != b0) | b2 | b3 | b4 | b5 + base.B2i32(1 < uint32(b6))
o:
	b7 = base.I32_div_s(aD+7, int32(8))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = b7
	aE = 0
	m.StepsLeft = b - 1
	aF = Fn11754(m, b7, 9059171, aE)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = aF
	if aF == 0 {
		d = aE
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	if b8 < 0 {
		goto aO
	}
	b9 = 1
	m.StepsLeft = b - 1
	en = Fn6522(m, em, aF, b8, b9, b9)
	a = m.M
	b = m.StepsLeft
	ca = en
aP:
	if ca < 0 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	D = c + 108
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	es = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	et = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = et
	he = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(aG))) = hf
	d = 1
	goto b
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < bI {
		goto aR
	}
	bY = ai
aS:
	if aj != 0 {
		goto aT
	}
	bZ = 0
aU:
	aD = bZ
	goto o
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	al = ej
	N = ak
	bJ = ai
	bK = bI
	bL = ai
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto aW
	}
	am = -1
aX:
	bM = 0
	bN = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bN) % 32))
	if ao != 0 {
		goto aY
	}
	bO = bM
aZ:
	bP = 0
	if ao != 0 {
		goto a0
	}
	ap = an
a1:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto a2
	}
	bQ = bP
a3:
	if aq != 0 {
		goto a4
	}
	ar = ap
a5:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto a6
	}
	bR = 0
a7:
	if as != 0 {
		goto a8
	}
	at = ar
a9:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto ba
	}
	bS = 0
bb:
	if au != 0 {
		goto bc
	}
	bT = at
bd:
	if N != 0 {
		goto be
	}
	bU = bO | base.B2i32(an != bP) | bQ | bR | bS + base.B2i32(1 < uint32(bT))
bf:
	bV = (am^-1)&32 + bJ + bU
	bW = 1
	bX = bK - bW
	if bX != 0 {
		al = al + 4
		N = N - bW
		bJ = bV
		bK = bX
		bL = am
		goto aV
	}
	bY = bV
	goto aS
aW:
	am = bL
	goto aX
aY:
	bO = bN
	goto aZ
a0:
	ap = ao
	goto a1
a2:
	bQ = 8
	goto a3
a4:
	ar = aq
	goto a5
a6:
	bR = 4
	goto a7
a8:
	at = as
	goto a9
ba:
	bS = 2
	goto bb
bc:
	bT = au
	goto bd
be:
	bU = bM
	goto bf
aT:
	bZ = bY
	goto aU
ax:
	aD = 0
	goto o
ay:
	b2 = b1
	goto az
aA:
	ax = aw
	goto aB
aC:
	b3 = 8
	goto aD
aE:
	az = ay
	goto aF
aG:
	b4 = 4
	goto aH
aI:
	aB = aA
	goto aJ
aK:
	b5 = 2
	goto aL
aM:
	b6 = aC
	goto aN
aO:
	ca = -1
	goto aP
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	m.StepsLeft = b - 1
	Fn11758(m, eo, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = 0
	d = aE
	goto b
as:
	m.StepsLeft = b - 1
	eB = Fn23713(m, aJ)
	a = m.M
	b = m.StepsLeft
	ce = eB
	goto at
W:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8495031)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eX
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, 8747941, c - -64)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	d = aN
	goto b
X:
	y = x
	goto i
Z:
	if r == 49 {
		goto bg
	}
	ci = aO + r
	cj = r ^ -1 + aP
	I = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = I + ci
	cl = x + I
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if cm == 0 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(cm)
	P = I + 1
	if cj != P {
		I = P
		goto bh
	}
	aQ = cj
	aR = x + P
	aS = P + ci
p:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e1)
	cn = aQ
	co = aR
	cp = r
	goto aa
bg:
	aQ = 0
	aR = x
	aS = cg
	goto p
bi:
	aQ = I
	aR = cl
	aS = ck
	goto p
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch e7 - 1 {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	case 4:
		goto bm
	case 6:
		goto bn
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, ct, 8495031)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fu
	m.StepsLeft = b - 1
	Fn11752(m, 6, 524556, 8789180, c+80)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	d = ct
	goto b
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fq = Fn6744(m, fo, fp, l2+28, 7)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = fq
	goto b
bm:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fm = Fn6737(m, fk, l2+24, fl, l2+20)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	d = fm
	goto b
bl:
	ff = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	fi = Fn6735(m, ff, fg, fh)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	d = fi
	goto b
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cs != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fd = Fn6722(m, cr, l2+20)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		goto q
	}
	d = 0
	goto b
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	e9 = Fn6717(m, e8, l2+20)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	d = e9
	goto b
q:
	d = 1
	goto b
bo:
	m.StepsLeft = b - 1
	fb = Fn6732(m, cr, cs)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		goto q
	}
	d = 0
	goto b
U:
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fx != 1 {
		d = J
		goto b
	}
	if l0 != 0 {
		goto bp
	}
	cu = 28
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if cw != 0 {
		goto br
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if fy == 0 {
		goto bs
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cz = fD
bt:
	switch cz - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	case 3:
		goto bw
	case 4:
		goto bx
	case 6:
		goto by
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cC = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, cC, 8495031)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 524556, 8789234, c+96)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	d = cC
	goto b
bp:
	cu = 20
	goto bq
by:
	fT = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	fW = Fn6746(m, fT, fV, cv)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d = fW
	goto b
bx:
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fR = Fn6740(m, fP, fQ, cv)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d = fR
	goto b
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	m.StepsLeft = b - 1
	fN = Fn6738(m, fL, fM)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = fN
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cB != 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	fJ = Fn6725(m, cA, J)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	d = fJ
	goto b
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	fF = Fn6719(m, fE, J)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = fF
	goto b
br:
	cz = cw
	goto bt
bs:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cx = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, cx, 8495031)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 786691, cy, cy)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	d = cx
	goto b
bz:
	m.StepsLeft = b - 1
	fH = Fn6733(m, cA, cB)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d = fH
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 96
	goto S
z:
	cG = 0
	goto A
C:
	j = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(cD))) = base.B2i32(j != 0)
	goto F
c:
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6511(m, g3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ag = 0
	goto j
bA:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8421441)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dT = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 103, dT, dT)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto c
bB:
	m.StepsLeft = b - 1
	gC = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	e = gC + 1
	goto f
I:
	if A != 0 {
		e = f6
		goto f
	}
	m.StepsLeft = b - 1
	dk = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	if dk&1 != 0 {
		goto bA
	}
	e = int32(uint32(dk) >> 1)
	goto f
H:
	if A != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8421441)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 524550, dj, dj)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto c
G:
	if A == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	gf = Fn6567(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cN = gf
bD:
	if cN == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aW == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO == 2 {
		goto bE
	}
	aX = aW
	cQ = cO
bF:
	if cQ != 1 {
		s = aX
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(gn != 0) == 0 {
		s = cR
		goto r
	}
	m.StepsLeft = b - 1
	gp = Fn6490(m, cR, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = gr
r:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = aZ - 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if gs&4 != 0 {
		goto bG
	}
	if aZ == 0 {
		goto bH
	}
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(gu+a0<<2)))
	da = 0
	db = 16
	bc = int32(uint32(bb) >> (uint(db) % 32))
	if bc != 0 {
		goto bI
	}
	dc = da
bJ:
	if bc != 0 {
		goto bK
	}
	bd = bb
bL:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto bM
	}
	dd = 0
bN:
	if be != 0 {
		goto bO
	}
	bf = bd
bP:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto bQ
	}
	de = 0
bR:
	if bg != 0 {
		goto bS
	}
	bh = bf
bT:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto bU
	}
	df = 0
bV:
	if bi != 0 {
		goto bW
	}
	dg = bh
bX:
	B = a0<<5 | base.B2i32(bb != da) | dc | dd | de | df + base.B2i32(1 < uint32(dg))
s:
	if B&7 != 0 {
		goto bY
	}
	dh = B + 8
bZ:
	gv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gv == 1 {
		goto b0
	}
	bj = B
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bk == 0 {
		goto b2
	}
	if uint32(bj) <= uint32(bk<<3) {
		e = bk
		goto f
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8421441)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 116, di, di)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto c
bC:
	m.StepsLeft = b - 1
	gd = Fn6565(m, h+8, g)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cN = gd
	goto bD
bE:
	gh = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if gh == 0 {
		gl = *(*int32)(unsafe.Add(a, uint32(h)+8))
		gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
		aX = gl
		cQ = gm
		goto bF
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8421441)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 122, cP, cP)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto c
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < cS {
		goto b3
	}
	c8 = aY
b4:
	if aZ != 0 {
		goto b5
	}
	c9 = 0
b6:
	B = c9
	goto s
b3:
	gt = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = gt
	R = a0
	cT = aY
	cU = cS
	cV = aY
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto b8
	}
	a2 = -1
b9:
	cW = 0
	cX = 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a4 = int32(uint32(a3) >> (uint(cX) % 32))
	if a4 != 0 {
		goto ca
	}
	cY = cW
cb:
	cZ = 0
	if a4 != 0 {
		goto cc
	}
	a5 = a3
cd:
	a6 = int32(uint32(a5) >> 8)
	if a6 != 0 {
		goto ce
	}
	c0 = cZ
cf:
	if a6 != 0 {
		goto cg
	}
	a7 = a5
ch:
	a8 = int32(uint32(a7) >> 4)
	if a8 != 0 {
		goto ci
	}
	c1 = 0
cj:
	if a8 != 0 {
		goto ck
	}
	a9 = a7
cl:
	ba = int32(uint32(a9) >> 2)
	if ba != 0 {
		goto cm
	}
	c2 = 0
cn:
	if ba != 0 {
		goto co
	}
	c3 = a9
cp:
	if R != 0 {
		goto cq
	}
	c4 = cY | base.B2i32(a3 != cZ) | c0 | c1 | c2 + base.B2i32(1 < uint32(c3))
cr:
	c5 = (a2^-1)&32 + cT + c4
	c6 = 1
	c7 = cU - c6
	if c7 != 0 {
		a1 = a1 + 4
		R = R - c6
		cT = c5
		cU = c7
		cV = a2
		goto b7
	}
	c8 = c5
	goto b4
b8:
	a2 = cV
	goto b9
ca:
	cY = cX
	goto cb
cc:
	a5 = a4
	goto cd
ce:
	c0 = 8
	goto cf
cg:
	a7 = a6
	goto ch
ci:
	c1 = 4
	goto cj
ck:
	a9 = a8
	goto cl
cm:
	c2 = 2
	goto cn
co:
	c3 = ba
	goto cp
cq:
	c4 = cW
	goto cr
b5:
	c9 = c8
	goto b6
bH:
	B = 0
	goto s
bI:
	dc = db
	goto bJ
bK:
	bd = bc
	goto bL
bM:
	dd = 8
	goto bN
bO:
	bf = be
	goto bP
bQ:
	de = 4
	goto bR
bS:
	bh = bg
	goto bT
bU:
	df = 2
	goto bV
bW:
	dg = bi
	goto bX
bY:
	dh = B
	goto bZ
b0:
	bj = dh
	goto b1
b2:
	e = int32(uint32(bj+7) >> 3)
	goto f
J:
	dm = dl
	goto K
L:
	k = 0
	goto d
O:
	if A == 0 {
		goto cs
	}
	if e == 0 {
		k = e
		goto d
	}
	base.MemoryCopy(m, f, g, e)
	k = e
	goto d
N:
	if (f^g)&3 != 0 {
		goto ct
	}
	dC = 0
	dD = base.B2i32(e != dC)
	if g&3 == dC {
		goto cu
	}
	if e == 0 {
		goto cv
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dE)
	if dE == 0 {
		goto cw
	}
	bl = 1
	bm = f + bl
	U = e - bl
	V = 0
	bn = g + bl
	if base.B2i32(bn&3 == V)|base.B2i32(U == V) == V {
		goto cx
	}
	l = U
	o = bn
	n = bm
	C = base.B2i32(U != V)
h:
	if C == 0 {
		bC = n
		goto t
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gS == 0 {
		goto cy
	}
	if uint32(l) < 4 {
		ad = l
		by = o
		ae = n
		goto u
	}
	bu = l
	ab = o
	ac = n
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = -2139062144
	if (16843008-bv|bv)&dJ != dJ {
		dM = bu
		dN = ab
		dO = ac
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv
	bw = 4
	dK = ac + bw
	dL = ab + bw
	bx = bu - bw
	if 3 < uint32(bx) {
		bu = bx
		ab = dL
		ac = dK
		goto cz
	}
	ad = bx
	by = dL
	ae = dK
u:
	if ad == 0 {
		bC = ae
		goto t
	}
	dM = ad
	dN = by
	dO = ae
cA:
	bz = dM
	bA = dN
	af = dO
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dP)
	if dP == 0 {
		goto cC
	}
	bB = 1
	dQ = af + bB
	dR = bz - bB
	if dR != 0 {
		bz = dR
		bA = bA + bB
		af = dQ
		goto cB
	}
	bC = dQ
t:
	p = 0
	u = bC
e:
	if p != 0 {
		goto cD
	}
cE:
	k = e - 1
	goto d
M:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e < 0 {
		goto cF
	}
	do = 1
	m.StepsLeft = b - 1
	gF = Fn6522(m, dn, f, e, do, do)
	a = m.M
	b = m.StepsLeft
cF:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gG != 1 {
		k = e
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if base.B2i32(gH != 0) == 0 {
		k = e
		goto d
	}
	dp = e & 3
	if dp != 0 {
		goto cG
	}
	du = f
	dv = e
cH:
	if uint32(e) < 4 {
		k = e
		goto d
	}
	t = du
	dw = dv
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = -1
	gL = gK ^ T
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(gL)
	dx = t + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	gN = gM ^ T
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(gN)
	dy = t + 2
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	gP = gO ^ T
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(gP)
	dz = t + 3
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	gR = gQ ^ T
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(gR)
	dA = 4
	dB = dw - dA
	if dB != 0 {
		t = t + dA
		dw = dB
		goto cI
	}
	k = e
	goto d
cG:
	S = f
	dq = dp
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	gJ = gI ^ -1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(gJ)
	dr = 1
	ds = S + dr
	dt = dq - dr
	if dt != 0 {
		S = ds
		dq = dt
		goto cJ
	}
	du = ds
	dv = e & -4
	goto cH
ct:
	ad = e
	by = g
	ae = f
	goto u
cu:
	l = e
	o = g
	n = f
	C = dD
	goto h
cv:
	l = e
	o = g
	n = f
	C = dD
	goto h
cw:
	p = e
	u = f
	goto e
cx:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dF)
	if dF == 0 {
		p = U
		u = bm
		goto e
	}
	bo = 2
	bp = f + bo
	W = e - bo
	X = 0
	bq = g + bo
	if base.B2i32(bq&3 == X)|base.B2i32(W == X) != X {
		l = W
		o = bq
		n = bp
		C = base.B2i32(W != X)
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(dG)
	if dG == 0 {
		p = W
		u = bp
		goto e
	}
	Y = 3
	br = f + Y
	Z = e - Y
	aa = 0
	bs = g + Y
	if base.B2i32(bs&Y == aa)|base.B2i32(Z == aa) != aa {
		l = Z
		o = bs
		n = br
		C = base.B2i32(Z != aa)
		goto h
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dH)
	if dH == 0 {
		p = Z
		u = br
		goto e
	}
	bt = 4
	dI = e - bt
	l = dI
	o = g + bt
	n = f + bt
	C = base.B2i32(dI != 0)
	goto h
cy:
	p = l
	u = n
	goto e
cC:
	p = bz
	u = af
	goto e
cD:
	base.MemoryFill(m, u, int32(0), p)
	goto cE
cs:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dS
	m.StepsLeft = b - 1
	gT = Fn6314(m, f, e, h+12, g)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT != 0 {
		k = e
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6511(m, gV)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, f, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ag = dS
	goto j
P:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if g5 != 0 {
		d = aN
		goto b
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8495031)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g8
	m.StepsLeft = b - 1
	Fn11752(m, 6, 147, 8512575, c+48)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn9809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, tV, aU, tW, tX, tY, tZ, t0, lv, t1, t2, t3, t4, t5, t6, t7 int32
	var lw, t8, t9, ua, ub, uc, ud, ue, uf, lx, ug, uh, ly, bK, lz, ui int32
	var lA, lB, lC, uj, uk, lD, ul, um, aV, un, lE, uo, up, lF, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, lG, lH, uz, uA, uB, aW, uC, lI, lJ int32
	var bL, uD, n, lK, lL, uE, uF, uG, uH, uI, bM, uJ, lM, uK, uL, uM int32
	var uN, uO, uP, uQ, uR, uS, J, uT, uU, uV, uW, aJ, uX, uY, uZ, u0 int32
	var u1, u2, u3, u4, lN, u5, u6, u7, u8, u9, va, lO, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, lP, vl, vm, vn, vo, vp, vq, lQ, vr, vs int32
	var vt, vu, vv, vw, vx, vy, vz, vA, lR, vB, vC, vD, vE, vF, vG, vH int32
	var vI, lS, aX, bN, vJ, vK, vL, vM, aY, aZ, lT, lU, a0, lV, lW, lX int32
	var lY, vN, vO, vP, vQ, a1, a2, a3, lZ, l4, vR, vS, vT, a4, vU, I int32
	var l5, vV, vW, vX, bO, l6, l7, bP, bQ, l8, l9, bR, ma, mb, mc, md int32
	var me, bS, mf, aO, vY, Z, a5, bT, mg, a6, mh, a7, mi, mj, mk, ml int32
	var mm, mn, mo, bU, mp, K, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, bV, L, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, a8, a9, bW, mX, ba, mY, mZ int32
	var m0, m1, m2, m3, m4, vZ, aa, m5, bb, bX, m6, bc, m7, bd, m8, m9 int32
	var na, nb, nc, nd, ne, bY, nf, N, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, bZ, O, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, be, bf, b0, nN, bg int32
	var nO, nP, nQ, nR, nS, nT, nU, aM, bh, bi, nV, v0, nW, nX, ab, bj int32
	var nY, b1, nZ, n0, aP, v1, bk, v2, n1, b2, n2, aQ, v3, ac, bl, b3 int32
	var n3, bm, n4, bn, n5, n6, n7, n8, n9, oa, ob, b4, oc, P, od, oe int32
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, b5, Q int32
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int32
	var oJ, bo, bp, b6, oK, bq, oL, oM, oN, oO, oP, oQ, oR, v4, ad, oS int32
	var br, b7, oT, bs, oU, bt, oV, oW, oX, oY, oZ, o0, o1, b8, o2, R int32
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var b9, S, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, bu, bv, ca, pA, bw, pB, pC, pD, pE, pF, pG, pH, v5 int32
	var pI, v6, v7, pJ, pK, pL, aN, cb, cc, cd, v8, v9, X, pM, bx, ce int32
	var pN, by, pO, bz, pP, pQ, pR, pS, pT, pU, pV, bA, bB, pW, pX, bC int32
	var pY, pZ, p0, p1, p2, p3, p4, cf, p5, T, p6, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, cg, U, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, bD, bE, ch int32
	var qD, bF, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, wa, aR, ci, qO int32
	var cj, wb, qP, qQ, wc, wd, we, wf, ae, ck, qR, qS, qT, qU, cl, qV int32
	var bG, qW, aS, bH, qX, qY, qZ, q0, q1, q2, q3, q4, cm, q5, wg, wh int32
	var wi, wj, wk, wl, q6, q7, wm, wn, wo, V int32
	var wp, wq, wr, ws, wt, wu, wv, ww, aK, q8, Y, cn, q9, ra, rb, aL int64
	var wx, wy, co, rc, wz, wA, wB, wC, wD, wE, wF, wG, cp, rd, c, o int64
	var p, cq, wH, af, cr, re, cs, ag, ct, cu, ah, cv, cw, rf, cx, wI int64
	var cy, rg, cz, cA, cB, cC, cD, cE, cF, rh, cG, wJ, cH, ri, cI, cJ int64
	var cK, cL, cM, cN, rj, cO, wK, cP, rk, cQ, cR, cS, cT, cU, cV, cW int64
	var rl, cX, rm, cY, cZ, c0, c1, c2, c3, c4, rn, c5, ro, c6, c7, c8 int64
	var c9, da, db, rp, dc, rq, dd, de, df, dg, dh, rr, di, rs, dj, rt int64
	var d, q, r, dk, wL, ai, dl, ru, dm, aj, dn, do, ak, dp, dq, rv int64
	var dr, wM, ds, rw, dt, du, dv, dw, dx, dy, dz, rx, dA, wN, dB, ry int64
	var dC, dD, dE, dF, dG, dH, rz, dI, wO, dJ, rA, dK, dL, dM, dN, dO int64
	var dP, dQ, rB, dR, rC, dS, dT, dU, dV, dW, dX, dY, rD, dZ, rE, d0 int64
	var d1, d2, d3, d4, d5, rF, d6, rG, d7, d8, d9, ea, eb, rH, ec, rI int64
	var wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4 int64
	var ed, rJ, e, s, t, ee, w5, al, ef, rK, eg, am, eh, ei, an, ej int64
	var ek, rL, el, w6, em, rM, en, eo, ep, eq, er, es, et, rN, eu, w7 int64
	var ev, rO, ew, ex, ey, ez, eA, eB, rP, eC, w8, eD, rQ, eE, eF, eG int64
	var eH, eI, eJ, eK, rR, eL, rS, eM, eN, eO, eP, eQ, eR, eS, rT, eT int64
	var rU, eU, eV, eW, eX, eY, eZ, rV, e0, rW, e1, e2, e3, e4, e5, rX int64
	var e6, rY, e7, rZ, f, u, v, e8, w9, ao, e9, r0, fa, ap, fb, fc int64
	var aq, fd, fe, r1, ff, xa, fg, r2, fh, fi, fj, fk, fl, fm, fn, r3 int64
	var fo, xb, fp, r4, fq, fr, fs, ft, fu, fv, r5, fw, xc, fx, r6, fy int64
	var fz, fA, fB, fC, fD, fE, r7, fF, r8, fG, fH, fI, fJ, fK, fL, fM int64
	var r9, fN, sa, fO, fP, fQ, fR, fS, fT, sb, fU, sc, fV, fW, fX, fY int64
	var fZ, sd, f0, se, xd, xe, xf, xg, xh, xi, xj, xk, f1, bI, sf, xl int64
	var xm, xn, xo, xp, xq, xr, xs, f2, sg, g, w, x, f3, xt, ar, f4 int64
	var sh, f5, as, f6, f7, at, f8, f9, si, ga, xu, gb, sj, gc, gd, ge int64
	var gf, gg, gh, gi, sk, gj, xv, gk, sl, gl, gm, gn, gp, gq, gr, sm int64
	var gs, xw, gt, sn, gu, gv, gw, gx, gy, gz, gA, so, gB, sp, gC, gD int64
	var gE, gF, gG, gH, gI, sq, gJ, sr, gK, gL, gM, gN, gO, gP, ss, gQ int64
	var st, gR, gS, gT, gU, gV, su, gW, sv, gX, sw, h, y, z, gY, xx int64
	var au, gZ, sx, g0, av, g1, g2, aw, g3, g4, sy, g5, xy, g6, sz, g7 int64
	var g8, g9, ha, hb, hc, hd, sA, he, xz, hf, sB, hg, hh, hi, hj, hk int64
	var hl, sC, hm, xA, hn, sD, ho, hp, hq, hr, hs, ht, hu, sE, hv, sF int64
	var hw, hx, hy, hz, hA, hB, hC, sG, hD, sH, hE, hF, hG, hH, hI, hJ int64
	var sI, hK, sJ, hL, hM, hN, hO, hP, sK, hQ, sL, xB, xC, xD, xE, xF int64
	var xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, hR, sM, i, A, B int64
	var hS, xR, ax, hT, sN, hU, ay, hV, hW, az, hX, hY, sO, hZ, xS, h0 int64
	var sP, h1, h2, h3, h4, h5, h6, h7, sQ, h8, xT, h9, sR, ia, ib, ic int64
	var id, ie, ig, sS, ih, xU, ii, sT, ij, ik, il, im, in, io, ip, sU int64
	var iq, sV, ir, is, it, iu, iv, iw, ix, sW, iy, sX, iz, iA, iB, iC int64
	var iD, iE, sY, iF, sZ, iG, iH, iI, iJ, iK, s0, iL, s1, iM, s2, j int64
	var C, D, iN, xV, aA, iO, s3, iP, aB, iQ, iR, aC, iS, iT, s4, iU int64
	var xW, iV, s5, iW, iX, iY, iZ, i0, i1, i2, s6, i3, xX, i4, s7, i5 int64
	var i6, i7, i8, i9, ja, s8, jb, xY, jc, s9, jd, je, jf, jg, jh, ji int64
	var jj, ta, jk, tb, jl, jm, jn, jo, jp, jq, jr, tc, js, td, jt, ju int64
	var jv, jw, jx, jy, te, jz, tf, jA, jB, jC, jD, jE, tg, jF, th, xZ int64
	var x0, x1, x2, x3, x4, x5, x6, ti, tj, tk, bJ, aT, tl, tm, x7, x8 int64
	var x9, ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, jG int64
	var tn, k, E, F, jH, yo, aD, jI, to, jJ, aE, jK, jL, aF, jM, jN int64
	var tp, jO, yp, jP, tq, jQ, jR, jS, jT, jU, jV, jW, tr, jX, yq, jY int64
	var ts, jZ, j0, j1, j2, j3, j4, tt, j5, yr, j6, tu, j7, j8, j9, ka int64
	var kb, kc, kd, tv, ke, tw, kf, kg, kh, ki, kj, kk, kl, tx, km, ty int64
	var kn, ko, kp, kq, kr, ks, tz, kt, tA, ku, kv, kw, kx, ky, tB, kz int64
	var tC, kA, tD, l, G, H, kB, ys, aG, kC, tE, kD, aH, kE, kF, aI int64
	var kG, kH, tF, kI, yt, kJ, tG, kK, kL, kM, kN, kO, kP, kQ, tH, kR int64
	var yu, kS, tI, kT, kU, kV, kW, kX, kY, tJ, kZ, yv, k0, tK, k1, k2 int64
	var k3, k4, k5, k6, k7, tL, k8, tM, k9, la, lb, lc, ld, le, lf, tN int64
	var lg, tO, lh, li, lj, lk, ll, lm, tP, ln, tQ, lo, lp, lq, lr, ls int64
	var tR, lt, tS, yw, yx, yy, yz, yA, yB, yC, yD, tT, lu, tU, yE, yF int64
	var yG, yH, yI, yJ, yK, yL, yM int64
	_ = vE
	W = 0
	tV = m.G0
	aU = tV - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	tW = Fn9810(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if tW == 0 {
		V = W
		goto c
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if tY != 0 {
		goto g
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lv = Fn8662(m, tZ, 8795154, t0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lv
	if lv != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11752(m, 57, 150, 8795141, 0)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	V = W
c:
	m.G0 = aU + 16
	m.StepsLeft = b
	return V
a:
	m.StepsLeft = b
	return 0
g:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t5 != 0 {
		goto h
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	lw = Fn8464(m, t6, 8943177, t7)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = lw
	if lw != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11752(m, 57, 129, 8943164, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	V = W
	goto c
h:
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uc != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	lx = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 131, lx, lx)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	V = W
	goto c
s:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uh != l2 {
		goto t
	}
u:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 3 <= uint32(uq) {
		goto v
	}
	uu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 <= uint32(uu) {
		goto w
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(lG) < uint32(lH<<3) {
		goto x
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aW
	uC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = uC
	lI = 2
	lJ = lH << (uint(lI) % 32)
	bL = base.I32_div_u_s(lG, lJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bL * lJ
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bL << (uint(lI) % 32)
	uD = m.G0
	n = uD - 1104
	m.G0 = n
	if l0 == aW {
		a4 = aW
		goto e
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 4194303 < uint32(lK) {
		a4 = aW
		goto e
	}
	lL = lK << 10
	uE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uE != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	uH = Fn11755(m, lL, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	bM = uH
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bM
	if bM == 0 {
		goto A
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	uO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	uP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	uQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	J = Fn8446(m)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	uU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	uV = Fn8453(m, J, uU, 0)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if uV != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uS
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	aJ = n + 80
	m.StepsLeft = b - 1
	uX = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if uX != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uR
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 1
	m.StepsLeft = b - 1
	uZ = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	if uZ != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uQ
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 2
	m.StepsLeft = b - 1
	u1 = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	if u1 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uP
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 3
	m.StepsLeft = b - 1
	u3 = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if u3 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uO
	lN = 4
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = lN
	m.StepsLeft = b - 1
	u5 = Fn8454(m, J, aJ, lN)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	if u5 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uN
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 5
	m.StepsLeft = b - 1
	u7 = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if u7 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = uM
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 6
	m.StepsLeft = b - 1
	u9 = Fn8454(m, J, aJ, 4)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	if u9 != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 7
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lO == 0 {
		goto i
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	vc = Fn8454(m, J, lO, vb)
	a = m.M
	b = m.StepsLeft
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	if vc != 1 {
		goto b
	}
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ve == 0 {
		goto i
	}
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn6420(m, vf, vg)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
i:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vi
	m.StepsLeft = b - 1
	vj = Fn8454(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	if vj != 1 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lP != 0 {
		goto B
	}
C:
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vo
	m.StepsLeft = b - 1
	vp = Fn8454(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	if vp != 1 {
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if lQ == 0 {
		goto j
	}
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	vs = Fn8454(m, J, lQ, vr)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if vs != 1 {
		goto b
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vu == 0 {
		goto j
	}
	vv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	vw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6420(m, vv, vw)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = vy
	m.StepsLeft = b - 1
	vz = Fn8454(m, J, n+80, 4)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	if vz != 1 {
		goto b
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if lR != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 64
	m.StepsLeft = b - 1
	vE = Fn8456(m, J, n, n+76)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn8447(m, J)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, n - -64, 8)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	vI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if vI != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn6420(m, n+80, 1024)
	a = m.M
	b = m.StepsLeft
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, n, 72)
	a = m.M
	b = m.StepsLeft
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	a4 = 1
e:
	m.G0 = n + 1104
	if a4 == 0 {
		V = W
		goto c
	}
	vU = m.G0
	I = vU - 3072
	m.G0 = I
	l5 = 1
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if vV != l5 {
		goto H
	}
	vW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if vW == 0 {
		cj = l5
		goto k
	}
	vX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bO = vX
	aK = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = 0
	l6 = base.B2i32(aK != q8)
	l7 = bO
	bP = bO
	bQ = 0
	Y = q8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l7 == 0 {
		goto K
	}
	cn = 0
	q9 = 1
	ra = (Y | aK) & 4294967295
	rb = Y + q9
	l8 = base.I32_wrap_i64(Y)
	l9 = bP
	bR = 0
	aL = cn
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = 1024
	base.MemoryFill(m, I+ma, int32(0), ma)
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	mc = mb - 1
	switch mc {
	case 0:
		goto l
	case 1:
		goto M
	default:
	}
m:
	co = 0
	if ra != co {
		aM = 0
		f1 = co
		goto n
	}
	me = 2
	if 1 < uint32(mc) {
		aM = me
		f1 = co
		goto n
	}
	rc = 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = rc
	bS = 1024
	mf = 2048
	aO = I + mf
	vY = m.G0
	Z = vY - mf
	m.G0 = Z
	base.MemoryCopy(m, Z+bS, I+bS, bS)
	a5 = -1024
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 1024
	mg = Z + bT
	a6 = mg + a5
	mh = a6 + bT
	wz = *(*int64)(unsafe.Add(a, uint32(mh)))
	a7 = I + a5
	wA = *(*int64)(unsafe.Add(a, uint32(a7+bT)))
	*(*int64)(unsafe.Add(a, uint32(mh))) = wz ^ wA
	mi = 1032
	mj = a6 + mi
	wB = *(*int64)(unsafe.Add(a, uint32(mj)))
	wC = *(*int64)(unsafe.Add(a, uint32(a7+mi)))
	*(*int64)(unsafe.Add(a, uint32(mj))) = wB ^ wC
	mk = 1040
	ml = a6 + mk
	wD = *(*int64)(unsafe.Add(a, uint32(ml)))
	wE = *(*int64)(unsafe.Add(a, uint32(a7+mk)))
	*(*int64)(unsafe.Add(a, uint32(ml))) = wD ^ wE
	mm = 1048
	mn = a6 + mm
	wF = *(*int64)(unsafe.Add(a, uint32(mn)))
	wG = *(*int64)(unsafe.Add(a, uint32(a7+mm)))
	*(*int64)(unsafe.Add(a, uint32(mn))) = wF ^ wG
	mo = a5 + 32
	if mo != 0 {
		a5 = mo
		goto N
	}
	base.MemoryCopy(m, Z, mg, int32(1024))
	bU = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = 1024
	K = Z + mp + bU
	mq = K + 56
	cp = *(*int64)(unsafe.Add(a, uint32(mq)))
	mr = K + 24
	rd = *(*int64)(unsafe.Add(a, uint32(mr)))
	c = 1
	o = 8589934590
	p = 4294967295
	cq = cp + rd + rd<<(uint(c)%64)&o*(cp&p)
	ms = K + 120
	wH = *(*int64)(unsafe.Add(a, uint32(ms)))
	af = 32
	cr = base.I64_rotl(cq^wH, af)
	mt = K + 88
	re = *(*int64)(unsafe.Add(a, uint32(mt)))
	cs = cr + re + re<<(uint(c)%64)&o*(cr&p)
	ag = 40
	ct = base.I64_rotl(cs^cp, ag)
	cu = ct + cq + cq<<(uint(c)%64)&o*(ct&p)
	ah = 48
	cv = base.I64_rotl(cu^cr, ah)
	mu = K + 40
	cw = *(*int64)(unsafe.Add(a, uint32(mu)))
	mv = K + 8
	rf = *(*int64)(unsafe.Add(a, uint32(mv)))
	cx = cw + rf + rf<<(uint(c)%64)&o*(cw&p)
	mw = K + 104
	wI = *(*int64)(unsafe.Add(a, uint32(mw)))
	cy = base.I64_rotl(cx^wI, af)
	mx = K + 72
	rg = *(*int64)(unsafe.Add(a, uint32(mx)))
	cz = cy + rg + rg<<(uint(c)%64)&o*(cy&p)
	cA = base.I64_rotl(cz^cw, ag)
	cB = cA + cx + cx<<(uint(c)%64)&o*(cA&p)
	cC = base.I64_rotl(cB^cy, ah)
	cD = cC + cz + cz<<(uint(c)%64)&o*(cC&p)
	cE = base.I64_rotl(cD^cA, c)
	my = K + 32
	cF = *(*int64)(unsafe.Add(a, uint32(my)))
	rh = *(*int64)(unsafe.Add(a, uint32(K)))
	cG = cF + rh + rh<<(uint(c)%64)&o*(cF&p)
	mz = K + 96
	wJ = *(*int64)(unsafe.Add(a, uint32(mz)))
	cH = base.I64_rotl(cG^wJ, af)
	mA = K - -64
	ri = *(*int64)(unsafe.Add(a, uint32(mA)))
	cI = cH + ri + ri<<(uint(c)%64)&o*(cH&p)
	cJ = base.I64_rotl(cI^cF, ag)
	cK = cJ + cG + cG<<(uint(c)%64)&o*(cJ&p)
	cL = cE + cK + cK<<(uint(c)%64)&o*(cE&p)
	cM = base.I64_rotl(cv^cL, af)
	mB = K + 48
	cN = *(*int64)(unsafe.Add(a, uint32(mB)))
	mC = K + 16
	rj = *(*int64)(unsafe.Add(a, uint32(mC)))
	cO = cN + rj + rj<<(uint(c)%64)&o*(cN&p)
	mD = K + 112
	wK = *(*int64)(unsafe.Add(a, uint32(mD)))
	cP = base.I64_rotl(cO^wK, af)
	mE = K + 80
	rk = *(*int64)(unsafe.Add(a, uint32(mE)))
	cQ = cP + rk + rk<<(uint(c)%64)&o*(cP&p)
	cR = base.I64_rotl(cQ^cN, ag)
	cS = cR + cO + cO<<(uint(c)%64)&o*(cR&p)
	cT = base.I64_rotl(cS^cP, ah)
	cU = cT + cQ + cQ<<(uint(c)%64)&o*(cT&p)
	cV = cM + cU + cU<<(uint(c)%64)&o*(cM&p)
	cW = base.I64_rotl(cV^cE, ag)
	rl = cW + cL + cL<<(uint(c)%64)&o*(cW&p)
	*(*int64)(unsafe.Add(a, uint32(K))) = rl
	cX = base.I64_rotl(rl^cM, ah)
	*(*int64)(unsafe.Add(a, uint32(ms))) = cX
	rm = cX + cV + cV<<(uint(c)%64)&o*(cX&p)
	*(*int64)(unsafe.Add(a, uint32(mE))) = rm
	*(*int64)(unsafe.Add(a, uint32(mu))) = base.I64_rotl(cW^rm, c)
	cY = cv + cs + cs<<(uint(c)%64)&o*(cv&p)
	cZ = base.I64_rotl(cU^cR, c)
	c0 = cZ + cB + cB<<(uint(c)%64)&o*(cZ&p)
	c1 = base.I64_rotl(cK^cH, ah)
	c2 = base.I64_rotl(c0^c1, af)
	c3 = cY + c2 + c2<<(uint(c)%64)&o*(cY&p)
	c4 = base.I64_rotl(c3^cZ, ag)
	rn = c4 + c0 + c0<<(uint(c)%64)&o*(c4&p)
	c5 = base.I64_rotl(rn^c2, ah)
	*(*int64)(unsafe.Add(a, uint32(mz))) = c5
	*(*int64)(unsafe.Add(a, uint32(mv))) = rn
	ro = c5 + c3 + c3<<(uint(c)%64)&o*(c5&p)
	*(*int64)(unsafe.Add(a, uint32(mt))) = ro
	*(*int64)(unsafe.Add(a, uint32(mB))) = base.I64_rotl(ro^c4, c)
	c6 = base.I64_rotl(cY^ct, c)
	c7 = c6 + cS + cS<<(uint(c)%64)&o*(c6&p)
	c8 = base.I64_rotl(c7^cC, af)
	c9 = c1 + cI + cI<<(uint(c)%64)&o*(c1&p)
	da = c8 + c9 + c9<<(uint(c)%64)&o*(c8&p)
	db = base.I64_rotl(da^c6, ag)
	rp = db + c7 + c7<<(uint(c)%64)&o*(db&p)
	dc = base.I64_rotl(rp^c8, ah)
	*(*int64)(unsafe.Add(a, uint32(mw))) = dc
	*(*int64)(unsafe.Add(a, uint32(mC))) = rp
	rq = dc + da + da<<(uint(c)%64)&o*(dc&p)
	*(*int64)(unsafe.Add(a, uint32(mA))) = rq
	*(*int64)(unsafe.Add(a, uint32(mq))) = base.I64_rotl(rq^db, c)
	dd = base.I64_rotl(c9^cJ, c)
	de = cu + dd + dd<<(uint(c)%64)&o*(cu&p)
	df = base.I64_rotl(de^cT, af)
	dg = df + cD + cD<<(uint(c)%64)&o*(df&p)
	dh = base.I64_rotl(dg^dd, ag)
	rr = dh + de + de<<(uint(c)%64)&o*(dh&p)
	di = base.I64_rotl(rr^df, ah)
	*(*int64)(unsafe.Add(a, uint32(mD))) = di
	*(*int64)(unsafe.Add(a, uint32(mr))) = rr
	rs = dg + di + dg<<(uint(c)%64)&o*(di&p)
	*(*int64)(unsafe.Add(a, uint32(mx))) = rs
	*(*int64)(unsafe.Add(a, uint32(my))) = base.I64_rotl(dh^rs, c)
	mF = bU + 128
	if mF != mp {
		bU = mF
		goto O
	}
	bV = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = Z + 1024 + bV
	mG = L + 392
	dj = *(*int64)(unsafe.Add(a, uint32(mG)))
	mH = L + 136
	rt = *(*int64)(unsafe.Add(a, uint32(mH)))
	d = 1
	q = 8589934590
	r = 4294967295
	dk = dj + rt + rt<<(uint(d)%64)&q*(dj&r)
	mI = L + 904
	wL = *(*int64)(unsafe.Add(a, uint32(mI)))
	ai = 32
	dl = base.I64_rotl(dk^wL, ai)
	mJ = L + 648
	ru = *(*int64)(unsafe.Add(a, uint32(mJ)))
	dm = dl + ru + ru<<(uint(d)%64)&q*(dl&r)
	aj = 40
	dn = base.I64_rotl(dm^dj, aj)
	do = dn + dk + dk<<(uint(d)%64)&q*(dn&r)
	ak = 48
	dp = base.I64_rotl(do^dl, ak)
	mK = L + 264
	dq = *(*int64)(unsafe.Add(a, uint32(mK)))
	mL = L + 8
	rv = *(*int64)(unsafe.Add(a, uint32(mL)))
	dr = dq + rv + rv<<(uint(d)%64)&q*(dq&r)
	mM = L + 776
	wM = *(*int64)(unsafe.Add(a, uint32(mM)))
	ds = base.I64_rotl(dr^wM, ai)
	mN = L + 520
	rw = *(*int64)(unsafe.Add(a, uint32(mN)))
	dt = ds + rw + rw<<(uint(d)%64)&q*(ds&r)
	du = base.I64_rotl(dt^dq, aj)
	dv = du + dr + dr<<(uint(d)%64)&q*(du&r)
	dw = base.I64_rotl(dv^ds, ak)
	dx = dw + dt + dt<<(uint(d)%64)&q*(dw&r)
	dy = base.I64_rotl(dx^du, d)
	mO = L + 256
	dz = *(*int64)(unsafe.Add(a, uint32(mO)))
	rx = *(*int64)(unsafe.Add(a, uint32(L)))
	dA = dz + rx + rx<<(uint(d)%64)&q*(dz&r)
	mP = L + 768
	wN = *(*int64)(unsafe.Add(a, uint32(mP)))
	dB = base.I64_rotl(dA^wN, ai)
	mQ = L + 512
	ry = *(*int64)(unsafe.Add(a, uint32(mQ)))
	dC = dB + ry + ry<<(uint(d)%64)&q*(dB&r)
	dD = base.I64_rotl(dC^dz, aj)
	dE = dD + dA + dA<<(uint(d)%64)&q*(dD&r)
	dF = dy + dE + dE<<(uint(d)%64)&q*(dy&r)
	dG = base.I64_rotl(dp^dF, ai)
	mR = L + 384
	dH = *(*int64)(unsafe.Add(a, uint32(mR)))
	mS = 128
	mT = L + mS
	rz = *(*int64)(unsafe.Add(a, uint32(mT)))
	dI = dH + rz + rz<<(uint(d)%64)&q*(dH&r)
	mU = L + 896
	wO = *(*int64)(unsafe.Add(a, uint32(mU)))
	dJ = base.I64_rotl(dI^wO, ai)
	mV = L + 640
	rA = *(*int64)(unsafe.Add(a, uint32(mV)))
	dK = dJ + rA + rA<<(uint(d)%64)&q*(dJ&r)
	dL = base.I64_rotl(dK^dH, aj)
	dM = dL + dI + dI<<(uint(d)%64)&q*(dL&r)
	dN = base.I64_rotl(dM^dJ, ak)
	dO = dN + dK + dK<<(uint(d)%64)&q*(dN&r)
	dP = dG + dO + dO<<(uint(d)%64)&q*(dG&r)
	dQ = base.I64_rotl(dP^dy, aj)
	rB = dQ + dF + dF<<(uint(d)%64)&q*(dQ&r)
	*(*int64)(unsafe.Add(a, uint32(L))) = rB
	dR = base.I64_rotl(rB^dG, ak)
	*(*int64)(unsafe.Add(a, uint32(mI))) = dR
	rC = dR + dP + dP<<(uint(d)%64)&q*(dR&r)
	*(*int64)(unsafe.Add(a, uint32(mV))) = rC
	*(*int64)(unsafe.Add(a, uint32(mK))) = base.I64_rotl(dQ^rC, d)
	dS = dp + dm + dm<<(uint(d)%64)&q*(dp&r)
	dT = base.I64_rotl(dO^dL, d)
	dU = dT + dv + dv<<(uint(d)%64)&q*(dT&r)
	dV = base.I64_rotl(dE^dB, ak)
	dW = base.I64_rotl(dU^dV, ai)
	dX = dS + dW + dW<<(uint(d)%64)&q*(dS&r)
	dY = base.I64_rotl(dX^dT, aj)
	rD = dY + dU + dU<<(uint(d)%64)&q*(dY&r)
	dZ = base.I64_rotl(rD^dW, ak)
	*(*int64)(unsafe.Add(a, uint32(mP))) = dZ
	*(*int64)(unsafe.Add(a, uint32(mL))) = rD
	rE = dZ + dX + dX<<(uint(d)%64)&q*(dZ&r)
	*(*int64)(unsafe.Add(a, uint32(mJ))) = rE
	*(*int64)(unsafe.Add(a, uint32(mR))) = base.I64_rotl(rE^dY, d)
	d0 = base.I64_rotl(dS^dn, d)
	d1 = d0 + dM + dM<<(uint(d)%64)&q*(d0&r)
	d2 = base.I64_rotl(d1^dw, ai)
	d3 = dV + dC + dC<<(uint(d)%64)&q*(dV&r)
	d4 = d2 + d3 + d3<<(uint(d)%64)&q*(d2&r)
	d5 = base.I64_rotl(d4^d0, aj)
	rF = d5 + d1 + d1<<(uint(d)%64)&q*(d5&r)
	d6 = base.I64_rotl(rF^d2, ak)
	*(*int64)(unsafe.Add(a, uint32(mM))) = d6
	*(*int64)(unsafe.Add(a, uint32(mT))) = rF
	rG = d6 + d4 + d4<<(uint(d)%64)&q*(d6&r)
	*(*int64)(unsafe.Add(a, uint32(mQ))) = rG
	*(*int64)(unsafe.Add(a, uint32(mG))) = base.I64_rotl(rG^d5, d)
	d7 = base.I64_rotl(d3^dD, d)
	d8 = do + d7 + d7<<(uint(d)%64)&q*(do&r)
	d9 = base.I64_rotl(d8^dN, ai)
	ea = d9 + dx + dx<<(uint(d)%64)&q*(d9&r)
	eb = base.I64_rotl(ea^d7, aj)
	rH = eb + d8 + d8<<(uint(d)%64)&q*(eb&r)
	ec = base.I64_rotl(rH^d9, ak)
	*(*int64)(unsafe.Add(a, uint32(mU))) = ec
	*(*int64)(unsafe.Add(a, uint32(mH))) = rH
	rI = ea + ec + ea<<(uint(d)%64)&q*(ec&r)
	*(*int64)(unsafe.Add(a, uint32(mN))) = rI
	*(*int64)(unsafe.Add(a, uint32(mO))) = base.I64_rotl(eb^rI, d)
	mW = bV + 16
	if mW != mS {
		bV = mW
		goto P
	}
	base.MemoryCopy(m, aO, Z, int32(1024))
	a8 = -1024
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + aO
	bW = 1024
	mX = a9 + bW
	wP = *(*int64)(unsafe.Add(a, uint32(mX)))
	ba = Z + bW + a8
	wQ = *(*int64)(unsafe.Add(a, uint32(ba+bW)))
	*(*int64)(unsafe.Add(a, uint32(mX))) = wP ^ wQ
	mY = 1032
	mZ = a9 + mY
	wR = *(*int64)(unsafe.Add(a, uint32(mZ)))
	wS = *(*int64)(unsafe.Add(a, uint32(ba+mY)))
	*(*int64)(unsafe.Add(a, uint32(mZ))) = wR ^ wS
	m0 = 1040
	m1 = a9 + m0
	wT = *(*int64)(unsafe.Add(a, uint32(m1)))
	wU = *(*int64)(unsafe.Add(a, uint32(ba+m0)))
	*(*int64)(unsafe.Add(a, uint32(m1))) = wT ^ wU
	m2 = 1048
	m3 = a9 + m2
	wV = *(*int64)(unsafe.Add(a, uint32(m3)))
	wW = *(*int64)(unsafe.Add(a, uint32(ba+m2)))
	*(*int64)(unsafe.Add(a, uint32(m3))) = wV ^ wW
	m4 = a8 + 32
	if m4 != 0 {
		a8 = m4
		goto Q
	}
	m.G0 = Z + 2048
	vZ = m.G0
	aa = vZ - 2048
	m.G0 = aa
	m5 = 1024
	base.MemoryCopy(m, aa+m5, aO, m5)
	bb = -1024
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 1024
	m6 = aa + bX
	bc = m6 + bb
	m7 = bc + bX
	wX = *(*int64)(unsafe.Add(a, uint32(m7)))
	bd = I + bb
	wY = *(*int64)(unsafe.Add(a, uint32(bd+bX)))
	*(*int64)(unsafe.Add(a, uint32(m7))) = wX ^ wY
	m8 = 1032
	m9 = bc + m8
	wZ = *(*int64)(unsafe.Add(a, uint32(m9)))
	w0 = *(*int64)(unsafe.Add(a, uint32(bd+m8)))
	*(*int64)(unsafe.Add(a, uint32(m9))) = wZ ^ w0
	na = 1040
	nb = bc + na
	w1 = *(*int64)(unsafe.Add(a, uint32(nb)))
	w2 = *(*int64)(unsafe.Add(a, uint32(bd+na)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = w1 ^ w2
	nc = 1048
	nd = bc + nc
	w3 = *(*int64)(unsafe.Add(a, uint32(nd)))
	w4 = *(*int64)(unsafe.Add(a, uint32(bd+nc)))
	*(*int64)(unsafe.Add(a, uint32(nd))) = w3 ^ w4
	ne = bb + 32
	if ne != 0 {
		bb = ne
		goto R
	}
	base.MemoryCopy(m, aa, m6, int32(1024))
	bY = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = 1024
	N = aa + nf + bY
	ng = N + 56
	ed = *(*int64)(unsafe.Add(a, uint32(ng)))
	nh = N + 24
	rJ = *(*int64)(unsafe.Add(a, uint32(nh)))
	e = 1
	s = 8589934590
	t = 4294967295
	ee = ed + rJ + rJ<<(uint(e)%64)&s*(ed&t)
	ni = N + 120
	w5 = *(*int64)(unsafe.Add(a, uint32(ni)))
	al = 32
	ef = base.I64_rotl(ee^w5, al)
	nj = N + 88
	rK = *(*int64)(unsafe.Add(a, uint32(nj)))
	eg = ef + rK + rK<<(uint(e)%64)&s*(ef&t)
	am = 40
	eh = base.I64_rotl(eg^ed, am)
	ei = eh + ee + ee<<(uint(e)%64)&s*(eh&t)
	an = 48
	ej = base.I64_rotl(ei^ef, an)
	nk = N + 40
	ek = *(*int64)(unsafe.Add(a, uint32(nk)))
	nl = N + 8
	rL = *(*int64)(unsafe.Add(a, uint32(nl)))
	el = ek + rL + rL<<(uint(e)%64)&s*(ek&t)
	nm = N + 104
	w6 = *(*int64)(unsafe.Add(a, uint32(nm)))
	em = base.I64_rotl(el^w6, al)
	nn = N + 72
	rM = *(*int64)(unsafe.Add(a, uint32(nn)))
	en = em + rM + rM<<(uint(e)%64)&s*(em&t)
	eo = base.I64_rotl(en^ek, am)
	ep = eo + el + el<<(uint(e)%64)&s*(eo&t)
	eq = base.I64_rotl(ep^em, an)
	er = eq + en + en<<(uint(e)%64)&s*(eq&t)
	es = base.I64_rotl(er^eo, e)
	no = N + 32
	et = *(*int64)(unsafe.Add(a, uint32(no)))
	rN = *(*int64)(unsafe.Add(a, uint32(N)))
	eu = et + rN + rN<<(uint(e)%64)&s*(et&t)
	np = N + 96
	w7 = *(*int64)(unsafe.Add(a, uint32(np)))
	ev = base.I64_rotl(eu^w7, al)
	nq = N - -64
	rO = *(*int64)(unsafe.Add(a, uint32(nq)))
	ew = ev + rO + rO<<(uint(e)%64)&s*(ev&t)
	ex = base.I64_rotl(ew^et, am)
	ey = ex + eu + eu<<(uint(e)%64)&s*(ex&t)
	ez = es + ey + ey<<(uint(e)%64)&s*(es&t)
	eA = base.I64_rotl(ej^ez, al)
	nr = N + 48
	eB = *(*int64)(unsafe.Add(a, uint32(nr)))
	ns = N + 16
	rP = *(*int64)(unsafe.Add(a, uint32(ns)))
	eC = eB + rP + rP<<(uint(e)%64)&s*(eB&t)
	nt = N + 112
	w8 = *(*int64)(unsafe.Add(a, uint32(nt)))
	eD = base.I64_rotl(eC^w8, al)
	nu = N + 80
	rQ = *(*int64)(unsafe.Add(a, uint32(nu)))
	eE = eD + rQ + rQ<<(uint(e)%64)&s*(eD&t)
	eF = base.I64_rotl(eE^eB, am)
	eG = eF + eC + eC<<(uint(e)%64)&s*(eF&t)
	eH = base.I64_rotl(eG^eD, an)
	eI = eH + eE + eE<<(uint(e)%64)&s*(eH&t)
	eJ = eA + eI + eI<<(uint(e)%64)&s*(eA&t)
	eK = base.I64_rotl(eJ^es, am)
	rR = eK + ez + ez<<(uint(e)%64)&s*(eK&t)
	*(*int64)(unsafe.Add(a, uint32(N))) = rR
	eL = base.I64_rotl(rR^eA, an)
	*(*int64)(unsafe.Add(a, uint32(ni))) = eL
	rS = eL + eJ + eJ<<(uint(e)%64)&s*(eL&t)
	*(*int64)(unsafe.Add(a, uint32(nu))) = rS
	*(*int64)(unsafe.Add(a, uint32(nk))) = base.I64_rotl(eK^rS, e)
	eM = ej + eg + eg<<(uint(e)%64)&s*(ej&t)
	eN = base.I64_rotl(eI^eF, e)
	eO = eN + ep + ep<<(uint(e)%64)&s*(eN&t)
	eP = base.I64_rotl(ey^ev, an)
	eQ = base.I64_rotl(eO^eP, al)
	eR = eM + eQ + eQ<<(uint(e)%64)&s*(eM&t)
	eS = base.I64_rotl(eR^eN, am)
	rT = eS + eO + eO<<(uint(e)%64)&s*(eS&t)
	eT = base.I64_rotl(rT^eQ, an)
	*(*int64)(unsafe.Add(a, uint32(np))) = eT
	*(*int64)(unsafe.Add(a, uint32(nl))) = rT
	rU = eT + eR + eR<<(uint(e)%64)&s*(eT&t)
	*(*int64)(unsafe.Add(a, uint32(nj))) = rU
	*(*int64)(unsafe.Add(a, uint32(nr))) = base.I64_rotl(rU^eS, e)
	eU = base.I64_rotl(eM^eh, e)
	eV = eU + eG + eG<<(uint(e)%64)&s*(eU&t)
	eW = base.I64_rotl(eV^eq, al)
	eX = eP + ew + ew<<(uint(e)%64)&s*(eP&t)
	eY = eW + eX + eX<<(uint(e)%64)&s*(eW&t)
	eZ = base.I64_rotl(eY^eU, am)
	rV = eZ + eV + eV<<(uint(e)%64)&s*(eZ&t)
	e0 = base.I64_rotl(rV^eW, an)
	*(*int64)(unsafe.Add(a, uint32(nm))) = e0
	*(*int64)(unsafe.Add(a, uint32(ns))) = rV
	rW = e0 + eY + eY<<(uint(e)%64)&s*(e0&t)
	*(*int64)(unsafe.Add(a, uint32(nq))) = rW
	*(*int64)(unsafe.Add(a, uint32(ng))) = base.I64_rotl(rW^eZ, e)
	e1 = base.I64_rotl(eX^ex, e)
	e2 = ei + e1 + e1<<(uint(e)%64)&s*(ei&t)
	e3 = base.I64_rotl(e2^eH, al)
	e4 = e3 + er + er<<(uint(e)%64)&s*(e3&t)
	e5 = base.I64_rotl(e4^e1, am)
	rX = e5 + e2 + e2<<(uint(e)%64)&s*(e5&t)
	e6 = base.I64_rotl(rX^e3, an)
	*(*int64)(unsafe.Add(a, uint32(nt))) = e6
	*(*int64)(unsafe.Add(a, uint32(nh))) = rX
	rY = e4 + e6 + e4<<(uint(e)%64)&s*(e6&t)
	*(*int64)(unsafe.Add(a, uint32(nn))) = rY
	*(*int64)(unsafe.Add(a, uint32(no))) = base.I64_rotl(e5^rY, e)
	nv = bY + 128
	if nv != nf {
		bY = nv
		goto S
	}
	bZ = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aa + 1024 + bZ
	nw = O + 392
	e7 = *(*int64)(unsafe.Add(a, uint32(nw)))
	nx = O + 136
	rZ = *(*int64)(unsafe.Add(a, uint32(nx)))
	f = 1
	u = 8589934590
	v = 4294967295
	e8 = e7 + rZ + rZ<<(uint(f)%64)&u*(e7&v)
	ny = O + 904
	w9 = *(*int64)(unsafe.Add(a, uint32(ny)))
	ao = 32
	e9 = base.I64_rotl(e8^w9, ao)
	nz = O + 648
	r0 = *(*int64)(unsafe.Add(a, uint32(nz)))
	fa = e9 + r0 + r0<<(uint(f)%64)&u*(e9&v)
	ap = 40
	fb = base.I64_rotl(fa^e7, ap)
	fc = fb + e8 + e8<<(uint(f)%64)&u*(fb&v)
	aq = 48
	fd = base.I64_rotl(fc^e9, aq)
	nA = O + 264
	fe = *(*int64)(unsafe.Add(a, uint32(nA)))
	nB = O + 8
	r1 = *(*int64)(unsafe.Add(a, uint32(nB)))
	ff = fe + r1 + r1<<(uint(f)%64)&u*(fe&v)
	nC = O + 776
	xa = *(*int64)(unsafe.Add(a, uint32(nC)))
	fg = base.I64_rotl(ff^xa, ao)
	nD = O + 520
	r2 = *(*int64)(unsafe.Add(a, uint32(nD)))
	fh = fg + r2 + r2<<(uint(f)%64)&u*(fg&v)
	fi = base.I64_rotl(fh^fe, ap)
	fj = fi + ff + ff<<(uint(f)%64)&u*(fi&v)
	fk = base.I64_rotl(fj^fg, aq)
	fl = fk + fh + fh<<(uint(f)%64)&u*(fk&v)
	fm = base.I64_rotl(fl^fi, f)
	nE = O + 256
	fn = *(*int64)(unsafe.Add(a, uint32(nE)))
	r3 = *(*int64)(unsafe.Add(a, uint32(O)))
	fo = fn + r3 + r3<<(uint(f)%64)&u*(fn&v)
	nF = O + 768
	xb = *(*int64)(unsafe.Add(a, uint32(nF)))
	fp = base.I64_rotl(fo^xb, ao)
	nG = O + 512
	r4 = *(*int64)(unsafe.Add(a, uint32(nG)))
	fq = fp + r4 + r4<<(uint(f)%64)&u*(fp&v)
	fr = base.I64_rotl(fq^fn, ap)
	fs = fr + fo + fo<<(uint(f)%64)&u*(fr&v)
	ft = fm + fs + fs<<(uint(f)%64)&u*(fm&v)
	fu = base.I64_rotl(fd^ft, ao)
	nH = O + 384
	fv = *(*int64)(unsafe.Add(a, uint32(nH)))
	nI = 128
	nJ = O + nI
	r5 = *(*int64)(unsafe.Add(a, uint32(nJ)))
	fw = fv + r5 + r5<<(uint(f)%64)&u*(fv&v)
	nK = O + 896
	xc = *(*int64)(unsafe.Add(a, uint32(nK)))
	fx = base.I64_rotl(fw^xc, ao)
	nL = O + 640
	r6 = *(*int64)(unsafe.Add(a, uint32(nL)))
	fy = fx + r6 + r6<<(uint(f)%64)&u*(fx&v)
	fz = base.I64_rotl(fy^fv, ap)
	fA = fz + fw + fw<<(uint(f)%64)&u*(fz&v)
	fB = base.I64_rotl(fA^fx, aq)
	fC = fB + fy + fy<<(uint(f)%64)&u*(fB&v)
	fD = fu + fC + fC<<(uint(f)%64)&u*(fu&v)
	fE = base.I64_rotl(fD^fm, ap)
	r7 = fE + ft + ft<<(uint(f)%64)&u*(fE&v)
	*(*int64)(unsafe.Add(a, uint32(O))) = r7
	fF = base.I64_rotl(r7^fu, aq)
	*(*int64)(unsafe.Add(a, uint32(ny))) = fF
	r8 = fF + fD + fD<<(uint(f)%64)&u*(fF&v)
	*(*int64)(unsafe.Add(a, uint32(nL))) = r8
	*(*int64)(unsafe.Add(a, uint32(nA))) = base.I64_rotl(fE^r8, f)
	fG = fd + fa + fa<<(uint(f)%64)&u*(fd&v)
	fH = base.I64_rotl(fC^fz, f)
	fI = fH + fj + fj<<(uint(f)%64)&u*(fH&v)
	fJ = base.I64_rotl(fs^fp, aq)
	fK = base.I64_rotl(fI^fJ, ao)
	fL = fG + fK + fK<<(uint(f)%64)&u*(fG&v)
	fM = base.I64_rotl(fL^fH, ap)
	r9 = fM + fI + fI<<(uint(f)%64)&u*(fM&v)
	fN = base.I64_rotl(r9^fK, aq)
	*(*int64)(unsafe.Add(a, uint32(nF))) = fN
	*(*int64)(unsafe.Add(a, uint32(nB))) = r9
	sa = fN + fL + fL<<(uint(f)%64)&u*(fN&v)
	*(*int64)(unsafe.Add(a, uint32(nz))) = sa
	*(*int64)(unsafe.Add(a, uint32(nH))) = base.I64_rotl(sa^fM, f)
	fO = base.I64_rotl(fG^fb, f)
	fP = fO + fA + fA<<(uint(f)%64)&u*(fO&v)
	fQ = base.I64_rotl(fP^fk, ao)
	fR = fJ + fq + fq<<(uint(f)%64)&u*(fJ&v)
	fS = fQ + fR + fR<<(uint(f)%64)&u*(fQ&v)
	fT = base.I64_rotl(fS^fO, ap)
	sb = fT + fP + fP<<(uint(f)%64)&u*(fT&v)
	fU = base.I64_rotl(sb^fQ, aq)
	*(*int64)(unsafe.Add(a, uint32(nC))) = fU
	*(*int64)(unsafe.Add(a, uint32(nJ))) = sb
	sc = fU + fS + fS<<(uint(f)%64)&u*(fU&v)
	*(*int64)(unsafe.Add(a, uint32(nG))) = sc
	*(*int64)(unsafe.Add(a, uint32(nw))) = base.I64_rotl(sc^fT, f)
	fV = base.I64_rotl(fR^fr, f)
	fW = fc + fV + fV<<(uint(f)%64)&u*(fc&v)
	fX = base.I64_rotl(fW^fB, ao)
	fY = fX + fl + fl<<(uint(f)%64)&u*(fX&v)
	fZ = base.I64_rotl(fY^fV, ap)
	sd = fZ + fW + fW<<(uint(f)%64)&u*(fZ&v)
	f0 = base.I64_rotl(sd^fX, aq)
	*(*int64)(unsafe.Add(a, uint32(nK))) = f0
	*(*int64)(unsafe.Add(a, uint32(nx))) = sd
	se = fY + f0 + fY<<(uint(f)%64)&u*(f0&v)
	*(*int64)(unsafe.Add(a, uint32(nD))) = se
	*(*int64)(unsafe.Add(a, uint32(nE))) = base.I64_rotl(fZ^se, f)
	nM = bZ + 16
	if nM != nI {
		bZ = nM
		goto T
	}
	base.MemoryCopy(m, aO, aa, int32(1024))
	be = -1024
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = be + aO
	b0 = 1024
	nN = bf + b0
	xd = *(*int64)(unsafe.Add(a, uint32(nN)))
	bg = aa + b0 + be
	xe = *(*int64)(unsafe.Add(a, uint32(bg+b0)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = xd ^ xe
	nO = 1032
	nP = bf + nO
	xf = *(*int64)(unsafe.Add(a, uint32(nP)))
	xg = *(*int64)(unsafe.Add(a, uint32(bg+nO)))
	*(*int64)(unsafe.Add(a, uint32(nP))) = xf ^ xg
	nQ = 1040
	nR = bf + nQ
	xh = *(*int64)(unsafe.Add(a, uint32(nR)))
	xi = *(*int64)(unsafe.Add(a, uint32(bg+nQ)))
	*(*int64)(unsafe.Add(a, uint32(nR))) = xh ^ xi
	nS = 1048
	nT = bf + nS
	xj = *(*int64)(unsafe.Add(a, uint32(nT)))
	xk = *(*int64)(unsafe.Add(a, uint32(bg+nS)))
	*(*int64)(unsafe.Add(a, uint32(nT))) = xj ^ xk
	nU = be + 32
	if nU != 0 {
		be = nU
		goto U
	}
	m.G0 = aa + 2048
	aM = me
	f1 = rc
n:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(aM) < uint32(bh) {
		goto V
	}
	aR = l9
W:
	tT = aL + 1
	if uint64(tT) < uint64(base.I64_extend_i32_u(aR)) {
		l9 = aR
		bR = bR + 1
		aL = tT
		goto L
	}
	ci = aR
	lu = rb
	qO = aR
X:
	if lu != 4 {
		l7 = qO
		bP = ci
		bQ = bQ + 1
		Y = lu
		goto J
	}
	tU = aK + 1
	yE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	if uint64(tU) < uint64(yE) {
		bO = ci
		aK = tU
		goto I
	}
	cj = 1
k:
	m.G0 = I + 3072
	if cj == 0 {
		goto Y
	}
	wf = m.G0
	ae = wf - 2048
	m.G0 = ae
	if l0 == 0 {
		goto f
	}
	ck = 1024
	qR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qT = qS << 10
	base.MemoryCopy(m, ae+ck, qR+qT-ck, ck)
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 2 <= uint32(qU) {
		goto Z
	}
aa:
	cm = 1024
	q5 = ae + cm
	base.MemoryCopy(m, ae, q5, cm)
	wg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn9815(m, wg, l1, wh, ae, cm)
	a = m.M
	b = m.StepsLeft
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, q5, 1024)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, ae, 1024)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q6 = wl << 10
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wm = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wm != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn11760(m, q7, q6, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
f:
	m.G0 = ae + 2048
	V = 1
	goto c
q:
	ud = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ud != 0 {
		goto s
	}
	goto r
t:
	if base.B2i32(l3 == 0)|0 != 0 {
		goto o
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ly == 0 {
		goto o
	}
	bK = l3
	lz = ly
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ui = Fn23706(m, 8656227, lz)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		goto ad
	}
	lA = bK + 20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	if lB != 0 {
		bK = lA
		lz = lB
		goto ac
	}
o:
	lC = 0
ae:
	if lC != 0 {
		goto af
	}
	um = m.G0
	aV = um - 16
	m.G0 = aV
	if uint32(l2) <= 3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	lF = 1
ah:
	m.G0 = aV + 16
	if lF == 0 {
		V = W
		goto c
	}
	goto u
ad:
	lC = bK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	lD = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 106, lD, lD)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	V = W
	goto c
ag:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	lE = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, lE, 8630424)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 4
	m.StepsLeft = b - 1
	Fn11752(m, 57, 217, 8419301, aV)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	lF = lE
	goto ah
v:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11752(m, 57, 125, 8686660, 0)
	a = m.M
	b = m.StepsLeft
	ut = m.ExcPending
	if ut != 0 {
		goto a
	}
	V = W
	goto c
w:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ux
	m.StepsLeft = b - 1
	Fn11752(m, 57, 234, 8399796, aU)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	V = W
	goto c
x:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8659622)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11752(m, 57, 235, 8502677, 0)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	V = W
	goto c
y:
	m.StepsLeft = b - 1
	uF = Fn6437(m, lL, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	bM = uF
	goto z
A:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	lM = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, lM, 8656355)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11752(m, 57, 235, 8395579, 0)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	a4 = lM
	goto e
B:
	vl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	vm = Fn8454(m, J, lP, vl)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm != 1 {
		goto b
	}
	goto C
D:
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	vC = Fn8454(m, J, lR, vB)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	if vC != 1 {
		goto b
	}
	goto E
F:
	lS = 0
	aX = lS
	bN = lS
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 0
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9815(m, vJ, n+80, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aY = -1024
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + (vL + vM*aX)
	lT = 1024
	lU = n + 80
	a0 = lU + aY
	wp = *(*int64)(unsafe.Add(a, uint32(a0+lT)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lT))) = wp
	lV = 1032
	wq = *(*int64)(unsafe.Add(a, uint32(a0+lV)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lV))) = wq
	lW = 1040
	wr = *(*int64)(unsafe.Add(a, uint32(a0+lW)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lW))) = wr
	lX = 1048
	ws = *(*int64)(unsafe.Add(a, uint32(a0+lX)))
	*(*int64)(unsafe.Add(a, uint32(aZ+lX))) = ws
	lY = aY + 32
	if lY != 0 {
		aY = lY
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 1
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn9815(m, vN, lU, 1024, n, 72)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	vP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = -1024
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = a1 + (vP + vQ*aX)
	a3 = n + 80 + a1
	wt = *(*int64)(unsafe.Add(a, uint32(a3+1024)))
	*(*int64)(unsafe.Add(a, uint32(a2+2048))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(a3+1032)))
	*(*int64)(unsafe.Add(a, uint32(a2+2056))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(a3+1040)))
	*(*int64)(unsafe.Add(a, uint32(a2+2064))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(a3+1048)))
	*(*int64)(unsafe.Add(a, uint32(a2+2072))) = ww
	lZ = a1 + 32
	if lZ != 0 {
		a1 = lZ
		goto ak
	}
	l4 = bN + 1
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(l4) < uint32(vR) {
		aX = aX + 1024
		bN = l4
		goto ai
	}
	goto G
H:
	cj = 0
	goto k
K:
	ci = bP
	lu = Y + 1
	qO = 0
	goto X
l:
	md = 0
	base.MemoryFill(m, I, md, int32(1024))
	base.MemoryFill(m, I+1072, md, int32(976))
	*(*int64)(unsafe.Add(a, uint32(I)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(I)+1032)) = aL
	*(*int64)(unsafe.Add(a, uint32(I)+1024)) = aK
	*(*int64)(unsafe.Add(a, uint32(I)+1064)) = base.I64_extend_i32_u(mb)
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+76)))
	*(*int64)(unsafe.Add(a, uint32(I)+1048)) = wx
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	*(*int64)(unsafe.Add(a, uint32(I)+1056)) = wy
	goto m
M:
	if base.B2i32(aK != cn)|base.B2i32(uint64(q9) < uint64(Y)) != 0 {
		goto m
	}
	goto l
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nV = bh*l8 + aM + bi*base.I32_wrap_i64(aL)
	v0 = base.I32_rem_u_s(nV, bi)
	if v0 != 0 {
		goto al
	}
	nW = bi - 1
am:
	nX = bh*bQ + bi*bR
	ab = aM
	bj = bh
	nY = nW + nV
	b1 = (nX + aM) << 10
	bI = f1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = ab + nX
	n0 = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v1 = base.I32_rem_u_s(nZ, aP)
	if v1 == n0 {
		goto ao
	}
	bk = nY
ap:
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch v2 - 1 {
	case 0:
		goto p
	case 1:
		goto aq
	default:
	}
ar:
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	tj = bI
	pI = v5 + bk<<10
as:
	tk = *(*int64)(unsafe.Add(a, uint32(pI)))
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v7 = base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(tk)>>32)), v6)
	if ra == 0 {
		goto at
	}
	bJ = base.I64_extend_i32_u(v7)
au:
	if l6 == 0 {
		goto av
	}
	if aL == bJ {
		goto aw
	}
	pK = aP - base.B2i32(ab == 0)
ax:
	pL = pK - bj
	if Y == 3 {
		aN = pL
		aT = 0
		goto d
	}
	aN = pL
	aT = base.I64_extend_i32_u(bj * base.I32_wrap_i64(rb))
d:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cc = 10
	tl = tk & 4294967295
	tm = 32
	x7 = base.I64_rem_u_s(aT+base.I64_extend_i32_u(aN-1)-int64(uint64(base.I64_extend_i32_u(aN)*int64(uint64(tl*tl)>>(uint(tm)%64)))>>(uint(tm)%64)), base.I64_extend_i32_u(aP))
	cd = cb + b1
	v8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v9 = m.G0
	X = v9 - 2048
	m.G0 = X
	pM = 1024
	base.MemoryCopy(m, X+pM, cb+aP*base.I32_wrap_i64(bJ)<<(uint(cc)%32)+base.I32_wrap_i64(x7)<<(uint(cc)%32), pM)
	bx = -1024
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 1024
	pN = X + ce
	by = pN + bx
	pO = by + ce
	x8 = *(*int64)(unsafe.Add(a, uint32(pO)))
	bz = cb + bk<<(uint(cc)%32) + bx
	x9 = *(*int64)(unsafe.Add(a, uint32(bz+ce)))
	*(*int64)(unsafe.Add(a, uint32(pO))) = x8 ^ x9
	pP = 1032
	pQ = by + pP
	ya = *(*int64)(unsafe.Add(a, uint32(pQ)))
	yb = *(*int64)(unsafe.Add(a, uint32(bz+pP)))
	*(*int64)(unsafe.Add(a, uint32(pQ))) = ya ^ yb
	pR = 1040
	pS = by + pR
	yc = *(*int64)(unsafe.Add(a, uint32(pS)))
	yd = *(*int64)(unsafe.Add(a, uint32(bz+pR)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = yc ^ yd
	pT = 1048
	pU = by + pT
	ye = *(*int64)(unsafe.Add(a, uint32(pU)))
	yf = *(*int64)(unsafe.Add(a, uint32(bz+pT)))
	*(*int64)(unsafe.Add(a, uint32(pU))) = ye ^ yf
	pV = bx + 32
	if pV != 0 {
		bx = pV
		goto ay
	}
	base.MemoryCopy(m, X, pN, int32(1024))
	if base.B2i32(v8 != 16)&l6 != 0 {
		goto az
	}
aA:
	cf = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = 1024
	T = X + p5 + cf
	p6 = T + 56
	jG = *(*int64)(unsafe.Add(a, uint32(p6)))
	p7 = T + 24
	tn = *(*int64)(unsafe.Add(a, uint32(p7)))
	k = 1
	E = 8589934590
	F = 4294967295
	jH = jG + tn + tn<<(uint(k)%64)&E*(jG&F)
	p8 = T + 120
	yo = *(*int64)(unsafe.Add(a, uint32(p8)))
	aD = 32
	jI = base.I64_rotl(jH^yo, aD)
	p9 = T + 88
	to = *(*int64)(unsafe.Add(a, uint32(p9)))
	jJ = jI + to + to<<(uint(k)%64)&E*(jI&F)
	aE = 40
	jK = base.I64_rotl(jJ^jG, aE)
	jL = jK + jH + jH<<(uint(k)%64)&E*(jK&F)
	aF = 48
	jM = base.I64_rotl(jL^jI, aF)
	qa = T + 40
	jN = *(*int64)(unsafe.Add(a, uint32(qa)))
	qb = T + 8
	tp = *(*int64)(unsafe.Add(a, uint32(qb)))
	jO = jN + tp + tp<<(uint(k)%64)&E*(jN&F)
	qc = T + 104
	yp = *(*int64)(unsafe.Add(a, uint32(qc)))
	jP = base.I64_rotl(jO^yp, aD)
	qd = T + 72
	tq = *(*int64)(unsafe.Add(a, uint32(qd)))
	jQ = jP + tq + tq<<(uint(k)%64)&E*(jP&F)
	jR = base.I64_rotl(jQ^jN, aE)
	jS = jR + jO + jO<<(uint(k)%64)&E*(jR&F)
	jT = base.I64_rotl(jS^jP, aF)
	jU = jT + jQ + jQ<<(uint(k)%64)&E*(jT&F)
	jV = base.I64_rotl(jU^jR, k)
	qe = T + 32
	jW = *(*int64)(unsafe.Add(a, uint32(qe)))
	tr = *(*int64)(unsafe.Add(a, uint32(T)))
	jX = jW + tr + tr<<(uint(k)%64)&E*(jW&F)
	qf = T + 96
	yq = *(*int64)(unsafe.Add(a, uint32(qf)))
	jY = base.I64_rotl(jX^yq, aD)
	qg = T - -64
	ts = *(*int64)(unsafe.Add(a, uint32(qg)))
	jZ = jY + ts + ts<<(uint(k)%64)&E*(jY&F)
	j0 = base.I64_rotl(jZ^jW, aE)
	j1 = j0 + jX + jX<<(uint(k)%64)&E*(j0&F)
	j2 = jV + j1 + j1<<(uint(k)%64)&E*(jV&F)
	j3 = base.I64_rotl(jM^j2, aD)
	qh = T + 48
	j4 = *(*int64)(unsafe.Add(a, uint32(qh)))
	qi = T + 16
	tt = *(*int64)(unsafe.Add(a, uint32(qi)))
	j5 = j4 + tt + tt<<(uint(k)%64)&E*(j4&F)
	qj = T + 112
	yr = *(*int64)(unsafe.Add(a, uint32(qj)))
	j6 = base.I64_rotl(j5^yr, aD)
	qk = T + 80
	tu = *(*int64)(unsafe.Add(a, uint32(qk)))
	j7 = j6 + tu + tu<<(uint(k)%64)&E*(j6&F)
	j8 = base.I64_rotl(j7^j4, aE)
	j9 = j8 + j5 + j5<<(uint(k)%64)&E*(j8&F)
	ka = base.I64_rotl(j9^j6, aF)
	kb = ka + j7 + j7<<(uint(k)%64)&E*(ka&F)
	kc = j3 + kb + kb<<(uint(k)%64)&E*(j3&F)
	kd = base.I64_rotl(kc^jV, aE)
	tv = kd + j2 + j2<<(uint(k)%64)&E*(kd&F)
	*(*int64)(unsafe.Add(a, uint32(T))) = tv
	ke = base.I64_rotl(tv^j3, aF)
	*(*int64)(unsafe.Add(a, uint32(p8))) = ke
	tw = ke + kc + kc<<(uint(k)%64)&E*(ke&F)
	*(*int64)(unsafe.Add(a, uint32(qk))) = tw
	*(*int64)(unsafe.Add(a, uint32(qa))) = base.I64_rotl(kd^tw, k)
	kf = jM + jJ + jJ<<(uint(k)%64)&E*(jM&F)
	kg = base.I64_rotl(kb^j8, k)
	kh = kg + jS + jS<<(uint(k)%64)&E*(kg&F)
	ki = base.I64_rotl(j1^jY, aF)
	kj = base.I64_rotl(kh^ki, aD)
	kk = kf + kj + kj<<(uint(k)%64)&E*(kf&F)
	kl = base.I64_rotl(kk^kg, aE)
	tx = kl + kh + kh<<(uint(k)%64)&E*(kl&F)
	km = base.I64_rotl(tx^kj, aF)
	*(*int64)(unsafe.Add(a, uint32(qf))) = km
	*(*int64)(unsafe.Add(a, uint32(qb))) = tx
	ty = km + kk + kk<<(uint(k)%64)&E*(km&F)
	*(*int64)(unsafe.Add(a, uint32(p9))) = ty
	*(*int64)(unsafe.Add(a, uint32(qh))) = base.I64_rotl(ty^kl, k)
	kn = base.I64_rotl(kf^jK, k)
	ko = kn + j9 + j9<<(uint(k)%64)&E*(kn&F)
	kp = base.I64_rotl(ko^jT, aD)
	kq = ki + jZ + jZ<<(uint(k)%64)&E*(ki&F)
	kr = kp + kq + kq<<(uint(k)%64)&E*(kp&F)
	ks = base.I64_rotl(kr^kn, aE)
	tz = ks + ko + ko<<(uint(k)%64)&E*(ks&F)
	kt = base.I64_rotl(tz^kp, aF)
	*(*int64)(unsafe.Add(a, uint32(qc))) = kt
	*(*int64)(unsafe.Add(a, uint32(qi))) = tz
	tA = kt + kr + kr<<(uint(k)%64)&E*(kt&F)
	*(*int64)(unsafe.Add(a, uint32(qg))) = tA
	*(*int64)(unsafe.Add(a, uint32(p6))) = base.I64_rotl(tA^ks, k)
	ku = base.I64_rotl(kq^j0, k)
	kv = jL + ku + ku<<(uint(k)%64)&E*(jL&F)
	kw = base.I64_rotl(kv^ka, aD)
	kx = kw + jU + jU<<(uint(k)%64)&E*(kw&F)
	ky = base.I64_rotl(kx^ku, aE)
	tB = ky + kv + kv<<(uint(k)%64)&E*(ky&F)
	kz = base.I64_rotl(tB^kw, aF)
	*(*int64)(unsafe.Add(a, uint32(qj))) = kz
	*(*int64)(unsafe.Add(a, uint32(p7))) = tB
	tC = kx + kz + kx<<(uint(k)%64)&E*(kz&F)
	*(*int64)(unsafe.Add(a, uint32(qd))) = tC
	*(*int64)(unsafe.Add(a, uint32(qe))) = base.I64_rotl(ky^tC, k)
	ql = cf + 128
	if ql != p5 {
		cf = ql
		goto aB
	}
	cg = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = X + 1024 + cg
	qm = U + 392
	kA = *(*int64)(unsafe.Add(a, uint32(qm)))
	qn = U + 136
	tD = *(*int64)(unsafe.Add(a, uint32(qn)))
	l = 1
	G = 8589934590
	H = 4294967295
	kB = kA + tD + tD<<(uint(l)%64)&G*(kA&H)
	qo = U + 904
	ys = *(*int64)(unsafe.Add(a, uint32(qo)))
	aG = 32
	kC = base.I64_rotl(kB^ys, aG)
	qp = U + 648
	tE = *(*int64)(unsafe.Add(a, uint32(qp)))
	kD = kC + tE + tE<<(uint(l)%64)&G*(kC&H)
	aH = 40
	kE = base.I64_rotl(kD^kA, aH)
	kF = kE + kB + kB<<(uint(l)%64)&G*(kE&H)
	aI = 48
	kG = base.I64_rotl(kF^kC, aI)
	qq = U + 264
	kH = *(*int64)(unsafe.Add(a, uint32(qq)))
	qr = U + 8
	tF = *(*int64)(unsafe.Add(a, uint32(qr)))
	kI = kH + tF + tF<<(uint(l)%64)&G*(kH&H)
	qs = U + 776
	yt = *(*int64)(unsafe.Add(a, uint32(qs)))
	kJ = base.I64_rotl(kI^yt, aG)
	qt = U + 520
	tG = *(*int64)(unsafe.Add(a, uint32(qt)))
	kK = kJ + tG + tG<<(uint(l)%64)&G*(kJ&H)
	kL = base.I64_rotl(kK^kH, aH)
	kM = kL + kI + kI<<(uint(l)%64)&G*(kL&H)
	kN = base.I64_rotl(kM^kJ, aI)
	kO = kN + kK + kK<<(uint(l)%64)&G*(kN&H)
	kP = base.I64_rotl(kO^kL, l)
	qu = U + 256
	kQ = *(*int64)(unsafe.Add(a, uint32(qu)))
	tH = *(*int64)(unsafe.Add(a, uint32(U)))
	kR = kQ + tH + tH<<(uint(l)%64)&G*(kQ&H)
	qv = U + 768
	yu = *(*int64)(unsafe.Add(a, uint32(qv)))
	kS = base.I64_rotl(kR^yu, aG)
	qw = U + 512
	tI = *(*int64)(unsafe.Add(a, uint32(qw)))
	kT = kS + tI + tI<<(uint(l)%64)&G*(kS&H)
	kU = base.I64_rotl(kT^kQ, aH)
	kV = kU + kR + kR<<(uint(l)%64)&G*(kU&H)
	kW = kP + kV + kV<<(uint(l)%64)&G*(kP&H)
	kX = base.I64_rotl(kG^kW, aG)
	qx = U + 384
	kY = *(*int64)(unsafe.Add(a, uint32(qx)))
	qy = 128
	qz = U + qy
	tJ = *(*int64)(unsafe.Add(a, uint32(qz)))
	kZ = kY + tJ + tJ<<(uint(l)%64)&G*(kY&H)
	qA = U + 896
	yv = *(*int64)(unsafe.Add(a, uint32(qA)))
	k0 = base.I64_rotl(kZ^yv, aG)
	qB = U + 640
	tK = *(*int64)(unsafe.Add(a, uint32(qB)))
	k1 = k0 + tK + tK<<(uint(l)%64)&G*(k0&H)
	k2 = base.I64_rotl(k1^kY, aH)
	k3 = k2 + kZ + kZ<<(uint(l)%64)&G*(k2&H)
	k4 = base.I64_rotl(k3^k0, aI)
	k5 = k4 + k1 + k1<<(uint(l)%64)&G*(k4&H)
	k6 = kX + k5 + k5<<(uint(l)%64)&G*(kX&H)
	k7 = base.I64_rotl(k6^kP, aH)
	tL = k7 + kW + kW<<(uint(l)%64)&G*(k7&H)
	*(*int64)(unsafe.Add(a, uint32(U))) = tL
	k8 = base.I64_rotl(tL^kX, aI)
	*(*int64)(unsafe.Add(a, uint32(qo))) = k8
	tM = k8 + k6 + k6<<(uint(l)%64)&G*(k8&H)
	*(*int64)(unsafe.Add(a, uint32(qB))) = tM
	*(*int64)(unsafe.Add(a, uint32(qq))) = base.I64_rotl(k7^tM, l)
	k9 = kG + kD + kD<<(uint(l)%64)&G*(kG&H)
	la = base.I64_rotl(k5^k2, l)
	lb = la + kM + kM<<(uint(l)%64)&G*(la&H)
	lc = base.I64_rotl(kV^kS, aI)
	ld = base.I64_rotl(lb^lc, aG)
	le = k9 + ld + ld<<(uint(l)%64)&G*(k9&H)
	lf = base.I64_rotl(le^la, aH)
	tN = lf + lb + lb<<(uint(l)%64)&G*(lf&H)
	lg = base.I64_rotl(tN^ld, aI)
	*(*int64)(unsafe.Add(a, uint32(qv))) = lg
	*(*int64)(unsafe.Add(a, uint32(qr))) = tN
	tO = lg + le + le<<(uint(l)%64)&G*(lg&H)
	*(*int64)(unsafe.Add(a, uint32(qp))) = tO
	*(*int64)(unsafe.Add(a, uint32(qx))) = base.I64_rotl(tO^lf, l)
	lh = base.I64_rotl(k9^kE, l)
	li = lh + k3 + k3<<(uint(l)%64)&G*(lh&H)
	lj = base.I64_rotl(li^kN, aG)
	lk = lc + kT + kT<<(uint(l)%64)&G*(lc&H)
	ll = lj + lk + lk<<(uint(l)%64)&G*(lj&H)
	lm = base.I64_rotl(ll^lh, aH)
	tP = lm + li + li<<(uint(l)%64)&G*(lm&H)
	ln = base.I64_rotl(tP^lj, aI)
	*(*int64)(unsafe.Add(a, uint32(qs))) = ln
	*(*int64)(unsafe.Add(a, uint32(qz))) = tP
	tQ = ln + ll + ll<<(uint(l)%64)&G*(ln&H)
	*(*int64)(unsafe.Add(a, uint32(qw))) = tQ
	*(*int64)(unsafe.Add(a, uint32(qm))) = base.I64_rotl(tQ^lm, l)
	lo = base.I64_rotl(lk^kU, l)
	lp = kF + lo + lo<<(uint(l)%64)&G*(kF&H)
	lq = base.I64_rotl(lp^k4, aG)
	lr = lq + kO + kO<<(uint(l)%64)&G*(lq&H)
	ls = base.I64_rotl(lr^lo, aH)
	tR = ls + lp + lp<<(uint(l)%64)&G*(ls&H)
	lt = base.I64_rotl(tR^lq, aI)
	*(*int64)(unsafe.Add(a, uint32(qA))) = lt
	*(*int64)(unsafe.Add(a, uint32(qn))) = tR
	tS = lr + lt + lr<<(uint(l)%64)&G*(lt&H)
	*(*int64)(unsafe.Add(a, uint32(qt))) = tS
	*(*int64)(unsafe.Add(a, uint32(qu))) = base.I64_rotl(ls^tS, l)
	qC = cg + 16
	if qC != qy {
		cg = qC
		goto aC
	}
	base.MemoryCopy(m, cd, X, int32(1024))
	bD = -1024
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + cd
	ch = 1024
	qD = bE + ch
	yw = *(*int64)(unsafe.Add(a, uint32(qD)))
	bF = X + ch + bD
	yx = *(*int64)(unsafe.Add(a, uint32(bF+ch)))
	*(*int64)(unsafe.Add(a, uint32(qD))) = yw ^ yx
	qE = 1032
	qF = bE + qE
	yy = *(*int64)(unsafe.Add(a, uint32(qF)))
	yz = *(*int64)(unsafe.Add(a, uint32(bF+qE)))
	*(*int64)(unsafe.Add(a, uint32(qF))) = yy ^ yz
	qG = 1040
	qH = bE + qG
	yA = *(*int64)(unsafe.Add(a, uint32(qH)))
	yB = *(*int64)(unsafe.Add(a, uint32(bF+qG)))
	*(*int64)(unsafe.Add(a, uint32(qH))) = yA ^ yB
	qI = 1048
	qJ = bE + qI
	yC = *(*int64)(unsafe.Add(a, uint32(qJ)))
	yD = *(*int64)(unsafe.Add(a, uint32(bF+qI)))
	*(*int64)(unsafe.Add(a, uint32(qJ))) = yC ^ yD
	qK = bD + 32
	if qK != 0 {
		bD = qK
		goto aD
	}
	m.G0 = X + 2048
	qL = 1
	qM = ab + qL
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(qM) < uint32(qN) {
		ab = qM
		bj = qN
		nY = bk + qL
		b1 = b1 + 1024
		bI = tj
		goto an
	}
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = wa
	goto W
al:
	nW = -1
	goto am
ao:
	bk = nZ - n0
	goto ap
p:
	n1 = ab & 127
	if n1 == 0 {
		goto aE
	}
	ti = bI
aF:
	tj = ti
	pI = I + 2048 + n1<<3
	goto as
aq:
	if base.B2i32(aK == cn)&base.B2i32(uint64(Y) < 2) == 0 {
		goto ar
	}
	goto p
aE:
	sf = bI + 1
	*(*int64)(unsafe.Add(a, uint32(I)+1072)) = sf
	b2 = 1024
	n2 = 2048
	aQ = I + n2
	v3 = m.G0
	ac = v3 - n2
	m.G0 = ac
	base.MemoryCopy(m, ac+b2, I+b2, b2)
	bl = -1024
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 1024
	n3 = ac + b3
	bm = n3 + bl
	n4 = bm + b3
	xl = *(*int64)(unsafe.Add(a, uint32(n4)))
	bn = I + bl
	xm = *(*int64)(unsafe.Add(a, uint32(bn+b3)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = xl ^ xm
	n5 = 1032
	n6 = bm + n5
	xn = *(*int64)(unsafe.Add(a, uint32(n6)))
	xo = *(*int64)(unsafe.Add(a, uint32(bn+n5)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = xn ^ xo
	n7 = 1040
	n8 = bm + n7
	xp = *(*int64)(unsafe.Add(a, uint32(n8)))
	xq = *(*int64)(unsafe.Add(a, uint32(bn+n7)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = xp ^ xq
	n9 = 1048
	oa = bm + n9
	xr = *(*int64)(unsafe.Add(a, uint32(oa)))
	xs = *(*int64)(unsafe.Add(a, uint32(bn+n9)))
	*(*int64)(unsafe.Add(a, uint32(oa))) = xr ^ xs
	ob = bl + 32
	if ob != 0 {
		bl = ob
		goto aG
	}
	base.MemoryCopy(m, ac, n3, int32(1024))
	b4 = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 1024
	P = ac + oc + b4
	od = P + 56
	f2 = *(*int64)(unsafe.Add(a, uint32(od)))
	oe = P + 24
	sg = *(*int64)(unsafe.Add(a, uint32(oe)))
	g = 1
	w = 8589934590
	x = 4294967295
	f3 = f2 + sg + sg<<(uint(g)%64)&w*(f2&x)
	of = P + 120
	xt = *(*int64)(unsafe.Add(a, uint32(of)))
	ar = 32
	f4 = base.I64_rotl(f3^xt, ar)
	og = P + 88
	sh = *(*int64)(unsafe.Add(a, uint32(og)))
	f5 = f4 + sh + sh<<(uint(g)%64)&w*(f4&x)
	as = 40
	f6 = base.I64_rotl(f5^f2, as)
	f7 = f6 + f3 + f3<<(uint(g)%64)&w*(f6&x)
	at = 48
	f8 = base.I64_rotl(f7^f4, at)
	oh = P + 40
	f9 = *(*int64)(unsafe.Add(a, uint32(oh)))
	oi = P + 8
	si = *(*int64)(unsafe.Add(a, uint32(oi)))
	ga = f9 + si + si<<(uint(g)%64)&w*(f9&x)
	oj = P + 104
	xu = *(*int64)(unsafe.Add(a, uint32(oj)))
	gb = base.I64_rotl(ga^xu, ar)
	ok = P + 72
	sj = *(*int64)(unsafe.Add(a, uint32(ok)))
	gc = gb + sj + sj<<(uint(g)%64)&w*(gb&x)
	gd = base.I64_rotl(gc^f9, as)
	ge = gd + ga + ga<<(uint(g)%64)&w*(gd&x)
	gf = base.I64_rotl(ge^gb, at)
	gg = gf + gc + gc<<(uint(g)%64)&w*(gf&x)
	gh = base.I64_rotl(gg^gd, g)
	ol = P + 32
	gi = *(*int64)(unsafe.Add(a, uint32(ol)))
	sk = *(*int64)(unsafe.Add(a, uint32(P)))
	gj = gi + sk + sk<<(uint(g)%64)&w*(gi&x)
	om = P + 96
	xv = *(*int64)(unsafe.Add(a, uint32(om)))
	gk = base.I64_rotl(gj^xv, ar)
	on = P - -64
	sl = *(*int64)(unsafe.Add(a, uint32(on)))
	gl = gk + sl + sl<<(uint(g)%64)&w*(gk&x)
	gm = base.I64_rotl(gl^gi, as)
	gn = gm + gj + gj<<(uint(g)%64)&w*(gm&x)
	gp = gh + gn + gn<<(uint(g)%64)&w*(gh&x)
	gq = base.I64_rotl(f8^gp, ar)
	oo = P + 48
	gr = *(*int64)(unsafe.Add(a, uint32(oo)))
	op = P + 16
	sm = *(*int64)(unsafe.Add(a, uint32(op)))
	gs = gr + sm + sm<<(uint(g)%64)&w*(gr&x)
	oq = P + 112
	xw = *(*int64)(unsafe.Add(a, uint32(oq)))
	gt = base.I64_rotl(gs^xw, ar)
	or = P + 80
	sn = *(*int64)(unsafe.Add(a, uint32(or)))
	gu = gt + sn + sn<<(uint(g)%64)&w*(gt&x)
	gv = base.I64_rotl(gu^gr, as)
	gw = gv + gs + gs<<(uint(g)%64)&w*(gv&x)
	gx = base.I64_rotl(gw^gt, at)
	gy = gx + gu + gu<<(uint(g)%64)&w*(gx&x)
	gz = gq + gy + gy<<(uint(g)%64)&w*(gq&x)
	gA = base.I64_rotl(gz^gh, as)
	so = gA + gp + gp<<(uint(g)%64)&w*(gA&x)
	*(*int64)(unsafe.Add(a, uint32(P))) = so
	gB = base.I64_rotl(so^gq, at)
	*(*int64)(unsafe.Add(a, uint32(of))) = gB
	sp = gB + gz + gz<<(uint(g)%64)&w*(gB&x)
	*(*int64)(unsafe.Add(a, uint32(or))) = sp
	*(*int64)(unsafe.Add(a, uint32(oh))) = base.I64_rotl(gA^sp, g)
	gC = f8 + f5 + f5<<(uint(g)%64)&w*(f8&x)
	gD = base.I64_rotl(gy^gv, g)
	gE = gD + ge + ge<<(uint(g)%64)&w*(gD&x)
	gF = base.I64_rotl(gn^gk, at)
	gG = base.I64_rotl(gE^gF, ar)
	gH = gC + gG + gG<<(uint(g)%64)&w*(gC&x)
	gI = base.I64_rotl(gH^gD, as)
	sq = gI + gE + gE<<(uint(g)%64)&w*(gI&x)
	gJ = base.I64_rotl(sq^gG, at)
	*(*int64)(unsafe.Add(a, uint32(om))) = gJ
	*(*int64)(unsafe.Add(a, uint32(oi))) = sq
	sr = gJ + gH + gH<<(uint(g)%64)&w*(gJ&x)
	*(*int64)(unsafe.Add(a, uint32(og))) = sr
	*(*int64)(unsafe.Add(a, uint32(oo))) = base.I64_rotl(sr^gI, g)
	gK = base.I64_rotl(gC^f6, g)
	gL = gK + gw + gw<<(uint(g)%64)&w*(gK&x)
	gM = base.I64_rotl(gL^gf, ar)
	gN = gF + gl + gl<<(uint(g)%64)&w*(gF&x)
	gO = gM + gN + gN<<(uint(g)%64)&w*(gM&x)
	gP = base.I64_rotl(gO^gK, as)
	ss = gP + gL + gL<<(uint(g)%64)&w*(gP&x)
	gQ = base.I64_rotl(ss^gM, at)
	*(*int64)(unsafe.Add(a, uint32(oj))) = gQ
	*(*int64)(unsafe.Add(a, uint32(op))) = ss
	st = gQ + gO + gO<<(uint(g)%64)&w*(gQ&x)
	*(*int64)(unsafe.Add(a, uint32(on))) = st
	*(*int64)(unsafe.Add(a, uint32(od))) = base.I64_rotl(st^gP, g)
	gR = base.I64_rotl(gN^gm, g)
	gS = f7 + gR + gR<<(uint(g)%64)&w*(f7&x)
	gT = base.I64_rotl(gS^gx, ar)
	gU = gT + gg + gg<<(uint(g)%64)&w*(gT&x)
	gV = base.I64_rotl(gU^gR, as)
	su = gV + gS + gS<<(uint(g)%64)&w*(gV&x)
	gW = base.I64_rotl(su^gT, at)
	*(*int64)(unsafe.Add(a, uint32(oq))) = gW
	*(*int64)(unsafe.Add(a, uint32(oe))) = su
	sv = gU + gW + gU<<(uint(g)%64)&w*(gW&x)
	*(*int64)(unsafe.Add(a, uint32(ok))) = sv
	*(*int64)(unsafe.Add(a, uint32(ol))) = base.I64_rotl(gV^sv, g)
	os = b4 + 128
	if os != oc {
		b4 = os
		goto aH
	}
	b5 = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ac + 1024 + b5
	ot = Q + 392
	gX = *(*int64)(unsafe.Add(a, uint32(ot)))
	ou = Q + 136
	sw = *(*int64)(unsafe.Add(a, uint32(ou)))
	h = 1
	y = 8589934590
	z = 4294967295
	gY = gX + sw + sw<<(uint(h)%64)&y*(gX&z)
	ov = Q + 904
	xx = *(*int64)(unsafe.Add(a, uint32(ov)))
	au = 32
	gZ = base.I64_rotl(gY^xx, au)
	ow = Q + 648
	sx = *(*int64)(unsafe.Add(a, uint32(ow)))
	g0 = gZ + sx + sx<<(uint(h)%64)&y*(gZ&z)
	av = 40
	g1 = base.I64_rotl(g0^gX, av)
	g2 = g1 + gY + gY<<(uint(h)%64)&y*(g1&z)
	aw = 48
	g3 = base.I64_rotl(g2^gZ, aw)
	ox = Q + 264
	g4 = *(*int64)(unsafe.Add(a, uint32(ox)))
	oy = Q + 8
	sy = *(*int64)(unsafe.Add(a, uint32(oy)))
	g5 = g4 + sy + sy<<(uint(h)%64)&y*(g4&z)
	oz = Q + 776
	xy = *(*int64)(unsafe.Add(a, uint32(oz)))
	g6 = base.I64_rotl(g5^xy, au)
	oA = Q + 520
	sz = *(*int64)(unsafe.Add(a, uint32(oA)))
	g7 = g6 + sz + sz<<(uint(h)%64)&y*(g6&z)
	g8 = base.I64_rotl(g7^g4, av)
	g9 = g8 + g5 + g5<<(uint(h)%64)&y*(g8&z)
	ha = base.I64_rotl(g9^g6, aw)
	hb = ha + g7 + g7<<(uint(h)%64)&y*(ha&z)
	hc = base.I64_rotl(hb^g8, h)
	oB = Q + 256
	hd = *(*int64)(unsafe.Add(a, uint32(oB)))
	sA = *(*int64)(unsafe.Add(a, uint32(Q)))
	he = hd + sA + sA<<(uint(h)%64)&y*(hd&z)
	oC = Q + 768
	xz = *(*int64)(unsafe.Add(a, uint32(oC)))
	hf = base.I64_rotl(he^xz, au)
	oD = Q + 512
	sB = *(*int64)(unsafe.Add(a, uint32(oD)))
	hg = hf + sB + sB<<(uint(h)%64)&y*(hf&z)
	hh = base.I64_rotl(hg^hd, av)
	hi = hh + he + he<<(uint(h)%64)&y*(hh&z)
	hj = hc + hi + hi<<(uint(h)%64)&y*(hc&z)
	hk = base.I64_rotl(g3^hj, au)
	oE = Q + 384
	hl = *(*int64)(unsafe.Add(a, uint32(oE)))
	oF = 128
	oG = Q + oF
	sC = *(*int64)(unsafe.Add(a, uint32(oG)))
	hm = hl + sC + sC<<(uint(h)%64)&y*(hl&z)
	oH = Q + 896
	xA = *(*int64)(unsafe.Add(a, uint32(oH)))
	hn = base.I64_rotl(hm^xA, au)
	oI = Q + 640
	sD = *(*int64)(unsafe.Add(a, uint32(oI)))
	ho = hn + sD + sD<<(uint(h)%64)&y*(hn&z)
	hp = base.I64_rotl(ho^hl, av)
	hq = hp + hm + hm<<(uint(h)%64)&y*(hp&z)
	hr = base.I64_rotl(hq^hn, aw)
	hs = hr + ho + ho<<(uint(h)%64)&y*(hr&z)
	ht = hk + hs + hs<<(uint(h)%64)&y*(hk&z)
	hu = base.I64_rotl(ht^hc, av)
	sE = hu + hj + hj<<(uint(h)%64)&y*(hu&z)
	*(*int64)(unsafe.Add(a, uint32(Q))) = sE
	hv = base.I64_rotl(sE^hk, aw)
	*(*int64)(unsafe.Add(a, uint32(ov))) = hv
	sF = hv + ht + ht<<(uint(h)%64)&y*(hv&z)
	*(*int64)(unsafe.Add(a, uint32(oI))) = sF
	*(*int64)(unsafe.Add(a, uint32(ox))) = base.I64_rotl(hu^sF, h)
	hw = g3 + g0 + g0<<(uint(h)%64)&y*(g3&z)
	hx = base.I64_rotl(hs^hp, h)
	hy = hx + g9 + g9<<(uint(h)%64)&y*(hx&z)
	hz = base.I64_rotl(hi^hf, aw)
	hA = base.I64_rotl(hy^hz, au)
	hB = hw + hA + hA<<(uint(h)%64)&y*(hw&z)
	hC = base.I64_rotl(hB^hx, av)
	sG = hC + hy + hy<<(uint(h)%64)&y*(hC&z)
	hD = base.I64_rotl(sG^hA, aw)
	*(*int64)(unsafe.Add(a, uint32(oC))) = hD
	*(*int64)(unsafe.Add(a, uint32(oy))) = sG
	sH = hD + hB + hB<<(uint(h)%64)&y*(hD&z)
	*(*int64)(unsafe.Add(a, uint32(ow))) = sH
	*(*int64)(unsafe.Add(a, uint32(oE))) = base.I64_rotl(sH^hC, h)
	hE = base.I64_rotl(hw^g1, h)
	hF = hE + hq + hq<<(uint(h)%64)&y*(hE&z)
	hG = base.I64_rotl(hF^ha, au)
	hH = hz + hg + hg<<(uint(h)%64)&y*(hz&z)
	hI = hG + hH + hH<<(uint(h)%64)&y*(hG&z)
	hJ = base.I64_rotl(hI^hE, av)
	sI = hJ + hF + hF<<(uint(h)%64)&y*(hJ&z)
	hK = base.I64_rotl(sI^hG, aw)
	*(*int64)(unsafe.Add(a, uint32(oz))) = hK
	*(*int64)(unsafe.Add(a, uint32(oG))) = sI
	sJ = hK + hI + hI<<(uint(h)%64)&y*(hK&z)
	*(*int64)(unsafe.Add(a, uint32(oD))) = sJ
	*(*int64)(unsafe.Add(a, uint32(ot))) = base.I64_rotl(sJ^hJ, h)
	hL = base.I64_rotl(hH^hh, h)
	hM = g2 + hL + hL<<(uint(h)%64)&y*(g2&z)
	hN = base.I64_rotl(hM^hr, au)
	hO = hN + hb + hb<<(uint(h)%64)&y*(hN&z)
	hP = base.I64_rotl(hO^hL, av)
	sK = hP + hM + hM<<(uint(h)%64)&y*(hP&z)
	hQ = base.I64_rotl(sK^hN, aw)
	*(*int64)(unsafe.Add(a, uint32(oH))) = hQ
	*(*int64)(unsafe.Add(a, uint32(ou))) = sK
	sL = hO + hQ + hO<<(uint(h)%64)&y*(hQ&z)
	*(*int64)(unsafe.Add(a, uint32(oA))) = sL
	*(*int64)(unsafe.Add(a, uint32(oB))) = base.I64_rotl(hP^sL, h)
	oJ = b5 + 16
	if oJ != oF {
		b5 = oJ
		goto aI
	}
	base.MemoryCopy(m, aQ, ac, int32(1024))
	bo = -1024
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = bo + aQ
	b6 = 1024
	oK = bp + b6
	xB = *(*int64)(unsafe.Add(a, uint32(oK)))
	bq = ac + b6 + bo
	xC = *(*int64)(unsafe.Add(a, uint32(bq+b6)))
	*(*int64)(unsafe.Add(a, uint32(oK))) = xB ^ xC
	oL = 1032
	oM = bp + oL
	xD = *(*int64)(unsafe.Add(a, uint32(oM)))
	xE = *(*int64)(unsafe.Add(a, uint32(bq+oL)))
	*(*int64)(unsafe.Add(a, uint32(oM))) = xD ^ xE
	oN = 1040
	oO = bp + oN
	xF = *(*int64)(unsafe.Add(a, uint32(oO)))
	xG = *(*int64)(unsafe.Add(a, uint32(bq+oN)))
	*(*int64)(unsafe.Add(a, uint32(oO))) = xF ^ xG
	oP = 1048
	oQ = bp + oP
	xH = *(*int64)(unsafe.Add(a, uint32(oQ)))
	xI = *(*int64)(unsafe.Add(a, uint32(bq+oP)))
	*(*int64)(unsafe.Add(a, uint32(oQ))) = xH ^ xI
	oR = bo + 32
	if oR != 0 {
		bo = oR
		goto aJ
	}
	m.G0 = ac + 2048
	v4 = m.G0
	ad = v4 - 2048
	m.G0 = ad
	oS = 1024
	base.MemoryCopy(m, ad+oS, aQ, oS)
	br = -1024
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 1024
	oT = ad + b7
	bs = oT + br
	oU = bs + b7
	xJ = *(*int64)(unsafe.Add(a, uint32(oU)))
	bt = I + br
	xK = *(*int64)(unsafe.Add(a, uint32(bt+b7)))
	*(*int64)(unsafe.Add(a, uint32(oU))) = xJ ^ xK
	oV = 1032
	oW = bs + oV
	xL = *(*int64)(unsafe.Add(a, uint32(oW)))
	xM = *(*int64)(unsafe.Add(a, uint32(bt+oV)))
	*(*int64)(unsafe.Add(a, uint32(oW))) = xL ^ xM
	oX = 1040
	oY = bs + oX
	xN = *(*int64)(unsafe.Add(a, uint32(oY)))
	xO = *(*int64)(unsafe.Add(a, uint32(bt+oX)))
	*(*int64)(unsafe.Add(a, uint32(oY))) = xN ^ xO
	oZ = 1048
	o0 = bs + oZ
	xP = *(*int64)(unsafe.Add(a, uint32(o0)))
	xQ = *(*int64)(unsafe.Add(a, uint32(bt+oZ)))
	*(*int64)(unsafe.Add(a, uint32(o0))) = xP ^ xQ
	o1 = br + 32
	if o1 != 0 {
		br = o1
		goto aK
	}
	base.MemoryCopy(m, ad, oT, int32(1024))
	b8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = 1024
	R = ad + o2 + b8
	o3 = R + 56
	hR = *(*int64)(unsafe.Add(a, uint32(o3)))
	o4 = R + 24
	sM = *(*int64)(unsafe.Add(a, uint32(o4)))
	i = 1
	A = 8589934590
	B = 4294967295
	hS = hR + sM + sM<<(uint(i)%64)&A*(hR&B)
	o5 = R + 120
	xR = *(*int64)(unsafe.Add(a, uint32(o5)))
	ax = 32
	hT = base.I64_rotl(hS^xR, ax)
	o6 = R + 88
	sN = *(*int64)(unsafe.Add(a, uint32(o6)))
	hU = hT + sN + sN<<(uint(i)%64)&A*(hT&B)
	ay = 40
	hV = base.I64_rotl(hU^hR, ay)
	hW = hV + hS + hS<<(uint(i)%64)&A*(hV&B)
	az = 48
	hX = base.I64_rotl(hW^hT, az)
	o7 = R + 40
	hY = *(*int64)(unsafe.Add(a, uint32(o7)))
	o8 = R + 8
	sO = *(*int64)(unsafe.Add(a, uint32(o8)))
	hZ = hY + sO + sO<<(uint(i)%64)&A*(hY&B)
	o9 = R + 104
	xS = *(*int64)(unsafe.Add(a, uint32(o9)))
	h0 = base.I64_rotl(hZ^xS, ax)
	pa = R + 72
	sP = *(*int64)(unsafe.Add(a, uint32(pa)))
	h1 = h0 + sP + sP<<(uint(i)%64)&A*(h0&B)
	h2 = base.I64_rotl(h1^hY, ay)
	h3 = h2 + hZ + hZ<<(uint(i)%64)&A*(h2&B)
	h4 = base.I64_rotl(h3^h0, az)
	h5 = h4 + h1 + h1<<(uint(i)%64)&A*(h4&B)
	h6 = base.I64_rotl(h5^h2, i)
	pb = R + 32
	h7 = *(*int64)(unsafe.Add(a, uint32(pb)))
	sQ = *(*int64)(unsafe.Add(a, uint32(R)))
	h8 = h7 + sQ + sQ<<(uint(i)%64)&A*(h7&B)
	pc = R + 96
	xT = *(*int64)(unsafe.Add(a, uint32(pc)))
	h9 = base.I64_rotl(h8^xT, ax)
	pd = R - -64
	sR = *(*int64)(unsafe.Add(a, uint32(pd)))
	ia = h9 + sR + sR<<(uint(i)%64)&A*(h9&B)
	ib = base.I64_rotl(ia^h7, ay)
	ic = ib + h8 + h8<<(uint(i)%64)&A*(ib&B)
	id = h6 + ic + ic<<(uint(i)%64)&A*(h6&B)
	ie = base.I64_rotl(hX^id, ax)
	pe = R + 48
	ig = *(*int64)(unsafe.Add(a, uint32(pe)))
	pf = R + 16
	sS = *(*int64)(unsafe.Add(a, uint32(pf)))
	ih = ig + sS + sS<<(uint(i)%64)&A*(ig&B)
	pg = R + 112
	xU = *(*int64)(unsafe.Add(a, uint32(pg)))
	ii = base.I64_rotl(ih^xU, ax)
	ph = R + 80
	sT = *(*int64)(unsafe.Add(a, uint32(ph)))
	ij = ii + sT + sT<<(uint(i)%64)&A*(ii&B)
	ik = base.I64_rotl(ij^ig, ay)
	il = ik + ih + ih<<(uint(i)%64)&A*(ik&B)
	im = base.I64_rotl(il^ii, az)
	in = im + ij + ij<<(uint(i)%64)&A*(im&B)
	io = ie + in + in<<(uint(i)%64)&A*(ie&B)
	ip = base.I64_rotl(io^h6, ay)
	sU = ip + id + id<<(uint(i)%64)&A*(ip&B)
	*(*int64)(unsafe.Add(a, uint32(R))) = sU
	iq = base.I64_rotl(sU^ie, az)
	*(*int64)(unsafe.Add(a, uint32(o5))) = iq
	sV = iq + io + io<<(uint(i)%64)&A*(iq&B)
	*(*int64)(unsafe.Add(a, uint32(ph))) = sV
	*(*int64)(unsafe.Add(a, uint32(o7))) = base.I64_rotl(ip^sV, i)
	ir = hX + hU + hU<<(uint(i)%64)&A*(hX&B)
	is = base.I64_rotl(in^ik, i)
	it = is + h3 + h3<<(uint(i)%64)&A*(is&B)
	iu = base.I64_rotl(ic^h9, az)
	iv = base.I64_rotl(it^iu, ax)
	iw = ir + iv + iv<<(uint(i)%64)&A*(ir&B)
	ix = base.I64_rotl(iw^is, ay)
	sW = ix + it + it<<(uint(i)%64)&A*(ix&B)
	iy = base.I64_rotl(sW^iv, az)
	*(*int64)(unsafe.Add(a, uint32(pc))) = iy
	*(*int64)(unsafe.Add(a, uint32(o8))) = sW
	sX = iy + iw + iw<<(uint(i)%64)&A*(iy&B)
	*(*int64)(unsafe.Add(a, uint32(o6))) = sX
	*(*int64)(unsafe.Add(a, uint32(pe))) = base.I64_rotl(sX^ix, i)
	iz = base.I64_rotl(ir^hV, i)
	iA = iz + il + il<<(uint(i)%64)&A*(iz&B)
	iB = base.I64_rotl(iA^h4, ax)
	iC = iu + ia + ia<<(uint(i)%64)&A*(iu&B)
	iD = iB + iC + iC<<(uint(i)%64)&A*(iB&B)
	iE = base.I64_rotl(iD^iz, ay)
	sY = iE + iA + iA<<(uint(i)%64)&A*(iE&B)
	iF = base.I64_rotl(sY^iB, az)
	*(*int64)(unsafe.Add(a, uint32(o9))) = iF
	*(*int64)(unsafe.Add(a, uint32(pf))) = sY
	sZ = iF + iD + iD<<(uint(i)%64)&A*(iF&B)
	*(*int64)(unsafe.Add(a, uint32(pd))) = sZ
	*(*int64)(unsafe.Add(a, uint32(o3))) = base.I64_rotl(sZ^iE, i)
	iG = base.I64_rotl(iC^ib, i)
	iH = hW + iG + iG<<(uint(i)%64)&A*(hW&B)
	iI = base.I64_rotl(iH^im, ax)
	iJ = iI + h5 + h5<<(uint(i)%64)&A*(iI&B)
	iK = base.I64_rotl(iJ^iG, ay)
	s0 = iK + iH + iH<<(uint(i)%64)&A*(iK&B)
	iL = base.I64_rotl(s0^iI, az)
	*(*int64)(unsafe.Add(a, uint32(pg))) = iL
	*(*int64)(unsafe.Add(a, uint32(o4))) = s0
	s1 = iJ + iL + iJ<<(uint(i)%64)&A*(iL&B)
	*(*int64)(unsafe.Add(a, uint32(pa))) = s1
	*(*int64)(unsafe.Add(a, uint32(pb))) = base.I64_rotl(iK^s1, i)
	pi = b8 + 128
	if pi != o2 {
		b8 = pi
		goto aL
	}
	b9 = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = ad + 1024 + b9
	pj = S + 392
	iM = *(*int64)(unsafe.Add(a, uint32(pj)))
	pk = S + 136
	s2 = *(*int64)(unsafe.Add(a, uint32(pk)))
	j = 1
	C = 8589934590
	D = 4294967295
	iN = iM + s2 + s2<<(uint(j)%64)&C*(iM&D)
	pl = S + 904
	xV = *(*int64)(unsafe.Add(a, uint32(pl)))
	aA = 32
	iO = base.I64_rotl(iN^xV, aA)
	pm = S + 648
	s3 = *(*int64)(unsafe.Add(a, uint32(pm)))
	iP = iO + s3 + s3<<(uint(j)%64)&C*(iO&D)
	aB = 40
	iQ = base.I64_rotl(iP^iM, aB)
	iR = iQ + iN + iN<<(uint(j)%64)&C*(iQ&D)
	aC = 48
	iS = base.I64_rotl(iR^iO, aC)
	pn = S + 264
	iT = *(*int64)(unsafe.Add(a, uint32(pn)))
	po = S + 8
	s4 = *(*int64)(unsafe.Add(a, uint32(po)))
	iU = iT + s4 + s4<<(uint(j)%64)&C*(iT&D)
	pp = S + 776
	xW = *(*int64)(unsafe.Add(a, uint32(pp)))
	iV = base.I64_rotl(iU^xW, aA)
	pq = S + 520
	s5 = *(*int64)(unsafe.Add(a, uint32(pq)))
	iW = iV + s5 + s5<<(uint(j)%64)&C*(iV&D)
	iX = base.I64_rotl(iW^iT, aB)
	iY = iX + iU + iU<<(uint(j)%64)&C*(iX&D)
	iZ = base.I64_rotl(iY^iV, aC)
	i0 = iZ + iW + iW<<(uint(j)%64)&C*(iZ&D)
	i1 = base.I64_rotl(i0^iX, j)
	pr = S + 256
	i2 = *(*int64)(unsafe.Add(a, uint32(pr)))
	s6 = *(*int64)(unsafe.Add(a, uint32(S)))
	i3 = i2 + s6 + s6<<(uint(j)%64)&C*(i2&D)
	ps = S + 768
	xX = *(*int64)(unsafe.Add(a, uint32(ps)))
	i4 = base.I64_rotl(i3^xX, aA)
	pt = S + 512
	s7 = *(*int64)(unsafe.Add(a, uint32(pt)))
	i5 = i4 + s7 + s7<<(uint(j)%64)&C*(i4&D)
	i6 = base.I64_rotl(i5^i2, aB)
	i7 = i6 + i3 + i3<<(uint(j)%64)&C*(i6&D)
	i8 = i1 + i7 + i7<<(uint(j)%64)&C*(i1&D)
	i9 = base.I64_rotl(iS^i8, aA)
	pu = S + 384
	ja = *(*int64)(unsafe.Add(a, uint32(pu)))
	pv = 128
	pw = S + pv
	s8 = *(*int64)(unsafe.Add(a, uint32(pw)))
	jb = ja + s8 + s8<<(uint(j)%64)&C*(ja&D)
	px = S + 896
	xY = *(*int64)(unsafe.Add(a, uint32(px)))
	jc = base.I64_rotl(jb^xY, aA)
	py = S + 640
	s9 = *(*int64)(unsafe.Add(a, uint32(py)))
	jd = jc + s9 + s9<<(uint(j)%64)&C*(jc&D)
	je = base.I64_rotl(jd^ja, aB)
	jf = je + jb + jb<<(uint(j)%64)&C*(je&D)
	jg = base.I64_rotl(jf^jc, aC)
	jh = jg + jd + jd<<(uint(j)%64)&C*(jg&D)
	ji = i9 + jh + jh<<(uint(j)%64)&C*(i9&D)
	jj = base.I64_rotl(ji^i1, aB)
	ta = jj + i8 + i8<<(uint(j)%64)&C*(jj&D)
	*(*int64)(unsafe.Add(a, uint32(S))) = ta
	jk = base.I64_rotl(ta^i9, aC)
	*(*int64)(unsafe.Add(a, uint32(pl))) = jk
	tb = jk + ji + ji<<(uint(j)%64)&C*(jk&D)
	*(*int64)(unsafe.Add(a, uint32(py))) = tb
	*(*int64)(unsafe.Add(a, uint32(pn))) = base.I64_rotl(jj^tb, j)
	jl = iS + iP + iP<<(uint(j)%64)&C*(iS&D)
	jm = base.I64_rotl(jh^je, j)
	jn = jm + iY + iY<<(uint(j)%64)&C*(jm&D)
	jo = base.I64_rotl(i7^i4, aC)
	jp = base.I64_rotl(jn^jo, aA)
	jq = jl + jp + jp<<(uint(j)%64)&C*(jl&D)
	jr = base.I64_rotl(jq^jm, aB)
	tc = jr + jn + jn<<(uint(j)%64)&C*(jr&D)
	js = base.I64_rotl(tc^jp, aC)
	*(*int64)(unsafe.Add(a, uint32(ps))) = js
	*(*int64)(unsafe.Add(a, uint32(po))) = tc
	td = js + jq + jq<<(uint(j)%64)&C*(js&D)
	*(*int64)(unsafe.Add(a, uint32(pm))) = td
	*(*int64)(unsafe.Add(a, uint32(pu))) = base.I64_rotl(td^jr, j)
	jt = base.I64_rotl(jl^iQ, j)
	ju = jt + jf + jf<<(uint(j)%64)&C*(jt&D)
	jv = base.I64_rotl(ju^iZ, aA)
	jw = jo + i5 + i5<<(uint(j)%64)&C*(jo&D)
	jx = jv + jw + jw<<(uint(j)%64)&C*(jv&D)
	jy = base.I64_rotl(jx^jt, aB)
	te = jy + ju + ju<<(uint(j)%64)&C*(jy&D)
	jz = base.I64_rotl(te^jv, aC)
	*(*int64)(unsafe.Add(a, uint32(pp))) = jz
	*(*int64)(unsafe.Add(a, uint32(pw))) = te
	tf = jz + jx + jx<<(uint(j)%64)&C*(jz&D)
	*(*int64)(unsafe.Add(a, uint32(pt))) = tf
	*(*int64)(unsafe.Add(a, uint32(pj))) = base.I64_rotl(tf^jy, j)
	jA = base.I64_rotl(jw^i6, j)
	jB = iR + jA + jA<<(uint(j)%64)&C*(iR&D)
	jC = base.I64_rotl(jB^jg, aA)
	jD = jC + i0 + i0<<(uint(j)%64)&C*(jC&D)
	jE = base.I64_rotl(jD^jA, aB)
	tg = jE + jB + jB<<(uint(j)%64)&C*(jE&D)
	jF = base.I64_rotl(tg^jC, aC)
	*(*int64)(unsafe.Add(a, uint32(px))) = jF
	*(*int64)(unsafe.Add(a, uint32(pk))) = tg
	th = jD + jF + jD<<(uint(j)%64)&C*(jF&D)
	*(*int64)(unsafe.Add(a, uint32(pq))) = th
	*(*int64)(unsafe.Add(a, uint32(pr))) = base.I64_rotl(jE^th, j)
	pz = b9 + 16
	if pz != pv {
		b9 = pz
		goto aM
	}
	base.MemoryCopy(m, aQ, ad, int32(1024))
	bu = -1024
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + aQ
	ca = 1024
	pA = bv + ca
	xZ = *(*int64)(unsafe.Add(a, uint32(pA)))
	bw = ad + ca + bu
	x0 = *(*int64)(unsafe.Add(a, uint32(bw+ca)))
	*(*int64)(unsafe.Add(a, uint32(pA))) = xZ ^ x0
	pB = 1032
	pC = bv + pB
	x1 = *(*int64)(unsafe.Add(a, uint32(pC)))
	x2 = *(*int64)(unsafe.Add(a, uint32(bw+pB)))
	*(*int64)(unsafe.Add(a, uint32(pC))) = x1 ^ x2
	pD = 1040
	pE = bv + pD
	x3 = *(*int64)(unsafe.Add(a, uint32(pE)))
	x4 = *(*int64)(unsafe.Add(a, uint32(bw+pD)))
	*(*int64)(unsafe.Add(a, uint32(pE))) = x3 ^ x4
	pF = 1048
	pG = bv + pF
	x5 = *(*int64)(unsafe.Add(a, uint32(pG)))
	x6 = *(*int64)(unsafe.Add(a, uint32(bw+pF)))
	*(*int64)(unsafe.Add(a, uint32(pG))) = x5 ^ x6
	pH = bu + 32
	if pH != 0 {
		bu = pH
		goto aN
	}
	m.G0 = ad + 2048
	ti = sf
	goto aF
at:
	bJ = aL
	goto au
av:
	if Y == 0 {
		goto aO
	}
	pJ = bj * l8
	if aL == bJ {
		goto aP
	}
	aN = pJ - base.B2i32(ab == 0)
	aT = 0
	goto d
aO:
	aN = ab - 1
	aT = 0
	goto d
aP:
	aN = ab + pJ - 1
	aT = 0
	goto d
aw:
	pK = ab + aP - 1
	goto ax
az:
	bA = -1024
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = bA + X
	pW = 1024
	pX = bB + pW
	yg = *(*int64)(unsafe.Add(a, uint32(pX)))
	bC = bA + cd
	yh = *(*int64)(unsafe.Add(a, uint32(bC+pW)))
	*(*int64)(unsafe.Add(a, uint32(pX))) = yg ^ yh
	pY = 1032
	pZ = bB + pY
	yi = *(*int64)(unsafe.Add(a, uint32(pZ)))
	yj = *(*int64)(unsafe.Add(a, uint32(bC+pY)))
	*(*int64)(unsafe.Add(a, uint32(pZ))) = yi ^ yj
	p0 = 1040
	p1 = bB + p0
	yk = *(*int64)(unsafe.Add(a, uint32(p1)))
	yl = *(*int64)(unsafe.Add(a, uint32(bC+p0)))
	*(*int64)(unsafe.Add(a, uint32(p1))) = yk ^ yl
	p2 = 1048
	p3 = bB + p2
	ym = *(*int64)(unsafe.Add(a, uint32(p3)))
	yn = *(*int64)(unsafe.Add(a, uint32(bC+p2)))
	*(*int64)(unsafe.Add(a, uint32(p3))) = ym ^ yn
	p4 = bA + 32
	if p4 != 0 {
		bA = p4
		goto aQ
	}
	goto aA
Y:
	wb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	qP = wb << 10
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if wc != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn11760(m, qQ, qP, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	V = W
	goto c
aR:
	m.StepsLeft = b - 1
	Fn6439(m, qQ, qP, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	V = W
	goto c
Z:
	cl = qS<<11 + qR - 1024
	qV = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qW = 1024
	aS = ae + qW + bG
	yF = *(*int64)(unsafe.Add(a, uint32(aS)))
	bH = bG + cl
	yG = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = yF ^ yG
	qX = 8
	qY = aS + qX
	yH = *(*int64)(unsafe.Add(a, uint32(qY)))
	yI = *(*int64)(unsafe.Add(a, uint32(bH+qX)))
	*(*int64)(unsafe.Add(a, uint32(qY))) = yH ^ yI
	qZ = 16
	q0 = aS + qZ
	yJ = *(*int64)(unsafe.Add(a, uint32(q0)))
	yK = *(*int64)(unsafe.Add(a, uint32(bH+qZ)))
	*(*int64)(unsafe.Add(a, uint32(q0))) = yJ ^ yK
	q1 = 24
	q2 = aS + q1
	yL = *(*int64)(unsafe.Add(a, uint32(q2)))
	yM = *(*int64)(unsafe.Add(a, uint32(bH+q1)))
	*(*int64)(unsafe.Add(a, uint32(q2))) = yL ^ yM
	q3 = bG + 32
	if q3 != qW {
		bG = q3
		goto aT
	}
	q4 = qV + 1
	if q4 != qU {
		cl = cl + qT
		qV = q4
		goto aS
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6439(m, q7, q6, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dA, l, dB, dC, dD, dE, dF, dG, dH, dI, i, f, dJ, dK, dL int32
	var d, bl, bm, dM, dN, C, X, g, D, K, dO, bn, dP, dQ, dR, dS int32
	var bo, dT, bp, dU, dV, dW, Y, bq, dX, dY, Z, L, dZ, d0, s, d1 int32
	var d2, t, c, ap, br, bs, bt, aq, d3, d4, d5, d6, ar, bu, d7, d8 int32
	var p, bv, d9, ea, eb, ec, ed, ee, ef, eg, as, u, bw, bx, aa, by int32
	var E, at, au, ab, bz, F, bA, bB, G, bC, bD, bE, bF, bG, av, bH int32
	var bI, bJ, bK, H, bL, bM, bN, bO, bP, aw, bQ, bR, bS, ax, eh, ei int32
	var ej, bT, ek, el, ay, bU, bV, bW, az, em, en, eo, ep, aA, aB, eq int32
	var n, er, aC, aD, v, bX, bY, aE, aF, aG, ac, bZ, aH, b0, b1, b2 int32
	var es, b3, b4, aI, b5, aJ, b6, b7, b8, b9, ad, aK, ca, N, cb, ae int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aL, aM int32
	var aN, aO, eH, eI, eJ, eK, aP, cc, cd, ce, I, eL, aQ, cf, cg, ch int32
	var aR, eM, eN, eO, eP, aS, ci, cj, ck, eQ, eR, eS, h, cl, aT, aU int32
	var cm, cn, aV, eT, eU, co, O, af, j, eV, eW, eX, aW, cp, cq, cr int32
	var aX, eY, eZ, e0, e1, aY, aZ, cs, ct, cu, e2, P, cv, cw, cx, cy int32
	var cz, ag, e3, e4, e5, e6, e7, e8, e9, e, a0, fa, Q, w, ah, cA int32
	var fb, fc, cB, cC, cD, o, J, cE, cF, cG, ai, fd, x, fe, cH, cI int32
	var ff, cJ, fg, cK, fh, fi, cL, fj, fk, cM, cN, cO, cP, cQ, aj, cR int32
	var a1, a2, cS, fl, fm, cT, ak, a3, cU, a4, al, fn, fo, fp, fq, a5 int32
	var a6, cV, cW, cX, a7, fr, cY, cZ, am, a8, a9, ba, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, R, fB, c0, fC, fD, fE, c1, fF, fG, fH, c2 int32
	var c3, bb, c4, fI, fJ, fK, fL, bc, bd, fM, fN, fO, fP, fQ, be, c5 int32
	var S, T, c6, c7, c8, bf, fR, fS, fT, fU, bg, c9, da, db, fV, fW int32
	var dc, dd, de, U, fX, q, fY, fZ, f0, f1, df, f2, y, r, z, A int32
	var f3, f4, V, an, B, ao, f5, bh, bi int32
	var dg, dh, f6, f7, di, f8, dj, f9, bj, dk, dl, ga, dm, dn, do, dp int64
	var dq, dr, gb, gc, ds, gd, dt, ge, bk, du, dv, gf, dw, dx, dy, W int64
	var dz int64
	k = 0
	dg = 0
	dA = m.G0
	l = dA - 32
	m.G0 = l
	if l1 == k {
		i = k
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dB != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if dC != 0 {
		i = k
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	m.StepsLeft = b - 1
	dH = Fn8534(m, dG, l, dF, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		bh = k
		bi = l
		goto j
	}
	i = l
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dL = m.G0
	d = dL - 1232
	m.G0 = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	if l1 == bl {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn10646(m, l4, l5, l0+8, dJ, dK, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bm == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = bm
	X = dN
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+144))
	K = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(K) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if dR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+152))
	m.StepsLeft = b - 1
	dX = Fn6705(m, d+1132, l1, K)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		y = 0
		r = d
		z = l
		A = i
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if Z < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z
	L = d + 1168
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = L
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	s = d + 1040
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	t = 1
	c = d + 1132
	ap = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br == ap {
		goto z
	}
	aq = br
A:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d3&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = aq + d6
l:
	bu = ar
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	p = g + d0<<1
	if i != 0 {
		goto D
	}
	bv = p
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, g+d8, bv, C, X, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		q = t
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, bu, p, g+ed*3, C, X, L, 49)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		q = t
		goto b
	}
	as = int32(uint32(dV*dW+7) >> 3)
	if uint32(Z) < uint32(as) {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z - as
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = as + L
	u = d + 1160
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	by = bx - aa + 7
	E = int32(uint32(by) >> 3)
	if uint32(bw) < uint32(E) {
		ax = k
		goto m
	}
	at = bw - E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = au + E
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	bz = aa + 7
	F = int32(uint32(bz) >> 3)
	if uint32(at) < uint32(F) {
		ax = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at - F
	*(*int32)(unsafe.Add(a, uint32(u))) = F + ab
	if E != 0 {
		goto F
	}
	do = 0
G:
	*(*int64)(unsafe.Add(a, uint32(d+1080))) = do
	if F != 0 {
		goto H
	}
	bS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(d+1076))) = bS
	ax = 1
m:
	if ax == 0 {
		q = t
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(d)+1080))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32, int64))(m, s, dy)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32))(m, s, 3)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+1076))
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, s, bT)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ay = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bU == ay {
		goto J
	}
	az = bU
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if em&1 != 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = az + ep
n:
	aB = aA
M:
	eq = m.G0
	n = eq - 208
	m.G0 = n
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(er)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if aD == 0 {
		I = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	bX = -1
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = L
	aF = 0
	aG = n + 32
	ac = k
	bZ = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac) < uint32(v) {
		goto O
	}
	b5 = aE
	aJ = aF
	b6 = ac
P:
	b7 = b6 - v
	*(*int32)(unsafe.Add(a, uint32(aG))) = int32(uint32(aJ)>>(uint(b7)%32)) & int32(int64(bX<<(uint(v)%32))^int64(bX))
	b8 = bZ + 1
	if b8 != aD {
		aE = b5
		aF = aJ
		aG = aG + 4
		ac = b7
		bZ = b8
		goto N
	}
	b9 = 0
	ad = b9
	aK = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n+32+aK<<2)))
	N = n + 176
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+148))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	m.StepsLeft = b - 1
	m.T0[et].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	m.T0[ev].(func(*base.Module, int32, int32))(m, N, 6)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	m.StepsLeft = b - 1
	m.T0[ez].(func(*base.Module, int32, int32))(m, N, ad+ca)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cb)+152))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, N, n, 32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eF = Fn6712(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto S
	}
	if v != 0 {
		goto T
	}
U:
	cd = 1
	ce = aK + cd
	if ce != aD {
		ad = int32(int64(ad) + int64(int32(1)<<(uint(v)%32)))
		aK = ce
		goto Q
	}
	I = cd
c:
	m.StepsLeft = b - 1
	Fn6420(m, n, 32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.G0 = n + 208
	if I == 0 {
		q = t
		goto b
	}
	aQ = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == aQ {
		goto V
	}
	aR = cf
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eM&1 != 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = aR + eP
o:
	ci = aS
Y:
	cj = ci - aB
	if cj < 0 {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = aB
	ck = d + 1088
	m.StepsLeft = b - 1
	eQ = Fn10645(m, f, u, L, p, s, ck)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		q = t
		goto b
	}
	eS = m.G0
	h = eS - 80
	m.G0 = h
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+148))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, h+48)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if cn != 0 {
		goto Z
	}
aa:
	if aU == 0 {
		goto ab
	}
	co = -1
	O = bT
	af = k
	W = dy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 48
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32))(m, j, af)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int64))(m, j, W)
	a = m.M
	b = m.StepsLeft
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp == aW {
		goto ad
	}
	aX = cp
ae:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eY&1 != 0 {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX + e1
p:
	aZ = aY
ag:
	cs = 16
	ct = h + cs
	cu = 0
	e2 = m.G0
	P = e2 - 48
	m.G0 = P
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cz = P + cs
	ag = *(*int32)(unsafe.Add(a, uint32(cv)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[e3].(func(*base.Module, int32, int32))(m, cz, j)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32, int32))(m, j, O)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = m.G0
	e = e9 - 144
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	w = Q << 1
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+148))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	cB = 0
	if Q == cB {
		am = cB
		goto h
	}
	cC = Q & 3
	cD = e - -64
	if 4 <= uint32(Q) {
		goto ah
	}
	cP = cD
	cQ = ct
ai:
	aj = cP
	cR = cC
	a1 = cQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fl = cS & 15
	*(*uint8)(unsafe.Add(a, uint32(aj+a2))) = uint8(fl)
	fm = int32(uint32(cS) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fm)
	cT = cR - a2
	if cT != 0 {
		aj = aj + 2
		cR = cT
		a1 = a1 + a2
		goto aj
	}
ak:
	ak = 0
	if w == ak {
		am = ak
		goto h
	}
	a3 = 0
	if 4 <= uint32(w) {
		goto al
	}
	cV = ak
	cW = a3
am:
	cX = cV
	a7 = a3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + cW + a7))))
	cY = cX + fr
	cZ = a7 + 1
	if cZ != 2 {
		cX = cY
		a7 = cZ
		goto an
	}
	am = cY
h:
	a8 = e - -64 + w
	a9 = 15
	ba = w*a9 - am
	fs = ba & a9
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(fs)
	ft = int32(uint32(ba&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(ft)
	fu = int32(uint32(ba)>>8) & a9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int32))(m, e, 5)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	R = cu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, e, R)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = 32
	m.StepsLeft = b - 1
	fC = m.T0[fc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, e, e+c0, c0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, j, R)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c1 = 0
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + R))))
	m.StepsLeft = b - 1
	fG = Fn10222(m, f, e+32, c1, fF, p, j, c)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		bb = c1
		goto q
	}
	c2 = 1
	c3 = R + c2
	if w+3 != c3 {
		R = c3
		goto ao
	}
	bb = c2
q:
	c4 = 32
	m.StepsLeft = b - 1
	Fn6420(m, e+c4, c4)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, e - -64, 67)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.G0 = e + 144
	if bb == 0 {
		S = cu
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32, int32))(m, j, cz)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cx == 0 {
		goto aq
	}
	bc = O
	bd = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fM = Fn6700(m, c, cy, P+12)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	fP = Fn10223(m, f, g, bc^1, bd, p, j, fO, cy)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto at
	}
	be = 1
	c5 = bd + be
	if cx != c5 {
		bc = int32(uint32(bc) >> (uint(be) % 32))
		bd = c5
		goto ar
	}
	S = be
e:
	m.G0 = P + 48
	if S == 0 {
		goto au
	}
	if uint32(af) < uint32(aU-1) {
		goto av
	}
	dc = O
	dz = W
aw:
	dd = 1
	de = af + dd
	if aU != de {
		O = dc
		af = de
		W = dz
		goto ac
	}
	U = dd
f:
	m.StepsLeft = b - 1
	Fn6420(m, h+16, 32)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = h + 80
	q = base.B2i32(U == 0)
b:
	m.StepsLeft = b - 1
	fY = Fn6709(m, d+1132)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, d+1168, 49)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6420(m, d+1088, 32)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if q != 0 {
		goto ax
	}
	df = fY
ay:
	if df != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6420(m, l1, K)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	y = 0
	r = d
	z = l
	A = i
d:
	if l4 == C {
		V = y
		an = r
		B = z
		ao = A
		goto i
	}
	if r+16 != C {
		goto az
	}
	m.StepsLeft = b - 1
	Fn6420(m, r+16, 1024)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
i:
	m.G0 = an + 1232
	if B != ao {
		bh = V
		bi = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn6420(m, B, 32)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bh = V
	bi = B
j:
	m.G0 = bi + 32
	m.StepsLeft = b
	return bh
s:
	i = l0 + 268
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	C = d + 16
	X = k
	goto v
u:
	V = 0
	an = d
	B = l
	ao = i
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	y = 1
	r = d
	z = l
	A = i
	goto d
w:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bn, 8619937)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn11752(m, 57, 179, 8417477, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	y = bn
	r = d
	z = l
	A = i
	goto d
x:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bo = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, bo, 8619937)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 128, bp, bp)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = bo
	r = d
	z = l
	A = i
	goto d
y:
	q = 1
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs == 0 {
		ar = ap
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		ar = ap
		goto l
	}
	aq = bt
	goto A
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = aq + d4 - d5
	goto C
D:
	bv = i
	goto E
F:
	bA = E & 3
	if 32 <= uint32(by) {
		goto aA
	}
	bF = au
	dk = dg
aB:
	bG = bA
	av = bF
	dl = dk
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	dm = ga | dl<<8
	bH = 1
	bI = bG - bH
	if bI != 0 {
		bG = bI
		av = av + bH
		dl = dm
		goto aC
	}
	dn = dm
aD:
	do = dn & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(aa-bx - -64))%64))
	goto G
aA:
	bB = E & 536870908
	G = au
	dh = dg
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	di = 16
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	dj = 8
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	bj = f6 | ((f7|(dh<<(uint(di)%64)|f8<<(uint(dj)%64)))<<(uint(di)%64) | f9<<(uint(dj)%64))
	bC = 4
	bD = G + bC
	bE = bB - bC
	if bE != 0 {
		bB = bE
		G = bD
		dh = bj
		goto aE
	}
	if bA == 0 {
		dn = bj
		goto aD
	}
	bF = bD
	dk = bj
	goto aB
H:
	dp = -1
	bJ = F & 3
	dq = 0
	if 32 <= uint32(bz) {
		goto aF
	}
	bO = ab
	du = dq
aG:
	bP = bJ
	aw = bO
	dv = du
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dw = gf | dv<<8
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		aw = aw + bQ
		dv = dw
		goto aH
	}
	dx = dw
aI:
	bS = base.I32_wrap_i64(dx & (dp<<(uint(base.I64_extend_i32_u(aa))%64) ^ dp))
	goto I
aF:
	bK = F & 536870908
	H = ab
	dr = dq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	ds = 16
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(H))))
	dt = 8
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	bk = gb | ((gc|(dr<<(uint(ds)%64)|gd<<(uint(dt)%64)))<<(uint(ds)%64) | ge<<(uint(dt)%64))
	bL = 4
	bM = H + bL
	bN = bK - bL
	if bN != 0 {
		bK = bN
		H = bM
		dr = bk
		goto aJ
	}
	if bJ == 0 {
		dx = bk
		goto aI
	}
	bO = bM
	du = bk
	goto aG
J:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		aA = ay
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		aA = ay
		goto n
	}
	az = bW
	goto K
L:
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = az + en - eo
	goto M
O:
	aH = aE
	b0 = aF
	b1 = ac
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = aH + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b3 = 8
	b4 = es | b0<<(uint(b3)%32)
	aI = b1 + b3
	if uint32(aI) < uint32(v) {
		aH = b2
		b0 = b4
		b1 = aI
		goto aK
	}
	b5 = b2
	aJ = b4
	b6 = aI
	goto P
R:
	I = 0
	goto c
S:
	I = 0
	goto c
T:
	aL = 0
	aM = aL
	aN = ad
	aO = ca
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eH = Fn10644(m, f, g, p, s, aO^1+aN, aM, n)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		I = aL
		goto c
	}
	m.StepsLeft = b - 1
	eJ = Fn6712(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		I = aL
		goto c
	}
	aP = 1
	cc = aM + aP
	if v != cc {
		aM = cc
		aN = int32(uint32(aN) >> (uint(aP) % 32))
		aO = int32(uint32(aO) >> (uint(aP) % 32))
		goto aL
	}
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg == 0 {
		aS = aQ
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		aS = aQ
		goto o
	}
	aR = ch
	goto W
X:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = aR + eN - eO
	goto Y
Z:
	base.MemoryCopy(m, h+16, ck, cn)
	goto aa
ab:
	U = 1
	goto f
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		aY = aW
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		aY = aW
		goto p
	}
	aX = cr
	goto ae
af:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = aX + eZ - e0
	goto ag
ah:
	o = cD
	J = ct
	cE = Q & -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = 15
	fd = cG & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cF))) = uint8(fd)
	x = 4
	fe = int32(uint32(cG) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fe)
	cH = 3
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J+cF))))
	ff = cI & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cH))) = uint8(ff)
	cJ = 2
	fg = int32(uint32(cI) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+cJ))) = uint8(fg)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(J+cJ))))
	fh = cK & ai
	*(*uint8)(unsafe.Add(a, uint32(o+5))) = uint8(fh)
	fi = int32(uint32(cK) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+x))) = uint8(fi)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(J+cH))))
	fj = cL & ai
	*(*uint8)(unsafe.Add(a, uint32(o+7))) = uint8(fj)
	fk = int32(uint32(cL) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+6))) = uint8(fk)
	cM = J + x
	cN = o + 8
	cO = cE - x
	if cO != 0 {
		o = cN
		J = cM
		cE = cO
		goto aM
	}
	if cC == 0 {
		goto ak
	}
	cP = cN
	cQ = cM
	goto ai
al:
	cU = ak
	a4 = a3
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e - -64 + a4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	a5 = cU + fn + fo + fp + fq
	a6 = a4 + 4
	if w&-4 != a6 {
		cU = a5
		a4 = a6
		goto aN
	}
	if w&2 == 0 {
		am = a5
		goto h
	}
	cV = a5
	cW = a6
	goto am
ap:
	bb = 0
	goto q
aq:
	S = 1
	goto e
as:
	S = 0
	goto e
at:
	S = 0
	goto e
au:
	U = 0
	goto f
av:
	T = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 == T {
		goto aO
	}
	bf = c6
aP:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fR&1 != 0 {
		goto aQ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = bf + fU
r:
	c9 = bg
aR:
	da = c9 - aZ
	if da < 0 {
		U = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	db = h + 16
	m.StepsLeft = b - 1
	fV = Fn10224(m, f, O, h+8, db, p, h+48, db)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		U = T
		goto f
	}
	dc = base.I32_wrap_i64(W) & int32(int64(co<<(uint(cm)%32))^int64(co))
	dz = int64(uint64(W) >> (uint(base.I64_extend_i32_u(cm)) % 64))
	goto aw
aO:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7 == 0 {
		bg = T
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		bg = T
		goto r
	}
	bf = c8
	goto aP
aQ:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = bf + fS - fT
	goto aR
ax:
	df = 0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn11760(m, C, X, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
	goto i
}
func Fn12063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cJ, c, cK, cL, cM, be, cN, cO, cP, ah, bf, bg, cQ, bh, bi int32
	var cR, ai, bj, cS, r, cT, cU, cV, bk, cW, d, cX, cY, bl, cZ, e int32
	var s, c0, c1, bm, c2, c3, u, c4, c5, c6, bn, c7, c8, bo, c9, v int32
	var da, db, bp, dc, dd, de, df, bq, j, dg, aj, dh, di, n, br, ak int32
	var dj, dk, H, bs, dl, bt, al, dm, dn, am, do, dp, T, an, dq, dr int32
	var ds, dt, bu, du, dv, dw, w, dx, bv, ao, dy, dz, dA, I, ap, bw int32
	var aq, bx, ar, by, as, at, au, U, bz, av, aw, bA, V, dB, J, ax int32
	var dC, bB, W, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, bC, bD int32
	var bE, bF, bG, dO, dP, dQ, bH, dR, dS, dT, ay, dU, dV, o, bI, az int32
	var x, dW, bJ, aA, dX, dY, dZ, y, d0, d1, d2, d3, d4, d5, bK, d6 int32
	var aB, d7, d8, bL, d9, ea, X, aC, eb, ec, ed, ee, aD, ef, eg, eh int32
	var ei, ej, aE, bM, bN, aF, ek, el, em, en, K, bO, eo, bP, ep, aG int32
	var eq, er, L, es, et, bQ, eu, f, ev, ew, ex, bR, ey, ez, eA, bS int32
	var aH, eB, eC, bT, aI, eD, bU, eE, bV, eF, bW, eG, eH, eI, Y, eJ int32
	var eK, eL, bX, eM, z, aJ, aK, eN, eO, eP, bY, eQ, Z, eR, p, bZ int32
	var eS, b0, g, eT, h, aL, eU, b1, eV, l, eW, b2, eX, A, eY, b3 int32
	var eZ, e0, b4, e1, N, aa, e2, e3, e4, O, e5, P, B, b5, e6, aM int32
	var b6, b7, C, aN, e7, e8, e9, aO, aP, b8, aQ, fa, b9, fb, fc, fd int32
	var ca, cb, t, Q, ab, aR, fe, aS, ff, cc, fg, cd, aT, fh, D, ce int32
	var fi, aU, cf, cg, E, aV, fj, fk, fl, aW, aX, ch, aY, fm, ci, fn int32
	var fo, fp, cj, ck, fq, fr, cl, fs, cm, ft, aZ, fu, a0, a1, cn, co int32
	var fv, cp, fw, q, fx, fy, cq, fz, fA, cr, cs, fB, fC, ct, fD, ac int32
	var a2, fE, a3, fF, cu, fG, cv, a4, ad, fH, fI, fJ, fK, cw, cx, fL int32
	var fM, ae, fN, fO, a5, a6, a7, a8, af, a9, fP, ba, cy, cz, F, cA int32
	var cB, cC, fQ, fR, fS, fT, k, ag, i, cD, fU, fV, fW, fX, cE, fY int32
	var fZ, f0, f1, f2, f3, cF, f4, f5, f6, f7, f8, cG, f9, bb, cH, ga int32
	var gb, gc, R, gd, ge, gf, gg, gh, bc, bd, gi, gj, G, gk, cI int32
	var gl, gm int64
	_, _, _ = cT, f5, ge
	S = 0
	cJ = m.G0
	c = cJ - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = S
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 92
	m.StepsLeft = b - 1
	cL = Fn728(m, cK, 9010719, c+16)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != -1 {
		goto I
	}
	cI = c
J:
	m.G0 = cI + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	be = c + 100
	base.MemoryFill(m, be, int32(0), int32(60))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	cO = Fn11820(m, be, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		G = c
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bf == 10 {
		goto K
	}
	bh = ah
	bi = bf
L:
	if bi&255 == 1 {
		goto M
	}
	ai = 0
	m.StepsLeft = b - 1
	bj = Fn11835(m, bh, ai, ai, ai, 2)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bj
	r = bj
N:
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	cT = Fn11838(m, c+100)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cV != 0 {
		goto l
	}
	bk = 0
	m.StepsLeft = b - 1
	Fn23443(m, bk, 2, 8404570, bk)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	G = c
h:
	m.StepsLeft = b - 1
	Fn11822(m, G+100)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cI = G
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	bh = bg + 8
	bi = cQ
	goto L
M:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+152))
	r = cR
	goto N
l:
	m.StepsLeft = b - 1
	d = Fn6600(m, 45645596)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if d != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	G = c
	goto h
O:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = m.G0
	e = cZ - 288
	m.G0 = e
	s = c + 100
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bm = Fn6815(m, c0, c1, 8694463)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if bm == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn6814(m, c3, bm)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	bn = Fn11817(m, c5, c6, 8499624)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bn != 0 {
		goto P
	}
	v = S
Q:
	if d == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	de = Fn6637(m, dd, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bq = de
S:
	if bq == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn6600(m, 45637176)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(cY)))
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	di = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	n = di
	br = S
	ak = dh
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto U
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dj&4 != 0 {
		goto V
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = dk
	bs = n + 24
W:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	bt = 0
	if base.B2i32(dl == bt)|base.B2i32(H == bt) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn6582(m, H+16)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if al != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = H
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8696406, e - -64)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
i:
	n = bs
	br = H
	ak = ak - 1
	goto T
b:
	m.G0 = e + 288
	if z != 0 {
		bc = d
		bd = c
		goto m
	}
	aJ = c + 52
	aK = 0
	m.StepsLeft = b - 1
	Fn7784(m, aJ, aK, aK, d, aK)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn7785(m, aJ, eO)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if bY == 0 {
		k = d
		ag = l1
		i = c
		cD = r
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = 0
	eR = m.G0
	p = eR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	m.StepsLeft = b - 1
	bZ = Fn7786(m, eQ, aJ, bY, p+12)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b0 = 0
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(d == Z)|base.B2i32(bZ == b0)|base.B2i32(g == b0) != 0 {
		goto Y
	}
	eT = m.G0
	h = eT - 16
	m.G0 = h
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL
	if g == aL {
		goto Z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = eU
aa:
	if b1 <= 0 {
		a5 = d
		a6 = l1
		a7 = 1
		a8 = c
		af = p
		a9 = r
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	l = Fn7447(m, eV, 172, -1)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l != -1 {
		goto ab
	}
	a0 = Z
ac:
	a1 = 0
	if a0 != 0 {
		goto ad
	}
	cn = g
ae:
	m.StepsLeft = b - 1
	co = Fn6595(m, cn, h+12, 45644412)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if co <= 0 {
		ae = a1
		goto j
	}
	cp = d + 24
	fw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fw != 0 {
		goto af
	}
ag:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	fJ = Fn7483(m, cp, 172, 16, fI, co)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto ah
	}
	cx = a1
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn11758(m, fL, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ae = cx
j:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn6276(m, fN, 3455)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	a5 = d
	a6 = l1
	a7 = ae
	a8 = c
	af = p
	a9 = r
o:
	m.G0 = h + 16
	fP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ba = a5
	cy = a6
	cz = a7
	F = a8
	cA = af
	cB = a9
	cC = fP
aj:
	m.StepsLeft = b - 1
	Fn6276(m, cC, 3455)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.G0 = cA + 16
	if cz != 0 {
		k = ba
		ag = cy
		i = F
		cD = cB
		goto n
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(F)+132))
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8516675, F)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bc = ba
	bd = F
m:
	m.StepsLeft = b - 1
	Fn7475(m, bc)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	G = bd
	goto h
p:
	Y = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if d == Y {
		bX = Y
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	eK = Fn7422(m, d+20, eJ)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bX = eK
ak:
	if bX != 0 {
		z = Y
		goto b
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	z = Y
	goto b
e:
	z = -1
	goto b
d:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	bo = Fn6814(m, c8, bn)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bo == 0 {
		goto d
	}
	v = bo
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8588783)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 524550, bp, bp)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = 0
	goto S
al:
	m.StepsLeft = b - 1
	Fn6871(m, j)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bl == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bl)))
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	o = dV
	bI = 0
	az = dU
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == 0 {
		goto an
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if em&4 != 0 {
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(o)+20))
	K = en
	bO = o + 24
ap:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if eo == 0 {
		goto c
	}
	if K == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	aG = Fn6582(m, K+16)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if aG != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8696023, e+32)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
c:
	o = bO
	bI = K
	az = az - 1
	goto am
f:
	m.StepsLeft = b - 1
	Fn6871(m, j)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto e
U:
	w = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = dx
au:
	if bv <= w {
		goto av
	}
	ao = 0
	if base.B2i32(u == ao)|base.B2i32(w < ao) != 0 {
		I = ao
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if dy <= w {
		I = 0
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+w<<2)))
	I = dA
q:
	ap = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	bw = Fn23713(m, ap)
	a = m.M
	b = m.StepsLeft
	if uint32(bw) < 9 {
		goto k
	}
	aq = bw - 8
	bx = ap + aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if base.B2i32(ar == 0)|base.B2i32(ar != by) != 0 {
		av = ar
		aw = by
		goto r
	}
	as = 8447539
	at = bx + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if U == 0 {
		av = U
		aw = au
		goto r
	}
	bz = 1
	if U == au {
		as = as + bz
		at = at + bz
		goto aw
	}
	av = U
	aw = au
r:
	if av-aw != 0 {
		goto k
	}
	bA = 200
	if uint32(bA) <= uint32(aq) {
		goto ax
	}
	V = aq
ay:
	if V != 0 {
		goto az
	}
aA:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+80+V))) = uint8(dB)
	J = e + 80 | 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J-1))))
	switch ax - 44 {
	case 0, 2:
		goto aC
	case 1:
		goto s
	default:
	}
	if ax == 0 {
		goto aD
	}
	if ax != 58 {
		goto s
	}
aC:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dC != 0 {
		goto aE
	}
	bB = e + 80
aF:
	W = bB
aG:
	m.StepsLeft = b - 1
	dD = Fn6582(m, W)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dF = Fn6844(m, j, dD, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if 0 <= dF {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	dI = Fn6848(m, j, W, 4096, dH, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto aH
	}
	if j == 0 {
		goto aI
	}
	dN = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	bC = Fn6277(m, dN)
	a = m.M
	b = m.StepsLeft
	bD = 0
	if bD < bC {
		goto aJ
	}
	bE = bD
aK:
	bF = bE
aL:
	if bF == 0 {
		goto aM
	}
k:
	w = w + 1
	goto as
V:
	H = br
	bs = n + 16
	goto W
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dn == 7 {
		goto aN
	}
	m.StepsLeft = b - 1
	du = Fn11832(m, n, j, al)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != -1 {
		goto i
	}
	goto f
aN:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	do = *(*int32)(unsafe.Add(a, uint32(am)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+16))
	T = dp
	an = do
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 0 {
		goto i
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if dr != 0 {
		goto aP
	}
aQ:
	if dq&4 != 0 {
		goto aR
	}
	bu = 24
aS:
	T = T + bu
	an = an - 1
	goto aO
aP:
	m.StepsLeft = b - 1
	ds = Fn11832(m, T, j, al)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == -1 {
		goto f
	}
	goto aQ
aR:
	bu = 16
	goto aS
av:
	if d != 0 {
		goto aT
	}
	bH = 0
aU:
	if bH != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto f
aM:
	bG = 0
	m.StepsLeft = b - 1
	Fn23443(m, bG, 2, 8700084, bG)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
at:
	bv = -1
	goto au
ax:
	V = bA
	goto ay
az:
	base.MemoryCopy(m, e+80, ap, V)
	goto aA
aD:
	W = e + 80
	goto aG
s:
	J = J + 1
	goto aB
aE:
	bB = J
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8975585, e)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto f
aI:
	bF = 0
	goto aL
aJ:
	bE = bC
	goto aK
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	dP = Fn6873(m, d+16, j)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bH = dP
	goto aU
an:
	x = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aW
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = dW
aX:
	if bJ <= x {
		goto p
	}
	aA = 0
	if base.B2i32(v == aA)|base.B2i32(x < aA) != 0 {
		y = aA
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if dX <= x {
		y = 0
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+x<<2)))
	y = dZ
t:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	d1 = Fn6582(m, d0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	d4 = Fn7447(m, d3, d1, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 0 <= d4 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = 0
	if d == aB {
		goto aY
	}
	ea = m.G0
	X = ea - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aC = Fn6575(m, bK, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if aC == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	aD = Fn7481(m, aC, 4096, d6, -1)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6561(m, aC)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if aD == 0 {
		aE = aB
		goto v
	}
	m.StepsLeft = b - 1
	eh = Fn7480(m, d+24, aD)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6895(m, aD)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aE = eh
v:
	m.G0 = X + 16
	bM = 0
	if aE == bM {
		aF = bM
		goto w
	}
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	aF = bN
w:
	if aF != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(y)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8975115, e+16)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto e
aW:
	bJ = -1
	goto aX
u:
	x = x + 1
	goto aV
aY:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8419347)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bL = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, bL, bL)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aF = 0
	goto w
aZ:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8419403)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	m.StepsLeft = b - 1
	Fn11752(m, 11, 119, 8512693, X)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aE = aB
	goto v
ao:
	K = bI
	bO = o + 16
	goto ap
aq:
	bP = 0
	m.StepsLeft = b - 1
	Fn23443(m, bP, 2, 8751492, bP)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto c
ar:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if er == 6 {
		goto a0
	}
	m.StepsLeft = b - 1
	bQ = Fn4720(m, o)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if bQ == 0 {
		goto e
	}
	f = bQ
x:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ez = Fn7483(m, d+24, aG, 4096, f+16, ev)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		aH = 0
		goto y
	}
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	aH = bS
y:
	if aH == 0 {
		goto a2
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bV&64 != 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = eF - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto c
	}
	if bV&128 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto c
a0:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if es&64 != 0 {
		f = L
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = et + 1
	f = L
	goto x
a1:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8882832)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, bR, bR)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aH = 0
	goto y
a2:
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8975620, e+48)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bT&64 != 0 {
		goto e
	}
	aI = -1
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = eD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		z = aI
		goto b
	}
	if bT&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	z = aI
	goto b
a4:
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
	z = aI
	goto b
a3:
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 3
	fU = *(*int32)(unsafe.Add(a, uint32(i)+152))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if k == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	m.StepsLeft = b - 1
	f2 = Fn7829(m, 45645448, k+28, 0, fZ, k, fU, fV, f0, f1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cF = f2
a6:
	if cF != 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn12039(m)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cG = 0
	m.StepsLeft = b - 1
	Fn23443(m, cG, 2, 8427603, cG)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	bb = k
a8:
	if cD == 0 {
		goto a9
	}
ba:
	if bb == 0 {
		G = i
		goto h
	}
	bc = bb
	bd = i
	goto m
Y:
	ba = d
	cy = l1
	cz = bZ
	F = c
	cA = p
	cB = r
	cC = g
	goto aj
Z:
	b1 = -1
	goto aa
ab:
	m.StepsLeft = b - 1
	b2 = Fn7488(m, d, 172)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	if b2 == 0 {
		goto bb
	}
	A = h + 8
	if A != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8488409)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, b4, b4)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	aZ = 0
z:
	if aZ == 0 {
		goto bd
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = fu
	goto ac
bb:
	a5 = d
	a6 = l1
	a7 = 0
	a8 = c
	af = p
	a9 = r
	goto o
A:
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = ft
	goto z
be:
	N = Z
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 0
	if base.B2i32(g == aa)|base.B2i32(N < aa) != 0 {
		O = aa
		goto B
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e2 <= N {
		O = 0
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+N<<2)))
	O = e4
B:
	if O != 0 {
		goto bg
	}
	P = aa
bh:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto g
	}
	b5 = 0
	if B == b5 {
		goto bi
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = e6
bj:
	b6 = 0
	if b6 < aM {
		goto bk
	}
	b7 = b6
bl:
	C = b5
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == b7 {
		goto g
	}
	aN = 0
	if base.B2i32(B == aN)|base.B2i32(C < aN) != 0 {
		aO = aN
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if e7 <= C {
		aO = 0
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+C<<2)))
	aO = e9
C:
	aP = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b9 = aQ - fa
	if b9 != 0 {
		goto bn
	}
	if aQ == 0 {
		goto bo
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fd = Fn23700(m, fb, fc, aQ)
	a = m.M
	b = m.StepsLeft
	ca = fd
bp:
	cb = ca
bq:
	if cb != 0 {
		C = aP
		goto bm
	}
	if aP == 0 {
		goto g
	}
	t = aP - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = 0
	if base.B2i32(Q == ab)|base.B2i32(t < ab) != 0 {
		aT = ab
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aR <= t {
		aT = ab
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = fe + t<<2
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aR-1 != t {
		goto bs
	}
	cd = t
bt:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	aT = ff
D:
	m.StepsLeft = b - 1
	Fn7446(m, aT)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D == 0 {
		goto g
	}
	ce = 0
	if D == ce {
		goto bu
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = fi
bv:
	cf = 0
	if cf < aU {
		goto bw
	}
	cg = cf
bx:
	E = ce
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == cg {
		goto g
	}
	aV = 0
	if base.B2i32(D == aV)|base.B2i32(E < aV) != 0 {
		aW = aV
		goto E
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	if fj <= E {
		aW = 0
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+E<<2)))
	aW = fl
E:
	aX = E + 1
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ci = aY - fm
	if ci != 0 {
		goto bz
	}
	if aY == 0 {
		goto bA
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	fp = Fn23700(m, fn, fo, aY)
	a = m.M
	b = m.StepsLeft
	cj = fp
bB:
	ck = cj
bC:
	if ck != 0 {
		E = aX
		goto by
	}
	if aX != 0 {
		t = aX - 1
		goto br
	}
g:
	m.StepsLeft = b - 1
	fq = Fn7451(m, A, O)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto bD
	}
	aZ = 0
	goto z
bc:
	if g == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = eY
bF:
	if b3 <= 0 {
		goto A
	}
	goto be
bE:
	b3 = -1
	goto bF
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = e5
	goto bh
bi:
	aM = -1
	goto bj
bk:
	b7 = aM
	goto bl
bn:
	ca = b9
	goto bp
bo:
	cb = 0
	goto bq
bs:
	cc = (aR + (t ^ -1)) << 2
	if cc != 0 {
		goto bG
	}
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(Q)))
	cd = fg - 1
	goto bt
bG:
	base.MemoryCopy(m, aS, aS+4, cc)
	goto bH
bu:
	aU = -1
	goto bv
bw:
	cg = aU
	goto bx
bz:
	cj = ci
	goto bB
bA:
	ck = 0
	goto bC
bD:
	cl = N + 1
	if g == 0 {
		goto bI
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = fs
bJ:
	if cm <= cl {
		goto A
	}
	N = cl
	goto bf
bI:
	cm = -1
	goto bJ
bd:
	ae = 0
	goto j
ad:
	cn = a0
	goto ae
af:
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	if q == 0 {
		goto bK
	}
	if q == 0 {
		goto bL
	}
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	cr = fA
bM:
	cs = 0
	if base.B2i32(l < cr)&base.B2i32(cs <= l) == cs {
		goto bN
	}
	ac = 0
	if base.B2i32(q == ac)|base.B2i32(l < ac) != 0 {
		a4 = ac
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a2 <= l {
		a4 = ac
		goto F
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = fE + l<<2
	fF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a2-1 != l {
		goto bO
	}
	cv = l
bP:
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	a4 = fF
F:
	ad = a4
G:
	if ad == 0 {
		ae = a1
		goto j
	}
	m.StepsLeft = b - 1
	Fn6895(m, ad)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto ag
bK:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8524453)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cq = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, cq, cq)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ad = 0
	goto G
bL:
	cr = -1
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8524453)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 524550, ct, ct)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ad = 0
	goto G
bO:
	cu = (a2 + (l ^ -1)) << 2
	if cu != 0 {
		goto bQ
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	cv = fG - 1
	goto bP
bQ:
	base.MemoryCopy(m, a3, a3+4, cu)
	goto bR
ah:
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	cx = cw
	goto ai
a5:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8593896)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cE = 0
	m.StepsLeft = b - 1
	Fn11752(m, 11, 786690, cE, cE)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cF = 0
	goto a6
a7:
	f4 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	f5 = Fn737(m, ag, f4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f7-8))) = k
	bb = 0
	goto a8
a9:
	cH = i + 32
	ga = *(*int32)(unsafe.Add(a, uint32(i)+152))
	m.StepsLeft = b - 1
	Fn12014(m, cH, ga, 1)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+84))
	R = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if gd != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn4699(m, R+8)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = gm
	gh = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gh
H:
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = 0
	goto ba
bS:
	m.StepsLeft = b - 1
	ge = Fn794(m, R, cH)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var Y, b7, i, aT, aU, A, aV, I, Z, n, c, aa, aW, b8, b9, ca int32
	var K, cb, cc, ab, aX, p, x, aY, aZ, cd, a0, L, ce, cf, ac, cg int32
	var ch, ci, cj, ck, cl, B, ad, ae, af, cm, cn, co, cp, cq, cr, cs int32
	var ct, a1, cu, cv, cw, cx, cy, cz, y, h, j, a2, a3, cA, cB, a4 int32
	var ag, ah, ai, aj, cC, a5, ak, cD, a6, cE, a7, cF, a8, cG, al, N int32
	var am, O, cH, cI, a9, cJ, an, ao, P, cK, cL, ba, bb, bc, ap, bd int32
	var cM, cN, J, cO, cP, cQ, cR, cS, cT, cU, cV, aq, ar, cW, cX, cY int32
	var as, at, au, cZ, c0, c1, av, be, aw, ax, c2, c3, bf, c4, c5, c6 int32
	var ay, bg, az, aA, c7, c8, bh, c9, da, db, aB, bi, dc, aC, z, aD int32
	var bj, aE, bk, dd, b, aF, r, de, bl, aG, bm, df, bn, aH, bo, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bp, aI, ds, dt, v int32
	var w, C, du, bq, dv, dw, dx, dy, dz, dA, dB, dC, dD, br, dE, dF int32
	var dG, aJ, bs, dH, dI, dJ, Q, R, S, bt, dK, dL, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, f, bD, bE, s, dM, dN, T, dO, dP, bF, dQ int32
	var dR, aK, bG, dS, bH, dT, bI, bJ, dU, D, E, bK, t, dV, dW, U int32
	var dX, dY, bL, dZ, d0, aL, bM, d1, bN, d2, bO, bP, d3, F, g, bQ int32
	var u, d4, d5, V, d6, d7, bR, d8, d9, aM, bS, ea, bT, eb, bU, k int32
	var ec, ed, o, aN, ee, bV, ef, eg, eh, ei, ej, ek, el, aO, em, en int32
	var eo, ep, bW, aP, bX, eq, er, es, bY, et, bZ, b0, W, aQ, eu, aR int32
	var ev, b1, ew, b2, G, H, b3, ex, ey, X, aS, b4, b5, ez, eA, l int32
	var b6, q, eB, d int32
	Y = 0
	b7 = m.G0
	i = b7 - 32
	m.G0 = i
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aT - 1
	if aT < 2 {
		d = Y
		goto a
	}
	aU = 12
	A = l4 + aU
	aV = 8
	I = l4 + aV
	Z = i | aV
	n = l0
	c = Y
	aa = Y
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aW - 118 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		p = n
		x = aW
	}
M:
	aY = x - 133
	if 19 < uint32(aY) {
		goto r
	}
	aZ = int32(1) << (uint(aY) % 32)
	if aZ&21 == 0 {
		goto N
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = ck + (p + cl<<8)
	af = p + cj
	B = ad
	ae = af
O:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm != 120 {
		goto P
	}
	m.StepsLeft = e - 1
	cn = Fn12124(m, ae, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if cn == 0 {
		d = c
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ad = co + (B + cp<<8)
	af = B + 3
	B = ad
	ae = af
	goto O
a:
	m.G0 = i + 32
	m.StepsLeft = e
	return d
Q:
	d = 1
	goto a
L:
	K = n
R:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	ab = cb + (K + cc<<8)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX == 120 {
		K = ab
		goto R
	}
	p = ab
	x = aX
	goto M
K:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	n = b9 + (n + ca<<8)
	goto h
J:
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	n = n + b8
	goto h
r:
	switch x - 121 {
	case 0, 3:
		goto S
	case 1, 2:
		goto s
	default:
	}
	if x != 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = base.B2i32(cq != 0)
	goto a
N:
	if aZ&786432 == 0 {
		goto r
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a0 = cd - 133
	if base.B2i32(4 < uint32(a0))|base.B2i32(int32(1)<<(uint(a0)%32)&21 == 0) != 0 {
		d = c
		goto a
	}
	L = p + 1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	ac = ce + (L + cf<<8)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cg == 120 {
		L = ac
		goto T
	}
	m.StepsLeft = e - 1
	ch = Fn12124(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn12123(m, p, l1, l2, cz, i)
	a = m.M
	e = m.StepsLeft
	if y == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h == 29 {
		aC = I
		z = Z
		aD = i
		bj = i | aU
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 29 {
		aC = Z
		z = I
		aD = l4
		bj = A
		goto t
	}
	a2 = 110
	a3 = base.B2i32(h == a2)
	if a3|base.B2i32(j == a2) != 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	if h == 111 {
		goto u
	}
	if j != 111 {
		goto v
	}
u:
	if a3|base.B2i32(l1 == 0)&base.B2i32(h == 111) != 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l4 == i {
		goto V
	}
	a4 = l5
W:
	ag = I
	ah = h
	ai = y - cB
	aj = a4
X:
	switch ah - 6 {
	case 0:
		goto Y
	case 1:
		a6 = c
		goto w
	case 2:
		goto Z
	case 3:
		a7 = c
		goto x
	case 4:
		goto aa
	case 5:
		a8 = c
		goto y
	default:
	}
	switch ah - 110 {
	case 0, 1:
		goto ab
	case 2:
		goto ac
	default:
		d = c
		goto a
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cr == 0 {
		d = c
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	a1 = p - (cs | ct<<8)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	switch cu - 127 {
	case 0, 1, 6:
		goto ad
	case 2, 3:
		goto ae
	case 4, 5:
		d = c
		goto a
	case 7:
		goto af
	default:
	case 10, 11, 15, 16:
		goto ag
	}
z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	n = p + cy
	goto h
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if cx != 0 {
		d = c
		goto a
	}
	goto z
ae:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+3)))
	d = base.B2i32(aa == 0) & base.B2i32(cw != 126)
	goto a
ad:
	d = base.B2i32(aa == 0)
	goto a
af:
	cv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(cv-29) < 2 {
		goto z
	}
	d = c
	goto a
f:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eB != 0 {
		n = y
		c = q
		goto h
	}
	goto Q
t:
	if i == aD {
		goto ah
	}
	aE = l5
ai:
	bk = z + 4
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = dd
	aF = aC
aj:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch r - 6 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 16, 20, 21, 22, 24:
		d = c
		goto a
	case 9, 10:
		goto aq
	case 11, 15:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 17, 19:
		goto av
	case 18:
		goto b
	case 23:
		goto aw
	case 25:
		goto ax
	default:
	}
	switch r - 110 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		d = c
		goto a
	}
v:
	if uint32(h-15) <= 1 {
		goto aB
	}
	bi = 6
	if base.B2i32(16 < uint32(h-bi))|base.B2i32(20 < uint32(j-bi)) != 0 {
		d = c
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[37]))))
	if dc == 0 {
		d = c
		goto a
	}
	q = c
	goto f
U:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = Z
	ah = j
	ai = l5 - cA
	aj = y
	goto X
V:
	a4 = y
	goto W
A:
	q = bb
	goto f
m:
	ao = 0
	P = ao
aC:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(P+an))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P+ai))))
	if cK&cL != 0 {
		d = ao
		goto a
	}
	ba = P + 1
	if ba != 32 {
		P = ba
		goto aC
	}
	bb = ao
	goto A
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	an = aj - cJ
	goto m
n:
	if al == 0 {
		an = N
		goto m
	}
	am = 0
	O = am
aD:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(O+ai))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	if cH&(cI^-1) != 0 {
		d = am
		goto a
	}
	a9 = O + 1
	if a9 != 32 {
		O = a9
		goto aD
	}
	bb = am
	goto A
y:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a8
	N = cG + 160
	goto n
aa:
	a8 = 1
	goto y
x:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a7
	N = cF
	goto n
Z:
	a7 = 1
	goto x
w:
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	al = a6
	N = cE - -64
	goto n
Y:
	a6 = 1
	goto w
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	a5 = aj - cC
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	if ak&4 != 0 {
		d = c
		goto a
	}
	if ak&2 != 0 {
		an = a5 + 3
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cD != 0 {
		n = y
		goto h
	}
	d = (ak ^ -1) & 1
	goto a
aB:
	if j == 24 {
		q = c
		goto f
	}
	if 1 < uint32(j-15) {
		d = c
		goto a
	}
	bc = 16
	ap = base.B2i32(j == bc)
	bd = base.B2i32(h == bc)
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[38]))))
	switch J - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5, 6, 7:
		goto aJ
	case 8, 9, 10:
		goto aK
	case 11, 12, 13:
		goto aL
	case 14, 15, 16:
	default:
		d = c
		goto a
	}
	if h != 16 {
		d = c
		goto a
	}
	bg = 0
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = J<<2 + 11082498
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[39]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[39]))))
	if da == bh {
		aB = bh
		goto B
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA-57))))
	aB = base.B2i32(az != db) | base.B2i32(j != 16)
B:
	if aB != ap {
		d = c
		goto a
	}
	q = c
	goto f
aL:
	if j != 16 {
		d = c
		goto a
	}
	be = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = J<<2 + 11082498
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[39]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[39]))))
	if c5 == bf {
		ay = bf
		goto C
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-45))))
	ay = base.B2i32(aw != c6) | base.B2i32(h != 16)
C:
	if ay != bd {
		d = c
		goto a
	}
	q = c
	goto f
aK:
	if h != 16 {
		d = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = J<<2 + 11082498
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(au-36))))
	if at == cZ {
		av = 0
		goto D
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(au-35))))
	if at == c0 {
		av = 0
		goto D
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au-34))))
	av = base.B2i32(at != c1) | base.B2i32(j != 16)
D:
	if av != ap {
		d = c
		goto a
	}
	q = c
	goto f
aJ:
	if j != 16 {
		d = c
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = J<<2 + 11082498
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ar-24))))
	if aq == cW {
		as = 0
		goto E
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar-23))))
	if aq == cX {
		as = 0
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ar-22))))
	as = base.B2i32(aq != cY) | base.B2i32(h != 16)
E:
	if as != bd {
		d = c
		goto a
	}
	q = c
	goto f
aI:
	if h != 16 {
		d = c
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[39]))))
	if cV != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aH:
	if j != 16 {
		d = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[39]))))
	if cS != base.B2i32(h == j) {
		d = c
		goto a
	}
	q = c
	goto f
aG:
	if h == j {
		d = c
		goto a
	}
	q = c
	goto f
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(h == j)^base.B2i32(cO == cP) == 0 {
		d = c
		goto a
	}
	q = c
	goto f
aE:
	if base.B2i32(ap == 0)|base.B2i32(h != 16) != 0 {
		d = c
		goto a
	}
	q = c
	goto f
ah:
	aE = y
	goto ai
aM:
	q = c
	goto f
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if b6 != -1 {
		b = b6
		aF = aF + 4
		goto aj
	}
	goto aM
e:
	if l == 0 {
		d = c
		goto a
	}
	goto b
aN:
	b4 = b - 8232
	if int32(1)<<(uint(b4)%32)&131 != 0 {
		goto aO
	}
	b5 = 0
aP:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b5|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8287)|base.B2i32(b == 12288))) != 0 {
		l = w
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[41])))
	l = base.B2i32(r == 15) ^ base.B2i32(eA != 6)
	goto e
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aE - dJ + 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R & 1
	if 255 < uint32(b) {
		goto o
	}
	bt = R & 2
	if R&4 == 0 {
		goto aQ
	}
	if bt == 0 {
		goto o
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	if int32(uint32(dL)>>(uint(b&7)%32))&1 == 0 {
		goto o
	}
	aS = base.B2i32(S == 0)
F:
	if aS != 0 {
		d = c
		goto a
	}
	goto b
G:
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aE-dH+int32(uint32(b)>>3)))))
	if int32(uint32(dI)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	d = c
	goto a
ay:
	if 255 < uint32(b) {
		goto b
	}
	goto G
az:
	if uint32(b) <= 255 {
		goto G
	}
	d = c
	goto a
aq:
	bp = base.I32_div_s(b, int32(128))
	aI = 1
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[42]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+11004208+(b-bp<<7)<<(uint(aI)%32)))))
	v = dt * 12
	w = base.B2i32(r == 15)
	C = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	switch du - aI {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	case 5:
		goto aW
	case 6, 7:
		goto aX
	case 8:
		goto aY
	case 9:
		goto aZ
	default:
		d = c
		goto a
	}
av:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
au:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2)|base.B2i32(b == 133) != 0 {
		goto b
	}
	d = c
	goto a
ar:
	if base.B2i32(uint32(b-10) < 4)|base.B2i32(uint32(b-8232) < 2) != 0 {
		d = c
		goto a
	}
	if b != 133 {
		goto b
	}
	d = c
	goto a
as:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287)))|base.B2i32(b == 12288) != 0 {
		goto b
	}
	d = c
	goto a
at:
	if base.B2i32(b == 9)|base.B2i32(uint32(b+-8192) < 11)|(base.B2i32(b == 32)|base.B2i32(b == 160))|(base.B2i32(b == 5760)|base.B2i32(b == 6158)|(base.B2i32(b == 8239)|base.B2i32(b == 8287))) != 0 {
		d = c
		goto a
	}
	if b != 12288 {
		goto b
	}
	d = c
	goto a
ao:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+b))))
	if dr&16 != 0 {
		goto b
	}
	d = c
	goto a
ap:
	if 254 < uint32(b) {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+b))))
	if dp&16 == 0 {
		goto b
	}
	d = c
	goto a
am:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+b))))
	if dn&1 != 0 {
		goto b
	}
	d = c
	goto a
an:
	if 255 < uint32(b) {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+b))))
	if dl&1 == 0 {
		goto b
	}
	d = c
	goto a
ak:
	if 255 < uint32(b) {
		d = c
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+b))))
	if dj&8 != 0 {
		goto b
	}
	d = c
	goto a
al:
	if 255 < uint32(b) {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+b))))
	if dh&8 == 0 {
		goto b
	}
	d = c
	goto a
ax:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = df
	aH = bk
a0:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b != bn {
		goto a1
	}
	if b != -1 {
		goto b
	}
	d = c
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = de
	aG = bk
a2:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b == bl {
		d = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bm != -1 {
		bl = bm
		aG = aG + 4
		goto a2
	}
	goto b
a1:
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bo != -1 {
		bn = bo
		aH = aH + 4
		goto a0
	}
	d = c
	goto a
aZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))))
	aJ = dG<<2 + 10966784
a3:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(b) < uint32(bs) {
		goto a4
	}
	if b != bs {
		aJ = aJ + 4
		goto a3
	}
	l = w
	goto e
aY:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[41])))
	switch dF - 1 {
	case 0, 2:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(b != 95)
	goto e
aX:
	if uint32(b+-8192) < 11 {
		l = w
		goto e
	}
	br = b - 9
	if base.B2i32(23 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&8388639 == 0) != 0 {
		goto aN
	}
	l = w
	goto e
aW:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[41])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[44]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10967520+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[44]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[41])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))))
	switch bq - 5 {
	case 0, 4:
		l = w
		goto e
	default:
	}
	l = base.B2i32(r == 15) ^ base.B2i32(bq != 8)
	goto e
a4:
	l = w ^ 1
	goto e
l:
	aS = X
	goto F
o:
	bu = base.B2i32(uint32(b-8298) < 4294967292)
	bv = 10
	bw = 6
	bx = base.I32_div_s(b, int32(128))
	by = 1
	if R&2 != 0 {
		goto a5
	}
	bz = by
a6:
	bA = b - 9
	bB = b - 8232
	bC = base.B2i32(b == 6158)
	f = Q + bz
p:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bD {
	case 0:
		X = S
		goto l
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	k = base.B2i32(bD == 3)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[42]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+11004208+ec<<8))))
	o = ed * 12
	aN = 0
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ee {
	case 0:
		goto g
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7, 8:
		goto bf
	case 9:
		goto bg
	default:
		X = aN
		goto l
	case 11:
		goto bh
	case 12:
		goto bi
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	}
aQ:
	if bt == 0 {
		X = S
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(b)>>3))+1)))
	aS = int32(uint32(dK)>>(uint(b&7)%32)) & 1
	goto F
a5:
	bz = 33
	goto a6
d:
	f = f + 3
	goto p
c:
	X = base.B2i32(S == 0)
	goto l
g:
	if k == 0 {
		goto d
	}
	goto c
H:
	if int32(1)<<(uint(bB)%32)&131 != 0 {
		goto bo
	}
	b3 = 0
bp:
	if base.B2i32(b == 133)|base.B2i32(b == 160)|b3|(bC|base.B2i32(b == 5760)|(base.B2i32(b == 12288)|base.B2i32(base.B2i32(b != 8287) == 0))) != 0 {
		goto g
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[41])))
	if k^base.B2i32(ey != 6) == 0 {
		goto d
	}
	goto c
bq:
	if int32(1)<<(uint(bA)%32)&8388639 != 0 {
		goto g
	}
	goto H
i:
	if base.B2i32(uint32(b) < uint32(F))|base.B2i32(uint32(H) < uint32(b)) != 0 {
		f = G
		goto p
	}
	goto c
br:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	b2 = 6
	G = g + b2
	H = ew&63 | (u<<30&1073741824 | V<<24 | bU<<18 | bT<<12 | bS<<(uint(b2)%32))
	goto i
a8:
	bK = f + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(t) < 192 {
		F = t
		g = bK
		goto j
	}
	if t&32 == 0 {
		goto bs
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = dW & 63
	if t&16 == 0 {
		goto bt
	}
	if t&8 == 0 {
		goto bu
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aL = 63
	bM = d0 & aL
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bN = d1 & aL
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bO = d2 & aL
	if t&4 == 0 {
		goto bv
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	F = d3&63 | (t<<30&1073741824 | U<<24 | bO<<18 | bN<<12 | bM<<6)
	g = f + 7
j:
	bQ = g + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(u) < 192 {
		G = bQ
		H = u
		goto i
	}
	if u&32 == 0 {
		goto bw
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	V = d5 & 63
	if u&16 == 0 {
		goto bx
	}
	if u&8 == 0 {
		goto by
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aM = 63
	bS = d9 & aM
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bT = ea & aM
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bU = eb & aM
	if u&4 != 0 {
		goto br
	}
	G = g + 5
	H = u<<24&50331648 | V<<18 | bU<<12 | bT<<6 | bS
	goto i
a7:
	bE = f + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(s) < 192 {
		D = s
		E = bE
		goto k
	}
	if s&32 == 0 {
		goto bz
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	T = dN & 63
	if s&16 == 0 {
		goto bA
	}
	if s&8 == 0 {
		goto bB
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aK = 63
	bG = dR & aK
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bH = dS & aK
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bI = dT & aK
	if s&4 == 0 {
		goto bC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	D = dU&63 | (s<<30&1073741824 | T<<24 | bI<<18 | bH<<12 | bG<<6)
	E = f + 7
k:
	if b != D {
		f = E
		goto p
	}
	goto c
bz:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = s<<6&1984 | dM&63
	E = f + 3
	goto k
bA:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dO&63 | (s<<12&61440 | T<<6)
	E = f + 4
	goto k
bB:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bF = 63
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	D = dP&bF | (s<<18&1835008 | T<<12 | dQ&bF<<6)
	E = f + 5
	goto k
bC:
	bJ = 6
	D = s<<24&50331648 | T<<18 | bI<<12 | bH<<(uint(bJ)%32) | bG
	E = f + bJ
	goto k
bs:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	F = t<<6&1984 | dV&63
	g = f + 3
	goto j
bt:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dX&63 | (t<<12&61440 | U<<6)
	g = f + 4
	goto j
bu:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bL = 63
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	F = dY&bL | (t<<18&1835008 | U<<12 | dZ&bL<<6)
	g = f + 5
	goto j
bv:
	bP = 6
	F = t<<24&50331648 | U<<18 | bO<<12 | bN<<(uint(bP)%32) | bM
	g = f + bP
	goto j
bw:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	G = g + 2
	H = u<<6&1984 | d4&63
	goto i
bx:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 3
	H = d6&63 | (u<<12&61440 | V<<6)
	goto i
by:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bR = 63
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	G = g + 4
	H = d7&bR | (u<<18&1835008 | V<<12 | d8&bR<<6)
	goto i
bD:
	if k^base.B2i32(bV != 8) != 0 {
		goto c
	}
	goto d
bn:
	if base.B2i32(uint32(b-48) < uint32(bv))|base.B2i32(uint32(b&-33-65) < uint32(bw))|base.B2i32(uint32(b-65296) < uint32(bv))|base.B2i32(uint32(b-65313) < uint32(bw)) != 0 {
		goto g
	}
	if k^base.B2i32(uint32(b-65351) < 4294967290) == 0 {
		goto d
	}
	goto c
bm:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[41])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[41])))
	if eu != 0 {
		aR = 1
		goto I
	}
	aR = base.B2i32(aQ == 1) & (bu & base.B2i32(b != 1564))
I:
	if aR != k {
		goto d
	}
	goto c
bk:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[41])))
	if b0 == 6 {
		W = aN
		goto q
	}
	if b0 == 0 {
		goto bE
	}
	W = 1
q:
	if W != k {
		goto d
	}
	goto c
bj:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[46]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10968288+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))))
	if k^base.B2i32(eq != int32(uint32(er)>>11)) == 0 {
		goto d
	}
	goto c
bh:
	if base.B2i32(159 < uint32(b)) == 0 {
		goto bF
	}
	if k^base.B2i32(b&-2048 == 55296) == 0 {
		goto d
	}
	goto c
bg:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[41])))
	if base.B2i32(bX == 1)|base.B2i32(aP == 12)|base.B2i32(bX == 3) != 0 {
		goto g
	}
	if k^base.B2i32(aP != 16) == 0 {
		goto d
	}
	goto c
bf:
	if uint32(b+-8192) < 11 {
		goto g
	}
	if base.B2i32(23 < uint32(bA)) == 0 {
		goto bq
	}
	goto H
be:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[41])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10967520+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[41])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))))
	switch bV - 5 {
	case 0, 4:
		goto g
	default:
		goto bD
	}
bF:
	if base.B2i32(b == 36)|base.B2i32(b == 64) != 0 {
		goto g
	}
	if k^base.B2i32(b != 96) == 0 {
		goto d
	}
	goto c
bE:
	if bC|(base.B2i32(b == 1564)|base.B2i32(bZ != 1)) != 0 {
		W = aN
		goto q
	}
	W = bu
	goto q
bo:
	b3 = base.B2i32(uint32(bB) <= 7)
	goto bp
aO:
	b5 = base.B2i32(uint32(b4) <= 7)
	goto aP
}
func Fn13955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a9, dm, b, d, ba, E, f, dn, bb, bc, do, bd, dp, e, be, F int32
	var dq, dr, ds, dt, du, dv, dw, dx, n, dy, bf, bg, dz, bh, bi, dA int32
	var bj, bk, bl, bm, bn, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, bo, dR, dS, ae, dT, dU, dV, bp, bq, dW, dX int32
	var dY, dZ, br, bs, d0, af, d1, d2, d3, d4, d5, d6, bt, ag, bu, d7 int32
	var d8, d9, ea, eb, ec, ah, u, r, ai, G, H, I, J, aj, ak, al int32
	var am, K, an, ao, L, ap, aq, bv, ar, as, at, au, bw, bx, ed, ee int32
	var by, ef, bz, bA, eg, av, bB, aw, eh, ei, v, bC, ax, ay, s, ej int32
	var ek, el, em, en, eo, ep, eq, w, N, er, es, az, bD, bE, o, bF int32
	var x, bG, bH, p, k, O, et, aA, aB, bI, aC, bJ, bK, aD, P, eu int32
	var aE, aF, bL, aG, bM, bN, ev, ew, i, j, aH, ex, ey, ez, bO, eA int32
	var eB, bP, eC, eD, aI, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aJ int32
	var aK, eO, eP, eQ, Q, eR, bQ, eS, eT, eU, eV, eW, eX, aL, bR, bS int32
	var eY, eZ, e0, bT, e1, e2, bU, bV, e3, e4, e5, aM, e6, bW, bX, e7 int32
	var e8, bY, e9, fa, fb, fc, y, fd, fe, bZ, ff, aN, fg, fh, fi, fj int32
	var fk, fl, aO, fm, b0, fn, fo, b1, b2, fp, fq, fr, fs, b3, ft, fu int32
	var fv, fw, fx, aP, aQ, b4, l, fy, fz, fA, fB, z, b5, aR, b6, A int32
	var b7, b8, b9, ca, R, cb, cc, h, cd, fC, ce, cf, fD, cg, fE, ch int32
	var fF, ci, fG, cj, fH, ck, fI, cl, fJ, cm, cn, co, B, cp, fK, cq int32
	var fL, cr, fM, fN, cs, ct, cu, cv, cw, fO, cx, fP, cy, C, cz, cA int32
	var cB, D, t, aS, S, T, U, V, aT, aU, aV, aW, W, aX, aY, X int32
	var aZ, a0, cC, a1, a2, a3, a4, cD, a5, fQ, fR, fS, fT, q, cE, a6 int32
	var Y, cF, a7, fU, a8, fV, fW, fX, fY, g int32
	var fZ, f0, cG, cH, cI, cJ, f1, cK, f2, f3, f4, cL, cM, cN, cO, f5 int64
	var cP, f6, f7, cQ, Z, cR, cS, cT, cU, f8, cV, aa, cW, cX, cY, cZ int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, c0, c1, ab, ac, ad int64
	var c2, c3, c4, c5, gk, gl, c6, c7, c8, c9, gm, gn, gp, da, gq, db int64
	var dc, dd, de, gr, gs, df, gt, dg, dh, di, dj, gu, gv, dk, gw, gx int64
	var gy, dl, gz int64
	_, _ = et, eu
	a9 = 0
	dm = m.G0
	b = dm - 1488
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+608))
	E = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	f = *(*int32)(unsafe.Add(a, uint32(d)+760))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+1500))
	if dn == 65535 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+1192))
	if bb == 0 {
		goto l
	}
	if l2 == 0 {
		goto t
	}
	bc = 6
	do = *(*int32)(unsafe.Add(a, uint32(f)+1196))
	if uint32(do) < uint32(l2) {
		g = bc
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb+l2<<1))))
	if bd != 0 {
		e = bd
		goto g
	}
	g = bc
b:
	m.G0 = b + 1488
	m.StepsLeft = c
	return g
g:
	if l3&8 != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if be == -1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+6)))
	if dq&32767 != 0 {
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if dr&128 != 0 {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(F)+104))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+580))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, d, be, e, l3, ds, l0+76, b+708)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto d
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+710)))
	n = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dx << (uint(n) % 32)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+708)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dy << (uint(n) % 32)
	bf = int32(*(*int16)(unsafe.Add(a, uint32(b)+712)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bf << (uint(n) % 32)
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b)+714)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg << (uint(n) % 32)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+716)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dz << (uint(n) % 32)
	bh = int32(*(*int16)(unsafe.Add(a, uint32(b)+718)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bh << (uint(n) % 32)
	bi = int32(*(*int16)(unsafe.Add(a, uint32(b)+720)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bi << (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1651078259
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+722)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dA << (uint(n) % 32)
	bj = l3 & 16
	if bj != 0 {
		goto u
	}
	bk = bg
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bk
	if bj != 0 {
		goto w
	}
	bl = bf
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bl
	bm = b + 32
	bn = b + 52
	dB = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+168))
	m.StepsLeft = c - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 0, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if dF == 0 {
		goto m
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if dG == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+168))
	m.StepsLeft = c - 1
	m.T0[dI].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bm, bn)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dK
c:
	g = 0
	goto b
l:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(dp) <= uint32(l2) {
		g = 6
		goto b
	}
	e = l2
	goto g
t:
	e = 0
	goto g
d:
	if l3&16384 != 0 {
		g = 6
		goto b
	}
	if l3&17825792 != 1048576 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+932))
	if dQ == 0 {
		goto h
	}
	bo = 36
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if dR == 0 {
		g = bo
		goto b
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if dS == 0 {
		g = bo
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+580))
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+188))
	m.StepsLeft = c - 1
	dU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto h
	}
	fZ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1398163232
	bp = 0
	bq = b + 708
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, bp, e, bq, b+52)
	a = m.M
	c = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ae)+168))
	m.StepsLeft = c - 1
	m.T0[dY].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bq, b+32)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ == 0 {
		br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = br
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bs
		cG = f0 * base.I64_extend_i32_u(bs)
		cH = 63
		cI = 32768
		cJ = 16
		f1 = int64(uint64(cG+cG>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(f1)
		cK = fZ * base.I64_extend_i32_u(br)
		f2 = int64(uint64(cK+cK>>(uint(cH)%64)+cI) >> (uint(cJ) % 64))
		*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(f2)
		g = bp
		goto b
	}
a:
	m.StepsLeft = c
	return 0
u:
	bk = bi
	goto v
w:
	bl = bh
	goto x
m:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if dL == 65535 {
		dO = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
		dP = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dO - dP
		goto c
	}
	dM = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dM - dN
	goto c
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+936))
	if d0 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+604))
	if af == 0 {
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = c - 1
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	m.StepsLeft = c - 1
	d5 = m.T0[d4].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l0, e, l3)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+580))
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ag)
	bu = b + 52
	d7 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, ag, e, bu, b+32)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+168))
	m.StepsLeft = c - 1
	m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, 1, e, bu, b+12)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eb
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ec
	ah = l0 + 108
	u = b + 708
	r = 0
	if base.B2i32(ah == r)|base.B2i32(u == r) == r {
		goto y
	}
z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+708))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+720))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	ed = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ed - bw
	ee = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bx - ee
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if l3&1 != 0 {
		goto A
	}
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	f4 = int64(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	cL = f3 * f4
	cM = 63
	cN = 32768
	cO = 16
	f5 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	cP = f5 * base.I64_extend_i32_u(by)
	bz = base.I32_wrap_i64(int64(uint64(cL+cL>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
	bA = base.I32_wrap_i64(int64(uint64(cP+cP>>(uint(cM)%64)+cN) >> (uint(cO) % 64)))
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bA
	goto c
f:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(eg) <= uint32(e) {
		g = 6
		goto b
	}
	av = l3 & 1
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(base.B2i32(av == bB))
	aw = base.B2i32(l3&2 == bB)
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aw)
	if av != 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = eh
	bC = ei
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = v
	ax = *(*int32)(unsafe.Add(a, uint32(f)+2020))
	if ax != 0 {
		goto E
	}
	ga = *(*int64)(unsafe.Add(a, uint32(f)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(f)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gb
	ev = *(*int32)(unsafe.Add(a, uint32(f)+1444))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	i = ev
	j = ew
	aH = a9
n:
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = c - 1
	m.T0[ex].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, b+708, d, l1, l0, aw, int32(uint32(l3)>>16)&15, 8940, 8941)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if l3&256 != 0 {
		goto F
	}
G:
	bO = l3 & 1024
	eA = int32(uint32(bO) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = c - 1
	bP = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, b+708, l1, e)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bP != 0 {
		g = bP
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(eD)+52))
	if aI != 0 {
		goto H
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+760))
	m.StepsLeft = c - 1
	eM = Fn13958(m, eL+1204, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aJ = eM
I:
	if aJ != 0 {
		g = aJ
		goto b
	}
	aK = b + 52
	eO = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	m.StepsLeft = c - 1
	m.T0[eO].(func(*base.Module, int32, int32, int32))(m, aK, b+708, 0)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	bQ = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aK, eQ, Q)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if bQ&255 == 164 {
		goto J
	}
	aL = bQ
	bR = aw
	bS = aH
K:
	m.StepsLeft = c - 1
	Fn13957(m, d, b+12, Q)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+52))
	if e0 != 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+1232))
	if bT == 0 {
		goto M
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+1236))
	e2 = *(*int32)(unsafe.Add(a, uint32(bT+e<<2)))
	bU = e1 + e2 - 1
	bV = Q
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bU
M:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+788))
	m.StepsLeft = c - 1
	m.T0[e3].(func(*base.Module, int32))(m, b+708)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aM = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	if aM == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if bW == 0 {
		goto o
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	gc = *(*int64)(unsafe.Add(a, uint32(b)+748))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = gc
	e8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = c - 1
	bY = m.T0[bW].(func(*base.Module, int32, int32, int32, int32) int32)(m, e8, e, bX, b+12)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fa
	gd = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = gd
	if bY != 0 {
		g = bY
		goto b
	}
o:
	if bO != 0 {
		goto O
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if uint32(fe) < 24 {
		goto P
	}
	bZ = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1869968492
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(d)+250)))
	if ff != 0 {
		goto R
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	aO = fl
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aO
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fm)+8)) = uint8(b0)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+305)))
	if fn == b0 {
		goto p
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+342)))
	if fo == 0 {
		goto p
	}
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(b1)
	b2 = 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+168))
	m.StepsLeft = c - 1
	m.T0[fq].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, b2, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fs
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	aQ = b3
	b4 = b2
T:
	l = l0 + 108
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aQ
	fy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fy != 65536 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fz != 65536 {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fA != 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fB == 0 {
		ca = aQ
		goto U
	}
i:
	z = b + 32
	b5 = 0
	if base.B2i32(l == b5)|base.B2i32(z == b5) != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aR == 0 {
		goto j
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if b6 == 0 {
		goto j
	}
	gg = int64(*(*int32)(unsafe.Add(a, uint32(z)+12)))
	gh = int64(*(*int32)(unsafe.Add(a, uint32(z)+8)))
	gi = int64(*(*int32)(unsafe.Add(a, uint32(z)+4)))
	gj = int64(*(*int32)(unsafe.Add(a, uint32(z))))
	A = aR
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = A + 4
	c0 = int64(*(*int32)(unsafe.Add(a, uint32(b7))))
	c1 = gg * c0
	ab = 63
	ac = 32768
	ad = 16
	c2 = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	c3 = gh * c2
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.I32_wrap_i64(int64(uint64(c1+c1>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c3+c3>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	c4 = c0 * gi
	c5 = c2 * gj
	*(*int32)(unsafe.Add(a, uint32(A))) = base.I32_wrap_i64(int64(uint64(c4+c4>>(uint(ab)%64)+ac)>>(uint(ad)%64))) + base.I32_wrap_i64(int64(uint64(c5+c5>>(uint(ab)%64)+ac)>>(uint(ad)%64)))
	b8 = A + 8
	if uint32(b8) < uint32(aR+b6<<3) {
		A = b8
		goto V
	}
j:
	gk = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	gl = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	c6 = gk * gl
	c7 = 63
	c8 = 32768
	c9 = 16
	gm = int64(uint64(c6+c6>>(uint(c7)%64)+c8) >> (uint(c9) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gm)
	gn = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	gp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+52)))
	da = gn * gp
	b9 = base.I32_wrap_i64(int64(uint64(da+da>>(uint(c7)%64)+c8) >> (uint(c9) % 64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b9
	ca = b9
U:
	if i|j != 0 {
		goto W
	}
	ct = ca
X:
	cu = 0
	if base.B2i32(bS == cu)&av == cu {
		goto Y
	}
Z:
	D = b + 12
	t = 0
	if base.B2i32(l == t)|base.B2i32(D == t) == t {
		goto aa
	}
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cD
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a5
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fQ - a5
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD - fR
	if b4 != 0 {
		goto ac
	}
	if l3&16 == 0 {
		goto c
	}
	q = l0 + 24
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y < a6 {
		goto ad
	}
	cF = Y
ae:
	if Y < 0 {
		goto af
	}
	a7 = a6 - Y
ag:
	fU = base.I32_div_s(a7*12, int32(10))
	if cE != 0 {
		goto ah
	}
	a8 = fU
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = a8
	fV = base.I32_div_s(a8-a7, int32(2))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fY = base.I32_div_s(fX, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fW + fY
	goto c
y:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if ai == 0 {
		goto aj
	}
	G = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai == 1 {
		goto ak
	}
	J = G + 8
	aj = H
	ak = H
	al = I
	am = I
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aj < K {
		goto am
	}
	an = aj
an:
	if K < ak {
		goto ao
	}
	ao = ak
ap:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if am < L {
		goto aq
	}
	ap = am
ar:
	if L < al {
		goto as
	}
	aq = al
at:
	bv = J + 8
	if uint32(bv) < uint32(G+ai<<3) {
		J = bv
		aj = an
		ak = ao
		al = aq
		am = ap
		goto al
	}
	ar = an
	as = ao
	at = aq
	au = ap
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = as
	goto z
aj:
	ar = 0
	as = r
	at = r
	au = r
	goto q
ak:
	ar = H
	as = H
	at = I
	au = I
	goto q
am:
	an = K
	goto an
ao:
	ao = K
	goto ap
aq:
	ap = L
	goto ar
as:
	aq = L
	goto at
A:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	bz = ef
	bA = by
	goto B
C:
	v = 65536
	bC = 65536
	goto D
E:
	ay = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)+3056))
	if s == ay {
		o = ay
		goto e
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3048)))
	switch ej {
	case 0:
		goto au
	default:
		o = ay
	case 3:
		goto av
	}
e:
	if uint32(o&255) < uint32(ax) {
		goto aw
	}
	bF = ax - 1
ax:
	x = *(*int32)(unsafe.Add(a, uint32(f+bF&255<<2)+2024))
	f6 = *(*int64)(unsafe.Add(a, uint32(x)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(x)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f7
	bG = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+68))
	p = *(*int32)(unsafe.Add(a, uint32(f)+1436))
	k = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if p == k {
		i = bG
		j = bH
		aH = a9
		goto n
	}
	O = 0
	cQ = base.I64_extend_i32_s(k)
	et = base.B2i32(k < O)
	if k < O {
		goto ay
	}
	Z = cQ
az:
	if Z == 0 {
		goto aA
	}
	cR = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aB
	}
	cS = cR
aC:
	cT = base.I64_extend_i32_s(v)
	if v < 0 {
		goto aD
	}
	cU = cT
aE:
	f8 = base.I64_div_u_s(cS*cU+int64(uint64(Z)>>1), Z)
	aA = base.I32_wrap_i64(f8)
aF:
	aB = 0
	bI = v>>31 | 1
	if p < aB {
		goto aG
	}
	aC = bI
aH:
	if k < O {
		goto aI
	}
	bJ = aC
aJ:
	if bJ < 0 {
		goto aK
	}
	bK = aA
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bK
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	P = 0
	cV = base.I64_extend_i32_s(k)
	eu = base.B2i32(k < P)
	if k < P {
		goto aM
	}
	aa = cV
aN:
	if aa == 0 {
		goto aO
	}
	cW = base.I64_extend_i32_s(p)
	if p < 0 {
		goto aP
	}
	cX = cW
aQ:
	cY = base.I64_extend_i32_s(aD)
	if aD < 0 {
		goto aR
	}
	cZ = cY
aS:
	f9 = base.I64_div_u_s(cX*cZ+int64(uint64(aa)>>1), aa)
	aE = base.I32_wrap_i64(f9)
aT:
	aF = 0
	bL = aD>>31 | 1
	if p < aF {
		goto aU
	}
	aG = bL
aV:
	if k < P {
		goto aW
	}
	bM = aG
aX:
	if bM < 0 {
		goto aY
	}
	bN = aE
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bN
	i = bG
	j = bH
	aH = 1
	goto n
av:
	el = *(*int32)(unsafe.Add(a, uint32(f)+3068))
	em = *(*int32)(unsafe.Add(a, uint32(f)+3064))
	if uint32(e-em) < uint32(el) {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+3060))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	w = s + 2
	N = ep | eq<<8
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(N) <= uint32(e) {
		goto a2
	}
a3:
	o = 0
	goto e
au:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	o = ek
	goto e
a0:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3072)))
	o = en
	goto e
a2:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	az = er | es<<8
	if uint32(e) < uint32(az) {
		goto a4
	}
	bE = w + 3
	if uint32(bE) < uint32(s+eo) {
		w = bE
		N = az
		goto a1
	}
	goto a3
a4:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(f)+3072)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(f)+3068)) = az - N
	*(*int32)(unsafe.Add(a, uint32(f)+3064)) = N
	o = bD
	goto e
aw:
	bF = o
	goto ax
ay:
	Z = 0 - cQ
	goto az
aA:
	aA = 2147483647
	goto aF
aB:
	cS = 0 - cR
	goto aC
aD:
	cU = 0 - cT
	goto aE
aG:
	aC = aB - bI
	goto aH
aI:
	bJ = aB - aC
	goto aJ
aK:
	bK = O - aA
	goto aL
aM:
	aa = 0 - cV
	goto aN
aO:
	aE = 2147483647
	goto aT
aP:
	cX = 0 - cW
	goto aQ
aR:
	cZ = 0 - cY
	goto aS
aU:
	aG = aF - bL
	goto aV
aW:
	bM = aF - aG
	goto aX
aY:
	bN = P - aE
	goto aZ
F:
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1301)) = uint8(ez)
	goto G
H:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aI)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.StepsLeft = c - 1
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, eE, e, b+52)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eK
	aJ = eH
	goto I
J:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = c - 1
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, aK, eU, Q)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aL = eW
	bR = 0
	bS = 1
	goto K
L:
	bU = 0
	bV = 0
	goto N
O:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+740))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fc
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = i
	ge = *(*int64)(unsafe.Add(a, uint32(b)+40))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = gf
	goto c
P:
	bZ = 260
	goto Q
R:
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aN)
	fg = *(*int32)(unsafe.Add(a, uint32(d)+580))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+168))
	m.StepsLeft = c - 1
	m.T0[fh].(func(*base.Module, int32, int32, int32, int32, int32))(m, d, aN, e, b+12, b+28)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fj
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	aO = fk
	goto S
p:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(d)+388)))
	if ft != 65535 {
		goto a5
	}
	fw = int32(*(*int16)(unsafe.Add(a, uint32(d)+220)))
	fx = int32(*(*int16)(unsafe.Add(a, uint32(d)+222)))
	aP = fw - fx
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	aQ = aP
	b4 = 0
	goto T
a5:
	fu = int32(*(*int16)(unsafe.Add(a, uint32(d)+458)))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(d)+460)))
	aP = fu - fv
	goto a6
W:
	if l == 0 {
		goto k
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if R == 0 {
		goto k
	}
	cb = R & 3
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 4 <= uint32(R) {
		goto a7
	}
	co = cc
a8:
	B = co
	cp = 0
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = fK + j
	cq = B + 4
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = fL + i
	cr = cp + 1
	if cr&65535 != cb {
		B = B + 8
		cp = cr
		goto a9
	}
k:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fM + j
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cs = fN + i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cs
	ct = cs
	goto X
a7:
	h = cc
	cd = 0
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fC + j
	ce = 4
	cf = h + ce
	fD = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = fD + i
	cg = h + 8
	fE = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fE + j
	ch = h + 12
	fF = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = fF + i
	ci = h + 16
	fG = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = fG + j
	cj = h + 20
	fH = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = fH + i
	ck = h + 24
	fI = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fI + j
	cl = h + 28
	fJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = fJ + i
	cm = h + 32
	cn = cd + ce
	if cn&65535 != R&65532 {
		h = cm
		cd = cn
		goto ba
	}
	if cb == 0 {
		goto k
	}
	co = cm
	goto a8
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bR&base.B2i32(fO != 0) != 0 {
		goto r
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	if cx == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = cx + 1
	C = fP
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gq = int64(*(*int32)(unsafe.Add(a, uint32(C))))
	db = gq * base.I64_extend_i32_s(cw)
	dc = 63
	dd = 32768
	de = 16
	gr = int64(uint64(db+db>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(gr)
	cz = C + 4
	gs = int64(*(*int32)(unsafe.Add(a, uint32(cz))))
	df = gs * base.I64_extend_i32_s(cv)
	gt = int64(uint64(df+df>>(uint(dc)%64)+dd) >> (uint(de) % 64))
	*(*uint32)(unsafe.Add(a, uint32(cz))) = uint32(gt)
	cA = 1
	cB = cy - cA
	if uint32(cA) < uint32(cB) {
		cy = cB
		C = C + 8
		goto bb
	}
r:
	dg = base.I64_extend_i32_s(cv) * base.I64_extend_i32_s(ct)
	dh = 63
	di = 32768
	dj = 16
	gu = int64(uint64(dg+dg>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(gu)
	gv = int64(*(*int32)(unsafe.Add(a, uint32(l0)+40)))
	dk = gv * base.I64_extend_i32_s(cw)
	gw = int64(uint64(dk+dk>>(uint(dh)%64)+di) >> (uint(dj) % 64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(gw)
	goto Z
aa:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aS == 0 {
		goto bc
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if aS == 1 {
		goto bd
	}
	V = S + 8
	aT = T
	aU = T
	aV = U
	aW = U
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aT < W {
		goto bf
	}
	aX = aT
bg:
	if W < aU {
		goto bh
	}
	aY = aU
bi:
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW < X {
		goto bj
	}
	aZ = aW
bk:
	if X < aV {
		goto bl
	}
	a0 = aV
bm:
	cC = V + 8
	if uint32(cC) < uint32(S+aS<<3) {
		V = cC
		aT = aX
		aU = aY
		aV = a0
		aW = aZ
		goto be
	}
	a1 = aX
	a2 = aY
	a3 = a0
	a4 = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a2
	goto ab
bc:
	a1 = 0
	a2 = t
	a3 = t
	a4 = t
	goto s
bd:
	a1 = T
	a2 = T
	a3 = U
	a4 = U
	goto s
bf:
	aX = W
	goto bg
bh:
	aY = W
	goto bi
bj:
	aZ = X
	goto bk
bl:
	a0 = X
	goto bm
ac:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fT = base.I32_div_s(fS, int32(-2))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fT + a5
	gx = int64(*(*int32)(unsafe.Add(a, uint32(l0)+168)))
	gy = int64(*(*int32)(unsafe.Add(a, uint32(l0)+48)))
	dl = gx * gy
	gz = int64(uint64(dl+dl>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(gz)
	goto c
ad:
	cF = a6
	goto ae
af:
	a7 = cF
	goto ag
ah:
	a8 = cE
	goto ai
}
func Fn15138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, n, f, j, d, o, p, v, w, e, c, cd, fi, D, H, B int32
	var fj, I, fk, fl, q, t, fm, ce, fn, fo, cf, fp, fq, fr, fs, ft int32
	var fu, cg, fv, fw, ch, J, fx, fy, fz, K, fA, y, fB, z, sE, ci int32
	var sF, fC, sG, fD, sH, fE, sI, fF, sJ, fG, sK, fH, fI, fJ, fK, cj int32
	var ck, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ int32
	var s0, fL, fM, L, N, O, fN, fO, fP, s1, cl, fQ, cm, fR, s2, cn int32
	var fS, co, cp, fT, fU, fV, fW, fX, fY, fZ, f0, f1, s3, cq, f2, f3 int32
	var f4, P, Q, R, f5, f6, f7, s4, cr, f8, cs, f9, s5, ct, ga, cu int32
	var cv, gb, gc, gd, ge, gf, gg, gh, gi, gj, s6, cw, gk, gl, cx, r int32
	var cy, g, s, i, l, u, S, s7, s8, s9, ta, k, gm, T, gn, gp int32
	var gq, gr, U, V, W, gs, cz, gt, gu, gv, cA, gw, gx, gy, gz, gA int32
	var cB, gB, gC, gD, gE, gF, gG, gH, gI, tb, tc, gJ, X, gK, gL, gM int32
	var gN, Y, Z, aa, gO, cC, gP, gQ, gR, cD, gS, gT, gU, gV, gW, cE int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, td, te, g5, ab, ac, ad, g6, cF int32
	var g7, g8, g9, cG, ha, hb, hc, hd, he, cH, hf, hg, hh, hi, hj, hk int32
	var hl, hm, tf, tg, cI, hn, ae, af, ag, ho, hp, hq, th, cJ, hr, cK int32
	var hs, ti, cL, ht, cM, cN, hu, hv, hw, hx, hy, hz, hA, hB, hC, tj int32
	var cO, hD, hE, hF, ah, ai, aj, hG, cP, hH, hI, hJ, cQ, hK, hL, hM int32
	var hN, hO, cR, hP, hQ, hR, hS, hT, hU, hV, hW, tk, tl, hX, ak, al int32
	var am, hY, hZ, h0, tm, cS, h1, cT, h2, tn, cU, h3, cV, cW, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, to, cX, id, an, cY, ie, ao, ig, ih int32
	var ii, ij, ap, aq, ar, ik, cZ, il, im, in, c0, io, ip, iq, ir, is int32
	var c1, it, iu, iv, iw, ix, iy, iz, iA, tp, tq, iB, iC, as, at, au int32
	var iD, c2, iE, iF, iG, c3, iH, iI, iJ, iK, iL, c4, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, tr, ts, iU, iV, av, aw, ax, iW, c5, iX, iY, iZ int32
	var c6, i0, i1, i2, i3, c7, c8, i4, i5, i6, i7, i8, i9, ja, c9, jb int32
	var jc, jd, je, jf, ay, az, E, aA, aB, tt, tu, tv, tw, jg, aC, aD int32
	var aE, jh, ji, jj, tx, da, jk, db, jl, ty, dc, jm, dd, de, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, tz, df, jw, jx, jy, aF, jz, jA, jB int32
	var jC, aG, aH, aI, jD, dg, jE, jF, jG, dh, jH, jI, jJ, jK, jL, di int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, tA, tB, jU, aJ, aK, aL, jV, dj int32
	var jW, jX, jY, dk, jZ, j0, j1, j2, j3, dl, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, tC, tD, kc, kd, tE, tF, tG, tH, F, ke, kf, aM, kg, kh int32
	var ki, kj, kk, aN, aO, aP, kl, dm, km, kn, ko, dn, kp, kq, kr, ks int32
	var kt, do, ku, kv, kw, kx, ky, kz, kA, kB, tI, tJ, kC, aQ, aR, aS int32
	var kD, dp, kE, kF, kG, dq, kH, kI, kJ, kK, kL, dr, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, tK, tL, kU, kV, aT, kW, aU, aV, aW, kX, kY, kZ int32
	var tM, ds, k0, dt, k1, tN, du, k2, dv, dw, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, tO, dx, lc, dy, tP, tQ, tR, tS, ld, tT, aX, le, aY int32
	var aZ, a0, lf, lg, lh, tU, dz, li, dA, lj, tV, dB, lk, ll, dC, lm int32
	var ln, lo, lp, lq, lr, ls, lt, tW, tX, dD, dE, tY, tZ, t0, t1, G int32
	var A, lu, lv, dF, dG, lw, lx, ly, lz, lA, lB, a1, a2, a3, lC, dH int32
	var lD, lE, lF, dI, lG, lH, lI, lJ, lK, dJ, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, t2, t3, lT, a4, a5, a6, lU, dK, lV, lW, lX, dL, lY, lZ int32
	var l3, l4, l5, dM, l6, l7, l8, l9, ma, mb, mc, md, t4, t5, me, a7 int32
	var a8, a9, mf, mg, mh, t6, dN, mi, dO, mj, t7, dP, mk, ml, dQ, mm int32
	var mn, mo, mp, mq, mr, ms, mt, t8, t9, x, mu, ba, bb, bc, mv, mw int32
	var mx, ua, dR, my, dS, mz, ub, dT, mA, dU, dV, mB, mC, mD, mE, mF int32
	var mG, mH, mI, mJ, uc, dW, mK, mL, ud, mM, mN, bd, mO, mP, mQ, mR int32
	var mS, be, bf, bg, mT, dX, mU, mV, mW, dY, mX, mY, mZ, m0, m1, dZ int32
	var m2, m3, m4, m5, m6, m7, m8, m9, ue, uf, na, bh, bi, bj, nb, d0 int32
	var nc, nd, ne, d1, nf, ng, nh, ni, nj, d2, nk, nl, nm, nn, no, np int32
	var nq, nr, ug, uh, ns, bk, bl, bm, nt, d3, nu, nv, nw, d4, nx, ny int32
	var nz, nA, d5, d6, nB, nC, nD, nE, nF, nG, nH, d7, nI, nJ, nK, nL int32
	var ui, d8, uj, uk, ul, um, nM, bn, bo, bp, nN, d9, nO, nP, nQ, ea int32
	var nR, nS, nT, nU, nV, eb, nW, nX, nY, nZ, n0, n1, n2, n3, un, uo int32
	var n4, n5, bq, br, bs, n6, n7, n8, up, ec, n9, ed, oa, uq, ee, ob int32
	var ef, eg, oc, od, oe, of, og, oh, oi, oj, ok, ur, eh, ol, om, us int32
	var h, on, ei, ej, oo, op, oq, or, os, ot, bt, bu, bv, ou, ek, ov int32
	var ow, ox, el, oy, oz, oA, oB, oC, em, oD, oE, oF, oG, oH, oI, oJ int32
	var oK, ut, uu, oL, bw, bx, by, oM, en, oN, oO, oP, eo, oQ, oR, oS int32
	var oT, oU, ep, oV, oW, oX, oY, oZ, o0, o1, o2, uv, uw, o3, bz, bA int32
	var bB, o4, o5, o6, ux, eq, o7, er, o8, uy, es, o9, pa, et, pb, pc int32
	var pd, pe, pf, pg, ph, pi, uz, uA, pj, pk, pl, eu, ev, pm, pn, po int32
	var pp, pq, pr, bC, bD, bE, ps, ew, pt, pu, pv, ex, pw, px, py, pz int32
	var pA, ey, pB, pC, pD, pE, pF, pG, pH, pI, uB, uC, pJ, bF, bG, bH int32
	var pK, ez, pL, pM, pN, eA, pO, pP, pQ, pR, pS, eB, pT, pU, pV, pW int32
	var pX, pY, pZ, p0, uD, uE, p1, bI, bJ, bK, p2, p3, p4, uF, eC, p5 int32
	var eD, p6, uG, eE, p7, p8, eF, p9, qa, qb, qc, qd, qe, qf, qg, uH int32
	var uI, bL, uJ, uK, uL, uM, qh, bM, bN, bO, qi, qj, qk, uN, eG, ql int32
	var eH, qm, uO, eI, qn, eJ, eK, qo, qp, qq, qr, qs, qt, qu, qv, qw int32
	var uP, eL, qx, qy, uQ, uR, uS, uT, qz, eM, eN, qA, qB, qC, qD, qE int32
	var qF, bP, bQ, bR, qG, eO, qH, qI, qJ, eP, qK, qL, qM, qN, qO, eQ int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, uU, uV, qX, bS, bT, bU, qY, eR int32
	var qZ, q0, q1, eS, q2, q3, q4, q5, q6, eT, q7, q8, q9, ra, rb, rc int32
	var rd, re, uW, uX, rf, bV, bW, bX, rg, rh, ri, uY, eU, rj, eV, rk int32
	var uZ, eW, rl, rm, eX, rn, ro, rp, rq, rr, rs, rt, ru, u0, u1, rv int32
	var bY, bZ, b0, rw, rx, ry, u2, eY, rz, eZ, rA, u3, e0, rB, rC, e1 int32
	var rD, rE, rF, rG, rH, rI, rJ, rK, u4, u5, rL, b1, b2, b3, rM, e2 int32
	var rN, rO, rP, e3, rQ, rR, rS, rT, rU, e4, rV, rW, rX, rY, rZ, r0 int32
	var r1, r2, u6, u7, r3, b4, b5, b6, r4, r5, r6, u8, e5, r7, e6, r8 int32
	var u9, e7, r9, sa, e8, sb, sc, sd, se, sf, sg, sh, si, va, vb, sj int32
	var b7, b8, b9, sk, e9, sl, sm, sn, fa, so, sp, sq, sr, ss, fb, st int32
	var su, sv, sw, sx, sy, sz, sA, vc, vd, ve, vf, sB, fc, fd, ca, vg int32
	var fe, vh, ff, vi, fg, vj, fh, sC, cb, vk, vl, vm, vn, sD, cc, vo int32
	var vp, vq, vr int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sL, sN, sP, sR, sT, sV, sX, sZ, s7, s9, tt, tv, tE, tG, tP, tR
	_, _, _, _, _, _, _, _ = tY, t0, uj, ul, uJ, uL, uQ, uS
	C = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(29 < e)&base.B2i32(30 <= c) == C {
		goto o
	}
	cx = 1
	r = c + cx
	cy = 2
	g = l2 + r<<(uint(cy)%32)
	s = e + cx
	i = g + s<<(uint(cy)%32)
	l = c + e
	u = l + cx
	S = base.B2i32(uint32(c) < uint32(e))
	if S == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	s9 = Fn15015(m, i, v, e, f, c)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
q:
	k = u<<(uint(cy)%32) + i
	gm = r
	T = c<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm - 1
	if gn <= 0 {
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(T+d)))
	gq = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if gp == gq {
		gm = gn
		T = T - 4
		goto r
	}
	if uint32(gq) < uint32(gp) {
		goto f
	}
	gr = 0
	if c != 1 {
		goto s
	}
	gF = d
	gG = j
	gH = d
	gI = gr
t:
	tb = *(*int32)(unsafe.Add(a, uint32(gG)))
	tc = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = tb - tc - gI
u:
	gJ = r
	X = c<<2 - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = gJ - 1
	if gK <= 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(X+f)))
	gM = *(*int32)(unsafe.Add(a, uint32(X+d)))
	if gL == gM {
		gJ = gK
		X = X - 4
		goto v
	}
	if uint32(gL) <= uint32(gM) {
		goto x
	}
w:
	gN = 0
	if c != 1 {
		goto y
	}
	g1 = f
	g2 = f
	g3 = d
	g4 = gN
z:
	td = *(*int32)(unsafe.Add(a, uint32(g2)))
	te = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = td - te - g4
A:
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = 0
	cY = 1
B:
	ie = r
	ao = c<<2 - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = ie - 1
	if ig <= 0 {
		goto D
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ao+n)))
	ii = *(*int32)(unsafe.Add(a, uint32(ao+f)))
	if ih == ii {
		ie = ig
		ao = ao - 4
		goto C
	}
	if uint32(ih) <= uint32(ii) {
		goto E
	}
D:
	ij = 0
	if c != 1 {
		goto F
	}
	ix = l2
	iy = n
	iz = f
	iA = ij
G:
	tp = *(*int32)(unsafe.Add(a, uint32(iy)))
	tq = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = tp - tq - iA
H:
	iB = 0
	ay = iB
	az = C
	E = cY
	aA = 1
	aB = iB
b:
	*(*int32)(unsafe.Add(a, uint32(l2+c<<2))) = ay
	if S == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	tv = Fn15015(m, k, o, e, n, c)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
J:
	jg = 0
	if l != 1 {
		goto K
	}
	jr = n
	js = i
	jt = k
	ju = jg
L:
	jv = *(*int32)(unsafe.Add(a, uint32(jt)))
	tz = *(*int32)(unsafe.Add(a, uint32(js)))
	df = jv + tz
	jw = df + ju
	*(*int32)(unsafe.Add(a, uint32(jr))) = jw
	jx = base.B2i32(uint32(df) < uint32(jv)) | base.B2i32(uint32(jw) < uint32(df))
M:
	*(*int32)(unsafe.Add(a, uint32(n+l<<2))) = jx
	jy = s
	aF = e<<2 - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = jy - 1
	if jz <= 0 {
		goto O
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF+w)))
	jB = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	if jA == jB {
		jy = jz
		aF = aF - 4
		goto N
	}
	if uint32(jA) <= uint32(jB) {
		goto P
	}
O:
	jC = 0
	if e != 1 {
		goto Q
	}
	jQ = g
	jR = w
	jS = v
	jT = jC
R:
	tA = *(*int32)(unsafe.Add(a, uint32(jR)))
	tB = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = tA - tB - jT
S:
	kc = E
	kd = 1
T:
	if S == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	tG = Fn15015(m, k, g, e, d, c)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
V:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k+l<<2))) = F
	if kd == F {
		goto W
	}
	aT = g + e<<2
	kW = 0
	if e != 1 {
		goto X
	}
	k7 = g
	k8 = g
	k9 = p
	la = kW
Y:
	lb = *(*int32)(unsafe.Add(a, uint32(k9)))
	tO = *(*int32)(unsafe.Add(a, uint32(k8)))
	dx = lb + tO
	lc = dx + la
	*(*int32)(unsafe.Add(a, uint32(k7))) = lc
	dy = base.B2i32(uint32(dx) < uint32(lb)) | base.B2i32(uint32(lc) < uint32(dx))
Z:
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy == 0 {
		dD = F
		dE = aT
		goto g
	}
	if uint32(e) < uint32(c) {
		goto aa
	}
	m.StepsLeft = b - 1
	tR = Fn15015(m, d, g, s, f, c)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
ab:
	ld = c << 2
	tT = *(*int32)(unsafe.Add(a, uint32(f+ld)))
	if tT == 0 {
		G = F
		A = aT
		goto c
	}
	aX = ld + d
	le = 0
	if s != 1 {
		goto ac
	}
	lq = aX
	lr = aX
	ls = g
	lt = le
ad:
	tW = *(*int32)(unsafe.Add(a, uint32(ls)))
	tX = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = tW + tX + lt
ae:
	G = F
	A = aT
c:
	lu = 0
	lv = l << 2
	*(*int32)(unsafe.Add(a, uint32(i+lv))) = lu
	if az != G {
		goto af
	}
	me = 0
	if u != 1 {
		goto ag
	}
	mq = d
	mr = d
	ms = i
	mt = me
ah:
	t8 = *(*int32)(unsafe.Add(a, uint32(ms)))
	t9 = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = t8 + t9 + mt
ai:
	x = lu
h:
	if G != 0 {
		goto aj
	}
	ud = *(*int32)(unsafe.Add(a, uint32(A)))
	if ud != 0 {
		goto ak
	}
	mM = 2
	mN = s
	bd = e << (uint(mM) % 32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = mN - 1
	if mO <= 0 {
		goto am
	}
	mP = 4
	mQ = *(*int32)(unsafe.Add(a, uint32(bd+(l2+c<<(uint(mM)%32)))))
	mR = *(*int32)(unsafe.Add(a, uint32(bd+o-mP)))
	if mQ == mR {
		mN = mO
		bd = bd - mP
		goto al
	}
	if uint32(mQ) <= uint32(mR) {
		goto an
	}
am:
	mS = 0
	if e != 1 {
		goto ao
	}
	m6 = g
	m7 = g
	m8 = o
	m9 = mS
ap:
	ue = *(*int32)(unsafe.Add(a, uint32(m7)))
	uf = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = ue - uf - m9
aq:
	d8 = 0
i:
	if uint32(e) < uint32(c) {
		goto ar
	}
	m.StepsLeft = b - 1
	ul = Fn15015(m, i, g, s, j, c)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
as:
	if aA == 0 {
		goto at
	}
	n4 = f + c<<2
	n5 = 0
	if c != 1 {
		goto au
	}
	og = f
	oh = f
	oi = j
	oj = n5
av:
	ok = *(*int32)(unsafe.Add(a, uint32(oi)))
	ur = *(*int32)(unsafe.Add(a, uint32(oh)))
	eh = ok + ur
	ol = eh + oj
	*(*int32)(unsafe.Add(a, uint32(og))) = ol
	om = base.B2i32(uint32(eh) < uint32(ok)) | base.B2i32(uint32(ol) < uint32(eh))
aw:
	us = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = om + us
ax:
	h = e + r
	if d8 != x {
		goto ay
	}
	o3 = 0
	if h != 1 {
		goto az
	}
	pf = j
	pg = d
	ph = i
	pi = o3
aA:
	uz = *(*int32)(unsafe.Add(a, uint32(ph)))
	uA = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = uz + uA + pi
j:
	pj = x
aB:
	if x == kc {
		goto aC
	}
	p1 = 0
	if h != 1 {
		goto aD
	}
	qd = d
	qe = d
	qf = k
	qg = p1
aE:
	uH = *(*int32)(unsafe.Add(a, uint32(qf)))
	uI = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = uH + uI + qg
aF:
	bL = x
k:
	if uint32(e) <= uint32(r) {
		goto aG
	}
	m.StepsLeft = b - 1
	uL = Fn15015(m, i, p, e, l2, r)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
aH:
	qh = 0
	if e != 1 {
		goto aI
	}
	qs = g
	qt = w
	qu = p
	qv = qh
aJ:
	qw = *(*int32)(unsafe.Add(a, uint32(qu)))
	uP = *(*int32)(unsafe.Add(a, uint32(qt)))
	eL = qw + uP
	qx = eL + qv
	*(*int32)(unsafe.Add(a, uint32(qs))) = qx
	qy = base.B2i32(uint32(eL) < uint32(qw)) | base.B2i32(uint32(qx) < uint32(eL))
aK:
	*(*int32)(unsafe.Add(a, uint32(A))) = qy
	if S == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	uS = Fn15015(m, k, g, s, f, r)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
aM:
	if bL != aB {
		goto aN
	}
	rf = 0
	if h != 1 {
		goto aO
	}
	rr = f
	rs = d
	rt = i
	ru = rf
aP:
	u0 = *(*int32)(unsafe.Add(a, uint32(rt)))
	u1 = *(*int32)(unsafe.Add(a, uint32(rs)))
	*(*int32)(unsafe.Add(a, uint32(rr))) = u0 + u1 + ru
d:
	if bL != 0 {
		goto aQ
	}
	rL = 0
	if h != 1 {
		goto aR
	}
	rZ = d
	r0 = k
	r1 = d
	r2 = rL
aS:
	u6 = *(*int32)(unsafe.Add(a, uint32(r0)))
	u7 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = u6 - u7 - r2
l:
	if pj != 0 {
		goto aT
	}
	sj = 0
	if h != 1 {
		goto aU
	}
	sx = j
	sy = k
	sz = j
	sA = sj
aV:
	vc = *(*int32)(unsafe.Add(a, uint32(sy)))
	vd = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = vc - vd - sA
e:
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sB = ve + vf
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fd = 2
	ca = sB << (uint(fd) % 32)
	vg = *(*int32)(unsafe.Add(a, uint32(fc+ca)))
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(fe+ca)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	vi = *(*int32)(unsafe.Add(a, uint32(ff+ca)))
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(ca+fg)))
	fh = 0
	sC = sB - base.B2i32(vg|vh|vi|vj == fh)
	cb = sC << (uint(fd) % 32)
	vk = *(*int32)(unsafe.Add(a, uint32(fc+cb)))
	vl = *(*int32)(unsafe.Add(a, uint32(cb+fe)))
	vm = *(*int32)(unsafe.Add(a, uint32(cb+ff)))
	vn = *(*int32)(unsafe.Add(a, uint32(cb+fg)))
	sD = sC - base.B2i32(vk|vl|vm|vn == fh)
	cc = sD << (uint(fd) % 32)
	vo = *(*int32)(unsafe.Add(a, uint32(fc+cc)))
	vp = *(*int32)(unsafe.Add(a, uint32(cc+fe)))
	vq = *(*int32)(unsafe.Add(a, uint32(cc+ff)))
	vr = *(*int32)(unsafe.Add(a, uint32(cc+fg)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = sD - base.B2i32(vo|vp|vq|vr == fh) + 1
	m.StepsLeft = b
	return
o:
	cd = 2
	fi = c << (uint(cd) % 32)
	D = l2 + fi
	H = D + fi + e<<(uint(cd)%32)
	B = c + e
	fj = 1
	I = c - fj
	fk = 7
	fl = I & fk
	q = n
	t = f
	fm = fj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto aX
	}
aY:
	if e <= c {
		goto aZ
	}
	m.StepsLeft = b - 1
	sT = Fn15015(m, D, o, e, q, c)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sV = Fn15015(m, H, w, e, t, c)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sX = Fn15015(m, q, v, e, t, c)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sZ = Fn15015(m, t, p, e, l2, c)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
a0:
	fL = B << 2
	fM = 0
	if B != 1 {
		goto a1
	}
	fX = q
	fY = q
	fZ = D
	f0 = fM
a2:
	f1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	s3 = *(*int32)(unsafe.Add(a, uint32(fY)))
	cq = f1 + s3
	f2 = cq + f0
	*(*int32)(unsafe.Add(a, uint32(fX))) = f2
	f3 = base.B2i32(uint32(cq) < uint32(f1)) | base.B2i32(uint32(f2) < uint32(cq))
a3:
	*(*int32)(unsafe.Add(a, uint32(q+fL))) = f3
	f4 = 0
	if B != 1 {
		goto a4
	}
	gf = t
	gg = t
	gh = H
	gi = f4
a5:
	gj = *(*int32)(unsafe.Add(a, uint32(gh)))
	s6 = *(*int32)(unsafe.Add(a, uint32(gg)))
	cw = gj + s6
	gk = cw + gi
	*(*int32)(unsafe.Add(a, uint32(gf))) = gk
	gl = base.B2i32(uint32(cw) < uint32(gj)) | base.B2i32(uint32(gk) < uint32(cw))
a6:
	*(*int32)(unsafe.Add(a, uint32(fL+t))) = gl
	if fm != 0 {
		q = j
		t = d
		fm = 0
		goto aW
	}
	goto e
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto a7
	}
	if fl == 0 {
		goto a8
	}
	fn = ce
	fo = fl
	cf = l2
	fp = I
	fq = q
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fn
	fr = 1
	fs = fp - fr
	ft = 4
	fu = cf + ft
	cg = fq + ft
	fv = *(*int32)(unsafe.Add(a, uint32(cg)))
	fw = fo - fr
	if fw != 0 {
		fn = fv
		fo = fw
		cf = fu
		fp = fs
		fq = cg
		goto a9
	}
	ch = fv
	J = fu
	fx = fs
	fy = cg
ba:
	if uint32(c-cd) < uint32(fk) {
		cj = ch
		ck = J
		goto m
	}
	fz = ch
	K = 0
	fA = fx
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = K + J
	*(*int32)(unsafe.Add(a, uint32(y))) = fz
	fB = 4
	z = K + fy
	sE = *(*int32)(unsafe.Add(a, uint32(z+fB)))
	*(*int32)(unsafe.Add(a, uint32(y+fB))) = sE
	ci = 8
	sF = *(*int32)(unsafe.Add(a, uint32(z+ci)))
	*(*int32)(unsafe.Add(a, uint32(y+ci))) = sF
	fC = 12
	sG = *(*int32)(unsafe.Add(a, uint32(z+fC)))
	*(*int32)(unsafe.Add(a, uint32(y+fC))) = sG
	fD = 16
	sH = *(*int32)(unsafe.Add(a, uint32(z+fD)))
	*(*int32)(unsafe.Add(a, uint32(y+fD))) = sH
	fE = 20
	sI = *(*int32)(unsafe.Add(a, uint32(z+fE)))
	*(*int32)(unsafe.Add(a, uint32(y+fE))) = sI
	fF = 24
	sJ = *(*int32)(unsafe.Add(a, uint32(z+fF)))
	*(*int32)(unsafe.Add(a, uint32(y+fF))) = sJ
	fG = 28
	sK = *(*int32)(unsafe.Add(a, uint32(z+fG)))
	*(*int32)(unsafe.Add(a, uint32(y+fG))) = sK
	fH = 32
	fI = K + fH
	fJ = *(*int32)(unsafe.Add(a, uint32(z+fH)))
	fK = fA - ci
	if fK != 0 {
		fz = fJ
		K = fI
		fA = fK
		goto bb
	}
	cj = fJ
	ck = fI + J
m:
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj
	goto aY
a7:
	cj = ce
	ck = l2
	goto m
a8:
	ch = ce
	J = l2
	fx = I
	fy = q
	goto ba
aZ:
	m.StepsLeft = b - 1
	sL = Fn15015(m, D, q, c, o, e)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sN = Fn15015(m, H, t, c, w, e)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sP = Fn15015(m, q, t, c, v, e)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sR = Fn15015(m, t, l2, c, p, e)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS == 0 {
		goto a0
	}
a:
	m.StepsLeft = b
	return
a1:
	L = q
	N = q
	O = D
	fN = B & -2
	fO = fM
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)))
	s1 = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = fP + s1
	fQ = fO + cl
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	cm = 4
	fR = *(*int32)(unsafe.Add(a, uint32(O+cm)))
	s2 = *(*int32)(unsafe.Add(a, uint32(N+cm)))
	cn = fR + s2
	fS = cn + (base.B2i32(uint32(cl) < uint32(fP)) | base.B2i32(uint32(fQ) < uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(L+cm))) = fS
	co = base.B2i32(uint32(cn) < uint32(fR)) | base.B2i32(uint32(fS) < uint32(cn))
	cp = 8
	fT = L + cp
	fU = O + cp
	fV = N + cp
	fW = fN - 2
	if fW != 0 {
		L = fT
		N = fV
		O = fU
		fN = fW
		fO = co
		goto bc
	}
	if B&1 == 0 {
		f3 = co
		goto a3
	}
	fX = fT
	fY = fV
	fZ = fU
	f0 = co
	goto a2
a4:
	P = t
	Q = t
	R = H
	f5 = B & -2
	f6 = f4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(R)))
	s4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	cr = f7 + s4
	f8 = f6 + cr
	*(*int32)(unsafe.Add(a, uint32(P))) = f8
	cs = 4
	f9 = *(*int32)(unsafe.Add(a, uint32(R+cs)))
	s5 = *(*int32)(unsafe.Add(a, uint32(Q+cs)))
	ct = f9 + s5
	ga = ct + (base.B2i32(uint32(cr) < uint32(f7)) | base.B2i32(uint32(f8) < uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(P+cs))) = ga
	cu = base.B2i32(uint32(ct) < uint32(f9)) | base.B2i32(uint32(ga) < uint32(ct))
	cv = 8
	gb = P + cv
	gc = R + cv
	gd = Q + cv
	ge = f5 - 2
	if ge != 0 {
		P = gb
		Q = gd
		R = gc
		f5 = ge
		f6 = cu
		goto bd
	}
	if B&1 == 0 {
		gl = cu
		goto a6
	}
	gf = gb
	gg = gd
	gh = gc
	gi = cu
	goto a5
p:
	m.StepsLeft = b - 1
	s7 = Fn15015(m, i, f, c, v, e)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	goto q
be:
	iV = 0
	if c != 1 {
		goto bf
	}
	i8 = l2
	i9 = f
	ja = n
	c9 = iV
bg:
	jb = *(*int32)(unsafe.Add(a, uint32(i9)))
	jc = *(*int32)(unsafe.Add(a, uint32(ja)))
	jd = jb - jc
	*(*int32)(unsafe.Add(a, uint32(i8))) = jd - c9
	je = base.B2i32(uint32(jb) < uint32(jc)) | base.B2i32(uint32(jd) < uint32(c9))
bh:
	jf = 1
	ay = an - je
	az = C
	E = C
	aA = jf
	aB = jf
	goto b
f:
	hF = 0
	if c != 1 {
		goto bi
	}
	hT = d
	hU = d
	hV = j
	hW = hF
bj:
	tk = *(*int32)(unsafe.Add(a, uint32(hU)))
	tl = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = tk - tl - hW
bk:
	hX = 0
	if c != 1 {
		goto bl
	}
	h8 = f
	h9 = f
	ia = d
	ib = hX
bm:
	ic = *(*int32)(unsafe.Add(a, uint32(ia)))
	to = *(*int32)(unsafe.Add(a, uint32(h9)))
	cX = ic + to
	id = cX + ib
	*(*int32)(unsafe.Add(a, uint32(h8))) = id
	an = base.B2i32(uint32(cX) < uint32(ic)) | base.B2i32(uint32(id) < uint32(cX))
bn:
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = an
	if an != 0 {
		goto be
	}
	cY = 0
	goto B
s:
	U = d
	V = j
	W = d
	gs = c & -2
	cz = gr
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(V)))
	gu = *(*int32)(unsafe.Add(a, uint32(W)))
	gv = gt - gu
	*(*int32)(unsafe.Add(a, uint32(U))) = gv - cz
	cA = 4
	gw = *(*int32)(unsafe.Add(a, uint32(V+cA)))
	gx = *(*int32)(unsafe.Add(a, uint32(W+cA)))
	gy = gw - gx
	gz = base.B2i32(uint32(gt) < uint32(gu)) | base.B2i32(uint32(gv) < uint32(cz))
	*(*int32)(unsafe.Add(a, uint32(U+cA))) = gy - gz
	gA = base.B2i32(uint32(gw) < uint32(gx)) | base.B2i32(uint32(gy) < uint32(gz))
	cB = 8
	gB = U + cB
	gC = W + cB
	gD = V + cB
	gE = gs - 2
	if gE != 0 {
		U = gB
		V = gD
		W = gC
		gs = gE
		cz = gA
		goto bo
	}
	if c&1 == 0 {
		goto u
	}
	gF = gB
	gG = gD
	gH = gC
	gI = gA
	goto t
x:
	g5 = 0
	if c != 1 {
		goto bp
	}
	hj = f
	hk = d
	hl = f
	hm = g5
bq:
	tf = *(*int32)(unsafe.Add(a, uint32(hk)))
	tg = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = tf - tg - hm
br:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(f+c<<2))) = cI
	hn = 1
	if c != hn {
		goto bs
	}
	hy = l2
	hz = f
	hA = n
	hB = cI
bt:
	hC = *(*int32)(unsafe.Add(a, uint32(hA)))
	tj = *(*int32)(unsafe.Add(a, uint32(hz)))
	cO = hC + tj
	hD = cO + hB
	*(*int32)(unsafe.Add(a, uint32(hy))) = hD
	hE = base.B2i32(uint32(cO) < uint32(hC)) | base.B2i32(uint32(hD) < uint32(cO))
bu:
	ay = hE
	az = hn
	E = 1
	aA = C
	aB = 0
	goto b
y:
	Y = f
	Z = f
	aa = d
	gO = c & -2
	cC = gN
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Z)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	gR = gP - gQ
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR - cC
	cD = 4
	gS = *(*int32)(unsafe.Add(a, uint32(Z+cD)))
	gT = *(*int32)(unsafe.Add(a, uint32(aa+cD)))
	gU = gS - gT
	gV = base.B2i32(uint32(gP) < uint32(gQ)) | base.B2i32(uint32(gR) < uint32(cC))
	*(*int32)(unsafe.Add(a, uint32(Y+cD))) = gU - gV
	gW = base.B2i32(uint32(gS) < uint32(gT)) | base.B2i32(uint32(gU) < uint32(gV))
	cE = 8
	gX = Y + cE
	gY = aa + cE
	gZ = Z + cE
	g0 = gO - 2
	if g0 != 0 {
		Y = gX
		Z = gZ
		aa = gY
		gO = g0
		cC = gW
		goto bv
	}
	if c&1 == 0 {
		goto A
	}
	g1 = gX
	g2 = gZ
	g3 = gY
	g4 = gW
	goto z
bp:
	ab = f
	ac = d
	ad = f
	g6 = c & -2
	cF = g5
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g9 = g7 - g8
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9 - cF
	cG = 4
	ha = *(*int32)(unsafe.Add(a, uint32(ac+cG)))
	hb = *(*int32)(unsafe.Add(a, uint32(ad+cG)))
	hc = ha - hb
	hd = base.B2i32(uint32(g7) < uint32(g8)) | base.B2i32(uint32(g9) < uint32(cF))
	*(*int32)(unsafe.Add(a, uint32(ab+cG))) = hc - hd
	he = base.B2i32(uint32(ha) < uint32(hb)) | base.B2i32(uint32(hc) < uint32(hd))
	cH = 8
	hf = ab + cH
	hg = ad + cH
	hh = ac + cH
	hi = g6 - 2
	if hi != 0 {
		ab = hf
		ac = hh
		ad = hg
		g6 = hi
		cF = he
		goto bw
	}
	if c&1 == 0 {
		goto br
	}
	hj = hf
	hk = hh
	hl = hg
	hm = he
	goto bq
bs:
	ae = l2
	af = f
	ag = n
	ho = c & -2
	hp = cI
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	th = *(*int32)(unsafe.Add(a, uint32(af)))
	cJ = hq + th
	hr = hp + cJ
	*(*int32)(unsafe.Add(a, uint32(ae))) = hr
	cK = 4
	hs = *(*int32)(unsafe.Add(a, uint32(ag+cK)))
	ti = *(*int32)(unsafe.Add(a, uint32(af+cK)))
	cL = hs + ti
	ht = cL + (base.B2i32(uint32(cJ) < uint32(hq)) | base.B2i32(uint32(hr) < uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae+cK))) = ht
	cM = base.B2i32(uint32(cL) < uint32(hs)) | base.B2i32(uint32(ht) < uint32(cL))
	cN = 8
	hu = ae + cN
	hv = ag + cN
	hw = af + cN
	hx = ho - 2
	if hx != 0 {
		ae = hu
		af = hw
		ag = hv
		ho = hx
		hp = cM
		goto bx
	}
	if c&1 == 0 {
		hE = cM
		goto bu
	}
	hy = hu
	hz = hw
	hA = hv
	hB = cM
	goto bt
bi:
	ah = d
	ai = d
	aj = j
	hG = c & -2
	cP = hF
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ai)))
	hI = *(*int32)(unsafe.Add(a, uint32(aj)))
	hJ = hH - hI
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ - cP
	cQ = 4
	hK = *(*int32)(unsafe.Add(a, uint32(ai+cQ)))
	hL = *(*int32)(unsafe.Add(a, uint32(aj+cQ)))
	hM = hK - hL
	hN = base.B2i32(uint32(hH) < uint32(hI)) | base.B2i32(uint32(hJ) < uint32(cP))
	*(*int32)(unsafe.Add(a, uint32(ah+cQ))) = hM - hN
	hO = base.B2i32(uint32(hK) < uint32(hL)) | base.B2i32(uint32(hM) < uint32(hN))
	cR = 8
	hP = ah + cR
	hQ = aj + cR
	hR = ai + cR
	hS = hG - 2
	if hS != 0 {
		ah = hP
		ai = hR
		aj = hQ
		hG = hS
		cP = hO
		goto by
	}
	if c&1 == 0 {
		goto bk
	}
	hT = hP
	hU = hR
	hV = hQ
	hW = hO
	goto bj
bl:
	ak = f
	al = f
	am = d
	hY = c & -2
	hZ = hX
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(am)))
	tm = *(*int32)(unsafe.Add(a, uint32(al)))
	cS = h0 + tm
	h1 = hZ + cS
	*(*int32)(unsafe.Add(a, uint32(ak))) = h1
	cT = 4
	h2 = *(*int32)(unsafe.Add(a, uint32(am+cT)))
	tn = *(*int32)(unsafe.Add(a, uint32(al+cT)))
	cU = h2 + tn
	h3 = cU + (base.B2i32(uint32(cS) < uint32(h0)) | base.B2i32(uint32(h1) < uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(ak+cT))) = h3
	cV = base.B2i32(uint32(cU) < uint32(h2)) | base.B2i32(uint32(h3) < uint32(cU))
	cW = 8
	h4 = ak + cW
	h5 = am + cW
	h6 = al + cW
	h7 = hY - 2
	if h7 != 0 {
		ak = h4
		al = h6
		am = h5
		hY = h7
		hZ = cV
		goto bz
	}
	if c&1 == 0 {
		an = cV
		goto bn
	}
	h8 = h4
	h9 = h6
	ia = h5
	ib = cV
	goto bm
E:
	iC = 0
	if c != 1 {
		goto bA
	}
	iQ = l2
	iR = f
	iS = n
	iT = iC
bB:
	tr = *(*int32)(unsafe.Add(a, uint32(iR)))
	ts = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = tr - ts - iT
bC:
	iU = 1
	ay = 0
	az = C
	E = cY
	aA = iU
	aB = iU
	goto b
F:
	ap = l2
	aq = n
	ar = f
	ik = c & -2
	cZ = ij
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq)))
	im = *(*int32)(unsafe.Add(a, uint32(ar)))
	in = il - im
	*(*int32)(unsafe.Add(a, uint32(ap))) = in - cZ
	c0 = 4
	io = *(*int32)(unsafe.Add(a, uint32(aq+c0)))
	ip = *(*int32)(unsafe.Add(a, uint32(ar+c0)))
	iq = io - ip
	ir = base.B2i32(uint32(il) < uint32(im)) | base.B2i32(uint32(in) < uint32(cZ))
	*(*int32)(unsafe.Add(a, uint32(ap+c0))) = iq - ir
	is = base.B2i32(uint32(io) < uint32(ip)) | base.B2i32(uint32(iq) < uint32(ir))
	c1 = 8
	it = ap + c1
	iu = ar + c1
	iv = aq + c1
	iw = ik - 2
	if iw != 0 {
		ap = it
		aq = iv
		ar = iu
		ik = iw
		cZ = is
		goto bD
	}
	if c&1 == 0 {
		goto H
	}
	ix = it
	iy = iv
	iz = iu
	iA = is
	goto G
bA:
	as = l2
	at = f
	au = n
	iD = c & -2
	c2 = iC
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(at)))
	iF = *(*int32)(unsafe.Add(a, uint32(au)))
	iG = iE - iF
	*(*int32)(unsafe.Add(a, uint32(as))) = iG - c2
	c3 = 4
	iH = *(*int32)(unsafe.Add(a, uint32(at+c3)))
	iI = *(*int32)(unsafe.Add(a, uint32(au+c3)))
	iJ = iH - iI
	iK = base.B2i32(uint32(iE) < uint32(iF)) | base.B2i32(uint32(iG) < uint32(c2))
	*(*int32)(unsafe.Add(a, uint32(as+c3))) = iJ - iK
	iL = base.B2i32(uint32(iH) < uint32(iI)) | base.B2i32(uint32(iJ) < uint32(iK))
	c4 = 8
	iM = as + c4
	iN = au + c4
	iO = at + c4
	iP = iD - 2
	if iP != 0 {
		as = iM
		at = iO
		au = iN
		iD = iP
		c2 = iL
		goto bE
	}
	if c&1 == 0 {
		goto bC
	}
	iQ = iM
	iR = iO
	iS = iN
	iT = iL
	goto bB
bf:
	av = l2
	aw = f
	ax = n
	iW = c & -2
	c5 = iV
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aw)))
	iY = *(*int32)(unsafe.Add(a, uint32(ax)))
	iZ = iX - iY
	*(*int32)(unsafe.Add(a, uint32(av))) = iZ - c5
	c6 = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(aw+c6)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ax+c6)))
	i2 = i0 - i1
	i3 = base.B2i32(uint32(iX) < uint32(iY)) | base.B2i32(uint32(iZ) < uint32(c5))
	*(*int32)(unsafe.Add(a, uint32(av+c6))) = i2 - i3
	c7 = base.B2i32(uint32(i0) < uint32(i1)) | base.B2i32(uint32(i2) < uint32(i3))
	c8 = 8
	i4 = av + c8
	i5 = ax + c8
	i6 = aw + c8
	i7 = iW - 2
	if i7 != 0 {
		av = i4
		aw = i6
		ax = i5
		iW = i7
		c5 = c7
		goto bF
	}
	if c&1 == 0 {
		je = c7
		goto bh
	}
	i8 = i4
	i9 = i6
	ja = i5
	c9 = c7
	goto bg
I:
	m.StepsLeft = b - 1
	tt = Fn15015(m, k, n, c, o, e)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	goto J
K:
	aC = n
	aD = i
	aE = k
	jh = l & -2
	ji = jg
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	tx = *(*int32)(unsafe.Add(a, uint32(aD)))
	da = jj + tx
	jk = ji + da
	*(*int32)(unsafe.Add(a, uint32(aC))) = jk
	db = 4
	jl = *(*int32)(unsafe.Add(a, uint32(aE+db)))
	ty = *(*int32)(unsafe.Add(a, uint32(aD+db)))
	dc = jl + ty
	jm = dc + (base.B2i32(uint32(da) < uint32(jj)) | base.B2i32(uint32(jk) < uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aC+db))) = jm
	dd = base.B2i32(uint32(dc) < uint32(jl)) | base.B2i32(uint32(jm) < uint32(dc))
	de = 8
	jn = aC + de
	jo = aE + de
	jp = aD + de
	jq = jh - 2
	if jq != 0 {
		aC = jn
		aD = jp
		aE = jo
		jh = jq
		ji = dd
		goto bG
	}
	if l&1 == 0 {
		jx = dd
		goto M
	}
	jr = jn
	js = jp
	jt = jo
	ju = dd
	goto L
P:
	jU = 0
	if e != 1 {
		goto bH
	}
	j8 = g
	j9 = v
	ka = w
	kb = jU
bI:
	tC = *(*int32)(unsafe.Add(a, uint32(j9)))
	tD = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = tC - tD - kb
bJ:
	kc = E ^ 1
	kd = 0
	goto T
Q:
	aG = g
	aH = w
	aI = v
	jD = e & -2
	dg = jC
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aH)))
	jF = *(*int32)(unsafe.Add(a, uint32(aI)))
	jG = jE - jF
	*(*int32)(unsafe.Add(a, uint32(aG))) = jG - dg
	dh = 4
	jH = *(*int32)(unsafe.Add(a, uint32(aH+dh)))
	jI = *(*int32)(unsafe.Add(a, uint32(aI+dh)))
	jJ = jH - jI
	jK = base.B2i32(uint32(jE) < uint32(jF)) | base.B2i32(uint32(jG) < uint32(dg))
	*(*int32)(unsafe.Add(a, uint32(aG+dh))) = jJ - jK
	jL = base.B2i32(uint32(jH) < uint32(jI)) | base.B2i32(uint32(jJ) < uint32(jK))
	di = 8
	jM = aG + di
	jN = aI + di
	jO = aH + di
	jP = jD - 2
	if jP != 0 {
		aG = jM
		aH = jO
		aI = jN
		jD = jP
		dg = jL
		goto bK
	}
	if e&1 == 0 {
		goto S
	}
	jQ = jM
	jR = jO
	jS = jN
	jT = jL
	goto R
bH:
	aJ = g
	aK = v
	aL = w
	jV = e & -2
	dj = jU
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aK)))
	jX = *(*int32)(unsafe.Add(a, uint32(aL)))
	jY = jW - jX
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jY - dj
	dk = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aK+dk)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aL+dk)))
	j1 = jZ - j0
	j2 = base.B2i32(uint32(jW) < uint32(jX)) | base.B2i32(uint32(jY) < uint32(dj))
	*(*int32)(unsafe.Add(a, uint32(aJ+dk))) = j1 - j2
	j3 = base.B2i32(uint32(jZ) < uint32(j0)) | base.B2i32(uint32(j1) < uint32(j2))
	dl = 8
	j4 = aJ + dl
	j5 = aL + dl
	j6 = aK + dl
	j7 = jV - 2
	if j7 != 0 {
		aJ = j4
		aK = j6
		aL = j5
		jV = j7
		dj = j3
		goto bL
	}
	if e&1 == 0 {
		goto bJ
	}
	j8 = j4
	j9 = j6
	ka = j5
	kb = j3
	goto bI
U:
	m.StepsLeft = b - 1
	tE = Fn15015(m, k, d, c, g, e)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	goto V
g:
	if uint32(e) <= uint32(r) {
		goto bM
	}
	m.StepsLeft = b - 1
	t0 = Fn15015(m, d, g, e, f, r)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	G = dD
	A = dE
	goto c
W:
	ke = 2
	kf = s
	aM = e << (uint(ke) % 32)
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = kf - 1
	if kg <= 0 {
		goto bO
	}
	kh = 4
	ki = *(*int32)(unsafe.Add(a, uint32(aM+p-kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(aM+(l2+c<<(uint(ke)%32)))))
	if ki == kj {
		kf = kg
		aM = aM - kh
		goto bN
	}
	if uint32(ki) <= uint32(kj) {
		goto bP
	}
bO:
	kk = 0
	if e != 1 {
		goto bQ
	}
	ky = g
	kz = p
	kA = g
	kB = kk
bR:
	tI = *(*int32)(unsafe.Add(a, uint32(kz)))
	tJ = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = tI - tJ - kB
bS:
	kU = 0
bT:
	kV = g + e<<2
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	dD = kU
	dE = kV
	goto g
bP:
	kC = 0
	if e != 1 {
		goto bU
	}
	kQ = g
	kR = g
	kS = p
	kT = kC
bV:
	tK = *(*int32)(unsafe.Add(a, uint32(kR)))
	tL = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = tK - tL - kT
bW:
	kU = 1
	goto bT
bQ:
	aN = g
	aO = p
	aP = g
	kl = e & -2
	dm = kk
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(aO)))
	kn = *(*int32)(unsafe.Add(a, uint32(aP)))
	ko = km - kn
	*(*int32)(unsafe.Add(a, uint32(aN))) = ko - dm
	dn = 4
	kp = *(*int32)(unsafe.Add(a, uint32(aO+dn)))
	kq = *(*int32)(unsafe.Add(a, uint32(aP+dn)))
	kr = kp - kq
	ks = base.B2i32(uint32(km) < uint32(kn)) | base.B2i32(uint32(ko) < uint32(dm))
	*(*int32)(unsafe.Add(a, uint32(aN+dn))) = kr - ks
	kt = base.B2i32(uint32(kp) < uint32(kq)) | base.B2i32(uint32(kr) < uint32(ks))
	do = 8
	ku = aN + do
	kv = aP + do
	kw = aO + do
	kx = kl - 2
	if kx != 0 {
		aN = ku
		aO = kw
		aP = kv
		kl = kx
		dm = kt
		goto bX
	}
	if e&1 == 0 {
		goto bS
	}
	ky = ku
	kz = kw
	kA = kv
	kB = kt
	goto bR
bU:
	aQ = g
	aR = g
	aS = p
	kD = e & -2
	dp = kC
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aR)))
	kF = *(*int32)(unsafe.Add(a, uint32(aS)))
	kG = kE - kF
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kG - dp
	dq = 4
	kH = *(*int32)(unsafe.Add(a, uint32(aR+dq)))
	kI = *(*int32)(unsafe.Add(a, uint32(aS+dq)))
	kJ = kH - kI
	kK = base.B2i32(uint32(kE) < uint32(kF)) | base.B2i32(uint32(kG) < uint32(dp))
	*(*int32)(unsafe.Add(a, uint32(aQ+dq))) = kJ - kK
	kL = base.B2i32(uint32(kH) < uint32(kI)) | base.B2i32(uint32(kJ) < uint32(kK))
	dr = 8
	kM = aQ + dr
	kN = aS + dr
	kO = aR + dr
	kP = kD - 2
	if kP != 0 {
		aQ = kM
		aR = kO
		aS = kN
		kD = kP
		dp = kL
		goto bY
	}
	if e&1 == 0 {
		goto bW
	}
	kQ = kM
	kR = kO
	kS = kN
	kT = kL
	goto bV
X:
	aU = g
	aV = g
	aW = p
	kX = e & -2
	kY = kW
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	tM = *(*int32)(unsafe.Add(a, uint32(aV)))
	ds = kZ + tM
	k0 = kY + ds
	*(*int32)(unsafe.Add(a, uint32(aU))) = k0
	dt = 4
	k1 = *(*int32)(unsafe.Add(a, uint32(aW+dt)))
	tN = *(*int32)(unsafe.Add(a, uint32(aV+dt)))
	du = k1 + tN
	k2 = du + (base.B2i32(uint32(ds) < uint32(kZ)) | base.B2i32(uint32(k0) < uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aU+dt))) = k2
	dv = base.B2i32(uint32(du) < uint32(k1)) | base.B2i32(uint32(k2) < uint32(du))
	dw = 8
	k3 = aU + dw
	k4 = aW + dw
	k5 = aV + dw
	k6 = kX - 2
	if k6 != 0 {
		aU = k3
		aV = k5
		aW = k4
		kX = k6
		kY = dv
		goto bZ
	}
	if e&1 == 0 {
		dy = dv
		goto Z
	}
	k7 = k3
	k8 = k5
	k9 = k4
	la = dv
	goto Y
aa:
	m.StepsLeft = b - 1
	tP = Fn15015(m, d, f, c, g, s)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	goto ab
ac:
	aY = aX
	aZ = aX
	a0 = g
	lf = s & -2
	lg = le
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a0)))
	tU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dz = lh + tU
	li = lg + dz
	*(*int32)(unsafe.Add(a, uint32(aY))) = li
	dA = 4
	lj = *(*int32)(unsafe.Add(a, uint32(a0+dA)))
	tV = *(*int32)(unsafe.Add(a, uint32(aZ+dA)))
	dB = lj + tV
	lk = dB + (base.B2i32(uint32(dz) < uint32(lh)) | base.B2i32(uint32(li) < uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aY+dA))) = lk
	ll = base.B2i32(uint32(dB) < uint32(lj)) | base.B2i32(uint32(lk) < uint32(dB))
	dC = 8
	lm = aY + dC
	ln = a0 + dC
	lo = aZ + dC
	lp = lf - 2
	if lp != 0 {
		aY = lm
		aZ = lo
		a0 = ln
		lf = lp
		lg = ll
		goto b0
	}
	if s&1 == 0 {
		goto ae
	}
	lq = lm
	lr = lo
	ls = ln
	lt = ll
	goto ad
bM:
	m.StepsLeft = b - 1
	tY = Fn15015(m, d, f, r, g, e)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	G = dD
	A = dE
	goto c
af:
	dF = l<<3 + l2 + 8
	dG = lv + d
	lw = l + 2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = lw - 1
	if lx <= 0 {
		goto b2
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dG)))
	lz = *(*int32)(unsafe.Add(a, uint32(dF)))
	lA = 4
	if ly == lz {
		dF = dF - lA
		dG = dG - lA
		lw = lx
		goto b1
	}
	if uint32(lz) <= uint32(ly) {
		goto b3
	}
b2:
	lB = 0
	if u != 1 {
		goto b4
	}
	lP = d
	lQ = i
	lR = d
	lS = lB
b5:
	t2 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	t3 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = t2 - t3 - lS
b6:
	x = 0
	goto h
b3:
	lT = 0
	if u != 1 {
		goto b7
	}
	ma = d
	mb = d
	mc = i
	md = lT
b8:
	t4 = *(*int32)(unsafe.Add(a, uint32(mb)))
	t5 = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = t4 - t5 - md
b9:
	x = 1
	goto h
b4:
	a1 = d
	a2 = i
	a3 = d
	lC = u & -2
	dH = lB
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = *(*int32)(unsafe.Add(a, uint32(a2)))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)))
	lF = lD - lE
	*(*int32)(unsafe.Add(a, uint32(a1))) = lF - dH
	dI = 4
	lG = *(*int32)(unsafe.Add(a, uint32(a2+dI)))
	lH = *(*int32)(unsafe.Add(a, uint32(a3+dI)))
	lI = lG - lH
	lJ = base.B2i32(uint32(lD) < uint32(lE)) | base.B2i32(uint32(lF) < uint32(dH))
	*(*int32)(unsafe.Add(a, uint32(a1+dI))) = lI - lJ
	lK = base.B2i32(uint32(lG) < uint32(lH)) | base.B2i32(uint32(lI) < uint32(lJ))
	dJ = 8
	lL = a1 + dJ
	lM = a3 + dJ
	lN = a2 + dJ
	lO = lC - 2
	if lO != 0 {
		a1 = lL
		a2 = lN
		a3 = lM
		lC = lO
		dH = lK
		goto ca
	}
	if u&1 == 0 {
		goto b6
	}
	lP = lL
	lQ = lN
	lR = lM
	lS = lK
	goto b5
b7:
	a4 = d
	a5 = d
	a6 = i
	lU = u & -2
	dK = lT
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a5)))
	lW = *(*int32)(unsafe.Add(a, uint32(a6)))
	lX = lV - lW
	*(*int32)(unsafe.Add(a, uint32(a4))) = lX - dK
	dL = 4
	lY = *(*int32)(unsafe.Add(a, uint32(a5+dL)))
	lZ = *(*int32)(unsafe.Add(a, uint32(a6+dL)))
	l3 = lY - lZ
	l4 = base.B2i32(uint32(lV) < uint32(lW)) | base.B2i32(uint32(lX) < uint32(dK))
	*(*int32)(unsafe.Add(a, uint32(a4+dL))) = l3 - l4
	l5 = base.B2i32(uint32(lY) < uint32(lZ)) | base.B2i32(uint32(l3) < uint32(l4))
	dM = 8
	l6 = a4 + dM
	l7 = a6 + dM
	l8 = a5 + dM
	l9 = lU - 2
	if l9 != 0 {
		a4 = l6
		a5 = l8
		a6 = l7
		lU = l9
		dK = l5
		goto cb
	}
	if u&1 == 0 {
		goto b9
	}
	ma = l6
	mb = l8
	mc = l7
	md = l5
	goto b8
ag:
	a7 = d
	a8 = d
	a9 = i
	mf = u & -2
	mg = me
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = *(*int32)(unsafe.Add(a, uint32(a9)))
	t6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	dN = mh + t6
	mi = mg + dN
	*(*int32)(unsafe.Add(a, uint32(a7))) = mi
	dO = 4
	mj = *(*int32)(unsafe.Add(a, uint32(a9+dO)))
	t7 = *(*int32)(unsafe.Add(a, uint32(a8+dO)))
	dP = mj + t7
	mk = dP + (base.B2i32(uint32(dN) < uint32(mh)) | base.B2i32(uint32(mi) < uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(a7+dO))) = mk
	ml = base.B2i32(uint32(dP) < uint32(mj)) | base.B2i32(uint32(mk) < uint32(dP))
	dQ = 8
	mm = a7 + dQ
	mn = a9 + dQ
	mo = a8 + dQ
	mp = mf - 2
	if mp != 0 {
		a7 = mm
		a8 = mo
		a9 = mn
		mf = mp
		mg = ml
		goto cc
	}
	if u&1 == 0 {
		goto ai
	}
	mq = mm
	mr = mo
	ms = mn
	mt = ml
	goto ah
ak:
	ns = 0
	if e != 1 {
		goto cd
	}
	nF = g
	nG = g
	nH = o
	d7 = ns
ce:
	nI = *(*int32)(unsafe.Add(a, uint32(nG)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nH)))
	nK = nI - nJ
	*(*int32)(unsafe.Add(a, uint32(nF))) = nK - d7
	nL = base.B2i32(uint32(nI) < uint32(nJ)) | base.B2i32(uint32(nK) < uint32(d7))
cf:
	ui = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ui - nL
	d8 = 0
	goto i
n:
	d8 = 1
	goto i
aj:
	mu = 0
	if e != 1 {
		goto cg
	}
	mF = g
	mG = g
	mH = o
	mI = mu
ch:
	mJ = *(*int32)(unsafe.Add(a, uint32(mH)))
	uc = *(*int32)(unsafe.Add(a, uint32(mG)))
	dW = mJ + uc
	mK = dW + mI
	*(*int32)(unsafe.Add(a, uint32(mF))) = mK
	mL = base.B2i32(uint32(dW) < uint32(mJ)) | base.B2i32(uint32(mK) < uint32(dW))
ci:
	*(*int32)(unsafe.Add(a, uint32(A))) = mL
	goto n
cg:
	ba = g
	bb = g
	bc = o
	mv = e & -2
	mw = mu
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bc)))
	ua = *(*int32)(unsafe.Add(a, uint32(bb)))
	dR = mx + ua
	my = mw + dR
	*(*int32)(unsafe.Add(a, uint32(ba))) = my
	dS = 4
	mz = *(*int32)(unsafe.Add(a, uint32(bc+dS)))
	ub = *(*int32)(unsafe.Add(a, uint32(bb+dS)))
	dT = mz + ub
	mA = dT + (base.B2i32(uint32(dR) < uint32(mx)) | base.B2i32(uint32(my) < uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ba+dS))) = mA
	dU = base.B2i32(uint32(dT) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(dT))
	dV = 8
	mB = ba + dV
	mC = bc + dV
	mD = bb + dV
	mE = mv - 2
	if mE != 0 {
		ba = mB
		bb = mD
		bc = mC
		mv = mE
		mw = dU
		goto cj
	}
	if e&1 == 0 {
		mL = dU
		goto ci
	}
	mF = mB
	mG = mD
	mH = mC
	mI = dU
	goto ch
an:
	na = 0
	if e != 1 {
		goto ck
	}
	no = g
	np = o
	nq = g
	nr = na
cl:
	ug = *(*int32)(unsafe.Add(a, uint32(np)))
	uh = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(no))) = ug - uh - nr
cm:
	goto n
ao:
	be = g
	bf = g
	bg = o
	mT = e & -2
	dX = mS
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bf)))
	mV = *(*int32)(unsafe.Add(a, uint32(bg)))
	mW = mU - mV
	*(*int32)(unsafe.Add(a, uint32(be))) = mW - dX
	dY = 4
	mX = *(*int32)(unsafe.Add(a, uint32(bf+dY)))
	mY = *(*int32)(unsafe.Add(a, uint32(bg+dY)))
	mZ = mX - mY
	m0 = base.B2i32(uint32(mU) < uint32(mV)) | base.B2i32(uint32(mW) < uint32(dX))
	*(*int32)(unsafe.Add(a, uint32(be+dY))) = mZ - m0
	m1 = base.B2i32(uint32(mX) < uint32(mY)) | base.B2i32(uint32(mZ) < uint32(m0))
	dZ = 8
	m2 = be + dZ
	m3 = bg + dZ
	m4 = bf + dZ
	m5 = mT - 2
	if m5 != 0 {
		be = m2
		bf = m4
		bg = m3
		mT = m5
		dX = m1
		goto cn
	}
	if e&1 == 0 {
		goto aq
	}
	m6 = m2
	m7 = m4
	m8 = m3
	m9 = m1
	goto ap
ck:
	bh = g
	bi = o
	bj = g
	nb = e & -2
	d0 = na
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bi)))
	nd = *(*int32)(unsafe.Add(a, uint32(bj)))
	ne = nc - nd
	*(*int32)(unsafe.Add(a, uint32(bh))) = ne - d0
	d1 = 4
	nf = *(*int32)(unsafe.Add(a, uint32(bi+d1)))
	ng = *(*int32)(unsafe.Add(a, uint32(bj+d1)))
	nh = nf - ng
	ni = base.B2i32(uint32(nc) < uint32(nd)) | base.B2i32(uint32(ne) < uint32(d0))
	*(*int32)(unsafe.Add(a, uint32(bh+d1))) = nh - ni
	nj = base.B2i32(uint32(nf) < uint32(ng)) | base.B2i32(uint32(nh) < uint32(ni))
	d2 = 8
	nk = bh + d2
	nl = bj + d2
	nm = bi + d2
	nn = nb - 2
	if nn != 0 {
		bh = nk
		bi = nm
		bj = nl
		nb = nn
		d0 = nj
		goto co
	}
	if e&1 == 0 {
		goto cm
	}
	no = nk
	np = nm
	nq = nl
	nr = nj
	goto cl
cd:
	bk = g
	bl = g
	bm = o
	nt = e & -2
	d3 = ns
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bl)))
	nv = *(*int32)(unsafe.Add(a, uint32(bm)))
	nw = nu - nv
	*(*int32)(unsafe.Add(a, uint32(bk))) = nw - d3
	d4 = 4
	nx = *(*int32)(unsafe.Add(a, uint32(bl+d4)))
	ny = *(*int32)(unsafe.Add(a, uint32(bm+d4)))
	nz = nx - ny
	nA = base.B2i32(uint32(nu) < uint32(nv)) | base.B2i32(uint32(nw) < uint32(d3))
	*(*int32)(unsafe.Add(a, uint32(bk+d4))) = nz - nA
	d5 = base.B2i32(uint32(nx) < uint32(ny)) | base.B2i32(uint32(nz) < uint32(nA))
	d6 = 8
	nB = bk + d6
	nC = bm + d6
	nD = bl + d6
	nE = nt - 2
	if nE != 0 {
		bk = nB
		bl = nD
		bm = nC
		nt = nE
		d3 = d5
		goto cp
	}
	if e&1 == 0 {
		nL = d5
		goto cf
	}
	nF = nB
	nG = nD
	nH = nC
	d7 = d5
	goto ce
ar:
	m.StepsLeft = b - 1
	uj = Fn15015(m, i, j, c, g, s)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	goto as
at:
	nM = 0
	if c != 1 {
		goto cq
	}
	n0 = f
	n1 = j
	n2 = f
	n3 = nM
cr:
	un = *(*int32)(unsafe.Add(a, uint32(n1)))
	uo = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = un - uo - n3
cs:
	goto ax
cq:
	bn = f
	bo = j
	bp = f
	nN = c & -2
	d9 = nM
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(bo)))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)))
	nQ = nO - nP
	*(*int32)(unsafe.Add(a, uint32(bn))) = nQ - d9
	ea = 4
	nR = *(*int32)(unsafe.Add(a, uint32(bo+ea)))
	nS = *(*int32)(unsafe.Add(a, uint32(bp+ea)))
	nT = nR - nS
	nU = base.B2i32(uint32(nO) < uint32(nP)) | base.B2i32(uint32(nQ) < uint32(d9))
	*(*int32)(unsafe.Add(a, uint32(bn+ea))) = nT - nU
	nV = base.B2i32(uint32(nR) < uint32(nS)) | base.B2i32(uint32(nT) < uint32(nU))
	eb = 8
	nW = bn + eb
	nX = bp + eb
	nY = bo + eb
	nZ = nN - 2
	if nZ != 0 {
		bn = nW
		bo = nY
		bp = nX
		nN = nZ
		d9 = nV
		goto ct
	}
	if c&1 == 0 {
		goto cs
	}
	n0 = nW
	n1 = nY
	n2 = nX
	n3 = nV
	goto cr
au:
	bq = f
	br = f
	bs = j
	n6 = c & -2
	n7 = n5
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	up = *(*int32)(unsafe.Add(a, uint32(br)))
	ec = n8 + up
	n9 = n7 + ec
	*(*int32)(unsafe.Add(a, uint32(bq))) = n9
	ed = 4
	oa = *(*int32)(unsafe.Add(a, uint32(bs+ed)))
	uq = *(*int32)(unsafe.Add(a, uint32(br+ed)))
	ee = oa + uq
	ob = ee + (base.B2i32(uint32(ec) < uint32(n8)) | base.B2i32(uint32(n9) < uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bq+ed))) = ob
	ef = base.B2i32(uint32(ee) < uint32(oa)) | base.B2i32(uint32(ob) < uint32(ee))
	eg = 8
	oc = bq + eg
	od = bs + eg
	oe = br + eg
	of = n6 - 2
	if of != 0 {
		bq = oc
		br = oe
		bs = od
		n6 = of
		n7 = ef
		goto cu
	}
	if c&1 == 0 {
		om = ef
		goto aw
	}
	og = oc
	oh = oe
	oi = od
	oj = ef
	goto av
ay:
	on = 2
	ei = l<<3 + l2 + 8
	ej = d + l<<(uint(on)%32)
	oo = l + on
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = oo - 1
	if op <= 0 {
		goto cw
	}
	oq = *(*int32)(unsafe.Add(a, uint32(ei)))
	or = *(*int32)(unsafe.Add(a, uint32(ej)))
	os = 4
	if or == oq {
		ei = ei - os
		ej = ej - os
		oo = op
		goto cv
	}
	if uint32(or) <= uint32(oq) {
		goto cx
	}
cw:
	ot = 0
	if h != 1 {
		goto cy
	}
	oH = j
	oI = d
	oJ = i
	oK = ot
cz:
	ut = *(*int32)(unsafe.Add(a, uint32(oI)))
	uu = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = ut - uu - oK
cA:
	goto j
cx:
	oL = 0
	if h != 1 {
		goto cB
	}
	oZ = j
	o0 = i
	o1 = d
	o2 = oL
cC:
	uv = *(*int32)(unsafe.Add(a, uint32(o0)))
	uw = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = uv - uw - o2
cD:
	pj = x ^ 1
	goto aB
cy:
	bt = j
	bu = d
	bv = i
	ou = h & -2
	ek = ot
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ov = *(*int32)(unsafe.Add(a, uint32(bu)))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)))
	ox = ov - ow
	*(*int32)(unsafe.Add(a, uint32(bt))) = ox - ek
	el = 4
	oy = *(*int32)(unsafe.Add(a, uint32(bu+el)))
	oz = *(*int32)(unsafe.Add(a, uint32(bv+el)))
	oA = oy - oz
	oB = base.B2i32(uint32(ov) < uint32(ow)) | base.B2i32(uint32(ox) < uint32(ek))
	*(*int32)(unsafe.Add(a, uint32(bt+el))) = oA - oB
	oC = base.B2i32(uint32(oy) < uint32(oz)) | base.B2i32(uint32(oA) < uint32(oB))
	em = 8
	oD = bt + em
	oE = bv + em
	oF = bu + em
	oG = ou - 2
	if oG != 0 {
		bt = oD
		bu = oF
		bv = oE
		ou = oG
		ek = oC
		goto cE
	}
	if h&1 == 0 {
		goto cA
	}
	oH = oD
	oI = oF
	oJ = oE
	oK = oC
	goto cz
cB:
	bw = j
	bx = i
	by = d
	oM = h & -2
	en = oL
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bx)))
	oO = *(*int32)(unsafe.Add(a, uint32(by)))
	oP = oN - oO
	*(*int32)(unsafe.Add(a, uint32(bw))) = oP - en
	eo = 4
	oQ = *(*int32)(unsafe.Add(a, uint32(bx+eo)))
	oR = *(*int32)(unsafe.Add(a, uint32(by+eo)))
	oS = oQ - oR
	oT = base.B2i32(uint32(oN) < uint32(oO)) | base.B2i32(uint32(oP) < uint32(en))
	*(*int32)(unsafe.Add(a, uint32(bw+eo))) = oS - oT
	oU = base.B2i32(uint32(oQ) < uint32(oR)) | base.B2i32(uint32(oS) < uint32(oT))
	ep = 8
	oV = bw + ep
	oW = by + ep
	oX = bx + ep
	oY = oM - 2
	if oY != 0 {
		bw = oV
		bx = oX
		by = oW
		oM = oY
		en = oU
		goto cF
	}
	if h&1 == 0 {
		goto cD
	}
	oZ = oV
	o0 = oX
	o1 = oW
	o2 = oU
	goto cC
az:
	bz = j
	bA = d
	bB = i
	o4 = h & -2
	o5 = o3
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	ux = *(*int32)(unsafe.Add(a, uint32(bA)))
	eq = o6 + ux
	o7 = o5 + eq
	*(*int32)(unsafe.Add(a, uint32(bz))) = o7
	er = 4
	o8 = *(*int32)(unsafe.Add(a, uint32(bB+er)))
	uy = *(*int32)(unsafe.Add(a, uint32(bA+er)))
	es = o8 + uy
	o9 = es + (base.B2i32(uint32(eq) < uint32(o6)) | base.B2i32(uint32(o7) < uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bz+er))) = o9
	pa = base.B2i32(uint32(es) < uint32(o8)) | base.B2i32(uint32(o9) < uint32(es))
	et = 8
	pb = bz + et
	pc = bB + et
	pd = bA + et
	pe = o4 - 2
	if pe != 0 {
		bz = pb
		bA = pd
		bB = pc
		o4 = pe
		o5 = pa
		goto cG
	}
	if h&1 == 0 {
		goto j
	}
	pf = pb
	pg = pd
	ph = pc
	pi = pa
	goto aA
aC:
	pk = 2
	pl = 12
	eu = l*pl + l2 + pl
	ev = d + l<<(uint(pk)%32)
	pm = l + pk
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = pm - 1
	if pn <= 0 {
		goto cI
	}
	po = *(*int32)(unsafe.Add(a, uint32(eu)))
	pp = *(*int32)(unsafe.Add(a, uint32(ev)))
	pq = 4
	if po == pp {
		eu = eu - pq
		ev = ev - pq
		pm = pn
		goto cH
	}
	if uint32(pp) <= uint32(po) {
		goto cJ
	}
cI:
	pr = 0
	if h != 1 {
		goto cK
	}
	pF = d
	pG = d
	pH = k
	pI = pr
cL:
	uB = *(*int32)(unsafe.Add(a, uint32(pG)))
	uC = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = uB - uC - pI
cM:
	bL = x
	goto k
cJ:
	pJ = 0
	if h != 1 {
		goto cN
	}
	pX = d
	pY = k
	pZ = d
	p0 = pJ
cO:
	uD = *(*int32)(unsafe.Add(a, uint32(pY)))
	uE = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = uD - uE - p0
cP:
	bL = x ^ 1
	goto k
cK:
	bC = d
	bD = d
	bE = k
	ps = h & -2
	ew = pr
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bD)))
	pu = *(*int32)(unsafe.Add(a, uint32(bE)))
	pv = pt - pu
	*(*int32)(unsafe.Add(a, uint32(bC))) = pv - ew
	ex = 4
	pw = *(*int32)(unsafe.Add(a, uint32(bD+ex)))
	px = *(*int32)(unsafe.Add(a, uint32(bE+ex)))
	py = pw - px
	pz = base.B2i32(uint32(pt) < uint32(pu)) | base.B2i32(uint32(pv) < uint32(ew))
	*(*int32)(unsafe.Add(a, uint32(bC+ex))) = py - pz
	pA = base.B2i32(uint32(pw) < uint32(px)) | base.B2i32(uint32(py) < uint32(pz))
	ey = 8
	pB = bC + ey
	pC = bE + ey
	pD = bD + ey
	pE = ps - 2
	if pE != 0 {
		bC = pB
		bD = pD
		bE = pC
		ps = pE
		ew = pA
		goto cQ
	}
	if h&1 == 0 {
		goto cM
	}
	pF = pB
	pG = pD
	pH = pC
	pI = pA
	goto cL
cN:
	bF = d
	bG = k
	bH = d
	pK = h & -2
	ez = pJ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bG)))
	pM = *(*int32)(unsafe.Add(a, uint32(bH)))
	pN = pL - pM
	*(*int32)(unsafe.Add(a, uint32(bF))) = pN - ez
	eA = 4
	pO = *(*int32)(unsafe.Add(a, uint32(bG+eA)))
	pP = *(*int32)(unsafe.Add(a, uint32(bH+eA)))
	pQ = pO - pP
	pR = base.B2i32(uint32(pL) < uint32(pM)) | base.B2i32(uint32(pN) < uint32(ez))
	*(*int32)(unsafe.Add(a, uint32(bF+eA))) = pQ - pR
	pS = base.B2i32(uint32(pO) < uint32(pP)) | base.B2i32(uint32(pQ) < uint32(pR))
	eB = 8
	pT = bF + eB
	pU = bH + eB
	pV = bG + eB
	pW = pK - 2
	if pW != 0 {
		bF = pT
		bG = pV
		bH = pU
		pK = pW
		ez = pS
		goto cR
	}
	if h&1 == 0 {
		goto cP
	}
	pX = pT
	pY = pV
	pZ = pU
	p0 = pS
	goto cO
aD:
	bI = d
	bJ = d
	bK = k
	p2 = h & -2
	p3 = p1
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	uF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eC = p4 + uF
	p5 = p3 + eC
	*(*int32)(unsafe.Add(a, uint32(bI))) = p5
	eD = 4
	p6 = *(*int32)(unsafe.Add(a, uint32(bK+eD)))
	uG = *(*int32)(unsafe.Add(a, uint32(bJ+eD)))
	eE = p6 + uG
	p7 = eE + (base.B2i32(uint32(eC) < uint32(p4)) | base.B2i32(uint32(p5) < uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bI+eD))) = p7
	p8 = base.B2i32(uint32(eE) < uint32(p6)) | base.B2i32(uint32(p7) < uint32(eE))
	eF = 8
	p9 = bI + eF
	qa = bK + eF
	qb = bJ + eF
	qc = p2 - 2
	if qc != 0 {
		bI = p9
		bJ = qb
		bK = qa
		p2 = qc
		p3 = p8
		goto cS
	}
	if h&1 == 0 {
		goto aF
	}
	qd = p9
	qe = qb
	qf = qa
	qg = p8
	goto aE
aG:
	m.StepsLeft = b - 1
	uJ = Fn15015(m, i, l2, r, p, e)
	a = m.M
	b = m.StepsLeft
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	goto aH
aI:
	bM = g
	bN = w
	bO = p
	qi = e & -2
	qj = qh
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bO)))
	uN = *(*int32)(unsafe.Add(a, uint32(bN)))
	eG = qk + uN
	ql = qj + eG
	*(*int32)(unsafe.Add(a, uint32(bM))) = ql
	eH = 4
	qm = *(*int32)(unsafe.Add(a, uint32(bO+eH)))
	uO = *(*int32)(unsafe.Add(a, uint32(bN+eH)))
	eI = qm + uO
	qn = eI + (base.B2i32(uint32(eG) < uint32(qk)) | base.B2i32(uint32(ql) < uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bM+eH))) = qn
	eJ = base.B2i32(uint32(eI) < uint32(qm)) | base.B2i32(uint32(qn) < uint32(eI))
	eK = 8
	qo = bM + eK
	qp = bO + eK
	qq = bN + eK
	qr = qi - 2
	if qr != 0 {
		bM = qo
		bN = qq
		bO = qp
		qi = qr
		qj = eJ
		goto cT
	}
	if e&1 == 0 {
		qy = eJ
		goto aK
	}
	qs = qo
	qt = qq
	qu = qp
	qv = eJ
	goto aJ
aL:
	m.StepsLeft = b - 1
	uQ = Fn15015(m, k, f, r, g, s)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	goto aM
aN:
	qz = 2
	eM = l<<3 + l2 + 8
	eN = d + l<<(uint(qz)%32)
	qA = l + qz
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = qA - 1
	if qB <= 0 {
		goto cV
	}
	qC = *(*int32)(unsafe.Add(a, uint32(eM)))
	qD = *(*int32)(unsafe.Add(a, uint32(eN)))
	qE = 4
	if qC == qD {
		eM = eM - qE
		eN = eN - qE
		qA = qB
		goto cU
	}
	if uint32(qD) <= uint32(qC) {
		goto cW
	}
cV:
	qF = 0
	if h != 1 {
		goto cX
	}
	qT = f
	qU = d
	qV = i
	qW = qF
cY:
	uU = *(*int32)(unsafe.Add(a, uint32(qU)))
	uV = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = uU - uV - qW
cZ:
	goto d
cW:
	qX = 0
	if h != 1 {
		goto c0
	}
	rb = f
	rc = i
	rd = d
	re = qX
c1:
	uW = *(*int32)(unsafe.Add(a, uint32(rc)))
	uX = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = uW - uX - re
c2:
	goto d
cX:
	bP = f
	bQ = d
	bR = i
	qG = h & -2
	eO = qF
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	qI = *(*int32)(unsafe.Add(a, uint32(bR)))
	qJ = qH - qI
	*(*int32)(unsafe.Add(a, uint32(bP))) = qJ - eO
	eP = 4
	qK = *(*int32)(unsafe.Add(a, uint32(bQ+eP)))
	qL = *(*int32)(unsafe.Add(a, uint32(bR+eP)))
	qM = qK - qL
	qN = base.B2i32(uint32(qH) < uint32(qI)) | base.B2i32(uint32(qJ) < uint32(eO))
	*(*int32)(unsafe.Add(a, uint32(bP+eP))) = qM - qN
	qO = base.B2i32(uint32(qK) < uint32(qL)) | base.B2i32(uint32(qM) < uint32(qN))
	eQ = 8
	qP = bP + eQ
	qQ = bR + eQ
	qR = bQ + eQ
	qS = qG - 2
	if qS != 0 {
		bP = qP
		bQ = qR
		bR = qQ
		qG = qS
		eO = qO
		goto c3
	}
	if h&1 == 0 {
		goto cZ
	}
	qT = qP
	qU = qR
	qV = qQ
	qW = qO
	goto cY
c0:
	bS = f
	bT = i
	bU = d
	qY = h & -2
	eR = qX
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	q0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	q1 = qZ - q0
	*(*int32)(unsafe.Add(a, uint32(bS))) = q1 - eR
	eS = 4
	q2 = *(*int32)(unsafe.Add(a, uint32(bT+eS)))
	q3 = *(*int32)(unsafe.Add(a, uint32(bU+eS)))
	q4 = q2 - q3
	q5 = base.B2i32(uint32(qZ) < uint32(q0)) | base.B2i32(uint32(q1) < uint32(eR))
	*(*int32)(unsafe.Add(a, uint32(bS+eS))) = q4 - q5
	q6 = base.B2i32(uint32(q2) < uint32(q3)) | base.B2i32(uint32(q4) < uint32(q5))
	eT = 8
	q7 = bS + eT
	q8 = bU + eT
	q9 = bT + eT
	ra = qY - 2
	if ra != 0 {
		bS = q7
		bT = q9
		bU = q8
		qY = ra
		eR = q6
		goto c4
	}
	if h&1 == 0 {
		goto c2
	}
	rb = q7
	rc = q9
	rd = q8
	re = q6
	goto c1
aO:
	bV = f
	bW = d
	bX = i
	rg = h & -2
	rh = rf
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bX)))
	uY = *(*int32)(unsafe.Add(a, uint32(bW)))
	eU = ri + uY
	rj = rh + eU
	*(*int32)(unsafe.Add(a, uint32(bV))) = rj
	eV = 4
	rk = *(*int32)(unsafe.Add(a, uint32(bX+eV)))
	uZ = *(*int32)(unsafe.Add(a, uint32(bW+eV)))
	eW = rk + uZ
	rl = eW + (base.B2i32(uint32(eU) < uint32(ri)) | base.B2i32(uint32(rj) < uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bV+eV))) = rl
	rm = base.B2i32(uint32(eW) < uint32(rk)) | base.B2i32(uint32(rl) < uint32(eW))
	eX = 8
	rn = bV + eX
	ro = bX + eX
	rp = bW + eX
	rq = rg - 2
	if rq != 0 {
		bV = rn
		bW = rp
		bX = ro
		rg = rq
		rh = rm
		goto c5
	}
	if h&1 == 0 {
		goto d
	}
	rr = rn
	rs = rp
	rt = ro
	ru = rm
	goto aP
aQ:
	rv = 0
	if h != 1 {
		goto c6
	}
	rH = d
	rI = k
	rJ = d
	rK = rv
c7:
	u4 = *(*int32)(unsafe.Add(a, uint32(rJ)))
	u5 = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = u4 + u5 + rK
c8:
	goto l
c6:
	bY = d
	bZ = k
	b0 = d
	rw = h & -2
	rx = rv
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = *(*int32)(unsafe.Add(a, uint32(b0)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = ry + u2
	rz = rx + eY
	*(*int32)(unsafe.Add(a, uint32(bY))) = rz
	eZ = 4
	rA = *(*int32)(unsafe.Add(a, uint32(b0+eZ)))
	u3 = *(*int32)(unsafe.Add(a, uint32(bZ+eZ)))
	e0 = rA + u3
	rB = e0 + (base.B2i32(uint32(eY) < uint32(ry)) | base.B2i32(uint32(rz) < uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bY+eZ))) = rB
	rC = base.B2i32(uint32(e0) < uint32(rA)) | base.B2i32(uint32(rB) < uint32(e0))
	e1 = 8
	rD = bY + e1
	rE = b0 + e1
	rF = bZ + e1
	rG = rw - 2
	if rG != 0 {
		bY = rD
		bZ = rF
		b0 = rE
		rw = rG
		rx = rC
		goto c9
	}
	if h&1 == 0 {
		goto c8
	}
	rH = rD
	rI = rF
	rJ = rE
	rK = rC
	goto c7
aR:
	b1 = d
	b2 = k
	b3 = d
	rM = h & -2
	e2 = rL
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b2)))
	rO = *(*int32)(unsafe.Add(a, uint32(b3)))
	rP = rN - rO
	*(*int32)(unsafe.Add(a, uint32(b1))) = rP - e2
	e3 = 4
	rQ = *(*int32)(unsafe.Add(a, uint32(b2+e3)))
	rR = *(*int32)(unsafe.Add(a, uint32(b3+e3)))
	rS = rQ - rR
	rT = base.B2i32(uint32(rN) < uint32(rO)) | base.B2i32(uint32(rP) < uint32(e2))
	*(*int32)(unsafe.Add(a, uint32(b1+e3))) = rS - rT
	rU = base.B2i32(uint32(rQ) < uint32(rR)) | base.B2i32(uint32(rS) < uint32(rT))
	e4 = 8
	rV = b1 + e4
	rW = b3 + e4
	rX = b2 + e4
	rY = rM - 2
	if rY != 0 {
		b1 = rV
		b2 = rX
		b3 = rW
		rM = rY
		e2 = rU
		goto da
	}
	if h&1 == 0 {
		goto l
	}
	rZ = rV
	r0 = rX
	r1 = rW
	r2 = rU
	goto aS
aT:
	r3 = 0
	if h != 1 {
		goto db
	}
	sf = j
	sg = k
	sh = j
	si = r3
dc:
	va = *(*int32)(unsafe.Add(a, uint32(sh)))
	vb = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = va + vb + si
dd:
	goto e
db:
	b4 = j
	b5 = k
	b6 = j
	r4 = h & -2
	r5 = r3
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	u8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e5 = r6 + u8
	r7 = r5 + e5
	*(*int32)(unsafe.Add(a, uint32(b4))) = r7
	e6 = 4
	r8 = *(*int32)(unsafe.Add(a, uint32(b6+e6)))
	u9 = *(*int32)(unsafe.Add(a, uint32(b5+e6)))
	e7 = r8 + u9
	r9 = e7 + (base.B2i32(uint32(e5) < uint32(r6)) | base.B2i32(uint32(r7) < uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b4+e6))) = r9
	sa = base.B2i32(uint32(e7) < uint32(r8)) | base.B2i32(uint32(r9) < uint32(e7))
	e8 = 8
	sb = b4 + e8
	sc = b6 + e8
	sd = b5 + e8
	se = r4 - 2
	if se != 0 {
		b4 = sb
		b5 = sd
		b6 = sc
		r4 = se
		r5 = sa
		goto de
	}
	if h&1 == 0 {
		goto dd
	}
	sf = sb
	sg = sd
	sh = sc
	si = sa
	goto dc
aU:
	b7 = j
	b8 = k
	b9 = j
	sk = h & -2
	e9 = sj
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b8)))
	sm = *(*int32)(unsafe.Add(a, uint32(b9)))
	sn = sl - sm
	*(*int32)(unsafe.Add(a, uint32(b7))) = sn - e9
	fa = 4
	so = *(*int32)(unsafe.Add(a, uint32(b8+fa)))
	sp = *(*int32)(unsafe.Add(a, uint32(b9+fa)))
	sq = so - sp
	sr = base.B2i32(uint32(sl) < uint32(sm)) | base.B2i32(uint32(sn) < uint32(e9))
	*(*int32)(unsafe.Add(a, uint32(b7+fa))) = sq - sr
	ss = base.B2i32(uint32(so) < uint32(sp)) | base.B2i32(uint32(sq) < uint32(sr))
	fb = 8
	st = b7 + fb
	su = b9 + fb
	sv = b8 + fb
	sw = sk - 2
	if sw != 0 {
		b7 = st
		b8 = sv
		b9 = su
		sk = sw
		e9 = ss
		goto df
	}
	if h&1 == 0 {
		goto e
	}
	sx = st
	sy = sv
	sz = su
	sA = ss
	goto aV
}
func Fn15337(m *base.Module, l0 int32) {
	n := m.StepsLeft
	a := m.M
	var aw, e, F, o, G, H, I, J, K, L, N, O, P, Q, c, b int32
	var R, f, d, S, g, T, h, U, V, W, X int32
	var ax, ay, az, aA, aB, aC, aD, aE, Y, af, Z, ag, aa, ah, ab, ai int64
	var ac, aj, ad, ak, ae, al, am, aF, an, p, q, r, s, t, u, v int64
	var w, x, y, z, A, B, C, D, E, i, j, k, aG, aH, aI, aJ int64
	var aK, aL, aM, l, aN, ao, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, ap, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, aq, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, ar, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, at, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, au, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, av, cD, cE int64
	var cF, cG, cH, cI, cJ, cK int64
	aw = m.G0
	e = aw - 128
	m.G0 = e
	F = 0
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if F != 64 {
			o = l0 + F
			ax = int64(*(*uint8)(unsafe.Add(a, uint32(o+105))))
			ay = int64(*(*uint8)(unsafe.Add(a, uint32(o+104))))
			az = int64(*(*uint8)(unsafe.Add(a, uint32(o+106))))
			aA = int64(*(*uint8)(unsafe.Add(a, uint32(o+107))))
			aB = int64(*(*uint8)(unsafe.Add(a, uint32(o+108))))
			aC = int64(*(*uint8)(unsafe.Add(a, uint32(o+109))))
			aD = int64(*(*uint8)(unsafe.Add(a, uint32(o+110))))
			aE = int64(*(*uint8)(unsafe.Add(a, uint32(o+111))))
			*(*int64)(unsafe.Add(a, uint32(e - -64 + F))) = ax<<48 | ay<<56 | az<<40 | aA<<32 | aB<<24 | aC<<16 | aD<<8 ^ aE
			F = F + 8
			continue
		}
		break
		break
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int64)(unsafe.Add(a, uint32(e)+120))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ag = *(*int64)(unsafe.Add(a, uint32(e)+112))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ah = *(*int64)(unsafe.Add(a, uint32(e)+104))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int64)(unsafe.Add(a, uint32(e)+96))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int64)(unsafe.Add(a, uint32(e)+88))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(e)+80))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(e)+64))
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(e)+72))
	an = am ^ aF
	G = 8
	p = Y ^ af
	q = Z ^ ag
	r = aa ^ ah
	s = ab ^ ai
	t = ac ^ aj
	u = ad ^ ak
	v = ae ^ al
	w = an
	x = am
	y = ae
	z = ad
	A = ac
	B = ab
	C = aa
	D = Z
	E = Y
	for {
		n--
		if n < 0 {
			n = base.StepsOut(m, n)
		}
		if G != 88 {
			H = base.I32_wrap_i64(A)
			I = base.I32_wrap_i64(z)
			J = base.I32_wrap_i64(x)
			K = base.I32_wrap_i64(y)
			i = 48
			j = 40
			k = 32
			L = base.I32_wrap_i64(t)
			N = base.I32_wrap_i64(u)
			O = base.I32_wrap_i64(w)
			P = base.I32_wrap_i64(v)
			Q = base.I32_wrap_i64(B)
			c = 255
			b = 3
			aG = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[47])))
			R = base.I32_wrap_i64(C)
			f = 5
			d = 2040
			aH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[48])))
			S = base.I32_wrap_i64(D)
			g = 13
			aI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[49])))
			T = base.I32_wrap_i64(E)
			h = 21
			aJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[50])))
			aK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			aL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			aM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			l = 56
			aN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			ao = aG ^ (aH ^ (aI ^ (aJ ^ (aK ^ (aL ^ (aM ^ aN))))))
			U = base.I32_wrap_i64(s)
			aO = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[47])))
			V = base.I32_wrap_i64(r)
			aP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[48])))
			W = base.I32_wrap_i64(q)
			aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&d)+uint32(_consts[49])))
			X = base.I32_wrap_i64(p)
			aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&d)+uint32(_consts[50])))
			aS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			aW = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[47])))
			aX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[48])))
			aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[49])))
			aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[50])))
			a0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			ap = aW ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ a3))))))
			a4 = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[47])))
			a5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[48])))
			a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[49])))
			a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&d)+uint32(_consts[50])))
			a8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bc = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[47])))
			bd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[48])))
			be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			aq = bc ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ bj))))))
			bk = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[47])))
			bl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[48])))
			bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bs = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
			bt = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[47])))
			bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[48])))
			bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			ar = bs ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
			bB = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[47])))
			bC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[48])))
			bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bJ = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[47])))
			bK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[48])))
			bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			as = bJ ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ bQ))))))
			bR = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[47])))
			bS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&d)+uint32(_consts[48])))
			bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&d)+uint32(_consts[49])))
			bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[50])))
			bV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			bZ = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[47])))
			b0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[48])))
			b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[49])))
			b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[50])))
			b3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			at = bZ ^ (b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ b6))))))
			b7 = *(*int64)(unsafe.Add(a, uint32(W&c<<(uint(b)%32))+uint32(_consts[47])))
			b8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&d)+uint32(_consts[48])))
			b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[49])))
			ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[50])))
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			cf = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[47])))
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[48])))
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[49])))
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[50])))
			cj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			au = cf ^ (cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ cm))))))
			cn = *(*int64)(unsafe.Add(a, uint32(X&c<<(uint(b)%32))+uint32(_consts[47])))
			co = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[48])))
			cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[49])))
			cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[50])))
			cr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			cv = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[47])))
			cw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[48])))
			cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[49])))
			cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[50])))
			cz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			av = cv ^ (cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ cC))))))
			cD = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[47])))
			cE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[48])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[49])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[50])))
			cH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[51])))
			cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[52])))
			cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[54])))
			cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[53])))
			G = G + 8
			p = av ^ (cD ^ (cE ^ (cF ^ (cG ^ (cH ^ (cI ^ (cJ ^ cK)))))))
			q = au ^ (cn ^ (co ^ (cp ^ (cq ^ (cr ^ (cs ^ (ct ^ cu)))))))
			r = at ^ (b7 ^ (b8 ^ (b9 ^ (ca ^ (cb ^ (cc ^ (cd ^ ce)))))))
			s = as ^ (bR ^ (bS ^ (bT ^ (bU ^ (bV ^ (bW ^ (bX ^ bY)))))))
			t = ao ^ (aO ^ (aP ^ (aQ ^ (aR ^ (aS ^ (aT ^ (aU ^ aV)))))))
			u = ap ^ (a4 ^ (a5 ^ (a6 ^ (a7 ^ (a8 ^ (a9 ^ (ba ^ bb)))))))
			v = ar ^ (bB ^ (bC ^ (bD ^ (bE ^ (bF ^ (bG ^ (bH ^ bI)))))))
			w = aq ^ (bk ^ (bl ^ (bm ^ (bn ^ (bo ^ (bp ^ (bq ^ br)))))))
			x = aq
			y = ar
			z = ap
			A = ao
			B = as
			C = at
			D = au
			E = av
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w ^ an
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p ^ af ^ Y
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = q ^ ag ^ Z
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r ^ ah ^ aa
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s ^ ai ^ ab
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t ^ aj ^ ac
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u ^ ak ^ ad
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v ^ al ^ ae
	base.MemoryFill(m, e, int32(0), int32(64))
	m.G0 = e + 128
	m.StepsLeft = n
	return
}
func Fn17394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = Fn15493(m, 12)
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
	au = 43720624
	goto l
E:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 43720612
	goto l
D:
	if 3 <= uint32(l2) {
		goto k
	}
	au = 43720600
	goto l
G:
	X = o + 80
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(X))) = av
	if av == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	dt = Fn23713(m, av)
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
	dw = Fn15562(m, H, base.I32_wrap_i64(dq), base.I32_wrap_i64(int64(uint64(dq)>>32)), l3)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dy = Fn15561(m, H, 58, l3)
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
	dA = Fn23713(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dA
M:
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	dD = Fn15562(m, dy, dB, dC, l3)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Y = Fn15599(m, o+8, dF, -1)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bw = 46124064
	dH = *(*int32)(unsafe.Add(a, _consts[56]))
	if dH != 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, _consts[56]))
	if dI != 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if dJ == 0 {
		goto N
	}
O:
	dL = *(*int32)(unsafe.Add(a, _consts[56]))
	if dL != 0 {
		goto m
	}
	dM = 46120644
	dN = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = bw
	*(*int32)(unsafe.Add(a, _consts[59])) = dN
	*(*int32)(unsafe.Add(a, _consts[56])) = bw
m:
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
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
	D = Fn15493(m, 56)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
w:
	m.G0 = J + 16
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, _consts[60]))
	by = dV
S:
	dW = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	bz = Fn15723(m, dW, Y)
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
	bA = Fn15835(m, E, dZ, l3)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn15837(m, bA, 8568879, bA, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 43720024
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = bt
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = bt
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+316)) = uint8(d4)
	ab = 11519572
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
	Fn15841(m, Z, c, c+32, l3)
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
	Fn15841(m, Z, c, c+32, l3)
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
	Fn15818(m, Z)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 43720024
	m.StepsLeft = b - 1
	gc = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ge = Fn15607(m, ch)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn15607(m, ci)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn15607(m, f)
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
	dl = 46124064
	gl = *(*int32)(unsafe.Add(a, _consts[56]))
	if gl != 0 {
		goto o
	}
	gm = *(*int32)(unsafe.Add(a, _consts[56]))
	if gm != 0 {
		goto o
	}
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if gn == 0 {
		goto ap
	}
aq:
	gq = *(*int32)(unsafe.Add(a, _consts[56]))
	if gq != 0 {
		goto o
	}
	gr = 46120644
	gs = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dl
	*(*int32)(unsafe.Add(a, _consts[59])) = gs
	*(*int32)(unsafe.Add(a, _consts[56])) = dl
o:
	gt = *(*int32)(unsafe.Add(a, _consts[60]))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.StepsLeft = b - 1
	dm = Fn15723(m, gu, Y)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if dm != 0 {
		goto ar
	}
	gz = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn16208(m, gz, Y, U, l3)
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
	gC = Fn15607(m, Y)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, o+88)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	dK = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(dK)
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
	Fn15716(m, ax, 10156, 10035, aw, J+12)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = D
	dT = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(dT)+20)) = 10861
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[61])) = 10208
	*(*int32)(unsafe.Add(a, _consts[62])) = 10862
	goto w
au:
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 10034
	goto av
T:
	m.StepsLeft = b - 1
	Fn15818(m, Z)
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
	s = Fn15493(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, s+4, ci, a2, a2, l3)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+80)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, s+72, ch, a3, a3, l3)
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
	t = Fn15493(m, 140)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 43720460
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, t+4, f, br, br, l3)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+80)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, t+72, e, bs, bs, l3)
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
	f9 = Fn17389(m, s)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, f9)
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
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 43720524
	h = d + 176
	fx = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(h))) = 11519572
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bj == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	as = Fn15534(m, bj)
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
	fG = Fn23700(m, c7, c6, bk<<1)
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
	fN = Fn23700(m, dd, dc, bm<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(base.B2i32(fN == 0) != 0)
q:
	if R|S == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 43720542
	r = d + 108
	fQ = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fQ)
	*(*int32)(unsafe.Add(a, uint32(r))) = 11519572
	bo = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bo == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	at = Fn15534(m, bo)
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
	l = Fn15493(m, 280)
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
	f0 = Fn15607(m, r)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f2 = Fn15607(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 43720272
	g = d + 176
	er = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(er)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if a4 == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	am = Fn15534(m, a4)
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
	eA = Fn23700(m, cq, cp, a5<<1)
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
	eH = Fn23700(m, cw, cv, a7<<1)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(base.B2i32(eH == 0) != 0)
s:
	if L|N != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 43720484
	j = d + 108
	eW = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(j))) = 11519572
	bc = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if bc == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	ao = Fn15534(m, bc)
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
	e5 = Fn23700(m, cL, cK, bd<<1)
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
	fc = Fn23700(m, cR, cQ, bf<<1)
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
	fp = Fn15607(m, j)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fr = Fn15607(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 43720292
	p = d + 108
	eI = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	a9 = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if a9 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	an = Fn15534(m, a9)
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
	i = Fn15493(m, 280)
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
	eS = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eU = Fn15607(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 43720460
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, i+4, f, ba, ba, l3)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+80)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, i+72, e, bb, bb, l3)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(i)+148)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = 10863
	*(*int32)(unsafe.Add(a, uint32(i))) = 43720320
	if L != 0 {
		goto bW
	}
	cz = f
bX:
	cA = 2
	m.StepsLeft = b - 1
	Fn17377(m, i+144, cz, cA, cA, l3)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+220)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(i)+216)) = 11519572
	if N != 0 {
		goto bY
	}
	cB = e
bZ:
	cC = 2
	m.StepsLeft = b - 1
	Fn17377(m, i+212, cB, cC, cC, l3)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 43720504
	q = d + 36
	fd = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(q))) = 11519572
	bg = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bg == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	ar = Fn15534(m, bg)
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
	k = Fn15493(m, 280)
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
	fn = Fn15607(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 43720460
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, k+4, f, bh, bh, l3)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+80)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, k+72, e, bi, bi, l3)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+152)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(k)+148)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = 10864
	*(*int32)(unsafe.Add(a, uint32(k))) = 43720320
	if O != 0 {
		goto b6
	}
	cV = f
b7:
	cW = 2
	m.StepsLeft = b - 1
	Fn17377(m, k+144, cV, cW, cW, l3)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+220)) = uint16(fl)
	*(*int32)(unsafe.Add(a, uint32(k)+216)) = 11519572
	if Q != 0 {
		goto b8
	}
	cX = e
b9:
	cY = 2
	m.StepsLeft = b - 1
	Fn17377(m, k+212, cX, cY, cY, l3)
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
	fO = Fn15607(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 43720460
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, l+4, f, bp, bp, l3)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+80)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 11519572
	m.StepsLeft = b - 1
	Fn17377(m, l+72, e, bq, bq, l3)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+152)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(l)+148)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = 10865
	*(*int32)(unsafe.Add(a, uint32(l))) = 43720320
	if R != 0 {
		goto ca
	}
	dg = f
cb:
	dh = 2
	m.StepsLeft = b - 1
	Fn17377(m, l+144, dg, dh, dh, l3)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+220)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(l)+216)) = 11519572
	if S != 0 {
		goto cc
	}
	di = e
cd:
	dj = 2
	m.StepsLeft = b - 1
	Fn17377(m, l+212, di, dj, dj, l3)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	gp = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(gp)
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
	gw = Fn17389(m, U)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, gw)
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
	*(*int32)(unsafe.Add(a, uint32(W))) = 43720004
	m.StepsLeft = b
	return W
}
func Fn19243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, c5, c, c6, c7, c8, c9, da, aW, aX, h, i, S, j, aY, T int32
	var U, V, aZ, W, a0, X, a1, a2, a3, a4, H, a5, a6, a7, a8, db int32
	var a9, Y, Z, ba, k, e, dc, dd, de, df, dg, dh, di, dj, bb, bc int32
	var bd, be, l, n, aa, o, bf, ab, ac, ad, bg, ae, bh, af, bi, bj int32
	var bk, bl, I, bm, bn, bo, bp, dk, bq, dl, dm, dn, do, dp, dq, dr int32
	var ds, br, bs, p, q, ag, r, bt, ah, ai, aj, bu, ak, bv, al, bw int32
	var bx, by, bz, J, bA, bB, bC, bD, dt, bE, am, bF, bG, du, dv, dw int32
	var dx, dy, dz, dA, dB, bH, bI, bJ, bK, s, t, an, u, bL, ao, ap int32
	var aq, bM, ar, bN, as, bO, bP, bQ, bR, K, bS, bT, bU, bV, dC, bW int32
	var bX, v, w, at, x, bY, au, av, aw, bZ, ax, b0, ay, b1, b2, b3 int32
	var b4, L, b5, b6, b7, b8, dD, b9, az, ca, N, dE, dF, dG, dH, cb int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, cc, dT, dU, dV, O int32
	var dW, dX, dY, dZ, aA, cd, ce, cf, cg, y, z, aB, A, ch, aC, aD int32
	var aE, ci, aF, cj, aG, ck, cl, cm, cn, P, co, cp, cq, cr, d0, cs int32
	var ct, cu, aH, cv, cw, cx, cy, cz, B, C, aI, D, cA, aJ, aK, aL int32
	var cB, aM, cC, aN, cD, cE, cF, cG, Q, cH, cI, cJ, cK, d1, cL, f int32
	var d, g, cM, cN, d2, d3, d4, d5, d6, d7, d8, d9, cO, cP, cQ, E int32
	var F, aO, G, cR, aP, aQ, aR, cS, aS, cT, aT, cU, cV, cW, cX, R int32
	var cY, cZ, c0, c1, ea, c2, aU, c3, c4 int32
	aV = 0
	c5 = m.G0
	c = c5 - 16
	m.G0 = c
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aV < c6 {
		goto c
	}
	if 24 <= uint32(l1) {
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if c7 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aW == 10000 {
		goto j
	}
	Y = aW
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = Y
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+125)) = uint8(Z)
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ba)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ba)
	k = Y + Z
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = k
	e = l0 + 128
	switch l1 - Z {
	case 0, 18:
		goto l
	case 1:
		goto d
	case 2, 3:
		goto m
	default:
	case 7:
		goto n
	case 16:
		goto o
	}
p:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	m.StepsLeft = b - 1
	d4 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if d6 != 0 {
		goto q
	}
r:
	cO = l1 << 2
	*(*int32)(unsafe.Add(a, uint32(l0+8+cO))) = d4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if cP == 10000 {
		goto s
	}
	aU = cP
t:
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = aU + c3
	*(*int32)(unsafe.Add(a, uint32(cO+e))) = aU
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(c4)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c4)
	*(*uint8)(unsafe.Add(a, uint32(l0+104+l1))) = uint8(c3)
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	m.StepsLeft = b - 1
	m.T0[c9].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	aX = aV
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	i = 0
	S = 10000
	j = l0 + 136
	aY = -1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j-4)))
	V = *(*int32)(unsafe.Add(a, uint32(j-8)))
	aZ = base.B2i32(h < V) & base.B2i32(V < S)
	if aZ != 0 {
		goto w
	}
	W = S
x:
	a0 = base.B2i32(h < U) & base.B2i32(U < W)
	if a0 != 0 {
		goto y
	}
	X = W
z:
	a1 = base.B2i32(h < T) & base.B2i32(T < X)
	if a1 != 0 {
		goto A
	}
	a2 = X
B:
	if aZ != 0 {
		goto C
	}
	a3 = aY
D:
	if a0 != 0 {
		goto E
	}
	a4 = a3
F:
	if a1 != 0 {
		goto G
	}
	H = a4
H:
	a5 = i + 3
	if a5 != 24 {
		i = a5
		S = a2
		j = j + 12
		aY = H
		goto v
	}
	if H < 0 {
		a9 = h
		goto I
	}
	a6 = 1
	a7 = h + a6
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0+128+H<<2))) = a7
	a8 = aX + a6
	if a8 != 24 {
		aX = a8
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	a9 = db
I:
	Y = a9 + 1
	goto k
w:
	W = V
	goto x
y:
	X = U
	goto z
A:
	a2 = T
	goto B
C:
	a3 = i
	goto D
E:
	a4 = i + 1
	goto F
G:
	H = i + 2
	goto H
b:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(cM)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = d
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = d + cN
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(cN)
	goto p
m:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if l2 != 0 {
		goto J
	}
	cw = ct
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	cx = 111
	cy = 156
	if k != 10000 {
		f = cy
		d = k
		g = cx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	cz = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	C = l0 + 136
	aI = 10000
	D = 0
	cA = -1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = *(*int32)(unsafe.Add(a, uint32(C-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(C-8)))
	cB = base.B2i32(B < aL) & base.B2i32(aL < aI)
	if cB != 0 {
		goto N
	}
	aM = aI
O:
	cC = base.B2i32(B < aK) & base.B2i32(aK < aM)
	if cC != 0 {
		goto P
	}
	aN = aM
Q:
	cD = base.B2i32(B < aJ) & base.B2i32(aJ < aN)
	if cD != 0 {
		goto R
	}
	cE = aN
S:
	if cB != 0 {
		goto T
	}
	cF = cA
U:
	if cC != 0 {
		goto V
	}
	cG = cF
W:
	if cD != 0 {
		goto X
	}
	Q = cG
Y:
	cH = D + 3
	if cH != 24 {
		C = C + 12
		aI = cE
		D = cH
		cA = Q
		goto M
	}
	if Q < 0 {
		cL = B
		goto Z
	}
	cI = 1
	cJ = B + cI
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cJ
	*(*int32)(unsafe.Add(a, uint32(e+Q<<2))) = cJ
	cK = cz + cI
	if cK != 24 {
		cz = cK
		goto L
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	cL = d1
Z:
	f = cy
	d = cL + 1
	g = cx
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	if k == 10000 {
		goto aa
	}
	az = k
ab:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+109)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = az
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(N)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = az + ca
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N < dE {
		aA = N
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+124))
	m.StepsLeft = b - 1
	m.T0[dG].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	cb = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cb < dI {
		O = cb
		goto f
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if dJ == 0 {
		goto ac
	}
ad:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dL)
	dM = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dM)
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+128))
	m.StepsLeft = b - 1
	m.T0[dR].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cc = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cc < dT {
		O = cc
		goto f
	}
	dU = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(dU)
af:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = dV
f:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dW == 0 {
		aA = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aA = O
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	cd = 111
	ce = 156
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if cf != 10000 {
		f = ce
		d = cf
		g = cd
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	cg = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	z = l0 + 136
	aB = 10000
	A = 0
	ch = -1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = *(*int32)(unsafe.Add(a, uint32(z-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(z-8)))
	ci = base.B2i32(y < aE) & base.B2i32(aE < aB)
	if ci != 0 {
		goto ai
	}
	aF = aB
aj:
	cj = base.B2i32(y < aD) & base.B2i32(aD < aF)
	if cj != 0 {
		goto ak
	}
	aG = aF
al:
	ck = base.B2i32(y < aC) & base.B2i32(aC < aG)
	if ck != 0 {
		goto am
	}
	cl = aG
an:
	if ci != 0 {
		goto ao
	}
	cm = ch
ap:
	if cj != 0 {
		goto aq
	}
	cn = cm
ar:
	if ck != 0 {
		goto as
	}
	P = cn
at:
	co = A + 3
	if co != 24 {
		z = z + 12
		aB = cl
		A = co
		ch = P
		goto ah
	}
	if P < 0 {
		cs = y
		goto au
	}
	cp = 1
	cq = y + cp
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cq
	*(*int32)(unsafe.Add(a, uint32(e+P<<2))) = cq
	cr = cg + cp
	if cr != 24 {
		cg = cr
		goto ag
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	cs = d0
au:
	f = ce
	d = cs + 1
	g = cd
	goto b
d:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+72))
	m.StepsLeft = b - 1
	dw = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dy != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dw
	bH = 109
	bI = 148
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bJ != 10000 {
		f = bI
		d = bJ
		g = bH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	bK = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	t = l0 + 136
	an = 10000
	u = 0
	bL = -1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(t-4)))
	aq = *(*int32)(unsafe.Add(a, uint32(t-8)))
	bM = base.B2i32(s < aq) & base.B2i32(aq < an)
	if bM != 0 {
		goto az
	}
	ar = an
aA:
	bN = base.B2i32(s < ap) & base.B2i32(ap < ar)
	if bN != 0 {
		goto aB
	}
	as = ar
aC:
	bO = base.B2i32(s < ao) & base.B2i32(ao < as)
	if bO != 0 {
		goto aD
	}
	bP = as
aE:
	if bM != 0 {
		goto aF
	}
	bQ = bL
aG:
	if bN != 0 {
		goto aH
	}
	bR = bQ
aI:
	if bO != 0 {
		goto aJ
	}
	K = bR
aK:
	bS = u + 3
	if bS != 24 {
		t = t + 12
		an = bP
		u = bS
		bL = K
		goto ay
	}
	if K < 0 {
		bW = s
		goto aL
	}
	bT = 1
	bU = s + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bU
	*(*int32)(unsafe.Add(a, uint32(e+K<<2))) = bU
	bV = bK + bT
	if bV != 24 {
		bK = bV
		goto ax
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bW = dC
aL:
	f = bI
	d = bW + 1
	g = bH
	goto b
o:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dp != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dn
	br = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if br == 10000 {
		goto aO
	}
	am = br
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = am
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(bF)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bG)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = am + bF
	goto d
l:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	m.StepsLeft = b - 1
	de = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, l0, 6)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dg != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = de
	bb = 110
	bc = 152
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bd != 10000 {
		f = bc
		d = bd
		g = bb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	be = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	n = l0 + 136
	aa = 10000
	o = 0
	bf = -1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(n-4)))
	ad = *(*int32)(unsafe.Add(a, uint32(n-8)))
	bg = base.B2i32(l < ad) & base.B2i32(ad < aa)
	if bg != 0 {
		goto aU
	}
	ae = aa
aV:
	bh = base.B2i32(l < ac) & base.B2i32(ac < ae)
	if bh != 0 {
		goto aW
	}
	af = ae
aX:
	bi = base.B2i32(l < ab) & base.B2i32(ab < af)
	if bi != 0 {
		goto aY
	}
	bj = af
aZ:
	if bg != 0 {
		goto a0
	}
	bk = bf
a1:
	if bh != 0 {
		goto a2
	}
	bl = bk
a3:
	if bi != 0 {
		goto a4
	}
	I = bl
a5:
	bm = o + 3
	if bm != 24 {
		n = n + 12
		aa = bj
		o = bm
		bf = I
		goto aT
	}
	if I < 0 {
		bq = l
		goto a6
	}
	bn = 1
	bo = l + bn
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bo
	*(*int32)(unsafe.Add(a, uint32(e+I<<2))) = bo
	bp = be + bn
	if bp != 24 {
		be = bp
		goto aS
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bq = dk
a6:
	f = bc
	d = bq + 1
	g = bb
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+128))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aR
aU:
	ae = ad
	goto aV
aW:
	af = ac
	goto aX
aY:
	bj = ab
	goto aZ
a0:
	bk = o
	goto a1
a2:
	bl = o + 1
	goto a3
a4:
	I = o + 2
	goto a5
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+128))
	m.StepsLeft = b - 1
	m.T0[dr].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	bs = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	q = l0 + 136
	ag = 10000
	r = 0
	bt = -1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q-4)))
	aj = *(*int32)(unsafe.Add(a, uint32(q-8)))
	bu = base.B2i32(p < aj) & base.B2i32(aj < ag)
	if bu != 0 {
		goto a9
	}
	ak = ag
ba:
	bv = base.B2i32(p < ai) & base.B2i32(ai < ak)
	if bv != 0 {
		goto bb
	}
	al = ak
bc:
	bw = base.B2i32(p < ah) & base.B2i32(ah < al)
	if bw != 0 {
		goto bd
	}
	bx = al
be:
	if bu != 0 {
		goto bf
	}
	by = bt
bg:
	if bv != 0 {
		goto bh
	}
	bz = by
bi:
	if bw != 0 {
		goto bj
	}
	J = bz
bk:
	bA = r + 3
	if bA != 24 {
		q = q + 12
		ag = bx
		r = bA
		bt = J
		goto a8
	}
	if J < 0 {
		bE = p
		goto bl
	}
	bB = 1
	bC = p + bB
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bC
	*(*int32)(unsafe.Add(a, uint32(e+J<<2))) = bC
	bD = bs + bB
	if bD != 24 {
		bs = bD
		goto a7
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	bE = dt
bl:
	am = bE + 1
	goto aP
a9:
	ak = aj
	goto ba
bb:
	al = ai
	goto bc
bd:
	bx = ah
	goto be
bf:
	by = r
	goto bg
bh:
	bz = r + 1
	goto bi
bj:
	J = r + 2
	goto bk
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aw
az:
	ar = aq
	goto aA
aB:
	as = ap
	goto aC
aD:
	bP = ao
	goto aE
aF:
	bQ = u
	goto aG
aH:
	bR = u + 1
	goto aI
aJ:
	K = u + 2
	goto aK
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	bX = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	w = l0 + 136
	at = 10000
	x = 0
	bY = -1
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(w-8)))
	bZ = base.B2i32(v < aw) & base.B2i32(aw < at)
	if bZ != 0 {
		goto bo
	}
	ax = at
bp:
	b0 = base.B2i32(v < av) & base.B2i32(av < ax)
	if b0 != 0 {
		goto bq
	}
	ay = ax
br:
	b1 = base.B2i32(v < au) & base.B2i32(au < ay)
	if b1 != 0 {
		goto bs
	}
	b2 = ay
bt:
	if bZ != 0 {
		goto bu
	}
	b3 = bY
bv:
	if b0 != 0 {
		goto bw
	}
	b4 = b3
bx:
	if b1 != 0 {
		goto by
	}
	L = b4
bz:
	b5 = x + 3
	if b5 != 24 {
		w = w + 12
		at = b2
		x = b5
		bY = L
		goto bn
	}
	if L < 0 {
		b9 = v
		goto bA
	}
	b6 = 1
	b7 = v + b6
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b7
	*(*int32)(unsafe.Add(a, uint32(e+L<<2))) = b7
	b8 = bX + b6
	if b8 != 24 {
		bX = b8
		goto bm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	b9 = dD
bA:
	az = b9 + 1
	goto ab
bo:
	ax = aw
	goto bp
bq:
	ay = av
	goto br
bs:
	b2 = au
	goto bt
bu:
	b3 = x
	goto bv
bw:
	b4 = x + 1
	goto bx
by:
	L = x + 2
	goto bz
bB:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dN)
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dO)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dP != 0 {
		goto af
	}
	goto ae
ac:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dK != 0 {
		goto bB
	}
	goto ad
ai:
	aF = aE
	goto aj
ak:
	aG = aD
	goto al
am:
	cl = aC
	goto an
ao:
	cm = A
	goto ap
aq:
	cn = A + 1
	goto ar
as:
	P = A + 2
	goto at
J:
	cu = 7
	aH = base.I32_rem_s(ct+6, cu)
	if aH <= 0 {
		goto bC
	}
	cv = aH
bD:
	cw = cv
	goto K
bC:
	cv = aH + cu
	goto bD
N:
	aM = aL
	goto O
P:
	aN = aK
	goto Q
R:
	cE = aJ
	goto S
T:
	cF = D
	goto U
V:
	cG = D + 1
	goto W
X:
	Q = D + 2
	goto Y
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	m.StepsLeft = b - 1
	m.T0[d8].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 1
	cQ = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	F = l0 + 136
	aO = 10000
	G = 0
	cR = -1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	aQ = *(*int32)(unsafe.Add(a, uint32(F-4)))
	aR = *(*int32)(unsafe.Add(a, uint32(F-8)))
	cS = base.B2i32(E < aR) & base.B2i32(aR < aO)
	if cS != 0 {
		goto bG
	}
	aS = aO
bH:
	cT = base.B2i32(E < aQ) & base.B2i32(aQ < aS)
	if cT != 0 {
		goto bI
	}
	aT = aS
bJ:
	cU = base.B2i32(E < aP) & base.B2i32(aP < aT)
	if cU != 0 {
		goto bK
	}
	cV = aT
bL:
	if cS != 0 {
		goto bM
	}
	cW = cR
bN:
	if cT != 0 {
		goto bO
	}
	cX = cW
bP:
	if cU != 0 {
		goto bQ
	}
	R = cX
bR:
	cY = G + 3
	if cY != 24 {
		F = F + 12
		aO = cV
		G = cY
		cR = R
		goto bF
	}
	if R < 0 {
		c2 = E
		goto bS
	}
	cZ = 1
	c0 = E + cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c0
	*(*int32)(unsafe.Add(a, uint32(e+R<<2))) = c0
	c1 = cQ + cZ
	if c1 != 24 {
		cQ = c1
		goto bE
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c2 = ea
bS:
	aU = c2 + 1
	goto t
bG:
	aS = aR
	goto bH
bI:
	aT = aQ
	goto bJ
bK:
	cV = aP
	goto bL
bM:
	cW = G
	goto bN
bO:
	cX = G + 1
	goto bP
bQ:
	R = G + 2
	goto bR
}
func Fn20213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, e, bX, ak, bY, bZ, b0, g, al, b1, am, an, ao, b2, ap, aq int32
	var b3, b4, b5, b6, ar, as, b7, at, b8, au, z, b9, ca, cb, cc, cd int32
	var ce, cf, c, d, av, aw, ax, cg, ch, ci, cj, ck, cl, cm, f, cn int32
	var co, cp, cq, cr, L, cs, ct, ay, cu, az, cv, cw, cx, cy, N, cz int32
	var cA, aA, cB, aB, aC, aD, cC, cD, A, cE, cF, cG, cH, aE, cI, cJ int32
	var cK, cL, O, cM, P, cN, s, cO, cP, cQ, aF, aG, cR, cS, aH, B int32
	var cT, aI, aJ, cU, t, aK, cV, cW, cX, cY, aL, cZ, c0, c1, c2, c3 int32
	var aM, c4, c5, aN, c6, n, p, Q, c7, c8, aO, c9, da, R, aP, C int32
	var D, S, db, dc, aQ, T, dd, de, aR, aS, aT, aU, df, dg, dh, aV int32
	var di, dj, aW, aX, aY, aZ, dk, dl, dm, a0, dn, do, u, v, w, dp int32
	var h, E, a1, a2, a3, dq, dr, a4, ds, dt, du, dv, dw, a5, a6, x int32
	var dx, dy, dz, a7, a8, dA, dB, a9, U, ba, V, bb, dC, W, bc, bd int32
	var be, bf, bg, bh, k, dD, bi, dE, dF, dG, dH, F, dI, dJ, dK, dL int32
	var bj, dM, dN, o, G, dO, dP, dQ, dR, bk, dS, dT, bl, i, dU, dV int32
	var dW, dX, bm, bn, bo, bp, dY, H, dZ, X, bq, br, d0, d1, bs, d2 int32
	var d3, Y, Z, bt, aa, bu, bv, bw, bx, q, by, ab, bz, d4, ac, I int32
	var ad, d5, ae, d6, d7, d8, d9, ea, eb, bA, bB, ec, J, ed, af, bC int32
	var bD, ee, ef, bE, eg, eh, ag, bF, bG, ah, r, bH, l, bI, ei, bJ int32
	var bK, bL, ej, ai, ek, el int32
	var K, em, en, eo, bM, bN, ep, bO, j, aj, bP, bQ, bR, bS, bT, bU int64
	var bV, eq, y int64
	_ = en
	bW = m.G0
	e = bW - 208
	m.G0 = e
	K = 9223372036854775807
	bX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bX {
		y = K
		goto e
	}
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < ak {
		bK = ak
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = e + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	m.StepsLeft = b - 1
	bZ = Fn16530(m, bY)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	al = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al < b1 {
		i = -1
		goto d
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if am < 0 {
		goto r
	}
	switch am & 255 {
	case 0:
		goto s
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 27
	i = -1
d:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	m.StepsLeft = b - 1
	dV = Fn16530(m, dU)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if i == -1 {
		goto t
	}
	bm = 1
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bn {
		l = bm
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+200))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if bo < bp {
		goto u
	}
	m.StepsLeft = b - 1
	H = Fn15493(m, bp*12+96)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if H == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+204))
	br = bq * 12
	if br != 0 {
		goto w
	}
x:
	if e+4 != X {
		goto y
	}
	bs = bq
z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = bs + 8
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+200))
	Y = d3
	Z = d2
	bt = H
A:
	aa = bt + Y*12
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(aa))) = i
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = Y + bu
	if 0 < Z {
		l = bu
		goto b
	}
	bv = 192
	if base.B2i32(i&bv == bv)|base.B2i32(uint32(i) < 65536) != 0 {
		goto q
	}
	bx = Z
B:
	q = bx
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if 0 < by {
		goto D
	}
	bH = q
E:
	l = base.B2i32(0 < bH)
b:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if bI != e+4 {
		goto F
	}
G:
	if l == 0 {
		goto p
	}
	if l != 6 {
		y = K
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if 0 < bJ {
		bK = bJ
		goto i
	}
	if l1 != 0 {
		goto H
	}
I:
	if l2 == 0 {
		y = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	y = K
e:
	m.G0 = e + 208
	m.StepsLeft = b
	return y
i:
	bL = bK - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = bL
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ai = ej + bL<<4
	if l1 != 0 {
		goto J
	}
K:
	if l2 != 0 {
		goto L
	}
M:
	eq = *(*int64)(unsafe.Add(a, uint32(ai)))
	y = eq
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	l = bm
	goto b
N:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bw <= 0 {
		bx = bw
		goto B
	}
	l = 1
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ar == 0 {
		goto O
	}
	au = ar
P:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b9 == 0 {
		goto Q
	}
	c = z
	d = au
	av = al
R:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	m.StepsLeft = b - 1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+28))
	m.StepsLeft = b - 1
	f = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if f < 0 {
		j = 4311744768
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c)+372)))
	m.StepsLeft = b - 1
	cq = Fn16564(m, co, f, cp)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto T
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 55296 <= uint32(f) {
		goto U
	}
	aV = int32(uint32(f)>>5) << 1
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(aV+di))))
	aW = f & 31
	aX = *(*int32)(unsafe.Add(a, uint32(Q+dj<<4+aW<<2)))
	if aX != 192 {
		h = aX
		E = n
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	dk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aV+dk))))
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	u = aW + dl<<2
	v = dm
	w = aY
f:
	dp = *(*int32)(unsafe.Add(a, uint32(v+u<<2)))
	h = dp
	E = w
g:
	a1 = 192
	a2 = h & 15
	if base.B2i32(h&a1 == a1)&base.B2i32(uint32(a2-3) < 4294967294) == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn16173(m, c, E, f, h, 0, l3)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dr {
		j = 1
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a4 < 2 {
		V = a4
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	m.StepsLeft = b - 1
	du = m.T0[dt].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16178(m, d, du, l3)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a6 < a5 {
		V = a6
		goto l
	}
	x = a5
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 <= x {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	dy = Fn16017(m, d, x+1, l3)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dy == 0 {
		U = a7
		goto Z
	}
	a8 = a7
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(dA+a8<<2))) = cj
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = dB + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	U = a9
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U <= ba {
		x = U
		goto W
	}
	V = ba
l:
	bb = V - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ep = *(*int64)(unsafe.Add(a, uint32(dC+bb<<3)))
	bO = ep
ab:
	j = bO
c:
	if j == 4311744768 {
		i = -1
		goto d
	}
	W = base.I32_wrap_i64(j)
	bc = 16
	bd = 65280
	be = base.I32_wrap_i64(int64(uint64(j) >> 32))
	bf = int32(uint32(W) >> 8)
	bg = int32(uint32(W)>>(uint(bc)%32))&bd | be&-65536 | bf&255
	bh = W&63 | (bf&bd | be<<(uint(bc)%32))
	if bh != 0 {
		goto ac
	}
	bl = bg
ad:
	i = bl
	goto d
r:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if an == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	i = an
	goto d
j:
	b6 = 255
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(b6)
	goto k
s:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(g)+28)))
	if ap < 0 {
		goto ae
	}
	aq = ap >> 5
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, ao, aq)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
ae:
	aq = b2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	i = -1
	goto d
O:
	m.StepsLeft = b - 1
	as = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if as == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	at = Fn16009(m, as, l3)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	au = at
	goto P
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = cf
	d = ce
	av = cc
	goto R
S:
	ax = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	em = *(*int64)(unsafe.Add(a, uint32(cg+ax<<3)))
	j = em
	goto c
T:
	L = 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	m.StepsLeft = b - 1
	ay = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 0 <= ay {
		goto ai
	}
	N = L
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = N
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	m.StepsLeft = b - 1
	aA = m.T0[cA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 < aB {
		goto ak
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = cU
	aK = aA
al:
	if -1 <= t {
		goto am
	}
an:
	m.StepsLeft = b - 1
	cW = Fn16017(m, d, t+1, l3)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto ao
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = cY
ap:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cZ+aL<<2))) = aK
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c0 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+52))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32, int32))(m, c, N, l3)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aM
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c4 <= aM {
		goto aq
	}
	bM = 1
ar:
	j = bM
	goto c
ai:
	az = L + 1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(c)+372)))
	m.StepsLeft = b - 1
	cx = Fn16564(m, cv, ay, cw)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		L = az
		goto ah
	}
	N = az
	goto aj
ak:
	aC = aB
	aD = aA
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = aC - 1
	m.StepsLeft = b - 1
	en = Fn16557(m, c, l3)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cD
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= A {
		goto at
	}
au:
	m.StepsLeft = b - 1
	cF = Fn16017(m, d, A+1, l3)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = cH
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cI+aE<<2))) = aD
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cJ + 1
av:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	m.StepsLeft = b - 1
	O = m.T0[cL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P < cN {
		goto ax
	}
	aI = P
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 < aJ {
		aC = aJ
		aD = O
		goto as
	}
	t = aI
	aK = O
	goto al
at:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A < cE {
		aE = A
		goto aw
	}
	goto au
ax:
	s = P
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 <= s {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	cP = Fn16017(m, d, s+1, l3)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cP == 0 {
		B = aF
		goto aC
	}
	aG = aF
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cR+aG<<2))) = O
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = cS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	B = aH
aC:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B < cT {
		s = B
		goto az
	}
	aI = B
	goto ay
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s < cO {
		aG = s
		goto aD
	}
	goto aB
am:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t < cV {
		aL = t
		goto ap
	}
	goto an
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eo = *(*int64)(unsafe.Add(a, uint32(c6+aN<<3)))
	bM = eo
	goto ar
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(f)>>10)&4194302)+uint32(_consts[63]))))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(a0+int32(uint32(f)>>4)&126+dn<<1))))
	u = f&31 + do<<2
	v = S
	w = C
	goto f
U:
	if 65536 <= uint32(f) {
		goto aF
	}
	aQ = int32(uint32(f)>>4) & 268435454
	if uint32(f) < 56320 {
		goto aG
	}
	T = 0
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+(T+dd)))))
	aR = f & 31
	aS = *(*int32)(unsafe.Add(a, uint32(Q+de<<4+aR<<2)))
	if aS != 192 {
		h = aS
		E = n
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	df = *(*int32)(unsafe.Add(a, uint32(aU)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+(T+df)))))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	u = aR + dg<<2
	v = dh
	w = aT
	goto f
aF:
	if 1114111 < uint32(f) {
		R = 128
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if c7 <= f {
		goto aI
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>10)&4194302)+uint32(_consts[63]))))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)&126+c9<<1))))
	R = f&31 + da<<2
m:
	aP = *(*int32)(unsafe.Add(a, uint32(Q+R<<2)))
	if aP != 192 {
		h = aP
		E = n
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	S = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1114111 < uint32(f) {
		u = 128
		v = S
		w = C
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if f < db {
		goto aE
	}
	dc = *(*int32)(unsafe.Add(a, uint32(D)+36))
	u = dc
	v = S
	w = C
	goto f
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	R = c8
	goto m
aG:
	T = 640
	goto aH
V:
	a3 = h & 255
	if uint32(a3) <= 191 {
		goto aJ
	}
	bN = base.I64_extend_i32_u(h & -256)
	if a2 != 1 {
		bO = bN
		goto ab
	}
	j = bN<<32 | 83887360
	goto c
aJ:
	j = base.I64_extend_i32_u(a3<<8) | (base.I64_extend_i32_u(h<<16&-16777216) | base.I64_extend_i32_u(h&-65536)<<32)
	goto c
X:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x < dx {
		a8 = x
		goto aa
	}
	goto Y
ac:
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dD != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if -1 <= F {
		goto aK
	}
aL:
	m.StepsLeft = b - 1
	dJ = Fn16017(m, k, F+1, l3)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		goto aM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = dL
aN:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(dM+bj<<2))) = dG
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dN + 1
aM:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if -1 <= G {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	dP = Fn16017(m, o, G+1, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = dR
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(dS+bk<<2))) = av
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dT + 1
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bg
	bl = bh | 192
	goto ad
aK:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F < dI {
		bj = F
		goto aN
	}
	goto aL
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if G < dO {
		bk = G
		goto aQ
	}
	goto aP
t:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+200))
	if 0 < dX {
		goto N
	}
	l = 6
	goto b
u:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Y = bo
	Z = bn
	bt = dY
	goto A
w:
	base.MemoryCopy(m, H, X, br)
	goto x
y:
	m.StepsLeft = b - 1
	Fn15495(m, X)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	bs = d1
	goto z
aR:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	l = 1
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	bz = by - 1
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = bz
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ac = d4 + bz*12
	I = *(*int32)(unsafe.Add(a, uint32(ac)))
	aj = 0
	switch ab {
	case 0:
		bQ = aj
		bR = aj
		goto aS
	case 1:
		bP = aj
		goto aT
	default:
	}
	bP = base.I64_extend_i32_u(I << 16 & 16711680)
aT:
	bQ = base.I64_extend_i32_u(int32(uint32(I)>>8)&255) << 32
	bR = bP
aS:
	ad = int32(uint32(I) >> 16)
	bS = base.I64_extend_i32_u(ad)
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	ae = 0
	if base.B2i32(d5 == ae)|base.B2i32(ad == ae) == ae {
		goto aU
	}
aV:
	if ad == 0 {
		goto aW
	}
aX:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d8)
	if 2 < ab {
		goto aY
	}
	bT = 0
aZ:
	bU = bQ | (bS<<48 | bT) | bR
	if base.B2i32(bU == 0) == 0 {
		bV = bU
		goto o
	}
	r = q
h:
	if r <= 0 {
		q = r
		goto C
	}
	bH = r
	goto E
o:
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if bA < bB {
		goto a0
	}
	m.StepsLeft = b - 1
	J = Fn15493(m, bB<<4+128)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if J == 0 {
		goto aR
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bD = bC << 4
	if bD != 0 {
		goto a1
	}
a2:
	if l0 != af {
		goto a3
	}
	bE = bC
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bE + 8
	eg = *(*int32)(unsafe.Add(a, uint32(l3)))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ag = eh
	bF = J
	bG = eg
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ag + 1
	ah = bF + ag<<4
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(ah))) = bV
	r = bG
	goto h
a6:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(d9)
	if ab <= 2 {
		r = q
		goto h
	}
	bV = bS
	goto o
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if uint32(I) < uint32(d6) {
		goto a6
	}
	goto aV
aW:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+281)))
	if d7 != 0 {
		r = q
		goto h
	}
	goto aX
aY:
	bT = 65535
	goto aZ
a0:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ag = bA
	bF = ec
	bG = q
	goto a5
a1:
	base.MemoryCopy(m, J, af, bD)
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn15495(m, af)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bE = ef
	goto a4
F:
	m.StepsLeft = b - 1
	Fn15495(m, bI)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto I
J:
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ek
	goto K
L:
	el = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = el
	goto M
}
func Fn21387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b0, c, t, aF, l, b1, b2, b3, b4, b5, b6, b7, b8, b9, aG int32
	var n, aH, D, aI, ca, V, E, cb, F, aJ, cc, cd, aK, ce, aL, aM int32
	var cf, cg, ch, ci, cj, ck, aN, cl, cm, cn, G, co, cp, cq, cr, cs int32
	var W, ct, cu, cv, X, aO, cw, cx, aP, cy, H, I, J, d, Y, Z int32
	var cz, aQ, aa, u, cA, aR, cB, cC, cD, cE, cF, ab, h, cG, cH, cI int32
	var cJ, cK, aS, cL, K, cM, cN, ac, cO, aT, cP, ad, cQ, cR, cS, cT int32
	var aU, i, aV, aW, aX, aY, aZ, cU, a0, cV, cW, cX, cY, a1, a2, a3 int32
	var v, cZ, w, c0, c1, c2, c3, a4, o, a5, L, a6, c4, ae, N, c5 int32
	var af, a7, c6, f, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, ag, ah, dk, ai, a8, a9, ba, bb, dl, dm, dn, bc, do, x, p int32
	var aj, ak, dp, dq, dr, bd, be, al, am, an, O, bf, j, ds, dt, du int32
	var dv, dw, bg, dx, P, dy, dz, ao, dA, bh, dB, q, dC, y, dD, bi int32
	var dE, dF, dG, ap, r, dH, dI, Q, aq, bj, bk, bl, dJ, bm, R, bn int32
	var dK, dL, bo, bp, dM, bq, ar, br, bs, bt, as, bu, at, au, av, S int32
	var bv, aw, ax, dN, dO, dP, ay, dQ, dR, dS, dT, dU, dV, bw, k, bx int32
	var dW, dX, dY, dZ, d0, by, d1, d2, d3, T, d4, d5, d6, d7, d8, az int32
	var d9, ea, eb, aA, ec, ed, bz, ee, ef, eg, eh, ei, ej, bA, bB, ek int32
	var el, em, bC, en, eo, ep, bD, aB, bE, bF, bG, bH, eq, er, es, bI int32
	var et, e, bJ, eu, aC, bK, U, bL, ev, z, ew, ex, ey, bM, aD, bN int32
	var bO, bP, bQ, ez, eA, eB, bR, eC, A, aE, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, g int32
	var s, eN, eO, eP, eQ, bS, bT, bU, bV, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, bW, bX, bY, bZ, e1, e2, B int64
	_, _, _, _, _, _, _, _ = cu, dc, de, dq, dE, ea, eH, eJ
	C = 0
	b0 = m.G0
	c = b0 - 1328
	m.G0 = c
	t = l3 & 1048320
	aF = l3 & 4
	if aF == C {
		l = C
		goto g
	}
	if t == 2048 {
		l = 1
		goto g
	}
	if t == 16384 {
		l = 1
		goto g
	}
	if t == 524288 {
		l = 1
		goto g
	}
	l = 0
g:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if b1 != 0 {
		goto r
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, _consts[65]))
	if b3 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	if t == 256 {
		goto I
	}
	aK = -1
	if l1 != 0 {
		J = aK
		d = l1
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = c + 128
	m.StepsLeft = b - 1
	aM = Fn21388(m, ce, aL)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aM != 0 {
		g = aM
		goto b
	}
	J = aK
	d = aL
s:
	Y = l3 & 1
	Z = l3 & 8
	if 0 <= J {
		x = l3
		p = J
		aj = Y
		goto j
	}
	if l3&526336 != 0 {
		goto J
	}
	if Z != 0 {
		i = 384
		goto c
	}
	ab = 0
	if l3&64 == ab {
		i = ab
		goto c
	}
	if base.B2i32(d == 0)|0 != 0 {
		goto k
	}
	h = d + 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	if cG != 0 {
		goto l
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	if cH != 0 {
		goto l
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if cI != 0 {
		goto l
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h-5))))
	if cJ == 0 {
		goto L
	}
l:
	h = h - 1
	goto K
G:
	m.StepsLeft = b - 1
	b4 = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto r
	}
	goto H
a:
	m.StepsLeft = b
	return 0
b:
	m.G0 = c + 1328
	m.StepsLeft = b
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = I
	J = H
	d = l1
	goto s
d:
	cg = *(*int32)(unsafe.Add(a, _consts[65]))
	if cg != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ch = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto t
	}
	g = 7
	goto b
I:
	b6 = *(*int32)(unsafe.Add(a, _consts[67]))
	if b6 == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l1, c+128)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[67]))
	if aG == 0 {
		goto d
	}
	eN = *(*int64)(unsafe.Add(a, uint32(c)+136))
	eO = *(*int64)(unsafe.Add(a, uint32(c)+128))
	n = aG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int64)(unsafe.Add(a, uint32(n)))
	if eO == eP {
		goto N
	}
O:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if aH != 0 {
		n = aH
		goto M
	}
	goto d
P:
	D = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if D == 0 {
		goto d
	}
	aI = l3 & 3
	ca = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aI == ca {
		goto Q
	}
	V = D
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if E == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cb != aI {
		V = E
		goto R
	}
	F = E
	aJ = V + 8
S:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(F)))
	H = cd
	I = F
	goto h
N:
	eQ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if eQ == eN {
		goto P
	}
	goto O
Q:
	F = D
	aJ = n + 32
	goto S
t:
	cj = *(*int32)(unsafe.Add(a, _consts[69]))
	if cj != 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	aP = m.T0[cx].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aP != 0 {
		H = -1
		I = aP
		goto h
	}
	g = 7
	goto b
T:
	ck = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aN = m.T0[ck].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(cm) <= 11 {
		goto U
	}
V:
	bS = *(*int64)(unsafe.Add(a, _consts[73]))
	if bS <= 0 {
		goto u
	}
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	bU = base.I64_extend_i32_s(aN)
	if bS-bU <= bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
u:
	cn = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	G = m.T0[cn].(func(*base.Module, int32) int32)(m, aN)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if G == 0 {
		goto X
	}
	cp = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[74]))
	W = cq + cs
	*(*int32)(unsafe.Add(a, _consts[74])) = W
	ct = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(ct) < uint32(W) {
		goto Y
	}
Z:
	cu = 46129400
	cv = *(*int32)(unsafe.Add(a, _consts[78]))
	X = cv + 1
	*(*int32)(unsafe.Add(a, _consts[78])) = X
	aO = -1
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(X) <= uint32(cw) {
		H = aO
		I = G
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = X
	H = aO
	I = G
	goto h
U:
	*(*int32)(unsafe.Add(a, _consts[72])) = 12
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	bV = *(*int64)(unsafe.Add(a, _consts[80]))
	if base.B2i32(bV == 0)|base.B2i32(bT < bV-bU) != 0 {
		goto u
	}
	g = 7
	goto b
X:
	g = 7
	goto b
Y:
	*(*int32)(unsafe.Add(a, _consts[77])) = W
	goto Z
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aE == 0 {
		g = A
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, _consts[69]))
	if eD != 0 {
		goto aa
	}
ab:
	eL = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[eL].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	g = A
	goto b
j:
	if l4 != 0 {
		goto ac
	}
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if ak != 0 {
		goto ae
	}
af:
	if Z != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = p
	bd = 2
	be = Z << (uint(bd) % 32)
	if aj != 0 {
		goto ai
	}
	al = be
aj:
	if t == 256 {
		goto ak
	}
	am = al | 128
al:
	if l != 0 {
		goto am
	}
	an = am
an:
	O = an | x&64
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(O)
	bf = O << 25 >> 31 & l1
	if base.B2i32(bf == 0)|0 != 0 {
		goto m
	}
	j = bf + 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	if ds != 0 {
		goto n
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(j-3))))
	if dt != 0 {
		goto n
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	if du != 0 {
		goto n
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j-5))))
	if dv == 0 {
		goto ap
	}
n:
	j = j - 1
	goto ao
c:
	aV = 10
	aW = l3 & 2
	if aW != 0 {
		goto aq
	}
	aX = Y << 26
ar:
	aY = l3<<(uint(aV)%32)&16384 | (aF<<(uint(aV)%32) | aX) | 16777216
	m.StepsLeft = b - 1
	aZ = Fn21390(m, d, aY, i)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 <= aZ {
		x = l3
		p = aZ
		aj = Y
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[82]))
	if base.B2i32(a0 == 2)&l != 0 {
		goto as
	}
	a1 = a0
at:
	a2 = 14
	if base.B2i32(aW == 0)|base.B2i32(a1 == 31) != 0 {
		ah = a2
		goto v
	}
	a3 = l3&-8 | 1
	v = 0
	cZ = m.G0
	w = cZ - 144
	m.G0 = w
	c0 = *(*int32)(unsafe.Add(a, _consts[67]))
	if c0 == v {
		f = v
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		f = v
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a4 == 0 {
		f = v
		goto e
	}
	eR = *(*int64)(unsafe.Add(a, uint32(w)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(w)))
	o = a4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int64)(unsafe.Add(a, uint32(o)))
	if eS == eT {
		goto av
	}
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if a5 != 0 {
		o = a5
		goto au
	}
	f = v
e:
	m.G0 = w + 144
	if f != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	di = Fn21390(m, d, aY&151011328|67108864, i)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ag = di
ay:
	if 0 <= ag {
		x = a3
		p = ag
		aj = 1
		goto j
	}
	ah = a2
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8928741
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 48642
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8699998
	m.StepsLeft = b - 1
	Fn21352(m, 14, 8808890, c+32)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	a8 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a8 == 0 {
		goto az
	}
	ba = a8
aA:
	if uint32(ai) <= 76 {
		goto aB
	}
	bb = 0
aC:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[84]))))
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	m.StepsLeft = b - 1
	dn = Fn23601(m, dl+44714472, dm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dn
	if d != 0 {
		goto aD
	}
	bc = 9059171
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8600397
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = 48642
	m.StepsLeft = b - 1
	Fn21352(m, 14, 8523158, c)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	A = ah
	goto i
aF:
	g = 1802
	goto b
J:
	if d != 0 {
		goto aG
	}
	aQ = 0
aH:
	aa = aQ
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa < 2 {
		i = C
		goto c
	}
	u = aa - 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(u+d))))
	switch cA - 45 {
	case 0:
		goto aJ
	case 1:
		i = C
		goto c
	default:
		aa = u
		goto aI
	}
aG:
	m.StepsLeft = b - 1
	cz = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = cz & 1073741823
	goto aH
aJ:
	if u != 0 {
		goto aK
	}
aL:
	aR = c + 656
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(u+aR))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, aR, c+1184)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto aF
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+1208))
	i = cF & 511
	goto c
aK:
	base.MemoryCopy(m, c+656, d, u)
	goto aL
w:
	if ad == 0 {
		i = ab
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	cR = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, ad, c+656)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if cR != 0 {
		goto aM
	}
	aU = cT & 511
aN:
	i = aU
	goto c
k:
	ad = 0
	goto w
L:
	m.StepsLeft = b - 1
	cK = Fn23713(m, h-1)
	a = m.M
	b = m.StepsLeft
	aS = h + cK&1073741823
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cL == 0 {
		goto k
	}
	K = aS
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cM = Fn23706(m, K, 8652866)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn23713(m, K)
	a = m.M
	b = m.StepsLeft
	ac = K + cN&1073741823 + 1
	if cM == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	cO = Fn23713(m, ac)
	a = m.M
	b = m.StepsLeft
	aT = ac + cO&1073741823
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if cP != 0 {
		K = aT + 1
		goto aO
	}
	goto k
aP:
	ad = ac
	goto w
aM:
	aU = 0
	goto aN
aq:
	aX = 335544320
	goto ar
as:
	cV = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		ah = 1544
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, _consts[82]))
	a1 = cY
	goto at
aQ:
	L = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if L == 0 {
		goto aR
	}
	a6 = a3 & 3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if a6 == c4 {
		goto aS
	}
	ae = L
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if N != 0 {
		goto aU
	}
	f = 0
	goto e
av:
	eU = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if eU == eR {
		goto aQ
	}
	goto aw
aR:
	f = 0
	goto e
aS:
	af = L
	a7 = o + 32
aV:
	c6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c6
	f = af
	goto e
aW:
	af = N
	a7 = ae + 8
	goto aV
aU:
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a6 != c5 {
		ae = N
		goto aT
	}
	goto aW
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	c8 = *(*int32)(unsafe.Add(a, _consts[69]))
	if c8 != 0 {
		goto aX
	}
aY:
	dg = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ag = c7
	goto ay
aX:
	c9 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	da = m.T0[c9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 46129364
	dd = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = dd - da
	de = 46129400
	df = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = df - 1
	goto aY
az:
	a9 = 62910020
	*(*int32)(unsafe.Add(a, _consts[83])) = a9
	ba = a9
	goto aA
aB:
	bb = ai
	goto aC
aD:
	bc = d
	goto aE
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = x & 3
	goto af
ag:
	dp = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ah
ai:
	al = be | bd
	goto aj
ak:
	am = al
	goto al
am:
	an = am | 8
	goto an
x:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(as == 0)|base.B2i32(as != bu) != 0 {
		aw = as
		ax = bu
		goto y
	}
	at = bt + 1
	au = 8618628
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if S == 0 {
		aw = S
		ax = av
		goto y
	}
	bv = 1
	if S == av {
		at = at + bv
		au = au + bv
		goto aZ
	}
	aw = S
	ax = av
y:
	if aw-ax == 0 {
		goto a0
	}
a1:
	if 127 < uint32(an) {
		U = 44643232
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.StepsLeft = b - 1
	ay = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ay == 44643156 {
		goto a2
	}
	if ay != 44643308 {
		U = ay
		goto o
	}
	m.StepsLeft = b - 1
	eg = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, _consts[65]))
	if eh == 0 {
		goto a3
	}
a4:
	bA = eg + 6
	m.StepsLeft = b - 1
	bB = Fn21363(m, base.I64_extend_i32_s(bA))
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if bB == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	m.StepsLeft = b - 1
	el = Fn21383(m, bA, bB, 8624452, c+112)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = el
	U = 44643308
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bL
	m.StepsLeft = b - 1
	Fn21392(m, l2)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	g = bL
	goto b
A:
	if q != 0 {
		goto a5
	}
a6:
	br = O | 16
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(br)
	bs = br
	goto x
m:
	q = 0
	goto A
ap:
	m.StepsLeft = b - 1
	dw = Fn23713(m, j-1)
	a = m.M
	b = m.StepsLeft
	bg = j + dw&1073741823
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dx == 0 {
		goto m
	}
	P = bg
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dy = Fn23706(m, P, 8413676)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dz = Fn23713(m, P)
	a = m.M
	b = m.StepsLeft
	ao = P + dz&1073741823 + 1
	if dy == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	dA = Fn23713(m, ao)
	a = m.M
	b = m.StepsLeft
	bh = ao + dA&1073741823
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if dB != 0 {
		P = bh + 1
		goto a7
	}
	goto m
a8:
	q = ao
	goto A
a5:
	dC = m.G0
	y = dC - 16
	m.G0 = y
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 246 <= uint32((dD-58)&255) {
		goto a9
	}
	m.StepsLeft = b - 1
	dG = Fn23713(m, q)
	a = m.M
	b = m.StepsLeft
	ap = dG & 1073741823
	r = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[88]))))
	if ap != dH {
		goto p
	}
	if ap == 0 {
		goto B
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[89]))))
	Q = q
	aq = dI + 44662848
	bj = ap + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bk != 0 {
		goto bc
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[90]))))
	bo = 0
	bp = dL
bd:
	if bo != bp {
		goto p
	}
B:
	if 4294967293 < uint32(r|-8) {
		goto p
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	ar = dM
C:
	m.G0 = y + 16
	if ar&255 == 0 {
		bs = O
		goto x
	}
	goto a6
a9:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	m.StepsLeft = b - 1
	dE = Fn21507(m, q, y+12)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = base.B2i32(dF != bi)
	goto C
be:
	ar = 1
	goto C
p:
	bq = r + 1
	if bq != 8 {
		r = bq
		goto ba
	}
	goto be
bc:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[90]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[90]))))
	if bl != bm {
		bo = bl
		bp = bm
		goto bd
	}
	R = 1
	bn = bj - R
	if uint32(R) < uint32(bn) {
		Q = Q + R
		aq = aq + R
		bj = bn
		goto bb
	}
	goto B
a0:
	dN = bs | 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(dN)
	goto a1
f:
	ew = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	A = z
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bK
	U = 44643156
	goto o
q:
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+1192))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(e))) = e2
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e+48))) = B
	*(*int64)(unsafe.Add(a, uint32(e+40))) = B
	*(*int64)(unsafe.Add(a, uint32(e+32))) = B
	*(*int64)(unsafe.Add(a, uint32(e+24))) = B
	bJ = e + 16
	*(*int64)(unsafe.Add(a, uint32(bJ))) = B
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if eu != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aC
	if aC != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	bK = e
	goto D
a2:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dS = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	dT = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, dR, c+656)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto bl
	}
	eV = *(*int64)(unsafe.Add(a, uint32(c)+656))
	*(*int64)(unsafe.Add(a, uint32(c)+1184)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(c)+664))
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = eW
	bw = *(*int32)(unsafe.Add(a, _consts[67]))
	if bw != 0 {
		goto bm
	}
bn:
	dW = *(*int32)(unsafe.Add(a, _consts[65]))
	if dW != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	dX = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		goto E
	}
	z = 7
	goto f
bl:
	dV = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dV
	z = 10
	goto f
bo:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ef + 1
	bK = k
	goto D
bm:
	eX = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	k = bw
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int64)(unsafe.Add(a, uint32(k)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c+1192)))
	e0 = *(*int64)(unsafe.Add(a, uint32(k+8)))
	if eX^eY|(eZ^e0) == 0 {
		goto bo
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if bx != 0 {
		k = bx
		goto bp
	}
	goto bn
E:
	dZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if dZ != 0 {
		goto bq
	}
	ed = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	bz = m.T0[ed].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if bz != 0 {
		e = bz
		goto q
	}
	z = 7
	goto f
bq:
	d0 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	by = m.T0[d0].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(d2) <= 55 {
		goto br
	}
bs:
	bW = *(*int64)(unsafe.Add(a, _consts[73]))
	if bW <= 0 {
		goto F
	}
	bX = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	bY = base.I64_extend_i32_s(by)
	if bW-bY <= bX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
F:
	d3 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	T = m.T0[d3].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if T == 0 {
		goto bu
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[74]))
	az = d6 + d8
	*(*int32)(unsafe.Add(a, _consts[74])) = az
	d9 = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(d9) < uint32(az) {
		goto bv
	}
bw:
	ea = 46129400
	eb = *(*int32)(unsafe.Add(a, _consts[78]))
	aA = eb + 1
	*(*int32)(unsafe.Add(a, _consts[78])) = aA
	ec = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(aA) <= uint32(ec) {
		e = T
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = aA
	e = T
	goto q
br:
	*(*int32)(unsafe.Add(a, _consts[72])) = 56
	goto bs
bt:
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	bZ = *(*int64)(unsafe.Add(a, _consts[80]))
	if base.B2i32(bZ == 0)|base.B2i32(bX < bZ-bY) != 0 {
		goto F
	}
	z = 7
	goto f
bu:
	z = 7
	goto f
bv:
	*(*int32)(unsafe.Add(a, _consts[77])) = az
	goto bw
z:
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = 0
	bC = 7
	en = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		A = bC
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aB = *(*int32)(unsafe.Add(a, _consts[82]))
	bE = *(*int32)(unsafe.Add(a, _consts[83]))
	if bE == 0 {
		goto bx
	}
	bG = bE
by:
	if uint32(aB) <= 76 {
		goto bz
	}
	bH = 0
bA:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[84]))))
	er = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	m.StepsLeft = b - 1
	es = Fn23601(m, eq+44714472, er)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+96))) = es
	if bD != 0 {
		goto bB
	}
	bI = 9059171
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8674013
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 48176
	m.StepsLeft = b - 1
	Fn21352(m, 4106, 8523158, c+80)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	A = bC
	goto i
a3:
	m.StepsLeft = b - 1
	ei = Fn21362(m)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 0 {
		goto z
	}
	goto a4
bx:
	bF = 62910020
	*(*int32)(unsafe.Add(a, _consts[83])) = bF
	bG = bF
	goto by
bz:
	bH = aB
	goto bA
bB:
	bI = bD
	goto bC
bh:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 8
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aC)+48)) = e
	goto bk
bf:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aD = *(*int32)(unsafe.Add(a, _consts[82]))
	bN = *(*int32)(unsafe.Add(a, _consts[83]))
	if bN == 0 {
		goto bD
	}
	bP = bN
bE:
	if uint32(aD) <= 76 {
		goto bF
	}
	bQ = 0
bG:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[84]))))
	eA = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	m.StepsLeft = b - 1
	eB = Fn23601(m, ez+44714472, eA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = eB
	if bM != 0 {
		goto bH
	}
	bR = 9059171
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8674013
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 48081
	m.StepsLeft = b - 1
	Fn21352(m, 4106, 8523158, c+48)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto bg
bD:
	bO = 62910020
	*(*int32)(unsafe.Add(a, _consts[83])) = bO
	bP = bO
	goto bE
bF:
	bQ = aD
	goto bG
bH:
	bR = bM
	goto bI
aa:
	eE = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = 46129364
	eI = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = eI - eF
	eJ = 46129400
	eK = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = eK - 1
	goto ab
}
func Fn22222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, bp, bq, br, bs, bt, b, X, aw, ax, B, ay, e, f, az int32
	var bu, bv, aA, C, o, bw, D, bx, E, aB, by, aC, bz, bA, bB, bC int32
	var p, bD, aD, aE, bE, bF, bG, bH, q, aF, r, bI, aG, bJ, aH, aI int32
	var bK, l, bL, aJ, Y, bM, bN, bO, bP, s, F, bQ, bR, bS, bT, G int32
	var H, Z, bU, t, bV, bW, bX, I, bY, aK, bZ, b0, b1, J, aL, b2 int32
	var aM, aa, b3, b4, b5, b6, K, aN, ab, b7, b8, b9, ca, u, aO, ac int32
	var aP, ad, cb, cc, cd, ce, v, cf, aQ, aR, ae, cg, ch, ci, cj, w int32
	var aS, aT, af, ck, cl, cm, aU, cn, x, aV, ag, co, aW, cp, cq, cr int32
	var L, aX, cs, ct, cu, aY, cv, cw, cx, cy, aZ, a0, a1, ah, cz, cA int32
	var cB, cC, N, cD, cE, y, a2, cF, h, a3, cG, a4, a5, cH, a6, a7 int32
	var a8, j, a9, ba, z, ai, aj, cI, O, ak, cJ, al, cK, cL, cM, cN int32
	var A, bb, bc, P, bd, be, cO, am, cP, Q, cQ, cR, cS, an, R, bf int32
	var cT, S, cU, cV, cW, cX, T, cY, cZ, c0, bg, i, k, c1, ao, c2 int32
	var c3, c4, bh, c5, c6, c7, bi, c8, c9, bj, ap, da, db, aq, U, dc int32
	var dd, de, df, V, W, bk, ar, dg, dh, di, dj, n, as, g, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bl, dF, at, dG, dH, dI, dJ, bm, dK, au, dL, dM, dN int32
	var dO, dP, bn, dQ, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bF, bN, b4, b8, cc, ch, cl, cp, cA, cL, c8, dh, dx, dz
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av == 0 {
		goto p
	}
	b = av
q:
	if l1 != 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bp == 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	bs = Fn21516(m, d)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = bs
	goto q
t:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	br = bq | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(br)
	goto u
a:
	m.StepsLeft = c
	return
r:
	if l3 != 0 {
		goto v
	}
	X = 166
w:
	if l3 != 0 {
		goto x
	}
	aw = 32
y:
	ax = 1
	B = d + 132
	ay = l4 + ax
	e = l1
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+44))
	az = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if bu != 0 {
		r = az
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if aA == 0 {
		r = az
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(aA)))
	if C <= 0 {
		r = C
		goto e
	}
	o = 0
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bx == 44662432 {
		goto C
	}
	E = D
D:
	aB = o + l4
	by = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aC = o + by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz <= E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bC + E*20
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(p))) = 95
f:
	aF = o + 1
	if C != aF {
		o = aF
		goto A
	}
	r = C
e:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bI == 0 {
		goto F
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aG == 0 {
		goto G
	}
	aI = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aI)
	bK = *(*int32)(unsafe.Add(a, uint32(B+aI&255<<2)))
	l = bK
H:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aJ = bL + r
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM <= Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s = bP + Y*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(s))) = 95
J:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bQ <= F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = bT + F*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = 17
	H = F
L:
	if l == 0 {
		t = H
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(Z) {
		t = H
		goto g
	}
	bU = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(B+Z<<2))) = l
	t = H
g:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bV != 0 {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bW&16 == 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bX == 91 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bY <= I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = b1 + I*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(J))) = 51
	aL = I
N:
	if l3 == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck <= af {
		goto P
	}
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + aU
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cn + af*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(x))) = 64791
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co <= ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cr + ag*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(L))) = 131
S:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+83)))
	if ct != 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = cu + aX*20 - 40
U:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto V
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = cy + aL*20
W:
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cv
b:
	if t != 0 {
		goto X
	}
Y:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo != 0 {
		e = bo
		goto z
	}
	goto s
v:
	X = 165
	goto w
x:
	aw = 36
	goto y
C:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aD = bD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bE <= D {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bH + D*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(q))) = 95
	goto f
B:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = bw
	goto D
E:
	m.StepsLeft = c - 1
	bA = Fn21529(m, b, 95, l2, aC, aB)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto f
Z:
	m.StepsLeft = c - 1
	bF = Fn21529(m, b, 95, aE, aD, ay)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
F:
	t = 0
	goto g
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aH = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aH
	l = aH
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn21529(m, b, 95, l2, aJ, l)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = c - 1
	bR = Fn21529(m, b, 17, l, 0, 1)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	H = bR
	goto L
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if a0 != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cD == 14214 {
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if cE == 0 {
		i = l4
		k = r
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(cF)))
	if h == 1 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h <= a6 {
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a8 + h
	j = a8 + 1
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba <= 0 {
		i = j
		k = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = a9 + 8
	aj = 0
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	O = j + aj
	m.StepsLeft = c - 1
	ak = Fn22058(m, d, cI, O)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if ak == O {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)+108))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if cK <= al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = al + 1
	cN = *(*int32)(unsafe.Add(a, uint32(z)+104))
	A = cN + al*20
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(A))) = 82
k:
	bc = aj + 1
	if ba != bc {
		ai = ai + 16
		aj = bc
		goto ad
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P <= y {
		i = j
		k = h
		goto d
	}
	bd = 1
	be = y + bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+83)))
	if (P-y)&bd != 0 {
		goto af
	}
	an = y
ag:
	if be == P {
		i = j
		k = h
		goto d
	}
	R = an * 20
	bf = P - an
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if am == 0 {
		goto ai
	}
	S = 46129776
aj:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cU != 95 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cV != cW {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l2
l:
	if am == 0 {
		goto ak
	}
	T = 46129776
al:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cY != 95 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cZ != c0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l2
m:
	bg = bf - 2
	if bg != 0 {
		R = R + 40
		bf = bg
		goto ah
	}
	i = j
	k = h
d:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c1&32 != 0 {
		goto am
	}
an:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bj != 0 {
		goto ao
	}
	ap = d
ap:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+27)))
	db = da | 2
	*(*uint16)(unsafe.Add(a, uint32(ap)+27)) = uint16(db)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if aq == 0 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dc <= U {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = df + U*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(V))) = 60
	W = U
n:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dg <= ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = dj + ar*20
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(as)
at:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dk != 0 {
		goto au
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = dD + dE*20
	*(*int32)(unsafe.Add(a, uint32(bl-4))) = f
	dF = 248
	*(*uint8)(unsafe.Add(a, uint32(bl-19))) = uint8(dF)
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < at {
		goto av
	}
aw:
	if W != 0 {
		goto ax
	}
ay:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	if dK == 0 {
		goto b
	}
	if k == 1 {
		goto az
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k <= dM {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	goto b
M:
	aK = 0
	m.StepsLeft = c - 1
	bZ = Fn21529(m, b, 51, l4, aK, aK)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aL = bZ
	goto N
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aM = b2 + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b3 <= aa {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = b6 + aa*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(K))) = 87
aB:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b7 <= ab {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = ca + ab*20
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(u))) = 82
aD:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aP = ac + 2
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb <= ad {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = ce + ad*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = 98
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+64))
	aQ = cf + 2
	aR = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg <= ae {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = cj + ae*20
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = 140
	goto j
aA:
	m.StepsLeft = c - 1
	b4 = Fn21529(m, b, 87, aM, 1, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	b8 = Fn21529(m, b, 82, l4, aN, 0)
	a = m.M
	c = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aD
aE:
	m.StepsLeft = c - 1
	cc = Fn21529(m, b, 98, ac, 2, aP)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	ch = Fn21529(m, b, 140, aR, aQ, 0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto j
P:
	m.StepsLeft = c - 1
	cl = Fn21517(m, b, 23, aT, 0, l4, 1)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto Q
R:
	aW = 0
	m.StepsLeft = c - 1
	cp = Fn21529(m, b, 131, aV, aW, aW)
	a = m.M
	c = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
T:
	aY = 46129776
	goto U
V:
	aZ = 46129776
	goto W
aa:
	a1 = a0 + (l3 ^ ax)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(cz <= ah) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
		cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
		N = cC + ah*20
		*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 1
		*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
		*(*int32)(unsafe.Add(a, uint32(N))) = 87
		goto b
	}
	m.StepsLeft = c - 1
	cA = Fn21529(m, b, 87, a1, 1, 0)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
ab:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if a3 != 0 {
		a5 = a3 - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(a5)
		cH = *(*int32)(unsafe.Add(a, uint32(B+a5&255<<2)))
		j = cH
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a4 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a4
	j = a4
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a6 - h
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a7 + h
	j = a7
	goto i
ae:
	m.StepsLeft = c - 1
	cL = Fn21529(m, z, 82, ak, O, 0)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto k
af:
	if am == 0 {
		goto aH
	}
	Q = 46129776
aI:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cQ != 95 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cR != cS {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l2
o:
	an = be
	goto ag
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = cP + y*20
	goto aI
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = cT + R
	goto aj
ak:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = cX + R + 20
	goto al
am:
	ao = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	m.StepsLeft = c - 1
	bh = Fn21550(m, d, c4)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bh != 0 {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bi = c7
aK:
	m.StepsLeft = c - 1
	c8 = Fn21925(m, b, 86, ao, ao, ao, bi, -2)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto an
aJ:
	bi = bh
	goto aK
ao:
	ap = bj
	goto ap
aq:
	W = 0
	goto n
ar:
	m.StepsLeft = c - 1
	dd = Fn21529(m, b, 60, aq, 0, 1)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	W = dd
	goto n
as:
	m.StepsLeft = c - 1
	dh = Fn21529(m, b, X, l3, i, bk)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto at
au:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dl&16 == 0 {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(dm) <= uint32(f) {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(dn) <= uint32(f) {
		goto aM
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if !(uint32(f) < uint32(dp)) {
		dq = *(*int32)(unsafe.Add(a, uint32(g)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = dq
		*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
		goto c
	}
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if dr != 0 {
		goto aN
	}
	dt = *(*int32)(unsafe.Add(a, _consts[69]))
	if dt != 0 {
		goto aO
	}
aP:
	dB = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = c - 1
	m.T0[dB].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
aM:
	do = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = f
	goto c
aN:
	m.StepsLeft = c - 1
	Fn21357(m, g, f)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aO:
	du = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = c - 1
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = 46129364
	dy = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = dy - dv
	dz = 46129400
	dA = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = dA - 1
	goto aP
av:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(dG+at*20-18))) = uint16(k)
	goto aw
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+83)))
	if dI != 0 {
		goto aQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bm = dJ + W*20
aR:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = at
	goto ay
aQ:
	bm = 46129776
	goto aR
az:
	if i == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(au) {
		goto b
	}
	dL = au + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(B+au<<2))) = i
	goto b
X:
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+83)))
	if dO != 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = dP + t*20
aT:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = dQ
	goto Y
aS:
	bn = 46129776
	goto aT
}
