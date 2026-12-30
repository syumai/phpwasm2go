package p36

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p30"
	"unsafe"
)

func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, gz, p, C, cL, gA, aG, gB, gC, cM, cN, gD, P, aH, gE, gF int32
	var cO, cP, gG, ac, cQ, cR, cS, ad, gH, gI, cT, gJ, gK, gL, Q, aI int32
	var gM, gN, cU, cV, gO, D, aJ, gP, gQ, cW, cX, gR, G, gS, cY, cZ int32
	var c0, gT, H, gU, c1, c2, c3, gV, c4, c5, c6, aK, aL, aM, I, J int32
	var K, L, gW, aN, aO, c7, gX, aP, gY, c8, c9, da, gZ, aQ, db, g0 int32
	var g1, g2, dc, h, e, f, g, aR, k, l, n, g3, g4, j, dd, g5 int32
	var aS, aT, de, g6, aU, g7, df, dg, dh, g8, aV, di, g9, dj, dk, dl int32
	var aW, aX, aY, aZ, ha, hb, dm, dn, a0, hc, hd, he, hf, do, hg, a1 int32
	var dp, dq, a2, a3, a4, a5, hh, hi, dr, ds, a6, hj, a7, ae, dt, a8 int32
	var a9, ba, bb, hk, hl, du, dv, bc, dw, hm, dx, dy, hn, dz, ho, hp int32
	var R, hq, hr, hs, ht, S, hu, hv, hw, hx, dA, dB, bd, be, bf, bg int32
	var hy, hz, dC, dD, bh, hA, hB, hC, af, ag, dE, bi, bj, bk, bl, hD int32
	var hE, dF, dG, bm, hF, hG, dH, dI, bn, bo, bp, bq, hH, hI, dJ, dK int32
	var br, hJ, bs, dL, dM, bt, bu, bv, bw, hK, hL, dN, dO, bx, hM, hN int32
	var dP, hO, dQ, hP, hQ, T, hR, hS, hT, hU, by, bz, dR, hV, bA, hW int32
	var dS, dT, dU, hX, bB, dV, hY, hZ, h0, q, r, s, t, u, v, w int32
	var x, o, y, bC, bD, bE, bF, ah, dW, dX, dY, h1, c, dZ, h2, h3 int32
	var ai, h4, d0, h5, d1, h6, d2, h7, d3, h8, d4, h9, d5, ia, d6, ib int32
	var d7, bG, bH, d8, ic, bI, id, d9, ea, eb, ie, bJ, ec, ig, ed, ih int32
	var ee, ii, ef, bK, bL, eg, ij, bM, ik, eh, ei, ej, il, bN, ek, im int32
	var el, bO, bP, em, in, bQ, io, en, eo, ep, ip, bR, eq, iq, ir, er int32
	var es, is, it, bS, et, iu, iv, eu, ev, iw, bT, bU, bV, ew, ix, bW int32
	var iy, ex, ey, ez, iz, bX, eA, iA, iB, eB, eC, iC, iD, aj, iE, eD int32
	var eE, iF, iG, ak, al, iH, iI, eF, iJ, eG, eH, eI, bY, iK, iL, iM int32
	var eJ, iN, bZ, eK, eL, eM, iO, iP, am, iQ, eN, eO, iR, iS, an, b0 int32
	var iT, iU, eP, iV, eQ, eR, eS, N, iW, iX, iY, iZ, eT, i0, eU, eV int32
	var ao, O, i1, ap, b1, eW, b2, i2, aq, i3, i4, eX, i5, eY, eZ, e0 int32
	var e1, i6, e2, i7, i8, e3, i9, ar, U, ja, jb, e4, jc, as, jd, at int32
	var je, jf, E, jg, e5, e6, jh, b3, ji, jj, e7, jk, e8, b4, jl, b5 int32
	var jm, jn, e9, jo, b6, fa, fb, fc, jp, V, jq, au, b7, fd, b8, jr int32
	var b9, js, jt, fe, ju, ff, fg, fh, fi, jv, fj, jw, jx, av, jy, ca int32
	var fk, cb, jz, cc, jA, jB, fl, jC, fm, fn, W, fo, jD, fp, cd, fq int32
	var aw, ce, fr, fs, jE, cf, jF, jG, ax, ft, cg, fu, fv, jH, ch, ci int32
	var fw, cj, jI, jJ, jK, fx, jL, fy, fz, jM, jN, ck, fA, cl, jO, cm int32
	var jP, jQ, fB, jR, ay, fC, fD, fE, jS, jT, fF, cn, co, jU, jV, jW int32
	var fG, jX, fH, fI, fJ, jY, jZ, cp, fK, cq, fL, cr, j0, j1, fM, j2 int32
	var j3, az, aA, fN, fO, fP, j4, cs, ct, j5, j6, fQ, j7, fR, fS, fT int32
	var j8, cu, fU, cv, j9, cw, ka, kb, fV, kc, fW, fX, fY, kd, cx, fZ int32
	var cy, ke, cz, kf, kg, f0, kh, cA, f1, f2, f3, ki, kj, aB, kk, f4 int32
	var cB, f5, cC, kl, km, f6, kn, ko, aC, aD, f7, f8, f9, kp, cD, cE int32
	var kq, kr, ga, ks, gb, gc, gd, ge, F, kt, gf, cF, ku, cG, kv, kw int32
	var gg, kx, aE, cH, gh, gi, gj, gk, aF, ky, X, gl, kz, gm, kA, i int32
	var gn, z, A, B, gp, kB, gq, kC, gr, kD, gs, kE, gt, kF, gu, kG int32
	var cI, cJ, Y, Z, aa, ab, kH int32
	var cK, gv, kI, kJ, kK, kL, kM, gw, kN, kO, kP, kQ, kR, kS int64
	var gx, gy float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iC, iH, iL, iO, iT, iX, jm, js, jA, jJ, jP, jV, j0, j5, ka, kf
	_, _, _ = kl, kq, kv
	d = 0
	gz = m.G0
	p = gz - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-8) <= 4294967288 {
		goto ae
	}
	aG = l0 + 48
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gB == 6 {
		goto af
	}
	cM = 1
	m.StepsLeft = b - 1
	cN = Fn710(m, aG, cM)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if cN == 0 {
		cI = aG
		cJ = cM
		goto l
	}
	P = cN
ag:
	if C == 1 {
		goto ah
	}
	aH = l0 - -64
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gE == 6 {
		goto ai
	}
	cO = 2
	m.StepsLeft = b - 1
	cP = Fn710(m, aH, cO)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if cP == 0 {
		cI = aH
		cJ = cO
		goto l
	}
	ac = cP
aj:
	if 3 <= uint32(C) {
		goto ak
	}
	cQ = ac
	cR = 1
	cS = 0
al:
	w = cS
	x = d
	o = d
	y = cQ
	bC = d
	bD = d
	bE = cR
	bF = d
p:
	cK = int64(*(*int32)(unsafe.Add(a, uint32(p)+44)))
	ah = 1
	dW = bC & ah
	dX = bF & ah
	dY = l2 ^ ah
	h1 = m.G0
	c = h1 - 112
	m.G0 = c
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dZ
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gv
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gv
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if h2 == dZ {
		goto am
	}
	ai = P + 16
	m.StepsLeft = b - 1
	h4 = Fn24551(m, ai, 9035060)
	a = m.M
	b = m.StepsLeft
	d0 = h4 + ai
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if h5 != 0 {
		goto an
	}
	d1 = 0
ao:
	if d1 != 0 {
		goto ap
	}
	if base.B2i32(y == 0)|dY != 0 {
		goto q
	}
	d2 = y + 16
	m.StepsLeft = b - 1
	h7 = Fn24551(m, d2, 9035061)
	a = m.M
	b = m.StepsLeft
	d3 = h7 + d2
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if h8 != 0 {
		goto aq
	}
	d4 = 0
ar:
	if d4 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn700(m, 2, 9023948, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = c + 112
	if i != 0 {
		goto as
	}
	gn = 3
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gn
	if bE != 0 {
		goto d
	}
	z = w
	A = x
	B = o
r:
	if z == 0 {
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if gp&64 != 0 {
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(z)))
	gq = kB - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = gq
	if gq != 0 {
		goto g
	}
	if gp&128 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn4986(m, z)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
g:
	if A == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if gr&64 != 0 {
		goto h
	}
	kD = *(*int32)(unsafe.Add(a, uint32(A)))
	gs = kD - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gs
	if gs != 0 {
		goto h
	}
	if gr&128 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4986(m, A)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
h:
	if B == 0 {
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gt&64 != 0 {
		goto d
	}
	kF = *(*int32)(unsafe.Add(a, uint32(B)))
	gu = kF - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = gu
	if gu != 0 {
		goto d
	}
	if gt&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4986(m, B)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
d:
	m.G0 = p + 48
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn693(m, Y, ab, 0, Z, aa)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto d
ae:
	cL = 1
	m.StepsLeft = b - 1
	Fn692(m, cL, 7)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA == 0 {
		Y = cL
		Z = d
		aa = d
		ab = d
		goto e
	}
a:
	m.StepsLeft = b
	return
l:
	Y = 9
	Z = 4
	aa = cI
	ab = cJ
	goto e
af:
	gC = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = gC
	goto ag
ak:
	ad = l0 + 80
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch gH - 4 {
	case 0:
		goto ax
	default:
	case 3:
		goto ay
	}
	cT = 3
	m.StepsLeft = b - 1
	gJ = Fn717(m, ad, p+44, cT)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		goto s
	}
	Y = 9
	Z = 8
	aa = ad
	ab = cT
	goto e
ah:
	cQ = d
	cR = 1
	cS = 0
	goto al
ai:
	gF = *(*int32)(unsafe.Add(a, uint32(aH)))
	ac = gF
	goto aj
t:
	if C == 3 {
		aK = d
		aL = d
		aM = d
		goto m
	}
	aI = l0 + 96
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if gM == 6 {
		goto az
	}
	cU = 4
	m.StepsLeft = b - 1
	cV = Fn710(m, aI, cU)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if cV != 0 {
		D = cV
		goto u
	}
	Y = 9
	Z = cU
	aa = aI
	ab = 4
	goto e
s:
	Q = 0
	goto t
ax:
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = gL
	goto s
ay:
	gI = *(*int32)(unsafe.Add(a, uint32(ad)))
	Q = gI
	goto t
f:
	if Q == 0 {
		goto aA
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(gW) {
		goto aB
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dc = 0
	h = g2
	e = I
	f = J
	g = d
	aR = g1
	k = K
	l = L
	n = d
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == 0 {
		w = e
		x = f
		o = g
		y = ac
		bC = k
		bD = l
		bE = d
		bF = n
		goto p
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if g3&4 != 0 {
		goto aD
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = g4
	dd = h + 24
aE:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g5 == 0 {
		q = e
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	if j == 0 {
		goto aF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dj == 7 {
		goto aG
	}
	a1 = dj
aH:
	if a1 == 4 {
		goto aI
	}
	a7 = a1
aJ:
	if a7 != 6 {
		af = a7
		goto n
	}
	ae = j + 16
	dt = 8597761
	if ae == dt {
		goto aK
	}
	a8 = ae
	a9 = dt
	ba = 6
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == 0 {
		goto aM
	}
	bb = 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[0]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+uint32(_consts[0]))))
	if du == dv {
		a8 = a8 + bb
		a9 = a9 + bb
		ba = ba - bb
		goto aL
	}
	bc = du - dv
v:
	if bc != 0 {
		goto aN
	}
	if f == 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dw&64 != 0 {
		goto i
	}
	hm = *(*int32)(unsafe.Add(a, uint32(f)))
	dx = hm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto i
	}
	if dw&128 == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn24569(m, f)
	a = m.M
	b = m.StepsLeft
i:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ht == 6 {
		goto aP
	}
	m.StepsLeft = b - 1
	hw = Fn4727(m, h)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	q = e
	r = hw
	s = g
	t = k
	u = l
	v = n
c:
	dc = j
	h = dd
	e = q
	f = r
	g = s
	aR = aR - 1
	k = t
	l = u
	n = v
	goto aC
m:
	I = aK
	J = aL
	K = aM
	L = 0
	goto f
u:
	if uint32(C) < 5 {
		aK = D
		aL = d
		aM = d
		goto m
	}
	aJ = l0 + 112
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if gP == 6 {
		goto aQ
	}
	cW = 5
	m.StepsLeft = b - 1
	cX = Fn710(m, aJ, cW)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if cX == 0 {
		cI = aJ
		cJ = cW
		goto l
	}
	G = cX
aR:
	if C == 5 {
		I = D
		J = G
		K = d
		L = d
		goto f
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch gS - 2 {
	case 0:
		goto aS
	case 1:
		H = 1
		goto w
	default:
	}
	cY = 6
	cZ = l0 + 128
	m.StepsLeft = b - 1
	c0 = Fn714(m, cZ, cY)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if c0 == 2 {
		c4 = 2
		c5 = cZ
		c6 = cY
		goto x
	}
	H = base.B2i32(c0 != 0)
w:
	if C != 7 {
		I = D
		J = G
		K = H
		L = d
		goto f
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	switch gU - 2 {
	case 0:
		aK = D
		aL = G
		aM = H
		goto m
	case 1:
		I = D
		J = G
		K = H
		L = 1
		goto f
	default:
	}
	c1 = 7
	c2 = l0 + 144
	m.StepsLeft = b - 1
	c3 = Fn714(m, c2, c1)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if c3 == 2 {
		c4 = 2
		c5 = c2
		c6 = c1
		goto x
	}
	I = D
	J = G
	K = H
	L = base.B2i32(c3 != 0)
	goto f
az:
	gN = *(*int32)(unsafe.Add(a, uint32(aI)))
	D = gN
	goto u
aQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = gQ
	goto aR
x:
	Y = 9
	Z = c4
	aa = c5
	ab = c6
	goto e
aS:
	H = 0
	goto w
aA:
	w = I
	x = J
	o = d
	y = ac
	bC = K
	bD = L
	bE = 1
	bF = d
	goto p
aB:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO == aN {
		aQ = aN
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gX == 1 {
		da = c7
		goto z
	}
	m.StepsLeft = b - 1
	aP = Fn3244(m, aO)
	a = m.M
	b = m.StepsLeft
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch gY - 1 {
	case 0:
		da = aP
		goto z
	case 1:
		goto aT
	default:
		aQ = aN
	}
y:
	db = aQ
aU:
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	m.StepsLeft = b - 1
	Fn4528(m, 8408578, p)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto d
z:
	gZ = *(*int32)(unsafe.Add(a, uint32(da)+8))
	aQ = gZ + 16
	goto y
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if c8 != 0 {
		goto aV
	}
	c9 = 8597803
aW:
	db = c9
	goto aU
aV:
	c9 = c8 + 16
	goto aW
aD:
	j = dc
	dd = h + 16
	goto aE
aF:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	if aT == aS {
		aV = aS
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if g6 == 1 {
		dh = de
		goto B
	}
	m.StepsLeft = b - 1
	aU = Fn3244(m, aT)
	a = m.M
	b = m.StepsLeft
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	switch g7 - 1 {
	case 0:
		dh = aU
		goto B
	case 1:
		goto aX
	default:
		aV = aS
	}
A:
	di = aV
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = di
	m.StepsLeft = b - 1
	Fn4529(m, 8466848, p+16)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
B:
	g8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	aV = g8 + 16
	goto A
aX:
	df = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if df != 0 {
		goto aZ
	}
	dg = 8597803
a0:
	di = dg
	goto aY
aZ:
	dg = df + 16
	goto a0
aG:
	dk = j + 16
	dl = 8504114
	if dk == dl {
		goto a1
	}
	aW = dk
	aX = dl
	aY = 7
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 0 {
		goto a3
	}
	aZ = 1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[0]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[0]))))
	if dm == dn {
		aW = aW + aZ
		aX = aX + aZ
		aY = aY - aZ
		goto a2
	}
	a0 = dm - dn
C:
	if a0 == 0 {
		goto a4
	}
	hg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = hg
	goto aH
a1:
	a0 = 0
	goto C
a3:
	a0 = 0
	goto C
a4:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hc == 4 {
		goto a5
	}
	m.StepsLeft = b - 1
	he = Fn4715(m, h, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	do = he
a6:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = do
	q = e
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
a5:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	do = hd
	goto a6
a7:
	m.StepsLeft = b - 1
	hZ = Fn4727(m, h)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	q = hZ
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
n:
	if af != 8 {
		bs = af
		goto D
	}
	ag = j + 16
	dE = 8399189
	if ag == dE {
		goto a8
	}
	bi = ag
	bj = dE
	bk = 8
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == 0 {
		goto ba
	}
	bl = 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[0]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+uint32(_consts[0]))))
	if dF == dG {
		bi = bi + bl
		bj = bj + bl
		bk = bk - bl
		goto a9
	}
	bm = dF - dG
E:
	if bm == 0 {
		goto bb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dH != 8 {
		bs = dH
		goto D
	}
	dI = 8673664
	if ag == dI {
		goto bc
	}
	bn = ag
	bo = dI
	bp = 8
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		goto be
	}
	bq = 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+uint32(_consts[0]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[0]))))
	if dJ == dK {
		bn = bn + bq
		bo = bo + bq
		bp = bp - bq
		goto bd
	}
	br = dJ - dK
F:
	if br == 0 {
		goto bf
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = hJ
D:
	if bs != 11 {
		goto G
	}
	dL = j + 16
	dM = 8775775
	if dL == dM {
		goto bg
	}
	bt = dL
	bu = dM
	bv = 11
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 0 {
		goto bi
	}
	bw = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[0]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[0]))))
	if dN == dO {
		bt = bt + bw
		bu = bu + bw
		bv = bv - bw
		goto bh
	}
	bx = dN - dO
H:
	if bx != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	hM = Fn4741(m, h)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = l
	v = hM
	goto c
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dA != 6 {
		af = dA
		goto n
	}
	dB = 8686510
	if ae == dB {
		goto bj
	}
	bd = ae
	be = dB
	bf = 6
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto bl
	}
	bg = 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[0]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[0]))))
	if dC == dD {
		bd = bd + bg
		be = be + bg
		bf = bf - bg
		goto bk
	}
	bh = dC - dD
I:
	if bh == 0 {
		goto bm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = hC
	goto n
aO:
	m.StepsLeft = b - 1
	Fn4986(m, f)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto i
bn:
	if e == 0 {
		goto j
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dy&64 != 0 {
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = hn - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	if dz != 0 {
		goto j
	}
	if dy&128 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
j:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hp != 6 {
		goto a7
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if hq&64 != 0 {
		q = R
		r = f
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = hr + 1
	q = R
	r = f
	s = g
	t = k
	u = l
	v = n
	goto c
aI:
	dp = j + 16
	dq = 8639144
	if dp == dq {
		goto bp
	}
	a2 = dp
	a3 = dq
	a4 = 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == 0 {
		goto br
	}
	a5 = 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[0]))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[0]))))
	if dr == ds {
		a2 = a2 + a5
		a3 = a3 + a5
		a4 = a4 - a5
		goto bq
	}
	a6 = dr - ds
J:
	if a6 == 0 {
		goto bn
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = hj
	goto aJ
bp:
	a6 = 0
	goto J
br:
	a6 = 0
	goto J
aK:
	bc = 0
	goto v
aM:
	bc = 0
	goto v
bo:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
aP:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hu&64 != 0 {
		q = e
		r = S
		s = g
		t = k
		u = l
		v = n
		goto c
	}
	hv = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = hv + 1
	q = e
	r = S
	s = g
	t = k
	u = l
	v = n
	goto c
bj:
	bh = 0
	goto I
bl:
	bh = 0
	goto I
bm:
	m.StepsLeft = b - 1
	hA = Fn4741(m, h)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = hA
	u = l
	v = n
	goto c
G:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if bz == by {
		bB = by
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if hV == 1 {
		dU = dR
		goto L
	}
	m.StepsLeft = b - 1
	bA = Fn3244(m, bz)
	a = m.M
	b = m.StepsLeft
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch hW - 1 {
	case 0:
		dU = bA
		goto L
	case 1:
		goto bs
	default:
		bB = by
	}
K:
	dV = bB
bt:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = dV
	m.StepsLeft = b - 1
	Fn4529(m, 8752639, p+32)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	z = e
	A = f
	B = g
	goto r
bf:
	if g == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dP&64 != 0 {
		goto k
	}
	hO = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = hO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto k
	}
	if dP&128 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn4986(m, g)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
k:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if hQ == 6 {
		goto bv
	}
	m.StepsLeft = b - 1
	hT = Fn4727(m, h)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	q = e
	r = f
	s = hT
	t = k
	u = l
	v = n
	goto c
a8:
	bm = 0
	goto E
ba:
	bm = 0
	goto E
bb:
	m.StepsLeft = b - 1
	hF = Fn4741(m, h)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	q = e
	r = f
	s = g
	t = k
	u = hF
	v = n
	goto c
bc:
	br = 0
	goto F
be:
	br = 0
	goto F
bg:
	bx = 0
	goto H
bi:
	bx = 0
	goto H
bu:
	m.StepsLeft = b - 1
	Fn24569(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
bv:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if hR&64 != 0 {
		q = e
		r = f
		s = T
		t = k
		u = l
		v = n
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = hS + 1
	q = e
	r = f
	s = T
	t = k
	u = l
	v = n
	goto c
L:
	hX = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	bB = hX + 16
	goto K
bs:
	dS = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dS != 0 {
		goto bw
	}
	dT = 8597803
bx:
	dV = dT
	goto bt
bw:
	dT = dS + 16
	goto bx
am:
	m.StepsLeft = b - 1
	Fn705(m, 1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	i = -1
	goto b
an:
	d1 = d0
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn700(m, 1, 9024014, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	i = -1
	goto b
q:
	if w == 0 {
		goto M
	}
	d5 = w + 16
	m.StepsLeft = b - 1
	ia = Fn24551(m, d5, 9035061)
	a = m.M
	b = m.StepsLeft
	d6 = ia + d5
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ib != 0 {
		goto by
	}
	d7 = 0
bz:
	if d7 == 0 {
		goto M
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	if bH == bG {
		bJ = bG
		goto N
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if ic == 1 {
		eb = d8
		goto O
	}
	m.StepsLeft = b - 1
	bI = Fn3244(m, bH)
	a = m.M
	b = m.StepsLeft
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	switch id - 1 {
	case 0:
		eb = bI
		goto O
	case 1:
		goto bA
	default:
		bJ = bG
	}
N:
	ec = bJ
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ec
	m.StepsLeft = b - 1
	Fn4529(m, 9023928, c+48)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	i = -1
	goto b
aq:
	d4 = d3
	goto ar
M:
	if x == 0 {
		goto P
	}
	ed = x + 16
	m.StepsLeft = b - 1
	ih = Fn24551(m, ed, 9035061)
	a = m.M
	b = m.StepsLeft
	ee = ih + ed
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ii != 0 {
		goto bC
	}
	ef = 0
bD:
	if ef == 0 {
		goto P
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if bL == bK {
		bN = bK
		goto Q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ij == 1 {
		ej = eg
		goto R
	}
	m.StepsLeft = b - 1
	bM = Fn3244(m, bL)
	a = m.M
	b = m.StepsLeft
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	switch ik - 1 {
	case 0:
		ej = bM
		goto R
	case 1:
		goto bE
	default:
		bN = bK
	}
Q:
	ek = bN
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ek
	m.StepsLeft = b - 1
	Fn4529(m, 9023840, c+32)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	i = -1
	goto b
by:
	d7 = d6
	goto bz
O:
	ie = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	bJ = ie + 16
	goto N
bA:
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if d9 != 0 {
		goto bG
	}
	ea = 8597803
bH:
	ec = ea
	goto bB
bG:
	ea = d9 + 16
	goto bH
P:
	el = 0
	if dW|base.B2i32(dX == el) == el {
		goto bI
	}
	if o == 0 {
		goto o
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ir == 0 {
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if er == 6 {
		goto bJ
	}
	bS = er
bK:
	if bS == 3 {
		goto bL
	}
	eu = bS
bM:
	if eu != 4 {
		goto bN
	}
	ev = 4
	m.StepsLeft = b - 1
	iw = Fn4751(m, o+16, ev, 8697080, ev)
	a = m.M
	b = m.StepsLeft
	bT = base.B2i32(iw == 0)
S:
	if bT != 0 {
		goto o
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	if bV == bU {
		bX = bU
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ix == 1 {
		ez = ew
		goto U
	}
	m.StepsLeft = b - 1
	bW = Fn3244(m, bV)
	a = m.M
	b = m.StepsLeft
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch iy - 1 {
	case 0:
		ez = bW
		goto U
	case 1:
		goto bO
	default:
		bX = bU
	}
T:
	eA = bX
bP:
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	m.StepsLeft = b - 1
	Fn4529(m, 9025593, c)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	i = -1
	goto b
bC:
	ef = ee
	goto bD
R:
	il = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	bN = il + 16
	goto Q
bE:
	eh = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if eh != 0 {
		goto bQ
	}
	ei = 8597803
bR:
	ek = ei
	goto bF
bQ:
	ei = eh + 16
	goto bR
bI:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	if bP == bO {
		bR = bO
		goto V
	}
	em = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if in == 1 {
		ep = em
		goto W
	}
	m.StepsLeft = b - 1
	bQ = Fn3244(m, bP)
	a = m.M
	b = m.StepsLeft
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch io - 1 {
	case 0:
		ep = bQ
		goto W
	case 1:
		goto bS
	default:
		bR = bO
	}
V:
	eq = bR
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eq
	m.StepsLeft = b - 1
	Fn4529(m, 8575901, c+16)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	i = -1
	goto b
W:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	bR = ip + 16
	goto V
bS:
	en = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if en != 0 {
		goto bU
	}
	eo = 8597803
bV:
	eq = eo
	goto bT
bU:
	eo = en + 16
	goto bV
o:
	if y != 0 {
		goto bW
	}
bX:
	eB = 12
	eC = c + 56
	m.StepsLeft = b - 1
	iC = Fn5067(m, eC, eB, 0)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eD = 12
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = eD
	eE = aj + iE
	iF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(eE)+24)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kI = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(eE)+16)) = kI
	ak = *(*int32)(unsafe.Add(a, uint32(P)+12))
	al = ak + eD
	if uint32(iG) <= uint32(al) {
		goto bY
	}
	eG = aj
	eH = eB
bZ:
	if ak != 0 {
		goto b0
	}
b1:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eI)+12)) = al
	bY = ak + 70
	iK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(iK) <= uint32(bY) {
		goto b2
	}
	bZ = eI
	eK = al
b3:
	base.MemoryCopy(m, bZ+eK+16, int32(8969331), int32(58))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = bY
X:
	if w == 0 {
		goto Y
	}
	jN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if jN == 0 {
		goto Y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ck == 0 {
		goto b4
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	cl = fA + 7
	jO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cl) < uint32(jO) {
		ay = cl
		fC = ck
		fD = fA
		goto b5
	}
	cm = cl
b6:
	m.StepsLeft = b - 1
	jP = Fn5067(m, c+56, cm, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jR = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	ay = cm
	fC = fB
	fD = jR
b5:
	fE = fC + fD
	jS = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(fE)+19)) = jS
	jT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(fE)+16)) = jT
	fF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = ay
	cn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	co = cn + ay
	jU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jU) <= uint32(co) {
		goto b7
	}
	fH = ay
	fI = fF
b8:
	if cn != 0 {
		goto b9
	}
ca:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = co
Y:
	if x == 0 {
		goto Z
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if jZ == 0 {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cp == 0 {
		goto cb
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = fK + 9
	fL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cq) < uint32(fL) {
		az = cp
		aA = cq
		fN = fL
		fO = fK
		goto cc
	}
	cr = cq
cd:
	m.StepsLeft = b - 1
	j0 = Fn5067(m, c+56, cr, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j2 = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	az = fM
	aA = cr
	fN = j3
	fO = j2
cc:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	fP = az + fO
	j4 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(fP)+24)) = uint8(j4)
	kO = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(fP)+16)) = kO
	cs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = cs + aA
	if uint32(fN) <= uint32(ct) {
		goto ce
	}
	fR = az
	fS = aA
cf:
	if cs != 0 {
		goto cg
	}
ch:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = ct
Z:
	if dW != 0 {
		goto ci
	}
cj:
	if bD&ah != 0 {
		goto ck
	}
cl:
	if o == 0 {
		goto cm
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kk == 0 {
		F = aB
		goto aa
	}
	if aB == 0 {
		goto cn
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cB = f4 + 11
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cB) < uint32(f5) {
		aC = aB
		aD = cB
		f7 = f5
		f8 = f4
		goto co
	}
	cC = cB
cp:
	m.StepsLeft = b - 1
	kl = Fn5067(m, c+56, cC, 0)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kn = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aC = f6
	aD = cC
	f7 = ko
	f8 = kn
co:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	f9 = aC + f8
	kp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f9)+23)) = kp
	kQ = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(f9)+16)) = kQ
	cD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = cD + aD
	if uint32(f7) <= uint32(cE) {
		goto cq
	}
	gb = aC
	gc = aD
cr:
	if cD != 0 {
		goto cs
	}
ct:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = cE
	F = ge
aa:
	if dX == 0 {
		goto cu
	}
	if F == 0 {
		goto cv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cF = gf + 13
	ku = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cF) < uint32(ku) {
		aE = F
		cH = cF
		gh = gf
		goto cw
	}
	cG = cF
cx:
	m.StepsLeft = b - 1
	kv = Fn5067(m, c+56, cG, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kx = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	aE = gg
	cH = cG
	gh = kx
cw:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cH
	gi = aE + gh
	kR = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(gi)+21)) = kR
	kS = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(gi)+16)) = kS
	gj = aE
	gk = cH
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gk
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gj + 16
	m.StepsLeft = b - 1
	aF = Fn1384(m, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gl&64 != 0 {
		i = aF
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(X)))
	gm = kz - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		i = aF
		goto b
	}
	if gl&128 != 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn4986(m, X)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	i = aF
	goto b
ab:
	bT = 1
	goto S
bJ:
	es = 6
	m.StepsLeft = b - 1
	is = Fn4751(m, o+16, es, 8460006, es)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		goto ab
	}
	it = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = it
	goto bK
bL:
	et = 3
	m.StepsLeft = b - 1
	iu = Fn4751(m, o+16, et, 8414072, et)
	a = m.M
	b = m.StepsLeft
	if iu == 0 {
		goto ab
	}
	iv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eu = iv
	goto bM
bN:
	bT = 0
	goto S
U:
	iz = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	bX = iz + 16
	goto T
bO:
	ex = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if ex != 0 {
		goto cA
	}
	ey = 8597803
cB:
	eA = ey
	goto bP
cA:
	ey = ex + 16
	goto cB
cC:
	eL = 12
	eM = c + 56
	m.StepsLeft = b - 1
	iO = Fn5067(m, eM, eL, 0)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eN = 12
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eN
	eO = iQ + am
	iR = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(eO)+24)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(eO)+16)) = kJ
	an = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b0 = an + eN
	if uint32(iS) <= uint32(b0) {
		goto cD
	}
	eQ = eL
	eR = am
cE:
	if an != 0 {
		goto cF
	}
cG:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = b0
	N = an + 13
	iW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(iW) <= uint32(N) {
		goto cH
	}
	eT = eS
cI:
	i0 = 61
	*(*uint8)(unsafe.Add(a, uint32(N+eT+15))) = uint8(i0)
	eU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = N
	eV = y + 16
	ao = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dY != 0 {
		goto cJ
	}
	as = N + ao
	jd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jd) <= uint32(as) {
		goto cK
	}
	e5 = N
	e6 = eU
cL:
	if ao != 0 {
		goto cM
	}
cN:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jh)+12)) = as
cO:
	if cK <= 0 {
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b3 != 0 {
		goto cP
	}
	b5 = 10
cQ:
	m.StepsLeft = b - 1
	jm = Fn5067(m, c+56, b5, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jo = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	b6 = e9
	fa = b5
	fb = jo
cR:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = fa
	fc = b6 + fb
	jp = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(fc)+24)) = uint16(jp)
	kK = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = kK
	m.StepsLeft = b - 1
	V = Fn1130(m, 8828399, 21, cK, 0)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(V)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b7 != 0 {
		goto cS
	}
	b9 = au
cT:
	m.StepsLeft = b - 1
	js = Fn5067(m, c+56, b9, 0)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ju = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = b9
	fg = fe
	fh = ju
cU:
	if au != 0 {
		goto cV
	}
cW:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = ff
	fj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fj&64 != 0 {
		goto ac
	}
	if fj&128 != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn4986(m, V)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
ac:
	jx = m.G0
	av = jx - 16
	m.G0 = av
	m.StepsLeft = b - 1
	jy = Fn24353(m, av)
	a = m.M
	b = m.StepsLeft
	if jy != 0 {
		goto cY
	}
	kM = *(*int64)(unsafe.Add(a, uint32(av)))
	gw = kM
cZ:
	m.G0 = av + 16
	gx = base.F64_convert_i64_s(cK - gw)
	if base.F64_lt(gx, float64(0)) != 0 {
		goto c0
	}
	gy = gx
c1:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ca == 0 {
		goto c2
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = fk + 10
	jz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cb) < uint32(jz) {
		fm = cb
		fn = fk
		W = ca
		goto c3
	}
	cc = cb
c4:
	m.StepsLeft = b - 1
	jA = Fn5067(m, c+56, cc, 0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jC = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	fm = cc
	fn = jC
	W = fl
c3:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = fm
	fo = fn + W
	jD = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(fo)+24)) = uint16(jD)
	kN = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(fo)+16)) = kN
	fp = c + 111
	cd = base.I32_trunc_sat_f64_s(gy)
	if cd < 0 {
		goto c5
	}
	jG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(jG)
	ax = cd
	ft = fp
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = ft - 1
	fu = 10
	fv = base.I32_div_u_s(ax, fu)
	jH = ax - fv*fu | 48
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(jH)
	if 9 < uint32(ax) {
		ax = fv
		ft = cg
		goto c6
	}
	ch = cg
c7:
	ci = fp - ch
	fw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	cj = ci + fw
	jI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jI) <= uint32(cj) {
		goto c8
	}
	fy = fw
	fz = W
c9:
	if ci != 0 {
		goto da
	}
db:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(jM)+12)) = cj
	goto X
bW:
	iB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if iB != 0 {
		goto cC
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	iH = Fn5067(m, eC, al, 0)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iJ = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = eF
	eH = iJ
	goto bZ
b0:
	base.MemoryCopy(m, eG+eH+16, ai, ak)
	goto b1
b2:
	m.StepsLeft = b - 1
	iL = Fn5067(m, c+56, bY, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iN = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bZ = eJ
	eK = iN
	goto b3
cD:
	m.StepsLeft = b - 1
	iT = Fn5067(m, eM, b0, 0)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iV = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	eQ = iV
	eR = eP
	goto cE
cF:
	base.MemoryCopy(m, eQ+eR+16, ai, an)
	goto cG
cH:
	m.StepsLeft = b - 1
	iX = Fn5067(m, c+56, N, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eT = iZ
	goto cI
cP:
	e8 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b4 = e8 + 10
	jl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b4) < uint32(jl) {
		b6 = b3
		fa = b4
		fb = e8
		goto cR
	}
	b5 = b4
	goto cQ
dc:
	if E == 0 {
		i = at
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ji&64 != 0 {
		i = at
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(E)))
	e7 = jj - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		i = at
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, E)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	i = at
	goto b
cJ:
	m.StepsLeft = b - 1
	O = Fn874(m, eV, ao)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b1 != 0 {
		goto dd
	}
	aq = ap
de:
	m.StepsLeft = b - 1
	i3 = Fn5067(m, c+56, aq, 1)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if base.B2i32(i3 == 0)|base.B2i32(aq == -1) != 0 {
		e2 = 0
		goto df
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = eX
	eZ = aq
	e0 = i5
dg:
	if ap != 0 {
		goto dh
	}
di:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(i6)+12)) = eZ
	e2 = 1
df:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if i7&64 != 0 {
		goto ad
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(O)))
	e3 = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = e3
	if e3 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4986(m, O)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
ad:
	if e2 != 0 {
		goto cO
	}
	ar = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if U == 0 {
		i = ar
		goto b
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ja&64 != 0 {
		i = ar
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(U)))
	e4 = jb - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = e4
	if e4 != 0 {
		i = ar
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, U)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	i = ar
	goto b
dd:
	eW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = eW + ap
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b2) < uint32(i2) {
		eY = b1
		eZ = b2
		e0 = eW
		goto dg
	}
	aq = b2
	goto de
dh:
	e1 = 16
	base.MemoryCopy(m, eY+e0+e1, O+e1, ap)
	goto di
cK:
	at = -1
	m.StepsLeft = b - 1
	je = Fn5067(m, c+56, as, 1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(je == 0)|base.B2i32(as == -1) != 0 {
		goto dc
	}
	jg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e5 = jg
	e6 = E
	goto cL
cM:
	base.MemoryCopy(m, e5+e6+16, eV, ao)
	goto cN
cS:
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	b8 = fd + au
	jr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(b8) < uint32(jr) {
		ff = b8
		fg = b7
		fh = fd
		goto cU
	}
	b9 = b8
	goto cT
cV:
	fi = 16
	base.MemoryCopy(m, fg+fh+fi, V+fi, au)
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn24569(m, V)
	a = m.M
	b = m.StepsLeft
	goto ac
cY:
	m.StepsLeft = b - 1
	kL = Fn24357(m, 0)
	a = m.M
	b = m.StepsLeft
	gw = kL
	goto cZ
c0:
	gy = float64(0)
	goto c1
c2:
	cc = 10
	goto c4
c5:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(fq)
	aw = fq - cd
	ce = c + 110
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 10
	fs = base.I32_div_u_s(aw, fr)
	jE = aw - fs*fr | 48
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(jE)
	cf = ce - 1
	if 9 < uint32(aw) {
		aw = fs
		ce = cf
		goto dj
	}
	jF = 45
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(jF)
	ch = cf
	goto c7
c8:
	m.StepsLeft = b - 1
	jJ = Fn5067(m, c+56, cj, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jL = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	fy = jL
	fz = fx
	goto c9
da:
	base.MemoryCopy(m, fy+fz+16, ch, ci)
	goto db
b4:
	cm = 7
	goto b6
b7:
	m.StepsLeft = b - 1
	jV = Fn5067(m, c+56, co, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jX = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	fH = jX
	fI = fG
	goto b8
b9:
	fJ = 16
	base.MemoryCopy(m, fH+fI+fJ, w+fJ, cn)
	goto ca
cb:
	cr = 9
	goto cd
ce:
	m.StepsLeft = b - 1
	j5 = Fn5067(m, c+56, ct, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j7 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = j7
	goto cf
cg:
	fT = 16
	base.MemoryCopy(m, fR+fS+fT, x+fT, cs)
	goto ch
ci:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cu == 0 {
		goto dk
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = fU + 8
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cv) < uint32(j9) {
		fW = cu
		fX = cv
		fY = fU
		goto dl
	}
	cw = cv
dm:
	m.StepsLeft = b - 1
	ka = Fn5067(m, c+56, cw, 0)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kc = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fW = fV
	fX = cw
	fY = kc
dl:
	*(*int64)(unsafe.Add(a, uint32(fW+fY)+16)) = 7310034214939992123
	kd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kd)+12)) = fX
	goto cj
dk:
	cw = 8
	goto dm
ck:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cx == 0 {
		goto dn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = fZ + 10
	ke = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(cy) < uint32(ke) {
		cA = cx
		f1 = cy
		f2 = fZ
		goto do
	}
	cz = cy
dp:
	m.StepsLeft = b - 1
	kf = Fn5067(m, c+56, cz, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cA = f0
	f1 = cz
	f2 = kh
do:
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = f1
	f3 = cA + f2
	ki = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(f3)+24)) = uint16(ki)
	kP = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(f3)+16)) = kP
	goto cl
dn:
	cz = 10
	goto dp
cm:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = kj
	goto aa
cn:
	cC = 11
	goto cp
cq:
	m.StepsLeft = b - 1
	kq = Fn5067(m, c+56, cE, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ks = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gb = ga
	gc = ks
	goto cr
cs:
	gd = 16
	base.MemoryCopy(m, gb+gc+gd, o+gd, cD)
	goto ct
cu:
	kt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gj = F
	gk = kt
	goto cy
cv:
	cG = 13
	goto cx
cz:
	m.StepsLeft = b - 1
	Fn24569(m, X)
	a = m.M
	b = m.StepsLeft
	i = aF
	goto b
as:
	gn = 2
	goto at
au:
	m.StepsLeft = b - 1
	Fn24569(m, z)
	a = m.M
	b = m.StepsLeft
	goto g
av:
	m.StepsLeft = b - 1
	Fn24569(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
aw:
	m.StepsLeft = b - 1
	Fn24569(m, B)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn8626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	V := m.StepsLeft
	a := m.M
	var cq, b, cr, cs, ct, cu, cv, cw, cx, cy, c, a5, r, u, at, aw int32
	var aC, aD, aN, aO, a6, d, h, i, a7, aH, cz, cA, cB, cC, a8, cD int32
	var cE, cF, cG, a9, cH, cI, cJ, cK, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, j, k, l, bz, n, o, p, z, W, bA, A, X, bB, B, Y int32
	var bC, C, Z, bD, D, aa, bE, E, ab, bF, F, ac, bG, G, ad, bH int32
	var H, ae, bI, I, af, bJ, J, ag, bK, K, ah, bL, L, ai, bM, au int32
	var ax, bN, aE, aF, bO, ay, aG, bP, v, bQ, N, aI, aJ, w, f, aP int32
	var g, cL, bR, bS, aK, e, cM, aQ, bT, q, aR, aj, s, O, x, aL int32
	var t, bU, bV, cN, aS, cO, cP, aM, az, aT, bW, bX, cQ, aU, cR, aV int32
	var aW, bY, bZ, cS, cT, aX, aY, b0, b1, cU, aZ, a0, b2, b3, cV, a1 int32
	var a2, b4, P, b5, cW, a3, a4, b6, cX, ak, al, b7, am, an, Q, cY int32
	var ao, b8, R, cZ, ap, b9, S, c0, aq, ca, T, c1, ar, cb, y, c2 int32
	var U, cc, as, c3, av, cd, aA, c4, aB, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp int32
	cq = m.G0
	b = cq + -64
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l1
	a5 = l2
	r = cy
	u = cu
	at = cx
	aw = ct
	aC = cs
	aD = cw
	aN = cr
	aO = cv
	for {
		V--
		if V < 0 {
			V = base.StepsOut(m, V)
		}
		a6 = *(*int32)(unsafe.Add(a, uint32(c)))
		d = 16711935
		h = 8
		i = 24
		a7 = base.I32_rotr(a6&d, h) | base.I32_rotr(a6, i)&d
		*(*int32)(unsafe.Add(a, uint32(b))) = a7
		aH = 16
		cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		a8 = cz | (cA<<(uint(aH)%32) | cB<<(uint(i)%32) | cC<<(uint(h)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
		a9 = cD | (cE<<(uint(aH)%32) | cF<<(uint(i)%32) | cG<<(uint(h)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
		ba = cH | (cI<<(uint(aH)%32) | cJ<<(uint(i)%32) | cK<<(uint(h)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
		bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bc = base.I32_rotr(bb&d, h) | base.I32_rotr(bb, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc
		bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
		be = base.I32_rotr(bd&d, h) | base.I32_rotr(bd, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
		bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
		bg = base.I32_rotr(bf&d, h) | base.I32_rotr(bf, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
		bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
		bi = base.I32_rotr(bh&d, h) | base.I32_rotr(bh, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
		bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
		bk = base.I32_rotr(bj&d, h) | base.I32_rotr(bj, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
		bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bm = base.I32_rotr(bl&d, h) | base.I32_rotr(bl, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm
		bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
		bo = base.I32_rotr(bn&d, h) | base.I32_rotr(bn, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
		bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
		bq = base.I32_rotr(bp&d, h) | base.I32_rotr(bp, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
		br = *(*int32)(unsafe.Add(a, uint32(c)+48))
		bs = base.I32_rotr(br&d, h) | base.I32_rotr(br, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
		bu = base.I32_rotr(bt&d, h) | base.I32_rotr(bt, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
		bw = base.I32_rotr(bv&d, h) | base.I32_rotr(bv, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c)+60))
		by = base.I32_rotr(bx&d, h) | base.I32_rotr(bx, i)&d
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
		j = 26
		k = 21
		l = 7
		bz = base.I32_rotl(u, j) ^ base.I32_rotl(u, k) ^ base.I32_rotl(u, l) + aN + ((aw^aC)&u ^ aC) + a7 + 1116352408
		n = 30
		o = 19
		p = 10
		z = bz + ((at^aD)&r ^ at&aD + (base.I32_rotl(r, n) ^ base.I32_rotl(r, o) ^ base.I32_rotl(r, p)))
		W = bz + aO
		bA = aC + (W&(u^aw) ^ aw) + (base.I32_rotl(W, j) ^ base.I32_rotl(W, k) ^ base.I32_rotl(W, l)) + a8 + 1899447441
		A = base.I32_rotl(z, n) ^ base.I32_rotl(z, o) ^ base.I32_rotl(z, p) + (z&(r^at) ^ r&at) + bA
		X = bA + aD
		bB = a9 + aw + (X&(W^u) ^ u) + (base.I32_rotl(X, j) ^ base.I32_rotl(X, k) ^ base.I32_rotl(X, l)) - 1245643825
		B = base.I32_rotl(A, n) ^ base.I32_rotl(A, o) ^ base.I32_rotl(A, p) + (A&(z^r) ^ z&r) + bB
		Y = bB + at
		bC = ba + u + (Y&(W^X) ^ W) + (base.I32_rotl(Y, j) ^ base.I32_rotl(Y, k) ^ base.I32_rotl(Y, l)) - 373957723
		C = base.I32_rotl(B, n) ^ base.I32_rotl(B, o) ^ base.I32_rotl(B, p) + (B&(z^A) ^ z&A) + bC
		Z = r + bC
		bD = W + bc + (Z&(Y^X) ^ X) + (base.I32_rotl(Z, j) ^ base.I32_rotl(Z, k) ^ base.I32_rotl(Z, l)) + 961987163
		D = base.I32_rotl(C, n) ^ base.I32_rotl(C, o) ^ base.I32_rotl(C, p) + (C&(A^B) ^ A&B) + bD
		aa = z + bD
		bE = X + be + (aa&(Y^Z) ^ Y) + (base.I32_rotl(aa, j) ^ base.I32_rotl(aa, k) ^ base.I32_rotl(aa, l)) + 1508970993
		E = base.I32_rotl(D, n) ^ base.I32_rotl(D, o) ^ base.I32_rotl(D, p) + (D&(C^B) ^ C&B) + bE
		ab = A + bE
		bF = Y + bg + (ab&(aa^Z) ^ Z) + (base.I32_rotl(ab, j) ^ base.I32_rotl(ab, k) ^ base.I32_rotl(ab, l)) - 1841331548
		F = base.I32_rotl(E, n) ^ base.I32_rotl(E, o) ^ base.I32_rotl(E, p) + (E&(D^C) ^ D&C) + bF
		ac = bF + B
		bG = Z + bi + (ac&(ab^aa) ^ aa) + (base.I32_rotl(ac, j) ^ base.I32_rotl(ac, k) ^ base.I32_rotl(ac, l)) - 1424204075
		G = base.I32_rotl(F, n) ^ base.I32_rotl(F, o) ^ base.I32_rotl(F, p) + (F&(D^E) ^ D&E) + bG
		ad = bG + C
		bH = aa + bk + (ad&(ab^ac) ^ ab) + (base.I32_rotl(ad, j) ^ base.I32_rotl(ad, k) ^ base.I32_rotl(ad, l)) - 670586216
		H = base.I32_rotl(G, n) ^ base.I32_rotl(G, o) ^ base.I32_rotl(G, p) + (G&(E^F) ^ E&F) + bH
		ae = D + bH
		bI = ab + bm + (ae&(ac^ad) ^ ac) + (base.I32_rotl(ae, j) ^ base.I32_rotl(ae, k) ^ base.I32_rotl(ae, l)) + 310598401
		I = base.I32_rotl(H, n) ^ base.I32_rotl(H, o) ^ base.I32_rotl(H, p) + (H&(F^G) ^ F&G) + bI
		af = bI + E
		bJ = ac + bo + (af&(ad^ae) ^ ad) + (base.I32_rotl(af, j) ^ base.I32_rotl(af, k) ^ base.I32_rotl(af, l)) + 607225278
		J = base.I32_rotl(I, n) ^ base.I32_rotl(I, o) ^ base.I32_rotl(I, p) + (I&(H^G) ^ H&G) + bJ
		ag = bJ + F
		bK = ad + bq + (ag&(af^ae) ^ ae) + (base.I32_rotl(ag, j) ^ base.I32_rotl(ag, k) ^ base.I32_rotl(ag, l)) + 1426881987
		K = base.I32_rotl(J, n) ^ base.I32_rotl(J, o) ^ base.I32_rotl(J, p) + (J&(I^H) ^ I&H) + bK
		ah = bK + G
		bL = ae + bs + (ah&(af^ag) ^ af) + (base.I32_rotl(ah, j) ^ base.I32_rotl(ah, k) ^ base.I32_rotl(ah, l)) + 1925078388
		L = base.I32_rotl(K, n) ^ base.I32_rotl(K, o) ^ base.I32_rotl(K, p) + (K&(I^J) ^ I&J) + bL
		ai = bL + H
		bM = af + bu + (ai&(ag^ah) ^ ag) + (base.I32_rotl(ai, j) ^ base.I32_rotl(ai, k) ^ base.I32_rotl(ai, l)) - 2132889090
		au = base.I32_rotl(L, n) ^ base.I32_rotl(L, o) ^ base.I32_rotl(L, p) + (L&(K^J) ^ K&J) + bM
		ax = I + bM
		bN = ag + bw + (ax&(ai^ah) ^ ah) + (base.I32_rotl(ax, j) ^ base.I32_rotl(ax, k) ^ base.I32_rotl(ax, l)) - 1680079193
		aE = base.I32_rotl(au, n) ^ base.I32_rotl(au, o) ^ base.I32_rotl(au, p) + (au&(K^L) ^ K&L) + bN
		aF = J + bN
		bO = ah + by + (aF&(ai^ax) ^ ai) + (base.I32_rotl(aF, j) ^ base.I32_rotl(aF, k) ^ base.I32_rotl(aF, l)) - 1046744716
		ay = aE
		aG = aF
		bP = L
		v = base.I32_rotl(aE, n) ^ base.I32_rotl(aE, o) ^ base.I32_rotl(aE, p) + (aE&(L^au) ^ L&au) + bO
		bQ = ai
		N = K + bO
		aI = ax
		aJ = au
		w = 10904608
		f = aH
		for {
			V--
			if V < 0 {
				V = base.StepsOut(m, V)
			}
			aP = 9
			g = 2
			cL = *(*int32)(unsafe.Add(a, uint32(b+(f+aP)&aP<<(uint(g)%32))))
			bR = 1
			bS = b + (f+bR)&aP<<(uint(g)%32)
			aK = *(*int32)(unsafe.Add(a, uint32(bS)))
			e = 10
			cM = *(*int32)(unsafe.Add(a, uint32(b+(f+e)&e<<(uint(g)%32))))
			aQ = 8
			bT = f & aQ
			q = b + bT<<(uint(g)%32)
			aR = *(*int32)(unsafe.Add(a, uint32(q)+8))
			aj = 25
			s = 14
			O = 3
			x = 15
			aL = *(*int32)(unsafe.Add(a, uint32(b+(f-bR)&x<<(uint(g)%32))))
			t = 13
			bU = aK + cM + (base.I32_rotl(aR, aj) ^ base.I32_rotl(aR, s) ^ int32(uint32(aR)>>(uint(O)%32))) + (base.I32_rotl(aL, x) ^ base.I32_rotl(aL, t) ^ int32(uint32(aL)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bS))) = bU
			bV = b + (f+g)&e<<(uint(g)%32)
			cN = *(*int32)(unsafe.Add(a, uint32(bV)))
			aS = 11
			cO = *(*int32)(unsafe.Add(a, uint32(b+(f+aS)&aS<<(uint(g)%32))))
			cP = *(*int32)(unsafe.Add(a, uint32(q)))
			aM = *(*int32)(unsafe.Add(a, uint32(b+(f+s)&s<<(uint(g)%32))))
			az = cP + (cL + (base.I32_rotl(aK, aj) ^ base.I32_rotl(aK, s) ^ int32(uint32(aK)>>(uint(O)%32)))) + (base.I32_rotl(aM, x) ^ base.I32_rotl(aM, t) ^ int32(uint32(aM)>>(uint(e)%32)))
			aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
			bW = cN + (cO + (base.I32_rotl(az, x) ^ base.I32_rotl(az, t) ^ int32(uint32(az)>>(uint(e)%32)))) + (base.I32_rotl(aT, aj) ^ base.I32_rotl(aT, s) ^ int32(uint32(aT)>>(uint(O)%32)))
			*(*int32)(unsafe.Add(a, uint32(bV))) = bW
			bX = b + (f+O)&aS<<(uint(g)%32)
			cQ = *(*int32)(unsafe.Add(a, uint32(bX)))
			aU = 12
			cR = *(*int32)(unsafe.Add(a, uint32(b+(f+aU)&aU<<(uint(g)%32))))
			aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
			aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
			bY = cQ + (cR + (base.I32_rotl(aV, aj) ^ base.I32_rotl(aV, s) ^ int32(uint32(aV)>>(uint(O)%32)))) + (base.I32_rotl(aW, x) ^ base.I32_rotl(aW, t) ^ int32(uint32(aW)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bX))) = bY
			*(*int32)(unsafe.Add(a, uint32(q))) = az
			bZ = b + (f+4)&aU<<(uint(g)%32)
			cS = *(*int32)(unsafe.Add(a, uint32(bZ)))
			cT = *(*int32)(unsafe.Add(a, uint32(b+(f+t)&t<<(uint(g)%32))))
			aX = *(*int32)(unsafe.Add(a, uint32(q)+20))
			aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
			b0 = cS + (cT + (base.I32_rotl(aX, aj) ^ base.I32_rotl(aX, s) ^ int32(uint32(aX)>>(uint(O)%32)))) + (base.I32_rotl(aY, x) ^ base.I32_rotl(aY, t) ^ int32(uint32(aY)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
			b1 = b + (f+5)&t<<(uint(g)%32)
			cU = *(*int32)(unsafe.Add(a, uint32(b1)))
			aZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
			a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
			b2 = aM + cU + (base.I32_rotl(aZ, aj) ^ base.I32_rotl(aZ, s) ^ int32(uint32(aZ)>>(uint(O)%32))) + (base.I32_rotl(a0, x) ^ base.I32_rotl(a0, t) ^ int32(uint32(a0)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b1))) = b2
			b3 = b + (f+6)&s<<(uint(g)%32)
			cV = *(*int32)(unsafe.Add(a, uint32(b3)))
			a1 = *(*int32)(unsafe.Add(a, uint32(q)+28))
			a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
			b4 = aL + cV + (base.I32_rotl(a1, aj) ^ base.I32_rotl(a1, s) ^ int32(uint32(a1)>>(uint(O)%32))) + (base.I32_rotl(a2, x) ^ base.I32_rotl(a2, t) ^ int32(uint32(a2)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b3))) = b4
			P = 7
			b5 = b + (f+P)&x<<(uint(g)%32)
			cW = *(*int32)(unsafe.Add(a, uint32(b5)))
			a3 = *(*int32)(unsafe.Add(a, uint32(b+(bT^aQ)<<(uint(g)%32))))
			a4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
			b6 = cW + az + (base.I32_rotl(a3, aj) ^ base.I32_rotl(a3, s) ^ int32(uint32(a3)>>(uint(O)%32))) + (base.I32_rotl(a4, x) ^ base.I32_rotl(a4, t) ^ int32(uint32(a4)>>(uint(e)%32)))
			*(*int32)(unsafe.Add(a, uint32(b5))) = b6
			cX = *(*int32)(unsafe.Add(a, uint32(w - -64)))
			ak = 26
			al = 21
			b7 = cX + (bQ + (base.I32_rotl(N, ak) ^ base.I32_rotl(N, al) ^ base.I32_rotl(N, P)) + ((aG^aI)&N ^ aI)) + az
			am = 30
			an = 19
			Q = b7 + (base.I32_rotl(v, am) ^ base.I32_rotl(v, an) ^ base.I32_rotl(v, e) + (v&(ay^aJ) ^ ay&aJ))
			cY = *(*int32)(unsafe.Add(a, uint32(w+68)))
			ao = b7 + bP
			b8 = cY + aI + (ao&(aG^N) ^ aG) + (base.I32_rotl(ao, ak) ^ base.I32_rotl(ao, al) ^ base.I32_rotl(ao, P)) + bU
			R = base.I32_rotl(Q, am) ^ base.I32_rotl(Q, an) ^ base.I32_rotl(Q, e) + (Q&(ay^v) ^ ay&v) + b8
			cZ = *(*int32)(unsafe.Add(a, uint32(w+72)))
			ap = b8 + aJ
			b9 = cZ + aG + bW + (ap&(ao^N) ^ N) + (base.I32_rotl(ap, ak) ^ base.I32_rotl(ap, al) ^ base.I32_rotl(ap, P))
			S = base.I32_rotl(R, am) ^ base.I32_rotl(R, an) ^ base.I32_rotl(R, e) + (R&(v^Q) ^ v&Q) + b9
			c0 = *(*int32)(unsafe.Add(a, uint32(w+76)))
			aq = ay + b9
			ca = c0 + N + bY + (aq&(ao^ap) ^ ao) + (base.I32_rotl(aq, ak) ^ base.I32_rotl(aq, al) ^ base.I32_rotl(aq, P))
			T = base.I32_rotl(S, am) ^ base.I32_rotl(S, an) ^ base.I32_rotl(S, e) + (S&(Q^R) ^ Q&R) + ca
			c1 = *(*int32)(unsafe.Add(a, uint32(w+80)))
			ar = v + ca
			cb = c1 + ao + b0 + (ar&(aq^ap) ^ ap) + (base.I32_rotl(ar, ak) ^ base.I32_rotl(ar, al) ^ base.I32_rotl(ar, P))
			y = base.I32_rotl(T, am) ^ base.I32_rotl(T, an) ^ base.I32_rotl(T, e) + (T&(S^R) ^ S&R) + cb
			c2 = *(*int32)(unsafe.Add(a, uint32(w+84)))
			U = Q + cb
			cc = c2 + ap + b2 + (U&(aq^ar) ^ aq) + (base.I32_rotl(U, ak) ^ base.I32_rotl(U, al) ^ base.I32_rotl(U, P))
			as = base.I32_rotl(y, am) ^ base.I32_rotl(y, an) ^ base.I32_rotl(y, e) + (y&(T^S) ^ T&S) + cc
			c3 = *(*int32)(unsafe.Add(a, uint32(w+88)))
			av = cc + R
			cd = c3 + aq + b4 + (av&(ar^U) ^ ar) + (base.I32_rotl(av, ak) ^ base.I32_rotl(av, al) ^ base.I32_rotl(av, P))
			aA = base.I32_rotl(as, am) ^ base.I32_rotl(as, an) ^ base.I32_rotl(as, e) + (as&(T^y) ^ T&y) + cd
			c4 = *(*int32)(unsafe.Add(a, uint32(w+92)))
			aB = S + cd
			ce = c4 + ar + b6 + (aB&(U^av) ^ U) + (base.I32_rotl(aB, ak) ^ base.I32_rotl(aB, al) ^ base.I32_rotl(aB, P))
			cf = base.I32_rotl(aA, am) ^ base.I32_rotl(aA, an) ^ base.I32_rotl(aA, e) + (aA&(y^as) ^ y&as) + ce
			cg = T + ce
			if uint32(f) < 56 {
				ay = aA
				aG = aB
				bP = y
				v = cf
				bQ = U
				N = cg
				aI = av
				aJ = as
				w = w + 32
				f = f + aQ
				continue
			}
			break
			break
		}
		ch = U + aN
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ch
		ci = av + aC
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ci
		cj = aB + aw
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cj
		ck = cg + u
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
		cl = y + aO
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl
		cm = as + aD
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cm
		cn = aA + at
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cn
		co = cf + r
		*(*int32)(unsafe.Add(a, uint32(l0))) = co
		cp = a5 - 1
		if cp != 0 {
			c = c - -64
			a5 = cp
			r = co
			u = ck
			at = cn
			aw = cj
			aC = ci
			aD = cm
			aN = ch
			aO = cl
			continue
		}
		break
		break
	}
	m.StepsLeft = V
	return
}
func Fn12350(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cy, aT, X, aU, cz, cA, aV, aW, cB, H, Y, aX, aY, aZ, cC int32
	var a0, cD, a1, Z, a2, cE, cF, cG, a3, g, cH, a4, a5, a6, aa, a7 int32
	var a8, a9, cI, cJ, cK, ab, ba, cL, bb, cM, cN, cO, cP, cQ, n, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var bc, c8, c9, da, db, I, bd, y, ac, ad, dc, dd, be, J, K, bf int32
	var ae, de, df, af, dg, dh, bg, bh, ag, ah, di, dj, bi, ai, aj, bj int32
	var bk, bl, bm, dk, dl, ak, dm, dn, al, do, dp, z, s, t, dq, dr int32
	var ds, dt, du, bn, dv, bo, dw, dx, dy, dz, d, am, an, bp, bq, dA int32
	var ao, dB, L, dC, br, dD, dE, dF, N, ap, O, A, q, dG, bs, dH int32
	var bt, P, dI, bu, dJ, o, dK, dL, dM, dN, u, bv, aq, bw, dO, bx int32
	var dP, dQ, ar, dR, dS, dT, dU, dV, dW, by, dX, dY, dZ, bz, d0, d1 int32
	var d2, B, bA, d3, bB, as, d4, at, bC, bD, d5, au, d6, av, d7, d8 int32
	var d9, Q, aw, bE, bF, ea, ax, eb, ay, ec, ed, ee, R, ef, h, eg int32
	var bG, bH, az, eh, bI, bJ, bK, e, ei, bL, ej, bM, k, ek, el, bN int32
	var em, aA, en, eo, ep, eq, bO, er, es, et, aB, eu, ev, bP, bQ, ew int32
	var bR, ex, ey, ez, bS, eA, eB, eC, aC, eD, eE, r, aD, aE, v, eF int32
	var eG, bT, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, S, i, bU int32
	var T, aF, bV, eS, aG, eT, eU, eV, U, eW, eX, eY, C, eZ, e0, e1 int32
	var D, bW, e2, e3, e4, e5, E, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, bX, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, bY, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bZ, fV, fW, b0 int32
	var fX, fY, fZ, aH, b1, b2, f0, f1, b3, f2, f3, aI, f4, f5, f6, b4 int32
	var f7, b5, f8, f9, b6, ga, b7, b8, aJ, b9, gb, ca, gc, gd, ge, aK int32
	var cb, cc, gf, gg, aL, aM, V, aN, aO, f, cd, gh, ce, cf, cg, gi int32
	var gj, ch, F, gk, gl, gm, gn, ci, gp, cj, gq, gr, w, gs, gt, gu int32
	var ck, gv, cl, cm, l, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, aP, cn, gR, gS, gT, gU int32
	var co, G, aQ, cp, p, j, gV, cq, cr, gW, gX, cs, gY, gZ, g0, g1 int32
	var ct, g2, cu, g3, cv, aR int32
	var g4, g5, g6, cw, x, W, cx, g7, g8, aS, g9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cz, c2, c4, do, dw, ex, eA, eM, eO, fh, fj, fo, fu, fw, fA, fN
	_, _, _, _, _ = fP, fX, gc, gH, gJ
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if cy != 0 {
		goto R
	}
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aT != 0 {
		goto T
	}
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < aW {
		goto V
	}
W:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn12234(m, cE, cF)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a3 != 0 {
		goto X
	}
Y:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if c8 != 0 {
		goto Z
	}
aa:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if db&32 == 0 {
		p = l0
		j = c
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if I == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if y <= 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if I&1 == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = dd
s:
	if uint32(y) < 3 {
		goto c
	}
	be = 2
	if y != 3 {
		goto ab
	}
	ag = be
ac:
	if int32(uint32(I)>>(uint(ag)%32))&1 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ac+ag<<4)+4))
	if ah == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = dj
c:
	bi = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ai == bi {
		al = bi
		goto t
	}
	aj = ai & 255
	bj = 0
	if base.B2i32(18 < uint32(aj))|base.B2i32(int32(1)<<(uint(aj)%32)&272000 == bj) == bj {
		goto ad
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if dn != 3 {
		goto ae
	}
	al = 0
t:
	g4 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if base.B2i32(g4 == 0) == 0 {
		goto af
	}
ag:
	z = al
	s = 1
	t = 0
g:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if 0 < dq {
		goto ah
	}
ai:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if ds == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+216))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if dt != base.B2i32(du&16 == 0) {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bn != 0 {
		goto aj
	}
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = *(*int64)(unsafe.Add(a, uint32(bo)+520))
	g6 = *(*int64)(unsafe.Add(a, uint32(bo)+528))
	if g5 != 0-g6 {
		goto al
	}
	cw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(cw&8589934592 == 0) == 0 {
		goto am
	}
	dz = m.G0
	d = dz - 112
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 0
	an = am
	bp = -1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = bp + 1
	dA = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if dA <= bq {
		goto ao
	}
	ao = 0
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	L = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	if L == ao {
		N = ao
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	br = *(*int32)(unsafe.Add(a, uint32(dC)+60))
	if br == 0 {
		N = ao
		goto u
	}
	m.StepsLeft = b - 1
	dD = m.T0[br].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12578(m, l0, L)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	N = dD
u:
	if N == 0 {
		an = an + 4
		bp = bq
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = am
	f = N
b:
	m.G0 = d + 112
	switch f {
	case 0:
		goto ap
	default:
	case 5:
		goto aq
	}
	if base.B2i32(f == 3082)|base.B2i32(f&251 != 10) != 0 {
		F = f
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+68))
	if cf != 0 {
		goto ar
	}
	ch = 0
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ch
	F = f
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	m.StepsLeft = b - 1
	Fn12344(m, c, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
k:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = ci
	if s == ci {
		w = t
		goto d
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gp&4 != 0 {
		aP = l0
		cn = c
		goto v
	}
	p = l0
	j = c
f:
	gV = *(*int32)(unsafe.Add(a, uint32(j)+208))
	cq = gV - 1
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(p)+153)))
	if cr&16 != 0 {
		goto at
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)+216))
	*(*int32)(unsafe.Add(a, uint32(j)+216)) = gW - 1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+153)))
	cs = gX
au:
	if cs&32 != 0 {
		goto av
	}
aw:
	gZ = 3
	*(*uint8)(unsafe.Add(a, uint32(p)+151)) = uint8(gZ)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if g0 != 0 {
		goto ax
	}
ay:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+95)))
	ct = 0
	if base.B2i32(g1 == ct)|cq == ct {
		goto az
	}
aA:
	cu = 5
	g3 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if g3 == cu {
		goto aB
	}
	cv = 0
aC:
	aR = cv
w:
	m.StepsLeft = b
	return aR
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 7
	goto S
T:
	X = aT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aU != 0 {
		X = aU
		goto aD
	}
	m.StepsLeft = b - 1
	cz = Fn12573(m, X)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA == 0 {
		aV = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = aV
		*(*int32)(unsafe.Add(a, uint32(l0)+208)) = aV
		goto U
	}
a:
	m.StepsLeft = b
	return 0
V:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	H = 0
	Y = cB
	aX = aW
	aY = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H+Y)))
	if aZ != 0 {
		goto aF
	}
	a1 = Y
	Z = aX
aG:
	a2 = aY + 1
	if a2 < Z {
		H = H + 4
		Y = a1
		aX = Z
		aY = a2
		goto aE
	}
	goto W
aF:
	m.StepsLeft = b - 1
	Fn12574(m, l0, aZ)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(a0+H))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = a0
	Z = cD
	goto aG
X:
	g = a3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = cH
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	a5 = g + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if 0 < a6 {
		goto aI
	}
	bb = a4
aJ:
	m.StepsLeft = b - 1
	Fn12234(m, a5, bb)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.StepsLeft = b - 1
	Fn12575(m, cO, g+40, -1, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if n == 0 {
		goto x
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+364))
	if uint32(cR) <= uint32(g) {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(cS) <= uint32(g) {
		goto aK
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+360))
	if uint32(g) < uint32(cU) {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = g
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bc != 0 {
		g = bc
		goto aH
	}
	goto Y
aI:
	aa = a5 + a4*40
	a7 = a6
	a8 = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a9 != 0 {
		goto aM
	}
	ab = a7
aN:
	ba = a8 + 1
	if ba < ab {
		aa = aa + 4
		a7 = ab
		a8 = ba
		goto aL
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+60))
	bb = cL
	goto aJ
aM:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12574(m, cI, a9)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ab = cK
	goto aN
x:
	cY = *(*int32)(unsafe.Add(a, _consts[18]))
	if cY != 0 {
		goto aO
	}
aP:
	c6 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto l
y:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+536))
	if cW == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn12231(m, n, g)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto l
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	*(*int32)(unsafe.Add(a, uint32(n)+352)) = g
	goto l
aO:
	cZ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c0 = m.T0[cZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = 57636660
	c3 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = c3 - c0
	c4 = 57636696
	c5 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = c5 - 1
	goto aP
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12575(m, c9, l0+232, -1, 0)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto aa
ab:
	J = ac + 52
	K = be
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(uint32(I) >> (uint(K) % 32))
	if bf&1 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if ae == 0 {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = df
z:
	if bf&2 == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if af == 0 {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dh
A:
	bg = 2
	bh = K + bg
	if K-bg != y&2147483646-4 {
		J = J + 32
		K = bh
		goto aQ
	}
	if y&1 == 0 {
		goto c
	}
	ag = bh
	goto ac
ae:
	z = 0
	s = 1
	t = 0
	goto g
ad:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if bk&16 != 0 {
		goto aR
	}
	bm = ai & 255
	if base.B2i32(18 < uint32(bm))|base.B2i32(int32(1)<<(uint(bm)%32)&270464 == 0) != 0 {
		goto B
	}
aS:
	if bk&8 != 0 {
		z = 1
		s = 0
		t = 2
		goto g
	}
B:
	m.StepsLeft = b - 1
	Fn12344(m, c, 516)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12345(m, c)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(ak)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dm == 0 {
		al = ak
		goto t
	}
	z = 1
	s = ak
	t = 0
	goto g
aR:
	bl = 1
	switch aj - 7 {
	case 0, 6:
		goto aS
	default:
		goto B
	case 2, 11:
		z = bl
		s = bl
		t = 0
		goto g
	}
af:
	m.StepsLeft = b - 1
	do = Fn12576(m, l0)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ag
C:
	*(*int64)(unsafe.Add(a, uint32(aQ)+40)) = 0
	p = aQ
	j = cp
	goto f
D:
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = aS
	g9 = *(*int64)(unsafe.Add(a, uint32(G)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = g9 + aS
	aQ = co
	cp = G
	goto C
aT:
	m.StepsLeft = b - 1
	Fn12344(m, c, 516)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12345(m, c)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(gT)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gU&4 == 0 {
		p = l0
		j = c
		goto f
	}
	co = l0
	G = c
	aS = 0
	goto D
aU:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aQ = l0
	cp = c
	goto C
v:
	g8 = *(*int64)(unsafe.Add(a, uint32(aP)+40))
	co = aP
	G = cn
	aS = g8
	goto D
d:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+516))
	if gt == 0 {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gu == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	ck = Fn12577(m, l0, w)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cl&255 != 19 {
		goto aV
	}
	cm = 0
aW:
	if cm == 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn12344(m, c, 516)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12345(m, c)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(gP)
m:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gQ&4 == 0 {
		p = l0
		j = c
		goto f
	}
	if w == 2 {
		goto aU
	}
	aP = l0
	cn = c
	goto v
j:
	if s == 0 {
		w = t
		goto d
	}
	cj = 1
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if gq == 0 {
		w = cj
		goto d
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	switch gr - 2 {
	case 0:
		goto aZ
	case 1:
		w = cj
		goto d
	default:
		goto aT
	}
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if dr == 0 {
		goto j
	}
	goto ai
a0:
	if bn != 17 {
		goto E
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if gm < 2 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto k
aj:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if z|base.B2i32(dv != 3) != 0 {
		goto a0
	}
	goto ak
ap:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = cx
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cx
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g7 & -524289
	gl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gl & -2
	goto k
al:
	m.StepsLeft = b - 1
	dw = Fn12576(m, l0)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if dy&16 == 0 {
		F = 787
		goto h
	}
	aR = 1
	goto w
am:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cw & -8589934593
	F = 11
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = am
	ap = 0
	O = ap
	A = ap
	q = ap
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O < dG {
		goto a2
	}
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if by == 0 {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	dY = m.T0[by].(func(*base.Module, int32) int32)(m, dX)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto n
	}
	f = 531
	goto b
a3:
	f = V
	goto b
o:
	if V == 0 {
		O = O + 1
		A = aN
		q = aO
		goto a1
	}
	goto a3
p:
	V = 0
	aN = aL
	aO = aM
	goto o
a2:
	bs = 0
	dH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = dH + O<<4
	P = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if P == bs {
		aL = A
		aM = q
		goto p
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if dI != 2 {
		V = bs
		aN = A
		aO = q
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = dJ
	o = *(*int32)(unsafe.Add(a, uint32(bu)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if dK == 1 {
		u = q
		goto q
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if int32(1)<<(uint(dL)%32)&52 != 0 {
		u = q
		goto q
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if dM != 0 {
		u = q
		goto q
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	u = q + base.B2i32(dN == 0)
q:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if bv != 0 {
		f = bv
		goto b
	}
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if base.B2i32(4 <= uint32(bw))&base.B2i32(bw != 5) != 0 {
		aL = aq
		aM = u
		goto p
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if dO == 0 {
		goto a5
	}
a6:
	dS = 4
	*(*uint8)(unsafe.Add(a, uint32(o)+18)) = uint8(dS)
	aL = aq
	aM = u
	goto p
a7:
	f = 5
	goto b
a8:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+196))
	dU = *(*int32)(unsafe.Add(a, uint32(o)+192))
	m.StepsLeft = b - 1
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, dT)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto a4
	}
	goto a7
a5:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+64))
	dP = *(*int32)(unsafe.Add(a, uint32(bx)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+28))
	m.StepsLeft = b - 1
	ar = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bx, 4)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if ar == 5 {
		goto a8
	}
	if ar != 0 {
		V = ar
		aN = aq
		aO = u
		goto o
	}
	goto a6
n:
	bz = 11116952
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d2)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+15)))
	if bA != 0 {
		as = bz
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d3 == 57385276 {
		as = bz
		goto F
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if bB == 0 {
		goto G
	}
	as = bB
F:
	m.StepsLeft = b - 1
	d4 = Fn24556(m, as)
	a = m.M
	b = m.StepsLeft
	if d4&1073741823 == 0 {
		goto G
	}
	if 1 < q {
		goto a9
	}
G:
	if A == 0 {
		goto H
	}
	at = 4
	bC = -1
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = bC + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d5 <= bD {
		goto H
	}
	au = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d6+at)))
	if av == au {
		Q = au
		goto I
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if uint32(d7) < 2 {
		Q = au
		goto I
	}
	m.StepsLeft = b - 1
	d8 = Fn12324(m, av, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Q = d8
I:
	if Q == 0 {
		at = at + 16
		bC = bD
		goto ba
	}
	f = Q
	goto b
a9:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA == 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	az = 11116952
bd:
	m.StepsLeft = b - 1
	eh = Fn24556(m, az)
	a = m.M
	b = m.StepsLeft
	bI = az
	bJ = eh & 1073741823
be:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bK
	m.StepsLeft = b - 1
	e = Fn12414(m, c, 8806625, d+80)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if e == 0 {
		goto bf
	}
	bL = d + 100
	m.StepsLeft = b - 1
	Fn12258(m, 4, bL)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = int32(uint32(bM) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bM & 255
	k = e + 4
	m.StepsLeft = b - 1
	ek = Fn12257(m, 13, k+bJ, 8826453, d - -64)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bN = d + 104
	em = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aA = m.T0[em].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, bN)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if aA != 0 {
		r = aA
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eo == 0 {
		r = aA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	m.StepsLeft = b - 1
	Fn12226(m, 13, 8524638, d+48)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12258(m, 4, bL)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = int32(uint32(bO) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bO & 255
	m.StepsLeft = b - 1
	er = Fn12257(m, 13, ek, 8826453, d+32)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aB = m.T0[et].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, bN)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if aB != 0 {
		r = aB
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ev == 0 {
		r = aB
		goto e
	}
	bP = 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = bP + 1
	if 101 <= uint32(bQ) {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn12258(m, 4, d+100)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32(bS) >> 8)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bS & 255
	m.StepsLeft = b - 1
	eA = Fn12257(m, 13, er, 8826453, d+16)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	aC = m.T0[eC].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 0, d+104)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if aC != 0 {
		r = aC
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if eE != 0 {
		bP = bQ
		goto bg
	}
	r = aC
e:
	if r != 0 {
		E = r
		goto J
	}
K:
	aD = d + 108
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	v = Fn12237(m, base.I64_extend_i32_s(aE))
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if v == 0 {
		goto bi
	}
	if aE != 0 {
		goto bj
	}
bk:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	bT = m.T0[eG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, v, 16406, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if bT == 0 {
		goto bl
	}
	eI = *(*int32)(unsafe.Add(a, _consts[18]))
	if eI != 0 {
		goto bm
	}
bn:
	eQ = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	S = bT
L:
	if S != 0 {
		E = S
		goto J
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < bU {
		goto bo
	}
bp:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+48))
	m.StepsLeft = b - 1
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4&1024 == 0 {
		goto bq
	}
br:
	aH = 4
	b1 = -1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = b1 + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f0 <= b2 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f1+aH)))
	if b3 != 0 {
		goto bu
	}
	aI = 0
bv:
	if aI == 0 {
		aH = aH + 16
		b1 = b2
		goto bs
	}
	m.StepsLeft = b - 1
	Fn12579(m, i)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12253(m, c, e)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f = aI
	goto b
H:
	aw = 4
	bE = -1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = bE + 1
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bF < ea {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn12460(m, c, 64)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	f = 0
	goto b
bx:
	ax = 0
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(eb+aw)))
	if ay == ax {
		R = ax
		goto M
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if ec == 0 {
		R = ax
		goto M
	}
	m.StepsLeft = b - 1
	ed = Fn12323(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	R = ed
M:
	if R == 0 {
		aw = aw + 16
		bE = bF
		goto bw
	}
	f = R
	goto b
by:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+184))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH
	if bG != 0 {
		az = bG
		goto bd
	}
	bI = 0
	bJ = bH
	goto be
bb:
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if eg != 57385276 {
		goto by
	}
	goto bc
bf:
	f = 7
	goto b
bq:
	fT = *(*int32)(unsafe.Add(a, uint32(i)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+20))
	m.StepsLeft = b - 1
	bZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, i, 2)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if bZ == 0 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn12579(m, i)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b0 != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	Fn12253(m, c, e)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f = bZ
	goto b
bB:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if bX != 0 {
		goto bC
	}
bD:
	fq = *(*int32)(unsafe.Add(a, _consts[18]))
	if fq != 0 {
		goto bE
	}
bF:
	fy = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[fy].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bY != 0 {
		goto bG
	}
bH:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(fC) <= uint32(e) {
		goto N
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(fD) <= uint32(e) {
		goto bI
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(fF) {
		goto N
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
	f = C
	goto b
J:
	if c == 0 {
		goto O
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(e6) <= uint32(e) {
		goto P
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(e7) <= uint32(e) {
		goto bJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(e) < uint32(e9) {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = e
	f = E
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	Fn12226(m, 13, 8523960, d)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bR == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	ex = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto K
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	S = 7
	goto L
bj:
	base.MemoryFill(m, v, int32(0), aE)
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	S = 0
	goto L
bm:
	eJ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 57636660
	eN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eN - eK
	eO = 57636696
	eP = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = eP - 1
	goto bn
bo:
	T = bU
	aF = 4
	bV = 0
	x = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(eS+aF)))
	if aG == 0 {
		D = T
		W = x
		goto r
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if eT != 2 {
		D = T
		W = x
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	U = *(*int32)(unsafe.Add(a, uint32(eV)+188))
	if U == 0 {
		D = T
		W = x
		goto r
	}
	m.StepsLeft = b - 1
	eW = Fn24556(m, U)
	a = m.M
	b = m.StepsLeft
	eX = *(*int32)(unsafe.Add(a, uint32(i)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	m.StepsLeft = b - 1
	C = m.T0[eY].(func(*base.Module, int32, int32, int32, int64) int32)(m, i, U, eW&1073741823+1, x)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if C != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	e0 = Fn24556(m, U)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = e1
	W = x + base.I64_extend_i32_u(e0&1073741823+1)
r:
	bW = bV + 1
	if bW < D {
		T = D
		aF = aF + 16
		bV = bW
		x = W
		goto bK
	}
	goto bp
O:
	fd = *(*int32)(unsafe.Add(a, _consts[18]))
	if fd != 0 {
		goto bL
	}
bM:
	fl = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[fl].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	f = E
	goto b
P:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if fb == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn12231(m, c, e)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	f = E
	goto b
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	f = E
	goto b
bL:
	fe = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 57636660
	fi = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fi - ff
	fj = 57636696
	fk = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = fk - 1
	goto bM
bC:
	fn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = b - 1
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto bD
bE:
	fr = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	fs = m.T0[fr].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = 57636660
	fv = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fv - fs
	fw = 57636696
	fx = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = fx - 1
	goto bF
bG:
	m.StepsLeft = b - 1
	fA = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bH
N:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if fH != 0 {
		goto bN
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if fJ != 0 {
		goto bO
	}
bP:
	fR = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[fR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	f = C
	goto b
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	f = C
	goto b
bN:
	m.StepsLeft = b - 1
	Fn12231(m, c, e)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	f = C
	goto b
bO:
	fK = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = 57636660
	fO = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fO - fL
	fP = 57636696
	fQ = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = fQ - 1
	goto bP
bz:
	m.StepsLeft = b - 1
	fX = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bA
bt:
	m.StepsLeft = b - 1
	Fn12579(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b4 == 0 {
		goto bQ
	}
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, h, k, 1)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12253(m, c, e)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if b5 != 0 {
		f = b5
		goto b
	}
bR:
	b6 = *(*int32)(unsafe.Add(a, _consts[23]))
	if b6 != 0 {
		goto bS
	}
bT:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < b7 {
		goto bU
	}
bV:
	cc = *(*int32)(unsafe.Add(a, _consts[24]))
	if cc != 0 {
		goto bW
	}
bX:
	m.StepsLeft = b - 1
	Fn12460(m, c, 64)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	f = 0
	goto b
bu:
	m.StepsLeft = b - 1
	f2 = Fn12324(m, b3, k)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	aI = f2
	goto bv
bQ:
	m.StepsLeft = b - 1
	Fn12253(m, c, e)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto bT
bU:
	b8 = 0
	aJ = 4
	b9 = b7
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(gb+aJ)))
	if ca != 0 {
		goto bZ
	}
	aK = b9
b0:
	cb = b8 + 1
	if cb < aK {
		b8 = cb
		aJ = aJ + 16
		b9 = aK
		goto bY
	}
	goto bV
bZ:
	m.StepsLeft = b - 1
	gc = Fn12323(m, ca, 1)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = ge
	goto b0
bW:
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bX
aq:
	cd = 5
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if gh&16 == 0 {
		F = cd
		goto h
	}
	aR = cd
	goto w
ar:
	cg = 0
	m.StepsLeft = b - 1
	gi = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, ce, cg, cg)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ch = gi
	goto as
E:
	m.StepsLeft = b - 1
	Fn12344(m, c, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto k
aZ:
	w = 2
	goto d
aV:
	cm = cl
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l == 0 {
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(gw) <= uint32(l) {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(gx) <= uint32(l) {
		goto b1
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l) < uint32(gz) {
		goto Q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = gA
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto aY
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if gB != 0 {
		goto b2
	}
	gD = *(*int32)(unsafe.Add(a, _consts[18]))
	if gD != 0 {
		goto b3
	}
b4:
	gL = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[gL].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto i
b1:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l))) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l
	goto i
b2:
	m.StepsLeft = b - 1
	Fn12231(m, c, l)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto i
b3:
	gE = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = 57636660
	gI = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = gI - gF
	gJ = 57636696
	gK = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = gK - 1
	goto b4
at:
	cs = cr
	goto au
av:
	gY = *(*int32)(unsafe.Add(a, uint32(j)+212))
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = gY - 1
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = 7
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12447(m, j, -1, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	goto aA
aB:
	cv = cu
	goto aC
}
func Fn12990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cq, g, a4, cr, cs, ct, cu, cv, b, a5, cw, s, cx, a6, a7 int32
	var av, a8, a9, cy, k, ba, cz, cA, cB, cC, cD, cE, aw, cF, cG, cH int32
	var cI, cJ, cK, r, bb, bc, bd, cL, cM, U, cN, be, cO, cP, cQ, V int32
	var bf, ax, cR, cS, cT, cU, bg, cV, t, W, d, bh, bi, bj, j, ay int32
	var az, e, f, aA, bk, cW, bl, bm, cX, bn, bo, aB, cY, X, aC, Y int32
	var cZ, Z, c0, bp, c1, c2, c3, aa, bq, aD, c4, c5, c6, c7, br, c8 int32
	var l, bs, c9, bt, aE, da, db, dc, dd, u, de, bu, aF, df, dg, dh int32
	var di, v, bv, aG, dj, dk, dl, dm, w, bw, bx, aH, dn, do, dp, dq int32
	var x, by, dr, bz, aI, ds, dt, du, dv, y, bA, dw, ab, dx, bB, dy int32
	var dz, dA, ac, aJ, aK, dB, bC, dC, dD, dE, ad, bD, ae, dF, bE, z int32
	var h, dG, aL, dH, aM, dI, dJ, dK, af, dL, n, dM, dN, dO, dP, dQ int32
	var dR, A, bF, bG, p, ag, aN, bH, dS, bI, bJ, B, dT, dU, dV, dW int32
	var aO, aP, dX, dY, dZ, d0, C, bK, aQ, d1, d2, d3, d4, D, d5, d6 int32
	var E, d7, d8, bL, d9, ea, eb, ec, F, bM, aR, ed, bN, ee, ef, eg int32
	var ah, bO, eh, ei, ej, ek, bP, bQ, bR, bS, aS, G, ai, el, em, en int32
	var eo, bT, bU, ep, eq, er, es, H, bV, bW, bX, aj, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, o, eP, bY, q, eQ, bZ, eR, eS, eT, ak, b0, al, eU, b1 int32
	var eV, eW, eX, am, b2, an, eY, eZ, e0, b3, e1, I, b4, ao, e2, e3 int32
	var e4, b5, e5, e6, e7, e8, J, b6, ap, e9, fa, fb, b7, b8, fc, fd int32
	var fe, K, b9, ff, fg, fh, fi, ca, fj, aT, cb, fk, aq, fl, fm, fn int32
	var fo, L, aU, fp, fq, fr, fs, cc, ft, aV, fu, fv, fw, fx, N, cd int32
	var aW, fy, fz, fA, fB, O, aX, fC, fD, fE, fF, fG, ce, P, cf, cg int32
	var aY, fH, fI, fJ, fK, Q, ch, ar, fL, ci, fM, fN, fO, as, cj, aZ int32
	var fP, ck, fQ, fR, fS, at, cl, au, fT, fU, fV, fW, R, a0, fX, fY int32
	var fZ, f0, cm, f1, a1, f2, f3, f4, f5, S, cn, a2, f6, f7, f8, f9 int32
	var T, a3, ga, gb, gc, gd, ge, co int32
	var cp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = db, dg, dk, do, dt, dC, dI, dP, dY, d2, ea, ee, eq, eJ, eL, e6
	_, _, _, _, _, _, _, _ = fb, fc, fv, fz, fI, fQ, f3, f7
	i = l4 + 9
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cq < i {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a4 == 0 {
		goto n
	}
	b = a4
o:
	a5 = 0
	if base.B2i32(l1 == a5)|base.B2i32(b == a5) != 0 {
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if cw != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto p
	}
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if a7 == 0 {
		goto r
	}
	av = a6 + 12
	a8 = -1
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = a8 + 1
	cy = *(*int32)(unsafe.Add(a, uint32(av)))
	if a7 != cy {
		av = av + 16
		a8 = a9
		goto s
	}
	k = a9
t:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)+372))
	if cz == 0 {
		aw = s
		goto g
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+201)))
	if cA != 0 {
		aw = s
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a6+k<<4)))
	m.StepsLeft = c - 1
	cC = Fn12837(m, l0, 28, s, 0, cB)
	a = m.M
	c = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = cE
g:
	if k == 1 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+k<<4)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+9)))
	if cI == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = c - 1
	Fn13003(m, l0, k, cJ, 0, aw)
	a = m.M
	c = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
h:
	r = l4 + 6
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bc = l5 + 2
	if bc < bb {
		goto u
	}
	bd = bc
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bd
	m.StepsLeft = c - 1
	Fn12835(m, l0, l5, k, l1, 113)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cN <= U {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = cQ + U*20
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(V))) = 118
	ax = U
x:
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+83)))
	if cS == 0 {
		goto y
	}
z:
	t = l4 + 8
	W = l4 + 7
	d = l4 + 4
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh != 0 {
		goto A
	}
	cg = 1
B:
	if l2|base.B2i32(cg == 0) != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fH <= aY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = fK + aY*20
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(Q))) = 99
D:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fL <= ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	fO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = fO + ar*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(as))) = 17
	cj = ar
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= aZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = fS + aZ*20
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(at))) = 76
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fT <= au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au + 1
	fW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = fW + au*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(R))) = 98
	a0 = au
J:
	fX = *(*int32)(unsafe.Add(a, uint32(b)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+83)))
	if fY == 0 {
		goto K
	}
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f2 <= a1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = f5 + a1*20
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(S))) = 128
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f6 <= a2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = f9 + a2*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(T))) = 129
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < a3 {
		goto Q
	}
R:
	gc = *(*int32)(unsafe.Add(a, uint32(b)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+83)))
	if gd != 0 {
		goto S
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+104))
	co = ge + cj*20
T:
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = a3
b:
	m.StepsLeft = c
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	goto m
n:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cr == 0 {
		goto U
	}
V:
	m.StepsLeft = c - 1
	cu = Fn12417(m, l0)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	b = cu
	goto o
U:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ct = cs | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ct)
	goto V
a:
	m.StepsLeft = c
	return
p:
	m.StepsLeft = c - 1
	cx = Fn12445(m, 9014222, s, 11112804, 92)
	a = m.M
	c = m.StepsLeft
	if cx == 0 {
		goto b
	}
	goto q
r:
	k = -32768
	goto t
u:
	bd = bb
	goto v
w:
	be = 0
	m.StepsLeft = c - 1
	cO = Fn12430(m, b, 118, be, r, be)
	a = m.M
	c = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ax = cO
	goto x
y:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax < 0 {
		goto W
	}
	bg = ax
X:
	m.StepsLeft = c - 1
	Fn12420(m, b, cT+bg*20, cM, 0)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto z
W:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = cU - 1
	goto X
A:
	bi = l4 + 5
	bj = l4 + 3
	j = l4 + 2
	ay = 1
	az = l4 + ay
	e = l5 + ay
	f = bh
	aA = ay
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l2 != f {
		goto Z
	}
	bk = 0
aa:
	if bk != 0 {
		P = aA
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bl = 0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	if base.B2i32(cW&128 == bl)|base.B2i32(bm&3 != 2) == bl {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	if bm&8 == 0 {
		X = aB
		aC = bo
		Y = aB
		goto i
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	X = aB
	aC = bo
	Y = cY
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c0 <= Z {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = c3 + Z*20
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(aa))) = 118
	aD = Z
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+83)))
	if c5 == 0 {
		goto ae
	}
af:
	l = Y - 1
	bs = l + i
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c9 < bs {
		goto ag
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	da = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if da <= aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	dd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = dd + aE*20
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u))) = 113
aj:
	m.StepsLeft = c - 1
	Fn12943(m, l0, f)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+504))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if df <= aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = di + aF*20
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(v))) = 72
al:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dj <= aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = dm + aG*20
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(w))) = 72
an:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn <= aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = dq + aH*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(x))) = 72
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+120))
	bz = int32(uint32(dr)>>11) & 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ds <= aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	dv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = dv + aI*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y))) = 99
ar:
	bA = 0
	m.StepsLeft = c - 1
	Fn13016(m, l0, bA, j, az, 4, 11135312, bA)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dx <= ab {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = dA + ab*20
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = 35
	aJ = ab
at:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dB <= aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = dE + aK*20
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(ad))) = 72
av:
	if cZ != 0 {
		goto aw
	}
	ae = 0
ax:
	if uint32(Y) < 2 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = bE - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	m.StepsLeft = c - 1
	h = Fn12251(m, g, base.I64_extend_i32_u(l<<2))
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if h == 0 {
		P = ae
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dH <= aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL + 1
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = dK + aL*20
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(af)+1)) = cp
	dL = 9
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(af)+9)) = cp
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 0
aA:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l != 1 {
		goto c
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	if dM != 1 {
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if dN == 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dO <= n {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = dR + n*20
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = 52
c:
	bG = 0
	p = bG
	ag = bG
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+80)))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(dS+ag)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+201)))
	m.StepsLeft = c - 1
	B = Fn12479(m, aN, bH, bI, bJ)
	a = m.M
	c = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bJ != 0 {
		aO = B
		goto j
	}
	if B != 0 {
		goto aD
	}
aE:
	m.StepsLeft = c - 1
	dV = Fn12769(m, l0, bH, B, bI)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aO = dV
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dX <= aP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = d0 + aP*20
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C))) = 72
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d1 <= aQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = d4 + aQ*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D))) = 95
aI:
	m.StepsLeft = c - 1
	d5 = Fn12834(m, b, 53, d, 0, p+i, aO, -2)
	a = m.M
	c = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+ag))) = d5
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < E {
		goto aJ
	}
aK:
	bL = p + 1
	if l != bL {
		p = bL
		ag = ag + 4
		goto aC
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d9 <= E {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	ec = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = ec + E*20
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F))) = 72
aM:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed <= aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = eg + aR*20
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(ah))) = 9
aO:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+83)))
	if ej != 0 {
		goto aP
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = 20
	bQ = ek + n*bP - bP
aQ:
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = eh
	bR = 1
	if l <= bR {
		goto aR
	}
	bS = l
aS:
	aS = h
	G = 0
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+83)))
	if em != 0 {
		goto aU
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	bT = en + eo*20
aV:
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = ai
	bU = G + i
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ep <= ai {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	es = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = es + ai*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H))) = 95
aX:
	bV = G + 1
	if bS != bV {
		aS = aS + 4
		G = bV
		goto aT
	}
	bW = 0
	bX = bW - bE
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	if et+eu < bW {
		goto aY
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ew+bX<<2))) = ex
aZ:
	ey = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(ey) <= uint32(h) {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(ez) <= uint32(h) {
		goto a0
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if uint32(h) < uint32(eB) {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = h
	o = n
d:
	m.StepsLeft = c - 1
	Fn13016(m, l0, 1, az, d, 2, 11135352, 0)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+504))
	if eQ != 0 {
		goto a1
	}
	if bY <= q {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	fe = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = fe + q*20
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K))) = 39
f:
	ff = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ff != 0 {
		goto a3
	}
	aT = aJ
a4:
	cb = 0
	m.StepsLeft = c - 1
	Fn13016(m, l0, cb, az, t, 1, 11135392, cb)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fl <= aq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = fo + aq*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(L))) = 98
	aU = aq
a6:
	fp = *(*int32)(unsafe.Add(a, uint32(b)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+83)))
	if fq == 0 {
		goto a7
	}
a8:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fu <= aV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV + 1
	fx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = fx + aV*20
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(N))) = 128
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fy <= aW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = fB + aW*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(O))) = 129
bc:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aX {
		goto bd
	}
be:
	if aT == 0 {
		P = ae
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF != 0 {
		goto bf
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ce = fG + aT*20
bg:
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aX
	P = ae
e:
	cf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cf != 0 {
		f = cf
		aA = P
		goto Y
	}
	cg = base.B2i32(P&255 != 0)
	goto B
Z:
	bk = l2
	goto aa
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	X = bn
	aC = cX
	Y = bn
	goto i
ac:
	bp = 0
	m.StepsLeft = c - 1
	c1 = Fn12430(m, b, 118, bp, W, bp)
	a = m.M
	c = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aD = c1
	goto ad
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD < 0 {
		goto bh
	}
	br = aD
bi:
	m.StepsLeft = c - 1
	Fn12420(m, b, c6+br*20, aC, 0)
	a = m.M
	c = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto af
bh:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	br = c7 - 1
	goto bi
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bs
	goto ah
ai:
	m.StepsLeft = c - 1
	db = Fn12430(m, b, 113, e, bt, k)
	a = m.M
	c = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aj
ak:
	m.StepsLeft = c - 1
	dg = Fn12430(m, b, 72, bu, bi, 0)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto al
am:
	m.StepsLeft = c - 1
	dk = Fn12430(m, b, 72, X, j, 0)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto an
ao:
	m.StepsLeft = c - 1
	do = Fn12430(m, b, 72, bx, bj, 0)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	dt = Fn12430(m, b, 99, e, d, bz)
	a = m.M
	c = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto ar
as:
	bB = 0
	m.StepsLeft = c - 1
	dy = Fn12430(m, b, 35, e, bB, bB)
	a = m.M
	c = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aJ = dy
	goto at
au:
	bC = 0
	m.StepsLeft = c - 1
	dC = Fn12430(m, b, 72, bC, j, bC)
	a = m.M
	c = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto av
aw:
	ae = aA
	goto ax
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = dF
	goto d
az:
	aM = 0
	m.StepsLeft = c - 1
	dI = Fn12430(m, b, 9, aM, aM, aM)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto aA
aB:
	m.StepsLeft = c - 1
	dP = Fn12430(m, b, 52, i, z, 0)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto c
aD:
	dU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if dU != 0 {
		aO = B
		goto j
	}
	goto aE
aF:
	m.StepsLeft = c - 1
	dY = Fn12430(m, b, 72, p, j, 0)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aG
aH:
	m.StepsLeft = c - 1
	d2 = Fn12430(m, b, 95, e, p, d)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aI
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d8 = 128
	*(*uint16)(unsafe.Add(a, uint32(d7+E*20-18))) = uint16(d8)
	goto aK
aL:
	m.StepsLeft = c - 1
	ea = Fn12430(m, b, 72, l, j, 0)
	a = m.M
	c = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto aM
aN:
	bN = 0
	m.StepsLeft = c - 1
	ee = Fn12430(m, b, 9, bN, z, bN)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aO
aP:
	bQ = 57637072
	goto aQ
aR:
	bS = bR
	goto aS
aU:
	bT = 57637072
	goto aV
aW:
	m.StepsLeft = c - 1
	eq = Fn12430(m, b, 95, e, G, bU)
	a = m.M
	c = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn12982(m, aj, b, bX)
	a = m.M
	c = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aZ
k:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if eD != 0 {
		goto bj
	}
	eF = *(*int32)(unsafe.Add(a, _consts[18]))
	if eF != 0 {
		goto bk
	}
bl:
	eN = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = c - 1
	m.T0[eN].(func(*base.Module, int32))(m, h)
	a = m.M
	c = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	o = n
	goto d
a0:
	eA = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = h
	o = n
	goto d
bj:
	m.StepsLeft = c - 1
	Fn12231(m, g, h)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	o = n
	goto d
bk:
	eG = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = c - 1
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = 57636660
	eK = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eK - eH
	eL = 57636696
	eM = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = eM - 1
	goto bl
a1:
	if bY <= q {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	eT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = eT + q*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ak))) = 51
	b0 = q
bn:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eU <= al {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = eX + al*20
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(am))) = 16
	b2 = al
bp:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eY <= an {
		goto bq
	}
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an + b3
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = e1 + an*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(I))) = 64792
	b4 = an
br:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+83)))
	if e3 != 0 {
		goto bs
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b5 = e4 + b0*20
bt:
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = ao
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e5 <= ao {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = e8 + ao*20
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J))) = 39
bv:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+83)))
	if fa != 0 {
		goto bw
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = 20
	*(*int32)(unsafe.Add(a, uint32(b7+b2*b8)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b7+b4*b8)+8)) = ap
	goto f
bm:
	bZ = 0
	m.StepsLeft = c - 1
	eR = Fn12430(m, b, 51, d, bZ, bZ)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b0 = eR
	goto bn
bo:
	b1 = 0
	m.StepsLeft = c - 1
	eV = Fn12430(m, b, 16, d, b1, b1)
	a = m.M
	c = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	b2 = eV
	goto bp
bq:
	m.StepsLeft = c - 1
	eZ = Fn12418(m, b, 24, e, 0, i, 1)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b4 = eZ
	goto br
bs:
	b5 = 57637072
	goto bt
bu:
	m.StepsLeft = c - 1
	e6 = Fn12430(m, b, 39, e, o, 0)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bv
bw:
	fb = 57637080
	*(*int32)(unsafe.Add(a, _consts[25])) = ap
	*(*int32)(unsafe.Add(a, _consts[25])) = ap
	goto f
a2:
	m.StepsLeft = c - 1
	fc = Fn12430(m, b, 39, e, o, 0)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto f
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+83)))
	if fh != 0 {
		goto bx
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ca = fi + aJ*20
by:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = fj
	aT = 0
	goto a4
bx:
	ca = 57637072
	goto by
a5:
	m.StepsLeft = c - 1
	fm = Fn12430(m, b, 98, r, 3, d)
	a = m.M
	c = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	aU = fm
	goto a6
a7:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU < 0 {
		goto bz
	}
	cc = aU
bA:
	m.StepsLeft = c - 1
	Fn12420(m, b, fr+cc*20, 8903808, 0)
	a = m.M
	c = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto a8
bz:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cc = fs - 1
	goto bA
a9:
	m.StepsLeft = c - 1
	fv = Fn12430(m, b, 128, l3, l4, 0)
	a = m.M
	c = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	fz = Fn12430(m, b, 129, l3, d, l4)
	a = m.M
	c = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto bc
bd:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fD = 8
	*(*uint16)(unsafe.Add(a, uint32(fC+aX*20-18))) = uint16(fD)
	goto be
bf:
	ce = 57637072
	goto bg
C:
	m.StepsLeft = c - 1
	fI = Fn12430(m, b, 99, l5, t, 0)
	a = m.M
	c = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto D
E:
	ci = 0
	m.StepsLeft = c - 1
	fM = Fn12430(m, b, 17, t, ci, ci)
	a = m.M
	c = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cj = fM
	goto F
G:
	ck = 0
	m.StepsLeft = c - 1
	fQ = Fn12430(m, b, 76, ck, W, ck)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = c - 1
	fU = Fn12430(m, b, 98, r, 3, d)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	a0 = fU
	goto J
K:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 < 0 {
		goto bB
	}
	cm = a0
bC:
	m.StepsLeft = c - 1
	Fn12420(m, b, fZ+cm*20, 8903808, 0)
	a = m.M
	c = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto L
bB:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cm = f0 - 1
	goto bC
M:
	m.StepsLeft = c - 1
	f3 = Fn12430(m, b, 128, l3, l4, 0)
	a = m.M
	c = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = c - 1
	f7 = Fn12430(m, b, 129, l3, d, l4)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto P
Q:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gb = 8
	*(*uint16)(unsafe.Add(a, uint32(ga+a3*20-18))) = uint16(gb)
	goto R
S:
	co = 57637072
	goto T
}
func Fn13030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, E, g, c, aW, ch, ci, cj, ck, R, cl, cm, cn, co, cp, d int32
	var ao, cq, aX, ap, cr, cs, aq, ar, ct, aY, F, cu, B, cv, cw, aZ int32
	var a0, as, a1, a2, at, au, av, S, a3, aw, ax, cx, T, ay, cy, a4 int32
	var cz, cA, cB, cC, cD, U, cE, az, cF, cG, cH, V, cI, a5, cJ, cK int32
	var cL, cM, a6, a7, aA, cN, cO, cP, cQ, G, a8, a9, aB, cR, cS, cT int32
	var cU, H, ba, cV, cW, cX, cY, bb, j, k, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, l, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, bc, dy int32
	var W, bd, be, dz, dA, dB, dC, dD, bf, dE, dF, dG, dH, aC, bg, dI int32
	var dJ, dK, X, dL, aD, dM, dN, dO, Y, dP, n, I, i, bh, dQ, bi int32
	var bj, dR, bk, dS, dT, x, Z, dU, dV, dW, dX, J, bl, K, dY, e int32
	var dZ, y, d0, bm, d1, bn, d2, d3, d4, d5, d6, bo, aE, aa, ab, bp int32
	var aF, d7, bq, br, d8, bs, d9, ea, eb, ec, bt, ed, ee, C, ef, ac int32
	var eg, aG, eh, aH, aI, ei, bu, ej, bv, aJ, bw, bx, ek, el, em, ad int32
	var ae, en, eo, ep, eq, af, by, v, bz, er, D, es, et, bA, s, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, bB, ag, eN, eO, eP, f, o, bC, eQ, aK, eR, bD, eS, eT int32
	var eU, eV, aL, bE, eW, eX, p, q, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ah, ff, fg, bF, bG, fh, bH int32
	var t, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, aM, bI, bJ, fz, fA, fB, aN, fC, bK, bL, bM, bN, bO, fD int32
	var bP, bQ, bR, bS, bT, fE, w, z, bU, L, bV, aO, aP, bW, fF, fG int32
	var fH, fI, bX, fJ, bY, fK, aQ, fL, bZ, fM, fN, fO, b0, fP, fQ, ai int32
	var fR, fS, fT, fU, fV, N, fW, aj, fX, fY, fZ, b1, f0, O, aR, f1 int32
	var f2, f3, f4, b2, f5, aS, f6, f7, f8, b3, f9, P, b4, b5, ak, aT int32
	var ga, aU, gb, h, A, gc, b6, gd, ge, gf, b7, u, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, b8 int32
	var al, gA, gB, gC, aV, gD, b9, gE, gF, gG, am, an, gH, gI, gJ, ca int32
	var cb, cc, gK, gL, gM, cd, gN, Q, ce int32
	var cf, cg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cO, cS, da, dc, ds, du, eF, eH, e9, fb, ft, fv, fG, f7, gs, gu
	_, _ = gE, gL
	r = 0
	E = m.G0
	g = E + -64
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aW&64 != 0 {
		n = r
		I = r
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ch != 0 {
		n = r
		I = r
		goto f
	}
	if aW&4096 == 0 {
		d = r
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if cj&2 != 0 {
		d = r
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn12251(m, ck, 24)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if R == 0 {
		d = r
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	m.StepsLeft = b - 1
	co = Fn13022(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = co
	d = R
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao&33554432 == 0 {
		goto B
	}
C:
	U = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cE <= U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = U + 1
	cH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	V = cH + U*20
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(V)+1)) = cf
	cI = 15
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(V)+9)) = cf
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	a5 = U
E:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cJ&16 != 0 {
		goto F
	}
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cN <= aA {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aA + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	G = cQ + aA*20
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(G))) = 10
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cR <= aB {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aB + 1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = cU + aB*20
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(H))) = 116
K:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+83)))
	if cX != 0 {
		goto L
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bb = cY + a5*20
M:
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = cV
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto N
	}
	l = j
O:
	if l == 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+364))
	if uint32(dh) <= uint32(d) {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(di) <= uint32(d) {
		goto P
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l)+360))
	if uint32(d) < uint32(dk) {
		goto r
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = d
b:
	m.G0 = g - -64
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh == 176 {
		goto Q
	}
	bi = bh
R:
	bj = bi & 255
	if bj != 177 {
		goto S
	}
	bk = i
T:
	dS = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	x = dT
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dU <= Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = dX + Z*20
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(J))) = 119
	K = Z
W:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn12933(m, dY, x, 1)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if d0&16 != 0 {
		goto X
	}
	if y == 0 {
		h = e
		A = n
		goto e
	}
	m.StepsLeft = b - 1
	aM = Fn12937(m, i)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(g)+35)) = uint8(aM)
	bI = 65
	if bI <= aM {
		goto Y
	}
	bJ = bI
Z:
	*(*uint8)(unsafe.Add(a, uint32(g)+35)) = uint8(bJ)
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	fA = Fn12454(m, l0, fz)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fA
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aN == 0 {
		goto ab
	}
	bL = aN - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bL)
	bM = l0 + 132
	bN = bL & 255
	bO = *(*int32)(unsafe.Add(a, uint32(bM+bN<<2)))
	if bN != 0 {
		goto ac
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bP = fD
	bQ = bO
ad:
	bR = bP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bR
	w = bQ
	z = bR
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < bU {
		goto af
	}
	ak = n
ag:
	if w == 0 {
		goto s
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aT) {
		goto s
	}
	ga = aT + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ga)
	*(*int32)(unsafe.Add(a, uint32(l0+aT<<2)+132)) = w
s:
	if z == 0 {
		h = e
		A = ak
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aU) {
		h = e
		A = ak
		goto e
	}
	gb = aU + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(gb)
	*(*int32)(unsafe.Add(a, uint32(l0+aU<<2)+132)) = z
	h = e
	A = ak
e:
	if I != 0 {
		goto ah
	}
ai:
	if h == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+83)))
	if gd != 0 {
		goto aj
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if K < 0 {
		goto ak
	}
	b8 = K
al:
	al = gy + b8*20
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if gA != 0 {
		goto am
	}
	gC = 247
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = h
d:
	if A == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gD <= aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV + 1
	gG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = gG + aV*20
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(am))) = 138
ao:
	an = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+83)))
	if gI != 0 {
		goto ap
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ca = gJ + A*20
aq:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = an
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gK <= an {
		goto ar
	}
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an + cd
	gN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Q = gN + an*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(Q))) = 68
t:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ce
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ce)
	goto b
a:
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = be
	if d == 0 {
		goto j
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = int32(1) << (uint(dC&7) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dD)
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+83)))
	if dE != 0 {
		goto as
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aC = dG + dH*20
	bg = aC - 19
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dI != 0 {
		goto at
	}
	dK = 240
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(aC-4))) = d
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dL <= X {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = X + 1
	dO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Y = dO + X*20
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+1)) = cg
	dP = 15
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(Y)+9)) = cg
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	n = X
	I = d
	goto f
av:
	bc = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bc
	dy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	W = dy + ay*20
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(W))) = 75
	be = bc
	goto u
B:
	if d == 0 {
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(cq)>>(uint(aX&7)%32))&1 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+83)))
	if cs != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+104))
	ar = 20
	ct = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	aY = aq + ct*ar - ar
	if uint32(aY) <= uint32(aq+ar) {
		goto g
	}
	F = aq + 36
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(F-15))))
	if cu != 240 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(F)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cv == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aX != cw {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(as == 0)|base.B2i32(as != a1) != 0 {
		aw = as
		ax = a1
		goto v
	}
	a2 = 1
	at = aZ + a2
	au = a0 + a2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if S == 0 {
		aw = S
		ax = av
		goto v
	}
	a3 = 1
	if S == av {
		at = at + a3
		au = au + a3
		goto ax
	}
	aw = S
	ax = av
v:
	if aw-ax == 0 {
		goto ay
	}
k:
	if uint32(F+4) < uint32(aY) {
		F = F + 20
		goto aw
	}
g:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = cx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao | 33554432
	ay = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ay < cy {
		goto av
	}
	a4 = 0
	m.StepsLeft = b - 1
	cz = Fn12430(m, c, 75, a4, T, a4)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	be = cz + 1
	goto u
ay:
	cB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cC
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao | 33554432
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = cD
	goto C
D:
	az = 0
	m.StepsLeft = b - 1
	cF = Fn12430(m, c, 15, az, az, az)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a5 = cF
	goto E
F:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cL
	m.StepsLeft = b - 1
	Fn12900(m, l0, 0, 8800718, E+-48)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	cO = Fn12430(m, c, 10, a7, a6, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	cS = Fn12430(m, c, 116, l2, a9, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto K
L:
	bb = 57637072
	goto M
N:
	if j == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+364))
	if uint32(cZ) <= uint32(k) {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(c0) <= uint32(k) {
		goto az
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+360))
	if uint32(k) < uint32(c2) {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	*(*int32)(unsafe.Add(a, uint32(j)+344)) = k
l:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = dg
	goto O
w:
	c6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if c6 != 0 {
		goto aA
	}
aB:
	de = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[de].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto l
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+536))
	if c4 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn12231(m, j, k)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto l
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+352))
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	*(*int32)(unsafe.Add(a, uint32(j)+352)) = k
	goto l
aA:
	c7 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = 57636660
	db = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = db - c8
	dc = 57636696
	dd = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = dd - 1
	goto aB
q:
	do = *(*int32)(unsafe.Add(a, _consts[18]))
	if do != 0 {
		goto aC
	}
aD:
	dw = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
r:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+536))
	if dm == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn12231(m, l, d)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
P:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	*(*int32)(unsafe.Add(a, uint32(l)+352)) = d
	goto b
aC:
	dp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = 57636660
	dt = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dt - dq
	du = 57636696
	dv = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = dv - 1
	goto aD
as:
	m.StepsLeft = b - 1
	Fn12434(m, bf, -16, d)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
at:
	m.StepsLeft = b - 1
	Fn12420(m, c, aC-20, d, -16)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto j
au:
	aD = 0
	m.StepsLeft = b - 1
	dM = Fn12430(m, c, 15, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	n = dM
	I = d
	goto f
Q:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bi = dQ
	goto R
S:
	if bj != 139 {
		x = 1
		goto U
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = dR
	goto T
V:
	m.StepsLeft = b - 1
	dV = Fn12430(m, c, 119, l2, x, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	K = dV
	goto W
X:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d1
	if n != 0 {
		goto aE
	}
	bn = 9032162
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	m.StepsLeft = b - 1
	Fn12900(m, l0, 1, 8800699, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if d3 != x {
		h = e
		A = n
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l2
	d4 = 9
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	m.StepsLeft = b - 1
	d5 = Fn13022(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = d5
	if bo < x {
		goto aG
	}
	bx = l3
aH:
	if n == 0 {
		goto aI
	}
	if bx == 0 {
		goto aJ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+122)))
	if el&8 != 0 {
		goto aK
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = em + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+108))
	en = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if en <= ae {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ae + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = eq + ae*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(af))) = 42949672960078
	v = ae
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ad
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+83)))
	if er != 0 {
		goto aN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if K < 0 {
		goto aO
	}
	bB = K
aP:
	ag = eL + bB*20
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if eN != 0 {
		goto aQ
	}
	eP = 247
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = e
aR:
	f = 0
	o = v
c:
	bC = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aK = Fn12874(m, eQ, y, bC)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+83)))
	if eS == 0 {
		goto aS
	}
	aL = bD
	bE = bC
aT:
	if aK != 0 {
		goto aU
	}
	p = aL
aV:
	q = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if q == 0 {
		goto h
	}
	if p == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)+364))
	if uint32(eY) <= uint32(q) {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+356))
	if uint32(eZ) <= uint32(q) {
		goto aW
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(p)+360))
	if uint32(q) < uint32(e1) {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+344))
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	*(*int32)(unsafe.Add(a, uint32(p)+344)) = q
h:
	if o == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+83)))
	if fg == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ah
	if ah != 0 {
		goto m
	}
	bG = 57637072
aY:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 10
m:
	if bE == 0 {
		goto aZ
	}
	h = f
	A = n
	goto e
aE:
	bn = 9076941
	goto aF
aG:
	aE = l3
	aa = e + 20
	ab = 8
	bp = x
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aF == 139 {
		C = i
		goto n
	}
	if aF == 176 {
		goto a1
	}
	bq = aF
a2:
	br = bq & 255
	if br != 177 {
		goto a3
	}
	bs = i
a4:
	d9 = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea < 2 {
		C = i
		goto n
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if eb == 139 {
		goto a5
	}
	bt = i
a6:
	ed = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+ab)))
	C = ee
n:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if ef&2 != 0 {
		goto a7
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+bm)))
	if ac != 0 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	aG = Fn12454(m, l0, C)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if aG == 0 {
		aH = ac
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG
	bu = aG
ba:
	ej = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if ej == 7828 {
		goto bb
	}
	bv = 0
bc:
	aJ = bv
bd:
	bw = bp - 1
	if bw != 0 {
		aE = aJ
		aa = aa + 4
		ab = ab + 16
		bp = bw
		goto a0
	}
	bx = aJ
	goto aH
a1:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bq = d7
	goto a2
a3:
	if br != 139 {
		C = i
		goto n
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bs = d8
	goto a4
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bt = ec
	goto a6
o:
	m.StepsLeft = b - 1
	aI = Fn12454(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	if aI == 0 {
		aJ = aE
		goto bd
	}
	bu = aI
	goto ba
a7:
	aH = C
	goto o
a8:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if eg&2 != 0 {
		aH = ac
		goto o
	}
	goto a9
bb:
	bv = aE
	goto bc
aI:
	f = e
	o = r
	goto c
aJ:
	f = e
	o = r
	goto c
aK:
	f = e
	o = r
	goto c
aL:
	m.StepsLeft = b - 1
	eo = Fn12430(m, c, 78, 10000, ad, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	v = eo
	goto aM
aN:
	D = 0
	es = *(*int32)(unsafe.Add(a, uint32(bz)+536))
	if es != 0 {
		f = D
		o = v
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = et - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		f = D
		o = v
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+364))
	if uint32(eu) <= uint32(e) {
		goto be
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)+356))
	if uint32(ev) <= uint32(e) {
		goto bf
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)+360))
	if !(uint32(e) < uint32(ex)) {
		ey = *(*int32)(unsafe.Add(a, uint32(s)+344))
		*(*int32)(unsafe.Add(a, uint32(e))) = ey
		*(*int32)(unsafe.Add(a, uint32(s)+344)) = e
		f = D
		o = v
		goto c
	}
be:
	ez = *(*int32)(unsafe.Add(a, uint32(s)+536))
	if ez != 0 {
		goto bg
	}
	eB = *(*int32)(unsafe.Add(a, _consts[18]))
	if eB != 0 {
		goto bh
	}
bi:
	eJ = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[eJ].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	f = D
	o = v
	goto c
bf:
	ew = *(*int32)(unsafe.Add(a, uint32(s)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	*(*int32)(unsafe.Add(a, uint32(s)+352)) = e
	f = D
	o = v
	goto c
bg:
	m.StepsLeft = b - 1
	Fn12231(m, s, e)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	f = D
	o = v
	goto c
bh:
	eC = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = 57636660
	eG = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eG - eD
	eH = 57636696
	eI = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = eI - 1
	goto bi
aO:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bB = eM - 1
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn12420(m, c, ag, e, -9)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	eT = Fn12785(m, l0, aK, E+-28)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = eV
	bE = base.B2i32(eT == 0)
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn12668(m, aL, aK, 1)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = eX
	goto aV
y:
	e5 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e5 != 0 {
		goto bj
	}
bk:
	fd = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[fd].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto h
z:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+536))
	if e3 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn12231(m, p, q)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto h
aW:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+352))
	*(*int32)(unsafe.Add(a, uint32(q))) = e0
	*(*int32)(unsafe.Add(a, uint32(p)+352)) = q
	goto h
bj:
	e6 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	e7 = m.T0[e6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = 57636660
	fa = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fa - e7
	fb = 57636696
	fc = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = fc - 1
	goto bk
aX:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(bF+n*20)+12)) = ah
	if ah != 0 {
		goto m
	}
	bG = bF + o*20
	goto aY
aZ:
	if f == 0 {
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = fh - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(t)+364))
	if uint32(fi) <= uint32(f) {
		goto bl
	}
	fj = *(*int32)(unsafe.Add(a, uint32(t)+356))
	if uint32(fj) <= uint32(f) {
		goto bm
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)+360))
	if !(uint32(f) < uint32(fl)) {
		fm = *(*int32)(unsafe.Add(a, uint32(t)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = fm
		*(*int32)(unsafe.Add(a, uint32(t)+344)) = f
		goto b
	}
bl:
	fn = *(*int32)(unsafe.Add(a, uint32(t)+536))
	if fn != 0 {
		goto bn
	}
	fp = *(*int32)(unsafe.Add(a, _consts[18]))
	if fp != 0 {
		goto bo
	}
bp:
	fx = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto b
bm:
	fk = *(*int32)(unsafe.Add(a, uint32(t)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	*(*int32)(unsafe.Add(a, uint32(t)+352)) = f
	goto b
bn:
	m.StepsLeft = b - 1
	Fn12231(m, t, f)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto b
bo:
	fq = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ft = 57636660
	fu = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fu - fr
	fv = 57636696
	fw = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = fw - 1
	goto bp
Y:
	if aM != 69 {
		goto aa
	}
	bJ = 67
	goto Z
ac:
	bS = 2
	bT = aN - bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bT)
	fE = *(*int32)(unsafe.Add(a, uint32(bM+bT&255<<(uint(bS)%32))))
	w = bO
	z = fE
	goto ae
ab:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bK = fC + 1
	bP = bK
	bQ = bK
	goto ad
af:
	L = n
	bV = bU + 1
	aO = y + 8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	bW = 0
	if L == bW {
		N = bW
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 7825
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 7826
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l0
	fF = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(fF)
	if aP == 0 {
		N = L
		goto p
	}
	m.StepsLeft = b - 1
	fG = Fn12416(m, E+-28, aP)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+56)))
	if fI != 0 {
		N = L
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+83)))
	if fJ != 0 {
		goto A
	}
	bY = L * 20
	fK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aQ = bY + fK
	fL = int32(*(*int8)(unsafe.Add(a, uint32(aQ-19))))
	bZ = aQ - 4
	fM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.StepsLeft = b - 1
	Fn12434(m, bX, fL, fM)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	fO = 191
	*(*uint16)(unsafe.Add(a, uint32(aQ-20))) = uint16(fO)
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+83)))
	if fP != 0 {
		goto A
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fQ + bY
	fR = int32(*(*int8)(unsafe.Add(a, uint32(ai)+1)))
	fS = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	m.StepsLeft = b - 1
	Fn12434(m, b0, fR, fS)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	fU = 191
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(fU)
A:
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fV & -33554433
	N = 0
p:
	m.StepsLeft = b - 1
	Fn12836(m, l0, aP, w)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fX <= aj {
		goto br
	}
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + b1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	O = f0 + aj*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(O))) = 98
	aR = aj
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+83)))
	if f2 == 0 {
		goto bt
	}
bu:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if f6 <= aS {
		goto bv
	}
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aS + b3
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	P = f9 + aS*20
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(P))) = 64908
bw:
	b4 = 1
	b5 = bV - b4
	if b4 < b5 {
		L = N
		bV = b5
		aO = aO + 16
		goto bq
	}
	ak = N
	goto ag
br:
	m.StepsLeft = b - 1
	fY = Fn12430(m, c, 98, w, 1, z)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aR = fY
	goto bs
bt:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aR < 0 {
		goto bx
	}
	b2 = aR
by:
	m.StepsLeft = b - 1
	Fn12420(m, c, f3+b2*20, E+-29, 1)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto bu
bx:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b2 = f4 - 1
	goto by
bv:
	m.StepsLeft = b - 1
	f7 = Fn12418(m, c, 140, l2, z, w, 1)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto bw
ah:
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(gc)
	goto ai
aj:
	ge = *(*int32)(unsafe.Add(a, uint32(b6)+536))
	if ge != 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = gf - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(u)+364))
	if uint32(gg) <= uint32(h) {
		goto bz
	}
	gh = *(*int32)(unsafe.Add(a, uint32(u)+356))
	if uint32(gh) <= uint32(h) {
		goto bA
	}
	gj = *(*int32)(unsafe.Add(a, uint32(u)+360))
	if !(uint32(h) < uint32(gj)) {
		gk = *(*int32)(unsafe.Add(a, uint32(u)+344))
		*(*int32)(unsafe.Add(a, uint32(h))) = gk
		*(*int32)(unsafe.Add(a, uint32(u)+344)) = h
		goto d
	}
bz:
	gl = *(*int32)(unsafe.Add(a, uint32(u)+536))
	if gl != 0 {
		goto bB
	}
	gn = *(*int32)(unsafe.Add(a, _consts[18]))
	if gn != 0 {
		goto bC
	}
bD:
	gw = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto d
bA:
	gi = *(*int32)(unsafe.Add(a, uint32(u)+352))
	*(*int32)(unsafe.Add(a, uint32(h))) = gi
	*(*int32)(unsafe.Add(a, uint32(u)+352)) = h
	goto d
bB:
	m.StepsLeft = b - 1
	Fn12231(m, u, h)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto d
bC:
	gp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	gq = m.T0[gp].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = 57636660
	gt = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = gt - gq
	gu = 57636696
	gv = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = gv - 1
	goto bD
ak:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b8 = gz - 1
	goto al
am:
	m.StepsLeft = b - 1
	Fn12420(m, c, al, h, -9)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto d
an:
	b9 = 0
	m.StepsLeft = b - 1
	gE = Fn12430(m, c, 138, l2, b9, b9)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto ao
ap:
	ca = 57637072
	goto aq
ar:
	m.StepsLeft = b - 1
	gL = Fn12430(m, c, 68, cc, cb, 1)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn13210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, eb, c, ec, e, an, cs, ct, ed, ee, ef, eg, h, ao, cu, cv int32
	var eh, ei, ej, ek, ap, aq, cw, cx, el, em, en, eo, J, K, bo, ep int32
	var eq, cy, ar, er, es, et, eu, as, cz, cA, ev, ew, ex, ey, i, L int32
	var bp, ez, eA, cB, at, eB, eC, eD, eE, N, bq, eF, eG, cC, au, eH int32
	var eI, eJ, eK, br, v, l, eL, bs, aB, cD, aC, bt, cE, aD, eM, eN int32
	var eO, cF, bu, aE, eP, eQ, eR, cG, aF, bv, bw, cH, aG, eS, eT, eU int32
	var cI, aH, ac, eV, eW, aI, cJ, cK, eX, j, eY, aJ, eZ, cL, e0, e1 int32
	var e2, bx, e3, e4, cM, by, bz, bA, cN, e5, e6, bB, aK, e7, e8, e9 int32
	var cO, bC, aL, fa, aM, cP, fb, fc, fd, fe, aN, cQ, ff, bD, aO, fg int32
	var aP, cR, fh, fi, fj, fk, fl, fm, fn, cS, bE, bF, cT, aQ, bG, cU int32
	var fo, fp, cV, cW, bH, bI, cX, aR, bJ, cY, fq, fr, cZ, c0, bK, fs int32
	var bL, c1, s, ft, bM, fu, bN, fv, c2, fw, fx, fy, w, c3, fz, c4 int32
	var c5, fA, fB, fC, fD, c6, fE, fF, c7, fG, c8, c9, fH, fI, f, ad int32
	var fJ, da, bO, O, fK, fL, fM, av, fN, fO, fP, db, dc, bP, dd, de int32
	var fQ, df, dg, fR, fS, fT, dh, fU, fV, bQ, aS, aT, aU, di, bR, x int32
	var P, y, dj, fW, aV, aW, bS, dk, aX, fX, bT, aY, fY, aw, dl, fZ int32
	var dm, f0, f1, f2, z, A, B, dn, bU, bV, do, aZ, dp, f3, bW, Q int32
	var ae, a0, a1, bX, dq, a2, f4, bY, a3, f5, ax, dr, f6, f7, f8, f9 int32
	var ga, af, R, ds, a4, dt, gb, bZ, C, S, du, gc, a5, a6, b0, dv int32
	var a7, gd, b1, a8, ge, ay, dw, gf, gg, gh, gi, gj, T, D, dx, dy int32
	var gk, dz, b2, dA, U, dB, dC, b3, dD, dE, dF, gl, a9, dG, ba, dH int32
	var dI, b4, ag, bb, bc, b5, dJ, bd, gm, b6, be, gn, bf, dK, gp, gq int32
	var gr, gs, gt, gu, V, dL, gv, dM, gw, b7, b8, dN, dO, gx, gy, bg int32
	var b9, ah, dP, dQ, dR, ca, bh, cb, cc, gz, bi, gA, cd, bj, gB, ai int32
	var dS, gC, dT, dU, ce, cf, cg, ch, ci, dV, bk, dW, bl, cj, dX, bm int32
	var gD, ck, bn, gE, aj, dY, gF, dZ, gG, gH, gI, gJ, d0, cl, d1, cm int32
	var d2, d3, d4, d5, p, W, q, E, X, Y, F, d6, d7, gK, gL, gM int32
	var gN, gO, G, H, ak, r, t, I, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var cn, gX, az, gY, u, d, al, gZ, d8, k, d9, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, n, hh, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, aA int32
	var am, hy, hz, Z, hA, hB, g, hC, hD, aa, co, hE, ea, ab, hF int64
	var cp, cq, cr float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = eu, eE, eK, e3, fl, fw, fB, fE, gL, hb, hd, hs, hu
	o = 0
	am = 0
	eb = m.G0
	c = eb - 368
	m.G0 = c
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an == o {
		h = o
		goto u
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	ct = 514
	if cs&ct != ct {
		goto G
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	if ed != 1 {
		goto G
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)+8))
	h = ee
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ao == 0 {
		ap = o
		goto v
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+16)))
	cv = 514
	if cu&cv != cv {
		goto H
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+18)))
	if eh != 1 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = ei
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aq == 0 {
		J = o
		goto w
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+16)))
	cx = 514
	if cw&cx != cx {
		goto I
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	if el != 1 {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	J = em
w:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	if bo&36 != 0 {
		goto R
	}
	if bo&8 != 0 {
		goto S
	}
	if bo&18 == 0 {
		Z = am
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ep == 0 {
		Z = am
		goto d
	}
	eq = m.G0
	cy = 16
	ar = eq - cy
	m.G0 = ar
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(K)+8))
	es = *(*int32)(unsafe.Add(a, uint32(K)+12))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	m.StepsLeft = b - 1
	eu = Fn12410(m, er, ar+8, es, et)
	a = m.M
	b = m.StepsLeft
	hz = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	m.G0 = ar + cy
	Z = hz
d:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if as == 0 {
		i = o
		goto x
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	cA = 514
	if cz&cA != cA {
		goto J
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	if ev != 1 {
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(as)+8))
	i = ew
x:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(L)+16)))
	if bp&36 != 0 {
		goto T
	}
	if bp&8 != 0 {
		goto U
	}
	if bp&18 == 0 {
		g = am
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ez == 0 {
		g = am
		goto e
	}
	eA = m.G0
	cB = 16
	at = eA - cB
	m.G0 = at
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	m.StepsLeft = b - 1
	eE = Fn12410(m, eB, at+8, eC, eD)
	a = m.M
	b = m.StepsLeft
	hB = *(*int64)(unsafe.Add(a, uint32(at)+8))
	m.G0 = at + cB
	g = hB
e:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(N)+16)))
	if bq&36 != 0 {
		goto V
	}
	if bq&8 != 0 {
		goto W
	}
	if bq&18 == 0 {
		aa = am
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if eF == 0 {
		aa = am
		goto f
	}
	eG = m.G0
	cC = 16
	au = eG - cC
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+18)))
	m.StepsLeft = b - 1
	eK = Fn12410(m, eH, au+8, eI, eJ)
	a = m.M
	b = m.StepsLeft
	hD = *(*int64)(unsafe.Add(a, uint32(au)+8))
	m.G0 = au + cC
	aa = hD
f:
	br = 0
	if base.B2i32(i == br)|(base.B2i32(h == br)|base.B2i32(J == br)) != 0 {
		aA = c
		goto q
	}
	v = base.I32_wrap_i64(Z)
	if v < 0 {
		aA = c
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+372))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if eL == 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	ac = Fn12424(m, e, J, ap)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		aA = c
		goto q
	}
	eV = int32(*(*int16)(unsafe.Add(a, uint32(ac)+34)))
	if eV <= v {
		aA = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(eW+v*12)))
	co = 0
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = v
	cJ = c + 40
	m.StepsLeft = b - 1
	cK = Fn13211(m, cJ, ap, e, h, base.I32_wrap_i64(aa))
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 7913
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7914
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 344
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJ
	if cK != 0 {
		G = l0
		H = cK
		ak = l2
		r = c
		t = e
		I = l
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if j != 0 {
		goto Z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if c4 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	c7 = Fn13214(m, c+40)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if c7 != 0 {
		G = l0
		H = c7
		ak = l2
		r = c
		t = e
		I = l
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+32))
	if c9 != 0 {
		goto ab
	}
	dz = l0
	b2 = c8
	dA = l2
	U = c
	dB = e
	dC = ac
	b3 = aI
	dD = h
	dE = i
	dF = l
	ea = g
ac:
	gl = *(*int32)(unsafe.Add(a, uint32(U)+156))
	if dC == gl {
		goto ad
	}
	dM = b2
ae:
	m.StepsLeft = b - 1
	Fn13215(m, U+12, dM)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	p = dz
	W = dA
	q = U
	E = dB
	X = dD
	Y = dE
	F = dF
	ab = ea
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+364))
	if d6 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	gN = Fn13216(m, p, q+344, X, Y, base.I32_wrap_i64(ab))
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	G = p
	H = gN
	ak = W
	r = q
	t = E
	I = F
y:
	switch H {
	case 0:
		u = r
		d = t
		al = I
		goto k
	case 1:
		goto ag
	default:
	}
ah:
	gR = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if gR != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = H
	gV = *(*int32)(unsafe.Add(a, uint32(G)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+16)))
	if gW&1 == 0 {
		u = r
		d = t
		al = I
		goto k
	}
	switch H - 100 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	if H == 516 {
		az = 8874608
		goto r
	}
	cn = H & 255
	if base.B2i32(28 < uint32(cn))|int32(1)<<(uint(cn)%32)&21037060 != 0 {
		az = 8536113
		goto r
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[27])))
	az = gX
r:
	m.StepsLeft = b - 1
	Fn12364(m, G, az, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	u = r
	d = t
	al = I
k:
	m.StepsLeft = b - 1
	Fn13218(m, u+40)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+344))
	if d8 != 0 {
		goto al
	}
am:
	n = *(*int32)(unsafe.Add(a, uint32(u)+364))
	if n == 0 {
		goto s
	}
	if d == 0 {
		goto K
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(hh) <= uint32(n) {
		goto L
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(hi) <= uint32(n) {
		goto an
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(n) < uint32(hk) {
		goto L
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(n))) = hl
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = n
s:
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = al
	aA = u
q:
	m.G0 = aA + 368
	m.StepsLeft = b
	return
G:
	if cs&1 != 0 {
		h = 0
		goto u
	}
	m.StepsLeft = b - 1
	ef = Fn12244(m, an, 1)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg == 0 {
		h = ef
		goto u
	}
a:
	m.StepsLeft = b
	return
H:
	if cu&1 != 0 {
		ap = o
		goto v
	}
	m.StepsLeft = b - 1
	ej = Fn12244(m, ao, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ap = ej
	goto v
I:
	if cw&1 != 0 {
		J = o
		goto w
	}
	m.StepsLeft = b - 1
	en = Fn12244(m, aq, 1)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	J = en
	goto w
R:
	hy = *(*int64)(unsafe.Add(a, uint32(K)))
	Z = hy
	goto d
S:
	cp = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(cp, float64(-9.223372036854775e+18)) != 0 {
		goto ao
	}
	if base.F64_gt(cp, float64(9.223372036854775e+18)) != 0 {
		goto ap
	}
	Z = base.I64_trunc_sat_f64_s(cp)
	goto d
ao:
	Z = int64(-9223372036854775807 - 1)
	goto d
ap:
	Z = 9223372036854775807
	goto d
J:
	if cz&1 != 0 {
		i = o
		goto x
	}
	m.StepsLeft = b - 1
	ex = Fn12244(m, as, 1)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	i = ex
	goto x
T:
	hA = *(*int64)(unsafe.Add(a, uint32(L)))
	g = hA
	goto e
U:
	cq = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(cq, float64(-9.223372036854775e+18)) != 0 {
		goto aq
	}
	if base.F64_gt(cq, float64(9.223372036854775e+18)) != 0 {
		goto ar
	}
	g = base.I64_trunc_sat_f64_s(cq)
	goto e
aq:
	g = int64(-9223372036854775807 - 1)
	goto e
ar:
	g = 9223372036854775807
	goto e
V:
	hC = *(*int64)(unsafe.Add(a, uint32(N)))
	aa = hC
	goto f
W:
	cr = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_lt(cr, float64(-9.223372036854775e+18)) != 0 {
		goto as
	}
	if base.F64_gt(cr, float64(9.223372036854775e+18)) != 0 {
		goto at
	}
	aa = base.I64_trunc_sat_f64_s(cr)
	goto f
as:
	aa = int64(-9223372036854775807 - 1)
	goto f
at:
	aa = 9223372036854775807
	goto f
X:
	bs = 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB <= 0 {
		aH = bs
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aB != 1 {
		goto au
	}
	bw = bs
	cH = o
av:
	aG = *(*int32)(unsafe.Add(a, uint32(cD+cH<<4)+4))
	if aG == 0 {
		aH = bw
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	if eU != 0 {
		goto aw
	}
	cI = bw
ax:
	aH = cI
z:
	*(*uint8)(unsafe.Add(a, uint32(e)+91)) = uint8(aH)
	goto Y
au:
	aC = cD + 20
	bt = bs
	cE = o
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC-16)))
	if aD != 0 {
		goto az
	}
	bu = bt
aA:
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aE != 0 {
		goto aB
	}
	aF = bu
aC:
	bv = cE + 2
	if aB&2147483646 != bv {
		aC = aC + 32
		bt = aF
		cE = bv
		goto ay
	}
	if aB&1 == 0 {
		aH = aF
		goto z
	}
	bw = aF
	cH = bv
	goto av
az:
	eM = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+9)))
	if eO != 0 {
		goto aD
	}
	cF = bt
aE:
	bu = cF
	goto aA
aD:
	cF = 0
	goto aE
aB:
	eP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+9)))
	if eR != 0 {
		goto aF
	}
	cG = bu
aG:
	aF = cG
	goto aC
aF:
	cG = 0
	goto aG
aw:
	cI = 0
	goto ax
A:
	dN = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	if dN == 0 {
		p = l0
		W = l2
		q = c
		E = e
		X = h
		Y = i
		F = l
		ab = g
		goto g
	}
	dO = c + 340
	gx = *(*int32)(unsafe.Add(a, uint32(c)+344))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+348))
	bg = gx
	b9 = gy
	ah = dN
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if 0 < dP {
		goto aI
	}
	d3 = bg
	d4 = b9
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if d5 != 0 {
		bg = d3
		b9 = d4
		ah = d5
		goto aH
	}
	p = l0
	W = l2
	q = c
	E = e
	X = h
	Y = i
	F = l
	ab = g
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = j
	b7 = j
	b8 = 0
	goto A
Z:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	switch eY {
	case 0:
	default:
		p = l0
		W = l2
		q = c
		E = e
		X = h
		Y = i
		F = l
		ab = g
		goto g
	case 2:
		goto aK
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if cM == 0 {
		goto M
	}
	by = cM
	bz = J
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bA == cN {
		goto aM
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[28]))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[28]))))
	if e8 != e9 {
		goto M
	}
aN:
	cO = 1
	by = by + cO
	bz = bz + cO
	goto aL
aK:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = eZ & -2097153
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cL
	m.StepsLeft = b - 1
	Fn12879(m, c+40, aJ, cL)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if e2 != 0 {
		goto aO
	}
	bx = e1
aP:
	if bx != 0 {
		G = l0
		H = bx
		ak = l2
		r = c
		t = e
		I = l
		goto y
	}
	m.StepsLeft = b - 1
	e3 = Fn12707(m, c+12, aJ)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	p = l0
	W = l2
	q = c
	E = e
	X = h
	Y = i
	F = l
	ab = g
	goto g
aO:
	bx = 7
	goto aP
l:
	fe = int32(*(*int16)(unsafe.Add(a, uint32(j)+32)))
	if v != fe {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if aN == 0 {
		goto B
	}
	cQ = j + 32
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cQ == ff {
		goto aQ
	}
	bD = aN
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if aO == 0 {
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if fg != cQ {
		bD = aO
		goto aR
	}
	aP = aO
	cR = bD + 12
aS:
	fh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(cR))) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = aP
	fj = *(*int32)(unsafe.Add(a, uint32(c)+348))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fj + 1
B:
	fk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	fl = Fn12708(m, c+12, fk)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+308))
	cS = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if cS != 0 {
		goto aT
	}
aU:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if cW != 0 {
		goto aV
	}
aW:
	c0 = 1
	bK = *(*int32)(unsafe.Add(a, uint32(c)+308))
	fs = int32(*(*int16)(unsafe.Add(a, uint32(bK)+34)))
	if fs <= 0 {
		b7 = bK
		b8 = c0
		goto A
	}
	bL = 8
	c1 = 0
	s = bK
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ft+bL))))
	if bM == 0 {
		w = s
		goto m
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+43)))
	if fu != 0 {
		w = s
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if bN == 0 {
		w = s
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fv < bM {
		w = s
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bN+bM<<4-8)))
	if c2 == 0 {
		w = s
		goto m
	}
	m.StepsLeft = b - 1
	fw = Fn12416(m, c+12, c2)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+308))
	w = fy
m:
	c3 = c1 + 1
	fz = int32(*(*int16)(unsafe.Add(a, uint32(w)+34)))
	if c3 < fz {
		bL = bL + 12
		c1 = c3
		s = w
		goto aX
	}
	b7 = w
	b8 = c0
	goto A
N:
	fb = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = aM
	fd = *(*int32)(unsafe.Add(a, uint32(c)+348))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fd + 1
	goto l
aY:
	bC = aK
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if aL == 0 {
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fa != bB {
		bC = aL
		goto aZ
	}
	aM = aL
	cP = bC + 12
	goto N
aM:
	if bA != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = j
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if e5 <= v {
		goto l
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e6+v*12)))
	if bB == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if aK == 0 {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if e7 != bB {
		goto aY
	}
	aM = aK
	cP = c + 340
	goto N
aQ:
	aP = aN
	cR = c + 340
	goto aS
aT:
	bE = cS
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+40))
	if bF == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cT <= 0 {
		goto n
	}
	aQ = cT
	bG = bF + 8
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cU != 0 {
		goto a2
	}
	if aQ < 2 {
		goto n
	}
a3:
	aQ = aQ - 1
	bG = bG + 16
	goto a1
n:
	cV = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if cV != 0 {
		bE = cV
		goto a0
	}
	goto aU
a2:
	m.StepsLeft = b - 1
	fo = Fn12416(m, c+12, cU)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != 0 {
		goto n
	}
	if 1 < aQ {
		goto a3
	}
	goto n
aV:
	bH = cW
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+40))
	if bI == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cX <= 0 {
		goto o
	}
	aR = cX
	bJ = bI + 8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cY != 0 {
		goto a6
	}
	if aR < 2 {
		goto o
	}
a7:
	aR = aR - 1
	bJ = bJ + 16
	goto a5
o:
	cZ = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if cZ != 0 {
		bH = cZ
		goto a4
	}
	goto aW
a6:
	m.StepsLeft = b - 1
	fq = Fn12416(m, c+12, cY)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq != 0 {
		goto o
	}
	if 1 < aR {
		goto a7
	}
	goto o
aa:
	c5 = c + 12
	fA = *(*int32)(unsafe.Add(a, uint32(c4)+40))
	m.StepsLeft = b - 1
	fB = Fn12708(m, c5, fA)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+312))
	c6 = *(*int32)(unsafe.Add(a, uint32(fD)+36))
	if c6 == 0 {
		p = l0
		W = l2
		q = c
		E = e
		X = h
		Y = i
		F = l
		ab = g
		goto g
	}
	m.StepsLeft = b - 1
	fE = Fn12416(m, c5, c6)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	p = l0
	W = l2
	q = c
	E = e
	X = h
	Y = i
	F = l
	ab = g
	goto g
ab:
	fH = l0
	fI = l2
	f = c
	ad = c9
	fJ = e
	da = ac
	bO = c + 340
	O = aI
	fK = h
	fL = i
	fM = l
	hE = g
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if av == 0 {
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+23)))
	if fO&1 != 0 {
		goto a9
	}
	dg = av + 52
ba:
	fR = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.StepsLeft = b - 1
	fS = Fn12412(m, f+40, 0, fN, fR)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != da {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if dh != 0 {
		goto bb
	}
bc:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if aZ == 0 {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if dp <= 0 {
		goto C
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+344))
	bW = 0
	Q = f3
	ae = dp
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		af = Q
		R = ae
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+4+bW<<2)))
	if a0 == 0 {
		af = Q
		R = ae
		goto h
	}
	a1 = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a0))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a1+O))))
	if bX == dq {
		goto bf
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[28]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[28]))))
	if f9 != ga {
		af = Q
		R = ae
		goto h
	}
bg:
	a1 = a1 + 1
	goto be
bh:
	gk = *(*int32)(unsafe.Add(a, uint32(f)+316))
	dz = fH
	b2 = gk
	dA = fI
	U = f
	dB = fJ
	dC = da
	b3 = O
	dD = fK
	dE = fL
	dF = fM
	ea = hE
	goto ac
p:
	dy = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	if dy != 0 {
		ad = dy
		goto a8
	}
	goto bh
a9:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	db = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if dc == 0 {
		goto bi
	}
	bP = db + 12
	dd = -1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = dd + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if fQ != dc {
		bP = bP + 16
		dd = de
		goto bj
	}
	df = de
bk:
	dg = db + df<<4
	goto ba
bi:
	df = -32768
	goto bk
bb:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+348))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+344))
	bQ = dh
	aS = fV
	aT = fU
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if aU == 0 {
		bU = aS
		bV = aT
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(aU)))
	if di <= 0 {
		bU = aS
		bV = aT
		goto D
	}
	bR = 0
	x = aS
	P = di
	y = aT
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		z = x
		A = P
		B = y
		goto b
	}
	dj = aU + 8 + bR<<4
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+9)))
	if fW&3 != 0 {
		z = x
		A = P
		B = y
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if aV == 0 {
		z = x
		A = P
		B = y
		goto b
	}
	aW = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aW+aV))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aW+O))))
	if bS == dk {
		goto bo
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[28]))))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[28]))))
	if f1 != f2 {
		z = x
		A = P
		B = y
		goto b
	}
bp:
	aW = aW + 1
	goto bn
D:
	do = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if do != 0 {
		bQ = do
		aS = bU
		aT = bV
		goto bl
	}
	goto bc
bq:
	bU = z
	bV = B
	goto D
b:
	dn = bR + 1
	if dn < A {
		bR = dn
		x = z
		P = A
		y = B
		goto bm
	}
	goto bq
bo:
	if bS != 0 {
		goto bp
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+340))
	if aX == 0 {
		z = x
		A = P
		B = y
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aV != fX {
		goto br
	}
	aw = aX
	dl = bO
bs:
	fZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(dl))) = fZ
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = x
	dm = y + 1
	*(*int32)(unsafe.Add(a, uint32(f)+348)) = dm
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = aw
	f0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	z = aw
	A = f0
	B = dm
	goto b
br:
	bT = aX
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if aY == 0 {
		z = x
		A = P
		B = y
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fY != aV {
		bT = aY
		goto bt
	}
	aw = aY
	dl = bT + 12
	goto bs
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a4 == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a4)))
	if dt <= 0 {
		goto p
	}
	gb = *(*int32)(unsafe.Add(a, uint32(f)+344))
	bZ = 0
	C = gb
	S = dt
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		T = C
		D = S
		goto c
	}
	du = a4 + 8 + bZ<<4
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(du)+9)))
	if gc&3 != 0 {
		T = C
		D = S
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if a5 == 0 {
		T = C
		D = S
		goto c
	}
	a6 = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a6+O))))
	if b0 == dv {
		goto bw
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[28]))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[28]))))
	if gi != gj {
		T = C
		D = S
		goto c
	}
bx:
	a6 = a6 + 1
	goto bv
h:
	ds = bW + 1
	if ds < R {
		bW = ds
		Q = af
		ae = R
		goto bd
	}
	goto C
bf:
	if bX != 0 {
		goto bg
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+340))
	if a2 == 0 {
		af = Q
		R = ae
		goto h
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a0 != f4 {
		goto by
	}
	ax = a2
	dr = bO
bz:
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(dr))) = f6
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = Q
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+348))
	*(*int32)(unsafe.Add(a, uint32(f)+348)) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = ax
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	af = ax
	R = f8
	goto h
by:
	bY = a2
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if a3 == 0 {
		af = Q
		R = ae
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if f5 != a0 {
		bY = a3
		goto bA
	}
	ax = a3
	dr = bY + 12
	goto bz
c:
	dx = bZ + 1
	if dx < D {
		bZ = dx
		C = T
		S = D
		goto bu
	}
	goto p
bw:
	if b0 != 0 {
		goto bx
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+340))
	if a7 == 0 {
		T = C
		D = S
		goto c
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a5 != gd {
		goto bB
	}
	ay = a7
	dw = bO
bC:
	gf = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(dw))) = gf
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = C
	gg = *(*int32)(unsafe.Add(a, uint32(f)+348))
	*(*int32)(unsafe.Add(a, uint32(f)+348)) = gg + 1
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = ay
	gh = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = ay
	D = gh
	goto c
bB:
	b1 = a7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if a8 == 0 {
		T = C
		D = S
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ge != a5 {
		b1 = a8
		goto bD
	}
	ay = a8
	dw = b1 + 12
	goto bC
ad:
	a9 = U + 344
	dG = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if ba == dG {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dH <= 0 {
		goto E
	}
	dI = U + 340
	b4 = dG
	ag = dH
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		V = ag
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba+4+b4<<2)))
	if bb == 0 {
		V = ag
		goto i
	}
	bc = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bb))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bc+b3))))
	if b5 == dJ {
		goto bG
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[28]))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[28]))))
	if gt != gu {
		V = ag
		goto i
	}
bH:
	bc = bc + 1
	goto bF
E:
	gv = *(*int32)(unsafe.Add(a, uint32(U)+316))
	dM = gv
	goto ae
i:
	dL = b4 + 1
	if dL < V {
		b4 = dL
		ag = V
		goto bE
	}
	goto E
bG:
	if b5 != 0 {
		goto bH
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dI)))
	if bd == 0 {
		V = ag
		goto i
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bb != gm {
		goto bI
	}
	bf = bd
	dK = dI
bJ:
	gp = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(dK))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = gq + 1
	gr = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = gr
	*(*int32)(unsafe.Add(a, uint32(a9))) = bf
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	V = gs
	goto i
bI:
	b6 = bd
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if be == 0 {
		V = ag
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(be)))
	if gn != bb {
		b6 = be
		goto bK
	}
	bf = be
	dK = b6 + 12
	goto bJ
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dR = bg
	ca = bg
	bh = 0
	cb = b9
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 0 {
		goto t
	}
	cc = ah + 36 + bh<<3
	gz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gz != v {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if bi == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cc != gA {
		goto bM
	}
	ai = bi
	dS = dO
bN:
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(dS))) = gC
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = ai
	dT = cb + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = dT
	dU = ai
	ce = ai
	cf = dT
bO:
	if dQ == 0 {
		goto j
	}
	cg = J
	ch = dQ
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ci == dV {
		goto bQ
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[28]))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[28]))))
	if gI != gJ {
		goto j
	}
bR:
	d0 = 1
	cg = cg + d0
	ch = ch + d0
	goto bP
bS:
	d3 = cl
	d4 = cm
	goto aJ
t:
	dU = dR
	ce = ca
	cf = cb
	goto bO
bM:
	cd = bi
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if bj == 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if gB != cc {
		cd = bj
		goto bT
	}
	ai = bj
	dS = cd + 12
	goto bN
O:
	d2 = bh + 1
	if d2 < dP {
		dR = cl
		ca = d1
		bh = d2
		cb = cm
		goto bL
	}
	goto bS
j:
	cl = dU
	d1 = ce
	cm = cf
	goto O
bQ:
	if ci != 0 {
		goto bR
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ah+bh<<3)+40))
	dW = 0
	if base.B2i32(bk == dW)|base.B2i32(aI == dW) != 0 {
		goto j
	}
	bl = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bk))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bl+aI))))
	if cj == dX {
		goto bV
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[28]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[28]))))
	if gG != gH {
		goto j
	}
bW:
	bl = bl + 1
	goto bU
bV:
	if cj != 0 {
		goto bW
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if bm == 0 {
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bk != gD {
		goto bX
	}
	aj = bm
	dY = dO
bY:
	gF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(dY))) = gF
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = aj
	dZ = cf + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = dZ
	cl = aj
	d1 = aj
	cm = dZ
	goto O
bX:
	ck = bm
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if bn == 0 {
		goto j
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gE != bk {
		ck = bn
		goto bZ
	}
	aj = bn
	dY = ck + 12
	goto bY
af:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d7
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	gL = Fn12294(m, gK, d6, -1, d7, -1)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	u = q
	d = E
	al = F
	goto k
ag:
	hF = *(*int64)(unsafe.Add(a, uint32(t)+32))
	if hF&268435457 != 1 {
		goto ah
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	Fn12375(m, G, gP)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	u = r
	d = t
	al = I
	goto k
ai:
	gS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	m.StepsLeft = b - 1
	Fn13217(m, G, 9076941, gS, gT, r+40)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	u = r
	d = t
	al = I
	goto k
ak:
	az = 8711604
	goto r
aj:
	az = 8711348
	goto r
al:
	k = d8
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d == 0 {
		goto P
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g0) <= uint32(k) {
		goto Q
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(g1) <= uint32(k) {
		goto b1
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(k) < uint32(g3) {
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = k
F:
	if d9 != 0 {
		k = d9
		goto b0
	}
	goto am
P:
	g7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if g7 != 0 {
		goto b2
	}
b3:
	hf = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[hf].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto F
Q:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if g5 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn12231(m, d, k)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto F
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(k))) = g2
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = k
	goto F
b2:
	g8 = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = 57636660
	hc = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hc - g9
	hd = 57636696
	he = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = he - 1
	goto b3
K:
	ho = *(*int32)(unsafe.Add(a, _consts[18]))
	if ho != 0 {
		goto b4
	}
b5:
	hw = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto s
L:
	hm = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if hm == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn12231(m, d, n)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto s
an:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(n))) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = n
	goto s
b4:
	hp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	hq = m.T0[hp].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = 57636660
	ht = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ht - hq
	hu = 57636696
	hv = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = hv - 1
	goto b5
}
func Fn16656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	mX = Fn16658(m, l0, bB, c, 0, mW)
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
	Fn16533(m, mZ)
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
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(bF)%32)))+uint32(_consts[29]))))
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
	na = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>23))+uint32(_consts[30]))))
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
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>23))+uint32(_consts[30]))))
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
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>23))+uint32(_consts[30]))))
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
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>23))+uint32(_consts[30]))))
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
	ne = Fn16532(m, L+12, e4)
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
	fM = Fn16658(m, q, ah, e, 0, f)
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
	cy = Fn16591(m, P+cx)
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
	nC = Fn16532(m, u+8, cA)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	ha = nC
aV:
	m.StepsLeft = b - 1
	hb = Fn16610(m, ai, l, v, q, e, ha)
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
	Fn16533(m, hc)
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
	nL = Fn16566(m, f, q, e, a2, hd)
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
	Fn16593(m, f, l0, d)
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
	nv = Fn16604(m, ai, f, v, q, e, a0)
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
	nx = Fn16605(m, ai, f, v, q, e, u+12)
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
	Fn16533(m, i6)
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
	nU = Fn16532(m, k+8, jB)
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
	n4 = Fn16658(m, l0, j, c, kn, j+jy<<2)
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
	oo = Fn16532(m, k+8, d8)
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
func Fn16731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, jg, i, dl, dm, dn, O, do, dp, a5, jh, a6, dq, P, a7, dr int32
	var ds, aa, ab, dt, du, a8, Q, dv, dw, dx, a9, ba, dy, ji, dz, bb int32
	var bc, dA, bd, be, dB, ac, ad, jj, bf, jk, dC, jl, dD, jm, dE, dF int32
	var dG, dH, dI, ae, bg, af, bh, ag, jn, dJ, jo, dK, jp, bi, jq, dL int32
	var dM, dN, bj, bk, dO, jr, dP, dQ, js, jt, dR, ju, bl, jv, dS, jw int32
	var jx, dT, dU, dV, w, jy, bm, bn, dW, bo, bp, ah, dX, C, dY, jz int32
	var bq, br, dZ, d0, bs, bt, d1, jA, jB, x, d2, d, y, c, d3, d4 int32
	var d5, d6, d7, d8, e, bu, d9, ea, ai, g, R, k, bv, S, jC, bw int32
	var aj, eb, bx, ec, ed, ee, ef, eg, by, eh, ei, ej, ek, el, em, bz int32
	var en, bA, eo, D, E, ep, eq, er, es, bB, et, eu, ev, ew, ex, ey int32
	var ez, eA, bC, bD, bE, bF, ak, eB, eC, bG, eD, eE, eF, eG, eH, eI int32
	var eJ, bH, eK, eL, al, bI, eM, eN, eO, eP, am, l, eQ, n, jD, bJ int32
	var jE, eR, jF, eS, jG, eT, jH, eU, jI, eV, jJ, eW, eX, eY, eZ, bK int32
	var bL, e0, an, bM, ao, ap, e1, e2, T, U, jK, jL, jM, e3, jN, bN int32
	var bO, e4, bP, e5, e6, e7, e8, e9, aq, fa, o, bQ, fb, bR, fc, fd int32
	var fe, jO, jP, z, bS, V, W, f, ff, ar, as, at, fg, bT, fh, fi int32
	var fj, bU, fk, fl, fm, fn, bV, bW, fo, fp, fq, fr, fs, ft, fu, bX int32
	var fv, fw, fx, fy, au, fz, fA, fB, fC, fD, bY, fE, bZ, fF, b0, fG int32
	var fH, av, fI, fJ, h, fK, fL, aw, F, fM, fN, fO, b1, b2, fP, fQ int32
	var b3, b4, b5, fR, fS, G, fT, H, fU, b6, fV, jQ, fW, jR, jS, fX int32
	var fY, fZ, f0, b7, b8, f1, b9, f2, ax, ay, f3, ca, f4, f5, f6, cb int32
	var cc, f7, f8, f9, ga, cd, ce, gb, gc, az, gd, aA, ge, gf, gg, gh int32
	var gi, gj, gk, gl, cf, cg, gm, aB, gn, gp, jT, I, ch, aC, p, ci int32
	var X, jU, cj, aD, gq, ck, gr, gs, gt, gu, gv, cl, gw, gx, gy, gz int32
	var gA, gB, cm, gC, cn, gD, J, K, gE, gF, gG, gH, co, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, cp, cq, cr, cs, aE, gQ, gR, ct, gS, gT, gU int32
	var gV, gW, gX, gY, cu, gZ, g0, aF, cv, g1, g2, g3, g4, aG, q, g5 int32
	var r, jV, cw, jW, g6, jX, g7, jY, g8, jZ, g9, j0, ha, j1, hb, hc int32
	var hd, he, cx, cy, aH, cz, j2, cA, hf, A, hg, hh, cB, cC, hi, cD int32
	var hj, hk, hl, hm, aI, hn, ho, cE, hp, hq, hr, cF, hs, ht, hu, cG int32
	var Y, cH, aJ, cI, hv, hw, hx, hy, aK, hz, hA, hB, aL, cJ, hC, hD int32
	var cK, L, hE, N, hF, cL, hG, j3, hH, j4, j5, hI, hJ, hK, hL, cM int32
	var cN, cO, aM, hM, cP, hN, hO, hP, cQ, cR, hQ, hR, hS, hT, cS, cT int32
	var hU, hV, aN, hW, aO, hX, hY, hZ, h0, h1, h2, h3, h4, cU, cV, h5 int32
	var aP, h6, aQ, cW, j6, h7, aR, B, j7, j8, j, j9, h8, h9, cX, aS int32
	var ia, aT, ib, ic, id, ie, aU, ig, cY, ih, aV, ii, ij, aW, s, ik int32
	var t, ka, cZ, kb, il, kc, im, kd, in, ke, io, kf, ip, kg, iq, ir int32
	var is, it, c0, c1, iu, kh, iv, iw, ix, ki, c2, kj, c3, iy, c4, iz int32
	var iA, iB, iC, u, aX, iD, iE, aY, aZ, a0, iF, c5, iG, iH, iI, c6 int32
	var iJ, iK, iL, iM, c7, c8, iN, iO, iP, iQ, iR, iS, iT, c9, iU, iV int32
	var iW, iX, iY, da, db, dc, iZ, i0, i1, i2, v, dd, i3, de, df, i4 int32
	var kk, i5, i6, dg, i7, dh, di, i8, a1, a2, kl, dj, km, i9, kn, ja int32
	var ko, jb, jc, dk, jd, je, kp, Z, jf, kq, a3 int32
	_ = jL
	a4 = 0
	jg = m.G0
	i = jg - 160
	m.G0 = i
	dl = 1
	dm = l3 - dl
	dn = l2 + dm<<2
	O = *(*int32)(unsafe.Add(a, uint32(dn)))
	if uint32(O) < 256 {
		goto D
	}
	do = 9
E:
	if uint32(O) < 16777216 {
		goto F
	}
	dp = 25
G:
	if uint32(O) < 65536 {
		goto H
	}
	a5 = dp
I:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(a5)%32)))+uint32(_consts[29]))))
	a6 = a5 + jh
	dq = 34 - a6
	P = l3<<5 - dq
	if uint32(P) < uint32(l4) {
		goto J
	}
	if a6 == 2 {
		goto K
	}
	if l3 != 1 {
		goto L
	}
	dR = 0
M:
	ju = *(*int32)(unsafe.Add(a, uint32(dn+dR)))
	bl = int32(int64(O<<(uint(dq)%32)) | int64(int32(uint32(ju)>>(uint(a6-2)%32))))
N:
	if 16777216 <= uint32(P) {
		goto O
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>24))+uint32(_consts[31]))))
	dT = 8
	dU = base.I32_div_u_s(jx|P<<(uint(dT)%32), l4)
	dV = dU & 255
	w = int32(uint32(dU) >> (uint(dT) % 32))
P:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[32]))))
	bm = jy | 256
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	bn = l4 - 1
	if 9 <= uint32(w) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(bm) >> (uint(8-w) % 32))
	bq = w
	br = 0
R:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	dZ = 2
	d0 = l3 + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(l4), float64(0.585)), float64(0.03125))) + dZ
	bs = l3 + 1
	bt = d0<<3 + bs<<(uint(dZ)%32)
	if uint32(bt) <= 32512 {
		goto S
	}
	m.StepsLeft = b - 1
	jA = Fn16532(m, i+12, bt)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	x = jA
T:
	d2 = 2
	d = x + bs<<(uint(d2)%32)
	y = d + d0<<(uint(d2)%32)
	if br == 0 {
		goto U
	}
	if l1 != 0 {
		goto V
	}
	c = x
W:
	d3 = c - 4
	d4 = 1
	d5 = l3 + d4
	d6 = 2
	d7 = x + l3<<(uint(d6)%32)
	d8 = bq
	e = d4
	bu = br
	d9 = l4*w - bq
	ea = a4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = d9 - d8*bn
	g = int32(uint32(ai) >> 5)
	R = l3 - g
	k = ai & 31
	if k != 0 {
		goto Y
	}
	if l3 == g {
		goto h
	}
	bE = l2 + g<<2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = R - 1
	if ak == 0 {
		goto Z
	}
	eB = ak & 7
	if eB == 0 {
		goto aa
	}
	eC = eB
	bG = c
	eD = bF
	eE = ak
	eF = bE
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eD
	eG = 1
	eH = eE - eG
	eI = 4
	eJ = bG + eI
	bH = eF + eI
	eK = *(*int32)(unsafe.Add(a, uint32(bH)))
	eL = eC - eG
	if eL != 0 {
		eC = eL
		bG = eJ
		eD = eK
		eE = eH
		eF = bH
		goto ab
	}
	al = eJ
	bI = eK
	eM = eH
	eN = bH
ac:
	if uint32(l3-d6-g) < 7 {
		bK = al
		bL = bI
		goto i
	}
	eO = bI
	eP = eM
	am = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = al + am
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	eQ = 4
	n = am + eN
	jD = *(*int32)(unsafe.Add(a, uint32(n+eQ)))
	*(*int32)(unsafe.Add(a, uint32(l+eQ))) = jD
	bJ = 8
	jE = *(*int32)(unsafe.Add(a, uint32(n+bJ)))
	*(*int32)(unsafe.Add(a, uint32(l+bJ))) = jE
	eR = 12
	jF = *(*int32)(unsafe.Add(a, uint32(n+eR)))
	*(*int32)(unsafe.Add(a, uint32(l+eR))) = jF
	eS = 16
	jG = *(*int32)(unsafe.Add(a, uint32(n+eS)))
	*(*int32)(unsafe.Add(a, uint32(l+eS))) = jG
	eT = 20
	jH = *(*int32)(unsafe.Add(a, uint32(n+eT)))
	*(*int32)(unsafe.Add(a, uint32(l+eT))) = jH
	eU = 24
	jI = *(*int32)(unsafe.Add(a, uint32(n+eU)))
	*(*int32)(unsafe.Add(a, uint32(l+eU))) = jI
	eV = 28
	jJ = *(*int32)(unsafe.Add(a, uint32(n+eV)))
	*(*int32)(unsafe.Add(a, uint32(l+eV))) = jJ
	eW = 32
	eX = am + eW
	eY = *(*int32)(unsafe.Add(a, uint32(n+eW)))
	eZ = eP - bJ
	if eZ != 0 {
		eO = eY
		eP = eZ
		am = eX
		goto ad
	}
	bK = al + eX
	bL = eY
i:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
h:
	e0 = *(*int32)(unsafe.Add(a, uint32(c+R<<2-4)))
	if e0 != 0 {
		goto ae
	}
	an = -1
af:
	bM = 2
	ao = g << (uint(bM) % 32)
	ap = base.B2i32(e0 == 0)
	e1 = (l3 - ap) << (uint(bM) % 32)
	e2 = e1 - ao
	T = R - ap
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	U = Fn16729(m, y, l0, e, bn, d)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jL = Fn16566(m, d, y, U, l0, e)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	e3 = e + U
	jN = *(*int32)(unsafe.Add(a, uint32(d+e3<<2-4)))
	bN = e3 - base.B2i32(jN == 0)
	if T < bN {
		goto j
	}
	if bN != T {
		goto ah
	}
	bO = x + l3<<3 + (an<<(uint(bM)%32) - ao)
	e4 = d5 - ap - g
	bP = d3 + e2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = 1
	e6 = e4 - e5
	if e6 <= 0 {
		goto aj
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	e9 = 4
	if e7 == e8 {
		bO = bO - e9
		e4 = e6
		bP = bP - e9
		goto ai
	}
	if uint32(e7) < uint32(e8) {
		goto j
	}
	o = T
	bQ = 0
k:
	fb = 1
	bR = 5
	fc = int32(uint32(ai-fb) >> (uint(bR) % 32))
	fd = fc + fb
	fe = i + 16 + bu<<2
	jO = *(*int32)(unsafe.Add(a, uint32(fe-4)))
	jP = *(*int32)(unsafe.Add(a, uint32(fe)))
	z = jO - jP
	bS = ai - z
	V = int32(uint32(bS) >> (uint(bR) % 32))
	W = fd - V
	f = int32(uint32(z) >> (uint(bR) % 32))
	if bQ != 0 {
		I = f
		ch = 0
		aC = 0
		goto l
	}
	if o == 0 {
		goto d
	}
	ff = 0
	if o != 1 {
		goto ak
	}
	fs = c
	ft = c
	fu = d
	bX = ff
al:
	fv = *(*int32)(unsafe.Add(a, uint32(ft)))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)))
	fx = fv - fw
	*(*int32)(unsafe.Add(a, uint32(fs))) = fx - bX
	fy = base.B2i32(uint32(fv) < uint32(fw)) | base.B2i32(uint32(fx) < uint32(bX))
am:
	if fy == 0 {
		goto d
	}
	au = c + o<<2
	fz = d5 + an - o - g
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = fz - 1
	if fA == 0 {
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = fB - 1
	if fB == 0 {
		au = au + 4
		fz = fA
		goto an
	}
d:
	fC = l3 + f + an
	fD = 2
	bY = fC << (uint(fD) % 32)
	fE = (fC-g)<<(uint(fD)%32) + 4
	bZ = d3 - ao
	fF = ao - bY
	b0 = l3 + 3 - ap - g
	fG = T
	fH = e2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	fI = fF + av
	fJ = fE - av
	h = fG - 1
	fK = fH - av
	fL = fK + c
	aw = *(*int32)(unsafe.Add(a, uint32(fL)))
	if aw == 0 {
		fE = fJ
		bZ = bZ - av
		fF = fI
		b0 = b0 + 3
		fG = h
		fH = fK
		goto ao
	}
	F = z & 31
	if F == 0 {
		goto ap
	}
	f1 = h + f
	b9 = 1
	f2 = 2
	ax = h + b9
	ay = 32 - F
	f3 = ax << (uint(f2) % 32)
	ca = c + f<<(uint(f2)%32) + f3
	f4 = c + f3
	f5 = f4 - 4
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cb = f6 << (uint(F) % 32)
	cc = ax - b9
	if cc == 0 {
		cf = cb
		cg = ca
		goto m
	}
	if cc&1 != 0 {
		goto aq
	}
	ga = f5
	cd = cb
	ce = ca
	gb = cc
ar:
	if ax == 2 {
		cf = cd
		cg = ce
		goto m
	}
	gc = 8
	az = ga - gc
	gd = cd
	aA = ce - gc
	ge = gb
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = 4
	gg = *(*int32)(unsafe.Add(a, uint32(az+gf)))
	*(*int32)(unsafe.Add(a, uint32(aA+gf))) = gd | int32(uint32(gg)>>(uint(ay)%32))
	gh = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = int32(int64(gg<<(uint(F)%32)) | int64(int32(uint32(gh)>>(uint(ay)%32))))
	gi = 8
	gj = aA - gi
	gk = gh << (uint(F) % 32)
	gl = ge - 2
	if gl != 0 {
		az = az - gi
		gd = gk
		aA = gj
		ge = gl
		goto as
	}
	cf = gk
	cg = gj + 8
m:
	*(*int32)(unsafe.Add(a, uint32(cg-4))) = cf
	gm = int32(uint32(f6) >> (uint(ay) % 32))
	if gm == 0 {
		aB = f1 + b9
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(fJ+c))) = gm
	aB = f1 + 2
n:
	gn = c + f<<2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if W-1 <= f {
		I = aB
		ch = gp
		aC = ea
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	I = aB
	ch = gp
	aC = jT
l:
	p = bS & 31
	if p != 0 {
		goto at
	}
	if V == fd {
		goto o
	}
	cr = l2 + V<<2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aE = W - 1
	if aE == 0 {
		goto au
	}
	gQ = aE & 7
	if gQ == 0 {
		goto av
	}
	gR = 0 - gQ
	ct = c
	gS = cs
	gT = aE
	gU = cr
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gS
	gV = 1
	gW = gT - gV
	gX = 4
	gY = ct + gX
	cu = gU + gX
	gZ = *(*int32)(unsafe.Add(a, uint32(cu)))
	g0 = gR + gV
	if g0 != 0 {
		gR = g0
		ct = gY
		gS = gZ
		gT = gW
		gU = cu
		goto aw
	}
	aF = gY
	cv = gZ
	g1 = gW
	g2 = cu
ax:
	if 4294967288 < uint32(V-fc) {
		cx = aF
		cy = cv
		goto p
	}
	g3 = cv
	g4 = g1
	aG = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = aF + aG
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	g5 = 4
	r = aG + g2
	jV = *(*int32)(unsafe.Add(a, uint32(r+g5)))
	*(*int32)(unsafe.Add(a, uint32(q+g5))) = jV
	cw = 8
	jW = *(*int32)(unsafe.Add(a, uint32(r+cw)))
	*(*int32)(unsafe.Add(a, uint32(q+cw))) = jW
	g6 = 12
	jX = *(*int32)(unsafe.Add(a, uint32(r+g6)))
	*(*int32)(unsafe.Add(a, uint32(q+g6))) = jX
	g7 = 16
	jY = *(*int32)(unsafe.Add(a, uint32(r+g7)))
	*(*int32)(unsafe.Add(a, uint32(q+g7))) = jY
	g8 = 20
	jZ = *(*int32)(unsafe.Add(a, uint32(r+g8)))
	*(*int32)(unsafe.Add(a, uint32(q+g8))) = jZ
	g9 = 24
	j0 = *(*int32)(unsafe.Add(a, uint32(r+g9)))
	*(*int32)(unsafe.Add(a, uint32(q+g9))) = j0
	ha = 28
	j1 = *(*int32)(unsafe.Add(a, uint32(r+ha)))
	*(*int32)(unsafe.Add(a, uint32(q+ha))) = j1
	hb = 32
	hc = aG + hb
	hd = *(*int32)(unsafe.Add(a, uint32(r+hb)))
	he = g4 - cw
	if he != 0 {
		g3 = hd
		g4 = he
		aG = hc
		goto ay
	}
	cx = aF + hc
	cy = hd
p:
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
o:
	aH = f << 2
	cz = c + aH
	j2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = 1
	hf = cA << (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(cz))) = j2&(hf-cA) | ch
	if f < W-cA {
		goto az
	}
aA:
	A = z & 31
	hg = int32(uint32(l4) >> 16)
	hh = l4 & 65535
	cB = y
	cC = y
	hi = U
	cD = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cC)))
	hk = 65535
	hl = hj & hk
	hm = hl * hh
	aI = 16
	hn = int32(uint32(hj) >> (uint(aI) % 32))
	ho = hn * hh
	cE = ho + hl*hg + int32(uint32(hm)>>(uint(aI)%32))
	hp = hm&hk + cD + cE<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(cB))) = hp
	hq = hn * hg
	if uint32(cE) < uint32(ho) {
		goto aC
	}
	hr = hq
aD:
	cF = int32(uint32(cE)>>(uint(aI)%32)) + hr + base.B2i32(uint32(hp) < uint32(cD))
	hs = 4
	ht = hi - 1
	if ht != 0 {
		cB = cB + hs
		cC = cC + hs
		hi = ht
		cD = cF
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(y+U<<2))) = cF
	hu = 0
	cG = U + base.B2i32(cF != hu)
	if A == hu {
		goto aE
	}
	cO = f + e
	aM = 32 - A
	hM = e << 2
	cP = l0 + aH + hM
	hN = l0 + hM
	hO = hN - 4
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cQ = hP << (uint(A) % 32)
	cR = e - 1
	if cR == 0 {
		cU = cQ
		cV = cP
		goto q
	}
	if cR&1 != 0 {
		goto aF
	}
	hT = hO
	cS = cQ
	cT = cP
	hU = cR
aG:
	if e == 2 {
		cU = cS
		cV = cT
		goto q
	}
	hV = 8
	aN = hT - hV
	hW = cS
	aO = cT - hV
	hX = hU
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = 4
	hZ = *(*int32)(unsafe.Add(a, uint32(aN+hY)))
	*(*int32)(unsafe.Add(a, uint32(aO+hY))) = hW | int32(uint32(hZ)>>(uint(aM)%32))
	h0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = int32(int64(hZ<<(uint(A)%32)) | int64(int32(uint32(h0)>>(uint(aM)%32))))
	h1 = 8
	h2 = aO - h1
	h3 = h0 << (uint(A) % 32)
	h4 = hX - 2
	if h4 != 0 {
		aN = aN - h1
		hW = h3
		aO = h2
		hX = h4
		goto aH
	}
	cU = h3
	cV = h2 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(cV-4))) = cU
	h5 = int32(uint32(hP) >> (uint(aM) % 32))
	if h5 == 0 {
		aP = cO
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+cO<<2))) = h5
	aP = cO + 1
r:
	h6 = z - 1
	aQ = int32(uint32(h6) >> 5)
	cW = l0 + aH
	j6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if I < cG {
		goto aI
	}
	aR = I - cG
	B = aQ + 1
	if aR <= B {
		goto aJ
	}
	j = aR
aK:
	if j <= B {
		goto aL
	}
aM:
	if aQ == 0 {
		goto s
	}
	h8 = aQ << 2
	if h8 == 0 {
		goto s
	}
	base.MemoryFill(m, l0, int32(255), h8)
s:
	h9 = -1
	*(*int32)(unsafe.Add(a, uint32(l0+B<<2-4))) = int32(uint32(h9) >> (uint(h6^h9) % 32))
c:
	kh = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = kh | j6
	iv = bu - 1
	if iv != 0 {
		d8 = z
		e = aP
		bu = iv
		d9 = bS
		ea = aC
		goto X
	}
	iw = I
	ix = aP
aN:
	if l5 != 0 {
		goto aO
	}
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c2 = Fn16729(m, d, l0, ix, l4, y)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if l3 < c2 {
		goto u
	}
	if l3 == c2 {
		goto aP
	}
	u = c2
aQ:
	if l1 != 0 {
		goto aR
	}
	Z = 1
e:
	jf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jf == 0 {
		a3 = Z
		goto f
	}
	m.StepsLeft = b - 1
	Fn16533(m, jf)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	a3 = Z
f:
	m.G0 = i + 160
	m.StepsLeft = b
	return a3
D:
	do = dl
	goto E
F:
	dp = 17
	goto G
H:
	a5 = do
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7 - 1
	if a7 == 0 {
		goto aT
	}
	if base.B2i32(l1 == l2)|base.B2i32(l3 < 2) != 0 {
		goto b
	}
	dG = l3 - 1
	dH = 3
	dI = dG & dH
	if uint32(dH) <= uint32(l3-2) {
		goto aU
	}
	dM = 1
aV:
	dN = dM << 2
	bj = l2 + dN
	bk = dN + l1
	dO = dI
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = jr
	dP = 4
	dQ = dO - 1
	if dQ != 0 {
		bj = bj + dP
		bk = bk + dP
		dO = dQ
		goto aW
	}
b:
	js = *(*int32)(unsafe.Add(a, uint32(l1+dm<<2)))
	a3 = l3 - base.B2i32(js == 0)
	goto f
aS:
	a3 = l3 - base.B2i32(a7 == 1)
	goto f
aT:
	dr = 1
	if l3 <= dr {
		goto aX
	}
	ds = l3
aY:
	aa = 4
	ab = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds-1 == ab {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2+aa)))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l1+aa))) = dt - du
	a8 = aa + 4
	Q = ab + du
	if dt == 0 {
		aa = a8
		ab = Q
		goto aZ
	}
	if l1 == l2 {
		goto b
	}
	dv = ab + 2
	if l3 <= dv {
		goto b
	}
	dw = l3 ^ 2
	if (dw-Q+1)&3 != 0 {
		goto a0
	}
	bc = dv
a1:
	if uint32(l3-Q-2) < 3 {
		goto b
	}
	dA = bc << 2
	bd = l2
	be = l1
	dB = l3 - bc
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = dA + be
	ad = bd + dA
	jj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = jj
	bf = 4
	jk = *(*int32)(unsafe.Add(a, uint32(ad+bf)))
	*(*int32)(unsafe.Add(a, uint32(ac+bf))) = jk
	dC = 8
	jl = *(*int32)(unsafe.Add(a, uint32(ad+dC)))
	*(*int32)(unsafe.Add(a, uint32(ac+dC))) = jl
	dD = 12
	jm = *(*int32)(unsafe.Add(a, uint32(ad+dD)))
	*(*int32)(unsafe.Add(a, uint32(ac+dD))) = jm
	dE = 16
	dF = dB - bf
	if dF != 0 {
		bd = bd + dE
		be = be + dE
		dB = dF
		goto a2
	}
	goto b
aX:
	ds = dr
	goto aY
a0:
	dx = 0
	a9 = l2 + a8
	ba = l1 + a8
	dy = dx
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ji
	dz = 4
	bb = dy - 1
	if dx-(dw-(Q-1))&3 != bb {
		a9 = a9 + dz
		ba = ba + dz
		dy = bb
		goto a3
	}
	bc = Q - bb + 1
	goto a1
aU:
	ae = 0
	bg = a4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = l1 + ae
	bh = 4
	ag = l2 + ae
	jn = *(*int32)(unsafe.Add(a, uint32(ag+bh)))
	*(*int32)(unsafe.Add(a, uint32(af+bh))) = jn
	dJ = 8
	jo = *(*int32)(unsafe.Add(a, uint32(ag+dJ)))
	*(*int32)(unsafe.Add(a, uint32(af+dJ))) = jo
	dK = 12
	jp = *(*int32)(unsafe.Add(a, uint32(ag+dK)))
	*(*int32)(unsafe.Add(a, uint32(af+dK))) = jp
	bi = 16
	jq = *(*int32)(unsafe.Add(a, uint32(ag+bi)))
	*(*int32)(unsafe.Add(a, uint32(af+bi))) = jq
	dL = bg + bh
	if dG&-4 != dL {
		ae = ae + bi
		bg = dL
		goto a4
	}
	if dI == 0 {
		goto b
	}
	dM = bg + 5
	goto aV
K:
	jt = *(*int32)(unsafe.Add(a, uint32(l2+l3<<2-8)))
	bl = jt
	goto N
L:
	dR = -4
	goto M
O:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>24))+uint32(_consts[31]))))
	dS = base.I32_div_u_s(P, l4)
	jw = base.I32_div_u_s(jv|(P-dS*l4)<<8, l4)
	dV = jw
	w = dS
	goto P
Q:
	dW = 35 - base.I32_clz(int32(uint32(bn)>>2))
	bo = i + 16 | 4
	bp = -1
	ah = w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = 1
	if uint32(dW) < uint32(ah) {
		goto a6
	}
	C = ah - dX
a7:
	*(*int32)(unsafe.Add(a, uint32(bo))) = C
	dY = bp + 1
	if 8 < uint32(C) {
		bo = bo + 4
		bp = dY
		ah = C
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(bm) >> (uint(8-C) % 32))
	if uint32(dY) < 32 {
		bq = C
		br = bp + 2
		goto R
	}
	m.StepsLeft = b - 1
	Fn16554(m, 8807163, 283, 8968710)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	C = int32(uint32(dW+ah) >> (uint(dX) % 32))
	goto a7
a:
	m.StepsLeft = b
	return 0
S:
	d1 = i - (bt+15)&-16
	m.G0 = d1
	x = d1
	goto T
U:
	iw = a4
	ix = 1
	goto aN
V:
	c = l1
	goto W
Y:
	bv = l2 + g<<2
	S = 32 - k
	jC = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = int32(uint32(jC) >> (uint(k) % 32))
	aj = R - 1
	if aj == 0 {
		bC = c
		bD = bw
		goto v
	}
	eb = aj & 3
	if eb != 0 {
		goto a8
	}
	bz = c
	en = bv
	bA = bw
	eo = aj
a9:
	if uint32(R-2) < 3 {
		bC = bz
		bD = bA
		goto v
	}
	D = bz
	E = en + 16
	ep = bA
	eq = eo
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 12
	es = *(*int32)(unsafe.Add(a, uint32(E-er)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(int64(es<<(uint(S)%32)) + int64(ep))
	bB = 4
	et = 8
	eu = *(*int32)(unsafe.Add(a, uint32(E-et)))
	*(*int32)(unsafe.Add(a, uint32(D+bB))) = int32(int64(eu<<(uint(S)%32)) | int64(int32(uint32(es)>>(uint(k)%32))))
	ev = *(*int32)(unsafe.Add(a, uint32(E-bB)))
	*(*int32)(unsafe.Add(a, uint32(D+et))) = int32(int64(ev<<(uint(S)%32)) | int64(int32(uint32(eu)>>(uint(k)%32))))
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D+er))) = int32(int64(ew<<(uint(S)%32)) | int64(int32(uint32(ev)>>(uint(k)%32))))
	ex = 16
	ey = D + ex
	ez = int32(uint32(ew) >> (uint(k) % 32))
	eA = eq - bB
	if eA != 0 {
		D = ey
		E = E + ex
		ep = ez
		eq = eA
		goto ba
	}
	bC = ey
	bD = ez
v:
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	goto h
a8:
	bx = c
	ec = bv
	ed = eb
	ee = bw
	ef = aj
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 4
	by = ec + eg
	eh = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = int32(int64(ee) + int64(eh<<(uint(S)%32)))
	ei = 1
	ej = ef - ei
	ek = bx + eg
	el = int32(uint32(eh) >> (uint(k) % 32))
	em = ed - ei
	if em != 0 {
		bx = ek
		ec = by
		ed = em
		ee = el
		ef = ej
		goto bb
	}
	bz = ek
	en = by
	bA = el
	eo = ej
	goto a9
Z:
	bK = c
	bL = bF
	goto i
aa:
	al = c
	bI = bF
	eM = ak
	eN = bE
	goto ac
ae:
	an = 0
	goto af
j:
	aq = l0
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa - 1
	if fa == 0 {
		aq = aq + 4
		goto bc
	}
	goto ag
ah:
	o = bN
	bQ = 0
	goto k
aj:
	o = T
	bQ = e5
	goto k
ak:
	ar = c
	as = c
	at = d
	fg = o & -2
	bT = ff
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*int32)(unsafe.Add(a, uint32(as)))
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	fj = fh - fi
	*(*int32)(unsafe.Add(a, uint32(ar))) = fj - bT
	bU = 4
	fk = *(*int32)(unsafe.Add(a, uint32(as+bU)))
	fl = *(*int32)(unsafe.Add(a, uint32(at+bU)))
	fm = fk - fl
	fn = base.B2i32(uint32(fh) < uint32(fi)) | base.B2i32(uint32(fj) < uint32(bT))
	*(*int32)(unsafe.Add(a, uint32(ar+bU))) = fm - fn
	bV = base.B2i32(uint32(fk) < uint32(fl)) | base.B2i32(uint32(fm) < uint32(fn))
	bW = 8
	fo = ar + bW
	fp = at + bW
	fq = as + bW
	fr = fg - 2
	if fr != 0 {
		ar = fo
		as = fq
		at = fp
		fg = fr
		bT = bV
		goto bd
	}
	if o&1 == 0 {
		fy = bV
		goto am
	}
	fs = fo
	ft = fq
	fu = fp
	bX = bV
	goto al
ap:
	if h != -1 {
		goto be
	}
bf:
	aB = h + f + 1
	goto n
be:
	fM = c - fI
	if h == 0 {
		b7 = fM
		b8 = aw
		goto w
	}
	if h&3 != 0 {
		goto bg
	}
	b4 = fM
	b5 = aw
	fR = fL
	fS = h
bh:
	if uint32(h-1) < 3 {
		b7 = b4
		b8 = b5
		goto w
	}
	G = b4
	fT = fS
	H = fR - 16
	fU = b5
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fU
	b6 = 4
	fV = 12
	jQ = *(*int32)(unsafe.Add(a, uint32(H+fV)))
	*(*int32)(unsafe.Add(a, uint32(G-b6))) = jQ
	fW = 8
	jR = *(*int32)(unsafe.Add(a, uint32(H+fW)))
	*(*int32)(unsafe.Add(a, uint32(G-fW))) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(H+b6)))
	*(*int32)(unsafe.Add(a, uint32(G-fV))) = jS
	fX = 16
	fY = G - fX
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	f0 = fT - b6
	if f0 != 0 {
		G = fY
		fT = f0
		H = H - fX
		fU = fZ
		goto bi
	}
	b7 = fY
	b8 = fZ
w:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	goto bf
bg:
	fN = 0
	fO = aw
	b1 = bZ
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b1+bY))) = fO
	b2 = b1 - 4
	fP = b2 + e1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	b3 = fN + 1
	if b0&3 != b3 {
		fN = b3
		fO = fQ
		b1 = b2
		goto bj
	}
	b4 = b2 + bY
	b5 = fQ
	fR = fP
	fS = h - b3
	goto bh
aq:
	f7 = ca - 4
	f8 = f4 - 8
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = int32(int64(cb) | int64(int32(uint32(f9)>>(uint(ay)%32))))
	ga = f8
	cd = f9 << (uint(F) % 32)
	ce = f7
	gb = ax - 2
	goto ar
at:
	ci = l2 + V<<2
	X = 32 - p
	jU = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = int32(uint32(jU) >> (uint(p) % 32))
	aD = W - 1
	if aD == 0 {
		cp = c
		cq = cj
		goto x
	}
	gq = aD & 3
	if gq != 0 {
		goto bk
	}
	cm = c
	gC = ci
	cn = cj
	gD = aD
bl:
	if uint32(W-2) < 3 {
		cp = cm
		cq = cn
		goto x
	}
	J = cm
	K = gC + 16
	gE = cn
	gF = gD
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = 12
	gH = *(*int32)(unsafe.Add(a, uint32(K-gG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(gH<<(uint(X)%32)) + int64(gE))
	co = 4
	gI = 8
	gJ = *(*int32)(unsafe.Add(a, uint32(K-gI)))
	*(*int32)(unsafe.Add(a, uint32(J+co))) = int32(int64(gJ<<(uint(X)%32)) | int64(int32(uint32(gH)>>(uint(p)%32))))
	gK = *(*int32)(unsafe.Add(a, uint32(K-co)))
	*(*int32)(unsafe.Add(a, uint32(J+gI))) = int32(int64(gK<<(uint(X)%32)) | int64(int32(uint32(gJ)>>(uint(p)%32))))
	gL = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J+gG))) = int32(int64(gL<<(uint(X)%32)) | int64(int32(uint32(gK)>>(uint(p)%32))))
	gM = 16
	gN = J + gM
	gO = int32(uint32(gL) >> (uint(p) % 32))
	gP = gF - co
	if gP != 0 {
		J = gN
		K = K + gM
		gE = gO
		gF = gP
		goto bm
	}
	cp = gN
	cq = gO
x:
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	goto o
bk:
	ck = c
	gr = ci
	gs = gq
	gt = cj
	gu = aD
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 4
	cl = gr + gv
	gw = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = int32(int64(gt) + int64(gw<<(uint(X)%32)))
	gx = 1
	gy = gu - gx
	gz = ck + gv
	gA = int32(uint32(gw) >> (uint(p) % 32))
	gB = gs - gx
	if gB != 0 {
		ck = gz
		gr = cl
		gs = gB
		gt = gA
		gu = gy
		goto bn
	}
	cm = gz
	gC = cl
	cn = gA
	gD = gy
	goto bl
au:
	cx = c
	cy = cs
	goto p
av:
	aF = c
	cv = cs
	g1 = aE
	g2 = cr
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = aC
	goto aA
aC:
	hr = hq + 65536
	goto aD
aE:
	if e != 0 {
		goto bo
	}
bp:
	aP = f + e
	goto r
bo:
	Y = e - 1
	cH = l0 + Y<<2
	aJ = cH + aH
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if Y == 0 {
		cM = aJ
		cN = cI
		goto y
	}
	hv = Y & 3
	if hv != 0 {
		goto bq
	}
	cJ = aJ
	hC = Y
	hD = cH
	cK = cI
br:
	if uint32(e-2) < 3 {
		cM = cJ
		cN = cK
		goto y
	}
	L = cJ
	hE = hC
	N = hD - 16
	hF = cK
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hF
	cL = 4
	hG = 12
	j3 = *(*int32)(unsafe.Add(a, uint32(N+hG)))
	*(*int32)(unsafe.Add(a, uint32(L-cL))) = j3
	hH = 8
	j4 = *(*int32)(unsafe.Add(a, uint32(N+hH)))
	*(*int32)(unsafe.Add(a, uint32(L-hH))) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(N+cL)))
	*(*int32)(unsafe.Add(a, uint32(L-hG))) = j5
	hI = 16
	hJ = L - hI
	hK = *(*int32)(unsafe.Add(a, uint32(N)))
	hL = hE - cL
	if hL != 0 {
		L = hJ
		hE = hL
		N = N - hI
		hF = hK
		goto bs
	}
	cM = hJ
	cN = hK
y:
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	goto bp
bq:
	hw = 2
	hx = l0 + e<<(uint(hw)%32)
	hy = Y
	aK = 0
	hz = cI
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aJ+aK))) = hz
	hA = hy - 1
	hB = *(*int32)(unsafe.Add(a, uint32(aK+hx-8)))
	aL = aK - 4
	if aL+hv<<(uint(hw)%32) != 0 {
		hy = hA
		aK = aL
		hz = hB
		goto bt
	}
	cJ = aJ + aL
	hC = hA
	hD = aL + hx - 4
	cK = hB
	goto br
aF:
	hQ = cP - 4
	hR = hN - 8
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = int32(int64(cQ) | int64(int32(uint32(hS)>>(uint(aM)%32))))
	hT = hR
	cS = hS << (uint(A) % 32)
	cT = hQ
	hU = e - 2
	goto aG
aI:
	h7 = aQ<<2 + 4
	if h7 == 0 {
		goto c
	}
	base.MemoryFill(m, l0, int32(0), h7)
	goto c
aJ:
	m.StepsLeft = b - 1
	Fn16614(m, d, c, I, y, cG, x)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(d+aR<<2)))
	j = aR + base.B2i32(j8 != 0)
	goto aK
z:
	if j == B {
		goto c
	}
	iu = (B - j) << 2
	if iu == 0 {
		goto c
	}
	base.MemoryFill(m, l0+j<<2, int32(0), iu)
	goto c
A:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = j - 1
	if aS == 0 {
		c0 = cX
		c1 = l0
		goto B
	}
	ia = aS & 7
	if ia == 0 {
		goto bu
	}
	aT = 0
	ib = aS
	ic = cX
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0+aT))) = ic
	id = ib - 1
	ie = *(*int32)(unsafe.Add(a, uint32(aT+d7+8)))
	aU = aT + 4
	if aU != ia<<2 {
		aT = aU
		ib = id
		ic = ie
		goto bv
	}
	ig = id
	cY = ie
	ih = aU + d7 + 4
	aV = l0 + aU
bw:
	if uint32(j-2) < 7 {
		c0 = cY
		c1 = aV
		goto B
	}
	ii = ig
	ij = cY
	aW = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = aW + aV
	*(*int32)(unsafe.Add(a, uint32(s))) = ij
	ik = 4
	t = aW + ih
	ka = *(*int32)(unsafe.Add(a, uint32(t+ik)))
	*(*int32)(unsafe.Add(a, uint32(s+ik))) = ka
	cZ = 8
	kb = *(*int32)(unsafe.Add(a, uint32(t+cZ)))
	*(*int32)(unsafe.Add(a, uint32(s+cZ))) = kb
	il = 12
	kc = *(*int32)(unsafe.Add(a, uint32(t+il)))
	*(*int32)(unsafe.Add(a, uint32(s+il))) = kc
	im = 16
	kd = *(*int32)(unsafe.Add(a, uint32(t+im)))
	*(*int32)(unsafe.Add(a, uint32(s+im))) = kd
	in = 20
	ke = *(*int32)(unsafe.Add(a, uint32(t+in)))
	*(*int32)(unsafe.Add(a, uint32(s+in))) = ke
	io = 24
	kf = *(*int32)(unsafe.Add(a, uint32(t+io)))
	*(*int32)(unsafe.Add(a, uint32(s+io))) = kf
	ip = 28
	kg = *(*int32)(unsafe.Add(a, uint32(t+ip)))
	*(*int32)(unsafe.Add(a, uint32(s+ip))) = kg
	iq = 32
	ir = aW + iq
	is = *(*int32)(unsafe.Add(a, uint32(t+iq)))
	it = ii - cZ
	if it != 0 {
		ii = it
		ij = is
		aW = ir
		goto bx
	}
	c0 = is
	c1 = ir + aV
B:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0
	goto z
by:
	if j == 0 {
		goto z
	}
	goto A
aL:
	if base.B2i32(A == 0)|base.B2i32(j != B) != 0 {
		goto by
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d+B<<2-4)))
	if uint32(j9) < uint32(hf) {
		goto A
	}
	goto aM
bu:
	ig = aS
	cY = cX
	ih = d
	aV = l0
	goto bw
aO:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1 < uint32(ki) {
		Z = iw
		goto e
	}
	goto t
aR:
	if u == 0 {
		goto bz
	}
	iE = 0
	if u != 1 {
		goto bA
	}
	iR = l1
	iS = l2
	iT = d
	c9 = iE
bB:
	iU = *(*int32)(unsafe.Add(a, uint32(iS)))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)))
	iW = iU - iV
	*(*int32)(unsafe.Add(a, uint32(iR))) = iW - c9
	iX = base.B2i32(uint32(iU) < uint32(iV)) | base.B2i32(uint32(iW) < uint32(c9))
bC:
	if iX == 0 {
		v = u
		goto C
	}
	iY = u << 2
	da = u
	db = iY + l2
	dc = l1 + iY
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == da {
		goto g
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(db)))
	i0 = 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iZ - i0
	i1 = 4
	i2 = da + i0
	if iZ == 0 {
		da = i2
		db = db + i1
		dc = dc + i1
		goto bD
	}
	v = i2
C:
	if base.B2i32(l1 == l2)|base.B2i32(l3 <= v) != 0 {
		goto g
	}
	dd = (l3 - v) & 3
	if dd != 0 {
		goto bE
	}
	dg = v
bF:
	if 4294967292 < uint32(v-l3) {
		goto g
	}
	i7 = dg << 2
	dh = l2
	di = l1
	i8 = l3 - dg
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = i7 + di
	a2 = dh + i7
	kl = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = kl
	dj = 4
	km = *(*int32)(unsafe.Add(a, uint32(a2+dj)))
	*(*int32)(unsafe.Add(a, uint32(a1+dj))) = km
	i9 = 8
	kn = *(*int32)(unsafe.Add(a, uint32(a2+i9)))
	*(*int32)(unsafe.Add(a, uint32(a1+i9))) = kn
	ja = 12
	ko = *(*int32)(unsafe.Add(a, uint32(a2+ja)))
	*(*int32)(unsafe.Add(a, uint32(a1+ja))) = ko
	jb = 16
	jc = i8 - dj
	if jc != 0 {
		dh = dh + jb
		di = di + jb
		i8 = jc
		goto bG
	}
g:
	dk = l3<<2 + l1 - 4
	jd = l3 + 1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = jd - 1
	kp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if kp == 0 {
		dk = dk - 4
		jd = je
		goto bH
	}
	Z = je
	goto e
u:
	aX = l0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = iD - 1
	if iD == 0 {
		aX = aX + 4
		goto bI
	}
	goto t
aP:
	c3 = x + l3<<3
	iy = bs
	c4 = l3<<2 + l2 - 4
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = iy - 1
	if iz <= 0 {
		goto bK
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c4)))
	iB = *(*int32)(unsafe.Add(a, uint32(c3)))
	iC = 4
	if iA == iB {
		c3 = c3 - iC
		iy = iz
		c4 = c4 - iC
		goto bJ
	}
	if uint32(iA) < uint32(iB) {
		goto u
	}
	u = l3
	goto aQ
bK:
	Z = 0
	goto e
bz:
	v = 0
	goto C
bA:
	aY = l1
	aZ = l2
	a0 = d
	iF = u & -2
	c5 = iE
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	iH = *(*int32)(unsafe.Add(a, uint32(a0)))
	iI = iG - iH
	*(*int32)(unsafe.Add(a, uint32(aY))) = iI - c5
	c6 = 4
	iJ = *(*int32)(unsafe.Add(a, uint32(aZ+c6)))
	iK = *(*int32)(unsafe.Add(a, uint32(a0+c6)))
	iL = iJ - iK
	iM = base.B2i32(uint32(iG) < uint32(iH)) | base.B2i32(uint32(iI) < uint32(c5))
	*(*int32)(unsafe.Add(a, uint32(aY+c6))) = iL - iM
	c7 = base.B2i32(uint32(iJ) < uint32(iK)) | base.B2i32(uint32(iL) < uint32(iM))
	c8 = 8
	iN = aY + c8
	iO = a0 + c8
	iP = aZ + c8
	iQ = iF - 2
	if iQ != 0 {
		aY = iN
		aZ = iP
		a0 = iO
		iF = iQ
		c5 = c7
		goto bL
	}
	if u&1 == 0 {
		iX = c7
		goto bC
	}
	iR = iN
	iS = iP
	iT = iO
	c9 = c7
	goto bB
bE:
	i3 = v << 2
	de = i3 + l1
	df = l2 + i3
	i4 = dd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = kk
	i5 = 4
	i6 = i4 - 1
	if i6 != 0 {
		de = de + i5
		df = df + i5
		i4 = i6
		goto bM
	}
	dg = v + dd
	goto bF
}
func Fn16734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d5, nr, B, Y, bE, d6, ns, nt, o, bF, d7, nu, nv, d8, z, bG int32
	var d9, ea, eb, ec, ed, bH, Z, bI, ee, ef, eg, eh, ei, bJ, ej, nw int32
	var nx, c, bK, aa, ek, bL, el, em, en, eo, ep, eq, er, es, bM, et int32
	var eu, ab, ev, bN, ew, ex, ey, ac, p, ez, q, ny, bO, nz, eA, nA int32
	var eB, nB, eC, nC, eD, nD, eE, nE, eF, eG, eH, eI, bP, bQ, eJ, bR int32
	var eK, eL, bS, L, eM, eN, nF, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var ad, bT, ae, eX, eY, eZ, af, e0, e1, e2, ag, e3, ah, bU, e4, ai int32
	var e5, e6, r, e7, s, nG, bV, nH, e8, nI, e9, nJ, fa, nK, fb, nL int32
	var fc, nM, fd, fe, ff, fg, bW, bX, bY, aj, fh, bZ, fi, fj, fk, fl int32
	var fm, fn, fo, fp, b0, fq, fr, ak, fs, b1, ft, fu, fv, al, t, fw int32
	var u, nN, b2, nO, fx, nP, fy, nQ, fz, nR, fA, nS, fB, nT, fC, fD int32
	var fE, fF, b3, b4, b5, b6, fG, fH, N, fI, C, h, e, fJ, fK, D int32
	var O, fL, fM, fN, fO, fP, fQ, fR, fS, b7, b8, fT, fU, fV, E, k int32
	var b9, P, fW, fX, nU, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, nV int32
	var nW, ca, f8, cb, f9, cc, nX, nY, nZ, n0, ga, gb, am, n1, gc, Q int32
	var an, gd, ao, ap, aq, ge, gf, gg, n2, cd, gh, ce, gi, n3, cf, gj int32
	var cg, ch, gk, gl, gm, gn, gp, gq, gr, gs, gt, n4, ci, gu, gv, ar int32
	var gw, gx, n5, gy, as, gz, cj, ck, gA, cl, cm, at, cn, gB, gC, gD int32
	var gE, au, gF, gG, n6, gH, n7, n8, gI, gJ, co, R, gK, gL, n9, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, oa, ob, gW, gX, cp, oc, od int32
	var oe, of, gY, gZ, g0, g1, av, og, g2, aw, g3, ax, ay, az, g4, g5 int32
	var g6, oh, cq, g7, cr, g8, oi, cs, g9, ha, ct, hb, hc, hd, he, hf int32
	var hg, hh, hi, oj, ok, hj, aA, hk, cu, hl, hm, hn, aB, ho, hp, hq int32
	var aC, hr, aD, cv, hs, aE, ht, hu, v, hv, w, ol, cw, om, hw, on int32
	var hx, oo, hy, op, hz, oq, hA, or, hB, hC, hD, hE, hF, hG, l, cx int32
	var hH, os, F, f, d, ot, cy, aF, hI, cz, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, cA, hR, hS, aG, hT, cB, hU, hV, hW, aH, x, hX, y, ou int32
	var cC, ov, hY, ow, hZ, ox, h0, oy, h1, oz, h2, oA, h3, h4, h5, h6 int32
	var cD, cE, h7, h8, cF, aI, aJ, h9, ia, cG, cH, aK, ib, ic, cI, id int32
	var S, aL, oB, oC, oD, cJ, ie, oE, oF, ig, G, ih, cK, oG, T, ii int32
	var aM, aN, aO, ij, cL, ik, il, im, cM, in, io, ip, iq, cN, cO, ir int32
	var is, it, iu, iv, iw, ix, cP, iy, iz, iA, cQ, iB, iC, aP, iD, iE int32
	var aQ, aR, aS, iF, cR, iG, iH, iI, cS, iJ, iK, iL, iM, cT, cU, iN int32
	var iO, iP, iQ, iR, iS, iT, cV, iU, iV, iW, iX, iY, aT, iZ, oH, i0 int32
	var aU, i1, aV, aW, aX, i2, cW, i3, i4, i5, cX, i6, i7, i8, i9, cY int32
	var cZ, ja, jb, jc, jd, je, jf, jg, c0, jh, ji, jj, jk, jl, jm, aY int32
	var jn, jo, jp, c1, jq, jr, js, c2, c3, i, aZ, c4, oI, oJ, oK, c5 int32
	var jt, oL, oM, ju, H, c6, oN, U, jv, a0, a1, a2, jw, c7, jx, jy int32
	var jz, c8, jA, jB, jC, jD, c9, da, jE, jF, jG, jH, jI, jJ, jK, db int32
	var jL, jM, jN, dc, jO, jP, jQ, a3, jR, jS, jT, jU, dd, jV, a4, a5 int32
	var a6, jW, de, jX, jY, jZ, df, j0, j1, j2, j3, dg, dh, j4, j5, j6 int32
	var j7, j8, j9, ka, di, kb, kc, kd, ke, kf, a7, kg, oO, kh, a8, ki int32
	var dj, kj, a9, kk, kl, ba, bb, bc, km, dk, kn, ko, kp, dl, kq, kr int32
	var ks, kt, ku, dm, kv, kw, kx, ky, kz, kA, kB, kC, oP, oQ, kD, kE int32
	var kF, bd, kG, kH, kI, j, n, g, oR, oS, oT, oU, dn, kJ, oV, oW int32
	var kK, A, do, oX, V, kL, be, bf, bg, kM, dp, kN, kO, kP, dq, kQ int32
	var kR, kS, kT, dr, ds, kU, kV, kW, kX, kY, kZ, k0, dt, k1, k2, k3 int32
	var du, k4, k5, k6, bh, k7, dv, k8, k9, la, bi, bj, bk, lb, dw, lc int32
	var ld, le, dx, lf, lg, lh, li, dy, dz, lj, lk, ll, lm, ln, lo, lp int32
	var dA, lq, lr, ls, lt, dB, oY, oZ, o0, dC, lu, o1, o2, lv, I, lw int32
	var dD, o3, W, lx, bl, bm, bn, ly, dE, lz, lA, lB, dF, lC, lD, lE int32
	var lF, dG, dH, lG, lH, lI, lJ, lK, lL, lM, dI, lN, lO, lP, dJ, lQ int32
	var lR, bo, lS, lT, lU, lV, lW, dK, lX, bp, bq, br, lY, dL, lZ, l6 int32
	var l7, dM, l8, l9, ma, mb, dN, dO, mc, md, me, mf, mg, mh, mi, dP int32
	var mj, mk, ml, mm, mn, bs, mo, o4, mp, dQ, mq, bt, bu, mr, ms, mt int32
	var bv, bw, bx, mu, dR, mv, mw, mx, dS, my, mz, mA, mB, mC, dT, mD int32
	var mE, mF, mG, mH, mI, mJ, mK, o5, o6, mL, mM, mN, by, mO, mP, mQ int32
	var mR, dU, dV, mS, dW, mT, mU, dX, mV, X, bz, mW, dY, dZ, mX, o7 int32
	var mY, mZ, m0, m1, m2, m3, m4, J, K, m5, o8, bA, d0, o9, m6, pa int32
	var m7, pb, m8, m9, na, bB, bC, bD, nb, nc, nd, pc, d1, ne, d2, nf int32
	var pd, d3, ng, nh, d4, ni, nj, nk, nl, nm, nn, no, np, pe, pf, nq int32
	var pg int32
	_, _, _, _, _, _, _, _ = nX, nZ, oc, oe, oC, oJ, oT, oZ
	d5 = 0
	nr = m.G0
	B = nr - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d5
	if 2000 <= l5 {
		goto x
	}
	ei = l3
y:
	bJ = ei << 2
	if uint32(bJ) <= 32512 {
		goto z
	}
	m.StepsLeft = b - 1
	nw = Fn16532(m, B+12, bJ)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	c = nw
A:
	if base.B2i32(59 < l3-l5)&base.B2i32(60 <= l5) == 0 {
		goto B
	}
	if uint32(l5) <= 1999 {
		goto C
	}
	l = l3 - l5
	if l5 < l {
		goto D
	}
	j = l >> 1
	n = l - j
	g = c + n<<2
	m.StepsLeft = b - 1
	Fn16650(m, c, l4, n, g)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16645(m, l0, l2, c, n)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if n <= 31 {
		goto E
	}
	if 16 <= l5 {
		goto F
	}
	kK = l5
G:
	A = kK
d:
	do = g + A<<2
	m.StepsLeft = b - 1
	Fn16590(m, g, A, l4, l5, l0, n, do)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	V = n + l5 - A
	if V <= 0 {
		goto e
	}
	kL = 0
	if V != 1 {
		goto H
	}
	kY = do
	kZ = g
	k0 = l2
	dt = kL
I:
	k1 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k3 = k1 - k2
	*(*int32)(unsafe.Add(a, uint32(kY))) = k3 - dt
	du = base.B2i32(uint32(k1) < uint32(k2)) | base.B2i32(uint32(k3) < uint32(dt))
J:
	k4 = g + V<<2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5 - du
	if uint32(du) <= uint32(k5) {
		goto e
	}
	k6 = 3
	bh = l3<<(uint(k6)%32) - (A+l5)<<2 - j<<(uint(k6)%32) + c + 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k7 - 1
	if k7 == 0 {
		bh = bh + 4
		goto K
	}
e:
	dv = n << 2
	k8 = l2 + dv
	k9 = dv + g
	la = 0
	if l5 != 1 {
		goto L
	}
	ln = l1
	lo = k8
	lp = k9
	dA = la
M:
	lq = *(*int32)(unsafe.Add(a, uint32(lo)))
	lr = *(*int32)(unsafe.Add(a, uint32(lp)))
	ls = lq - lr
	*(*int32)(unsafe.Add(a, uint32(ln))) = ls - dA
	lt = base.B2i32(uint32(lq) < uint32(lr)) | base.B2i32(uint32(ls) < uint32(dA))
N:
	dB = dv + l0
	m.StepsLeft = b - 1
	Fn16645(m, dB, l1, c, j)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if j <= 31 {
		goto O
	}
	if 16 <= l5 {
		goto P
	}
	lv = l5
Q:
	I = lv
f:
	lw = I << 2
	dD = g + lw
	m.StepsLeft = b - 1
	Fn16590(m, g, I, l4, l5, dB, j, dD)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	W = l5 + j - I
	if W <= 0 {
		goto g
	}
	lx = 0
	if W != 1 {
		goto R
	}
	lK = dD
	lL = g
	lM = l1
	dI = lx
S:
	lN = *(*int32)(unsafe.Add(a, uint32(lL)))
	lO = *(*int32)(unsafe.Add(a, uint32(lM)))
	lP = lN - lO
	*(*int32)(unsafe.Add(a, uint32(lK))) = lP - dI
	dJ = base.B2i32(uint32(lN) < uint32(lO)) | base.B2i32(uint32(lP) < uint32(dI))
T:
	lQ = g + W<<2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR - dJ
	if uint32(dJ) <= uint32(lR) {
		goto g
	}
	bo = l3<<2 - lw + c + 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = lS - 1
	if lS == 0 {
		bo = bo + 4
		goto U
	}
g:
	lT = 2
	lU = j << (uint(lT) % 32)
	lV = l1 + lU
	lW = c + l<<(uint(lT)%32)
	dK = l5 - j
	lX = 0
	if dK != 1 {
		goto V
	}
	mg = l1
	mh = lV
	mi = lW
	dP = lX
W:
	mj = *(*int32)(unsafe.Add(a, uint32(mh)))
	mk = *(*int32)(unsafe.Add(a, uint32(mi)))
	ml = mj - mk
	*(*int32)(unsafe.Add(a, uint32(mg))) = ml - dP
	mm = base.B2i32(uint32(mj) < uint32(mk)) | base.B2i32(uint32(ml) < uint32(dP))
X:
	mn = mm + lt
	if mn == 2 {
		goto Y
	}
	dQ = mn
Z:
	mq = 2
	bt = l5 << (uint(mq) % 32)
	bu = l1 + bt - lU
	mr = bt + l2 + n<<(uint(mq)%32)
	ms = bt + g
	mt = 0
	if j != 1 {
		goto aa
	}
	mH = bu
	mI = mr
	mJ = ms
	mK = mt
ab:
	o5 = *(*int32)(unsafe.Add(a, uint32(mI)))
	o6 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = o5 - o6 - mK
ac:
	mL = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = mL - dQ
	if uint32(dQ) <= uint32(mL) {
		goto c
	}
	mM = 1
	if j <= mM {
		goto ad
	}
	mN = j
ae:
	by = bt - j<<2 + l1 + 4
	mO = mN
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = mO - 1
	if mP == 0 {
		goto c
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = mQ - 1
	if mQ == 0 {
		by = by + 4
		mO = mP
		goto af
	}
c:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if mR == 0 {
		goto ag
	}
	mU = mR
	dX = l0
	mV = l
ah:
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0 - mU
	X = mV - 1
	if X != 0 {
		goto ai
	}
aj:
	na = 0
	if l5 != 1 {
		goto ak
	}
	nm = l1
	nn = l1
	no = l4
	np = na
al:
	pe = *(*int32)(unsafe.Add(a, uint32(no)))
	pf = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = pe + pf + np
b:
	nq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if nq != 0 {
		goto am
	}
o:
	m.G0 = B + 16
	m.StepsLeft = b
	return
x:
	Y = l3 - l5
	if l5 < Y {
		goto an
	}
	o = Y - Y>>1
ao:
	if o <= 31 {
		goto ap
	}
	if 16 <= l5 {
		goto aq
	}
	d8 = l5
ar:
	z = d8
h:
	bG = z >> 1
	if bG < o {
		goto as
	}
	d9 = bG
at:
	if bG < l5 {
		goto au
	}
	ea = 0
av:
	eb = z
	ec = z + ea + 4
aw:
	ed = eb + ec
	m.StepsLeft = b - 1
	bH = Fn16591(m, o)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bI = bH >> (uint(Z) % 32)
	if bI < (o+Z)>>(uint(Z)%32) {
		goto ax
	}
	ee = bI
ay:
	if bI < o {
		goto az
	}
	ef = 0
aA:
	eg = bH<<(uint(Z)%32) + ef + 4
	if eg < ed {
		goto aB
	}
	eh = eg
aC:
	ei = o + eh
	goto y
an:
	bE = 1
	d6 = Y - bE
	ns = base.I32_div_s(d6, l5)
	nt = base.I32_div_s(d6, ns+bE)
	o = nt + bE
	goto ao
ap:
	eb = o + l5
	ec = 0
	goto aw
aq:
	if uint32(l5) <= 60 {
		goto aD
	}
	if uint32(l5) <= 120 {
		goto aE
	}
	if uint32(l5) <= 598 {
		goto aF
	}
	bF = 1
	d7 = int32(uint32(l5+bF) >> (uint(bF) % 32))
	m.StepsLeft = b - 1
	nu = Fn16579(m, d7, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nv = Fn16580(m, d7, nu)
	a = m.M
	b = m.StepsLeft
	d8 = nv << (uint(bF) % 32)
	goto ar
aD:
	z = (l5 + 1) & 126
	goto h
aE:
	z = (l5 + 3) & 252
	goto h
aF:
	z = (l5 + 7) & 2040
	goto h
as:
	d9 = z
	goto at
au:
	ea = d9
	goto av
ax:
	ee = bH
	goto ay
az:
	ef = ee
	goto aA
aB:
	eh = ed
	goto aC
z:
	ej = B - (bJ+15)&-16
	m.G0 = ej
	c = ej
	goto A
a:
	m.StepsLeft = b
	return
B:
	if l3 != 0 {
		goto aG
	}
aH:
	eJ = 2
	bR = *(*int32)(unsafe.Add(a, uint32(l4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bR)>>1)&127)+uint32(_consts[33]))))
	eL = (eJ - bR*eK) * eK
	if l3 == l5 {
		goto aI
	}
	bS = l0
	L = c
	eM = l3
	eN = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(L)))
	eO = nF * ((eL*bR - eJ) * eL)
	m.StepsLeft = b - 1
	eP = Fn16534(m, L, l4, l5, eO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS))) = eO
	eQ = L + l5<<2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = eN + eP
	eT = eR + eS
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eT
	eU = 4
	eV = eM - 1
	if l5 != eV {
		bS = bS + eU
		L = L + eU
		eM = eV
		eN = base.B2i32(uint32(eS) < uint32(eP)) + base.B2i32(uint32(eT) < uint32(eR))
		goto aJ
	}
aI:
	if l5 == 0 {
		goto b
	}
	eW = 2
	ad = c + l3<<(uint(eW)%32) - l5<<(uint(eW)%32)
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = l5 - 1
	if ae == 0 {
		bW = l1
		bX = bT
		goto p
	}
	eX = ae & 7
	if eX != 0 {
		goto aK
	}
	e3 = ae
	ah = l1
	bU = bT
	e4 = ad
aL:
	if uint32(l5-2) < 7 {
		bW = ah
		bX = bU
		goto p
	}
	ai = 0
	e5 = e3
	e6 = bU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai + ah
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	e7 = 4
	s = ai + e4
	nG = *(*int32)(unsafe.Add(a, uint32(s+e7)))
	*(*int32)(unsafe.Add(a, uint32(r+e7))) = nG
	bV = 8
	nH = *(*int32)(unsafe.Add(a, uint32(s+bV)))
	*(*int32)(unsafe.Add(a, uint32(r+bV))) = nH
	e8 = 12
	nI = *(*int32)(unsafe.Add(a, uint32(s+e8)))
	*(*int32)(unsafe.Add(a, uint32(r+e8))) = nI
	e9 = 16
	nJ = *(*int32)(unsafe.Add(a, uint32(s+e9)))
	*(*int32)(unsafe.Add(a, uint32(r+e9))) = nJ
	fa = 20
	nK = *(*int32)(unsafe.Add(a, uint32(s+fa)))
	*(*int32)(unsafe.Add(a, uint32(r+fa))) = nK
	fb = 24
	nL = *(*int32)(unsafe.Add(a, uint32(s+fb)))
	*(*int32)(unsafe.Add(a, uint32(r+fb))) = nL
	fc = 28
	nM = *(*int32)(unsafe.Add(a, uint32(s+fc)))
	*(*int32)(unsafe.Add(a, uint32(r+fc))) = nM
	fd = 32
	fe = ai + fd
	ff = *(*int32)(unsafe.Add(a, uint32(s+fd)))
	fg = e5 - bV
	if fg != 0 {
		ai = fe
		e5 = fg
		e6 = ff
		goto aM
	}
	bW = fe + ah
	bX = ff
p:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	goto b
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = l3 - 1
	if aa == 0 {
		goto aN
	}
	ek = aa & 7
	if ek == 0 {
		goto aO
	}
	bL = c
	el = l2
	em = bK
	en = aa
	eo = ek
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = em
	ep = 1
	eq = en - ep
	er = 4
	es = bL + er
	bM = el + er
	et = *(*int32)(unsafe.Add(a, uint32(bM)))
	eu = eo - ep
	if eu != 0 {
		bL = es
		el = bM
		em = et
		en = eq
		eo = eu
		goto aP
	}
	ab = es
	ev = bM
	bN = et
	ew = eq
aQ:
	if uint32(l3-2) < 7 {
		bP = ab
		bQ = bN
		goto q
	}
	ex = bN
	ey = ew
	ac = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ab + ac
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	ez = 4
	q = ev + ac
	ny = *(*int32)(unsafe.Add(a, uint32(q+ez)))
	*(*int32)(unsafe.Add(a, uint32(p+ez))) = ny
	bO = 8
	nz = *(*int32)(unsafe.Add(a, uint32(q+bO)))
	*(*int32)(unsafe.Add(a, uint32(p+bO))) = nz
	eA = 12
	nA = *(*int32)(unsafe.Add(a, uint32(q+eA)))
	*(*int32)(unsafe.Add(a, uint32(p+eA))) = nA
	eB = 16
	nB = *(*int32)(unsafe.Add(a, uint32(q+eB)))
	*(*int32)(unsafe.Add(a, uint32(p+eB))) = nB
	eC = 20
	nC = *(*int32)(unsafe.Add(a, uint32(q+eC)))
	*(*int32)(unsafe.Add(a, uint32(p+eC))) = nC
	eD = 24
	nD = *(*int32)(unsafe.Add(a, uint32(q+eD)))
	*(*int32)(unsafe.Add(a, uint32(p+eD))) = nD
	eE = 28
	nE = *(*int32)(unsafe.Add(a, uint32(q+eE)))
	*(*int32)(unsafe.Add(a, uint32(p+eE))) = nE
	eF = 32
	eG = ac + eF
	eH = *(*int32)(unsafe.Add(a, uint32(q+eF)))
	eI = ey - bO
	if eI != 0 {
		ex = eH
		ey = eI
		ac = eG
		goto aR
	}
	bP = ab + eG
	bQ = eH
q:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	goto aH
aN:
	bP = c
	bQ = bK
	goto q
aO:
	ab = c
	ev = l2
	bN = bK
	ew = aa
	goto aQ
aK:
	eY = ae
	eZ = bT
	af = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1+af))) = eZ
	e0 = eY - 1
	e1 = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(ad+af+e1)))
	ag = af + e1
	if ag != eX<<2 {
		eY = e0
		eZ = e2
		af = ag
		goto aS
	}
	e3 = e0
	ah = ag + l1
	bU = e2
	e4 = ag + ad
	goto aL
C:
	if l3 != 0 {
		goto aT
	}
aU:
	b5 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b6)>>1)&127)+uint32(_consts[33]))))
	fH = (b5 - b6*fG) * fG
	N = (fH*b6 - b5) * fH
	fI = m.G0
	C = l5 << (uint(b5) % 32)
	h = fI - (C+15)&-16
	m.G0 = h
	e = l3 - l5
	if l5 < e {
		goto aV
	}
	if e <= 59 {
		goto aW
	}
	m.StepsLeft = b - 1
	oa = Fn16643(m, l0, c, l4, e, N, h)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	gW = oa
aX:
	if l5 != e {
		goto aY
	}
i:
	m.G0 = fI
	hj = 2
	aA = c + l3<<(uint(hj)%32) - l5<<(uint(hj)%32)
	hk = *(*int32)(unsafe.Add(a, uint32(aA)))
	cu = l5 - 1
	hl = cu & 7
	if hl != 0 {
		goto aZ
	}
	hr = cu
	aD = l1
	cv = hk
	hs = aA
a0:
	if 7 <= uint32(l5-2) {
		goto a1
	}
	hF = cv
	hG = aD
a2:
	*(*int32)(unsafe.Add(a, uint32(hG))) = hF
	goto b
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = l3 - 1
	if aj == 0 {
		goto a3
	}
	fh = aj & 7
	if fh == 0 {
		goto a4
	}
	bZ = c
	fi = l2
	fj = bY
	fk = aj
	fl = fh
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fj
	fm = 1
	fn = fk - fm
	fo = 4
	fp = bZ + fo
	b0 = fi + fo
	fq = *(*int32)(unsafe.Add(a, uint32(b0)))
	fr = fl - fm
	if fr != 0 {
		bZ = fp
		fi = b0
		fj = fq
		fk = fn
		fl = fr
		goto a5
	}
	ak = fp
	fs = b0
	b1 = fq
	ft = fn
a6:
	if uint32(l3-2) < 7 {
		b3 = ak
		b4 = b1
		goto r
	}
	fu = b1
	fv = ft
	al = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ak + al
	*(*int32)(unsafe.Add(a, uint32(t))) = fu
	fw = 4
	u = fs + al
	nN = *(*int32)(unsafe.Add(a, uint32(u+fw)))
	*(*int32)(unsafe.Add(a, uint32(t+fw))) = nN
	b2 = 8
	nO = *(*int32)(unsafe.Add(a, uint32(u+b2)))
	*(*int32)(unsafe.Add(a, uint32(t+b2))) = nO
	fx = 12
	nP = *(*int32)(unsafe.Add(a, uint32(u+fx)))
	*(*int32)(unsafe.Add(a, uint32(t+fx))) = nP
	fy = 16
	nQ = *(*int32)(unsafe.Add(a, uint32(u+fy)))
	*(*int32)(unsafe.Add(a, uint32(t+fy))) = nQ
	fz = 20
	nR = *(*int32)(unsafe.Add(a, uint32(u+fz)))
	*(*int32)(unsafe.Add(a, uint32(t+fz))) = nR
	fA = 24
	nS = *(*int32)(unsafe.Add(a, uint32(u+fA)))
	*(*int32)(unsafe.Add(a, uint32(t+fA))) = nS
	fB = 28
	nT = *(*int32)(unsafe.Add(a, uint32(u+fB)))
	*(*int32)(unsafe.Add(a, uint32(t+fB))) = nT
	fC = 32
	fD = al + fC
	fE = *(*int32)(unsafe.Add(a, uint32(u+fC)))
	fF = fv - b2
	if fF != 0 {
		fu = fE
		fv = fF
		al = fD
		goto a7
	}
	b3 = ak + fD
	b4 = fE
r:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	goto aU
a3:
	b3 = c
	b4 = bY
	goto r
a4:
	ak = c
	fs = l2
	b1 = bY
	ft = aj
	goto a6
aV:
	fJ = 1
	fK = l5 << (uint(fJ) % 32)
	D = l3 << 2
	O = 0 - C
	fL = c
	fM = h - C
	fN = c - C
	fO = 0
	fP = l4 - C
	fQ = l0 - C
	fR = l3<<(uint(fJ)%32) - fK
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = O + fQ
	b7 = fR - fK
	b8 = fN + O
	fT = O + fP
	fU = fL + O
	fV = fM + O
	E = fO - l5
	k = e + E
	if l5 < k {
		fL = fU
		fM = fV
		fN = b8
		fO = E
		fP = fT
		fQ = fS
		fR = b7
		goto a8
	}
	if k <= 59 {
		goto a9
	}
	m.StepsLeft = b - 1
	nV = Fn16643(m, l0, c, l4, k, N, h)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	ca = nV
ba:
	f8 = fU + D
	if E == l5<<1-l3 {
		as = ca
		goto j
	}
	cb = fV + D
	f9 = fT + D
	cc = l5<<1 - l3 - E
	if cc < k {
		goto bb
	}
	m.StepsLeft = b - 1
	nZ = Fn16566(m, h, f9, cc, l0, k)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
bc:
	ga = *(*int32)(unsafe.Add(a, uint32(cb)))
	gb = ga + ca
	*(*int32)(unsafe.Add(a, uint32(cb))) = gb
	if uint32(gb) < uint32(ga) {
		goto bd
	}
be:
	Q = 0
	if l5 == Q {
		as = Q
		goto j
	}
	an = b8 + D
	gd = 0
	if l5 != 1 {
		goto bf
	}
	gp = an
	gq = an
	gr = h
	gs = gd
bg:
	gt = *(*int32)(unsafe.Add(a, uint32(gr)))
	n4 = *(*int32)(unsafe.Add(a, uint32(gq)))
	ci = gt + n4
	gu = ci + gs
	*(*int32)(unsafe.Add(a, uint32(gp))) = gu
	gv = base.B2i32(uint32(ci) < uint32(gt)) | base.B2i32(uint32(gu) < uint32(ci))
bh:
	if gv == 0 {
		as = Q
		goto j
	}
	ar = f8
	gw = 1 - E
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = gw - 1
	if gx == 0 {
		gz = Q
		goto bj
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	gy = n5 + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gy
	if gy == 0 {
		ar = ar + 4
		gw = gx
		goto bi
	}
	as = Q
j:
	gz = as
bj:
	cj = l5 << 2
	ck = f8 + 4
	gA = gz
	cl = fS + D
	cm = b8 + D
	at = 0 - E
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = cm + cj
	gB = *(*int32)(unsafe.Add(a, uint32(cn)))
	gC = gA + gB
	*(*int32)(unsafe.Add(a, uint32(cn))) = gC
	if uint32(gB) <= uint32(gC) {
		goto s
	}
	gD = 1
	if at <= gD {
		goto bl
	}
	gE = at
bm:
	au = ck
	gF = gE
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = gF - 1
	if gG == 0 {
		goto s
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(au)))
	gH = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = gH
	if gH == 0 {
		au = au + 4
		gF = gG
		goto bn
	}
s:
	m.StepsLeft = b - 1
	n7 = Fn16643(m, cl, cm, l4, l5, N, h)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	gI = at - l5
	if 0 < gI {
		ck = ck + cj
		gA = n7
		cl = cl + cj
		cm = cn
		at = gI
		goto bk
	}
	goto i
a9:
	if b7 == k {
		goto bo
	}
	b9 = l0
	P = c
	fW = b7
	fX = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = *(*int32)(unsafe.Add(a, uint32(P)))
	fY = nU * N
	m.StepsLeft = b - 1
	fZ = Fn16534(m, P, l4, k, fY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9))) = fY
	f0 = P + k<<2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = fX + fZ
	f3 = f1 + f2
	*(*int32)(unsafe.Add(a, uint32(f0))) = f3
	f4 = base.B2i32(uint32(f2) < uint32(fZ)) + base.B2i32(uint32(f3) < uint32(f1))
	f5 = 4
	f6 = fW - 1
	if k != f6 {
		b9 = b9 + f5
		P = P + f5
		fW = f6
		fX = f4
		goto bp
	}
	f7 = f4
bq:
	ca = f7
	goto ba
bo:
	f7 = 0
	goto bq
bb:
	m.StepsLeft = b - 1
	nX = Fn16566(m, h, l0, k, f9, cc)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto bc
bd:
	am = cb + 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(am)))
	gc = n1 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = gc
	if gc == 0 {
		am = am + 4
		goto br
	}
	goto be
bf:
	ao = an
	ap = an
	aq = h
	ge = l5 & -2
	gf = gd
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aq)))
	n2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cd = gg + n2
	gh = gf + cd
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	ce = 4
	gi = *(*int32)(unsafe.Add(a, uint32(aq+ce)))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap+ce)))
	cf = gi + n3
	gj = cf + (base.B2i32(uint32(cd) < uint32(gg)) | base.B2i32(uint32(gh) < uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ao+ce))) = gj
	cg = base.B2i32(uint32(cf) < uint32(gi)) | base.B2i32(uint32(gj) < uint32(cf))
	ch = 8
	gk = ao + ch
	gl = aq + ch
	gm = ap + ch
	gn = ge - 2
	if gn != 0 {
		ao = gk
		ap = gm
		aq = gl
		ge = gn
		gf = cg
		goto bs
	}
	if l5&1 == 0 {
		gv = cg
		goto bh
	}
	gp = gk
	gq = gm
	gr = gl
	gs = cg
	goto bg
bl:
	gE = gD
	goto bm
aW:
	gJ = e << 1
	if gJ == e {
		goto bt
	}
	co = l0
	R = c
	gK = gJ
	gL = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(R)))
	gM = n9 * N
	m.StepsLeft = b - 1
	gN = Fn16534(m, R, l4, e, gM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(co))) = gM
	gO = R + e<<2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = gL + gN
	gR = gP + gQ
	*(*int32)(unsafe.Add(a, uint32(gO))) = gR
	gS = base.B2i32(uint32(gQ) < uint32(gN)) + base.B2i32(uint32(gR) < uint32(gP))
	gT = 4
	gU = gK - 1
	if e != gU {
		co = co + gT
		R = R + gT
		gK = gU
		gL = gS
		goto bu
	}
	gV = gS
bv:
	gW = gV
	goto aX
bt:
	gV = 0
	goto bv
aY:
	gX = l4 + e<<2
	cp = l5 - e
	if cp < e {
		goto bw
	}
	m.StepsLeft = b - 1
	oe = Fn16566(m, h, gX, cp, l0, e)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
bx:
	gY = h + e<<2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = gW + gZ
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0
	if uint32(g0) < uint32(gZ) {
		goto by
	}
bz:
	if l5 == 0 {
		goto i
	}
	aw = c + e<<2
	g3 = 0
	if l5 != 1 {
		goto bA
	}
	hf = aw
	hg = aw
	hh = h
	hi = g3
bB:
	oj = *(*int32)(unsafe.Add(a, uint32(hh)))
	ok = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = oj + ok + hi
bC:
	goto i
bw:
	m.StepsLeft = b - 1
	oc = Fn16566(m, h, l0, e, gX, cp)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto bx
by:
	g1 = 2
	av = l3<<(uint(g1)%32) - l5<<(uint(g1)%32) + h + 4
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = *(*int32)(unsafe.Add(a, uint32(av)))
	g2 = og + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = g2
	if g2 == 0 {
		av = av + 4
		goto bD
	}
	goto bz
bA:
	ax = aw
	ay = aw
	az = h
	g4 = l5 & -2
	g5 = g3
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(az)))
	oh = *(*int32)(unsafe.Add(a, uint32(ay)))
	cq = g6 + oh
	g7 = g5 + cq
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	cr = 4
	g8 = *(*int32)(unsafe.Add(a, uint32(az+cr)))
	oi = *(*int32)(unsafe.Add(a, uint32(ay+cr)))
	cs = g8 + oi
	g9 = cs + (base.B2i32(uint32(cq) < uint32(g6)) | base.B2i32(uint32(g7) < uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ax+cr))) = g9
	ha = base.B2i32(uint32(cs) < uint32(g8)) | base.B2i32(uint32(g9) < uint32(cs))
	ct = 8
	hb = ax + ct
	hc = az + ct
	hd = ay + ct
	he = g4 - 2
	if he != 0 {
		ax = hb
		ay = hd
		az = hc
		g4 = he
		g5 = ha
		goto bE
	}
	if l5&1 == 0 {
		goto bC
	}
	hf = hb
	hg = hd
	hh = hc
	hi = ha
	goto bB
aZ:
	hm = cu
	hn = hk
	aB = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1+aB))) = hn
	ho = hm - 1
	hp = 4
	hq = *(*int32)(unsafe.Add(a, uint32(aA+aB+hp)))
	aC = aB + hp
	if aC != hl<<2 {
		hm = ho
		hn = hq
		aB = aC
		goto bF
	}
	hr = ho
	aD = aC + l1
	cv = hq
	hs = aC + aA
	goto a0
a1:
	aE = 0
	ht = hr
	hu = cv
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aE + aD
	*(*int32)(unsafe.Add(a, uint32(v))) = hu
	hv = 4
	w = aE + hs
	ol = *(*int32)(unsafe.Add(a, uint32(w+hv)))
	*(*int32)(unsafe.Add(a, uint32(v+hv))) = ol
	cw = 8
	om = *(*int32)(unsafe.Add(a, uint32(w+cw)))
	*(*int32)(unsafe.Add(a, uint32(v+cw))) = om
	hw = 12
	on = *(*int32)(unsafe.Add(a, uint32(w+hw)))
	*(*int32)(unsafe.Add(a, uint32(v+hw))) = on
	hx = 16
	oo = *(*int32)(unsafe.Add(a, uint32(w+hx)))
	*(*int32)(unsafe.Add(a, uint32(v+hx))) = oo
	hy = 20
	op = *(*int32)(unsafe.Add(a, uint32(w+hy)))
	*(*int32)(unsafe.Add(a, uint32(v+hy))) = op
	hz = 24
	oq = *(*int32)(unsafe.Add(a, uint32(w+hz)))
	*(*int32)(unsafe.Add(a, uint32(v+hz))) = oq
	hA = 28
	or = *(*int32)(unsafe.Add(a, uint32(w+hA)))
	*(*int32)(unsafe.Add(a, uint32(v+hA))) = or
	hB = 32
	hC = aE + hB
	hD = *(*int32)(unsafe.Add(a, uint32(w+hB)))
	hE = ht - cw
	if hE != 0 {
		aE = hC
		ht = hE
		hu = hD
		goto bG
	}
	hF = hD
	hG = hC + aD
	goto a2
D:
	cx = 1
	hH = l - cx
	os = base.I32_div_s(hH, l5)
	F = base.I32_div_s(hH, os+cx)
	f = F + cx
	d = c + f<<2
	m.StepsLeft = b - 1
	Fn16650(m, c, l4, f, d)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = l5 - 1
	if aF == 0 {
		goto bH
	}
	hI = aF & 7
	if hI == 0 {
		goto bI
	}
	cz = l1
	hJ = hI
	hK = l2
	hL = cy
	hM = aF
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hL
	hN = 1
	hO = hM - hN
	hP = 4
	hQ = cz + hP
	cA = hK + hP
	hR = *(*int32)(unsafe.Add(a, uint32(cA)))
	hS = hJ - hN
	if hS != 0 {
		cz = hQ
		hJ = hS
		hK = cA
		hL = hR
		hM = hO
		goto bJ
	}
	aG = hQ
	hT = cA
	cB = hR
	hU = hO
bK:
	if uint32(l5-2) < 7 {
		cD = aG
		cE = cB
		goto t
	}
	hV = cB
	hW = hU
	aH = d5
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = aG + aH
	*(*int32)(unsafe.Add(a, uint32(x))) = hV
	hX = 4
	y = hT + aH
	ou = *(*int32)(unsafe.Add(a, uint32(y+hX)))
	*(*int32)(unsafe.Add(a, uint32(x+hX))) = ou
	cC = 8
	ov = *(*int32)(unsafe.Add(a, uint32(y+cC)))
	*(*int32)(unsafe.Add(a, uint32(x+cC))) = ov
	hY = 12
	ow = *(*int32)(unsafe.Add(a, uint32(y+hY)))
	*(*int32)(unsafe.Add(a, uint32(x+hY))) = ow
	hZ = 16
	ox = *(*int32)(unsafe.Add(a, uint32(y+hZ)))
	*(*int32)(unsafe.Add(a, uint32(x+hZ))) = ox
	h0 = 20
	oy = *(*int32)(unsafe.Add(a, uint32(y+h0)))
	*(*int32)(unsafe.Add(a, uint32(x+h0))) = oy
	h1 = 24
	oz = *(*int32)(unsafe.Add(a, uint32(y+h1)))
	*(*int32)(unsafe.Add(a, uint32(x+h1))) = oz
	h2 = 28
	oA = *(*int32)(unsafe.Add(a, uint32(y+h2)))
	*(*int32)(unsafe.Add(a, uint32(x+h2))) = oA
	h3 = 32
	h4 = aH + h3
	h5 = *(*int32)(unsafe.Add(a, uint32(y+h3)))
	h6 = hW - cC
	if h6 != 0 {
		hV = h5
		hW = h6
		aH = h4
		goto bL
	}
	cD = aG + h4
	cE = h5
t:
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	h7 = l2 + l5<<2
	h8 = 0
	if l <= f {
		goto bM
	}
	cF = 2
	aI = l5 << (uint(cF) % 32)
	aJ = aI + l1 + (F^-1)<<(uint(cF)%32)
	h9 = 1
	if f <= h9 {
		goto bN
	}
	ia = f
bO:
	cG = l5 - f
	cH = aI + d
	aK = f << 2
	ib = d + aK
	ic = l1 + aK
	cI = h8
	id = l
	S = l0
	aL = h7
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16645(m, S, l1, c, f)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if base.B2i32(30 < F) == 0 {
		goto bQ
	}
	if 16 <= l5 {
		goto bR
	}
	ig = l5
bS:
	G = ig
k:
	ih = G << 2
	cK = d + ih
	m.StepsLeft = b - 1
	Fn16590(m, d, G, l4, l5, S, f, cK)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	T = l5 + f - G
	if T <= 0 {
		goto l
	}
	ii = 0
	if T != 1 {
		goto bT
	}
	iv = cK
	iw = d
	ix = l1
	cP = ii
bU:
	iy = *(*int32)(unsafe.Add(a, uint32(iw)))
	iz = *(*int32)(unsafe.Add(a, uint32(ix)))
	iA = iy - iz
	*(*int32)(unsafe.Add(a, uint32(iv))) = iA - cP
	cQ = base.B2i32(uint32(iy) < uint32(iz)) | base.B2i32(uint32(iA) < uint32(cP))
bV:
	iB = d + T<<2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iC - cQ
	if uint32(cQ) <= uint32(iC) {
		goto l
	}
	aP = F<<3 + aI + c + 12 - ih
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = iD - 1
	if iD == 0 {
		aP = aP + 4
		goto bW
	}
l:
	if l5 == f {
		aU = cI
		goto u
	}
	iE = 0
	if cG != 1 {
		goto bX
	}
	iR = l1
	iS = ic
	iT = ib
	cV = iE
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(iS)))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)))
	iW = iU - iV
	*(*int32)(unsafe.Add(a, uint32(iR))) = iW - cV
	iX = base.B2i32(uint32(iU) < uint32(iV)) | base.B2i32(uint32(iW) < uint32(cV))
bZ:
	iY = iX + cI
	if iY != 2 {
		aU = iY
		goto u
	}
	aT = cH
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = 1
	oH = *(*int32)(unsafe.Add(a, uint32(aT)))
	i0 = oH + iZ
	*(*int32)(unsafe.Add(a, uint32(aT))) = i0
	if i0 == 0 {
		aT = aT + 4
		goto b0
	}
	aU = iZ
u:
	i1 = 0
	if f != 1 {
		goto b1
	}
	je = aJ
	jf = aL
	jg = cH
	c0 = i1
b2:
	jh = *(*int32)(unsafe.Add(a, uint32(jf)))
	ji = *(*int32)(unsafe.Add(a, uint32(jg)))
	jj = jh - ji
	*(*int32)(unsafe.Add(a, uint32(je))) = jj - c0
	jk = base.B2i32(uint32(jh) < uint32(ji)) | base.B2i32(uint32(jj) < uint32(c0))
b3:
	jl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jl - aU
	jm = 0
	if uint32(aU) <= uint32(jl) {
		c1 = jm
		goto v
	}
	aY = l1 + (aI - F<<(uint(cF)%32))
	jn = ia
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = jn - 1
	if jo == 0 {
		goto b5
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = jp - 1
	if jp == 0 {
		aY = aY + 4
		jn = jo
		goto b4
	}
	c1 = jm
v:
	jq = S + aK
	jr = c1 + jk
	js = aL + aK
	c2 = id - f
	if f < c2 {
		cI = jr
		id = c2
		S = jq
		aL = js
		goto bP
	}
	c3 = jr
	i = c2
	aZ = jq
	c4 = js
b6:
	m.StepsLeft = b - 1
	Fn16645(m, aZ, l1, c, i)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if i <= 31 {
		goto b7
	}
	if 16 <= l5 {
		goto b8
	}
	ju = l5
b9:
	H = ju
m:
	c6 = d + H<<2
	m.StepsLeft = b - 1
	Fn16590(m, d, H, l4, l5, aZ, i, c6)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	U = i + l5 - H
	if U <= 0 {
		goto n
	}
	jv = 0
	if U != 1 {
		goto ca
	}
	jI = c6
	jJ = d
	jK = l1
	db = jv
cb:
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)))
	jN = jL - jM
	*(*int32)(unsafe.Add(a, uint32(jI))) = jN - db
	dc = base.B2i32(uint32(jL) < uint32(jM)) | base.B2i32(uint32(jN) < uint32(db))
cc:
	jO = U << 2
	jP = d + jO
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ - dc
	if uint32(dc) <= uint32(jQ) {
		goto n
	}
	a3 = jO + F<<2 + c + 8
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = jR - 1
	if jR == 0 {
		a3 = a3 + 4
		goto cd
	}
n:
	if i == l5 {
		a8 = c3
		goto w
	}
	jS = i << 2
	jT = l1 + jS
	jU = jS + d
	dd = l5 - i
	jV = 0
	if dd != 1 {
		goto ce
	}
	j8 = l1
	j9 = jT
	ka = jU
	di = jV
cf:
	kb = *(*int32)(unsafe.Add(a, uint32(j9)))
	kc = *(*int32)(unsafe.Add(a, uint32(ka)))
	kd = kb - kc
	*(*int32)(unsafe.Add(a, uint32(j8))) = kd - di
	ke = base.B2i32(uint32(kb) < uint32(kc)) | base.B2i32(uint32(kd) < uint32(di))
cg:
	kf = ke + c3
	if kf != 2 {
		a8 = kf
		goto w
	}
	a7 = d + l5<<2
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = 1
	oO = *(*int32)(unsafe.Add(a, uint32(a7)))
	kh = oO + kg
	*(*int32)(unsafe.Add(a, uint32(a7))) = kh
	if kh == 0 {
		a7 = a7 + 4
		goto ch
	}
	a8 = kg
w:
	ki = 2
	dj = l5 << (uint(ki) % 32)
	kj = i << (uint(ki) % 32)
	a9 = l1 + dj - kj
	kk = dj + d
	kl = 0
	if i != 1 {
		goto ci
	}
	kz = a9
	kA = c4
	kB = kk
	kC = kl
cj:
	oP = *(*int32)(unsafe.Add(a, uint32(kA)))
	oQ = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = oP - oQ - kC
ck:
	kD = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = kD - a8
	if uint32(kD) < uint32(a8) {
		goto cl
	}
cm:
	goto c
bH:
	cD = l1
	cE = cy
	goto t
bI:
	aG = l1
	hT = l2
	cB = cy
	hU = aF
	goto bK
bM:
	c3 = h8
	i = l
	aZ = l0
	c4 = h7
	goto b6
bN:
	ia = h9
	goto bO
bQ:
	m.StepsLeft = b - 1
	oC = Fn16566(m, d, l4, l5, S, f)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto l
bR:
	if uint32(l5) <= 60 {
		goto cn
	}
	if uint32(l5) <= 120 {
		goto co
	}
	if uint32(l5) <= 598 {
		goto cp
	}
	cJ = 1
	ie = int32(uint32(l5+cJ) >> (uint(cJ) % 32))
	m.StepsLeft = b - 1
	oE = Fn16579(m, ie, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oF = Fn16580(m, ie, oE)
	a = m.M
	b = m.StepsLeft
	ig = oF << (uint(cJ) % 32)
	goto bS
cn:
	G = (l5 + 1) & 126
	goto k
co:
	G = (l5 + 3) & 252
	goto k
cp:
	G = (l5 + 7) & 2040
	goto k
bT:
	aM = cK
	aN = d
	aO = l1
	ij = T & -2
	cL = ii
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aN)))
	il = *(*int32)(unsafe.Add(a, uint32(aO)))
	im = ik - il
	*(*int32)(unsafe.Add(a, uint32(aM))) = im - cL
	cM = 4
	in = *(*int32)(unsafe.Add(a, uint32(aN+cM)))
	io = *(*int32)(unsafe.Add(a, uint32(aO+cM)))
	ip = in - io
	iq = base.B2i32(uint32(ik) < uint32(il)) | base.B2i32(uint32(im) < uint32(cL))
	*(*int32)(unsafe.Add(a, uint32(aM+cM))) = ip - iq
	cN = base.B2i32(uint32(in) < uint32(io)) | base.B2i32(uint32(ip) < uint32(iq))
	cO = 8
	ir = aM + cO
	is = aO + cO
	it = aN + cO
	iu = ij - 2
	if iu != 0 {
		aM = ir
		aN = it
		aO = is
		ij = iu
		cL = cN
		goto cq
	}
	if T&1 == 0 {
		cQ = cN
		goto bV
	}
	iv = ir
	iw = it
	ix = is
	cP = cN
	goto bU
bX:
	aQ = l1
	aR = ic
	aS = ib
	iF = cG & -2
	cR = iE
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aR)))
	iH = *(*int32)(unsafe.Add(a, uint32(aS)))
	iI = iG - iH
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iI - cR
	cS = 4
	iJ = *(*int32)(unsafe.Add(a, uint32(aR+cS)))
	iK = *(*int32)(unsafe.Add(a, uint32(aS+cS)))
	iL = iJ - iK
	iM = base.B2i32(uint32(iG) < uint32(iH)) | base.B2i32(uint32(iI) < uint32(cR))
	*(*int32)(unsafe.Add(a, uint32(aQ+cS))) = iL - iM
	cT = base.B2i32(uint32(iJ) < uint32(iK)) | base.B2i32(uint32(iL) < uint32(iM))
	cU = 8
	iN = aQ + cU
	iO = aS + cU
	iP = aR + cU
	iQ = iF - 2
	if iQ != 0 {
		aQ = iN
		aR = iP
		aS = iO
		iF = iQ
		cR = cT
		goto cr
	}
	if cG&1 == 0 {
		iX = cT
		goto bZ
	}
	iR = iN
	iS = iP
	iT = iO
	cV = cT
	goto bY
b1:
	aV = aJ
	aW = aL
	aX = cH
	i2 = f & -2
	cW = i1
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	i5 = i3 - i4
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5 - cW
	cX = 4
	i6 = *(*int32)(unsafe.Add(a, uint32(aW+cX)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aX+cX)))
	i8 = i6 - i7
	i9 = base.B2i32(uint32(i3) < uint32(i4)) | base.B2i32(uint32(i5) < uint32(cW))
	*(*int32)(unsafe.Add(a, uint32(aV+cX))) = i8 - i9
	cY = base.B2i32(uint32(i6) < uint32(i7)) | base.B2i32(uint32(i8) < uint32(i9))
	cZ = 8
	ja = aV + cZ
	jb = aX + cZ
	jc = aW + cZ
	jd = i2 - 2
	if jd != 0 {
		aV = ja
		aW = jc
		aX = jb
		i2 = jd
		cW = cY
		goto cs
	}
	if f&1 == 0 {
		jk = cY
		goto b3
	}
	je = ja
	jf = jc
	jg = jb
	c0 = cY
	goto b2
b5:
	c1 = 1
	goto v
b7:
	m.StepsLeft = b - 1
	oJ = Fn16566(m, d, l4, l5, aZ, i)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto n
b8:
	if uint32(l5) <= 60 {
		goto ct
	}
	if uint32(l5) <= 120 {
		goto cu
	}
	if uint32(l5) <= 598 {
		goto cv
	}
	c5 = 1
	jt = int32(uint32(l5+c5) >> (uint(c5) % 32))
	m.StepsLeft = b - 1
	oL = Fn16579(m, jt, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oM = Fn16580(m, jt, oL)
	a = m.M
	b = m.StepsLeft
	ju = oM << (uint(c5) % 32)
	goto b9
ct:
	H = (l5 + 1) & 126
	goto m
cu:
	H = (l5 + 3) & 252
	goto m
cv:
	H = (l5 + 7) & 2040
	goto m
ca:
	a0 = c6
	a1 = d
	a2 = l1
	jw = U & -2
	c7 = jv
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a1)))
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	jz = jx - jy
	*(*int32)(unsafe.Add(a, uint32(a0))) = jz - c7
	c8 = 4
	jA = *(*int32)(unsafe.Add(a, uint32(a1+c8)))
	jB = *(*int32)(unsafe.Add(a, uint32(a2+c8)))
	jC = jA - jB
	jD = base.B2i32(uint32(jx) < uint32(jy)) | base.B2i32(uint32(jz) < uint32(c7))
	*(*int32)(unsafe.Add(a, uint32(a0+c8))) = jC - jD
	c9 = base.B2i32(uint32(jA) < uint32(jB)) | base.B2i32(uint32(jC) < uint32(jD))
	da = 8
	jE = a0 + da
	jF = a2 + da
	jG = a1 + da
	jH = jw - 2
	if jH != 0 {
		a0 = jE
		a1 = jG
		a2 = jF
		jw = jH
		c7 = c9
		goto cw
	}
	if U&1 == 0 {
		dc = c9
		goto cc
	}
	jI = jE
	jJ = jG
	jK = jF
	db = c9
	goto cb
ce:
	a4 = l1
	a5 = jT
	a6 = jU
	jW = dd & -2
	de = jV
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(a5)))
	jY = *(*int32)(unsafe.Add(a, uint32(a6)))
	jZ = jX - jY
	*(*int32)(unsafe.Add(a, uint32(a4))) = jZ - de
	df = 4
	j0 = *(*int32)(unsafe.Add(a, uint32(a5+df)))
	j1 = *(*int32)(unsafe.Add(a, uint32(a6+df)))
	j2 = j0 - j1
	j3 = base.B2i32(uint32(jX) < uint32(jY)) | base.B2i32(uint32(jZ) < uint32(de))
	*(*int32)(unsafe.Add(a, uint32(a4+df))) = j2 - j3
	dg = base.B2i32(uint32(j0) < uint32(j1)) | base.B2i32(uint32(j2) < uint32(j3))
	dh = 8
	j4 = a4 + dh
	j5 = a6 + dh
	j6 = a5 + dh
	j7 = jW - 2
	if j7 != 0 {
		a4 = j4
		a5 = j6
		a6 = j5
		jW = j7
		de = dg
		goto cx
	}
	if dd&1 == 0 {
		ke = dg
		goto cg
	}
	j8 = j4
	j9 = j6
	ka = j5
	di = dg
	goto cf
ci:
	ba = a9
	bb = c4
	bc = kk
	km = i & -2
	dk = kl
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bb)))
	ko = *(*int32)(unsafe.Add(a, uint32(bc)))
	kp = kn - ko
	*(*int32)(unsafe.Add(a, uint32(ba))) = kp - dk
	dl = 4
	kq = *(*int32)(unsafe.Add(a, uint32(bb+dl)))
	kr = *(*int32)(unsafe.Add(a, uint32(bc+dl)))
	ks = kq - kr
	kt = base.B2i32(uint32(kn) < uint32(ko)) | base.B2i32(uint32(kp) < uint32(dk))
	*(*int32)(unsafe.Add(a, uint32(ba+dl))) = ks - kt
	ku = base.B2i32(uint32(kq) < uint32(kr)) | base.B2i32(uint32(ks) < uint32(kt))
	dm = 8
	kv = ba + dm
	kw = bc + dm
	kx = bb + dm
	ky = km - 2
	if ky != 0 {
		ba = kv
		bb = kx
		bc = kw
		km = ky
		dk = ku
		goto cy
	}
	if i&1 == 0 {
		goto ck
	}
	kz = kv
	kA = kx
	kB = kw
	kC = ku
	goto cj
cl:
	kE = 1
	if i <= kE {
		goto cz
	}
	kF = i
cA:
	bd = dj - kj + l1 + 4
	kG = kF
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = kG - 1
	if kH == 0 {
		goto c
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = kI - 1
	if kI == 0 {
		bd = bd + 4
		kG = kH
		goto cB
	}
	goto cm
cz:
	kF = kE
	goto cA
E:
	m.StepsLeft = b - 1
	oT = Fn16566(m, g, l4, l5, l0, n)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto e
F:
	if uint32(l5) <= 60 {
		goto cC
	}
	if uint32(l5) <= 120 {
		goto cD
	}
	if uint32(l5) <= 598 {
		goto cE
	}
	dn = 1
	kJ = int32(uint32(l5+dn) >> (uint(dn) % 32))
	m.StepsLeft = b - 1
	oV = Fn16579(m, kJ, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oW = Fn16580(m, kJ, oV)
	a = m.M
	b = m.StepsLeft
	kK = oW << (uint(dn) % 32)
	goto G
cC:
	A = (l5 + 1) & 126
	goto d
cD:
	A = (l5 + 3) & 252
	goto d
cE:
	A = (l5 + 7) & 2040
	goto d
H:
	be = do
	bf = g
	bg = l2
	kM = V & -2
	dp = kL
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bf)))
	kO = *(*int32)(unsafe.Add(a, uint32(bg)))
	kP = kN - kO
	*(*int32)(unsafe.Add(a, uint32(be))) = kP - dp
	dq = 4
	kQ = *(*int32)(unsafe.Add(a, uint32(bf+dq)))
	kR = *(*int32)(unsafe.Add(a, uint32(bg+dq)))
	kS = kQ - kR
	kT = base.B2i32(uint32(kN) < uint32(kO)) | base.B2i32(uint32(kP) < uint32(dp))
	*(*int32)(unsafe.Add(a, uint32(be+dq))) = kS - kT
	dr = base.B2i32(uint32(kQ) < uint32(kR)) | base.B2i32(uint32(kS) < uint32(kT))
	ds = 8
	kU = be + ds
	kV = bg + ds
	kW = bf + ds
	kX = kM - 2
	if kX != 0 {
		be = kU
		bf = kW
		bg = kV
		kM = kX
		dp = dr
		goto cF
	}
	if V&1 == 0 {
		du = dr
		goto J
	}
	kY = kU
	kZ = kW
	k0 = kV
	dt = dr
	goto I
L:
	bi = l1
	bj = k8
	bk = k9
	lb = l5 & -2
	dw = la
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bj)))
	ld = *(*int32)(unsafe.Add(a, uint32(bk)))
	le = lc - ld
	*(*int32)(unsafe.Add(a, uint32(bi))) = le - dw
	dx = 4
	lf = *(*int32)(unsafe.Add(a, uint32(bj+dx)))
	lg = *(*int32)(unsafe.Add(a, uint32(bk+dx)))
	lh = lf - lg
	li = base.B2i32(uint32(lc) < uint32(ld)) | base.B2i32(uint32(le) < uint32(dw))
	*(*int32)(unsafe.Add(a, uint32(bi+dx))) = lh - li
	dy = base.B2i32(uint32(lf) < uint32(lg)) | base.B2i32(uint32(lh) < uint32(li))
	dz = 8
	lj = bi + dz
	lk = bk + dz
	ll = bj + dz
	lm = lb - 2
	if lm != 0 {
		bi = lj
		bj = ll
		bk = lk
		lb = lm
		dw = dy
		goto cG
	}
	if l5&1 == 0 {
		lt = dy
		goto N
	}
	ln = lj
	lo = ll
	lp = lk
	dA = dy
	goto M
O:
	m.StepsLeft = b - 1
	oZ = Fn16566(m, g, l4, l5, dB, j)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto g
P:
	if uint32(l5) <= 60 {
		goto cH
	}
	if uint32(l5) <= 120 {
		goto cI
	}
	if uint32(l5) <= 598 {
		goto cJ
	}
	dC = 1
	lu = int32(uint32(l5+dC) >> (uint(dC) % 32))
	m.StepsLeft = b - 1
	o1 = Fn16579(m, lu, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o2 = Fn16580(m, lu, o1)
	a = m.M
	b = m.StepsLeft
	lv = o2 << (uint(dC) % 32)
	goto Q
cH:
	I = (l5 + 1) & 126
	goto f
cI:
	I = (l5 + 3) & 252
	goto f
cJ:
	I = (l5 + 7) & 2040
	goto f
R:
	bl = dD
	bm = g
	bn = l1
	ly = W & -2
	dE = lx
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bm)))
	lA = *(*int32)(unsafe.Add(a, uint32(bn)))
	lB = lz - lA
	*(*int32)(unsafe.Add(a, uint32(bl))) = lB - dE
	dF = 4
	lC = *(*int32)(unsafe.Add(a, uint32(bm+dF)))
	lD = *(*int32)(unsafe.Add(a, uint32(bn+dF)))
	lE = lC - lD
	lF = base.B2i32(uint32(lz) < uint32(lA)) | base.B2i32(uint32(lB) < uint32(dE))
	*(*int32)(unsafe.Add(a, uint32(bl+dF))) = lE - lF
	dG = base.B2i32(uint32(lC) < uint32(lD)) | base.B2i32(uint32(lE) < uint32(lF))
	dH = 8
	lG = bl + dH
	lH = bn + dH
	lI = bm + dH
	lJ = ly - 2
	if lJ != 0 {
		bl = lG
		bm = lI
		bn = lH
		ly = lJ
		dE = dG
		goto cK
	}
	if W&1 == 0 {
		dJ = dG
		goto T
	}
	lK = lG
	lL = lI
	lM = lH
	dI = dG
	goto S
V:
	bp = l1
	bq = lV
	br = lW
	lY = dK & -2
	dL = lX
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	l6 = *(*int32)(unsafe.Add(a, uint32(br)))
	l7 = lZ - l6
	*(*int32)(unsafe.Add(a, uint32(bp))) = l7 - dL
	dM = 4
	l8 = *(*int32)(unsafe.Add(a, uint32(bq+dM)))
	l9 = *(*int32)(unsafe.Add(a, uint32(br+dM)))
	ma = l8 - l9
	mb = base.B2i32(uint32(lZ) < uint32(l6)) | base.B2i32(uint32(l7) < uint32(dL))
	*(*int32)(unsafe.Add(a, uint32(bp+dM))) = ma - mb
	dN = base.B2i32(uint32(l8) < uint32(l9)) | base.B2i32(uint32(ma) < uint32(mb))
	dO = 8
	mc = bp + dO
	md = br + dO
	me = bq + dO
	mf = lY - 2
	if mf != 0 {
		bp = mc
		bq = me
		br = md
		lY = mf
		dL = dN
		goto cL
	}
	if dK&1 == 0 {
		mm = dN
		goto X
	}
	mg = mc
	mh = me
	mi = md
	dP = dN
	goto W
Y:
	bs = g + l5<<2
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = 1
	o4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	mp = o4 + mo
	*(*int32)(unsafe.Add(a, uint32(bs))) = mp
	if mp == 0 {
		bs = bs + 4
		goto cM
	}
	dQ = mo
	goto Z
aa:
	bv = bu
	bw = mr
	bx = ms
	mu = j & -2
	dR = mt
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bw)))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)))
	mx = mv - mw
	*(*int32)(unsafe.Add(a, uint32(bv))) = mx - dR
	dS = 4
	my = *(*int32)(unsafe.Add(a, uint32(bw+dS)))
	mz = *(*int32)(unsafe.Add(a, uint32(bx+dS)))
	mA = my - mz
	mB = base.B2i32(uint32(mv) < uint32(mw)) | base.B2i32(uint32(mx) < uint32(dR))
	*(*int32)(unsafe.Add(a, uint32(bv+dS))) = mA - mB
	mC = base.B2i32(uint32(my) < uint32(mz)) | base.B2i32(uint32(mA) < uint32(mB))
	dT = 8
	mD = bv + dT
	mE = bx + dT
	mF = bw + dT
	mG = mu - 2
	if mG != 0 {
		bv = mD
		bw = mF
		bx = mE
		mu = mG
		dR = mC
		goto cN
	}
	if j&1 == 0 {
		goto ac
	}
	mH = mD
	mI = mF
	mJ = mE
	mK = mC
	goto ab
ad:
	mN = mM
	goto ae
ag:
	dU = l0
	dV = l
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	if dV == 1 {
		goto b
	}
	mS = dV - 1
	dW = dU + 4
	mT = *(*int32)(unsafe.Add(a, uint32(dW)))
	if mT == 0 {
		dU = dW
		dV = mS
		goto cO
	}
	mU = mT
	dX = dW
	mV = mS
	goto ah
ai:
	bz = dX + 4
	mW = X & 3
	if mW != 0 {
		goto cP
	}
	m2 = bz
	m3 = bz
	m4 = X
cQ:
	if 3 <= uint32(X-1) {
		goto cR
	}
cS:
	goto aj
cP:
	dY = bz
	dZ = bz
	mX = mW
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = o7 ^ -1
	mY = 4
	mZ = dY + mY
	m0 = dZ + mY
	m1 = mX - 1
	if m1 != 0 {
		dY = mZ
		dZ = m0
		mX = m1
		goto cT
	}
	m2 = mZ
	m3 = m0
	m4 = X & -4
	goto cQ
cR:
	J = m2
	K = m3
	m5 = m4
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(K)))
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = o8 ^ bA
	d0 = 4
	o9 = *(*int32)(unsafe.Add(a, uint32(K+d0)))
	*(*int32)(unsafe.Add(a, uint32(J+d0))) = o9 ^ bA
	m6 = 8
	pa = *(*int32)(unsafe.Add(a, uint32(K+m6)))
	*(*int32)(unsafe.Add(a, uint32(J+m6))) = pa ^ bA
	m7 = 12
	pb = *(*int32)(unsafe.Add(a, uint32(K+m7)))
	*(*int32)(unsafe.Add(a, uint32(J+m7))) = pb ^ bA
	m8 = 16
	m9 = m5 - d0
	if m9 != 0 {
		J = J + m8
		K = K + m8
		m5 = m9
		goto cU
	}
	goto cS
ak:
	bB = l1
	bC = l1
	bD = l4
	nb = l5 & -2
	nc = na
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bD)))
	pc = *(*int32)(unsafe.Add(a, uint32(bC)))
	d1 = nd + pc
	ne = nc + d1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ne
	d2 = 4
	nf = *(*int32)(unsafe.Add(a, uint32(bD+d2)))
	pd = *(*int32)(unsafe.Add(a, uint32(bC+d2)))
	d3 = nf + pd
	ng = d3 + (base.B2i32(uint32(d1) < uint32(nd)) | base.B2i32(uint32(ne) < uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bB+d2))) = ng
	nh = base.B2i32(uint32(d3) < uint32(nf)) | base.B2i32(uint32(ng) < uint32(d3))
	d4 = 8
	ni = bB + d4
	nj = bD + d4
	nk = bC + d4
	nl = nb - 2
	if nl != 0 {
		bB = ni
		bC = nk
		bD = nj
		nb = nl
		nc = nh
		goto cV
	}
	if l5&1 == 0 {
		goto b
	}
	nm = ni
	nn = nk
	no = nj
	np = nh
	goto al
am:
	m.StepsLeft = b - 1
	Fn16533(m, nq)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn16809(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, nl, e, nm, gt, nn, dE, aK, no, np, nq, gu, gv, nr, gw, dF int32
	var ns, nt, nu, nv, gx, bZ, nw, dG, aL, nx, ny, nz, gy, gz, nA, gA int32
	var dH, nB, nC, nD, nE, gB, b0, nF, a4, a5, gC, nG, gD, gE, nH, f int32
	var a6, dI, b1, a7, dJ, b2, gF, gG, gH, gI, gJ, dK, gK, b3, a8, I int32
	var nI, b4, dL, nJ, aM, gL, gM, gN, gO, aN, a9, dM, gP, gQ, gR, gS int32
	var dN, gT, b5, F, am, gU, nK, b6, dO, nL, aO, dP, gV, gW, gX, ba int32
	var b7, p, aP, i, an, c, j, q, aQ, dQ, bb, gY, gZ, dR, g0, g1 int32
	var b8, bc, g2, dS, g3, dT, g4, bd, b9, ca, g5, cb, g6, g7, g8, g9 int32
	var ha, hb, dU, hc, hd, he, dV, cc, hf, dW, hg, hh, hi, hj, hk, hl int32
	var dX, hm, hn, ho, hp, hq, dY, dZ, hr, d0, cd, d1, nM, ce, hs, cf int32
	var ht, hu, d2, nN, hv, hw, be, k, hx, hy, cg, bf, hz, d3, hA, d4 int32
	var hB, bg, ch, ci, hC, hD, cj, hE, hF, hG, hH, hI, hJ, ck, hK, d5 int32
	var d6, d7, cl, hL, hM, hN, hO, hP, hQ, hR, hS, d8, hT, hU, hV, d9 int32
	var hW, hX, hY, hZ, ea, eb, h0, cm, ec, ed, h1, h2, h3, h4, h5, h6 int32
	var h7, ee, h8, h9, ia, ib, ic, id, ie, ef, ig, ih, aR, eg, eh, ii int32
	var ij, ik, cn, ei, bh, bi, av, ej, co, bj, ek, bk, il, im, in, el int32
	var io, cp, bl, ip, em, en, iq, ir, nO, cq, is, it, iu, cr, cs, iv int32
	var iw, ix, eo, ep, iy, iz, eq, iA, iB, iC, iD, iE, iF, bm, iG, bn int32
	var iH, iI, er, iJ, iK, iL, iM, iN, iO, ct, es, bo, et, eu, iP, iQ int32
	var iR, cu, ev, bp, bq, aw, ew, cv, br, ex, bs, iS, iT, iU, ey, iV int32
	var cw, bt, iW, ez, eA, nP, nQ, eB, nR, nS, iX, iY, r, g, nT, iZ int32
	var eC, i0, i1, i2, i3, i4, eD, i5, i6, i7, i8, eE, i9, ja, jb, jc int32
	var eF, cx, jd, cy, je, ao, jf, ap, nU, eG, nV, jg, nW, jh, nX, ji int32
	var nY, jj, nZ, jk, n0, jl, jm, jn, jo, jp, jq, jr, eH, js, eI, jt int32
	var ju, jv, jw, jx, jy, jz, jA, eJ, jB, jC, cz, jD, eK, jE, cA, jF int32
	var jG, aq, jH, ar, n1, eL, n2, jI, n3, jJ, n4, jK, n5, jL, n6, jM int32
	var n7, jN, jO, jP, jQ, jR, jS, bu, n8, eM, cB, jT, eN, jU, jV, jW int32
	var jX, jY, eO, jZ, j0, j1, j2, j3, j4, eP, j5, eQ, j6, aS, aT, j7 int32
	var j8, j9, ka, eR, kb, kc, kd, ke, kf, kg, kh, ki, eS, eT, kj, kk int32
	var n9, oa, s, cC, ob, kl, km, oc, d, kn, ko, ax, kp, od, kq, eU int32
	var oe, of, eV, kr, ks, kt, ku, kv, eW, kw, og, oh, J, cD, cE, cF int32
	var eX, kx, bv, ky, kz, kA, kB, kC, oi, kD, kE, oj, ok, ol, kF, om int32
	var kG, on, kH, kI, kJ, cG, cH, K, ay, ab, cI, kK, eY, eZ, bw, kL int32
	var oo, op, kM, oq, kN, kO, e0, or, kP, cJ, kQ, kR, cK, kS, os, az int32
	var aA, aB, aC, kT, cL, kU, ot, kV, kW, kX, e1, kY, e2, kZ, k0, k1 int32
	var k2, ou, e3, n, e4, ac, e5, o, e6, ad, e7, e8, bx, ae, e9, t int32
	var by, u, fa, aD, fb, y, fc, z, fd, cM, as, k3, k4, k5, k6, cN int32
	var k7, k8, k9, fe, ov, la, ff, cO, fg, cP, fh, aU, fi, cQ, fj, lb int32
	var fk, lc, fl, cR, ld, fm, fn, cS, le, bz, lf, fo, lg, lh, li, lj int32
	var lk, ll, ow, cT, at, lm, ox, ln, lo, lp, cU, lq, lr, ls, fp, oy int32
	var lt, fq, cV, fr, cW, fs, aV, ft, cX, fu, lu, fv, lv, fw, cY, lw int32
	var fx, fy, cZ, lx, bA, ly, lz, fz, oz, lA, oA, lB, oB, lC, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, v, fA, w, L, N, O, af, ag, P, lL int32
	var c0, oC, lM, c1, c2, oD, lN, fB, oE, lO, lP, lQ, fC, bB, fD, lR int32
	var lS, lT, lU, lV, oF, Q, oG, lW, c3, oH, lX, c4, c5, oI, lY, fE int32
	var oJ, lZ, l2, l3, bC, fF, l4, fG, oK, l5, oL, l6, oM, l7, l8, l9 int32
	var ma, R, S, T, U, V, c6, oN, oO, oP, oQ, oR, oS, oT, oU, mb int32
	var oV, oW, mc, oX, md, oY, me, mf, mg, fH, mh, c7, fI, mi, c8, oZ int32
	var c9, da, bD, db, mj, o0, o1, mk, fJ, fK, fL, ml, mm, mn, dc, fM int32
	var bE, bF, aE, fN, dd, bG, fO, bH, mo, mp, mq, fP, mr, de, bI, ms int32
	var fQ, fR, df, x, A, bJ, G, mt, mu, o2, fS, dg, o3, fT, fU, mv int32
	var fV, mw, o4, fW, dh, o5, bK, mx, fX, bL, di, l, bM, dj, B, dk int32
	var my, mz, dl, fY, C, mA, o6, dm, bN, o7, fZ, mB, mC, ah, o8, f0 int32
	var dn, o9, bO, mD, mE, f1, W, h, bP, f2, mF, do, f3, mG, D, pa int32
	var bQ, dp, pb, f4, mH, mI, ai, pc, f5, dq, pd, bR, f6, mJ, f7, mK int32
	var f8, mL, f9, ga, aj, mM, mN, mO, pe, bS, mP, X, pf, gb, dr, pg int32
	var gc, mQ, mR, gd, mS, mT, mU, mV, mW, mX, mY, mZ, ge, ds, gf, dt int32
	var du, ak, dv, dw, m0, dx, m1, gg, E, m2, ph, dy, gh, pi, gi, m3 int32
	var al, pj, gj, dz, pk, bT, m4, m5, m6, m7, m8, aW, aX, dA, gk, gl int32
	var m9, na, nb, dB, gm, bU, bV, aF, gn, dC, bW, gp, bX, nc, nd, ne int32
	var gq, nf, dD, bY, ng, gr, nh, gs, aY, aG, aZ, a0, a1, ni, pl, aH int32
	var aI, a2, aJ, au, nj, pm, H, Y, Z, aa, nk int32
	_, _, _, _, _, _, _, _, _, _ = oC, oD, oH, oI, oO, oQ, oS, oU, oZ, pe
	a3 = 0
	nl = m.G0
	e = nl - 32
	m.G0 = e
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if nm != 2 {
		goto ai
	}
	dE = 1
	aK = l0 + 48
	m.StepsLeft = b - 1
	no = Fn16774(m, aK, e+28, dE)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no == 0 {
		goto aj
	}
	dG = 2
	aL = l0 - -64
	m.StepsLeft = b - 1
	nx = Fn16774(m, aL, e+24, dG)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if nx != 0 {
		goto ak
	}
	nz = *(*int32)(unsafe.Add(a, _consts[34]))
	if nz != 0 {
		a4 = dG
		a5 = aL
		goto f
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if gy == 10 {
		goto al
	}
	gA = aL
	dH = gy
am:
	switch dH {
	case 0:
		gB = 8620815
		goto F
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	nE = Fn688(m, dH)
	a = m.M
	b = m.StepsLeft
	b0 = nE
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, e)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	a4 = dG
	a5 = aL
f:
	gC = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, a4, gC, gC, a5)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nk = e
aq:
	m.G0 = nk + 32
	m.StepsLeft = b
	return
ak:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	nH = m.G0
	f = nH - 16
	m.G0 = f
	a6 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(dI)))
	a7 = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	if a7 == 0 {
		goto ar
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if a6 == 0 {
		goto as
	}
	if (b1|b2)&1 == 0 {
		H = l1
		Y = a3
		Z = e
		aa = f
		goto b
	}
	gF = a7 >> 31
	gG = a7 ^ gF - gF
	if b2 == 0 {
		goto at
	}
	b3 = dJ
	a8 = gG
	I = b2
au:
	if I&255 == 0 {
		goto av
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(I&(0-I))+uint32(_consts[29]))))
	aM = nI - 2
aw:
	gL = int32(uint32(I) >> (uint(aM) % 32))
	if base.B2i32(aM == 0)|base.B2i32(a8 < 2) != 0 {
		aN = gL
		a9 = a8
		goto G
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	gN = int32(int64(gM<<(uint(32-aM)%32)) | int64(gL))
	if a8 != 2 {
		aN = gN
		a9 = a8
		goto G
	}
	if int32(uint32(gM)>>(uint(aM)%32)) != 0 {
		goto ax
	}
	gO = 1
ay:
	aN = gN
	a9 = gO
G:
	dM = a6 >> 31
	gP = a6 ^ dM - dM
	if b1 == 0 {
		goto az
	}
	b5 = dI
	F = b1
	am = gP
aA:
	gU = int32(uint32(a6&a7)>>30)&2 ^ aN&dM
	if a9 <= am {
		goto aB
	}
	if F&255 == 0 {
		goto aC
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(F&(0-F))+uint32(_consts[29]))))
	aO = nK - 2
aD:
	dP = int32(uint32(F) >> (uint(aO) % 32))
	if am < 2 {
		ba = dP
		b7 = am
		goto j
	}
	if aO == 0 {
		ba = dP
		b7 = am
		goto j
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	gW = int32(int64(gV<<(uint(32-aO)%32)) | int64(dP))
	if am != 2 {
		ba = gW
		b7 = am
		goto j
	}
	if int32(uint32(gV)>>(uint(aO)%32)) != 0 {
		goto aE
	}
	gX = 1
aF:
	ba = gW
	b7 = gX
j:
	p = b3
	aP = aN
	i = a9
	an = b5
	c = ba
	j = b7
	q = aO
	aQ = aN&ba ^ gU
aG:
	if j == 1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if j<<1 <= i {
		goto aI
	}
	eB = j << 3
	if uint32(eB) <= 32512 {
		iX = eB
		goto H
	}
	m.StepsLeft = b - 1
	nR = Fn16532(m, f+12, eB)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	r = nR
I:
	g = r + j<<2
	if j < i {
		goto aJ
	}
	if j == 0 {
		goto aK
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	eC = j - 1
	i0 = eC & 7
	if i0 == 0 {
		goto aL
	}
	i1 = p
	i2 = eC
	i3 = i0
	i4 = iZ
	eD = r
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = i4
	i5 = 1
	i6 = i2 - i5
	i7 = 4
	i8 = eD + i7
	eE = i1 + i7
	i9 = *(*int32)(unsafe.Add(a, uint32(eE)))
	ja = i3 - i5
	if ja != 0 {
		i1 = eE
		i2 = i6
		i3 = ja
		i4 = i9
		eD = i8
		goto aM
	}
	jb = eE
	jc = i6
	eF = i9
	cx = i8
aN:
	if 7 <= uint32(j-2) {
		goto aO
	}
	jp = eF
	jq = cx
aP:
	*(*int32)(unsafe.Add(a, uint32(jq))) = jp
	if q != 0 {
		goto k
	}
aQ:
	if j != 0 {
		goto aR
	}
	s = 0
	cC = aQ
l:
	ob = *(*int32)(unsafe.Add(a, uint32(r)))
	kl = 2
	km = 1
	oc = m.G0
	d = oc - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ob<<(uint(kl)%32)&12 | (int32(uint32(cC)>>(uint(km)%32))&km | c&kl)
	if 1000 <= s {
		goto aS
	}
	kv = s
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	eW = kv << 2
	if uint32(eW) <= 32512 {
		goto aU
	}
	m.StepsLeft = b - 1
	og = Fn16532(m, d+24, eW)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	J = og
aV:
	if 1000 <= s {
		goto aW
	}
	cH = s
aX:
	if 3 <= cH {
		goto aY
	}
	fI = r
	mi = cH
aZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oZ = base.B2i32(15 < uint32(c8))
	if 15 < uint32(c8) {
		goto a0
	}
	c9 = fI
a1:
	if 15 < uint32(c8) {
		goto a2
	}
	da = g
a3:
	if mi == 1 {
		goto a4
	}
	fR = 1
	df = c8 & fR << (uint(fR) % 32)
	x = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c9)))
	bJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	G = *(*int32)(unsafe.Add(a, uint32(da)))
	if bJ|base.B2i32(G != fR) == 0 {
		gs = df
		goto m
	}
	if A == 0 {
		goto a5
	}
	if A&1 == 0 {
		goto a6
	}
	fX = x
	bL = A
	di = df
a7:
	if fX != 0 {
		goto a8
	}
	if bJ == 0 {
		goto a9
	}
	mS = G
	mT = bL
	mU = bJ
	mV = di ^ G&bL
ba:
	ge = mS
	ds = mT
	gf = mU
	dt = mV
J:
	if ds == 1 {
		goto bb
	}
	du = ge
	ak = ds
	dv = gf
	dw = dt
K:
	if dv != 0 {
		goto bc
	}
	m7 = du
	m8 = dw
bd:
	aW = ak
	aX = m7
	dA = m8
L:
	gk = 0
	if aX == gk {
		gr = gk
		goto n
	}
	if aX&1 == 0 {
		goto be
	}
	dB = aX
	gm = dA
bf:
	if dB == 1 {
		ng = gm
		goto M
	}
	bV = dB
	gn = aW
	bW = gm
	bX = base.B2i32(uint32(aW) <= uint32(dB))
	bU = bV
	aF = gn
	dC = bW
	gp = bX
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gp == 0 {
		goto bg
	}
	nc = bU
	nd = dC
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = nc - aF
	if ne == 0 {
		gr = gk
		goto n
	}
	gq = ne
	nf = nd
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = nf ^ (int32(uint32(aF)>>1) ^ aF)
	bY = int32(uint32(gq) >> 1)
	if gq&2 == 0 {
		gq = bY
		nf = dD
		goto bi
	}
	if bY == 1 {
		ng = dD
		goto M
	}
	if uint32(aF) <= uint32(bY) {
		nc = bY
		nd = dD
		goto bh
	}
	bV = bY
	bW = dD
	bX = 0
	bU = bV
	dC = bW
	gp = bX
	goto N
ai:
	gt = 2
	m.StepsLeft = b - 1
	Fn692(m, gt, gt)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn == 0 {
		a4 = a3
		a5 = a3
		goto f
	}
a:
	m.StepsLeft = b
	return
aj:
	nq = *(*int32)(unsafe.Add(a, _consts[34]))
	if nq != 0 {
		a4 = dE
		a5 = aK
		goto f
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if gu == 10 {
		goto bj
	}
	gw = aK
	dF = gu
bk:
	switch dF {
	case 0:
		gx = 8620815
		goto O
	default:
	case 2:
		goto bl
	case 3:
		goto bm
	case 8:
		goto bn
	}
	m.StepsLeft = b - 1
	nv = Fn688(m, dF)
	a = m.M
	b = m.StepsLeft
	bZ = nv
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bZ
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, e+16)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	a4 = dE
	a5 = aK
	goto f
bj:
	gv = *(*int32)(unsafe.Add(a, uint32(aK)))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+16)))
	gw = gv + 8
	dF = nr
	goto bk
O:
	bZ = gx
	goto o
bm:
	gx = 8667609
	goto O
bl:
	bZ = 8681756
	goto o
bn:
	ns = *(*int32)(unsafe.Add(a, uint32(gw)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+16))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	bZ = nu + 16
	goto o
al:
	gz = *(*int32)(unsafe.Add(a, uint32(aL)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+16)))
	gA = gz + 8
	dH = nA
	goto am
F:
	b0 = gB
	goto i
ao:
	gB = 8667609
	goto F
an:
	b0 = 8681756
	goto i
ap:
	nB = *(*int32)(unsafe.Add(a, uint32(gA)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+16))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	b0 = nD + 16
	goto i
b:
	m.G0 = aa + 16
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	nk = Z
	goto aq
ar:
	switch a6 + 1 {
	case 0, 2:
	default:
		H = l1
		Y = a3
		Z = e
		aa = f
		goto b
	}
	H = l1
	Y = base.B2i32(b1 == 1)
	Z = e
	aa = f
	goto b
as:
	switch a7 + 1 {
	case 0, 2:
	default:
		H = l1
		Y = a3
		Z = e
		aa = f
		goto b
	}
	H = l1
	Y = base.B2i32(b2 == 1)
	Z = e
	aa = f
	goto b
at:
	gH = dJ
	gI = gG
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = gI - 1
	dK = gH + 4
	gK = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gK == 0 {
		gH = dK
		gI = gJ
		goto bo
	}
	b3 = dK
	a8 = gJ
	I = gK
	goto au
p:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4&(0-b4))+uint32(_consts[29]))))
	aM = dL + nJ
	goto aw
bp:
	if I&16711680 != 0 {
		goto bq
	}
	b4 = int32(uint32(I) >> 24)
	dL = 22
	goto p
av:
	if I&65280 == 0 {
		goto bp
	}
	b4 = int32(uint32(I) >> 8)
	dL = 6
	goto p
bq:
	b4 = int32(uint32(I) >> 16)
	dL = 14
	goto p
ax:
	gO = 2
	goto ay
az:
	gQ = dI
	gR = gP
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = gR - 1
	dN = gQ + 4
	gT = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gT == 0 {
		gQ = dN
		gR = gS
		goto br
	}
	b5 = dN
	F = gT
	am = gS
	goto aA
aB:
	p = b5
	aP = F
	i = am
	an = b3
	c = aN
	j = a9
	q = aM
	aQ = gU
	goto aG
q:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(b6&(0-b6))+uint32(_consts[29]))))
	aO = dO + nL
	goto aD
bs:
	if F&16711680 != 0 {
		goto bt
	}
	b6 = int32(uint32(F) >> 24)
	dO = 22
	goto q
aC:
	if F&65280 == 0 {
		goto bs
	}
	b6 = int32(uint32(F) >> 8)
	dO = 6
	goto q
bt:
	b6 = int32(uint32(F) >> 16)
	dO = 14
	goto q
aE:
	gX = 2
	goto aF
aH:
	dQ = 1
	bb = (int32(uint32(aP)>>(uint(dQ)%32))^aP)&(q<<(uint(dQ)%32)) ^ aQ
	if c == dQ {
		goto bu
	}
	if 2 <= i {
		goto bv
	}
	es = bb
	bo = aP
bw:
	et = 0
	if bo == et {
		ez = et
		goto r
	}
	if bo&1 == 0 {
		goto bx
	}
	cu = bo
	ev = es
by:
	if cu == 1 {
		iW = ev
		goto P
	}
	bq = cu
	ew = c
	br = ev
	bs = base.B2i32(uint32(c) <= uint32(cu))
	bp = bq
	aw = ew
	cv = br
	ex = bs
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ex == 0 {
		goto bz
	}
	iS = bp
	iT = cv
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = iS - aw
	if iU == 0 {
		ez = et
		goto r
	}
	ey = iU
	iV = iT
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = iV ^ (int32(uint32(aw)>>1) ^ aw)
	bt = int32(uint32(ey) >> 1)
	if ey&2 == 0 {
		ey = bt
		iV = cw
		goto bB
	}
	if bt == 1 {
		iW = cw
		goto P
	}
	if uint32(aw) <= uint32(bt) {
		iS = bt
		iT = cw
		goto bA
	}
	bq = bt
	br = cw
	bs = 0
	bp = bq
	cv = br
	ex = bs
	goto Q
bu:
	H = l1
	Y = 1 - bb&2
	Z = e
	aa = f
	goto b
bv:
	if 10 <= uint32(i) {
		goto bC
	}
	if i == 1 {
		goto bD
	}
	cq = 2
	is = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>1)&127)+uint32(_consts[33]))))
	it = (cq - c*is) * is
	iu = it * (cq - c*it)
	cr = int32(uint32(c) >> 16)
	cs = c & 65535
	if i <= cq {
		goto bE
	}
	iv = i
bF:
	iw = iv - 1
	ix = iw
	eo = p
	ep = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iy = *(*int32)(unsafe.Add(a, uint32(eo)))
	iz = (iy - ep) * iu
	eq = 16
	iA = int32(uint32(iz) >> (uint(eq) % 32))
	iB = iA * cs
	iC = iz & 65535
	iD = iB + iC*cr + int32(uint32(iC*cs)>>(uint(eq)%32))
	iE = cr * iA
	if uint32(iD) < uint32(iB) {
		goto bH
	}
	iF = iE
bI:
	bm = int32(uint32(iD)>>(uint(eq)%32)) + base.B2i32(uint32(iy) < uint32(ep)) + iF
	iG = ix - 1
	if iG != 0 {
		ix = iG
		eo = eo + 4
		ep = bm
		goto bG
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p+iw<<2)))
	if uint32(bn) <= uint32(c) {
		goto bJ
	}
	iI = (bn - bm) * iu
	er = 16
	iJ = int32(uint32(iI) >> (uint(er) % 32))
	iK = iJ * cs
	iL = iI & 65535
	iM = iK + iL*cr + int32(uint32(iL*cs)>>(uint(er)%32))
	iN = iJ * cr
	if uint32(iM) < uint32(iK) {
		goto bK
	}
	iO = iN
bL:
	ct = int32(uint32(iM)>>(uint(er)%32)) + base.B2i32(uint32(bn) < uint32(bm)) + iO
s:
	es = bb ^ c
	bo = ct
	goto bw
bC:
	if i == 0 {
		goto bM
	}
	if c < 0 {
		goto bN
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p+i<<2-4)))
	if uint32(c) <= uint32(cd) {
		goto bO
	}
	d1 = i - 1
	if d1 == 0 {
		ih = cd
		goto bP
	}
	nM = *(*int32)(unsafe.Add(a, uint32(p+d1<<2-4)))
	ce = d1
	hs = cd
	cf = nM
bQ:
	if uint32(c) < 256 {
		goto bR
	}
	ht = 9
bS:
	if uint32(c) < 16777216 {
		goto bT
	}
	hu = 25
bU:
	if uint32(c) < 65536 {
		goto bV
	}
	d2 = hu
bW:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(d2)%32)))+uint32(_consts[29]))))
	hv = d2 + nN
	hw = hv - 1
	be = 33 - hv
	k = c << (uint(be) % 32)
	hx = int32(int64(k) ^ int64(int32(-1)))
	hy = 16
	cg = int32(uint32(k) >> (uint(hy) % 32))
	bf = base.I32_div_u_s(hx, cg)
	hz = 65535
	d3 = (hx-cg*bf)<<(uint(hy)%32) | hz
	hA = k & hz
	d4 = hA * bf
	if uint32(d4) <= uint32(d3) {
		ch = bf
		ci = d3
		goto t
	}
	hB = bf - 1
	bg = int32(int64(d3) + int64(k))
	if uint32(bg) < uint32(k) {
		goto bX
	}
	if uint32(d4) <= uint32(bg) {
		goto bY
	}
	ch = bf - 2
	ci = int32(int64(bg) + int64(k))
t:
	hC = int32(int64(hs<<(uint(be)%32)) | int64(int32(uint32(cf)>>(uint(hw)%32))))
	hD = ci - d4
	cj = base.I32_div_u_s(hD, cg)
	hE = (hD-cj*cg)<<16 | 65535
	hF = cj * hA
	if uint32(hE) < uint32(hF) {
		goto bZ
	}
	ck = cj
b0:
	hK = ck | ch<<16
	if ce <= 1 {
		goto b1
	}
	d5 = int32(uint32(hK) >> 16)
	d6 = ck & 65535
	d7 = ce<<2 + p - 8
	cl = hC
	hL = cf
	hM = ce - 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = 16
	hO = int32(uint32(cl) >> (uint(hN) % 32))
	hP = hO * d5
	hQ = hO * d6
	hR = cl & 65535
	hS = hR * d6
	d8 = hQ + hR*d5 + int32(uint32(hS)>>(uint(hN)%32))
	if uint32(d8) < uint32(hQ) {
		goto b3
	}
	hT = hP
b4:
	hU = 16
	hV = hS&65535 | d8<<(uint(hU)%32)
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	hW = int32(int64(hL<<(uint(be)%32)) | int64(int32(uint32(d9)>>(uint(hw)%32))))
	hX = hV + hW
	hY = (cl+(hT+int32(uint32(d8)>>(uint(hU)%32)))^-1-base.B2i32(uint32(hX) < uint32(hV)))*k + hW
	if uint32(hX) < uint32(hY) {
		goto b5
	}
	hZ = 0
b6:
	ea = hZ + hY
	if uint32(k) <= uint32(ea) {
		goto b7
	}
	eb = ea
b8:
	h0 = hM - 1
	if 0 < h0 {
		d7 = d7 - 4
		cl = eb
		hL = d9
		hM = h0
		goto b2
	}
	cm = eb
	ec = d5
	ed = d6
	h1 = d9
b9:
	h2 = 16
	h3 = int32(uint32(cm) >> (uint(h2) % 32))
	h4 = h3 * ec
	h5 = h3 * ed
	h6 = cm & 65535
	h7 = h6 * ed
	ee = h5 + h6*ec + int32(uint32(h7)>>(uint(h2)%32))
	if uint32(ee) < uint32(h5) {
		goto ca
	}
	h8 = h4
cb:
	h9 = 16
	ia = h7&65535 | ee<<(uint(h9)%32)
	ib = h1 << (uint(be) % 32)
	ic = int32(int64(ia) + int64(ib))
	id = int32(int64((cm+(h8+int32(uint32(ee)>>(uint(h9)%32)))^-1-base.B2i32(uint32(ic) < uint32(ia)))*k) + int64(ib))
	if uint32(ic) < uint32(id) {
		goto cc
	}
	ie = 0
cd:
	ef = ie + id
	if uint32(k) <= uint32(ef) {
		goto ce
	}
	ig = ef
cf:
	ih = int32(uint32(ig) >> (uint(be) % 32))
bP:
	aR = ih
R:
	eg = 0
	if aR == eg {
		em = eg
		goto u
	}
	if aR&1 == 0 {
		goto cg
	}
	cn = aR
	ei = bb
ch:
	if cn == 1 {
		ip = ei
		goto S
	}
	bi = cn
	ej = c
	bj = ei
	bk = base.B2i32(uint32(c) <= uint32(cn))
	bh = bi
	av = ej
	co = bj
	ek = bk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ek == 0 {
		goto ci
	}
	il = bh
	im = co
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = il - av
	if in == 0 {
		em = eg
		goto u
	}
	el = in
	io = im
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = io ^ (int32(uint32(av)>>1) ^ av)
	bl = int32(uint32(el) >> 1)
	if el&2 == 0 {
		el = bl
		io = cp
		goto ck
	}
	if bl == 1 {
		ip = cp
		goto S
	}
	if uint32(av) <= uint32(bl) {
		il = bl
		im = cp
		goto cj
	}
	bi = bl
	bj = cp
	bk = 0
	bh = bi
	co = bj
	ek = bk
	goto T
bM:
	aR = 0
	goto R
bN:
	gY = *(*int32)(unsafe.Add(a, uint32(p+i<<2-4)))
	if uint32(c) <= uint32(gY) {
		goto cl
	}
	gZ = 0
cm:
	dR = gY - gZ
	if i == 1 {
		d0 = dR
		goto U
	}
	g0 = c ^ -1
	g1 = 16
	b8 = int32(uint32(c) >> (uint(g1) % 32))
	bc = base.I32_div_u_s(g0, b8)
	g2 = 65535
	dS = (g0-bc*b8)<<(uint(g1)%32) | g2
	g3 = c & g2
	dT = bc * g3
	if uint32(dT) <= uint32(dS) {
		b9 = bc
		ca = dS
		goto v
	}
	g4 = bc - 1
	bd = c + dS
	if uint32(bd) < uint32(c) {
		goto cn
	}
	if uint32(dT) <= uint32(bd) {
		goto co
	}
	b9 = bc - 2
	ca = c + bd
v:
	g5 = ca - dT
	cb = base.I32_div_u_s(g5, b8)
	g6 = (g5-cb*b8)<<16 | 65535
	g7 = cb * g3
	if uint32(g6) < uint32(g7) {
		goto cp
	}
	dU = cb
cq:
	if i < 2 {
		d0 = dR
		goto U
	}
	hc = dU & 65535
	hd = 16
	he = int32(uint32(dU|b9<<(uint(hd)%32)) >> (uint(hd) % 32))
	dV = i<<2 + p - 8
	cc = dR
	hf = i - 1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	hg = 16
	hh = int32(uint32(cc) >> (uint(hg) % 32))
	hi = hh * he
	hj = hh * hc
	hk = cc & 65535
	hl = hk * hc
	dX = hj + hk*he + int32(uint32(hl)>>(uint(hg)%32))
	if uint32(dX) < uint32(hj) {
		goto cs
	}
	hm = hi
ct:
	hn = 16
	ho = dW + (hl&65535 | dX<<(uint(hn)%32))
	hp = dW - (cc+(hm+int32(uint32(dX)>>(uint(hn)%32)))+base.B2i32(uint32(ho) < uint32(dW))+1)*c
	if uint32(ho) < uint32(hp) {
		goto cu
	}
	hq = 0
cv:
	dY = hq + hp
	if uint32(c) <= uint32(dY) {
		goto cw
	}
	dZ = dY
cx:
	hr = hf - 1
	if 0 < hr {
		dV = dV - 4
		cc = dZ
		hf = hr
		goto cr
	}
	d0 = dZ
U:
	aR = d0
	goto R
cl:
	gZ = c
	goto cm
cn:
	b9 = g4
	ca = bd
	goto v
co:
	b9 = g4
	ca = bd
	goto v
cp:
	g8 = -1
	g9 = c + g6
	if uint32(g9) < uint32(g7) {
		goto cy
	}
	ha = g8
cz:
	if uint32(g9) < uint32(c) {
		goto cA
	}
	hb = ha
cB:
	dU = cb + hb
	goto cq
cy:
	ha = -2
	goto cz
cA:
	hb = g8
	goto cB
cs:
	hm = hi + 65536
	goto ct
cu:
	hq = c
	goto cv
cw:
	dZ = dY - c
	goto cx
bO:
	ce = i
	hs = 0
	cf = cd
	goto bQ
bR:
	ht = 1
	goto bS
bT:
	hu = 17
	goto bU
bV:
	d2 = ht
	goto bW
bX:
	ch = hB
	ci = bg
	goto t
bY:
	ch = hB
	ci = bg
	goto t
bZ:
	hG = -1
	hH = int32(int64(hE) + int64(k))
	if uint32(hH) < uint32(hF) {
		goto cC
	}
	hI = hG
cD:
	if uint32(hH) < uint32(k) {
		goto cE
	}
	hJ = hI
cF:
	ck = cj + hJ
	goto b0
cC:
	hI = -2
	goto cD
cE:
	hJ = hG
	goto cF
b1:
	cm = hC
	ec = int32(uint32(hK) >> 16)
	ed = ck & 65535
	h1 = cf
	goto b9
b3:
	hT = hP + 65536
	goto b4
b5:
	hZ = k
	goto b6
b7:
	eb = ea - k
	goto b8
ca:
	h8 = h4 + 65536
	goto cb
cc:
	ie = k
	goto cd
ce:
	ig = ef - k
	goto cf
cG:
	H = l1
	Y = em
	Z = e
	aa = f
	goto b
u:
	goto cG
cg:
	eh = aR
	ii = bb
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = ii ^ (int32(uint32(c)>>1) ^ c)
	ik = int32(uint32(eh) >> 1)
	if eh&2 == 0 {
		eh = ik
		ii = ij
		goto cH
	}
	cn = ik
	ei = ij
	goto ch
S:
	em = 1 - ip&2
	goto u
ci:
	bi = av
	ej = bh
	bj = bh&av ^ co
	bk = 1
	bh = bi
	av = ej
	co = bj
	ek = bk
	goto T
bD:
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en == 0 {
		nO = base.I32_rem_u_s(0-en, c)
		ct = nO
		goto s
	}
	iq = base.I32_rem_u_s(en, c)
	if iq != 0 {
		goto cI
	}
	ir = 0
cJ:
	ct = ir
	goto s
cI:
	ir = c - iq
	goto cJ
bE:
	iv = cq
	goto bF
bH:
	iF = iE + 65536
	goto bI
bJ:
	if uint32(bm) < uint32(bn) {
		goto cK
	}
	iH = 0
cL:
	ct = bm - bn + iH
	goto s
cK:
	iH = c
	goto cL
bK:
	iO = iN + 65536
	goto bL
cM:
	H = l1
	Y = ez
	Z = e
	aa = f
	goto b
r:
	goto cM
bx:
	eu = bo
	iP = es
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = iP ^ (int32(uint32(c)>>1) ^ c)
	iR = int32(uint32(eu) >> 1)
	if eu&2 == 0 {
		eu = iR
		iP = iQ
		goto cN
	}
	cu = iR
	ev = iQ
	goto by
P:
	ez = 1 - iW&2
	goto r
bz:
	bq = aw
	ew = bp
	br = bp&aw ^ cv
	bs = 1
	bp = bq
	aw = ew
	cv = br
	ex = bs
	goto Q
H:
	iY = f - (iX+15)&-16
	m.G0 = iY
	r = iY
	goto I
aI:
	eA = i<<2 + 4
	if uint32(eA) <= 32512 {
		iX = eA
		goto H
	}
	m.StepsLeft = b - 1
	nP = Fn16532(m, f+12, eA)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	r = nP
	goto I
k:
	bu = 32 - q
	n8 = *(*int32)(unsafe.Add(a, uint32(an)))
	eM = int32(uint32(n8) >> (uint(q) % 32))
	cB = j - 1
	if cB == 0 {
		eS = g
		eT = eM
		goto V
	}
	jT = cB & 3
	if jT != 0 {
		goto cO
	}
	eP = g
	j5 = an
	eQ = eM
	j6 = cB
cP:
	if uint32(j-2) < 3 {
		eS = eP
		eT = eQ
		goto V
	}
	aS = eP
	aT = j5 + 16
	j7 = eQ
	j8 = j6
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = 12
	ka = *(*int32)(unsafe.Add(a, uint32(aT-j9)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(int64(ka<<(uint(bu)%32)) + int64(j7))
	eR = 4
	kb = 8
	kc = *(*int32)(unsafe.Add(a, uint32(aT-kb)))
	*(*int32)(unsafe.Add(a, uint32(aS+eR))) = int32(int64(kc<<(uint(bu)%32)) | int64(int32(uint32(ka)>>(uint(q)%32))))
	kd = *(*int32)(unsafe.Add(a, uint32(aT-eR)))
	*(*int32)(unsafe.Add(a, uint32(aS+kb))) = int32(int64(kd<<(uint(bu)%32)) | int64(int32(uint32(kc)>>(uint(q)%32))))
	ke = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS+j9))) = int32(int64(ke<<(uint(bu)%32)) | int64(int32(uint32(kd)>>(uint(q)%32))))
	kf = 16
	kg = aS + kf
	kh = int32(uint32(ke) >> (uint(q) % 32))
	ki = j8 - eR
	if ki != 0 {
		aS = kg
		aT = aT + kf
		j7 = kh
		j8 = ki
		goto cQ
	}
	eS = kg
	eT = kh
V:
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	kj = 1
	kk = j<<2 - 4
	n9 = *(*int32)(unsafe.Add(a, uint32(g+kk)))
	oa = *(*int32)(unsafe.Add(a, uint32(r+kk)))
	s = j - base.B2i32(n9|oa == 0)
	cC = (int32(uint32(aP)>>(uint(kj)%32))^aP)&(q<<(uint(kj)%32)) ^ aQ
	goto l
aR:
	jr = *(*int32)(unsafe.Add(a, uint32(an)))
	eH = j - 1
	js = eH & 7
	if js == 0 {
		goto cR
	}
	eI = g
	jt = js
	ju = an
	jv = jr
	jw = eH
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jv
	jx = 1
	jy = jw - jx
	jz = 4
	jA = eI + jz
	eJ = ju + jz
	jB = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jC = jt - jx
	if jC != 0 {
		eI = jA
		jt = jC
		ju = eJ
		jv = jB
		jw = jy
		goto cS
	}
	cz = jA
	jD = eJ
	eK = jB
	jE = jy
cT:
	if 7 <= uint32(j-2) {
		goto cU
	}
	jR = eK
	jS = cz
cV:
	*(*int32)(unsafe.Add(a, uint32(jS))) = jR
	s = j
	cC = aQ
	goto l
aK:
	if q != 0 {
		goto k
	}
	s = 0
	cC = aQ
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn16620(m, g, r, p, i, an, j)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if q == 0 {
		goto aQ
	}
	goto k
aL:
	jb = p
	jc = eC
	eF = iZ
	cx = r
	goto aN
aO:
	jd = jc
	cy = 0
	je = eF
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = cy + cx
	*(*int32)(unsafe.Add(a, uint32(ao))) = je
	jf = 4
	ap = jb + cy
	nU = *(*int32)(unsafe.Add(a, uint32(ap+jf)))
	*(*int32)(unsafe.Add(a, uint32(ao+jf))) = nU
	eG = 8
	nV = *(*int32)(unsafe.Add(a, uint32(ap+eG)))
	*(*int32)(unsafe.Add(a, uint32(ao+eG))) = nV
	jg = 12
	nW = *(*int32)(unsafe.Add(a, uint32(ap+jg)))
	*(*int32)(unsafe.Add(a, uint32(ao+jg))) = nW
	jh = 16
	nX = *(*int32)(unsafe.Add(a, uint32(ap+jh)))
	*(*int32)(unsafe.Add(a, uint32(ao+jh))) = nX
	ji = 20
	nY = *(*int32)(unsafe.Add(a, uint32(ap+ji)))
	*(*int32)(unsafe.Add(a, uint32(ao+ji))) = nY
	jj = 24
	nZ = *(*int32)(unsafe.Add(a, uint32(ap+jj)))
	*(*int32)(unsafe.Add(a, uint32(ao+jj))) = nZ
	jk = 28
	n0 = *(*int32)(unsafe.Add(a, uint32(ap+jk)))
	*(*int32)(unsafe.Add(a, uint32(ao+jk))) = n0
	jl = 32
	jm = cy + jl
	jn = *(*int32)(unsafe.Add(a, uint32(ap+jl)))
	jo = jd - eG
	if jo != 0 {
		jd = jo
		cy = jm
		je = jn
		goto cW
	}
	jp = jn
	jq = jm + cx
	goto aP
cR:
	cz = g
	jD = an
	eK = jr
	jE = eH
	goto cT
cU:
	cA = 0
	jF = eK
	jG = jE
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = cz + cA
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	jH = 4
	ar = cA + jD
	n1 = *(*int32)(unsafe.Add(a, uint32(ar+jH)))
	*(*int32)(unsafe.Add(a, uint32(aq+jH))) = n1
	eL = 8
	n2 = *(*int32)(unsafe.Add(a, uint32(ar+eL)))
	*(*int32)(unsafe.Add(a, uint32(aq+eL))) = n2
	jI = 12
	n3 = *(*int32)(unsafe.Add(a, uint32(ar+jI)))
	*(*int32)(unsafe.Add(a, uint32(aq+jI))) = n3
	jJ = 16
	n4 = *(*int32)(unsafe.Add(a, uint32(ar+jJ)))
	*(*int32)(unsafe.Add(a, uint32(aq+jJ))) = n4
	jK = 20
	n5 = *(*int32)(unsafe.Add(a, uint32(ar+jK)))
	*(*int32)(unsafe.Add(a, uint32(aq+jK))) = n5
	jL = 24
	n6 = *(*int32)(unsafe.Add(a, uint32(ar+jL)))
	*(*int32)(unsafe.Add(a, uint32(aq+jL))) = n6
	jM = 28
	n7 = *(*int32)(unsafe.Add(a, uint32(ar+jM)))
	*(*int32)(unsafe.Add(a, uint32(aq+jM))) = n7
	jN = 32
	jO = cA + jN
	jP = *(*int32)(unsafe.Add(a, uint32(ar+jN)))
	jQ = jG - eL
	if jQ != 0 {
		cA = jO
		jF = jP
		jG = jQ
		goto cX
	}
	jR = jP
	jS = cz + jO
	goto cV
cO:
	eN = g
	jU = an
	jV = jT
	jW = eM
	jX = cB
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = 4
	eO = jU + jY
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = int32(int64(jW) + int64(jZ<<(uint(bu)%32)))
	j0 = 1
	j1 = jX - j0
	j2 = eN + jY
	j3 = int32(uint32(jZ) >> (uint(q) % 32))
	j4 = jV - j0
	if j4 != 0 {
		eN = j2
		jU = eO
		jV = j4
		jW = j3
		jX = j1
		goto cY
	}
	eP = j2
	j5 = eO
	eQ = j3
	j6 = j1
	goto cP
aS:
	kn = 1
	ko = base.I32_div_u_s(s<<(uint(kn)%32), int32(3))
	ax = s - ko
	kp = 2
	od = base.I32_div_s(ax+kn, kp)
	if 400 <= ax {
		goto cZ
	}
	eV = ax
c0:
	kr = ko + s - 1
	if kr < eV {
		goto c1
	}
	ks = kr
c2:
	kt = od<<(uint(kp)%32) + ks + 4
	if s < kt {
		goto c3
	}
	ku = s
c4:
	kv = ku
	goto aT
cZ:
	if uint32(ax) < 102145 {
		goto c5
	}
	kq = 9
c6:
	if 26148865 <= uint32(ax) {
		goto c7
	}
	eU = kq
c8:
	oe = base.I32_div_u_s(ax-1, int32(399))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(oe)>>(uint(eU)%32)))+uint32(_consts[29]))))
	eV = int32(uint32(ax+3)>>2)*20 + (eU+of)*22 + 378
	goto c0
c5:
	kq = 1
	goto c6
c7:
	eU = 17
	goto c8
c1:
	ks = eV
	goto c2
c3:
	ku = kt
	goto c4
aU:
	kw = d - (eW+15)&-16
	m.G0 = kw
	J = kw
	goto aV
d:
	m.G0 = a2 + 32
	nj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if nj == 0 {
		H = aH
		Y = aI
		Z = aJ
		aa = au
		goto b
	}
	m.StepsLeft = b - 1
	Fn16533(m, nj)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	H = aH
	Y = aI
	Z = aJ
	aa = au
	goto b
aW:
	cD = s
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 1
	cF = base.I32_div_u_s(cD<<(uint(cE)%32), int32(3))
	eX = cD - cF
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cE
	kx = base.I32_div_s(eX+cE, int32(2))
	bv = kx + cE
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv == 0 {
		goto W
	}
	ky = kx<<4 + 16
	if ky == 0 {
		goto W
	}
	base.MemoryFill(m, J, int32(0), ky)
W:
	kz = J + bv*12
	kA = 1
	*(*int32)(unsafe.Add(a, uint32(kz))) = kA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = kz
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J + bv<<3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + bv<<2
	*(*int32)(unsafe.Add(a, uint32(J))) = kA
	kB = 2
	kC = cF << (uint(kB) % 32)
	oi = base.I32_div_s(eX+1, kB)
	kD = J + oi<<4 + 16
	m.StepsLeft = b - 1
	kE = Fn16739(m, r+kC, kC+g, eX, d, d+28, kD)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if 0 < kE {
		goto da
	}
	m.StepsLeft = b - 1
	kF = Fn16692(m, r, g, cD, 0, 10361, d+28, J)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if kF != 0 {
		cG = kF
		goto X
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if kG != 0 {
		goto db
	}
dc:
	kH = 1
	kI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if kI != 31 {
		goto dd
	}
	kJ = 0
de:
	aH = l1
	aI = kJ
	a2 = d
	aJ = e
	au = f
	goto d
df:
	cH = cG
	goto aX
X:
	if 999 < cG {
		cD = cG
		goto c9
	}
	goto df
da:
	m.StepsLeft = b - 1
	ok = Fn16690(m, d, cF+kE, r, g, cF, kD)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	cG = ok
	goto X
db:
	m.StepsLeft = b - 1
	Fn16533(m, kG)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto dc
dd:
	kJ = kH - kI<<(uint(kH)%32)&2
	goto de
aY:
	K = r
	ay = J
	ab = cH
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = ab << 2
	kK = cI - 4
	eY = *(*int32)(unsafe.Add(a, uint32(g+kK)))
	eZ = *(*int32)(unsafe.Add(a, uint32(K+kK)))
	bw = eY | eZ
	if bw < 0 {
		goto dh
	}
	kM = cI - 12
	oq = *(*int32)(unsafe.Add(a, uint32(g+kM)))
	if uint32(bw) < 256 {
		goto di
	}
	kN = 9
dj:
	if uint32(bw) < 16777216 {
		goto dk
	}
	kO = 25
dl:
	if uint32(bw) < 65536 {
		goto dm
	}
	e0 = kO
dn:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(e0)%32)))+uint32(_consts[29]))))
	kP = e0 + or
	cJ = kP - 1
	kQ = cI - 8
	kR = *(*int32)(unsafe.Add(a, uint32(g+kQ)))
	cK = 33 - kP
	kS = *(*int32)(unsafe.Add(a, uint32(K+kQ)))
	os = *(*int32)(unsafe.Add(a, uint32(K+kM)))
	az = int32(int64(eY<<(uint(cK)%32)) | int64(int32(uint32(kR)>>(uint(cJ)%32))))
	aA = int32(int64(eZ<<(uint(cK)%32)) | int64(int32(uint32(kS)>>(uint(cJ)%32))))
	aB = int32(int64(int32(uint32(oq)>>(uint(cJ)%32))) | int64(kR<<(uint(cK)%32)))
	aC = int32(int64(kS<<(uint(cK)%32)) | int64(int32(uint32(os)>>(uint(cJ)%32))))
do:
	kT = d + 28
	cL = 0
	kU = 2
	if base.B2i32(uint32(aA) < uint32(kU))|base.B2i32(uint32(az) < uint32(kU)) != 0 {
		c6 = cL
		goto w
	}
	ot = *(*int32)(unsafe.Add(a, uint32(kT)))
	if (base.B2i32(aA != az)|base.B2i32(uint32(aC) <= uint32(aB)))&base.B2i32(uint32(aA) <= uint32(az)) == 0 {
		goto dp
	}
	kW = az - aA - base.B2i32(uint32(aB) < uint32(aC))
	if uint32(kW) < 2 {
		c6 = cL
		goto w
	}
	kX = 1
	e1 = aA
	kY = aC
	e2 = kW
	kZ = aB - aC
	k0 = kX
	k1 = cL
	k2 = kX
dq:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot<<3+23130768+k0))))
	e3 = 1
	e4 = e1
	e5 = kY
	e6 = e2
	e7 = kZ
	bx = base.B2i32(uint32(e1) < uint32(e2))
	e9 = e3
	by = ou
	fa = k2
	fb = e3
	fc = k1
	fd = e3
	n = e4
	ac = e5
	o = e6
	ad = e7
	e8 = bx
	ae = e9
	t = by
	u = fa
	aD = fb
	y = fc
	z = fd
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e8 == 0 {
		goto dr
	}
	if n == o {
		goto ds
	}
	if uint32(o) <= 65535 {
		goto dt
	}
	at = o - n - base.B2i32(uint32(ad) < uint32(ac))
	if uint32(at) < 2 {
		goto du
	}
	lm = ad - ac
	if uint32(at) <= uint32(n) {
		goto dv
	}
	ln = 1
	if uint32(at) < 256 {
		goto dw
	}
	lo = 9
dx:
	if uint32(at) < 16777216 {
		goto dy
	}
	lp = 25
dz:
	if uint32(at) < 65536 {
		goto dA
	}
	cU = lp
dB:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(cU)%32)))+uint32(_consts[29]))))
	if uint32(n) < 256 {
		goto dC
	}
	lr = 9
dD:
	if uint32(n) < 16777216 {
		goto dE
	}
	ls = 25
dF:
	if uint32(n) < 65536 {
		goto dG
	}
	fp = ls
dH:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(fp)%32)))+uint32(_consts[29]))))
	lt = fp + oy
	fq = cU + lq - lt
	fr = at
	fs = lm
	ft = int32(int64(int32(uint32(int32(uint32(ac)>>(uint(ln)%32)))>>(uint(31-fq)%32))) + int64(n<<(uint(fq)%32)))
	fu = ac << (uint(fq) % 32)
	fv = 0
	fw = cU ^ -1 + lt - lq
	cV = fr
	cW = fs
	aV = ft
	cX = fu
	lu = fv
	lv = fw
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == aV {
		goto dJ
	}
	cY = base.B2i32(uint32(aV) < uint32(cV))
dK:
	if cY != 0 {
		goto dL
	}
	lw = 0
dM:
	if cY != 0 {
		goto dN
	}
	fx = 0
dO:
	fy = cV - lw - base.B2i32(uint32(cW) < uint32(fx))
	cZ = 1
	lx = cW - fx
	bA = lu<<(uint(cZ)%32) | cY
	ly = lv + cZ
	if ly != 0 {
		fr = fy
		fs = lx
		ft = int32(uint32(aV) >> (uint(cZ) % 32))
		fu = aV<<31 | int32(uint32(cX)>>(uint(cZ)%32))
		fv = bA
		fw = ly
		cV = fr
		cW = fs
		aV = ft
		cX = fu
		lu = fv
		lv = fw
		goto dI
	}
	if 2 <= uint32(fy) {
		goto dP
	}
	lA = 3
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(t<<(uint(lA)%32)+23130768+bA&lA))))
	R = y*bA + aD
	S = oA
	T = z*bA + u
	U = y
	V = z
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	*(*int32)(unsafe.Add(a, uint32(kT))) = S
	c6 = 1
w:
	if c6 != 0 {
		goto dQ
	}
	m.StepsLeft = b - 1
	mc = Fn16692(m, K, g, ab, 0, 10361, d+28, ay)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	if mc != 0 {
		fH = K
		mh = ay
		c7 = mc
		goto Z
	}
	md = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if md != 0 {
		goto dR
	}
dS:
	me = 1
	mf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mf != 31 {
		goto dT
	}
	mg = 0
dU:
	aH = l1
	aI = mg
	a2 = d
	aJ = e
	au = f
	goto d
dV:
	fI = fH
	mi = c7
	goto aZ
dh:
	kL = cI - 8
	oo = *(*int32)(unsafe.Add(a, uint32(g+kL)))
	op = *(*int32)(unsafe.Add(a, uint32(K+kL)))
	az = eY
	aA = eZ
	aB = oo
	aC = op
	goto do
di:
	kN = 1
	goto dj
dk:
	kO = 17
	goto dl
dm:
	e0 = kN
	goto dn
Z:
	if 2 < c7 {
		K = fH
		ay = mh
		ab = c7
		goto dg
	}
	goto dV
dp:
	kV = aA - az - base.B2i32(uint32(aC) < uint32(aB))
	if uint32(kV) < 2 {
		c6 = cL
		goto w
	}
	e1 = kV
	kY = aC - aB
	e2 = az
	kZ = aB
	k0 = 5
	k1 = 1
	k2 = 0
	goto dq
aa:
	v = lH
	fA = lK
	w = lI
	L = lJ
	N = t
	O = u
	af = y
	ag = z
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 0 {
		goto dW
	}
	Q = w - v
	if uint32(Q) < 131072 {
		R = L
		S = N
		T = O
		U = af
		V = ag
		goto c
	}
	if uint32(Q) <= uint32(v) {
		goto dX
	}
	if base.B2i32(uint32(Q) < uint32(v<<3))&base.B2i32(uint32(v) <= 536870911) == 0 {
		goto dY
	}
	c3 = v << 2
	oH = base.B2i32(uint32(Q) < uint32(c3))
	if uint32(Q) < uint32(c3) {
		goto dZ
	}
	lX = c3
d0:
	c4 = Q - lX
	c5 = v << 1
	oI = base.B2i32(uint32(c4) < uint32(c5))
	if uint32(c4) < uint32(c5) {
		goto d1
	}
	lY = c5
d2:
	fE = c4 - lY
	oJ = base.B2i32(uint32(v) <= uint32(fE))
	if uint32(v) <= uint32(fE) {
		goto d3
	}
	lZ = 0
d4:
	if uint32(c4) < uint32(c5) {
		goto d5
	}
	l2 = 2
d6:
	if uint32(Q) < uint32(c3) {
		goto d7
	}
	l3 = 4
d8:
	bC = l2 | l3 | oJ
	fF = fE - lZ
d9:
	if 131072 <= uint32(fF) {
		goto ea
	}
	l5 = 3
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(N<<(uint(l5)%32)+23130768+bC&l5))))
	R = bC*af + L
	S = oL
	T = bC*ag + O
	U = af
	V = ag
	goto c
eb:
	lH = n<<(uint(cT)%32) | int32(uint32(ac)>>(uint(cT)%32))
	lI = o<<(uint(cT)%32) | int32(uint32(ad)>>(uint(cT)%32))
	lJ = aD
	lK = 1
	goto aa
ac:
	e6 = lC
	e7 = lD
	bx = 0
	e9 = lE
	by = lF
	fa = lG
	o = e6
	ad = e7
	e8 = bx
	ae = e9
	t = by
	u = fa
	goto Y
ec:
	lB = 3
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(t<<(uint(lB)%32)+23130768+bz&lB)+4)))
	R = ae
	S = oB
	T = u
	U = ae*bz + y
	V = u*bz + z
	goto c
dr:
	if n == o {
		R = ae
		S = t
		T = u
		U = y
		V = z
		goto c
	}
	if uint32(n) <= 65535 {
		goto ed
	}
	as = n - o - base.B2i32(uint32(ac) < uint32(ad))
	if uint32(as) < 2 {
		R = ae
		S = t
		T = u
		U = y
		V = z
		goto c
	}
	k3 = ac - ad
	if uint32(as) <= uint32(o) {
		goto ee
	}
	k4 = 1
	if uint32(as) < 256 {
		goto ef
	}
	k5 = 9
eg:
	if uint32(as) < 16777216 {
		goto eh
	}
	k6 = 25
ei:
	if uint32(as) < 65536 {
		goto ej
	}
	cN = k6
ek:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(cN)%32)))+uint32(_consts[29]))))
	if uint32(o) < 256 {
		goto el
	}
	k8 = 9
em:
	if uint32(o) < 16777216 {
		goto en
	}
	k9 = 25
eo:
	if uint32(o) < 65536 {
		goto ep
	}
	fe = k9
eq:
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(fe)%32)))+uint32(_consts[29]))))
	la = fe + ov
	ff = cN + k7 - la
	fg = as
	fh = k3
	fi = int32(int64(int32(uint32(int32(uint32(ad)>>(uint(k4)%32)))>>(uint(31-ff)%32))) + int64(o<<(uint(ff)%32)))
	fj = ad << (uint(ff) % 32)
	fk = 0
	fl = cN ^ -1 + la - k7
	cO = fg
	cP = fh
	aU = fi
	cQ = fj
	lb = fk
	lc = fl
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == aU {
		goto es
	}
	cR = base.B2i32(uint32(aU) < uint32(cO))
et:
	if cR != 0 {
		goto eu
	}
	ld = 0
ev:
	if cR != 0 {
		goto ew
	}
	fm = 0
ex:
	fn = cO - ld - base.B2i32(uint32(cP) < uint32(fm))
	cS = 1
	le = cP - fm
	bz = lb<<(uint(cS)%32) | cR
	lf = lc + cS
	if lf != 0 {
		fg = fn
		fh = le
		fi = int32(uint32(aU) >> (uint(cS) % 32))
		fj = aU<<31 | int32(uint32(cQ)>>(uint(cS)%32))
		fk = bz
		fl = lf
		cO = fg
		cP = fh
		aU = fi
		cQ = fj
		lb = fk
		lc = fl
		goto er
	}
	if uint32(fn) < 2 {
		goto ec
	}
	fo = bz + 1
	lg = 3
	lh = fn
	li = le
	lj = fo&lg + t<<(uint(lg)%32) + 23130772
	lk = ae * fo
	ll = u * fo
ey:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(lj))))
	e4 = lh
	e5 = li
	bx = 1
	by = ow
	fb = ae
	fc = lk + y
	fd = ll + z
	n = e4
	ac = e5
	e8 = bx
	t = by
	aD = fb
	y = fc
	z = fd
	goto Y
ed:
	cM = 16
	lH = n<<(uint(cM)%32) | int32(uint32(ac)>>(uint(cM)%32))
	lI = o<<(uint(cM)%32) | int32(uint32(ad)>>(uint(cM)%32))
	lJ = ae
	lK = 0
	goto aa
ee:
	lh = as
	li = k3
	lj = t<<3 + 23130773
	lk = ae
	ll = u
	goto ey
ef:
	k5 = k4
	goto eg
eh:
	k6 = 17
	goto ei
ej:
	cN = k5
	goto ek
el:
	k8 = 1
	goto em
en:
	k9 = 17
	goto eo
ep:
	fe = k8
	goto eq
es:
	cR = base.B2i32(uint32(cQ) <= uint32(cP))
	goto et
eu:
	ld = aU
	goto ev
ew:
	fm = cQ
	goto ex
ds:
	R = aD
	S = t
	T = u
	U = y
	V = z
	goto c
dt:
	cT = 16
	goto eb
du:
	R = aD
	S = t
	T = u
	U = y
	V = z
	goto c
dv:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[35]))))
	lC = at
	lD = lm
	lE = aD + y
	lF = ox
	lG = u + z
	goto ac
dw:
	lo = ln
	goto dx
dy:
	lp = 17
	goto dz
dA:
	cU = lo
	goto dB
dC:
	lr = 1
	goto dD
dE:
	ls = 17
	goto dF
dG:
	fp = lr
	goto dH
dJ:
	cY = base.B2i32(uint32(cX) <= uint32(cW))
	goto dK
dL:
	lw = aV
	goto dM
dN:
	fx = cX
	goto dO
dP:
	lz = 3
	fz = bA + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(t<<(uint(lz)%32)+23130768+fz&lz))))
	lC = fy
	lD = lx
	lE = fz*y + aD
	lF = oz
	lG = fz*z + u
	goto ac
ad:
	fA = 0
	w = l7
	L = l8
	N = l9
	O = ma
	goto ab
ez:
	l6 = 3
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(N<<(uint(l6)%32)+23130768+bB&l6)+4)))
	R = L
	S = oM
	T = O
	U = bB*L + af
	V = bB*O + ag
	goto c
dW:
	P = v - w
	if uint32(P) < 131072 {
		R = L
		S = N
		T = O
		U = af
		V = ag
		goto c
	}
	if uint32(P) <= uint32(w) {
		goto eA
	}
	if base.B2i32(uint32(P) < uint32(w<<3))&base.B2i32(uint32(w) <= 536870911) == 0 {
		goto eB
	}
	c0 = w << 2
	oC = base.B2i32(uint32(P) < uint32(c0))
	if uint32(P) < uint32(c0) {
		goto eC
	}
	lM = c0
eD:
	c1 = P - lM
	c2 = w << 1
	oD = base.B2i32(uint32(c1) < uint32(c2))
	if uint32(c1) < uint32(c2) {
		goto eE
	}
	lN = c2
eF:
	fB = c1 - lN
	oE = base.B2i32(uint32(w) <= uint32(fB))
	if uint32(w) <= uint32(fB) {
		goto eG
	}
	lO = 0
eH:
	if uint32(c1) < uint32(c2) {
		goto eI
	}
	lP = 2
eJ:
	if uint32(P) < uint32(c0) {
		goto eK
	}
	lQ = 4
eL:
	fC = fB - lO
	bB = lP | lQ | oE
eM:
	if uint32(fC) < 131072 {
		goto ez
	}
	fD = bB + 1
	lR = 3
	lS = fC
	lT = fD * O
	lU = fD&lR + N<<(uint(lR)%32) + 23130772
	lV = fD * L
eN:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(lU))))
	v = lS
	fA = 1
	N = oF
	af = lV + af
	ag = lT + ag
	goto ab
eA:
	lS = P
	lT = O
	lU = N<<3 + 23130773
	lV = L
	goto eN
eB:
	lL = base.I32_div_u_s(P, w)
	fC = P - lL*w
	bB = lL
	goto eM
eC:
	lM = 0
	goto eD
eE:
	lN = 0
	goto eF
eG:
	lO = w
	goto eH
eI:
	lP = 0
	goto eJ
eK:
	lQ = 0
	goto eL
dX:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[35]))))
	l7 = Q
	l8 = L + af
	l9 = oG
	ma = O + ag
	goto ad
dY:
	lW = base.I32_div_u_s(Q, v)
	bC = lW
	fF = Q - lW*v
	goto d9
dZ:
	lX = 0
	goto d0
d1:
	lY = 0
	goto d2
d3:
	lZ = v
	goto d4
d5:
	l2 = 0
	goto d6
d7:
	l3 = 0
	goto d8
ea:
	l4 = 3
	fG = bC + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(N<<(uint(l4)%32)+23130768+fG&l4))))
	l7 = fF
	l8 = fG*af + L
	l9 = oK
	ma = fG*ag + O
	goto ad
dQ:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	oO = Fn16531(m, ay, K, ab, oN)
	a = m.M
	b = m.StepsLeft
	oP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	oQ = Fn16547(m, ay, g, ab, oP)
	a = m.M
	b = m.StepsLeft
	oR = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	oS = Fn16531(m, g, g, ab, oR)
	a = m.M
	b = m.StepsLeft
	oT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oU = Fn16547(m, g, K, ab, oT)
	a = m.M
	b = m.StepsLeft
	mb = ab<<2 - 4
	oV = *(*int32)(unsafe.Add(a, uint32(g+mb)))
	oW = *(*int32)(unsafe.Add(a, uint32(mb+ay)))
	fH = ay
	mh = K
	c7 = ab - base.B2i32(oV|oW == 0)
	goto Z
dR:
	m.StepsLeft = b - 1
	Fn16533(m, md)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	goto dS
dT:
	mg = me - mf<<(uint(me)%32)&2
	goto dU
a0:
	c9 = g
	goto a1
a2:
	da = fI
	goto a3
a4:
	bD = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(c9)))
	mj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if mj != 0 {
		goto eO
	}
eP:
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	mk = 1
	fJ = o1 << (uint(mk) % 32)
	if bD == mk {
		goto eQ
	}
	fK = 0
	if db == fK {
		fQ = fK
		goto x
	}
	if db&1 == 0 {
		goto eR
	}
	dc = db
	fM = fJ
eS:
	if dc == 1 {
		ms = fM
		goto ae
	}
	bF = dc
	fN = bD
	bG = fM
	bH = base.B2i32(uint32(bD) <= uint32(dc))
	bE = bF
	aE = fN
	dd = bG
	fO = bH
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fO == 0 {
		goto eT
	}
	mo = bE
	mp = dd
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = mo - aE
	if mq == 0 {
		fQ = fK
		goto x
	}
	fP = mq
	mr = mp
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = mr ^ (int32(uint32(aE)>>1) ^ aE)
	bI = int32(uint32(fP) >> 1)
	if fP&2 == 0 {
		fP = bI
		mr = de
		goto eV
	}
	if bI == 1 {
		ms = de
		goto ae
	}
	if uint32(aE) <= uint32(bI) {
		mo = bI
		mp = de
		goto eU
	}
	bF = bI
	bG = de
	bH = 0
	bE = bF
	dd = bG
	fO = bH
	goto af
eO:
	m.StepsLeft = b - 1
	Fn16533(m, mj)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto eP
eQ:
	aH = l1
	aI = 1 - fJ&2
	a2 = d
	aJ = e
	au = f
	goto d
eW:
	aH = l1
	aI = fQ
	a2 = d
	aJ = e
	au = f
	goto d
x:
	goto eW
eR:
	fL = db
	ml = fJ
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = ml ^ (int32(uint32(bD)>>1) ^ bD)
	mn = int32(uint32(fL) >> 1)
	if fL&2 == 0 {
		fL = mn
		ml = mm
		goto eX
	}
	dc = mn
	fM = mm
	goto eS
ae:
	fQ = 1 - ms&2
	goto x
eT:
	bF = aE
	fN = bE
	bG = bE&aE ^ dd
	bH = 1
	bE = bF
	aE = fN
	dd = bG
	fO = bH
	goto af
e:
	ni = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if ni == 0 {
		aH = aY
		aI = a1
		a2 = aG
		aJ = aZ
		au = a0
		goto d
	}
	m.StepsLeft = b - 1
	Fn16533(m, ni)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	aH = aY
	aI = a1
	a2 = aG
	aJ = aZ
	au = a0
	goto d
m:
	aY = l1
	aG = d
	aZ = e
	a0 = f
	a1 = 1 - gs&2
	goto e
bb:
	aY = l1
	aG = d
	aZ = e
	a0 = f
	a1 = 1 - dt&2
	goto e
ag:
	aY = l1
	aG = d
	aZ = e
	a0 = f
	a1 = nh
	goto e
a5:
	mt = 0
	if x == mt {
		aY = l1
		aG = d
		aZ = e
		a0 = f
		a1 = mt
		goto e
	}
	mu = 0
	if x&255 == mu {
		goto eY
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(x&(0-x))+uint32(_consts[29]))))
	fT = o2 - 2
eZ:
	fU = 1
	mv = (fT<<(uint(fU)%32) - -64)&(int32(uint32(G)>>(uint(fU)%32))^G) ^ df
	fV = int32(uint32(x) >> (uint(fT) % 32))
	if fV == fU {
		gs = mv
		goto m
	}
	du = G
	ak = fV
	dv = bJ
	dw = mv ^ G&fV
	goto K
y:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32((mu-dg)&dg)+uint32(_consts[29]))))
	fT = o3 + fS
	goto eZ
e0:
	if x&16711680 != 0 {
		goto e1
	}
	fS = 22
	dg = int32(uint32(x) >> 24)
	goto y
eY:
	if x&65280 == 0 {
		goto e0
	}
	fS = 6
	dg = int32(uint32(x) >> 8)
	goto y
e1:
	fS = 14
	dg = int32(uint32(x) >> 16)
	goto y
ah:
	ge = mY
	ds = mW
	gf = mX
	dt = mZ
	goto J
a6:
	mw = 0
	if A&254 == mw {
		goto e2
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(A&(0-A))+uint32(_consts[29]))))
	bK = o4 - 2
e3:
	mx = 1
	fX = int32(uint32(x) >> (uint(bK) % 32))
	bL = int32(int64(x<<(uint(32-bK)%32)) | int64(int32(uint32(A)>>(uint(bK)%32))))
	di = (int32(uint32(G)>>(uint(mx)%32))^G)&(bK<<(uint(mx)%32)) ^ df
	goto a7
z:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32((mw-dh)&dh)+uint32(_consts[29]))))
	bK = o5 + fW
	goto e3
e4:
	if A&16711680 != 0 {
		goto e5
	}
	fW = 22
	dh = int32(uint32(A) >> 24)
	goto z
e2:
	if A&65280 == 0 {
		goto e4
	}
	fW = 6
	dh = int32(uint32(A) >> 8)
	goto z
e5:
	fW = 14
	dh = int32(uint32(A) >> 16)
	goto z
a8:
	l = G
	bM = fX
	dj = bL
	B = bJ
	dk = di
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto e7
	}
	if uint32(B) < uint32(bM) {
		goto e8
	}
	W = bM
	h = dj
	bP = dk
e9:
	if W == B {
		goto fa
	}
	f2 = l & h
	if W == 0 {
		mS = l
		mT = h
		mU = B
		mV = bP ^ f2
		goto ba
	}
	if uint32(W) < uint32(B) {
		goto fb
	}
	f8 = l
	mL = f2
	f9 = B
	ga = bP
fc:
	if W != f9 {
		l = f8
		bM = W
		dj = h
		B = f9
		dk = ga
		goto e6
	}
	aj = f8
	mM = mL
	mN = W
	mO = ga
fd:
	if aj == h {
		nh = 0
		goto ag
	}
	pe = base.B2i32(uint32(h) < uint32(aj))
	if uint32(h) < uint32(aj) {
		goto fe
	}
	bS = aj
ff:
	if uint32(h) < uint32(aj) {
		goto fg
	}
	mP = 0
fh:
	if uint32(aj) < uint32(h) {
		goto fi
	}
	X = aj - h
fj:
	if X&255 == 0 {
		goto fk
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(X&(0-X))+uint32(_consts[29]))))
	gc = pf - 2
fl:
	mQ = 1
	mR = mP ^ mO ^ (int32(uint32(bS)>>1)^bS)&(gc<<(uint(mQ)%32))
	gd = int32(uint32(X) >> (uint(gc) % 32))
	if gd == mQ {
		gs = mR
		goto m
	}
	du = bS
	ak = gd
	dv = mN
	dw = mR ^ bS&gd
	goto K
e7:
	mW = l
	mX = bM
	mY = dj
	mZ = dk
	goto ah
e8:
	my = int32(uint32(l)>>1) ^ l
	mz = bM
	dl = dj
	fY = dk
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = mz - B - base.B2i32(uint32(dl) < uint32(l))
	if l == dl {
		goto fn
	}
	mC = 0
	ah = dl - l
	if ah&255 == mC {
		goto fo
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&(0-ah))+uint32(_consts[29]))))
	bO = o8 - 2
fp:
	mD = int32(int64(C<<(uint(32-bO)%32)) | int64(int32(uint32(ah)>>(uint(bO)%32))))
	mE = bO<<1&my ^ fY
	f1 = int32(uint32(C) >> (uint(bO) % 32))
	if uint32(B) < uint32(f1) {
		mz = f1
		dl = mD
		fY = mE
		goto fm
	}
	W = f1
	h = mD
	bP = mE
	goto e9
fn:
	mA = 0
	if C&255 == mA {
		goto fq
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(C&(0-C))+uint32(_consts[29]))))
	fZ = o6 - 2
fr:
	mB = int32(uint32(C) >> (uint(fZ) % 32))
	ge = l
	ds = mB
	gf = B
	dt = mB&l ^ (fZ<<1 - -64)&my ^ fY
	goto J
g:
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32((mA-bN)&bN)+uint32(_consts[29]))))
	fZ = o7 + dm
	goto fr
fs:
	if C&16711680 != 0 {
		goto ft
	}
	if C != 0 {
		goto fu
	}
	dm = 30
	bN = 0
	goto g
fq:
	if C&65280 == 0 {
		goto fs
	}
	dm = 6
	bN = int32(uint32(C) >> 8)
	goto g
ft:
	dm = 14
	bN = int32(uint32(C) >> 16)
	goto g
fu:
	dm = 22
	bN = int32(uint32(C) >> 24)
	goto g
A:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32((mC-dn)&dn)+uint32(_consts[29]))))
	bO = o9 + f0
	goto fp
fv:
	if ah&16711680 != 0 {
		goto fw
	}
	f0 = 22
	dn = int32(uint32(ah) >> 24)
	goto A
fo:
	if ah&65280 == 0 {
		goto fv
	}
	f0 = 6
	dn = int32(uint32(ah) >> 8)
	goto A
fw:
	f0 = 14
	dn = int32(uint32(ah) >> 16)
	goto A
fa:
	aj = l
	mM = l & h
	mN = B
	mO = bP
	goto fd
fb:
	mF = int32(uint32(h)>>1) ^ h
	do = l
	f3 = f2 ^ bP
	mG = B
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = mG - W - base.B2i32(uint32(do) < uint32(h))
	if do == h {
		goto fy
	}
	mI = 0
	ai = do - h
	if ai&255 == mI {
		goto fz
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(ai&(0-ai))+uint32(_consts[29]))))
	bR = pc - 2
fA:
	f6 = int32(int64(D<<(uint(32-bR)%32)) | int64(int32(uint32(ai)>>(uint(bR)%32))))
	mJ = bR<<1&mF ^ f3
	f7 = int32(uint32(D) >> (uint(bR) % 32))
	if uint32(W) < uint32(f7) {
		do = f6
		f3 = mJ
		mG = f7
		goto fx
	}
	mK = f6 & h
	f8 = f6
	mL = mK
	f9 = f7
	ga = mJ ^ mK
	goto fc
fy:
	if D&255 == 0 {
		goto fB
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(D&(0-D))+uint32(_consts[29]))))
	f4 = pa - 2
fC:
	mH = int32(uint32(D) >> (uint(f4) % 32))
	mW = mH
	mX = W
	mY = h
	mZ = mH&h ^ (f4<<1 - -64)&mF ^ f3
	goto ah
h:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(bQ&(0-bQ))+uint32(_consts[29]))))
	f4 = dp + pb
	goto fC
fD:
	if D&16711680 != 0 {
		goto fE
	}
	if D != 0 {
		goto fF
	}
	bQ = 0
	dp = 30
	goto h
fB:
	if D&65280 == 0 {
		goto fD
	}
	bQ = int32(uint32(D) >> 8)
	dp = 6
	goto h
fE:
	bQ = int32(uint32(D) >> 16)
	dp = 14
	goto h
fF:
	bQ = int32(uint32(D) >> 24)
	dp = 22
	goto h
B:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32((mI-dq)&dq)+uint32(_consts[29]))))
	bR = pd + f5
	goto fA
fG:
	if ai&16711680 != 0 {
		goto fH
	}
	f5 = 22
	dq = int32(uint32(ai) >> 24)
	goto B
fz:
	if ai&65280 == 0 {
		goto fG
	}
	f5 = 6
	dq = int32(uint32(ai) >> 8)
	goto B
fH:
	f5 = 14
	dq = int32(uint32(ai) >> 16)
	goto B
fe:
	bS = h
	goto ff
fg:
	mP = mM
	goto fh
C:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32((0-dr)&dr)+uint32(_consts[29]))))
	gc = pg + gb
	goto fl
fI:
	if X&16711680 != 0 {
		goto fJ
	}
	gb = 22
	dr = int32(uint32(X) >> 24)
	goto C
fi:
	X = h - aj
	goto fj
fk:
	if X&65280 == 0 {
		goto fI
	}
	gb = 6
	dr = int32(uint32(X) >> 8)
	goto C
fJ:
	gb = 14
	dr = int32(uint32(X) >> 16)
	goto C
a9:
	aW = G
	aX = bL
	dA = di
	goto L
bc:
	m0 = int32(uint32(ak)>>1) ^ ak
	dx = du
	m1 = dv
	gg = dw
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = m1 - base.B2i32(uint32(dx) < uint32(ak))
	if dx == ak {
		goto fL
	}
	m3 = 0
	al = dx - ak
	if al&255 == m3 {
		goto fM
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(al&(0-al))+uint32(_consts[29]))))
	bT = pj - 2
fN:
	m4 = int32(int64(E<<(uint(32-bT)%32)) | int64(int32(uint32(al)>>(uint(bT)%32))))
	m5 = bT<<1&m0 ^ gg
	m6 = int32(uint32(E) >> (uint(bT) % 32))
	if m6 != 0 {
		dx = m4
		m1 = m6
		gg = m5
		goto fK
	}
	m7 = m4
	m8 = m5
	goto bd
fL:
	m2 = 0
	if E == m2 {
		aY = l1
		aG = d
		aZ = e
		a0 = f
		a1 = m2
		goto e
	}
	if E&255 == 0 {
		goto fO
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(E&(0-E))+uint32(_consts[29]))))
	gi = ph - 2
fP:
	aW = ak
	aX = int32(uint32(E) >> (uint(gi) % 32))
	dA = (gi<<1 - -64)&m0 ^ gg
	goto L
D:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(dy&(0-dy))+uint32(_consts[29]))))
	gi = gh + pi
	goto fP
fQ:
	if E&16711680 != 0 {
		goto fR
	}
	dy = int32(uint32(E) >> 24)
	gh = 22
	goto D
fO:
	if E&65280 == 0 {
		goto fQ
	}
	dy = int32(uint32(E) >> 8)
	gh = 6
	goto D
fR:
	dy = int32(uint32(E) >> 16)
	gh = 14
	goto D
E:
	pk = int32(*(*uint8)(unsafe.Add(a, uint32((m3-dz)&dz)+uint32(_consts[29]))))
	bT = pk + gj
	goto fN
fS:
	if al&16711680 != 0 {
		goto fT
	}
	gj = 22
	dz = int32(uint32(al) >> 24)
	goto E
fM:
	if al&65280 == 0 {
		goto fS
	}
	gj = 6
	dz = int32(uint32(al) >> 8)
	goto E
fT:
	gj = 14
	dz = int32(uint32(al) >> 16)
	goto E
fU:
	nh = gr
	goto ag
n:
	goto fU
be:
	gl = aX
	m9 = dA
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = m9 ^ (int32(uint32(aW)>>1) ^ aW)
	nb = int32(uint32(gl) >> 1)
	if gl&2 == 0 {
		gl = nb
		m9 = na
		goto fV
	}
	dB = nb
	gm = na
	goto bf
M:
	gr = 1 - ng&2
	goto n
bg:
	bV = aF
	gn = bU
	bW = bU&aF ^ dC
	bX = 1
	bU = bV
	aF = gn
	dC = bW
	gp = bX
	goto N
}
func Fn19809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, gz, c, gA, gB, cS, gC, gD, cT, gE, gF, gG, gH, gI, bH, cU int32
	var gJ, bI, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bJ int32
	var cV, gX, cW, cX, au, aU, aV, gY, gZ, g0, g1, cY, g2, g3, bK, cZ int32
	var g4, c0, c1, g5, O, aW, g6, g7, g8, g9, c2, ha, hb, c3, hc, hd int32
	var he, hf, hg, c4, hh, hi, n, hj, hk, c5, c6, hl, c7, bL, o, c8 int32
	var c9, bM, hm, bN, bO, hn, bP, da, t, db, dc, dd, P, de, df, aX int32
	var ho, hp, aa, hq, dg, dh, ab, di, dj, dk, hr, aY, E, dl, hs, dm int32
	var dn, av, ht, do, aZ, dp, dq, p, hu, dr, ds, hv, bQ, bR, hw, bS int32
	var dt, u, du, dv, dw, Q, bT, dx, hx, hy, hz, hA, dy, dz, hB, hC int32
	var hD, hE, dA, hF, dB, dC, hG, hH, bU, bV, hI, hJ, hK, a0, aw, hL int32
	var dD, dE, hM, hN, hO, hP, dF, hQ, hR, hS, hT, dG, bW, ax, bX, bY int32
	var hU, hV, hW, a1, hX, bZ, hY, hZ, h0, dH, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, b0, dI, dJ, h9, dK, dL, ia, dM, a2, b1, dN, dO, f, ib int32
	var dP, dQ, dR, b2, ic, id, ie, ig, ih, v, ay, q, az, ii, ij, dS int32
	var ik, il, im, in, io, ip, dT, iq, ir, is, dU, dV, b3, it, dW, dX int32
	var ac, dY, dZ, d0, iu, a3, F, d1, iv, d2, d3, aA, iw, d4, a4, d5 int32
	var d6, b4, b5, e, ix, a5, iy, iz, iA, iB, d7, iC, iD, d8, a6, iE int32
	var iF, iG, iH, d9, iI, iJ, ea, h, iK, eb, a7, iL, iM, iN, iO, ec int32
	var iP, iQ, ed, R, iR, iS, w, iT, iU, ee, ef, eg, iV, iW, iX, eh int32
	var b6, k, i, iY, iZ, i0, ei, i1, ej, ek, i2, i3, i4, i5, r, i6 int32
	var i7, i8, i9, b7, ja, b8, b9, jb, ca, el, x, em, en, eo, S, ep int32
	var jc, jd, je, jf, jg, jh, a8, eq, a9, ba, er, ji, jj, es, jk, jl int32
	var jm, et, jn, jo, jp, eu, y, ev, jq, jr, js, jt, ju, jv, ew, cb int32
	var jw, cc, cd, jx, ce, ex, z, ey, ez, eA, T, bb, bc, eB, eC, cf int32
	var jy, eD, eE, ad, eF, eG, eH, jz, bd, G, eI, jA, eJ, eK, aB, jB int32
	var eL, be, eM, eN, bf, jC, eO, eP, H, aC, ae, jD, cg, ch, jE, ci int32
	var eQ, A, eR, eS, eT, U, bg, eU, jF, eV, eW, af, eX, eY, eZ, jG int32
	var bh, I, e0, jH, e1, e2, aD, jI, e3, bi, e4, e5, bj, jJ, e6, e7 int32
	var aE, e8, jK, jL, e9, jM, fa, cj, J, fb, jN, jO, jP, jQ, jR, jS int32
	var V, ck, jT, fc, fd, ag, fe, ff, fg, jU, bk, K, fh, jV, fi, fj int32
	var aF, jW, fk, bl, fl, fm, cl, fn, jX, jY, jZ, j0, j1, j2, d, j3 int32
	var j4, j5, j6, bm, j7, fo, j8, j9, ka, fp, kb, fq, kc, bn, kd, ke int32
	var kf, kg, fr, kh, ki, fs, kj, bo, kk, kl, ft, B, cm, aG, cn, aH int32
	var co, W, g, cp, km, fu, fv, ah, aI, kn, ai, L, fw, ko, fx, fy int32
	var aJ, kp, fz, bp, fA, fB, fC, cq, aK, fD, bq, kq, kr, fE, aj, j int32
	var cr, ks, fF, fG, ak, aL, kt, al, N, fH, ku, fI, fJ, aM, kv, fK int32
	var br, fL, fM, fN, cs, aN, fO, bs, kw, kx, fP, am, an, ct, ky, kz int32
	var fQ, cu, bt, fR, fS, bu, fT, fU, fV, cv, fW, fX, fY, ao, fZ, f0 int32
	var kA, f1, f2, f3, f4, f5, kB, kC, kD, kE, f6, f7, cw, cx, f8, cy int32
	var kF, cz, cA, aO, f9, bv, kG, kH, ga, ap, aq, kI, cB, cC, kJ, cD int32
	var gb, C, gc, gd, ge, X, bw, gf, kK, cE, cF, kL, cG, gg, D, gh int32
	var gi, gj, Y, bx, kM, kN, kO, kP, kQ, kR, by, kS, kT, kU, kV, gk int32
	var kW, kX, kY, kZ, ar, k0, k1, gl, bz, bA, bB, k2, k3, k4, k5, gm int32
	var k6, k7, k8, k9, gn, l, cH, la, lb, gp, bC, lc, ld, le, lf, gq int32
	var lg, lh, bD, cI, gr, gs, cJ, cK, aP, li, lj, lk, aQ, cL, cM, ll int32
	var lm, ln, Z, lo, lp, lq, lr, bE, ls, lt, lu, lv, gt, lw, lx, aR int32
	var cN, gu, as, ly, lz, aS, lA, lB, gv, lC, lD, gw, aT, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, at, cO, lO, lP, lQ, cP, lR, lS, cQ int32
	var cR, bF, gx, lT, lU, bG, lV, lW, lX, gy, lY, lZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gV, ho, hD, hG, h1, h3, h5, h7, id, j0, kM, kO, kQ, kY, lE, lG
	_, _, _, _ = lI, lK, lM, lR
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
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 23198628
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
	lT = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if lT < gx {
		bG = bF
		goto n
	}
	lU = int64(*(*int32)(unsafe.Add(a, uint32(l1)+28)))
	if lU < gx-cR {
		bG = bF
		goto n
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = gD + l2<<(uint(cT)%32) - base.I32_wrap_i64(cR)<<(uint(cT)%32)
	m.StepsLeft = b - 1
	Fn17187(m, c+336, 0, c+328, l3-l2)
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
	hc = *(*int32)(unsafe.Add(a, uint32(c3)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+44))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, c3, c+336, l6)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he == 0 {
		goto ag
	}
ah:
	b0 = c + 336
	dI = 0
	dJ = 2147483647
	h9 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	if dK&2 != 0 {
		goto ai
	}
	dL = h9
aj:
	ia = *(*int32)(unsafe.Add(a, uint32(b0)+8))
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
	f = Fn17130(m, dL+b1<<1, dO)
	a = m.M
	b = m.StepsLeft
	ib = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	in = Fn17604(m, q, az+1, l6)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		goto B
	}
	ip = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dT = ip
ay:
	iq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(iq+dT<<2))) = l2 + v
	ir = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ir + 1
B:
	is = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	it = *(*int32)(unsafe.Add(a, uint32(b3)+8))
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
	iu = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if dW&2 != 0 {
		goto aH
	}
	a3 = iu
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
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(a3+aA<<1))))
	if iw&64512 == 56320 {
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
	lR = Fn17194(m, c+336)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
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
	lO = *(*int32)(unsafe.Add(a, uint32(cO)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	m.StepsLeft = b - 1
	m.T0[lP].(func(*base.Module, int32))(m, cO)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	cP = at
	goto s
n:
	m.StepsLeft = b - 1
	Fn19700(m, l1, bG)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lV = Fn19698(m, l1)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if lV < base.I64_extend_i32_s(l3) {
		goto aO
	}
	bH = l3
aP:
	m.StepsLeft = b - 1
	cU = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if cU != 0 {
		goto aQ
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gM {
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
	lW = Fn19698(m, l1)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	bH = base.I32_wrap_i64(lW)
	goto aP
E:
	m.StepsLeft = b - 1
	lX = Fn19699(m, l1)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gy = base.I64_extend_i32_s(bH)
	if lX < gy {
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
	g7 = Fn17604(m, O, aW+1, l6)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if g7 == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c2 = g9
aU:
	ha = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(ha+c2<<2))) = bH
	hb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = hb + 1
	goto z
aV:
	gN = *(*int32)(unsafe.Add(a, uint32(bI)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	m.StepsLeft = b - 1
	m.T0[gO].(func(*base.Module, int32))(m, bI)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gQ {
		at = s
		goto k
	}
	goto E
aQ:
	m.StepsLeft = b - 1
	bI = Fn17596(m, cU, l6)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gL {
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
	lY = Fn19699(m, l1)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gT = Fn19696(m, l1)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gV = Fn17205(m, c+336, gT)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cV = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	lZ = Fn19699(m, l1)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if lZ < gy {
		goto F
	}
	goto aR
aW:
	cX = gX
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
	gZ = Fn17604(m, aU, au+1, l6)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ == 0 {
		goto a3
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	cY = g1
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(g2+cY<<2))) = base.I32_wrap_i64(lY)
	g3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = g3 + 1
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+332))
	cZ = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if au < gY {
		cY = au
		goto a4
	}
	goto a2
a5:
	c1 = g4
	goto a6
aS:
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aW < g6 {
		c2 = aW
		goto aU
	}
	goto aT
G:
	m.StepsLeft = b - 1
	Fn19708(m, c+24)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn17597(m, c+4, b5, l6)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if f < 0 {
		goto t
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j4 <= f {
		goto t
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5+f<<2)))
	if j6 != -1 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= bm {
		goto a7
	}
a8:
	fo = 1
	m.StepsLeft = b - 1
	j8 = Fn17604(m, d, bm+fo, l6)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	if j8 == 0 {
		l = fo
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = ka
a9:
	kb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kb+fp<<2))) = f
	fq = 1
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kc + fq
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
	ld = Fn17604(m, d, bC+1, l6)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == 0 {
		goto be
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gq = lf
bf:
	lg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(lg+gq<<2))) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lh + 1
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
	ly = Fn19703(m, l1, base.I64_extend_i32_s(l3))
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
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
	lA = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(lA+aS<<2-4)))
	gv = lB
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
	lE = Fn17598(m, d)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lG = Fn17598(m, w)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lI = Fn17598(m, R)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lK = Fn17598(m, h)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lM = Fn17598(m, e)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	at = aT
	goto k
u:
	m.StepsLeft = b - 1
	j0 = Fn17194(m, c+24)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	at = s
	goto k
bo:
	jX = *(*int32)(unsafe.Add(a, uint32(n)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	m.StepsLeft = b - 1
	m.T0[jY].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto u
ag:
	hg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(hg)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23198628
	m.StepsLeft = b - 1
	c4 = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if c4 == 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	n = Fn17596(m, c4, l6)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hk {
		goto bo
	}
	c5 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(c5)
	c6 = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = c6
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c6
	hl = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	Fn17765(m, n, a1, l6)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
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
	h1 = Fn17202(m, c+336, dH)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h3 = Fn17194(m, c+200)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h5 = Fn17194(m, c+264)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h7 = Fn17194(m, dH)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto ah
bp:
	hi = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < hi {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto u
bq:
	bL = hl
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
	hm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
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
	hn = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if bN&2 != 0 {
		goto bC
	}
	bP = hn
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
	ho = Fn17205(m, c+264, df)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aa = c + 336
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+8))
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
	hr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if dg&2 != 0 {
		goto bN
	}
	aY = hr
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
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(aY+av<<1))))
	if ht&64512 == 56320 {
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
	hu = *(*int32)(unsafe.Add(a, uint32(c)+344))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(c)+340)))
	if dr < 0 {
		goto bU
	}
	ds = dr >> 5
bV:
	if p == ds {
		goto bW
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aa)+8))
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
	hw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if bQ&2 != 0 {
		goto bZ
	}
	bS = hw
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
	hx = *(*int32)(unsafe.Add(a, uint32(dx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+60))
	m.StepsLeft = b - 1
	hz = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, dx, bT)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if hz == 0 {
		df = bT
		aX = p
		goto bG
	}
bW:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	dz = c + 200
	hB = *(*int32)(unsafe.Add(a, uint32(dy)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	m.StepsLeft = b - 1
	hD = m.T0[hC].(func(*base.Module, int32, int32, int32, int32) int32)(m, dy, c+264, dz, l6)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dA = 0
	hF = *(*int32)(unsafe.Add(a, uint32(c)+208))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(c)+204)))
	if dB < dA {
		goto b3
	}
	dC = dB >> 5
b4:
	m.StepsLeft = b - 1
	hG = Fn17232(m, c+24, dz, dA, dC)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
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
	hL = *(*int32)(unsafe.Add(a, uint32(c)+32))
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
	hT = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	bO = hm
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
	ab = hq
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
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(aY+E<<1))))
	dn = hs
	goto bR
bS:
	do = E + 2
	goto bT
bU:
	ds = hu
	goto bV
bX:
	bR = hv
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
	dC = hF
	goto b4
b5:
	bV = 0
	if o < bV {
		a0 = bV
		goto p
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if hI <= o {
		a0 = bV
		goto p
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+o<<2)))
	a0 = hK
	goto p
b6:
	dE = hL
	goto b7
b8:
	if -1 <= aw {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	hN = Fn17604(m, n, aw+1, l6)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if hN == 0 {
		goto ce
	}
	hP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dF = hP
cf:
	hQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(hQ+dF<<2))) = a0
	hR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = hR + 1
ce:
	hS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if hS <= 0 {
		goto p
	}
	goto b9
cc:
	hM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aw < hM {
		dF = aw
		goto cf
	}
	goto cd
ca:
	bW = hT
	goto cb
bu:
	bY = 0
	if ax < bY {
		a1 = bY
		goto v
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if hU <= ax {
		a1 = bY
		goto v
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(hV+ax<<2)))
	a1 = hW
	goto v
bv:
	hY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, bZ)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bw
A:
	b5 = f + 1
	m.StepsLeft = b - 1
	e = Fn17597(m, c+200, b5, l6)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= a5 {
		goto cg
	}
ch:
	m.StepsLeft = b - 1
	iz = Fn17604(m, e, a5+1, l6)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == 0 {
		goto ci
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = iB
cj:
	iC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(iC+d7<<2))) = 0
	iD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iD + 1
ci:
	if 0 < f {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	h = Fn17597(m, c+180, b5, l6)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if 0 <= f {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	R = Fn17597(m, c+160, f, l6)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17600(m, R, f)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn17597(m, c+140, f, l6)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17600(m, w, f)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ee = c + 24
	ef = 112
	base.MemoryFill(m, ee, int32(0), ef)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 878368812
	m.StepsLeft = b - 1
	eg = Fn19710(m, ee, c+336, l6)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if iW <= 0 {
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
	iY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k < iY {
		goto cr
	}
cs:
	ei = c + 24
	m.StepsLeft = b - 1
	Fn19700(m, ei, base.I64_extend_i32_s(i))
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	ek = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(ej)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+8))
	m.StepsLeft = b - 1
	r = m.T0[i5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, ej, ei, 20, f, ek, i2, i3, ek)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if i7 <= 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if i9 == 1 {
		a8 = r
		goto K
	}
J:
	b7 = c + 336
	ja = *(*int32)(unsafe.Add(a, uint32(b7)+8))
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
	jb = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if b8&2 != 0 {
		goto cv
	}
	ca = jb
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
	jc = Fn17679(m, l0+156, ep)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if jc != 0 {
		a8 = r
		goto K
	}
	if r < 0 {
		goto L
	}
	je = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if je <= r {
		goto L
	}
	jf = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(jf+r<<2))) = 255
L:
	if r < 0 {
		goto M
	}
	jg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if jg <= r {
		goto M
	}
	jh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(jh+r<<2))) = 1
M:
	a8 = r + 1
K:
	if 0 < a8 {
		goto cz
	}
cA:
	cb = c + 336
	jw = *(*int32)(unsafe.Add(a, uint32(cb)+8))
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
	jx = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc&2 != 0 {
		goto cD
	}
	ce = jx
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
	jy = *(*int32)(unsafe.Add(a, uint32(cf)+8))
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
	jz = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if eD&2 != 0 {
		goto cR
	}
	bd = jz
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
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(bd+aB<<1))))
	if jB&64512 == 56320 {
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
	jC = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	jD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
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
	jE = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cg&2 != 0 {
		goto c3
	}
	ci = jE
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
	jF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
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
	jG = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if eV&2 != 0 {
		goto dd
	}
	bh = jG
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
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(bh+aD<<1))))
	if jI&64512 == 56320 {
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
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+344))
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
	jN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+J<<2)))
	if uint32(jO) <= uint32(fb) {
		V = cj
		goto g
	}
	if J < 0 {
		goto S
	}
	jP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if jP <= J {
		goto S
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jQ+J<<2))) = fb
S:
	if J < 0 {
		goto T
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if jR <= J {
		goto T
	}
	jS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(jS+J<<2))) = k
T:
	V = cj
g:
	ck = c + 336
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+8))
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
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if fc&2 != 0 {
		goto dw
	}
	bk = jU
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
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(bk+aF<<1))))
	if jW&64512 == 56320 {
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
	a2 = ia
	goto al
am:
	b1 = dI
	goto an
ao:
	dO = dJ
	goto ap
aq:
	dQ = ib
	goto ar
as:
	m.StepsLeft = b - 1
	b2 = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if b2 != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	Fn19044(m, c+332, b2, l6)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ih {
		at = s
		goto k
	}
	goto at
dD:
	m.StepsLeft = b - 1
	id = Fn17596(m, b2, l6)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto dE
av:
	if base.B2i32(v < 0)|base.B2i32(az <= v) != 0 {
		goto dF
	}
	ii = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+v<<2)))
	dS = ij
dG:
	if ay < 0 {
		goto W
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ik <= ay {
		goto W
	}
	il = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(il+ay<<2))) = dS
W:
	goto B
dF:
	dS = 0
	goto dG
aw:
	im = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if az < im {
		dT = az
		goto ay
	}
	goto ax
az:
	dV = is
	goto aA
aB:
	ac = it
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
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(a3+F<<1))))
	d3 = iv
	goto aL
aM:
	d4 = F + 2
	goto aN
cg:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 < iy {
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
	iF = Fn17604(m, e, a6+1, l6)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iF == 0 {
		goto dK
	}
	iH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d9 = iH
dL:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(iI+d9<<2))) = -1
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iJ + 1
dK:
	ea = d8 - 1
	if ea != 0 {
		d8 = ea
		goto dH
	}
	goto cl
dI:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a6 < iE {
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
	iM = Fn17604(m, h, a7+1, l6)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM == 0 {
		goto dP
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = iO
dQ:
	iP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(iP+ec<<2))) = -1
	iQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = iQ + 1
dP:
	ed = eb - 1
	if ed != 0 {
		eb = ed
		goto dM
	}
	goto cn
dN:
	iL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a7 < iL {
		ec = a7
		goto dQ
	}
	goto dO
co:
	iX = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(eg)+8)) = iX | 8
	goto cp
cr:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+k<<2)))
	if i0 == -1 {
		V = b6
		goto g
	}
	goto cs
ct:
	b9 = ja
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
	jk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a9 < jk {
		goto dU
	}
	et = 0
dV:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if a9 < jn {
		goto dW
	}
	eu = 0
dX:
	y = eu + k
	if base.B2i32(y < 0)|base.B2i32(er <= y) != 0 {
		goto q
	}
	ev = es + et
	jq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+y<<2)))
	if uint32(jr) <= uint32(ev) {
		goto q
	}
	if y < 0 {
		goto X
	}
	js = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if js <= y {
		goto X
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(jt+y<<2))) = ev
X:
	if y < 0 {
		goto q
	}
	ju = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ju <= y {
		goto q
	}
	jv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(jv+y<<2))) = k
q:
	ew = a9 + 1
	if a8 != ew {
		a9 = ew
		ba = ba + 4
		goto dR
	}
	goto cA
dS:
	ji = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ji+k<<2)))
	es = jj
	goto dT
dU:
	jl = *(*int32)(unsafe.Add(a, uint32(R)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(jl+ba)))
	et = jm
	goto dV
dW:
	jo = *(*int32)(unsafe.Add(a, uint32(w)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+ba)))
	eu = jp
	goto dX
cB:
	cd = jw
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
	ad = jy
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
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(bd+G<<1))))
	eK = jA
	goto cV
cW:
	eL = G + 2
	goto cX
cY:
	eP = jC
	goto cZ
c1:
	ch = jD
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
	af = jF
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
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(bh+I<<1))))
	e2 = jH
	goto dh
di:
	e3 = I + 2
	goto dj
dk:
	e7 = jJ
	goto dl
dm:
	jK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(jK+k<<2)))
	e9 = jL
	goto dn
do:
	jM = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[36])))
	fa = jM
	goto dp
dq:
	ag = jT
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
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(bk+K<<1))))
	fj = jV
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
	ke = Fn17604(m, d, bn+1, l6)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke == 0 {
		goto d1
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fr = kg
d2:
	kh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kh+fr<<2))) = f
	ki = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ki + 1
d1:
	fs = 0
	kj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fs < kj {
		l = fs
		goto b
	}
	bo = 1
	if f < 0 {
		l = bo
		goto b
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kk <= f {
		l = bo
		goto b
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(kl+f<<2)))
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
	km = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	kn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fu&2 != 0 {
		goto d8
	}
	ai = kn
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
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(ai+bq<<(uint(fD)%32)))))
	if kq&64512 != 56320 {
		goto ec
	}
	if uint32(aK) < 2 {
		aj = bq
		goto Y
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aK<<1-4))))
	if kr&64512 == 55296 {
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
	ks = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	kt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if fF&2 != 0 {
		goto ej
	}
	al = kt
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
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(al+bs<<(uint(fO)%32)))))
	if kw&64512 != 56320 {
		goto en
	}
	if uint32(aN) < 2 {
		am = bs
		goto Z
	}
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(al+aN<<1-4))))
	if kx&64512 == 55296 {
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
	ky = m.G0
	kz = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	*(*int32)(unsafe.Add(a, uint32(W))) = 23198628
	fZ = c + 268
	f0 = g + bu<<1 + 6
ey:
	kA = 1
	*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(kA)
	f1 = 0
	f3 = f1
	f4 = f1
	f5 = f0
ez:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = f3
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = f4
	*(*int32)(unsafe.Add(a, uint32(ky-16)+12)) = f5
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	kC = Fn17321(m, kB, W)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	kY = Fn17194(m, c+264)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ar = aG
w:
	k0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k0 <= B {
		l = ar
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(k1+B<<2)))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bm < j7 {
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
	k3 = Fn17604(m, d, bB+1, l6)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 == 0 {
		goto eF
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = k5
eG:
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k6+gm<<2))) = bA
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k7 + 1
eF:
	k8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k8 <= bA {
		l = bz
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(k9+bA<<2)))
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
	kd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn < kd {
		fr = bn
		goto d2
	}
	goto d0
d4:
	ah = km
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
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aJ<<1))))
	if kp&64512 == 56320 {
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
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(ai+L<<1))))
	fy = ko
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
	ak = ks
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
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(al+aM<<1))))
	if kv&64512 == 56320 {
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
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(al+N<<1))))
	fJ = ku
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
	bt = kz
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
	*(*int32)(unsafe.Add(a, uint32(W))) = 23198628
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
	kE = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	kF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f6&2 != 0 {
		goto e5
	}
	cz = kF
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
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(cz+bv<<(uint(f9)%32)))))
	if kG&64512 != 56320 {
		goto e8
	}
	if uint32(aO) < 2 {
		ap = bv
		goto ae
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(cz+aO<<1-4))))
	if kH&64512 == 55296 {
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
	kI = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cB&2 != 0 {
		goto fd
	}
	cD = kJ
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
	kQ = Fn17194(m, c+264)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
fi:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= by {
		goto fj
	}
fk:
	m.StepsLeft = b - 1
	kT = Fn17604(m, d, by+1, l6)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT == 0 {
		goto fl
	}
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = kV
fm:
	kW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kW+gk<<2))) = B
	kX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kX + 1
fl:
	ar = aG + 1
	goto w
eZ:
	cw = kE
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
	cC = kI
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
	kK = *(*int32)(unsafe.Add(a, uint32(g)+8))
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
	kL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cE&2 != 0 {
		goto fp
	}
	cG = kL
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
	kO = Fn17194(m, c+264)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if 58 <= uint32(bx-65382) {
		goto fi
	}
	ar = aG
	goto w
fn:
	cF = kK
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
	kM = Fn17194(m, W)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	ar = aG
	goto w
fj:
	kS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by < kS {
		gk = by
		goto fm
	}
	goto fk
eD:
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB < k2 {
		gm = bB
		goto eG
	}
	goto eE
ba:
	if cH <= 0 {
		goto fu
	}
	la = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(la+cH<<2-4)))
	gp = lb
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
	lc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bC < lc {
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
	li = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cJ <= li {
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
	lt = Fn17604(m, l4, bE+1, l6)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	if lt == 0 {
		goto fE
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gt = lv
fF:
	lw = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(lw+gt<<2))) = Z
	lx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = lx + 1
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
	lj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(lj+cK)))
	aQ = lk
	goto fy
fz:
	cM = 0
	if aQ < cM {
		Z = cM
		goto x
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if ll <= aQ {
		Z = cM
		goto x
	}
	lm = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(lm+aQ<<2)))
	Z = ln
	goto x
fA:
	if base.B2i32(l5 != gr)&base.B2i32(gr < l2) == 0 {
		aR = aP
		goto y
	}
	m.StepsLeft = b - 1
	lo = Fn19703(m, l1, base.I64_extend_i32_u(l2-1))
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lq = Fn17679(m, l0+460, lo)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if lq == 0 {
		aR = aP
		goto y
	}
	goto fB
fC:
	ls = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bE < ls {
		gt = bE
		goto fF
	}
	goto fD
bj:
	gv = 0
	goto bk
bl:
	m.StepsLeft = b - 1
	lC = Fn17679(m, l0+308, ly)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC != 0 {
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
func Fn20040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, gB, i, gC, gD, cv, gE, gF, aJ, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, c, gP, gQ, cw, cx, gR, p, gS, Q, gT, aK, aL, R, aM int32
	var cy, cz, gU, cA, gV, w, aN, gW, aO, cB, x, aP, gX, aQ, q, cC int32
	var cD, gY, cE, aR, cF, cG, C, cH, aS, gZ, cI, aT, g0, cJ, S, cK int32
	var cL, aU, cM, g1, aV, cN, cO, cP, aW, T, cQ, g2, cR, cS, U, V int32
	var g3, cT, aX, g4, g5, aY, g6, g7, g8, g9, ha, hb, hc, cU, W, X int32
	var aZ, cV, cW, hd, he, a0, a1, hf, Y, cX, cY, a2, cZ, c0, c1, c2 int32
	var c3, c4, j, c5, hg, c6, c7, Z, c8, a3, hh, c9, hi, da, db, dc int32
	var dd, aa, de, df, D, a4, dg, hj, a5, a6, hk, ab, dh, di, a7, dj int32
	var dk, dl, dm, dn, do, a8, hl, dp, dq, a9, ba, dr, hm, ds, dt, bb int32
	var du, ac, hn, bc, dv, ho, dw, hp, y, bd, hq, be, dx, o, hr, hs int32
	var ht, hu, dy, hv, dz, dA, hw, hx, dB, dC, dD, bf, hy, hz, dE, hA int32
	var dF, ad, ae, bg, dG, hB, bh, bi, hC, af, dH, dI, bj, dJ, dK, dL int32
	var dM, dN, dO, bk, bl, hD, ag, hE, dP, dQ, dR, bm, dS, dT, dU, E int32
	var dV, bn, dW, hF, bo, bp, hG, ah, dX, dY, bq, dZ, d0, d1, d2, d3 int32
	var d4, br, d5, bs, hH, r, d6, d7, d8, bt, hI, ai, d9, aj, ea, hJ int32
	var eb, ec, ed, h, s, t, ee, z, ef, ak, eg, hK, bu, eh, F, ei int32
	var bv, ej, hL, bw, bx, hM, al, ek, el, by, em, en, eo, ep, eq, er int32
	var bz, bA, bB, am, bC, bD, bE, hN, G, hO, hP, es, hQ, et, eu, H int32
	var hR, hS, ev, hT, hU, hV, hW, hX, hY, bF, ew, ex, hZ, ey, bG, ez int32
	var eA, I, eB, bH, eC, h0, bI, bJ, h1, an, eD, eE, bK, eF, eG, eH int32
	var eI, eJ, eK, bL, bM, J, h2, h3, eL, eM, h4, eN, h5, h6, h7, h8 int32
	var h9, ia, ib, ic, bN, eO, bO, bP, id, k, ie, l, eP, bQ, d, ig int32
	var f, ao, ih, eQ, ii, ij, ik, il, K, im, eR, bR, eS, in, io, ip int32
	var eT, iq, ir, eU, bS, eV, is, eW, eX, eY, eZ, L, e0, e1, N, e2 int32
	var bT, it, e3, bU, iu, e4, ap, e5, e6, bV, e7, iv, bW, e8, e9, fa int32
	var bX, aq, fb, iw, fc, fd, ar, bY, ix, fe, ff, bZ, iy, iz, as, iA int32
	var fg, fh, iB, iC, fi, fj, iD, O, fk, iE, g, e, iF, b0, iG, iH int32
	var iI, iJ, iK, fl, b1, iL, fm, at, iM, fn, b2, iN, fo, au, b3, fp int32
	var iO, b4, fq, fr, fs, b5, av, ft, iP, fu, fv, aw, u, fw, b6, iQ int32
	var fx, ax, iR, fy, b7, iS, fz, ay, b8, fA, iT, b9, fB, fC, fD, ca int32
	var az, fE, iU, fF, fG, aA, v, fH, iV, fI, fJ, iW, iX, fK, fL, fM int32
	var cb, fN, fO, fP, iY, iZ, i0, fQ, i1, i2, i3, i4, i5, A, i6, i7 int32
	var i8, fR, i9, ja, cc, jb, fS, cd, jc, jd, je, jf, ce, cf, jg, jh int32
	var ji, jj, fT, cg, jk, jl, jm, aB, fU, jn, fV, jo, fW, jp, jq, ch int32
	var fX, fY, jr, js, jt, ju, fZ, jv, f0, jw, f1, jx, jy, ci, f2, f3 int32
	var jz, jA, jB, jC, cj, aC, jD, jE, jF, jG, f4, aD, jH, jI, jJ, ck int32
	var jK, jL, jM, jN, jO, jP, f5, f6, cl, f7, jQ, f8, f9, ga, cm, jR int32
	var gb, jS, jT, gc, jU, jV, gd, ge, jW, jX, jY, jZ, j0, aE, j1, j2 int32
	var j3, j4, n, j5, cn, j6, aF, gf, gg, j7, j8, co, gh, cp, B, gi int32
	var j9, gj, ka, gk, cq, kb, cr, gl, gm, kc, gn, kd, ke, gp, kf, gq int32
	var kg, kh, ki, kj, gr, kk, kl, km, kn, ko, kp, kq, kr int32
	var P, gs, cs, ct, gt, gu, gv, gw, gx, gy, ks, gz, aG, kt, ku, kv int64
	var aH, cu, gA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g4, g6, g8, ha, hw, hy, hK, hR, iB, iJ, iV, i4, i9, jc, jh, jk
	_, _, _, _, _, _, _, _ = js, jA, jN, jU, kg, ki, ko, kq
	aI = 0
	gB = m.G0
	i = gB - 144
	m.G0 = i
	base.MemoryFill(m, l3, aI, int32(72))
	gC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aI < gC {
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if gD != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cv = Fn17080(m, 2848)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if cv == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aJ = Fn18449(m, cv, l0+368, l4)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gH <= 0 {
		goto B
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	m.StepsLeft = b - 1
	m.T0[gJ].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn20041(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20042(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gN {
		goto k
	}
	if l2 != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = l2
	m.StepsLeft = b - 1
	c = Fn17188(m, i+80, l1)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cw < 0 {
		goto E
	}
	cx = cw >> 5
F:
	if cx == 0 {
		goto G
	}
	gR = m.G0
	p = gR + -64
	m.G0 = p
	gS = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(gS)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	Q = aI
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aK < 0 {
		goto I
	}
	aL = aK >> 5
J:
	if aL <= Q {
		goto g
	}
	R = Q
	aM = Q << 1
	cy = aK
	cz = aL
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) < uint32(cz) {
		goto L
	}
	w = 65535
M:
	aN = 0
	if w < aN {
		aO = aN
		goto l
	}
	if uint32(w) <= 255 {
		goto N
	}
	if 27 < uint32(w-8206) {
		aO = aN
		goto l
	}
	aO = base.B2i32(uint32(w-8232) < 4294967272)
l:
	cB = aO
O:
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cB != 0 {
		goto P
	}
	q = R
Q:
	cC = x >> 5
	cD = 59
	if q < 0 {
		goto R
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < 0 {
		goto S
	}
	aR = cC
T:
	if q < aR {
		goto U
	}
	cF = aR
V:
	cG = cE
	C = cF
W:
	if x < 0 {
		goto X
	}
	cH = cC
Y:
	aS = cH - C
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cI&2 != 0 {
		goto Z
	}
	aT = gZ
aa:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = base.I32_extend16_s(cI)
	if cJ < 0 {
		goto ab
	}
	S = cJ >> 5
ac:
	if C < S {
		goto ad
	}
	cK = S
ae:
	cL = 0
	if cL <= C {
		goto af
	}
	aU = cL
ag:
	cM = 0
	g1 = m.G0
	aV = g1 - 16
	m.G0 = aV
	*(*uint16)(unsafe.Add(a, uint32(aV)+14)) = uint16(cD)
	cN = S - aU
	if aS < cN {
		goto ah
	}
	cO = cN
ai:
	cP = 0
	if cP <= aS {
		goto aj
	}
	aW = cP
ak:
	if aW <= 0 {
		U = cM
		goto m
	}
	T = aT + aU<<1
	cQ = aW << 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cD == g2 {
		goto am
	}
	cR = 2
	cS = cQ - cR
	if cS != 0 {
		T = T + cR
		cQ = cS
		goto al
	}
	U = cM
m:
	m.G0 = aV + 16
	if U != 0 {
		goto an
	}
	V = -1
ao:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cT < 0 {
		goto ap
	}
	aX = cT >> 5
aq:
	if V == -1 {
		goto ar
	}
	if aX <= V {
		goto g
	}
	aY = V + 1
	m.StepsLeft = b - 1
	g6 = Fn17232(m, p, c, q, aY-q)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if aY != -1 {
		Q = aY
		goto H
	}
g:
	m.StepsLeft = b - 1
	g8 = Fn17176(m, c, p, 0)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ha = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.G0 = p - -64
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if cU < 0 {
		goto as
	}
	W = cU >> 5
at:
	X = W >> 31 & W
	aZ = W - X
	cV = -1
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if cW&1 != 0 {
		j = cV
		goto n
	}
	hd = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	if hd == 0 {
		j = cV
		goto n
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = base.I32_extend16_s(cW)
	if a0&2 != 0 {
		goto au
	}
	a1 = he
av:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 < 0 {
		goto aw
	}
	Y = a0 >> 5
ax:
	if X < Y {
		goto ay
	}
	cX = Y
az:
	cY = 0
	if cY <= X {
		goto aA
	}
	a2 = cY
aB:
	cZ = Y - a2
	if aZ < cZ {
		goto aC
	}
	c0 = cZ
aD:
	c1 = 0
	if c1 <= aZ {
		goto aE
	}
	c2 = c1
aF:
	m.StepsLeft = b - 1
	c3 = Fn17119(m, a1+a2<<1, c2, 55434848, -1)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		goto aG
	}
	c4 = -1
aH:
	j = c4
n:
	switch j + 1 {
	case 0:
		goto c
	case 1:
		goto aI
	default:
	}
	c6 = j - 1
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	c8 = Z >> 5
	if Z < 0 {
		goto aJ
	}
	a3 = c8
aK:
	if uint32(a3) <= uint32(c6) {
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z&2 != 0 {
		goto aL
	}
	c9 = hh
aM:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1+c9))))
	if hi != 59 {
		goto c
	}
	da = 0
	if j < da {
		df = a3
		D = da
		goto aN
	}
	db = c7
	dc = c8
	dd = Z
aO:
	if dd < 0 {
		goto aP
	}
	aa = dc
aQ:
	if j < aa {
		goto aR
	}
	de = aa
aS:
	df = aa
	D = de
aN:
	a4 = df - D
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dg&1 != 0 {
		a8 = -1
		goto aT
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = base.I32_extend16_s(dg)
	if a5&2 != 0 {
		goto aU
	}
	a6 = hj
aV:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 < 0 {
		goto aW
	}
	ab = a5 >> 5
aX:
	if D < ab {
		goto aY
	}
	dh = ab
aZ:
	di = 0
	if di <= D {
		goto a0
	}
	a7 = di
a1:
	dj = ab - a7
	if a4 < dj {
		goto a2
	}
	dk = dj
a3:
	dl = 0
	if dl <= a4 {
		goto a4
	}
	dm = dl
a5:
	m.StepsLeft = b - 1
	dn = Fn17119(m, a6+a7<<1, dm, 55434882, 2)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		goto a6
	}
	do = -1
a7:
	a8 = do
aT:
	if a8 == -1 {
		goto a8
	}
	a9 = a8
a9:
	ba = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = ba + 2
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+uint32(_consts[37]))))
	if hm != 0 {
		ba = dr
		goto ba
	}
	ds = (dr-2)>>1 + j
	dt = 1
	bb = ds << (uint(dt) % 32)
	du = ds - dt
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = du + 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bc < 0 {
		goto bc
	}
	dv = bc >> 5
bd:
	if uint32(ac) < uint32(dv) {
		goto be
	}
	y = 65535
bf:
	bd = 0
	if y < bd {
		be = bd
		goto o
	}
	if uint32(y) <= 255 {
		goto bg
	}
	if 27 < uint32(y-8206) {
		be = bd
		goto o
	}
	be = base.B2i32(uint32(y-8232) < 4294967272)
o:
	dx = be
bh:
	if dx != 0 {
		bb = bb + 2
		du = ac
		goto bb
	}
	m.StepsLeft = b - 1
	o = Fn17080(m, 64)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if o != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = 0
b:
	m.StepsLeft = b - 1
	kq = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
k:
	m.G0 = i + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	gF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gF {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = aJ
	goto d
C:
	gO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = gO + 1
	goto D
E:
	cx = gQ
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
I:
	aL = gT
	goto J
L:
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cy&2 != 0 {
		goto bj
	}
	cA = gU
bk:
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(cA+aM))))
	w = gV
	goto M
bj:
	cA = c + 6
	goto bk
N:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))))
	cB = int32(uint32(gW)>>2) & 1
	goto O
P:
	aP = R + 1
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < 0 {
		goto bl
	}
	aQ = x >> 5
bm:
	if aP < aQ {
		R = aP
		aM = aM + 2
		cy = x
		cz = aQ
		goto K
	}
	q = aP
	goto Q
bl:
	aQ = gX
	goto bm
R:
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = gY
	C = 0
	goto W
S:
	aR = cE
	goto T
U:
	cF = q
	goto V
X:
	cH = cG
	goto Y
Z:
	aT = c + 6
	goto aa
ab:
	S = g0
	goto ac
ad:
	cK = C
	goto ae
af:
	aU = cK
	goto ag
ah:
	cO = aS
	goto ai
aj:
	aW = cO
	goto ak
am:
	U = T
	goto m
an:
	V = (U - aT) >> 1
	goto ao
ap:
	aX = g3
	goto aq
ar:
	m.StepsLeft = b - 1
	g4 = Fn17232(m, p, c, q, aX-q)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto g
c:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = dE
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dF = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dF < dE {
		goto bn
	}
	ad = dF >> 5
bo:
	ae = ad >> 31 & ad
	bg = ad - ae
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dG&1 != 0 {
		bk = -1
		goto bp
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = base.I32_extend16_s(dG)
	if bh&2 != 0 {
		goto bq
	}
	bi = hB
br:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh < 0 {
		goto bs
	}
	af = bh >> 5
bt:
	if ae < af {
		goto bu
	}
	dH = af
bv:
	dI = 0
	if dI <= ae {
		goto bw
	}
	bj = dI
bx:
	dJ = af - bj
	if bg < dJ {
		goto by
	}
	dK = dJ
bz:
	dL = 0
	if dL <= bg {
		goto bA
	}
	dM = dL
bB:
	m.StepsLeft = b - 1
	dN = Fn17119(m, bi+bj<<1, dM, 55434882, 2)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto bC
	}
	dO = -1
bD:
	bk = dO
bp:
	if bk != -1 {
		goto bE
	}
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = d5 + 1
	m.StepsLeft = b - 1
	bs = Fn17080(m, d5<<2+8)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = bs
	if bs != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
aI:
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = hg
	dc = c5 >> 5
	dd = c5
	goto aO
as:
	W = hc
	goto at
au:
	a1 = c + 6
	goto av
aw:
	Y = hf
	goto ax
ay:
	cX = X
	goto az
aA:
	a2 = cX
	goto aB
aC:
	c0 = aZ
	goto aD
aE:
	c2 = c0
	goto aF
aG:
	c4 = (c3 - a1) >> 1
	goto aH
aJ:
	a3 = c7
	goto aK
aL:
	c9 = c + 6
	goto aM
aP:
	aa = db
	goto aQ
aR:
	de = j
	goto aS
aU:
	a6 = c + 6
	goto aV
aW:
	ab = hk
	goto aX
aY:
	dh = D
	goto aZ
a0:
	a7 = dh
	goto a1
a2:
	dk = a4
	goto a3
a4:
	dm = dk
	goto a5
a6:
	do = (dn - a6) >> 1
	goto a7
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dp < 0 {
		goto bH
	}
	dq = dp >> 5
bI:
	a9 = dq - 1
	goto a9
bH:
	dq = hl
	goto bI
bc:
	dv = hn
	goto bd
be:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bc&2 != 0 {
		goto bJ
	}
	dw = ho
bK:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(dw+bb))))
	y = hp
	goto bf
bJ:
	dw = c + 6
	goto bK
bg:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))))
	dx = int32(uint32(hq)>>2) & 1
	goto bh
bL:
	bf = 0
	m.StepsLeft = b - 1
	hy = Fn17191(m, c, j, dB, bf, bf, bf)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto c
bi:
	hs = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = o
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ht&1 != 0 {
		goto bM
	}
bN:
	dy = 0
	hv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dz = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if dz < dy {
		goto bO
	}
	dA = dz >> 5
bP:
	m.StepsLeft = b - 1
	hw = Fn17230(m, o, dy, dA, c, ac, a9-ac)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dB = a9 - j + 1
	if base.B2i32(dB != 2147483647)|base.B2i32(0 < j) != 0 {
		goto bL
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dC&1 != 0 {
		goto bQ
	}
	dD = dC & 30
bR:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dD)
	goto c
bM:
	hu = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hu)
	goto bN
bO:
	dA = hv
	goto bP
bQ:
	dD = 2
	goto bR
bn:
	ad = hA
	goto bo
bq:
	bi = c + 6
	goto br
bs:
	af = hC
	goto bt
bu:
	dH = ae
	goto bv
bw:
	bj = dH
	goto bx
by:
	dK = bg
	goto bz
bA:
	dM = dK
	goto bB
bC:
	dO = (dN - bi) >> 1
	goto bD
bE:
	bl = bk
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = hD + 1
	ag = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if bl <= -2 {
		goto bT
	}
	dP = bl + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = ag >> 5
	if ag < 0 {
		goto bU
	}
	bm = dR
bV:
	if dP < bm {
		goto bW
	}
	dS = bm
bX:
	dT = dR
	dU = dQ
	E = dS
bY:
	if ag < 0 {
		goto bZ
	}
	dV = dT
b0:
	bn = dV - E
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dW&1 != 0 {
		br = -1
		goto b1
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = base.I32_extend16_s(dW)
	if bo&2 != 0 {
		goto b2
	}
	bp = hF
b3:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo < 0 {
		goto b4
	}
	ah = bo >> 5
b5:
	if E < ah {
		goto b6
	}
	dX = ah
b7:
	dY = 0
	if dY <= E {
		goto b8
	}
	bq = dY
b9:
	dZ = ah - bq
	if bn < dZ {
		goto ca
	}
	d0 = dZ
cb:
	d1 = 0
	if d1 <= bn {
		goto cc
	}
	d2 = d1
cd:
	m.StepsLeft = b - 1
	d3 = Fn17119(m, bp+bq<<1, d2, 55434882, 2)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		goto ce
	}
	d4 = -1
cf:
	br = d4
b1:
	if br != -1 {
		bl = br
		goto bS
	}
	goto bF
bT:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = ag >> 5
	dU = hE
	E = 0
	goto bY
bU:
	bm = dQ
	goto bV
bW:
	dS = dP
	goto bX
bZ:
	dV = dU
	goto b0
b2:
	bp = c + 6
	goto b3
b4:
	ah = hG
	goto b5
b6:
	dX = E
	goto b7
b8:
	bq = dX
	goto b9
ca:
	d0 = bn
	goto cb
cc:
	d2 = d0
	goto cd
ce:
	d4 = (d3 - bp) >> 1
	goto cf
p:
	d7 = r << 6
	if 67108863 < uint32(r) {
		goto cg
	}
	d8 = d7 | 4
ch:
	m.StepsLeft = b - 1
	bt = Fn17080(m, d8)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if bt != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 0
	goto b
bG:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if r < 0 {
		goto p
	}
	d6 = r<<2 + 4
	if d6 != 0 {
		goto cj
	}
ck:
	if r != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
cj:
	base.MemoryFill(m, bs, int32(0), d6)
	goto ck
cg:
	d8 = -1
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(bt))) = r
	ai = bt + 4
	d9 = r & 7
	if d9 != 0 {
		goto cl
	}
	ed = ai
cm:
	if 7 <= uint32((r-1)&67108863) {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = ai
	z = 0
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	eg = ak >> 5
	hK = base.B2i32(ak < z)
	if ak < z {
		goto cp
	}
	bu = eg
cq:
	eh = 0
	if bu <= eh {
		goto cr
	}
	F = eh
cs:
	if ak < z {
		goto ct
	}
	ei = eg
cu:
	bv = ei - F
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ej&1 != 0 {
		bz = -1
		goto cv
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = base.I32_extend16_s(ej)
	if bw&2 != 0 {
		goto cw
	}
	bx = hL
cx:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw < 0 {
		goto cy
	}
	al = bw >> 5
cz:
	if F < al {
		goto cA
	}
	ek = al
cB:
	el = 0
	if el <= F {
		goto cC
	}
	by = el
cD:
	em = al - by
	if bv < em {
		goto cE
	}
	en = em
cF:
	eo = 0
	if eo <= bv {
		goto cG
	}
	ep = eo
cH:
	m.StepsLeft = b - 1
	eq = Fn17119(m, bx+by<<1, ep, 55434882, 2)
	a = m.M
	b = m.StepsLeft
	if eq != 0 {
		goto cI
	}
	er = -1
cJ:
	bz = er
cv:
	if bz != -1 {
		goto cK
	}
	bM = z
	J = z
cL:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eL = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if eL < 0 {
		goto cM
	}
	eM = eL >> 5
cN:
	m.StepsLeft = b - 1
	Fn20043(m, h2+J<<6, c, bM, eM-bM)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eN = Fn17080(m, 124)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if eN == 0 {
		goto cO
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	h8 = Fn19652(m, eN, l0, h7, J, l4)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(ia+J<<2))) = h8
	m.StepsLeft = b - 1
	Fn20044(m, l0)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if 0 < ic {
		goto cP
	}
cQ:
	if l2 == 0 {
		goto h
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l2)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	m.StepsLeft = b - 1
	jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ <= 0 {
		goto h
	}
	aE = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+16))
	m.StepsLeft = b - 1
	j3 = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, l2, aE)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j3
	n = i + 16
	j5 = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(j5)
	*(*int32)(unsafe.Add(a, uint32(n))) = 23198628
	cn = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cn == 0 {
		goto cS
	}
	m.StepsLeft = b - 1
	aF = Fn17121(m, cn)
	a = m.M
	b = m.StepsLeft
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if aF <= 1023 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aF
	gg = gf | -32
cU:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cn
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF + 1
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j8 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if co == 0 {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(co)))
	if gh != 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
q:
	m.StepsLeft = b - 1
	kg = Fn17194(m, n)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	ko = Fn17200(m, l0+604, l1)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto b
cl:
	aj = ai
	ea = d9
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = 2
	*(*uint16)(unsafe.Add(a, uint32(aj+4))) = uint16(hJ)
	*(*int32)(unsafe.Add(a, uint32(aj))) = 23198628
	eb = aj - -64
	ec = ea - 1
	if ec != 0 {
		aj = eb
		ea = ec
		goto cY
	}
	ed = eb
	goto cm
cn:
	h = ed
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(h+452))) = uint16(s)
	t = 23198628
	*(*int32)(unsafe.Add(a, uint32(h+448))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+388))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h+384))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+324))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h+320))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+260))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h+256))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+196))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h+192))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+132))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h+128))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = t
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	ee = h + 512
	if ee != ai+d7 {
		h = ee
		goto cZ
	}
	goto co
cp:
	bu = ef
	goto cq
cr:
	F = bu
	goto cs
ct:
	ei = ef
	goto cu
cw:
	bx = c + 6
	goto cx
cy:
	al = hM
	goto cz
cA:
	ek = F
	goto cB
cC:
	by = ek
	goto cD
cE:
	en = bv
	goto cF
cG:
	ep = en
	goto cH
cI:
	er = (eq - bx) >> 1
	goto cJ
cK:
	bA = 0
	bB = bA
	am = bA
	bC = bA
	bD = bz
	bE = z
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	G = hN + bC
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if hO&1 != 0 {
		goto c1
	}
c2:
	es = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(G+8)))
	et = int32(*(*int16)(unsafe.Add(a, uint32(G+4))))
	if et < es {
		goto c3
	}
	eu = et >> 5
c4:
	H = bD + 1
	m.StepsLeft = b - 1
	hR = Fn17230(m, G, es, eu, c, bB, H-bB)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ev = Fn17080(m, 124)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if ev == 0 {
		goto c5
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	hW = Fn19652(m, ev, l0, hV, bE, l4)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(hY+am))) = hW
	bF = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	ew = bF >> 5
	ex = bE + 1
	if bD <= -2 {
		goto c6
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bF < 0 {
		goto c7
	}
	bG = ew
c8:
	if H < bG {
		goto c9
	}
	ez = bG
da:
	eA = ey
	I = ez
db:
	if bF < 0 {
		goto dc
	}
	eB = ew
dd:
	bH = eB - I
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if eC&1 != 0 {
		bL = -1
		goto de
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bI = base.I32_extend16_s(eC)
	if bI&2 != 0 {
		goto df
	}
	bJ = h0
dg:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI < 0 {
		goto dh
	}
	an = bI >> 5
di:
	if I < an {
		goto dj
	}
	eD = an
dk:
	eE = 0
	if eE <= I {
		goto dl
	}
	bK = eE
dm:
	eF = an - bK
	if bH < eF {
		goto dn
	}
	eG = eF
do:
	eH = 0
	if eH <= bH {
		goto dp
	}
	eI = eH
dq:
	m.StepsLeft = b - 1
	eJ = Fn17119(m, bJ+bK<<1, eI, 55434882, 2)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		goto dr
	}
	eK = -1
ds:
	bL = eK
de:
	if bL != -1 {
		bB = H
		am = am + 4
		bC = bC - -64
		bD = bL
		bE = ex
		goto c0
	}
	bM = H
	J = ex
	goto cL
c1:
	hP = 2
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(hP)
	goto c2
c3:
	eu = hQ
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(hU+am))) = 0
	goto b
c6:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = hZ
	I = 0
	goto db
c7:
	bG = ey
	goto c8
c9:
	ez = H
	goto da
dc:
	eB = eA
	goto dd
df:
	bJ = c + 6
	goto dg
dh:
	an = h1
	goto di
dj:
	eD = I
	goto dk
dl:
	bK = eD
	goto dm
dn:
	eG = bH
	goto do
dp:
	eI = eG
	goto dq
dr:
	eK = (eJ - bJ) >> 1
	goto ds
cM:
	eM = h3
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(h6+J<<2))) = 0
	goto b
cP:
	bN = 0
	eO = bN
	bO = bN
	bP = bN
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	k = *(*int32)(unsafe.Add(a, uint32(id+bO)))
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	l = ie + bP
	eP = 0
	bQ = m.G0
	d = bQ + -64
	m.G0 = d
	ig = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ig <= eP {
		goto du
	}
dv:
	gd = -64
	m.G0 = d - gd
	ge = eO + 1
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if ge < jW {
		eO = ge
		bO = bO + 4
		bP = bP - gd
		goto dt
	}
	goto cQ
du:
	f = k + 68
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < ao {
		goto dw
	}
dx:
	ir = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ir)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	eU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	eV = bS >> 5
	is = base.B2i32(bS < 0)
	if bS < 0 {
		goto dy
	}
	eW = eV
dz:
	if 0 < eW {
		goto dA
	}
dB:
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if f9 <= 0 {
		goto r
	}
	ga = f9
	cm = 0
	aH = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f)))
	gb = *(*int32)(unsafe.Add(a, uint32(jR+cm)))
	cu = *(*int64)(unsafe.Add(a, uint32(gb)))
	if cu == 0 {
		goto dD
	}
	if aH <= cu {
		gA = cu
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
r:
	m.StepsLeft = b - 1
	jU = Fn17194(m, d)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto dv
dw:
	ih = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ih == ao {
		goto dE
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)))
	K = il
dF:
	if K != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	eR = ao
	bR = K
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eS != 0 {
		goto dJ
	}
dK:
	eT = eR - 1
	if eT != 0 {
		eR = eT
		bR = bR + 4
		goto dI
	}
	m.StepsLeft = b - 1
	Fn17082(m, K)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto dx
dE:
	eQ = ao + 10
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eQ
	ii = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	ij = Fn17081(m, ii, eQ<<2)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	K = ij
	goto dF
dG:
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(K+im<<2))) = 0
	goto dH
dJ:
	m.StepsLeft = b - 1
	in = Fn19636(m, eS)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, in)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto dK
dy:
	eW = eU
	goto dz
dA:
	eX = eV
	eY = is
	eZ = eU
	L = eP
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = 59
	e1 = 0
	if e1 < L {
		goto dM
	}
	N = e1
dN:
	if eY != 0 {
		goto dO
	}
	e2 = eX
dP:
	bT = e2 - N
	it = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if e3&2 != 0 {
		goto dQ
	}
	bU = it
dR:
	iu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e4 = base.I32_extend16_s(e3)
	if e4 < 0 {
		goto dS
	}
	ap = e4 >> 5
dT:
	if N < ap {
		goto dU
	}
	e5 = ap
dV:
	e6 = 0
	if e6 <= N {
		goto dW
	}
	bV = e6
dX:
	e7 = 0
	iv = m.G0
	bW = iv - 16
	m.G0 = bW
	*(*uint16)(unsafe.Add(a, uint32(bW)+14)) = uint16(e0)
	e8 = ap - bV
	if bT < e8 {
		goto dY
	}
	e9 = e8
dZ:
	fa = 0
	if fa <= bT {
		goto d0
	}
	bX = fa
d1:
	if bX <= 0 {
		ar = e7
		goto t
	}
	aq = bU + bV<<1
	fb = bX << 1
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if e0 == iw {
		goto d3
	}
	fc = 2
	fd = fb - fc
	if fd != 0 {
		aq = aq + fc
		fb = fd
		goto d2
	}
	ar = e7
t:
	m.G0 = bW + 16
	if ar != 0 {
		goto d4
	}
	bY = -1
d5:
	if bY == -1 {
		goto d6
	}
	bZ = bY
d7:
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if iy&1 != 0 {
		goto d8
	}
d9:
	as = 0
	iA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fg < as {
		goto ea
	}
	fh = fg >> 5
eb:
	m.StepsLeft = b - 1
	iB = Fn17230(m, d, as, fh, l, L, bZ-L)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if fi == 0 {
		O = as
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if fj == 0 {
		O = as
		goto u
	}
	iD = *(*int32)(unsafe.Add(a, uint32(fj+fi<<2-4)))
	O = iD
u:
	fk = *(*int32)(unsafe.Add(a, uint32(k)+104))
	iE = m.G0
	g = iE - 144
	m.G0 = g
	m.StepsLeft = b - 1
	e = Fn17080(m, 96)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if e != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
e:
	m.G0 = g + 144
	f5 = bZ + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	f7 = cl >> 5
	jQ = base.B2i32(cl < 0)
	if cl < 0 {
		goto ed
	}
	f8 = f7
ee:
	if f5 < f8 {
		eX = f7
		eY = jQ
		eZ = f6
		L = f5
		goto dL
	}
	goto dB
dM:
	N = L
	goto dN
dO:
	e2 = eZ
	goto dP
dQ:
	bU = l + 6
	goto dR
dS:
	ap = iu
	goto dT
dU:
	e5 = N
	goto dV
dW:
	bV = e5
	goto dX
dY:
	e9 = bT
	goto dZ
d0:
	bX = e9
	goto d1
d3:
	ar = aq
	goto t
d4:
	bY = (ar - bU) >> 1
	goto d5
d6:
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fe = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if fe < 0 {
		goto ef
	}
	ff = fe >> 5
eg:
	bZ = ff
	goto d7
ef:
	ff = ix
	goto eg
d8:
	iz = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iz)
	goto d9
ea:
	fh = iA
	goto eb
ec:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	b0 = Fn17188(m, e+16, d)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = fk
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = 0
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if 32 <= uint32(iH) {
		goto eh
	}
ei:
	m.StepsLeft = b - 1
	iJ = Fn17200(m, d, b0)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	fl = 91
	b1 = 0
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fm < b1 {
		goto ej
	}
	at = fm >> 5
ek:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if fn&2 != 0 {
		goto el
	}
	b2 = iM
em:
	iN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fo = base.I32_extend16_s(fn)
	if fo < 0 {
		goto en
	}
	au = fo >> 5
eo:
	if b1 < au {
		goto ep
	}
	b3 = au
eq:
	fp = 0
	iO = m.G0
	b4 = iO - 16
	m.G0 = b4
	*(*uint16)(unsafe.Add(a, uint32(b4)+14)) = uint16(fl)
	fq = au - b3
	if at < fq {
		goto er
	}
	fr = fq
es:
	fs = 0
	if fs <= at {
		goto et
	}
	b5 = fs
eu:
	if b5 <= 0 {
		aw = fp
		goto v
	}
	av = b2 + b3<<1
	ft = b5 << 1
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if fl == iP {
		goto ew
	}
	fu = 2
	fv = ft - fu
	if fv != 0 {
		av = av + fu
		ft = fv
		goto ev
	}
	aw = fp
v:
	m.G0 = b4 + 16
	if aw != 0 {
		goto ex
	}
	u = -1
ey:
	if u < 0 {
		goto w
	}
	fw = 93
	b6 = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fx = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fx < b6 {
		goto ez
	}
	ax = fx >> 5
eA:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if fy&2 != 0 {
		goto eB
	}
	b7 = iR
eC:
	iS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fz = base.I32_extend16_s(fy)
	if fz < 0 {
		goto eD
	}
	ay = fz >> 5
eE:
	if b6 < ay {
		goto eF
	}
	b8 = ay
eG:
	fA = 0
	iT = m.G0
	b9 = iT - 16
	m.G0 = b9
	*(*uint16)(unsafe.Add(a, uint32(b9)+14)) = uint16(fw)
	fB = ay - b8
	if ax < fB {
		goto eH
	}
	fC = fB
eI:
	fD = 0
	if fD <= ax {
		goto eJ
	}
	ca = fD
eK:
	if ca <= 0 {
		aA = fA
		goto x
	}
	az = b7 + b8<<1
	fE = ca << 1
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if fw == iU {
		goto eM
	}
	fF = 2
	fG = fE - fF
	if fG != 0 {
		az = az + fF
		fE = fG
		goto eL
	}
	aA = fA
x:
	m.G0 = b9 + 16
	if aA != 0 {
		goto eN
	}
	v = -1
eO:
	if v < u {
		goto w
	}
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	fH = base.I32_wrap_i64(P)
	iV = base.B2i32(P <= 0)
	if P <= 0 {
		goto eP
	}
	fI = -7
eQ:
	fJ = fI + 6
	if base.B2i32(5 < uint32(fJ))|base.B2i32(int32(1)<<(uint(fJ)%32)&43 == 0) != 0 {
		goto eR
	}
w:
	m.StepsLeft = b - 1
	Fn19637(m, e, k, d, O, l4)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
eS:
	kv = *(*int64)(unsafe.Add(a, uint32(e)))
	if 0 <= kv {
		goto eT
	}
	m.StepsLeft = b - 1
	Fn19653(m, k, e)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto e
eh:
	m.StepsLeft = b - 1
	Fn19634(m, e, b0, l4)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto ei
eU:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	jA = Fn17194(m, g+76)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19639(m, g+140)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if cj != aC {
		goto eV
	}
	aD = cj
eW:
	if aD != 0 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if ck != 0 {
		goto eZ
	}
e0:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 0
	m.StepsLeft = b - 1
	jN = Fn17194(m, b0)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, e)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto e
eR:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	iX = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+80)) = uint16(iX)
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 23198628
	if P <= 0 {
		goto e1
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if fK == 0 {
		goto e2
	}
	gs = base.I64_extend_i32_u(fK)
	if fL&1 != 0 {
		goto e3
	}
	cs = 1
e4:
	fM = int32(uint32(fL) >> 1)
	if fM != 0 {
		goto e5
	}
	gx = cs
e6:
	gy = gx
e7:
	ks = base.I64_rem_u_s(P, gy)
	if ks == 0 {
		goto y
	}
	gz = *(*int64)(unsafe.Add(a, uint32(e)))
	if 0 < gz {
		goto e8
	}
	fO = base.I32_wrap_i64(gz)
e9:
	switch fO + 4 {
	case 0, 2:
		goto y
	default:
	}
e8:
	ce = v + 1
fa:
	cf = g + 76
	m.StepsLeft = b - 1
	Fn20043(m, cf, d, 0, u)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jh = Fn17232(m, cf, d, u+1, v+(u^-1))
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fT = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fT < 0 {
		goto fb
	}
	cg = fT >> 5
fc:
	if ce < cg {
		goto fd
	}
fe:
	m.StepsLeft = b - 1
	Fn19637(m, e, k, g+76, O, l4)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aB == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	ku = *(*int64)(unsafe.Add(a, uint32(aB)))
	if 0 <= ku {
		goto ff
	}
	m.StepsLeft = b - 1
	Fn19653(m, k, aB)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	js = Fn17194(m, g+76)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19639(m, g+140)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto eS
ej:
	at = iL
	goto ek
el:
	b2 = bQ + -58
	goto em
en:
	au = iN
	goto eo
ep:
	b3 = b1
	goto eq
er:
	fr = at
	goto es
et:
	b5 = fr
	goto eu
ew:
	aw = av
	goto v
ex:
	u = (aw - b2) >> 1
	goto ey
ez:
	ax = iQ
	goto eA
eB:
	b7 = bQ + -58
	goto eC
eD:
	ay = iS
	goto eE
eF:
	b8 = b6
	goto eG
eH:
	fC = ax
	goto eI
eJ:
	ca = fC
	goto eK
eM:
	aA = az
	goto x
eN:
	v = (aA - b7) >> 1
	goto eO
eP:
	fI = fH
	goto eQ
y:
	m.StepsLeft = b - 1
	fP = Fn17080(m, 96)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if fP == 0 {
		goto fg
	}
	i0 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(i0)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 23198628
	fQ = g + 12
	m.StepsLeft = b - 1
	i1 = Fn19633(m, fP, fk, fQ, l4)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19638(m, g+140, i1)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn17194(m, fQ)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
fh:
	A = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if A == 0 {
		goto eU
	}
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	if 0 <= aG {
		goto fi
	}
	switch base.I32_wrap_i64(aG) + 4 {
	case 0:
		goto fj
	default:
	case 2:
		goto fk
	}
f:
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i7
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(i8)
	fR = g + 76
	m.StepsLeft = b - 1
	i9 = Fn17232(m, fR, d, 0, u)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	cc = v + 1
	jb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if fS < 0 {
		goto fl
	}
	cd = fS >> 5
fm:
	if cc < cd {
		goto fn
	}
fo:
	je = *(*int32)(unsafe.Add(a, uint32(g)+140))
	m.StepsLeft = b - 1
	Fn19637(m, je, k, g+76, O, l4)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	ce = cc
	goto fa
e1:
	fO = fH
	goto e9
e2:
	gy = 0
	goto e7
e3:
	cs = gs
	goto e4
e5:
	cb = fM
	ct = gs
	gt = cs
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = ct * ct
	if cb&1 != 0 {
		goto fq
	}
	gv = 1
fr:
	gw = gv * gt
	fN = int32(uint32(cb)>>1) & 32767
	if fN != 0 {
		cb = fN
		ct = gu
		gt = gw
		goto fp
	}
	gx = gw
	goto e6
fq:
	gv = gu
	goto fr
fg:
	m.StepsLeft = b - 1
	Fn19638(m, g+140, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto fh
fi:
	*(*int64)(unsafe.Add(a, uint32(A))) = aG
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+120)))
	if i6 != 0 {
		goto f
	}
	kt = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = kt + 1
	goto f
fj:
	*(*int64)(unsafe.Add(a, uint32(A))) = aG
	*(*int64)(unsafe.Add(a, uint32(e))) = -2
	goto f
fk:
	*(*int64)(unsafe.Add(a, uint32(A))) = -3
	goto f
fl:
	cd = jb
	goto fm
fn:
	m.StepsLeft = b - 1
	jc = Fn17232(m, fR, d, cc, cd+(v^-1))
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto fo
fb:
	cg = jj
	goto fc
fd:
	m.StepsLeft = b - 1
	jk = Fn17232(m, cf, d, ce, cg+(v^-1))
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto fe
ff:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fU == jn {
		goto fs
	}
	jq = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = jq
ft:
	if ch != 0 {
		goto fu
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fY
	goto i
fs:
	fV = fU + 10
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fV
	jo = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	fW = Fn17081(m, jo, fV<<2)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fW
	ch = fW
	goto ft
fu:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ch+fX<<2))) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fX + 1
	goto i
eT:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fZ == jv {
		goto fv
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = jy
fw:
	if ci != 0 {
		goto fx
	}
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f3
	goto e
fv:
	f0 = fZ + 10
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f0
	jw = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	f1 = Fn17081(m, jw, f0<<2)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f1
	ci = f1
	goto fw
fx:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ci+f2<<2))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f2 + 1
	goto e
eV:
	if aC != 0 {
		goto fy
	}
	f4 = cj
fz:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 0
	aD = f4
	goto eW
fy:
	jD = *(*int32)(unsafe.Add(a, uint32(aC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	m.StepsLeft = b - 1
	m.T0[jE].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	jG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	f4 = jG
	goto fz
eX:
	jH = *(*int32)(unsafe.Add(a, uint32(aD)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	m.StepsLeft = b - 1
	m.T0[jI].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto eY
eZ:
	jK = *(*int32)(unsafe.Add(a, uint32(ck)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	m.StepsLeft = b - 1
	m.T0[jL].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto e0
ed:
	f8 = f6
	goto ee
s:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+120)))
	gc = ga - 1
	if gc != 0 {
		ga = gc
		cm = cm + 4
		aH = gA + base.I64_extend_i32_u(base.B2i32(jT == 0))
		goto dC
	}
	goto r
dD:
	m.StepsLeft = b - 1
	Fn19635(m, gb, aH, l4)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gA = aH
	goto s
cS:
	j6 = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(j6)
	goto cV
cT:
	gg = gf&31 | aF<<5
	goto cU
z:
	if aE == 0 {
		goto fA
	}
fB:
	m.StepsLeft = b - 1
	ki = Fn17194(m, n)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	gr = aE + 1
	kk = *(*int32)(unsafe.Add(a, uint32(l2)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+12))
	m.StepsLeft = b - 1
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if gr < km {
		aE = gr
		goto cR
	}
	goto h
cW:
	cp = co + 4
	B = gh
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(B)+8)))
	if gi&1 != 0 {
		goto fD
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	if gj&1 != 0 {
		goto j
	}
	ka = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gk = base.I32_extend16_s(gi)
	if gk < 0 {
		goto fE
	}
	cq = gk >> 5
fF:
	kb = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = base.I32_extend16_s(gj)
	if cr < 0 {
		goto fG
	}
	gl = cr >> 5
fH:
	if cq != gl {
		goto j
	}
	gm = B + 4
	kc = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if cr&2 != 0 {
		goto fI
	}
	gn = kc
fJ:
	kd = *(*int32)(unsafe.Add(a, uint32(gm)+16))
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(gm)+4)))
	if ke&2 != 0 {
		goto fK
	}
	gp = kd
fL:
	m.StepsLeft = b - 1
	kf = Fn24543(m, gp, gn, cq<<1)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto z
	}
j:
	gq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if gq != 0 {
		cp = cp + 4
		B = gq
		goto fC
	}
	goto cX
fD:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if j9&1 == 0 {
		goto j
	}
	goto z
fE:
	cq = ka
	goto fF
fG:
	gl = kb
	goto fH
fI:
	gn = i + 22
	goto fJ
fK:
	gp = B + 10
	goto fL
fA:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = B
	goto fB
}
func Fn20964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c6, f, a9, ba, bb, S, aj, bc, q, r, c7, c8, c9, bd, be, bf int32
	var bg, T, da, db, bh, ak, bi, dc, dd, al, bj, bk, p, n, g, bl int32
	var de, df, dg, dh, di, dj, dk, bm, dl, h, bn, bo, bp, bq, o, br int32
	var G, dm, dn, U, do, am, bs, an, ao, ap, V, bt, aq, ar, as, bu int32
	var at, au, av, W, bv, aw, ax, dp, A, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, X, bw, bx, by, dz, bz, Y, ay, dA, az, bA, bB, dB, bC int32
	var dC, aA, bD, dD, H, bE, bF, dE, bG, bH, aB, bI, dF, dG, dH, dI int32
	var bJ, dJ, aC, bK, aD, aE, aF, Z, bL, aG, aH, dK, dL, bM, bN, aI int32
	var dM, dN, u, bO, bP, bQ, dO, dP, dQ, dR, s, v, B, dS, dT, dU int32
	var bR, dV, dW, dX, dY, bS, dZ, C, d0, d1, d2, bT, d3, d4, d5, d6 int32
	var bU, d7, D, d8, d9, ea, bV, eb, ec, ed, ee, bW, ef, eg, aJ, eh int32
	var bX, ei, ej, bY, ek, el, em, aK, aL, en, eo, ep, eq, er, es, aa int32
	var ab, bZ, aM, et, eu, b0, ev, ew, ex, b1, aN, ey, ez, eA, eB, b2 int32
	var I, J, w, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, b3 int32
	var E, eO, ac, eP, eQ, x, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, aO, aP, ad, e3, e4, e5, e6, e7, e8, e9, fa, b4, aQ, fb int32
	var b5, fc, b6, b7, fd, fe, b8, ff, fg, aR, aS, fh, fi, fj, fk, fl int32
	var fm, b9, ca, fn, fo, k, fp, cb, fq, fr, fs, ft, fu, fv, fw, aT int32
	var fx, cc, fy, e, j, fz, fA, cd, fB, fC, fD, fE, fF, fG, fH, ce int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, cf, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, i int32
	var cg, ch, gZ, ci, cj, g0, g1, g2, g3, aU, K, ae, ck, g4, g5, g6 int32
	var cl, g7, g8, g9, cm, ha, hb, hc, hd, aV, L, af, cn, he, hf, hg int32
	var co, hh, hi, hj, cp, hk, hl, hm, hn, N, O, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, cq, aW, cr, aX, hz, cs, ct, hA, hB, cu int32
	var P, hC, hD, aY, aZ, ag, hE, cv, hF, hG, hH, a0, hI, hJ, hK, a1 int32
	var a2, hL, hM, Q, y, hN, cw, a3, hO, a4, hP, hQ, cx, ah, F, cy int32
	var a5, hR, cz, cA, hS, hT, cB, hU, cC, cD, cE, cF, d, c, hV, hW int32
	var cG, cH, hX, a6, a7, hY, a8, cI, t, cJ, cK, cL, z, cM, hZ, h0 int32
	var h1, cN, h2, cO, h3, h4, ai, h5, R, h6, h7, h8, cP, cQ, cR, h9 int32
	var cS, cT, ia, ib, ic, id, ie, ig, ih, cU, cV, cW, cX, ii, cY, cZ int32
	var ij, ik, il int32
	var c0, c1, c2, c3, c4, c5 int64
	var l float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c8, da, dA, el, fd, ff, fv, fB, fF, fI, fK, fO, fS, fW, f0, f4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f8, gc, gg, gk, gp, gt, gx, gB, gF, gJ, gN, gR, gV, gX, g0, g2
	_, _, _, _ = hA, hS, ia, ig
	c6 = m.G0
	f = c6 - 320
	m.G0 = f
	a9 = 612
	if 5 < uint32(l3) {
		goto y
	}
	ba = 620
z:
	if l3 == 4 {
		goto A
	}
	bb = ba
B:
	if l3 < 4 {
		goto C
	}
	S = bb
D:
	aj = l0 + 528
	bc = l0 + 324
	q = l2
	r = l6
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if c7 == 0 {
		goto E
	}
F:
	dd = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < dd {
		goto e
	}
	al = q & 65535
	if uint32(al) <= 127 {
		goto G
	}
	p = 38
H:
	if p == 38 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	bl = p << 2
	if uint32(p) <= 34 {
		goto J
	}
	h = 0
K:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if bn != 0 {
		goto L
	}
	bq = bc
M:
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	if o == 0 {
		goto N
	}
	switch p {
	case 0:
		goto O
	case 1, 18:
		goto P
	case 2, 26:
		goto Q
	default:
	case 4:
		goto R
	case 8:
		goto S
	case 9:
		goto T
	case 14:
		goto U
	case 15:
		goto V
	case 17, 23, 24, 29, 31, 32, 33:
		goto W
	case 19:
		goto X
	case 25:
		goto Y
	case 27:
		goto Z
	case 28:
		goto aa
	case 30:
		goto ab
	case 35:
		goto ac
	case 36:
		goto ad
	case 37:
		goto ae
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, l3, 10)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	cC = 0
	if g < cC {
		goto af
	}
	cD = g >> 5
ag:
	d = cC
	c = cD
b:
	if l5 != 0 {
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if hV == 0 {
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cG < 0 {
		goto ah
	}
	cH = cG >> 5
ai:
	if cH <= c {
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a6 < 0 {
		goto aj
	}
	a7 = a6 >> 5
ak:
	if uint32(a7) <= uint32(c) {
		z = 65535
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a6&2 != 0 {
		goto al
	}
	a8 = hY
am:
	cI = a8 + c<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if t&63488 != 55296 {
		z = t
		goto g
	}
	if t&1024 == 0 {
		goto an
	}
	if c <= 0 {
		z = t
		goto g
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cI-2))))
	if cL&64512 != 55296 {
		z = t
		goto g
	}
	z = t + cL<<10 - 56613888
g:
	cM = z
ao:
	m.StepsLeft = b - 1
	hZ = Fn24738(m, cM, 2)
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto f
	}
	switch l4 - 258 {
	case 0:
		goto l
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	}
f:
	cU = r & 65535
	if uint32(cU) <= 127 {
		goto ar
	}
	cX = 38
as:
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cY < 0 {
		goto at
	}
	cZ = cY >> 5
au:
	ij = *(*int32)(unsafe.Add(a, uint32(l7)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	m.StepsLeft = b - 1
	m.T0[ik].(func(*base.Module, int32, int32, int32, int32))(m, l7, cX, c, cZ)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
e:
	m.G0 = f + 320
	m.StepsLeft = b
	return
y:
	ba = a9
	goto z
A:
	bb = a9
	goto B
C:
	S = 604
	goto D
av:
	cE = 0
	if g < cE {
		goto aw
	}
	cF = g >> 5
ax:
	d = cE
	c = cF
	goto b
ay:
	a5 = 0
	hR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cz = base.I32_extend16_s(cy)
	if cz < a5 {
		goto az
	}
	cA = cz >> 5
aA:
	m.StepsLeft = b - 1
	hS = Fn17232(m, l1, F, a5, cA)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if g < 0 {
		goto aB
	}
	cB = g >> 5
aC:
	d = a5
	c = cB
	goto b
E:
	m.StepsLeft = b - 1
	c8 = Fn18428(m, 57649376, 55466568)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	if bd == 0 {
		goto aD
	}
	bf = bd
aE:
	bg = *(*int32)(unsafe.Add(a, _consts[41]))
	if bg == 32 {
		goto aF
	}
	bh = bf
	ak = bg
aG:
	*(*int32)(unsafe.Add(a, _consts[41])) = ak + 1
	bi = bh + ak<<2
	*(*int32)(unsafe.Add(a, uint32(bi+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = 13201
aH:
	dc = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(dc)
	goto F
a:
	m.StepsLeft = b
	return
aD:
	be = 74432924
	*(*int32)(unsafe.Add(a, _consts[40])) = be
	bf = be
	goto aE
aF:
	m.StepsLeft = b - 1
	T = Fn24570(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto aH
	}
	da = 74432916
	db = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(T))) = db
	*(*int32)(unsafe.Add(a, _consts[40])) = T
	bh = T
	ak = 0
	goto aG
G:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[42]))))
	if bj == 255 {
		goto aI
	}
	bk = bj
aJ:
	p = base.I32_extend8_s(bk)
	goto H
aI:
	bk = 38
	goto aJ
I:
	if al == 108 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 3
	goto e
J:
	if p != 34 {
		goto aK
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l8)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+216))
	m.StepsLeft = b - 1
	dj = m.T0[di].(func(*base.Module, int32, int32) int32)(m, l8, l9)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bm = dj
aL:
	dl = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < dl {
		goto e
	}
	h = bm
	goto K
aK:
	de = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[43])))
	m.StepsLeft = b - 1
	df = Fn20786(m, l8, de, l9)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bm = df
	goto aL
L:
	bo = *(*int32)(unsafe.Add(a, uint32(bl+bn)))
	if bo != 0 {
		goto aM
	}
	bp = bc
aN:
	bq = bp
	goto M
aM:
	bp = bo + 16
	goto aN
N:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 5
	goto e
ad:
	m.StepsLeft = b - 1
	P = Fn20948(m, aj, l9)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < hD {
		goto av
	}
	aY = 66
	aZ = 97
	if P == 0 {
		q = aZ
		r = aY
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn20786(m, l8, 11, l9)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	cv = 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+752)))
	if hF != 0 {
		goto aO
	}
	a0 = cv
aP:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+753)))
	if hI != 0 {
		goto aQ
	}
	a1 = cv
aR:
	a2 = 0
	if base.B2i32(a1 == a2)|(a0^1|base.B2i32(ag != a2)) == a2 {
		goto aS
	}
	if base.B2i32(ag == 12)&a0&a1 == 0 {
		goto m
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if hM != 0 {
		y = 1
		goto n
	}
m:
	Q = *(*int32)(unsafe.Add(a, uint32(P+ag<<2+4)))
	if 11 < uint32(Q) {
		y = Q
		goto n
	}
	if int32(1)<<(uint(Q)%32)&3073 != 0 {
		a4 = Q
		goto o
	}
	y = Q
n:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	cw = *(*int32)(unsafe.Add(a, uint32(hN+S)))
	if cw == 0 {
		a4 = y
		goto o
	}
	a3 = cw + y<<6
	if 1 < uint32(y) {
		ah = y
		F = a3
		goto h
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+4)))
	if hO&1 != 0 {
		goto i
	}
	ah = y
	F = a3
h:
	if ah&-2 == 10 {
		q = aZ
		r = aY
		goto d
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if cy&1 != 0 {
		q = aZ
		r = aY
		goto d
	}
	goto ay
ac:
	N = 98
	O = 97
	m.StepsLeft = b - 1
	ho = Fn20786(m, l8, 11, l9)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 12 {
		q = O
		r = N
		goto d
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+752)))
	if hq != 0 {
		goto aT
	}
aU:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+753)))
	if ht != 0 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	hw = Fn20786(m, l8, 9, l9)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	cq = *(*int32)(unsafe.Add(a, uint32(hy+S)))
	if cq == 0 {
		q = O
		r = N
		goto d
	}
	aW = cq + hw<<6
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	if cr&1 != 0 {
		q = O
		r = N
		goto d
	}
	aX = 0
	hz = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	cs = base.I32_extend16_s(cr)
	if cs < aX {
		goto aX
	}
	ct = cs >> 5
aY:
	m.StepsLeft = b - 1
	hA = Fn17232(m, l1, aW, aX, ct)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if g < 0 {
		goto aZ
	}
	cu = g >> 5
a0:
	d = aX
	c = cu
	goto b
aa:
	aV = 0
	if g < aV {
		goto a1
	}
	L = g >> 5
a2:
	af = base.I32_div_s(h, int32(3))
	if 5 <= l3 {
		goto a3
	}
	switch l3 - 3 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, af+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	d = aV
	c = L
	goto b
Z:
	aU = 0
	if g < aU {
		goto a6
	}
	K = g >> 5
a7:
	ae = base.I32_div_s(h, int32(3))
	if 5 <= l3 {
		goto a8
	}
	switch l3 - 3 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, ae+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	d = aU
	c = K
	goto b
W:
	b9 = f - -64
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	if b9 == ca {
		goto bb
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b9
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 128
bc:
	k = *(*int32)(unsafe.Add(a, uint32(l8)+244))
	m.StepsLeft = b - 1
	l = Fn20782(m, l8, l9)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cb = 57649444
	fq = *(*int32)(unsafe.Add(a, _consts[44]))
	if fq != 0 {
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, _consts[44]))
	if fr != 0 {
		goto j
	}
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if fs == 0 {
		goto bd
	}
be:
	fu = *(*int32)(unsafe.Add(a, _consts[44]))
	if fu != 0 {
		goto j
	}
	fv = 57644176
	fw = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = cb
	*(*int32)(unsafe.Add(a, _consts[47])) = fw
	*(*int32)(unsafe.Add(a, _consts[44])) = cb
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if aT != 0 {
		e = aT
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < fx {
		e = aT
		goto p
	}
	m.StepsLeft = b - 1
	cc = Fn20480(m, aj, l9)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = cc
	e = cc
p:
	j = 0
	fz = *(*int32)(unsafe.Add(a, uint32(l9)))
	if j < fz {
		i = j
		goto c
	}
	switch p - 17 {
	case 0:
		goto bf
	default:
	case 6:
		goto bg
	case 7:
		goto bh
	case 12:
		goto bi
	case 14:
		goto bj
	case 15:
		goto bk
	case 16:
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aR = 0
	if g < aR {
		goto bm
	}
	aS = g >> 5
bn:
	if h == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, l3, 10)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	d = aR
	c = aS
	goto b
ae:
	e9 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 23198628
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	b4 = f - -64
	m.StepsLeft = b - 1
	aQ = Fn20888(m, fa, b4)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b5 = 0
	fc = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if b6 < b5 {
		goto bp
	}
	b7 = b6 >> 5
bq:
	m.StepsLeft = b - 1
	fd = Fn17232(m, l1, aQ, b5, b7)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if g < 0 {
		goto br
	}
	b8 = g >> 5
bs:
	m.StepsLeft = b - 1
	ff = Fn17194(m, b4)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	d = 0
	c = b8
	goto b
U:
	aO = 0
	if g < aO {
		goto bt
	}
	aP = g >> 5
bu:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if l3 <= 4 {
		goto bv
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)+148))
	e7 = *(*int32)(unsafe.Add(a, uint32(ad)+152))
	m.StepsLeft = b - 1
	Fn20968(m, l1, h, e6, e7)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	d = aO
	c = aP
	goto b
Y:
	b3 = 0
	if g < b3 {
		goto bw
	}
	E = g >> 5
bx:
	if l3 <= 2 {
		goto by
	}
	m.StepsLeft = b - 1
	ac = Fn20786(m, l8, 7, l9)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < eQ {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	switch l3 - 4 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+116))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+120))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ac, e0, e1)
	a = m.M
	b = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	d = 5
	c = E
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	switch l3 - 4 {
	case 0:
		goto bC
	case 1:
		goto bD
	case 2:
		goto bE
	default:
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)+84))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	Fn20968(m, l1, I, eL, eM)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	d = 4
	c = J
	goto b
T:
	if g < 0 {
		goto bF
	}
	b2 = g >> 5
bG:
	I = h
	J = b2
	goto q
X:
	b1 = 0
	if g < b1 {
		goto bH
	}
	aN = g >> 5
bI:
	if l3 <= 2 {
		goto bJ
	}
	m.StepsLeft = b - 1
	ez = Fn20786(m, l8, 7, l9)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l9)))
	if eB <= 0 {
		I = ez
		J = aN
		goto q
	}
	goto e
S:
	aa = 0
	if g < aa {
		goto bK
	}
	ab = g >> 5
bL:
	bZ = 3
	if bZ <= l3 {
		goto bM
	}
	aM = l3
bN:
	switch l3 - 1 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, aM, 10)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if l3 < 4 {
		d = aa
		c = ab
		goto b
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, 0, l3-3, 10)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = aa
	c = ab
	goto b
R:
	aK = 0
	if g < aK {
		goto bQ
	}
	aL = g >> 5
bR:
	if h == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, l3, 10)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	d = aK
	c = aL
	goto b
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(l8)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	m.StepsLeft = b - 1
	bJ = m.T0[dI].(func(*base.Module, int32) int32)(m, l8)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if base.B2i32(aC == 0)|base.B2i32(aC != bK) != 0 {
		aG = aC
		aH = bK
		goto r
	}
	aD = bJ + 1
	aE = 8416222
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if Z == 0 {
		aG = Z
		aH = aF
		goto r
	}
	bL = 1
	if Z == aF {
		aD = aD + bL
		aE = aE + bL
		goto bT
	}
	aG = Z
	aH = aF
r:
	if aG-aH == 0 {
		goto bU
	}
	u = h
bV:
	bO = 0
	bP = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)+268))
	if dO == bO {
		s = bP
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bQ)+272))
	if dP < 7 {
		s = bP
		goto s
	}
	m.StepsLeft = b - 1
	dQ = Fn20786(m, l8, 22, l9)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	s = base.B2i32(dQ == 0)
s:
	if g < bO {
		goto bW
	}
	v = g >> 5
bX:
	switch l3 - 3 {
	case 0:
		goto bY
	case 1:
		goto bZ
	case 2:
		goto b0
	default:
	}
	eg = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 23198628
	aJ = f - -64
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, aJ, u+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bX = 0
	if s != 0 {
		goto b1
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+268))
	bY = ej + 384
b2:
	m.StepsLeft = b - 1
	Fn20969(m, l1, bX, aJ, 1, bY, l9)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	el = Fn17194(m, aJ)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	d = bX
	c = v
	goto b
k:
	ay = l0 + 400
	dA = 57649376
	az = int32(*(*int16)(unsafe.Add(a, uint32(ay)+4)))
	bA = int32(*(*uint16)(unsafe.Add(a, _consts[49])))
	if bA&1 != 0 {
		goto b3
	}
	bB = 0
	dB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az < bB {
		goto b4
	}
	bC = az >> 5
b5:
	dC = *(*int32)(unsafe.Add(a, _consts[50]))
	aA = base.I32_extend16_s(bA)
	if aA&2 != 0 {
		goto b6
	}
	bD = dC
b7:
	dD = *(*int32)(unsafe.Add(a, _consts[51]))
	if aA < 0 {
		goto b8
	}
	H = aA >> 5
b9:
	bE = 0
	if bE < H {
		goto ca
	}
	bF = bE
cb:
	m.StepsLeft = b - 1
	dE = Fn17208(m, ay, bB, bC, bD, H>>31&H, bF)
	a = m.M
	b = m.StepsLeft
	bG = dE
cc:
	if bG != 0 {
		goto cd
	}
	bH = h - 5000
ce:
	if uint32(h-5001) < 999 {
		goto cf
	}
	aB = h
cg:
	if l3 == 2 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, aB, l3, 10)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	d = 0
	c = Y
	goto b
P:
	if g < 0 {
		goto ci
	}
	bz = g >> 5
cj:
	Y = bz
	goto k
ab:
	if g < 0 {
		goto ck
	}
	X = g >> 5
cl:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+276))
	if bx == 0 {
		Y = X
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(bw)+280))
	if by < h {
		Y = X
		goto k
	}
	m.StepsLeft = b - 1
	Fn20968(m, l1, h-1, bx, by)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	d = 0
	c = X
	goto b
O:
	br = 0
	if g < br {
		goto cm
	}
	G = g >> 5
cn:
	dm = *(*int32)(unsafe.Add(a, uint32(l8)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+92))
	m.StepsLeft = b - 1
	U = m.T0[dn].(func(*base.Module, int32) int32)(m, l8)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(am == 0)|base.B2i32(am != bs) != 0 {
		aq = am
		ar = bs
		goto t
	}
	an = U + 1
	ao = 8681891
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if V == 0 {
		aq = V
		ar = ap
		goto t
	}
	bt = 1
	if V == ap {
		an = an + bt
		ao = ao + bt
		goto co
	}
	aq = V
	ar = ap
t:
	if aq-ar != 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, 1, 9)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	d = br
	c = G
	goto b
cm:
	G = n
	goto cn
cr:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	switch l3 - 4 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	Fn20968(m, l1, h, dw, dx)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	d = 8
	c = G
	goto b
cp:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(as == 0)|base.B2i32(as != bu) != 0 {
		aw = as
		ax = bu
		goto u
	}
	at = U + 1
	au = 8634652
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if W == 0 {
		aw = W
		ax = av
		goto u
	}
	bv = 1
	if W == av {
		at = at + bv
		au = au + bv
		goto cu
	}
	aw = W
	ax = av
u:
	if aw-ax != 0 {
		goto cr
	}
	goto cq
cs:
	dt = *(*int32)(unsafe.Add(a, uint32(A)+12))
	du = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	Fn20968(m, l1, h, dt, du)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = 7
	c = G
	goto b
ct:
	dq = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	Fn20968(m, l1, h, dq, dr)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = 9
	c = G
	goto b
ck:
	X = n
	goto cl
ci:
	bz = n
	goto cj
b3:
	bG = (az ^ -1) & 1
	goto cc
b4:
	bC = dB
	goto b5
b6:
	bD = 57649382
	goto b7
b8:
	H = dD
	goto b9
ca:
	bF = H
	goto cb
cd:
	bH = h
	goto ce
cf:
	aB = bH
	goto cg
ch:
	bI = 2
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, aB, bI, bI)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	d = 0
	c = Y
	goto b
bU:
	m.StepsLeft = b - 1
	dK = Fn20786(m, l8, 1, l9)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c0 = 12
	c1 = base.I64_rem_s(base.I64_extend_i32_s(dK)*c0+17, int64(19))
	if c1 < 0 {
		goto cv
	}
	c2 = c0
cw:
	if c2 <= c1 {
		goto cx
	}
	bM = h
cy:
	if h == 6 {
		goto cz
	}
	bN = h
cA:
	if 2 < l3 {
		goto cB
	}
	aI = h
cC:
	m.StepsLeft = b - 1
	dM = Fn20786(m, l8, 1, l9)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	c3 = 12
	c4 = base.I64_rem_s(base.I64_extend_i32_s(dM)*c3+17, int64(19))
	if c4 < 0 {
		goto cD
	}
	c5 = c3
cE:
	u = aI - base.B2i32(base.B2i32(c5 <= c4) == 0)&base.B2i32(5 < aI)&base.B2i32(l3 < 3)
	goto bV
cv:
	c2 = -7
	goto cw
cx:
	bM = 13
	goto cy
cz:
	bN = bM
	goto cA
cB:
	aI = bN
	goto cC
cD:
	c5 = -7
	goto cE
bW:
	v = n
	goto bX
bY:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if p == 2 {
		goto cF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if s != 0 {
		goto cG
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)+268))
	bW = ee + 256
cH:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, ec, ed, bW, l9)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	d = 2
	c = v
	goto b
bZ:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if p == 2 {
		goto cI
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if s != 0 {
		goto cJ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+268))
	bU = d6 + 192
cK:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, d4, d5, bU, l9)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d = 2
	c = v
	goto b
b0:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if p == 2 {
		goto cL
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)+68))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if s != 0 {
		goto cM
	}
	dY = *(*int32)(unsafe.Add(a, uint32(B)+268))
	bS = dY + 320
cN:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, dW, dX, bS, l9)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d = 3
	c = v
	goto b
cL:
	dS = *(*int32)(unsafe.Add(a, uint32(B)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if s != 0 {
		goto cO
	}
	dU = *(*int32)(unsafe.Add(a, uint32(B)+268))
	bR = dU + 128
cP:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, dS, dT, bR, l9)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = 3
	c = v
	goto b
cO:
	bR = 0
	goto cP
cM:
	bS = 0
	goto cN
cI:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if s != 0 {
		goto cQ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(C)+268))
	bT = d2
cR:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, d0, d1, bT, l9)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d = 1
	c = v
	goto b
cQ:
	bT = 0
	goto cR
cJ:
	bU = 0
	goto cK
cF:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if s != 0 {
		goto cS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(D)+268))
	bV = ea - -64
cT:
	m.StepsLeft = b - 1
	Fn20969(m, l1, u, d8, d9, bV, l9)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	d = 1
	c = v
	goto b
cS:
	bV = 0
	goto cT
cG:
	bW = 0
	goto cH
b1:
	bY = 0
	goto b2
bQ:
	aL = n
	goto bR
bS:
	en = *(*int32)(unsafe.Add(a, uint32(l8)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+64))
	m.StepsLeft = b - 1
	ep = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, l8, 11)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, ep+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = aK
	c = aL
	goto b
bK:
	ab = n
	goto bL
bM:
	aM = bZ
	goto bN
v:
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, b0, aM, 10)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	d = aa
	c = ab
	goto b
bP:
	eu = base.I32_div_s(h, int32(10))
	b0 = eu
	goto v
bO:
	et = base.I32_div_s(h, int32(100))
	b0 = et
	goto v
bH:
	aN = n
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, l3, 10)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	d = b1
	c = aN
	goto b
bF:
	b2 = n
	goto bG
bE:
	eI = *(*int32)(unsafe.Add(a, uint32(w)+92))
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+96))
	m.StepsLeft = b - 1
	Fn20968(m, l1, I, eI, eJ)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	d = 4
	c = J
	goto b
bC:
	eF = *(*int32)(unsafe.Add(a, uint32(w)+76))
	eG = *(*int32)(unsafe.Add(a, uint32(w)+80))
	m.StepsLeft = b - 1
	Fn20968(m, l1, I, eF, eG)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	d = 4
	c = J
	goto b
bD:
	eC = *(*int32)(unsafe.Add(a, uint32(w)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.StepsLeft = b - 1
	Fn20968(m, l1, I, eC, eD)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	d = 6
	c = J
	goto b
bw:
	E = n
	goto bx
by:
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, h, 1, 10)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	d = b3
	c = E
	goto b
bB:
	eX = *(*int32)(unsafe.Add(a, uint32(x)+124))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+128))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ac, eX, eY)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	d = 5
	c = E
	goto b
bz:
	eU = *(*int32)(unsafe.Add(a, uint32(x)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ac, eU, eV)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	d = 5
	c = E
	goto b
bA:
	eR = *(*int32)(unsafe.Add(a, uint32(x)+132))
	eS = *(*int32)(unsafe.Add(a, uint32(x)+136))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ac, eR, eS)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	d = 6
	c = E
	goto b
bt:
	aP = n
	goto bu
bv:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+140))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	m.StepsLeft = b - 1
	Fn20968(m, l1, h, e3, e4)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	d = aO
	c = aP
	goto b
bp:
	b7 = fc
	goto bq
br:
	b8 = n
	goto bs
bm:
	aS = n
	goto bn
bo:
	fh = *(*int32)(unsafe.Add(a, uint32(l8)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+80))
	m.StepsLeft = b - 1
	fj = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, l8, 10)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20967(m, l0, o, l1, fj+1, l3, 10)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	d = aR
	c = aS
	goto b
bb:
	fn = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fn)
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	ft = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(ft)
	goto be
c:
	if g < 0 {
		goto cU
	}
	cg = g >> 5
cV:
	ch = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ci < ch {
		goto cW
	}
	cj = ci >> 5
cX:
	m.StepsLeft = b - 1
	g0 = Fn17232(m, l1, f, ch, cj)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	d = i
	c = cg
	goto b
w:
	i = 12
	goto c
cY:
	m.StepsLeft = b - 1
	gX = m.T0[cd].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 3, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto w
bl:
	switch l3 - 1 {
	case 0:
		goto cZ
	case 1:
		goto c0
	case 2:
		goto c1
	case 3:
		goto c2
	case 4:
		goto c3
	default:
		i = j
		goto c
	}
bk:
	switch l3 - 1 {
	case 0:
		goto c4
	case 1:
		goto c5
	case 2:
		goto c6
	case 3:
		goto c7
	case 4:
		goto c8
	default:
		i = j
		goto c
	}
bj:
	switch l3 - 1 {
	case 0:
		goto c9
	default:
		i = j
		goto c
	case 3:
		goto da
	}
bi:
	switch l3 - 1 {
	case 0:
		goto db
	case 1:
		goto dc
	case 2:
		goto dd
	case 3:
		goto de
	default:
		i = j
		goto c
	}
bh:
	switch l3 - 1 {
	case 0:
		goto df
	default:
		i = j
		goto c
	case 3:
		goto dg
	}
bg:
	if l3 <= 3 {
		goto dh
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = *(*int32)(unsafe.Add(a, uint32(fH)+32))
	if l3 == 5 {
		goto di
	}
	m.StepsLeft = b - 1
	fK = m.T0[ce].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 5, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	i = j
	goto c
bf:
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(fA)+32))
	if 3 < l3 {
		goto cY
	}
	m.StepsLeft = b - 1
	fB = m.T0[cd].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 4, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	i = 13
	goto c
dh:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+32))
	m.StepsLeft = b - 1
	fF = m.T0[fE].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 12, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	i = j
	goto c
di:
	m.StepsLeft = b - 1
	fI = m.T0[ce].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 15, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i = j
	goto c
dg:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+32))
	m.StepsLeft = b - 1
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 1, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto w
df:
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+32))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 2, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	i = 13
	goto c
de:
	cf = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(e)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+32))
	m.StepsLeft = b - 1
	f8 = m.T0[f7].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, cf, k, l, f, cf)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	i = 10
	goto c
dd:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+32))
	m.StepsLeft = b - 1
	f4 = m.T0[f3].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 19, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	i = j
	goto c
dc:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+32))
	m.StepsLeft = b - 1
	f0 = m.T0[fZ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 17, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	i = j
	goto c
db:
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+32))
	m.StepsLeft = b - 1
	fW = m.T0[fV].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 18, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	i = j
	goto c
da:
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+32))
	m.StepsLeft = b - 1
	gg = m.T0[gf].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 5, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	i = j
	goto c
c9:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+32))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 6, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	i = j
	goto c
c8:
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+32))
	m.StepsLeft = b - 1
	gB = m.T0[gA].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 15, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	i = j
	goto c
c7:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+32))
	m.StepsLeft = b - 1
	gx = m.T0[gw].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 11, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	i = j
	goto c
c6:
	gr = *(*int32)(unsafe.Add(a, uint32(e)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+32))
	m.StepsLeft = b - 1
	gt = m.T0[gs].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 13, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	i = j
	goto c
c5:
	gm = *(*int32)(unsafe.Add(a, uint32(e)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+32))
	m.StepsLeft = b - 1
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 9, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	i = j
	goto c
c4:
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+32))
	m.StepsLeft = b - 1
	gk = m.T0[gj].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 7, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	i = j
	goto c
c3:
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+32))
	m.StepsLeft = b - 1
	gV = m.T0[gU].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 16, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	i = j
	goto c
c2:
	gP = *(*int32)(unsafe.Add(a, uint32(e)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+32))
	m.StepsLeft = b - 1
	gR = m.T0[gQ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 12, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	i = j
	goto c
c1:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+32))
	m.StepsLeft = b - 1
	gN = m.T0[gM].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 14, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	i = j
	goto c
c0:
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+32))
	m.StepsLeft = b - 1
	gJ = m.T0[gI].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 10, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	i = j
	goto c
cZ:
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+32))
	m.StepsLeft = b - 1
	gF = m.T0[gE].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 8, k, l, f, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	i = j
	goto c
cU:
	cg = n
	goto cV
cW:
	cj = gZ
	goto cX
a6:
	K = n
	goto a7
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	g4 = *(*int32)(unsafe.Add(a, uint32(ck)+236))
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)+240))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ae, g4, g5)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	d = aU
	c = K
	goto b
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	ha = *(*int32)(unsafe.Add(a, uint32(cm)+228))
	hb = *(*int32)(unsafe.Add(a, uint32(cm)+232))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ae, ha, hb)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	d = 0
	c = K
	goto b
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	g7 = *(*int32)(unsafe.Add(a, uint32(cl)+220))
	g8 = *(*int32)(unsafe.Add(a, uint32(cl)+224))
	m.StepsLeft = b - 1
	Fn20968(m, l1, ae, g7, g8)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	d = 0
	c = K
	goto b
a1:
	L = n
	goto a2
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	he = *(*int32)(unsafe.Add(a, uint32(cn)+260))
	hf = *(*int32)(unsafe.Add(a, uint32(cn)+264))
	m.StepsLeft = b - 1
	Fn20968(m, l1, af, he, hf)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	d = aV
	c = L
	goto b
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	hk = *(*int32)(unsafe.Add(a, uint32(cp)+252))
	hl = *(*int32)(unsafe.Add(a, uint32(cp)+256))
	m.StepsLeft = b - 1
	Fn20968(m, l1, af, hk, hl)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	d = 0
	c = L
	goto b
a5:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	hh = *(*int32)(unsafe.Add(a, uint32(co)+244))
	hi = *(*int32)(unsafe.Add(a, uint32(co)+248))
	m.StepsLeft = b - 1
	Fn20968(m, l1, af, hh, hi)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	d = 0
	c = L
	goto b
aT:
	m.StepsLeft = b - 1
	hr = Fn20786(m, l8, 12, l9)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr != 0 {
		q = O
		r = N
		goto d
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	hu = Fn20786(m, l8, 13, l9)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		q = O
		r = N
		goto d
	}
	goto aW
aX:
	ct = hz
	goto aY
aZ:
	cu = n
	goto a0
aO:
	m.StepsLeft = b - 1
	hG = Fn20786(m, l8, 12, l9)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	a0 = base.B2i32(hG == 0)
	goto aP
aQ:
	m.StepsLeft = b - 1
	hJ = Fn20786(m, l8, 13, l9)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	a1 = base.B2i32(hJ == 0)
	goto aR
i:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+S)))
	cx = *(*int32)(unsafe.Add(a, uint32(P+ag<<2+4)))
	ah = cx
	F = hQ + cx<<6
	goto h
o:
	if 1 < uint32(a4) {
		ah = a4
		F = 0
		goto h
	}
	goto i
aS:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if hL == 0 {
		goto m
	}
	goto i
az:
	cA = hR
	goto aA
aB:
	cB = n
	goto aC
af:
	cD = n
	goto ag
aw:
	cF = n
	goto ax
ah:
	cH = hW
	goto ai
aj:
	a7 = hX
	goto ak
al:
	a8 = l1 + 6
	goto am
an:
	cJ = c + 1
	if cJ == a7 {
		z = t
		goto g
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(a8+cJ<<1))))
	if cK&64512 != 56320 {
		z = t
		goto g
	}
	cM = t<<10 + cK - 56613888
	goto ao
l:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	h3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+16))
	m.StepsLeft = b - 1
	ai = m.T0[h4].(func(*base.Module, int32) int32)(m, cO)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn17190(m, f - -64, l1, c)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19950(m, R, ai, aj, 768)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cP < 0 {
		goto dj
	}
	cQ = cP >> 5
dk:
	cR = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cS = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if cS < cR {
		goto dl
	}
	cT = cS >> 5
dm:
	m.StepsLeft = b - 1
	ia = Fn17230(m, l1, c, cQ-c, R, cR, cT)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ai != 0 {
		goto dn
	}
do:
	m.StepsLeft = b - 1
	ig = Fn17194(m, R)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto f
x:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if h2 == 0 {
		goto f
	}
	goto l
aq:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	cN = h1 + d<<1 + 577
	goto x
ap:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	cN = h0 + d<<1 + 576
	goto x
dj:
	cQ = h8
	goto dk
dl:
	cT = h9
	goto dm
dn:
	ic = *(*int32)(unsafe.Add(a, uint32(ai)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	m.StepsLeft = b - 1
	m.T0[id].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto do
ar:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[42]))))
	if cV == 255 {
		goto dp
	}
	cW = cV
dq:
	cX = base.I32_extend8_s(cW)
	goto as
dp:
	cW = 38
	goto dq
at:
	cZ = ii
	goto au
}
func Fn21084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 23198628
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
	fH = Fn17194(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 23198628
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
	jm = Fn17194(m, c+768)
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
	*(*int32)(unsafe.Add(a, uint32(W))) = 23198628
	fa = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+776))
	fb = int32(*(*int16)(unsafe.Add(a, uint32(c)+772)))
	if fb < fa {
		goto ag
	}
	fc = fb >> 5
ah:
	m.StepsLeft = b - 1
	i5 = Fn17232(m, W, c+768, fa, fc)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i7 = 125
	*(*uint16)(unsafe.Add(a, uint32(c)+704)) = uint16(i7)
	m.StepsLeft = b - 1
	B = Fn17175(m, i5, c+704, 0, 1)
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
	jh = Fn17194(m, W)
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
	i0 = Fn17194(m, c+768)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = 23198628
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
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, c4, 55467910, 4)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23198628
	m.StepsLeft = b - 1
	fR = Fn18461(m, cn, aD, c+8, l8)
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
	f2 = Fn17194(m, c+8)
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
	Fn21086(m, l6, fM, aD, bV, l8)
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
	ac = Fn19518(m, X, l8)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = 23198628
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23198628
	m.StepsLeft = b - 1
	gp = Fn18461(m, c6, d, c+8, l8)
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
	gA = Fn17194(m, c+8)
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
	ge = Fn17121(m, aW+cS)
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
	n = Fn17310(m, dd, h)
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
	gD = Fn17085(m, n, 55388564, 55467860, 0)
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
	gF = Fn17085(m, n, 55388564, 55441760, 0)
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
	gH = Fn17085(m, n, 55388564, 55426600, 0)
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
	gJ = Fn17085(m, n, 55388564, 55441808, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 23198628
	o = c + 704
	m.StepsLeft = b - 1
	gM = Fn18461(m, n, d, o, l8)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 55388472
	*(*int32)(unsafe.Add(a, uint32(f))) = 55467760
	m.StepsLeft = b - 1
	gZ = Fn17530(m, c+328, X)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g1 = Fn19602(m, c+bW, l8)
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
	dD = 55468112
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
	Fn18275(m, K+8, dE, dE)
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
	Fn21084(m, f, dG, dG, l3, l4, l5, l6, E, l8)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g8 = Fn21064(m, f)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
bL:
	m.StepsLeft = b - 1
	hi = Fn17194(m, c+704)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b
aV:
	m.StepsLeft = b - 1
	Fn21086(m, l6, c6, aD, bV, l8)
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
	Fn21087(m, l6, n, d, l8)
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
	hk = Fn17310(m, dN, h)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23198628
	m.StepsLeft = b - 1
	hp = Fn18461(m, dQ, d, c+8, l8)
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
	hA = Fn17194(m, c+8)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto b
cD:
	m.StepsLeft = b - 1
	as = Fn19518(m, X, l8)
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
	bc = Fn21029(m, dY, dY, X)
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
	Fn21087(m, l6, bd, d, l8)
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
	fj = Fn18568(m, d, l8)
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
	Fn21088(m, l0, x, 0, l3, l4, l5, l6, l8)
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
	Fn21088(m, l0, e8, 0, l3, l4, l5, l6, l8)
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
	el = Fn18557(m, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 23198628
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = 4294967295
	*(*float64)(unsafe.Add(a, uint32(i)+104)) = aC
	if base.F64_eq(aC, float64(0)) != 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	js = Fn18568(m, d, l8)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	em = Fn18558(m, bn, base.F64_sub(js, aC))
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	id = Fn18561(m, el, em)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ig = Fn18564(m, em)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
dn:
	m.G0 = bn + 96
	m.StepsLeft = b - 1
	jt = Fn18568(m, d, l8)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ij = Fn19625(m, e, au, l0+ej, i, jt, l8)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21088(m, l0, ij, i, l3, l4, l5, l6, l8)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	im = Fn17194(m, c+128)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	io = Fn18564(m, c+16)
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
	h9 = Fn18561(m, el, d)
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
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 55441796
	g = l + 16
	iv = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23198628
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
	iQ = Fn17194(m, g)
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
	iH = Fn17121(m, bx+ez)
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
	iO = Fn17121(m, bJ+eS)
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
func Fn21088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = 23198628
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
	Fn21084(m, l0, l1, l2, l3, l4, l5, l6, 0, l7)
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
	a2 = Fn17232(m, n, i, d, k-d)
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
	by = Fn17194(m, b+760)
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
	aW = Fn17232(m, W, i, d, k-d)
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
	Fn19619(m, i, k, aa, W)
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
	aH = Fn17232(m, L, i, d, k-d)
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
	v = Fn18461(m, R, l2+8, S, l7)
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
	aR = Fn17232(m, S, v, T, V)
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
	aL = Fn17232(m, L, l2+120, N, P)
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
	l = Fn19518(m, H, l7)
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
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 23198628
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b))) = 55388472
	*(*int32)(unsafe.Add(a, uint32(b))) = 55467760
	m.StepsLeft = c - 1
	ba = Fn17530(m, b+320, H)
	a = m.M
	c = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	g = Fn19602(m, b+524, l7)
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
	aq = 55468112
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
	Fn18275(m, h+8, ar, ar)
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
	Fn21084(m, b, C, C, l3, l4, l5, l6, C, l7)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bm = Fn21064(m, b)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bo = Fn17194(m, b+696)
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
func Fn24288(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, di, bm, c, bn, r, q, p, j, k, i, l, o, s, bo, dj int32
	var dk, dl, as, dm, dn, do, dp, dq, bp, dr, y, bq, br, bs, ds, dt int32
	var du, at, bt, bu, au, bv, dv, dw, dx, bw, bx, av, by, aw, bz, dy int32
	var ax, dz, dA, dB, ay, bA, bB, bC, az, aA, dC, bD, dD, z, bE, bF int32
	var bG, dE, dF, aB, bH, bI, aC, bJ, bK, dG, A, bL, bM, bN, dH, dI int32
	var dJ, aD, bO, bP, bQ, ad, dK, bR, dL, bS, dM, dN, bT, dO, bU, bV int32
	var aE, aF, dP, t, bW, bX, dQ, dR, dS, dT, dU, dV, dW, dX, bY, bZ int32
	var b0, aG, b1, aH, dY, b2, b3, dZ, b4, b5, aI, b6, aJ, b7, d0, aK int32
	var d1, d2, b8, b9, aL, ca, aM, cb, d3, aN, d4, aO, cc, cd, ce, Q int32
	var ae, d5, d6, d7, d8, d9, ea, aP, cf, cg, ch, af, B, ag, eb, ec int32
	var ed, ee, ef, eg, ci, aQ, cj, ck, cl, R, S, C, T, eh, ei, ej int32
	var ek, cm, el, D, cn, co, cp, em, en, eo, aR, cq, cr, cs, ah, ep int32
	var eq, er, es, et, ct, cu, aS, cv, aT, cw, eu, aU, ev, ew, cx, ex int32
	var ey, ez, eA, eB, aV, cy, cz, f, cA, E, F, G, H, v, I, ai int32
	var aj, eC, cB, eD, aW, eE, eF, cC, eG, eH, eI, aX, cD, cE, n, cF int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, cG, eJ, eK, eL, eM, ak, a6, eN int32
	var eO, cH, eP, eQ, cI, eR, cJ, w, U, cK, eS, cL, eT, al, eU, eV int32
	var eW, cM, eX, eY, eZ, cN, cO, cP, e0, e1, cQ, cR, cS, cT, cU, e2 int32
	var e3, e4, a7, cV, e5, e6, e7, a8, cW, cX, g, cY, V, W, am, X int32
	var J, Y, Z, an, e8, e9, cZ, fa, fb, fc, fd, a9, c0, c1, d, c2 int32
	var K, L, x, aa, N, O, P, ao, fe, c3, ff, fg, fh, c4, fi, fj int32
	var fk, c5, fl, fm, fn, ap, fo, fp, ab, fq, fr, c6, c7, fs, ft, fu int32
	var ac, fv, fw, fx, fy, c8, fz, fA, ba, bb, c9, fB, fC, fD, fE, fF int32
	var bc, da, db, h, dc, bd, be, bf, aq, bg, bh, bi, ar, dd, fG, fH int32
	var fI, fJ, fK, fL, fM, e, fN, de, df, bj, dg, bk, dh, fO, bl, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dj, dt, dA, dE, dI, dM, d9, en, eA, eH, eP, eY, e6, fc, fo, fE
	_ = fL
	u = 0
	di = m.G0
	bm = di - 1632
	m.G0 = bm
	c = bm
	bn = -1
	r = u
	q = u
	p = u
	j = u
	k = u
	i = u
	l = u
	o = u
	s = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bn - 1 {
	case 0:
		h = c
		dc = r
		bd = q
		be = p
		bf = j
		aq = k
		bg = i
		bh = l
		bi = o
		ar = s
		goto d
	case 1:
		d = c
		c2 = r
		K = q
		L = p
		x = j
		aa = k
		N = i
		O = l
		P = o
		ao = s
		goto e
	case 2:
		g = c
		cY = r
		V = q
		W = p
		am = j
		X = k
		J = i
		Y = l
		Z = o
		an = s
		goto f
	case 3:
		n = c
		cF = r
		aY = q
		aZ = p
		a0 = j
		a1 = k
		a2 = i
		a3 = l
		a4 = o
		a5 = s
		goto g
	case 4:
		f = c
		cA = r
		E = q
		F = p
		G = j
		H = k
		v = l
		I = o
		ai = s
		goto h
	case 5:
		cl = r
		R = q
		S = p
		C = o
		T = s
		goto i
	case 6:
		ch = r
		af = q
		B = p
		ag = s
		goto j
	case 7:
		ce = r
		Q = q
		ae = s
		goto k
	case 8:
		bC = r
		az = q
		aA = s
		goto l
	default:
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	dj = 57624281
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	dl = dk | 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(dl)
	as = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	dm = *(*int32)(unsafe.Add(a, _consts[57]))
	if dm != -1 {
		goto x
	}
y:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if dp == 1 {
		goto z
	}
A:
	dA = 57623760
	dB = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = c + 1424
	*(*int32)(unsafe.Add(a, _consts[59])) = ay
	bA = c + 12
	bB = 0
	if 0|base.B2i32(bA == bB) == bB {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fY = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(fY)
	m.G0 = h + 1632
	m.StepsLeft = b
	return
a:
	fN = int32(m.ExcTag)
	f3 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fN == 0 {
		goto D
	}
	m.ExcPending = 1
E:
	m.StepsLeft = b
	return
d:
	if dc == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[59])) = aq
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	fJ = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fJ)
	fK = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	fL = Fn5052(m, fK)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		e = h
		goto a
	}
	goto C
e:
	if c2 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[59])) = x
	fA = *(*int32)(unsafe.Add(a, _consts[61]))
	ba = fA
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	bb = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	m.StepsLeft = b - 1
	Fn4986(m, ba)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		e = d
		goto a
	}
	if c9 != 0 {
		ba = c9
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn4618(m, 57623292)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(bb)
	m.StepsLeft = b - 1
	Fn24289(m)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		e = d
		goto a
	}
	fE = 57623760
	fF = *(*int32)(unsafe.Add(a, _consts[59]))
	bc = d + 16
	*(*int32)(unsafe.Add(a, _consts[59])) = bc
	da = d + 12
	db = 0
	if 0|base.B2i32(da == db) == db {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if cY == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[59])) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	cZ = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1381(m)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(cZ)
	m.StepsLeft = b - 1
	Fn1439(m)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		e = g
		goto a
	}
	fc = 57623760
	fd = *(*int32)(unsafe.Add(a, _consts[59]))
	a9 = g + 192
	*(*int32)(unsafe.Add(a, _consts[59])) = a9
	c0 = g + 12
	c1 = 0
	if 0|base.B2i32(c0 == c1) == c1 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if cF == 0 {
		goto O
	}
P:
	a8 = n + 368
	*(*int32)(unsafe.Add(a, _consts[59])) = a8
	cW = n + 12
	cX = 0
	if 0|base.B2i32(cW == cX) == cX {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if cA != 0 {
		goto m
	}
	aj = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 6 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	eC = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(eC)
	cB = aj << 4
	m.StepsLeft = b - 1
	Fn4702(m, cB+57655072)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[62]))) = 0
	aj = aj + 1
	goto R
i:
	if cl == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[59])) = C
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ej == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ew = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ew)
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	if cx != 0 {
		goto W
	}
X:
	eA = 57623760
	eB = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = c + 720
	*(*int32)(unsafe.Add(a, _consts[59])) = aV
	cy = c + 12
	cz = 0
	if 0|base.B2i32(cy == cz) == cz {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if ch == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[59])) = B
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ed == 1 {
		goto ab
	}
	ci = B
ac:
	aQ = c + 896
	*(*int32)(unsafe.Add(a, _consts[59])) = aQ
	cj = c + 12
	ck = 0
	if 0|base.B2i32(cj == ck) == ck {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if ce == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[59])) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d7 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d7)
	m.StepsLeft = b - 1
	Fn89(m, 57655044)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		e = c
		goto a
	}
	d9 = 57623760
	ea = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = c + 1072
	*(*int32)(unsafe.Add(a, _consts[59])) = aP
	cf = c + 12
	cg = 0
	if 0|base.B2i32(cf == cg) == cg {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if bC == 0 {
		goto ah
	}
ai:
	aO = c + 1248
	*(*int32)(unsafe.Add(a, _consts[59])) = aO
	cc = c + 12
	cd = 0
	if 0|base.B2i32(cc == cd) == cd {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dn = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dn)
	m.StepsLeft = b - 1
	Fn167(m)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		e = c
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = q
	dq = as & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dq)
	bp = 0
	dr = m.G0
	y = dr - 192
	m.G0 = y
	bq = bp
	br = bp
	bs = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != 1 {
		goto al
	}
	au = br
	bv = bq
am:
	if bv == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[59])) = au
ap:
	m.G0 = y + 192
	goto A
al:
	ds = *(*int32)(unsafe.Add(a, _consts[64]))
	if ds == 0 {
		goto ap
	}
	dt = 57623760
	du = *(*int32)(unsafe.Add(a, _consts[59]))
	at = y + 16
	*(*int32)(unsafe.Add(a, _consts[59])) = at
	bt = y + 12
	bu = 0
	if 0|base.B2i32(bt == bu) == bu {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	au = du
	bv = 0
	goto am
aq:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	goto ar
an:
	dv = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn4623(m, dv, 1150)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw == 0 {
		goto ao
	}
	dx = int32(m.ExcTag)
	fZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dx != 0 {
		m.ExcPending = 1
		e = c
		goto a
	}
	bw = int32(fZ)
	m.G0 = y
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = y + 12
	aw = 0
	bz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if base.B2i32(bz == aw)|base.B2i32(by == aw) == aw {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if ax == 0 {
		goto au
	}
	bq = bx
	br = au
	bs = ax
	goto ak
as:
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if dy == by {
		goto av
	}
	ax = 0
aw:
	goto at
av:
	ax = bz
	goto aw
au:
	m.StepsLeft = b - 1
	Fn24344(m, av, bx)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bC = 0
	az = dB
	aA = as
	goto l
B:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA
	goto ax
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = az
	dC = aA & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(dC)
	bD = 0
	dD = m.G0
	z = dD - 192
	m.G0 = z
	bE = bD
	bF = bD
	bG = -1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG != 1 {
		goto az
	}
	aC = bF
	bJ = bE
aA:
	if bJ == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, _consts[59])) = aC
	m.G0 = z + 192
	goto ai
az:
	dE = 57623760
	dF = *(*int32)(unsafe.Add(a, _consts[59]))
	aB = z + 16
	*(*int32)(unsafe.Add(a, _consts[59])) = aB
	bH = z + 12
	bI = 0
	if 0|base.B2i32(bH == bI) == bI {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aC = dF
	bJ = 0
	goto aA
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	goto aE
aB:
	bK = 0
	dG = m.G0
	A = dG - 192
	m.G0 = A
	bL = bK
	bM = -1
	bN = bK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM != 1 {
		goto aG
	}
	bQ = bL
	ad = bN
aH:
	if bQ == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ad
	bY = *(*int32)(unsafe.Add(a, _consts[65]))
	if bY == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bZ) < 2 {
		goto b
	}
	b0 = 4
	aG = bY + b0
	b1 = bZ<<2 - b0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH&1 == 0 {
		goto aK
	}
aL:
	b2 = 4
	b3 = b1 - b2
	if b3 != 0 {
		aG = aG + b2
		b1 = b3
		goto aJ
	}
b:
	*(*int32)(unsafe.Add(a, _consts[59])) = ad
	m.G0 = A + 192
	goto aC
n:
	d2 = int32(m.ExcTag)
	f1 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if d2 == 0 {
		goto aM
	}
	m.ExcPending = 1
	e = c
	goto a
aG:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if dH == 1 {
		goto aN
	}
aO:
	dI = 57623760
	dJ = *(*int32)(unsafe.Add(a, _consts[59]))
	aD = A + 16
	*(*int32)(unsafe.Add(a, _consts[59])) = aD
	bO = A + 12
	bP = 0
	if 0|base.B2i32(bO == bP) == bP {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[68])) = 1733
	goto aO
aQ:
	bQ = 0
	ad = dJ
	goto aH
aP:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bO
	goto aQ
o:
	dZ = int32(m.ExcTag)
	f0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dZ == 0 {
		goto aR
	}
	m.ExcPending = 1
	goto n
aI:
	dK = *(*int32)(unsafe.Add(a, _consts[69]))
	bR = dK
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4625(m, 57623672, 1734)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[69]))
	if bR != bS {
		bR = bS
		goto aS
	}
	dM = 57624281
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	bT = 2
	dO = dN | bT
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(dO)
	bU = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(bU) < uint32(bT) {
		goto p
	}
	bV = bU
	aE = 4
	aF = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bV) <= uint32(aF) {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, _consts[65]))
	t = *(*int32)(unsafe.Add(a, uint32(dP+aE)))
	if t&1 != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bW&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bW | 256
	bX = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dQ == 2727 {
		goto aU
	}
aV:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dT + 1
	dU = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = dW - 1
c:
	dX = *(*int32)(unsafe.Add(a, _consts[66]))
	bV = dX
	aE = aE + 4
	aF = aF + 1
	goto aT
p:
	goto b
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+192))
	if dS == 0 {
		goto c
	}
	goto aV
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dY | 256
	goto aL
aR:
	b4 = int32(f0)
	m.G0 = A
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = A + 12
	aJ = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if base.B2i32(b7 == aJ)|base.B2i32(b6 == aJ) == aJ {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if aK == 0 {
		goto aY
	}
	bL = b5
	bM = aK
	bN = ad
	goto aF
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d0 == b6 {
		goto aZ
	}
	aK = 0
a0:
	goto aX
aZ:
	aK = b7
	goto a0
aY:
	m.StepsLeft = b - 1
	Fn24344(m, aI, b5)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	b8 = int32(f1)
	m.G0 = z
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = z + 12
	aM = 0
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if base.B2i32(cb == aM)|base.B2i32(ca == aM) == aM {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if aN == 0 {
		goto a3
	}
	bE = b9
	bF = aC
	bG = aN
	goto ay
a1:
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d3 == ca {
		goto a4
	}
	aN = 0
a5:
	goto a2
a4:
	aN = cb
	goto a5
a3:
	m.StepsLeft = b - 1
	Fn24344(m, aL, b9)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ce = 0
	Q = az
	ae = aA
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	goto a6
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = Q
	d5 = ae & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(d5)
	m.StepsLeft = b - 1
	Fn1337(m)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		e = c
		goto a
	}
	goto af
a7:
	ch = 0
	af = Q
	B = ea
	ag = ae
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(aP))) = cf
	goto a7
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	eb = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eb)
	ec = 0
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ec)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = af
	ee = ag & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ee)
	m.StepsLeft = b - 1
	Fn782(m)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		e = c
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[59]))
	ci = eg
	goto ac
a8:
	cl = 0
	R = af
	S = B
	C = ci
	T = ag
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj
	goto a8
S:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	eh = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(eh)
	m.StepsLeft = b - 1
	Fn1325(m)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		e = c
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+1604)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+1600)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+1612)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+1620)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = R
	ek = T & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1631)) = uint8(ek)
	cm = 0
	el = m.G0
	D = el - 192
	m.G0 = D
	cn = cm
	co = cm
	cp = -1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp != 1 {
		goto ba
	}
	cs = cn
	ah = co
bb:
	if cs == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ah
bd:
	er = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn5031(m, er)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ah
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
be:
	m.G0 = D + 192
	goto V
ba:
	em = *(*int32)(unsafe.Add(a, _consts[64]))
	if em == 0 {
		goto be
	}
	en = 57623760
	eo = *(*int32)(unsafe.Add(a, _consts[59]))
	aR = D + 16
	*(*int32)(unsafe.Add(a, _consts[59])) = aR
	cq = D + 12
	cr = 0
	if 0|base.B2i32(cq == cr) == cr {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cs = 0
	ah = eo
	goto bb
bf:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cq
	goto bg
q:
	et = int32(m.ExcTag)
	f2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if et == 0 {
		goto bh
	}
	m.ExcPending = 1
	e = c
	goto a
bc:
	ep = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn4618(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto q
	}
	goto bd
bh:
	ct = int32(f2)
	m.G0 = D
	cu = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = D + 12
	aT = 0
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if base.B2i32(cw == aT)|base.B2i32(cv == aT) == aT {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if aU == 0 {
		goto bk
	}
	cn = cu
	co = ah
	cp = aU
	goto a9
bi:
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if eu == cv {
		goto bl
	}
	aU = 0
bm:
	goto bj
bl:
	aU = cw
	goto bm
bk:
	m.StepsLeft = b - 1
	Fn24344(m, aS, cu)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		e = c
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn4618(m, cx)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		e = c
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn5031(m, ey)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	goto X
bn:
	f = c
	cA = 0
	E = R
	F = S
	G = j
	H = k
	v = eB
	I = C
	ai = T
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy
	goto bn
m:
	*(*int32)(unsafe.Add(a, _consts[59])) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	aW = ai & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4511(m)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn24289(m)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		e = f
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[71]))
	if cC != 0 {
		goto bo
	}
bp:
	*(*int64)(unsafe.Add(a, _consts[72])) = -4294967296
	eH = 57623760
	eI = *(*int32)(unsafe.Add(a, _consts[59]))
	aX = f + 544
	*(*int32)(unsafe.Add(a, _consts[59])) = aX
	cD = f + 12
	cE = 0
	if 0|base.B2i32(cD == cE) == cE {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+1604)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+1600)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+1608)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+1612)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+1616)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+1620)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+1624)) = E
	*(*uint8)(unsafe.Add(a, uint32(f)+1631)) = uint8(aW)
	m.StepsLeft = b - 1
	Fn4986(m, cC)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto bp
br:
	n = f
	cF = 0
	aY = E
	aZ = F
	a0 = G
	a1 = H
	a2 = eI
	a3 = v
	a4 = I
	a5 = ai
	goto g
bq:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = cD
	goto br
O:
	*(*int32)(unsafe.Add(a, uint32(n)+1604)) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+1600)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+1608)) = a2
	*(*int32)(unsafe.Add(a, uint32(n)+1612)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+1616)) = a4
	*(*int32)(unsafe.Add(a, uint32(n)+1620)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+1624)) = aY
	cG = 1
	eJ = a5 & cG
	*(*uint8)(unsafe.Add(a, uint32(n)+1631)) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if eK == cG {
		goto bs
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[74]))
	a7 = e4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cV == 0 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	m.StepsLeft = b - 1
	e6 = m.T0[e5].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		e = n
		goto a
	}
	a7 = a7 + 4
	goto bt
r:
	goto P
s:
	*(*int32)(unsafe.Add(a, _consts[75])) = U
	goto r
bs:
	eL = *(*int32)(unsafe.Add(a, _consts[75]))
	eM = *(*int32)(unsafe.Add(a, _consts[76]))
	ak = eM
	a6 = eL * 24
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, _consts[76]))
	cJ = *(*int32)(unsafe.Add(a, _consts[75]))
	w = eR + cJ*24
	U = cJ
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto s
	}
	cK = w - 24
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(w-16))))
	if eS == 0 {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+76)))
	if eT != 2 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(w-4)))
	m.StepsLeft = b - 1
	Fn780(m, cL)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		e = n
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if eV&64 != 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	cM = eW - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4986(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		e = n
		goto a
	}
u:
	eY = 57530320
	eZ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = eZ - 1
	cN = 24
	cO = U*cN - cN
	cP = *(*int32)(unsafe.Add(a, _consts[76]))
	e0 = *(*int32)(unsafe.Add(a, _consts[78]))
	e1 = *(*int32)(unsafe.Add(a, uint32(w-8)))
	cQ = cP + (e0|e1)<<2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cO != cR {
		goto bx
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = e3
t:
	w = cK
	U = U - 1
	goto bw
bv:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if eN == 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+68))
	if cH == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	eP = m.T0[cH].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		e = n
		goto a
	}
v:
	cI = 24
	ak = ak + cI
	a6 = a6 - cI
	goto bu
bx:
	cS = cR
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS + cP
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if cU != cO {
		cS = cU
		goto by
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w-12)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = e2
	goto t
bz:
	g = n
	cY = 0
	V = aY
	W = aZ
	am = a0
	X = a1
	J = a2
	Y = a3
	Z = a4
	an = a5
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	goto bz
L:
	*(*int32)(unsafe.Add(a, uint32(g)+1604)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+1600)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+1608)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+1612)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+1616)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+1620)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+1624)) = V
	e8 = an & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1631)) = uint8(e8)
	m.StepsLeft = b - 1
	Fn1380(m)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		e = g
		goto a
	}
	goto M
bA:
	d = g
	c2 = 0
	K = V
	L = W
	x = fd
	aa = X
	N = J
	O = Y
	P = Z
	ao = an
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a9))) = c0
	goto bA
H:
	*(*int32)(unsafe.Add(a, uint32(d)+1604)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+1600)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+1612)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+1616)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+1620)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+1624)) = K
	fe = ao & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1631)) = uint8(fe)
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[80]))
	if c3 != 0 {
		goto bB
	}
bC:
	c4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if c4 != 0 {
		goto bD
	}
bE:
	c5 = *(*int32)(unsafe.Add(a, _consts[82]))
	if c5 != 0 {
		goto bF
	}
bG:
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, _consts[84]))
	if ap != 0 {
		goto bI
	}
	fu = *(*int32)(unsafe.Add(a, _consts[85]))
	ac = fu
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	*(*int64)(unsafe.Add(a, _consts[85])) = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c8 != 0 {
		goto bL
	}
bM:
	goto I
bB:
	m.StepsLeft = b - 1
	Fn4618(m, c3)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		e = d
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	Fn4986(m, fg)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4618(m, c4)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		e = d
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	Fn4986(m, fj)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4618(m, c5)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		e = d
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	Fn4986(m, fm)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	goto bG
bI:
	fo = 57619948
	fp = *(*int32)(unsafe.Add(a, _consts[86]))
	ab = fp - 1
	*(*int32)(unsafe.Add(a, _consts[86])) = ab
	fq = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(fq) < uint32(ab) {
		goto bN
	}
	c6 = 0
bO:
	c7 = c6
bP:
	*(*int32)(unsafe.Add(a, _consts[84])) = c7
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn3102(m, fs)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	goto bH
bN:
	if !(uint32(ab) <= 8) {
		fr = *(*int32)(unsafe.Add(a, _consts[87]))
		c6 = fr + ab*12 - 108
		goto bO
	}
	c7 = ab*12 + 57619956
	goto bP
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn3102(m, fw)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, ac)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		e = d
		goto a
	}
	ac = fv
	goto bJ
bL:
	m.StepsLeft = b - 1
	Fn4986(m, c8)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		e = d
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	goto bM
bQ:
	h = d
	dc = 0
	bd = K
	be = L
	bf = x
	aq = fF
	bg = N
	bh = O
	bi = P
	ar = ao
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = da
	goto bQ
F:
	*(*int32)(unsafe.Add(a, uint32(h)+1600)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1604)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+1608)) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+1612)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+1616)) = bi
	*(*int32)(unsafe.Add(a, uint32(h)+1620)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+1624)) = bd
	dd = 1
	fG = ar & dd
	*(*uint8)(unsafe.Add(a, uint32(h)+1631)) = uint8(fG)
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	m.StepsLeft = b - 1
	Fn5055(m, (fH|(ar^-1))&dd, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		e = h
		goto a
	}
	goto G
D:
	de = int32(f3)
	m.G0 = e
	df = *(*int32)(unsafe.Add(a, uint32(de+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = e + 12
	bk = 0
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if base.B2i32(dh == bk)|base.B2i32(dg == bk) == bk {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	if bl != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn24344(m, bj, df)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fO == dg {
		goto bU
	}
	bl = 0
bV:
	goto bS
bU:
	bl = dh
	goto bV
bT:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1631)))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+1624))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+1620))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+1616))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+1612))
	fU = *(*int32)(unsafe.Add(a, uint32(e)+1608))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+1604))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+1600))
	c = e
	bn = bl
	r = df
	q = fQ
	p = fR
	j = fV
	k = fW
	i = fU
	l = fT
	o = fS
	s = fP
	goto w
}
