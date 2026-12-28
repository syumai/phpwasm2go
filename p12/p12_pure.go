package p12

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p6"
	"math"
	"unsafe"
)

func Fn55(m *base.Module) {
	return
}
func Fn162(m *base.Module, l0 int32) {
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
	Fn74(m, 11292156, 48, l0)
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
	bF = Fn4874(m, bE, ak<<2)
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
	bJ = Fn4874(m, bI, am*28)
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
	bN = Fn4874(m, bM, ap<<4)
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
	dE = Fn4249(m, dD, c)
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
	co = Fn6380(m, v+16, j+16, aC)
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
	Fn4827(m, cr)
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
	Fn164(m, l0, ca, C)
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
	Fn164(m, l0, cT, cU)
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
	Fn4367(m, 64, 8500828, 0)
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
	Fn4367(m, 64, 8573954, t)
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
	cj = Fn4386(m, j)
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
	cI = Fn4249(m, cH, e)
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
	dI = Fn4873(m, x)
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
	Fn158(m, l0, a6, k, Z)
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
	Fn159(m, l0, a8, ba, bc, s)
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
	Fn68(m, p, d5+1, bm, 46, 47)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	goto f
aT:
	m.StepsLeft = b - 1
	Fn4827(m, o)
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
	Fn158(m, l0, bo, k, A)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	ae = br
	goto x
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bo = 8391889
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ds
	if aq != 0 {
		goto z
	}
	bp = 8391902
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8528205, c+16)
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
	Fn4425(m, l0+44, dE+br, 0)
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
	Fn4367(m, 64, 8529572, c - -64)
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
	Fn4367(m, 64, 8528625, c+48)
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
	bq = 8407539
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bq
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8528965, c+32)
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
	Fn4367(m, 64, 8528805, c+80)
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
	Fn4827(m, h)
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
	cg = Fn4873(m, aU)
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
	cv = Fn4377(m)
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
	Fn4425(m, l0+88, cF+a3, 0)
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
	bQ = Fn4873(m, ay)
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
	bH = Fn4873(m, av)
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
	Fn4827(m, H)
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
	bF = Fn4825(m, av)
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
	Fn6405(m, H)
	a = m.M
	b = m.StepsLeft
	goto an
Z:
	m.StepsLeft = b - 1
	bO = Fn4825(m, ay)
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
	b7 = Fn4873(m, aL)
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
	Fn4827(m, R)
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
	b5 = Fn4825(m, aL)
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
	Fn6405(m, R)
	a = m.M
	b = m.StepsLeft
	goto av
L:
	m.StepsLeft = b - 1
	ce = Fn4825(m, aU)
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
	Fn339(m, l0, aa, cT)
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
	Fn352(m, cK, cL, l0)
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
	Fn4425(m, ab, cV+a6, 0)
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
	c3 = Fn6380(m, E+16, e+16, ba)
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
	g = Fn4873(m, ai)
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
	bh = Fn4825(m, 40)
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
		dm = Fn4387(m, e+16, dl)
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
	c4 = Fn353(m, l0, p, e)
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
	bo = 8392012
	goto y
z:
	bp = 8392021
	goto A
G:
	bq = 8496219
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
	Fn354(m, dJ, dK, l0, 0, bs)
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
	Fn4367(m, 1, 8571583, c)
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
	Fn355(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn387(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dz, a6, b, dA, dB, dC, dD, dE, a7, g, S, j, r, dF, dG, B int32
	var dH, C, dI, D, dJ, T, k, a8, a9, ba, bb, U, bc, bd, be, V int32
	var bf, bg, dK, s, t, bh, W, dL, E, bi, X, dM, bj, bk, Y, dN int32
	var Z, F, aa, dO, dP, bl, dQ, ab, ac, u, G, bm, H, dR, dS, dT int32
	var bn, dU, bo, bp, dV, bq, br, dW, bs, ad, I, ae, af, dX, ag, bt int32
	var bu, dY, dZ, bv, d0, bw, ah, bx, ai, by, bz, J, d1, d2, d3, d4 int32
	var bA, d5, bB, bC, d6, d7, bD, d8, h, v, d9, bE, aj, ea, ak, eb int32
	var al, ec, ed, ee, am, bF, ef, eg, eh, bG, l, bH, an, ei, ao, ej int32
	var ek, bI, el, bJ, ap, bK, bL, em, en, bM, eo, bN, bO, aq, ep, ar int32
	var eq, er, es, bP, w, et, bQ, bR, as, f, eu, ev, ew, bS, ex, bT int32
	var bU, bV, bW, ey, e, ez, eA, eB, bX, eC, bY, bZ, b0, eD, eE, d int32
	var eF, at, au, av, eG, eH, eI, b1, eJ, b2, b3, b4, eK, aw, eL, eM int32
	var eN, b5, eO, ax, b6, b7, eP, b8, eQ, n, i, eR, eS, b9, ca, eT int32
	var eU, o, eV, ay, eW, az, eX, eY, cb, eZ, cc, cd, ce, cf, e0, e1 int32
	var e2, aA, e3, aB, e4, e5, cg, e6, ch, ci, cj, e7, aC, e8, aD, e9 int32
	var fa, ck, fb, cl, cm, cn, fc, aE, fd, aF, fe, ff, fg, x, co, fh int32
	var cp, cq, cr, cs, K, p, fi, fj, fk, ct, fl, cu, cv, cw, aG, fm int32
	var fn, L, fo, fp, fq, cx, fr, cy, cz, cA, fs, ft, cB, cC, cD, N int32
	var fu, fv, fw, fx, cE, fy, fz, fA, fB, aH, fC, aI, fD, fE, cF, fF int32
	var cG, cH, cI, fG, fH, aJ, fI, aK, fJ, fK, cJ, fL, cK, cL, cM, cN int32
	var fM, fN, fO, y, cO, cP, O, aL, fP, aM, fQ, fR, cQ, fS, cR, cS int32
	var cT, cU, fT, cV, fU, fV, fW, cW, P, aN, fX, aO, fY, fZ, cX, f0 int32
	var Q, cY, cZ, c0, c1, z, f1, f2, f3, c2, f4, c3, c4, f5, c5, f6 int32
	var c6, aP, aQ, f7, f8, f9, c7, ga, c8, c9, da, gb, aR, gc, aS, gd int32
	var ge, db, gf, dc, aT, dd, de, gg, q, gh, R, aU, df, aV, gi, aW int32
	var gj, gk, dg, gl, dh, di, dj, dk, gm, gn, gp, dl, gq, dm, aX, dn int32
	var aY, gr, aZ, gs, gt, do, gu, dp, dq, dr, gv, gw, ds, a0, gx, a1 int32
	var gy, a2, gz, gA, gB, dt, A, gC, a3, gD, a4, gE, gF, gG, du, gH int32
	var dv, dw, gI, gJ, gK, gL, dx, a5, gM, gN, gO, dy int32
	var gP, gQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dO, dS, dY, d2, ec, ej, eq, ev, eA, eH, eM, eX, e4, e9, fe
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fj, fp, fv, fD, fJ, fQ, fY, f2, f8, gd, gj, gs, gz, gF
	dz = m.G0
	a6 = 16
	b = dz - a6
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dA&a6 != 0 {
		goto k
	}
	g = 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S != 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = bj + 16
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if g == 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = g
	ad = bk
	I = Y
	ae = dN
o:
	af = I + ae
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(af) < uint32(dX) {
		bw = bs
		ah = af
		bx = ad
		ai = I
		by = ae
		goto p
	}
	ag = af
	bt = ad
	bu = I
q:
	m.StepsLeft = c - 1
	dY = Fn4905(m, b+8, ag, 0)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = bv
	ah = ag
	bx = bt
	ai = bu
	by = d0
p:
	if ai != 0 {
		goto r
	}
s:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = ah
	J = ah + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d1) <= uint32(J) {
		goto t
	}
	bA = bz
u:
	d5 = 40
	*(*uint8)(unsafe.Add(a, uint32(bA+J+15))) = uint8(d5)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = J
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bC == 0 {
		a0 = bB
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = d6 + int32(uint32(d7)>>14)&1
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = bC
	v = 0
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v != bD {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ds != 0 {
		a0 = ds
		goto h
	}
	a2 = 1
x:
	m.StepsLeft = c - 1
	gz = Fn4905(m, b+8, a2, 0)
	a = m.M
	c = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dt = gB
	A = a2
y:
	gC = 41
	*(*uint8)(unsafe.Add(a, uint32(dt+A+15))) = uint8(gC)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = A
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gD&32 == 0 {
		a5 = a3
		goto i
	}
	a4 = A + 2
	gE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(gE) <= uint32(a4) {
		goto z
	}
	dv = a3
	dw = A
A:
	gI = 8250
	*(*uint16)(unsafe.Add(a, uint32(dv+dw)+16)) = uint16(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = a4
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = c - 1
	Fn390(m, b+8, l1, gK-20, 1)
	a = m.M
	c = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dx != 0 {
		a5 = dx
		goto i
	}
	dy = 0
B:
	m.G0 = b + 16
	m.StepsLeft = c
	return dy
k:
	m.StepsLeft = c - 1
	dB = Fn4905(m, b+8, 1, 0)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC == 0 {
		dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
		dE = 38
		*(*uint8)(unsafe.Add(a, uint32(dD+16))) = uint8(dE)
		a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 1
		g = a7
		goto l
	}
a:
	m.StepsLeft = c
	return 0
e:
	if G != 0 {
		goto C
	}
D:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = u
	H = u + 2
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dR) <= uint32(H) {
		goto E
	}
	bo = bm
	bp = u
F:
	dV = 14906
	*(*uint16)(unsafe.Add(a, uint32(bo+bp)+16)) = uint16(dV)
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = H
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = bq
	ad = br + 16
	I = dW
	ae = H
	goto o
f:
	m.StepsLeft = c - 1
	dO = Fn4905(m, b+8, F, 0)
	a = m.M
	c = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ab = bl
	ac = dQ
	u = F
	G = aa
	goto e
j:
	F = Z
	aa = Z
	goto f
m:
	j = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = j + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if dF&4 != 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g == 0 {
		Z = E
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = bi + E
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(X) < uint32(dM) {
		ab = g
		ac = bi
		u = X
		G = E
		goto e
	}
	F = X
	aa = E
	goto f
G:
	if r&3 == 0 {
		k = r
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if dG == 0 {
		goto H
	}
	B = j + 17
	if B&3 == 0 {
		k = B
		goto c
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dH == 0 {
		s = B
		goto d
	}
	C = j + 18
	if C&3 == 0 {
		k = C
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dI == 0 {
		s = C
		goto d
	}
	D = j + 19
	if D&3 == 0 {
		k = D
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dJ == 0 {
		s = D
		goto d
	}
	T = j + 20
	if T&3 != 0 {
		s = T
		goto d
	}
	k = T
c:
	a8 = k - 5
	a9 = k - 4
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = 4
	bb = a8 + ba
	U = a9 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	bd = -2139062144
	if (16843008-bc|bc)&bd == bd {
		a8 = bb
		a9 = U
		goto I
	}
	be = bb
	V = U
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = 1
	bg = be + bf
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dK != 0 {
		be = bg
		V = V + bf
		goto J
	}
	s = bg
d:
	t = s - r
K:
	if g == 0 {
		Z = t
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = bh + t
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dL) <= uint32(W) {
		F = W
		aa = t
		goto f
	}
	ab = g
	ac = bh
	u = W
	G = t
	goto e
H:
	t = 0
	goto K
n:
	ag = Y
	bt = bk
	bu = Y
	goto q
C:
	base.MemoryCopy(m, ab+ac+16, r, G)
	goto D
E:
	m.StepsLeft = c - 1
	dS = Fn4905(m, b+8, H, 0)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = bn
	bp = dU
	goto F
r:
	base.MemoryCopy(m, bw+by+16, bx, ai)
	goto s
t:
	m.StepsLeft = c - 1
	d2 = Fn4905(m, b+8, J, 0)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = d4
	goto u
h:
	gx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = gx + 1
	gy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a1) < uint32(gy) {
		dt = a0
		A = a1
		goto y
	}
	a2 = a1
	goto x
w:
	m.StepsLeft = c - 1
	Fn390(m, b+8, l1, h, 0)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bE&100663296 != 0 {
		goto L
	}
	bG = bE
M:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bG&134217728 != 0 {
		goto N
	}
	if l == 0 {
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bN = l
	bO = eo
P:
	aq = bO + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aq) < uint32(ep) {
		bP = bN
		w = aq
		goto Q
	}
	ar = aq
R:
	m.StepsLeft = c - 1
	eq = Fn4905(m, b+8, ar, 0)
	a = m.M
	c = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = es
	w = ar
Q:
	et = 36
	*(*uint8)(unsafe.Add(a, uint32(bP+w+15))) = uint8(et)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = w
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	f = as + w
	eu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eu) <= uint32(f) {
		goto S
	}
	bT = w
	bU = bQ
T:
	if as != 0 {
		goto U
	}
V:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = f
	if uint32(v) < uint32(d8) {
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if ey&8 != 0 {
		goto b
	}
	e = f + 3
	ez = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ez) <= uint32(e) {
		goto W
	}
	bY = bW
	bZ = f
X:
	b0 = bZ + bY
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(b0)+18)) = uint8(eD)
	eE = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(b0)+16)) = uint16(eE)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eF == 1 {
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = b8
	i = 0
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n) < uint32(b8+eQ*28) {
		goto aa
	}
	if i == 0 {
		goto b
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if eT != 64 {
		goto b
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if eU == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch eV - 1 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	case 5:
		goto ae
	case 6:
		goto af
	case 10:
		goto ag
	}
	m.StepsLeft = c - 1
	q = Fn4570(m, o)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU != 0 {
		goto ah
	}
	aW = R
ai:
	m.StepsLeft = c - 1
	gj = Fn4905(m, b+8, aW, 0)
	a = m.M
	c = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = dg
	di = aW
	dj = gl
aj:
	if R != 0 {
		goto ak
	}
al:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gm)+12)) = di
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if gn&64 != 0 {
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(q)))
	dl = gp - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	if dl != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4827(m, q)
	a = m.M
	c = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
b:
	dm = v + 1
	if uint32(dm) < uint32(bD) {
		goto am
	}
an:
	h = h + 20
	v = dm
	goto v
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto ao
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = ea + 1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ak) < uint32(eb) {
		am = ak
		bF = aj
		goto ap
	}
	al = ak
aq:
	m.StepsLeft = c - 1
	ec = Fn4905(m, b+8, al, 0)
	a = m.M
	c = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = al
	bF = ee
ap:
	ef = 38
	*(*uint8)(unsafe.Add(a, uint32(am+bF+15))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = am
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = eh
	goto M
ao:
	al = 1
	goto aq
N:
	if l == 0 {
		goto ar
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = bH + 3
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(an) < uint32(ei) {
		bJ = l
		ap = an
		bK = bH
		goto as
	}
	ao = an
at:
	m.StepsLeft = c - 1
	ej = Fn4905(m, b+8, ao, 0)
	a = m.M
	c = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	el = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = bI
	ap = ao
	bK = el
as:
	bL = bJ + bK
	em = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(bL)+18)) = uint8(em)
	en = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(bL)+16)) = uint16(en)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = ap
	bN = bM
	bO = ap
	goto P
ar:
	ao = 3
	goto at
O:
	ar = 1
	goto R
S:
	m.StepsLeft = c - 1
	ev = Fn4905(m, b+8, f, 0)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = ex
	bU = bS
	goto T
U:
	bV = 16
	base.MemoryCopy(m, bT+bU+bV, bR+bV, as)
	goto V
W:
	m.StepsLeft = c - 1
	eA = Fn4905(m, b+8, e, 0)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = bX
	bZ = eC
	goto X
Y:
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at != 0 {
		goto au
	}
	aw = f + 12
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eL) <= uint32(aw) {
		goto av
	}
	ax = d
	b6 = e
aw:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aw
	b7 = ax + b6
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint8)(unsafe.Add(a, uint32(b7)+24)) = uint8(eP)
	gP = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = gP
	goto b
au:
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = au + e
	eG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eG) <= uint32(av) {
		goto ax
	}
	b2 = d
	b3 = e
ay:
	if au != 0 {
		goto az
	}
aA:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = av
	goto b
ax:
	m.StepsLeft = c - 1
	eH = Fn4905(m, b+8, av, 0)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	b3 = eJ
	goto ay
az:
	b4 = 16
	base.MemoryCopy(m, b2+b3+b4, at+b4, au)
	goto aA
av:
	m.StepsLeft = c - 1
	eM = Fn4905(m, b+8, aw, 0)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ax = b5
	b6 = eO
	goto aw
aa:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if uint32((eR-63)&255) <= 1 {
		goto aB
	}
	ca = i
aC:
	n = n + 28
	i = ca
	goto Z
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if eS == v+1 {
		goto aD
	}
	b9 = i
aE:
	ca = b9
	goto aC
aD:
	b9 = n
	goto aE
ag:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	if cO != 517 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if fU != 64 {
		goto g
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	if fV != 6 {
		goto g
	}
	fW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	P = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if d != 0 {
		goto aG
	}
	aO = P
aH:
	m.StepsLeft = c - 1
	fY = Fn4905(m, b+8, aO, 0)
	a = m.M
	c = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	Q = aO
	cY = cX
	cZ = f0
aI:
	if P != 0 {
		goto aJ
	}
aK:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = Q
	z = Q + 2
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f1) <= uint32(z) {
		goto aL
	}
	c3 = c1
	c4 = Q
aM:
	f5 = 14906
	*(*uint16)(unsafe.Add(a, uint32(c4+c3)+16)) = uint16(f5)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = z
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aQ = aP + z
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f7) <= uint32(aQ) {
		goto aN
	}
	c8 = c5
	c9 = z
aO:
	if aP != 0 {
		goto aP
	}
aQ:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = aQ
	goto b
af:
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+24))
	if fB == 0 {
		goto aR
	}
	if d == 0 {
		goto aS
	}
	aJ = f + 8
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aJ) < uint32(fI) {
		cK = aJ
		cL = d
		cM = e
		goto aT
	}
	aK = aJ
aU:
	m.StepsLeft = c - 1
	fJ = Fn4905(m, b+8, aK, 0)
	a = m.M
	c = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = aK
	cL = cJ
	cM = fL
aT:
	cN = cL + cM
	fM = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(cN)+20)) = uint8(fM)
	fN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cK
	goto b
ae:
	if d == 0 {
		goto aV
	}
	aE = f + 4
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aE) < uint32(fd) {
		x = aE
		co = d
		goto aW
	}
	aF = aE
aX:
	m.StepsLeft = c - 1
	fe = Fn4905(m, b+8, aF, 0)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aF
	co = fg
aW:
	fh = 39
	*(*uint8)(unsafe.Add(a, uint32(x+co+15))) = uint8(fh)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = x
	cq = 10
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if uint32(cq) <= uint32(cs) {
		goto aY
	}
	K = cs
aZ:
	p = K + x
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fi) <= uint32(p) {
		goto a0
	}
	cu = x
	cv = cp
a1:
	if K != 0 {
		goto a2
	}
a3:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = p
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	if uint32(fn) < 11 {
		goto a4
	}
	L = p + 3
	fo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fo) <= uint32(L) {
		goto a5
	}
	cy = aG
	cz = p
a6:
	cA = cz + cy
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(cA)+18)) = uint8(fs)
	ft = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(cA)+16)) = uint16(ft)
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = L
	cC = L
	cD = cB
a7:
	N = cC + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fu) <= uint32(N) {
		goto a8
	}
	cE = cD
a9:
	fy = 39
	*(*uint8)(unsafe.Add(a, uint32(cE+N+15))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = N
	goto b
ab:
	if d == 0 {
		goto ba
	}
	aC = f + 7
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aC) < uint32(e8) {
		cl = aC
		cm = d
		cn = e
		goto bb
	}
	aD = aC
bc:
	m.StepsLeft = c - 1
	e9 = Fn4905(m, b+8, aD, 0)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = aD
	cm = ck
	cn = fb
bb:
	*(*int32)(unsafe.Add(a, uint32(cm+cn)+16)) = 1819047278
	fc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fc)+12)) = cl
	goto b
ad:
	if d == 0 {
		goto bd
	}
	aA = f + 7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aA) < uint32(e3) {
		ch = aA
		ci = d
		cj = e
		goto be
	}
	aB = aA
bf:
	m.StepsLeft = c - 1
	e4 = Fn4905(m, b+8, aB, 0)
	a = m.M
	c = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = aB
	ci = cg
	cj = e6
be:
	*(*int32)(unsafe.Add(a, uint32(ci+cj)+16)) = 1702195828
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ch
	goto b
ac:
	if d == 0 {
		goto bg
	}
	ay = f + 8
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) < uint32(eW) {
		cc = ay
		cd = d
		ce = e
		goto bh
	}
	az = ay
bi:
	m.StepsLeft = c - 1
	eX = Fn4905(m, b+8, az, 0)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = az
	cd = cb
	ce = eZ
bh:
	cf = cd + ce
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(cf)+20)) = uint8(e0)
	e1 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = cc
	goto b
bg:
	az = 5
	goto bi
bd:
	aB = 4
	goto bf
ba:
	aD = 4
	goto bc
aV:
	aF = 1
	goto aX
aY:
	K = cq
	goto aZ
a0:
	m.StepsLeft = c - 1
	fj = Fn4905(m, b+8, p, 0)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = fl
	cv = ct
	goto a1
a2:
	cw = 16
	base.MemoryCopy(m, cu+cv+cw, cr+cw, K)
	goto a3
a4:
	cC = p
	cD = aG
	goto a7
a5:
	m.StepsLeft = c - 1
	fp = Fn4905(m, b+8, L, 0)
	a = m.M
	c = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = fr
	goto a6
a8:
	m.StepsLeft = c - 1
	fv = Fn4905(m, b+8, N, 0)
	a = m.M
	c = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cE = fx
	goto a9
aR:
	if d == 0 {
		goto bj
	}
	aH = f + 5
	fC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aH) < uint32(fC) {
		cG = aH
		cH = d
		cI = e
		goto bk
	}
	aI = aH
bl:
	m.StepsLeft = c - 1
	fD = Fn4905(m, b+8, aI, 0)
	a = m.M
	c = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = aI
	cH = cF
	cI = fF
bk:
	fG = 23899
	*(*uint16)(unsafe.Add(a, uint32(cH+cI)+16)) = uint16(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = cG
	goto b
bj:
	aI = 2
	goto bl
aS:
	aK = 5
	goto aU
g:
	if d == 0 {
		goto bm
	}
	aR = f + 15
	gc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aR) < uint32(gc) {
		dc = aR
		aT = d
		dd = e
		goto bn
	}
	aS = aR
bo:
	m.StepsLeft = c - 1
	gd = Fn4905(m, b+8, aS, 0)
	a = m.M
	c = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(db)+12))
	dc = aS
	aT = db
	dd = gf
bn:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dc
	de = aT + dd
	gg = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(de)+24)) = gg
	gQ = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(de)+16)) = gQ
	goto b
aF:
	if cO != 65 {
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	O = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if d != 0 {
		goto bp
	}
	aM = O
bq:
	m.StepsLeft = c - 1
	fQ = Fn4905(m, b+8, aM, 0)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = aM
	cS = cQ
	cT = fS
br:
	if O != 0 {
		goto bs
	}
bt:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fT)+12)) = cR
	goto b
bp:
	aL = O + e
	fP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) < uint32(fP) {
		cR = aL
		cS = d
		cT = e
		goto br
	}
	aM = aL
	goto bq
bs:
	cU = 16
	base.MemoryCopy(m, cS+cT+cU, cP+cU, O)
	goto bt
aG:
	aN = P + e
	fX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aN) < uint32(fX) {
		Q = aN
		cY = d
		cZ = e
		goto aI
	}
	aO = aN
	goto aH
aJ:
	c0 = 16
	base.MemoryCopy(m, cY+cZ+c0, cW+c0, P)
	goto aK
aL:
	m.StepsLeft = c - 1
	f2 = Fn4905(m, b+8, z, 0)
	a = m.M
	c = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = c2
	c4 = f4
	goto aM
aN:
	m.StepsLeft = c - 1
	f8 = Fn4905(m, b+8, aQ, 0)
	a = m.M
	c = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = c7
	c9 = ga
	goto aO
aP:
	da = 16
	base.MemoryCopy(m, c8+c9+da, c6+da, aP)
	goto aQ
bm:
	aS = 12
	goto bo
ah:
	df = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = df + R
	gi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aV) < uint32(gi) {
		dh = aU
		di = aV
		dj = df
		goto aj
	}
	aW = aV
	goto ai
ak:
	dk = 16
	base.MemoryCopy(m, dh+dj+dk, q+dk, R)
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aX == 0 {
		goto bu
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = dn + 2
	gr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aY) < uint32(gr) {
		dp = aX
		dq = aY
		dr = dn
		goto bv
	}
	aZ = aY
bw:
	m.StepsLeft = c - 1
	gs = Fn4905(m, b+8, aZ, 0)
	a = m.M
	c = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(do)+12))
	dp = do
	dq = aZ
	dr = gu
bv:
	gv = 8236
	*(*uint16)(unsafe.Add(a, uint32(dp+dr)+16)) = uint16(gv)
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gw)+12)) = dq
	goto an
bu:
	aZ = 2
	goto bw
i:
	gM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(a5+gM)+16)) = uint8(gN)
	gO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dy = gO
	goto B
z:
	m.StepsLeft = c - 1
	gF = Fn4905(m, b+8, a4, 0)
	a = m.M
	c = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = du
	dw = gH
	goto A
}
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, eA, c, bW, x, eB, eC, i, y, e, ah, eD, eE, bX, bY, bZ int32
	var b0, eF, d, ai, eG, aj, eH, ak, eI, eJ, eK, al, b1, eL, am, b2 int32
	var z, an, b3, b4, eM, ao, eN, eO, A, b5, ap, b6, b7, eP, aq, ar int32
	var b8, B, eQ, eR, eS, b9, eT, ca, cb, cc, C, eU, eV, eW, eX, cd int32
	var eY, eZ, e0, l, as, ce, e1, cf, at, cg, D, E, e2, ch, e3, e4 int32
	var ci, au, cj, av, F, e5, e6, aw, ck, ax, e7, ay, e8, e9, cl, fa int32
	var az, cm, cn, co, cp, fb, n, aA, cq, fc, cr, aB, cs, G, H, fd int32
	var ct, fe, ff, cu, aC, cv, aD, I, fg, fh, fi, o, cw, J, aE, cx int32
	var aF, fj, aG, fk, fl, cy, fm, aH, cz, cA, cB, cC, K, fn, fo, fp int32
	var fq, cD, fr, aI, cE, L, aJ, cF, cG, fs, aK, ft, fu, N, cH, aL int32
	var cI, cJ, fv, aM, aN, cK, p, fw, fx, fy, cL, fz, cM, cN, cO, aO int32
	var fA, fB, fC, cP, fD, cQ, cR, cS, fE, fF, fG, aP, cT, aQ, fH, aR int32
	var fI, fJ, cU, fK, aS, cV, cW, aT, aU, aV, fL, f, cX, fM, fN, aW int32
	var aX, fO, cY, aY, cZ, O, P, fP, c0, fQ, fR, c1, aZ, c2, a0, Q int32
	var fS, fT, a1, c3, a2, fU, a3, fV, fW, c4, fX, a4, c5, c6, c7, fY int32
	var q, r, fZ, R, f0, S, f1, T, f2, a5, j, c8, c9, da, db, a6 int32
	var dc, dd, de, a7, df, dg, f3, s, t, a8, dh, a9, f4, ba, f5, f6 int32
	var di, f7, dj, dk, dl, f8, dm, dn, f9, g, do, ga, gb, bb, bc, gc int32
	var dp, bd, dq, U, V, gd, dr, ge, gf, ds, be, dt, bf, W, gg, gh int32
	var gi, gj, bg, du, bh, gk, bi, gl, gm, dv, gn, bj, dw, dx, dy, gp int32
	var dz, X, bk, dA, bl, gq, bm, gr, gs, dB, gt, dC, dD, dE, dF, gu int32
	var dG, dH, gv, h, dI, gw, gx, bn, bo, gy, dJ, bp, dK, Y, Z, gz int32
	var dL, gA, gB, dM, bq, dN, br, aa, gC, gD, gE, gF, bs, dO, bt, gG int32
	var bu, gH, gI, dP, gJ, dQ, bv, dR, dS, gK, dT, ab, bw, dU, bx, gL int32
	var by, gM, gN, dV, gO, dW, dX, dY, dZ, gP, bz, bA, bB, gQ, d0, d1 int32
	var bC, gR, bD, gS, gT, gU, bE, d2, gV, gW, gX, u, bF, d3, gY, d4 int32
	var bG, d5, ac, ad, gZ, d6, g0, g1, d7, bH, d8, bI, bJ, g2, bK, d9 int32
	var bL, g3, bM, g4, g5, ea, g6, eb, ec, ed, g7, g8, bN, k, g9, bO int32
	var ha, bP, hb, hc, hd, ee, v, he, ef, eg, eh, bQ, ae, ei, ej, hf int32
	var bR, hg, hh, ek, af, bS, el, em, hi, bT, bU, w, hj, hk, hl, en int32
	var hm, eo, ep, eq, ag, hn, ho, hp, er, hq, es, et, eu, hr, hs, ev int32
	var ht, ew, ex, hu, ey, hv, ez int32
	var hw, hx, hy, hz, hA, hB, hC, hD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eI, eR, eV, e8, fk, fo, fx, fB, fI, fM, fV, f5, ga, gl, gr, gw
	_, _, _, _, _, _, _ = gH, gM, gS, g4, hb, hk, ho
	bV = 0
	eA = m.G0
	c = eA - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	bW = c + 78
	x = c + 79
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = eC
	y = bV
	e = bV
	ah = eB
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah != 0 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l1 != 0 {
		goto A
	}
	if k == 0 {
		goto B
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ew = k
	ex = ht
C:
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(ew+ex)+16)) = uint8(hu)
	ey = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ey != 0 {
		ez = ey
		goto D
	}
B:
	hv = *(*int32)(unsafe.Add(a, _consts[27]))
	ez = hv
D:
	m.G0 = c + 80
	m.StepsLeft = b
	return ez
z:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if eD&4 != 0 {
		goto E
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bX = eE
	bY = y
	bZ = i + 24
F:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if b0 != 7 {
		goto G
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ai != 0 {
		goto H
	}
	ak = 1
I:
	m.StepsLeft = b - 1
	eI = Fn4905(m, c+40, ak, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	al = ak
	b1 = eK
J:
	eL = 35
	*(*uint8)(unsafe.Add(a, uint32(al+b1+15))) = uint8(eL)
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = al
	if e < 0 {
		goto K
	}
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(eO)
	A = e
	b5 = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = b5 - 1
	b6 = 10
	b7 = base.I32_div_u_s(A, b6)
	eP = A - b7*b6 | 48
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(eP)
	if 9 < uint32(A) {
		A = b7
		b5 = ap
		goto L
	}
	aq = ap
M:
	ar = x - aq
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = ar + b8
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(eQ) <= uint32(B) {
		goto N
	}
	ca = b8
	cb = am
O:
	if ar != 0 {
		goto P
	}
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = B
	C = B + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(eU) <= uint32(C) {
		goto R
	}
	cd = cc
S:
	eY = 32
	*(*uint8)(unsafe.Add(a, uint32(cd+C+15))) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = C
	e0 = *(*int32)(unsafe.Add(a, _consts[28]))
	l = *(*int32)(unsafe.Add(a, uint32(e0)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(as+(ce|e1)<<2)))
	if cf == -1 {
		goto d
	}
	at = cf + as
	cg = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if cg == l {
		av = at
		goto e
	}
	D = at
	E = cg
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(e2 != ce) != 0 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ch != e3 {
		goto f
	}
	m.StepsLeft = b - 1
	e4 = Fn6380(m, E+16, l+16, ch)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		av = D
		goto e
	}
f:
	ci = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ci == -1 {
		goto d
	}
	au = ci + as
	cj = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if cj != l {
		D = au
		E = cj
		goto T
	}
	av = au
e:
	F = av
U:
	if F != 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aP == 0 {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aQ = cT + 21
	fH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aQ) < uint32(fH) {
		aS = aP
		cV = aQ
		cW = cT
		goto X
	}
	aR = aQ
Y:
	m.StepsLeft = b - 1
	fI = Fn4905(m, c+40, aR, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fK = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aS = cU
	cV = aR
	cW = fK
X:
	aT = aS + cW
	hy = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(aT)+29)) = hy
	hz = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = hz
	hA = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = hA
	aU = aS
	aV = cV
g:
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	fL = *(*int32)(unsafe.Add(a, _consts[28]))
	f = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cX == 0 {
		goto Z
	}
	aW = cX
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aX+(fO|aW)<<2)))
	if cY == -1 {
		goto h
	}
	aY = cY + aX
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if cZ == f {
		a0 = aY
		goto i
	}
	O = aY
	P = cZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(P == 0)|base.B2i32(fP != aW) != 0 {
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c0 != fQ {
		goto j
	}
	m.StepsLeft = b - 1
	fR = Fn6380(m, P+16, f+16, c0)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		a0 = O
		goto i
	}
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if c1 == -1 {
		goto h
	}
	aZ = c1 + aX
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if c2 != f {
		O = aZ
		P = c2
		goto ab
	}
	a0 = aZ
i:
	Q = a0
ac:
	if Q != 0 {
		goto ad
	}
ae:
	f9 = *(*int32)(unsafe.Add(a, _consts[28]))
	g = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if do == 0 {
		goto af
	}
	bb = do
ag:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bc+(gc|bb)<<2)))
	if dp == -1 {
		goto k
	}
	bd = dp + bc
	dq = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if dq == g {
		bf = bd
		goto l
	}
	U = bd
	V = dq
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if base.B2i32(V == 0)|base.B2i32(gd != bb) != 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dr != ge {
		goto m
	}
	m.StepsLeft = b - 1
	gf = Fn6380(m, V+16, g+16, dr)
	a = m.M
	b = m.StepsLeft
	if gf == 0 {
		bf = U
		goto l
	}
m:
	ds = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ds == -1 {
		goto k
	}
	be = ds + bc
	dt = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if dt != g {
		U = be
		V = dt
		goto ah
	}
	bf = be
l:
	W = bf
ai:
	if W != 0 {
		goto aj
	}
ak:
	gv = *(*int32)(unsafe.Add(a, _consts[28]))
	h = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dI == 0 {
		goto al
	}
	bn = dI
am:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bo+(gy|bn)<<2)))
	if dJ == -1 {
		goto n
	}
	bp = dJ + bo
	dK = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if dK == h {
		br = bp
		goto o
	}
	Y = bp
	Z = dK
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if base.B2i32(Z == 0)|base.B2i32(gz != bn) != 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dL != gA {
		goto p
	}
	m.StepsLeft = b - 1
	gB = Fn6380(m, Z+16, h+16, dL)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		br = Y
		goto o
	}
p:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dM == -1 {
		goto n
	}
	bq = dM + bo
	dN = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if dN != h {
		Y = bq
		Z = dN
		goto an
	}
	br = bq
o:
	aa = br
ao:
	if aa != 0 {
		goto ap
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bB == 0 {
		goto aq
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	d0 = gQ
	d1 = bB
ar:
	bC = d0 + 1
	gR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bC) < uint32(gR) {
		bE = bC
		d2 = d1
		goto as
	}
	bD = bC
at:
	m.StepsLeft = b - 1
	gS = Fn4905(m, c+40, bD, 0)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = bD
	d2 = gU
as:
	gV = 40
	*(*uint8)(unsafe.Add(a, uint32(bE+d2+15))) = uint8(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = bE
	gX = *(*int32)(unsafe.Add(a, _consts[28]))
	u = *(*int32)(unsafe.Add(a, uint32(gX)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF+(d3|gY)<<2)))
	if d4 == -1 {
		goto q
	}
	bG = d4 + bF
	d5 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if d5 == u {
		bI = bG
		goto r
	}
	ac = bG
	ad = d5
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if base.B2i32(ad == 0)|base.B2i32(gZ != d3) != 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d6 != g0 {
		goto s
	}
	m.StepsLeft = b - 1
	g1 = Fn6380(m, ad+16, u+16, d6)
	a = m.M
	b = m.StepsLeft
	if g1 == 0 {
		bI = ac
		goto r
	}
s:
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if d7 == -1 {
		goto q
	}
	bH = d7 + bF
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if d8 != u {
		ac = bH
		ad = d8
		goto au
	}
	bI = bH
r:
	bJ = bI
av:
	if bJ != 0 {
		goto aw
	}
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bK == 0 {
		goto ay
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = d9 + 2
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bL) < uint32(g3) {
		eb = bK
		ec = bL
		ed = d9
		goto az
	}
	bM = bL
aA:
	m.StepsLeft = b - 1
	g4 = Fn4905(m, c+40, bM, 0)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g6 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = ea
	ec = bM
	ed = g6
az:
	g7 = 2601
	*(*uint16)(unsafe.Add(a, uint32(eb+ed)+16)) = uint16(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(g8)+12)) = ec
	bN = e + 1
t:
	i = bZ
	y = bY
	e = bN
	ah = ah - 1
	goto y
E:
	bX = y
	bY = y + 1
	bZ = i + 16
	goto F
G:
	if b0 == 0 {
		bN = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8397940, c)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF == 0 {
		bN = e
		goto t
	}
a:
	m.StepsLeft = b
	return 0
H:
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eG + 1
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aj) < uint32(eH) {
		al = aj
		b1 = ai
		goto J
	}
	ak = aj
	goto I
K:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(b2)
	z = b2 - e
	an = bW
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 10
	b4 = base.I32_div_u_s(z, b3)
	eM = z - b4*b3 | 48
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(eM)
	ao = an - 1
	if 9 < uint32(z) {
		z = b4
		an = ao
		goto aB
	}
	eN = 45
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(eN)
	aq = ao
	goto M
N:
	m.StepsLeft = b - 1
	eR = Fn4905(m, c+40, B, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eT = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = eT
	cb = b9
	goto O
P:
	base.MemoryCopy(m, ca+cb+16, aq, ar)
	goto Q
R:
	m.StepsLeft = b - 1
	eV = Fn4905(m, c+40, C, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cd = eX
	goto S
d:
	F = 0
	goto U
V:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if e5 != 6 {
		goto aC
	}
	cp = 0
	fb = *(*int32)(unsafe.Add(a, _consts[28]))
	n = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aA+(cq|fc)<<2)))
	if cr == -1 {
		goto u
	}
	aB = cr + aA
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if cs == n {
		aD = aB
		goto v
	}
	G = aB
	H = cs
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if base.B2i32(H == 0)|base.B2i32(fd != cq) != 0 {
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ct != fe {
		goto w
	}
	m.StepsLeft = b - 1
	ff = Fn6380(m, H+16, n+16, ct)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		aD = G
		goto v
	}
w:
	cu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cu == -1 {
		goto u
	}
	aC = cu + aA
	cv = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if cv != n {
		G = aC
		H = cv
		goto aD
	}
	aD = aC
v:
	I = aD
aE:
	if I == 0 {
		o = cp
		goto x
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if fg == 4 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8404083, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	o = cp
x:
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	J = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aE != 0 {
		goto aG
	}
	aG = J
aH:
	m.StepsLeft = b - 1
	fk = Fn4905(m, c+40, aG, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aH = aG
	cz = cy
	cA = fm
aI:
	if J != 0 {
		goto aJ
	}
aK:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = aH
	K = aH + 1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(fn) <= uint32(K) {
		goto aL
	}
	cD = cC
aM:
	fr = 40
	*(*uint8)(unsafe.Add(a, uint32(cD+K+15))) = uint8(fr)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = K
	if o < 0 {
		goto aN
	}
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(fu)
	N = o
	cH = x
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = cH - 1
	cI = 10
	cJ = base.I32_div_u_s(N, cI)
	fv = N - cJ*cI | 48
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(fv)
	if 9 < uint32(N) {
		N = cJ
		cH = aL
		goto aO
	}
	aM = aL
aP:
	aN = x - aM
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	p = aN + cK
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(fw) <= uint32(p) {
		goto aQ
	}
	cM = cK
	cN = aI
aR:
	if aN != 0 {
		goto aS
	}
aT:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = p
	aO = p + 3
	fA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(fA) <= uint32(aO) {
		goto aU
	}
	cQ = cO
	cR = p
aV:
	cS = cQ + cR
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(cS)+18)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(cS)+16)) = uint16(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = fG
	aV = aO
	goto g
aC:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8471663, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw == 0 {
		goto aW
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = ck + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ax) < uint32(e7) {
		az = aw
		cm = ax
		cn = ck
		goto aX
	}
	ay = ax
aY:
	m.StepsLeft = b - 1
	e8 = Fn4905(m, c+40, ay, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fa = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	az = cl
	cm = ay
	cn = fa
aX:
	co = az + cn
	hw = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(co)+24)) = hw
	hx = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(co)+16)) = hx
	aU = az
	aV = cm
	goto g
aW:
	ay = 16
	goto aY
u:
	I = 0
	goto aE
aF:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	o = fh
	goto x
aG:
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = cx + J
	fj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aF) < uint32(fj) {
		aH = aF
		cz = aE
		cA = cx
		goto aI
	}
	aG = aF
	goto aH
aJ:
	cB = 16
	base.MemoryCopy(m, cz+cA+cB, cw+cB, J)
	goto aK
aL:
	m.StepsLeft = b - 1
	fo = Fn4905(m, c+40, K, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cD = fq
	goto aM
aN:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cE)
	L = cE - o
	aJ = bW
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 10
	cG = base.I32_div_u_s(L, cF)
	fs = L - cG*cF | 48
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fs)
	aK = aJ - 1
	if 9 < uint32(L) {
		L = cG
		aJ = aK
		goto aZ
	}
	ft = 45
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ft)
	aM = aK
	goto aP
aQ:
	m.StepsLeft = b - 1
	fx = Fn4905(m, c+40, p, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fz = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = fz
	cN = cL
	goto aR
aS:
	base.MemoryCopy(m, cM+cN+16, aM, aN)
	goto aT
aU:
	m.StepsLeft = b - 1
	fB = Fn4905(m, c+40, aO, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = cP
	cR = fD
	goto aV
W:
	aR = 21
	goto Y
Z:
	m.StepsLeft = b - 1
	fM = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	fN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = fN
	goto aa
h:
	Q = 0
	goto ac
ad:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if fS != 6 {
		goto a0
	}
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = q + 16
	if r&3 == 0 {
		j = r
		goto b
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if fZ == 0 {
		goto a1
	}
	R = q + 17
	if R&3 == 0 {
		j = R
		goto b
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if f0 == 0 {
		s = R
		goto c
	}
	S = q + 18
	if S&3 == 0 {
		j = S
		goto b
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if f1 == 0 {
		s = S
		goto c
	}
	T = q + 19
	if T&3 == 0 {
		j = T
		goto b
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if f2 == 0 {
		s = T
		goto c
	}
	a5 = q + 20
	if a5&3 != 0 {
		s = a5
		goto c
	}
	j = a5
b:
	c8 = j - 5
	c9 = j - 4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 4
	db = c8 + da
	a6 = c9 + da
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	dd = -2139062144
	if (16843008-dc|dc)&dd == dd {
		c8 = db
		c9 = a6
		goto a2
	}
	de = db
	a7 = a6
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 1
	dg = de + df
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if f3 != 0 {
		de = dg
		a7 = a7 + df
		goto a3
	}
	s = dg
c:
	t = s - r
a4:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a8 != 0 {
		goto a5
	}
	ba = t
a6:
	m.StepsLeft = b - 1
	f5 = Fn4905(m, c+40, ba, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f7 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = ba
	dk = di
	dl = f7
a7:
	if t != 0 {
		goto a8
	}
a9:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = f8
	dn = dj
ba:
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = dn
	goto ae
a0:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8471631, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a1 == 0 {
		goto bb
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = c3 + 9
	fU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(a2) < uint32(fU) {
		a4 = a1
		c5 = a2
		c6 = c3
		goto bc
	}
	a3 = a2
bd:
	m.StepsLeft = b - 1
	fV = Fn4905(m, c+40, a3, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a4 = c4
	c5 = a3
	c6 = fX
bc:
	c7 = a4 + c6
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(c7)+24)) = uint8(fY)
	hB = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c7)+16)) = hB
	dm = a4
	dn = c5
	goto ba
bb:
	a3 = 9
	goto bd
a1:
	t = 0
	goto a4
a5:
	dh = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = dh + t
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(a9) < uint32(f4) {
		dj = a9
		dk = a8
		dl = dh
		goto a7
	}
	ba = a9
	goto a6
a8:
	base.MemoryCopy(m, dk+dl+16, r, t)
	goto a9
af:
	m.StepsLeft = b - 1
	ga = Fn4386(m, g)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = gb
	goto ag
k:
	W = 0
	goto ai
aj:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if gg != 6 {
		goto be
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bk != 0 {
		goto bf
	}
	bm = X
bg:
	m.StepsLeft = b - 1
	gr = Fn4905(m, c+40, bm, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gt = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	dC = bm
	dD = dB
	dE = gt
bh:
	if X != 0 {
		goto bi
	}
bj:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dG = gu
	dH = dC
bk:
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = dH
	goto ak
be:
	gh = *(*int32)(unsafe.Add(a, _consts[28]))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gi
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8471689, c+32)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bg == 0 {
		goto bl
	}
	du = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = du + 9
	gk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bh) < uint32(gk) {
		bj = bg
		dw = bh
		dx = du
		goto bm
	}
	bi = bh
bn:
	m.StepsLeft = b - 1
	gl = Fn4905(m, c+40, bi, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gn = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bj = dv
	dw = bi
	dx = gn
bm:
	dy = bj + dx
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(dy)+24)) = uint8(gp)
	hC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(dy)+16)) = hC
	dG = bj
	dH = dw
	goto bk
bl:
	bi = 9
	goto bn
bf:
	dA = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bl = dA + X
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bl) < uint32(gq) {
		dC = bl
		dD = bk
		dE = dA
		goto bh
	}
	bm = bl
	goto bg
bi:
	dF = 16
	base.MemoryCopy(m, dD+dE+dF, dz+dF, X)
	goto bj
al:
	m.StepsLeft = b - 1
	gw = Fn4386(m, h)
	a = m.M
	b = m.StepsLeft
	gx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = gx
	goto am
n:
	aa = 0
	goto ao
ap:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if gC != 6 {
		goto bo
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bw != 0 {
		goto bp
	}
	by = ab
bq:
	m.StepsLeft = b - 1
	gM = Fn4905(m, c+40, by, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = by
	dX = dV
	dY = gO
br:
	if ab != 0 {
		goto bs
	}
bt:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = dW
	bA = gP
bu:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = bz
	d0 = bz
	d1 = bA
	goto ar
bo:
	gD = *(*int32)(unsafe.Add(a, _consts[28]))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gE
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8471689, c+16)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bs == 0 {
		goto bv
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = dO + 9
	gG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bt) < uint32(gG) {
		dQ = bt
		bv = bs
		dR = dO
		goto bw
	}
	bu = bt
bx:
	m.StepsLeft = b - 1
	gH = Fn4905(m, c+40, bu, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = bu
	bv = dP
	dR = gJ
bw:
	dS = bv + dR
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(dS)+24)) = uint8(gK)
	hD = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(dS)+16)) = hD
	bz = dQ
	bA = bv
	goto bu
bv:
	bu = 9
	goto bx
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = dU + ab
	gL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bx) < uint32(gL) {
		dW = bx
		dX = bw
		dY = dU
		goto br
	}
	by = bx
	goto bq
bs:
	dZ = 16
	base.MemoryCopy(m, dX+dY+dZ, dT+dZ, ab)
	goto bt
aq:
	bD = 1
	goto at
q:
	bJ = 0
	goto av
aw:
	m.StepsLeft = b - 1
	Fn511(m, bJ, c+40)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto ax
ay:
	bM = 2
	goto aA
A:
	if k == 0 {
		goto by
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = g9 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(bO) < uint32(ha) {
		ee = k
		v = bO
		goto bz
	}
	bP = bO
bA:
	m.StepsLeft = b - 1
	hb = Fn4905(m, c+40, bP, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ee = hd
	v = bP
bz:
	he = 35
	*(*uint8)(unsafe.Add(a, uint32(ee+v+15))) = uint8(he)
	ef = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = v
	eg = c + 79
	if e < 0 {
		goto bB
	}
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(hh)
	ek = eg
	af = e
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = ek - 1
	el = 10
	em = base.I32_div_u_s(af, el)
	hi = af - em*el | 48
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(hi)
	if 9 < uint32(af) {
		ek = bS
		af = em
		goto bC
	}
	bT = bS
bD:
	bU = eg - bT
	w = bU + v
	hj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(hj) <= uint32(w) {
		goto bE
	}
	eo = ef
	ep = v
bF:
	if bU != 0 {
		goto bG
	}
bH:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = w
	ag = w + 7
	hn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(hn) <= uint32(ag) {
		goto bI
	}
	es = eq
	et = w
bJ:
	eu = es + et
	hr = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(eu)+19)) = hr
	hs = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(eu)+16)) = hs
	ev = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = ag
	ew = ev
	ex = ag
	goto C
by:
	bP = 1
	goto bA
bB:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(eh)
	bQ = c + 78
	ae = eh - e
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 10
	ej = base.I32_div_u_s(ae, ei)
	hf = ae - ej*ei | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(hf)
	bR = bQ - 1
	if 9 < uint32(ae) {
		bQ = bR
		ae = ej
		goto bK
	}
	hg = 45
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(hg)
	bT = bR
	goto bD
bE:
	m.StepsLeft = b - 1
	hk = Fn4905(m, c+40, w, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(en)+12))
	eo = en
	ep = hm
	goto bF
bG:
	base.MemoryCopy(m, eo+ep+16, bT, bU)
	goto bH
bI:
	m.StepsLeft = b - 1
	ho = Fn4905(m, c+40, ag, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hq = *(*int32)(unsafe.Add(a, uint32(er)+12))
	es = er
	et = hq
	goto bJ
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cP, n, aU, au, F, r, x, y, G, H, aV, cQ, cR, aW, cS int32
	var P, Q, R, S, T, U, I, cT, aX, ac, J, cU, aY, aZ, av, a0 int32
	var cV, a1, cW, a2, cX, cY, ad, a3, g, k, h, l, cZ, aw, c0, ae int32
	var af, a4, a5, a6, ax, i, c1, z, a7, K, c2, c3, c, a8, o, d int32
	var a9, L, e, A, V, ba, f, bb, ag, c4, W, c5, c6, c7, c8, c9 int32
	var q, j, bc, da, db, dc, dd, de, bd, be, df, dg, dh, bf, di, dj int32
	var bg, bh, bi, dk, bj, dl, bk, dm, bl, dn, bm, bn, do, bo, u, dp int32
	var X, dq, ah, dr, ai, ds, aj, dt, ay, N, bp, bq, br, bs, az, bt int32
	var bu, bv, aA, bw, bx, du, Y, by, dv, bz, bA, aB, dw, aC, B, dx int32
	var ak, dy, al, dz, am, dA, an, dB, aD, O, bB, bC, bD, bE, aE, bF int32
	var bG, bH, aF, bI, bJ, dC, Z, bK, bL, bM, dD, bN, bO, bP, dE, bQ int32
	var bR, dF, bS, dG, dH, bT, dI, bU, bV, bW, bX, bY, aG, bZ, b0, b1 int32
	var aH, dJ, aa, ab, b2, dK, dL, b3, dM, dN, dO, dP, dQ, dR, b4, b5 int32
	var b6, b7, b8, b9, ca, v, dS, dT, ao, dU, cb, cc, aI, aJ, cd, ce int32
	var dV, dW, cf, ap, cg, aq, ch, dX, dY, ci, cj, C, dZ, d0, d1, ck int32
	var cl, d2, cm, aK, d3, d4, d5, d6, cn, ar, co, d7, d8, cp, d9, D int32
	var ea, eb, cq, cr, aL, aM, cs, ct, ec, ed, cu, as, cv, at, cw, ee int32
	var cx, cy, aN, ef, aO, cz, eg, eh, cA, ei, aP, ej, ek, cB, cC, el int32
	var cD, em, en, cE, eo, cF, ep, eq, cG, cH, er, es, cI, s, cJ, cK int32
	var p, et, w, eu, ev, ew, ex, ey, ez, eA, eB, eC, aQ, eD, aR, cL int32
	var cM, aS, eE, cN, eF, eG, t int32
	var aT, eH, cO float64
	_, _ = d7, er
	E = 0
	cP = m.G0
	n = cP - 80
	m.G0 = n
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	au = l1
	F = E
	r = E
	x = E
	y = E
	G = E
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch H - 90 {
	case 0, 7, 8, 10, 12, 14, 18, 20, 21, 22, 24, 25, 32:
		goto M
	case 1, 2, 3, 4, 5, 6, 9, 11, 13, 15, 16, 17, 19, 23, 26, 27, 28, 29, 30, 31, 33:
		goto n
	case 34:
		goto N
	default:
	}
	aV = H - 65
	if base.B2i32(18 < uint32(aV))|base.B2i32(int32(1)<<(uint(aV)%32)&313509 == 0) != 0 {
		goto O
	}
M:
	P = F
	Q = r + 1
	R = x
	S = y
	T = G
h:
	au = au + 1
	F = P
	r = Q
	x = R
	y = S
	G = T
	goto L
d:
	m.G0 = n + 80
	m.StepsLeft = b
	return t
P:
	m.StepsLeft = b - 1
	Fn695(m, 8501756)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	U = -1
	if G != 0 {
		goto R
	}
	I = r
S:
	cT = base.B2i32(uint32(l0) < uint32(I))
	aX = y & 1
	if aX != 0 {
		goto T
	}
	ac = r
U:
	if base.B2i32(cT == 0)&base.B2i32(uint32(l0) <= uint32(ac)) == 0 {
		goto V
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if uint32(l0) <= uint32(cY) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn695(m, 8470508)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto Q
Y:
	if y&1 != 0 {
		goto P
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+27)))
	if cR&8 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn6507(m, 8415222)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	t = -1
	goto d
n:
	m.StepsLeft = b - 1
	Fn695(m, 8418649)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	switch H - 42 {
	case 0, 1:
		goto Y
	case 2, 3, 4:
		goto n
	case 5:
		P = F
		Q = r
		R = x
		S = y
		T = G
		goto h
	default:
	}
	if H == 33 {
		P = F
		Q = r
		R = x
		S = y
		T = G
		goto h
	}
	if H == 0 {
		goto X
	}
	goto n
N:
	P = r
	Q = r
	R = x
	S = y
	T = 1
	goto h
a:
	m.StepsLeft = b
	return 0
Z:
	aW = r + base.B2i32(H == 43)
	P = F
	Q = aW
	R = aW
	S = 1
	T = G
	goto h
R:
	I = F
	goto S
T:
	ac = -1
	goto U
V:
	if l3&2 != 0 {
		t = U
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if uint32(l0) < uint32(I) {
		goto aa
	}
	aY = 8399299
ab:
	if ac == I {
		goto ac
	}
	aZ = aY
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aZ
	if uint32(l0) < uint32(I) {
		goto ae
	}
	av = ac
af:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = av
	if av == 1 {
		goto ag
	}
	a0 = 8432874
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a0
	m.StepsLeft = b - 1
	Fn4374(m, 8457872, n)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if a1&64 != 0 {
		t = U
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = cW - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		t = U
		goto d
	}
	if a1&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4827(m, J)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	t = U
	goto d
aa:
	aY = 8401762
	goto ab
ac:
	aZ = 8391812
	goto ad
ae:
	av = I
	goto af
ag:
	a0 = 8593637
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6405(m, J)
	a = m.M
	b = m.StepsLeft
	t = U
	goto d
W:
	if aX != 0 {
		goto aj
	}
	ad = x
ak:
	a3 = 0
	g = l0
	k = l1
	h = a3
	l = E
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		t = a3
		goto d
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aw = k + base.B2i32(cZ == 124)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c0&254 == 42 {
		goto al
	}
	ax = aw
	i = l
am:
	c1 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	a7 = c1 + h<<4
	K = a7 + 48
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+56))))
	if c2 == 10 {
		goto an
	}
	c = K
ao:
	a8 = 1
	o = g - a8
	d = h + a8
	a9 = 0
	L = ax
	e = a9
	A = K
	V = a9
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	f = L + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bb == 33 {
		L = f
		e = ba
		goto g
	}
	if bb == 47 {
		goto ap
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	switch z - 97 {
	case 0:
		goto u
	case 1:
		goto aq
	case 2, 4, 6, 8, 9, 10, 12, 16, 19, 20, 21, 22, 23, 24:
		goto i
	case 3:
		goto ar
	case 5:
		goto v
	case 7:
		goto w
	case 11:
		goto as
	case 13:
		goto at
	case 14:
		goto au
	case 15:
		goto av
	case 17:
		goto aw
	case 18:
		goto ax
	case 25:
		goto ay
	default:
	}
	switch z - 65 {
	case 0:
		goto u
	case 1, 3, 4, 6:
		goto i
	case 2:
		goto az
	case 5:
		goto v
	case 7:
		goto w
	default:
	}
	switch z - 80 {
	case 0:
		goto aA
	case 1, 2:
		goto i
	case 3:
		goto aB
	default:
	}
	ca = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + ca
	v = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dS == ca {
		goto aC
	}
aD:
	if e&1 != 0 {
		goto aE
	}
aF:
	if v != 0 {
		goto aG
	}
aH:
	if e&1 != 0 {
		goto aI
	}
	ci = 18
aJ:
	p = ci
c:
	et = *(*int32)(unsafe.Add(a, _consts[41]))
	if et != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if l3&2 != 0 {
		goto aK
	}
	if w == 0 {
		goto f
	}
	switch p - 12 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2, 3, 4, 5:
		goto i
	case 6:
		goto aN
	case 7:
		goto aO
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = w
	m.StepsLeft = b - 1
	Fn667(m, d, 8432873, n+32)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(n)+76))
	m.StepsLeft = b - 1
	Fn4827(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn666(m, d, p, K)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
o:
	aQ = -1
	if i == 0 {
		t = aQ
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)))
	if eD == 0 {
		t = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = aQ
	goto d
aj:
	ad = r - x
	goto ak
x:
	*(*int32)(unsafe.Add(a, uint32(dk))) = cN
	g = o
	k = f
	h = d
	l = i
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 16
	eE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cN = eE
	goto x
z:
	cL = 0
	if e&base.B2i32(aR == cL) == cL {
		aS = aR
		goto y
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	cN = cM
	goto x
aK:
	if base.B2i32(w == 0)|base.B2i32(4294967293 < uint32(p-20)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, w)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto o
aN:
	m.StepsLeft = b - 1
	Fn664(m, d, w, K)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto f
i:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if e&1 != 0 {
		goto aP
	}
	cK = 16
aQ:
	p = cK
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(dn))) = cJ
	g = o
	k = f
	h = d
	l = i
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = o
	k = f
	h = d
	l = i
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	g = o
	k = f
	h = d
	l = i
	goto b
C:
	ep = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = eq
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ep
	cG = e & 1
	if cG != 0 {
		goto aR
	}
	cH = 8593637
aS:
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = cH
	m.StepsLeft = b - 1
	er = Fn4346(m, n+76, 8458546, n - -64)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if cG != 0 {
		goto aT
	}
	cI = 30
aU:
	p = cI
	goto c
D:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	cJ = cF
	goto B
aV:
	cE = g - ad
	*(*int32)(unsafe.Add(a, uint32(a5))) = cE
	eo = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(af))) = eo + h<<4 + 48
	g = ad
	k = a4
	h = cE + h
	l = af
	goto b
al:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 8
	a4 = aw + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if g != ad {
		goto aV
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = a6
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	ax = a4
	i = af
	goto am
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c = c3 + 8
	goto ao
ap:
	ag = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c4 != 7 {
		L = f
		A = c
		V = ag
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(c5) < 2 {
		L = f
		A = c
		V = ag
		goto g
	}
	m.StepsLeft = b - 1
	c6 = Fn4433(m, W)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if c8&64 != 0 {
		L = f
		A = c
		V = ag
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c9 - 1
	L = f
	A = c
	V = ag
	goto g
E:
	m.StepsLeft = b - 1
	em = Fn685(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = e & 1
	goto c
aW:
	m.StepsLeft = b - 1
	cC = Fn678(m, c, d)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto aX
	}
	cD = 4
aY:
	p = cD
	goto c
aZ:
	m.StepsLeft = b - 1
	ej = Fn689(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto a0
	}
	cB = 22
a1:
	p = cB
	goto c
ay:
	if e&1 == 0 {
		aP = A
		goto F
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ei != 1 {
		aP = A
		goto F
	}
	aP = 0
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	g = o
	k = f
	h = d
	l = i
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	aN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e&1 == 0 {
		goto G
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ef != 1 {
		goto G
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aO
	if z != 102 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
a2:
	m.StepsLeft = b - 1
	Fn697(m, aN)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g = o
	k = f
	h = d
	l = i
	goto b
az:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(cj == 1)&e != 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch cj - 6 {
	case 0:
		goto H
	default:
	case 2:
		goto a3
	}
a4:
	d1 = *(*int32)(unsafe.Add(a, _consts[41]))
	if d1 == 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if e&1 != 0 {
		goto a7
	}
	cp = 30
a8:
	p = cp
	goto c
au:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b6 == 8 {
		s = c
		goto e
	}
	b7 = 0
	b8 = 1
	if (e^-1|base.B2i32(b6 != b8))&b8 == b7 {
		s = b7
		goto e
	}
	if e&1 != 0 {
		goto a9
	}
	b9 = 18
ba:
	p = b9
	goto c
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aH == 7 {
		goto bb
	}
	if base.B2i32(z != 72)|base.B2i32(aH != 8) == 0 {
		goto bc
	}
	b4 = 1
	if (e^-1|base.B2i32(aH != b4))&b4 == 0 {
		goto p
	}
	if e&1 != 0 {
		goto bd
	}
	b5 = 6
be:
	p = b5
	goto c
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(aG == 7)|base.B2i32(z == 65)&base.B2i32(aG == 8) != 0 {
		s = c
		goto e
	}
	bZ = 0
	b0 = 1
	if (e^-1|base.B2i32(aG != b0))&b0 == bZ {
		s = bZ
		goto e
	}
	if e&1 != 0 {
		goto bf
	}
	b1 = 6
bg:
	p = b1
	goto c
aw:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bV == 9 {
		s = c
		goto e
	}
	bW = 0
	bX = 1
	if (e^-1|base.B2i32(bV != bX))&bX == bW {
		s = bW
		goto e
	}
	if e&1 != 0 {
		goto bh
	}
	bY = 14
bi:
	p = bY
	goto c
aq:
	if e&1 != 0 {
		goto bj
	}
	bQ = 0
bk:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bR - 2 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	bS = 1
	if (e^-1|base.B2i32(bR != bS))&bS != 0 {
		goto bn
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dG)
bl:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(dH)
	g = o
	k = f
	h = d
	l = i
	goto b
aB:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bM == 6 {
		goto bo
	}
	bN = 1
	if (e^-1|base.B2i32(bM != bN))&bN != 0 {
		goto aW
	}
	bO = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	g = o
	k = f
	h = d
	l = i
	goto b
aA:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bz != 6 {
		goto bq
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	B = aC
br:
	dx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ak = B + 16
	if ak&3 == 0 {
		O = ak
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if dy == 0 {
		goto bs
	}
	al = B + 17
	if al&3 == 0 {
		O = al
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dz == 0 {
		Z = al
		goto k
	}
	am = B + 18
	if am&3 == 0 {
		O = am
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dA == 0 {
		Z = am
		goto k
	}
	an = B + 19
	if an&3 == 0 {
		O = an
		goto j
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dB == 0 {
		Z = an
		goto k
	}
	aD = B + 20
	if aD&3 != 0 {
		Z = aD
		goto k
	}
	O = aD
j:
	bB = O - 5
	bC = O - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 4
	bE = bB + bD
	aE = bC + bD
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bG = -2139062144
	if (16843008-bF|bF)&bG == bG {
		bB = bE
		bC = aE
		goto bt
	}
	bH = bE
	aF = aE
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = bH + bI
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dC != 0 {
		bH = bJ
		aF = aF + bI
		goto bu
	}
	Z = bJ
k:
	bK = Z - ak
bv:
	if dx == bK {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
bw:
	if e&1 != 0 {
		goto bx
	}
	bL = 16
by:
	p = bL
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	dn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bm != 6 {
		goto bz
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == 0 {
		goto D
	}
	u = bo
bA:
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = u + 16
	if X&3 == 0 {
		N = X
		goto l
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dq == 0 {
		goto bB
	}
	ah = u + 17
	if ah&3 == 0 {
		N = ah
		goto l
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if dr == 0 {
		Y = ah
		goto m
	}
	ai = u + 18
	if ai&3 == 0 {
		N = ai
		goto l
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ds == 0 {
		Y = ai
		goto m
	}
	aj = u + 19
	if aj&3 == 0 {
		N = aj
		goto l
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dt == 0 {
		Y = aj
		goto m
	}
	ay = u + 20
	if ay&3 != 0 {
		Y = ay
		goto m
	}
	N = ay
l:
	bp = N - 5
	bq = N - 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	az = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = az
		goto bC
	}
	bv = bs
	aA = az
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if du != 0 {
		bv = bx
		aA = aA + bw
		goto bD
	}
	Y = bx
m:
	by = Y - X
bE:
	if dp != by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	dv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cJ = dv
	goto B
ax:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	dk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj == 6 {
		goto bF
	}
	if e&base.B2i32(bj == 1) != 0 {
		aR = 0
		goto z
	}
	m.StepsLeft = b - 1
	bk = Fn678(m, c, d)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if bk != 0 {
		aS = bk
		goto y
	}
	if e&1 != 0 {
		goto bG
	}
	bl = 4
bH:
	p = bl
	goto c
at:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg&254 == 4 {
		goto bI
	}
	bh = 1
	if (e^-1|base.B2i32(bg != bh))&bh != 0 {
		goto aZ
	}
	bi = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	g = o
	k = f
	h = d
	l = i
	goto b
ar:
	if e&1 != 0 {
		goto bK
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dh == 5 {
		goto I
	}
	bf = 20
bL:
	m.StepsLeft = b - 1
	aT = Fn688(m, c, d)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(j))) = aT
	if base.F64_eq(aT, aT) != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	p = bf
	goto c
as:
	if e&1 != 0 {
		goto bM
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dc != 4 {
		goto E
	}
bN:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = dd
bO:
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	g = o
	k = f
	h = d
	l = i
	goto b
bP:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(de)
	bd = 0
	goto bO
bM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch db - 1 {
	case 0:
		goto bP
	default:
		goto E
	case 3:
		goto bN
	}
J:
	*(*float64)(unsafe.Add(a, uint32(j))) = cO
	g = o
	k = f
	h = d
	l = i
	goto b
bQ:
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(dj)
	cO = float64(0)
	goto J
I:
	eH = *(*float64)(unsafe.Add(a, uint32(c)))
	cO = eH
	goto J
bK:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dg - 1 {
	case 0:
		goto bQ
	default:
		bf = 21
		goto bL
	case 4:
		goto I
	}
bI:
	bi = c
	goto bJ
bF:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = dl
	goto z
bG:
	bl = 5
	goto bH
bz:
	if e&base.B2i32(bm == 1) != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bn = Fn678(m, c, d)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if bn != 0 {
		u = bn
		goto bA
	}
	goto A
bB:
	by = 0
	goto bE
bq:
	bA = 1
	if (e^-1|base.B2i32(bz != bA))&bA == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aB = Fn678(m, c, d)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		B = aB
		goto br
	}
	goto bw
bs:
	bK = 0
	goto bv
bx:
	bL = 17
	goto by
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dD
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 8
	bP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(dE)
	bQ = bP
	goto bk
bn:
	m.StepsLeft = b - 1
	bT = Fn682(m, c, d)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bT != 2 {
		goto bR
	}
	if e&1 != 0 {
		goto bS
	}
	bU = 2
bT:
	p = bU
	goto c
bm:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(dF)
	g = o
	k = f
	h = d
	l = i
	goto b
bR:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(base.B2i32(bT != 0))
	g = o
	k = f
	h = d
	l = i
	goto b
bS:
	bU = 3
	goto bT
bh:
	bY = 15
	goto bi
bf:
	b1 = 7
	goto bg
bb:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	g = o
	k = f
	h = d
	l = i
	goto b
bc:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if ab == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b2) < 2 {
		goto q
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if dK&64 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b2 - 1
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	b3 = dL
bV:
	m.StepsLeft = b - 1
	dM = Fn4433(m, b3)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = dM
q:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+56))
	m.StepsLeft = b - 1
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	g = o
	k = f
	h = d
	l = i
	goto b
bU:
	b3 = ab
	goto bV
bd:
	b5 = 7
	goto be
a9:
	b9 = 19
	goto ba
aC:
	if v == 0 {
		s = c
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if ao == v {
		s = c
		goto e
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if dU&1 != 0 {
		goto bW
	}
	cf = ao
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	cg = base.B2i32(ap == v)
	if ap == v {
		aq = cg
		goto r
	}
	if ap != 0 {
		cf = ap
		goto bX
	}
	aq = cg
r:
	ch = aq
bY:
	if ch != 0 {
		s = c
		goto e
	}
	goto aD
bW:
	cb = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	if cb == 0 {
		goto bZ
	}
	cc = cb + 1
	aI = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cc - 1
	cd = 0
	ce = base.B2i32(aJ != cd)
	if aJ == cd {
		aq = ce
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+288))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+aI)))
	if dW != v {
		cc = aJ
		aI = aI + 4
		goto b0
	}
	aq = ce
	goto r
bZ:
	ch = 0
	goto bY
aE:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dX == 1 {
		s = 0
		goto e
	}
	goto aF
aG:
	dY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = dY + 16
	goto aH
aI:
	ci = 19
	goto aJ
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	D = Fn3112(m, d9)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if C != 0 {
		goto b1
	}
	cx = D
b2:
	if cx != 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto b3
	}
	cy = 30
b4:
	p = cy
	goto c
a3:
	m.StepsLeft = b - 1
	dZ = Fn678(m, c, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto H
	}
	goto a4
a5:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ck == 10 {
		goto b5
	}
	cm = c
	aK = ck
b6:
	switch aK {
	case 0:
		cn = 8463158
		goto K
	default:
	case 2:
		goto b7
	case 3:
		goto b8
	case 8:
		goto b9
	}
	m.StepsLeft = b - 1
	d6 = Fn656(m, aK)
	a = m.M
	b = m.StepsLeft
	ar = d6
s:
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = ar
	if e&1 != 0 {
		goto ca
	}
	co = 8593637
cb:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = co
	m.StepsLeft = b - 1
	d7 = Fn4346(m, n+76, 8456613, n+48)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto a6
b5:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+16)))
	cm = cl + 8
	aK = d2
	goto b6
K:
	ar = cn
	goto s
b8:
	cn = 8477279
	goto K
b7:
	ar = 8481381
	goto s
b9:
	d3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	ar = d5 + 16
	goto s
ca:
	co = 8463154
	goto cb
a7:
	cp = 31
	goto a8
b1:
	if D == 0 {
		goto C
	}
	if D == C {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if eb&1 != 0 {
		goto cc
	}
	cu = D
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	cv = base.B2i32(as == C)
	if as == C {
		at = cv
		goto t
	}
	if as != 0 {
		cu = as
		goto cd
	}
	at = cv
t:
	cw = at
ce:
	if cw == 0 {
		goto C
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	cx = ee
	goto b2
cc:
	cq = *(*int32)(unsafe.Add(a, uint32(D)+272))
	if cq == 0 {
		goto cf
	}
	cr = cq + 1
	aL = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = cr - 1
	cs = 0
	ct = base.B2i32(aM != cs)
	if aM == cs {
		at = ct
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)+288))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+aL)))
	if ed != C {
		cr = aM
		aL = aL + 4
		goto cg
	}
	at = ct
	goto t
cf:
	cw = 0
	goto ce
b3:
	cy = 31
	goto b4
ch:
	if cz == 0 {
		g = o
		k = f
		h = d
		l = i
		goto b
	}
	if e&1 != 0 {
		goto ci
	}
	cA = 12
cj:
	p = cA
	goto c
G:
	m.StepsLeft = b - 1
	cz = Fn696(m, c, j, aN, n+76)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if cz|base.B2i32(z != 102) != 0 {
		goto ch
	}
	goto a2
ci:
	cA = 13
	goto cj
a0:
	cB = 23
	goto a1
aX:
	cD = 5
	goto aY
aR:
	cH = 8463154
	goto aS
aT:
	cI = 31
	goto aU
aP:
	cK = 17
	goto aQ
aM:
	m.StepsLeft = b - 1
	Fn663(m, d, w)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto f
aL:
	m.StepsLeft = b - 1
	Fn662(m, d, w)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto f
aO:
	m.StepsLeft = b - 1
	Fn665(m, d, w, K)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, f6, be, dj, dk, L, bQ, dl, c, i, dm, dn, N, k, f, n int32
	var t, f7, aG, V, bR, bf, bg, do, dp, bS, bT, dq, bh, bU, W, bi int32
	var u, v, w, aH, x, bV, bj, bk, bl, bm, dr, ds, dt, du, dv, f8 int32
	var dw, bW, bn, bX, bY, dx, dy, dz, f9, dA, dB, dC, dD, dE, aI, X int32
	var ad, bZ, aJ, aK, b0, dF, bo, b1, b2, dG, dH, dI, ga, dJ, gb, aL int32
	var h, d, Y, Z, O, p, e, o, j, ae, aa, af, bp, b3, gc, dK int32
	var dL, dM, b4, gd, ge, dN, ab, ag, gf, g, ac, q, aM, b5, gg, gh int32
	var dO, gi, dP, b6, b7, dQ, dR, dS, dT, dU, dV, b8, P, aN, dW, dX int32
	var b9, ca, gj, cb, cc, cd, ce, dY, dZ, gk, aO, gl, gm, d0, d1, d2 int32
	var aP, d3, cf, cg, gn, ch, ci, cj, ck, d4, d5, gp, bq, cl, gq, d6 int32
	var d7, gr, gs, d8, d9, aQ, ea, eb, cm, cn, gt, co, cp, cq, cr, ec int32
	var ed, gu, br, gv, ee, ef, gw, gx, r, gy, bs, gz, bt, gA, eg, bu int32
	var gB, cs, ah, eh, ei, ej, ek, ct, el, em, en, cu, eo, ep, gC, aR int32
	var bv, eq, er, cv, gD, Q, aS, gE, gF, cw, cx, es, gG, et, ai, eu int32
	var gH, cy, aT, ev, ew, ex, gI, gJ, ey, cz, gK, gL, ez, cA, gM, R int32
	var aU, gN, gO, cB, cC, eA, gP, eB, aj, eC, eD, eE, gQ, cD, aV, eF int32
	var eG, aW, eH, gR, gS, eI, eJ, eK, gT, eL, gU, l, gV, bw, gW, bx int32
	var gX, eM, by, gY, cE, ak, eN, eO, eP, eQ, cF, eR, eS, eT, cG, eU int32
	var eV, gZ, aX, bz, eW, eX, bA, eY, eZ, g0, e0, g1, g2, g3, e1, e2 int32
	var g4, bB, e3, e4, e5, cH, cI, g5, e6, e7, e8, g6, g7, g8, g9, ha int32
	var bC, bD, bE, bF, bG, cJ, cK, cL, e9, fa, fb, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, fc, cW, cX, cY, cZ, c0, c1, fd, hb, y, z int32
	var A, B, C, D, E, F, fe, ff, fg, fh, fi, fj, fk, fl, fm, al int32
	var G, H, I, s, J, S, K, fn, bH, hc, hd, fo, fp, bI, fq, fr int32
	var fs, ft, fu, fv, fw, aY, fx, fy, fz, he, bJ, c2, c3, fA, c4, fB int32
	var aZ, fC, c5, c6, T, hf, fD, fE, c7, fF, fG, fH, a0, fI, fJ, fK int32
	var hg, c8, c9, da, am, an, ao, hh, hi, fL, hj, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA int32
	var hk, hl, hm, hn, ho, hp, hq, db, U, fM, fN, fO, bK, fP, hr, hs int64
	var ht, hu, bL, dc, fQ, hv, hw, hx, hy, a1, dd, fR, aB, de, a2, a3 int64
	var bM, fS, a4, fT, fU, df, hz, hA, hB, fV, bN, fW, aC, fX, a5, a6 int64
	var aD, dg, a7, a8, bO, fY, a9, fZ, f0, dh, hC, hD, hE, f1, bP, f2 int64
	var aE, f3, ba, bb, f4, di, f5 int64
	var hF, bc, hG, aF float64
	_, _, _ = gc, gF, gO
	bd = 0
	f6 = m.G0
	be = f6 - 2080
	m.G0 = be
	if l1 != 0 {
		goto L
	}
	dj = -1
M:
	if l1 != 0 {
		goto N
	}
	dk = -1
O:
	L = l1
	bQ = l2
	dl = l3
	c = be
	i = dj
	dm = bd
	dn = bd
	N = bd
	k = dk
	f = bd
	n = be + 2064
	t = be + 16 | 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	aG = bQ
	V = dl
	bR = f7
	bf = dm
	bg = dn
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = bR & 255
	if do != 37 {
		goto R
	}
	bS = 1
	bT = 0
	dq = 32
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aG)+1)))
	if base.B2i32(bh < bT)|base.B2i32(uint32((bh-97)&255) < 26) != 0 {
		goto S
	}
	bU = 0
	W = aG + 2
	bi = bh
	u = bU
	v = bU
	w = dq
	aH = bS
	x = bU
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bi & 255
	switch bV - 43 {
	case 0:
		goto U
	case 1, 3, 4:
		goto V
	case 2:
		dr = 0
		ds = u
		dt = v
		du = w
		dv = x
		goto x
	case 5:
		goto W
	default:
	}
	switch bV - 32 {
	case 0:
		goto X
	default:
	case 3:
		goto Y
	}
V:
	dw = (bi - 48) & 255
	if uint32(dw) <= 9 {
		goto Z
	}
	if bV != 42 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	dx = bY >> 31
	dy = 0
	if dy <= bY {
		goto ab
	}
	dz = dy
ac:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	dA = bY ^ dx - dx
	dB = W
	dC = V + 4
	dD = f9
	dE = dz
ad:
	aI = dA
	X = dB
	ad = dC
	bZ = dD
	aJ = dE
	aK = 1
ae:
	if bZ&255 != 46 {
		goto af
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	dF = b0 - 48
	if uint32(dF&255) <= 9 {
		goto ag
	}
	dG = 1
	if b0 != 42 {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dH < 0 {
		goto ai
	}
	dI = dH
aj:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	h = X + 2
	d = ad + 4
	Y = ga
	Z = u
	O = v
	p = aI
	e = dI
	o = dG
	j = w
	ae = aJ
	aa = x
	af = aK
h:
	bp = Y & 255
	switch bp - 104 {
	case 0:
		goto ak
	case 1, 3, 5, 6, 7:
		g = h
		ac = Y
		q = bT
		goto y
	case 2:
		goto al
	case 4:
		goto am
	case 8:
		goto an
	default:
	}
	if bp == 122 {
		goto ao
	}
	if bp == 116 {
		goto ap
	}
	if bp != 76 {
		g = h
		ac = Y
		q = bT
		goto y
	}
	ab = h + 1
	ag = 6
d:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	g = ab
	ac = gf
	q = ag
y:
	aM = ac & 255
	if aM == 0 {
		aG = g
		V = d
		bR = ac
		bf = p
		bg = e
		goto Q
	}
	switch aM - 88 {
	case 0, 32:
		goto aq
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 16, 18, 20, 21, 25, 26, 28, 30, 31:
		goto q
	case 2:
		goto ar
	case 11:
		goto as
	case 12, 17:
		goto at
	case 13, 14:
		goto z
	case 15, 19:
		goto A
	case 22:
		goto au
	case 23:
		goto av
	case 24:
		bB = g
		goto r
	case 27:
		goto aw
	case 29:
		goto ax
	default:
	}
	switch aM - 69 {
	case 0, 1:
		goto z
	case 2, 3:
		goto A
	default:
	}
	if aM != 37 {
		goto q
	}
	g3 = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(g3)
	e1 = d
	e2 = c + 14
ay:
	y = 0
	z = g
	A = e1
	B = e2
	C = 1
	D = e
	E = 32
	F = f
a:
	fe = y
	ff = z
	fg = A
	fh = B
	fi = C
	fj = 0
	fk = D
	fl = E
	fm = F
az:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = fi
	al = fe
	G = ff
	H = fg
	I = fh
	s = fj
	J = fk
	S = fl
	K = fm
e:
	fn = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if base.B2i32(af&base.B2i32(ae == 1) == fn)|base.B2i32(uint32(p) <= uint32(bH)) == fn {
		goto aA
	}
	fA = I
	c4 = bH
	fB = i
	aZ = p
	fC = N
aB:
	c5 = c4
	c6 = fA
	T = fB
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 != 0 {
		goto aD
	}
	c7 = c4 + fC
	fF = 0
	if af&base.B2i32(ae == fF) == fF {
		am = T
		an = aZ
		ao = c7
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(aZ) <= uint32(fG) {
		am = T
		an = aZ
		ao = c7
		goto B
	}
	fH = fG
	a0 = T
	fI = aZ
	fJ = c7
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = fJ + 1
	if uint32(a0) < uint32(k) {
		goto aF
	}
	c8 = fH
	c9 = a0
aG:
	da = fI - 1
	if uint32(c8) < uint32(da) {
		fH = c8
		a0 = c9
		fI = da
		fJ = fK
		goto aE
	}
	am = c9
	an = da
	ao = fK
B:
	if s == 0 {
		ap = L
		aq = G
		ar = H
		as = c
		at = am
		au = an
		av = J
		aw = ao
		ax = k
		ay = K
		az = n
		aA = t
		goto f
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if hh&64 != 0 {
		ap = L
		aq = G
		ar = H
		as = c
		at = am
		au = an
		av = J
		aw = ao
		ax = k
		ay = K
		az = n
		aA = t
		goto f
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	fL = hi - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fL
	if fL != 0 {
		ap = L
		aq = G
		ar = H
		as = c
		at = am
		au = an
		av = J
		aw = ao
		ax = k
		ay = K
		az = n
		aA = t
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto b
	}
	ap = L
	aq = G
	ar = H
	as = c
	at = am
	au = an
	av = J
	aw = ao
	ax = k
	ay = K
	az = n
	aA = t
f:
	L = ap
	bQ = aq + 1
	dl = ar
	c = as
	i = at
	dm = au
	dn = av
	N = aw
	k = ax
	f = ay
	n = az
	t = aA
	goto P
L:
	dj = l0
	goto M
N:
	dk = l0 + l1 - 1
	goto O
s:
	c1 = 1
	fd = cY - c1
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(cW)
	hb = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	y = c1
	z = g
	A = cX
	B = fd
	C = hb + c1
	D = cZ
	E = j
	F = c0
	goto a
aH:
	fc = 0
	al = fc
	G = g
	H = cO
	I = cN
	s = fc
	J = cP
	S = j
	K = cQ
	goto e
t:
	cW = cR
	cX = cT
	cY = cS
	cZ = cU
	c0 = cV
	goto s
C:
	if cM == 0 {
		goto aH
	}
	cR = cM
	cS = cN
	cT = cO
	cU = cP
	cV = cQ
	goto t
D:
	al = cl
	G = g
	H = aP
	I = bq
	s = 0
	J = e
	S = j
	K = f
	goto e
E:
	y = e9
	z = g
	A = d + 4
	B = fa
	C = fb
	D = e
	E = 32
	F = f
	goto a
u:
	y = 0
	z = g
	A = cJ
	B = cK
	C = cL
	D = e
	E = j
	F = f
	goto a
i:
	cM = bC
	cN = bE
	cO = bD
	cP = bF
	cQ = bG
	goto C
aI:
	cW = 43
	cX = ai
	cY = cz
	cZ = e
	c0 = aT
	goto s
q:
	g9 = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(g9)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ha)
	y = 0
	z = g
	A = d
	B = c + 14
	C = 2
	D = e
	E = 32
	F = f
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	m.StepsLeft = b - 1
	Fn4365(m, 1, 8463595, c)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto b
	}
	goto q
r:
	e3 = 4
	e4 = d + e3
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	di = f4
	e5 = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = e5 - 1
	cI = cH + n
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(di)&15)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(g5)
	f5 = int64(uint64(di) >> (uint(base.I64_extend_i32_u(e3)) % 64))
	if f5 != 0 {
		di = f5
		e5 = cH
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - cH
	if f4 == 0 {
		goto aK
	}
	e7 = 2
	e8 = cI - e7
	g6 = 30768
	*(*uint16)(unsafe.Add(a, uint32(e8))) = uint16(g6)
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	y = 0
	z = bB
	A = e4
	B = e8
	C = g7 + e7
	D = e
	E = 32
	F = f
	goto a
S:
	aL = 0
	h = aG + bS
	d = V
	Y = bh
	Z = aL
	O = aL
	p = bf
	e = bg
	o = aL
	j = dq
	ae = bS
	aa = aL
	af = aL
	goto h
aL:
	dJ = 0
	if base.B2i32(L == dJ)|base.B2i32(uint32(k) < uint32(i)) == dJ {
		goto aM
	}
aN:
	m.G0 = c + 2080
	m.StepsLeft = b
	return N
R:
	if do == 0 {
		goto aL
	}
	if uint32(i) < uint32(k) {
		goto aO
	}
	dp = i
aP:
	ap = L
	aq = aG
	ar = V
	as = c
	at = dp
	au = bf
	av = bg
	aw = N + 1
	ax = k
	ay = f
	az = n
	aA = t
	goto f
aO:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bR)
	dp = i + 1
	goto aP
x:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	W = W + 1
	bi = f8
	u = ds
	v = dt
	w = du
	aH = dr
	x = dv
	goto T
j:
	dr = aH
	ds = bj
	dt = bk
	du = bl
	dv = bm
	goto x
W:
	bj = u
	bk = v
	bl = 48
	bm = x
	goto j
X:
	bj = u
	bk = v
	bl = w
	bm = 1
	goto j
Y:
	bj = u
	bk = 1
	bl = w
	bm = x
	goto j
U:
	bj = 1
	bk = v
	bl = w
	bm = x
	goto j
Z:
	bW = dw
	bn = W
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if 9 < uint32((bX-48)&255) {
		dA = bW
		dB = bn
		dC = V
		dD = bX
		dE = aH
		goto ad
	}
	bW = bW*10 + bX - 48
	bn = bn + 1
	goto aQ
aa:
	aI = bf
	X = W - 1
	ad = V
	bZ = bi
	aJ = aH
	aK = 0
	goto ae
ab:
	dz = aH
	goto ac
af:
	h = X
	d = ad
	Y = bZ
	Z = u
	O = v
	p = aI
	e = bg
	o = 0
	j = w
	ae = aJ
	aa = x
	af = aK
	goto h
ag:
	bo = X + 2
	b1 = dF
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if !(9 < uint32((b2-48)&255)) {
		bo = bo + 1
		b1 = b1*10 + b2 - 48
		goto aR
	}
	h = bo
	d = ad
	Y = b2
	Z = u
	O = v
	p = aI
	e = b1
	o = 1
	j = w
	ae = aJ
	aa = x
	af = aK
	goto h
ah:
	h = X + 1
	d = ad
	Y = b0
	Z = u
	O = v
	p = aI
	e = 0
	o = dG
	j = w
	ae = aJ
	aa = x
	af = aK
	goto h
ai:
	dI = -1
	goto aj
aM:
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gb)
	goto aN
ak:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ge == 104 {
		goto aS
	}
	dN = h + 1
aT:
	ab = dN
	ag = 0
	goto d
an:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch b4 - 117 {
	case 0, 3:
		goto F
	case 1, 2:
		bB = h
		goto r
	default:
	}
	if b4 == 111 {
		goto F
	}
	if b4 != 100 {
		bB = h
		goto r
	}
F:
	m.StepsLeft = b - 1
	Fn4367(m, 16, 8524854, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ab = h + 1
	ag = 2
	goto d
al:
	dM = 1
	ab = h + dM
	ag = dM
	goto d
ao:
	ab = h + 1
	ag = 4
	goto d
am:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	gc = base.B2i32(b3 == 108)
	if b3 == 108 {
		goto aU
	}
	dK = h + 1
aV:
	if b3 == 108 {
		goto aW
	}
	dL = 5
aX:
	ab = dK
	ag = dL
	goto d
aU:
	dK = h + 2
	goto aV
aW:
	dL = 3
	goto aX
b:
	m.StepsLeft = b
	return 0
aS:
	dN = h + 2
	goto aT
au:
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = N
	ap = L
	aq = g
	ar = d + 4
	as = c
	at = i
	au = p
	av = e
	aw = N
	ax = k
	ay = f
	az = n
	aA = t
	goto f
as:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(g2)
	e1 = d + 4
	e2 = c + 14
	goto ay
A:
	if q != 0 {
		goto aY
	}
	eB = (d + 7) & -8
	hG = *(*float64)(unsafe.Add(a, uint32(eB)))
	aj = eB + 8
	aF = hG
aZ:
	if base.F64_ne(aF, aF) != 0 {
		goto a0
	}
	if base.F64_eq(base.F64_abs(aF), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a1
	}
	if f == 0 {
		goto a2
	}
	cD = ac
	aV = f
a3:
	eF = 1
	if uint32(e) <= uint32(eF) {
		goto a4
	}
	eG = e
a5:
	if o != 0 {
		goto a6
	}
	aW = 6
a7:
	eH = cD & 255
	if base.B2i32(eH == 72)|base.B2i32(eH == 107) != 0 {
		goto a8
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aV)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	eI = gS
a9:
	if uint32((cD-71)&255) < 2 {
		goto ba
	}
	eJ = 101
bb:
	m.StepsLeft = b - 1
	eK = Fn308(m, aF, aW, base.I32_extend8_s(eI), eJ, t)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto b
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	gU = base.B2i32(eL == 45)
	l = eK + gU
	if l&3 == 0 {
		ak = l
		goto k
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gV == 0 {
		goto bc
	}
	bw = l + 1
	if bw&3 == 0 {
		ak = bw
		goto k
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if gW == 0 {
		aX = bw
		goto l
	}
	bx = l + 2
	if bx&3 == 0 {
		ak = bx
		goto k
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gX == 0 {
		aX = bx
		goto l
	}
	eM = 3
	by = l + eM
	if by&eM == 0 {
		ak = by
		goto k
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gY == 0 {
		aX = by
		goto l
	}
	cE = l + 4
	if cE&3 != 0 {
		aX = cE
		goto l
	}
	ak = cE
k:
	eN = ak - 5
	eO = ak - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = 4
	eQ = eN + eP
	cF = eO + eP
	eR = *(*int32)(unsafe.Add(a, uint32(cF)))
	eS = -2139062144
	if (16843008-eR|eR)&eS == eS {
		eN = eQ
		eO = cF
		goto bd
	}
	eT = eQ
	cG = cF
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	eV = eT + eU
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if gZ != 0 {
		eT = eV
		cG = cG + eU
		goto be
	}
	aX = eV
l:
	bz = aX - l
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bz
	if aa != 0 {
		goto bg
	}
	eW = 0
bh:
	if Z&1 != 0 {
		goto bi
	}
	eX = eW
bj:
	if eL == 45 {
		goto bk
	}
	bA = eX
bl:
	if O&1 == 0 {
		bC = bA
		bD = aj
		bE = l
		bF = aW
		bG = aV
		goto i
	}
	eY = 46
	m.StepsLeft = b - 1
	eZ = Fn6385(m, l, eY)
	a = m.M
	b = m.StepsLeft
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if g0 == eY {
		goto bm
	}
	e0 = 0
bn:
	if e0 != 0 {
		bC = bA
		bD = aj
		bE = l
		bF = aW
		bG = aV
		goto i
	}
	g1 = 46
	*(*uint8)(unsafe.Add(a, uint32(l+bz))) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = bz + 1
	bC = bA
	bD = aj
	bE = l
	bF = aW
	bG = aV
	goto i
z:
	if q != 0 {
		goto bo
	}
	et = (d + 7) & -8
	hF = *(*float64)(unsafe.Add(a, uint32(et)))
	ai = et + 8
	bc = hF
bp:
	eu = 3
	if base.F64_ne(bc, bc) != 0 {
		goto bq
	}
	if base.F64_eq(base.F64_abs(bc), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto br
	}
	if f == 0 {
		goto bs
	}
	cy = ac
	aT = f
bt:
	ev = cy & 255
	if ev == 102 {
		goto bu
	}
	ew = cy
bv:
	if o != 0 {
		goto bw
	}
	ex = 6
bx:
	if ev == 102 {
		goto by
	}
	ey = 46
bz:
	m.StepsLeft = b - 1
	cz = Fn859(m, base.I32_extend8_s(ew), bc, O&1, ex, base.I32_extend8_s(ey), c+13, t, c+2076)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto b
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if gL != 0 {
		goto bA
	}
	if Z&1 != 0 {
		goto aI
	}
	if aa != 0 {
		goto bB
	}
	ez = 0
bC:
	bC = ez
	bD = ai
	bE = cz
	bF = e
	bG = aT
	goto i
aw:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto bD
	}
	if r&3 == 0 {
		ah = r
		goto m
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if gy == 0 {
		goto bE
	}
	bs = r + 1
	if bs&3 == 0 {
		ah = bs
		goto m
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if gz == 0 {
		aR = bs
		goto n
	}
	bt = r + 2
	if bt&3 == 0 {
		ah = bt
		goto m
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if gA == 0 {
		aR = bt
		goto n
	}
	eg = 3
	bu = r + eg
	if bu&eg == 0 {
		ah = bu
		goto m
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gB == 0 {
		aR = bu
		goto n
	}
	cs = r + 4
	if cs&3 != 0 {
		aR = cs
		goto n
	}
	ah = cs
m:
	eh = ah - 5
	ei = ah - 4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 4
	ek = eh + ej
	ct = ei + ej
	el = *(*int32)(unsafe.Add(a, uint32(ct)))
	em = -2139062144
	if (16843008-el|el)&em == em {
		eh = ek
		ei = ct
		goto bF
	}
	en = ek
	cu = ct
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 1
	ep = en + eo
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if gC != 0 {
		en = ep
		cu = cu + eo
		goto bG
	}
	aR = ep
n:
	bv = aR - r
bH:
	if uint32(e) < uint32(bv) {
		goto bI
	}
	eq = bv
bJ:
	if o != 0 {
		goto bK
	}
	er = bv
bL:
	e9 = 0
	fa = r
	fb = er
	goto E
aq:
	switch q - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	default:
	case 5:
		goto c
	}
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aQ = d + 4
	a1 = hv
v:
	if base.I32_extend8_s(ac) == 88 {
		goto bP
	}
	ea = 8661504
bQ:
	dd = a1
	eb = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = eb - 1
	cn = cm + n
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ea+base.I32_wrap_i64(dd)&15))))
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(gt)
	fR = int64(uint64(dd) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if fR != 0 {
		dd = fR
		eb = cm
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - cm
	if o != 0 {
		goto bS
	}
	br = cn
bT:
	if (base.B2i32(a1 == 0)|(O^-1))&1 != 0 {
		goto bU
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ee = 2
	ef = br - ee
	gw = 48
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(gw)
	*(*uint8)(unsafe.Add(a, uint32(br-1))) = uint8(gv)
	gx = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	y = 0
	z = g
	A = aQ
	B = ef
	C = gx + ee
	D = e
	E = j
	F = f
	goto a
av:
	switch q - 1 {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	case 5:
		goto c
	}
	hr = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aP = d + 4
	bL = hr
w:
	dc = bL
	d3 = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = d3 - 1
	cg = cf + n
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dc)&7)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(gn)
	fQ = int64(uint64(dc) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if fQ != 0 {
		dc = fQ
		d3 = cf
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - cf
	if o != 0 {
		goto bZ
	}
	bq = cg
b0:
	cl = 0
	if O&1 == cl {
		goto D
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if gq == 48 {
		goto D
	}
	d6 = 1
	d7 = bq - d6
	gr = 48
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(gr)
	gs = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	y = cl
	z = g
	A = aP
	B = d7
	C = gs + d6
	D = e
	E = j
	F = f
	goto a
g:
	if aN != 0 {
		goto b1
	}
	fM = 63
	fN = U >> (uint(fM) % 64)
	fO = U ^ fN - fN
	dW = base.I32_wrap_i64(int64(uint64(U) >> (uint(fM) % 64)))
b2:
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(dW)
	bK = fO
	dX = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = dX - 1
	ca = b9 + n
	fP = base.I64_div_u_s(bK, int64(10))
	gj = base.I32_wrap_i64(fP*246+bK) + 48
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(gj)
	if 9 < uint64(bK) {
		bK = fP
		dX = b9
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c+2076))) = 0 - b9
	if o != 0 {
		goto b4
	}
	aO = ca
b5:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gl == 117 {
		goto b6
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if gm != 0 {
		goto b7
	}
	if Z&1 == 0 {
		goto b8
	}
	cR = 43
	cS = aO
	cT = P
	cU = e
	cV = f
	goto t
at:
	switch q - 1 {
	case 0:
		goto b9
	default:
	case 2:
		goto ca
	case 5:
		goto c
	}
	hq = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	b8 = d + 4
	db = hq
G:
	P = b8
	U = db
	aN = 0
	goto g
ax:
	switch q - 1 {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	case 5:
		goto c
	}
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	P = d + 4
	U = hk
	aN = 1
	goto g
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if gg == 6 {
		goto ce
	}
	m.StepsLeft = b - 1
	dO = Fn4570(m, b5)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
	dP = dO
	b6 = dO
cf:
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if uint32(e) < uint32(b7) {
		goto cg
	}
	dQ = b7
ch:
	if o != 0 {
		goto ci
	}
	dR = b7
cj:
	fe = 0
	ff = g
	fg = d + 4
	fh = b6 + 16
	fi = dR
	fj = dP
	fk = e
	fl = j
	fm = f
	goto az
ce:
	gh = *(*int32)(unsafe.Add(a, uint32(b5)))
	dP = 0
	b6 = gh
	goto cf
cg:
	dQ = e
	goto ch
ci:
	dR = dQ
	goto cj
cc:
	hn = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	P = d + 4
	U = hn
	aN = 1
	goto g
cb:
	dT = (d + 7) & -8
	hm = *(*int64)(unsafe.Add(a, uint32(dT)))
	P = dT + 8
	U = hm
	aN = 1
	goto g
cd:
	dS = (d + 7) & -8
	hl = *(*int64)(unsafe.Add(a, uint32(dS)))
	P = dS + 8
	U = hl
	aN = 1
	goto g
b9:
	dV = (d + 7) & -8
	hp = *(*int64)(unsafe.Add(a, uint32(dV)))
	b8 = dV + 8
	db = hp
	goto G
ca:
	dU = (d + 7) & -8
	ho = *(*int64)(unsafe.Add(a, uint32(dU)))
	b8 = dU + 8
	db = ho
	goto G
b1:
	fO = U
	dW = 0
	goto b2
b4:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(cb) < uint32(e) {
		goto ck
	}
	cc = cb
cl:
	cd = cc - cb
	ce = ca
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = cc
	aO = ce
	goto b5
ck:
	cc = e
	goto cl
cn:
	dY = 1
	dZ = ce - dY
	gk = 48
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(gk)
	cd = cd - dY
	ce = dZ
	goto cm
b6:
	al = 0
	G = g
	H = P
	I = aO
	s = 0
	J = e
	S = j
	K = f
	goto e
b7:
	cR = 45
	cS = aO
	cT = P
	cU = e
	cV = f
	goto t
b8:
	if aa != 0 {
		goto co
	}
	d0 = 0
cp:
	cM = d0
	cN = aO
	cO = P
	cP = e
	cQ = f
	goto C
co:
	d0 = 32
	goto cp
bW:
	hu = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aP = d + 4
	bL = hu
	goto w
bV:
	d2 = (d + 7) & -8
	ht = *(*int64)(unsafe.Add(a, uint32(d2)))
	aP = d2 + 8
	bL = ht
	goto w
bX:
	d1 = (d + 7) & -8
	hs = *(*int64)(unsafe.Add(a, uint32(d1)))
	aP = d1 + 8
	bL = hs
	goto w
bZ:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(ch) < uint32(e) {
		goto cq
	}
	ci = ch
cr:
	cj = ci - ch
	ck = cg
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = ci
	bq = ck
	goto b0
cq:
	ci = e
	goto cr
ct:
	d4 = 1
	d5 = ck - d4
	gp = 48
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(gp)
	cj = cj - d4
	ck = d5
	goto cs
bN:
	hy = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aQ = d + 4
	a1 = hy
	goto v
bM:
	d9 = (d + 7) & -8
	hx = *(*int64)(unsafe.Add(a, uint32(d9)))
	aQ = d9 + 8
	a1 = hx
	goto v
bO:
	d8 = (d + 7) & -8
	hw = *(*int64)(unsafe.Add(a, uint32(d8)))
	aQ = d8 + 8
	a1 = hw
	goto v
bP:
	ea = 8661536
	goto bQ
bS:
	co = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	if uint32(co) < uint32(e) {
		goto cu
	}
	cp = co
cv:
	cq = cp - co
	cr = cn
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = cp
	br = cr
	goto bT
cu:
	cp = e
	goto cv
cx:
	ec = 1
	ed = cr - ec
	gu = 48
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(gu)
	cq = cq - ec
	cr = ed
	goto cw
bU:
	al = 0
	G = g
	H = aQ
	I = br
	s = 0
	J = e
	S = j
	K = f
	goto e
bD:
	e9 = 0
	fa = 8569567
	fb = 6
	goto E
bE:
	bv = 0
	goto bH
bI:
	eq = e
	goto bJ
bK:
	er = eq
	goto bL
bo:
	if q != 6 {
		goto c
	}
	cv = (d + 15) & -16
	aB = *(*int64)(unsafe.Add(a, uint32(cv)))
	de = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	gD = m.G0
	Q = gD - 32
	m.G0 = Q
	a2 = de & 281474976710655
	a3 = int64(uint64(de)>>48) & 32767
	aS = base.I32_wrap_i64(a3)
	if uint32(aS-15361) <= 2045 {
		goto cy
	}
	if base.B2i32(aB|a2 == 0)|base.B2i32(a3 != 32767) == 0 {
		goto cz
	}
	if 17406 < uint32(aS) {
		goto cA
	}
	gF = base.B2i32(a3 == 0)
	if a3 == 0 {
		goto cB
	}
	cw = 15361
cC:
	cx = cw - aS
	if 112 < cx {
		goto cD
	}
	if a3 == 0 {
		goto cE
	}
	df = a2 | 281474976710656
cF:
	if aS != cw {
		goto cG
	}
	es = 0
cH:
	m.StepsLeft = b - 1
	Fn6421(m, Q, aB, df, cx)
	a = m.M
	b = m.StepsLeft
	hB = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(Q)))
	bN = hB<<4 | int64(uint64(fV)>>60)
	fW = base.I64_extend_i32_u(es) | fV&1152921504606846975
	if 576460752303423489 <= uint64(fW) {
		goto cI
	}
	if fW != 576460752303423488 {
		aC = bN
		goto H
	}
	aC = bN&1 + bN
H:
	gG = base.B2i32(4503599627370495 < uint64(aC))
	if 4503599627370495 < uint64(aC) {
		goto cJ
	}
	fX = aC
cK:
	a5 = fX
	a6 = base.I64_extend_i32_u(gG)
o:
	m.G0 = Q + 32
	ai = cv + 16
	bc = base.F64_reinterpret_i64(de&int64(-9223372036854775807-1) | a6<<52 | a5)
	goto bp
cy:
	bM = a2<<4 | int64(uint64(aB)>>60)
	fS = aB & 1152921504606846975
	if 576460752303423489 <= uint64(fS) {
		goto cL
	}
	if fS != 576460752303423488 {
		a4 = bM
		goto I
	}
	a4 = bM&1 + bM
I:
	gE = base.B2i32(4503599627370495 < uint64(a4))
	if 4503599627370495 < uint64(a4) {
		goto cM
	}
	fT = a4
cN:
	a5 = fT
	a6 = base.I64_extend_i32_u(gE) + base.I64_extend_i32_u(aS-15360)
	goto o
cL:
	a4 = bM + 1
	goto I
cM:
	fT = 0
	goto cN
cz:
	a5 = a2<<4 | int64(uint64(aB)>>60) | 2251799813685248
	a6 = 2047
	goto o
cA:
	a5 = 0
	a6 = 2047
	goto o
cB:
	cw = 15360
	goto cC
cD:
	fU = 0
	a5 = fU
	a6 = fU
	goto o
cE:
	df = a2
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn6420(m, Q+16, aB, df, 128-cx)
	a = m.M
	b = m.StepsLeft
	hz = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	hA = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	es = base.B2i32(hz|hA != 0)
	goto cH
cI:
	aC = bN + 1
	goto H
cJ:
	fX = aC ^ 4503599627370496
	goto cK
bq:
	cJ = ai
	cK = 8536348
	cL = eu
	goto u
br:
	cJ = ai
	cK = 8538843
	cL = eu
	goto u
bs:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cy = gH
	aT = 10456036
	goto bt
bu:
	ew = 70
	goto bv
bw:
	ex = e
	goto bx
by:
	gI = *(*int32)(unsafe.Add(a, uint32(aT)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	ey = gJ
	goto bz
bA:
	cW = 45
	cX = ai
	cY = cz
	cZ = e
	c0 = aT
	goto s
bB:
	ez = 32
	goto bC
aY:
	if q != 6 {
		goto c
	}
	cA = (d + 15) & -16
	aD = *(*int64)(unsafe.Add(a, uint32(cA)))
	dg = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	gM = m.G0
	R = gM - 32
	m.G0 = R
	a7 = dg & 281474976710655
	a8 = int64(uint64(dg)>>48) & 32767
	aU = base.I32_wrap_i64(a8)
	if uint32(aU-15361) <= 2045 {
		goto cO
	}
	if base.B2i32(aD|a7 == 0)|base.B2i32(a8 != 32767) == 0 {
		goto cP
	}
	if 17406 < uint32(aU) {
		goto cQ
	}
	gO = base.B2i32(a8 == 0)
	if a8 == 0 {
		goto cR
	}
	cB = 15361
cS:
	cC = cB - aU
	if 112 < cC {
		goto cT
	}
	if a8 == 0 {
		goto cU
	}
	dh = a7 | 281474976710656
cV:
	if aU != cB {
		goto cW
	}
	eA = 0
cX:
	m.StepsLeft = b - 1
	Fn6421(m, R, aD, dh, cC)
	a = m.M
	b = m.StepsLeft
	hE = *(*int64)(unsafe.Add(a, uint32(R)+8))
	f1 = *(*int64)(unsafe.Add(a, uint32(R)))
	bP = hE<<4 | int64(uint64(f1)>>60)
	f2 = base.I64_extend_i32_u(eA) | f1&1152921504606846975
	if 576460752303423489 <= uint64(f2) {
		goto cY
	}
	if f2 != 576460752303423488 {
		aE = bP
		goto J
	}
	aE = bP&1 + bP
J:
	gP = base.B2i32(4503599627370495 < uint64(aE))
	if 4503599627370495 < uint64(aE) {
		goto cZ
	}
	f3 = aE
c0:
	ba = f3
	bb = base.I64_extend_i32_u(gP)
p:
	m.G0 = R + 32
	aj = cA + 16
	aF = base.F64_reinterpret_i64(dg&int64(-9223372036854775807-1) | bb<<52 | ba)
	goto aZ
cO:
	bO = a7<<4 | int64(uint64(aD)>>60)
	fY = aD & 1152921504606846975
	if 576460752303423489 <= uint64(fY) {
		goto c1
	}
	if fY != 576460752303423488 {
		a9 = bO
		goto K
	}
	a9 = bO&1 + bO
K:
	gN = base.B2i32(4503599627370495 < uint64(a9))
	if 4503599627370495 < uint64(a9) {
		goto c2
	}
	fZ = a9
c3:
	ba = fZ
	bb = base.I64_extend_i32_u(gN) + base.I64_extend_i32_u(aU-15360)
	goto p
c1:
	a9 = bO + 1
	goto K
c2:
	fZ = 0
	goto c3
cP:
	ba = a7<<4 | int64(uint64(aD)>>60) | 2251799813685248
	bb = 2047
	goto p
cQ:
	ba = 0
	bb = 2047
	goto p
cR:
	cB = 15360
	goto cS
cT:
	f0 = 0
	ba = f0
	bb = f0
	goto p
cU:
	dh = a7
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn6420(m, R+16, aD, dh, 128-cC)
	a = m.M
	b = m.StepsLeft
	hC = *(*int64)(unsafe.Add(a, uint32(R)+16))
	hD = *(*int64)(unsafe.Add(a, uint32(R)+24))
	eA = base.B2i32(hC|hD != 0)
	goto cX
cY:
	aE = bP + 1
	goto J
cZ:
	f3 = aE ^ 4503599627370496
	goto c0
a0:
	y = 0
	z = g
	A = aj
	B = 8536348
	C = 3
	D = e
	E = j
	F = f
	goto a
a1:
	eC = base.F64_gt(aF, float64(0))
	if eC != 0 {
		goto c4
	}
	eD = 8538842
c5:
	if eC != 0 {
		goto c6
	}
	eE = 4
c7:
	cJ = aj
	cK = eD
	cL = eE
	goto u
c4:
	eD = 8538843
	goto c5
c6:
	eE = 3
	goto c7
a2:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cD = gQ
	aV = 10456036
	goto a3
a4:
	eG = eF
	goto a5
a6:
	aW = eG
	goto a7
a8:
	eI = 46
	goto a9
ba:
	eJ = 69
	goto bb
bc:
	bz = 0
	goto bf
bg:
	eW = 32
	goto bh
bi:
	eX = 43
	goto bj
bk:
	bA = 45
	goto bl
bm:
	e0 = eZ
	goto bn
aK:
	e6 = 0
	al = e6
	G = bB
	H = e4
	I = cI
	s = e6
	J = e
	S = 32
	K = f
	goto e
aA:
	if al^1|base.B2i32(S != 48) == 0 {
		goto c8
	}
	fr = I
	fs = bH
	ft = i
	fu = p
	fv = N
c9:
	fw = fs
	aY = ft
	fx = fu
	fy = fv
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = fy + 1
	if uint32(aY) < uint32(k) {
		goto db
	}
	bJ = fw
	c2 = aY
dc:
	c3 = fx - 1
	if uint32(bJ) < uint32(c3) {
		fw = bJ
		aY = c2
		fx = c3
		fy = fz
		goto da
	}
	fA = fr
	c4 = bJ
	fB = c2
	aZ = c3
	fC = fz
	goto aB
c8:
	if uint32(i) < uint32(k) {
		goto dd
	}
	fo = i
	fp = bH
de:
	bI = 1
	fq = fp - bI
	*(*int32)(unsafe.Add(a, uint32(c)+2076)) = fq
	fr = I + bI
	fs = fq
	ft = fo
	fu = p - bI
	fv = N + bI
	goto c9
dd:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	fo = i + 1
	fp = hd
	goto de
db:
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(S)
	he = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	bJ = he
	c2 = aY + 1
	goto dc
aD:
	if uint32(T) < uint32(k) {
		goto df
	}
	fD = T
dg:
	fE = 1
	c5 = c5 - fE
	c6 = c6 + fE
	T = fD
	goto aC
df:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(hf)
	fD = T + 1
	goto dg
aF:
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(S)
	hg = *(*int32)(unsafe.Add(a, uint32(c)+2076))
	c8 = hg
	c9 = a0 + 1
	goto aG
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ev, u, bS, bT, ew, ex, ey, ar, ez, T, eA, U, eB, bU, V, eC int32
	var as, v, bV, bW, bX, bY, at, bZ, b0, b1, au, b2, b3, eD, I, W int32
	var b4, k, av, J, n, b5, eE, eF, eG, eH, eI, eJ, eK, eL, o, b6 int32
	var w, eM, b7, aw, eN, b8, ax, eO, b9, ay, eP, ca, az, eQ, cb, aA int32
	var eR, cc, cd, eS, aB, ce, eT, cf, cg, X, eU, aC, eV, eW, aD, eX int32
	var eY, e, ch, p, ci, cj, aE, aF, eZ, Y, e0, ck, aG, aH, e1, e2 int32
	var e3, cl, c, e4, f, aI, aJ, cm, cn, co, aK, cp, aL, e5, e6, e7 int32
	var e8, aM, Z, e9, fa, cq, fb, cr, cs, ct, aN, cu, cv, g, x, y int32
	var cw, cx, aO, cy, cz, cA, cB, cC, j, aP, aQ, cD, cE, cF, aR, cG int32
	var cH, aS, aT, cI, cJ, cK, aU, cL, cM, aV, aW, cN, cO, cP, aX, cQ int32
	var cR, cS, cT, cU, aY, cV, cW, h, z, A, cX, cY, aZ, cZ, K, fc int32
	var c0, a0, a1, a2, aa, a3, a4, fd, a5, c1, fe, a6, c2, c3, c4, L int32
	var ff, c5, a7, a8, c6, c7, fg, a9, ba, B, bb, fh, fi, c8, C, bc int32
	var fj, fk, fl, c9, fm, fn, fo, da, fp, fq, fr, fs, ft, bd, fu, be int32
	var ab, N, fv, db, bf, dc, dd, fw, bg, O, ac, fx, bh, fy, de, df int32
	var fz, ad, ae, fA, bi, dg, af, bj, fB, fC, fD, ag, ah, fE, bk, dh int32
	var ai, bl, fF, fG, di, fH, fI, aj, ak, al, fJ, am, fK, P, fL, fM int32
	var i, l, fN, d, dj, fO, bm, fP, dk, dl, bn, fQ, bo, fR, fS, bp int32
	var fT, fU, dm, fV, dn, bq, br, fW, do, dp, bs, fX, bt, fY, fZ, bu int32
	var dq, f0, dr, ds, dt, du, f1, dv, f2, dw, f3, f4, f5, f6, s, f7 int32
	var dx, f8, bv, bw, f9, bx, ga, gb, gc, gd, ge, dy, D, gf, gg, gh int32
	var gi, gj, gk, dz, gl, by, bz, gm, bA, gn, gp, gq, gr, gs, dA, bB int32
	var gt, gu, gv, gw, gx, gy, dB, dC, dD, E, bC, bD, an, bE, gz, gA int32
	var dE, gB, gC, bF, dF, gD, dG, gE, F, gF, gG, ao, gH, ap, gI, dH int32
	var aq, gJ, bG, G, dI, dJ, dK, dL, bH, dM, dN, dO, bI, dP, dQ, gK int32
	var Q, dR, gL, bJ int32
	var dS, q, dT, dU, dV, dW, dX, dY, dZ, d0, gM, gN, d1, gO, gP, gQ int64
	var r, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, gR, ec, ed, ee, gS int64
	var bK, ef, eg, eh, R, ei, ej, ek, el, bL, bM, t, bN, em, en, eo int64
	var S, ep, eq, er, es, bO, bP, H, gT, bQ, gU, bR, et int64
	var eu float64
	ev = m.G0
	u = ev - 32
	m.G0 = u
	bS = *(*int32)(unsafe.Add(a, _consts[43]))
	if bS != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bT = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = bT
	m.StepsLeft = b - 1
	Fn4405(m, bT, 4, 375, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[43]))
	ar = ey
O:
	if l0&3 == 0 {
		v = l0
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ez == 0 {
		goto P
	}
	T = l0 + 1
	if T&3 == 0 {
		v = T
		goto e
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if eA == 0 {
		I = T
		goto f
	}
	U = l0 + 2
	if U&3 == 0 {
		v = U
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if eB == 0 {
		I = U
		goto f
	}
	bU = 3
	V = l0 + bU
	if V&bU == 0 {
		v = V
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if eC == 0 {
		I = V
		goto f
	}
	as = l0 + 4
	if as&3 != 0 {
		I = as
		goto f
	}
	v = as
e:
	bV = v - 5
	bW = v - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = 4
	bY = bV + bX
	at = bW + bX
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	b0 = -2139062144
	if (16843008-bZ|bZ)&b0 == b0 {
		bV = bY
		bW = at
		goto Q
	}
	b1 = bY
	au = at
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 1
	b3 = b1 + b2
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eD != 0 {
		b1 = b3
		au = au + b2
		goto R
	}
	I = b3
f:
	W = I - l0
S:
	b4 = 0
	k = 5381
	av = b4
	J = b4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l0 + av
	b5 = W + J
	if 8 <= uint32(b5) {
		goto U
	}
	w = l0 - J
	switch b5 - 1 {
	case 0:
		goto V
	case 1:
		cb = k
		aA = w
		goto r
	case 2:
		goto W
	case 3:
		b9 = k
		ay = w
		goto s
	case 4:
		goto X
	case 5:
		b7 = k
		aw = w
		goto t
	case 6:
		goto Y
	default:
		aB = k
	}
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cf = ce + (eT|aB)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == -1 {
		goto ab
	}
	X = cg + ce
	eU = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if eU != aB|-2147483648 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aC == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if eV != W {
		goto m
	}
	m.StepsLeft = b - 1
	eW = Fn6380(m, aC+16, l0, W)
	a = m.M
	b = m.StepsLeft
	if eW == 0 {
		aD = X
		goto u
	}
m:
	cf = X + 12
	goto aa
n:
	m.G0 = u + 32
	m.StepsLeft = b
	return bJ
N:
	ar = bS
	goto O
a:
	m.StepsLeft = b
	return 0
P:
	W = 0
	goto S
ac:
	if aD != 0 {
		goto ad
	}
	eY = m.G0
	e = eY - 16
	m.G0 = e
	ch = 12
	p = u + ch
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cj != 0 {
		goto ae
	}
af:
	cl = 0
ag:
	if cl != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 6
	F = 0
o:
	m.G0 = e + 16
	if F == 0 {
		goto ai
	}
	gF = *(*int32)(unsafe.Add(a, _consts[43]))
	if l0&3 == 0 {
		G = l0
		goto g
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if gG == 0 {
		goto aj
	}
	ao = l0 + 1
	if ao&3 == 0 {
		G = ao
		goto g
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gH == 0 {
		Q = ao
		goto h
	}
	ap = l0 + 2
	if ap&3 == 0 {
		G = ap
		goto g
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gI == 0 {
		Q = ap
		goto h
	}
	dH = 3
	aq = l0 + dH
	if aq&dH == 0 {
		G = aq
		goto g
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if gJ == 0 {
		Q = aq
		goto h
	}
	bG = l0 + 4
	if bG&3 != 0 {
		Q = bG
		goto h
	}
	G = bG
g:
	dI = G - 5
	dJ = G - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 4
	dL = dI + dK
	bH = dJ + dK
	dM = *(*int32)(unsafe.Add(a, uint32(bH)))
	dN = -2139062144
	if (16843008-dM|dM)&dN == dN {
		dI = dL
		dJ = bH
		goto ak
	}
	dO = dL
	bI = bH
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 1
	dQ = dO + dP
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if gK != 0 {
		dO = dQ
		bI = bI + dP
		goto al
	}
	Q = dQ
h:
	dR = Q - l0
am:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = F
	m.StepsLeft = b - 1
	Fn4443(m, gF, l0, dR, u+16)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bJ = F
	goto n
U:
	eE = int32(*(*int8)(unsafe.Add(a, uint32(n+7))))
	eF = int32(*(*int8)(unsafe.Add(a, uint32(n+6))))
	eG = int32(*(*int8)(unsafe.Add(a, uint32(n+5))))
	eH = int32(*(*int8)(unsafe.Add(a, uint32(n+4))))
	eI = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	eK = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = 33
	b6 = 8
	k = eE + (eF+(eG+(eH+(eI+(eJ+(eK+(eL+k*o)*o)*o)*o)*o)*o)*o)*o
	av = av + b6
	J = J - b6
	goto T
v:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	aB = eS + cc*33
	goto Z
r:
	eR = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	cc = eR + cb*33
	cd = aA + 1
	goto v
w:
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	cb = eQ + ca*33
	aA = az + 1
	goto r
s:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	ca = eP + b9*33
	az = ay + 1
	goto w
x:
	eO = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	b9 = eO + b8*33
	ay = ax + 1
	goto s
t:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	b8 = eN + b7*33
	ax = aw + 1
	goto x
Y:
	eM = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	b7 = eM + k*33
	aw = l0 - J + 1
	goto t
V:
	cc = k
	cd = w
	goto v
W:
	ca = k
	az = w
	goto w
X:
	b8 = k
	ax = w
	goto x
u:
	goto ac
ab:
	aD = 0
	goto u
ad:
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	bJ = eX
	goto n
c:
	m.StepsLeft = b - 1
	Fn929(m, c)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	F = 0
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	goto c
z:
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dG = dF
	goto y
p:
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	goto c
i:
	bF = 1
	goto p
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = 8
	goto c
ao:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+Y<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(e+ch))) = e1 + e3
	cl = 1
	goto ag
ae:
	aE = cj - 1
	aF = ci
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = int32(uint32(aE+aF) >> 1)
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+Y<<3)))
	m.StepsLeft = b - 1
	ck = Fn969(m, l0, e0)
	a = m.M
	b = m.StepsLeft
	if ck < 0 {
		goto aq
	}
	if ck == 0 {
		goto ao
	}
	aG = aE
	aH = Y + 1
ar:
	if aH <= aG {
		aE = aG
		aF = aH
		goto ap
	}
	goto af
aq:
	aG = Y - 1
	aH = aF
	goto ar
ah:
	m.StepsLeft = b - 1
	c = Fn926(m, l0)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = f
	aJ = 8535269
	cm = 3
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cn == co {
		goto at
	}
	aL = cn - co
au:
	if aL == 0 {
		goto av
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if e8 != 1718180436 {
		goto A
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch aM - 50 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	if aM == 0 {
		Z = aM
		goto j
	}
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = 5
	goto c
az:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g = 16711935
	x = 8
	y = 24
	cw = base.I32_rotr(cv&g, x) | base.I32_rotr(cv, y)&g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	cx = base.I32_rotr(cu, y)&g | base.I32_rotr(cu&g, x)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cx
	aO = base.I32_rotr(aN, y)&g | base.I32_rotr(aN&g, x)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	cy = base.I32_rotr(ct, y)&g | base.I32_rotr(ct&g, x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cy
	cz = base.I32_rotr(cs, y)&g | base.I32_rotr(cs&g, x)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	cA = base.I32_rotr(cr, y)&g | base.I32_rotr(cr&g, x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	cB = f + 44
	if aN != 0 {
		goto aA
	}
	cC = cB
aB:
	j = cx*6 + cC + cw + cy<<3 + cz + cA
	aP = j
	aQ = 8562083
	cD = 5
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cE == cF {
		goto aD
	}
	cH = cE - cF
aE:
	if cH == 0 {
		goto q
	}
	aS = j
	aT = 8561609
	cI = 5
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cJ == cK {
		goto aG
	}
	cM = cJ - cK
aH:
	if cM == 0 {
		goto q
	}
	aV = j
	aW = 8561116
	cN = 5
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cO == cP {
		goto aJ
	}
	cR = cO - cP
aK:
	if cR == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	goto c
B:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(fb)
	if 4294967292 < uint32(cq-5) {
		goto az
	}
	goto A
at:
	aK = 1
	cp = cm - aK
	if cp != 0 {
		aI = aI + aK
		aJ = aJ + aK
		cm = cp
		goto as
	}
	aL = 0
	goto au
av:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(base.B2i32(e6 == 1))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+5)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	cq = e5 - 48
	goto B
j:
	e9 = 16191
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(e9)
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(fa)
	cq = Z
	goto B
ay:
	Z = 4
	goto j
ax:
	Z = 3
	goto j
aw:
	Z = 2
	goto j
q:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+40))
	h = 16711935
	z = 8
	A = 24
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(base.I32_rotr(cW&h, z) | base.I32_rotr(cW, A)&h)
	cX = base.I32_rotr(cV, A)&h | base.I32_rotr(cV&h, z)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(cX)
	cY = base.I32_rotr(aY, A)&h | base.I32_rotr(aY&h, z)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(cY)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(base.I32_rotr(cU, A)&h | base.I32_rotr(cU&h, z))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(base.I32_rotr(cT, A)&h | base.I32_rotr(cT&h, z))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(base.I32_rotr(cS, A)&h | base.I32_rotr(cS&h, z))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j + 20
	aZ = j + 44
	if aY == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	K = Fn4873(m, cY<<3)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if K == 0 {
		goto aM
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c0 = base.I32_wrap_i64(dS)
	a0 = c0 << 3
	if a0 != 0 {
		goto aN
	}
aO:
	a1 = a0 + aZ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1
	a2 = K - 8
	aa = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(aa)) < uint64(dS) {
		goto aQ
	}
	m.StepsLeft = b - 1
	a4 = Fn4873(m, c0)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if a4 == 0 {
		goto aR
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a5 != 0 {
		goto aS
	}
aT:
	c1 = a5 + a1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c1
	fe = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = c1
	c2 = a4
	c3 = K
	c4 = fe
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c3
	m.StepsLeft = b - 1
	L = Fn4873(m, c4*6)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = c5 * 6
	if a7 != 0 {
		goto aV
	}
aW:
	a8 = a7 + a6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	c6 = 1
	m.StepsLeft = b - 1
	c7 = Fn4880(m, c6, c5*20+40)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c7
	if c7 == 0 {
		di = L
		goto C
	}
	a9 = 0
	ba = a9
	B = a9
	bb = a9
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint64(base.I64_extend_i32_u(ba)) < uint64(gN) {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn4827(m, L)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	bd = Fn4873(m, ft)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bd
	if bd == 0 {
		goto aZ
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if be != 0 {
		goto a0
	}
a1:
	ab = be + a8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(d1 == 0) == 0 {
		goto a2
	}
	ad = ab
a3:
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(d9 == 0) == 0 {
		goto a4
	}
	ag = ad
a5:
	ec = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if ec == 0 {
		aj = ag
		goto D
	}
	m.StepsLeft = b - 1
	ah = Fn4873(m, base.I32_wrap_i64(ec))
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if ah == 0 {
		goto i
	}
	ed = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bk = base.I32_wrap_i64(ed)
	if bk != 0 {
		goto a6
	}
a7:
	dh = bk + ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dh
	ai = 0
	bl = 16
	ee = ed
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ee) <= uint64(base.I64_extend_i32_u(ai)) {
		goto a9
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ai))))
	*(*int32)(unsafe.Add(a, uint32(fF+bl))) = fG
	gS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ai = ai + 1
	bl = bl + 20
	ee = gS
	goto a8
aA:
	cC = cB + aO<<2 + aO
	goto aB
aD:
	aR = 1
	cG = cD - aR
	if cG != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cD = cG
		goto aC
	}
	cH = 0
	goto aE
aG:
	aU = 1
	cL = cI - aU
	if cL != 0 {
		aS = aS + aU
		aT = aT + aU
		cI = cL
		goto aF
	}
	cM = 0
	goto aH
aJ:
	aX = 1
	cQ = cN - aX
	if cQ != 0 {
		aV = aV + aX
		aW = aW + aX
		cN = cQ
		goto aI
	}
	cR = 0
	goto aK
aL:
	cZ = 0
	a6 = aZ
	c2 = cZ
	c3 = cZ
	c4 = cX
	goto aU
aM:
	dG = 1
	goto y
aN:
	base.MemoryCopy(m, K, aZ, a0)
	goto aO
aQ:
	a3 = a2 + 8
	q = *(*int64)(unsafe.Add(a, uint32(a3)))
	dT = 56
	dU = 65280
	dV = 40
	dW = 16711680
	dX = 24
	dY = 4278190080
	dZ = 8
	d0 = q<<(uint(dT)%64) | q&dU<<(uint(dV)%64) | (q&dW<<(uint(dX)%64) | q&dY<<(uint(dZ)%64)) | (int64(uint64(q)>>(uint(dZ)%64))&dY | int64(uint64(q)>>(uint(dX)%64))&dW | (int64(uint64(q)>>(uint(dV)%64))&dU | int64(uint64(q)>>(uint(dT)%64))))
	*(*int64)(unsafe.Add(a, uint32(a3))) = d0
	if aa == 0 {
		goto ba
	}
	gM = *(*int64)(unsafe.Add(a, uint32(a2)))
	if !(gM < d0) {
		dF = 2
		goto z
	}
ba:
	a2 = a3
	aa = aa + 1
	goto aP
aR:
	dF = 1
	goto z
aS:
	base.MemoryCopy(m, a4, a1, a5)
	goto aT
aV:
	base.MemoryCopy(m, L, a6, a7)
	goto aW
D:
	ak = -1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = ak + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+aj+2))))
	if fJ != 10 {
		ak = al
		goto bb
	}
	m.StepsLeft = b - 1
	am = Fn4880(m, 1, ak+2)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = am
	if al != 0 {
		goto bc
	}
bd:
	P = al + aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P + 2
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fL == 0 {
		goto be
	}
	fM = m.G0
	i = fM - 16
	m.G0 = i
	m.StepsLeft = b - 1
	l = Fn4880(m, 1, 48)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	d = i + 12
	m.StepsLeft = b - 1
	dj = Fn917(m, d)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj == 0 {
		goto b
	}
	bK = 0
	ef = 4294967296
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	switch fP - 43 {
	case 0:
		eg = ef
		goto E
	default:
		dl = bm
		eh = ef
	case 2:
		goto bf
	}
bg:
	R = -9999999
	m.StepsLeft = b - 1
	ei = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if ei == R {
		t = R
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if fQ != 58 {
		bp = bn
		bL = bK
		bM = bK
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
	m.StepsLeft = b - 1
	ej = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if ej == -9999999 {
		t = R
		goto k
	}
	ek = ej * 4294967236
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fR != 58 {
		bp = bo
		bL = ek
		bM = bK
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
	m.StepsLeft = b - 1
	el = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if el == -9999999 {
		t = R
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = fS
	bL = ek
	bM = el
F:
	if bp == dl {
		t = R
		goto k
	}
	t = eh * (bL + ei*4294963696 - bM) >> 32
k:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = t
	if t == -9999999 {
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if fU == 0 {
		s = l
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = t + 3600
	m.StepsLeft = b - 1
	dm = Fn917(m, d)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dm
	if dm == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if base.B2i32(bq == 0)|base.B2i32(bq == 44) != 0 {
		goto bh
	}
	bN = 0
	em = 4294967296
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	switch fW - 43 {
	case 0:
		en = em
		goto H
	default:
		dp = br
		eo = em
	case 2:
		goto bi
	}
bj:
	S = -9999999
	m.StepsLeft = b - 1
	ep = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if ep == S {
		H = S
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if fX != 58 {
		bu = bs
		bO = bN
		bP = bN
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
	m.StepsLeft = b - 1
	eq = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if eq == -9999999 {
		H = S
		goto l
	}
	er = eq * 4294967236
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if fY != 58 {
		bu = bt
		bO = er
		bP = bN
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	m.StepsLeft = b - 1
	es = Fn920(m, d)
	a = m.M
	b = m.StepsLeft
	if es == -9999999 {
		H = S
		goto l
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = fZ
	bO = er
	bP = es
I:
	if bu == dp {
		H = S
		goto l
	}
	H = eo * (bO + ep*4294963696 - bP) >> 32
l:
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = H
	if H == -9999999 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = dq
	ds = f0
bk:
	if ds&255 != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dr + 1
	dt = i + 12
	m.StepsLeft = b - 1
	du = Fn919(m, dt)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = du
	if du == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if f2 != 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dv + 1
	m.StepsLeft = b - 1
	dw = Fn919(m, dt)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = dw
	if dw == 0 {
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	if f5 == 0 {
		s = l
		goto G
	}
b:
	m.StepsLeft = b - 1
	Fn916(m, l)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	s = 0
G:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = s
	if s == 0 {
		goto an
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dx = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	gT = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bQ = gT
	bv = 8
	bw = dx
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == 0 {
		goto bm
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bx = f9 + bv
	ga = *(*int32)(unsafe.Add(a, uint32(bx-8)))
	if f7 != ga {
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx-4)))
	if dx != gb {
		goto J
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gd = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	ge = Fn6386(m, f8, gc+gd)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		dy = bw
		goto K
	}
J:
	bQ = bQ - 1
	bv = bv + 20
	bw = bw + 1
	goto bl
a9:
	m.StepsLeft = b - 1
	Fn4827(m, ah)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	aj = dh
	goto D
C:
	m.StepsLeft = b - 1
	Fn4827(m, di)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	bF = c6
	goto p
aY:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(fh+B))) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c8 = fi + B
	C = L + bb
	bc = 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(C+bc))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	c9 = 8
	fm = *(*int32)(unsafe.Add(a, uint32(c8)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	*(*int32)(unsafe.Add(a, uint32(c8))) = fj<<16 | fk<<24 | fl<<(uint(c9)%32) + fm<<(uint(bc)%32) + fn
	fo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	da = 4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(C+da))))
	*(*int32)(unsafe.Add(a, uint32(fo+B+da))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(C+5))))
	*(*int32)(unsafe.Add(a, uint32(fq+B+c9))) = fr
	ba = ba + bc
	B = B + 20
	bb = bb + 6
	goto aX
aZ:
	bF = 4
	goto p
a0:
	base.MemoryCopy(m, bd, a8, be)
	goto a1
a2:
	m.StepsLeft = b - 1
	N = Fn4873(m, base.I32_wrap_i64(d1)*12)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bf = db * 12
	if bf != 0 {
		goto bn
	}
bo:
	dc = bf + ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dc
	m.StepsLeft = b - 1
	dd = Fn4873(m, db<<4)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dd
	if dd == 0 {
		di = N
		goto C
	}
	bg = 0
	O = N
	ac = 8
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(base.I64_extend_i32_u(bg)) < uint64(gO) {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn4827(m, N)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ad = dc
	goto a3
bn:
	base.MemoryCopy(m, N, ab, bf)
	goto bo
bq:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bh = 8
	gP = int64(*(*int32)(unsafe.Add(a, uint32(O))))
	gQ = int64(*(*uint32)(unsafe.Add(a, uint32(O+4))))
	r = gP + gQ<<32
	d2 = 56
	d3 = 65280
	d4 = 40
	d5 = 16711680
	d6 = 24
	d7 = 4278190080
	d8 = 8
	*(*int64)(unsafe.Add(a, uint32(fx+ac-bh))) = r<<(uint(d2)%64) | r&d3<<(uint(d4)%64) | (r&d5<<(uint(d6)%64) | r&d7<<(uint(d8)%64)) | (int64(uint64(r)>>(uint(d8)%64))&d7 | int64(uint64(r)>>(uint(d6)%64))&d5 | (int64(uint64(r)>>(uint(d4)%64))&d3 | int64(uint64(r)>>(uint(d2)%64))))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+96))
	de = *(*int32)(unsafe.Add(a, uint32(O+bh)))
	df = 16711935
	*(*int32)(unsafe.Add(a, uint32(fy+ac))) = base.I32_rotr(de&df, bh) | base.I32_rotr(de, int32(24))&df
	bg = bg + 1
	O = O + 12
	ac = ac + 16
	goto bp
a4:
	m.StepsLeft = b - 1
	ae = Fn4873(m, base.I32_wrap_i64(d9))
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if ae == 0 {
		goto i
	}
	ea = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bi = base.I32_wrap_i64(ea)
	if bi != 0 {
		goto br
	}
bs:
	dg = bi + ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dg
	af = 0
	bj = 12
	eb = ea
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(af)) < uint64(eb) {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4827(m, ae)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	ag = dg
	goto a5
br:
	base.MemoryCopy(m, ae, ad, bi)
	goto bs
bu:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ae+af))))
	*(*int32)(unsafe.Add(a, uint32(fB+bj))) = fC
	gR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	af = af + 1
	bj = bj + 20
	eb = gR
	goto bt
a6:
	base.MemoryCopy(m, ah, ag, bk)
	goto a7
bc:
	base.MemoryCopy(m, am, aj+1, al)
	goto bd
d:
	if aL == 0 {
		goto bv
	}
	et = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = et
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = et
	m.StepsLeft = b - 1
	dE = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = 63
	*(*uint16)(unsafe.Add(a, uint32(dE))) = uint16(gC)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dE
	F = c
	goto o
be:
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	goto d
E:
	dk = bm + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	dl = dk
	eh = eg
	goto bg
bf:
	eg = -4294967296
	goto E
bh:
	dr = dn
	ds = bq
	goto bk
H:
	do = br + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	dp = do
	eo = en
	goto bj
bi:
	en = -4294967296
	goto H
bw:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = dy
	D = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gf = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if gf == -9999999 {
		goto bx
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dz == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gU = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bR = gU
	by = 8
	bz = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bR == 0 {
		goto bz
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bA = gm + by
	gn = *(*int32)(unsafe.Add(a, uint32(bA-8)))
	if gl != gn {
		goto L
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	if 1 != gp {
		goto L
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gr = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	gs = Fn6386(m, dz, gq+gr)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		dA = bz
		goto M
	}
L:
	bR = bR - 1
	by = by + 20
	bz = bz + 1
	goto by
K:
	goto bw
bm:
	dy = -9999999
	goto K
bx:
	gg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	gi = Fn928(m, c, gg, 0, gh)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(gk)+40)) = gi
	goto d
bA:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = dA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	gt = *(*int32)(unsafe.Add(a, uint32(bB)+44))
	if gt != -9999999 {
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	gv = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	m.StepsLeft = b - 1
	gw = Fn928(m, c, gu, 1, gv)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(gy)+44)) = gw
	goto d
M:
	goto bA
bz:
	dA = -9999999
	goto M
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(P+10)))
	dC = *(*int32)(unsafe.Add(a, uint32(P+6)))
	dD = *(*int32)(unsafe.Add(a, uint32(P+2)))
	E = 16711935
	bC = 8
	bD = 24
	eu = float64(100000)
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(dD&E, bC)|base.I32_rotr(dD, bD)&E), eu), float64(-90))
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(base.I32_rotr(dC, bD)&E|base.I32_rotr(dC&E, bC)), eu), float64(-180))
	an = base.I32_rotr(dB, bD)&E | base.I32_rotr(dB&E, bC)
	m.StepsLeft = b - 1
	bE = Fn4873(m, an+1)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bE
	if an != 0 {
		goto bB
	}
bC:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(an+bE))) = uint8(gA)
	F = c
	goto o
bB:
	base.MemoryCopy(m, bE, P+14, an)
	goto bC
ai:
	bJ = 0
	goto n
aj:
	dR = 0
	goto am
}
func Fn1582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cz, d, a4, cA, L, cB, cC, a5, a6, cD, a7, cE, o, N, O int32
	var cF, cG, a8, a9, cH, ba, cI, w, f, P, cJ, cK, bb, cL, cM, cN int32
	var p, Q, cO, cP, bc, bd, cQ, cR, be, bf, bg, bh, bi, av, aw, ax int32
	var ay, cS, cT, R, cU, cV, bj, S, i, T, bk, bl, bm, bn, j, bo int32
	var bp, bq, az, aA, U, aB, cW, br, V, aC, cX, bs, cY, bt, W, aD int32
	var cZ, bu, c0, bv, X, c1, c2, bw, c3, c4, c5, c6, bx, aE, x, v int32
	var c7, by, y, c8, bz, bA, Y, aF, c9, bB, da, bC, db, bD, dc, dd int32
	var bE, de, df, z, bF, dg, dh, di, dj, aG, k, l, n, Z, q, bG int32
	var aH, dk, dl, dm, bH, bI, r, bJ, bK, dn, do, bL, dp, A, g, aI int32
	var aa, dq, ab, aJ, dr, bM, ds, ac, aK, dt, bN, du, ad, ae, dv, dw int32
	var dx, dy, G, aL, bO, bP, bQ, bR, bS, aM, af, bT, bU, bV, bW, aN int32
	var aO, aP, c, aQ, ag, dz, aR, ah, dA, bX, dB, aS, ai, dC, bY, dD int32
	var aj, ak, dE, dF, dG, dH, bZ, dI, aT, dJ, H, aU, al, b0, b1, b2 int32
	var aV, s, am, aW, an, dK, aX, ao, dL, b3, dM, aY, ap, dN, b4, dO int32
	var aq, ar, dP, dQ, b5, dR, B, I, dS, b6, t, dT, b7, b8, b9, ca int32
	var cb, dU, cc, dV, as, dW, dX, cd, dY, dZ, ce, C, d0, cf, cg, ch int32
	var ci, cj, d1, ck, d2, aZ, D, d3, cl, cm, cn, d4, co, e, u, d5 int32
	var d6, cp, a0, a1, d7, at, cq, J, d8, a2, a3, cr, cs, E, au, d9 int32
	var ea, ct, F, eb, ec, ed, ee, ef, eg, K, eh, cu, ei, ej, ek, el int32
	var em, cv, en, cw, cx, cy int32
	_, _, _ = ec, ee, ej
	h = 0
	cz = m.G0
	d = cz - 32
	m.G0 = d
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a4-5) <= 4294967293 {
		goto G
	}
	L = l0 + 48
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch cB - 6 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a5 = 1
	m.StepsLeft = b - 1
	a6 = Fn678(m, L, a5)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if a6 == 0 {
		be = L
		bf = a5
		goto k
	}
	a7 = a6
J:
	o = a7
	N = 0
K:
	O = l0 - -64
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cF - 6 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	a8 = 2
	m.StepsLeft = b - 1
	a9 = Fn678(m, O, a8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if a9 == 0 {
		be = O
		bf = a8
		goto k
	}
	ba = a9
N:
	w = ba
	f = 0
O:
	P = l0 + 80
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch cJ - 4 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	}
	bb = 3
	m.StepsLeft = b - 1
	cL = Fn685(m, P, d+24, bb)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto l
	}
	bg = P
	bh = bb
	bi = 8
R:
	av = 9
	aw = bg
	ax = bi
	ay = bh
m:
	m.StepsLeft = b - 1
	Fn661(m, av, ay, 0, ax, aw)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	dg = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dg
	di = *(*int32)(unsafe.Add(a, uint32(N)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aG = 0
	k = aG
	l = aG
	n = aG
	Z = h
	q = dj
	bG = h
	aH = di
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == 0 {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if dk&4 != 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = Z
	bI = dm
	r = dl
	bJ = q + 24
U:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bK != 0 {
		goto V
	}
	cw = k
	cx = l
	cy = n
W:
	k = cw
	l = cx
	n = cy
	Z = bH
	q = bJ
	bG = r
	aH = aH - 1
	goto S
o:
	m.StepsLeft = b - 1
	Fn667(m, 3, 8471484, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto d
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	by = c7 + (aE - U)
	m.StepsLeft = b - 1
	y = Fn4876(m, 1, by, 24)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bz = 16
	bA = o + bz
	Y = y + bz
	if j != 0 {
		goto X
	}
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aF != 0 {
		goto Z
	}
	bB = h
aa:
	da = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = da - (j + U)
	if bC != 0 {
		goto ab
	}
ac:
	db = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+db))) = uint8(bD)
	if v == bD {
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dc&64 != 0 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = dd - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto d
p:
	aE = i
	x = bx
	v = 0
	goto f
ad:
	m.StepsLeft = b - 1
	Fn667(m, 4, 8471484, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
q:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T < 0 {
		goto ae
	}
	if uint32(T) < uint32(i) {
		goto af
	}
	bn = i
ag:
	j = bn
ah:
	bo = S - j + i
	bp = 0
	if bp < bo {
		goto ai
	}
	bq = bp
aj:
	if S < 0 {
		goto ak
	}
	az = S
al:
	if uint32(az) < uint32(i) {
		goto am
	}
	aA = i
an:
	if i < aA+j {
		goto ao
	}
	U = aA
ap:
	if f == 0 {
		bx = w
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cW&4 != 0 {
		goto aq
	}
	bt = 0
	W = bt
	aD = bt
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aB {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = cZ + aD
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if c0 != 0 {
		bv = W
		X = bu
		goto r
	}
	W = W + 1
	aD = aD + 24
	goto ar
as:
	if R != 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if R != 0 {
		goto at
	}
	bj = cV
au:
	S = bj
	goto q
av:
	if p != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	S = cU
	goto q
s:
	if o == 0 {
		z = R
		bF = h
		goto n
	}
	if p == 0 {
		goto as
	}
	goto o
aw:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = cT
	goto s
t:
	if o != 0 {
		goto av
	}
	z = h
	bF = 1
	goto n
G:
	m.StepsLeft = b - 1
	Fn660(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		av = 1
		aw = h
		ax = h
		ay = h
		goto m
	}
a:
	m.StepsLeft = b
	return
k:
	bg = be
	bh = bf
	bi = 26
	goto R
I:
	cE = *(*int32)(unsafe.Add(a, uint32(L)))
	o = h
	N = cE
	goto K
H:
	cC = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = cC
	goto J
M:
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	w = h
	f = cI
	goto O
L:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = cG
	goto N
u:
	if a4 == 3 {
		goto t
	}
	Q = l0 + 96
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch cO - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto ax
	case 6:
		goto aw
	}
	bc = 9
	bd = 4
	m.StepsLeft = b - 1
	cQ = Fn685(m, Q, d+20, bd)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		av = bc
		aw = Q
		ax = bc
		ay = bd
		goto m
	}
ay:
	R = 0
	goto s
l:
	p = 0
	goto u
P:
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cN
	goto l
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(P)))
	p = cK
	goto u
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cP
	goto ay
at:
	bj = 0
	goto au
ae:
	bk = T + i
	bl = 0
	if bl < bk {
		goto az
	}
	bm = bl
aA:
	j = bm
	goto ah
az:
	bm = bk
	goto aA
af:
	bn = T
	goto ag
ai:
	bq = bo
	goto aj
ak:
	az = bq
	goto al
am:
	aA = az
	goto an
ao:
	U = i - j
	goto ap
h:
	c5 = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = i
	x = c5
	v = 0
	goto f
r:
	if uint32(aB) <= uint32(bv) {
		goto h
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if c1 == 6 {
		goto aB
	}
	m.StepsLeft = b - 1
	bw = Fn4570(m, X)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aE = c4
	x = bw
	v = bw
	goto f
aq:
	br = 0
	V = br
	aC = br
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aB {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = cX + aC
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if cY != 0 {
		bv = V
		X = bs
		goto r
	}
	V = V + 1
	aC = aC + 16
	goto aC
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(X)))
	bx = c2
	goto p
X:
	base.MemoryCopy(m, Y, bA, j)
	goto Y
Z:
	if aF != 0 {
		goto aD
	}
aE:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = c9
	goto aa
aD:
	base.MemoryCopy(m, j+Y, x+16, aF)
	goto aE
ab:
	base.MemoryCopy(m, j+Y+bB, bA+j+U, bC)
	goto ac
T:
	bH = Z + 1
	bI = Z
	r = bG
	bJ = q + 16
	goto U
V:
	dn = *(*int32)(unsafe.Add(a, _consts[44]))
	if dn != 0 {
		goto d
	}
	if bK == 6 {
		goto aF
	}
	m.StepsLeft = b - 1
	bL = Fn4570(m, q)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	A = bL
	g = bL
aG:
	if p != 0 {
		goto aH
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if af < 0 {
		goto aI
	}
	if af < aM {
		goto aJ
	}
	bW = aM
aK:
	aN = k
	aO = bW
v:
	aP = aN
	c = aO
w:
	if z != 0 {
		goto aL
	}
	if bF != 0 {
		aT = l
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = dI
	aU = l
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = al + (H - c)
	b1 = 0
	if b1 < b0 {
		goto aM
	}
	b2 = b1
aN:
	if H < 0 {
		goto aO
	}
	aV = H
aP:
	if uint32(al) < uint32(aV+c) {
		goto aQ
	}
	s = aV
aR:
	am = al - s
	if f != 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = dZ + am
	m.StepsLeft = b - 1
	C = Fn4876(m, 1, ce, 24)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	cf = 16
	cg = g + cf
	ch = C + cf
	if c != 0 {
		goto aT
	}
aU:
	ci = ch + c
	cj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cj != 0 {
		goto aV
	}
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = d1 - (c + s)
	if ck == 0 {
		e = C
		u = n
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	base.MemoryCopy(m, ci+d2, c+cg+s, ck)
	e = C
	u = n
b:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d5)+16)) = uint8(d6)
	if r != 0 {
		goto aX
	}
	eg = m.G0
	K = eg - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eh&64 != 0 {
		goto aY
	}
	cu = 262
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cu
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ej = Fn4453(m, ei, bI, K)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.G0 = K + 16
y:
	if A == 0 {
		goto j
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if el&64 != 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	cv = em - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
j:
	cw = aP
	cx = aU
	cy = u
	goto W
aF:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	g = do
	goto aG
z:
	aP = aa
	c = 0
	goto w
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aI) < uint32(k) {
		goto a0
	}
	aa = aI
a1:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dq&4 != 0 {
		goto a2
	}
	ac = k
	aK = k * 24
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == aa {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bN = dt + aK
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bN+8))))
	if du != 0 {
		ad = ac
		ae = bN
		goto A
	}
	ac = ac + 1
	aK = aK + 24
	goto a3
a0:
	aa = k
	goto a1
A:
	if uint32(aI) <= uint32(ad) {
		aN = ad
		aO = 0
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if dv == 4 {
		goto a4
	}
	m.StepsLeft = b - 1
	dx = Fn4559(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	G = dx
a5:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G < 0 {
		goto a6
	}
	if G < aL {
		goto a7
	}
	bR = aL
a8:
	bS = bR
a9:
	aP = ad + 1
	c = bS
	goto w
a2:
	ab = k
	aJ = k << 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == aa {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = dr + aJ
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bM+8))))
	if ds != 0 {
		ad = ab
		ae = bM
		goto A
	}
	ab = ab + 1
	aJ = aJ + 16
	goto ba
a4:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	G = dw
	goto a5
a6:
	bO = G + aL
	bP = 0
	if bP < bO {
		goto bb
	}
	bQ = bP
bc:
	bS = bQ
	goto a9
bb:
	bQ = bO
	goto bc
a7:
	bR = G
	goto a8
aI:
	bT = aM + af
	bU = 0
	if bU < bT {
		goto bd
	}
	bV = bU
be:
	aN = k
	aO = bV
	goto v
bd:
	bV = bT
	goto be
aJ:
	bW = af
	goto aK
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = dJ
	aU = aT
	goto x
B:
	aT = ag
	goto i
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(aQ) < uint32(l) {
		goto bf
	}
	ag = aQ
bg:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if dz&4 != 0 {
		goto bh
	}
	aS = l * 24
	ai = l
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ai {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bY = dC + aS
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bY+8))))
	if dD != 0 {
		aj = ai
		ak = bY
		goto C
	}
	aS = aS + 24
	ai = ai + 1
	goto bi
bf:
	ag = l
	goto bg
C:
	if uint32(aQ) <= uint32(aj) {
		aT = aj
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if dE == 4 {
		goto bj
	}
	m.StepsLeft = b - 1
	dG = Fn4559(m, ak, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bZ = dG
bk:
	H = bZ
	aU = aj + 1
	goto x
bh:
	aR = l << 4
	ah = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ah {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bX = dA + aR
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bX+8))))
	if dB != 0 {
		aj = ah
		ak = bX
		goto C
	}
	aR = aR + 16
	ah = ah + 1
	goto bl
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(ak)))
	bZ = dF
	goto bk
aM:
	b2 = b0
	goto aN
aO:
	aV = b2
	goto aP
aQ:
	s = al - c
	goto aR
D:
	m.StepsLeft = b - 1
	D = Fn4876(m, 1, am, 24)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	cl = 16
	cm = D + cl
	cn = g + cl
	if c != 0 {
		goto bm
	}
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = d4 - (c + s)
	if co == 0 {
		e = D
		u = aZ
		goto b
	}
	base.MemoryCopy(m, c+cm, c+cn+s, co)
	e = D
	u = aZ
	goto b
E:
	aZ = an
	goto D
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aW) < uint32(n) {
		goto bo
	}
	an = aW
bp:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if dK&4 != 0 {
		goto bq
	}
	aY = n * 24
	ap = n
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == ap {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b4 = dN + aY
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b4+8))))
	if dO != 0 {
		aq = b4
		ar = ap
		goto F
	}
	aY = aY + 24
	ap = ap + 1
	goto br
bo:
	an = n
	goto bp
F:
	if uint32(aW) <= uint32(ar) {
		aZ = ar
		goto D
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if dP == 6 {
		goto bs
	}
	m.StepsLeft = b - 1
	b5 = Fn4570(m, aq)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	B = b5
	I = b5
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b6 = dS + am
	m.StepsLeft = b - 1
	t = Fn4876(m, 1, b6, 24)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	b7 = 16
	b8 = g + b7
	b9 = t + b7
	if c != 0 {
		goto bu
	}
bv:
	ca = b9 + c
	cb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cb != 0 {
		goto bw
	}
bx:
	dU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cc = dU - (c + s)
	if cc != 0 {
		goto by
	}
bz:
	as = ar + 1
	if B == 0 {
		e = t
		u = as
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dW&64 != 0 {
		e = t
		u = as
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	cd = dX - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		e = t
		u = as
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, B)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	e = t
	u = as
	goto b
bq:
	aX = n << 4
	ao = n
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == ao {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = dL + aX
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3+8))))
	if dM != 0 {
		aq = b3
		ar = ao
		goto F
	}
	aX = aX + 16
	ao = ao + 1
	goto bA
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	I = dQ
	goto bt
bu:
	base.MemoryCopy(m, b9, b8, c)
	goto bv
bw:
	base.MemoryCopy(m, ca, I+16, cb)
	goto bx
by:
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, ca+dV, c+b8+s, cc)
	goto bz
aT:
	base.MemoryCopy(m, ch, cg, c)
	goto aU
aV:
	base.MemoryCopy(m, ci, w+16, cj)
	goto aW
bm:
	base.MemoryCopy(m, cm, cn, c)
	goto bn
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < a0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if a0 <= 47 {
		goto bB
	}
bC:
	at = r + 16
	cq = d + 28
	J = 0
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a2 = base.B2i32(d8 == 45)
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(at+a2))))
	if base.B2i32(a3 == 48)&base.B2i32(2 <= uint32(a1)) != 0 {
		F = J
		goto c
	}
	cr = a1 - a2
	cs = 10
	if base.B2i32(cs < cr)|base.B2i32(cr == cs)&base.B2i32(51 <= a3) != 0 {
		F = J
		goto c
	}
	E = a3 - 48
	au = a2 + 1
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = E
	if a1 == au {
		goto bE
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	ct = (ea - 48) & 255
	if 9 < uint32(ct) {
		F = J
		goto c
	}
	E = E*10 + ct
	au = au + 1
	goto bD
e:
	m.StepsLeft = b - 1
	ee = Fn4437(m, cp, r, d)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto y
bB:
	if a0 != 45 {
		goto e
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if uint32((d7-58)&255) < 246 {
		goto e
	}
	goto bC
bF:
	if F == 0 {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ec = Fn4453(m, cp, eb, d)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto y
c:
	goto bF
bE:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if d9 == 45 {
		goto bG
	}
	if E < 0 {
		F = J
		goto c
	}
bH:
	F = 1
	goto c
bG:
	if E-1 < 0 {
		F = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0 - E
	goto bH
aY:
	cu = 6
	goto aZ
}
func Fn1615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cm, f, bc, bd, cn, aD, co, cp, be, bf, cq, ap, aq, bg, cr int32
	var bh, bi, cs, aE, aF, aG, aH, ct, ar, cu, cv, cw, aI, ac, bj, cx int32
	var cy, ad, cz, cA, A, aJ, cB, aK, cC, aL, cD, cE, cF, ae, bk, cG int32
	var bl, aM, as, cH, cI, cJ, bm, cK, bn, bo, bp, bq, at, cL, cM, cN int32
	var cO, br, cP, cQ, bs, cR, bt, cS, aN, cT, cU, cV, bu, au, cW, bv int32
	var U, B, af, V, cX, W, aO, X, J, cY, bw, ag, aP, bx, cZ, av int32
	var c0, ah, c1, c2, c3, aw, by, x, c4, c5, c6, c7, c8, aQ, bz, bA int32
	var ai, aR, c9, da, bB, bC, db, dc, dd, aS, aT, aU, aj, bD, bE, bF int32
	var bG, bH, bI, ax, Y, K, Z, q, bJ, bK, aV, bL, de, aW, bM, df int32
	var aX, bN, dg, dh, bO, bP, d, c, t, u, v, w, aY, ak, aa, aZ int32
	var bQ, di, bR, a0, bS, dj, L, a1, dk, bT, bU, ay, a2, dl, a3, a4 int32
	var N, al, O, am, bV, P, dm, az, bW, bX, dn, do, dp, dq, bY, bZ int32
	var dr, ds, b0, dt, g, j, h, k, Q, R, C, du, dv, dw, dx, b1 int32
	var b2, aA, b3, dy, dz, b4, b5, b6, a5, b7, l, n, o, p, dA, e int32
	var i, a6, S, y, D, dB, a7, b8, dC, dD, an, a8, dE, b9, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, r, s, ca, cb, cc, cd, ce, cf, z, a9 int32
	var cg, dN, ch, ba, E, F, G, H, I, ab, dO, dP, dQ, dR, bb, ci int32
	var cj, ck, aB, aC, ao, dS, dT, cl, dU int32
	_, _, _ = cD, cI, cM
	T = 0
	cm = m.G0
	f = cm - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bc-3) <= 4294967293 {
		goto E
	}
	aD = l0 + 48
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if co == 6 {
		goto F
	}
	be = 1
	m.StepsLeft = b - 1
	bf = Fn678(m, aD, be)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if bf != 0 {
		ap = bf
		goto p
	}
	aE = 9
	aF = aD
	aG = be
	aH = 4
q:
	m.StepsLeft = b - 1
	Fn661(m, aE, aG, 0, aH, aF)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
G:
	m.G0 = f + 16
	m.StepsLeft = b
	return
g:
	af = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	V = Fn4873(m, af&-8+24)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 94489280513
	W = V + 16
	if af != 0 {
		goto H
	}
I:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(af+W))) = uint8(aO)
	X = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	J = Fn4882(m, W, X)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if B != 0 {
		goto J
	}
	aT = aO
	aU = T
	aj = T
K:
	bD = X - 1
	bE = aT
	bF = aT
	bG = 0
	bH = W
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 0
	ax = bE
	Y = bF
	K = bI
	Z = bG
	q = bH
	bJ = bI
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(Z) {
		ab = Y
		goto f
	}
	bK = Z + J
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	switch aV - 60 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	if aV == 0 {
		aB = K
		aC = q
		goto j
	}
N:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aV)
P:
	aB = K
	aC = q + 1
j:
	K = aB
	Z = Z + 1
	q = aC
	goto r
k:
	bv = 0
	U = bv
	B = bv
	goto g
l:
	cW = *(*int32)(unsafe.Add(a, uint32(au)+12))
	U = cW
	B = au + 16
	goto g
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bu != 0 {
		au = bu
		goto l
	}
	U = bg
	B = T
	goto g
R:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	aI = cw
	ac = cv
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 0 {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aN == 0 {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+cT)+16)) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = cV
	goto l
E:
	bd = 1
	m.StepsLeft = b - 1
	Fn660(m, bd, 2)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn == 0 {
		aE = bd
		aF = T
		aG = T
		aH = 0
		goto q
	}
a:
	m.StepsLeft = b
	return
p:
	if bc == 1 {
		goto k
	}
	aq = l0 - -64
	bg = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch cr - 1 {
	case 0:
		U = bg
		B = T
		goto g
	default:
	case 5:
		goto Q
	case 6:
		goto R
	}
	bh = 2
	m.StepsLeft = b - 1
	bi = Fn678(m, aq, bh)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if bi != 0 {
		au = bi
		goto l
	}
	aE = 9
	aF = aq
	aG = bh
	aH = 27
	goto q
F:
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	ap = cp
	goto p
T:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac+8))))
	if bj != 6 {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if cz&64 != 0 {
		A = ad
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA + 1
	A = ad
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ == 0 {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = cB + 1
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aK) < uint32(cC) {
		ae = aK
		bk = aJ
		goto W
	}
	aL = aK
X:
	m.StepsLeft = b - 1
	cD = Fn4905(m, f+8, aL, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = aL
	bk = cF
W:
	cG = 60
	*(*uint8)(unsafe.Add(a, uint32(ae+bk+15))) = uint8(cG)
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	as = aM + ae
	cH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cH) <= uint32(as) {
		goto Y
	}
	bn = ae
	bo = bl
Z:
	if aM != 0 {
		goto aa
	}
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = as
	at = as + 1
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cL) <= uint32(at) {
		goto ac
	}
	br = bq
ad:
	cP = 62
	*(*uint8)(unsafe.Add(a, uint32(br+at+15))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = at
	bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bs&64 != 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	bt = cR - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto h
	}
	if bs&128 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn4827(m, A)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
h:
	aI = aI - 1
	ac = ac + (cu<<1&8 ^ 24)
	goto S
U:
	if bj == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	cx = Fn4570(m, ac)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	A = cx
	goto s
V:
	aL = 1
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn4905(m, f+8, as, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = cK
	bo = bm
	goto Z
aa:
	bp = 16
	base.MemoryCopy(m, bn+bo+bp, A+bp, aM)
	goto ab
ac:
	m.StepsLeft = b - 1
	cM = Fn4905(m, f+8, at, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = cO
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6405(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
H:
	base.MemoryCopy(m, W, ap+16, af)
	goto I
af:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q - W
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ao == 0 {
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if dS&64 != 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	cl = dT - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cl
	if cl != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, ao)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto G
J:
	bw = U + B
	ag = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = B + ag
	if uint32(bw) <= uint32(aP) {
		aw = aO
		goto t
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[45]))))
	if bx != cZ {
		goto ah
	}
	ag = ag + 1
	goto ag
t:
	if aw != 0 {
		goto ai
	}
	by = B
aj:
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c4 != 0 {
		goto ak
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aQ = c8 + 1024
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aQ
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(aQ) < uint32(bz) {
		goto al
	}
	bA = aQ
am:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bA
	ai = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if ai != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	db = Fn4837(m, x, 23)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aS = db
u:
	aT = aS
	aU = aw
	aj = by
	goto K
ao:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(av+U))) = uint8(c3)
	aw = av
	goto t
ah:
	m.StepsLeft = b - 1
	av = Fn4873(m, U+1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if ag != 0 {
		goto ap
	}
aq:
	ah = aP
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw) <= uint32(ah) {
		goto ao
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(ah+(av-B)))) = uint8(c2)
	ah = ah + 1
	goto ar
ap:
	base.MemoryCopy(m, av, B, ag)
	goto aq
ai:
	by = aw
	goto aj
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+208))
	m.StepsLeft = b - 1
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aS = c6
	goto u
al:
	bA = bz
	goto am
as:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aR != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(x)+112)) = aR
	aS = ai
	goto u
at:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+1020))
	bB = c9 ^ (da ^ (ai + 1020))
	bC = 16711935
	if aR != base.I32_rotr(bB&bC, int32(8))|base.I32_rotr(bB, int32(24))&bC {
		goto as
	}
	goto au
v:
	bE = ci
	bF = cj
	bG = w + 1
	bH = ck
	goto L
n:
	ci = L
	cj = L
	ck = bb
	goto v
f:
	if uint32(q) < uint32(W+X) {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn4827(m, J)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if ab != 0 {
		goto ax
	}
ay:
	if aU != 0 {
		goto az
	}
w:
	goto af
x:
	d = 0
	c = bO
	t = bP
	u = K
	v = 60
	w = Z + 1
	aY = bJ
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(w) {
		ab = c
		goto f
	}
	ak = w + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	switch aa - 33 {
	case 0:
		goto aA
	case 1, 6:
		goto aB
	case 2, 3, 4, 5:
		z = d
		goto d
	default:
	}
	switch aa - 60 {
	case 0:
		goto aC
	case 1:
		z = d
		goto d
	case 2:
		goto aD
	case 3:
		goto aE
	default:
	}
	if aa != 0 {
		z = d
		goto d
	}
	E = d
	F = c
	G = t
	H = u
	I = v
e:
	d = E
	c = F
	t = G
	u = H
	v = I
	w = w + 1
	goto o
O:
	if K != 0 {
		goto aF
	}
	dh = 62
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dh)
	aB = 0
	aC = q + 1
	goto j
M:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if base.B2i32(bL != 32)&base.B2i32(uint32((bL-14)&255) < 251) == 0 {
		goto aG
	}
	if aj == 0 {
		goto aH
	}
	aW = ax - Y
	if 1023 <= aW {
		goto aI
	}
	aX = ax
	bN = Y
aJ:
	dg = 60
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dg)
	bO = bN
	bP = aX + 1
	goto x
aG:
	de = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(de)
	goto P
aH:
	bO = Y
	bP = ax
	goto x
aI:
	m.StepsLeft = b - 1
	bM = Fn4874(m, Y, aW+1024)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aX = bM + aW
	bN = bM
	goto aJ
aF:
	aB = K - 1
	aC = q
	goto j
d:
	if aj == 0 {
		E = z
		F = c
		G = t
		H = u
		I = v
		goto e
	}
	a9 = t - c
	if 1023 <= a9 {
		goto aK
	}
	ch = c
	ba = t
aL:
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(aa)
	E = z
	F = ch
	G = ba + 1
	H = u
	I = v
	goto e
aB:
	if d == 0 {
		goto aM
	}
	if d != aa {
		goto aN
	}
	cf = 0
aO:
	z = cf
	goto d
y:
	ax = c
	Y = c
	K = cd
	Z = ce
	bJ = aY
	goto r
z:
	cd = cb
	ce = cc + 2
	goto y
aA:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	if dA != 60 {
		z = d
		goto d
	}
	e = d
	i = u
	a6 = w + 3
	S = w
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == bD {
		ab = c
		goto f
	}
	y = S + (J - 5)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	if base.B2i32(D != 34)&base.B2i32(D != 39) == 0 {
		goto aQ
	}
	if D == 45 {
		goto aR
	}
	if base.B2i32(D == 101)|base.B2i32(D == 69) != 0 {
		goto aS
	}
	if D != 62 {
		r = e
		s = i
		goto c
	}
	if i != 0 {
		goto aT
	}
	a7 = 0
	if e == a7 {
		cb = a7
		cc = S
		goto z
	}
	r = e
	s = a7
c:
	ca = 1
	e = r
	i = s
	a6 = a6 + ca
	S = S + ca
	goto aP
aE:
	if w <= 0 {
		z = d
		goto d
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	if dt != 60 {
		z = d
		goto d
	}
	g = d
	j = u
	h = v
	k = 0
	Q = w
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == bD {
		ab = c
		goto f
	}
	R = Q + J
	C = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	switch C - 34 {
	case 0, 5:
		goto aV
	case 1, 2, 3, 4:
		l = g
		n = j
		o = h
		p = k
		goto b
	case 6:
		goto aW
	case 7:
		goto aX
	default:
	}
	if C == 62 {
		goto aY
	}
	if base.B2i32(C != 76)&base.B2i32(C != 108)|base.B2i32(uint32(Q) < 4) != 0 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if du|32 != 109 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(R-1))))
	if dv|32 != 120 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(R-2))))
	if dw != 63 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(R-3))))
	if dx != 60 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	d = g
	u = j
	v = h
	w = Q + 2
	aY = 1
	goto o
aD:
	if u != 0 {
		goto aZ
	}
	if d != 0 {
		goto a0
	}
	if aY&255 == 0 {
		goto A
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	if di != 45 {
		goto A
	}
	bR = 0
	E = bR
	F = c
	G = t
	H = bR
	I = 62
	goto e
aC:
	if d != 0 {
		E = d
		F = c
		G = t
		H = u
		I = v
		goto e
	}
	aZ = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if base.B2i32(bQ != 32)&base.B2i32(uint32((bQ-14)&255) < 251) == aZ {
		z = aZ
		goto d
	}
	E = aZ
	F = c
	G = t
	H = u + 1
	I = v
	goto e
aZ:
	E = d
	F = c
	G = t
	H = u - 1
	I = v
	goto e
a0:
	E = d
	F = c
	G = t
	H = 0
	I = v
	goto e
A:
	if aj == 0 {
		goto a1
	}
	a0 = t - c
	if a0 < 1023 {
		goto a2
	}
	m.StepsLeft = b - 1
	bS = Fn4874(m, c, a0+1024)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	L = bS
	a1 = a0 + bS
a3:
	dk = 62
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(dk)
	bT = a1 + 1
	if bT == L {
		bb = q
		goto n
	}
	bU = 1
	ay = bT - L
	m.StepsLeft = b - 1
	a2 = Fn4873(m, ay+bU)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a3 = 0
	a4 = L - bU
	N = a2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = a3
	O = a4
	am = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am&1 == 0 {
		goto a4
	}
	dn = 62
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(dn)
	m.StepsLeft = b - 1
	do = Fn6401(m, aj, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4827(m, a2)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		bb = q
		goto n
	}
	if ay != 0 {
		goto a5
	}
a6:
	bb = ay + q
	goto n
a1:
	ci = t
	cj = c
	ck = q
	goto v
a2:
	L = c
	a1 = t
	goto a3
a7:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(az)
	b0 = 1
	a3 = b0
	a4 = P
	N = N + b0
	goto B
a8:
	switch az - 60 {
	case 0:
		goto a9
	case 1:
		goto C
	case 2:
		O = P
		am = 1
		goto i
	default:
	}
	if az != 47 {
		goto C
	}
	bY = 0
	bZ = 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dr == 60 {
		al = bZ
		O = P
		am = bY
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if ds == 62 {
		al = bZ
		O = P
		am = bY
		goto i
	}
C:
	goto a7
a4:
	bV = 1
	P = O + bV
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[45]))))
	bW = az - 9
	if base.B2i32(23 < uint32(bW))|base.B2i32(bV<<(uint(bW)%32)&8388639 == 0) != 0 {
		goto a8
	}
	bX = base.B2i32(al == 1)
	al = bX
	O = P
	am = bX
	goto i
a5:
	base.MemoryCopy(m, q, L, ay)
	goto a6
a9:
	dq = 60
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(dq)
	a3 = al
	a4 = P
	N = N + 1
	goto B
b:
	g = l
	j = n
	h = o
	k = p
	Q = Q + 1
	goto aU
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dz == 92 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	b4 = 92
	b5 = h & 255
	if b5 == b4 {
		goto ba
	}
	b6 = C
bb:
	if C != b5 {
		goto bc
	}
	a5 = 0
bd:
	if g == 0 {
		goto be
	}
	if g != C {
		goto bf
	}
	b7 = 0
bg:
	l = b7
	n = j
	o = a5
	p = k
	goto b
aY:
	if j != 0 {
		goto bh
	}
	aA = 0
	if g|k != 0 {
		l = g
		n = aA
		o = h
		p = k
		goto b
	}
	b3 = 0
	if h&255 == 34 {
		goto bi
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dy != 63 {
		l = 0
		n = aA
		o = h
		p = b3
		goto b
	}
	cb = aA
	cc = Q
	goto z
aX:
	b2 = h & 255
	if base.B2i32(b2 == 34)|base.B2i32(b2 == 39) != 0 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	l = g
	n = j
	o = 41
	p = k - 1
	goto b
aW:
	b1 = h & 255
	if base.B2i32(b1 == 34)|base.B2i32(b1 == 39) != 0 {
		l = g
		n = j
		o = h
		p = k
		goto b
	}
	l = g
	n = j
	o = 40
	p = k + 1
	goto b
bh:
	l = g
	n = j - 1
	o = h
	p = k
	goto b
bi:
	l = 0
	n = aA
	o = 34
	p = b3
	goto b
ba:
	b6 = b4
	goto bb
bc:
	a5 = b6
	goto bd
be:
	l = C
	n = j
	o = a5
	p = k
	goto b
bf:
	b7 = g
	goto bg
aS:
	if uint32(S) < 6 {
		r = e
		s = i
		goto c
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dH|32 != 112 {
		r = e
		s = i
		goto c
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	if dI|32 != 121 {
		r = e
		s = i
		goto c
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	if dJ|32 != 116 {
		r = e
		s = i
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if dK|32 != 99 {
		r = e
		s = i
		goto c
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if dL|32 != 111 {
		r = e
		s = i
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dM|32 != 100 {
		r = e
		s = i
		goto c
	}
	d = e
	u = i
	v = 33
	w = S + 2
	goto o
aR:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dC != 45 {
		r = e
		s = i
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	if dD != 33 {
		r = e
		s = i
		goto c
	}
	an = a6
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = an - 1
	if uint32(X) <= uint32(a8) {
		ab = c
		goto f
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a8+J))))
	if base.B2i32(dE != 62)|e|base.B2i32(uint32(a8) < 2) != 0 {
		goto D
	}
	b9 = an + J
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b9-2))))
	if dF != 45 {
		goto D
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b9-3))))
	if dG == 45 {
		cd = i
		ce = an
		goto y
	}
D:
	an = an + 1
	goto bj
bk:
	if e != D {
		goto bl
	}
	b8 = 0
bm:
	r = b8
	s = i
	goto c
aQ:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	if dB == 92 {
		r = e
		s = i
		goto c
	}
	if e != 0 {
		goto bk
	}
	r = D
	s = i
	goto c
aT:
	r = e
	s = i - 1
	goto c
bl:
	b8 = e
	goto bm
aM:
	z = aa
	goto d
aN:
	cf = d
	goto aO
aK:
	m.StepsLeft = b - 1
	cg = Fn4874(m, c, a9+1024)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ch = cg
	ba = cg + a9
	goto aL
av:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dO)
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4827(m, ab)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4827(m, aU)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bh, c, ar, bi, U, bj, as, bk, bl, V, at, bm, bn, bo, C int32
	var bp, au, bq, br, av, D, bs, bt, bu, aw, W, w, bv, X, ax, ay int32
	var az, bw, d, Y, E, bx, e, by, bz, f, bA, aA, aB, aC, aD, aE int32
	var bB, aF, aG, bC, bD, p, bE, bF, q, aH, bG, aI, bH, bI, i, bJ int32
	var aJ, F, x, G, bK, bL, bM, aK, bN, aL, bO, bP, j, bQ, aM, H int32
	var y, I, bR, bS, bT, aN, bU, bV, bW, bX, aO, bY, bZ, aP, Z, aa int32
	var b0, J, K, aQ, b1, aR, b2, aS, aT, b3, b4, b5, k, b6, aU, L int32
	var N, aV, ab, b7, b8, b9, aW, ca, aX, aY, cb, cc, cd, l, ce, aZ int32
	var O, P, a0, ac, cf, cg, a1, ch, ci, cj, r, s, a2, z, ck, a3 int32
	var cl, cm, cn, n, co, a4, a5, Q, ad, R, cp, ae, cq, cr, a6, A int32
	var cs, a7, ct, cu, cv, o, cw, a8, a9, S, af, T, cx, ag, cy, cz int32
	var ba, cA, cB, cC, cD, cE, cF, bb, bc, ah, ai, aj, ak, cG int32
	var t, g, bd, al, be, am, h, u, v, bf, an, cH, cI, ao, cJ, cK float64
	var bg, ap, cL, cM, aq, cN, cO, cP float64
	_, _, _ = bW, ci, cC
	B = 0
	bh = m.G0
	c = bh - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar&-2 != 2 {
		goto o
	}
	U = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((bj-4)&255) <= 2 {
		goto p
	}
	as = 1
	m.StepsLeft = b - 1
	bk = Fn690(m, U, c+252, as)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		bb = U
		bc = as
		goto g
	}
q:
	V = l0 - -64
	at = 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((bm-4)&255) <= uint32(at) {
		goto r
	}
	m.StepsLeft = b - 1
	bn = Fn690(m, V, c+248, 2)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		bb = V
		bc = at
		goto g
	}
s:
	if ar == 2 {
		goto h
	}
	C = l0 + 80
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bp&254 == 4 {
		goto t
	}
	au = 3
	m.StepsLeft = b - 1
	bq = Fn689(m, C, c+244, au)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto h
	}
	ah = 22
	ai = C
	aj = au
	ak = 9
i:
	m.StepsLeft = b - 1
	Fn661(m, ak, aj, 0, ah, ai)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		ah = 0
		ai = B
		aj = B
		ak = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	ah = 24
	ai = bb
	aj = bc
	ak = 9
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = U
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = V
	goto s
j:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	e = Fn1759(m, bx, 1, c+212, c+216)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	f = Fn1759(m, bz, 2, c+196, c+200)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if base.B2i32(5 < uint32(e))|base.B2i32(6 <= uint32(f)) == 0 {
		goto u
	}
	if base.B2i32(5 < uint32(f))&base.B2i32(6 <= uint32(e)) == 0 {
		goto v
	}
	if Y != 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+248))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+16)))
	if uint32(q) < uint32(p) {
		goto x
	}
	if uint32(p) < uint32(q) {
		goto y
	}
	m.StepsLeft = b - 1
	aN = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 6
	bV = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bV
	m.StepsLeft = b - 1
	bW = Fn4452(m, aN, c+224)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
k:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if bs == 5 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	if w < 0 {
		goto A
	}
	X = w
B:
	ax = X
	ay = int32(uint32(w) >> 31)
	am = base.F64_convert_i32_u(X)
	az = 0
C:
	if base.F64_ne(am, float64(0)) != 0 {
		d = ax
		Y = az
		E = ay
		h = am
		goto j
	}
	m.StepsLeft = b - 1
	Fn668(m, 3, 8564805, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if av != 0 {
		D = av
		goto k
	}
	d = 1
	Y = 0
	E = B
	h = float64(1)
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = C
	D = C
	goto k
z:
	t = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto D
	}
	if base.F64_ne(t, t) != 0 {
		goto E
	}
	aw = base.F64_lt(t, float64(0))
	if aw != 0 {
		goto F
	}
	g = t
G:
	if base.F64_gt(g, float64(2.147483647e+09))|base.F64_lt(g, float64(-2.147483648e+09)) != 0 {
		goto H
	}
	W = base.I32_trunc_sat_f64_s(g)
I:
	ax = W
	ay = aw
	am = g
	az = base.F64_ne(base.F64_convert_i32_s(W), g)
	goto C
D:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8511333, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8511295, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
F:
	g = base.F64_neg(t)
	goto G
H:
	bd = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bd)), g)
	if base.F64_lt(al, float64(0)) != 0 {
		goto J
	}
	be = al
K:
	W = base.I32_trunc_sat_f64_u(be)
	goto I
J:
	be = base.F64_add(base.F64_ceil(al), bd)
	goto K
A:
	if w != -2147483648 {
		X = 0 - w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = -2147483648
	m.StepsLeft = b - 1
	Fn668(m, 3, 8516904, c+192)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8569895, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8426970, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
d:
	aQ = 5
	if Y|(base.B2i32(K == aQ)|base.B2i32(J == aQ)) == 1 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	s = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if s < r {
		goto M
	}
	if r < s {
		goto N
	}
	m.StepsLeft = b - 1
	ba = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 4
	cB = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = cB
	m.StepsLeft = b - 1
	cC = Fn4452(m, ba, c+224)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
u:
	J = e
	K = f
	goto d
f:
	b0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if b0 != 0 {
		goto b
	}
	J = Z
	K = aa
	goto d
l:
	Z = aP
	aa = f
	goto f
v:
	if uint32(e) <= 5 {
		goto O
	}
	if 5 < uint32(f) {
		aP = e
		goto l
	}
	aB = 4
	if e == 7 {
		aP = aB
		goto l
	}
	aC = aB
	aD = f
	aE = 8564416
P:
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, aE, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Z = aC
	aa = aD
	goto f
O:
	aA = 4
	if f == 7 {
		Z = e
		aa = aA
		goto f
	}
	aC = e
	aD = aA
	aE = 8564549
	goto P
Q:
	aO = 0
	m.StepsLeft = b - 1
	Fn6150(m, aO, 2, 8564314, aO)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if bZ != 0 {
		goto b
	}
	J = 4
	K = aF
	goto d
w:
	aF = 4
	aG = 6
	if base.B2i32(e == aG)|base.B2i32(f == aG) != 0 {
		goto Q
	}
	J = 4
	K = aF
	goto d
x:
	aH = p - q
	if aH < d {
		goto c
	}
	bG = base.I32_div_s(aH, d)
	m.StepsLeft = b - 1
	aI = Fn4409(m, bG+1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	m.StepsLeft = b - 1
	Fn4415(m, aI)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = p
	x = aJ
	G = bJ + aJ<<4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(q <= F) {
		*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
		bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
		bM = *(*int32)(unsafe.Add(a, uint32(i)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = bM - bL + x
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F&255<<2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	F = F - d
	x = x + 1
	G = G + 16
	goto R
y:
	if E != 0 {
		goto e
	}
	aK = q - p
	if aK < d {
		goto c
	}
	bN = base.I32_div_s(aK, d)
	m.StepsLeft = b - 1
	aL = Fn4409(m, bN+1)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	m.StepsLeft = b - 1
	Fn4415(m, aL)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = p
	y = aM
	I = bQ + aM<<4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(H <= q) {
		*(*int32)(unsafe.Add(a, uint32(j)+36)) = y
		*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
		bS = *(*int32)(unsafe.Add(a, uint32(j)+20))
		*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
		bT = *(*int32)(unsafe.Add(a, uint32(j)+24))
		*(*int32)(unsafe.Add(a, uint32(j)+24)) = bT - bS + y
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H&255<<2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	H = H + d
	y = y + 1
	I = I + 16
	goto S
L:
	u = *(*float64)(unsafe.Add(a, uint32(c)+216))
	v = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_gt(u, v) != 0 {
		goto T
	}
	if base.F64_lt(u, v) != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a1 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 5
	cP = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(c)+224)) = cP
	m.StepsLeft = b - 1
	ci = Fn4452(m, a1, c+224)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
T:
	bf = base.F64_sub(u, v)
	if base.F64_lt(bf, h) != 0 {
		goto c
	}
	an = base.F64_add(base.F64_div(bf, h), float64(1))
	if base.F64_ge(an, float64(3.3554432e+07)) != 0 {
		goto V
	}
	aR = 0
	m.StepsLeft = b - 1
	cH = Fn1425(m, an, aR, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aS = base.I32_trunc_sat_f64_u(cH)
	m.StepsLeft = b - 1
	aT = Fn4409(m, aS)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	m.StepsLeft = b - 1
	b4 = Fn4416(m, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cI = *(*float64)(unsafe.Add(a, uint32(c)+216))
	L = b6 + aU<<4
	N = aR
	ao = cI
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(N) {
		goto m
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_ge(ao, cJ) == 0 {
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(L))) = ao
	*(*int32)(unsafe.Add(a, uint32(L+8))) = 5
	cK = *(*float64)(unsafe.Add(a, uint32(c)+216))
	aV = N + 1
	L = L + 16
	N = aV
	ao = base.F64_sub(cK, base.F64_mul(h, base.F64_convert_i32_u(aV)))
	goto W
V:
	*(*int64)(unsafe.Add(a, uint32(c+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+24))) = h
	*(*float64)(unsafe.Add(a, uint32(c+16))) = u
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(an, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4375(m, 8475667, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	ab = N + aU
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ab
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab + (b8 - b7)
	goto b
m:
	goto X
U:
	if E != 0 {
		goto e
	}
	bg = base.F64_sub(v, u)
	if base.F64_lt(bg, h) != 0 {
		goto c
	}
	ap = base.F64_add(base.F64_div(bg, h), float64(1))
	if base.F64_ge(ap, float64(3.3554432e+07)) != 0 {
		goto Y
	}
	aW = 0
	m.StepsLeft = b - 1
	cL = Fn1425(m, ap, aW, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aX = base.I32_trunc_sat_f64_u(cL)
	m.StepsLeft = b - 1
	aY = Fn4409(m, aX)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	m.StepsLeft = b - 1
	cc = Fn4416(m, aY)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cM = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = ce + aZ<<4
	P = aW
	aq = cM
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) <= uint32(P) {
		goto n
	}
	cN = *(*float64)(unsafe.Add(a, uint32(c)+200))
	if base.F64_le(aq, cN) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(O))) = aq
	*(*int32)(unsafe.Add(a, uint32(O+8))) = 5
	a0 = P + 1
	cO = *(*float64)(unsafe.Add(a, uint32(c)+216))
	O = O + 16
	P = a0
	aq = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(a0)), cO)
	goto Z
Y:
	*(*int64)(unsafe.Add(a, uint32(c+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(c+72))) = h
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_add(ap, float64(-3.3554432e+07))
	m.StepsLeft = b - 1
	Fn4375(m, 8475667, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	ac = P + aZ
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ac
	cf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ac + (cg - cf)
	goto b
n:
	goto aa
M:
	a2 = r - s
	if uint32(a2) < uint32(d) {
		goto c
	}
	z = base.I32_div_u_s(a2, d)
	if 33554431 <= uint32(z) {
		goto ab
	}
	m.StepsLeft = b - 1
	a3 = Fn4409(m, z+1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	m.StepsLeft = b - 1
	cm = Fn4416(m, a3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a5 = 0
	Q = co + a4<<4
	ad = a5
	R = a5
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(z) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	ae = R + a4
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ae
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	cr = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ae + (cr - cq)
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(c+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+120))) = base.I64_extend_i32_u(z)
	*(*int32)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = base.I64_extend_i32_u(z - 33554431)
	m.StepsLeft = b - 1
	Fn4375(m, 8565212, c+96)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + cp
	Q = Q + 16
	ad = ad - d
	R = R + 1
	goto ac
N:
	if E != 0 {
		goto e
	}
	a6 = s - r
	if uint32(a6) < uint32(d) {
		goto c
	}
	A = base.I32_div_u_s(a6, d)
	if 33554431 <= uint32(A) {
		goto ae
	}
	m.StepsLeft = b - 1
	a7 = Fn4409(m, A+1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	m.StepsLeft = b - 1
	cu = Fn4416(m, a7)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a9 = 0
	S = cw + a8<<4
	af = a9
	T = a9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(A) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	ag = T + a8
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = ag
	cy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ag
	cz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ag + (cz - cy)
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(c+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(c+168))) = base.I64_extend_i32_u(A)
	*(*int32)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = base.I64_extend_i32_u(A - 33554431)
	m.StepsLeft = b - 1
	Fn4375(m, 8565212, c+144)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = af + cx
	S = S + 16
	af = af + d
	T = T + 1
	goto af
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, cU, c, av, cV, aw, l, n, s, j, V, cW, bh, W, ax, X int32
	var cX, bi, Y, ay, Z, cY, az, aa, aA, ab, cZ, bj, bk, x, y, L int32
	var c0, ac, aB, c1, bl, bm, bn, bo, aC, bp, aD, D, E, ad, bq, c2 int32
	var br, bs, F, c3, c4, c5, aE, bt, bu, bv, bw, c6, aF, aG, bx, N int32
	var c7, c8, c9, q, t, z, G, u, ae, by, da, aH, aI, aJ, aK, bz int32
	var bA, bB, bC, bD, bE, bF, bG, db, aL, O, bH, aM, bI, bJ, dc, bK int32
	var bL, dd, bM, de, bN, df, dg, dh, aN, bO, di, dj, v, H, af, dk int32
	var bP, bQ, bR, bS, bT, dl, P, aO, bU, aP, bV, bW, dm, bX, bY, dn int32
	var bZ, do, b0, b1, dp, dq, aQ, aR, aS, aT, aU, aV, aW, aX, ag, A int32
	var Q, f, k, aY, w, p, r, aZ, dr, b2, b3, ds, e, dt, g, R int32
	var b4, b5, ah, B, b6, du, d, dv, dw, dx, dy, b7, dz, I, a0, dA int32
	var b8, dB, dC, dD, b9, dE, dF, dG, dH, dI, S, dJ, ca, ai, aj, cb int32
	var cc, dK, ak, cd, a1, ce, cf, dL, dM, dN, dO, dP, cg, ch, al, am int32
	var ci, cj, dQ, a2, ck, cl, an, dR, dS, dT, dU, ao, cm, cn, dV, T int32
	var co, a3, dW, a4, cp, a5, cq, dX, J, a6, dY, cr, dZ, d0, cs, d1 int32
	var d2, d3, d4, ct, d5, cu, d6, cv, cw, d7, d8, cx, cy, cz, d9, ea int32
	var cA, eb, ec, o, ed, ap, ee, aq, ef, cB, ar, eg, a7, K, cC, cD int32
	var cE, cF, a8, cG, cH, cI, a9, cJ, cK, eh, U, cL, ba, bb, as, bc int32
	var bd, be, cM, ei, ej, ek, el, em, cN, en, eo, ep, eq, er, cO, es int32
	var et, eu, ev, ew, cP, ex, ey, ez, eA, eB, cQ, eC, eD, eE, eF, eG int32
	var cR, eH, bf, eI, eJ, h, i, cS, eK, at, au, eL, eM, eN, cT int32
	var eO, eP, C float64
	_ = dY
	bg = 0
	cU = m.G0
	c = cU - 656
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bg
	m.StepsLeft = b - 1
	av = Fn4863(m)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 1030792151040
	*(*int64)(unsafe.Add(a, uint32(av))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = av
	aw = c + 144 | 1
	l = l1
	n = -1
	s = bg
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto x
	}
y:
	if n < 0 {
		goto z
	}
	if l4 != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	m.StepsLeft = b - 1
	Fn4375(m, 8457820, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
c:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn4827(m, eM)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cT = 0
B:
	m.G0 = c + 656
	m.StepsLeft = b
	return cT
a:
	m.StepsLeft = b
	return 0
e:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	l = eL
	n = at
	s = au
	goto w
b:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = h + cS
	eK = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eK - cS
	at = n
	au = i
	goto e
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if dr == 108 {
		goto C
	}
	e = aZ
D:
	dt = base.B2i32(Q == -1)
	g = ag + dt
	if Q == -1 {
		goto E
	}
	R = Q
F:
	if l3 <= R {
		goto G
	}
	b5 = 0
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	B = ah & 255
	b6 = 2
	if base.B2i32(w == b5)|base.B2i32(A != -1)|base.B2i32(uint32(B-71) < uint32(b6))|base.B2i32(uint32(B-103) < uint32(b6)) == b5 {
		goto H
	}
	d = l2 + R<<4
	switch B - 98 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3, 4, 5, 6:
		goto n
	case 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 21:
		bf = ah
		goto j
	case 13:
		goto L
	case 17:
		goto M
	case 19:
		goto N
	case 22:
		goto O
	default:
	}
	if uint32(B-69) < 4 {
		goto n
	}
	if B == 37 {
		goto P
	}
	if B == 88 {
		goto Q
	}
	if B != 0 {
		bf = ah
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if dv != 0 {
		bf = 0
		goto j
	}
	m.StepsLeft = b - 1
	Fn4375(m, 8471427, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
k:
	ag = aQ
	A = aR
	Q = aS
	f = aT
	k = aU
	aY = aV
	w = 0
	p = aW
	r = aX
	goto i
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dk != 46 {
		goto R
	}
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = af + bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bQ - bP
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if bR == 42 {
		goto S
	}
	b0 = 0
	if 9 < uint32((bR-48)&255) {
		goto T
	}
	m.StepsLeft = b - 1
	b1 = Fn2743(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if 0 <= b1 {
		ag = v
		A = b1
		Q = N
		f = z
		k = G
		aY = b0
		w = 1
		p = H
		r = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2147483647
	m.StepsLeft = b - 1
	Fn4375(m, 8517178, c+96)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
U:
	m.StepsLeft = b - 1
	Fn4375(m, 8439470, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bO
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+bO)+16)) = uint8(di)
	cT = aN
	goto B
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3 + l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4 + n + 1
	m.StepsLeft = b - 1
	Fn4374(m, 8457964, c+16)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
V:
	if F == j {
		goto W
	}
	m.StepsLeft = b - 1
	Fn2746(m, c+120, c+124, j, F-j)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aE = F
	bt = l + j - F
X:
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bt - bu
	bv = aE + bu
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	if bw == 37 {
		goto Y
	}
	aF = 32
	if uint32((bw|aF-97)&255) < 26 {
		goto Z
	}
	m.StepsLeft = b - 1
	N = Fn2742(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if N == -2 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	q = c9
	t = c8
	z = aF
	G = 1
	u = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch ae - 39 {
	case 0:
		goto ab
	case 1, 2, 5, 7, 8:
		goto o
	case 3:
		goto ac
	case 4:
		goto ad
	case 6:
		bz = q
		bA = 0
		bB = t
		bC = z
		bD = u
		goto ae
	case 9:
		goto af
	default:
	}
	if ae != 32 {
		goto o
	}
af:
	aH = q
	aI = t
	aJ = ae
	aK = u
p:
	bz = aH
	bA = G
	bB = aI
	bC = aJ
	bD = aK
ae:
	bE = 1
	q = bz + bE
	t = bB - bE
	z = bC
	G = bA
	u = bD
	goto aa
x:
	j = *(*int32)(unsafe.Add(a, uint32(c)+132))
	V = 0
	if base.B2i32(j&3 == V)|base.B2i32(l == V) == V {
		goto ag
	}
	x = j
	y = l
	L = base.B2i32(l != V)
f:
	if L == 0 {
		goto q
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(37 == c0)|base.B2i32(uint32(y) < 4) == 0 {
		goto ah
	}
	bp = x
	aD = y
ai:
	if aD == 0 {
		goto q
	}
	D = bp
	E = aD
d:
	ad = D
	bq = E
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 37 == c2 {
		goto ak
	}
	br = 1
	bs = bq - br
	if bs != 0 {
		ad = ad + br
		bq = bs
		goto aj
	}
q:
	F = 0
al:
	if F != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn2746(m, c+120, c+124, j, l)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto y
ag:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cW == 37 {
		goto am
	}
	bh = 1
	W = l - bh
	ax = 0
	X = j + bh
	if base.B2i32(X&3 == ax)|base.B2i32(W == ax) != 0 {
		x = X
		y = W
		L = base.B2i32(W != ax)
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cX == 37 {
		D = X
		E = W
		goto d
	}
	bi = 2
	Y = l - bi
	ay = 0
	Z = j + bi
	if base.B2i32(Z&3 == ay)|base.B2i32(Y == ay) != 0 {
		x = Z
		y = Y
		L = base.B2i32(Y != ay)
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cY == 37 {
		D = Z
		E = Y
		goto d
	}
	az = 3
	aa = l - az
	aA = 0
	ab = j + az
	if base.B2i32(ab&az == aA)|base.B2i32(aa == aA) != 0 {
		x = ab
		y = aa
		L = base.B2i32(aa != aA)
		goto f
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cZ == 37 {
		D = ab
		E = aa
		goto d
	}
	bj = 4
	bk = l - bj
	x = j + bj
	y = bk
	L = base.B2i32(bk != 0)
	goto f
am:
	D = j
	E = l
	goto d
ah:
	ac = x
	aB = y
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bl = c1 ^ 623191333
	bm = -2139062144
	if (16843008-bl|bl)&bm != bm {
		D = ac
		E = aB
		goto d
	}
	bn = 4
	bo = ac + bn
	aC = aB - bn
	if 3 < uint32(aC) {
		ac = bo
		aB = aC
		goto an
	}
	bp = bo
	aD = aC
	goto ai
ak:
	F = ad
	goto al
W:
	aE = j
	bt = l
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2747(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	h = bv
	i = s
	goto b
Z:
	aG = 0
	bx = 1
	aQ = s
	aR = aG
	aS = -1
	aT = aF
	aU = bx
	aV = bx
	aW = aG
	aX = aG
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = q
	if 9 < uint32((ae-48)&255) {
		goto ao
	}
	m.StepsLeft = b - 1
	bN = Fn2743(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if 0 <= bN {
		v = s
		H = bN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 2147483647
	m.StepsLeft = b - 1
	Fn4375(m, 8517213, c - -64)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
ac:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t - bF
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = q + bF
	m.StepsLeft = b - 1
	bG = Fn2742(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	switch bG + 2 {
	case 0:
		goto c
	case 1:
		goto ap
	default:
		aL = s
		O = bG
	}
aq:
	if l3 <= O {
		goto ar
	}
	aM = l2 + O<<4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if bI == 10 {
		goto as
	}
	bK = aM
	bL = bI
at:
	if bL&255 != 4 {
		goto au
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 0 <= bM {
		v = aL
		H = bM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2147483647
	m.StepsLeft = b - 1
	Fn4375(m, 8517213, c+112)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto c
ad:
	aH = q
	aI = t
	aJ = z
	aK = 1
	goto p
ab:
	if uint32(t) < 2 {
		goto U
	}
	by = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aH = q + by
	aI = t - by
	aJ = da
	aK = u
	goto p
ap:
	aL = s + 1
	O = s
	goto aq
ar:
	if O < n {
		goto av
	}
	bH = O
aw:
	at = bH
	au = aL
	goto e
av:
	bH = n
	goto aw
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	bK = bJ + 8
	bL = dc
	goto at
au:
	m.StepsLeft = b - 1
	Fn4375(m, 8441070, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
ao:
	v = s
	H = 0
	goto l
R:
	aQ = v
	aR = 0
	aS = N
	aT = z
	aU = G
	aV = 1
	aW = H
	aX = u
	goto k
S:
	bS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bQ - bS
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = af + bS
	m.StepsLeft = b - 1
	bT = Fn2742(m, c+132, c+128)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	switch bT + 2 {
	case 0:
		goto c
	case 1:
		goto ax
	default:
		P = bT
		aO = v
	}
ay:
	if l3 <= P {
		goto az
	}
	aP = l2 + P<<4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if bV == 10 {
		goto aA
	}
	bX = aP
	bY = bV
aB:
	if bY&255 != 4 {
		goto aC
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if -2 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2147483647
	m.StepsLeft = b - 1
	Fn4375(m, 8517142, c+80)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto c
ax:
	P = v
	aO = v + 1
	goto ay
az:
	if P < n {
		goto aE
	}
	bU = P
aF:
	at = bU
	au = aO
	goto e
aE:
	bU = n
	goto aF
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(aP)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+16)))
	bX = bW + 8
	bY = dm
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4375(m, 8441041, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto c
aD:
	ag = aO
	A = bZ
	Q = N
	f = z
	k = G
	aY = 0
	w = 1
	p = H
	r = u
	goto i
T:
	aQ = v
	aR = 0
	aS = N
	aT = z
	aU = G
	aV = b0
	aW = H
	aX = u
	goto k
C:
	b2 = 1
	b3 = aZ + b2
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b3
	ds = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ds - b2
	e = b3
	goto D
E:
	R = ag
	goto F
G:
	if R < n {
		goto aG
	}
	b4 = R
aH:
	at = b4
	au = g
	goto e
aG:
	b4 = n
	goto aH
H:
	m.StepsLeft = b - 1
	Fn4375(m, 8538287, 0)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
P:
	m.StepsLeft = b - 1
	Fn2747(m, c+120, c+124, 37)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	h = e
	i = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	m.StepsLeft = b - 1
	Fn4375(m, 8575606, c+32)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto c
I:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eD == 4 {
		goto aI
	}
	m.StepsLeft = b - 1
	eF = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cR = eF
aJ:
	m.StepsLeft = b - 1
	Fn2749(m, c+120, c+124, cR, p, base.I32_extend8_s(f), k, 1, 10157792, w)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	h = e
	i = g
	goto b
Q:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ey == 4 {
		goto aK
	}
	m.StepsLeft = b - 1
	eA = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cQ = eA
aL:
	m.StepsLeft = b - 1
	Fn2749(m, c+120, c+124, cQ, p, base.I32_extend8_s(f), k, 4, 10157824, w)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	h = e
	i = g
	goto b
O:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if et == 4 {
		goto aM
	}
	m.StepsLeft = b - 1
	ev = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	cP = ev
aN:
	m.StepsLeft = b - 1
	Fn2749(m, c+120, c+124, cP, p, base.I32_extend8_s(f), k, 4, 10157792, w)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	h = e
	i = g
	goto b
L:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if eo == 4 {
		goto aO
	}
	m.StepsLeft = b - 1
	eq = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cO = eq
aP:
	m.StepsLeft = b - 1
	Fn2749(m, c+120, c+124, cO, p, base.I32_extend8_s(f), k, 3, 10157792, w)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	h = e
	i = g
	goto b
J:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ej == 4 {
		goto aQ
	}
	m.StepsLeft = b - 1
	el = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cN = el
aR:
	m.StepsLeft = b - 1
	Fn2747(m, c+120, c+124, base.I32_extend8_s(cN))
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	h = e
	i = g
	goto b
n:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dS == 5 {
		goto aS
	}
	m.StepsLeft = b - 1
	eP = Fn4569(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ao = dU
	C = eP
aT:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cm
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(cm)
	if aY != 0 {
		T = 6
		goto r
	}
	if A < 54 {
		goto aU
	}
	cn = 53
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn6150(m, 0, 8, 8416197, c+48)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	T = cn
r:
	if base.F64_ne(C, C) != 0 {
		goto aV
	}
	if base.F64_eq(base.F64_abs(C), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aW
	}
	J = ao & 255
	switch J - 69 {
	case 0, 1:
		goto s
	case 2, 3:
		goto t
	default:
	}
	a6 = 0
	switch J - 101 {
	case 0, 1:
		goto s
	case 2, 3:
		goto t
	default:
		bc = a6
		bd = a6
		be = a6
	}
u:
	cM = 0
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, bc, p, cM, base.I32_extend8_s(f), k, bd, be, cM, r)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h = e
	i = g
	goto b
N:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dM == 4 {
		goto aX
	}
	m.StepsLeft = b - 1
	dO = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cg = dO
aY:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(ch)
	al = cg
	am = ch
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 10
	cj = base.I32_div_u_s(al, ci)
	dQ = cj*246 + al + 48
	*(*uint8)(unsafe.Add(a, uint32(c+am+642))) = uint8(dQ)
	a2 = am - 1
	if uint32(al) < uint32(ci) {
		goto a0
	}
	if am != -498 {
		al = cj
		am = a2
		goto aZ
	}
a0:
	if k != 0 {
		goto a1
	}
	ck = 32
a2:
	if f&255 == 48 {
		goto a3
	}
	cl = f
a4:
	an = 0
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, c+a2+643, p, 0, base.I32_extend8_s(cl), k, an-a2, an, an, an)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h = e
	i = g
	goto b
K:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dF == 4 {
		goto a5
	}
	m.StepsLeft = b - 1
	dH = Fn4559(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	S = dH
a6:
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+643)) = uint8(dJ)
	ca = S >> 31
	ai = S ^ ca - ca
	aj = 498
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = 10
	cc = base.I32_div_u_s(ai, cb)
	dK = cc*246 + ai + 48
	*(*uint8)(unsafe.Add(a, uint32(c+144+aj))) = uint8(dK)
	ak = aj - 1
	if uint32(ai) < uint32(cb) {
		goto a8
	}
	if 2 < uint32(aj+1) {
		ai = cc
		aj = ak
		goto a7
	}
a8:
	if S < 0 {
		goto a9
	}
	if r == 0 {
		goto ba
	}
	cd = 43
bb:
	*(*uint8)(unsafe.Add(a, uint32(c+144+ak))) = uint8(cd)
	a1 = ak
bc:
	if k != 0 {
		goto bd
	}
	ce = 32
be:
	if f&255 == 48 {
		goto bf
	}
	cf = f
bg:
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, c+144+a1, p, 0, base.I32_extend8_s(cf), k, 499-a1, int32(uint32(S)>>31), 0, r)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	h = e
	i = g
	goto b
M:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dx == 6 {
		goto bh
	}
	m.StepsLeft = b - 1
	b7 = Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	I = b7
	a0 = b7
bi:
	dA = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	b8 = 0
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, a0+16, p, A, base.I32_extend8_s(f), k, dA, b8, w, b8)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if I == 0 {
		h = e
		i = g
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if dC&64 != 0 {
		h = e
		i = g
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	b9 = dD - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		h = e
		i = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, I)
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
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	I = 0
	a0 = dy
	goto bi
a5:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	S = dG
	goto a6
a9:
	cd = 45
	goto bb
ba:
	a1 = ak + 1
	goto bc
bd:
	ce = f
	goto be
bf:
	cf = ce
	goto bg
aX:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = dN
	goto aY
a1:
	ck = f
	goto a2
a3:
	cl = ck
	goto a4
aS:
	eO = *(*float64)(unsafe.Add(a, uint32(d)))
	ao = ah
	C = eO
	goto aT
aU:
	T = A
	goto r
aV:
	co = 3
	a3 = 0
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, 8535710, co, a3, base.I32_extend8_s(f), k, co, a3, a3, r)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	h = e
	i = g
	goto b
aW:
	a4 = base.F64_lt(C, float64(0))
	if a4 != 0 {
		goto bj
	}
	cp = 8538843
bk:
	if a4 != 0 {
		goto bl
	}
	a5 = 3
bm:
	cq = 0
	m.StepsLeft = b - 1
	Fn2748(m, c+120, c+124, cp, a5, cq, base.I32_extend8_s(f), k, a5, a4, cq, r)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	h = e
	i = g
	goto b
bj:
	cp = 8538842
	goto bk
bl:
	a5 = 4
	goto bm
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = as
	bc = ba
	bd = as
	be = bb
	goto u
t:
	cv = 1
	if uint32(T) <= uint32(cv) {
		goto bn
	}
	cw = T
bo:
	if ao&223 == 71 {
		goto bp
	}
	cx = 46
bq:
	if uint32(J) < 73 {
		goto br
	}
	cy = 101
bs:
	m.StepsLeft = b - 1
	cz = Fn308(m, C, cw, base.I32_extend8_s(cx), cy, aw)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(ea)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if cA == 45 {
		goto bt
	}
	if r == 0 {
		o = cz
		goto v
	}
	ec = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ec)
	o = c + 144
v:
	if o&3 == 0 {
		K = o
		goto g
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ed == 0 {
		goto bu
	}
	ap = o + 1
	if ap&3 == 0 {
		K = ap
		goto g
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ee == 0 {
		U = ap
		goto h
	}
	aq = o + 2
	if aq&3 == 0 {
		K = aq
		goto g
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ef == 0 {
		U = aq
		goto h
	}
	cB = 3
	ar = o + cB
	if ar&cB == 0 {
		K = ar
		goto g
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if eg == 0 {
		U = ar
		goto h
	}
	a7 = o + 4
	if a7&3 != 0 {
		U = a7
		goto h
	}
	K = a7
g:
	cC = K - 5
	cD = K - 4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = cC + cE
	a8 = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(a8)))
	cH = -2139062144
	if (16843008-cG|cG)&cH == cH {
		cC = cF
		cD = a8
		goto bv
	}
	cI = cF
	a9 = a8
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 1
	cK = cI + cJ
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if eh != 0 {
		cI = cK
		a9 = a9 + cJ
		goto bw
	}
	U = cK
h:
	cL = U - o
bx:
	ba = o
	bb = base.B2i32(cA == 45)
	as = cL
	goto m
s:
	dY = base.B2i32(J == 102)
	if J == 102 {
		goto by
	}
	cr = ao
bz:
	if J == 102 {
		goto bA
	}
	cs = 46
bB:
	m.StepsLeft = b - 1
	d1 = Fn859(m, base.I32_extend8_s(cr), C, 0, T, base.I32_extend8_s(cs), c+139, aw, c+140)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+139)))
	if d3 == 1 {
		goto bC
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r == 0 {
		goto bD
	}
	d6 = 43
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(d6)
	ba = c + 144
	bb = 0
	as = cu + 1
	goto m
by:
	cr = 70
	goto bz
bA:
	dZ = *(*int32)(unsafe.Add(a, _consts[48]))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	cs = d0
	goto bB
bC:
	d4 = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(d4)
	ct = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ba = c + 144
	bb = ct
	as = d5 + ct
	goto m
bD:
	bc = d1
	bd = cu
	be = 0
	goto u
bn:
	cw = cv
	goto bo
bp:
	d7 = *(*int32)(unsafe.Add(a, _consts[48]))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	cx = d8
	goto bq
br:
	cy = 69
	goto bs
bt:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+139)) = uint8(eb)
	o = aw
	goto v
bu:
	cL = 0
	goto bx
aQ:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = ek
	goto aR
aO:
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	cO = ep
	goto aP
aM:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = eu
	goto aN
aK:
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = ez
	goto aL
aI:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = eE
	goto aJ
}
func Fn2834(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, aq, C, ar, s, as, at, D, E, au, F, G, H, I, av int32
	var t, J, K, L, d, aw, k, u, f, c, g, N, p, ax, v, h int32
	var O, i, e, w, ay, P, Q, az, R, S, aA, T, U, aB, V, W int32
	var aC, X, Y, aD, Z, aa, aE, x, ab, aF, j, ac, aG, ad, ae, aH int32
	var af, aI, ag, ah, aJ, aK, aL, ai, aj, aM, ak, al, y, q, am, aN int32
	var r, aO, aP, l, aQ, aR, n, aS, aT, o, aU, an, aV, aW, z, aX int32
	var ao int32
	var ap float64
	A = 0
	B = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != B {
		goto g
	}
	s = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 6 {
		goto h
	}
	D = 1
	m.StepsLeft = b - 1
	E = Fn678(m, s, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E != 0 {
		t = E
		goto b
	}
	F = s
	G = 9
	H = D
	I = 4
i:
	m.StepsLeft = b - 1
	Fn661(m, G, H, 0, I, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	J = t + 16
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = int32(uint32(K) >> 1)
	m.StepsLeft = b - 1
	d = Fn4876(m, L, 3, 64)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L*3 + 46
	k = K + J
	u = d + 16
	f = u
	c = J
	g = 45
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c+3) < uint32(k) {
		goto j
	}
	if uint32(c) < uint32(k) {
		goto k
	}
	q = f
	am = g
l:
	if uint32(am) <= 44 {
		goto m
	}
	r = q
n:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aO)
	aP = 2656
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aP)
	l = r + 2 - u
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn4877(m, d, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	z = n
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aX&64 != 0 {
		goto p
	}
	ao = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	m.StepsLeft = b
	return
g:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		F = A
		G = B
		H = A
		I = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	t = at
	goto b
j:
	N = c + g
	if uint32(N) <= uint32(k) {
		v = N
		h = g
		goto e
	}
	p = k - c
	ax = base.I32_rem_u_s(p, int32(3))
	if ax == 0 {
		goto r
	}
	ap = float64(3)
	v = c + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(p), ap)), ap))
	h = p
e:
	if h != 0 {
		goto s
	}
	O = 96
t:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
	i = f + 2
	e = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = i - 1
	if uint32(e) < uint32(v) {
		goto v
	}
	if h != 45 {
		f = w
		c = e
		g = h
		goto c
	}
	aE = 10
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aE)
	f = i
	c = e
	g = h
	goto c
r:
	v = k
	h = p
	goto e
s:
	O = h&63 + 32
	goto t
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = int32(uint32(ay) >> 2)
	if P != 0 {
		goto w
	}
	Q = 96
x:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = 4
	S = e + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = az<<(uint(R)%32)&48 | int32(uint32(aA)>>(uint(R)%32))
	if T != 0 {
		goto y
	}
	U = 96
z:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = 2
	W = e + V
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = aB<<(uint(V)%32)&60 | int32(uint32(aC)>>6)
	if X != 0 {
		goto A
	}
	Y = 96
B:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(Y)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Z = aD & 63
	if Z != 0 {
		goto C
	}
	aa = 96
D:
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(aa)
	i = i + 4
	e = e + 3
	goto u
w:
	Q = P + 32
	goto x
y:
	U = T + 32
	goto z
A:
	Y = X + 32
	goto B
C:
	aa = Z + 32
	goto D
k:
	x = k - c
	ab = 96
	if g == 45 {
		goto E
	}
	j = f
	ac = g
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ad = int32(uint32(aG) >> 2)
	if ad != 0 {
		goto G
	}
	ae = 96
H:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	af = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ag = aH<<(uint(af)%32)&48 | int32(uint32(aI)>>(uint(af)%32))
	if ag != 0 {
		goto I
	}
	ah = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ah)
	if x <= 1 {
		goto K
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ai = aK<<2&60 | int32(uint32(aL)>>6)
	if ai != 0 {
		goto L
	}
	aj = 96
M:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aj)
	if x == 2 {
		y = ab
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ak = aM & 63
	if ak != 0 {
		goto N
	}
	al = 96
O:
	y = al
f:
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(y)
	q = j + 4
	am = ac
	goto l
E:
	aF = x&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aF)
	j = f + 1
	ac = 0
	goto F
G:
	ae = ad + 32
	goto H
I:
	ah = ag + 32
	goto J
K:
	aJ = 96
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aJ)
	y = ab
	goto f
L:
	aj = ai + 32
	goto M
N:
	al = ak + 32
	goto O
m:
	aN = 10
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aN)
	r = q + 1
	goto n
d:
	m.StepsLeft = b - 1
	o = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	an = l + 1
	if an != 0 {
		goto P
	}
Q:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aV&64 == 0 {
		goto R
	}
S:
	z = o
	goto o
P:
	base.MemoryCopy(m, o+16, u, an)
	goto Q
R:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW - 1
	goto S
p:
	ao = 6
	goto q
}
func Fn2849(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, fw, c, cw, bg, fx, bh, fy, fz, cx, cy, fA, A, bi, bj, fB int32
	var R, fC, fD, fE, S, bk, bl, fF, fG, fH, fI, fJ, cz, fK, T, bm int32
	var cA, fL, cB, bn, cC, au, av, fM, cD, fN, fO, cE, bo, cF, bp, U int32
	var cG, cH, cI, fP, fQ, V, bq, cJ, fR, cK, br, cL, aw, ax, fS, cM int32
	var fT, fU, cN, bs, cO, bt, W, cP, cQ, cR, X, ay, B, cS, fV, C int32
	var h, fW, bu, fX, fY, fZ, Y, bv, az, cT, cU, f0, bw, f1, aA, f2 int32
	var aB, f3, aC, f4, bx, D, cV, cW, cX, cY, by, cZ, c0, c1, bz, c2 int32
	var c3, f5, Z, c4, bA, bB, t, c5, c6, c7, aD, f6, bC, aa, u, bD int32
	var c8, c9, da, db, f7, bE, f8, dc, dd, f9, de, df, dg, bF, ga, gb int32
	var gc, g, ab, bG, dh, di, gd, ge, E, dj, k, gf, gg, aE, gh, aF int32
	var gi, dk, aG, gj, bH, F, dl, dm, dn, do, bI, dp, dq, dr, bJ, ds int32
	var dt, gk, ac, ad, du, gl, gm, dv, gn, gp, dw, gq, gr, gs, dx, aH int32
	var gt, gu, dy, gv, ae, gw, dz, gx, bK, i, gy, gz, gA, v, dA, dB int32
	var dC, bL, e, af, d, dD, gB, gC, gD, bM, gE, gF, ag, gG, aI, gH int32
	var aJ, gI, dE, aK, gJ, bN, G, dF, dG, dH, dI, bO, dJ, dK, dL, bP int32
	var dM, dN, gK, ah, bQ, dO, q, aL, gL, aM, bR, aN, gM, aO, bS, aP int32
	var gN, dP, aQ, bT, aR, gO, dQ, w, x, ai, gP, aS, bU, gQ, dR, dS int32
	var dT, dU, bV, dV, bW, H, I, aT, dW, gR, dX, dY, aU, aj, dZ, d0 int32
	var aV, aW, gS, gT, gU, d1, d2, j, d3, d4, d5, d6, bX, aX, bY, bZ int32
	var d7, d8, b0, d9, ea, eb, ec, ed, ee, gV, ef, gW, aY, gX, aZ, gY int32
	var eg, a0, gZ, b1, J, eh, ei, ej, ek, b2, el, em, en, b3, eo, ep int32
	var g0, ak, eq, b4, g1, a1, g2, g3, g4, er, es, g5, al, et, a2, b5 int32
	var eu, ev, b6, b7, b8, ew, ex, ey, g6, g7, g8, ez, eA, g9, eB, y int32
	var ha, hb, hc, b9, eC, ca, hd, eD, he, eE, eF, eG, hf, eH, hg, hh int32
	var hi, hj, cb, hk, hl, eI, hm, hn, ho, hp, a3, o, hq, hr, eJ, f int32
	var l, hs, a4, ht, a5, hu, eK, a6, hv, cc, K, eL, eM, eN, eO, cd int32
	var eP, eQ, eR, ce, eS, eT, hw, am, L, an, hx, eU, hy, eV, hz, a7 int32
	var hA, a8, hB, eW, a9, hC, cf, N, eX, eY, eZ, e0, cg, e1, e2, e3 int32
	var ch, e4, e5, hD, ao, z, e6, ba, hE, hF, ap, bb, hG, hH, hI, e7 int32
	var hJ, e8, hK, e9, fa, bc, hL, hM, O, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, fb, fc, n, ci, aq, p, fd, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, r, fe, P, h4, ff, cj, h5, fg, ck, h6, fh, cl, h7, fi, cm int32
	var h8, fj, cn, h9, fk, fl, ia, co, fm, ib, fn, fo, bd, ic, cp, id int32
	var ie, ar, ig, ih, ii, ij, ik, il, im, as, in, io, ip, iq, ir, be int32
	var is, fp, it, iu, fq, fr, cq, cr, fs, iv, iw, Q, ft, ix, iy, bf int32
	var iz, iA, fu, iB, at, cs, ct, cu, cv, iC, fv int32
	_, _, _, _ = fP, hQ, hU, ij
	s = 0
	fw = m.G0
	c = fw - 48
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cw
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bg-4) <= 4294967292 {
		goto ag
	}
	bh = l0 + 48
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fy == 6 {
		goto ah
	}
	cx = 1
	m.StepsLeft = b - 1
	cy = Fn678(m, bh, cx)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if cy != 0 {
		A = cy
		goto D
	}
	cs = 9
	ct = 4
	cu = bh
	cv = cx
E:
	m.StepsLeft = b - 1
	Fn661(m, cs, cv, 0, ct, cu)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ag:
	m.StepsLeft = b - 1
	Fn660(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx == 0 {
		cs = cw
		ct = s
		cu = s
		cv = s
		goto E
	}
a:
	m.StepsLeft = b
	return
D:
	bi = 1
	if bg == bi {
		goto ai
	}
	bj = l0 - -64
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if fB != 7 {
		goto aj
	}
	if bg != 3 {
		S = bj
		bk = bi
		bl = s
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fC = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if fC != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4548(m, R+8)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 1
al:
	S = bj
	bk = 0
	bl = l0 + 80
F:
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fF != 7 {
		goto am
	}
an:
	cz = *(*int32)(unsafe.Add(a, _consts[50]))
	fK = *(*int32)(unsafe.Add(a, _consts[28]))
	T = *(*int32)(unsafe.Add(a, uint32(fK)+200))
	bm = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bm+(cA|fL)<<2)))
	if cB == -1 {
		goto G
	}
	bn = cB + bm
	cC = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if cC == T {
		bp = bn
		goto H
	}
	au = bn
	av = cC
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if base.B2i32(av == 0)|base.B2i32(fM != cA) != 0 {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cD != fN {
		goto I
	}
	m.StepsLeft = b - 1
	fO = Fn6380(m, av+16, T+16, cD)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		bp = au
		goto H
	}
I:
	cE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cE == -1 {
		goto G
	}
	bo = cE + bm
	cF = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if cF != T {
		au = bo
		av = cF
		goto ao
	}
	bp = bo
H:
	U = bp
ap:
	if U != 0 {
		goto aq
	}
ar:
	fP = 11295496
	fQ = *(*int32)(unsafe.Add(a, _consts[28]))
	V = *(*int32)(unsafe.Add(a, uint32(fQ)+200))
	bq = *(*int32)(unsafe.Add(a, _consts[51]))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fR = *(*int32)(unsafe.Add(a, _consts[52]))
	cK = *(*int32)(unsafe.Add(a, uint32(bq+(cJ|fR)<<2)))
	if cK == -1 {
		goto J
	}
	br = cK + bq
	cL = *(*int32)(unsafe.Add(a, uint32(br)+20))
	if cL == V {
		bt = br
		goto K
	}
	aw = br
	ax = cL
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if base.B2i32(ax == 0)|base.B2i32(fS != cJ) != 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if cM != fT {
		goto L
	}
	m.StepsLeft = b - 1
	fU = Fn6380(m, ax+16, V+16, cM)
	a = m.M
	b = m.StepsLeft
	if fU == 0 {
		bt = aw
		goto K
	}
L:
	cN = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cN == -1 {
		goto J
	}
	bs = cN + bq
	cO = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if cO != V {
		aw = bs
		ax = cO
		goto as
	}
	bt = bs
K:
	W = bt
at:
	if W == 0 {
		goto w
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cP != 12 {
		X = W
		ay = cP
		goto x
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+8)))
	if cR == 0 {
		goto w
	}
	X = cQ
	ay = cR
x:
	if ay != 7 {
		goto au
	}
	B = A + 16
	cS = 0
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	C = *(*int32)(unsafe.Add(a, uint32(fV)+24))
	m.StepsLeft = b - 1
	h = Fn4876(m, 4, C+1, cS)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X)))
	fX = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	Y = fY
	bv = fZ
	az = cS
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv != 0 {
		goto aw
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(h+C<<2))) = bw
	if B&3 == bw {
		D = B
		goto f
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f1 == 0 {
		goto ax
	}
	aA = A + 17
	if aA&3 == 0 {
		D = aA
		goto f
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if f2 == 0 {
		Z = aA
		goto g
	}
	aB = A + 18
	if aB&3 == 0 {
		D = aB
		goto f
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if f3 == 0 {
		Z = aB
		goto g
	}
	aC = A + 19
	if aC&3 == 0 {
		D = aC
		goto f
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if f4 == 0 {
		Z = aC
		goto g
	}
	bx = A + 20
	if bx&3 != 0 {
		Z = bx
		goto g
	}
	D = bx
f:
	cV = D - 5
	cW = D - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = 4
	cY = cV + cX
	by = cW + cX
	cZ = *(*int32)(unsafe.Add(a, uint32(by)))
	c0 = -2139062144
	if (16843008-cZ|cZ)&c0 == c0 {
		cV = cY
		cW = by
		goto ay
	}
	c1 = cY
	bz = by
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = 1
	c3 = c1 + c2
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if f5 != 0 {
		c1 = c3
		bz = bz + c2
		goto az
	}
	Z = c3
g:
	c4 = Z - B
aA:
	bA = c4
	bB = B
	t = bw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	aD = Fn4876(m, 12, t, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	bC = t * 12
	if bC != 0 {
		goto aD
	}
aE:
	aa = aD
	u = B
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	c8 = 255
	if base.B2i32(25 < uint32((bD&-33-65)&c8))&base.B2i32(10 <= uint32((bD-48)&c8)) == 0 {
		goto aG
	}
	if S == 0 {
		goto aH
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(S)))
	dc = *(*int32)(unsafe.Add(a, uint32(f8)+24))
	m.StepsLeft = b - 1
	dd = Fn4877(m, aD, 12, t+dc+1, 0)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	de = 12
	df = dd + t*de
	dg = dc * de
	if dg != 0 {
		goto aI
	}
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	ga = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	g = df
	ab = gb
	bG = gc
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG == 0 {
		bK = g
		i = dd
		goto M
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	if dh != 6 {
		goto aL
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ab)))
	E = 0
	dj = ge
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	m.StepsLeft = b - 1
	k = Fn4881(m, dj+16)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	if k&3 == 0 {
		F = k
		goto h
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gg == 0 {
		goto aN
	}
	aE = k + 1
	if aE&3 == 0 {
		F = aE
		goto h
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gh == 0 {
		ac = aE
		goto i
	}
	aF = k + 2
	if aF&3 == 0 {
		F = aF
		goto h
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gi == 0 {
		ac = aF
		goto i
	}
	dk = 3
	aG = k + dk
	if aG&dk == 0 {
		F = aG
		goto h
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if gj == 0 {
		ac = aG
		goto i
	}
	bH = k + 4
	if bH&3 != 0 {
		ac = bH
		goto i
	}
	F = bH
h:
	dl = F - 5
	dm = F - 4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = 4
	do = dl + dn
	bI = dm + dn
	dp = *(*int32)(unsafe.Add(a, uint32(bI)))
	dq = -2139062144
	if (16843008-dp|dp)&dq == dq {
		dl = do
		dm = bI
		goto aO
	}
	dr = do
	bJ = bI
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 1
	dt = dr + ds
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gk != 0 {
		dr = dt
		bJ = bJ + ds
		goto aP
	}
	ac = dt
i:
	ad = ac - k
aQ:
	if ad == 0 {
		goto j
	}
	du = ad + k - 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if gl != 58 {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gm + dv
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(gn)
	if ad == dv {
		goto j
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dw = gp + ad - 2
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if gq != 58 {
		goto j
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gr + 1
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(gs)
j:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dx)
	aH = g + 12
	if E == dx {
		ae = aH
		goto k
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if gt&64 != 0 {
		ae = aH
		goto k
	}
	gu = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = gu - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = dy
	if dy != 0 {
		ae = aH
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ae = aH
k:
	g = ae
	ab = ab + (ga<<1&8 ^ 24)
	bG = bG - 1
	goto aK
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	A = fz
	goto D
ai:
	S = 0
	bk = bi
	bl = s
	goto F
aj:
	cs = 9
	ct = 6
	cu = bj
	cv = 2
	goto E
ak:
	m.StepsLeft = b - 1
	Fn758(m, R, 1)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto al
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
am:
	fG = *(*int32)(unsafe.Add(a, _consts[28]))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+292))
	m.StepsLeft = b - 1
	fI = Fn4666(m, fH)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto w
	}
	goto an
G:
	U = 0
	goto ap
aq:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if cG != 12 {
		X = U
		ay = cG
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+8)))
	if cI != 0 {
		X = cH
		ay = cI
		goto x
	}
	goto ar
J:
	W = 0
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	Y = Y + (fX<<1&8 ^ 24)
	bv = bv - 1
	az = at
	goto av
N:
	m.StepsLeft = b - 1
	ix = Fn4881(m, ft+16)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+az<<2))) = ix
	bf = az + 1
	if Q == 0 {
		at = bf
		goto c
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if iz&64 != 0 {
		at = bf
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	fu = iA - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fu
	if fu != 0 {
		at = bf
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, Q)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	at = bf
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(bK)+4)) = 0
	gy = 45
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(gy)
	m.StepsLeft = b - 1
	gz = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = gz
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = -1
	v = c + 40
	if v != 0 {
		goto aR
	}
aS:
	dA = *(*int32)(unsafe.Add(a, _consts[54]))
	dB = 0
	if base.B2i32(dA == dB)|base.B2i32(dA == v) == dB {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	bL = -1
	e = c + 36
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if C <= af {
		a3 = bL
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+af<<2)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gB = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if gB == 0 {
		goto aV
	}
	if dD != 45 {
		goto P
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gE != 45 {
		goto P
	}
aW:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if gF == 0 {
		goto aX
	}
	ag = d + 2
	if d&3 == 0 {
		G = d
		goto l
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gG == 0 {
		goto aY
	}
	aI = d + 1
	if aI&3 == 0 {
		G = aI
		goto l
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gH == 0 {
		ah = aI
		goto m
	}
	aJ = d + 2
	if aJ&3 == 0 {
		G = aJ
		goto l
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gI == 0 {
		ah = aJ
		goto m
	}
	dE = 3
	aK = d + dE
	if aK&dE == 0 {
		G = aK
		goto l
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gJ == 0 {
		ah = aK
		goto m
	}
	bN = d + 4
	if bN&3 != 0 {
		ah = bN
		goto m
	}
	G = bN
l:
	dF = G - 5
	dG = G - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 4
	dI = dF + dH
	bO = dG + dH
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	dK = -2139062144
	if (16843008-dJ|dJ)&dK == dK {
		dF = dI
		dG = bO
		goto aZ
	}
	dL = dI
	bP = bO
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 1
	dN = dL + dM
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if gK != 0 {
		dL = dN
		bP = bP + dM
		goto a0
	}
	ah = dN
m:
	bQ = ah - d
a1:
	dO = 3
	q = bQ - dO
	aL = 0
	if base.B2i32(ag&dO == aL)|base.B2i32(q == aL) == aL {
		goto a2
	}
	w = ag
	x = q
	ai = base.B2i32(q != aL)
n:
	if ai == 0 {
		goto Q
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(61 == gP)|base.B2i32(uint32(x) < 4) == 0 {
		goto a3
	}
	dV = w
	bW = x
a4:
	if bW == 0 {
		goto Q
	}
	H = dV
	I = bW
d:
	aT = H
	dW = I
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if 61 == gR {
		goto a6
	}
	dX = 1
	dY = dW - dX
	if dY != 0 {
		aT = aT + dX
		dW = dY
		goto a5
	}
Q:
	aU = 0
a7:
	if aU != 0 {
		goto a8
	}
	aj = bQ - 2
a9:
	if aU != 0 {
		goto ba
	}
	dZ = 2
bb:
	d0 = *(*int32)(unsafe.Add(a, _consts[53]))
	aV = d0 + 1
	aW = d0*12 + i + 20
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = aV
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aW-8))))
	if gS == 45 {
		goto bd
	}
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	if j == 0 {
		goto z
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(h+d3<<(uint(d4)%32))))
	if aj == 0 {
		goto be
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+d4))))
	if d6 == 0 {
		goto bf
	}
	bX = d5 + 3
	aX = j
	bY = aj - 1
	bZ = d6
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = 0
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if base.B2i32(bY == d7)|(base.B2i32(bZ != d8)|base.B2i32(d8 == d7)) != 0 {
		eb = aX
		ec = bZ
		goto bh
	}
	b0 = 1
	d9 = aX + b0
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ea != 0 {
		bX = bX + b0
		aX = d9
		bY = bY - b0
		bZ = ea
		goto bg
	}
	eb = d9
	ec = 0
bh:
	ed = eb
	ee = ec
bi:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ef = ee - gV
bj:
	if ef != 0 {
		goto z
	}
	if j&3 == 0 {
		J = j
		goto o
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gW == 0 {
		goto bk
	}
	aY = j + 1
	if aY&3 == 0 {
		J = aY
		goto o
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gX == 0 {
		ak = aY
		goto p
	}
	aZ = j + 2
	if aZ&3 == 0 {
		J = aZ
		goto o
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gY == 0 {
		ak = aZ
		goto p
	}
	eg = 3
	a0 = j + eg
	if a0&eg == 0 {
		J = a0
		goto o
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gZ == 0 {
		ak = a0
		goto p
	}
	b1 = j + 4
	if b1&3 != 0 {
		ak = b1
		goto p
	}
	J = b1
o:
	eh = J - 5
	ei = J - 4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 4
	ek = eh + ej
	b2 = ei + ej
	el = *(*int32)(unsafe.Add(a, uint32(b2)))
	em = -2139062144
	if (16843008-el|el)&em == em {
		eh = ek
		ei = b2
		goto bl
	}
	en = ek
	b3 = b2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 1
	ep = en + eo
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if g0 != 0 {
		en = ep
		b3 = b3 + eo
		goto bm
	}
	ak = ep
p:
	eq = ak - j
bn:
	if eq != aj {
		goto z
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(b4)
	*(*int32)(unsafe.Add(a, _consts[56])) = b4
	al = aV
	et = d3
	a2 = b4
	b5 = aj + dZ
bo:
	if al < 0 {
		goto bp
	}
	eB = al
	y = et
bq:
	ha = *(*int32)(unsafe.Add(a, uint32(i+eB*12)+4))
	if ha != 0 {
		goto br
	}
	if b5 < 2 {
		goto R
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+y<<2)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if hk == 45 {
		goto bs
	}
bt:
	eI = a2 + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cb+eI))))
	if hm == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = eI
S:
	ho = *(*int32)(unsafe.Add(a, _consts[53]))
	hp = int32(*(*int8)(unsafe.Add(a, uint32(i+ho*12))))
	a3 = hp
y:
	o = a3
b:
	switch o + 2 {
	case 0:
		goto O
	case 1:
		goto bv
	case 2:
		goto bw
	default:
	}
	if o == 1 {
		goto bx
	}
	eJ = o
by:
	*(*uint8)(unsafe.Add(a, uint32(c)+46)) = uint8(eJ)
	f = c + 46
bz:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 0 {
		goto bA
	}
	eV = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eV
	if f&3 == 0 {
		N = f
		goto q
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hz == 0 {
		goto bC
	}
	a7 = f + 1
	if a7&3 == 0 {
		N = a7
		goto q
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if hA == 0 {
		ao = a7
		goto r
	}
	a8 = f + 2
	if a8&3 == 0 {
		N = a8
		goto q
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if hB == 0 {
		ao = a8
		goto r
	}
	eW = 3
	a9 = f + eW
	if a9&eW == 0 {
		N = a9
		goto q
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hC == 0 {
		ao = a9
		goto r
	}
	cf = f + 4
	if cf&3 != 0 {
		ao = cf
		goto r
	}
	N = cf
q:
	eX = N - 5
	eY = N - 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = 4
	e0 = eX + eZ
	cg = eY + eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e2 = -2139062144
	if (16843008-e1|e1)&e2 == e2 {
		eX = e0
		eY = cg
		goto bD
	}
	e3 = e0
	ch = cg
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = 1
	e5 = e3 + e4
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if hD != 0 {
		e3 = e5
		ch = ch + e4
		goto bE
	}
	ao = e5
r:
	z = ao - f
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(e6 == 48)&base.B2i32(1 < uint32(z))|base.B2i32(57 < base.I32_extend8_s(e6)) != 0 {
		goto T
	}
	ba = 0
	m.StepsLeft = b - 1
	hE = Fn4553(m, f, z, c+12, ba, ba, ba, ba)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	if hE != 4 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hG&4 != 0 {
		goto bG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	e9 = e8 + (hK|bb)<<2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if fa == -1 {
		goto A
	}
	bc = fa + e8
	hL = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if bb == hL {
		goto bI
	}
bJ:
	e9 = bc + 12
	goto bH
aH:
	m.StepsLeft = b - 1
	dz = Fn4874(m, aD, bC+12)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	bK = dz + t*12
	i = dz
	goto M
bK:
	gw = *(*int32)(unsafe.Add(a, uint32(Y)))
	Q = 0
	ft = gw
	goto N
aw:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if cT == 6 {
		goto bK
	}
	if cT == 0 {
		at = az
		goto c
	}
	m.StepsLeft = b - 1
	cU = Fn4570(m, Y)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Q = cU
	ft = cU
	goto N
ax:
	c4 = 0
	goto aA
aC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	c6 = 255
	c7 = 1
	bA = bA - c7
	bB = bB + c7
	t = t + (base.B2i32(uint32((c5-48)&c6) < 10) | base.B2i32(uint32((c5&223-65)&c6) < 26))
	goto aB
aD:
	base.MemoryFill(m, aD, int32(0), bC)
	goto aE
aG:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bD)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = 0
	da = aa + 4
	db = 58
	*(*int32)(unsafe.Add(a, uint32(da))) = base.B2i32(c9 == db)
	if c9 != db {
		bE = u + 1
		goto U
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if f7 != 58 {
		bE = u + 2
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = 2
	bE = u + 3
U:
	aa = aa + 12
	u = bE
	goto aF
aI:
	base.MemoryFill(m, df, int32(0), dg)
	goto aJ
aL:
	if dh == 0 {
		ae = g
		goto k
	}
	m.StepsLeft = b - 1
	di = Fn4570(m, ab)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	E = di
	dj = di
	goto aM
aN:
	ad = 0
	goto aQ
bv:
	if bk != 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(bl)))
	in = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if in != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn4548(m, as+8)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 4
	ir = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ir
V:
	if i == 0 {
		goto W
	}
	be = i
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if is == 45 {
		goto W
	}
	fp = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if fp != 0 {
		goto bN
	}
bO:
	be = be + 12
	goto bM
bw:
	hq = *(*int32)(unsafe.Add(a, _consts[53]))
	hr = *(*int32)(unsafe.Add(a, uint32(i+hq*12)+8))
	f = hr
	goto bz
aR:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto aS
aT:
	dC = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(dC)
	*(*int32)(unsafe.Add(a, _consts[56])) = dC
	goto aU
X:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+a1))))
	if g2 == 58 {
		goto bP
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[53]))
	al = g5
	et = af
	a2 = a1
	b5 = a1 + 1
	goto bo
P:
	g1 = *(*int32)(unsafe.Add(a, _consts[56]))
	a1 = g1
	goto X
aV:
	if dD != 45 {
		a3 = bL
		goto y
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gC == 0 {
		a3 = bL
		goto y
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gD == 45 {
		goto aW
	}
	bM = 1
	*(*int32)(unsafe.Add(a, _consts[56])) = bM
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(bM)
	a1 = bM
	goto X
aX:
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	o = -1
	goto b
aY:
	bQ = 0
	goto a1
a2:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if gL == 61 {
		goto bQ
	}
	aM = q - 1
	bR = 0
	fv = 3
	aN = d + fv
	if base.B2i32(aN&fv == bR)|base.B2i32(aM == bR) != 0 {
		w = aN
		x = aM
		ai = base.B2i32(aM != bR)
		goto n
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gM == 61 {
		H = aN
		I = aM
		goto d
	}
	aO = q - 2
	bS = 0
	aP = d + 4
	if base.B2i32(aP&3 == bS)|base.B2i32(aO == bS) != 0 {
		w = aP
		x = aO
		ai = base.B2i32(aO != bS)
		goto n
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if gN == 61 {
		H = aP
		I = aO
		goto d
	}
	dP = 3
	aQ = q - dP
	bT = 0
	aR = d + 5
	if base.B2i32(aR&dP == bT)|base.B2i32(aQ == bT) != 0 {
		w = aR
		x = aQ
		ai = base.B2i32(aQ != bT)
		goto n
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gO == 61 {
		H = aR
		I = aQ
		goto d
	}
	dQ = q - 4
	w = d + 6
	x = dQ
	ai = base.B2i32(dQ != 0)
	goto n
bQ:
	H = ag
	I = q
	goto d
a3:
	aS = w
	bU = x
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	dR = gQ ^ 1027423549
	dS = -2139062144
	if (16843008-dR|dR)&dS != dS {
		H = aS
		I = bU
		goto d
	}
	dT = 4
	dU = aS + dT
	bV = bU - dT
	if 3 < uint32(bV) {
		aS = dU
		bU = bV
		goto bR
	}
	dV = dU
	bW = bV
	goto a4
a6:
	aU = aT
	goto a7
a8:
	aj = aU - ag
	goto a9
ba:
	dZ = 3
	goto bb
bd:
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gT + 1
	gU = m.G0
	d1 = 48
	d2 = gU - d1
	m.G0 = d2
	m.G0 = d2 + d1
	o = -2
	goto b
z:
	aV = aV + 1
	aW = aW + 12
	goto bc
be:
	ef = 0
	goto bj
bf:
	ed = j
	ee = 0
	goto bi
bk:
	eq = 0
	goto bn
bP:
	g3 = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(g3)
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	g4 = m.G0
	er = 48
	es = g4 - er
	m.G0 = es
	m.G0 = es + er
	o = -2
	goto b
bp:
	eu = 12
	ev = al
	b6 = al*eu + i + eu
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = ev + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = *(*int32)(unsafe.Add(a, uint32(h+b8<<2)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if ex == 45 {
		goto bT
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+ew))))
	if g9 != ex {
		ev = b7
		b6 = b6 + 12
		goto bS
	}
	eB = b7
	y = b8
	goto bq
bT:
	ey = a2 + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ew+ey))))
	if g6 == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = ey
bV:
	g8 = m.G0
	ez = 48
	eA = g8 - ez
	m.G0 = eA
	m.G0 = eA + ez
	o = -2
	goto b
bU:
	g7 = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(g7)
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
	goto bV
br:
	hb = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(hb)
	hc = *(*int32)(unsafe.Add(a, uint32(h+y<<2)))
	b9 = hc + b5
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eC != 61 {
		goto bW
	}
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9 + eH
	hg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hg + eH
s:
	hi = *(*int32)(unsafe.Add(a, _consts[53]))
	hj = int32(*(*int8)(unsafe.Add(a, uint32(i+hi*12))))
	o = hj
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hh + 1
	goto s
bW:
	if eC != 0 {
		goto bX
	}
	ca = y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	hd = *(*int32)(unsafe.Add(a, _consts[53]))
	eD = *(*int32)(unsafe.Add(a, uint32(i+hd*12)+4))
	if ca == C {
		goto bY
	}
	if eD != 1 {
		goto s
	}
	eG = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = y + eG
	hf = *(*int32)(unsafe.Add(a, uint32(h+ca<<(uint(eG)%32))))
	*(*int32)(unsafe.Add(a, uint32(v))) = hf
	goto s
bY:
	if eD != 1 {
		goto s
	}
	he = m.G0
	eE = 48
	eF = he - eE
	m.G0 = eF
	m.G0 = eF + eE
	o = -2
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	goto S
bs:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+1)))
	if hl == 45 {
		goto R
	}
	goto bt
bu:
	hn = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	goto S
bx:
	eJ = 45
	goto by
bA:
	if l&3 == 0 {
		K = l
		goto t
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if hs == 0 {
		goto bZ
	}
	a4 = l + 1
	if a4&3 == 0 {
		K = a4
		goto t
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ht == 0 {
		am = a4
		goto u
	}
	a5 = l + 2
	if a5&3 == 0 {
		K = a5
		goto t
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if hu == 0 {
		am = a5
		goto u
	}
	eK = 3
	a6 = l + eK
	if a6&eK == 0 {
		K = a6
		goto t
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hv == 0 {
		am = a6
		goto u
	}
	cc = l + 4
	if cc&3 != 0 {
		am = cc
		goto u
	}
	K = cc
t:
	eL = K - 5
	eM = K - 4
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 4
	eO = eL + eN
	cd = eM + eN
	eP = *(*int32)(unsafe.Add(a, uint32(cd)))
	eQ = -2139062144
	if (16843008-eP|eP)&eQ == eQ {
		eL = eO
		eM = cd
		goto b0
	}
	eR = eO
	ce = cd
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 1
	eT = eR + eS
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if hw != 0 {
		eR = eT
		ce = ce + eS
		goto b1
	}
	am = eT
u:
	L = am - l
b2:
	m.StepsLeft = b - 1
	an = Fn4873(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	eU = an + 16
	if L != 0 {
		goto b3
	}
b4:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(L+eU))) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	eV = 262
	goto bB
bZ:
	L = 0
	goto b2
b3:
	base.MemoryCopy(m, eU, l, L)
	goto b4
bC:
	z = 0
	goto bF
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto O
T:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fc = 0
	n = 5381
	ci = fc
	aq = fc
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f + ci
	fd = z + aq
	if 8 <= uint32(fd) {
		goto b6
	}
	P = f - aq
	switch fd - 1 {
	case 0:
		goto b7
	case 1:
		fj = n
		cn = P
		goto Y
	case 2:
		goto b8
	case 3:
		fh = n
		cl = P
		goto Z
	case 4:
		goto b9
	case 5:
		ff = n
		cj = P
		goto aa
	case 6:
		goto ca
	default:
		co = n
	}
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	fn = fm + (ib|co)<<2
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if fo == -1 {
		goto cd
	}
	bd = fo + fm
	ic = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if ic != co|-2147483648 {
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if cp == 0 {
		goto B
	}
	id = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if id != z {
		goto B
	}
	m.StepsLeft = b - 1
	ie = Fn6380(m, cp+16, f, z)
	a = m.M
	b = m.StepsLeft
	if ie == 0 {
		ar = bd
		goto ab
	}
B:
	fn = bd + 12
	goto cc
ce:
	if O != 0 {
		goto cf
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	hU = Fn4450(m, hS, hT, c+16)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto v
C:
	goto ce
A:
	O = 0
	goto C
bG:
	hH = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if uint32(hH) <= uint32(bb) {
		goto A
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	e7 = hI + bb<<4
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+8)))
	if hJ != 0 {
		O = e7
		goto C
	}
	goto A
bI:
	hM = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if hM == 0 {
		O = bc
		goto C
	}
	goto bJ
cf:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if hN != 7 {
		goto cg
	}
ch:
	hP = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	hQ = Fn4452(m, hP, c+16)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto v
cg:
	m.StepsLeft = b - 1
	Fn4568(m, O)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto ch
ci:
	if ar != 0 {
		goto cj
	}
	il = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, il, f, z, c+16)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto v
b6:
	hW = int32(*(*int8)(unsafe.Add(a, uint32(p+7))))
	hX = int32(*(*int8)(unsafe.Add(a, uint32(p+6))))
	hY = int32(*(*int8)(unsafe.Add(a, uint32(p+5))))
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(p+4))))
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(p+3))))
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	r = 33
	fe = 8
	n = hW + (hX+(hY+(hZ+(h0+(h1+(h2+(h3+n*r)*r)*r)*r)*r)*r)*r)*r
	ci = ci + fe
	aq = aq - fe
	goto b5
ac:
	ia = int32(*(*int8)(unsafe.Add(a, uint32(fl))))
	co = ia + fk*33
	goto cb
Y:
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	fk = h9 + fj*33
	fl = cn + 1
	goto ac
ad:
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	fj = h8 + fi*33
	cn = cm + 1
	goto Y
Z:
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	fi = h7 + fh*33
	cm = cl + 1
	goto ad
ae:
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	fh = h6 + fg*33
	cl = ck + 1
	goto Z
aa:
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	fg = h5 + ff*33
	ck = cj + 1
	goto ae
ca:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ff = h4 + n*33
	cj = f - aq + 1
	goto aa
b7:
	fk = n
	fl = P
	goto ac
b8:
	fi = n
	cm = P
	goto ad
b9:
	fg = n
	ck = P
	goto ae
ab:
	goto ci
cd:
	ar = 0
	goto ab
cj:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if ig != 7 {
		goto ck
	}
cl:
	ii = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	ij = Fn4452(m, ii, c+16)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto v
ck:
	m.StepsLeft = b - 1
	Fn4568(m, ar)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto cl
bL:
	io = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn758(m, as, io)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	fq = 0
	if fq < C {
		goto cm
	}
	fr = fq
cn:
	cq = fr
	cr = h
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq != 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto e
bN:
	m.StepsLeft = b - 1
	Fn4827(m, fp)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto bO
cm:
	fr = C
	goto cn
cp:
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if fs != 0 {
		goto cq
	}
af:
	cq = cq - 1
	cr = cr + 4
	goto co
cq:
	m.StepsLeft = b - 1
	Fn4827(m, fs)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto af
	goto af
}
func Fn2903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, bH, b, bI, ay, bJ, bK, bL, bM, B, I, V, J, az, aA, bN int32
	var bO, aB, bP, bQ, bR, aC, K, W, L, aD, bS, X, Y, aE, N, Z int32
	var bT, aF, aa, ab, ac, aG, aH, aI, ad, aJ, ae, O, af, bU, aK, ag int32
	var ah, ai, aL, aM, aN, aj, aO, ak, al, bV, bW, bX, bY, P, bZ, aP int32
	var b0, b1, b2, aQ, aR, b3, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, o, a4, b4, a5, b5, b6, b7, a6, b8, p, a7, b9, a8, ca int32
	var cb, cc, a9, d, g, h, i, j, k, l, n, q, r, s, t, u int32
	var am, cd, ce, an, ao, ap, ba, Q, cf, aq, ar, bb, cg, ch, v, bc int32
	var as, bd, ci, at, be, bf, bg, bh, bi, cj, ck, cl, cm, au, C, cn int32
	var co, D, cp, cq, E, cr, cs, w, ct, cu, cv, cw, x, cx, cy, cz int32
	var cA, cB, bj, cC, bk, y, cD, cE, cF, cG, cH, z, cI, cJ, cK, cL int32
	var cM, bl, cN, bm, cO, bn, cP, bo, cQ, bp, cR, bq, br, cS, cT, e int32
	var cU, cV, cW, cX, R, F, cY, f, cZ, S, c0, T, c1, bs, U, c2 int32
	var av, A, bt, bu, bv, bw, aw, bx, by, bz, ax, bA, bB, c3, G, bC int32
	var c4, c5, c6, c7, c8, c9, bD, da int32
	var bE, bF, bG, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp int64
	_ = c8
	H = 0
	bH = m.G0
	b = bH - 4496
	m.G0 = b
	base.MemoryFill(m, b+4352, H, int32(144))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = H
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bI == H {
		goto s
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&36352 == 0)|base.B2i32(15 < uint32(l1)) != 0 {
		L = H
		goto i
	}
	m.StepsLeft = c - 1
	ay = Fn3058(m, l0+16, b+4348, 0)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if ay != 11198096 {
		L = ay
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m.StepsLeft = c - 1
	bL = Fn1387(m, bK)
	a = m.M
	c = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	I = 0
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = I + B
	J = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	az = 255
	if base.B2i32(uint32((J-48)&az) < 10)|base.B2i32(uint32((J&223-65)&az) < 26) == 0 {
		goto v
	}
w:
	I = I + 1
	goto u
a:
	m.G0 = b + 4496
	m.StepsLeft = c
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
l:
	switch l1 {
	case 0, 18:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	case 16, 17:
		goto N
	default:
	}
	bD = 0
	m.StepsLeft = c - 1
	Fn6150(m, bD, 2, 8463515, bD)
	a = m.M
	c = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
O:
	ba = 2
	Q = *(*int32)(unsafe.Add(a, uint32(W<<(uint(ba)%32))+uint32(_consts[58])))
	cf = m.G0
	aq = cf - 16
	m.G0 = aq
	m.StepsLeft = c - 1
	ar = Fn6245(m, K, aq+12, 28076588, 28076592, 1)
	a = m.M
	c = m.StepsLeft
	bb = -1
	if ar == bb {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	ch = m.G0
	v = ch - 96
	m.G0 = v
	if 7 < uint32(Q) {
		goto Q
	}
	m.StepsLeft = c - 1
	bc = Fn6239(m, ar, 1, cg, v+32)
	a = m.M
	c = m.StepsLeft
	if bc != 0 {
		goto R
	}
	as = 0
	if Q == as {
		at = as
		goto m
	}
	m.StepsLeft = c - 1
	bd = Fn6235(m, ar, v+8)
	a = m.M
	c = m.StepsLeft
	if bd != 0 {
		goto S
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	if ci == 3 {
		goto T
	}
	bE = 2
U:
	if 4 <= uint32(Q) {
		goto V
	}
	bF = 0
W:
	bG = base.I64_extend_i32_u(Q<<5&64) | bF
	db = *(*int64)(unsafe.Add(a, uint32(v)+24))
	if bG&db == bG {
		at = as
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 2
j:
	at = -1
m:
	m.G0 = v + 96
	be = at
X:
	m.G0 = aq + 16
	if be != 0 {
		goto Y
	}
	bf = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bf
	goto a
i:
	aD = base.I32_rotl(l1-8, int32(31))
	if uint32(aD) <= 5 {
		goto aa
	}
	X = 0
ab:
	if base.B2i32(int32(1)<<(uint(l1)%32)&327168 == 0)|base.B2i32(18 < uint32(l1)) != 0 {
		goto ac
	}
	Y = X | 2
ad:
	aE = Y & 1
	if aE != 0 {
		goto ae
	}
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	if O == l0 {
		goto af
	}
	if O == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if af != bU {
		goto c
	}
	aK = 16
	ag = 0
	if af == ag {
		ak = ag
		goto n
	}
	ah = l0 + aK
	ai = O + aK
	aL = af
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aM == aN {
		goto ah
	}
	ak = aM - aN
n:
	if ak != 0 {
		goto c
	}
	d = 11291128
	g = 11291132
	h = 11291136
	i = 11291208
	j = 11291192
	k = 11291176
	l = 11291152
	n = 11291112
	q = 11291168
	r = 11291160
	s = 11291144
	t = 11291120
	u = 11291104
d:
	am = 2
	if uint32(am) < uint32(l1-9) {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd == 65534 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce == 65534 {
		goto ak
	}
	an = 4
	ao = am
	ap = 1
o:
	bg = an
	bh = ap
	bi = ao
	goto l
b:
	m.StepsLeft = c
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
al:
	if base.B2i32(I == 0)|base.B2i32(J != 58) != 0 {
		K = B
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	if bN != 47 {
		K = B
		goto k
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(V+2))))
	if bO != 47 {
		K = B
		goto k
	}
	aB = b + 240
	m.StepsLeft = c - 1
	bP = Fn1384(m, B, aB)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if bP != 0 {
		goto am
	}
	aC = bR
an:
	K = aC
k:
	W = l1 - 9
	if base.B2i32(uint32(W) <= 6)&(int32(base.Ui32(int32(71))>>(uint(W)%32))&1) != 0 {
		goto O
	}
	L = 11198096
	goto i
v:
	aA = J - 43
	if base.B2i32(3 < uint32(aA))|base.B2i32(aA == 1) != 0 {
		goto al
	}
	goto w
am:
	aC = aB
	goto an
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[62])))
	X = bS
	goto ab
c:
	if L != 0 {
		P = L
		goto p
	}
	m.StepsLeft = c - 1
	al = Fn3058(m, l0+16, b+4348, 0)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	if al == 11198096 {
		goto ao
	}
	if al == 0 {
		goto q
	}
	P = al
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if aP == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m.StepsLeft = c - 1
	b1 = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, P, b0, Y|4, b+4352, 0)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 == 0 {
		goto ap
	}
q:
	if uint32(l1) <= 18 {
		goto aq
	}
ar:
	aR = 8593637
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	m.StepsLeft = c - 1
	Fn6150(m, 0, 2, 8529050, b+16)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
ac:
	Y = X
	goto ad
ae:
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if N == l0 {
		goto au
	}
	if N == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if Z != bT {
		goto c
	}
	aF = 16
	aa = 0
	if Z == aa {
		ae = aa
		goto r
	}
	ab = l0 + aF
	ac = N + aF
	aG = Z
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aH == aI {
		goto aw
	}
	ae = aH - aI
r:
	if ae != 0 {
		goto c
	}
	d = 11291272
	g = 11291276
	h = 11291280
	i = 11291352
	j = 11291336
	k = 11291320
	l = 11291296
	n = 11291256
	q = 11291312
	r = 11291304
	s = 11291288
	t = 11291264
	u = 11291248
	goto d
au:
	d = 11291272
	g = 11291276
	h = 11291280
	i = 11291352
	j = 11291336
	k = 11291320
	l = 11291296
	n = 11291256
	q = 11291312
	r = 11291304
	s = 11291288
	t = 11291264
	u = 11291248
	goto d
aw:
	ad = 1
	aJ = aG - ad
	if aJ != 0 {
		ab = ab + ad
		ac = ac + ad
		aG = aJ
		goto av
	}
	ae = aa
	goto r
af:
	d = 11291128
	g = 11291132
	h = 11291136
	i = 11291208
	j = 11291192
	k = 11291176
	l = 11291152
	n = 11291112
	q = 11291168
	r = 11291160
	s = 11291144
	t = 11291120
	u = 11291104
	goto d
ah:
	aj = 1
	aO = aL - aj
	if aO != 0 {
		ah = ah + aj
		ai = ai + aj
		aL = aO
		goto ag
	}
	ak = ag
	goto n
ap:
	aS = b + 4416
	aT = b + 4408
	aU = b + 4456
	aV = b + 4440
	aW = b + 4424
	aX = b + 4400
	aY = b + 4392
	aZ = b + 4368
	a0 = b + 4376
	a1 = b + 4360
	a2 = b + 4384
	a3 = b + 4380
	if aE != 0 {
		goto ax
	}
ay:
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	if p == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a7&64 != 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto e
	}
	if a7&128 != 0 {
		goto az
	}
	m.StepsLeft = c - 1
	Fn4827(m, p)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
e:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cb&64 == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[61])) = l0
	a9 = b + 4352
	base.MemoryCopy(m, int32(11291104), a9, int32(144))
	d = a0
	g = a3
	h = a2
	i = aU
	j = aV
	k = aW
	l = aX
	n = a1
	q = aS
	r = aT
	s = aY
	t = aZ
	u = a9
	goto d
ao:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m.StepsLeft = c - 1
	bX = Fn1387(m, bW)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX == 0 {
		P = 11198096
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto a
aq:
	aQ = int32(1) << (uint(l1) % 32)
	if aQ&327168 != 0 {
		goto at
	}
	if aQ&65792 != 0 {
		aR = 8537349
		goto as
	}
	goto ar
ax:
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	if o == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a4&64 != 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	a5 = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto f
	}
	if a4&128 != 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	Fn4827(m, o)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
f:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b6&64 == 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[63])) = l0
	a6 = b + 4352
	base.MemoryCopy(m, int32(11291248), a6, int32(144))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if b8&61440 == 40960 {
		d = a0
		g = a3
		h = a2
		i = aU
		j = aV
		k = aW
		l = aX
		n = a1
		q = aS
		r = aT
		s = aY
		t = aZ
		u = a6
		goto d
	}
	goto ay
aC:
	m.StepsLeft = c - 1
	Fn6405(m, o)
	a = m.M
	c = m.StepsLeft
	goto f
aD:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7 + 1
	goto aE
az:
	m.StepsLeft = c - 1
	Fn6405(m, p)
	a = m.M
	c = m.StepsLeft
	goto e
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
	goto aB
ai:
	bg = 4
	bh = 1
	bi = am
	goto l
aj:
	an = 256
	ao = 128
	ap = 64
	goto o
ak:
	an = 32
	ao = 16
	ap = 8
	goto o
P:
	*(*int32)(unsafe.Add(a, _consts[60])) = 44
	be = bb
	goto X
Q:
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	goto j
R:
	*(*int32)(unsafe.Add(a, _consts[60])) = bc
	goto j
S:
	*(*int32)(unsafe.Add(a, _consts[60])) = bd
	goto j
T:
	bE = 16384
	goto U
V:
	bF = bE
	goto W
Y:
	bf = ba
	goto Z
N:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 224
	m.StepsLeft = c - 1
	br = Fn4409(m, 26)
	a = m.M
	c = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = br
	m.StepsLeft = c - 1
	Fn4417(m, br)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	dh = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*uint32)(unsafe.Add(a, uint32(b)+224)) = uint32(dh)
	di = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*uint32)(unsafe.Add(a, uint32(b)+208)) = uint32(di)
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cU
	dj = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(dj)
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cW
	dk = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+128)) = uint32(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	dl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(dl)
	dm = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(dm)
	dn = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(dn)
	do = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(do)
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	dp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(dp)
	R = 0
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R == 52 {
		goto aG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b+240+R)))
	m.StepsLeft = c - 1
	c8 = Fn4452(m, c6, c7)
	a = m.M
	c = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	R = R + 4
	goto aF
M:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto a
L:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR&61440 == 40960 {
		goto aH
	}
	bq = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bq
	goto a
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ&61440 == 16384 {
		goto aJ
	}
	bp = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bp
	goto a
J:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if cP&61440 == 32768 {
		goto aL
	}
	bo = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bo
	goto a
I:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if cO&bh != 0 {
		goto aN
	}
	bn = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bn
	goto a
H:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if cN&bg != 0 {
		goto aP
	}
	bm = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bm
	goto a
G:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if cM&bi != 0 {
		goto aR
	}
	bl = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bl
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	au = cm & 61440
	if au == 40960 {
		goto aT
	}
	switch int32(uint32(au-4096) >> 12) {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	case 3:
		goto aW
	case 5:
		goto aX
	case 7:
		goto aY
	case 11:
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	m.StepsLeft = c - 1
	Fn6150(m, 0, 8, 8570569, b)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	z = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+23)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	cK = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(z)+19)) = cL
	goto a
E:
	dg = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dg)
	goto a
D:
	df = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(df)
	goto a
C:
	de = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(de)
	goto a
B:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl
	goto a
A:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ck
	goto a
z:
	dd = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dd)
	goto a
y:
	dc = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(dc)
	goto a
x:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj
	goto a
aT:
	m.StepsLeft = c - 1
	C = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 1802398060
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	goto a
aZ:
	m.StepsLeft = c - 1
	y = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+22)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	cF = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cF
	cG = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(y)+20)) = uint16(cG)
	goto a
aY:
	cB = *(*int32)(unsafe.Add(a, _consts[28]))
	bj = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bj
	cC = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cC&64 != 0 {
		goto a0
	}
	bk = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bk
	goto a
aX:
	m.StepsLeft = c - 1
	x = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+21)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	cz = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cz
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(cA)
	goto a
aW:
	m.StepsLeft = c - 1
	w = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(cw)
	goto a
aV:
	m.StepsLeft = c - 1
	E = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1918986339
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto a
aU:
	m.StepsLeft = c - 1
	D = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1868982630
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	goto a
a0:
	bk = 6
	goto a1
aR:
	bl = 3
	goto aS
aP:
	bm = 3
	goto aQ
aN:
	bn = 3
	goto aO
aL:
	bo = 3
	goto aM
aJ:
	bp = 3
	goto aK
aH:
	bq = 3
	goto aI
aG:
	F = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 52 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	if f&3 == 0 {
		A = f
		goto g
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cZ == 0 {
		goto a3
	}
	S = f + 1
	if S&3 == 0 {
		A = S
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c0 == 0 {
		G = S
		goto h
	}
	T = f + 2
	if T&3 == 0 {
		A = T
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c1 == 0 {
		G = T
		goto h
	}
	bs = 3
	U = f + bs
	if U&bs == 0 {
		A = U
		goto g
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c2 == 0 {
		G = U
		goto h
	}
	av = f + 4
	if av&3 != 0 {
		G = av
		goto h
	}
	A = av
g:
	bt = A - 5
	bu = A - 4
a4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = 4
	bw = bt + bv
	aw = bu + bv
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = -2139062144
	if (16843008-bx|bx)&by == by {
		bt = bw
		bu = aw
		goto a4
	}
	bz = bw
	ax = aw
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = 1
	bB = bz + bA
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c3 != 0 {
		bz = bB
		ax = ax + bA
		goto a5
	}
	G = bB
h:
	bC = G - f
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(b+240+F)))
	m.StepsLeft = c - 1
	Fn4446(m, cY, f, bC, c4)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	F = F + 4
	goto a2
a3:
	bC = 0
	goto a6
}
func Fn4030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, aG, G, Q, aH, aI, R, g, f, aJ, j, S, b3, aK, b4 int32
	var b5, b6, v, b7, b8, b9, w, aL, T, U, ca, cb, o, aM, cc, cd int32
	var p, ce, V, cf, W, x, X, Y, cg, Z, aa, ab, aN, aO, aP, ac int32
	var aQ, ad, ch, aR, ae, af, ag, aS, ci, aT, cj, ck, aU, aV, cl, cm int32
	var cn, co, k, cp, cq, aW, d, ah, aX, ai, cr, cs, y, aY, ct, aZ int32
	var cu, cv, cw, aj, cx, a0, cy, a1, cz, cA, cB, a2, cC, cD, cE, ak int32
	var cF, a3, cG, a4, cH, cI, al, cJ, a5, h, z, a6, cK, am, a7, cL int32
	var a8, cM, cN, cO, a9, cP, cQ, cR, q, cS, cT, ba, cU, cV, bb, cW int32
	var A, cX, cY, bc, bd, be, cZ, an, bf, c0, H, c1, I, bg, c2, J int32
	var bh, bi, bj, c3, bk, ao, c4, c5, c6, c7, bl, K, c8, i, c9, da int32
	var db, ap, dc, bm, dd, bn, de, df, dg, dh, bo, di, dj, B, bp, dk int32
	var bq, r, dl, dm, dn, do, dp, s, dq, dr, br, ds, dt, du, e, aq int32
	var ar, dv, L, bs, C, dw, as, at, bt, bu, t, N, dx, dy, bv, u int32
	var D, dz, bw, dA, bx, dB, dC, l, dD, by, dE, au, bz, dF, av, bA int32
	var dG, bB, dH, dI, E, dJ, dK, dL, bC, aw, bD, dM, dN, bE, dO, dP int32
	var bF, dQ, bG, dR, dS, bH, dT, bI, dU, bJ, dV, ax, dW, bK, dX, dY int32
	var bL, dZ, ay, O, d0, d1, n, d2, bM, d3, d4, az, d5, d6, aA, bN int32
	var d7, bO, d8, d9, F, ea, eb, bP, ec, bQ, aB, bR, ed, ee, bS, ef int32
	var eg, eh, aC, aD, ei, ej, bT, ek, el, bU, bV, em, bW, aE, en, eo int32
	var ep, eq, bX, P, er, bY, es, et, eu, ev, ew, aF, ex, bZ, ey, b0 int32
	var ez, eA, eB, eC, b1 int32
	var eD, eE, eF, eG, eH, eI, eJ int64
	_ = di
	b2 = m.G0
	c = b2 - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G&6|base.B2i32(G == 8) == 0 {
		goto A
	}
	Q = l0 + aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	R = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R
	g = l0 + 4
	f = Q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aJ - 7 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	case 3:
		goto E
	}
	if base.B2i32(G != 8)|aJ == 0 {
		goto F
	}
G:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bU == 10 {
		goto H
	}
	bW = f
	aE = bU
I:
	switch aE {
	case 0:
		bX = 8463158
		goto q
	default:
	case 2:
		goto J
	case 3:
		goto K
	case 8:
		goto L
	}
	m.StepsLeft = b - 1
	eq = Fn656(m, aE)
	a = m.M
	b = m.StepsLeft
	P = eq
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4373(m, 8457171, c)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
h:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ev&6 == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = l0 + ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+9)))
	if ex == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ey = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ey - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	Fn4546(m, ez)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
i:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eB + 28
M:
	m.G0 = c + 112
	m.StepsLeft = b
	return b1
A:
	if G != 1 {
		Q = 0
		goto p
	}
	Q = aG
	goto p
c:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eC
	goto M
b:
	m.StepsLeft = b - 1
	Fn97(m, i)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto h
r:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	bY = 0
	m.StepsLeft = b - 1
	Fn4371(m, bY, 8473035, bY)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+88)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
E:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ek + 8
	goto B
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if J != 0 {
		goto O
	}
P:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bi == 10 {
		goto Q
	}
	bk = f
	ao = bi
R:
	switch ao {
	case 0:
		bl = 8463158
		goto s
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	c7 = Fn656(m, ao)
	a = m.M
	b = m.StepsLeft
	K = c7
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	Fn4373(m, 8457171, c+16)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto h
C:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b3 = *(*int32)(unsafe.Add(a, _consts[74]))
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(S) < uint32((b3-aK)>>4) {
		goto V
	}
	m.StepsLeft = b - 1
	b4 = Fn3185(m, aH, aI, S)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
W:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if b6&12 == 0 {
		k = j
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b7) < 2 {
		k = j
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = b9
	aL = 0
	T = R
	U = b8
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		k = j
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ca&4 != 0 {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)+20))
	o = cb
	aM = w + 24
Z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if cc != 0 {
		goto aa
	}
	aU = T
ab:
	w = aM
	aL = o
	T = aU
	U = U - 1
	goto X
V:
	*(*int32)(unsafe.Add(a, _consts[75])) = aK + S<<4
	goto W
a:
	m.StepsLeft = b
	return 0
e:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = 0
	d = cq
	ah = aW
	aX = aW
	ai = cp
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cr&4 != 0 {
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = cs
	aY = d + 24
ae:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ct != 0 {
		goto af
	}
	bg = ah
ag:
	d = aY
	ah = bg
	aX = y
	ai = ai - 1
	goto ac
ah:
	m.StepsLeft = b - 1
	aV = Fn4433(m, v)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cm&64 != 0 {
		k = aV
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cn - 1
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	k = co
	goto e
Y:
	o = aL
	aM = w + 16
	goto Z
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if o == 0 {
		goto ai
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+28))
	W = cf
	x = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != x {
		goto ak
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ch&64 != 0 {
		goto al
	}
	aR = -1
am:
	ae = aR
t:
	af = V
	ag = ae + 1
an:
	aS = ag - 1
	if uint32(af) <= uint32(aS) {
		goto ao
	}
	aT = aS
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+aT*20)+11)))
	if ck&6 != 0 {
		goto ah
	}
aq:
	aU = ag + 1
	goto ab
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+20))
	af = ce
	ag = T
	goto an
ak:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if o == X {
		ae = x
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == cg {
		goto ar
	}
as:
	W = W + 20
	x = x + 1
	goto aj
ar:
	Z = 0
	if Y == Z {
		ad = Z
		goto u
	}
	aa = o + 16
	ab = X + 16
	aN = Y
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aO == aP {
		goto au
	}
	ad = aO - aP
u:
	if ad == 0 {
		ae = x
		goto t
	}
	goto as
au:
	ac = 1
	aQ = aN - ac
	if aQ != 0 {
		aa = aa + ac
		ab = ab + ac
		aN = aQ
		goto at
	}
	ad = Z
	goto u
al:
	aR = V
	goto am
ao:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ci&64 == 0 {
		goto aq
	}
	aT = af
	goto ap
ad:
	y = aX
	aY = d + 16
	goto ae
af:
	if y != 0 {
		goto av
	}
	if ah&1 != 0 {
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+28))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = cJ + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = al + a5<<4 + 32
	z = a5
ax:
	a6 = z - 1
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if uint32(a7) <= uint32(a6) {
		goto ay
	}
	a8 = a6
az:
	cM = *(*int32)(unsafe.Add(a, uint32(am)+28))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+a8*20)+11)))
	if cN&6 == 0 {
		goto v
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cO == 10 {
		goto aA
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cR&12 != 0 {
		goto aB
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if cV != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	A = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 111669149697
	eE = *(*int64)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	I = z
k:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = I + 1
	bg = base.B2i32(y != 0)
	goto ag
av:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	aZ = Fn3190(m, g, y, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aZ != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(c)+108))
		h = aZ
		z = cB
		goto ax
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cv&6 == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = l0 + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+9)))
	if cx == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cy - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	Fn4546(m, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto c
aw:
	a2 = 0
	m.StepsLeft = b - 1
	Fn4371(m, a2, 8473093, a2)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cD&6 == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = l0 + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+9)))
	if cF == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cG = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cG - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	Fn4546(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto c
v:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc&65280 == 0 {
		H = d
		goto w
	}
	if bc&255 == 10 {
		goto aE
	}
	an = d
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c0 + 1
	H = an
w:
	eF = *(*int64)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(h))) = eF
	I = z
	goto k
ay:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(am)+5)))
	if cL&64 == 0 {
		goto v
	}
	a8 = a7
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	I = z
	goto k
aB:
	m.StepsLeft = b - 1
	q = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 111669149698
	eD = *(*int64)(unsafe.Add(a, uint32(d)))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eD
	ba = 778
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	cU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = cU
	goto k
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cW + 1
	goto aD
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = bd + 8
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+17)))
	if cZ == 0 {
		H = be
		goto w
	}
	an = be
	goto aF
aG:
	m.StepsLeft = b - 1
	i = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, J, f, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if i == 0 {
		goto aH
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bp != 0 {
		goto aI
	}
aJ:
	bq = 0
	r = R
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	dm = m.T0[dl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, _consts[41]))
	if do != 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	s = m.T0[dp].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[41]))
	if dr != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if br == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32, int32))(m, i, c+88)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[41]))
	if dt != 0 {
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch du - 4 {
	case 0:
		goto l
	default:
		goto N
	case 2:
		goto aL
	}
O:
	bh = *(*int32)(unsafe.Add(a, uint32(J)+256))
	if bh != 0 {
		goto aG
	}
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	bk = bj + 8
	ao = c3
	goto R
s:
	K = bl
	goto j
T:
	bl = 8477279
	goto s
S:
	K = 8481381
	goto j
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	K = c6 + 16
	goto j
aH:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if da&6 == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = l0 + db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+9)))
	if dc == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dd - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn4546(m, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
m:
	dg = *(*int32)(unsafe.Add(a, _consts[41]))
	if dg != 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh
	bo = 0
	m.StepsLeft = b - 1
	di = Fn519(m, bo, bo, 8435786, c+32)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto c
aI:
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto aJ
n:
	ei = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bT
	bq = aC
	r = bT
	goto aK
l:
	if bq&1 != 0 {
		goto aM
	}
	ax = r - 1
	dW = *(*int32)(unsafe.Add(a, _consts[74]))
	bK = *(*int32)(unsafe.Add(a, _consts[75]))
	if 17 <= uint32(dW-bK) {
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bL = Fn3185(m, dY, ax, 1)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	ay = bL
aO:
	O = ay + r<<4
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if d0 == 10 {
		goto aP
	}
	n = s
aQ:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if d2 != 0 {
		goto aR
	}
	az = ay
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = d5 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if uint32(bN) <= uint32(ax) {
		goto aT
	}
	bO = ax
aU:
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+bO*20)+11)))
	if d9&2 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	F = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = 111669149697
	eI = *(*int64)(unsafe.Add(a, uint32(n)))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = eb
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(O+40))) = 778
	*(*int32)(unsafe.Add(a, uint32(O+32))) = F
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if aB != 0 {
		goto aV
	}
	bR = 11293488
aW:
	ed = *(*int32)(unsafe.Add(a, uint32(bR)))
	ee = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ee
	if aB != 0 {
		goto aX
	}
	bS = 8593637
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8513406, c+48)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[41]))
	if eg == 0 {
		aC = bP
		aD = r
		goto n
	}
	goto b
aL:
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < aq {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq <= 47 {
		goto aZ
	}
a0:
	L = e + 16
	bs = c + 84
	C = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = base.B2i32(dw == 45)
	at = int32(*(*int8)(unsafe.Add(a, uint32(L+as))))
	if base.B2i32(at == 48)&base.B2i32(2 <= uint32(ar)) != 0 {
		u = C
		goto d
	}
	bt = ar - as
	bu = 10
	if base.B2i32(bu < bt)|base.B2i32(bt == bu)&base.B2i32(51 <= at) != 0 {
		u = C
		goto d
	}
	t = at - 48
	N = as + 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = t
	if ar == N {
		goto a2
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	bv = (dy - 48) & 255
	if 9 < uint32(bv) {
		u = C
		goto d
	}
	t = t*10 + bv
	N = N + 1
	goto a1
f:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	m.StepsLeft = b - 1
	D = Fn3190(m, g, e, c+108, c+88)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if D == 0 {
		goto a3
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if dB == 10 {
		goto a4
	}
	l = s
a5:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if dD != 0 {
		goto a6
	}
a7:
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bz = au - 1
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if uint32(bA) <= uint32(bz) {
		goto a8
	}
	bB = bz
a9:
	dH = *(*int32)(unsafe.Add(a, uint32(av)+28))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+bB*20)+11)))
	if dI&2 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	E = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 111669149697
	eG = *(*int64)(unsafe.Add(a, uint32(l)))
	dK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if aw != 0 {
		goto ba
	}
	bD = 11293488
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dN
	if aw != 0 {
		goto bc
	}
	bE = 8593637
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8513406, c - -64)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[41]))
	if dP == 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bF&64 != 0 {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = dQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto b
	}
	if bF&128 != 0 {
		goto r
	}
be:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
aZ:
	if aq != 45 {
		goto f
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((dv-58)&255) < 246 {
		goto f
	}
	goto a0
bf:
	if u != 0 {
		goto l
	}
	goto f
d:
	goto bf
a2:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dx == 45 {
		goto bg
	}
	if t < 0 {
		u = C
		goto d
	}
bh:
	u = 1
	goto d
bg:
	if t-1 < 0 {
		u = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0 - t
	goto bh
z:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH&64 != 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = dT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto o
	}
	if bH&128 != 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
o:
	aC = 1
	aD = au
	goto n
y:
	eH = *(*int64)(unsafe.Add(a, uint32(l)))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dS
	*(*int64)(unsafe.Add(a, uint32(D))) = eH
	goto z
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bw&64 != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = dA - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto b
	}
	if bw&128 == 0 {
		goto be
	}
	goto r
a4:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	l = dC + 8
	goto a5
a6:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	dE = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = dE + 1
	goto a7
a8:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if dG&64 == 0 {
		goto y
	}
	bB = bA
	goto a9
ba:
	bD = aw + 4
	goto bb
bc:
	bE = 8558608
	goto bd
bi:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
aM:
	bJ = 0
	m.StepsLeft = b - 1
	Fn4371(m, bJ, 8473093, bJ)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
aN:
	*(*int32)(unsafe.Add(a, _consts[75])) = bK + 16
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = dX
	goto aO
aP:
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	n = d1 + 8
	goto aQ
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = d3 + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	az = d4
	goto aS
x:
	eJ = *(*int64)(unsafe.Add(a, uint32(n)))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O+40))) = eh
	*(*int64)(unsafe.Add(a, uint32(O+32))) = eJ
	aC = 0
	aD = r
	goto n
aT:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+5)))
	if d7&64 == 0 {
		goto x
	}
	bO = bN
	goto aU
aV:
	bR = aB + 4
	goto aW
aX:
	bS = 8558608
	goto aY
F:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto G
H:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	bW = bV + 8
	aE = em
	goto I
q:
	P = bX
	goto g
K:
	bX = 8477279
	goto q
J:
	P = 8481381
	goto g
L:
	en = *(*int32)(unsafe.Add(a, uint32(bW)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	P = ep + 16
	goto g
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ct, c, e, cu, D, cv, cw, cx, cy, a2, a3, cz, cA, ab, ac int32
	var cB, a4, ad, a5, E, F, cC, a6, cD, cE, a7, ae, a8, af, ag, cF int32
	var cG, cH, t, u, a9, ba, ah, ai, bb, cI, bc, h, cJ, aj, bd, G int32
	var be, bf, ak, cK, cL, v, bg, bh, cM, cN, al, bi, bj, H, bk, bl int32
	var I, bm, am, bn, l, bo, cO, cP, cQ, cR, an, bp, i, n, bq, J int32
	var ao, br, cS, cT, K, L, cU, cV, ap, cW, bs, aq, ar, as, bt, bu int32
	var bv, at, bw, au, cX, f, cY, bx, cZ, c0, c1, c2, c3, c4, r, by int32
	var c5, c6, c7, av, c8, bz, c9, aw, da, db, dc, dd, ax, de, df, dg int32
	var ay, bA, dh, di, dj, dk, dl, N, bB, bC, bD, dm, dn, O, do, dp int32
	var dq, dr, az, ds, dt, s, j, aA, bE, bF, bG, du, aB, dv, dw, dx int32
	var dy, dz, aC, bH, aD, dA, bI, dB, aE, dC, dD, dE, bJ, bK, w, P int32
	var aF, dF, bL, dG, aG, dH, y, dI, bM, aH, bN, Q, aI, aJ, aK, bO int32
	var dJ, dK, aL, aM, dL, bP, aN, bQ, R, S, dM, bR, dN, dO, bS, aO int32
	var bT, aP, z, dP, dQ, o, p, dR, dS, bU, bV, dT, dU, dV, dW, T int32
	var dX, dY, dZ, d0, d1, bW, d2, bX, d3, q, d4, bY, bZ, d5, d6, b0 int32
	var d7, d8, d9, ea, eb, b1, ec, ed, ee, ef, eg, U, eh, aQ, ei, b2 int32
	var ej, ek, b3, el, aR, b4, em, en, aS, aT, eo, b5, aU, b6, V, W int32
	var ep, b7, eq, er, b8, aV, b9, aW, A, aX, es, ca, et, eu, cb, ev int32
	var ew, ex, ey, ez, eA, cc, eB, cd, eC, eD, ce, eE, B, eF, eG, eH int32
	var aY, eI, eJ, eK, x, eL, eM, eN, eO, eP, eQ, cf, eR, cg, ch, eS int32
	var eT, aZ, eU, a0, eV, g, ci, cj, ck, cl, cm, cn, co, X, cp, eW int32
	var eX, C, eY, eZ, e0, e1, e2, cq, Y, Z, e3, cr, e4, e5, e6, e7 int32
	var e8, a1, e9, fa, fb, fc, k, fd, cs, fe, ff, fg, d int32
	_, _, _, _ = cz, dJ, em, eO
	aa = 0
	ct = m.G0
	c = ct - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto Z
	}
	D = aa
aa:
	if l3 == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = cw
	n = cx
ab:
	if 16 <= i {
		goto ac
	}
	if i < 0 {
		goto ad
	}
	if i == 0 {
		y = n
		goto f
	}
	f = n
y:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if bx == 0 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	da = Fn4301(m, f, l1, bx, l0, l4)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto af
	}
	if l3 == 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, _consts[76]))
	if di != 1718 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aw)+240))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if dk != 2723 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+252))
	if dl != 0 {
		goto d
	}
	N = 0
	bB = *(*int32)(unsafe.Add(a, _consts[40]))
	if bB == N {
		O = N
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC == 0 {
		O = N
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	if bD == 0 {
		O = N
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	O = base.B2i32(dm == dn)
m:
	if O != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+5)))
	if dq&16 != 0 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dr | 8
d:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if az == 0 {
		goto e
	}
	if base.B2i32(az == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(az == 8)) != 0 {
		g = l4
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ds
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8501133, c - -64)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	g = l4
c:
	d = g
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+200))
	D = base.B2i32(cu == 0)
	goto aa
z:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(eW) < 1073741824 {
		goto A
	}
	if X != 0 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	C = Fn4279(m, l0)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if C == 0 {
		goto ai
	}
	if co != 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+19)))
	if e0&64 == 0 {
		goto n
	}
	if l2 == 3 {
		goto aj
	}
	Y = 1
ak:
	m.StepsLeft = b - 1
	Z = Fn4297(m, C, l1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cr&Y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | cr
	m.StepsLeft = b - 1
	e4 = Fn4300(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6 & (Y ^ -1)
	k = e4
g:
	if cp == 0 {
		d = k
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = fd - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cs
	if cs == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ff&-1008 != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	d = k
	goto b
B:
	cn = ck
	co = cl
	X = cm
	cp = 0
	goto z
C:
	ck = ci
	cl = 1
	cm = cj
	goto B
e:
	d = 11295328
	goto b
h:
	if l2 == 3 {
		goto am
	}
	bV = 1
an:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dT&-1073741824 != 1073741824 {
		goto o
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dU&64 != 0 {
		goto ao
	}
	T = l0
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+19)))
	if dY&64 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	dZ = Fn4297(m, T, l1)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if d1&bV == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bW = Fn4300(m, T, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if bW != 11295328 {
		d = bW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	g = l4
	goto c
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bO == 0 {
		goto aq
	}
	aL = bO
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aM+(dL|aL)<<2)))
	if bP == -1 {
		goto D
	}
	aN = bP + aM
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if bQ == l1 {
		aP = aN
		goto E
	}
	R = aN
	S = bQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if base.B2i32(S == 0)|base.B2i32(dM != aL) != 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bR != dN {
		goto F
	}
	m.StepsLeft = b - 1
	dO = Fn6380(m, S+16, l1+16, bR)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		aP = R
		goto E
	}
F:
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bS == -1 {
		goto D
	}
	aO = bS + aM
	bT = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if bT != l1 {
		R = aO
		S = bT
		goto as
	}
	aP = aO
E:
	z = aP
at:
	if z == 0 {
		o = aJ
		p = aK
		goto h
	}
	if l3 == 0 {
		d = z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dQ - z - 2
	d = z
	goto b
i:
	bM = -1
	aH = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bN == aH {
		o = aH
		p = bM
		goto h
	}
	Q = bN
	aI = l0 + 24
	aJ = aH
	aK = bM
	goto p
q:
	if l3 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto i
f:
	dI = *(*int32)(unsafe.Add(a, _consts[41]))
	if dI != 0 {
		goto e
	}
	o = y
	p = 0
	goto h
G:
	aG = 0
	if D == aG {
		y = aG
		goto f
	}
	m.StepsLeft = b - 1
	Fn4294(m, t, e, l1)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	y = aG
	goto f
r:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if dF != 0 {
		d = w
		goto b
	}
	bL = 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if dG&bL == 0 {
		o = P
		p = aF
		goto h
	}
	ck = w
	cl = bL
	cm = P
	goto B
H:
	w = bJ
	P = 0
	aF = bK
	goto r
I:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == bE)|(base.B2i32(bF&7296 == bE)|base.B2i32(5 < uint32(l2))) != 0 {
		w = s
		P = j
		aF = aA
		goto r
	}
	if bF&128 == 0 {
		goto au
	}
av:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bH == 8 {
		goto aw
	}
	aE = 11295328
	if base.B2i32(bH == 0)&base.B2i32(l2 == 5) != 0 {
		d = aE
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if dC&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn3137(m, j, 8392687)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	d = aE
	goto b
x:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if cy != 0 {
		goto ay
	}
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cF != 0 {
		goto q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cG == 0 {
		goto q
	}
	if D == 0 {
		y = aa
		goto f
	}
	m.StepsLeft = b - 1
	Fn4291(m)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	y = aa
	goto f
aA:
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u&14 == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	if a9 == 0 {
		goto aB
	}
	h = a9
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cJ == h {
		goto s
	}
	if u&8 != 0 {
		goto aD
	}
aE:
	if u&4 != 0 {
		goto aF
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)+32))
	al = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if h == 0 {
		goto aG
	}
	bi = 1
	if al == h {
		am = bi
		goto J
	}
	bj = al
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if h != H {
		goto aI
	}
	bk = 0
aJ:
	if bk != 0 {
		bj = H
		goto aH
	}
	if H != 0 {
		am = bi
		goto J
	}
	bl = h
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if I != 0 {
		goto aL
	}
	bm = 0
aM:
	if bm != 0 {
		bl = I
		goto aK
	}
	am = base.B2i32(I != 0)
J:
	bn = am
aN:
	if bn == 0 {
		goto G
	}
s:
	l = t
	bo = u
aO:
	if bo&16 != 0 {
		goto aP
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if cQ != 0 {
		goto aQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cR&33554431 != 0 {
		goto aR
	}
	an = 0
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if l3 != 0 {
		goto aT
	}
aU:
	i = bp
	n = an
	goto ab
ay:
	a2 = e + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == 0 {
		goto aV
	}
	ab = a3
aW:
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+(cB|ab)<<2)))
	if a4 == -1 {
		goto K
	}
	ad = a4 + ac
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a5 == l1 {
		af = ad
		goto L
	}
	E = ad
	F = a5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(cC != ab) != 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a6 != cD {
		goto M
	}
	m.StepsLeft = b - 1
	cE = Fn6380(m, F+16, l1+16, a6)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		af = E
		goto L
	}
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a7 == -1 {
		goto K
	}
	ae = a7 + ac
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a8 != l1 {
		E = ae
		F = a8
		goto aX
	}
	af = ae
L:
	ag = af
aY:
	if ag != 0 {
		goto aA
	}
	goto az
aV:
	m.StepsLeft = b - 1
	cz = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = cA
	goto aW
K:
	ag = 0
	goto aY
a:
	m.StepsLeft = b
	return 0
aB:
	ba = 11295648
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ah == 0 {
		goto a0
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai != 0 {
		goto a1
	}
a2:
	ba = ah + 32
	goto aZ
a3:
	h = bc
	goto aC
N:
	goto a3
a0:
	bc = 0
	goto N
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bb|base.B2i32(cI != 1) != 0 {
		bc = bb
		goto N
	}
	goto a2
aD:
	aj = 0
	if base.B2i32(h == aj)|base.B2i32(h == e) != 0 {
		v = aj
		goto t
	}
	bd = e
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if h != G {
		goto a5
	}
	be = 0
a6:
	if be != 0 {
		bd = G
		goto a4
	}
	if G == 0 {
		v = aj
		goto t
	}
	m.StepsLeft = b - 1
	bf = Fn4404(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto O
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if cK&4 == 0 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cL == h {
		v = ak
		goto t
	}
O:
	v = 0
t:
	if v != 0 {
		goto a7
	}
a8:
	if u&1 != 0 {
		goto s
	}
	goto aE
a5:
	be = G
	goto a6
a7:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = 16
	if base.B2i32(bg&bh == 0)|u&bh != 0 {
		l = v
		bo = bg
		goto aO
	}
	goto a8
aF:
	cM = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if cM != e {
		goto q
	}
	goto G
aG:
	bn = 0
	goto aN
aI:
	bk = H
	goto aJ
aL:
	bm = base.B2i32(al != I)
	goto aM
aP:
	if D == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cO
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8517979, c+80)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
aQ:
	if l3 == 0 {
		f = l
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	f = l
	goto y
aR:
	an = l
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto aU
ac:
	bq = l0 + i
	if n != 0 {
		s = bq
		j = n
		aA = i
		goto I
	}
	bJ = bq
	bK = i
	goto H
ad:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		o = n
		p = i
		goto h
	}
	ao = l0 + 24
	if i == -1 {
		goto a9
	}
	br = -2 - i
	cS = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if uint32(cS*24) <= uint32(br) {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = cT + br
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L == l1 {
		d = K
		goto b
	}
	if L == 0 {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cU != cV {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != cW {
		goto j
	}
	bs = 16
	aq = 0
	if ap == aq {
		au = aq
		goto P
	}
	ar = L + bs
	as = l1 + bs
	bt = ap
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bu == bv {
		goto bb
	}
	au = bu - bv
P:
	if au == 0 {
		d = K
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = cX
	aI = ao
	aJ = n
	aK = i
	goto p
a9:
	Q = J
	aI = ao
	aJ = n
	aK = -1
	goto p
bb:
	at = 1
	bw = bt - at
	if bw != 0 {
		ar = ar + at
		as = as + at
		bt = bw
		goto ba
	}
	au = aq
	goto P
ae:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cZ&2 != 0 {
		goto bc
	}
	if l3 != 0 {
		goto bd
	}
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	r = l0 + c4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if by == 0 {
		ci = r
		cj = f
		goto C
	}
	if base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(5 < uint32(l2)) != 0 {
		d = r
		goto b
	}
	if by != 8 {
		goto bf
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(l4))) = av
	if bz&65280 == 0 {
		g = l4
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c9 + 1
	g = l4
	goto c
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526755, c+48)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto e
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c3 | 2
	goto be
bf:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c6
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8501133, c+32)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	d = r
	goto b
af:
	dc = *(*int32)(unsafe.Add(a, _consts[41]))
	if dc != 0 {
		goto e
	}
	if l3 == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, _consts[40]))
	ax = *(*int32)(unsafe.Add(a, uint32(dd)))
	if ax == 0 {
		goto k
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	if de != 82 {
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+25)))
	if df != 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dg | 2
k:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = l0 + ay
	dh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dh&33554431 == 0 {
		bJ = bA
		bK = ay
		goto H
	}
	s = bA
	j = f
	aA = ay
	goto I
au:
	bG = *(*int32)(unsafe.Add(a, _consts[77]))
	if bG == 0 {
		goto bg
	}
	aB = bG
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aB == dv {
		goto bi
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if dw&8 == 0 {
		goto bj
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	m.StepsLeft = b - 1
	dz = Fn4293(m, dy, aB)
	a = m.M
	b = m.StepsLeft
	aC = dz
Q:
	if aC != 0 {
		w = s
		P = j
		aF = aA
		goto r
	}
	goto av
bg:
	m.StepsLeft = b - 1
	du = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	aB = du
	goto bh
bi:
	aC = 1
	goto Q
bj:
	aC = 0
	goto Q
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD
	if bI&65280 == 0 {
		g = l4
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB + 1
	g = l4
	goto c
ax:
	m.StepsLeft = b - 1
	Fn3135(m, j)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	d = aE
	goto b
aq:
	m.StepsLeft = b - 1
	dJ = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = dK
	goto ar
D:
	z = 0
	goto at
am:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+212))
	if dS != 0 {
		goto bk
	}
	bU = 1
bl:
	bV = bU
	goto an
bk:
	bU = 8
	goto bl
o:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 3 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bX)+212))
	if d3 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	q = Fn4297(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	bZ = bY & 8
	if bZ == 0 {
		goto bm
	}
	if bY&1 != 0 {
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+200))
	if eA != 0 {
		ce = q
		goto S
	}
u:
	cg = 11295328
	ch = base.B2i32(bZ == 0)
bn:
	cn = cg
	co = 0
	X = o
	cp = ch
	goto z
ao:
	m.StepsLeft = b - 1
	dV = Fn4273(m, l0)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	T = dW
	goto ap
v:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	g = a0
	goto c
w:
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	g = aZ
	goto c
bo:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4305(m, eS, l1)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto e
bp:
	if p == 0 {
		goto bo
	}
	cg = cc
	ch = 0
	goto bn
T:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eF | 1
	m.StepsLeft = b - 1
	Fn4304(m, l0, l1, l4)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eH & -2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if aY == 0 {
		goto bq
	}
	if base.B2i32(aY == 10)|base.B2i32(5 < uint32(l2))|(base.B2i32(int32(1)<<(uint(l2)%32)&38 == 0)|base.B2i32(aY == 8)) != 0 {
		x = l4
		goto U
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eJ
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411120, c+16)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	x = l4
U:
	if o != 0 {
		goto br
	}
bs:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cf
	if cf == 0 {
		a0 = x
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eR&-1008 == 0 {
		aZ = x
		goto w
	}
	g = x
	goto c
S:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE + 1
	B = ce
	goto T
R:
	cc = 11295328
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+200))
	if eB == 0 {
		ci = cc
		cj = o
		goto C
	}
	m.StepsLeft = b - 1
	cd = Fn4297(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if eD&1 != 0 {
		goto bp
	}
	ce = cd
	goto S
bm:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d6 | 8
	b0 = c + 96
	m.StepsLeft = b - 1
	Fn4303(m, l0, l1, b0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d8 & -9
	m.StepsLeft = b - 1
	d9 = Fn4584(m, b0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+96)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if 16 <= p {
		goto bu
	}
	if 0 <= p {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aR == 0 {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b4 == 0 {
		goto bv
	}
	aS = b4
bw:
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT+(eo|aS)<<2)))
	if b5 == -1 {
		goto V
	}
	aU = b5 + aT
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if b6 == l1 {
		aW = aU
		goto W
	}
	V = aU
	W = b6
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if base.B2i32(W == 0)|base.B2i32(ep != aS) != 0 {
		goto X
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b7 != eq {
		goto X
	}
	m.StepsLeft = b - 1
	er = Fn6380(m, W+16, l1+16, b7)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		aW = V
		goto W
	}
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if b8 == -1 {
		goto V
	}
	aV = b8 + aT
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if b9 != l1 {
		V = aV
		W = b9
		goto bx
	}
	aW = aV
W:
	A = aW
by:
	if A == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	es = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX
	if ca&65280 != 0 {
		goto bz
	}
bA:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = eu - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb
	if cb == 0 {
		a0 = l4
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ev&-1008 == 0 {
		aZ = l4
		goto w
	}
	g = l4
	goto c
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = eb - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b1
	if b1 == 0 {
		goto bB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ed&-1008 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	Fn4547(m, c+96)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto e
bB:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto Y
l:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+200))
	if ex == 0 {
		goto u
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ey&1 != 0 {
		goto u
	}
	B = q
	goto T
bu:
	U = l0 + p
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if eh == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	ei = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(l4))) = aQ
	if b2&65280 != 0 {
		goto bC
	}
bD:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = ek - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	if b3 == 0 {
		a0 = l4
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if el&-1008 != 0 {
		g = l4
		goto c
	}
	aZ = l4
	goto w
bC:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ej + 1
	goto bD
bv:
	m.StepsLeft = b - 1
	em = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = en
	goto bw
V:
	A = 0
	goto by
bz:
	et = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = et + 1
	goto bA
bq:
	x = 11295328
	goto U
br:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+200))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	m.StepsLeft = b - 1
	eO = Fn3176(m, o, x, int32(uint32(eN)>>31), 1)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto bs
A:
	a1 = 11295328
	if l2 == 3 {
		k = a1
		goto g
	}
	if X != 0 {
		goto bE
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527545, c)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	k = a1
	goto g
ag:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+12)))
	if eX&4 == 0 {
		goto A
	}
	goto ah
ai:
	k = 11295328
	goto g
n:
	m.StepsLeft = b - 1
	e7 = Fn4300(m, C, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	k = e7
	goto g
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+212))
	if e2 != 0 {
		goto bF
	}
	cq = 1
bG:
	Y = cq
	goto ak
bF:
	cq = 8
	goto bG
bE:
	m.StepsLeft = b - 1
	Fn4306(m, X, l1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	k = a1
	goto g
al:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, cj, c, ak, al, g, am, ck, cl, cm, cn, a3, a4, co, cp, an int32
	var ao, cq, a5, ap, a6, K, L, cr, a7, cs, ct, a8, aq, a9, ar, as int32
	var cu, cv, cw, r, s, ba, bb, at, au, bc, cx, bd, h, cy, av, be int32
	var N, bf, bg, aw, cz, cA, t, bh, bi, cB, cC, ax, bj, bk, O, bl int32
	var bm, P, bn, ay, bo, k, bp, bq, br, cD, cE, cF, cG, az, bs, l int32
	var u, bt, e, cH, bu, cI, cJ, cK, cL, cM, bv, cN, cO, bw, cP, aA int32
	var cQ, cR, Q, bx, cS, cT, cU, cV, aB, cW, cX, cY, by, cZ, aC, bz int32
	var c0, aD, c1, c2, c3, c4, c5, aE, c6, c7, bA, c8, aF, c9, da, bB int32
	var db, aG, i, R, n, S, T, dc, dd, de, df, aH, dg, dh, bC, di int32
	var C, D, dj, dk, dl, aI, bD, dm, aJ, dn, do, dp, dq, dr, aK, ds int32
	var bE, bF, bG, bH, p, v, E, U, V, dt, du, bI, dv, bJ, dw, bK int32
	var dx, F, aL, dy, bL, aM, w, x, aN, y, bM, dz, dA, bN, bO, dB int32
	var aO, bP, dC, dD, aP, aQ, dE, bQ, aR, bR, W, X, dF, bS, dG, dH int32
	var bT, aS, bU, aT, Y, dI, bV, dJ, G, z, H, dK, dL, dM, dN, Z int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, A, dZ, d0, d1, d2 int32
	var d3, bW, bX, d4, aU, d5, d6, d7, bY, d8, d9, ea, eb, ec, ed, ee int32
	var ef, aa, ab, eg, bZ, eh, ac, ei, b0, b1, ej, ek, el, em, b2, en int32
	var eo, ep, eq, er, es, et, eu, ad, ae, ev, ew, aV, b3, b4, ex, aW int32
	var b5, ey, ez, eA, b6, eB, o, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, b7, eM, I, j, af, ag, ah, b8, b9, eN, aX, eO, eP, aY, eQ int32
	var eR, eS, ca, eT, aZ, eU, B, eV, eW, eX, f, a0, eY, cb, J, cc int32
	var eZ, a1, e0, e1, cd, ce, cf, e2, a2, cg, e3, ai, e4, e5, ch, e6 int32
	var q, e7, e8, ci, e9, fa, d int32
	var fb, fc, fd, fe int64
	_, _, _ = co, dC, eF
	aj = 0
	cj = m.G0
	c = cj - 80
	m.G0 = c
	ak = l2 + 4
	al = l2 + 8
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if l3 == aj {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != ck {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = cl
	u = cm
R:
	if 15 < l {
		goto S
	}
	if l < 0 {
		w = u
		x = l
		goto d
	}
	if l == 0 {
		F = u
		goto e
	}
	e = u
t:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if bu == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	cO = Fn4302(m, e)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		Q = 1
		goto k
	}
	bw = 0
	cP = *(*int32)(unsafe.Add(a, _consts[40]))
	aA = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if aA == l0 {
		Q = bw
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if cQ&-1073741824 == 1073741824 {
		goto U
	}
V:
	Q = 1
k:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 0 {
		goto W
	}
	if bx&512 != 0 {
		goto X
	}
	if l3 == 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, _consts[40]))
	aB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if aB == 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if cW != 24 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+25)))
	if cX != 0 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cY | 4
f:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cZ&33554431 != 0 {
		aG = by
		goto u
	}
	aC = by
Y:
	bF = l0 + aC
	bG = aC
Z:
	bH = 0
	p = bF
	v = bH
	E = bG
	U = bH
	V = 1
l:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dt != 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bJ&1 == 0 {
		G = v
		z = E
		H = U
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(bJ&4 == 0)|base.B2i32(uint32(dw) < 1073741824) != 0 {
		aa = v
		ab = E
		goto m
	}
ab:
	m.StepsLeft = b - 1
	et = Fn4310(m, l0, l1, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = et
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
h:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b8 == ah {
		aX = ah
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if b9 == 0 {
		aX = ah
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aX = int32(uint32(eN) >> 31)
v:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if eO == 0 {
		B = j
		goto w
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if eP == 10 {
		goto ac
	}
	aZ = j
ad:
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eU
	B = aZ
w:
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	f = B
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a0 == 0 {
		d = f
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	cb = eY - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cb
	if cb == 0 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if e9&-1008 != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, ci)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	d = f
	goto b
x:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ev
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fd
	aV = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b3 == aV {
		aW = aV
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	if b4 == 0 {
		aW = aV
		goto y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aW = int32(uint32(ex) >> 31)
y:
	b5 = c + 32
	m.StepsLeft = b - 1
	ey = Fn3138(m, ae, b5, aW)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = eA - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6
	if b6 == 0 {
		goto ag
	}
	if ey == 0 {
		goto ah
	}
	b7 = c + 32
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eM & -4
	I = b7
	j = ad
	af = b7 | 4
	ag = c + 40
	goto h
i:
	d = l2
	goto b
z:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto i
m:
	if 16 <= ab {
		goto ai
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b1&8192 != 0 {
		goto aj
	}
	if b1&32768 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ek = Fn4312(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		goto A
	}
	d = 11295344
	goto b
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(ef) {
		goto ab
	}
	aa = G
	ab = z
	goto m
al:
	if z != 0 {
		goto am
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4305(m, ed, l1)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	d = 11295344
	goto b
B:
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto i
g:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dK&-1073741824 != 1073741824 {
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if dL&64 != 0 {
		goto an
	}
	Z = l0
ao:
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	if dP&64 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dQ = Fn4297(m, Z, l1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if dS&2 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	dT = Fn4309(m, Z, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	d = dT
	goto b
d:
	aN = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aN {
		G = w
		z = x
		H = aN
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 2 <= uint32(bM) {
		goto ap
	}
	aO = y
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bP == 0 {
		goto ar
	}
	aP = bP
as:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ+(dE|aP)<<2)))
	if bQ == -1 {
		goto C
	}
	aR = bQ + aQ
	bR = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if bR == l1 {
		aT = aR
		goto D
	}
	W = aR
	X = bR
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if base.B2i32(X == 0)|base.B2i32(dF != aP) != 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS != dG {
		goto E
	}
	m.StepsLeft = b - 1
	dH = Fn6380(m, X+16, l1+16, bS)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		aT = W
		goto D
	}
E:
	bT = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if bT == -1 {
		goto C
	}
	aS = bT + aQ
	bU = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if bU != l1 {
		W = aS
		X = bU
		goto at
	}
	aT = aS
D:
	Y = aT
au:
	if Y == 0 {
		G = w
		z = x
		H = aN
		goto g
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if dI == 0 {
		I = l2
		j = Y
		af = ak
		ag = al
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dJ + 1
	I = l2
	j = Y
	af = ak
	ag = al
	goto h
o:
	bL = -1
	aM = 0
	if l3 == aM {
		w = aM
		x = bL
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	w = aM
	x = bL
	goto d
e:
	aL = 0
	dy = *(*int32)(unsafe.Add(a, _consts[41]))
	if dy == aL {
		G = F
		z = aL
		H = aL
		goto g
	}
	d = 11295344
	goto b
F:
	bK = 0
	if am != 0 {
		F = bK
		goto e
	}
	m.StepsLeft = b - 1
	Fn4294(m, r, g, l1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	F = bK
	goto e
G:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&7296 != 0 {
		goto av
	}
	bC = S
aw:
	p = n
	v = i
	E = R
	U = bC
	V = 0
	goto l
s:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if cn != 0 {
		goto ax
	}
ay:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cu != 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cv == 0 {
		goto o
	}
	if am != 0 {
		F = aj
		goto e
	}
	m.StepsLeft = b - 1
	Fn4291(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	F = aj
	goto e
az:
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s&14 == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, _consts[77]))
	if ba == 0 {
		goto aA
	}
	h = ba
aB:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cy == h {
		goto p
	}
	if s&8 != 0 {
		goto aC
	}
aD:
	if s&4 != 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(cC)+20))
	if h == 0 {
		goto aF
	}
	bj = 1
	if ax == h {
		ay = bj
		goto H
	}
	bk = ax
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if h != O {
		goto aH
	}
	bl = 0
aI:
	if bl != 0 {
		bk = O
		goto aG
	}
	if O != 0 {
		ay = bj
		goto H
	}
	bm = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if P != 0 {
		goto aK
	}
	bn = 0
aL:
	if bn != 0 {
		bm = P
		goto aJ
	}
	ay = base.B2i32(P != 0)
H:
	bo = ay
aM:
	if bo == 0 {
		goto F
	}
p:
	k = r
	bp = s
aN:
	if bp&16 != 0 {
		goto aO
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if cF != 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cG&33554431 != 0 {
		goto aQ
	}
	az = 0
aR:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 != 0 {
		goto aS
	}
aT:
	l = bs
	u = az
	goto R
ax:
	a3 = g + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto aU
	}
	an = a4
aV:
	ao = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+(cq|an)<<2)))
	if a5 == -1 {
		goto I
	}
	ap = a5 + ao
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if a6 == l1 {
		ar = ap
		goto J
	}
	K = ap
	L = a6
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if base.B2i32(L == 0)|base.B2i32(cr != an) != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a7 != cs {
		goto K
	}
	m.StepsLeft = b - 1
	ct = Fn6380(m, L+16, l1+16, a7)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		ar = K
		goto J
	}
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if a8 == -1 {
		goto I
	}
	aq = a8 + ao
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if a9 != l1 {
		K = aq
		L = a9
		goto aW
	}
	ar = aq
J:
	as = ar
aX:
	if as != 0 {
		goto az
	}
	goto ay
aU:
	m.StepsLeft = b - 1
	co = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = cp
	goto aV
I:
	as = 0
	goto aX
a:
	m.StepsLeft = b
	return 0
aA:
	bb = 11295648
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(bb)))
	if at == 0 {
		goto aZ
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au != 0 {
		goto a0
	}
a1:
	bb = at + 32
	goto aY
a2:
	h = bd
	goto aB
L:
	goto a2
aZ:
	bd = 0
	goto L
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bc|base.B2i32(cx != 1) != 0 {
		bd = bc
		goto L
	}
	goto a1
aC:
	av = 0
	if base.B2i32(h == av)|base.B2i32(h == g) != 0 {
		t = av
		goto q
	}
	be = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if h != N {
		goto a4
	}
	bf = 0
a5:
	if bf != 0 {
		be = N
		goto a3
	}
	if N == 0 {
		t = av
		goto q
	}
	m.StepsLeft = b - 1
	bg = Fn4404(m, h+88, l1)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bg)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if cz&4 == 0 {
		goto M
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if cA == h {
		t = aw
		goto q
	}
M:
	t = 0
q:
	if t != 0 {
		goto a6
	}
a7:
	if s&1 != 0 {
		goto p
	}
	goto aD
a4:
	bf = N
	goto a5
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = 16
	if base.B2i32(bh&bi == 0)|s&bi != 0 {
		k = t
		bp = bh
		goto aN
	}
	goto a7
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cB != g {
		goto o
	}
	goto F
aF:
	bo = 0
	goto aM
aH:
	bl = O
	goto aI
aK:
	bn = base.B2i32(ax != P)
	goto aL
aO:
	bq = -1
	br = 0
	if am != 0 {
		w = br
		x = bq
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cD
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8517979, c+16)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	w = br
	x = bq
	goto d
aP:
	if l3 == 0 {
		e = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	e = k
	goto t
aQ:
	az = k
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto aT
S:
	bt = l0 + l
	if u != 0 {
		i = u
		R = l
		n = bt
		goto G
	}
	bF = bt
	bG = l
	goto Z
u:
	i = e
	R = aG
	n = l0 + aG
	goto G
W:
	if bx&7168 == 0 {
		goto N
	}
	bz = *(*int32)(unsafe.Add(a, _consts[77]))
	if bz == 0 {
		goto a8
	}
	aD = bz
a9:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD == c1 {
		goto ba
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if c2&8 == 0 {
		goto bb
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	m.StepsLeft = b - 1
	c5 = Fn4293(m, c4, aD)
	a = m.M
	b = m.StepsLeft
	aE = c5
O:
	if aE != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392698)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	d = 11295344
	goto b
T:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if cI&2 != 0 {
		goto bc
	}
	if l3 != 0 {
		goto bd
	}
be:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cN&33554431 == 0 {
		aC = bv
		goto Y
	}
	aG = bv
	goto u
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8526808, c)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	d = 11295344
	goto b
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cM | 4
	goto be
U:
	m.StepsLeft = b - 1
	cR = Fn4274(m, aA)
	a = m.M
	b = m.StepsLeft
	if cR == l0 {
		Q = bw
		goto k
	}
	goto V
X:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn4308(m, cT, l1, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d = 11295344
	goto b
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7 + bA
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = 0
	m.StepsLeft = b - 1
	Fn3107(m, bu, l0, c8, aF, bA, l2, aF, aF)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = da - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	if bB == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if db&-1008 == 0 {
		goto B
	}
	goto i
a8:
	m.StepsLeft = b - 1
	c0 = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	aD = c0
	goto a9
ba:
	aE = 1
	goto O
bb:
	aE = 0
	goto O
j:
	if D&128 == 0 {
		goto r
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dj == 0 {
		goto r
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dk&2 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3133(m, i)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = 11295344
	goto b
bf:
	di = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = aH
	D = di
	goto j
av:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if dc != 0 {
		C = S
		D = T
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dd&1 != 0 {
		C = S
		D = T
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de)+204))
	if df == 0 {
		C = S
		D = T
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn4297(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dh&2 != 0 {
		goto bf
	}
	bC = aH
	goto aw
r:
	aI = 0
	if D&7168 == aI {
		p = n
		v = i
		E = R
		U = C
		V = aI
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, _consts[77]))
	if bD == 0 {
		goto bg
	}
	aJ = bD
bh:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aJ == dn {
		goto bi
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if do&8 == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	m.StepsLeft = b - 1
	dr = Fn4293(m, dq, aJ)
	a = m.M
	b = m.StepsLeft
	aK = dr
P:
	if aK != 0 {
		p = n
		v = i
		E = R
		U = C
		V = aI
		goto l
	}
	m.StepsLeft = b - 1
	Fn3137(m, i, 8392698)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bE = 11295344
	if l3 == 0 {
		d = bE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	d = bE
	goto b
bg:
	m.StepsLeft = b - 1
	dm = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	aJ = dm
	goto bh
bi:
	aK = 1
	goto P
bj:
	aK = 0
	goto P
aa:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if du != 0 {
		goto bk
	}
bl:
	if V != 0 {
		I = l2
		j = p
		af = ak
		ag = al
		goto h
	}
	ad = p
	ae = v
	goto x
bk:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	dv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dv + 1
	goto bl
ap:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dz&64 != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bM - 1
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = dA
bn:
	m.StepsLeft = b - 1
	bO = Fn4433(m, bN)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bO
	aO = bO
	goto aq
bm:
	bN = y
	goto bn
ar:
	m.StepsLeft = b - 1
	dC = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = dD
	goto as
C:
	Y = 0
	goto au
n:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+204))
	if dW == 0 {
		goto ak
	}
	if H == 0 {
		goto bo
	}
	A = H
bp:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dZ&2 != 0 {
		goto al
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d1 | 2
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d2
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d3&64 != 0 {
		goto bq
	}
	bW = 262
br:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bX)+204))
	aU = 0
	m.StepsLeft = b - 1
	Fn3107(m, d4, l0, bX, aU, 2, c+48, aU, aU)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d6 & -3
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	if bY == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d8&-1008 != 0 {
		goto i
	}
	goto B
an:
	m.StepsLeft = b - 1
	dM = Fn4273(m, l0)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	Z = dN
	goto ao
bo:
	m.StepsLeft = b - 1
	dX = Fn4297(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	A = dX
	goto bp
bq:
	bW = 6
	goto br
am:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ea) < 1073741824 {
		aa = G
		ab = z
		goto m
	}
	m.StepsLeft = b - 1
	eb = Fn4310(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	d = eb
	goto b
ai:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if eg != 0 {
		goto bs
	}
bt:
	ac = l0 + ab
	if aa != 0 {
		ad = ac
		ae = aa
		goto x
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(ac))) = fc
	d = ac
	goto b
bs:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eh + 1
	goto bt
aj:
	m.StepsLeft = b - 1
	Fn4311(m, b0, l1)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	d = 11295344
	goto b
A:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if em != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	eo = Fn4286(m, l0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eq = Fn4439(m, eo, l1, l2)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = eq
	goto b
bu:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
	goto bv
ag:
	eB = m.G0
	o = eB - 16
	m.G0 = o
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	eF = Fn4664(m, eE, o+12, o+8, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	eH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eH
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8429708, o)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.G0 = o + 16
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, b5)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	d = 11295344
	goto b
ah:
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	d = 11295344
	goto b
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if eQ != 0 {
		goto bw
	}
	ca = aY + 8
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+17)))
	if eT == 0 {
		B = ca
		goto w
	}
	aZ = ca
	goto ad
bw:
	m.StepsLeft = b - 1
	eR = Fn3174(m, j, I, 2, aX, c+28)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	f = eR
	goto ae
af:
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	if J == 0 {
		q = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cc == 0 {
		q = f
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if eZ == 1 {
		q = f
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a1 == 0 {
		q = f
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+24)))
	if e0 != 24 {
		q = f
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+27)))
	if e1 == 0 {
		q = f
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cd&65280 == 0 {
		ai = f
		goto Q
	}
	if cd&255 == 10 {
		goto bx
	}
	a2 = f
by:
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = e3 + 1
	ai = a2
Q:
	fe = *(*int64)(unsafe.Add(a, uint32(ai)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	ch = J + e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(ch))) = fe
	q = 0
c:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4546(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	d = q
	goto b
bx:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	cf = ce + 8
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+17)))
	if e2 == 0 {
		ai = cf
		goto Q
	}
	a2 = cf
	goto by
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, f, o, d, p, q, r, e, s, i, t, u, v int32
	var w, x, g, j, k, y int32
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	d = Fn4279(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	k = 11295344
f:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	if l4 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+19)))
	if r&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4297(m, d, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i&2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i | 2
	m.StepsLeft = b - 1
	t = Fn4309(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v & -3
	g = t
g:
	if g == c {
		goto h
	}
	j = g
i:
	k = j
	goto f
b:
	m.StepsLeft = b - 1
	w = Fn4309(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto g
h:
	j = l2
	goto i
}
func Fn4536(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, G, d, e, cA, f, s, cB, bO, cC, cD, cE, bP, bQ, cF int32
	var H, g, h, cG, j, af, cH, cI, cJ, ag, aQ, k, l, aR, aS, bR int32
	var bS, cK, I, cL, bT, cM, cN, aT, aU, t, u, J, K, cO, bU, bV int32
	var cP, cQ, cR, L, aV, cS, cT, bW, cU, cV, cW, aW, cX, aX, cY, cZ int32
	var c0, bX, c1, c2, bY, bZ, c3, c4, c5, ah, aY, n, o, aZ, a0, b0 int32
	var b1, c6, N, c7, b2, c8, c9, a1, a2, v, w, x, da, a3, a4, db int32
	var b3, ai, a5, y, z, dc, O, dd, b4, de, df, a6, a7, a8, a9, aj int32
	var ak, al, b5, b6, dg, A, am, dh, di, ba, dj, P, dk, b7, Q, an int32
	var ao, ap, R, aq, dl, dm, bb, dn, S, do, b8, dp, dq, bc, bd, dr int32
	var T, ds, b9, ca, be, bf, ar, as, U, at, dt, V, du, cb, W, au int32
	var av, aw, ax, ay, dv, X, dw, cc, dx, dy, bg, bh, r, p, bi, cd int32
	var ce, cf, cg, ch, dz, dA, dB, dC, B, bj, bk, C, ci, dD, bl, cj int32
	var dE, dF, bm, bn, bo, bp, Y, Z, dG, dH, aa, dI, bq, br, ck, dJ int32
	var dK, bs, bt, D, az, bu, E, dL, bv, cl, dM, dN, bw, bx, by, bz int32
	var aA, aB, aC, cm, cn, dO, F, aD, dP, dQ, bA, dR, bB, co, aE, ab int32
	var aF, aG, ac, aH, dS, dT, bC, dU, bD, cp, dV, dW, bE, bF, dX, bG int32
	var cq, cr, aI, bH, bI, aJ, ad, aK, dY, bJ, cs, aL, ae, aM, aN, aO int32
	var aP, dZ, bK, ct, d0, d1, bL, bM, i, q, bN, cu, cv, cw, cx, cy int32
	_ = cC
	cz = m.G0
	c = cz - 16
	m.G0 = c
	G = l0
	d = l1
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = G
	s = cA
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s&-1073741824 != 1073741824 {
		i = d
		q = e
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto x
	}
	switch s&15 - 7 {
	case 0:
		aA = f
		aB = d
		aC = e
		goto n
	case 1:
		goto y
	default:
		i = d
		q = e
	case 3:
		goto z
	}
b:
	if q == 0 {
		goto A
	}
	cu = q - 1
	cv = i
	cw = cu
	cx = i + cu<<2 + 8
B:
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 0 {
		G = cy
		d = cv
		e = cw
		goto f
	}
C:
	m.G0 = c + 16
	m.StepsLeft = b
	return
D:
	ad = bH
	aK = bI
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		i = aI
		q = aJ
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+9))))
	if dY&2 != 0 {
		goto F
	}
G:
	ad = ad + 16
	aK = aK - 1
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s & 1073741823
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO == 0 {
		goto H
	}
	bP = bO
I:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = f
	g = bQ
	h = cF
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = H
	af = cG
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch af&15 - 7 {
	case 0:
		aj = j
		ak = g
		al = h
		goto o
	case 1:
		goto K
	default:
		r = g
		p = h
	case 3:
		goto L
	}
c:
	if r == 0 {
		goto M
	}
	cd = r - 1
	ce = cd
	cf = p
	cg = p + cd<<2 + 8
N:
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		H = ch
		g = ce
		h = cf
		goto g
	}
O:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dz))) = d
	i = d
	q = e
	goto b
H:
	m.StepsLeft = b - 1
	cC = Fn4535(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD == 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
		bP = cE
		goto I
	}
a:
	m.StepsLeft = b
	return
P:
	U = be
	at = bf
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 0 {
		r = ar
		p = as
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(U+9))))
	if dt&2 != 0 {
		goto R
	}
S:
	U = U + 16
	at = at - 1
	goto Q
h:
	goto P
L:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if dr&2 == 0 {
		r = g
		p = h
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ds + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if uint32(b9) < 1073741824 {
		r = g
		p = h
		goto c
	}
	ca = b9 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ca
	j = T
	af = ca
	goto J
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dg&4 != 0 {
		be = b5
		bf = b6
		ar = ak
		as = al
		goto h
	}
	A = b5
	am = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 0 {
		r = ak
		p = al
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if dh == 12 {
		goto U
	}
	ba = A
V:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+9)))
	if dj&2 == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dk + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(b7) < 1073741824 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b7 & 1073741823
	Q = A
	an = am
	ao = ak
	ap = al
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + 24
	aq = an - 1
	if aq == 0 {
		H = P
		g = ao
		h = ap
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Q+32))))
	if dl == 12 {
		goto W
	}
	bb = R
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+9)))
	if dn&2 == 0 {
		Q = R
		an = aq
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = do + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(b8) <= 1073741823 {
		Q = R
		an = aq
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = b8 & 1073741823
	if ao == 1022 {
		goto Y
	}
	bc = ao
	bd = ap
Z:
	*(*int32)(unsafe.Add(a, uint32(bd+bc<<2)+8)) = S
	Q = R
	an = aq
	ao = bc + 1
	ap = bd
	goto i
K:
	if af&512 != 0 {
		r = g
		p = h
		goto c
	}
	if af&128 == 0 {
		J = g
		K = h
		goto q
	}
	m.StepsLeft = b - 1
	Fn4503(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = cI
	aQ = cJ
	k = g
	l = h
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		J = k
		K = l
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS&512 == 0 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aS & -65537
	bR = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS <= -1073741825 {
		goto ab
	}
	if aS&131072 != 0 {
		t = k
		u = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cL + 1
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(bT) < 1073741824 {
		t = k
		u = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bT & 1073741823
	if k == 1022 {
		goto ac
	}
	aT = k
	aU = l
ad:
	*(*int32)(unsafe.Add(a, uint32(aU+aT<<2)+8)) = I
	t = aT + 1
	u = aU
d:
	ag = ag + 32
	aQ = aQ - 2
	k = t
	l = u
	goto aa
q:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(cO)+88))
	if bU == 2780 {
		goto ae
	}
	m.StepsLeft = b - 1
	x = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, j, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = db + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(b3) < 1073741824 {
		be = a3
		bf = a4
		ar = J
		as = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b3 & 1073741823
	ai = a3
	a5 = a4
	y = J
	z = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		aj = x
		ak = y
		al = z
		goto o
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ai+9))))
	if dc&2 == 0 {
		a8 = y
		a9 = z
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(ai)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dd + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if uint32(b4) < 1073741824 {
		a8 = y
		a9 = z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b4 & 1073741823
	if y == 1022 {
		goto ag
	}
	a6 = y
	a7 = z
ah:
	*(*int32)(unsafe.Add(a, uint32(a7+a6<<2)+8)) = O
	a8 = a6 + 1
	a9 = a7
r:
	ai = ai + 16
	a5 = a5 - 1
	y = a8
	z = a9
	goto af
ab:
	if bS&1073740800 != 0 {
		t = k
		u = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn4544(m, bR)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	t = k
	u = l
	goto d
ac:
	m.StepsLeft = b - 1
	cM = Fn4535(m, l)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aT = 0
	aU = cM
	goto ad
ae:
	bV = 11296552
	cP = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j-28)))
	cR = *(*int32)(unsafe.Add(a, uint32(j-32)))
	L = cR
	aV = cQ * 24
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bZ
	c3 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = (c3 - bZ) >> 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = c4
	aY = c5
	n = J
	o = K
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		r = n
		p = o
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0&512 == 0 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = a0 & -131073
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 <= -1073741825 {
		goto al
	}
	if a0&65536 != 0 {
		v = n
		w = o
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c7 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(b2) < 1073741824 {
		v = n
		w = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2 & 1073741823
	if n == 1022 {
		goto am
	}
	a1 = n
	a2 = o
an:
	*(*int32)(unsafe.Add(a, uint32(a2+a1<<2)+8)) = N
	v = a1 + 1
	w = a2
e:
	ah = ah + 32
	aY = aY - 2
	n = v
	o = w
	goto ak
aj:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if cS != 0 {
		goto ao
	}
ap:
	bY = 24
	L = L + bY
	aV = aV - bY
	goto ai
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(L+16)))
	bW = *(*int32)(unsafe.Add(a, _consts[79]))
	cU = *(*int32)(unsafe.Add(a, _consts[80]))
	if bW == cU {
		goto aq
	}
	aW = bW
ar:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(aW))) = cT << 3
	cX = *(*int32)(unsafe.Add(a, _consts[79]))
	aX = cX + 16
	*(*int32)(unsafe.Add(a, _consts[79])) = aX
	cY = *(*int32)(unsafe.Add(a, _consts[80]))
	if cY == aX {
		goto as
	}
	bX = aX
at:
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	c1 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = 13
	c2 = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = c2 + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4543(m, bV)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[79]))
	aW = cW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4543(m, bV)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[79]))
	bX = c0
	goto at
al:
	if b1&1073740800 != 0 {
		v = n
		w = o
		goto e
	}
	m.StepsLeft = b - 1
	Fn4544(m, b0)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	v = n
	w = o
	goto e
am:
	m.StepsLeft = b - 1
	c8 = Fn4535(m, o)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a1 = 0
	a2 = c8
	goto an
ag:
	m.StepsLeft = b - 1
	de = Fn4535(m, z)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a6 = 0
	a7 = de
	goto ah
U:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = di
	goto V
p:
	A = A + 24
	am = am - 1
	goto T
W:
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = dm
	goto X
Y:
	m.StepsLeft = b - 1
	dp = Fn4535(m, ap)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bc = 0
	bd = dp
	goto Z
au:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cb & 1073741823
	W = U
	au = at
	av = ar
	aw = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = W + 16
	ay = au - 1
	if ay == 0 {
		H = V
		g = av
		h = aw
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(W+25))))
	if dv&2 == 0 {
		W = ax
		au = ay
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(ax)))
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dw + 1
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(cc) <= 1073741823 {
		W = ax
		au = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cc & 1073741823
	if av == 1022 {
		goto av
	}
	bg = av
	bh = aw
aw:
	*(*int32)(unsafe.Add(a, uint32(bh+bg<<2)+8)) = X
	W = ax
	au = ay
	av = bg + 1
	aw = bh
	goto j
R:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = du + 1
	cb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 1073741824 <= uint32(cb) {
		goto au
	}
	goto S
av:
	m.StepsLeft = b - 1
	dx = Fn4535(m, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bg = 0
	bh = dx
	goto aw
M:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if bi == 0 {
		goto O
	}
	ce = 1021
	cf = bi
	cg = bi + 4092
	goto N
k:
	goto D
z:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if dX&2 == 0 {
		i = d
		q = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if -1073741825 < cq {
		i = d
		q = e
		goto b
	}
	cr = cq&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cr
	f = bG
	s = cr
	goto w
n:
	cm = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if dO&4 != 0 {
		aI = aB
		bH = cm
		bI = cn
		aJ = aC
		goto k
	}
	F = cm
	aD = cn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		i = aB
		q = aC
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if dP == 12 {
		goto ay
	}
	bA = F
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+9)))
	if dR&2 == 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	co = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if -1073741825 < co {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = co&1073741823 | 1073741824
	aE = aB
	ab = F
	aF = aD
	aG = aC
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 24
	aH = aF - 1
	if aH == 0 {
		G = bB
		d = aE
		e = aG
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ab+32))))
	if dS == 12 {
		goto aA
	}
	bC = ac
aB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+9)))
	if dU&2 == 0 {
		ab = ac
		aF = aH
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if -1073741824 <= cp {
		ab = ac
		aF = aH
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = cp&1073741823 | 1073741824
	if aG == 1022 {
		goto aC
	}
	bE = aE
	bF = aG
aD:
	*(*int32)(unsafe.Add(a, uint32(bE+bF<<2)+8)) = bD
	aE = bE
	ab = ac
	aF = aH
	aG = bF + 1
	goto l
y:
	if s&512 != 0 {
		i = d
		q = e
		goto b
	}
	if s&128 == 0 {
		Y = d
		Z = e
		goto t
	}
	m.StepsLeft = b - 1
	Fn4504(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	B = d
	bj = dC
	bk = dB
	C = e
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		Y = B
		Z = C
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if dD&2 == 0 {
		bo = B
		bp = C
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if -1073741825 < cj {
		bo = B
		bp = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cj&1073741823 | 1073741824
	if C == 1022 {
		goto aF
	}
	bm = B
	bn = C
aG:
	*(*int32)(unsafe.Add(a, uint32(bm+bn<<2)+8)) = bl
	bo = bm
	bp = bn + 1
u:
	B = bo
	bj = bj - 1
	bk = bk + 16
	C = bp
	goto aE
t:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+88))
	m.StepsLeft = b - 1
	aa = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, f, c+4, c)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 0 {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if -1073741825 < ck {
		aI = Y
		bH = bq
		bI = br
		aJ = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ck&1073741823 | 1073741824
	if Z == 1022 {
		goto aH
	}
	bs = Y
	bt = Z
aI:
	*(*int32)(unsafe.Add(a, uint32(bs+bt<<2)+8)) = aa
	D = bs
	az = bq
	bu = br
	E = bt + 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 0 {
		aA = aa
		aB = D
		aC = E
		goto n
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	if dL&2 == 0 {
		by = D
		bz = E
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if -1073741825 < cl {
		by = D
		bz = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = cl&1073741823 | 1073741824
	if E == 1022 {
		goto aK
	}
	bw = D
	bx = E
aL:
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2)+8)) = bv
	by = bw
	bz = bx + 1
v:
	D = by
	az = az + 16
	bu = bu - 1
	E = bz
	goto aJ
aF:
	m.StepsLeft = b - 1
	dE = Fn4535(m, B)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = dE
	bn = 0
	goto aG
aH:
	m.StepsLeft = b - 1
	dJ = Fn4535(m, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bs = dJ
	bt = 0
	goto aI
aK:
	m.StepsLeft = b - 1
	dM = Fn4535(m, D)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bw = dM
	bx = 0
	goto aL
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bA = dQ
	goto az
s:
	F = F + 24
	aD = aD - 1
	goto ax
aA:
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	bC = dT
	goto aB
aC:
	m.StepsLeft = b - 1
	dV = Fn4535(m, aE)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bE = dV
	bF = 0
	goto aD
aM:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = cs&1073741823 | 1073741824
	aL = aI
	ae = ad
	aM = aK
	aN = aJ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = ae + 16
	aP = aM - 1
	if aP == 0 {
		G = bJ
		d = aL
		e = aN
		goto f
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+25))))
	if dZ&2 == 0 {
		ae = aO
		aM = aP
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if -1073741824 <= ct {
		ae = aO
		aM = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ct&1073741823 | 1073741824
	if aN == 1022 {
		goto aN
	}
	bL = aL
	bM = aN
aO:
	*(*int32)(unsafe.Add(a, uint32(bL+bM<<2)+8)) = bK
	aL = bL
	ae = aO
	aM = aP
	aN = bM + 1
	goto m
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	cs = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if cs <= -1073741825 {
		goto aM
	}
	goto G
aN:
	m.StepsLeft = b - 1
	d0 = Fn4535(m, aL)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bL = d0
	bM = 0
	goto aO
A:
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		goto C
	}
	cv = bN
	cw = 1021
	cx = bN + 4092
	goto B
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, d, ab, bi, t, p, q, ac, D, ad, ae, E, i, bj, c, af int32
	var u, F, ag, G, bk, bl, bm, bn, H, bo, v, bp, ah, I, bq, j int32
	var br, ai, aj, ak, J, K, L, N, bs, bt, al, am, O, bu, an, k int32
	var l, bv, bw, ao, bx, by, bz, ap, bA, bB, bC, bD, aq, bE, bF, ar int32
	var bG, bH, bI, bJ, bK, h, bL, as, at, bM, bN, au, bO, av, bP, bQ int32
	var P, bR, g, bS, aw, ax, bT, bU, Q, R, bV, ay, S, az, w, x int32
	var bW, aA, bX, bY, aB, T, aC, U, aD, aE, V, bZ, f, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, y, ce, cf, cg, ch int32
	var r, ci, cj, ck, cl, cm, cn, aF, aG, co, aH, cp, aI, cq, z, W int32
	var X, aJ, cr, aK, cs, ct, cu, cv, cw, aL, aM, aN, cx, Y, Z, cy int32
	var aO, aP, cz, aQ, cA, cB, A, cC, cD, cE, aR, aS, s, cF, cG, cH int32
	var cI, cJ, B, cK, cL, aT, cM, n, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, C, c2, c3, aU, c4, c5, aV, aW, c6 int32
	var c7, aX, c8, aY, c9, da, db, dc, aZ, dd, a0, de, df, dg, dh, di int32
	var dj, dk, dl, dm, e, dn, a1, a2, do, dp, dq, a3, dr, ds, dt, du int32
	var dv, dw, dx, a4, a5, a6, dy, dz, dA, dB, dC, dD, o, dE, dF, a7 int32
	var dG, dH, dI, dJ, dK, a8, a9, dL, dM, dN, aa, dO, dP, ba, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, bb, d0, bc, d1, d2, d3, bd, d4 int32
	var d5, be, bf, d6, d7, d8, d9, ea, eb int32
	var ec, ed, bg int64
	_, _, _, _, _ = bL, bT, dK, dS, d3
	bh = m.G0
	d = bh - 144
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 336 <= uint32(ac-D) {
		goto r
	}
	ad = 352
	ae = ac - q
	if uint32(ae) <= uint32(ad) {
		goto s
	}
	E = ae
t:
	m.StepsLeft = b - 1
	i = Fn4873(m, E)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + E
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 352
	c = i + 16
u:
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&4 == 0 {
		goto v
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = an
	k = an
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bv&64 != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bw - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	if k == 0 {
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if by&64 != 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = bz - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aq != 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ar == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.StepsLeft = b - 1
	bJ = Fn4704(m, bI, 8487539)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = bJ
i:
	bL = 11295236
	as = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = as
	*(*int32)(unsafe.Add(a, _consts[82])) = as + 1
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = h
	m.StepsLeft = b - 1
	bM = Fn4348(m, at, 8395488, d+96)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if au&64 != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	av = bO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto f
	}
	if au&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
f:
	bQ = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	P = m.T0[bQ].(func(*base.Module, int32) int32)(m, bM)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4626(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax == 0 {
		goto A
	}
	Q = ax
B:
	R = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(R+(bV|Q)<<2)))
	if ay == -1 {
		goto j
	}
	S = ay + R
	az = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if az == g {
		U = S
		goto k
	}
	w = S
	x = az
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bW != Q) != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA != bX {
		goto l
	}
	m.StepsLeft = b - 1
	bY = Fn6380(m, x+16, g+16, aA)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		U = w
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aB == -1 {
		goto j
	}
	T = aB + R
	aC = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aC != g {
		w = T
		x = aC
		goto C
	}
	U = T
k:
	aD = U
D:
	if aD != 0 {
		k = g
		l = P
		goto w
	}
	aE = g
	V = P
E:
	bZ = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	f = m.T0[bZ].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = f
	m.StepsLeft = b - 1
	Fn4668(m, c, 1)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if b3&4 == 0 {
		goto F
	}
G:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if b6&128 != 0 {
		goto H
	}
I:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cc | cd
	y = *(*int32)(unsafe.Add(a, _consts[86]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ce&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = y
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ch
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		goto L
	}
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if ck&4 != 0 {
		goto N
	}
O:
	if p != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[81])) = c
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aF != 0 {
		goto R
	}
S:
	if t != 0 {
		goto T
	}
U:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cv&16 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4700(m, bi)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[13])) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cU&83 == 16 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[81])) = af
	if l2 != 0 {
		goto Z
	}
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if cX != 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if cY != 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if cZ != 0 {
		goto c
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if c0&64 != 0 {
		goto c
	}
	if l2 != 0 {
		goto ab
	}
	if p != 0 {
		goto c
	}
ac:
	m.StepsLeft = b - 1
	Fn338(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn367(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dm | 8
c:
	m.StepsLeft = b - 1
	e = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 0 {
		goto ad
	}
ae:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(dt)
	m.StepsLeft = b - 1
	du = Fn4708(m, d+116)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = du
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dw&4 != 0 {
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+116))
	o = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dE&64 != 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = dF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
g:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, _consts[9]))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+104))
	dK = 11295236
	a8 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = a8
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dH
	m.StepsLeft = b - 1
	dL = Fn4348(m, a9, 8395513, d)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	aa = m.T0[dN].(func(*base.Module, int32) int32)(m, dL)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	ba = d + 120
	m.StepsLeft = b - 1
	dQ = Fn4436(m, dP, aa, ba)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		o = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = aa
	m.StepsLeft = b - 1
	dS = Fn4708(m, d+136)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = 144
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dU)
	if l2 == 0 {
		goto b
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if dV&32 == 0 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if dW != 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if dX != 0 {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if dY != 0 {
		goto b
	}
	if p == 0 {
		goto ah
	}
ai:
	d3 = 11294916
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	d4 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = d4 | 65536
	d5 = 145
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(d5)
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	*(*int32)(unsafe.Add(a, uint32(be)+56)) = bf + 4
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
b:
	m.G0 = d + 144
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 336
	c = D
	goto u
s:
	E = ad
	goto t
a:
	m.StepsLeft = b
	return
m:
	bg = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = bg
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bg
	m.StepsLeft = b - 1
	d9 = Fn4658(m, d - -64, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d9
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8458202, d+48)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = H
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8567804, d+80)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8502026, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if af != 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u&268435456 != 0 {
		G = 8487418
		goto o
	}
	if u&1 != 0 {
		G = 8487536
		goto o
	}
	if u&2 != 0 {
		goto ak
	}
	ag = 8487282
al:
	G = ag
o:
	m.StepsLeft = b - 1
	Fn4635(m, F, G)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn4702(m, F)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	H = m.T0[bn].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4626(m, H, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	if ah == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	I = Fn4403(m, ah, F)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if I == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+12))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if j != br {
		goto n
	}
	ai = 16
	aj = v + ai
	ak = I + ai
	if aj == ak {
		goto am
	}
	J = aj
	K = ak
	L = j
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto ao
	}
	N = 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[45]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[45]))))
	if al == am {
		J = J + N
		K = K + N
		L = L - N
		goto an
	}
	O = al - am
q:
	if O != 0 {
		goto n
	}
p:
	m.StepsLeft = b - 1
	Fn4703(m, v, 1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aE = v
	V = H
	goto E
ak:
	ag = 8487085
	goto al
am:
	O = 0
	goto q
ao:
	O = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto q
x:
	m.StepsLeft = b - 1
	bE = Fn4704(m, aq, 8487284)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = bE
	goto i
y:
	bG = *(*int32)(unsafe.Add(a, _consts[28]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	h = bH
	goto i
z:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	m.StepsLeft = b - 1
	bT = Fn4386(m, g)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = bU
	goto B
j:
	aD = 0
	goto D
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4378(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto G
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7 | 1024
	m.StepsLeft = b - 1
	b8 = Fn4377(m)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b8
	m.StepsLeft = b - 1
	ca = Fn4377(m)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ca
	goto I
J:
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cf + 1
	goto K
L:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ci&64 == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = r
	goto M
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cj + 1
	goto aq
N:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cl | 536870912
	goto O
P:
	m.StepsLeft = b - 1
	cm = Fn4704(m, p, 8487284)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm
	goto Q
R:
	aG = 0
	m.StepsLeft = b - 1
	Fn4705(m, c+304, aF, aG, 1, aG)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto S
T:
	aH = *(*int32)(unsafe.Add(a, _consts[81]))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	aI = Fn4873(m, cp<<3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	z = aI
	W = t + 12
	X = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if !(uint32(X) < uint32(aJ)) {
		*(*int32)(unsafe.Add(a, uint32(aH)+288)) = aI
		*(*int32)(unsafe.Add(a, uint32(aH)+272)) = aJ
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	aK = Fn4704(m, cr, 8487539)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	m.StepsLeft = b - 1
	ct = Fn4626(m, aK, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = ct
	z = z + 8
	W = W + 4
	X = X + 1
	goto ar
V:
	if ab != 0 {
		goto as
	}
at:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+272))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = Z
	cy = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cy != 0 {
		goto au
	}
	aP = Z
av:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	m.StepsLeft = b - 1
	aQ = Fn4874(m, cz, aP<<3)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = aQ
	cB = *(*int32)(unsafe.Add(a, _consts[88]))
	A = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cC&64 != 0 {
		goto aw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cD + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aR = cE
ax:
	aS = Y << 3
	*(*int32)(unsafe.Add(a, uint32(aR+aS))) = A
	m.StepsLeft = b - 1
	s = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 7887331704433110645
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	cH = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(cH+aS)+4)) = s
	cI = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if cI != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 11200776
	m.StepsLeft = b - 1
	Fn262(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
as:
	m.StepsLeft = b - 1
	Fn4706(m, d+136, ab)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aL&29360128 != 0 {
		goto m
	}
	aM = aL & 262143
	if aM != 16 {
		goto aA
	}
	aN = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = aN
	ec = *(*int64)(unsafe.Add(a, uint32(d)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ec
	m.StepsLeft = b - 1
	Fn154(m, d+72, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto at
aA:
	if aM != 64 {
		goto m
	}
	aN = 6
	goto aB
au:
	aO = Y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = aO
	aP = aO
	goto av
aw:
	aR = aQ
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, _consts[89]))
	B = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cK&64 == 0 {
		goto aC
	}
aD:
	aT = Z << 3
	cM = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(aT+cM))) = B
	m.StepsLeft = b - 1
	n = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+26)) = uint8(cO)
	ed = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ed
	cP = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(cQ+aT)+4)) = n
	goto az
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
	goto aD
X:
	m.StepsLeft = b - 1
	Fn373(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto Y
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cW | 512
	goto aa
ab:
	if p != 0 {
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	db = Fn4436(m, da, f, d+120)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto ac
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ&64 != 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = dd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	if aZ&128 != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn338(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn367(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dh | 8
	di = *(*int32)(unsafe.Add(a, uint32(d)+116))
	m.StepsLeft = b - 1
	Fn384(m, c, di)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto b
aE:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	C = Fn3111(m, c1, 0, 128)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if c4 == 1 {
		goto aG
	}
	if aU&8192 != 0 {
		goto aH
	}
	aV = 0
aI:
	aW = aV
aJ:
	if aW != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c6 = Fn383(m, c, C, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX&64 != 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
aG:
	aW = int32(uint32(aU&16) >> 4)
	goto aJ
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+320))
	aV = base.B2i32(c5 != c3)
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto h
ad:
	m.StepsLeft = b - 1
	a2 = Fn4626(m, a1, 0)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a2
	dq = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if dq&64 != 0 {
		goto aL
	}
	a3 = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = a3
	m.StepsLeft = b - 1
	dr = Fn4675(m, d+120)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dr
	goto ae
aL:
	a3 = 6
	goto aM
af:
	dx = 146
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dx)
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(a4)+56)) = a5 + a6
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	m.StepsLeft = b - 1
	Fn6476(m, l0, e, a6)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, _consts[84]))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	m.StepsLeft = b - 1
	dA = Fn4436(m, dy, dz, d+120)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8469534, d+32)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dZ)
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bb
	d0 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if d0&64 != 0 {
		goto aN
	}
	bc = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bc
	m.StepsLeft = b - 1
	d1 = Fn4675(m, ba)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d1
	goto ai
aN:
	bc = 6
	goto aO
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[92]))))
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
	cn = Fn4932(m, ae, l1, l2, l3, l4, l5, l6)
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
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	ch = Fn4932(m, ac+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	e = m.StepsLeft
	if ch == 0 {
		d = c
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[92]))))
	n = p + ci
	goto h
P:
	n = ae
	aa = 1
	goto h
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = e - 1
	y = Fn4931(m, p, l1, l2, cz, i)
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[92]))))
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
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h*21+j)+uint32(_consts[94]))))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN*14)+uint32(_consts[95]))))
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
	aA = J<<2 + 10341858
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-60))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az+c7*30)+uint32(_consts[96]))))
	if c8 == bg {
		aB = bg
		goto B
	}
	bh = 0
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-59))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9*30+az)+uint32(_consts[96]))))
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
	ax = J<<2 + 10341858
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-48))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+c2*30)+uint32(_consts[96]))))
	if c3 == be {
		ay = be
		goto C
	}
	bf = 0
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax-47))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4*30+aw)+uint32(_consts[96]))))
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
	au = J<<2 + 10341858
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
	ar = J<<2 + 10341858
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cU*30)+uint32(_consts[96]))))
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
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+cR*30)+uint32(_consts[96]))))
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
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	eA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[98])))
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
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(aI)%32))+uint32(_consts[99]))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(ds<<8+10263568+(b-bp<<7)<<(uint(aI)%32)))))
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
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[100]))))
	aJ = dG<<2 + 10226144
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
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	dF = *(*int32)(unsafe.Add(a, uint32(dE<<2)+uint32(_consts[98])))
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
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[98])))
	l = base.B2i32(r == 15) ^ base.B2i32(dD&-3 != 1)
	goto e
aV:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[101]))))
	if C == dz {
		l = w
		goto e
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[102]))))
	dB = *(*int32)(unsafe.Add(a, uint32(dA&1023<<2+10226880+int32(uint32(C)>>3)&536870908)))
	l = (int32(uint32(dB)>>(uint(C)%32)) ^ base.B2i32(r == 15) ^ -1) & 1
	goto e
aU:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[101]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dy)
	goto e
aT:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dx)
	goto e
aS:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[98])))
	l = base.B2i32(r == 15) ^ base.B2i32(C != dw)
	goto e
aR:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))))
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
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(by)%32))+uint32(_consts[99]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((b-bx<<7)<<1+10263568+ec<<8))))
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
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[98])))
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev<<2)+uint32(_consts[98])))
	if base.B2i32(b1 != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(b1 != 5))^k == 0 {
		goto d
	}
	goto c
bl:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	if 253 < uint32((aQ-29)&255) {
		aR = 0
		goto I
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[98])))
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[98])))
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
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[103]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	et = *(*int32)(unsafe.Add(a, uint32(es&4095<<2+10227648+int32(uint32(bY)>>3)&28)))
	if (k^int32(uint32(et)>>(uint(bY)%32)))&1 != 0 {
		goto d
	}
	goto c
bi:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[102]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	bX = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[98])))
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
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	bW = *(*int32)(unsafe.Add(a, uint32(ep<<2)+uint32(_consts[98])))
	if bW == 1 {
		goto g
	}
	if k^base.B2i32(bW != 3) == 0 {
		goto d
	}
	goto c
bd:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))))
	if aO == em {
		goto g
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[102]))))
	eo = *(*int32)(unsafe.Add(a, uint32(en&1023<<2+10226880+int32(uint32(aO)>>3)&28)))
	if (k^int32(uint32(eo)>>(uint(aO)%32)))&1 != 0 {
		goto d
	}
	goto c
bc:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))))
	if k^base.B2i32(ek != el) == 0 {
		goto d
	}
	goto c
bb:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	if k^base.B2i32(ei != ej) == 0 {
		goto d
	}
	goto c
ba:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[98])))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if k^base.B2i32(eg != eh) == 0 {
		goto d
	}
	goto c
a9:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[97]))))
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
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cu, e, i, ax, n, j, be, cv, cw, ai, bf, cx, bg, cy, bh, cz int32
	var cA, ay, bi, cB, bj, cC, bk, bl, bm, bn, cD, h, f, g, Y, aj int32
	var bo, cE, ak, cF, v, az, bp, bq, cG, cH, br, cI, cJ, bs, bt, bu int32
	var bv, bw, al, D, bx, w, am, cK, by, aA, bz, cL, aB, an, aC, cM int32
	var bA, cN, bB, bC, Z, bD, ao, aD, cO, bE, G, cP, bF, H, x, bG int32
	var bH, bI, aE, bJ, aF, ap, aq, E, k, bK, aa, cQ, cR, bL, cS, aG int32
	var bM, aH, cT, bN, y, bO, cU, bP, bQ, I, z, aI, bR, aJ, ar, as int32
	var F, l, bS, ab, cV, bT, cW, aK, bU, bV, bW, aL, bX, o, J, cX int32
	var aM, bY, bZ, b0, aN, ac, aO, aP, cY, p, A, b1, b2, aQ, aR, b3 int32
	var K, L, N, aS, at, cZ, c0, au, av, aT, b4, q, aU, ad, b5, b6 int32
	var O, aV, r, P, c1, aW, b7, b8, b9, aX, ae, aY, aZ, c2, s, B int32
	var ca, cb, a0, a1, cc, cd, Q, R, S, a2, c3, af, a3, c4, ce, cf int32
	var T, a4, t, U, c5, a5, cg, ch, ci, a6, ag, a7, a8, c6, u, C int32
	var cj, ck, a9, ba, cl, cm, V, W, X, bb, c7, cn, co, cp, c8, cq int32
	var c9, cr, da, cs, bc, ah, ct, bd, c, d, db, aw int32
	cu = m.G0
	e = cu - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(i) {
		goto Q
	}
	ax = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	n = l4 & 524288
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(n == 0)|base.B2i32(uint32(j) < 192) != 0 {
		h = j
		f = ax
		goto b
	}
	if j&32 == 0 {
		goto R
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ai = cw & 63
	if j&16 == 0 {
		goto S
	}
	if j&8 == 0 {
		goto T
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ay = 63
	bi = cA & ay
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bj = cB & ay
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bk = cC & ay
	if j&4 == 0 {
		goto U
	}
	bm = 6
	bn = i + bm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	h = cD&63 | (j<<30&1073741824 | ai<<24 | bk<<18 | bj<<12 | bi<<(uint(bm)%32))
	f = bn
b:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if uint32(h-123) < 4294967221 {
		c = h
		d = g
		goto a
	}
	Y = h - 48
	aj = int32(*(*int16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[104]))))
	if aj != 0 {
		goto V
	}
	bt = l5 & 32
	if l7 != 0 {
		goto W
	}
	bu = h - 99
	if uint32(bu) <= 21 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	aw = g
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return aw
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 101
	aw = 0
	goto h
R:
	be = i + 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	h = j<<6&1984 | cv&63
	f = be
	goto b
S:
	bf = i + 3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	h = cx&63 | (j<<12&61440 | ai<<6)
	f = bf
	goto b
T:
	bg = i + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bh = 63
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	h = cy&bh | (j<<18&1835008 | ai<<12 | cz&bh<<6)
	f = bg
	goto b
U:
	bl = i + 5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	h = j<<24&50331648 | ai<<18 | bk<<12 | bj<<6 | bi
	f = bl
	goto b
a:
	db = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = db
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	aw = d
	goto h
m:
	c = 78
	d = ak
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd + 1
	c = D
	d = 29
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ct
	if n != 0 {
		goto Z
	}
	if uint32(ah) < 256 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
f:
	c = ah
	d = g
	goto a
aa:
	if l1-f < 4 {
		c = D
		d = g
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[105]))))
	if cp == 255 {
		c = D
		d = g
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[105]))))
	if cq == 255 {
		c = D
		d = g
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[105]))))
	if cr == 255 {
		c = D
		d = g
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[105]))))
	if cs == 255 {
		c = D
		d = g
		goto a
	}
	bc = 4
	ah = (cq<<(uint(bc)%32)|cp<<8|cr)<<(uint(bc)%32) | cs
	ct = f + bc
	goto n
ab:
	if al != 0 {
		goto ac
	}
ad:
	c = 85
	d = g
	goto a
ae:
	q = 103
	if l6 != 0 {
		c = q
		d = g
		goto a
	}
	if uint32(l1) <= uint32(f) {
		goto af
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(aU == 39)|base.B2i32(aU == 60) == 0 {
		goto ag
	}
	c = q
	d = 27
	goto a
o:
	au = 0
	av = Y
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = au + f
	if base.B2i32(1 < uint32(au))|base.B2i32(uint32(l1) <= uint32(aT)) != 0 {
		goto p
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b4&248 != 48 {
		goto p
	}
	au = au + 1
	av = av<<3 + b4 - 48
	goto ah
ai:
	if l6 == 0 {
		goto aj
	}
ak:
	if 55 < uint32(h) {
		c = h
		d = g
		goto a
	}
	goto o
al:
	if uint32(f) < uint32(l1) {
		goto am
	}
	bN = f
an:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 155
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN - 1
ao:
	c = 111
	d = 0
	goto a
q:
	c = 0
	d = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	if uint32(l1) <= uint32(G) {
		goto r
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cP == 125 {
		goto r
	}
	bF = 1
	H = 0
	x = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(x) {
		ap = x
		aq = bF
		E = H
		goto t
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[105]))))
	if bH == 255 {
		ap = x
		aq = bF
		E = H
		goto t
	}
	bI = x + 1
	if H == 0 {
		goto ap
	}
aq:
	aE = H << 4
	bJ = aE | bH
	aF = 0
	if base.B2i32(n != aF)&base.B2i32(1114111 < uint32(aE))|base.B2i32(n == aF)&base.B2i32(255 < uint32(aE)) == aF {
		H = bJ
		x = bI
		goto s
	}
	ap = x + 1
	aq = 0
	E = bJ
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	k = ap
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(l1) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if aq == 0 {
		goto u
	}
	bM = k
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 167
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bM - 1
	c = E
	d = 0
	goto a
v:
	switch h - 48 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ai
	case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27:
		goto g
	case 22, 28:
		goto w
	default:
	}
	switch h - 99 {
	case 0:
		goto au
	case 1, 2, 3:
		goto g
	case 4:
		goto ae
	default:
	}
	switch h - 108 {
	case 0:
		goto w
	case 1, 2:
		goto g
	case 3:
		goto al
	default:
	}
	switch h - 117 {
	case 0:
		goto av
	case 1, 2:
		goto g
	case 3:
		goto aw
	default:
	}
	if h == 85 {
		goto ab
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 103
	*(*int32)(unsafe.Add(a, uint32(l0))) = f - 1
	aw = g
	goto h
ax:
	if l5&16 != 0 {
		goto ay
	}
	bw = 13
az:
	c = bw
	d = g
	goto a
V:
	if 0 < aj {
		goto aA
	}
	bo = 0
	if base.B2i32(l7 == bo)|base.B2i32(h&95 != 80)&base.B2i32(Y != 40) == bo {
		goto aB
	}
aC:
	if Y != 30 {
		goto aD
	}
	ak = 12
	if uint32(l1) <= uint32(f) {
		goto m
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cF != 123 {
		goto m
	}
	v = f + 1
	az = f ^ -1 + l1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(v) {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(bp != 32)&base.B2i32(bp != 9) != 0 {
		goto x
	}
	bq = 1
	v = v + bq
	az = az - bq
	goto aE
aA:
	if Y == 66 {
		goto ax
	}
	c = aj
	d = g
	goto a
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(l7)+108))
	*(*int32)(unsafe.Add(a, uint32(l7)+108)) = cE | 1048576
	goto aC
aD:
	c = h
	d = 0 - aj
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	if az < 2 {
		goto k
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cG != 85 {
		goto k
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if cH != 43 {
		goto k
	}
	if n != 0 {
		goto aG
	}
	bs = 193
aH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bs
	c = h
	d = ak
	goto a
x:
	goto aF
aG:
	G = v + 2
	goto j
k:
	br = 0
	m.StepsLeft = b - 1
	cI = Fn4942(m, e+8, l1, br, br, l3)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		c = h
		d = ak
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cJ != 0 {
		c = h
		d = ak
		goto a
	}
	bs = 137
	goto aH
W:
	al = base.B2i32(bt|l4&2 == 0)
	goto v
X:
	bv = 1
	if bv<<(uint(bu)%32)&2101249 != 0 {
		al = bv
		goto v
	}
	goto Y
ay:
	bw = 10
	goto az
aw:
	if al == 0 {
		goto aI
	}
	if uint32(l1) <= uint32(f) {
		goto q
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bC == 123 {
		goto aJ
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[105]))))
	if ao == 255 {
		goto q
	}
	aD = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	if uint32(l1) <= uint32(aD) {
		c = ao
		d = g
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[105]))))
	if bE == 255 {
		c = ao
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = ao<<4 | bE
	d = g
	goto a
au:
	if uint32(l1) <= uint32(f) {
		goto aK
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((aB-97)&255) < 26 {
		goto aL
	}
	an = aB
aM:
	if uint32(an-127) <= 4294967200 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 1
	c = an ^ 64
	d = g
	goto a
av:
	if al != 0 {
		goto aO
	}
	D = 117
	if uint32(l1) <= uint32(f) {
		c = D
		d = g
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(bt == 0)|base.B2i32(bx != 123) != 0 {
		goto aa
	}
	w = f + 1
	am = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(w) {
		goto aQ
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[105]))))
	if by != 255 {
		goto aR
	}
	aA = f
aS:
	bz = w - 1
	if bz == aA {
		bd = bz
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cL != 125 {
		bd = aA
		goto i
	}
	ah = am
	ct = w + 1
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = h
	d = g
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	c = 117
	d = g
	goto a
aQ:
	bd = f
	goto i
aT:
	w = w + 1
	am = am<<4 | by
	goto aP
aR:
	if uint32(am) < 268435456 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	aA = w
	goto aS
aK:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 102
	c = 99
	d = g
	goto a
aL:
	an = aB - 32
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 168
	c = an
	d = g
	goto a
aI:
	aC = 120
	if l1-f < 2 {
		c = aC
		d = g
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[105]))))
	if bA == 255 {
		c = aC
		d = g
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[105]))))
	if bB == 255 {
		c = aC
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 2
	c = bA<<4 | bB
	d = g
	goto a
aJ:
	Z = f + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(Z) {
		goto aV
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(bD != 32)&base.B2i32(bD != 9) != 0 {
		G = Z
		goto j
	}
	Z = Z + 1
	goto aU
aV:
	G = l1
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	c = h
	d = 0
	goto a
ap:
	if bG == 48 {
		H = 0
		x = bI
		goto s
	}
	goto aq
aW:
	bL = k + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bL
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cS != 125 {
		bM = bL
		goto at
	}
	aG = 0
	if base.B2i32(n == aG)|l5&1|base.B2i32(E&-2048 != 55296) != 0 {
		c = E
		d = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	c = E
	d = aG
	goto a
u:
	aa = k
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(aa) {
		goto y
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[105]))))
	if cR == 255 {
		goto y
	}
	aa = aa + 1
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	if aq != 0 {
		goto aW
	}
	goto u
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(bK != 32)&base.B2i32(bK != 9) != 0 {
		goto aY
	}
	k = k + 1
	goto ar
aZ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	c = E
	d = 0
	goto a
y:
	goto aZ
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	l = ar
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(l1) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if as == 0 {
		goto z
	}
	bU = l
a2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 164
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU - 1
	c = F
	d = 0
	goto a
a3:
	y = aH
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(y) {
		goto a5
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(bO != 32)&base.B2i32(bO != 9) == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cU == 125 {
		goto A
	}
	if n != 0 {
		goto a7
	}
	bP = 255
a8:
	bQ = 1
	I = 0
	z = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(z) {
		ar = z
		as = bQ
		F = I
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aI&248 != 48 {
		ar = z
		as = bQ
		F = I
		goto l
	}
	bR = z + 1
	if I == 0 {
		goto a9
	}
ba:
	aJ = aI + I<<3 - 48
	if uint32(aJ) <= uint32(bP) {
		I = aJ
		z = bR
		goto B
	}
	ar = z + 1
	as = 0
	F = aJ
	goto l
am:
	aH = f + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cT == 123 {
		goto a3
	}
	bN = aH
	goto an
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 178
	goto ao
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	goto A
a6:
	y = y + 1
	goto a4
a7:
	bP = 1114111
	goto a8
a9:
	if aI == 48 {
		I = 0
		z = bR
		goto B
	}
	goto ba
bb:
	bT = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cW != 125 {
		bU = bT
		goto a2
	}
	aK = 0
	if base.B2i32(n == aK)|l5&1|base.B2i32(F&-2048 != 55296) != 0 {
		c = F
		d = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	c = F
	d = aK
	goto a
z:
	ab = l
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(ab) {
		goto C
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cV&248 != 48 {
		goto C
	}
	ab = ab + 1
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	if as != 0 {
		goto bb
	}
	goto z
a1:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(bS != 32)&base.B2i32(bS != 9) != 0 {
		goto bd
	}
	l = l + 1
	goto a0
be:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 134
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	c = F
	d = 0
	goto a
C:
	goto be
aj:
	bV = f - 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bV
	bW = e + 12
	aL = -1
	bX = 214748363
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	if 1|base.B2i32(uint32(l1) <= uint32(J)) == o {
		goto bf
	}
	bZ = J
	b0 = 0
bg:
	aN = bX
	ac = bZ
	aO = b0
	aP = o
D:
	if uint32(l1) <= uint32(ac) {
		aS = o
		goto E
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if 9 < uint32((cY-48)&255) {
		aS = o
		goto E
	}
	p = ac
	A = o
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(p) {
		goto F
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((b1-48)&255) {
		goto F
	}
	b2 = p + 1
	aQ = A*10 + b1 - 48
	if uint32(aQ) <= uint32(aN) {
		p = b2
		A = aQ
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	K = b2
	L = aQ
	N = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = L
	*(*int32)(unsafe.Add(a, uint32(bW))) = K
	aS = N
E:
	if aS == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at < 10 {
		goto H
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if uint32(cZ) <= 55 {
		goto bi
	}
bj:
	if uint32(at) < 65536 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	c = h
	d = g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	goto ak
bf:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch cX - 43 {
	case 0:
		goto bk
	default:
		aN = bX
		ac = J
		aO = o
		aP = o
		goto D
	case 2:
	}
	bY = 1
	bZ = J + bY
	b0 = bY
	goto bg
bk:
	aM = 1
	aN = 214748364
	ac = J + aM
	aO = aM
	aP = aM
	goto D
F:
	aR = 1
	if base.B2i32(aO == 0)|1 != 0 {
		K = p
		L = A
		N = aR
		goto c
	}
	if A == 0 {
		goto bl
	}
	if aP != 0 {
		goto bm
	}
	if aL < A {
		goto bn
	}
	K = p
	L = aL - A + 1
	N = aR
	goto c
bl:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	b3 = 0
	K = p
	L = b3
	N = b3
	goto c
bm:
	K = p
	L = aL + A
	N = aR
	goto c
bn:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	K = p
	L = A
	N = 0
	goto c
H:
	c = h
	d = 0 - at
	goto a
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	if c0 < at {
		goto G
	}
	goto bj
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	if n|base.B2i32(uint32(av) < 256) == 0 {
		goto bp
	}
bq:
	c = av
	d = g
	goto a
p:
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 151
	goto bq
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = g
	goto a
ag:
	if aU == 123 {
		goto br
	}
	cf = e + 12
	T = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	a4 = 65535
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if base.B2i32(T < t)|base.B2i32(uint32(l1) <= uint32(U)) == t {
		goto bs
	}
	ch = U
	ci = 0
bt:
	a6 = a4
	ag = ch
	a7 = ci
	a8 = t
I:
	if uint32(l1) <= uint32(ag) {
		bb = t
		goto J
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 9 < uint32((c6-48)&255) {
		bb = t
		goto J
	}
	u = ag
	C = t
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(u) {
		goto K
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 9 < uint32((cj-48)&255) {
		goto K
	}
	ck = u + 1
	a9 = C*10 + cj - 48
	if uint32(a9) <= uint32(a6) {
		u = ck
		C = a9
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	V = ck
	W = a9
	X = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = W
	*(*int32)(unsafe.Add(a, uint32(cf))) = V
	bb = X
J:
	if bb != 0 {
		goto L
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c7 != 0 {
		c = q
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = g
	goto a
L:
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if co <= cn {
		goto bv
	}
	c = q
	d = 0 - co
	goto a
br:
	ad = f + 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(ad) {
		goto M
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(b5 != 32)&base.B2i32(b5 != 9) != 0 {
		goto M
	}
	ad = ad + 1
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	b6 = e + 8
	O = *(*int32)(unsafe.Add(a, uint32(l7)+112))
	aV = 65535
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	if base.B2i32(O < r)|base.B2i32(uint32(l1) <= uint32(P)) == r {
		goto by
	}
	b8 = P
	b9 = 0
bz:
	aX = aV
	ae = b8
	aY = b9
	aZ = r
N:
	if uint32(l1) <= uint32(ae) {
		a2 = r
		goto O
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 9 < uint32((c2-48)&255) {
		a2 = r
		goto O
	}
	s = ae
	B = r
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(s) {
		goto P
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((ca-48)&255) {
		goto P
	}
	cb = s + 1
	a0 = B*10 + ca - 48
	if uint32(a0) <= uint32(aX) {
		s = cb
		B = a0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 161
	Q = cb
	R = a0
	S = 0
e:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = R
	*(*int32)(unsafe.Add(a, uint32(b6))) = Q
	a2 = S
O:
	if a2 != 0 {
		goto bB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c4 != 0 {
		goto bC
	}
	ce = 28
bD:
	c = q
	d = ce
	goto a
M:
	goto bx
by:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch c1 - 43 {
	case 0:
		goto bE
	default:
		aX = aV
		ae = P
		aY = r
		aZ = r
		goto N
	case 2:
	}
	b7 = 1
	b8 = P + b7
	b9 = b7
	goto bz
bE:
	aW = 1
	aX = aV - O
	ae = P + aW
	aY = aW
	aZ = aW
	goto N
P:
	a1 = 1
	cc = 0
	if base.B2i32(aY == cc)|base.B2i32(O < cc) != 0 {
		Q = s
		R = B
		S = a1
		goto e
	}
	if B == 0 {
		goto bF
	}
	if aZ != 0 {
		goto bG
	}
	if O < B {
		goto bH
	}
	Q = s
	R = O - B + 1
	S = a1
	goto e
bF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cd = 0
	Q = s
	R = cd
	S = cd
	goto e
bG:
	Q = s
	R = O + B
	S = a1
	goto e
bH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	Q = s
	R = B
	S = 0
	goto e
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = c3
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(af) < uint32(l1) {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 157
	c = q
	d = 0
	goto a
bL:
	af = af + 1
	goto bI
bM:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af + 1
	goto L
bJ:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(a3 == 9)|base.B2i32(a3 == 32) != 0 {
		goto bL
	}
	if a3 == 125 {
		goto bM
	}
	goto bK
bC:
	ce = 0
	goto bD
bs:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch c5 - 43 {
	case 0:
		goto bN
	default:
		a6 = a4
		ag = U
		a7 = t
		a8 = t
		goto I
	case 2:
	}
	cg = 1
	ch = U + cg
	ci = cg
	goto bt
bN:
	a5 = 1
	a6 = a4 - T
	ag = U + a5
	a7 = a5
	a8 = a5
	goto I
K:
	ba = 1
	cl = 0
	if base.B2i32(a7 == cl)|base.B2i32(T < cl) != 0 {
		V = u
		W = C
		X = ba
		goto d
	}
	if C == 0 {
		goto bO
	}
	if a8 != 0 {
		goto bP
	}
	if T < C {
		goto bQ
	}
	V = u
	W = T - C + 1
	X = ba
	goto d
bO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 126
	cm = 0
	V = u
	W = cm
	X = cm
	goto d
bP:
	V = u
	W = T + C
	X = ba
	goto d
bQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	V = u
	W = C
	X = 0
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 115
	c = q
	d = cn
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 137
	goto ad
Z:
	if 1114112 <= uint32(ah) {
		goto bR
	}
	if l5&1|base.B2i32(ah&2095104 != 55296) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 173
	goto f
bR:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 177
	goto f
}
func Fn5084(m *base.Module, l0 int32) {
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
			aG = *(*int64)(unsafe.Add(a, uint32(Q&c<<(uint(b)%32))+uint32(_consts[106])))
			R = base.I32_wrap_i64(C)
			f = 5
			d = 2040
			aH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&d)+uint32(_consts[107])))
			S = base.I32_wrap_i64(D)
			g = 13
			aI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(g)%32))&d)+uint32(_consts[108])))
			T = base.I32_wrap_i64(E)
			h = 21
			aJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(h)%32))&d)+uint32(_consts[109])))
			aK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			aL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			aM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			l = 56
			aN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			ao = aG ^ (aH ^ (aI ^ (aJ ^ (aK ^ (aL ^ (aM ^ aN))))))
			U = base.I32_wrap_i64(s)
			aO = *(*int64)(unsafe.Add(a, uint32(U&c<<(uint(b)%32))+uint32(_consts[106])))
			V = base.I32_wrap_i64(r)
			aP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f)%32))&d)+uint32(_consts[107])))
			W = base.I32_wrap_i64(q)
			aQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&d)+uint32(_consts[108])))
			X = base.I32_wrap_i64(p)
			aR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&d)+uint32(_consts[109])))
			aS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			aT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			aU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			aV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			aW = *(*int64)(unsafe.Add(a, uint32(H&c<<(uint(b)%32))+uint32(_consts[106])))
			aX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&d)+uint32(_consts[107])))
			aY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(g)%32))&d)+uint32(_consts[108])))
			aZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(h)%32))&d)+uint32(_consts[109])))
			a0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			a1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			a2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			a3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			ap = aW ^ (aX ^ (aY ^ (aZ ^ (a0 ^ (a1 ^ (a2 ^ a3))))))
			a4 = *(*int64)(unsafe.Add(a, uint32(L&c<<(uint(b)%32))+uint32(_consts[106])))
			a5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(f)%32))&d)+uint32(_consts[107])))
			a6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&d)+uint32(_consts[108])))
			a7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&d)+uint32(_consts[109])))
			a8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			a9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			ba = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			bb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bc = *(*int64)(unsafe.Add(a, uint32(I&c<<(uint(b)%32))+uint32(_consts[106])))
			bd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&d)+uint32(_consts[107])))
			be = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			bh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			aq = bc ^ (bd ^ (be ^ (bf ^ (bg ^ (bh ^ (bi ^ bj))))))
			bk = *(*int64)(unsafe.Add(a, uint32(N&c<<(uint(b)%32))+uint32(_consts[106])))
			bl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&d)+uint32(_consts[107])))
			bm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			bp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			br = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bs = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
			bt = *(*int64)(unsafe.Add(a, uint32(J&c<<(uint(b)%32))+uint32(_consts[106])))
			bu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&d)+uint32(_consts[107])))
			bv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			by = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			ar = bs ^ (bt ^ (bu ^ (bv ^ (bw ^ (bx ^ (by ^ (bz ^ bA)))))))
			bB = *(*int64)(unsafe.Add(a, uint32(O&c<<(uint(b)%32))+uint32(_consts[106])))
			bC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&d)+uint32(_consts[107])))
			bD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			bG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bJ = *(*int64)(unsafe.Add(a, uint32(R&c<<(uint(b)%32))+uint32(_consts[106])))
			bK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&d)+uint32(_consts[107])))
			bL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			bO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			as = bJ ^ (bK ^ (bL ^ (bM ^ (bN ^ (bO ^ (bP ^ bQ))))))
			bR = *(*int64)(unsafe.Add(a, uint32(V&c<<(uint(b)%32))+uint32(_consts[106])))
			bS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(f)%32))&d)+uint32(_consts[107])))
			bT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&d)+uint32(_consts[108])))
			bU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(h)%32))&d)+uint32(_consts[109])))
			bV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			bW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			bX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			bY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			bZ = *(*int64)(unsafe.Add(a, uint32(S&c<<(uint(b)%32))+uint32(_consts[106])))
			b0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&d)+uint32(_consts[107])))
			b1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(g)%32))&d)+uint32(_consts[108])))
			b2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&d)+uint32(_consts[109])))
			b3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(z)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			b4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			b5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			b6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			at = bZ ^ (b0 ^ (b1 ^ (b2 ^ (b3 ^ (b4 ^ (b5 ^ b6))))))
			b7 = *(*int64)(unsafe.Add(a, uint32(W&c<<(uint(b)%32))+uint32(_consts[106])))
			b8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(f)%32))&d)+uint32(_consts[107])))
			b9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&d)+uint32(_consts[108])))
			ca = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&d)+uint32(_consts[109])))
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			cf = *(*int64)(unsafe.Add(a, uint32(T&c<<(uint(b)%32))+uint32(_consts[106])))
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&d)+uint32(_consts[107])))
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(g)%32))&d)+uint32(_consts[108])))
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&d)+uint32(_consts[109])))
			cj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(A)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			ck = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			cl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			cm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			au = cf ^ (cg ^ (ch ^ (ci ^ (cj ^ (ck ^ (cl ^ cm))))))
			cn = *(*int64)(unsafe.Add(a, uint32(X&c<<(uint(b)%32))+uint32(_consts[106])))
			co = *(*int64)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&d)+uint32(_consts[107])))
			cp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&d)+uint32(_consts[108])))
			cq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&d)+uint32(_consts[109])))
			cr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			cs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			ct = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			cu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			cv = *(*int64)(unsafe.Add(a, uint32(K&c<<(uint(b)%32))+uint32(_consts[106])))
			cw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&d)+uint32(_consts[107])))
			cx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&d)+uint32(_consts[108])))
			cy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&d)+uint32(_consts[109])))
			cz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(B)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(C)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(D)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(E)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			av = cv ^ (cw ^ (cx ^ (cy ^ (cz ^ (cA ^ (cB ^ cC))))))
			cD = *(*int64)(unsafe.Add(a, uint32(P&c<<(uint(b)%32))+uint32(_consts[106])))
			cE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&d)+uint32(_consts[107])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(g)%32))&d)+uint32(_consts[108])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&d)+uint32(_consts[109])))
			cH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(k)%64)))&c<<(uint(b)%32))+uint32(_consts[110])))
			cI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(j)%64)))&c<<(uint(b)%32))+uint32(_consts[111])))
			cJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>(uint(l)%64)))<<(uint(b)%32))+uint32(_consts[113])))
			cK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(i)%64)))&c<<(uint(b)%32))+uint32(_consts[112])))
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
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d4, c, d5, o, z, bd, A, d6, B, d7, d8, be, d9, bf, bg, bh int32
	var bi, ea, eb, ec, p, ed, q, ee, bj, r, ef, C, f, bk, bl, bm int32
	var bn, D, bo, bp, bq, E, br, bs, eg, j, k, F, bt, G, eh, H int32
	var ei, ej, bu, ek, bv, bw, bx, el, by, s, I, bz, J, em, K, en int32
	var eo, bA, ep, bB, bC, bD, bE, eq, L, er, N, es, O, et, eu, ev int32
	var P, bF, ew, ex, ey, bG, Q, bH, R, ez, S, eA, eB, bI, eC, bJ int32
	var bK, bL, bM, eD, eE, eF, T, U, bN, V, eG, W, eH, eI, bO, eJ int32
	var bP, bQ, bR, bS, eK, eL, eM, eN, bT, bU, X, bV, Y, eO, Z, eP int32
	var eQ, bW, eR, bX, bY, bZ, b0, eS, eT, aa, b1, ab, eU, ac, eV, eW int32
	var b2, eX, b3, b4, b5, ad, b6, ae, eY, af, eZ, e0, b7, e1, b8, b9 int32
	var ca, cb, e2, ag, e3, e4, cc, ah, cd, ai, e5, aj, e6, e7, ce, e8 int32
	var cf, cg, ch, ci, ak, cj, al, e9, am, fa, fb, ck, fc, cl, cm, cn int32
	var co, cp, fd, cq, an, cr, ao, fe, ap, ff, fg, cs, fh, ct, cu, cv int32
	var cw, fi, fj, fk, fl, aq, ar, cx, as, fm, at, fn, fo, cy, fp, cz int32
	var cA, cB, cC, fq, fr, fs, cD, au, cE, av, ft, aw, fu, fv, cF, fw int32
	var cG, cH, cI, fx, fy, e, fz, t, ax, cJ, ay, fA, az, fB, fC, cK int32
	var fD, cL, cM, cN, cO, fE, aA, fF, aB, fG, aC, fH, fI, fJ, aD, cP int32
	var fK, fL, cQ, fM, cR, fN, aE, fO, aF, fP, aG, fQ, fR, fS, aH, cS int32
	var fT, fU, fV, fW, fX, d, fY, u, fZ, v, f0, cT, w, f1, aI, g int32
	var cU, cV, cW, cX, aJ, cY, cZ, c0, aK, c1, c2, f2, l, n, aL, c3 int32
	var aM, f3, aN, f4, f5, c4, f6, c5, c6, c7, f7, x, aO, c8, aP, f8 int32
	var aQ, f9, ga, c9, gb, da, db, dc, dd, gc, de, df, gd, ge, aR, gf int32
	var gg, gh, gi, aS, y, gj, aT, dg, aU, gk, aV, gl, gm, dh, gn, di int32
	var dj, dk, dl, gp, gq, gr, gs, gt, aW, dm, aX, gu, aY, gv, gw, dn int32
	var gx, do, dp, dq, gy, gz, gA, dr, h, gB, ds, aZ, gC, a0, gD, gE int32
	var dt, gF, du, dv, dw, dx, gG, dy, a1, gH, a2, gI, gJ, dz, gK, dA int32
	var dB, dC, dD, gL, gM, dE, gN, gO, dF, i, gP, dG, a3, gQ, a4, gR int32
	var gS, dH, gT, dI, dJ, dK, dL, gU, dM, a5, gV, a6, gW, gX, dN, gY int32
	var dO, dP, dQ, dR, gZ, g0, dS, g1, a7, dT, a8, g2, a9, g3, g4, dU int32
	var g5, dV, dW, dX, g6, g7, ba, dY, bb, g8, bc, g9, ha, dZ, hb, d0 int32
	var d1, d2, d3, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, ei, en, et, eA, eH, eP, eV, eZ, e6, fa, ff, fn, fu, fB, fH
	_, _, _, _, _, _, _, _, _, _, _, _ = fQ, fW, f4, f9, gl, gv, gD, gI, gR, gW, g3, g9
	d4 = m.G0
	c = d4 - 32
	m.G0 = c
	if l1 == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eb != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579621, c+16)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bG&64 != 0 {
		goto n
	}
	T = bG
o:
	if T&32 != 0 {
		goto p
	}
	bT = T
q:
	bU = 7
	switch bT&bU - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 3:
		goto t
	}
u:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = e4 & 7168
	if cc != 2048 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = cj + 15
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(al) < uint32(e9) {
		cl = al
		cm = ak
		cn = cj
		goto x
	}
	am = al
y:
	m.StepsLeft = b - 1
	fa = Fn4905(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = am
	cm = ck
	cn = fc
x:
	co = cm + cn
	hj = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(co)+23)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(co)+16)) = hk
	cp = cl
z:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fd)+12)) = cp
A:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cq&16 != 0 {
		goto B
	}
	aq = cq
C:
	if aq&128 != 0 {
		goto D
	}
	cD = aq
E:
	if cD&512 != 0 {
		goto F
	}
G:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fy&33554431 == 0 {
		goto b
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hm
	m.StepsLeft = b - 1
	e = Fn4662(m, c+8)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto H
	}
	az = t
I:
	m.StepsLeft = b - 1
	fB = Fn4905(m, l0, az, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = fD
	cM = az
	cN = cK
J:
	if t != 0 {
		goto K
	}
L:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fE)+12)) = cM
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = fF + 1
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aB) < uint32(fG) {
		aD = aB
		cP = aA
		goto N
	}
	aC = aB
O:
	m.StepsLeft = b - 1
	fH = Fn4905(m, l0, aC, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = aC
	cP = fJ
N:
	fK = 32
	*(*uint8)(unsafe.Add(a, uint32(aD+cP+15))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = aD
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cQ&64 != 0 {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	cR = fM - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto b
	}
	if cQ&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = fO + 1
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(fP) {
		aH = aF
		cS = aE
		goto R
	}
	aG = aF
S:
	m.StepsLeft = b - 1
	fQ = Fn4905(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = aG
	cS = fS
R:
	fT = 36
	*(*uint8)(unsafe.Add(a, uint32(aH+cS+15))) = uint8(fT)
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = aH
	if l2 == 0 {
		goto T
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO != 0 {
		goto U
	}
	aQ = x
V:
	m.StepsLeft = b - 1
	f9 = Fn4905(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gb = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = aQ
	db = c9
	dc = gb
W:
	if x != 0 {
		goto X
	}
Y:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gc)+12)) = da
Z:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if df&16 != 0 {
		goto aa
	}
	if df&512 != 0 {
		aS = 0
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(de)+32))
	gi = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = gh + (gi-32)&-16
h:
	y = aS
ab:
	if y == 0 {
		goto i
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if gj == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto ac
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = dg + 3
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aU) < uint32(gk) {
		di = aT
		dj = aU
		dk = dg
		goto ad
	}
	aV = aU
ae:
	m.StepsLeft = b - 1
	gl = Fn4905(m, l0, aV, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	gn = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	di = dh
	dj = aV
	dk = gn
ad:
	dl = di + dk
	gp = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(dl)+18)) = uint8(gp)
	gq = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(dl)+16)) = uint16(gq)
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = dj
	m.StepsLeft = b - 1
	Fn5329(m, l0, y)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
i:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if gt != 0 {
		goto af
	}
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto ag
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = dY + 3
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(g8) {
		d0 = bb
		d1 = ba
		d2 = dY
		goto ah
	}
	bc = bb
ai:
	m.StepsLeft = b - 1
	g9 = Fn4905(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	hb = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	d0 = bc
	d1 = dZ
	d2 = hb
ah:
	d3 = d1 + d2
	hc = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(d3)+18)) = uint8(hc)
	hd = int32(*(*uint16)(unsafe.Add(a, _consts[118])))
	*(*uint16)(unsafe.Add(a, uint32(d3)+16)) = uint16(hd)
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(he)+12)) = d0
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8574356, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto aj
	}
	B = o
ak:
	m.StepsLeft = b - 1
	d7 = Fn4905(m, l0, B, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = B
	bg = be
	bh = d9
al:
	if o != 0 {
		goto am
	}
an:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = bf
	goto j
a:
	m.StepsLeft = b
	return
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bd + o
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(d6) {
		bf = A
		bg = z
		bh = bd
		goto al
	}
	B = A
	goto ak
am:
	bi = 16
	base.MemoryCopy(m, bg+bh+bi, l2+bi, o)
	goto an
l:
	if l3&3 == 0 {
		f = l3
		goto c
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ec == 0 {
		goto ao
	}
	p = l3 + 1
	if p&3 == 0 {
		f = p
		goto c
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ed == 0 {
		j = p
		goto d
	}
	q = l3 + 2
	if q&3 == 0 {
		f = q
		goto c
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ee == 0 {
		j = q
		goto d
	}
	bj = 3
	r = l3 + bj
	if r&bj == 0 {
		f = r
		goto c
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ef == 0 {
		j = r
		goto d
	}
	C = l3 + 4
	if C&3 != 0 {
		j = C
		goto d
	}
	f = C
c:
	bk = f - 5
	bl = f - 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 4
	bn = bk + bm
	D = bl + bm
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = D
		goto ap
	}
	bq = bn
	E = D
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	bs = bq + br
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if eg != 0 {
		bq = bs
		E = E + br
		goto aq
	}
	j = bs
d:
	k = j - l3
ar:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto as
	}
	H = k
at:
	m.StepsLeft = b - 1
	ei = Fn4905(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	ek = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = ek
	bw = H
	bx = bu
au:
	if k != 0 {
		goto av
	}
aw:
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = bw
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(by)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto ax
	}
	K = s
ay:
	m.StepsLeft = b - 1
	en = Fn4905(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	ep = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = ep
	bC = K
	bD = bA
az:
	if s != 0 {
		goto aA
	}
aB:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eq)+12)) = bC
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto aC
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = er + 1
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(es) {
		P = N
		bF = L
		goto aD
	}
	O = N
aE:
	m.StepsLeft = b - 1
	et = Fn4905(m, l0, O, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = O
	bF = ev
aD:
	ew = 10
	*(*uint8)(unsafe.Add(a, uint32(P+bF+15))) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = P
	goto m
ao:
	k = 0
	goto ar
as:
	bt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bt + k
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(eh) {
		bv = bt
		bw = G
		bx = F
		goto au
	}
	H = G
	goto at
av:
	base.MemoryCopy(m, bv+bx+16, l3, k)
	goto aw
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bz + s
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(em) {
		bB = bz
		bC = J
		bD = I
		goto az
	}
	K = J
	goto ay
aA:
	bE = 16
	base.MemoryCopy(m, bB+bD+bE, by+bE, s)
	goto aB
aC:
	O = 1
	goto aE
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto aF
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bH + 9
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(ez) {
		bJ = Q
		bK = R
		bL = bH
		goto aG
	}
	S = R
aH:
	m.StepsLeft = b - 1
	eA = Fn4905(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = bI
	bK = S
	bL = eC
aG:
	bM = bJ + bL
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(bM)+24)) = uint8(eD)
	hf = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(bM)+16)) = hf
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = bK
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = eF
	goto o
aF:
	S = 9
	goto aH
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bN + 6
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(eG) {
		bP = U
		bQ = V
		bR = bN
		goto aJ
	}
	W = V
aK:
	m.StepsLeft = b - 1
	eH = Fn4905(m, l0, W, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = bO
	bQ = W
	bR = eJ
aJ:
	bS = bP + bR
	eK = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	*(*uint16)(unsafe.Add(a, uint32(bS)+20)) = uint16(eK)
	eL = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = bQ
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = eN
	goto q
aI:
	W = 6
	goto aK
g:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = ag
	goto u
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto aL
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = b6 + 10
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ae) < uint32(eY) {
		b8 = ad
		b9 = ae
		ca = b6
		goto aM
	}
	af = ae
aN:
	m.StepsLeft = b - 1
	eZ = Fn4905(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = b7
	b9 = af
	ca = e1
aM:
	cb = b8 + ca
	e2 = int32(*(*uint16)(unsafe.Add(a, _consts[123])))
	*(*uint16)(unsafe.Add(a, uint32(cb)+24)) = uint16(e2)
	hg = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(cb)+16)) = hg
	ag = b9
	goto g
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 0 {
		goto aO
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = b1 + 8
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ab) < uint32(eU) {
		b3 = aa
		b4 = ab
		b5 = b1
		goto aP
	}
	ac = ab
aQ:
	m.StepsLeft = b - 1
	eV = Fn4905(m, l0, ac, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eX = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = b2
	b4 = ac
	b5 = eX
aP:
	*(*int64)(unsafe.Add(a, uint32(b3+b5)+16)) = 2334399943808742000
	ag = b4
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto aR
	}
	Z = bU
aS:
	m.StepsLeft = b - 1
	eP = Fn4905(m, l0, Z, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = Z
	bZ = eR
aT:
	b0 = bX + bZ
	eS = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b0)+19)) = eS
	eT = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = eT
	ag = bY
	goto g
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = bV + 7
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) < uint32(eO) {
		bX = X
		bY = Y
		bZ = bV
		goto aT
	}
	Z = Y
	goto aS
aO:
	ac = 8
	goto aQ
aL:
	af = 10
	goto aN
v:
	if cc != 4096 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = cd + 13
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(e5) {
		cf = ai
		cg = ah
		ch = cd
		goto aV
	}
	aj = ai
aW:
	m.StepsLeft = b - 1
	e6 = Fn4905(m, l0, aj, 0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = aj
	cg = ce
	ch = e8
aV:
	ci = cg + ch
	hh = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(ci)+21)) = hh
	hi = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(ci)+16)) = hi
	cp = cf
	goto z
aU:
	aj = 13
	goto aW
w:
	am = 15
	goto y
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an == 0 {
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = cr + 7
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ao) < uint32(fe) {
		ct = an
		cu = ao
		cv = cr
		goto aY
	}
	ap = ao
aZ:
	m.StepsLeft = b - 1
	ff = Fn4905(m, l0, ap, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	fh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = cs
	cu = ap
	cv = fh
aY:
	cw = ct + cv
	fi = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(cw)+19)) = fi
	fj = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = cu
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = fl
	goto C
aX:
	ap = 7
	goto aZ
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar == 0 {
		goto a0
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = cx + 9
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(as) < uint32(fm) {
		cz = ar
		cA = as
		cB = cx
		goto a1
	}
	at = as
a2:
	m.StepsLeft = b - 1
	fn = Fn4905(m, l0, at, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = cy
	cA = at
	cB = fp
a1:
	cC = cz + cB
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	*(*uint8)(unsafe.Add(a, uint32(cC)+24)) = uint8(fq)
	hl = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(cC)+16)) = hl
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = cA
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = fs
	goto E
a0:
	at = 9
	goto a2
F:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		goto a3
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = cE + 8
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(ft) {
		cG = au
		cH = av
		cI = cE
		goto a4
	}
	aw = av
a5:
	m.StepsLeft = b - 1
	fu = Fn4905(m, l0, aw, 0)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fw = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = cF
	cH = aw
	cI = fw
a4:
	*(*int64)(unsafe.Add(a, uint32(cG+cI)+16)) = 2336349463791167862
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = cH
	goto G
a3:
	aw = 8
	goto a5
H:
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cJ + t
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fA) {
		cL = cJ
		cM = ay
		cN = ax
		goto J
	}
	az = ay
	goto I
K:
	cO = 16
	base.MemoryCopy(m, cL+cN+cO, e+cO, t)
	goto L
M:
	aC = 1
	goto O
P:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
Q:
	aG = 1
	goto S
T:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	fW = Fn4664(m, fV, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d&3 == 0 {
		g = d
		goto e
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fY == 0 {
		goto a6
	}
	u = d + 1
	if u&3 == 0 {
		g = u
		goto e
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if fZ == 0 {
		l = u
		goto f
	}
	v = d + 2
	if v&3 == 0 {
		g = v
		goto e
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if f0 == 0 {
		l = v
		goto f
	}
	cT = 3
	w = d + cT
	if w&cT == 0 {
		g = w
		goto e
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if f1 == 0 {
		l = w
		goto f
	}
	aI = d + 4
	if aI&3 != 0 {
		l = aI
		goto f
	}
	g = aI
e:
	cU = g - 5
	cV = g - 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 4
	cX = cU + cW
	aJ = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = aJ
		goto a7
	}
	c0 = cX
	aK = aJ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	c2 = c0 + c1
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if f2 != 0 {
		c0 = c2
		aK = aK + c1
		goto a8
	}
	l = c2
f:
	n = l - d
a9:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL != 0 {
		goto ba
	}
	aN = n
bb:
	m.StepsLeft = b - 1
	f4 = Fn4905(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f6 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c5 = aN
	c6 = c4
	c7 = f6
bc:
	if n != 0 {
		goto bd
	}
be:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f7)+12)) = c5
	goto Z
a6:
	n = 0
	goto a9
ba:
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = c3 + n
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(f3) {
		c5 = aM
		c6 = aL
		c7 = c3
		goto bc
	}
	aN = aM
	goto bb
bd:
	base.MemoryCopy(m, c6+c7+16, d, n)
	goto be
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = c8 + x
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(f8) {
		da = aP
		db = aO
		dc = c8
		goto W
	}
	aQ = aP
	goto V
X:
	dd = 16
	base.MemoryCopy(m, db+dc+dd, l2+dd, x)
	goto Y
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(de)+36))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = gd + ge<<4
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if gf != 12 {
		aS = aR
		goto h
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = gg
	goto ab
ac:
	aV = 3
	goto ae
af:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW == 0 {
		goto bf
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = dm + 2
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aX) < uint32(gu) {
		do = aW
		dp = aX
		dq = dm
		goto bg
	}
	aY = aX
bh:
	m.StepsLeft = b - 1
	gv = Fn4905(m, l0, aY, 0)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	gx = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	do = dn
	dp = aY
	dq = gx
bg:
	gy = 31520
	*(*uint16)(unsafe.Add(a, uint32(do+dq)+16)) = uint16(gy)
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gz)+12)) = dp
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(gA)))
	if dr != 0 {
		goto bi
	}
bj:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	if dF != 0 {
		goto bk
	}
bl:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 == 0 {
		goto bm
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = dT + 2
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(g2) {
		dV = a7
		dW = a8
		dX = dT
		goto bn
	}
	a9 = a8
bo:
	m.StepsLeft = b - 1
	g3 = Fn4905(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	dV = dU
	dW = a9
	dX = g5
bn:
	g6 = 32032
	*(*uint16)(unsafe.Add(a, uint32(dV+dX)+16)) = uint16(g6)
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g7)+12)) = dW
	goto j
bf:
	aY = 2
	goto bh
bi:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+4)))
	if gB&32 != 0 {
		goto bp
	}
	if h == 0 {
		goto bq
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = dy + 5
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gH) {
		dA = h
		dB = a1
		dC = dy
		goto br
	}
	a2 = a1
bs:
	m.StepsLeft = b - 1
	gI = Fn4905(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	gK = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	dA = dz
	dB = a2
	dC = gK
br:
	dD = dA + dC
	gL = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(dD)+20)) = uint8(gL)
	gM = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(dD)+16)) = gM
	dE = dB
bt:
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = dE
	goto bj
bp:
	if h == 0 {
		goto bu
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = ds + 11
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(gC) {
		du = h
		dv = aZ
		dw = ds
		goto bv
	}
	a0 = aZ
bw:
	m.StepsLeft = b - 1
	gD = Fn4905(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	du = dt
	dv = a0
	dw = gF
bv:
	dx = du + dw
	gG = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(dx)+23)) = gG
	hn = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(dx)+16)) = hn
	dE = dv
	goto bt
bu:
	a0 = 11
	goto bw
bq:
	a2 = 5
	goto bs
bk:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+4)))
	if gP&32 != 0 {
		goto bx
	}
	if i == 0 {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = dM + 5
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(gV) {
		dO = i
		dP = a5
		dQ = dM
		goto bz
	}
	a6 = a5
bA:
	m.StepsLeft = b - 1
	gW = Fn4905(m, l0, a6, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)))
	gY = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = dN
	dP = a6
	dQ = gY
bz:
	dR = dO + dQ
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	*(*uint8)(unsafe.Add(a, uint32(dR)+20)) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(dR)+16)) = g0
	dS = dP
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = dS
	goto bl
bx:
	if i == 0 {
		goto bC
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = dG + 11
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(gQ) {
		dI = i
		dJ = a3
		dK = dG
		goto bD
	}
	a4 = a3
bE:
	m.StepsLeft = b - 1
	gR = Fn4905(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	gT = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = dH
	dJ = a4
	dK = gT
bD:
	dL = dI + dK
	gU = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(dL)+23)) = gU
	ho = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(dL)+16)) = ho
	dS = dJ
	goto bB
bC:
	a4 = 11
	goto bE
by:
	a6 = 5
	goto bA
bm:
	a9 = 2
	goto bo
ag:
	bc = 3
	goto ai
}
