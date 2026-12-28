package p30

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p24"
	"unsafe"
)

func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var bB, T, bC, hR, bD, c, d, e, f, hS, aa, k, bE, g, ab, h int32
	var l, B, hT, q, hU, bF, bG, bH, ac, bI, hV, hW, O, bJ, hX, hY int32
	var bK, bL, bM, bN, bO, aN, bP, bQ, bR, bS, X, bT, hZ, bU, h0, h1 int32
	var h2, bV, bW, bX, bY, U, bZ, b0, b1, b2, ap, b3, b4, aq, aO, aP int32
	var aQ, b, b5, b6, b7, b8, b9, ad, j, ae, ca, cb, cc, cd, p, ce int32
	var cf, cg, ch, ci, cj, ck, cl, h3, cm, cn, co, h4, cp, cq, cr, h5 int32
	var h6, cs, ct, cu, h7, h8, cv, cw, cx, cy, h9, cz, cA, cB, ia, cC int32
	var cD, cE, ib, ic, id, cF, cG, cH, ie, ig, ih, cI, cJ, cK, cL, cM int32
	var ii, cN, cO, cP, ij, cQ, cR, cS, ik, il, im, cT, cU, cV, cW, in int32
	var io, cX, cY, cZ, c0, ip, iq, c1, c2, c3, c4, ir, c5, c6, c7, is int32
	var it, iu, iv, c8, c9, da, db, ar, dc, dd, de, iw, df, dg, dh, Y int32
	var di, dj, dk, ix, dl, dm, dn, iy, iz, iA, iB, do, dp, dq, dr, iC int32
	var iD, ds, dt, du, as, dv, dw, dx, iE, dy, dz, dA, at, dB, dC, dD int32
	var iF, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, iG, iH, d2, d3, d4, d5, d6 int32
	var iI, d7, d8, d9, ea, iJ, eb, ec, ed, ee, iK, iL, ef, eg, eh, ei int32
	var iM, iN, iO, ej, ek, el, em, iP, iQ, iR, en, eo, ep, eq, iS, iT int32
	var er, es, et, eu, ev, iU, iV, iW, ew, ex, ey, ez, iX, eA, eB, eC int32
	var eD, iY, iZ, i0, eE, eF, eG, eH, i1, eI, i2, aR, i3, aS, aT, aU int32
	var eJ, aV, aW, R, i4, eK, eL, eM, eN, eO, eP, i5, eQ, r, w, s int32
	var t, i6, au, v, u, af, o, x, P, eR, i7, ag, i8, eS, aX, av int32
	var aY, aZ, i9, ja, a0, a1, aw, a2, jb, jc, a3, C, eT, eU, eV, eW int32
	var eX, ah, ax, ay, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var jd, fa, fb, fc, fd, fe, ff, fg, fh, je, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, jf, ai, jg, a4, jh, a5, a6, a7, fv int32
	var a8, a9, fw, ji, fx, fy, fz, fA, ba, az, bb, bc, jj, jk, bd, be int32
	var aA, bf, jl, jm, bg, fB, J, fC, fD, fE, fF, fG, aB, aC, bh, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, jn, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, jo, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, F, aj, aD, gg, gh, gi, jp, jq, gj, V, Z, gk int32
	var jr, aE, Q, ak, aF, al, gl, js, gm, jt, gn, gp, bi, aG, bj, bk int32
	var ju, jv, bl, bm, aH, bn, jw, jx, bo, bp, gq, jy, gr, gs, jz, jA int32
	var gt, gu, gv, gw, gx, gy, gz, G, gA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, gB, bq, jJ, jK, gC, y, H, A, jL, aI, aJ, D, br, K, bs int32
	var E, jM, gD, jN, gE, gF, am, gG, jO, jP, an, gH, jQ, jR, bt, gI int32
	var gJ, jS, gK, gL, gM, L, jT, S, jU, jV, jW, jX, aK, gN, gO, gP int32
	var jY, jZ, j0, j1, gQ, gR, gS, I, gT, j2, gU, gV, gW, bu, aL, bv int32
	var bw, j3, j4, bx, by, aM, bz, j5, j6, bA, gX, N, gY, gZ, g0, z int32
	var W, ao, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, j7, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, j8, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, j9, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, hQ, n int32
	var ka int64
	_, _ = i3, i4
	bB = 0
	T = l1 + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(bC+int32(uint32(hR*506832829)>>16)&65534))))
	c = bD
	d = bB
	e = base.B2i32(bD == bB)
a:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if e == 0 {
		goto y
	}
	if uint32(l3) < 5 {
		I = d
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(R != 46)&base.B2i32(R != 32) != 0 {
		aj = d
		goto j
	}
	i4 = base.B2i32(R == 32)
	if R == 32 {
		goto z
	}
	eK = 77
A:
	if R == 32 {
		goto B
	}
	eL = 67
C:
	if R == 32 {
		goto D
	}
	eM = 32
E:
	eN = l1 + 2
	eO = 1
	eP = l3 - eO
	i5 = *(*int32)(unsafe.Add(a, uint32(l1+eO)))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bC+int32(uint32(i5*506832829)>>16)&65534))))
	r = eQ
	w = d
	s = base.B2i32(eQ == 0)
c:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if s != 0 {
		aj = w
		goto j
	}
	t = r + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	au = *(*int32)(unsafe.Add(a, uint32(i6+r<<2)))
	v = int32(uint32(au) >> 16)
	u = int32(uint32(au&128) >> 7)
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = au & 31
	x = int32(*(*uint8)(unsafe.Add(a, uint32(af+o))))
	P = int32(uint32(au)>>8) & 255
	if P == 0 {
		goto F
	}
	if base.B2i32(R != 32)|base.B2i32(uint32(eP) < uint32(o)) != 0 {
		r = t
		s = u
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(af)+164))
	ai = o << 2
	jg = *(*int32)(unsafe.Add(a, uint32(af+ai)+32))
	a4 = jf + jg + v*o
	jh = base.B2i32(P == 10)
	if jh == 0 {
		goto G
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if 25 < uint32((fw-97)&255) {
		r = t
		s = u
		goto c
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ji^fw != 32 {
		r = t
		s = u
		goto c
	}
	fx = 1
	fy = o - fx
	fz = eN + fy
	fA = a4 + fx
	ba = fA
	az = 0
	bb = fy
H:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bc = az + eN
	if uint32(fz-4) < uint32(bc) {
		goto k
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bc)))
	jk = *(*int32)(unsafe.Add(a, uint32(az+fA)))
	if jj != jk {
		goto k
	}
	bd = 4
	ba = ba + bd
	az = az + bd
	bb = bb - bd
	goto H
b:
	c = f
	d = n
	e = g
	goto a
l:
	N = l4 + eI
	gY = *(*int32)(unsafe.Add(a, uint32(N)))
	gZ = int32(int64(gX<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(gY) < uint32(gZ) {
		goto I
	}
	g0 = gZ
J:
	*(*int32)(unsafe.Add(a, uint32(N))) = g0
	z = 1
	W = h + z
	if uint32(l3) <= uint32(W) {
		c = f
		d = z
		e = g
		goto a
	}
	ao = l1 + h
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	switch g1 - 32 {
	case 0:
		goto K
	case 1, 3, 4, 5, 6, 9, 10, 11, 13:
		c = f
		d = z
		e = g
		goto a
	case 2:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 12:
		goto O
	case 14:
		goto P
	default:
	}
	if g1 != 61 {
		c = f
		d = z
		e = g
		goto a
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if hI != 39 {
		goto Q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if B == 10 {
		goto R
	}
	hO = 116
S:
	hP = int32(int64(hO<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hN) < uint32(hP) {
		goto T
	}
	hQ = hP
U:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hQ
	n = z
	goto b
V:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if 25 < uint32((gT-97)&255) {
		c = f
		e = g
		goto a
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j2^gT != 32 {
		c = f
		e = g
		goto a
	}
	gU = 1
	gV = l1 + h
	gW = aR + gU
	bu = gW
	aL = 0
	bv = h - gU
W:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bw = aL + T
	if uint32(gV-4) < uint32(bw) {
		goto m
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aL+gW)))
	if j3 != j4 {
		goto m
	}
	bx = 4
	bu = bu + bx
	aL = aL + bx
	bv = bv - bx
	goto W
y:
	f = c + 1
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(hS+c<<2)))
	k = int32(uint32(aa) >> 16)
	bE = 0
	g = base.B2i32(base.I32_extend8_s(aa) < bE)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aa & 31
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ab+h))))
	B = int32(uint32(aa)>>8) & 255
	if B == bE {
		goto X
	}
	if uint32(l3) < uint32(h) {
		c = f
		e = g
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	eI = h << 2
	i2 = *(*int32)(unsafe.Add(a, uint32(ab+eI)+32))
	aR = i1 + i2 + h*k
	i3 = base.B2i32(B == 10)
	if B == 10 {
		goto V
	}
	aS = h
	aT = aR
	aU = l1
Y:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if aS == 0 {
		gX = 44
		goto l
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32((aV-97)&255) <= 25 {
		goto Z
	}
	if eJ != aV {
		n = d
		goto b
	}
aa:
	aW = 1
	aS = aS - aW
	aT = aT + aW
	aU = aU + aW
	goto Y
X:
	hT = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	q = h << 2
	hU = *(*int32)(unsafe.Add(a, uint32(ab+q)+32))
	bF = hT + hU + h*k
	if uint32(h) < uint32(l3) {
		goto ab
	}
	bG = l3
ac:
	bH = l1 + bG
	ac = 0
ad:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bI = l1 + ac
	if uint32(bH-4) < uint32(bI) {
		goto n
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bI)))
	hW = *(*int32)(unsafe.Add(a, uint32(ac+bF)))
	if hV != hW {
		goto n
	}
	ac = ac + 4
	goto ad
ab:
	bG = h
	goto ac
ae:
	O = ac
af:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bJ = l1 + O
	if uint32(bH) <= uint32(bJ) {
		goto o
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(O+bF))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if hX != hY {
		goto o
	}
	O = O + 1
	goto af
n:
	goto ae
ag:
	if O == h {
		goto ah
	}
	bO = d
ai:
	aN = h - 1
	if uint32(O) < uint32(aN) {
		U = bO
		goto g
	}
	bP = l4 + aN<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = int32(int64(int32(12)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(bQ) < uint32(bR) {
		goto aj
	}
	bS = bR
ak:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bS
	X = 1
	bT = h + 2
	if uint32(l3) <= uint32(bT) {
		U = X
		goto g
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if hZ != 105 {
		U = X
		goto g
	}
	bU = l1 + h
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if h0 != 110 {
		U = X
		goto g
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	if h1 != 103 {
		U = X
		goto g
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bT))))
	if h2 != 32 {
		U = X
		goto g
	}
	bV = l4 + q
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = int32(int64(int32(49)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(bW) < uint32(bX) {
		goto al
	}
	bY = bX
am:
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bY
	U = X
g:
	bZ = h - 2
	if uint32(O) < uint32(bZ) {
		goto an
	}
	b0 = bZ
ao:
	b1 = h - 9
	if uint32(b1) < uint32(l2) {
		goto ap
	}
	b2 = b1
aq:
	if 9 < uint32(aa&30) {
		goto ar
	}
	ap = l2
as:
	b3 = ap << 2
	b4 = 6
	aq = l4 + b3
	aO = ap
	aP = h*b4 - ap*b4
	aQ = q - b3
	b = U
at:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(aO) <= uint32(b0) {
		goto au
	}
	if uint32(O) < uint32(h) {
		c = f
		d = b
		e = g
		goto a
	}
	ad = h + 6
	if uint32(l3) <= uint32(ad) {
		c = f
		d = b
		e = g
		goto a
	}
	j = l1 + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch ae - 32 {
	case 0:
		goto av
	case 1, 3, 4, 5, 6, 9, 10, 11, 13:
		c = f
		d = b
		e = g
		goto a
	case 2:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	case 12:
		goto az
	case 14:
		goto aA
	default:
	}
	switch ae - 97 {
	case 0:
		goto aB
	case 1, 2, 3, 6, 7, 9, 10, 12, 13:
		c = f
		d = b
		e = g
		goto a
	case 4:
		goto aC
	case 5:
		goto aD
	case 8:
		goto aE
	case 11:
		goto aF
	case 14:
		goto aG
	default:
	}
	switch ae - 58 {
	case 0:
		goto aH
	case 1, 2:
		c = f
		d = b
		e = g
		goto a
	case 3:
		goto aI
	default:
	}
	if ae == 10 {
		goto aJ
	}
	if ae != 93 {
		c = f
		d = b
		e = g
		goto a
	}
	ca = l4 + q
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	cc = int32(int64(int32(24)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cb) < uint32(cc) {
		goto aK
	}
	cd = cc
aL:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = cd
	n = b
	goto b
o:
	goto ag
ah:
	bK = l4 + q
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = k<<5 | h
	if uint32(bL) < uint32(bM) {
		goto aM
	}
	bN = bM
aN:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bN
	bO = 1
	goto ai
aM:
	bN = bL
	goto aN
aj:
	bS = bQ
	goto ak
al:
	bY = bW
	goto am
an:
	b0 = O
	goto ao
ap:
	b2 = l2
	goto aq
ar:
	ap = b2
	goto as
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ka = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	b6 = int32(int64((aQ+base.I32_wrap_i64(int64(uint64(ka)>>(uint(base.I64_extend_i32_u(aP))%64)))&63)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(b5) < uint32(b6) {
		goto aO
	}
	b7 = b6
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	b8 = 4
	b9 = 1
	aq = aq + b8
	aO = aO + b9
	aP = aP - 6
	aQ = aQ - b8
	b = b9
	goto at
aO:
	b7 = b5
	goto aP
aG:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iY != 117 {
		c = f
		d = b
		e = g
		goto a
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iZ != 115 {
		c = f
		d = b
		e = g
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if i0 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	eE = l4 + q
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	eG = int32(int64(int32(106)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(eF) < uint32(eG) {
		goto aQ
	}
	eH = eG
aR:
	*(*int32)(unsafe.Add(a, uint32(eE)+16)) = eH
	n = b
	goto b
aF:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ev != 121 {
		goto aS
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iX != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	eA = l4 + q
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	eC = int32(int64(int32(61)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(eB) < uint32(eC) {
		goto aT
	}
	eD = eC
aU:
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = eD
	n = b
	goto b
aE:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch iP - 118 {
	case 0:
		goto aV
	default:
		c = f
		d = b
		e = g
		goto a
	case 4:
		goto aW
	}
aD:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iM != 117 {
		c = f
		d = b
		e = g
		goto a
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iN != 108 {
		c = f
		d = b
		e = g
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iO != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	ej = l4 + q
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	el = int32(int64(int32(90)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(ek) < uint32(el) {
		goto aX
	}
	em = el
aY:
	*(*int32)(unsafe.Add(a, uint32(ej)+16)) = em
	n = b
	goto b
aC:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch d6 - 114 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	if d6 != 100 {
		c = f
		d = b
		e = g
		goto a
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iI != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	d7 = l4 + q
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d9 = int32(int64(int32(53)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(d8) < uint32(d9) {
		goto a1
	}
	ea = d9
a2:
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = ea
	n = b
	goto b
aB:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iG != 108 {
		c = f
		d = b
		e = g
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iH != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	d2 = l4 + q
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d4 = int32(int64(int32(84)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(d3) < uint32(d4) {
		goto a3
	}
	d5 = d4
a4:
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = d5
	n = b
	goto b
aI:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dT != 39 {
		goto a5
	}
	dY = l4 + q
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	d0 = int32(int64(int32(86)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dZ) < uint32(d0) {
		goto a6
	}
	d1 = d0
a7:
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = d1
	n = b
	goto b
ay:
	dP = l4 + q
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dR = int32(int64(int32(57)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dQ) < uint32(dR) {
		goto a8
	}
	dS = dR
a9:
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = dS
	n = b
	goto b
aH:
	dL = l4 + q
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dN = int32(int64(int32(51)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dM) < uint32(dN) {
		goto ba
	}
	dO = dN
bb:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dO
	n = b
	goto b
ax:
	dH = l4 + q
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	dJ = int32(int64(int32(36)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dI) < uint32(dJ) {
		goto bc
	}
	dK = dJ
bd:
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dK
	n = b
	goto b
aJ:
	at = l4 + q
	dB = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dC = int32(int64(int32(22)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dB) < uint32(dC) {
		goto be
	}
	dD = dC
bf:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dD
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iF != 9 {
		c = f
		d = b
		e = g
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dF = int32(int64(int32(50)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dE) < uint32(dF) {
		goto bg
	}
	dG = dF
bh:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dG
	n = b
	goto b
az:
	as = l4 + q
	dv = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dw = int32(int64(int32(76)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dv) < uint32(dw) {
		goto bi
	}
	dx = dw
bj:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dx
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iE != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dz = int32(int64(int32(14)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dy) < uint32(dz) {
		goto bk
	}
	dA = dz
bl:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = dA
	n = b
	goto b
aA:
	Y = l4 + q
	di = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dj = int32(int64(int32(20)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(di) < uint32(dj) {
		goto bm
	}
	dk = dj
bn:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dk
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ix != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dm = int32(int64(int32(31)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dl) < uint32(dm) {
		goto bo
	}
	dn = dm
bp:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dn
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iy != 84 {
		c = f
		d = b
		e = g
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iz != 104 {
		c = f
		d = b
		e = g
		goto a
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch iA - 101 {
	case 0:
		goto bq
	default:
		c = f
		d = b
		e = g
		goto a
	case 4:
		goto br
	}
aw:
	ar = l4 + q
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dd = int32(int64(int32(19)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dc) < uint32(dd) {
		goto bs
	}
	de = dd
bt:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = de
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if iw != 62 {
		c = f
		d = b
		e = g
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dg = int32(int64(int32(21)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(df) < uint32(dg) {
		goto bu
	}
	dh = dg
bv:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = dh
	n = b
	goto b
av:
	p = l4 + q
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = int32(int64(k)+int64(int32(1)<<(uint(l)%32)))<<5 | h
	if uint32(ce) < uint32(cf) {
		goto bw
	}
	cg = cf
bx:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch ch - 97 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2, 3, 4, 6, 7, 9, 10, 11, 12:
		c = f
		d = b
		e = g
		goto a
	case 5:
		goto bA
	case 8:
		goto bB
	case 13:
		goto bC
	case 14:
		goto bD
	default:
	}
	switch ch - 116 {
	case 0:
		goto bE
	default:
		c = f
		d = b
		e = g
		goto a
	case 3:
		goto bF
	}
aK:
	cd = cb
	goto aL
bw:
	cg = ce
	goto bx
bF:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if is != 105 {
		c = f
		d = b
		e = g
		goto a
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if it != 116 {
		c = f
		d = b
		e = g
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iu != 104 {
		c = f
		d = b
		e = g
		goto a
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if iv != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	c8 = l4 + ad<<2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = int32(int64(int32(35)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(c9) < uint32(da) {
		goto bG
	}
	db = da
bH:
	*(*int32)(unsafe.Add(a, uint32(c8))) = db
	n = b
	goto b
bE:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cW != 111 {
		goto bI
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ir != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c6 = int32(int64(int32(17)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(c5) < uint32(c6) {
		goto bJ
	}
	c7 = c6
bK:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c7
	n = b
	goto b
bC:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ik != 111 {
		c = f
		d = b
		e = g
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if il != 116 {
		c = f
		d = b
		e = g
		goto a
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if im != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cU = int32(int64(int32(80)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cT) < uint32(cU) {
		goto bL
	}
	cV = cU
bM:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cV
	n = b
	goto b
bD:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cM != 110 {
		goto bN
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ij != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cR = int32(int64(int32(45)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cQ) < uint32(cR) {
		goto bO
	}
	cS = cR
bP:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cS
	n = b
	goto b
bA:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	switch ib - 111 {
	case 0:
		goto bQ
	default:
		c = f
		d = b
		e = g
		goto a
	case 3:
		goto bR
	}
bB:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cy != 115 {
		goto bS
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ia != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cD = int32(int64(int32(47)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cC) < uint32(cD) {
		goto bT
	}
	cE = cD
bU:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cE
	n = b
	goto b
bz:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if h7 != 121 {
		c = f
		d = b
		e = g
		goto a
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if h8 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cw = int32(int64(int32(38)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cv) < uint32(cw) {
		goto bV
	}
	cx = cw
bW:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cx
	n = b
	goto b
by:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	switch ci - 110 {
	case 0:
		goto bX
	case 1, 2, 3, 4:
		c = f
		d = b
		e = g
		goto a
	case 5:
		goto bY
	case 6:
		goto bZ
	default:
	}
	if ci != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = int32(int64(int32(28)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cj) < uint32(ck) {
		goto b0
	}
	cl = ck
b1:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cl
	n = b
	goto b
bX:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if h5 != 100 {
		c = f
		d = b
		e = g
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if h6 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ct = int32(int64(int32(10)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cs) < uint32(ct) {
		goto b2
	}
	cu = ct
b3:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cu
	n = b
	goto b
bZ:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if h4 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cq = int32(int64(int32(60)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cp) < uint32(cq) {
		goto b4
	}
	cr = cq
b5:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cr
	n = b
	goto b
bY:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if h3 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cn = int32(int64(int32(46)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cm) < uint32(cn) {
		goto b6
	}
	co = cn
b7:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = co
	n = b
	goto b
b0:
	cl = cj
	goto b1
b6:
	co = cm
	goto b7
b4:
	cr = cp
	goto b5
b2:
	cu = cs
	goto b3
bV:
	cx = cv
	goto bW
bS:
	if cy != 110 {
		c = f
		d = b
		e = g
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if h9 != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cA = int32(int64(int32(16)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cz) < uint32(cA) {
		goto b8
	}
	cB = cA
b9:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cB
	n = b
	goto b
b8:
	cB = cz
	goto b9
bT:
	cE = cC
	goto bU
bR:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ie != 111 {
		c = f
		d = b
		e = g
		goto a
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ig != 109 {
		c = f
		d = b
		e = g
		goto a
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if ih != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cI = l4 + ad<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = int32(int64(int32(37)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cJ) < uint32(cK) {
		goto ca
	}
	cL = cK
cb:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cL
	n = b
	goto b
bQ:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ic != 114 {
		c = f
		d = b
		e = g
		goto a
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if id != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cG = int32(int64(int32(25)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cF) < uint32(cG) {
		goto cc
	}
	cH = cG
cd:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cH
	n = b
	goto b
cc:
	cH = cF
	goto cd
ca:
	cL = cJ
	goto cb
bN:
	if cM != 102 {
		c = f
		d = b
		e = g
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if ii != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cO = int32(int64(int32(8)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(cN) < uint32(cO) {
		goto ce
	}
	cP = cO
cf:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cP
	n = b
	goto b
ce:
	cP = cN
	goto cf
bO:
	cS = cQ
	goto bP
bL:
	cV = cT
	goto bM
bI:
	if cW != 104 {
		c = f
		d = b
		e = g
		goto a
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	switch in - 97 {
	case 0:
	default:
		c = f
		d = b
		e = g
		goto a
	case 4:
		goto cg
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ip != 116 {
		c = f
		d = b
		e = g
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if iq != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	c1 = l4 + ad<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = int32(int64(int32(29)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(c2) < uint32(c3) {
		goto ch
	}
	c4 = c3
ci:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c4
	n = b
	goto b
cg:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if io != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cY = 5
	cZ = int32(int64(cY<<(uint(l)%32))+int64(k))<<(uint(cY)%32) | h
	if uint32(cX) < uint32(cZ) {
		goto cj
	}
	c0 = cZ
ck:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c0
	n = b
	goto b
cj:
	c0 = cX
	goto ck
ch:
	c4 = c2
	goto ci
bJ:
	c7 = c5
	goto bK
bG:
	db = c9
	goto bH
bs:
	de = dc
	goto bt
bu:
	dh = df
	goto bv
bm:
	dk = di
	goto bn
bo:
	dn = dl
	goto bp
br:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if iC != 115 {
		c = f
		d = b
		e = g
		goto a
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if iD != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	dt = int32(int64(int32(75)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(ds) < uint32(dt) {
		goto cl
	}
	du = dt
cm:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = du
	n = b
	goto b
bq:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if iB != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	do = l4 + ad<<2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = int32(int64(int32(43)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dp) < uint32(dq) {
		goto cn
	}
	dr = dq
co:
	*(*int32)(unsafe.Add(a, uint32(do))) = dr
	n = b
	goto b
cn:
	dr = dp
	goto co
cl:
	du = ds
	goto cm
bi:
	dx = dv
	goto bj
bk:
	dA = dy
	goto bl
be:
	dD = dB
	goto bf
bg:
	dG = dE
	goto bh
bc:
	dK = dI
	goto bd
ba:
	dO = dM
	goto bb
a8:
	dS = dQ
	goto a9
a5:
	if dT != 34 {
		c = f
		d = b
		e = g
		goto a
	}
	dU = l4 + q
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	dW = int32(int64(int32(70)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(dV) < uint32(dW) {
		goto cp
	}
	dX = dW
cq:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = dX
	n = b
	goto b
cp:
	dX = dV
	goto cq
a6:
	d1 = dZ
	goto a7
a3:
	d5 = d3
	goto a4
a0:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iK != 116 {
		c = f
		d = b
		e = g
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iL != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	ef = l4 + q
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	eh = int32(int64(int32(95)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(eg) < uint32(eh) {
		goto cr
	}
	ei = eh
cs:
	*(*int32)(unsafe.Add(a, uint32(ef)+16)) = ei
	n = b
	goto b
aZ:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iJ != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	eb = l4 + q
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ed = int32(int64(int32(82)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(ec) < uint32(ed) {
		goto ct
	}
	ee = ed
cu:
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = ee
	n = b
	goto b
a1:
	ea = d8
	goto a2
ct:
	ee = ec
	goto cu
cr:
	ei = eg
	goto cs
aX:
	em = ek
	goto aY
aW:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iS != 101 {
		c = f
		d = b
		e = g
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iT != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	er = l4 + q
	es = *(*int32)(unsafe.Add(a, uint32(er)+16))
	et = int32(int64(int32(100)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(es) < uint32(et) {
		goto cv
	}
	eu = et
cw:
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = eu
	n = b
	goto b
aV:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iQ != 101 {
		c = f
		d = b
		e = g
		goto a
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iR != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	en = l4 + q
	eo = *(*int32)(unsafe.Add(a, uint32(en)+16))
	ep = int32(int64(int32(92)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(eo) < uint32(ep) {
		goto cx
	}
	eq = ep
cy:
	*(*int32)(unsafe.Add(a, uint32(en)+16)) = eq
	n = b
	goto b
cx:
	eq = eo
	goto cy
cv:
	eu = es
	goto cw
aS:
	if ev != 101 {
		c = f
		d = b
		e = g
		goto a
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if iU != 115 {
		c = f
		d = b
		e = g
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if iV != 115 {
		c = f
		d = b
		e = g
		goto a
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iW != 32 {
		c = f
		d = b
		e = g
		goto a
	}
	ew = l4 + q
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	ey = int32(int64(int32(93)<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(ex) < uint32(ey) {
		goto cz
	}
	ez = ey
cA:
	*(*int32)(unsafe.Add(a, uint32(ew)+20)) = ez
	n = b
	goto b
cz:
	ez = ex
	goto cA
aT:
	eD = eB
	goto aU
aQ:
	eH = eF
	goto aR
Z:
	if eJ^aV != 32 {
		n = d
		goto b
	}
	goto aa
e:
	m.StepsLeft = i
	return I
j:
	if l3 == 5 {
		I = aj
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if gg == 32 {
		goto cB
	}
	if base.B2i32(gg != 160)|base.B2i32(aD != 194) != 0 {
		G = aj
		goto i
	}
cC:
	gh = 2
	gi = l1 + gh
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+2))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(jp+int32(uint32(jq*506832829)>>16)&65534))))
	V = gj
	Z = base.B2i32(gj == 0)
	gk = aj
h:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if Z != 0 {
		G = gk
		goto i
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(jr+V<<2)))
	Q = aE & 31
	ak = int32(uint32(aE&128) >> 7)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = V + 1
	if aE&65280|base.B2i32(uint32(l3-gh) < uint32(Q)) != 0 {
		V = al
		Z = ak
		goto h
	}
	gl = gi + Q
	js = *(*int32)(unsafe.Add(a, uint32(aF)+164))
	gm = Q << 2
	jt = *(*int32)(unsafe.Add(a, uint32(aF+gm)+32))
	gn = int32(uint32(aE) >> 16)
	gp = js + jt + gn*Q
	bi = gp
	aG = 0
	bj = Q
cD:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	bk = aG + gi
	if uint32(gl-4) < uint32(bk) {
		goto p
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bk)))
	jv = *(*int32)(unsafe.Add(a, uint32(aG+gp)))
	if ju != jv {
		goto p
	}
	bl = 4
	bi = bi + bl
	aG = aG + bl
	bj = bj - bl
	goto cD
z:
	eK = 2
	goto A
B:
	eL = 89
	goto C
D:
	eM = 6
	goto E
f:
	r = t
	w = F
	s = u
	goto c
F:
	if uint32(eP) < uint32(o) {
		r = t
		s = u
		goto c
	}
	eR = o + T
	i7 = *(*int32)(unsafe.Add(a, uint32(af)+164))
	ag = o << 2
	i8 = *(*int32)(unsafe.Add(a, uint32(af+ag)+32))
	eS = i7 + i8 + v*o
	aX = eS
	av = 0
	aY = o
cE:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	aZ = av + T
	if uint32(eR-4) < uint32(aZ) {
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ja = *(*int32)(unsafe.Add(a, uint32(av+eS)))
	if i9 != ja {
		goto q
	}
	a0 = 4
	aX = aX + a0
	av = av + a0
	aY = aY - a0
	goto cE
cF:
	a1 = aX
	aw = aZ
	a2 = aY
cG:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(eR) <= uint32(aw) {
		goto r
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if jb != jc {
		goto r
	}
	a3 = 1
	a1 = a1 + a3
	aw = aw + a3
	a2 = a2 - a3
	goto cG
q:
	goto cF
cH:
	if a2 != 0 {
		r = t
		s = u
		goto c
	}
	C = 1
	eT = o + C
	eU = l4 + eT<<2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = int32(int64(eM<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(eV) < uint32(eW) {
		goto cI
	}
	eX = eW
cJ:
	*(*int32)(unsafe.Add(a, uint32(eU))) = eX
	ah = o + 2
	if uint32(l3) <= uint32(ah) {
		r = t
		w = C
		s = u
		goto c
	}
	ax = l1 + eT
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay != 40 {
		goto cK
	}
	e2 = l4 + ah<<2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = int32(int64(eL<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(e3) < uint32(e4) {
		goto cL
	}
	e5 = e4
cM:
	*(*int32)(unsafe.Add(a, uint32(e2))) = e5
	F = C
	goto f
r:
	goto cH
cI:
	eX = eV
	goto cJ
cN:
	if R != 32 {
		r = t
		w = C
		s = u
		goto c
	}
	switch ay - 44 {
	case 0:
		goto cO
	case 1:
		r = t
		w = C
		s = u
		goto c
	case 2:
		goto cP
	default:
	}
	if ay != 61 {
		r = t
		w = C
		s = u
		goto c
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if fm != 39 {
		goto cQ
	}
	fr = l4 + ag
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	ft = int32(int64(int32(98)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fs) < uint32(ft) {
		goto cR
	}
	fu = ft
cS:
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = fu
	F = C
	goto f
cK:
	if ay != 32 {
		goto cN
	}
	eY = l4 + ah<<2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = int32(int64(eK<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(eZ) < uint32(e0) {
		goto cT
	}
	e1 = e0
cU:
	*(*int32)(unsafe.Add(a, uint32(eY))) = e1
	F = C
	goto f
cT:
	e1 = eZ
	goto cU
cL:
	e5 = e3
	goto cM
cP:
	fe = l4 + ah<<2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = int32(int64(int32(71)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(ff) < uint32(fg) {
		goto cV
	}
	fh = fg
cW:
	*(*int32)(unsafe.Add(a, uint32(fe))) = fh
	je = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if je != 32 {
		r = t
		w = C
		s = u
		goto c
	}
	fi = l4 + ag
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = int32(int64(int32(52)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fj) < uint32(fk) {
		goto cX
	}
	fl = fk
cY:
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = fl
	F = C
	goto f
cO:
	e6 = l4 + ah<<2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = int32(int64(int32(103)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(e7) < uint32(e8) {
		goto cZ
	}
	e9 = e8
c0:
	*(*int32)(unsafe.Add(a, uint32(e6))) = e9
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if jd != 32 {
		r = t
		w = C
		s = u
		goto c
	}
	fa = l4 + ag
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	fc = int32(int64(int32(33)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fb) < uint32(fc) {
		goto c1
	}
	fd = fc
c2:
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = fd
	F = C
	goto f
cZ:
	e9 = e7
	goto c0
c1:
	fd = fb
	goto c2
cV:
	fh = ff
	goto cW
cX:
	fl = fj
	goto cY
cQ:
	if fm != 34 {
		r = t
		w = C
		s = u
		goto c
	}
	fn = l4 + ag
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fp = int32(int64(int32(81)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fo) < uint32(fp) {
		goto c3
	}
	fq = fp
c4:
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = fq
	F = C
	goto f
c3:
	fq = fo
	goto c4
cR:
	fu = fs
	goto cS
s:
	J = 1
	fC = o + J
	fD = l4 + fC<<2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = int32(int64(fB<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fE) < uint32(fF) {
		goto c5
	}
	fG = fF
c6:
	*(*int32)(unsafe.Add(a, uint32(fD))) = fG
	aB = o + 2
	if uint32(l3) <= uint32(aB) {
		r = t
		w = J
		s = u
		goto c
	}
	aC = l1 + fC
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	switch bh - 44 {
	case 0:
		goto c7
	case 1:
		r = t
		w = J
		s = u
		goto c
	case 2:
		goto c8
	default:
	}
	if bh == 61 {
		goto c9
	}
	if bh != 32 {
		r = t
		w = J
		s = u
		goto c
	}
	fH = l4 + aB<<2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	if P == 10 {
		goto da
	}
	fJ = 83
db:
	fK = int32(int64(fJ<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fI) < uint32(fK) {
		goto dc
	}
	fL = fK
dd:
	*(*int32)(unsafe.Add(a, uint32(fH))) = fL
	F = J
	goto f
G:
	a5 = a4
	a6 = o
	a7 = T
de:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if a6 == 0 {
		fB = 85
		goto s
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a8-97)&255) <= 25 {
		goto df
	}
	if fv != a8 {
		F = w
		goto f
	}
dg:
	a9 = 1
	a5 = a5 + a9
	a6 = a6 - a9
	a7 = a7 + a9
	goto de
df:
	if fv^a8 != 32 {
		F = w
		goto f
	}
	goto dg
dh:
	be = ba
	aA = bc
	bf = bb
di:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(fz) <= uint32(aA) {
		goto t
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if jl != jm {
		goto t
	}
	bg = 1
	be = be + bg
	aA = aA + bg
	bf = bf - bg
	goto di
k:
	goto dh
dj:
	if bf != 0 {
		r = t
		s = u
		goto c
	}
	fB = 30
	goto s
t:
	goto dj
c5:
	fG = fE
	goto c6
c9:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if f5 != 39 {
		goto dk
	}
	gb = l4 + ai
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	if P == 10 {
		goto dl
	}
	gd = 119
dm:
	ge = int32(int64(gd<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(gc) < uint32(ge) {
		goto dn
	}
	gf = ge
do:
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = gf
	F = J
	goto f
c8:
	fV = l4 + aB<<2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if P == 10 {
		goto dp
	}
	fX = 115
dq:
	fY = int32(int64(fX<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fW) < uint32(fY) {
		goto dr
	}
	fZ = fY
ds:
	*(*int32)(unsafe.Add(a, uint32(fV))) = fZ
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if jo != 32 {
		r = t
		w = J
		s = u
		goto c
	}
	f0 = l4 + ai
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if P == 10 {
		goto dt
	}
	f2 = 117
du:
	f3 = int32(int64(f2<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(f1) < uint32(f3) {
		goto dv
	}
	f4 = f3
dw:
	*(*int32)(unsafe.Add(a, uint32(f0)+12)) = f4
	F = J
	goto f
c7:
	if P == 10 {
		goto dx
	}
dy:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if jn != 32 {
		r = t
		w = J
		s = u
		goto c
	}
	fQ = l4 + ai
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	if P == 10 {
		goto dz
	}
	fS = 111
dA:
	fT = int32(int64(fS<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fR) < uint32(fT) {
		goto dB
	}
	fU = fT
dC:
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = fU
	F = J
	goto f
da:
	fJ = 15
	goto db
dc:
	fL = fI
	goto dd
dx:
	fM = l4 + aB<<2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = int32(int64(int32(109)<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(fN) < uint32(fO) {
		goto dD
	}
	fP = fO
dE:
	*(*int32)(unsafe.Add(a, uint32(fM))) = fP
	goto dy
dD:
	fP = fN
	goto dE
dz:
	fS = 65
	goto dA
dB:
	fU = fR
	goto dC
dp:
	fX = 96
	goto dq
dr:
	fZ = fW
	goto ds
dt:
	f2 = 91
	goto du
dv:
	f4 = f1
	goto dw
dk:
	if f5 != 34 {
		r = t
		w = J
		s = u
		goto c
	}
	f6 = l4 + ai
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	if P == 10 {
		goto dF
	}
	f8 = 110
dG:
	f9 = int32(int64(f8<<(uint(x)%32))+int64(v))<<5 | o
	if uint32(f7) < uint32(f9) {
		goto dH
	}
	ga = f9
dI:
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = ga
	F = J
	goto f
dF:
	f8 = 118
	goto dG
dH:
	ga = f7
	goto dI
dl:
	gd = 120
	goto dm
dn:
	gf = gc
	goto do
i:
	if uint32(l3) < 9 {
		I = G
		goto e
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gA != 46 {
		goto dJ
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if jF != 99 {
		I = G
		goto e
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if jG != 111 {
		I = G
		goto e
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if jH != 109 {
		I = G
		goto e
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if jI != 47 {
		I = G
		goto e
	}
dK:
	gB = 5
	bq = l1 + gB
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+5))
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(jJ+int32(uint32(jK*506832829)>>16)&65534))))
	y = gC
	H = G
	A = base.B2i32(gC == 0)
d:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if A != 0 {
		I = H
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(jL+y<<2)))
	aJ = int32(uint32(aI) >> 16)
	D = int32(uint32(aI&128) >> 7)
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = aI & 31
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+K))))
	E = y + 1
	if aI&65280|base.B2i32(uint32(l3-gB) < uint32(K)) != 0 {
		y = E
		A = D
		goto d
	}
	jM = *(*int32)(unsafe.Add(a, uint32(br)+164))
	gD = K << 2
	jN = *(*int32)(unsafe.Add(a, uint32(br+gD)+32))
	gE = jM + jN + K*aJ
	gF = K + bq
	am = 0
dL:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	gG = am + bq
	if uint32(gF-4) < uint32(gG) {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(gG)))
	jP = *(*int32)(unsafe.Add(a, uint32(gE+am)))
	if jO != jP {
		goto u
	}
	am = am + 4
	goto dL
cB:
	if base.B2i32(aD == 44)|base.B2i32(aD == 101)|base.B2i32(aD == 115) != 0 {
		goto cC
	}
	G = aj
	goto i
dM:
	bm = bi
	aH = bk
	bn = bj
dN:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(gl) <= uint32(aH) {
		goto v
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if jw != jx {
		goto v
	}
	bo = 1
	bm = bm + bo
	aH = aH + bo
	bn = bn - bo
	goto dN
p:
	goto dM
dO:
	if bn != 0 {
		V = al
		Z = ak
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bp != 194 {
		goto dP
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aF+Q))))
	gt = 102
	gu = 8
	gv = jA
dQ:
	gw = l4 + gm + gu
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = int32(int64(gt<<(uint(gv)%32))+int64(gn))<<5 | Q
	if uint32(gx) < uint32(gy) {
		goto dR
	}
	gz = gy
dS:
	*(*int32)(unsafe.Add(a, uint32(gw))) = gz
	V = al
	Z = ak
	gk = 1
	goto h
v:
	goto dO
dP:
	gq = Q + 2
	if uint32(l3) <= uint32(gq) {
		V = al
		Z = ak
		goto h
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+gq))))
	if jy != 32 {
		V = al
		Z = ak
		goto h
	}
	if bp == 115 {
		goto dT
	}
	gr = 13
dU:
	if bp == 101 {
		goto dV
	}
	gs = gr
dW:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aF+Q))))
	gt = gs
	gu = 12
	gv = jz
	goto dQ
dT:
	gr = 7
	goto dU
dV:
	gs = 18
	goto dW
dR:
	gz = gx
	goto dS
dJ:
	if gA != 32 {
		I = G
		goto e
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if jB != 116 {
		I = G
		goto e
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if jC != 104 {
		I = G
		goto e
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if jD != 101 {
		I = G
		goto e
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if jE != 32 {
		I = G
		goto e
	}
	goto dK
dX:
	an = am
dY:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	gH = an + bq
	if uint32(gF) <= uint32(gH) {
		goto w
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(gE+an))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if jQ != jR {
		goto w
	}
	an = an + 1
	goto dY
u:
	goto dX
dZ:
	if K != an {
		y = E
		A = D
		goto d
	}
	bt = K + 5
	gI = l4 + bt<<2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if jS == 32 {
		goto d0
	}
	gK = 72
d1:
	gL = int32(int64(gK<<(uint(bs)%32))+int64(aJ))<<5 | K
	if uint32(gJ) < uint32(gL) {
		goto d2
	}
	gM = gL
d3:
	*(*int32)(unsafe.Add(a, uint32(gI))) = gM
	L = 1
	if uint32(l3) <= uint32(bt) {
		y = E
		H = L
		A = D
		goto d
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(jT != 32)|base.B2i32(uint32(l3) <= uint32(K+8)) != 0 {
		y = E
		H = L
		A = D
		goto d
	}
	S = l1 + bt
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if jU != 32 {
		y = E
		H = L
		A = D
		goto d
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if jV != 111 {
		y = E
		H = L
		A = D
		goto d
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if jW != 102 {
		y = E
		H = L
		A = D
		goto d
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	if jX != 32 {
		y = E
		H = L
		A = D
		goto d
	}
	aK = l4 + gD
	gN = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	gO = int32(int64(int32(62)<<(uint(bs)%32))+int64(aJ))<<5 | K
	if uint32(gN) < uint32(gO) {
		goto d4
	}
	gP = gO
d5:
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = gP
	if uint32(l3) <= uint32(K+12) {
		y = E
		H = L
		A = D
		goto d
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if jY != 116 {
		y = E
		H = L
		A = D
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if jZ != 104 {
		y = E
		H = L
		A = D
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	if j0 != 101 {
		y = E
		H = L
		A = D
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+7)))
	if j1 != 32 {
		y = E
		H = L
		A = D
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	gR = int32(int64(int32(73)<<(uint(bs)%32))+int64(aJ))<<5 | K
	if uint32(gQ) < uint32(gR) {
		goto d6
	}
	gS = gR
d7:
	*(*int32)(unsafe.Add(a, uint32(aK)+52)) = gS
	y = E
	H = L
	A = D
	goto d
w:
	goto dZ
d0:
	gK = 41
	goto d1
d2:
	gM = gJ
	goto d3
d4:
	gP = gN
	goto d5
d6:
	gS = gQ
	goto d7
d8:
	by = bu
	aM = bw
	bz = bv
d9:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(gV) <= uint32(aM) {
		goto x
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if j5 != j6 {
		goto x
	}
	bA = 1
	by = by + bA
	aM = aM + bA
	bz = bz - bA
	goto d9
m:
	goto d8
ea:
	if bz != 0 {
		c = f
		e = g
		goto a
	}
	gX = 9
	goto l
x:
	goto ea
I:
	g0 = gY
	goto J
N:
	hD = l4 + W<<2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	if B == 10 {
		goto eb
	}
	hF = 113
ec:
	hG = int32(int64(hF<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hE) < uint32(hG) {
		goto ed
	}
	hH = hG
ee:
	*(*int32)(unsafe.Add(a, uint32(hD))) = hH
	n = z
	goto b
M:
	hy = l4 + W<<2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if B == 10 {
		goto ef
	}
	hA = 94
eg:
	hB = int32(int64(hA<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hz) < uint32(hB) {
		goto eh
	}
	hC = hB
ei:
	*(*int32)(unsafe.Add(a, uint32(hy))) = hC
	n = z
	goto b
O:
	hp = l4 + W<<2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if B == 10 {
		goto ej
	}
	hr = 112
ek:
	hs = int32(int64(hr<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hq) < uint32(hs) {
		goto el
	}
	ht = hs
em:
	*(*int32)(unsafe.Add(a, uint32(hp))) = ht
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if j9 != 32 {
		c = f
		d = z
		e = g
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if B == 10 {
		goto en
	}
	hv = 107
eo:
	hw = int32(int64(hv<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hu) < uint32(hw) {
		goto ep
	}
	hx = hw
eq:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hx
	n = z
	goto b
P:
	hg = l4 + W<<2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if B == 10 {
		goto er
	}
	hi = 101
es:
	hj = int32(int64(hi<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hh) < uint32(hj) {
		goto et
	}
	hk = hj
eu:
	*(*int32)(unsafe.Add(a, uint32(hg))) = hk
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if j8 != 32 {
		c = f
		d = z
		e = g
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if B == 10 {
		goto ev
	}
	hm = 114
ew:
	hn = int32(int64(hm<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hl) < uint32(hn) {
		goto ex
	}
	ho = hn
ey:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ho
	n = z
	goto b
L:
	g7 = l4 + W<<2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if B == 10 {
		goto ez
	}
	g9 = 87
eA:
	ha = int32(int64(g9<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(g8) < uint32(ha) {
		goto eB
	}
	hb = ha
eC:
	*(*int32)(unsafe.Add(a, uint32(g7))) = hb
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if j7 != 62 {
		c = f
		d = z
		e = g
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if B == 10 {
		goto eD
	}
	hd = 97
eE:
	he = int32(int64(hd<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hc) < uint32(he) {
		goto eF
	}
	hf = he
eG:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hf
	n = z
	goto b
K:
	g2 = l4 + W<<2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if B == 10 {
		goto eH
	}
	g4 = 68
eI:
	g5 = int32(int64(g4<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(g3) < uint32(g5) {
		goto eJ
	}
	g6 = g5
eK:
	*(*int32)(unsafe.Add(a, uint32(g2))) = g6
	n = z
	goto b
eH:
	g4 = 4
	goto eI
eJ:
	g6 = g3
	goto eK
ez:
	g9 = 66
	goto eA
eB:
	hb = g8
	goto eC
eD:
	hd = 69
	goto eE
eF:
	hf = hc
	goto eG
er:
	hi = 79
	goto es
et:
	hk = hh
	goto eu
ev:
	hm = 88
	goto ew
ex:
	ho = hl
	goto ey
ej:
	hr = 99
	goto ek
el:
	ht = hq
	goto em
en:
	hv = 58
	goto eo
ep:
	hx = hu
	goto eq
ef:
	hA = 74
	goto eg
eh:
	hC = hz
	goto ei
eb:
	hF = 78
	goto ec
ed:
	hH = hE
	goto ee
Q:
	if hI != 34 {
		c = f
		d = z
		e = g
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if B == 10 {
		goto eL
	}
	hK = 105
eM:
	hL = int32(int64(hK<<(uint(l)%32))+int64(k))<<5 | h
	if uint32(hJ) < uint32(hL) {
		goto eN
	}
	hM = hL
eO:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = hM
	n = z
	goto b
eL:
	hK = 104
	goto eM
eN:
	hM = hJ
	goto eO
R:
	hO = 108
	goto S
T:
	hQ = hN
	goto U
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, gv, d, al, gw, gx, gy, dx, a6, gz, gA, bP, dy, dz, gB, gC int32
	var gD, F, dA, dB, gE, a7, dC, gF, r, dD, dE, gG, dF, a8, gH, dG int32
	var a9, gI, dH, dI, ba, gJ, Z, aa, az, dJ, gK, bb, bQ, gL, dK, dL int32
	var dM, dN, bR, dO, bS, am, an, bc, dP, gM, dQ, dR, bd, dS, dT, dU int32
	var aA, dV, dW, gN, dX, dY, dZ, bT, be, bf, d0, bU, d1, bg, bV, bh int32
	var bW, gO, d2, d3, d4, bX, bi, bY, bZ, d5, d6, b0, d7, d8, d9, ea int32
	var eb, ec, gP, ed, ee, b1, bj, b2, b3, ef, eg, b4, eh, ei, ej, ek int32
	var el, em, gQ, en, eo, ep, gR, gS, eq, gT, Q, gU, gV, gW, gX, gY int32
	var b5, gZ, bk, J, er, es, et, g0, b6, b7, eu, ev, g1, g2, ew, ex int32
	var g3, g4, ey, R, g5, g6, g7, g8, g9, b8, ha, ez, b9, ao, hb, aB int32
	var eA, eB, eC, hc, ca, S, D, K, ab, ac, aC, bl, aD, aE, cb, ap int32
	var bm, eD, hd, eE, eF, cc, eG, eH, eI, eJ, he, hf, eK, eL, eM, hg int32
	var hh, eN, v, hi, hj, hk, hl, hm, cd, hn, eO, ho, w, eP, eQ, eR int32
	var hp, hq, ce, eS, bn, bo, hr, cf, eT, hs, bp, ht, aF, hu, eU, eV int32
	var hv, eW, cg, eX, hw, bq, hx, eY, hy, eZ, hz, hA, hB, e0, hC, hD int32
	var e1, ad, hE, hF, hG, hH, hI, ch, hJ, hK, c, ci, hL, hM, hN, cj int32
	var hO, f, hP, aq, j, hQ, ae, ck, e2, hR, e3, hS, hT, e4, cl, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, aG, h8, cm int32
	var h9, ia, cn, af, e5, ar, L, aH, e6, co, aI, ib, e7, e8, e9, ic int32
	var id, fa, cp, fb, ie, cq, aJ, cr, ig, fc, ih, fd, as, ii, fe, br int32
	var bs, ij, cs, ff, ik, fg, ct, cu, at, cv, il, im, fh, in, fi, fj int32
	var cw, io, ip, iq, ir, bt, bu, cx, cy, fk, au, cz, bv, is, bw, aK int32
	var it, iu, aL, fl, iv, aM, aN, iw, ix, fm, iy, fn, iz, iA, iB, iC int32
	var fo, aO, aP, cA, cB, cC, iD, aQ, iE, bx, aR, iF, iG, aS, by, fp int32
	var fq, iH, aT, iI, fr, cD, cE, bz, fs, iJ, ft, cF, p, cG, iK, q int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, cH, cI, fu, cJ, i3, bA, cK, i4, i5, i6, cL, fv, i7, i8 int32
	var i9, ja, fw, jb, jc, jd, je, jf, cM, cN, fx, fy, fz, cO, fA, fB int32
	var fC, jg, jh, fD, ji, jj, jk, jl, jm, jn, fE, jo, fF, jp, jq, jr int32
	var js, jt, ju, fG, jv, bB, jw, jx, fH, jy, cP, bC, fI, bD, cQ, jz int32
	var jA, cR, cS, cT, fJ, fK, fL, fM, fN, jB, jC, jD, fO, jE, jF, jG int32
	var T, jH, jI, fP, jJ, jK, fQ, jL, jM, cU, jN, jO, N, aU, aV, U int32
	var aW, fR, jP, jQ, fS, jR, jS, jT, jU, jV, x, A, G, H, O, s int32
	var jW, jX, jY, jZ, j0, e, bE, cV, cW, y, j1, bF, j2, j3, j4, j5 int32
	var j6, j7, bG, j8, t, j9, n, aX, cX, ka, cY, aY, kb, cZ, kc, kd int32
	var fT, aZ, ke, c0, kf, B, a0, kg, fU, a1, kh, fV, fW, bH, c1, z int32
	var ki, kj, av, l, V, c2, C, kk, kl, km, kn, fX, ko, kp, kq, c3 int32
	var kr, ks, c4, kt, ku, c5, kv, kw, c6, kx, ky, fY, ag, c7, fZ, kz int32
	var c8, kA, c9, kB, f0, da, k, g, db, a2, W, f1, aw, X, dc, a3 int32
	var ah, ai, ax, dd, de, aj, f2, f3, f4, f5, kC, f6, kD, bI, f7, f8 int32
	var f9, ga, gb, df, gc, dg, dh, di, bJ, gd, dj, dk, ak, ge, kE, kF int32
	var kG, kH, kI, gf, kJ, kK, kL, kM, kN, kO, bK, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, gg, a4, gh, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, h, i int32
	var gi, gj, ll, a5, bL, lm, ln, lo, lp, lq, I, dl, dm, P, lr, bM int32
	var bN, gk, ls, lt, lu, lv, gl, gm, lw, lx, gn, ay, dn, ly, lz, u int32
	var E, o, do, gp, dp, dq, gq, dr, ds, dt, bO, gr, du, dv, lA, gs int32
	var lB, lC, lD, lE, lF, lG, lH, gt, gu int32
	var lI, dw, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int64
	Y = 0
	gv = m.G0
	d = gv - 336
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = 8398506
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = Y
	al = d + 144
	if l1 != 0 {
		goto ay
	}
	a6 = -1
az:
	*(*int32)(unsafe.Add(a, uint32(al))) = a6
	if l2 != 0 {
		goto aA
	}
	if a6 != -1 {
		goto aB
	}
aC:
	base.MemoryFill(m, d+152, int32(0), int32(144))
K:
	*(*int32)(unsafe.Add(a, uint32(al)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(al)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+156)) = l4
	*(*int32)(unsafe.Add(a, uint32(al)+152)) = l3
	gA = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = gA
	switch l4 {
	case 0:
		I = l0
		dl = 8391587
		dm = l4
		P = d
		goto t
	case 1:
		goto aD
	default:
	}
	bP = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dy&2097152 != 0 {
		goto aE
	}
	dz = 0
	m.StepsLeft = b - 1
	gB = Fn3406(m, l0, d+144, dz, dz, d+328, d+324, d+320)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = gB
	dA = gD
aF:
	if dA&8192 != 0 {
		b5 = bP
		goto u
	}
	dB = d + 144
	gE = m.G0
	a7 = gE - 16
	m.G0 = a7
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dC&16779264 != 0 {
		Q = Y
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dB)+156))
	if uint32(gF) < 512 {
		Q = Y
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(dB)+152))
	dD = 0
	dE = 100
	if base.B2i32(r&3 == dD)|0 == dD {
		goto aG
	}
	Z = r
	aa = dE
	az = 1
l:
	if az == 0 {
		goto L
	}
	dJ = 0
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(dJ == gK)|base.B2i32(uint32(aa) < 4) == dJ {
		goto aH
	}
	dO = Z
	bS = aa
aI:
	if bS == 0 {
		goto L
	}
	am = dO
	an = bS
i:
	bc = am
	dP = an
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if 0 == gM {
		goto aK
	}
	dQ = 1
	dR = dP - dQ
	if dR != 0 {
		bc = bc + dQ
		dP = dR
		goto aJ
	}
L:
	bd = 0
aL:
	dS = 0
	if base.B2i32(bd == dS)|base.B2i32(uint32(bd) < uint32(r+8)) == dS {
		goto aM
	}
aN:
	dT = dC & 1040
	dU = r + 148
	aA = Y
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = -1
	if aA == 8 {
		bU = dV
		goto v
	}
	dW = aA + dU
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	dX = gN - 9
	if int32(1)<<(uint(dX)%32)&8388639 != 0 {
		goto aP
	}
	dY = 0
aQ:
	if dY == 0 {
		goto aR
	}
	aA = aA + 1
	goto aO
ay:
	m.StepsLeft = b - 1
	gw = Fn9330(m, l1, 1, al, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if gw != 0 {
		goto aS
	}
	dx = gy
aT:
	a6 = dx
	goto az
a:
	m.StepsLeft = b
	return 0
aS:
	dx = -1
	goto aT
aA:
	base.MemoryCopy(m, d+152, l2, int32(144))
	goto K
aB:
	m.StepsLeft = b - 1
	gz = Fn26077(m, a6, d+152)
	a = m.M
	b = m.StepsLeft
	if gz != -1 {
		goto K
	}
	goto aC
c:
	do = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if do == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	gp = Fn26286(m, do)
	a = m.M
	b = m.StepsLeft
	if uint32(gp) < 4 {
		goto w
	}
	dp = do + gp - 3
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if base.B2i32(dq == 0)|base.B2i32(dq != gq) != 0 {
		du = dq
		dv = gq
		goto M
	}
	dr = dp + 1
	ds = 9061379
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if bO == 0 {
		du = bO
		dv = dt
		goto M
	}
	gr = 1
	if bO == dt {
		dr = dr + gr
		ds = ds + gr
		goto aU
	}
	du = bO
	dv = dt
M:
	if du-dv != 0 {
		goto w
	}
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(lA)
w:
	gs = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if gs&1024 == 0 {
		goto N
	}
	if gs&16 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	lB = Fn3422(m, u, 8947519, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB != -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+332)) = -1
O:
	lD = *(*int32)(unsafe.Add(a, uint32(o)+324))
	*(*int32)(unsafe.Add(a, uint32(o))) = lD
	m.StepsLeft = b - 1
	lE = Fn3422(m, u, 8534201, o)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE != -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o)+332)) = -1
N:
	m.StepsLeft = b - 1
	Fn9526(m, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3405(m, o+144)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+332))
	m.G0 = o + 336
	if gt != 0 {
		goto aV
	}
	gu = E
aW:
	m.StepsLeft = b
	return gu
t:
	lr = m.G0
	bM = lr - 16
	m.G0 = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if bN&1040 != 0 {
		goto aX
	}
	if bN&2048 != 0 {
		goto aY
	}
	gm = 0
	if bN&16777216 == gm {
		ay = gm
		goto m
	}
	m.StepsLeft = b - 1
	lw = Fn3422(m, I, 8931330, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == -1 {
		goto aZ
	}
	gn = 1
a0:
	ay = gn
m:
	m.G0 = bM + 16
	*(*int32)(unsafe.Add(a, uint32(P)+332)) = ay
	dn = 1
	if ay != 0 {
		u = I
		E = dn
		o = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = dl
	m.StepsLeft = b - 1
	ly = Fn3422(m, I, 8534201, P+16)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly != -1 {
		u = I
		E = dn
		o = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+332)) = -1
	u = I
	E = dn
	o = P
	goto c
aD:
	I = l0
	dl = 9016495
	dm = l4
	P = d
	goto t
u:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if gZ&64 != 0 {
		b8 = b5
		goto P
	}
	bk = m.G0
	J = bk + -64
	m.G0 = J
	er = d + 144
	es = *(*int32)(unsafe.Add(a, uint32(er)+152))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if et&16779264 != 0 {
		goto a1
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(er)+156))
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = dw
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = dw
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = dw
	b6 = 0
	m.StepsLeft = b - 1
	b7 = Fn3410(m, bk+-4, es+g0, bk+-32, b6)
	a = m.M
	b = m.StepsLeft
	if b7 == b6 {
		R = b6
		goto n
	}
	eu = et & 1040
	if eu != 0 {
		goto a2
	}
	if b7 == 1 {
		goto a3
	}
	ex = 9057562
a4:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ex
	m.StepsLeft = b - 1
	g3 = Fn3422(m, l0, 8830552, bk+-48)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if g3 == -1 {
		goto a5
	}
	ey = 1
a6:
	R = ey
n:
	m.G0 = J - -64
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if g5&1 != 0 {
		goto a7
	}
a8:
	if R == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	g8 = Fn3427(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 != 0 {
		u = l0
		E = R
		o = d
		goto c
	}
	b8 = R
P:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if ha&8 != 0 {
		cd = b8
		goto Q
	}
	ez = d + 144
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	ao = 0
	hb = m.G0
	aB = hb - 16
	m.G0 = aB
	if F == ao {
		v = ao
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eA&16779264 != 0 {
		v = ao
		goto d
	}
	eB = eA & 1040
	eC = *(*int32)(unsafe.Add(a, uint32(ez)+152))
	hc = *(*int32)(unsafe.Add(a, uint32(ez)+156))
	ca = eC + hc
	D = eC
	ab = ao
	aC = ao
	aD = ao
	S = D
	K = ab
	ac = aC
	bl = aD
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) < uint32(ca) {
		goto ba
	}
	eJ = 0
	if base.B2i32(ac == eJ)|base.B2i32(uint32(bl) < 2) != 0 {
		v = eJ
		goto d
	}
bb:
	if eB != 0 {
		goto bc
	}
	if b9 != 0 {
		goto bd
	}
	eL = 9104394
be:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = eL
	if b9 != 0 {
		goto bf
	}
	eM = 9104394
bg:
	*(*int32)(unsafe.Add(a, uint32(aB))) = eM
	m.StepsLeft = b - 1
	hg = Fn3422(m, l0, 8422791, aB)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == -1 {
		goto bh
	}
	eN = 1
bi:
	v = eN
d:
	m.G0 = aB + 16
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hi&1 != 0 {
		goto bj
	}
bk:
	if v == 0 {
		goto bl
	}
	m.StepsLeft = b - 1
	hl = Fn3427(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if hl != 0 {
		u = l0
		E = v
		o = d
		goto c
	}
	cd = v
Q:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if hn&128 != 0 {
		ch = cd
		goto x
	}
	eO = d + 144
	ho = m.G0
	w = ho - 16
	m.G0 = w
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eP&16779264 != 0 {
		goto o
	}
	eQ = eP & 1040
	eR = 0
	hp = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(hp)
	hq = *(*int32)(unsafe.Add(a, uint32(eO)+156))
	ce = *(*int32)(unsafe.Add(a, uint32(eO)+152))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ce
	eS = hq + ce
	bn = eR
	bo = eR
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if eS-hr < 4 {
		goto y
	}
	cf = w + 12
	eT = w + 8
	hs = *(*int32)(unsafe.Add(a, uint32(cf)))
	bp = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ht + 4
	if bp != -1 {
		goto bm
	}
	aF = -1
bn:
	hu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hu != 0 {
		goto o
	}
	if aF == -1 {
		goto bo
	}
	eU = 0
bp:
	if eU != 0 {
		goto y
	}
	if aF == 0 {
		goto bq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = hv + aF
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eW
	if eS-eW < 4 {
		goto y
	}
	cg = w + 12
	eX = w + 8
	hw = *(*int32)(unsafe.Add(a, uint32(cg)))
	bq = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = hx + 4
	if bq != -1 {
		goto br
	}
	eY = -1
bs:
	hy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hy|base.B2i32(aF != eY) != 0 {
		goto o
	}
	bo = bo + 1
	goto R
aE:
	F = bP
	dA = dy
	goto aF
h:
	m.G0 = a7 + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gU&1 != 0 {
		goto bt
	}
bu:
	if Q == 0 {
		b5 = bP
		goto u
	}
	m.StepsLeft = b - 1
	gX = Fn3427(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		u = l0
		E = Q
		o = d
		goto c
	}
	b5 = Q
	goto u
S:
	Q = 0
	goto h
aG:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if gG == 0 {
		goto bv
	}
	dF = 99
	a8 = r + 1
	if base.B2i32(a8&3 == 0)|0 != 0 {
		Z = a8
		aa = dF
		az = 1
		goto l
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if gH == 0 {
		am = a8
		an = dF
		goto i
	}
	dG = 98
	a9 = r + 2
	if base.B2i32(a9&3 == 0)|0 != 0 {
		Z = a9
		aa = dG
		az = 1
		goto l
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gI == 0 {
		am = a9
		an = dG
		goto i
	}
	dH = 3
	dI = 97
	ba = r + dH
	if base.B2i32(ba&dH == 0)|0 != 0 {
		Z = ba
		aa = dI
		az = 1
		goto l
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if gJ == 0 {
		am = ba
		an = dI
		goto i
	}
	Z = r + 4
	aa = 96
	az = 1
	goto l
bv:
	am = r
	an = dE
	goto i
aH:
	bb = Z
	bQ = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bb)))
	dK = gL ^ 0
	dL = -2139062144
	if (16843008-dK|dK)&dL != dL {
		am = bb
		an = bQ
		goto i
	}
	dM = 4
	dN = bb + dM
	bR = bQ - dM
	if 3 < uint32(bR) {
		bb = dN
		bQ = bR
		goto bw
	}
	dO = dN
	bS = bR
	goto aI
aK:
	bd = bc
	goto aL
aM:
	lI = *(*int64)(unsafe.Add(a, uint32(bd-7)))
	if lI == 13842196066232111 {
		goto S
	}
	goto aN
v:
	d1 = 0
	bg = d1
	bV = d1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == 512 {
		goto by
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bg+r))))
	bg = bg + 1
	bV = bV + gT
	goto bx
z:
	bU = bT
	goto v
bz:
	if bf != 0 {
		bU = dV
		goto v
	}
	goto z
aP:
	dY = base.B2i32(uint32(dX) <= 23)
	goto aQ
aR:
	dZ = 0
	bT = dZ
	be = dZ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 8-aA {
		goto z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+dW))))
	if bf&248 == 48 {
		goto bB
	}
	d0 = bf - 9
	if base.B2i32(23 < uint32(d0))|base.B2i32(int32(1)<<(uint(d0)%32)&8388639 == 0) != 0 {
		goto bz
	}
	goto z
bB:
	bT = (bf-48)&255 | bT<<3
	be = be + 1
	goto bA
by:
	bh = 0
	bW = bV
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != 8 {
		goto bD
	}
	if bW+256 != bU {
		goto S
	}
	d2 = r + 257
	d3 = 9061880
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if d4 == 0 {
		goto bE
	}
	bX = r + 258
	bi = d3
	bY = 7
	bZ = d4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 0
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if base.B2i32(bY == d5)|(base.B2i32(bZ != d6)|base.B2i32(d6 == d5)) != 0 {
		d9 = bi
		ea = bZ
		goto bG
	}
	b0 = 1
	d7 = bi + b0
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if d8 != 0 {
		bX = bX + b0
		bi = d7
		bY = bY - b0
		bZ = d8
		goto bF
	}
	d9 = d7
	ea = 0
bG:
	eb = d9
	ec = ea
bH:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if ec-gP != 0 {
		goto bI
	}
	eo = 3
bJ:
	if dT == 1024 {
		goto bK
	}
	if dT != 0 {
		goto bL
	}
	ep = eo<<5 + 10889568
bM:
	*(*int32)(unsafe.Add(a, uint32(a7))) = ep
	m.StepsLeft = b - 1
	gR = Fn3422(m, l0, 8534201, a7)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if gR == -1 {
		goto bN
	}
	eq = 1
bO:
	Q = eq
	goto h
bD:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(bh+dU))))
	bh = bh + 1
	bW = bW - gO
	goto bC
bE:
	eb = d3
	ec = 0
	goto bH
bI:
	ed = 8564004
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if ee == 0 {
		goto bP
	}
	b1 = r + 258
	bj = ed
	b2 = 7
	b3 = ee
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 0
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if base.B2i32(b2 == ef)|(base.B2i32(b3 != eg)|base.B2i32(eg == ef)) != 0 {
		ej = bj
		ek = b3
		goto bR
	}
	b4 = 1
	eh = bj + b4
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if ei != 0 {
		b1 = b1 + b4
		bj = eh
		b2 = b2 - b4
		b3 = ei
		goto bQ
	}
	ej = eh
	ek = 0
bR:
	el = ej
	em = ek
bS:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em-gQ != 0 {
		goto bT
	}
	en = 2
bU:
	eo = en
	goto bJ
bP:
	el = ed
	em = 0
	goto bS
bT:
	en = 1
	goto bU
bK:
	Q = 1
	goto h
bL:
	ep = 8564106
	goto bM
bN:
	eq = -1
	goto bO
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Q
	gV = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, gV, 9085753, d+128)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto bu
a1:
	R = 0
	goto n
a2:
	if eu == 1024 {
		goto bV
	}
	if b7 == 1 {
		goto bW
	}
	ev = 8581997
bX:
	*(*int32)(unsafe.Add(a, uint32(J))) = ev
	m.StepsLeft = b - 1
	g1 = Fn3422(m, l0, 8523646, J)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 == -1 {
		goto bY
	}
	ew = 1
bZ:
	R = ew
	goto n
bV:
	R = 1
	goto n
bW:
	ev = 8582011
	goto bX
bY:
	ew = -1
	goto bZ
a3:
	ex = 9104394
	goto a4
a5:
	ey = -1
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = R
	g6 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, g6, 9085767, d+112)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto a8
a9:
	b8 = 0
	goto P
ba:
	aE = S + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cb != 10 {
		goto b0
	}
	cc = bl + 1
	if cc == 10 {
		goto b1
	}
	if ac == 0 {
		goto b2
	}
	eI = 0
	if K == ac {
		D = aE
		ab = eI
		aC = K
		aD = cc
		S = D
		K = ab
		ac = aC
		bl = aD
		goto j
	}
	v = eI
	goto d
b0:
	if cb == 44 {
		D = aE
		ab = K + 1
		S = D
		K = ab
		goto j
	}
	if cb != 34 {
		D = aE
		S = D
		goto j
	}
	ap = aE
	bm = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ca) <= uint32(ap) {
		goto b3
	}
	eD = ap + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if hd == 34 {
		goto b4
	}
	eE = 1
	if bm&eE != 0 {
		ap = eD
		bm = eE
		goto T
	}
	eF = ap
b5:
	D = eF
	S = D
	goto j
b4:
	ap = eD
	bm = bm ^ 1
	goto T
b3:
	eF = ca
	goto b5
b1:
	eG = 0
	if uint32(ac) < 2 {
		v = eG
		goto d
	}
	if K == ac {
		goto bb
	}
	v = eG
	goto d
b2:
	eH = 0
	if K != 0 {
		D = aE
		ab = eH
		aC = K
		aD = cc
		S = D
		K = ab
		ac = aC
		bl = aD
		goto j
	}
	v = eH
	goto d
bc:
	if eB == 1024 {
		v = 1
		goto d
	}
	m.StepsLeft = b - 1
	he = Fn3422(m, l0, 8418621, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he == -1 {
		goto b6
	}
	eK = 1
b7:
	v = eK
	goto d
b6:
	eK = -1
	goto b7
bd:
	eL = 9062011
	goto be
bf:
	eM = b9
	goto bg
bh:
	eN = -1
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = v
	hj = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, hj, 9085739, d+96)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto bk
bl:
	cd = 0
	goto Q
x:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if hJ&4 != 0 {
		e = l0
		bE = F
		cV = ch
		cW = l4
		y = d
		goto A
	}
	hK = m.G0
	c = hK - 640
	m.G0 = c
	ci = d + 144
	hL = *(*int32)(unsafe.Add(a, uint32(ci)))
	hM = *(*int32)(unsafe.Add(a, uint32(ci)+152))
	hN = *(*int32)(unsafe.Add(a, uint32(ci)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(c)+636)) = hN
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = hL
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cj
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hO&16779264 != 0 {
		x = l0
		A = cj
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	f = c + 112
	hP = m.G0
	aq = 512
	j = hP - aq
	m.G0 = j
	hQ = 1
	*(*uint8)(unsafe.Add(a, _consts[3])) = uint8(hQ)
	ae = c + 628
	ck = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if e2 == ck {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(hR) < 512 {
		goto U
	}
	base.MemoryCopy(m, j, ck+e2, aq)
	cl = aq
V:
	if cl == -1 {
		cn = -1
		goto W
	}
	lK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lM
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+24)))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(hU)
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+26)))
	*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(hV)
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(hW)
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+30)))
	*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(hX)
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(hY)
	lN = *(*int64)(unsafe.Add(a, uint32(j)+34))
	*(*int64)(unsafe.Add(a, uint32(f)+34)) = lN
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+42)))
	*(*uint16)(unsafe.Add(a, uint32(f)+42)) = uint16(hZ)
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = h7
	aG = 76
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 512 {
		goto b9
	}
	cm = 109
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm != 0 {
		goto cb
	}
	lO = *(*int64)(unsafe.Add(a, uint32(f)))
	if lO != -2226271756974174256 {
		goto X
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if 20 < uint32(h9) {
		goto X
	}
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(f)+32)))
	if uint32(ia) < 21 {
		cn = 0
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	cn = -1
W:
	m.G0 = j + 512
	if cn == -1 {
		x = l0
		A = cj
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	af = c + 104
	e5 = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	L = e5 << (uint(ar) % 32)
	aH = int32(uint32(L)>>2) - e5
	e6 = c + 188
	co = e6
	aI = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == -109 {
		goto Y
	}
	ib = *(*int32)(unsafe.Add(a, uint32(co)))
	if ib == -1 {
		goto Y
	}
	co = co + 4
	aI = aI - 1
	goto cc
p:
	m.G0 = w + 16
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hE&1 != 0 {
		goto cd
	}
ce:
	if ad == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	hH = Fn3427(m, l0, d+332)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH != 0 {
		u = l0
		E = ad
		o = d
		goto c
	}
	ch = ad
	goto x
o:
	ad = 0
	goto p
Z:
	hz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if base.B2i32(bo == 0)|base.B2i32(eZ == hz-ce) != 0 {
		goto o
	}
	if eQ != 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	hC = Fn3422(m, l0, 8831295, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == -1 {
		goto ch
	}
	e1 = 1
ci:
	ad = e1
	goto p
cj:
	eZ = bn << 2
	goto Z
y:
	goto cj
bm:
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.B2i32(bp&251658240 != 0)
	aF = bp&16777215 + bp&1
	goto bn
bo:
	eU = bn | bo
	goto bp
bq:
	eV = bn + 1
	if eV != 10 {
		bn = eV
		goto R
	}
	eZ = 40
	goto Z
br:
	*(*int32)(unsafe.Add(a, uint32(eX))) = base.B2i32(bq&251658240 != 0)
	eY = bq&16777215 + bq&1
	goto bs
cg:
	if eQ == 1024 {
		ad = 1
		goto p
	}
	m.StepsLeft = b - 1
	hA = Fn3422(m, l0, 8830332, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == -1 {
		goto ck
	}
	e0 = 1
cl:
	ad = e0
	goto p
ck:
	e0 = -1
	goto cl
ch:
	e1 = -1
	goto ci
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ad
	hF = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, hF, 9085782, d+80)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto ce
cf:
	ch = 0
	goto x
A:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if j1&64 != 0 {
		bG = cV
		goto aa
	}
	m.StepsLeft = b - 1
	bF = Fn3494(m, e, y+144, 32, bE)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if j3&1 != 0 {
		goto cm
	}
cn:
	if bF == 0 {
		bG = 0
		goto aa
	}
	m.StepsLeft = b - 1
	j6 = Fn3427(m, e, y+332)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 0 {
		u = e
		E = bF
		o = y
		goto c
	}
	bG = bF
aa:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if j8&2 == 0 {
		goto co
	}
	if bG != 0 {
		u = e
		E = bG
		o = y
		goto c
	}
cp:
	I = e
	dl = 8832194
	dm = cW
	P = y
	goto t
e:
	m.G0 = O + 640
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if jW&1 != 0 {
		goto cq
	}
cr:
	if A == 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	jZ = Fn3427(m, x, s+332)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if jZ != 0 {
		u = x
		E = A
		o = s
		goto c
	}
	e = x
	bE = G
	cV = A
	cW = H
	y = s
	goto A
U:
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e3 != -1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
cu:
	cl = -1
	goto V
ct:
	m.StepsLeft = b - 1
	lJ = Fn26085(m, e3, base.I64_extend_i32_s(ck), 0)
	a = m.M
	b = m.StepsLeft
	if lJ == -1 {
		goto cu
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	hT = Fn26086(m, hS, j, aq)
	a = m.M
	b = m.StepsLeft
	if hT != aq {
		goto cv
	}
	e4 = aq
cw:
	cl = e4
	goto V
cv:
	e4 = -1
	goto cw
b9:
	h8 = *(*int32)(unsafe.Add(a, uint32(j+aG)))
	*(*int32)(unsafe.Add(a, uint32(f+aG))) = h8
	aG = aG + 4
	goto b8
cb:
	cm = cm - 1
	goto ca
ab:
	fR = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if fR&1040 == 0 {
		goto cx
	}
	if fR&16 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	jU = Fn3422(m, N, 8731763, 0)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == -1 {
		x = N
		A = -1
		G = aU
		H = aV
		O = U
		s = aW
		goto e
	}
B:
	x = N
	A = 1
	G = aU
	H = aV
	O = U
	s = aW
	goto e
q:
	if bt == -1 {
		goto cy
	}
	bu = 0
	cx = c + 112
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+60))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+30)))
	au = c + 96
	*(*int32)(unsafe.Add(a, uint32(au))) = bu
	cz = c + 104
	bv = int32(1) << (uint(fk) % 32)
	if cy == -2 {
		aL = bu
		goto ac
	}
	is = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bw = cy
	aK = bu
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= bw {
		goto cA
	}
	if aK != 0 {
		aL = aK
		goto ac
	}
cB:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	aL = -1
ac:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aL
	if aL == -1 {
		goto C
	}
	m.StepsLeft = b - 1
	fl = Fn3482(m, aL, bv)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fl
	if fl == 0 {
		goto D
	}
	aM = cy
	aN = 0
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM < 0 {
		fo = bu
		goto ad
	}
	if aN == 10000 {
		goto C
	}
	iw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(iw) <= uint32(aN) {
		goto C
	}
	ix = *(*int32)(unsafe.Add(a, uint32(au)))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(cx)+30)))
	if uint32(aM) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fm)%32))) {
		goto cD
	}
	fn = -1
cE:
	if fn != bv {
		goto D
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cz)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+aM<<2)))
	aM = iA
	aN = aN + 1
	goto cC
cF:
	e7 = 0 - aI
	if aH != 0 {
		goto cG
	}
	if uint32(int32(base.Ui32(int32(67108863))>>(uint(ar)%32))) < uint32(e7) {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+72))
	fa = id
cH:
	cp = fa*aH - aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cp
	if uint32(int32(base.Ui32(int32(16777216))>>(uint(ar)%32))) < uint32(cp) {
		goto cI
	}
	m.StepsLeft = b - 1
	fb = Fn3482(m, cp, L)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fb
	if fb != 0 {
		goto cJ
	}
cK:
	bt = -1
	goto q
Y:
	goto cF
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	bt = -1
	goto q
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	e9 = int32(base.Ui32(int32(67108863)) >> (uint(ar) % 32))
	ic = base.I32_div_u_s(e9, aH)
	if uint32(ic) < uint32(e8) {
		goto E
	}
	if uint32(e7) <= uint32(e9) {
		fa = e8
		goto cH
	}
	goto E
cI:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	bt = -1
	goto q
cJ:
	cq = e6
	aJ = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 109 {
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr < 0 {
		goto ae
	}
	ig = *(*int32)(unsafe.Add(a, uint32(af)))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cr) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fc)%32))) {
		goto cM
	}
	fd = -1
cN:
	if fd == L {
		cq = cq + 4
		aJ = aJ + 1
		goto cL
	}
af:
	iq = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn9526(m, iq)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto cK
cO:
	m.StepsLeft = b - 1
	as = Fn3482(m, 1, L)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if as == 0 {
		goto af
	}
	fe = c + 180
	br = aJ
	bs = Y
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if uint32(ij) <= uint32(bs) {
		cw = br
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(fe)))
	if cs < 0 {
		cw = br
		goto F
	}
	if bs == 10000 {
		goto ag
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cs) <= uint32(int32(base.Ui32(int32(-1))>>(uint(ff)%32))) {
		goto cQ
	}
	fg = -1
cR:
	if fg != L {
		goto G
	}
	ct = aH
	cu = as
	at = br
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct != 0 {
		goto cT
	}
	fe = as + aH<<2
	br = at
	bs = bs + 1
	goto cP
ae:
	goto cO
cM:
	m.StepsLeft = b - 1
	ih = Fn3480(m, ae, (cr+1)<<(uint(fc)%32), int32(int64(ig)+int64(aJ<<(uint(ar)%32))), L)
	a = m.M
	b = m.StepsLeft
	fd = ih
	goto cN
G:
	m.StepsLeft = b - 1
	Fn9526(m, as)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	goto G
cU:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cw
	m.StepsLeft = b - 1
	Fn9526(m, as)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bt = 0
	goto q
F:
	goto cU
cQ:
	m.StepsLeft = b - 1
	ik = Fn3480(m, ae, (cs+1)<<(uint(ff)%32), as+0, L)
	a = m.M
	b = m.StepsLeft
	fg = ik
	goto cR
cT:
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv < 0 {
		cw = at
		goto F
	}
	il = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if uint32(il) <= uint32(at) {
		goto ag
	}
	im = *(*int32)(unsafe.Add(a, uint32(af)))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(cv) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fh)%32))) {
		goto cV
	}
	fi = -1
cW:
	if fi != L {
		goto G
	}
	fj = 1
	ct = ct - fj
	cu = cu + 4
	at = at + fj
	goto cS
cV:
	m.StepsLeft = b - 1
	in = Fn3480(m, ae, (cv+1)<<(uint(fh)%32), int32(int64(im)+int64(at<<(uint(ar)%32))), L)
	a = m.M
	b = m.StepsLeft
	fi = in
	goto cW
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8854629
	N = l0
	aU = F
	aV = l4
	U = c
	aW = d
	goto ab
cA:
	if base.B2i32(9999 < uint32(aK))|base.B2i32(uint32(int32(uint32(is*bv)>>2)) <= uint32(bw)) != 0 {
		goto cB
	}
	it = *(*int32)(unsafe.Add(a, uint32(cz)))
	iu = *(*int32)(unsafe.Add(a, uint32(it+bw<<2)))
	bw = iu
	aK = aK + 1
	goto cz
ad:
	if fo == -1 {
		goto cX
	}
	aO = c + 56
	aP = 0
	cA = c + 104
	cB = c + 112
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+30)))
	aQ = int32(1) << (uint(iD) % 32)
	if cC == -2 {
		aS = aP
		goto ah
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	bx = cC
	aR = aP
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= bx {
		goto cZ
	}
	if aR != 0 {
		aS = aR
		goto ah
	}
c0:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	aS = -1
ah:
	if aS == -1 {
		goto H
	}
	by = int32(uint32(aQ) >> 7)
	fp = by * aS
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = fp
	m.StepsLeft = b - 1
	fq = Fn3482(m, fp, 136)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fq
	if fq == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aT = Fn9586(m, aQ)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if aT == 0 {
		goto c1
	}
	fr = aP
	cD = aP
	cE = aP
	bz = cC
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE != aS {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn9526(m, aT)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	cH = 0
ai:
	if cH == -1 {
		goto c4
	}
	cI = c + 80
	fu = c + 48
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	cJ = c + 56
	i3 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	bA = 124
	cK = i3
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cK == 0 {
		goto aj
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4+bA-58))))
	if i5 != 5 {
		goto c6
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = i6 + bA
	*(*int32)(unsafe.Add(a, uint32(fu))) = cL - 124
	fv = *(*int32)(unsafe.Add(a, uint32(cL-4)))
	if fv < 0 {
		goto aj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.StepsLeft = b - 1
	i8 = Fn3484(m, c+628, c+112, c+104, fv, i7, cI)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	fw = i8
c7:
	if fw == -1 {
		goto c8
	}
	m.StepsLeft = b - 1
	jb = Fn3486(m, c+628, c+112, c+104, c+96, c+80, c+56, 8561267, c - -64)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb != -1 {
		goto c9
	}
da:
	m.StepsLeft = b - 1
	jl = Fn3486(m, c+628, c+112, c+104, c+96, c+80, c+56, 8596735, c - -64)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == -1 {
		goto db
	}
	fE = c - -64
	jo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	fF = Fn3489(m, l0, c+628, c+112, c+104, c+96, c+80, c+56, fE, jo, c+52)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3479(m, fE)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if 0 < fF {
		T = fF
		goto f
	}
ak:
	m.StepsLeft = b - 1
	jr = Fn3486(m, c+628, c+112, c+104, c+96, c+80, c+56, 8596707, c - -64)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr == -1 {
		goto dc
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	fG = Fn3489(m, l0, c+628, c+112, c+104, c+96, c+80, c+56, c - -64, ju, c+52)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if 0 < fG {
		T = fG
		goto f
	}
al:
	bB = 0
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(jw) <= uint32(bB) {
		goto I
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fH = jx + bB*136
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+66)))
	cP = 21687420
	bC = 0
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC != 6 {
		goto df
	}
	bB = bB + 1
	goto dd
D:
	iB = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn9526(m, iB)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fo = -1
	goto ad
C:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	goto D
cD:
	m.StepsLeft = b - 1
	iy = Fn3480(m, c+628, (aM+1)<<(uint(fm)%32), int32(int64(ix)+int64(aN<<(uint(fk)%32))), bv)
	a = m.M
	b = m.StepsLeft
	fn = iy
	goto cE
am:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn9526(m, jN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if cU != -1 {
		x = l0
		A = cU
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	N = l0
	aU = F
	aV = l4
	U = c
	aW = d
	goto ab
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8854613
	cU = -1
	goto am
an:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn9526(m, jL)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cU = fQ
	goto am
c1:
	i1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.StepsLeft = b - 1
	Fn9526(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	cH = -1
	goto ai
H:
	cH = -1
	goto ai
cZ:
	if base.B2i32(9999 < uint32(aR))|base.B2i32(uint32(int32(uint32(iE*aQ)>>2)) <= uint32(bx)) != 0 {
		goto c0
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+bx<<2)))
	bx = iG
	aR = aR + 1
	goto cY
ao:
	iY = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.StepsLeft = b - 1
	Fn9526(m, iY)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, aT)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	goto H
c3:
	if 9999 < uint32(fr) {
		goto ao
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+30)))
	if uint32(bz) <= uint32(int32(base.Ui32(int32(-1))>>(uint(fs)%32))) {
		goto dg
	}
	ft = -1
dh:
	if ft != aQ {
		goto ao
	}
	cF = by
	p = aT
	cG = cD
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cF != 0 {
		goto dj
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cA)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+bz<<2)))
	fr = by + 1
	cD = cD + by*136
	cE = cE + 1
	bz = iW
	goto c2
dg:
	m.StepsLeft = b - 1
	iJ = Fn3480(m, c+628, (bz+1)<<(uint(fs)%32), aT+0, aQ)
	a = m.M
	b = m.StepsLeft
	ft = iJ
	goto dh
dj:
	iK = *(*int32)(unsafe.Add(a, uint32(aO)))
	q = iK + cG
	base.MemoryCopy(m, q, p, int32(64))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+64)))
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(iL)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+66)))
	*(*uint8)(unsafe.Add(a, uint32(q)+66)) = uint8(iM)
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+67)))
	*(*uint8)(unsafe.Add(a, uint32(q)+67)) = uint8(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(p)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = iQ
	lP = *(*int64)(unsafe.Add(a, uint32(p)+80))
	*(*int64)(unsafe.Add(a, uint32(q)+80)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(p)+88))
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = lQ
	iR = *(*int32)(unsafe.Add(a, uint32(p)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = iR
	lR = *(*int64)(unsafe.Add(a, uint32(p)+100))
	*(*int64)(unsafe.Add(a, uint32(q)+104)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(p)+108))
	*(*int64)(unsafe.Add(a, uint32(q)+112)) = lS
	iS = *(*int32)(unsafe.Add(a, uint32(p)+116))
	*(*int32)(unsafe.Add(a, uint32(q)+120)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(p)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+124)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(p)+124))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = iU
	cF = cF - 1
	p = p + 128
	cG = cG + 136
	goto di
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8394833
	fQ = -1
	goto an
ap:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn9526(m, jJ)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fQ = fP
	goto an
aj:
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	m.StepsLeft = b - 1
	Fn3479(m, cI)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	fw = 0
	goto c7
c6:
	bA = bA + 136
	cK = cK - 1
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8626761
	fP = -1
	goto ap
f:
	m.StepsLeft = b - 1
	Fn3479(m, c - -64)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3479(m, c+80)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fP = T
	goto ap
aq:
	T = 1
	goto f
c9:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	je = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(jd*je) < 17 {
		goto ar
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cM = jf
	cN = 8721503
	fx = 17
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if fy == fz {
		goto dl
	}
	fB = fy - fz
dm:
	if fB != 0 {
		goto ar
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fC&1040 == 0 {
		goto dn
	}
	fD = 1
	if fC&16 == 0 {
		T = fD
		goto f
	}
	m.StepsLeft = b - 1
	ji = Fn3422(m, l0, 8567325, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji == -1 {
		x = l0
		A = -1
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	T = fD
	goto f
ar:
	m.StepsLeft = b - 1
	Fn3479(m, c - -64)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto da
dl:
	cO = 1
	fA = fx - cO
	if fA != 0 {
		cM = cM + cO
		cN = cN + cO
		fx = fA
		goto dk
	}
	fB = 0
	goto dm
dn:
	m.StepsLeft = b - 1
	jg = Fn3422(m, l0, 8995103, 0)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg == -1 {
		x = l0
		A = -1
		G = F
		H = l4
		O = c
		s = d
		goto e
	}
	goto aq
db:
	jn = *(*int32)(unsafe.Add(a, _consts[4]))
	if jn == 71 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8575894
	goto ak
dc:
	jt = *(*int32)(unsafe.Add(a, _consts[4]))
	if jt == 71 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8575894
	goto al
do:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8575919
	T = -1
	goto f
I:
	goto do
df:
	fI = bC * 48
	bD = cP
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bD-20)))
	if cQ == 0 {
		cP = cP + 48
		bC = bC + 1
		goto de
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if jz != jy {
		goto as
	}
	m.StepsLeft = b - 1
	jA = Fn26286(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = cQ
	cS = fH
	cT = jA + 1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		goto dr
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if fJ != fK {
		goto ds
	}
	fL = 1
	cR = cR + fL
	cS = cS + 2
	cT = cT - fL
	goto dq
as:
	bD = bD + 4
	goto dp
at:
	if fM != 0 {
		goto as
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fN&1040 == 0 {
		goto dt
	}
	fO = 1
	if fN&16 == 0 {
		T = fO
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jE
	m.StepsLeft = b - 1
	jF = Fn3422(m, l0, 8523646, c+32)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != -1 {
		T = fO
		goto f
	}
	goto I
ds:
	fM = fJ&255 - fK
	goto at
dr:
	fM = 0
	goto at
dt:
	jB = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	m.StepsLeft = b - 1
	jC = Fn3422(m, l0, 8533088, c+16)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC != -1 {
		goto aq
	}
	goto I
cx:
	m.StepsLeft = b - 1
	jP = Fn3422(m, N, 8447384, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP == -1 {
		x = N
		A = -1
		G = aU
		H = aV
		O = U
		s = aW
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(U)+52))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if jR == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	m.StepsLeft = b - 1
	jS = Fn3422(m, N, 8533822, U)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS != -1 {
		goto B
	}
	x = N
	A = -1
	G = aU
	H = aV
	O = U
	s = aW
	goto e
cq:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = A
	jX = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, jX, 9085797, s - -64)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto cr
cs:
	e = x
	bE = G
	cV = 0
	cW = H
	y = s
	goto A
cm:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = bF
	j4 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, j4, 9085811, y+48)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto cn
co:
	t = 0
	j9 = m.G0
	n = j9 - 208
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aX = n + 24
	cX = y + 144
	base.MemoryCopy(m, aX, cX, int32(176))
	ka = *(*int32)(unsafe.Add(a, uint32(cX)+152))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+156))
	aY = cY
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aY) {
		goto dv
	}
	cZ = base.B2i32(cY != t)
dw:
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = cZ + cZ&base.B2i32(cY&1 == 0)
	m.StepsLeft = b - 1
	kc = Fn3406(m, e, aX, n+204, n+200, n+20, n+16, n+12)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		goto dx
	}
	bL = t
dy:
	lm = *(*int32)(unsafe.Add(a, uint32(n)+204))
	m.StepsLeft = b - 1
	Fn9526(m, lm)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	m.G0 = n + 208
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if lo&1 != 0 {
		goto dz
	}
dA:
	if bL == 0 {
		goto cp
	}
	u = e
	E = bL
	o = y
	goto c
dB:
	aY = aY - 1
	goto du
dv:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka-1+aY))))
	if kb == 0 {
		goto dB
	}
	cZ = aY
	goto dw
dx:
	fT = *(*int32)(unsafe.Add(a, uint32(n)+204))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+200))
	ke = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	kf = m.G0
	B = kf - 224
	m.G0 = B
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	kg = *(*int32)(unsafe.Add(a, uint32(aX)+152))
	fU = *(*int32)(unsafe.Add(a, uint32(aX)+156))
	a1 = fU
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(a1) {
		goto dD
	}
	fV = base.B2i32(fU != 0)
dE:
	if uint32(fV) < 2 {
		a5 = t
		goto r
	}
	fW = 1
	bH = -1
	if aZ == 0 {
		goto dF
	}
	if a0&16384 != 0 {
		da = a0
		k = bH
		g = t
		db = fW
		goto au
	}
	if 715827882 < uint32(aZ) {
		a5 = bH
		goto r
	}
	c1 = aZ * 6
	m.StepsLeft = b - 1
	z = Fn9574(m, c1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if z == 0 {
		goto dG
	}
	av = c1 + z
	l = z
	V = fT
	c2 = aZ
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c2 != 0 {
		goto dI
	}
	ag = B + 48
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	fZ = n + 32
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if fZ != 0 {
		goto dJ
	}
	if c7 != -1 {
		goto dK
	}
dL:
	base.MemoryFill(m, B+56, int32(0), int32(144))
av:
	*(*int32)(unsafe.Add(a, uint32(ag)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = l - z
	*(*int32)(unsafe.Add(a, uint32(ag)+152)) = z
	m.StepsLeft = b - 1
	c8 = Fn3494(m, e, ag, 64, bE)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if c8 != 0 {
		goto dM
	}
	c9 = -1
dN:
	m.StepsLeft = b - 1
	Fn3405(m, ag)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if f0&16779264 != 0 {
		goto dO
	}
	da = f0
	k = c9
	g = z
	db = base.B2i32(c8 == 0)
au:
	if da&16779264 != 0 {
		ak = g
		goto g
	}
	a2 = 0
	W = a2
	f1 = -1
	aw = a2
	X = a2
	dc = fT
	a3 = a2
	ah = t
	ai = a2
	ax = t
	dd = t
	de = t
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != aZ {
		goto dQ
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(df == 0)|base.B2i32(df != gc) != 0 {
		dj = df
		dk = gc
		goto aw
	}
	dg = c0 + 1
	dh = 8398507
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if bJ == 0 {
		dj = bJ
		dk = di
		goto aw
	}
	gd = 1
	if bJ == di {
		dg = dg + gd
		dh = dh + gd
		goto dR
	}
	dj = bJ
	dk = di
aw:
	if dj-dk != 0 {
		goto dS
	}
	ak = g
g:
	h = 0
	i = ak
b:
	if i == 0 {
		a5 = h
		goto r
	}
	gi = h
	gj = i
dT:
	m.StepsLeft = b - 1
	Fn9526(m, gj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	a5 = gi
r:
	m.G0 = B + 224
	bL = a5
	goto dy
dU:
	a1 = a1 - 1
	goto dC
dD:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg-1+a1))))
	if kh == 0 {
		goto dU
	}
	fV = a1
	goto dE
dO:
	gi = base.B2i32(c9 != -1)
	gj = z
	goto dT
dS:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a0&1040 != 0 {
		goto dV
	}
	gf = 1
	if ge == 0 {
		bK = gf
		goto J
	}
	m.StepsLeft = b - 1
	kJ = Fn3431(m, e, 9040275)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	switch kJ + 1 {
	case 0:
		h = k
		i = g
		goto b
	case 1:
		goto dW
	default:
		bK = gf
	}
J:
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ke
	m.StepsLeft = b - 1
	kP = Fn3422(m, e, 8534201, B+32)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == -1 {
		h = k
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = c0
	m.StepsLeft = b - 1
	kR = Fn3422(m, e, 8534028, B+16)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR == -1 {
		h = k
		i = g
		goto b
	}
	if bK == 0 {
		goto dX
	}
dY:
	if aw != 0 {
		goto dZ
	}
d0:
	if ai|ax != 0 {
		goto d1
	}
	gg = 1
d2:
	if a3 != 0 {
		goto d3
	}
	a4 = ax
d4:
	gh = ai | a4 | X | ah
	if base.B2i32(gh == 0)|ai|a4|X != 0 {
		goto d5
	}
d6:
	if de != 0 {
		goto d7
	}
d8:
	if dd == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	lj = Fn3422(m, e, 8665498, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == -1 {
		h = k
		i = g
		goto b
	}
s:
	h = 1
	i = g
	goto b
dF:
	da = a0
	k = bH
	g = t
	db = fW
	goto au
dG:
	m.StepsLeft = b - 1
	Fn3424(m, e, c1)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	a5 = bH
	goto r
dI:
	C = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(C) <= 127 {
		goto d9
	}
	if uint32(C) <= 2047 {
		goto ea
	}
	if uint32(C) <= 65535 {
		goto eb
	}
	if uint32(C) <= 2097151 {
		goto ec
	}
	if uint32(C) <= 67108863 {
		goto ed
	}
	fX = 0
	if base.B2i32(C < fX)|base.B2i32(av-l < 6) != 0 {
		h = fX
		i = z
		goto b
	}
	ko = int32(uint32(C)>>30) | 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ko)
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	kq = kp&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(kq)
	c3 = l + 2
ee:
	kr = *(*int32)(unsafe.Add(a, uint32(V)))
	ks = int32(uint32(kr)>>18)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(ks)
	c4 = c3
ef:
	kt = *(*int32)(unsafe.Add(a, uint32(V)))
	ku = int32(uint32(kt)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c4)+1)) = uint8(ku)
	c5 = c4 + 2
eg:
	kv = *(*int32)(unsafe.Add(a, uint32(V)))
	kw = int32(uint32(kv)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(kw)
	c6 = c5
eh:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	ky = kx&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c6)+1)) = uint8(ky)
	fY = c6 + 2
ei:
	l = fY
	V = V + 4
	c2 = c2 - 1
	goto dH
d9:
	if av-l <= 0 {
		ak = z
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(C)
	fY = l + 1
	goto ei
ea:
	if av-l < 2 {
		ak = z
		goto g
	}
	kk = int32(uint32(C)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kk)
	c6 = l
	goto eh
eb:
	if av-l < 3 {
		ak = z
		goto g
	}
	kl = int32(uint32(C)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kl)
	c5 = l + 1
	goto eg
ec:
	if av-l < 4 {
		ak = z
		goto g
	}
	km = int32(uint32(C)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(km)
	c4 = l
	goto ef
ed:
	if av-l < 5 {
		ak = z
		goto g
	}
	kn = int32(uint32(C)>>24) | 248
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(kn)
	c3 = l + 1
	goto ee
dJ:
	base.MemoryCopy(m, B+56, fZ, int32(144))
	goto av
dK:
	m.StepsLeft = b - 1
	kz = Fn26077(m, c7, B+56)
	a = m.M
	b = m.StepsLeft
	if kz != -1 {
		goto av
	}
	goto dL
dM:
	c9 = c8
	goto dN
dQ:
	aj = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aj == 10 {
		goto ej
	}
	f2 = f1
	f3 = ah
	f4 = ai
	f5 = a3 + ax
ek:
	kC = base.B2i32(aj == 13)
	if aj == 13 {
		goto el
	}
	f6 = f2
em:
	kD = base.B2i32(aj == 133)
	if aj == 133 {
		goto en
	}
	bI = f6
eo:
	f7 = W - bI
	if uint32(aw) < uint32(f7) {
		goto ep
	}
	f8 = aw
eq:
	if uint32(bI+300) < uint32(W) {
		goto er
	}
	f9 = aw
es:
	if aj == 8 {
		goto et
	}
	ga = dd
eu:
	if aj == 27 {
		goto ev
	}
	gb = de
ew:
	W = W + 1
	f1 = bI
	aw = f9
	X = X + kD
	dc = dc + 4
	a3 = kC
	ah = f3
	ai = f4
	ax = f5
	dd = ga
	de = gb
	goto dP
ej:
	f2 = W
	f3 = ah + (a3^-1)&1
	f4 = a3 + ai
	f5 = ax
	goto ek
el:
	f6 = W
	goto em
en:
	bI = W
	goto eo
ep:
	f8 = f7
	goto eq
er:
	f9 = f8
	goto es
et:
	ga = 1
	goto eu
ev:
	gb = 1
	goto ew
dV:
	if a0&16 == 0 {
		goto s
	}
	if ge == 0 {
		goto ax
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if kE&32 == 0 {
		goto s
	}
	if db != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	kF = Fn3425(m, e)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if kF == -1 {
		h = k
		i = g
		goto b
	}
ax:
	m.StepsLeft = b - 1
	kH = Fn3422(m, e, 8607263, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if kH != -1 {
		goto s
	}
	h = k
	i = g
	goto b
dW:
	m.StepsLeft = b - 1
	kL = Fn3431(m, e, 9040292)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	switch kL + 1 {
	case 0:
		h = k
		i = g
		goto b
	case 1:
	default:
		bK = 0
		goto J
	}
	m.StepsLeft = b - 1
	kN = Fn3422(m, e, 9061605, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == -1 {
		h = k
		i = g
		goto b
	}
	bK = 1
	goto J
dX:
	m.StepsLeft = b - 1
	kT = Fn3422(m, e, 8723119, 0)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT == -1 {
		h = k
		i = g
		goto b
	}
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(B))) = aw
	m.StepsLeft = b - 1
	kV = Fn3422(m, e, 9006617, B)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == -1 {
		h = k
		i = g
		goto b
	}
	goto d0
d1:
	gg = ax
	goto d2
d3:
	a4 = gg
	goto d4
d5:
	m.StepsLeft = b - 1
	kX = Fn3422(m, e, 8646732, 0)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX == -1 {
		h = k
		i = g
		goto b
	}
	if gh == 0 {
		goto ex
	}
	if ai != 0 {
		goto ey
	}
ez:
	if a4 != 0 {
		goto eA
	}
eB:
	if ah != 0 {
		goto eC
	}
	if X == 0 {
		goto k
	}
eD:
	m.StepsLeft = b - 1
	ld = Fn3422(m, e, 8892380, 0)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == -1 {
		h = k
		i = g
		goto b
	}
k:
	m.StepsLeft = b - 1
	lf = Fn3422(m, e, 8486537, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf == -1 {
		h = k
		i = g
		goto b
	}
	goto d6
ex:
	m.StepsLeft = b - 1
	kZ = Fn3422(m, e, 8574279, 0)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != -1 {
		goto k
	}
	h = k
	i = g
	goto b
ey:
	m.StepsLeft = b - 1
	k1 = Fn3422(m, e, 8904421, 0)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 == -1 {
		h = k
		i = g
		goto b
	}
	if a4|ah|X == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	k3 = Fn3422(m, e, 9004823, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if k3 == -1 {
		h = k
		i = g
		goto b
	}
	goto ez
eA:
	m.StepsLeft = b - 1
	k5 = Fn3422(m, e, 8878181, 0)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if k5 == -1 {
		h = k
		i = g
		goto b
	}
	if X|ah == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	k7 = Fn3422(m, e, 9004823, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if k7 == -1 {
		h = k
		i = g
		goto b
	}
	goto eB
eC:
	m.StepsLeft = b - 1
	k9 = Fn3422(m, e, 8904465, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 == -1 {
		h = k
		i = g
		goto b
	}
	if X == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	lb = Fn3422(m, e, 9004823, 0)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb != -1 {
		goto eD
	}
	h = k
	i = g
	goto b
d7:
	m.StepsLeft = b - 1
	lh = Fn3422(m, e, 8516702, 0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == -1 {
		h = k
		i = g
		goto b
	}
	goto d8
dz:
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = bL
	lp = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn26240(m, lp, 9085831, y+32)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto dA
aX:
	if bN&16 != 0 {
		goto eE
	}
eF:
	ay = 1
	goto m
eE:
	if dm != 0 {
		goto eG
	}
	gk = 8390662
eH:
	*(*int32)(unsafe.Add(a, uint32(bM))) = gk
	m.StepsLeft = b - 1
	ls = Fn3422(m, I, 8523646, bM)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls == -1 {
		ay = -1
		goto m
	}
	goto eF
eG:
	gk = 8626687
	goto eH
aY:
	m.StepsLeft = b - 1
	lu = Fn3422(m, I, 8885326, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == -1 {
		goto eI
	}
	gl = 1
eJ:
	ay = gl
	goto m
eI:
	gl = -1
	goto eJ
aZ:
	gn = -1
	goto a0
aV:
	gu = gt
	goto aW
}
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, ev, cV, v, H, I, E, C, J, b, cn, bw, cW, bx, by, bz int32
	var bA, bB, bC, bD, bE, co, bF, bG, bH, bI, bJ, bK, cX, z, cY, cZ int32
	var c0, ew, c1, ex, ey, cp, c2, c3, u, B, av, cq, aS, bL, cr, bl int32
	var k, t, s, d, e, f, g, l, h, i, n, q, r, j, o, p int32
	var L, w, F, y, D, A, G, K, U, aw, aT, ez, bM, eA, c4, bN int32
	var c5, eB, bO, eC, c6, c7, c8, c9, bP, da, eD, bQ, eE, db, cs, eF int32
	var eG, eH, eI, bR, eJ, eK, eL, dc, aZ, ct, bm, bd, bS, dd, de, eM int32
	var cu, bT, eN, df, eO, dg, dh, di, eP, bU, eQ, dj, dk, eR, bV, eS int32
	var dl, dm, dn, eT, eU, eV, eW, eX, do, dp, eY, eZ, e0, dq, e1, bW int32
	var e2, dr, ds, dt, du, dv, dw, bX, e3, dx, e4, e5, bY, bZ, bn, dy int32
	var a0, e6, aR, aU, bo, cv, b0, dz, dA, cw, b1, e7, dB, e8, dC, dD int32
	var dE, dF, dG, be, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, e9, dR int32
	var dS, dT, dU, fa, dV, dW, dX, dY, dZ, fb, cx, ay, az, aW, d0, fc int32
	var b2, fd, d1, bp, fe, d2, ff, d3, d4, fg, cy, aQ, fh, fi, d5, fj int32
	var b3, fk, cz, aV, aX, aY, b4, fl, fm, d6, d7, cA, fn, fo, fp, fq int32
	var fr, fs, ft, d8, fu, fv, fw, fx, fy, fz, bq, br, bs, bt, bu, bv int32
	var bf, bg, bh, bi, bj, bk, d9, ea, fA, fB, fC, cB, cC, fD, fE, eb int32
	var fF, b5, fG, ec, ed, ee, ef, eg, eh, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, cP, cQ, ei, ej, ek, el, em, en, aO, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aP, fH, b6, b7, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, eo, cR, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ep, fI, N, O, P, Q, R, S, x int32
	var T, fJ, eq, er, cS, es, cT, et, fK, cU, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, eu int32
	var f4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ex, eF, eH, eM, eT, eW, eZ, fl, fo, fr, fv, fy, fB
	ax = 0
	ev = m.G0
	cV = ev - 336
	m.G0 = cV
	v = l0
	H = l1
	I = l2
	E = l3
	C = l4
	J = l5
	b = cV
	cn = ax
	bw = ax
	cW = -1
	bx = ax
	by = ax
	bz = ax
	bA = ax
	bB = ax
	bC = ax
	bD = ax
	bE = ax
	co = ax
	bF = ax
	bG = ax
	bH = ax
	bI = ax
	bJ = ax
	bK = ax
	cX = ax
	z = l5 & 2
	cY = ax
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cW != 1 {
		goto G
	}
	u = cn
	B = co
	av = cX
	cq = cY
H:
	if cq == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	cR = 0
	b8 = bw
	b9 = bx
	ca = by
	cb = bz
	cc = bA
	cd = bB
	ce = bC
	cf = bD
	cg = bE
	ch = bF
	ci = bG
	cj = bH
	ck = bI
	cl = bJ
	cm = bK
o:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	ep = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ep)
	m.StepsLeft = c - 1
	Fn26300(m, u)
	a = m.M
	c = m.StepsLeft
	if cq == 0 {
		eu = cR
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ep)
	m.StepsLeft = c - 1
	Fn12096(m)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 336
	m.StepsLeft = c
	return eu
a:
	fJ = int32(m.ExcTag)
	f4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fJ == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	m.StepsLeft = c
	return 0
G:
	if C != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cn
	cZ = base.B2i32(C == 0)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cZ)
	m.StepsLeft = c - 1
	c0 = Fn13617(m, E, 8896874)
	a = m.M
	c = m.StepsLeft
	if c0 == -1 {
		goto N
	}
	ex = 75658232
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	cp = b + 96
	*(*int32)(unsafe.Add(a, _consts[8])) = cp
	c2 = b + 12
	c3 = 0
	if 0|base.B2i32(c2 == c3) == c3 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto M
N:
	ew = *(*int32)(unsafe.Add(a, _consts[4]))
	if ew == 28 {
		goto P
	}
	c1 = 1
Q:
	eu = c1
	goto p
P:
	c1 = 2
	goto Q
R:
	u = c0
	B = ey
	av = cZ
	cq = 0
	goto H
O:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = c2
	goto R
I:
	aS = 0
	bL = J & 1
	cr = (aS - bL) & 12
	bl = aS
	k = bw
	t = H
	s = bx
	d = by
	e = bz
	f = bA
	g = bB
	l = bC
	h = bD
	i = bE
	n = bF
	q = bG
	r = bH
	j = bI
	o = bJ
	p = bK
	L = aS
	w = aS
	F = I
	y = -1
	D = aS
	A = aS
	G = aS
	K = aS
	U = aS
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 0 {
		goto T
	}
	if int32(1)<<(uint(bl)%32)&6401 != 0 {
		goto U
	}
	d9 = 0
V:
	if d9 != 0 {
		cB = L
		goto q
	}
	if z == 0 {
		goto h
	}
	ea = 0
	if bl != 1 {
		cB = ea
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fA = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fA)
	m.StepsLeft = c - 1
	fB = Fn4245(m, v, 61, u)
	a = m.M
	c = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cB = ea
q:
	if av&1 == 0 {
		goto W
	}
X:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if cC != 0 {
		goto Y
	}
Z:
	aO = cB
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
c:
	*(*int32)(unsafe.Add(a, _consts[8])) = B
	if aP == -1 {
		cR = aO
		b8 = aA
		b9 = s
		ca = aB
		cb = aC
		cc = aD
		cd = aE
		ce = aF
		cf = aG
		cg = aH
		ch = aI
		ci = aJ
		cj = aK
		ck = aL
		cl = aM
		cm = aN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fH = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fH)
	m.StepsLeft = c - 1
	Fn26300(m, aP)
	a = m.M
	c = m.StepsLeft
	cR = aO
	b8 = aA
	b9 = s
	ca = aB
	cb = aC
	cc = aD
	cd = aE
	ce = aF
	cf = aG
	cg = aH
	ch = aI
	ci = aJ
	cj = aK
	ck = aL
	cl = aM
	cm = aN
	goto o
b:
	eo = 1
	bl = V
	k = W
	t = X + eo
	s = Y
	d = Z
	e = aa
	f = ab
	g = ac
	l = ad
	h = ae
	i = af
	n = ag
	q = ah
	r = ai
	j = aj
	o = ak
	p = al
	L = am
	w = an
	F = ao - eo
	y = ap
	D = aq
	A = ar
	G = as
	K = at
	U = au
	goto S
i:
	V = b6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = t
	ao = F
	ap = y
	aq = b7
	ar = A
	as = G
	at = K
	au = U
	goto b
r:
	b6 = 1
	b7 = D
	goto i
s:
	V = dh
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = 0
	goto b
h:
	aO = 7
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
t:
	V = 0
	W = ei
	X = t
	Y = ej
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = ek
	al = el
	am = em
	an = en
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
l:
	V = cP
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = cQ
	ao = F
	ap = y
	aq = 0
	ar = A
	as = G
	at = K
	au = U
	goto b
d:
	V = cr
	W = a1
	X = a2
	Y = s
	Z = a3
	aa = a4
	ab = a5
	ac = a6
	ad = l
	ae = a7
	af = a8
	ag = n
	ah = q
	ai = r
	aj = a9
	ak = o
	al = ba
	am = 0
	an = bb
	ao = F
	ap = y
	aq = D
	ar = bc
	as = G
	at = K
	au = U
	goto b
m:
	V = 12
	W = cD
	X = cE
	Y = cF
	Z = d
	aa = e
	ab = f
	ac = g
	ad = cG
	ae = h
	af = i
	ag = cH
	ah = cI
	ai = r
	aj = j
	ak = cJ
	al = cK
	am = cL
	an = cM
	ao = cN
	ap = cO
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
u:
	cD = k
	cE = ec
	cF = s
	cG = ed
	cH = ee
	cI = ef
	cJ = o
	cK = p
	cL = 0
	cM = w
	cN = eg
	cO = eh
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eb = 1
	fF = av & eb
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fF)
	m.StepsLeft = c - 1
	b5 = Fn4237(m, v, w, t-w+eb, u)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if b5 == 0 {
		ec = t
		ed = l
		ee = b5
		ef = q
		eg = F
		eh = y
		goto u
	}
	aO = b5
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = b5
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
T:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aT = base.I32_extend8_s(aw)
	switch bl - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	default:
	}
	switch aw - 9 {
	case 0:
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto am
	case 4:
		V = 7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 32 {
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	}
	if aw == 61 {
		goto r
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	ez = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ez)
	m.StepsLeft = c - 1
	bM = Fn4245(m, v, aT, u)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	c4 = 0
	if z|base.B2i32(bM == c4) != 0 {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = f
		a6 = g
		a7 = h
		a8 = bM
		a9 = j
		ba = p
		bb = c4
		bc = A
		goto d
	}
	aO = bM
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = bM
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
e:
	V = 11
	W = bf
	X = t
	Y = bg
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = bh
	al = bi
	am = bj
	an = bk
	ao = F
	ap = y
	aq = t
	ar = A
	as = G
	at = K
	au = U
	goto b
f:
	V = 8
	W = bq
	X = t
	Y = br
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
al:
	switch aw - 9 {
	case 0:
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto w
	case 4:
		V = 7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 32 {
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	}
	if aw != 61 {
		goto w
	}
	if bL == 0 {
		goto r
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fx = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fx)
	m.StepsLeft = c - 1
	fy = Fn4245(m, v, aT, u)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cD = k
	cE = t
	cF = s
	cG = l
	cH = n
	cI = q
	cJ = o
	cK = p
	cL = L
	cM = w
	cN = F
	cO = y
	goto m
ak:
	d7 = 11
	switch aw - 9 {
	case 0:
		V = d7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto x
	case 4:
		goto an
	default:
	}
	if aw == 32 {
		V = d7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
	if aw != 61 {
		goto x
	}
	cA = 1
	if D != 0 {
		goto ao
	}
	b6 = cA
	b7 = D
	goto i
aj:
	if aT == 63 {
		goto ap
	}
	d6 = 10
aq:
	V = d6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
j:
	if U == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	e5 = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e5)
	bY = G
	bZ = K
	bn = K
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 2 <= uint32(bZ) {
		goto at
	}
au:
	m.StepsLeft = c - 1
	a0 = Fn9574(m, bn&-8+24)
	a = m.M
	c = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	aR = K
	aU = G
	bo = a0 + 16
	cv = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR == 0 {
		goto k
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if b0 != 61 {
		goto av
	}
	if aR == 1 {
		goto k
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if cw == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[9])))
	if 15 < uint32(b1) {
		goto aw
	}
	if aR == 2 {
		goto g
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	dB = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[9])))
	if 16 <= uint32(dB) {
		goto g
	}
	e8 = dB | b1<<4
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(e8)
	dC = 3
	dD = aR - dC
	dE = aU + dC
ax:
	dF = 1
	aR = dD
	aU = dE
	bo = bo + dF
	cv = cv + dF
	goto y
ay:
	dw = 1
	if bL == 0 {
		bX = dw
		goto j
	}
	if int32(base.Ui32(int32(8388627))>>(uint(ds)%32))&1 == 0 {
		goto v
	}
	bX = dw
	goto j
az:
	dt = 2
	if uint32(bd) <= uint32(dt) {
		goto aA
	}
	du = bd
aB:
	if bS == 61 {
		goto aC
	}
	dv = bd
aD:
	ec = cu
	ed = bT
	ee = n
	ef = aZ
	eg = dv
	eh = df
	goto u
ai:
	ds = (aT - 9) & 255
	if uint32(ds) < 24 {
		goto ay
	}
	if bL != 0 {
		goto v
	}
	bX = 1
	goto j
aE:
	if F == 1 {
		goto aF
	}
	V = 9
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aG:
	a1 = k
	a2 = t - 1
	a3 = d
	a4 = e
	a5 = f
	a6 = g
	a7 = h
	a8 = i
	a9 = bR
	ba = p
	bb = w
	bc = 0
	goto d
af:
	if aT == 61 {
		goto aE
	}
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dq = 1
	e1 = av & dq
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e1)
	m.StepsLeft = c - 1
	bW = Fn4237(m, v, w, t-w+dq, u)
	a = m.M
	c = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dr = 0
	if bW == dr {
		a1 = k
		a2 = t
		a3 = d
		a4 = bW
		a5 = f
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dr
		bc = A
		goto d
	}
	aO = bW
	aA = k
	aB = d
	aC = bW
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
ah:
	if base.B2i32(aw == 9)|base.B2i32(aw == 32) == 0 {
		goto aH
	}
	dp = 11
	if w != 0 {
		cP = dp
		cQ = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eY = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eY)
	m.StepsLeft = c - 1
	eZ = Fn4245(m, v, 32, u)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cP = dp
	cQ = 0
	goto l
ag:
	if aT == 10 {
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dn = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dn)
	m.StepsLeft = c - 1
	eT = Fn4245(m, v, 13, u)
	a = m.M
	c = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dn)
	m.StepsLeft = c - 1
	eW = Fn4245(m, v, eV, u)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ei = k
	ej = s
	ek = o
	el = p
	em = L
	en = w
	goto t
aI:
	V = 6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = t - G
	au = U
	goto b
z:
	V = 5
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = dm
	at = K
	au = U
	goto b
ae:
	if aT == 63 {
		goto aI
	}
	dm = G
	goto z
ad:
	if aT != 63 {
		goto aJ
	}
	dm = t + 1
	goto z
ac:
	dh = 4
	if aw == 66 {
		goto s
	}
	if aw != 113 {
		goto aK
	}
aL:
	V = dh
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = 1
	goto b
ab:
	c7 = 2
	switch aw - 10 {
	case 0, 3:
		goto aM
	case 1, 2:
		V = c7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 63 {
		goto aN
	}
	if aw != 42 {
		V = c7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
	c8 = 10
aO:
	c9 = 7
	if A == 0 {
		aO = c9
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	bP = t - A
	if uint32(bP) < 80 {
		goto aP
	}
	if z == 0 {
		aO = c9
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	da = 1
	eD = av & da
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eD)
	m.StepsLeft = c - 1
	bQ = Fn4237(m, v, w, t-w+da, u)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	db = 0
	if bQ != 0 {
		aO = bQ
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = bQ
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	V = cr
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = bQ
	aj = j
	ak = o
	al = p
	am = db
	an = db
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aa:
	switch aw - 10 {
	case 0, 3:
		goto aQ
	case 1, 2:
		bN = t
		goto n
	default:
	}
	if aw != 63 {
		bN = t
		goto n
	}
	V = 2
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = t + 1
	as = G
	at = K
	au = U
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	c5 = 1
	eB = av & c5
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eB)
	m.StepsLeft = c - 1
	bO = Fn4237(m, v, w, bN-w+c5, u)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	c6 = 0
	if bO == c6 {
		a1 = k
		a2 = bN
		a3 = d
		a4 = e
		a5 = f
		a6 = g
		a7 = bO
		a8 = i
		a9 = j
		ba = p
		bb = c6
		bc = A
		goto d
	}
	aO = bO
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = bO
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aQ:
	bN = t - 1
	goto n
aP:
	if bP != 0 {
		goto aR
	}
aS:
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+bP))) = uint8(eK)
	if y != -1 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dc = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dc)
	m.StepsLeft = c - 1
	aZ = Fn13617(m, E, b+16)
	a = m.M
	c = m.StepsLeft
	if aZ != -1 {
		goto aV
	}
	if z != 0 {
		goto aW
	}
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	if eO == 28 {
		goto aX
	}
	dg = 1
aY:
	aO = dg
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = aZ
	aK = r
	aL = j
	aM = o
	aN = p
	aP = -1
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	cs = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	eF = Fn4245(m, v, 61, u)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	eH = Fn4245(m, v, 63, u)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	bR = Fn4237(m, v, A, t-A, u)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if bR == 0 {
		goto aG
	}
	aO = bR
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = bR
	aM = o
	aN = p
	aP = y
	goto c
aN:
	c8 = 3
	goto aO
aR:
	base.MemoryCopy(m, b+16, A, bP)
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eL = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eL)
	m.StepsLeft = c - 1
	Fn26300(m, y)
	a = m.M
	c = m.StepsLeft
	goto aU
aV:
	V = c8
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = aZ
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = aZ
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aW:
	ct = 2
	bm = t + 1
	bd = F
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dd = 0
	if base.B2i32(uint32(bd) < 2)|base.B2i32(ct <= dd) == dd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dc)
	eM = base.B2i32(bS == 61)
	if bS == 61 {
		goto a1
	}
	cu = bm - 1
a2:
	m.StepsLeft = c - 1
	bT = Fn4237(m, v, w, cu-w+1, u)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	df = -1
	if bT == 0 {
		goto az
	}
	aO = bT
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = bT
	aG = h
	aH = i
	aI = n
	aJ = aZ
	aK = r
	aL = j
	aM = o
	aN = p
	aP = df
	goto c
a0:
	de = 1
	ct = ct - base.B2i32(bS == 63)
	bm = bm + de
	bd = bd - de
	goto aZ
a1:
	cu = bm
	goto a2
aX:
	dg = 2
	goto aY
a3:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	di = 1
	eP = av & di
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eP)
	m.StepsLeft = c - 1
	bU = Fn4237(m, v, w, t-w+di, u)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dj = 0
	if bU == dj {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = f
		a6 = bU
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dj
		bc = A
		goto d
	}
	aO = bU
	aA = k
	aB = d
	aC = e
	aD = f
	aE = bU
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aK:
	if aw == 98 {
		goto s
	}
	if aw != 81 {
		goto a3
	}
	goto aL
aJ:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dk = 1
	eR = av & dk
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eR)
	m.StepsLeft = c - 1
	bV = Fn4237(m, v, w, t-w+dk, u)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dl = 0
	if bV == dl {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = bV
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dl
		bc = A
		goto d
	}
	aO = bV
	aA = k
	aB = d
	aC = e
	aD = bV
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aH:
	do = 1
	V = 8
	W = k
	X = t - do
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = do
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aF:
	bX = 0
	goto j
aA:
	du = dt
	goto aB
aC:
	dv = du - 1
	goto aD
A:
	if aW == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	bp = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	fe = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	m.StepsLeft = c - 1
	d2 = Fn4237(m, v, aW+16, fe, y)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if d2 == 0 {
		goto a5
	}
	cy = d2
	aQ = o
a6:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if fh&64 != 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aW)))
	d5 = fi - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d5
	if d5 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	Fn9526(m, aW)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
B:
	if cy == 0 {
		aV = s
		aX = w
		goto C
	}
	if z == 0 {
		aO = cy
		aA = ay
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = aQ
		aN = az
		aP = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	b3 = Fn4237(m, v, w, t-w, u)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cz = 0
	if b3 == cz {
		aV = b3
		aX = cz
		goto C
	}
	V = 9
	W = ay
	X = t
	Y = b3
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = aQ
	al = az
	am = b3
	an = cz
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	e3 = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e3)
	m.StepsLeft = c - 1
	dx = Fn7614(m, G, K, 0)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ay = k
	az = dx
	aW = dx
	goto A
D:
	ay = cx
	az = p
	aW = cx
	goto A
a7:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cv
	cx = a0
	goto D
k:
	goto a7
E:
	dZ = 1
	bY = dW + dZ
	bZ = dX - dZ
	bn = dY
	goto as
a8:
	dV = 1
	dW = bY + dV
	dX = bZ - dV
	dY = bn - 2
	goto E
at:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if dy == 61 {
		goto a8
	}
	if dy != 0 {
		dW = bY
		dX = bZ
		dY = bn
		goto E
	}
	goto au
a9:
	m.StepsLeft = c - 1
	Fn9526(m, a0)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cx = 0
	goto D
g:
	goto a9
aw:
	if 63 < uint32(b1) {
		goto g
	}
	dG = b1
	be = 0
	dH = cw
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dG == 32 {
		goto bb
	}
	dL = aU + be
	dM = dL + 1
	dN = be ^ -1
	dO = dN + aR
	if base.B2i32(dH != 13)|base.B2i32(uint32(dO) < 2) == 0 {
		goto bc
	}
	dS = dM
	dT = dO
bd:
	dU = 1
	aR = dT - dU
	aU = dS + dU
	goto y
av:
	if b0 == 0 {
		goto k
	}
	if b0 == 95 {
		goto be
	}
	dz = b0
bf:
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dz)
	dA = 1
	dD = aR - dA
	dE = aU + dA
	goto ax
be:
	dz = 32
	goto bf
bb:
	if be == aR-2 {
		goto g
	}
	dI = 2
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+be+dI))))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ<<(uint(dI)%32))+uint32(_consts[9])))
	if dK != 64 {
		dG = dK
		be = be + 1
		dH = dJ
		goto ba
	}
	goto g
bc:
	dP = dL + 2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	e9 = base.B2i32(dQ == 10)
	if dQ == 10 {
		goto bg
	}
	dR = dM
bh:
	dS = dR
	dT = dN + (aR - e9)
	goto bd
bg:
	dR = dP
	goto bh
a4:
	if z == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	d0 = 1
	fc = av & d0
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fc)
	m.StepsLeft = c - 1
	b2 = Fn4237(m, v, w, t-w+d0, u)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	d1 = 0
	if b2 == d1 {
		a1 = ay
		a2 = t
		a3 = b2
		a4 = e
		a5 = f
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = az
		bb = d1
		bc = A
		goto d
	}
	aO = b2
	aA = ay
	aB = b2
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = az
	aP = y
	goto c
bi:
	aO = 6
	aA = ay
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = az
	aP = y
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	d3 = 0
	m.StepsLeft = c - 1
	d4 = Fn4237(m, v, d3, d3, y)
	a = m.M
	c = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cy = d4
	aQ = d4
	goto a6
C:
	aY = 0
	if bX == aY {
		ei = ay
		ej = aV
		ek = aQ
		el = az
		em = aY
		en = aX
		goto t
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch b4 - 9 {
	case 0:
		bf = ay
		bg = aV
		bh = aQ
		bi = az
		bj = aY
		bk = aX
		goto e
	case 1:
		bq = ay
		br = aV
		bs = aQ
		bt = az
		bu = aY
		bv = aX
		goto f
	case 2, 3:
		goto bj
	case 4:
		V = 7
		W = ay
		X = t
		Y = aV
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = aQ
		al = az
		am = aY
		an = aX
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if b4 == 32 {
		bf = ay
		bg = aV
		bh = aQ
		bi = az
		bj = aY
		bk = aX
		goto e
	}
	if b4 == 61 {
		V = 1
		W = ay
		X = t
		Y = aV
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = aQ
		al = az
		am = aY
		an = aX
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	fl = Fn4245(m, v, base.I32_extend8_s(b4), u)
	a = m.M
	c = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cD = ay
	cE = t
	cF = aV
	cG = l
	cH = n
	cI = q
	cJ = aQ
	cK = az
	cL = aY
	cM = aX
	cN = F
	cO = y
	goto m
ap:
	d6 = 3
	goto aq
x:
	if D != 0 {
		goto bk
	}
	d8 = aT
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fu = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fu)
	m.StepsLeft = c - 1
	fv = Fn4245(m, v, base.I32_extend8_s(d8), u)
	a = m.M
	c = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cP = cr
	cQ = 0
	goto l
ao:
	if w != 0 {
		b6 = cA
		b7 = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fn = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fn)
	m.StepsLeft = c - 1
	fo = Fn4237(m, v, D, t-D, u)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	b6 = cA
	b7 = 0
	goto i
an:
	V = 7
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fq = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fq)
	m.StepsLeft = c - 1
	fr = Fn4237(m, v, D, t-D, u)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	d8 = ft
	goto bl
U:
	d9 = base.B2i32(uint32(bl) <= 12)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	goto X
Y:
	fD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(cC+fD)+16)) = uint8(fE)
	goto Z
J:
	eq = int32(f4)
	m.G0 = x
	er = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = x + 12
	cT = 0
	et = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if base.B2i32(et == cT)|base.B2i32(es == cT) == cT {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	if cU != 0 {
		goto bo
	}
	m.StepsLeft = c - 1
	Fn26062(m, cS, er)
	a = m.M
	c = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	fK = *(*int32)(unsafe.Add(a, uint32(cS)))
	if fK == es {
		goto bp
	}
	cU = 0
bq:
	goto bn
bp:
	cU = et
	goto bq
bo:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+335)))
	fM = *(*int32)(unsafe.Add(a, uint32(x)+328))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+324))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+320))
	fP = *(*int32)(unsafe.Add(a, uint32(x)+316))
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+312))
	fR = *(*int32)(unsafe.Add(a, uint32(x)+308))
	fS = *(*int32)(unsafe.Add(a, uint32(x)+304))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+300))
	fU = *(*int32)(unsafe.Add(a, uint32(x)+296))
	fV = *(*int32)(unsafe.Add(a, uint32(x)+292))
	fW = *(*int32)(unsafe.Add(a, uint32(x)+288))
	fX = *(*int32)(unsafe.Add(a, uint32(x)+284))
	fY = *(*int32)(unsafe.Add(a, uint32(x)+280))
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+276))
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+272))
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+268))
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+264))
	v = N
	H = O
	I = P
	E = Q
	C = R
	J = S
	b = x
	cn = fM
	bw = fZ
	cW = cU
	bx = f2
	by = f0
	bz = fW
	bA = fV
	bB = fU
	bC = fT
	bD = fP
	bE = fO
	co = fN
	bF = fX
	bG = fS
	bH = fR
	bI = fQ
	bJ = f1
	bK = fY
	cX = fL
	z = T
	cY = er
	goto F
}
func Fn10042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[10]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[10]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+124))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = j + k<<4
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		o = *(*int64)(unsafe.Add(a, uint32(f)+4))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
		g = l
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
}
func Fn13053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, hJ, f, d1, am, d2, bM, d3, bN, bO, d4, hK, d5, bb, bP, d6 int32
	var bQ, bR, d7, hL, d8, bc, bS, d9, bT, bU, ea, hM, eb, bd, hN, ec int32
	var hO, g, hP, hQ, hR, hS, hT, hU, ed, h, hV, bV, ee, bW, bX, ef int32
	var hW, eg, be, eh, ei, hX, hY, ej, ek, hZ, el, h0, h1, em, h2, h3 int32
	var h4, bY, h5, en, h6, h7, h8, h9, ia, ib, ic, id, aL, ie, ig, ab int32
	var ih, eo, ii, ep, bZ, eq, ij, an, er, ik, aM, il, bf, es, ao, et int32
	var im, eu, in, ev, ew, io, ip, b0, b1, ex, ey, iq, ir, is, it, i int32
	var b2, iu, k, ap, ez, n, eA, eB, b3, eC, Q, ac, eD, aq, ar, eE int32
	var eF, eG, iv, eH, iw, z, ix, b4, eI, eJ, iy, aN, iz, iA, A, iB int32
	var b5, eK, eL, iC, e, s, b6, iD, d, iE, iF, l, b7, bg, b8, iG int32
	var eM, eN, iH, aO, iI, eO, aP, iJ, eP, b9, iK, iL, ca, iM, iN, cb int32
	var eQ, eR, iO, cc, cd, eS, iP, eT, eU, eV, iQ, iR, eW, iS, t, eX int32
	var eY, ce, iT, cf, iU, eZ, aQ, iV, e0, cg, iW, iX, ch, iY, iZ, i0 int32
	var as, ci, e1, e2, e3, i1, i2, e4, i3, i4, i5, e5, aR, i6, e6, cj int32
	var i7, i8, ck, i9, ja, jb, cl, e7, V, e8, e9, jc, fa, jd, fb, je int32
	var cm, fc, fd, aS, cn, fe, ff, co, cp, fg, fh, fi, fj, bh, cq, fk int32
	var jf, jg, jh, cr, ji, fl, jj, jk, jl, jm, jn, fm, R, fn, aT, jo int32
	var fo, cs, jp, jq, ct, jr, js, jt, cu, cv, fp, fq, fr, ju, cw, cx int32
	var fs, ft, jv, jw, jx, jy, bi, fu, fv, bj, p, B, bk, jz, jA, fw int32
	var cy, jB, jC, cz, jD, jE, jF, at, cA, fx, fy, fz, jG, fA, jH, jI int32
	var fB, cB, jJ, jK, cC, jL, jM, jN, cD, cE, fC, fD, fE, jO, fF, fG int32
	var cF, cG, fH, fI, jP, fJ, fK, cH, bl, jQ, fL, jR, jS, fM, fN, cI int32
	var fO, jT, jU, jV, bm, jW, fP, W, fQ, aU, jX, fR, cJ, jY, jZ, cK int32
	var j0, j1, j2, cL, cM, fS, fT, fU, j3, cN, cO, fV, fW, j4, j5, j6 int32
	var fX, ad, j7, j8, fY, j9, ka, fZ, f0, f1, f2, kb, f3, f4, f5, au int32
	var av, bn, f6, kc, kd, ke, kf, C, kg, kh, f7, ki, kj, kk, c, kl int32
	var f8, f9, ga, gb, km, gc, kn, aV, ko, gd, kp, ge, bo, ae, af, D int32
	var u, bp, X, v, aW, kq, gf, j, kr, gg, ag, ks, cP, cQ, cR, kt int32
	var gh, aX, ku, gi, cS, kv, kw, cT, kx, ky, aw, gj, gk, bq, cU, cV int32
	var br, cW, kz, kA, gl, aY, kB, gm, cX, kC, kD, cY, kE, kF, aZ, gn int32
	var bs, gp, ah, bt, cZ, ax, gq, gr, kG, gs, a0, kH, gt, c0, kI, kJ int32
	var c1, kK, kL, ay, c2, gu, gv, gw, kM, gx, a1, kN, gy, c3, kO, kP int32
	var c4, kQ, kR, az, gz, gA, bu, gB, c5, bv, c6, kS, kT, gC, a2, kU int32
	var gD, c7, kV, kW, c8, kX, kY, aA, gE, gF, bw, gG, c9, da, gH, a3 int32
	var kZ, gI, db, k0, k1, dc, k2, k3, aB, gJ, gK, dd, gL, k4, de, df int32
	var gM, q, w, x, y, r, gN, gO, k5, a4, gP, gQ, dg, k6, gR, gS int32
	var Y, ai, bx, k7, gT, k8, k9, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, la, lb, dt, lc, ld, gU, le, lf, lg, aj, aC, aD, by int32
	var lh, gV, bz, gW, ak, du, gX, gY, li, lj, gZ, dv, g0, g1, g2, g3 int32
	var g4, lk, bA, bB, a5, g5, dw, ll, lm, g6, ln, lo, aE, lp, g7, dx int32
	var dy, dz, dA, g8, bC, g9, ha, lq, dB, hb, hc, lr, hd, ls, he, lt int32
	var lu, dC, hf, lv, hg, hh, hi, hj, lw, lx, hk, bD, bE, hl, ly, lz int32
	var hm, lA, lB, lC, hn, E, F, G, H, I, J, K, L, N, O, P int32
	var lD, dD, lE, lF, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, aF int32
	var aG, a6, aH, aI, S, aJ, ho, lG, lH, lI, hp, dO, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, dP, lS, Z, aK, aa, o, T, hq, a7, lT, dQ int32
	var hr, dR, dS, hs, lU, ht, bF, hu, lV, lW, U, lX, dT, hv, dU, dV int32
	var hw, lY, hx, bG, lZ, dW, hy, dX, dY, hz, l4, hA, bH, l5, l6, l7 int32
	var hB, bI, hC, l8, l9, hD, hE, ma, hF, mb, mc, a8, a9 int32
	var hG, dZ, d0, bJ, bK, bL, hH, hI, md, me, mf int64
	_, _, _ = hX, lV, l8
	ba = 0
	hJ = m.G0
	f = hJ - 48
	m.G0 = f
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d1 != 0 {
		goto ad
	}
ae:
	hO = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	g = m.T0[hO].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if g == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(g))) = hG
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ed != 0 {
		goto ag
	}
ah:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ei
	m.StepsLeft = b - 1
	hX = Fn12943(m, f+44, ei, l2)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ej = 8717076
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ek
	m.StepsLeft = b - 1
	Fn12951(m, l0, l2, 3036, 2, ek, ej, 0, 9096710, f+16)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if el == 0 {
		Z = l0
		aK = l1
		aa = l2
		o = f
		T = g
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, el)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
j:
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if hq == 0 {
		goto H
	}
	a7 = hq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a7)+36))
	if lT == 0 {
		goto aj
	}
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if hu != 0 {
		a7 = hu
		goto ai
	}
H:
	U = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if U == 0 {
		a8 = o
		a9 = T
		goto l
	}
	lX = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if lX == 0 {
		bI = U
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hv = 8593034
	if dT == hv {
		goto al
	}
	if dT == 0 {
		goto am
	}
	dU = dT
	dV = hv
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hw != lY {
		goto ao
	}
	hx = 1
	if hw != 0 {
		dU = dU + hx
		dV = dV + hx
		goto an
	}
	bG = 1
q:
	if bG == 0 {
		bI = U
		goto p
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	hy = 8835579
	if dW == hy {
		goto ap
	}
	if dW == 0 {
		goto aq
	}
	dX = dW
	dY = hy
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hz != l4 {
		goto as
	}
	hA = 1
	if hz != 0 {
		dX = dX + hA
		dY = dY + hA
		goto ar
	}
	bH = 1
r:
	if bH == 0 {
		bI = U
		goto p
	}
	m.StepsLeft = b - 1
	l5 = Fn12957(m, Z, U, 1)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13040(m, aK, l5)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if hB == 0 {
		a8 = o
		a9 = T
		goto l
	}
	bI = hB
p:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hC
	m.StepsLeft = b - 1
	l8 = Fn12943(m, o+44, hC, aa)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hD = 9019144
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	m.StepsLeft = b - 1
	Fn12951(m, Z, bI, 3033, 2, hE, hD, 0, 9096066, o)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if hF == 0 {
		a8 = o
		a9 = T
		goto l
	}
	mb = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[mb].(func(*base.Module, int32))(m, hF)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	a8 = o
	a9 = T
l:
	m.G0 = a8 + 48
	m.StepsLeft = b
	return a9
ad:
	am = d1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if d2 == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	d9 = 8835579
	if bS == d9 {
		goto av
	}
	if bS == 0 {
		goto aw
	}
	bT = bS
	bU = d9
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ea != hM {
		goto ay
	}
	eb = 1
	if ea != 0 {
		bT = bT + eb
		bU = bU + eb
		goto ax
	}
	bd = 1
s:
	if bd == 0 {
		goto t
	}
az:
	m.StepsLeft = b - 1
	Fn12958(m, l0, am)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
t:
	ec = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ec != 0 {
		am = ec
		goto at
	}
	goto ae
au:
	bM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = 8769354
	if bM == d3 {
		goto aA
	}
	if bM == 0 {
		goto aB
	}
	bN = bM
	bO = d3
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if d4 != hK {
		goto aD
	}
	d5 = 1
	if d4 != 0 {
		bN = bN + d5
		bO = bO + d5
		goto aC
	}
	bb = 1
u:
	if bb != 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d6 = 8649440
	if bP == d6 {
		goto aE
	}
	if bP == 0 {
		goto aF
	}
	bQ = bP
	bR = d6
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if d7 != hL {
		goto aH
	}
	d8 = 1
	if d7 != 0 {
		bQ = bQ + d8
		bR = bR + d8
		goto aG
	}
	bc = 1
v:
	if bc == 0 {
		goto az
	}
	goto t
aA:
	bb = 1
	goto u
aB:
	bb = 0
	goto u
aD:
	bb = 0
	goto u
aE:
	bc = 1
	goto v
aF:
	bc = 0
	goto v
aH:
	bc = 0
	goto v
av:
	bd = 1
	goto s
aw:
	bd = 0
	goto s
ay:
	bd = 0
	goto s
a:
	m.StepsLeft = b
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hQ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, hR, hS, hT, 16, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a8 = f
	a9 = g
	goto l
aI:
	m.StepsLeft = b - 1
	em = Fn12454(m, h)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if em == 0 {
		goto aJ
	}
	bY = em
aK:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	en = Fn12158(m, h5, bY, -1)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, bY)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if en == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = en
	ig = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	ab = Fn12477(m, ig)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ab != 0 {
		goto aM
	}
	i = ba
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iu = m.G0
	k = iu - 16
	m.G0 = k
	if l3 != 0 {
		goto aO
	}
	ap = 2
aP:
	ez = 0
	n = k + 12
	if n == ez {
		al = l0
		aF = l1
		aG = l2
		a6 = h
		aH = f
		aI = i
		S = g
		aJ = k
		goto m
	}
	if b2 == 0 {
		goto aQ
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if eA == 0 {
		goto aR
	}
	eB = 1
	b3 = ap | 512
	eC = eA
	Q = ez
	ac = b2
	eD = eB
	aq = ba
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 0
	eE = eC
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE & 255
	if eF != 0 {
		goto aU
	}
	eH = 0
	iw = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	z = m.T0[iw].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if z == 0 {
		goto aV
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if i != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	e = z
	s = eH
	b6 = ar + ac
aY:
	iD = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	d = m.T0[iD].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if d == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	if Q != 0 {
		goto a0
	}
	l = d
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap&6 != 0 {
		goto a2
	}
	t = b7
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch eX - 9 {
	case 0, 1, 4, 23:
		goto a4
	default:
	case 37:
		goto a5
	case 38:
		goto a6
	}
	if ap&eB != 0 {
		ce = b3
		goto w
	}
	cf = eX
a7:
	switch cf&255 - 46 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		bh = t
		cq = cf
	}
I:
	fk = cq&255 - 47
	if fk != 0 {
		goto ba
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = bh
	R = jn
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if fn < aT {
		goto bc
	}
	if aT <= 0 {
		goto bd
	}
	if 178956970 < uint32(aT) {
		goto d
	}
	fo = 1
	cs = int32(uint32(aT+fo)>>(uint(fo)%32)) + aT
be:
	jp = *(*int32)(unsafe.Add(a, uint32(R)+28))
	jq = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ct = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, jp, cs*12)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if ct == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ct
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	jt = *(*int32)(unsafe.Add(a, uint32(R)+20))
	cu = js
	cv = jt
	fp = ct
bf:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cv + 1
	fq = fp + cv*12
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(fq))) = 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cw = cu
	cx = base.B2i32(ju == fr)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx == 0 {
		goto bg
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	switch jv {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto bh
	}
k:
	m.StepsLeft = b - 1
	Fn12726(m, e)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jx != 0 {
		ad = l
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = jy
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch fu - 9 {
	case 0, 1, 4, 23:
		goto bj
	default:
		cI = fu
	case 38:
		goto bk
	}
K:
	if cI&255 == 0 {
		goto n
	}
c:
	fX = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fX
	ad = l
g:
	bK = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	dh = l0
	di = l1
	dj = l2
	dk = e
	dl = ad
	dm = h
	dn = f
	do = i
	dp = g
	dq = s
	dr = n
	ds = k
L:
	la = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[la].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	E = dh
	F = di
	G = dj
	H = dl
	I = dm
	J = dn
	K = do
	L = dp
	N = dq
	O = dr
	P = ds
f:
	if H != 0 {
		goto bm
	}
bn:
	dD = 0
	if N == dD {
		dE = E
		dF = F
		dG = G
		dH = dD
		dI = I
		dJ = J
		dK = K
		dL = L
		dM = O
		dN = P
		goto M
	}
	lE = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lE].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	dE = E
	dF = F
	dG = G
	dH = dD
	dI = I
	dJ = J
	dK = K
	dL = L
	dM = O
	dN = P
M:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dH
	al = dE
	aF = dF
	aG = dG
	a6 = dI
	aH = dJ
	aI = dK
	S = dL
	aJ = dN
m:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.G0 = aJ + 16
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ho
	if aI != 0 {
		goto bo
	}
	hp = ho
bp:
	if hp != 0 {
		Z = al
		aK = aF
		aa = aG
		o = aH
		T = S
		goto j
	}
	dO = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn12960(m, al, 3037, dO, a6, 8793156, lJ, dO, dO)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	Z = al
	aK = aF
	aa = aG
	o = aH
	T = S
	goto j
ag:
	h = ed
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if hV == 0 {
		goto br
	}
bs:
	eh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if eh != 0 {
		h = eh
		goto bq
	}
	goto ah
br:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ee = 8649440
	if bV == ee {
		goto bt
	}
	if bV == 0 {
		goto bu
	}
	bW = bV
	bX = ee
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ef != hW {
		goto bw
	}
	eg = 1
	if ef != 0 {
		bW = bW + eg
		bX = bX + eg
		goto bv
	}
	be = 1
x:
	if be != 0 {
		goto aI
	}
	goto bs
bt:
	be = 1
	goto x
bu:
	be = 0
	goto x
bw:
	be = 0
	goto x
aJ:
	m.StepsLeft = b - 1
	h3 = Fn12619(m, 9104394)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	bY = h3
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, ia, ib, ic, 16, 0)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	m.StepsLeft = b - 1
	Fn12960(m, l0, 3037, aL, h, 8767938, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lL + 1
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, lM, lN, lO, 16, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lQ].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	dP = 0
	m.StepsLeft = b - 1
	Fn12951(m, l0, h, 3069, 2, dP, dP, dP, 9096288, f+32)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
aM:
	eo = 0
	ii = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ii != 0 {
		goto by
	}
	an = eo
bz:
	er = an << 3
	ik = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	aM = m.T0[ik].(func(*base.Module, int32) int32)(m, er|4)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if aM == 0 {
		goto bx
	}
	if an == 0 {
		goto N
	}
	if an != 1 {
		goto bA
	}
	b1 = ba
bB:
	ex = aM + b1<<3
	ey = *(*int32)(unsafe.Add(a, uint32(ab+b1<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ir
N:
	*(*int32)(unsafe.Add(a, uint32(er+aM))) = 0
	is = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[is].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	i = aM
	goto aN
by:
	ep = eo
	bZ = ab + 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = ep + 1
	ij = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ij != 0 {
		ep = eq
		bZ = bZ + 4
		goto bC
	}
	an = eq
	goto bz
bA:
	bf = ab
	es = ba
	ao = aM
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	im = *(*int32)(unsafe.Add(a, uint32(et)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = im
	eu = 4
	in = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+eu))) = in
	ev = 8
	ew = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	io = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+ev))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = ip
	b0 = es + 2
	if an&-2 != b0 {
		bf = bf + ev
		es = b0
		ao = ao + 16
		goto bD
	}
	if an&1 == 0 {
		goto N
	}
	b1 = b0
	goto bB
aO:
	ap = 4
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bE:
	if aj != 0 {
		goto bF
	}
	bD = l
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	if bE != 0 {
		goto bH
	}
bI:
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if hn != 0 {
		bD = hn
		goto bG
	}
	dE = l0
	dF = l1
	dG = l2
	dH = l
	dI = h
	dJ = f
	dK = i
	dL = g
	dM = n
	dN = k
	goto M
bJ:
	m.StepsLeft = b - 1
	aN = Fn12618(m, ac, ar)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if aN == 0 {
		goto bK
	}
	iA = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	A = m.T0[iA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if A == 0 {
		goto bL
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	if i != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
	e = A
	s = aN
	b6 = ar + ac + 1
	goto aY
aU:
	if eF == 124 {
		goto bJ
	}
	eG = 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ac+eG))))
	ar = ar + eG
	eE = iv
	goto aT
aV:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = eH
	O = n
	P = k
	goto f
aW:
	b4 = i
	eI = -1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = eI + 1
	iy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iy != 0 {
		b4 = b4 + 8
		eI = eJ
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eJ
	goto aX
bK:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = 0
	O = n
	P = k
	goto f
bL:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = aN
	O = n
	P = k
	goto f
bM:
	b5 = i
	eK = -1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = eK + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iC != 0 {
		b5 = b5 + 8
		eK = eL
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = eL
	goto bN
h:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD <= 0 {
		goto bQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(by)))
	if lh != 6 {
		goto bR
	}
	if aD == 1 {
		bA = 0
		goto O
	}
	gV = 1
	bz = aD - gV
	gW = 0
	if aD != 2 {
		goto bS
	}
	g0 = gW
	g1 = gV
bT:
	g2 = 12
	g3 = by + g0*g2
	g4 = by + g1*g2
	lk = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = lk
	mf = *(*int64)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = mf
	bA = bz
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	bB = bA
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 <= bB {
		goto bU
	}
	aE = bB
bV:
	if aE <= 1 {
		goto bW
	}
	g7 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = aE * 12
	dz = g7
	dA = 0
	g8 = aE - g7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dA + dx
	g9 = 4
	ha = bC + g9
	lq = *(*int32)(unsafe.Add(a, uint32(ha)))
	dB = dy + dx
	hb = 8
	hc = dB - hb
	lr = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = lr
	hd = bC + hb
	ls = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = dB - g9
	lt = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bC)))
	dC = 12
	hf = dB - dC
	lv = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = lv
	*(*int32)(unsafe.Add(a, uint32(hc))) = lq
	*(*int32)(unsafe.Add(a, uint32(he))) = ls
	*(*int32)(unsafe.Add(a, uint32(hf))) = lu
	hg = 1
	hh = g8 - hg
	if dz < hh {
		dy = dy - dC
		dz = dz + hg
		dA = dA + dC
		g8 = hh
		goto bX
	}
	hi = dx
bY:
	hj = hi + aE*12
	*(*int64)(unsafe.Add(a, uint32(hj))) = 0
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE + 1
	if s != 0 {
		goto bZ
	}
b0:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hk != 0 {
		eC = hk
		Q = l
		ac = b6
		eD = aj
		aq = aC
		goto aS
	}
	goto bE
Q:
	if dt != 0 {
		goto b1
	}
b2:
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU != 0 {
		goto b3
	}
b4:
	lf = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	aj = au
	aC = av
	goto h
n:
	bL = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(e))) = bL
	j7 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[j7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if eD == 0 {
		goto b5
	}
	if aq != 512 {
		goto b6
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f3 = kb & 256
	f4 = base.B2i32(int32(uint32(f3)>>8) == 0)
	f5 = 512
	if f3 != 0 {
		aj = f4
		aC = f5
		goto h
	}
	au = f4
	av = f5
y:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bn == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f6 != 1 {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if kc != 2 {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if kd != 0 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if ke != 0 {
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	C = m.T0[kf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if C == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(C))) = hH
	kh = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	f7 = m.T0[kh].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f7
	if f7 == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = C
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	kj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = kj | 16384
	aj = au
	aC = av
	goto h
aZ:
	ad = Q
	goto g
a0:
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d
	l = Q
	goto a1
R:
	m.StepsLeft = b - 1
	Fn12726(m, e)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jU != 0 {
		goto c
	}
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = jV
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	switch jW {
	case 0:
		goto n
	default:
		goto c
	case 9, 10, 13, 32:
		goto b9
	case 47:
		goto ca
	}
S:
	if fO == 0 {
		goto c
	}
	goto R
d:
	fX = -1
	goto bl
T:
	co = ff
	cp = eW
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co == 0 {
		goto cb
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fj = fi - 9
	if base.B2i32(23 < uint32(fj))|base.B2i32(int32(1)<<(uint(fj)%32)&8388627 == 0) != 0 {
		fO = fi
		goto S
	}
	co = 0
	goto U
V:
	aS = fc
	cn = fd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto cc
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch fe {
	case 0:
		goto c
	default:
		bh = aS
		cq = fe
		goto I
	case 9, 10, 13, 32:
		goto cd
	}
z:
	fc = cm
	fd = 1
	goto V
ce:
	ff = 1
	goto T
a2:
	bg = b7
	b8 = b7 + 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch iG - 9 {
	case 0, 1, 4, 23:
		goto cg
	default:
	case 38:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iH != 46 {
		goto R
	}
	aO = b8
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	switch iI {
	case 0:
		goto ci
	default:
		goto c
	case 9, 10, 13, 32:
		goto cj
	case 47:
		goto ck
	}
cg:
	eM = 1
	eN = bg + eM
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	bg = eN
	b8 = b8 + eM
	goto cf
ck:
	cc = aO
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	switch eS - 9 {
	case 0, 1, 4, 23:
		goto cm
	default:
		fO = eS
		goto S
	case 38:
		goto cn
	}
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eO < aP {
		goto co
	}
	if aP <= 0 {
		goto cp
	}
	if 178956970 < uint32(aP) {
		goto c
	}
	eP = 1
	b9 = int32(uint32(aP+eP)>>(uint(eP)%32)) + aP
cq:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iL = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ca = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, iK, b9*12)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ca == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ca
	iN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = iN
	eQ = ca
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cb + 1
	eR = eQ + cb*12
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 2
	iO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iO != 0 {
		ad = l
		goto g
	}
	goto n
cj:
	aO = aO + 1
	goto ch
co:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cb = eO
	eQ = iJ
	goto cr
cp:
	b9 = 10
	goto cq
cn:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eT = iP - 9
	if int32(1)<<(uint(eT)%32)&8388627 != 0 {
		goto cs
	}
	eU = 0
ct:
	if eU != 0 {
		goto c
	}
	eV = 0
	m.StepsLeft = b - 1
	iQ = Fn12724(m, e, d, 6, eV, eV)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ != 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if iS == 0 {
		goto ce
	}
	ff = 0
	goto T
cm:
	cc = cd
	goto cl
cs:
	eU = base.B2i32(uint32(eT) <= 23)
	goto ct
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ce
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cf = iT
	goto a7
a5:
	ce = b3
	goto w
a6:
	ce = ap | 256
	goto w
a4:
	eY = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	t = eY
	goto a3
a8:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if i4 != 47 {
		goto k
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if i5 != 47 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e5 < aR {
		goto cu
	}
	if aR <= 0 {
		goto cv
	}
	if 178956970 < uint32(aR) {
		goto d
	}
	e6 = 1
	cj = int32(uint32(aR+e6)>>(uint(e6)%32)) + aR
cw:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i8 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ck = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, i7, cj*12)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if ck == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ck
	ja = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ja
	e7 = ck
	V = jb
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cl + 1
	e8 = e7 + cl*12
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(e8))) = 6
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if jc == e9 {
		goto cy
	}
	fa = V + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if jd == 0 {
		cm = fa
		goto z
	}
	fb = V + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	je = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if je == 0 {
		cm = fb
		goto z
	}
	fc = V + 3
	fd = 0
	goto V
a9:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if iU != 47 {
		fm = t
		R = d
		goto bb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eZ < aQ {
		goto cz
	}
	if aQ <= 0 {
		goto cA
	}
	if 178956970 < uint32(aQ) {
		goto d
	}
	e0 = 1
	cg = int32(uint32(aQ+e0)>>(uint(e0)%32)) + aQ
cB:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iX = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ch = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, iW, cg*12)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ch
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = iZ
	ci = i0
	e1 = ch
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ci + 1
	e2 = e1 + ci*12
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = e3
	*(*int64)(unsafe.Add(a, uint32(e2))) = 6
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if i1 == e3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if i2 == 0 {
		goto k
	}
	e4 = as + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bh = e4
	cq = i3
	goto I
cz:
	iV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = t
	ci = eZ
	e1 = iV
	goto cC
cA:
	cg = 10
	goto cB
cu:
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = e5
	e7 = i6
	V = t
	goto cx
cv:
	cj = 10
	goto cw
cy:
	cm = V
	goto z
cc:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	cn = 1
	goto W
cd:
	aS = aS + 1
	cn = 0
	goto W
cb:
	fg = 1
	fh = cp + fg
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	co = fg
	cp = fh
	goto U
ba:
	if fk != 17 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	m.StepsLeft = b - 1
	Fn12725(m, e)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jg != 0 {
		ad = l
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = jh
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	switch ji {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto cE
	}
	m.StepsLeft = b - 1
	Fn12726(m, e)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jk != 0 {
		ad = l
		goto g
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	cI = jm
	goto K
cE:
	fl = cr + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	cr = fl
	goto cD
bc:
	jo = *(*int32)(unsafe.Add(a, uint32(R)+28))
	cu = fm
	cv = fn
	fp = jo
	goto bf
bd:
	cs = 10
	goto be
bg:
	fs = 1
	ft = cw + fs
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	cw = ft
	cx = fs
	goto J
bh:
	cx = 0
	goto J
bk:
	bj = bi
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if jz == 47 {
		goto cG
	}
	if bk < B {
		goto cH
	}
	if B <= 0 {
		goto cI
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fB = 1
	cB = int32(uint32(B+fB)>>(uint(fB)%32)) + B
cJ:
	jJ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jK = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cC = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, jJ, cB*12)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if cC == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cB
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cC
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cD = jM
	cE = jN
	fC = cC
cK:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cE + 1
	fD = fC + cE*12
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(fD))) = 5
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jO == fE {
		goto cL
	}
	fG = 0
cM:
	cF = cD
	cG = fG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == 0 {
		goto cN
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	switch jP {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn12726(m, e)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jS != 0 {
		ad = l
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if fN == 47 {
		bj = fM
		goto cF
	}
	cI = fN
	goto K
bj:
	fv = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	bi = fv
	goto bi
Y:
	cH = fJ
	bl = fK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 0 {
		goto cQ
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fL = jQ - 9
	if base.B2i32(23 < uint32(fL))|base.B2i32(int32(1)<<(uint(fL)%32)&8388627 == 0) != 0 {
		goto cP
	}
	cH = 0
	bl = bl + 1
	goto Z
cL:
	fG = 1
	goto cM
aa:
	fJ = 1
	fK = fF
	goto Y
cG:
	if bk < B {
		goto cR
	}
	if B <= 0 {
		goto cS
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fw = 1
	cy = int32(uint32(B+fw)>>(uint(fw)%32)) + B
cT:
	jB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jC = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cz = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, jB, cy*12)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cz
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	jF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = jE
	cA = jF
	fx = cz
cU:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cA + 1
	fy = fx + cA*12
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(fy))) = 6
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if jG == fz {
		goto cV
	}
	fA = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if jH == 0 {
		fF = fA
		goto aa
	}
	fJ = 0
	fK = at + 2
	goto Y
cR:
	jA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	at = bj
	cA = bk
	fx = jA
	goto cU
cS:
	cy = 10
	goto cT
cV:
	fF = at
	goto aa
cH:
	jI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cD = bj
	cE = bk
	fC = jI
	goto cK
cI:
	cB = 10
	goto cJ
cN:
	fH = 1
	fI = cF + fH
	*(*int32)(unsafe.Add(a, uint32(e))) = fI
	cF = fI
	cG = fH
	goto X
cO:
	cG = 0
	goto X
cQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cH = 1
	goto Z
ca:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if fQ < aU {
		goto cW
	}
	if aU <= 0 {
		goto cX
	}
	if 178956970 < uint32(aU) {
		goto c
	}
	fR = 1
	cJ = int32(uint32(aU+fR)>>(uint(fR)%32)) + aU
cY:
	jY = *(*int32)(unsafe.Add(a, uint32(W)+28))
	jZ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cK = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, jY, cJ*12)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = cK
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	j2 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cL = j1
	cM = j2
	fS = cK
cZ:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cM + 1
	fT = fS + cM*12
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(fT))) = 5
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = cL
	cO = base.B2i32(j3 == fU)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 0 {
		goto c0
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	switch j4 {
	case 0, 47:
		goto c
	default:
	case 9, 10, 13, 32:
		goto c1
	}
	m.StepsLeft = b - 1
	Fn12726(m, e)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 0 {
		goto b7
	}
	goto c
b9:
	fP = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	bm = fP
	goto b8
cW:
	jX = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cL = bm
	cM = fQ
	fS = jX
	goto cZ
cX:
	cJ = 10
	goto cY
c0:
	fV = 1
	fW = cN + fV
	*(*int32)(unsafe.Add(a, uint32(e))) = fW
	cN = fW
	cO = fV
	goto ab
c1:
	cO = 0
	goto ab
b5:
	aj = 0
	aC = aq
	goto h
b6:
	if aq != 256 {
		goto c2
	}
	ka = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fZ = ka & 512
	f0 = 0
	f1 = base.B2i32(int32(uint32(fZ)>>9) == f0)
	f2 = 256
	if fZ == f0 {
		au = f1
		av = f2
		goto y
	}
	aj = f1
	aC = f2
	goto h
c2:
	fY = 1
	if aq != 0 {
		au = fY
		av = aq
		goto y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = fY
	av = j9 & 768
	goto y
o:
	kk = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	c = m.T0[kk].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if c == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	hI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	f8 = 3
	f9 = base.I32_div_s(f6, int32(2))
	if f9 <= f8 {
		goto c3
	}
	ga = f9
c4:
	gb = ga + 1
	km = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	gc = m.T0[km].(func(*base.Module, int32) int32)(m, gb<<4)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gc
	if gc == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = c
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV != 0 {
		goto c5
	}
c6:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gd&256 != 0 {
		goto c7
	}
c8:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ge <= 0 {
		goto c9
	}
	bo = 0
	ae = bo
	af = -1
	D = bo
	u = bo
	bp = ge
	X = bo
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = v + D*12
	kq = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch kq - 1 {
	case 0:
		goto db
	case 1:
		ah = D
		bt = aW
		cZ = bp
		ax = X
		goto A
	case 2:
		c5 = D
		bv = aW
		c6 = X
		goto B
	case 3:
		cV = D
		br = aW
		cW = X
		goto C
	default:
		q = ae
		w = af
		x = D
		y = u
		r = X
	case 5:
		de = D
		df = X
		goto D
	case 6:
		cP = D
		cQ = aW
		cR = X
		goto E
	case 7:
		c9 = D
		da = X
		goto F
	}
e:
	gN = x + 1
	gO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gN < gO {
		ae = q
		af = w
		D = gN
		u = y
		bp = gO
		X = r
		goto da
	}
	if r != 0 {
		goto dc
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = q
	gP = k5
dd:
	if gP&7 != 0 {
		goto de
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gQ&65536 == 0 {
		goto df
	}
dg:
	dg = 1
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k6 <= 0 {
		Y = a4
		ai = dg
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if gS&1 != 0 {
		Y = a4
		ai = dg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS | 1
	Y = a4
	ai = dg
i:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k7 <= Y {
		dt = bx
		goto Q
	}
	gT = bx + Y<<4
	k8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k8 | 2
	if ai == 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = au
	aC = av
	goto h
c3:
	ga = f8
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		goto dj
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ko + 1
dj:
	goto c6
c7:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kp | 32768
	goto c8
c9:
	a4 = 0
	gP = gd
	goto dd
D:
	if u != 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gM&65536 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gM | 65536
ac:
	q = ae
	w = af
	x = de
	y = 1
	r = df
	goto e
b:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = k4
	goto Q
F:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gH < a3 {
		goto dk
	}
	if a3 <= 0 {
		goto dl
	}
	if 134217727 < uint32(a3) {
		goto b
	}
	gI = 1
	db = int32(uint32(a3+gI)>>(uint(gI)%32)) + a3
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k1 = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	dc = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, k0, db<<4)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if dc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = k3
	gJ = dc
dn:
	gK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB + gK
	dd = gJ + aB<<4
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = gK
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	gL = 0
	if gL <= aB {
		q = aB
		w = aB
		x = c9
		y = gL
		r = da
		goto e
	}
	goto b
B:
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC < a2 {
		goto do
	}
	if a2 <= 0 {
		goto dp
	}
	if 134217727 < uint32(a2) {
		goto b
	}
	gD = 1
	c7 = int32(uint32(a2+gD)>>(uint(gD)%32)) + a2
dq:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	c8 = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, kV, c7<<4)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if c8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = kY
	gE = c8
dr:
	gF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA + gF
	bw = gE + aA<<4
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = kS
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = kT
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	gG = 0
	if aA < gG {
		goto b
	}
	q = aA
	w = aA
	x = c5
	y = gG
	r = c6
	goto e
ds:
	c5 = ag
	bv = v + 24
	c6 = j
	goto B
dt:
	c5 = j
	bv = v + 12
	c6 = j
	goto B
A:
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if gq|gr == 0 {
		goto du
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gx < a1 {
		goto dv
	}
	if a1 <= 0 {
		goto dw
	}
	if 134217727 < uint32(a1) {
		goto b
	}
	gy = 1
	c3 = int32(uint32(a1+gy)>>(uint(gy)%32)) + a1
dx:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kP = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	c4 = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, kO, c3<<4)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = kR
	gz = c4
dy:
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az + gA
	bu = gz + az<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	gB = 0
	if az < gB {
		goto b
	}
	q = az
	w = az
	x = ah
	y = gB
	r = ax
	goto e
dz:
	ah = ag
	bt = v + 24
	cZ = gg
	ax = j
	goto A
dA:
	ah = j
	bt = v + 12
	cZ = bp
	ax = j
	goto A
C:
	kz = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gl < aY {
		goto dB
	}
	if aY <= 0 {
		goto dC
	}
	if 134217727 < uint32(aY) {
		goto b
	}
	gm = 1
	cX = int32(uint32(aY+gm)>>(uint(gm)%32)) + aY
dD:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kD = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cY = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, kC, cX<<4)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = kF
	gn = cY
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ + 1
	bs = gn + aZ<<4
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = kz
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kA
	*(*int32)(unsafe.Add(a, uint32(bs))) = u | 8
	gp = 0
	if aZ < gp {
		goto b
	}
	q = aZ
	w = -1
	x = cV
	y = gp
	r = cW
	goto e
dF:
	cV = ag
	br = v + 24
	cW = j
	goto C
dG:
	cV = j
	br = v + 12
	cW = j
	goto C
E:
	kt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gh < aX {
		goto dH
	}
	if aX <= 0 {
		goto dI
	}
	if 134217727 < uint32(aX) {
		goto b
	}
	gi = 1
	cS = int32(uint32(aX+gi)>>(uint(gi)%32)) + aX
dJ:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kw = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cT = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, kv, cS<<4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = ky
	gj = cT
dK:
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + gk
	bq = gj + aw<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = kt
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	if aw < cU {
		goto b
	}
	q = aw
	w = aw
	x = cP
	y = cU
	r = cR
	goto e
db:
	if D != 0 {
		goto b
	}
	gf = 0
	if bp < 2 {
		Y = ae
		ai = gf
		goto i
	}
	j = 1
	kr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch kr - j {
	case 0:
		goto b
	case 1:
		goto dA
	case 2:
		goto dt
	case 3:
		goto dG
	default:
	case 5:
		de = j
		df = j
		goto D
	case 6:
		goto dL
	case 7:
		c9 = j
		da = j
		goto F
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gg < 3 {
		Y = ae
		ai = gf
		goto i
	}
	ag = 2
	ks = *(*int32)(unsafe.Add(a, uint32(v)+24))
	switch ks - 1 {
	case 0:
		goto b
	case 1:
		goto dz
	case 2:
		goto ds
	case 3:
		goto dF
	default:
		q = ae
		w = af
		x = ag
		y = u
		r = j
		goto e
	case 5:
		de = ag
		df = j
		goto D
	case 6:
	case 7:
		c9 = ag
		da = j
		goto F
	}
	cP = ag
	cQ = v + 24
	cR = j
	goto E
dL:
	cP = j
	cQ = v + 12
	cR = j
	goto E
dH:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = gh
	gj = ku
	goto dK
dI:
	cS = 4
	goto dJ
dB:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = gl
	gn = kB
	goto dE
dC:
	cX = 4
	goto dD
du:
	if base.B2i32(u == 0)|base.B2i32(cZ != ah+1) != 0 {
		q = ae
		w = af
		x = ah
		y = u
		r = ax
		goto e
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kG | 16384
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gs < a0 {
		goto dM
	}
	if a0 <= 0 {
		goto dN
	}
	if 134217727 < uint32(a0) {
		goto b
	}
	gt = 1
	c0 = int32(uint32(a0+gt)>>(uint(gt)%32)) + a0
dO:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kJ = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	c1 = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, kI, c0<<4)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = kL
	c2 = c1
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 1
	gu = c2 + ay<<4
	*(*int64)(unsafe.Add(a, uint32(gu)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(gu))) = 17
	if ay < 0 {
		goto b
	}
	gv = 0
	if af == -1 {
		goto dQ
	}
	gw = c2 + af<<4
	kM = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = kM | 32
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dM:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = gs
	c2 = kH
	goto dP
dN:
	c0 = 4
	goto dO
dQ:
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dv:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = gx
	gz = kN
	goto dy
dw:
	c3 = 4
	goto dx
do:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = gC
	gE = kU
	goto dr
dp:
	c7 = 4
	goto dq
dk:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = gH
	gJ = kZ
	goto dn
dl:
	db = 4
	goto dm
dc:
	Y = q
	ai = 0
	goto i
de:
	Y = a4
	ai = 1
	goto i
df:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gQ | 65536
	goto dg
dh:
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = k9 | 4
	goto di
b1:
	lc = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lc].(func(*base.Module, int32))(m, dt)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn12153(m, gU)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b4
bQ:
	bB = aD
	goto P
bR:
	bB = aD
	goto P
bS:
	ak = by
	du = gW
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = ak + 12
	md = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = md
	gY = ak + 20
	li = *(*int32)(unsafe.Add(a, uint32(gY)))
	lj = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lj
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = li
	gZ = ak + 24
	me = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(gX))) = me
	dv = du + 2
	if bz&-2 != dv {
		ak = gZ
		du = dv
		goto dR
	}
	if bz&1 == 0 {
		bA = bz
		goto O
	}
	g0 = dv
	g1 = du + 3
	goto bT
bU:
	if a5 <= 0 {
		goto dS
	}
	if 178956970 < uint32(a5) {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	g5 = 1
	dw = int32(uint32(a5+g5)>>(uint(g5)%32)) + a5
dT:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lm = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	g6 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ll, dw*12)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if g6 == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g6
	lo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = lo
	goto bV
dS:
	dw = 10
	goto dT
bW:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hi = lp
	goto bY
bZ:
	lw = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lw].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto b0
bF:
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if hl != 0 {
		goto dU
	}
dV:
	hm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hm != 0 {
		goto dW
	}
dX:
	lB = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lB].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = 0
	goto bI
dU:
	ly = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[ly].(func(*base.Module, int32))(m, hl)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn12153(m, hm)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto dX
bm:
	m.StepsLeft = b - 1
	Fn12720(m, H)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bn
bo:
	lG = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hp = lI
	goto bp
dY:
	m.StepsLeft = b - 1
	lV = Fn12953(m, Z, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto H
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hr = 8769354
	if dQ == hr {
		goto dZ
	}
	if dQ == 0 {
		goto d0
	}
	dR = dQ
	dS = hr
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hs != lU {
		goto d2
	}
	ht = 1
	if hs != 0 {
		dR = dR + ht
		dS = dS + ht
		goto d1
	}
	bF = 1
G:
	if bF != 0 {
		goto dY
	}
	goto ak
dZ:
	bF = 1
	goto G
d0:
	bF = 0
	goto G
d2:
	bF = 0
	goto G
al:
	bG = 1
	goto q
am:
	bG = 0
	goto q
ao:
	bG = 0
	goto q
ap:
	bH = 1
	goto r
aq:
	bH = 0
	goto r
as:
	bH = 0
	goto r
}
func Fn14608(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, a0, c, cg, ch, a1, ci, r, ab, a2, cj, e, ac, e0, ck int32
	var ad, e1, e2, e3, e4, e5, cl, C, e6, cm, cn, co, e7, e8, e9, cp int32
	var fa, D, ae, w, fb, fc, fd, fe, cq, ff, x, fg, fh, fi, E, a3 int32
	var fj, cr, af, fk, fl, fm, fn, cs, F, ct, a4, G, cu, cv, a5, fo int32
	var fp, fq, fr, H, cw, fs, ft, a6, cx, ag, fu, fv, fw, fx, s, cy int32
	var fy, a7, cz, a8, fz, fA, fB, fC, ah, cA, fD, fE, fF, fG, cB, fH int32
	var l, fI, fJ, cC, a9, fK, cD, fL, fM, fN, ai, cE, fO, aj, fP, ba int32
	var fQ, fR, fS, ak, fT, cF, fU, cG, al, fV, fW, fX, fY, fZ, cH, am int32
	var cI, f0, cJ, f1, f2, f3, an, bb, f4, f5, f6, f7, f8, cK, f9, cL int32
	var ao, ga, gb, gc, gd, ge, bc, cM, cN, cO, bd, gf, gg, gh, gi, t int32
	var be, ap, gj, gk, gl, gm, gn, cP, gp, gq, cQ, aq, gr, gs, gt, gu int32
	var gv, cR, cS, bf, gw, cT, gx, gy, bg, gz, I, ar, cU, gA, cV, as int32
	var gB, gC, gD, gE, gF, bh, gG, cW, bi, gH, gI, gJ, gK, J, cX, gL int32
	var bj, gM, cY, cZ, n, c0, gN, c1, gO, gP, c2, gQ, at, c3, c4, c5 int32
	var c6, gR, gS, gT, gU, c7, K, au, c8, c9, da, db, gV, gW, gX, gY int32
	var L, gZ, dc, av, g0, g1, g2, g3, g4, dd, aw, de, df, dg, dh, g5 int32
	var g6, g7, g8, u, ax, g9, ha, hb, hc, hd, di, dj, dk, dl, he, dm int32
	var ay, hf, hg, hh, hi, hj, dn, do, bk, hk, hl, hm, hn, az, bl, bm int32
	var ho, dp, hp, hq, hr, aA, dq, bn, hs, ht, hu, hv, dr, ds, bo, aB int32
	var aC, hw, dt, hx, hy, hz, aD, du, hA, bp, hB, hC, bq, hD, hE, dv int32
	var br, hF, hG, hH, hI, aE, dw, bs, hJ, dx, hK, hL, hM, aF, dy, hN int32
	var bt, dz, hO, dA, bu, dB, hP, bv, dC, dD, bw, hQ, hR, hS, hT, N int32
	var hU, dE, bx, hV, dF, hW, hX, hY, aG, hZ, dG, by, h0, dH, h1, dI int32
	var bz, h2, dJ, h3, h4, h5, aH, dK, h6, h7, h8, dL, bA, h9, dM, ia int32
	var ib, ic, aI, dN, id, dO, dP, bB, ie, ig, ih, ii, O, dQ, dR, bC int32
	var ij, dS, ik, il, im, aJ, dT, in, io, ip, iq, dU, ir, aK, g, y int32
	var is, dV, k, f, it, iu, iv, z, d, iw, ix, p, iy, iz, iA, dW int32
	var A, iB, iC, iD, dX, iE, dY, bD, iF, iG, iH, dZ, bE, iI, iJ, iK int32
	var iL, aL, d0, bF, iM, d1, iN, iO, iP, aM, bG, bH, iQ, d2, iR, iS int32
	var iT, aN, d3, bI, iU, d4, bJ, d5, bK, P, iV, aO, iW, iX, d6, iY int32
	var iZ, d7, i0, i1, i2, i3, i4, aP, aQ, d8, B, bL, bM, i5, d9, i6 int32
	var i7, i8, aR, i9, ja, Q, bN, jb, ea, i, bO, eb, bP, jc, bQ, jd int32
	var je, jf, ec, jg, R, ed, ee, aS, jh, aT, bR, bS, ji, jj, jk, ef int32
	var j, bT, aU, eg, jl, jm, jn, jo, S, eh, bU, jp, jq, jr, js, T int32
	var ei, jt, ej, ek, ju, v, bV, jv, jw, jx, jy, U, el, bW, jz, jA int32
	var jB, jC, V, bX, jD, aV, bY, jE, jF, jG, jH, W, aW, jI, jJ, X int32
	var em, en, jK, jL, jM, jN, Y, eo, jO, jP, jQ, ep, eq, jR, jS, jT int32
	var er, jU, es, jV, jW, jX, jY, jZ, et, j0, aX, j1, eu, j2, bZ, j3 int32
	var b0, b1, j4, j5, j6, ev, j7, j8, ew, j9, ka, kb, ex, q, b2, kc int32
	var ey, kd, ez, eA, ke, eB, kf, kg, eC, b3, eD, eE, Z, kh, ki, kj int32
	var kk, kl, b4, km, eF, kn, aY, ko, eG, kp, eH, kq, kr, ks, b5, o int32
	var kt, ku, b6, b7, eI, eJ, b8, kv, kw, kx, eK, eL, ky, eM, b9, eN int32
	var kz, eO, eP, ca, cb, eQ, kA, cc, cd, kB, eR, ce, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, eS, eT, kK, cf, kL, eU, aZ, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU int32
	var eV, eW, eX, kV, eY, eZ, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fp, fA, fL, f1, gg, gx, gI, gS, gW, g6, hl, hp, hG, hK, hR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hW, h3, ia, ig, ik, iJ, iN, iR, i6, je, jm, jq, jw, jA, jF, jL
	aa = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cg == aa {
		cf = aa
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = a1 + 8
	r = aa
	ab = cg
	a2 = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = ab - 1
	e = l0 + 760 + cj*104
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ac != 0 {
		goto K
	}
	ae = a2
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if fb == 191 {
		l = r
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	if fc != 2 {
		l = r
		goto c
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ab != fd {
		l = r
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if fe&2 == 0 {
		l = r
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+55)))
	if ff&128 == 0 {
		l = r
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+30)))
	if x == 0 {
		l = r
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(fg+x<<1))))
	if fh < 36 {
		l = r
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	E = fi + 1
	a3 = 0
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	if fj == a3 {
		a4 = a3
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fk <= af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af + 1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cs = 20
	F = fn + af*cs
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	a4 = af
m:
	G = a3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = G + E
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fo <= a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a5 + 1
	fr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = fr + a5*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(H))) = 95
P:
	cw = G + 1
	if x != cw {
		G = cw
		goto N
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x + fs + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if ft == 38 {
		goto Q
	}
	a6 = 24
R:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fu <= ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	s = fx + ag*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cx
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cy)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	fy = 253
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(fy)
	a7 = ag
T:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fz <= a8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a8 + 1
	fC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ah = fC + a8*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967305
V:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if fD == 0 {
		l = a7
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF != 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cB = fG + a4*20
X:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = fH
	l = a7
c:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci+fI*48)+15)))
	if fJ&4 == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fK <= a9 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a9 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fN + a9*20
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(ai))) = 9
n:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if fO != 0 {
		goto Z
	}
aa:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = f9 ^ -1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if ga+gb < 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gd+cL<<2))) = ge
ac:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if bc == 191 {
		ar = l
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gf <= bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	gi = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = gi + bd*20
	be = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cO
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(be)
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < ap {
		goto af
	}
ag:
	if l != 0 {
		goto ah
	}
ai:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gp == 0 {
		goto aj
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cQ = gq ^ -1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	if gr+gs < 0 {
		goto ak
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	*(*int32)(unsafe.Add(a, uint32(gu+cQ<<2))) = ap
al:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cR = gv - 1
	cS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gw <= bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bf + 1
	bg = 0
	gz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = gz + bf*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(I))) = 62
	ar = bg
e:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cU == gA {
		goto o
	}
	cV = cU ^ -1
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(as)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(as)+68))
	if gB+gC < 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(as)+72))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gE+cV<<2))) = gF
o:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bh == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cW = int32(uint32(gG) >> 1)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gH <= bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bi + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = gK + bi*20
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(J))) = 62
p:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if gL&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bj <= 0 {
		goto q
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cY = 24
	cZ = bj + 1
	n = gM + bj*cY - cY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = n + 20
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gN != 191 {
		goto aq
	}
ar:
	dk = 1
	dl = cZ - dk
	if dk < dl {
		cZ = dl
		n = n - 24
		goto ap
	}
q:
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dm = he ^ -1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if hf+hg < 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hi+dm<<2))) = hj
at:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if dn == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hk <= bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bk + 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	az = hn + bk*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(az))) = 68
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 0 {
		goto av
	}
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo != 0 {
		goto ax
	}
ay:
	if 1 < ab {
		r = ar
		ab = cj
		a2 = ae
		goto J
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ir == 0 {
		cf = ae
		goto l
	}
	aK = 0
	g = l0 + 760
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+88))
	is = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if is != 0 {
		goto aA
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	bZ = a1 + 8 + j2*48
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+13)))
	if j3&64 != 0 {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if eD&576 != 0 {
		goto aC
	}
	if eD&8192 == 0 {
		goto b
	}
	eE = g + 80
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(eE)))
	if Z == 0 {
		goto b
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+83)))
	if kh != 0 {
		goto b
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if ki == 0 {
		b4 = ch
		goto s
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+28)))
	if kk&128 != 0 {
		b4 = ch
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = kl
s:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+56)))
	if km&8 == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if eF == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = eF
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if kn == ko {
		goto aF
	}
aG:
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if eG != 0 {
		aY = eG
		goto aE
	}
t:
	kp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eH = kp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+83)))
	if kr == 0 {
		goto aH
	}
	b5 = 75670256
aI:
	o = b5
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if kt != ku {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b6 != 20 {
		goto aK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kI
d:
	eS = o + 20
	if uint32(eS) < uint32((b4-eH)*20+b5) {
		o = eS
		goto aJ
	}
b:
	eT = aK + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(eT) < uint32(kK) {
		aK = eT
		g = g + 104
		goto az
	}
	cf = ae
l:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eU = kL ^ -1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	if kM+kN < 0 {
		goto aL
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(kP+eU<<2))) = kQ
u:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(kR)
	m.StepsLeft = b - 1
	Fn14773(m, a0, l0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+23)))
	kU = kT - cf
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(kU)
	m.StepsLeft = b
	return
K:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ck = e0 ^ -1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	if e1+e2 < 0 {
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(e5+ck<<2))) = cl
	C = cl
aN:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = C
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cm = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if e7 <= C {
		goto aO
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + cp
	fa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = fa + C*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(D))) = 68
aP:
	ae = a2 + 1
	goto L
aM:
	m.StepsLeft = b - 1
	Fn14676(m, ad, c, ck)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
		C = e4
		goto aN
	}
a:
	m.StepsLeft = b
	return
aO:
	m.StepsLeft = b - 1
	e8 = Fn14124(m, c, 68, co, cn, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aP
M:
	m.StepsLeft = b - 1
	fl = Fn14124(m, c, 20, cr, E, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	a4 = fl
	goto m
O:
	m.StepsLeft = b - 1
	fp = Fn14124(m, c, 95, cv, G, cu)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto P
Q:
	a6 = 21
	goto R
S:
	m.StepsLeft = b - 1
	fv = Fn14112(m, c, a6, cx, 0, E, x)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a7 = fv
	goto T
U:
	m.StepsLeft = b - 1
	fA = Fn14124(m, c, 9, 1, cz, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto V
W:
	cB = 75670256
	goto X
Y:
	cD = 0
	m.StepsLeft = b - 1
	fL = Fn14124(m, c, 9, cD, cC, cD)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto n
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fP <= aj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + 1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = fS + aj*20
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+1)) = eV
	fT = 9
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fT)
	*(*int64)(unsafe.Add(a, uint32(ak)+9)) = eV
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	cF = aj
aR:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = fU ^ -1
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fV+fW < 0 {
		goto aS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(fZ+cG<<2))) = cH
	am = cH
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if f0 <= am {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	an = f3 + am*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(an))) = 131
aV:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bb {
		goto aW
	}
aX:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+83)))
	if f7 != 0 {
		goto aY
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cK = f8 + cF*20
aZ:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bb
	goto aa
aQ:
	ba = 0
	m.StepsLeft = b - 1
	fQ = Fn14124(m, c, 9, ba, ba, ba)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cF = fQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn14676(m, al, c, cG)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = fY
	goto aT
aU:
	cJ = 0
	m.StepsLeft = b - 1
	f1 = Fn14124(m, c, 131, cI, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto aV
aW:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f4+bb*20-18))) = uint16(f5)
	goto aX
aY:
	cK = 75670256
	goto aZ
ab:
	m.StepsLeft = b - 1
	Fn14676(m, ao, c, cL)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	gg = Fn14124(m, c, bc, cO, cN, cM)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto ae
af:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint16)(unsafe.Add(a, uint32(gj+ap*20-18))) = uint16(gk)
	goto ag
ah:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+83)))
	if gm != 0 {
		goto a0
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cP = gn + l*20
a1:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ap
	goto ai
a0:
	cP = 75670256
	goto a1
aj:
	ar = 0
	goto e
ak:
	m.StepsLeft = b - 1
	Fn14676(m, aq, c, cQ)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto al
am:
	cT = 0
	m.StepsLeft = b - 1
	gx = Fn14124(m, c, 62, cS, cR, cT)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ar = cT
	goto e
an:
	m.StepsLeft = b - 1
	Fn14676(m, as, c, cV)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto o
ao:
	m.StepsLeft = b - 1
	gI = Fn14124(m, c, 62, cW, bh, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto p
aq:
	c1 = n + 12
	gO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gO == 0 {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	c2 = gP & 263168
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if gQ == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if c2 == 262144 {
		goto a2
	}
	c3 = 2
a3:
	c4 = at + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gR <= at {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = at + 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c7 = 20
	K = gU + at*c7
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
v:
	if c2 != 262144 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c8 = au + 2
	c9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	da = *(*int32)(unsafe.Add(a, uint32(n+8)))
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gV <= au {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	L = gY + au*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(L))) = 64793
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dc = gZ ^ -1
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(av)+64))
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if g0+g1 < 0 {
		goto a6
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(av)+72))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(g4+dc<<2))) = dd
	aw = dd
a7:
	de = n + 4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if g5 <= aw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = g8 + aw*20
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dh
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(ax)
a9:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+83)))
	if hb != 0 {
		goto ba
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	di = 20
	dj = hc + hd*di - di
bb:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = g9
	goto ar
a2:
	c3 = 3
	goto a3
a4:
	m.StepsLeft = b - 1
	gS = Fn14124(m, c, 20, c6, c4, c5)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto v
a5:
	m.StepsLeft = b - 1
	gW = Fn14112(m, c, 25, db, c8, da, c9)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto f
a6:
	m.StepsLeft = b - 1
	Fn14676(m, av, c, dc)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aw = g3
	goto a7
a8:
	m.StepsLeft = b - 1
	g6 = Fn14124(m, c, dg, dh, df, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto a9
ba:
	dj = 75670256
	goto bb
as:
	m.StepsLeft = b - 1
	Fn14676(m, ay, c, dm)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	hl = Fn14124(m, c, 68, do, 0, 1)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto r
av:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ho <= bm {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bm + 1
	hr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = hr + bm*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(aA))) = 9
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+83)))
	if ht != 0 {
		goto be
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = hu + hv*20
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = bn
	ds = dr - 40
bf:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = bn
	goto aw
bc:
	dp = 0
	m.StepsLeft = b - 1
	hp = Fn14124(m, c, 9, dp, bl, dp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[14])) = bn
	ds = 75670256
	goto bf
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hw <= aC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aC + 1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = hz + aC*20
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD))) = 60
	du = aC
bh:
	if aB&64 != 0 {
		goto w
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	bp = ci + hA*48
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+13)))
	if hB&64 == 0 {
		goto x
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hE = int32(*(*int16)(unsafe.Add(a, uint32(hD)+34)))
	dv = bq + hE - 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hF <= br {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = br + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aE = hI + br*20
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(aE))) = 76
x:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hJ <= bs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bs + 1
	hM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aF = hM + bs*20
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aF))) = 138
w:
	dy = aB & 8192
	if aB&512 == 0 {
		goto bk
	}
	if dy == 0 {
		goto bl
	}
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if dz == 0 {
		goto bn
	}
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dA = -1
	bu = hO + 12
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = dA + 1
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dz != hP {
		dA = dB
		bu = bu + 16
		goto bo
	}
	bv = dB
bp:
	dC = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hQ <= bw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bw + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	N = hT + bw*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(N))) = 102
br:
	m.StepsLeft = b - 1
	Fn14637(m, h, bt)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
bl:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hV <= bx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bx + 1
	hY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aG = hY + bx*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aG))) = 138
g:
	if aB&2048 == 0 {
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hZ <= 0 {
		goto y
	}
	dG = 0
	by = 20
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dH = h0 + by
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if h1 == 191 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH-20)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h2 <= bz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bz + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = h5 + bz*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(aH))) = 138
z:
	dK = dG + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if dK < h6 {
		dG = dK
		by = by + 24
		goto bt
	}
y:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if h7 == 0 {
		goto A
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dL = int32(uint32(h8) >> 1)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h9 <= bA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bA + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aI = ic + bA*20
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(aI))) = 72
A:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if id == 68 {
		goto bw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ij <= bC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bC + 1
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = im + bC*20
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 9
h:
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io)+83)))
	if ip != 0 {
		goto by
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = iq + du*20
bz:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = in
	goto ay
bg:
	dt = 0
	m.StepsLeft = b - 1
	hx = Fn14124(m, c, 60, bo, dt, dt)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	du = hx
	goto bh
bi:
	m.StepsLeft = b - 1
	hG = Fn14124(m, c, 76, 0, bq, dv)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto x
bj:
	dx = 0
	m.StepsLeft = b - 1
	hK = Fn14124(m, c, 138, dw, dx, dx)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto w
bk:
	if dy == 0 {
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hN != 0 {
		goto bm
	}
	goto g
bn:
	bv = -32768
	goto bp
bq:
	m.StepsLeft = b - 1
	hR = Fn14124(m, c, 102, dD, dC, bv)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto br
bs:
	dF = 0
	m.StepsLeft = b - 1
	hW = Fn14124(m, c, 138, dE, dF, dF)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto g
bu:
	dJ = 0
	m.StepsLeft = b - 1
	h3 = Fn14124(m, c, 138, dI, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto z
bv:
	dM = 0
	m.StepsLeft = b - 1
	ia = Fn14124(m, c, 72, dM, dL, dM)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto A
bw:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(ie <= bB) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = bB + 1
		ii = *(*int32)(unsafe.Add(a, uint32(c)+104))
		O = ii + bB*20
		dQ = 0
		*(*int32)(unsafe.Add(a, uint32(O)+16)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+8)) = dO
		*(*int32)(unsafe.Add(a, uint32(O)+4)) = dP
		*(*int32)(unsafe.Add(a, uint32(O))) = 10
		goto h
	}
	m.StepsLeft = b - 1
	ig = Fn14124(m, c, 10, dP, dO, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto h
bx:
	dS = 0
	m.StepsLeft = b - 1
	ik = Fn14124(m, c, 9, dS, dR, dS)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto h
by:
	dU = 75670256
	goto bz
aA:
	eW = 0
	dV = m.G0
	k = dV + -64
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if 100 <= uint32(it) {
		goto bA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)+88))
	z = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	p = iw + ix*48 + 8
	iy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = iz
	m.StepsLeft = b - 1
	Fn14594(m, f, 1, 8528717, k)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if 0 < aK {
		goto bB
	}
	eZ = eW
bC:
	bI = 0
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if iU&64 != 0 {
		B = bI
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d4 <= 0 {
		B = bI
		goto i
	}
	kW = *(*int64)(unsafe.Add(a, uint32(iv)+8))
	bJ = d4
	d5 = 0
	bK = 40
	P = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aO = iV + bK
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aO-30))))
	if iW&32770 != 0 {
		goto bE
	}
bF:
	kX = *(*int64)(unsafe.Add(a, uint32(aO)))
	if kX&(kW|eZ^-1) != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO-40)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+4)))
	if iY&3 != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f)))
	d7 = 0
	m.StepsLeft = b - 1
	i0 = Fn14550(m, iZ, d6, d7, d7)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn14507(m, f, P, i0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aP = i4
	aQ = i2
B:
	d8 = d5 + 1
	if d8 < aP {
		bJ = aP
		d5 = d8
		bK = bK + 48
		P = aQ
		goto bD
	}
	B = aQ
i:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if i5 <= bM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bM + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aR = i8 + bM*20
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aR))) = 138
C:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967297
	kY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(p)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	ja = i9 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ja)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = k3
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(Q)
	m.StepsLeft = b - 1
	bN = Fn14597(m, f, dV+-56, B, Q, Q, Q, 4096, Q)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if bN != 0 {
		goto bH
	}
bI:
	if B != 0 {
		goto bJ
	}
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+252))
	if ep != 0 {
		goto bL
	}
	es = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = es
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	jW = jV - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(jW)
bN:
	m.G0 = k - -64
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+41)))
	if jX&2 == 0 {
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)+32))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+56)))
	if jZ&8 == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if et == 0 {
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = et
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if j0 == j1 {
		goto bP
	}
bQ:
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if eu != 0 {
		aX = eu
		goto bO
	}
	goto b
bA:
	m.StepsLeft = b - 1
	Fn13984(m, f, 8520054, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bN
bB:
	dW = aK
	A = l0 + 848
	eX = eW
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	kV = *(*int64)(unsafe.Add(a, uint32(iB)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(A-20))))
	dX = iC + iD*48
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+21)))
	if iE&64 == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(dY)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dZ = bD + iH - 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iI <= bE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aL = iL + bE*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(aL))) = 76
D:
	d0 = *(*int32)(unsafe.Add(a, uint32(A-84)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iM <= bF {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bF + 1
	iP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aM = iP + bF*20
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(aM))) = 138
bU:
	bG = *(*int32)(unsafe.Add(a, uint32(A-80)))
	if bG == 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iQ <= bH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH + 1
	iT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aN = iT + bH*20
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aN))) = 138
E:
	eY = eX | kV
	d3 = dW - 1
	if d3 != 0 {
		dW = d3
		A = A + 104
		eX = eY
		goto bR
	}
	eZ = eY
	goto bC
bS:
	m.StepsLeft = b - 1
	iJ = Fn14124(m, d, 76, 0, bD, dZ)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto D
bT:
	d1 = 0
	m.StepsLeft = b - 1
	iN = Fn14124(m, d, 138, d0, d1, d1)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bU
bV:
	d2 = 0
	m.StepsLeft = b - 1
	iR = Fn14124(m, d, 138, bG, d2, d2)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto E
bE:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(aO-28))))
	if iX != 8192 {
		B = P
		goto i
	}
	goto bF
bG:
	d9 = 0
	m.StepsLeft = b - 1
	i6 = Fn14124(m, d, 138, bL, d9, d9)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto C
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+48))
	i = ea + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+28)))
	if jc&128 == 0 {
		goto bW
	}
	ee = bP + 8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ee)))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+55)))
	if jh&3 != 2 {
		ee = aS + 20
		goto bX
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+50)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ea + aT
	if aT == 0 {
		goto bY
	}
	bR = 0
	bS = i
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jj = int32(*(*int16)(unsafe.Add(a, uint32(ji+bR))))
	m.StepsLeft = b - 1
	Fn14638(m, d, bP, bO, jj, bS)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	ef = bR + 2
	if aT<<1 != ef {
		bR = ef
		bS = bS + 1
		goto bZ
	}
	j = aT
j:
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bT == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	eg = aU + 2
	jl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jl <= aU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aU + 1
	jo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	S = jo + aU*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S))) = 64833
F:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jp <= bU {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bU + 1
	js = *(*int32)(unsafe.Add(a, uint32(d)+104))
	T = js + bU*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(T))) = 64796
b2:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if ei == 0 {
		goto b3
	}
	ek = ei - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ek)
	ju = *(*int32)(unsafe.Add(a, uint32(f+ek&255<<2)+132))
	v = ju
b4:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jv <= bV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bV + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	U = jy + bV*20
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(U))) = 98
b6:
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jz <= bW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bW + 1
	jC = *(*int32)(unsafe.Add(a, uint32(d)+104))
	V = jC + bW*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(V))) = 64908
b8:
	if v == 0 {
		goto G
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(bX) {
		goto G
	}
	jD = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(f+bX<<2)+132)) = v
G:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bY == 0 {
		X = aV
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jE <= aV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aV + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)+104))
	W = jH + aV*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(W))) = 64955
ca:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aW <= 0 {
		X = aW
		goto H
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	jJ = 16
	*(*uint16)(unsafe.Add(a, uint32(jI+aW*20-18))) = uint16(jJ)
	X = aW
H:
	em = *(*int32)(unsafe.Add(a, uint32(z)+12))
	en = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jK <= X {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = X + 1
	jN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Y = jN + X*20
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(Y))) = 10
cc:
	m.StepsLeft = b - 1
	Fn14608(m, bN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto bI
bW:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(jd <= bQ) {
		ec = 1
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = bQ + ec
		jg = *(*int32)(unsafe.Add(a, uint32(d)+104))
		R = jg + bQ*20
		ed = 0
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = bO
		*(*int32)(unsafe.Add(a, uint32(R))) = 136
		j = ec
		goto j
	}
	m.StepsLeft = b - 1
	je = Fn14124(m, d, 136, bO, i, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	j = 1
	goto j
bY:
	j = 0
	goto j
b0:
	m.StepsLeft = b - 1
	jm = Fn14112(m, d, 65, bT, eg, i, j)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto F
b1:
	m.StepsLeft = b - 1
	jq = Fn14112(m, d, 28, eh, eb, i, j)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b2
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ej = jt + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ej
	v = ej
	goto b4
b5:
	m.StepsLeft = b - 1
	jw = Fn14124(m, d, 98, i, j, v)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	jA = Fn14112(m, d, 140, el, v, i, j)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	jF = Fn14112(m, d, 187, bY, 0, i, j)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	jL = Fn14124(m, d, 10, en, em, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto cc
bJ:
	jP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn13926(m, jP, B)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto bK
bL:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(eq)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+83)))
	if jS != 0 {
		goto cd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	er = jT + ep*20
ce:
	jU = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = jU
	goto bM
cd:
	er = 75670256
	goto ce
bP:
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = -1
	goto bQ
aB:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+83)))
	if j5 == 0 {
		goto cf
	}
	ev = 75670256
cg:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+83)))
	if j8 != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b1)+108))
	if ew <= b0 {
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	ex = ew - b0
	q = ev
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = q + 4
	kc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if kc != j9 {
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ey != 136 {
		goto ci
	}
	kg = 127
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kg)
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
k:
	eC = ex - 1
	if eC != 0 {
		ex = eC
		q = q + 20
		goto ch
	}
	goto b
cf:
	j6 = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	ev = j6 + b0*20
	goto cg
ci:
	if ey != 95 {
		goto k
	}
	kd = 81
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kd)
	ez = 2
	*(*uint16)(unsafe.Add(a, uint32(q+ez))) = uint16(ez)
	eA = q + 8
	ke = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = q + 12
	kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = kf
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = kb + ke
	goto k
aC:
	eE = y + 32
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = -1
	goto aG
aH:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = ks + eH*20
	goto aI
cj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cd
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kJ
	goto d
aK:
	if b6 == 136 {
		kG = 144
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(kG)
		kH = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = kH
		goto d
	}
	if b6 != 95 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	if eI&128 != 0 {
		goto ck
	}
	eK = 0
	eL = base.I32_extend16_s(b7)
	if base.B2i32(eI&32 == eK)|base.B2i32(eL < eK) != 0 {
		cb = eL
		goto I
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eM = b7
	b9 = ky + 10
	eN = -1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	eO = 1
	eP = eN + eO
	ca = int32(uint32(kz)>>5)&eO + eM
	if eP < base.I32_extend16_s(ca) {
		eM = ca
		b9 = b9 + 12
		eN = eP
		goto cl
	}
	cb = ca
I:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+52)))
	if eQ != 0 {
		goto cm
	}
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ce&67108928 == 0 {
		goto d
	}
	if ce&64 != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ce & -67108929
	kD = *(*int32)(unsafe.Add(a, uint32(g)+40))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	m.StepsLeft = b - 1
	Fn14783(m, h, kD-1, a1, g, kE)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto d
ck:
	eJ = b3 + 8
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+55)))
	if kv&3 != 2 {
		eJ = b8 + 20
		goto cp
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(kw+b7<<1))))
	cb = kx
	goto I
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cc = kA
	cd = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if cb&65535 == kB {
		goto cj
	}
	eR = cd + 1
	if eQ != eR {
		cc = cc + 2
		cd = eR
		goto cq
	}
	goto cn
co:
	m.StepsLeft = b - 1
	Fn13984(m, h, 8542419, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	goto d
aL:
	m.StepsLeft = b - 1
	Fn14676(m, aZ, c, eU)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn21626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, oB, o, fc, fd, fe, aF, ff, fg, aG, y, ao, f, as, cc, t int32
	var oC, oD, oE, oF, oG, aH, cd, ce, aI, fh, fi, cf, fj, fk, fl, fm int32
	var fn, fo, fp, cg, fq, fr, aJ, fs, ch, ft, aK, fu, fv, A, fw, B int32
	var oH, ci, oI, fx, oJ, fy, oK, fz, oL, fA, oM, fB, oN, fC, fD, fE int32
	var fF, cj, ck, fG, fH, oO, oP, oQ, oR, fI, fJ, fK, fL, oS, oT, l int32
	var cl, e, j, i, cm, cn, aL, fM, fN, co, fO, fP, fQ, fR, fS, fT int32
	var fU, cp, fV, fW, aM, fX, cq, fY, aN, fZ, f0, C, f1, D, oU, cr int32
	var oV, f2, oW, f3, oX, f4, oY, f5, oZ, f6, o0, f7, f8, f9, ga, cs int32
	var ct, cu, cv, aO, gb, gc, cw, gd, ge, gf, gg, gh, gi, gj, cx, gk int32
	var gl, aP, gm, cy, gn, aQ, gp, gq, E, gr, F, o1, cz, o2, gs, o3 int32
	var gt, o4, gu, o5, gv, o6, gw, o7, gx, gy, gz, gA, cA, cB, ag, ah int32
	var c, ap, gB, cC, aR, gC, gD, aS, aT, gE, ai, gF, cD, o8, o9, cE int32
	var gG, gH, gI, gJ, pa, gK, gL, cF, gM, gN, gO, cG, gP, pb, pc, d int32
	var pd, gQ, cH, pe, gR, cI, aU, gS, gT, gU, gV, gW, cJ, gX, gY, gZ int32
	var g0, cK, g1, g2, g3, cL, g4, aV, g5, g6, aW, G, g7, H, pf, cM int32
	var pg, g8, ph, g9, pi, ha, pj, hb, pk, hc, pl, hd, he, hf, hg, cN int32
	var cO, hh, hi, pm, hj, pn, hk, po, hl, I, aX, aY, hm, hn, ho, g int32
	var k, hp, at, hq, hr, hs, ht, hu, v, hv, pp, pq, pr, cP, cQ, cR int32
	var aZ, hw, cS, hx, hy, hz, hA, hB, hC, hD, hE, cT, hF, hG, a0, cU int32
	var hH, hI, a1, hJ, hK, J, hL, K, ps, cV, pt, hM, pu, hN, pv, hO int32
	var pw, hP, px, hQ, py, hR, hS, hT, hU, cW, cX, cY, cZ, c0, a2, hV int32
	var c1, hW, hX, hY, hZ, h0, h1, h2, h3, c2, h4, h5, a3, c3, h6, h7 int32
	var a4, h8, h9, L, ia, N, pz, c4, pA, ib, pB, ic, pC, id, pD, ie int32
	var pE, ig, pF, ih, ii, ij, ik, c5, c6, pG, a5, c7, il, im, in, pH int32
	var pI, io, ip, pJ, iq, pK, pL, pM, c8, a6, p, au, O, a7, ir, c9 int32
	var is, av, it, iu, iv, iw, ix, pN, iy, pO, da, a8, iz, iA, a9, iB int32
	var iC, iD, iE, ba, db, iF, bb, iG, iH, bc, iI, P, iJ, Q, pP, dc int32
	var pQ, iK, pR, iL, pS, iM, pT, iN, pU, iO, pV, iP, iQ, iR, iS, dd int32
	var de, R, iT, df, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, dg, iU, bd, be, bf, iV, iW, iX, p9, dh, iY, di, iZ, qa, dj int32
	var i0, dk, dl, i1, i2, i3, i4, i5, i6, i7, i8, i9, qb, dm, ja, dn int32
	var jb, do, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, dp int32
	var jc, bg, bh, bi, jd, je, jf, qp, dq, jg, dr, jh, qq, ds, ji, dt int32
	var du, jj, jk, jl, jm, jn, jo, jp, jq, jr, qr, dv, js, dw, qs, aw int32
	var jt, dx, dy, ju, jv, qt, qu, jw, jx, qv, jy, qw, qx, qy, jz, bj int32
	var ax, n, h, jA, bk, jB, qz, qA, qB, jC, qC, jD, qD, dz, bl, jE int32
	var jF, jG, jH, jI, dA, jJ, jK, jL, jM, dB, jN, jO, dC, jP, jQ, bm int32
	var jR, bn, jS, S, jT, T, qE, dD, qF, jU, qG, jV, qH, jW, qI, jX int32
	var qJ, jY, qK, jZ, j0, j1, j2, dE, dF, j3, dG, j4, j5, j6, j7, dH int32
	var dI, j8, aj, qL, j9, ka, dJ, kb, kc, kd, dK, ke, kf, dL, kg, dM int32
	var dN, kh, ki, bo, kj, kk, bp, U, kl, V, qM, dO, qN, km, qO, kn int32
	var qP, ko, qQ, kp, qR, kq, qS, kr, ks, kt, ku, dP, dQ, dR, bq, qT int32
	var kv, br, dS, bs, kw, kx, ky, kz, kA, dT, kB, kC, kD, kE, dU, kF int32
	var kG, dV, kH, kI, bt, kJ, bu, kK, ay, kL, az, qU, dW, kM, kN, kO int32
	var kP, kQ, kR, dX, dY, dZ, d0, kS, qV, kT, w, d1, ak, kU, kV, kW int32
	var kX, bv, kY, kZ, k0, bw, d2, k1, k2, bx, k3, k4, by, W, k5, X int32
	var qW, d3, qX, k6, qY, k7, qZ, k8, q0, k9, q1, la, q2, lb, lc, ld int32
	var le, lf, lg, d4, lh, li, lj, bz, lk, ll, lm, ln, bA, d5, lo, bB int32
	var lp, lq, bC, lr, Y, ls, Z, q3, d6, q4, lt, q5, lu, q6, lv, q7 int32
	var lw, q8, lx, q9, ly, lz, lA, lB, ra, d7, d8, lC, q, rb, d9, bD int32
	var rc, lD, ea, lE, aq, lF, eb, bE, lG, lH, lI, lJ, lK, ec, lL, lM int32
	var lN, lO, ed, lP, lQ, ee, lR, lS, bF, lT, lU, bG, aA, lV, aB, rd int32
	var ef, lW, lX, lY, lZ, l5, l6, eg, eh, ei, aC, al, l7, bH, x, bI int32
	var ej, re, l8, aD, rf, rg, ek, rh, ri, el, z, l9, bJ, bK, bL, ma int32
	var em, mb, mc, md, en, me, mf, mg, mh, eo, ep, mi, mj, mk, ml, mm int32
	var mn, mo, eq, mp, mq, mr, ms, mt, mu, mv, bM, mw, mx, my, mz, mA int32
	var er, bN, rj, mB, mC, bO, bP, bQ, mD, mE, mF, rk, es, mG, et, mH int32
	var rl, eu, mI, ev, ew, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, rm, ex int32
	var mS, mT, mU, mV, bR, mW, mX, rn, mY, ro, bS, ey, bT, rp, mZ, bU int32
	var rq, m0, rr, am, bV, m1, bW, ez, bX, rs, m2, ar, rt, ru, rv, rw int32
	var rx, m3, ry, m4, s, rz, rA, rB, rC, m5, rD, u, m6, rE, m7, m8 int32
	var eA, eB, eC, rF, m9, na, nb, nc, aa, eD, nd, eE, ne, eF, rG, nf int32
	var ng, eG, nh, eH, eI, ni, bY, bZ, rH, eJ, rI, nj, rJ, nk, rK, nl int32
	var nm, nn, no, rL, np, nq, eK, eL, eM, rM, nr, ns, nt, nu, ab, eN int32
	var nv, eO, nw, eP, rN, nx, ny, eQ, nz, eR, eS, nA, b0, b1, rO, eT int32
	var rP, nB, rQ, nC, rR, nD, nE, nF, eU, eV, eW, nG, nH, nI, rS, r int32
	var nJ, an, rT, eX, nK, aE, b2, rU, rV, rW, rX, rY, rZ, r0, b3, eY int32
	var b4, nL, nM, nN, eZ, nO, nP, nQ, nR, nS, nT, nU, e0, nV, nW, b5 int32
	var e1, nX, nY, b6, nZ, n0, ac, n1, ad, r1, e2, r2, n2, r3, n3, r4 int32
	var n4, r5, n5, r6, n6, r7, n7, n8, n9, oa, e3, e4, r8, r9, sa, sb int32
	var sc, b7, e5, b8, ob, oc, e6, od, oe, of, og, oh, oi, oj, e7, ok int32
	var ol, b9, e8, om, on, ca, oo, op, ae, oq, af, sd, e9, se, or, sf int32
	var os, sg, ot, sh, ou, si, ov, sj, ow, ox, oy, oz, fa, fb, oA, sk int32
	var sl, sm, sn, so, sp, sq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = pW, p0, p2, p6, qc, qg, qi, qm, rf, rh, rt, rv, rz, rB
	cb = 0
	oB = m.G0
	o = oB - 48
	m.G0 = o
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fd = 31
	fe = fc >> (uint(fd) % 32)
	aF = fc ^ fe - fe
	ff = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fg = ff >> (uint(fd) % 32)
	aG = ff ^ fg - fg
	if uint32(aG) <= uint32(aF) {
		goto M
	}
	y = l2
	ao = l4
	f = aF
	as = l1
	cc = l3
	t = aG
N:
	if f == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	fJ = (aF+aG)<<2 + f<<3
	fK = fJ + 4
	if uint32(fK) <= 32512 {
		goto P
	}
	m.StepsLeft = b - 1
	oS = Fn21605(m, o+40, fK)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	l = oS
Q:
	cl = f << 2
	e = l + cl
	j = e + cl + 4
	i = j + cl
	if t != 0 {
		goto R
	}
S:
	cu = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aO = f - 1
	if aO == 0 {
		goto T
	}
	gb = aO & 7
	if gb == 0 {
		goto U
	}
	gc = 0 - gb
	cw = j
	gd = cu
	ge = cv
	gf = aO
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ge
	gg = 1
	gh = gf - gg
	gi = 4
	gj = cw + gi
	cx = gd + gi
	gk = *(*int32)(unsafe.Add(a, uint32(cx)))
	gl = gc + gg
	if gl != 0 {
		gc = gl
		cw = gj
		gd = cx
		ge = gk
		gf = gh
		goto V
	}
	aP = gj
	gm = cx
	cy = gk
	gn = gh
W:
	if uint32(f-2) < 7 {
		cA = aP
		cB = cy
		goto g
	}
	aQ = 0
	gp = cy
	gq = gn
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aQ + aP
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	gr = 4
	F = aQ + gm
	o1 = *(*int32)(unsafe.Add(a, uint32(F+gr)))
	*(*int32)(unsafe.Add(a, uint32(E+gr))) = o1
	cz = 8
	o2 = *(*int32)(unsafe.Add(a, uint32(F+cz)))
	*(*int32)(unsafe.Add(a, uint32(E+cz))) = o2
	gs = 12
	o3 = *(*int32)(unsafe.Add(a, uint32(F+gs)))
	*(*int32)(unsafe.Add(a, uint32(E+gs))) = o3
	gt = 16
	o4 = *(*int32)(unsafe.Add(a, uint32(F+gt)))
	*(*int32)(unsafe.Add(a, uint32(E+gt))) = o4
	gu = 20
	o5 = *(*int32)(unsafe.Add(a, uint32(F+gu)))
	*(*int32)(unsafe.Add(a, uint32(E+gu))) = o5
	gv = 24
	o6 = *(*int32)(unsafe.Add(a, uint32(F+gv)))
	*(*int32)(unsafe.Add(a, uint32(E+gv))) = o6
	gw = 28
	o7 = *(*int32)(unsafe.Add(a, uint32(F+gw)))
	*(*int32)(unsafe.Add(a, uint32(E+gw))) = o7
	gx = 32
	gy = aQ + gx
	gz = *(*int32)(unsafe.Add(a, uint32(F+gx)))
	gA = gq - cz
	if gA != 0 {
		aQ = gy
		gp = gz
		gq = gA
		goto X
	}
	cA = gy + aP
	cB = gz
g:
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	ag = o + 44
	ah = m.G0
	c = ah + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ap = f << 2
	gB = ap | 3
	cC = t - f + 1
	if cC < gB {
		goto Y
	}
	aR = cC
Z:
	gC = f + 1
	if 600 <= f {
		goto aa
	}
	gN = cC
	gO = aR
ab:
	cG = gO << 2
	if uint32(cG) <= 32512 {
		goto ac
	}
	m.StepsLeft = b - 1
	pb = Fn21605(m, ah+-36, cG)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	d = pb
ad:
	if t <= f {
		goto h
	}
	m.StepsLeft = b - 1
	Fn21715(m, d, i, i, t, j, f)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	gQ = f
	cH = i + ap - 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cH)))
	if pe != 0 {
		goto h
	}
	gR = gQ - 1
	if gR != 0 {
		gQ = gR
		cH = cH - 4
		goto ae
	}
	if f != 0 {
		goto af
	}
ag:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hi == hh {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn21606(m, hi)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	r = f
b:
	m.G0 = c - -64
	nJ = 0
	an = *(*int32)(unsafe.Add(a, uint32(o)+44))
	rT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if rT < nJ {
		goto ai
	}
	eX = an
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = eX
	nK = an >> 31
	aE = an ^ nK - nK
	if as != 0 {
		goto ak
	}
al:
	if y != 0 {
		goto am
	}
an:
	if l0 != 0 {
		goto ao
	}
ap:
	oA = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if oA == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn21606(m, oA)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
c:
	m.G0 = o + 48
	m.StepsLeft = b
	return
M:
	y = l1
	ao = l3
	f = aG
	as = l2
	cc = l4
	t = aF
	goto N
O:
	oC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if l0 != 0 {
		goto aq
	}
ar:
	if as != 0 {
		goto as
	}
at:
	if y == 0 {
		goto c
	}
	fG = 0
	if oC < fG {
		goto au
	}
	fH = base.B2i32(t != fG)
av:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fH
	oO = *(*int32)(unsafe.Add(a, uint32(y)))
	if oO <= 0 {
		goto aw
	}
	oR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fI = oR
ax:
	*(*int32)(unsafe.Add(a, uint32(fI))) = 1
	goto c
aq:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oD < t {
		goto ay
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = oG
az:
	if t != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto ar
ay:
	m.StepsLeft = b - 1
	oE = Fn21647(m, l0, t)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF == 0 {
		aH = oE
		goto az
	}
a:
	m.StepsLeft = b
	return
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aI = t - 1
	if aI == 0 {
		cj = aH
		ck = ce
		goto i
	}
	fh = aI & 7
	if fh != 0 {
		goto aC
	}
	aJ = aH
	fs = cd
	ch = ce
	ft = aI
aD:
	if uint32(t-2) < 7 {
		cj = aJ
		ck = ch
		goto i
	}
	aK = 0
	fu = ch
	fv = ft
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = aK + aJ
	*(*int32)(unsafe.Add(a, uint32(A))) = fu
	fw = 4
	B = aK + fs
	oH = *(*int32)(unsafe.Add(a, uint32(B+fw)))
	*(*int32)(unsafe.Add(a, uint32(A+fw))) = oH
	ci = 8
	oI = *(*int32)(unsafe.Add(a, uint32(B+ci)))
	*(*int32)(unsafe.Add(a, uint32(A+ci))) = oI
	fx = 12
	oJ = *(*int32)(unsafe.Add(a, uint32(B+fx)))
	*(*int32)(unsafe.Add(a, uint32(A+fx))) = oJ
	fy = 16
	oK = *(*int32)(unsafe.Add(a, uint32(B+fy)))
	*(*int32)(unsafe.Add(a, uint32(A+fy))) = oK
	fz = 20
	oL = *(*int32)(unsafe.Add(a, uint32(B+fz)))
	*(*int32)(unsafe.Add(a, uint32(A+fz))) = oL
	fA = 24
	oM = *(*int32)(unsafe.Add(a, uint32(B+fA)))
	*(*int32)(unsafe.Add(a, uint32(A+fA))) = oM
	fB = 28
	oN = *(*int32)(unsafe.Add(a, uint32(B+fB)))
	*(*int32)(unsafe.Add(a, uint32(A+fB))) = oN
	fC = 32
	fD = aK + fC
	fE = *(*int32)(unsafe.Add(a, uint32(B+fC)))
	fF = fv - ci
	if fF != 0 {
		aK = fD
		fu = fE
		fv = fF
		goto aE
	}
	cj = fD + aJ
	ck = fE
i:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	goto aB
aC:
	fi = 0 - fh
	cf = aH
	fj = cd
	fk = ce
	fl = aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fk
	fm = 1
	fn = fl - fm
	fo = 4
	fp = cf + fo
	cg = fj + fo
	fq = *(*int32)(unsafe.Add(a, uint32(cg)))
	fr = fi + fm
	if fr != 0 {
		fi = fr
		cf = fp
		fj = cg
		fk = fq
		fl = fn
		goto aF
	}
	aJ = fp
	fs = cg
	ch = fq
	ft = fn
	goto aD
as:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	goto at
au:
	fH = -1
	goto av
aw:
	m.StepsLeft = b - 1
	oP = Fn21647(m, y, 1)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	fI = oP
	goto ax
P:
	fL = o - (fJ+19)&-16
	m.G0 = fL
	l = fL
	goto Q
R:
	cm = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aL = t - 1
	if aL == 0 {
		goto aG
	}
	fM = aL & 7
	if fM == 0 {
		goto aH
	}
	fN = 0 - fM
	co = i
	fO = cm
	fP = cn
	fQ = aL
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fP
	fR = 1
	fS = fQ - fR
	fT = 4
	fU = co + fT
	cp = fO + fT
	fV = *(*int32)(unsafe.Add(a, uint32(cp)))
	fW = fN + fR
	if fW != 0 {
		fN = fW
		co = fU
		fO = cp
		fP = fV
		fQ = fS
		goto aI
	}
	aM = fU
	fX = cp
	cq = fV
	fY = fS
aJ:
	if uint32(t-2) < 7 {
		cs = aM
		ct = cq
		goto j
	}
	aN = 0
	fZ = cq
	f0 = fY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aN + aM
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	f1 = 4
	D = aN + fX
	oU = *(*int32)(unsafe.Add(a, uint32(D+f1)))
	*(*int32)(unsafe.Add(a, uint32(C+f1))) = oU
	cr = 8
	oV = *(*int32)(unsafe.Add(a, uint32(D+cr)))
	*(*int32)(unsafe.Add(a, uint32(C+cr))) = oV
	f2 = 12
	oW = *(*int32)(unsafe.Add(a, uint32(D+f2)))
	*(*int32)(unsafe.Add(a, uint32(C+f2))) = oW
	f3 = 16
	oX = *(*int32)(unsafe.Add(a, uint32(D+f3)))
	*(*int32)(unsafe.Add(a, uint32(C+f3))) = oX
	f4 = 20
	oY = *(*int32)(unsafe.Add(a, uint32(D+f4)))
	*(*int32)(unsafe.Add(a, uint32(C+f4))) = oY
	f5 = 24
	oZ = *(*int32)(unsafe.Add(a, uint32(D+f5)))
	*(*int32)(unsafe.Add(a, uint32(C+f5))) = oZ
	f6 = 28
	o0 = *(*int32)(unsafe.Add(a, uint32(D+f6)))
	*(*int32)(unsafe.Add(a, uint32(C+f6))) = o0
	f7 = 32
	f8 = aN + f7
	f9 = *(*int32)(unsafe.Add(a, uint32(D+f7)))
	ga = f0 - cr
	if ga != 0 {
		aN = f8
		fZ = f9
		f0 = ga
		goto aK
	}
	cs = f8 + aM
	ct = f9
j:
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	goto S
aG:
	cs = i
	ct = cn
	goto j
aH:
	aM = i
	fX = cm
	cq = cn
	fY = aL
	goto aJ
T:
	cA = j
	cB = cv
	goto g
U:
	aP = j
	gm = cu
	cy = cv
	gn = aO
	goto W
Y:
	aR = gB
	goto Z
aa:
	gD = 1
	aS = int32(uint32(f) >> (uint(gD) % 32))
	aT = base.I32_div_u_s(f, int32(3))
	if uint32(aS) < uint32(aT) {
		goto aL
	}
	gE = aT
aM:
	ai = f - gE
	if 400 <= ai {
		goto aN
	}
	cE = ai
aO:
	if uint32(aT) < uint32(aS) {
		goto aP
	}
	gG = aT
aQ:
	gH = f + gG - 1
	if gH < cE {
		goto aR
	}
	gI = gH
aS:
	gJ = 2
	pa = base.I32_div_s(ai+1, gJ)
	gK = pa<<(uint(gJ)%32) + 4
	gL = gI + gK
	if aR < gL {
		goto aT
	}
	cF = aR
aU:
	if cF <= 4203 {
		goto aV
	}
	gM = cF
aW:
	gN = gK
	gO = gC<<(uint(gD)%32) + gM
	goto ab
aL:
	gE = aS
	goto aM
aN:
	if uint32(ai) < 102145 {
		goto aX
	}
	gF = 9
aY:
	if 26148865 <= uint32(ai) {
		goto aZ
	}
	cD = gF
a0:
	o8 = base.I32_div_u_s(ai-1, int32(399))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o8)>>(uint(cD)%32)))+uint32(_consts[15]))))
	cE = int32(uint32(ai+3)>>2)*20 + (cD+o9)*22 + 378
	goto aO
aX:
	gF = 1
	goto aY
aZ:
	cD = 17
	goto a0
aP:
	gG = aS
	goto aQ
aR:
	gI = cE
	goto aS
aT:
	cF = gL
	goto aU
aV:
	gM = 4203
	goto aW
ac:
	gP = c - (cG+15)&-16
	m.G0 = gP
	d = gP
	goto ad
h:
	if f <= 599 {
		goto a1
	}
	hl = f<<3 + 8
	if hl != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	I = ah + -60
	aX = 1
	aY = int32(uint32(f) >> (uint(aX) % 32))
	hm = f - aY
	hn = 2
	ho = gC << (uint(hn) % 32)
	g = d + ho
	k = g + ho
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aX
	hp = base.I32_div_s(hm+aX, hn)
	at = hp + aX
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	if at == 0 {
		goto k
	}
	hq = hp<<4 + 16
	if hq == 0 {
		goto k
	}
	base.MemoryFill(m, k, int32(0), hq)
k:
	hr = k + at*12
	hs = 1
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = hr
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k + at<<3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k + at<<2
	*(*int32)(unsafe.Add(a, uint32(k))) = hs
	ht = 2
	hu = aY << (uint(ht) % 32)
	v = k + gN<<(uint(ht)%32)
	m.StepsLeft = b - 1
	hv = Fn21731(m, i+hu, hu+j, hm, I, v)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if 0 < hv {
		goto a4
	}
	io = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = io
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = io
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k + f<<2
	m.StepsLeft = b - 1
	ip = Fn21710(m, i, j, f, 0, 14208, ah+-32, k)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if ip == 0 {
		goto a5
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c8 = pM
	a6 = ip
a6:
	if 600 <= a6 {
		goto a7
	}
	n = c8
	h = a6
a8:
	jA = h + 1
	bk = h<<2 - 4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = jA - 1
	if jB <= 0 {
		goto ba
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bk+i)))
	qA = *(*int32)(unsafe.Add(a, uint32(bk+j)))
	if qz == qA {
		jA = jB
		bk = bk - 4
		goto a9
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)))
	if qB|base.B2i32(n != 1) != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	jC = Fn21712(m, l, e, ag, i, j, h, k)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jD == 0 {
		r = jC
		goto b
	}
	m.StepsLeft = b - 1
	Fn21606(m, jD)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	r = jC
	goto b
af:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = f - 1
	if aU == 0 {
		cN = cI
		cO = l
		goto l
	}
	gS = aU & 7
	if gS != 0 {
		goto bc
	}
	g3 = aU
	cL = cI
	g4 = j
	aV = l
bd:
	if uint32(f-2) < 7 {
		cN = cL
		cO = aV
		goto l
	}
	g5 = g3
	g6 = cL
	aW = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aW + aV
	*(*int32)(unsafe.Add(a, uint32(G))) = g6
	g7 = 4
	H = aW + g4
	pf = *(*int32)(unsafe.Add(a, uint32(H+g7)))
	*(*int32)(unsafe.Add(a, uint32(G+g7))) = pf
	cM = 8
	pg = *(*int32)(unsafe.Add(a, uint32(H+cM)))
	*(*int32)(unsafe.Add(a, uint32(G+cM))) = pg
	g8 = 12
	ph = *(*int32)(unsafe.Add(a, uint32(H+g8)))
	*(*int32)(unsafe.Add(a, uint32(G+g8))) = ph
	g9 = 16
	pi = *(*int32)(unsafe.Add(a, uint32(H+g9)))
	*(*int32)(unsafe.Add(a, uint32(G+g9))) = pi
	ha = 20
	pj = *(*int32)(unsafe.Add(a, uint32(H+ha)))
	*(*int32)(unsafe.Add(a, uint32(G+ha))) = pj
	hb = 24
	pk = *(*int32)(unsafe.Add(a, uint32(H+hb)))
	*(*int32)(unsafe.Add(a, uint32(G+hb))) = pk
	hc = 28
	pl = *(*int32)(unsafe.Add(a, uint32(H+hc)))
	*(*int32)(unsafe.Add(a, uint32(G+hc))) = pl
	hd = 32
	he = aW + hd
	hf = *(*int32)(unsafe.Add(a, uint32(H+hd)))
	hg = g5 - cM
	if hg != 0 {
		g5 = hg
		g6 = hf
		aW = he
		goto be
	}
	cN = hf
	cO = he + aV
l:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN
	goto ag
bc:
	gT = aU
	gU = cI
	gV = gS
	gW = j
	cJ = l
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gU
	gX = 1
	gY = gT - gX
	gZ = 4
	g0 = cJ + gZ
	cK = gW + gZ
	g1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	g2 = gV - gX
	if g2 != 0 {
		gT = gY
		gU = g1
		gV = g2
		gW = cK
		cJ = g0
		goto bf
	}
	g3 = gY
	cL = g1
	g4 = cK
	aV = g0
	goto bd
ah:
	r = f
	goto b
a1:
	m.StepsLeft = b - 1
	hj = Fn21712(m, l, e, ag, i, j, f, d)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hk == 0 {
		r = hj
		goto b
	}
	m.StepsLeft = b - 1
	Fn21606(m, hk)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	r = hj
	goto b
a2:
	base.MemoryFill(m, d, int32(0), hl)
	goto a3
a4:
	m.StepsLeft = b - 1
	pq = Fn21723(m, I, aY+hv, i, j, aY, v)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP == 0 {
		a5 = cb
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cP - 1
	if aZ == 0 {
		goto bg
	}
	hw = aZ & 7
	if hw == 0 {
		goto bh
	}
	cS = d
	hx = cR
	hy = hw
	hz = aZ
	hA = cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hx
	hB = 1
	hC = hz - hB
	hD = 4
	hE = cS + hD
	cT = hA + hD
	hF = *(*int32)(unsafe.Add(a, uint32(cT)))
	hG = hy - hB
	if hG != 0 {
		cS = hE
		hx = hF
		hy = hG
		hz = hC
		hA = cT
		goto bi
	}
	a0 = hE
	cU = hF
	hH = hC
	hI = cT
bj:
	if uint32(cP-2) < 7 {
		cW = a0
		cX = cU
		goto n
	}
	a1 = 0
	hJ = cU
	hK = hH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(J))) = hJ
	hL = 4
	K = a1 + hI
	ps = *(*int32)(unsafe.Add(a, uint32(K+hL)))
	*(*int32)(unsafe.Add(a, uint32(J+hL))) = ps
	cV = 8
	pt = *(*int32)(unsafe.Add(a, uint32(K+cV)))
	*(*int32)(unsafe.Add(a, uint32(J+cV))) = pt
	hM = 12
	pu = *(*int32)(unsafe.Add(a, uint32(K+hM)))
	*(*int32)(unsafe.Add(a, uint32(J+hM))) = pu
	hN = 16
	pv = *(*int32)(unsafe.Add(a, uint32(K+hN)))
	*(*int32)(unsafe.Add(a, uint32(J+hN))) = pv
	hO = 20
	pw = *(*int32)(unsafe.Add(a, uint32(K+hO)))
	*(*int32)(unsafe.Add(a, uint32(J+hO))) = pw
	hP = 24
	px = *(*int32)(unsafe.Add(a, uint32(K+hP)))
	*(*int32)(unsafe.Add(a, uint32(J+hP))) = px
	hQ = 28
	py = *(*int32)(unsafe.Add(a, uint32(K+hQ)))
	*(*int32)(unsafe.Add(a, uint32(J+hQ))) = py
	hR = 32
	hS = a1 + hR
	hT = *(*int32)(unsafe.Add(a, uint32(K+hR)))
	hU = hK - cV
	if hU != 0 {
		a1 = hS
		hJ = hT
		hK = hU
		goto bk
	}
	cW = a0 + hS
	cX = hT
n:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY == 0 {
		a5 = cb
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = cY - 1
	if a2 == 0 {
		goto bl
	}
	hV = a2 & 7
	if hV == 0 {
		goto bm
	}
	c1 = g
	hW = c0
	hX = hV
	hY = a2
	hZ = cZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hW
	h0 = 1
	h1 = hY - h0
	h2 = 4
	h3 = c1 + h2
	c2 = hZ + h2
	h4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h5 = hX - h0
	if h5 != 0 {
		c1 = h3
		hW = h4
		hX = h5
		hY = h1
		hZ = c2
		goto bn
	}
	a3 = h3
	c3 = h4
	h6 = h1
	h7 = c2
bo:
	if uint32(cY-2) < 7 {
		c5 = a3
		c6 = c3
		goto o
	}
	a4 = 0
	h8 = c3
	h9 = h6
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = a3 + a4
	*(*int32)(unsafe.Add(a, uint32(L))) = h8
	ia = 4
	N = a4 + h7
	pz = *(*int32)(unsafe.Add(a, uint32(N+ia)))
	*(*int32)(unsafe.Add(a, uint32(L+ia))) = pz
	c4 = 8
	pA = *(*int32)(unsafe.Add(a, uint32(N+c4)))
	*(*int32)(unsafe.Add(a, uint32(L+c4))) = pA
	ib = 12
	pB = *(*int32)(unsafe.Add(a, uint32(N+ib)))
	*(*int32)(unsafe.Add(a, uint32(L+ib))) = pB
	ic = 16
	pC = *(*int32)(unsafe.Add(a, uint32(N+ic)))
	*(*int32)(unsafe.Add(a, uint32(L+ic))) = pC
	id = 20
	pD = *(*int32)(unsafe.Add(a, uint32(N+id)))
	*(*int32)(unsafe.Add(a, uint32(L+id))) = pD
	ie = 24
	pE = *(*int32)(unsafe.Add(a, uint32(N+ie)))
	*(*int32)(unsafe.Add(a, uint32(L+ie))) = pE
	ig = 28
	pF = *(*int32)(unsafe.Add(a, uint32(N+ig)))
	*(*int32)(unsafe.Add(a, uint32(L+ig))) = pF
	ih = 32
	ii = a4 + ih
	ij = *(*int32)(unsafe.Add(a, uint32(N+ih)))
	ik = h9 - c4
	if ik != 0 {
		a4 = ii
		h8 = ij
		h9 = ik
		goto bp
	}
	c5 = a3 + ii
	c6 = ij
o:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	pG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = pG
m:
	c7 = d + a5<<2
	il = a5 + 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = il - 1
	in = c7 - 4
	pH = *(*int32)(unsafe.Add(a, uint32(c7+ap)))
	pI = *(*int32)(unsafe.Add(a, uint32(in)))
	if pH|pI == 0 {
		c7 = in
		il = im
		goto bq
	}
	c8 = im
	a6 = pq
	goto a6
bg:
	cW = d
	cX = cR
	goto n
bh:
	a0 = d
	cU = cR
	hH = aZ
	hI = cQ
	goto bj
bl:
	c5 = g
	c6 = c0
	goto o
bm:
	a3 = g
	c3 = c0
	h6 = a2
	h7 = cZ
	goto bo
a5:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iq != 0 {
		goto br
	}
bs:
	pL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = pL
	goto b
br:
	m.StepsLeft = b - 1
	Fn21606(m, iq)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto bs
a7:
	p = c8
	au = a6
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ah + -60
	a7 = base.I32_div_u_s(au, int32(3))
	ir = au - a7
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c9
	is = base.I32_div_s(ir+c9, int32(2))
	av = is + c9
	*(*int32)(unsafe.Add(a, uint32(O))) = av
	if av == 0 {
		goto p
	}
	it = is<<4 + 16
	if it == 0 {
		goto p
	}
	base.MemoryFill(m, k, int32(0), it)
p:
	iu = k + av*12
	iv = 1
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = iu
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k + av<<3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k + av<<2
	*(*int32)(unsafe.Add(a, uint32(k))) = iv
	iw = a7 << 2
	m.StepsLeft = b - 1
	ix = Fn21731(m, i+iw, iw+j, ir, O, v)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if 0 < ix {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k + au<<2
	m.StepsLeft = b - 1
	jx = Fn21710(m, i, j, au, 0, 14208, ah+-32, k)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if jx == 0 {
		goto bv
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bj = qy
	ax = jx
q:
	if 599 < ax {
		p = bj
		au = ax
		goto bt
	}
	n = bj
	h = ax
	goto a8
bw:
	jz = aw << 2
	*(*int32)(unsafe.Add(a, uint32(d+jz))) = dn
	*(*int32)(unsafe.Add(a, uint32(jz+g))) = dw
	bj = aw + 1
	ax = iy
	goto q
bu:
	m.StepsLeft = b - 1
	iy = Fn21723(m, O, a7+ix, i, j, a7, v)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if p != 0 {
		goto bx
	}
by:
	R = v + p<<2
	iT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= df {
		goto bz
	}
	m.StepsLeft = b - 1
	p2 = Fn21679(m, R, v, p, iT, df)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p6 = Fn21679(m, d, g, p, p4, p5)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bA:
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = p8 + p
	iU = 0
	if dg != 1 {
		goto bB
	}
	i5 = d
	i6 = d
	i7 = R
	i8 = iU
bC:
	i9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	qb = *(*int32)(unsafe.Add(a, uint32(i6)))
	dm = i9 + qb
	ja = dm + i8
	*(*int32)(unsafe.Add(a, uint32(i5))) = ja
	dn = base.B2i32(uint32(dm) < uint32(i9)) | base.B2i32(uint32(ja) < uint32(dm))
bD:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= do {
		goto bE
	}
	m.StepsLeft = b - 1
	qi = Fn21679(m, R, g, p, jb, do)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qm = Fn21679(m, g, v, p, qk, ql)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
bF:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = qo + p
	jc = 0
	if dp != 1 {
		goto bG
	}
	jn = g
	jo = g
	jp = R
	jq = jc
bH:
	jr = *(*int32)(unsafe.Add(a, uint32(jp)))
	qr = *(*int32)(unsafe.Add(a, uint32(jo)))
	dv = jr + qr
	js = dv + jq
	*(*int32)(unsafe.Add(a, uint32(jn))) = js
	dw = base.B2i32(uint32(dv) < uint32(jr)) | base.B2i32(uint32(js) < uint32(dv))
bI:
	qs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = qs + p
	if dn|dw != 0 {
		goto bw
	}
	jt = 2
	dx = d + (aw+f)<<(uint(jt)%32)
	dy = d - 4 + aw<<(uint(jt)%32)
	ju = aw + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = ju - 1
	qt = *(*int32)(unsafe.Add(a, uint32(dy)))
	qu = *(*int32)(unsafe.Add(a, uint32(dx)))
	jw = 4
	if qt|qu == 0 {
		dx = dx - jw
		dy = dy - jw
		ju = jv
		goto bJ
	}
	bj = jv
	ax = iy
	goto q
bx:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = p - 1
	if a8 == 0 {
		goto bK
	}
	iz = a8 & 7
	if iz == 0 {
		goto bL
	}
	iA = da
	a9 = 0
	iB = a8
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9+v))) = iA
	iC = iB - 1
	iD = 4
	iE = *(*int32)(unsafe.Add(a, uint32(a9+d+iD)))
	ba = a9 + iD
	if ba != iz<<2 {
		iA = iE
		a9 = ba
		iB = iC
		goto bM
	}
	db = iE
	iF = iC
	bb = ba + v
	iG = ba + d
bN:
	if uint32(p-2) < 7 {
		dd = db
		de = bb
		goto r
	}
	iH = db
	bc = 0
	iI = iF
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = bc + bb
	*(*int32)(unsafe.Add(a, uint32(P))) = iH
	iJ = 4
	Q = bc + iG
	pP = *(*int32)(unsafe.Add(a, uint32(Q+iJ)))
	*(*int32)(unsafe.Add(a, uint32(P+iJ))) = pP
	dc = 8
	pQ = *(*int32)(unsafe.Add(a, uint32(Q+dc)))
	*(*int32)(unsafe.Add(a, uint32(P+dc))) = pQ
	iK = 12
	pR = *(*int32)(unsafe.Add(a, uint32(Q+iK)))
	*(*int32)(unsafe.Add(a, uint32(P+iK))) = pR
	iL = 16
	pS = *(*int32)(unsafe.Add(a, uint32(Q+iL)))
	*(*int32)(unsafe.Add(a, uint32(P+iL))) = pS
	iM = 20
	pT = *(*int32)(unsafe.Add(a, uint32(Q+iM)))
	*(*int32)(unsafe.Add(a, uint32(P+iM))) = pT
	iN = 24
	pU = *(*int32)(unsafe.Add(a, uint32(Q+iN)))
	*(*int32)(unsafe.Add(a, uint32(P+iN))) = pU
	iO = 28
	pV = *(*int32)(unsafe.Add(a, uint32(Q+iO)))
	*(*int32)(unsafe.Add(a, uint32(P+iO))) = pV
	iP = 32
	iQ = bc + iP
	iR = *(*int32)(unsafe.Add(a, uint32(Q+iP)))
	iS = iI - dc
	if iS != 0 {
		iH = iR
		bc = iQ
		iI = iS
		goto bO
	}
	dd = iR
	de = iQ + bb
r:
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	goto by
bK:
	dd = da
	de = v
	goto r
bL:
	db = da
	iF = a8
	bb = v
	iG = d
	goto bN
bz:
	m.StepsLeft = b - 1
	pW = Fn21679(m, R, iT, df, v, p)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p0 = Fn21679(m, d, pY, pZ, g, p)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bA
bB:
	bd = d
	be = d
	bf = R
	iV = dg & -2
	iW = iU
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bf)))
	p9 = *(*int32)(unsafe.Add(a, uint32(be)))
	dh = iX + p9
	iY = iW + dh
	*(*int32)(unsafe.Add(a, uint32(bd))) = iY
	di = 4
	iZ = *(*int32)(unsafe.Add(a, uint32(bf+di)))
	qa = *(*int32)(unsafe.Add(a, uint32(be+di)))
	dj = iZ + qa
	i0 = dj + (base.B2i32(uint32(dh) < uint32(iX)) | base.B2i32(uint32(iY) < uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd+di))) = i0
	dk = base.B2i32(uint32(dj) < uint32(iZ)) | base.B2i32(uint32(i0) < uint32(dj))
	dl = 8
	i1 = bd + dl
	i2 = bf + dl
	i3 = be + dl
	i4 = iV - 2
	if i4 != 0 {
		bd = i1
		be = i3
		bf = i2
		iV = i4
		iW = dk
		goto bP
	}
	if dg&1 == 0 {
		dn = dk
		goto bD
	}
	i5 = i1
	i6 = i3
	i7 = i2
	i8 = dk
	goto bC
bE:
	m.StepsLeft = b - 1
	qc = Fn21679(m, R, jb, do, g, p)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qg = Fn21679(m, g, qe, qf, v, p)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto bF
bG:
	bg = g
	bh = g
	bi = R
	jd = dp & -2
	je = jc
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bi)))
	qp = *(*int32)(unsafe.Add(a, uint32(bh)))
	dq = jf + qp
	jg = je + dq
	*(*int32)(unsafe.Add(a, uint32(bg))) = jg
	dr = 4
	jh = *(*int32)(unsafe.Add(a, uint32(bi+dr)))
	qq = *(*int32)(unsafe.Add(a, uint32(bh+dr)))
	ds = jh + qq
	ji = ds + (base.B2i32(uint32(dq) < uint32(jf)) | base.B2i32(uint32(jg) < uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bg+dr))) = ji
	dt = base.B2i32(uint32(ds) < uint32(jh)) | base.B2i32(uint32(ji) < uint32(ds))
	du = 8
	jj = bg + du
	jk = bi + du
	jl = bh + du
	jm = jd - 2
	if jm != 0 {
		bg = jj
		bh = jl
		bi = jk
		jd = jm
		je = dt
		goto bQ
	}
	if dp&1 == 0 {
		dw = dt
		goto bI
	}
	jn = jj
	jo = jl
	jp = jk
	jq = dt
	goto bH
bv:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jy != 0 {
		goto bR
	}
bS:
	qx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = qx
	goto b
bR:
	m.StepsLeft = b - 1
	Fn21606(m, jy)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto bS
bb:
	kT = h << 2
	w = k + kT
	if h != 0 {
		goto bT
	}
bU:
	lC = w + kT
	m.StepsLeft = b - 1
	q = Fn21712(m, l, k, ah+-60, w, lC, h, w+h<<3)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if n <= 0 {
		aq = n
		goto s
	}
	d9 = n<<2 + d - 4
	bD = n
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d9)))
	if rc != 0 {
		aq = bD
		goto s
	}
	lD = 1
	if lD < bD {
		d9 = d9 - 4
		bD = bD - lD
		goto bV
	}
	ea = 0
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lE == ea {
		ei = ea
		goto d
	}
	aC = ea
	al = lE
bW:
	l7 = al >> 31
	bH = al ^ l7 - l7
	x = lC + 4
	if h <= 0 {
		aD = h
		goto t
	}
	bI = h
	ej = h<<2 + i - 4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	re = *(*int32)(unsafe.Add(a, uint32(ej)))
	if re != 0 {
		aD = bI
		goto t
	}
	l8 = 1
	if l8 < bI {
		bI = bI - l8
		ej = ej - 4
		goto bX
	}
	ek = 0
bY:
	m.StepsLeft = b - 1
	rh = Fn21679(m, x, k, bH, i, ek)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	el = ek
bZ:
	z = el + bH
	if 0 < al {
		goto b0
	}
	if q == 0 {
		goto e
	}
	mC = 0
	if q != 1 {
		goto b1
	}
	mN = x
	mO = x
	mP = l
	mQ = mC
b2:
	mR = *(*int32)(unsafe.Add(a, uint32(mP)))
	rm = *(*int32)(unsafe.Add(a, uint32(mO)))
	ex = mR + rm
	mS = ex + mQ
	*(*int32)(unsafe.Add(a, uint32(mN))) = mS
	mT = base.B2i32(uint32(ex) < uint32(mR)) | base.B2i32(uint32(mS) < uint32(ex))
b3:
	if mT == 0 {
		goto e
	}
	mU = 3
	if z < q {
		goto b4
	}
	mV = z
b5:
	bR = h<<(uint(mU)%32) + f<<(uint(mU)%32) + q<<2 + d + 12
	mW = mV - q + 1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = mW - 1
	if mX == 0 {
		goto e
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bR)))
	mY = rn + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mY
	if mY == 0 {
		bR = bR + 4
		mW = mX
		goto b6
	}
e:
	ro = *(*int32)(unsafe.Add(a, uint32(x+z<<2-4)))
	bS = z - base.B2i32(ro == 0)
u:
	if h <= 0 {
		bU = h
		goto v
	}
	ey = h<<2 + j - 4
	bT = h
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ey)))
	if rp != 0 {
		bU = bT
		goto v
	}
	mZ = 1
	if mZ < bT {
		ey = ey - 4
		bT = bT - mZ
		goto b7
	}
	bU = 0
v:
	m.StepsLeft = b - 1
	Fn21810(m, w, x, bS, j, bU)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	m0 = bS - bU + 1
	rr = *(*int32)(unsafe.Add(a, uint32(w+m0<<2-4)))
	am = m0 - base.B2i32(rr == 0)
w:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bV <= 0 {
		goto b8
	}
	bW = bV
b9:
	if n <= 0 {
		ar = n
		goto x
	}
	ez = d + (n<<2 + ap)
	bX = n
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = *(*int32)(unsafe.Add(a, uint32(ez)))
	if rs != 0 {
		ar = bX
		goto x
	}
	m2 = 1
	if m2 < bX {
		ez = ez - 4
		bX = bX - m2
		goto ca
	}
	ar = 0
x:
	if bW <= ar {
		goto cb
	}
	m.StepsLeft = b - 1
	rv = Fn21679(m, e, k, bW, g, ar)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
cc:
	rx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = rx + ar
	ry = *(*int32)(unsafe.Add(a, uint32(e+m3<<2-4)))
	m4 = 0
	s = m3 - base.B2i32(ry == m4)
	if m4 < am {
		goto cd
	}
	eW = s
ce:
	nG = 0
	if nG < bV {
		goto cf
	}
	nH = nG - eW
cg:
	*(*int32)(unsafe.Add(a, uint32(ag))) = nH
ch:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nI == 0 {
		r = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn21606(m, nI)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	r = q
	goto b
ba:
	if h != 0 {
		goto ci
	}
cj:
	j3 = n + 1
	dG = d + n<<2
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = j3 - 1
	if j4 <= 0 {
		goto cl
	}
	j5 = dG - 4
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(dG+ap)))
	if j6 == j7 {
		j3 = j4
		dG = j5
		goto ck
	}
	if uint32(j6) <= uint32(j7) {
		goto cm
	}
cl:
	dH = n + 7
	dI = d + (n<<2 + ap)
	j8 = n
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = j8 - 1
	qL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if qL == 0 {
		dH = dH + 7
		dI = dI - 4
		j8 = aj
		goto cn
	}
	j9 = 0
	ka = aj + 1
	if ka == j9 {
		d0 = j9
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		dP = dJ
		dQ = e
		goto z
	}
	if aj&7 != 0 {
		goto co
	}
	dN = dJ
	kh = aj
	ki = g
	bo = e
cp:
	if uint32(aj-1) < 7 {
		dP = dN
		dQ = bo
		goto z
	}
	kj = dN
	kk = kh
	bp = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bp + bo
	*(*int32)(unsafe.Add(a, uint32(U))) = kj
	kl = 4
	V = bp + ki
	qM = *(*int32)(unsafe.Add(a, uint32(V+kl)))
	*(*int32)(unsafe.Add(a, uint32(U+kl))) = qM
	dO = 8
	qN = *(*int32)(unsafe.Add(a, uint32(V+dO)))
	*(*int32)(unsafe.Add(a, uint32(U+dO))) = qN
	km = 12
	qO = *(*int32)(unsafe.Add(a, uint32(V+km)))
	*(*int32)(unsafe.Add(a, uint32(U+km))) = qO
	kn = 16
	qP = *(*int32)(unsafe.Add(a, uint32(V+kn)))
	*(*int32)(unsafe.Add(a, uint32(U+kn))) = qP
	ko = 20
	qQ = *(*int32)(unsafe.Add(a, uint32(V+ko)))
	*(*int32)(unsafe.Add(a, uint32(U+ko))) = qQ
	kp = 24
	qR = *(*int32)(unsafe.Add(a, uint32(V+kp)))
	*(*int32)(unsafe.Add(a, uint32(U+kp))) = qR
	kq = 28
	qS = *(*int32)(unsafe.Add(a, uint32(V+kq)))
	*(*int32)(unsafe.Add(a, uint32(U+kq))) = qS
	kr = 32
	ks = bp + kr
	kt = *(*int32)(unsafe.Add(a, uint32(V+kr)))
	ku = kk - dO
	if ku != 0 {
		kj = kt
		kk = ku
		bp = ks
		goto cq
	}
	dP = kt
	dQ = ks + bo
z:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP
	d0 = ka
y:
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	kS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kS == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn21606(m, kS)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	r = h
	goto b
ci:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = h - 1
	if bl == 0 {
		dE = dz
		dF = l
		goto A
	}
	jE = bl & 7
	if jE != 0 {
		goto cs
	}
	dC = dz
	jP = bl
	jQ = i
	bm = l
ct:
	if uint32(h-2) < 7 {
		dE = dC
		dF = bm
		goto A
	}
	jR = dC
	bn = 0
	jS = jP
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bn + bm
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	jT = 4
	T = bn + jQ
	qE = *(*int32)(unsafe.Add(a, uint32(T+jT)))
	*(*int32)(unsafe.Add(a, uint32(S+jT))) = qE
	dD = 8
	qF = *(*int32)(unsafe.Add(a, uint32(T+dD)))
	*(*int32)(unsafe.Add(a, uint32(S+dD))) = qF
	jU = 12
	qG = *(*int32)(unsafe.Add(a, uint32(T+jU)))
	*(*int32)(unsafe.Add(a, uint32(S+jU))) = qG
	jV = 16
	qH = *(*int32)(unsafe.Add(a, uint32(T+jV)))
	*(*int32)(unsafe.Add(a, uint32(S+jV))) = qH
	jW = 20
	qI = *(*int32)(unsafe.Add(a, uint32(T+jW)))
	*(*int32)(unsafe.Add(a, uint32(S+jW))) = qI
	jX = 24
	qJ = *(*int32)(unsafe.Add(a, uint32(T+jX)))
	*(*int32)(unsafe.Add(a, uint32(S+jX))) = qJ
	jY = 28
	qK = *(*int32)(unsafe.Add(a, uint32(T+jY)))
	*(*int32)(unsafe.Add(a, uint32(S+jY))) = qK
	jZ = 32
	j0 = bn + jZ
	j1 = *(*int32)(unsafe.Add(a, uint32(T+jZ)))
	j2 = jS - dD
	if j2 != 0 {
		jR = j1
		bn = j0
		jS = j2
		goto cu
	}
	dE = j1
	dF = j0 + bm
A:
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE
	goto cj
cs:
	jF = dz
	jG = jE
	jH = bl
	jI = i
	dA = l
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jF
	jJ = 1
	jK = jH - jJ
	jL = 4
	jM = dA + jL
	dB = jI + jL
	jN = *(*int32)(unsafe.Add(a, uint32(dB)))
	jO = jG - jJ
	if jO != 0 {
		jF = jN
		jG = jO
		jH = jK
		jI = dB
		dA = jM
		goto cv
	}
	dC = jN
	jP = jK
	jQ = dB
	bm = jM
	goto ct
cm:
	if 0 < n {
		goto cw
	}
	if n != 0 {
		br = n
		goto B
	}
	dZ = 0
C:
	d0 = 0 - dZ
	goto y
co:
	kb = dJ
	kc = 0
	kd = g
	dK = e
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kb
	ke = 4
	kf = dK + ke
	dL = kd + ke
	kg = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = kc + 1
	if dH&7 != dM {
		kb = kg
		kc = dM
		kd = dL
		dK = kf
		goto cx
	}
	dN = kg
	kh = aj - dM
	ki = dL
	bo = kf
	goto cp
B:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = br - 1
	if bs == 0 {
		dX = dS
		dY = e
		goto D
	}
	kw = bs & 7
	if kw != 0 {
		goto cy
	}
	dV = dS
	kH = d
	kI = bs
	bt = e
cz:
	if uint32(br-2) < 7 {
		dX = dV
		dY = bt
		goto D
	}
	kJ = dV
	bu = 0
	kK = kI
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bu + bt
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	kL = 4
	az = bu + kH
	qU = *(*int32)(unsafe.Add(a, uint32(az+kL)))
	*(*int32)(unsafe.Add(a, uint32(ay+kL))) = qU
	dW = 8
	sl = *(*int64)(unsafe.Add(a, uint32(az+dW)))
	*(*int64)(unsafe.Add(a, uint32(ay+dW))) = sl
	kM = 16
	sm = *(*int64)(unsafe.Add(a, uint32(az+kM)))
	*(*int64)(unsafe.Add(a, uint32(ay+kM))) = sm
	kN = 24
	sn = *(*int64)(unsafe.Add(a, uint32(az+kN)))
	*(*int64)(unsafe.Add(a, uint32(ay+kN))) = sn
	kO = 32
	kP = bu + kO
	kQ = *(*int32)(unsafe.Add(a, uint32(az+kO)))
	kR = kK - dW
	if kR != 0 {
		kJ = kQ
		bu = kP
		kK = kR
		goto cA
	}
	dX = kQ
	dY = kP + bt
D:
	*(*int32)(unsafe.Add(a, uint32(dY))) = dX
	dZ = br
	goto C
cw:
	dR = n<<2 + d - 4
	bq = n
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if qT != 0 {
		br = bq
		goto B
	}
	kv = 1
	if kv < bq {
		dR = dR - 4
		bq = bq - kv
		goto cB
	}
	dZ = 0
	goto C
cy:
	kx = dS
	ky = kw
	kz = d
	kA = bs
	dT = e
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = kx
	kB = 1
	kC = kA - kB
	kD = 4
	kE = dT + kD
	dU = kz + kD
	kF = *(*int32)(unsafe.Add(a, uint32(dU)))
	kG = ky - kB
	if kG != 0 {
		kx = kF
		ky = kG
		kz = dU
		kA = kC
		dT = kE
		goto cC
	}
	dV = kF
	kH = dU
	kI = kC
	bt = kE
	goto cz
cr:
	r = h
	goto b
bT:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = h - 1
	if ak != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	ra = *(*int32)(unsafe.Add(a, uint32(j)))
	d7 = ra
	d8 = w + h<<2
E:
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	goto bU
cD:
	kU = h - 2
	kV = ak & 7
	if kV == 0 {
		goto cE
	}
	kW = d1
	kX = ak
	bv = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bv+w))) = kW
	kY = kX - 1
	kZ = 4
	k0 = *(*int32)(unsafe.Add(a, uint32(bv+i+kZ)))
	bw = bv + kZ
	if bw != kV<<2 {
		kW = k0
		kX = kY
		bv = bw
		goto cF
	}
	d2 = k0
	k1 = kY
	k2 = bw + i
	bx = bw + w
cG:
	if 7 <= uint32(kU) {
		goto cH
	}
	lf = d2
	lg = bx
cI:
	*(*int32)(unsafe.Add(a, uint32(lg))) = lf
	d4 = w + h<<2
	lh = *(*int32)(unsafe.Add(a, uint32(j)))
	li = ak & 7
	if li != 0 {
		goto cJ
	}
	d5 = lh
	lo = ak
	bB = d4
	lp = j
cK:
	if uint32(kU) < 7 {
		d7 = d5
		d8 = bB
		goto E
	}
	lq = d5
	bC = 0
	lr = lo
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bC + bB
	*(*int32)(unsafe.Add(a, uint32(Y))) = lq
	ls = 4
	Z = bC + lp
	q3 = *(*int32)(unsafe.Add(a, uint32(Z+ls)))
	*(*int32)(unsafe.Add(a, uint32(Y+ls))) = q3
	d6 = 8
	q4 = *(*int32)(unsafe.Add(a, uint32(Z+d6)))
	*(*int32)(unsafe.Add(a, uint32(Y+d6))) = q4
	lt = 12
	q5 = *(*int32)(unsafe.Add(a, uint32(Z+lt)))
	*(*int32)(unsafe.Add(a, uint32(Y+lt))) = q5
	lu = 16
	q6 = *(*int32)(unsafe.Add(a, uint32(Z+lu)))
	*(*int32)(unsafe.Add(a, uint32(Y+lu))) = q6
	lv = 20
	q7 = *(*int32)(unsafe.Add(a, uint32(Z+lv)))
	*(*int32)(unsafe.Add(a, uint32(Y+lv))) = q7
	lw = 24
	q8 = *(*int32)(unsafe.Add(a, uint32(Z+lw)))
	*(*int32)(unsafe.Add(a, uint32(Y+lw))) = q8
	lx = 28
	q9 = *(*int32)(unsafe.Add(a, uint32(Z+lx)))
	*(*int32)(unsafe.Add(a, uint32(Y+lx))) = q9
	ly = 32
	lz = bC + ly
	lA = *(*int32)(unsafe.Add(a, uint32(Z+ly)))
	lB = lr - d6
	if lB != 0 {
		lq = lA
		bC = lz
		lr = lB
		goto cL
	}
	d7 = lA
	d8 = lz + bB
	goto E
cE:
	d2 = d1
	k1 = ak
	k2 = i
	bx = w
	goto cG
cH:
	k3 = d2
	k4 = k1
	by = cb
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = by + bx
	*(*int32)(unsafe.Add(a, uint32(W))) = k3
	k5 = 4
	X = k2 + by
	qW = *(*int32)(unsafe.Add(a, uint32(X+k5)))
	*(*int32)(unsafe.Add(a, uint32(W+k5))) = qW
	d3 = 8
	qX = *(*int32)(unsafe.Add(a, uint32(X+d3)))
	*(*int32)(unsafe.Add(a, uint32(W+d3))) = qX
	k6 = 12
	qY = *(*int32)(unsafe.Add(a, uint32(X+k6)))
	*(*int32)(unsafe.Add(a, uint32(W+k6))) = qY
	k7 = 16
	qZ = *(*int32)(unsafe.Add(a, uint32(X+k7)))
	*(*int32)(unsafe.Add(a, uint32(W+k7))) = qZ
	k8 = 20
	q0 = *(*int32)(unsafe.Add(a, uint32(X+k8)))
	*(*int32)(unsafe.Add(a, uint32(W+k8))) = q0
	k9 = 24
	q1 = *(*int32)(unsafe.Add(a, uint32(X+k9)))
	*(*int32)(unsafe.Add(a, uint32(W+k9))) = q1
	la = 28
	q2 = *(*int32)(unsafe.Add(a, uint32(X+la)))
	*(*int32)(unsafe.Add(a, uint32(W+la))) = q2
	lb = 32
	lc = by + lb
	ld = *(*int32)(unsafe.Add(a, uint32(X+lb)))
	le = k4 - d3
	if le != 0 {
		k3 = ld
		k4 = le
		by = lc
		goto cM
	}
	lf = ld
	lg = lc + bx
	goto cI
cJ:
	lj = lh
	bz = 0
	lk = ak
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bz+d4))) = lj
	ll = lk - 1
	lm = 4
	ln = *(*int32)(unsafe.Add(a, uint32(bz+j+lm)))
	bA = bz + lm
	if bA != li<<2 {
		lj = ln
		bz = bA
		lk = ll
		goto cN
	}
	d5 = ln
	lo = ll
	bB = bA + d4
	lp = bA + j
	goto cK
d:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0 - ei
	goto ch
s:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lF != 0 {
		aC = aq
		al = lF
		goto bW
	}
	if aq == 0 {
		goto cO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = aq - 1
	if bE == 0 {
		eg = eb
		eh = e
		goto F
	}
	lG = bE & 7
	if lG != 0 {
		goto cP
	}
	ee = eb
	lR = d
	lS = bE
	bF = e
cQ:
	if uint32(aq-2) < 7 {
		eg = ee
		eh = bF
		goto F
	}
	lT = ee
	lU = lS
	bG = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = bF + bG
	*(*int32)(unsafe.Add(a, uint32(aA))) = lT
	lV = 4
	aB = lR + bG
	rd = *(*int32)(unsafe.Add(a, uint32(aB+lV)))
	*(*int32)(unsafe.Add(a, uint32(aA+lV))) = rd
	ef = 8
	so = *(*int64)(unsafe.Add(a, uint32(aB+ef)))
	*(*int64)(unsafe.Add(a, uint32(aA+ef))) = so
	lW = 16
	sp = *(*int64)(unsafe.Add(a, uint32(aB+lW)))
	*(*int64)(unsafe.Add(a, uint32(aA+lW))) = sp
	lX = 24
	sq = *(*int64)(unsafe.Add(a, uint32(aB+lX)))
	*(*int64)(unsafe.Add(a, uint32(aA+lX))) = sq
	lY = 32
	lZ = bG + lY
	l5 = *(*int32)(unsafe.Add(a, uint32(aB+lY)))
	l6 = lU - ef
	if l6 != 0 {
		lT = l5
		lU = l6
		bG = lZ
		goto cR
	}
	eg = l5
	eh = bF + lZ
F:
	*(*int32)(unsafe.Add(a, uint32(eh))) = eg
	ei = aq
	goto d
cO:
	ei = 0
	goto d
cP:
	lH = eb
	lI = lG
	lJ = d
	lK = bE
	ec = e
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = lH
	lL = 1
	lM = lK - lL
	lN = 4
	lO = ec + lN
	ed = lJ + lN
	lP = *(*int32)(unsafe.Add(a, uint32(ed)))
	lQ = lI - lL
	if lQ != 0 {
		lH = lP
		lI = lQ
		lJ = ed
		lK = lM
		ec = lO
		goto cS
	}
	ee = lP
	lR = ed
	lS = lM
	bF = lO
	goto cQ
t:
	if aD < bH {
		ek = aD
		goto bY
	}
	m.StepsLeft = b - 1
	rf = Fn21679(m, x, i, aD, k, bH)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	el = aD
	goto bZ
b0:
	if q == 0 {
		goto f
	}
	l9 = 0
	if q != 1 {
		goto cT
	}
	mm = x
	mn = x
	mo = l
	eq = l9
cU:
	mp = *(*int32)(unsafe.Add(a, uint32(mn)))
	mq = *(*int32)(unsafe.Add(a, uint32(mo)))
	mr = mp - mq
	*(*int32)(unsafe.Add(a, uint32(mm))) = mr - eq
	ms = base.B2i32(uint32(mp) < uint32(mq)) | base.B2i32(uint32(mr) < uint32(eq))
cV:
	if ms == 0 {
		goto f
	}
	mt = 3
	if z < q {
		goto cW
	}
	mu = z
cX:
	mv = mu - q + 1
	bM = h<<(uint(mt)%32) + f<<(uint(mt)%32) + q<<2 + d + 12
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = mv - 1
	if mw == 0 {
		goto f
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = mx - 1
	if mx == 0 {
		mv = mw
		bM = bM + 4
		goto cY
	}
f:
	if 0 < z {
		goto cZ
	}
	if z != 0 {
		bS = z
		goto u
	}
	am = 0
	goto w
cT:
	bJ = x
	bK = x
	bL = l
	ma = q & -2
	em = l9
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bK)))
	mc = *(*int32)(unsafe.Add(a, uint32(bL)))
	md = mb - mc
	*(*int32)(unsafe.Add(a, uint32(bJ))) = md - em
	en = 4
	me = *(*int32)(unsafe.Add(a, uint32(bK+en)))
	mf = *(*int32)(unsafe.Add(a, uint32(bL+en)))
	mg = me - mf
	mh = base.B2i32(uint32(mb) < uint32(mc)) | base.B2i32(uint32(md) < uint32(em))
	*(*int32)(unsafe.Add(a, uint32(bJ+en))) = mg - mh
	eo = base.B2i32(uint32(me) < uint32(mf)) | base.B2i32(uint32(mg) < uint32(mh))
	ep = 8
	mi = bJ + ep
	mj = bL + ep
	mk = bK + ep
	ml = ma - 2
	if ml != 0 {
		bJ = mi
		bK = mk
		bL = mj
		ma = ml
		em = eo
		goto c0
	}
	if q&1 == 0 {
		ms = eo
		goto cV
	}
	mm = mi
	mn = mk
	mo = mj
	eq = eo
	goto cU
cW:
	mu = q
	goto cX
cZ:
	my = 3
	mz = 0 - al
	if mz < al {
		goto c1
	}
	mA = mz
c2:
	er = h<<(uint(my)%32) + f<<(uint(my)%32) + (el+mA)<<2 + d + 8
	bN = z
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(er)))
	if rj != 0 {
		bS = bN
		goto u
	}
	mB = 1
	if mB < bN {
		er = er - 4
		bN = bN - mB
		goto c3
	}
	am = 0
	goto w
c1:
	mA = al
	goto c2
b1:
	bO = x
	bP = x
	bQ = l
	mD = q & -2
	mE = mC
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	rk = *(*int32)(unsafe.Add(a, uint32(bP)))
	es = mF + rk
	mG = mE + es
	*(*int32)(unsafe.Add(a, uint32(bO))) = mG
	et = 4
	mH = *(*int32)(unsafe.Add(a, uint32(bQ+et)))
	rl = *(*int32)(unsafe.Add(a, uint32(bP+et)))
	eu = mH + rl
	mI = eu + (base.B2i32(uint32(es) < uint32(mF)) | base.B2i32(uint32(mG) < uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bO+et))) = mI
	ev = base.B2i32(uint32(eu) < uint32(mH)) | base.B2i32(uint32(mI) < uint32(eu))
	ew = 8
	mJ = bO + ew
	mK = bQ + ew
	mL = bP + ew
	mM = mD - 2
	if mM != 0 {
		bO = mJ
		bP = mL
		bQ = mK
		mD = mM
		mE = ev
		goto c4
	}
	if q&1 == 0 {
		mT = ev
		goto b3
	}
	mN = mJ
	mO = mL
	mP = mK
	mQ = ev
	goto b2
b4:
	mV = q
	goto b5
b8:
	m1 = 0 - bV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m1
	bW = m1
	goto b9
cb:
	m.StepsLeft = b - 1
	rt = Fn21679(m, e, g, ar, k, bW)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto cc
cd:
	if am <= aC {
		goto c5
	}
	m.StepsLeft = b - 1
	rB = Fn21679(m, g, w, am, d, aC)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
c6:
	m5 = aC + am
	rD = *(*int32)(unsafe.Add(a, uint32(g+m5<<2-4)))
	u = m5 - base.B2i32(rD == 0)
	if u <= s {
		goto c7
	}
	no = 0
	if s == no {
		ab = no
		goto G
	}
	m.StepsLeft = b - 1
	rL = Fn21666(m, e, g, e, s)
	a = m.M
	b = m.StepsLeft
	if rL == 0 {
		goto c8
	}
	if u < s {
		goto c9
	}
	np = u
da:
	nq = s << 2
	eK = e + nq
	eL = s
	eM = g + nq
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == np {
		nF = 1
		goto dc
	}
	rM = *(*int32)(unsafe.Add(a, uint32(eM)))
	nr = 1
	ns = rM + nr
	*(*int32)(unsafe.Add(a, uint32(eK))) = ns
	nt = 4
	nu = eL + nr
	if ns == 0 {
		eK = eK + nt
		eL = nu
		eM = eM + nt
		goto db
	}
	ab = nu
G:
	if base.B2i32(e == g)|base.B2i32(u <= ab) != 0 {
		goto H
	}
	eN = (u - ab) & 3
	if eN != 0 {
		goto dd
	}
	eQ = ab
de:
	if 4294967292 < uint32(ab-u) {
		goto H
	}
	nz = eQ << 2
	eR = e
	eS = g
	nA = u - eQ
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = eR + nz
	b1 = eS + nz
	rO = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = rO
	eT = 4
	rP = *(*int32)(unsafe.Add(a, uint32(b1+eT)))
	*(*int32)(unsafe.Add(a, uint32(b0+eT))) = rP
	nB = 8
	rQ = *(*int32)(unsafe.Add(a, uint32(b1+nB)))
	*(*int32)(unsafe.Add(a, uint32(b0+nB))) = rQ
	nC = 12
	rR = *(*int32)(unsafe.Add(a, uint32(b1+nC)))
	*(*int32)(unsafe.Add(a, uint32(b0+nC))) = rR
	nD = 16
	nE = nA - eT
	if nE != 0 {
		eR = eR + nD
		eS = eS + nD
		nA = nE
		goto df
	}
H:
	nF = 0
dc:
	eU = nF
	eV = u
dg:
	*(*int32)(unsafe.Add(a, uint32(e+eV<<2))) = eU
	eW = eV + base.B2i32(eU != 0)
	goto ce
c5:
	m.StepsLeft = b - 1
	rz = Fn21679(m, g, d, aC, w, am)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto c6
c7:
	m6 = 0
	if u == m6 {
		aa = m6
		goto I
	}
	m.StepsLeft = b - 1
	rE = Fn21666(m, e, e, g, u)
	a = m.M
	b = m.StepsLeft
	if rE == 0 {
		goto dh
	}
	if s < u {
		goto di
	}
	m7 = s
dj:
	m8 = e + u<<2
	eA = m8
	eB = u
	eC = m8
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == m7 {
		nn = 1
		goto dl
	}
	rF = *(*int32)(unsafe.Add(a, uint32(eC)))
	m9 = 1
	na = rF + m9
	*(*int32)(unsafe.Add(a, uint32(eA))) = na
	nb = 4
	nc = eB + m9
	if na == 0 {
		eA = eA + nb
		eB = nc
		eC = eC + nb
		goto dk
	}
	aa = nc
I:
	if base.B2i32(e == e)|base.B2i32(s <= aa) != 0 {
		goto J
	}
	eD = (s - aa) & 3
	if eD != 0 {
		goto dm
	}
	eG = aa
dn:
	if 4294967292 < uint32(aa-s) {
		goto J
	}
	nh = eG << 2
	eH = e
	eI = e
	ni = s - eG
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = eH + nh
	bZ = eI + nh
	rH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = rH
	eJ = 4
	rI = *(*int32)(unsafe.Add(a, uint32(bZ+eJ)))
	*(*int32)(unsafe.Add(a, uint32(bY+eJ))) = rI
	nj = 8
	rJ = *(*int32)(unsafe.Add(a, uint32(bZ+nj)))
	*(*int32)(unsafe.Add(a, uint32(bY+nj))) = rJ
	nk = 12
	rK = *(*int32)(unsafe.Add(a, uint32(bZ+nk)))
	*(*int32)(unsafe.Add(a, uint32(bY+nk))) = rK
	nl = 16
	nm = ni - eJ
	if nm != 0 {
		eH = eH + nl
		eI = eI + nl
		ni = nm
		goto do
	}
J:
	nn = 0
dl:
	eU = nn
	eV = s
	goto dg
dh:
	aa = u
	goto I
di:
	m7 = u
	goto dj
dm:
	nd = e + aa<<2
	eE = nd
	ne = eD
	eF = nd
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = rG
	nf = 4
	ng = ne - 1
	if ng != 0 {
		eE = eE + nf
		ne = ng
		eF = eF + nf
		goto dp
	}
	eG = eD + aa
	goto dn
c8:
	ab = s
	goto G
c9:
	np = s
	goto da
dd:
	nv = ab << 2
	eO = g + nv
	nw = eN
	eP = e + nv
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = rN
	nx = 4
	ny = nw - 1
	if ny != 0 {
		eO = eO + nx
		nw = ny
		eP = eP + nx
		goto dq
	}
	eQ = eN + ab
	goto de
cf:
	nH = eW
	goto cg
ai:
	eX = nJ - an
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aE + t + 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = e + aE<<2
	b2 = o + 28
	m.StepsLeft = b - 1
	Fn21633(m, b2, o+4, ao)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21656(m, b2, o+16, b2)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21619(m, as, b2, cc)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto al
am:
	rX = *(*int32)(unsafe.Add(a, uint32(y)))
	if rX < aE {
		goto dr
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b3 = r0
ds:
	if an != 0 {
		goto dt
	}
du:
	r8 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r8
	goto an
dr:
	m.StepsLeft = b - 1
	rY = Fn21647(m, y, aE)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	b3 = rY
	goto ds
dt:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = aE - 1
	if b4 == 0 {
		e3 = b3
		e4 = eY
		goto K
	}
	nL = an >> 31
	nM = b4 & 7
	if nM != 0 {
		goto dv
	}
	b5 = b3
	e1 = eY
	nX = b4
	nY = e
dw:
	if uint32(an^nL-nL-2) < 7 {
		e3 = b5
		e4 = e1
		goto K
	}
	b6 = 0
	nZ = e1
	n0 = nX
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = b6 + b5
	*(*int32)(unsafe.Add(a, uint32(ac))) = nZ
	n1 = 4
	ad = b6 + nY
	r1 = *(*int32)(unsafe.Add(a, uint32(ad+n1)))
	*(*int32)(unsafe.Add(a, uint32(ac+n1))) = r1
	e2 = 8
	r2 = *(*int32)(unsafe.Add(a, uint32(ad+e2)))
	*(*int32)(unsafe.Add(a, uint32(ac+e2))) = r2
	n2 = 12
	r3 = *(*int32)(unsafe.Add(a, uint32(ad+n2)))
	*(*int32)(unsafe.Add(a, uint32(ac+n2))) = r3
	n3 = 16
	r4 = *(*int32)(unsafe.Add(a, uint32(ad+n3)))
	*(*int32)(unsafe.Add(a, uint32(ac+n3))) = r4
	n4 = 20
	r5 = *(*int32)(unsafe.Add(a, uint32(ad+n4)))
	*(*int32)(unsafe.Add(a, uint32(ac+n4))) = r5
	n5 = 24
	r6 = *(*int32)(unsafe.Add(a, uint32(ad+n5)))
	*(*int32)(unsafe.Add(a, uint32(ac+n5))) = r6
	n6 = 28
	r7 = *(*int32)(unsafe.Add(a, uint32(ad+n6)))
	*(*int32)(unsafe.Add(a, uint32(ac+n6))) = r7
	n7 = 32
	n8 = b6 + n7
	n9 = *(*int32)(unsafe.Add(a, uint32(ad+n7)))
	oa = n0 - e2
	if oa != 0 {
		b6 = n8
		nZ = n9
		n0 = oa
		goto dx
	}
	e3 = n8 + b5
	e4 = n9
K:
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	goto du
dv:
	nN = nM
	eZ = b3
	nO = eY
	nP = b4
	nQ = e
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = nO
	nR = 1
	nS = nP - nR
	nT = 4
	nU = eZ + nT
	e0 = nQ + nT
	nV = *(*int32)(unsafe.Add(a, uint32(e0)))
	nW = nN - nR
	if nW != 0 {
		nN = nW
		eZ = nU
		nO = nV
		nP = nS
		nQ = e0
		goto dy
	}
	b5 = nU
	e1 = nV
	nX = nS
	nY = e0
	goto dw
ao:
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r9 < r {
		goto dz
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = sc
dA:
	if r != 0 {
		goto dB
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto ap
dz:
	m.StepsLeft = b - 1
	sa = Fn21647(m, l0, r)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	b7 = sa
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = r - 1
	if b8 == 0 {
		fa = b7
		fb = e5
		goto L
	}
	ob = b8 & 7
	if ob != 0 {
		goto dD
	}
	b9 = b7
	e8 = e5
	om = b8
	on = l
dE:
	if uint32(r-2) < 7 {
		fa = b9
		fb = e8
		goto L
	}
	ca = 0
	oo = e8
	op = om
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ca + b9
	*(*int32)(unsafe.Add(a, uint32(ae))) = oo
	oq = 4
	af = ca + on
	sd = *(*int32)(unsafe.Add(a, uint32(af+oq)))
	*(*int32)(unsafe.Add(a, uint32(ae+oq))) = sd
	e9 = 8
	se = *(*int32)(unsafe.Add(a, uint32(af+e9)))
	*(*int32)(unsafe.Add(a, uint32(ae+e9))) = se
	or = 12
	sf = *(*int32)(unsafe.Add(a, uint32(af+or)))
	*(*int32)(unsafe.Add(a, uint32(ae+or))) = sf
	os = 16
	sg = *(*int32)(unsafe.Add(a, uint32(af+os)))
	*(*int32)(unsafe.Add(a, uint32(ae+os))) = sg
	ot = 20
	sh = *(*int32)(unsafe.Add(a, uint32(af+ot)))
	*(*int32)(unsafe.Add(a, uint32(ae+ot))) = sh
	ou = 24
	si = *(*int32)(unsafe.Add(a, uint32(af+ou)))
	*(*int32)(unsafe.Add(a, uint32(ae+ou))) = si
	ov = 28
	sj = *(*int32)(unsafe.Add(a, uint32(af+ov)))
	*(*int32)(unsafe.Add(a, uint32(ae+ov))) = sj
	ow = 32
	ox = ca + ow
	oy = *(*int32)(unsafe.Add(a, uint32(af+ow)))
	oz = op - e9
	if oz != 0 {
		ca = ox
		oo = oy
		op = oz
		goto dF
	}
	fa = ox + b9
	fb = oy
L:
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	goto dC
dD:
	oc = ob
	e6 = b7
	od = e5
	oe = b8
	of = l
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = od
	og = 1
	oh = oe - og
	oi = 4
	oj = e6 + oi
	e7 = of + oi
	ok = *(*int32)(unsafe.Add(a, uint32(e7)))
	ol = oc - og
	if ol != 0 {
		oc = ol
		e6 = oj
		od = ok
		oe = oh
		of = e7
		goto dG
	}
	b9 = oj
	e8 = ok
	om = oh
	on = e7
	goto dE
}
func Fn22712(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a5, j6, b, e, j7, j8, G, J, j9, C, aj, cY, K, a6, ka, cZ int32
	var kb, eX, kc, kd, ke, kf, eY, eZ, c0, kg, kh, ki, a7, kj, kk, e0 int32
	var e1, c1, e2, aH, aI, e3, e4, bY, bZ, aJ, aK, e5, b0, e6, e7, e8 int32
	var c2, c3, e9, bn, aL, fa, ak, fb, al, kl, fc, fd, km, c4, kn, c5 int32
	var c6, ko, b1, b2, fe, Y, a8, kp, bo, ff, fg, fh, a9, aM, c7, fi int32
	var ba, L, b3, c8, fj, kq, kr, c9, fk, bp, Z, fl, b4, fm, ks, da int32
	var kt, fn, ku, bb, db, fo, b5, dc, dd, fp, fq, fr, fs, am, N, an int32
	var b6, de, df, dg, kv, dh, di, b7, dj, dk, dl, dm, dn, kw, do, dp int32
	var dq, b8, dr, b9, ca, cb, cc, bc, bq, O, ft, fu, ds, fv, dt, kx int32
	var du, fw, fx, fy, fz, fA, fB, P, fC, Q, ky, fD, kz, fE, kA, fF int32
	var kB, fG, kC, fH, kD, fI, kE, fJ, kF, cd, fK, fL, fM, dv, dw, dx int32
	var fN, kG, fO, fP, fQ, dy, ce, cf, fR, cg, ch, kH, kI, fS, kJ, kK int32
	var fT, fU, dz, kL, kM, kN, kO, ao, ci, aN, fV, br, kP, aO, dA, fW int32
	var bs, fX, kQ, fY, dB, dC, kR, fZ, kS, kT, kU, f0, f1, f2, kV, f3 int32
	var aP, dD, f4, kW, f5, dE, kX, kY, f6, kZ, dF, k0, f7, f8, k1, f9 int32
	var ga, k2, gb, k3, gc, aa, dG, gd, bt, k4, ge, gf, bu, k5, gg, k6 int32
	var gh, gi, gj, k7, gk, gl, gm, gn, gp, k8, k9, dH, bv, gq, gr, gs int32
	var gt, gu, la, dI, gv, gw, gx, dJ, dK, gy, dL, gz, ab, ap, aQ, aq int32
	var bd, bw, gA, be, B, gB, gC, gD, gE, gF, gG, ar, D, as, aR, cj int32
	var dM, bx, d, R, gH, gI, gJ, gK, gL, gM, ck, gN, dN, dO, gO, gP int32
	var gQ, dP, gR, gS, cl, cm, gT, gU, by, cn, co, gV, cp, gW, dQ, dR int32
	var gX, gY, gZ, dS, g0, g1, g2, h, z, s, k, l, i, at, g3, aS int32
	var cq, dT, cr, g4, bf, g5, g6, g7, g8, g9, ha, hb, dU, lb, hc, hd int32
	var lc, he, hf, dV, bg, hg, dW, au, hh, hi, hj, dX, cs, hk, hl, ld int32
	var bz, ct, hm, le, hn, ho, hp, hq, hr, hs, dY, ht, hu, hv, bA, A int32
	var dZ, bB, bC, bD, d0, bh, hw, lf, j, d1, hx, hy, hz, hA, av, aT int32
	var hB, hC, hD, d2, hE, hF, d3, d4, lg, hG, hH, lh, hI, hJ, cu, bi int32
	var hK, cv, aU, hL, hM, hN, bE, d5, cw, hO, hP, li, bF, hQ, lj, hR int32
	var hS, o, q, t, r, u, lk, f, p, n, v, g, w, x, y, hT int32
	var ll, hU, lm, hV, ln, hW, lo, hX, lp, hY, hZ, lq, h0, h1, lr, h2 int32
	var h3, h4, h5, bj, h6, h7, ls, h8, d6, lt, d7, lu, h9, d8, ia, lv int32
	var d9, ib, lw, ea, ic, eb, cx, cy, cz, cA, cB, ac, aw, S, ax, ad int32
	var ay, lx, ly, lz, id, ie, lA, ec, ig, ih, lB, ii, ij, lC, lD, aV int32
	var aW, az, bk, lE, lF, lG, ik, lH, il, im, ed, aA, lI, lJ, lK, in int32
	var io, ip, iq, ir, is, it, iu, iv, aB, aX, E, ee, bG, aC, ef, eg int32
	var bH, iw, eh, ix, ei, bl, bI, bJ, bK, bL, iy, ej, iz, iA, ek, ae int32
	var bM, bN, bO, bm, iB, iC, iD, iE, iF, el, cC, iG, em, en, iH, lL int32
	var iI, iJ, eo, iK, iL, iM, aY, af, cD, aZ, a0, iN, iO, lM, iP, iQ int32
	var bP, lN, a1, aD, bQ, bR, iR, iS, ep, cE, cF, cG, cH, cI, lO, lP int32
	var lQ, iT, eq, lR, lS, lT, lU, iU, iV, lV, iW, iX, cJ, cK, lW, er int32
	var lX, lY, iY, iZ, i0, i1, i2, i3, es, F, et, a2, cL, cM, cN, i4 int32
	var bS, lZ, i5, eu, i6, i7, i8, cO, i9, bT, cP, cQ, l2, l3, ja, ev int32
	var l4, jb, jc, jd, je, l5, l6, jf, ew, l7, l8, l9, ma, jg, ex, ey int32
	var ez, cR, cS, mb, mc, jh, ji, jj, jk, jl, jm, jn, ag, eA, H, a3 int32
	var aE, eB, jo, jp, eC, I, eD, jq, md, me, jr, eE, js, jt, eF, ju int32
	var mf, jv, mg, jw, eG, cT, bU, cU, eH, eI, eJ, eK, jx, eL, jy, jz int32
	var jA, jB, jC, eM, eN, T, jD, U, jE, cV, jF, jG, jH, eO, eP, eQ int32
	var mh, mi, mj, jI, bV, jJ, mk, jK, ml, mm, jL, jM, jN, jO, ah, ai int32
	var mn, mo, aF, aG, a4, V, jP, eR, mp, mq, jQ, cW, bW, jR, mr, eS int32
	var jS, jT, cX, jU, eT, eU, eV, jV, jW, jX, jY, jZ, j0, j1, W, X int32
	var j2, j3, eW, j4, j5, bX, ms int32
	_, _, _ = ko, le, lj
	a5 = 0
	j6 = m.G0
	b = j6 - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if a5 <= j7 {
		goto am
	}
an:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+201)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+200)))
	switch aN {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
z:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+202)))
	if k8 != 0 {
		goto aq
	}
	dH = a5
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bv&16 != 0 {
		goto as
	}
	gq = 188
at:
	if aN == 12 {
		goto au
	}
	gu = a5
av:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bv&4096 != 0 {
		goto aw
	}
	if bv&8192 != 0 {
		goto ax
	}
	gx = 1
	dJ = bv & 16384
	if dJ != 0 {
		goto ay
	}
	dK = gx
az:
	gy = 26
	if dJ != 0 {
		goto aA
	}
	dL = 15
aB:
	gz = bv << 17 >> 31 & 113
	if dJ != 0 {
		goto aC
	}
	ab = dL
	ap = dK
	aQ = 14
	aq = gz
	bd = gx
	bw = 0
p:
	gA = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ao+gq)))
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+208))
	if dI != 0 {
		goto aD
	}
	gC = 0
aE:
	gD = 0
	gE = la - gn
	if gD < gE {
		goto aF
	}
	gF = gD
aG:
	if gF != 0 {
		goto aH
	}
	gG = 0
aI:
	ar = gC
	D = gE
	as = gm
	aR = dI
	cj = gp
	dM = gG
	bx = 0
	d = gu
	R = -1
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dM == 0 {
		goto aJ
	}
	if uint32(be) <= uint32(as) {
		goto aK
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if hp&64512 == 56320 {
		goto aL
	}
	hq = D
	hr = aR
	hs = R
aM:
	cx = hr
	cy = hq
	cz = d
	cA = hs
	cB = 12
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cB
	aV = cx
	aW = cy
	az = cz
	bk = cA
h:
	if aN != 12 {
		aA = az
		goto e
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(az != 2)|base.B2i32(0 < lE) != 0 {
		aA = az
		goto e
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if lF == 0 {
		goto aN
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(lG) < uint32(be) {
		goto aO
	}
	if aV != 0 {
		aA = 2
		goto e
	}
	if 0 < aW {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(ab)
	if ap == 2 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(ap)
	aA = 1
e:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aV
	lI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = lK
i:
	m.G0 = b + 16
	m.StepsLeft = c
	return
am:
	j8 = m.G0
	G = j8 - 48
	m.G0 = G
	J = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = J
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	C = *(*int32)(unsafe.Add(a, uint32(j9)+224))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+180))
	cY = e + 184
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+253)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+35)))
	kb = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if C == J {
		ba = J
		goto j
	}
	eX = aj >> 10
	kc = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if kc <= eX {
		ba = J
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+60))
	ke = *(*int32)(unsafe.Add(a, uint32(C)+52))
	kf = *(*int32)(unsafe.Add(a, uint32(C)+40))
	eY = C + kf
	eZ = 3
	c0 = 1
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(eY+eX<<(uint(c0)%32)))))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(eY+int32(uint32(aj)>>(uint(eZ)%32))&126+kg<<(uint(c0)%32)))))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(C+ke+kh<<(uint(eZ)%32)+aj&15<<(uint(c0)%32)))))
	a7 = *(*int32)(unsafe.Add(a, uint32(C+kd+ki<<2)))
	if a7 == 0 {
		ba = J
		goto j
	}
	if uint32(a7) <= 2031615 {
		goto aS
	}
	if a7&536870912 != 0 {
		ba = J
		goto j
	}
	fg = 0
	if base.B2i32(cZ != fg)|base.B2i32(1073741823 < uint32(a7))|base.B2i32(uint32(aj-57344) < 6400)|base.B2i32(uint32(aj-983040) < 131072) == fg {
		ba = J
		goto j
	}
	c7 = a7
	fi = 2
aT:
	if c7 == -2147483647 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c7
	ba = fi
j:
	L = ba
r:
	if 2 <= L {
		goto aV
	}
	if L < 0 {
		goto aW
	}
	if L == 1 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	kM = 0 - K
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(kM)
B:
	m.G0 = G + 48
	kN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < kN {
		goto i
	}
	kO = int32(*(*int8)(unsafe.Add(a, uint32(e)+253)))
	if kO < 0 {
		goto i
	}
	goto an
g:
	if aM != 0 {
		c7 = a9
		fi = aM
		goto aT
	}
	L = 0
	goto r
aZ:
	if kb != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	fh = aH + aI
	if 19 < fh {
		a9 = aJ
		aM = aK
		goto g
	}
	L = -2 - fh
	goto r
aS:
	kj = *(*int32)(unsafe.Add(a, uint32(C)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e0 = aj - 57344
	e1 = aj - 983040
	c1 = a7
	e2 = 0
	aH = J
	aI = J
	e3 = J
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e4 = C + kj + c1<<2
	bY = *(*int32)(unsafe.Add(a, uint32(e4)))
	bZ = 0
	if base.B2i32(bY == bZ)|bY&536870912|base.B2i32(base.B2i32(cZ != bZ)|base.B2i32(1073741823 < uint32(bY))|base.B2i32(uint32(e0) < 6400)|base.B2i32(uint32(e1) < 131072) == bZ) == bZ {
		goto a1
	}
	aJ = e2
	aK = e3
a2:
	e5 = C + kk + c1<<1
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if aH < K {
		goto a3
	}
	if (ka-a6)>>1 <= aI {
		goto aZ
	}
	e7 = 1
	e8 = a6 + aI<<(uint(e7)%32)
	c2 = aH
	c3 = aI + e7
a4:
	e9 = 2
	bn = e5 + e9
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	fa = 0
	if uint32(b0) < uint32(e9) {
		Y = fa
		a8 = b0
		goto k
	}
	ak = fa
	fb = b0
	al = b0
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(fb) <= 4 {
		goto a6
	}
	c5 = base.I32_div_s(ak+al, int32(2))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bn+c5<<1))))
	ko = base.B2i32(uint32(aL) < uint32(c6))
	if uint32(aL) < uint32(c6) {
		goto a7
	}
	b1 = al
a8:
	if uint32(aL) < uint32(c6) {
		goto a9
	}
	b2 = c5
ba:
	fe = b1 - b2
	if 1 < fe {
		ak = b2
		fb = fe
		al = b1
		goto a5
	}
	Y = b2
	a8 = b1
k:
	if base.B2i32(Y < 0)|base.B2i32(a8 <= Y) != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(bn+Y<<1))))
	if aL != kp {
		a9 = aJ
		aM = aK
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e4+4+Y<<2)))
	if uint32(bo) < 16777216 {
		c1 = bo
		e2 = aJ
		aH = c2
		aI = c3
		e3 = aK
		goto a0
	}
	ff = 0
	if base.B2i32(base.B2i32(cZ != ff)|base.B2i32(1073741823 < uint32(bo))|base.B2i32(uint32(e0) < 6400)|base.B2i32(uint32(e1) < 131072) == ff)|bo&536870912 != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	a9 = bo
	aM = c2 + c3 + 2
	goto g
a1:
	aJ = bY
	aK = aH + aI + 2
	goto a2
a3:
	e6 = 1
	e8 = cY + aH<<(uint(e6)%32)
	c2 = aH + e6
	c3 = aI
	goto a4
a6:
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(bn+ak<<1))))
	if uint32(aL) <= uint32(kl) {
		Y = ak
		a8 = al
		goto k
	}
	fc = 1
	fd = ak + fc
	km = int32(*(*uint16)(unsafe.Add(a, uint32(bn+fd<<(uint(fc)%32)))))
	if uint32(aL) <= uint32(km) {
		goto bb
	}
	c4 = ak + 2
	if al <= c4 {
		goto C
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(bn+c4<<1))))
	if uint32(kn) < uint32(aL) {
		goto C
	}
	Y = c4
	a8 = al
	goto k
bb:
	Y = fd
	a8 = al
	goto k
C:
	Y = ak + 3
	a8 = al
	goto k
a7:
	b1 = c5
	goto a8
a9:
	b2 = ak
	goto ba
aU:
	L = 1
	goto r
aV:
	b3 = L - 2
	if K <= b3 {
		goto bc
	}
	c8 = K - b3
	if c8 <= 0 {
		goto D
	}
	fj = c8 << 1
	if fj == 0 {
		goto D
	}
	base.MemoryCopy(m, cY, cY+b3<<1, fj)
D:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+224))
	c9 = kr
	fk = 0 - c8
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = -1
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(fk)
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Z = int32(uint32(bp)>>24) & 31
	if uint32(Z) <= 3 {
		goto be
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	bb = c9 + ku + bp&16777215
E:
	db = l0 + 24
	fo = l0 + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if dc == 0 {
		am = bb
		N = Z
		goto F
	}
	dd = 1
	if base.B2i32(Z != dd)|base.B2i32(dc <= dd) != 0 {
		goto bf
	}
	fp = dd
	fq = 15
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fp
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(fq)
	fr = 0
	fs = G + 16 | 1
	if base.B2i32(Z == fr)|base.B2i32(bb == fs) == fr {
		goto bh
	}
bi:
	am = G + 16
	N = Z + 1
F:
	an = *(*int32)(unsafe.Add(a, uint32(fo)))
	if db == 0 {
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(db)))
	if b6 == 0 {
		goto G
	}
	if N <= 0 {
		goto bj
	}
	if uint32(an) < uint32(b5) {
		goto bk
	}
	b9 = am
	ca = an
	cb = N
	cc = b6
s:
	*(*int32)(unsafe.Add(a, uint32(db))) = cc
	bc = b9
	bq = ca
	O = cb
l:
	*(*int32)(unsafe.Add(a, uint32(fo))) = bq
	if 0 < O {
		goto bl
	}
bm:
	goto B
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6 + (b3-K)<<1
	c9 = C
	fk = 0
	goto bd
be:
	fl = 1
	b4 = G + 16 | fl
	switch Z - fl {
	case 0:
		fn = b4
	case 1:
		da = b4
		goto H
	case 2:
		goto bn
	default:
		bb = b4
		goto E
	}
bo:
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(bp)
	bb = b4
	goto E
H:
	kt = int32(uint32(bp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(kt)
	fn = da + 1
	goto bo
bn:
	fm = 16
	ks = int32(uint32(bp) >> (uint(fm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G)+17)) = uint8(ks)
	da = G + fm | 2
	goto H
bf:
	if base.B2i32(dc != 1)|base.B2i32(uint32(Z) < 2) != 0 {
		am = bb
		N = Z
		goto F
	}
	fp = 2
	fq = 14
	goto bg
bh:
	base.MemoryCopy(m, fs, bb, Z)
	goto bi
bk:
	dk = am
	dl = N
	dm = an
	dn = b6
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(kw)
	*(*int32)(unsafe.Add(a, uint32(dn))) = -1
	do = 1
	dp = dl - do
	dq = dn + 4
	b8 = dm + do
	dr = dk + do
	if uint32(dl) < 2 {
		b9 = dr
		ca = b8
		cb = dp
		cc = dq
		goto s
	}
	if uint32(b8) < uint32(b5) {
		dk = dr
		dl = dp
		dm = b8
		dn = dq
		goto bp
	}
	b9 = dr
	ca = b8
	cb = dp
	cc = dq
	goto s
G:
	if N <= 0 {
		goto bq
	}
	if uint32(b5) <= uint32(an) {
		goto br
	}
	de = am
	df = N
	dg = an
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(kv)
	dh = 1
	di = df - dh
	b7 = dg + dh
	dj = de + dh
	if uint32(df) < 2 {
		bc = dj
		bq = b7
		O = di
		goto l
	}
	if uint32(b7) < uint32(b5) {
		de = dj
		df = di
		dg = b7
		goto bs
	}
	bc = dj
	bq = b7
	O = di
	goto l
bj:
	b9 = am
	ca = an
	cb = N
	cc = b6
	goto s
bq:
	bc = am
	bq = an
	O = N
	goto l
br:
	bc = am
	bq = an
	O = N
	goto l
bl:
	if e == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(O)
	ft = e + 76
	fu = O & 7
	if fu == 0 {
		goto bt
	}
	ds = bc
	fv = fu
	dt = ft
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(kx)
	du = 1
	fw = dt + du
	fx = ds + du
	fy = fv - du
	if fy != 0 {
		ds = fx
		fv = fy
		dt = fw
		goto bu
	}
	fz = fx
	fA = fw
	fB = O & -8
bv:
	if uint32(O) < 8 {
		goto I
	}
	P = fz
	fC = fB + 8
	Q = fA
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ky)
	fD = 1
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(P+fD))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fD))) = uint8(kz)
	fE = 2
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(P+fE))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fE))) = uint8(kA)
	fF = 3
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(P+fF))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fF))) = uint8(kB)
	fG = 4
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(P+fG))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fG))) = uint8(kC)
	fH = 5
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(P+fH))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fH))) = uint8(kD)
	fI = 6
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(P+fI))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fI))) = uint8(kE)
	fJ = 7
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(P+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fJ))) = uint8(kF)
	cd = 8
	fK = fC - cd
	if cd < fK {
		P = P + cd
		fC = fK
		Q = Q + cd
		goto bw
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto bm
bt:
	fz = bc
	fA = ft
	fB = O
	goto bv
aW:
	fL = -2 - L
	if fL <= K {
		dz = a6
		goto J
	}
	fM = K + L
	dv = (2 - fM) & 3
	if dv != 0 {
		goto bx
	}
	dy = K
	ce = a6
by:
	if uint32(fM+5) < 3 {
		dz = ce
		goto J
	}
	cf = 0
	fR = dy + L + 2
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = cf + (e + dy<<1)
	ch = cf + ce
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	*(*uint16)(unsafe.Add(a, uint32(cg+184))) = uint16(kH)
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(ch+2))))
	*(*uint16)(unsafe.Add(a, uint32(cg+186))) = uint16(kI)
	fS = 4
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(ch+fS))))
	*(*uint16)(unsafe.Add(a, uint32(cg+188))) = uint16(kJ)
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(ch+6))))
	*(*uint16)(unsafe.Add(a, uint32(cg+190))) = uint16(kK)
	fT = cf + 8
	fU = fR + fS
	if fU != 0 {
		cf = fT
		fR = fU
		goto bz
	}
	dz = fT + ce
J:
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dz
	goto B
bx:
	dw = K<<1 + e + 184
	dx = a6
	fN = dv
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(kG)
	fO = 2
	fP = dx + fO
	fQ = fN - 1
	if fQ != 0 {
		dw = dw + fO
		dx = fP
		fN = fQ
		goto bA
	}
	dy = K + dv
	ce = fP
	goto by
aX:
	kL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+67)) = uint8(kL)
	goto aY
f:
	jP = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(jP < eR)|base.B2i32(uint32(bs) <= uint32(V)) != 0 {
		cW = eR
		goto K
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(mp) < uint32(mq) {
		cW = eR
		goto K
	}
	jQ = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = jQ
	cW = jQ
K:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bW == 0 {
		bX = jP
		goto m
	}
	if aF == V {
		goto bB
	}
	jR = (V - aF) >> 1
	mr = base.B2i32(cW == 11)
	eS = jR - mr
	if eS == 0 {
		goto bC
	}
	if cW == 11 {
		goto bD
	}
	jS = 0
bE:
	jT = jR + jS
	cX = eS & 7
	if cX != 0 {
		goto bF
	}
	jY = cX
	jZ = bW
	j0 = aG
	j1 = eS
bG:
	if uint32(jT-1) < 7 {
		bX = jY
		goto m
	}
	W = jZ
	X = j0
	j2 = j1
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(W+28))) = X + 7
	*(*int32)(unsafe.Add(a, uint32(W+24))) = X + 6
	*(*int32)(unsafe.Add(a, uint32(W+20))) = X + 5
	j3 = 4
	*(*int32)(unsafe.Add(a, uint32(W+16))) = X + j3
	*(*int32)(unsafe.Add(a, uint32(W+12))) = X + 3
	eW = 8
	*(*int32)(unsafe.Add(a, uint32(W+eW))) = X + 2
	*(*int32)(unsafe.Add(a, uint32(W+j3))) = X + 1
	j4 = W + 32
	j5 = j2 - eW
	if j5 != 0 {
		W = j4
		X = X + eW
		j2 = j5
		goto bH
	}
	bX = j4
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bX
	ms = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ms
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = ah
	mn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mo
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ah = jN
	ai = jO
	goto c
M:
	ag = br
	eA = jm
	H = fW
	a3 = dA
	aE = jn
	eB = dB
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eA == 0 {
		goto bI
	}
	if uint32(aE) < uint32(bs) {
		goto bJ
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mg == 0 {
		aF = ag
		aG = H
		a4 = a3
		V = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	aF = ag
	aG = H
	a4 = a3
	V = aE
	goto f
O:
	es = f4
	F = k0
	et = i3
	a2 = dD
	cL = f3
	cM = f9
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if et == 0 {
		goto bK
	}
	if uint32(dF) <= uint32(F) {
		cR = F
		cS = a2
		goto n
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if i5&64512 != 56320 {
		ex = F
		ey = a2
		ez = 12
		goto t
	}
	eu = F + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	i6 = cL + 1
	i7 = a2<<10 + i5 - 56613888
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if kX&1 == 0 {
		jb = i8
		jc = eu
		jd = i7
		je = i6
		goto Q
	}
	cO = i8
	i9 = eu
	bT = i7
	cP = i6
bL:
	cQ = 1
	l2 = int32(*(*uint16)(unsafe.Add(a, uint32(f7+bT>>10<<(uint(cQ)%32)))))
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(f7+int32(uint32(bT)>>3)&126+l2<<(uint(cQ)%32)))))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(kZ+bT&15<<(uint(cQ)%32)+l3<<(uint(cQ)%32)))))
	if uint32(ja) < uint32(f5) {
		jb = cO
		jc = i9
		jd = bT
		je = cP
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO + 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ja)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ev != 0 {
		goto bM
	}
bN:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jh = cP
	ji = l4
	jj = 0
	jk = cP
	jl = cM - 1
bO:
	es = jh
	F = ji
	et = 0
	a2 = jj
	cL = jk
	cM = jl
	goto P
R:
	aB = gd
	aX = dG
	E = k5
	ee = iv
	bG = gc
	aC = gk
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ee == 0 {
		goto bP
	}
	if uint32(bu) <= uint32(E) {
		ah = aX
		ai = E
		goto c
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if iJ&64512 != 56320 {
		goto bQ
	}
	eo = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	iK = 1
	iL = bG + iK
	iM = aX<<10 + iJ - 56613888
	if gi&iK == 0 {
		cE = aB
		cF = iM
		cG = eo
		cH = iL
		cI = aC
		goto o
	}
	aY = aB
	af = iM
	cD = eo
	aZ = iL
	a0 = aC
T:
	iN = 2
	iO = 1
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(gh+af>>10<<(uint(iO)%32)))))
	iP = *(*int32)(unsafe.Add(a, uint32(gh+int32(uint32(af)>>(uint(iN)%32))&252+lM<<(uint(iN)%32))))
	iQ = af & 15
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(gf+iP<<5&2097120+iQ<<(uint(iO)%32)))))
	if int32(uint32(iP)>>(uint(iQ)%32))&65536 != 0 {
		a1 = aY
		aD = bP
		bQ = aZ
		bR = a0
		goto u
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+35)))
	if lN|base.B2i32(uint32(af-57344) < 6400) != 0 {
		goto bR
	}
	if base.B2i32(bP&65535 == 0)|base.B2i32(131071 < uint32(af-983040)) != 0 {
		cE = aY
		cF = af
		cG = cD
		cH = aZ
		cI = a0
		goto o
	}
	a1 = aY
	aD = bP
	bQ = aZ
	bR = a0
u:
	if 255 < uint32(aD&65535) {
		goto bS
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iR + 1
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(aD)
	iS = -1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ep == 0 {
		cK = iS
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep + 4
	cK = iS
v:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iY = bQ
	iZ = 0
	i0 = lW
	i1 = bQ
	i2 = cK + bR
bT:
	aB = iY
	aX = iZ
	E = i0
	ee = 0
	bG = i1
	aC = i2
	goto S
aH:
	gG = 1
	goto aI
bU:
	iv = 1
	goto R
bV:
	i3 = 1
	goto O
bW:
	jm = 1
	jn = br
	goto M
ap:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+202)))
	if k2 == 0 {
		goto z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k3
	gc = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if dG != 0 {
		goto bX
	}
	gd = gc
bY:
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+28)))
	if k4&16 != 0 {
		goto bZ
	}
	ge = 188
b0:
	gf = *(*int32)(unsafe.Add(a, uint32(bt+ge)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bt)+208))
	k6 = *(*int32)(unsafe.Add(a, uint32(bt)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+201)))
	gj = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gk = k7 - gb
	if gj < gk {
		goto b1
	}
	gl = gj
b2:
	if gl != 0 {
		goto bU
	}
	iv = 0
	goto R
ao:
	if ci&2 != 0 {
		goto z
	}
	if ci&1 == 0 {
		goto b3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kV
	f3 = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	if dD != 0 {
		goto b4
	}
	f4 = f3
b5:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+35)))
	if kW != 0 {
		goto b6
	}
	f5 = 3072
b7:
	dE = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+201)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+28)))
	if kY&16 != 0 {
		goto b8
	}
	f6 = 188
b9:
	kZ = *(*int32)(unsafe.Add(a, uint32(dE+f6)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(dE)+52))
	f8 = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f9 = k1 - f2
	if f8 < f9 {
		goto ca
	}
	ga = f8
cb:
	if ga != 0 {
		goto bV
	}
	i3 = 0
	goto O
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fV
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if dA != 0 {
		goto cc
	}
	fW = 0
cd:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fX = (bs - br) >> 1
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fY = kQ - fV
	if fX < fY {
		goto ce
	}
	dB = fY
cf:
	dC = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+28)))
	if kR&16 != 0 {
		goto cg
	}
	fZ = 188
ch:
	kS = *(*int32)(unsafe.Add(a, uint32(dC+fZ)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+35)))
	kU = *(*int32)(unsafe.Add(a, uint32(dC)+208))
	f0 = *(*int32)(unsafe.Add(a, uint32(dC)+52))
	if dA != 0 {
		goto ci
	}
	f1 = a5
cj:
	jm = 0
	jn = f1
	goto M
cc:
	fW = -1
	goto cd
ce:
	dB = fX
	goto cf
cg:
	fZ = 192
	goto ch
ci:
	if 0 < dB {
		goto bW
	}
	f1 = br
	goto cj
b4:
	f4 = -1
	goto b5
b6:
	f5 = 2048
	goto b7
b8:
	f6 = 192
	goto b9
ca:
	ga = dD
	goto cb
bX:
	gd = -1
	goto bY
bZ:
	ge = 192
	goto b0
b1:
	gl = dG
	goto b2
aq:
	k9 = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	dH = k9
	goto ar
as:
	gq = 192
	goto at
au:
	gr = 1
	gs = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(gs) <= uint32(gr) {
		goto ck
	}
	gt = gs
cl:
	gu = gt
	goto av
ck:
	gt = gr
	goto cl
aw:
	gv = 10
	ab = gv
	ap = 2
	aQ = gv
	aq = 65
	bd = a5
	bw = 4325376
	goto p
ax:
	gw = 1
	ab = 41
	ap = gw
	aQ = 40
	aq = a5
	bd = gw
	bw = 0
	goto p
ay:
	dK = 2
	goto az
aA:
	dL = gy
	goto aB
aC:
	ab = dL
	ap = dK
	aQ = gy
	aq = gz
	bd = 0
	bw = 7340032
	goto p
aD:
	gC = -1
	goto aE
aF:
	gF = dI
	goto aG
U:
	ar = in
	D = io
	as = ip
	aR = iq
	cj = ir
	dM = 0
	bx = is
	d = it
	R = iu
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	lx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lz = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	id = Fn22713(m, e, lx, aw, b+12, be, b+8, ly+ac, b+4, S, lz, l1)
	a = m.M
	c = m.StepsLeft
	ie = *(*int32)(unsafe.Add(a, uint32(e)+52))
	lA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < lA {
		goto cm
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ec != 0 {
		goto cn
	}
	ig = ad
co:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ii = (ih-lB)>>1 + ax
	if ec != 0 {
		goto cp
	}
	ij = S
cq:
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	in = ij
	io = lC - lD
	ip = ih
	iq = id
	ir = ec
	is = ii
	it = ie
	iu = ig
	goto U
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	ac = D
	aw = hv
	S = ar
	ax = hu
	ad = R
	ay = dY
	goto d
a:
	if uint32(n) <= uint32(p) {
		goto cs
	}
	h8 = e + 76
	d6 = n - p
	switch d6 - 1 {
	case 0:
		h9 = h8
		goto V
	case 1:
		d7 = h8
		goto W
	case 2:
		goto ct
	default:
	}
cu:
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(d6)
	d8 = int32(uint32(f) >> (uint(d6<<3) % 32))
	switch p - 2 {
	case 0:
		goto w
	case 1:
		goto cv
	default:
	}
X:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ic + 1
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(d8)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eb != 0 {
		goto cw
	}
cx:
	cx = 0
	cy = 0
	cz = x
	cA = y
	cB = 15
	goto q
cy:
	if cr == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = cr
	p = h
	n = dT
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
Y:
	bh = 1
	hw = 2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(gA+A>>10<<(uint(bh)%32)))))
	j = *(*int32)(unsafe.Add(a, uint32(gA+int32(uint32(A)>>(uint(hw)%32))&252+lf<<(uint(hw)%32))))
	switch aN - bh {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	case 3, 4, 5, 6, 9, 10:
		goto cC
	case 7:
		goto cD
	case 8:
		goto cE
	case 11:
		goto cF
	default:
	}
	if aN == 219 {
		goto cG
	}
cC:
	d1 = 0
	o = d1
	q = d1
	t = d1
	r = d
	u = A & 15
b:
	if int32(uint32(t)>>(uint(u)%32))&65536 != 0 {
		f = o
		p = bA
		n = q
		v = dZ
		g = bB
		w = bC
		x = r
		y = bD
		goto a
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if base.B2i32(lk|base.B2i32(uint32(A-57344) < 6400) == 0)&base.B2i32(131071 < uint32(A-983040)) != 0 {
		ac = bA
		aw = A
		S = bB
		ax = bC
		ad = bD
		ay = d0
		goto d
	}
	if o != 0 {
		f = o
		p = bA
		n = q
		v = dZ
		g = bB
		w = bC
		x = r
		y = bD
		goto a
	}
	ac = bA
	aw = A
	S = bB
	ax = bC
	ad = bD
	ay = d0
	goto d
aL:
	dY = as + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	ht = 1
	hu = bx + ht
	hv = aR<<10 + hp - 56613888
	if ci&ht == 0 {
		goto cr
	}
	bA = D
	A = hv
	dZ = cj
	bB = ar
	bC = hu
	bD = R
	d0 = dY
	goto Y
aJ:
	if uint32(be) <= uint32(as) {
		goto cH
	}
	gH = D >> 31 & D
	gI = 15
	if D <= 0 {
		cx = aR
		cy = gH
		cz = d
		cA = R
		cB = gI
		goto q
	}
	gJ = 2
	gK = as + gJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gK
	gL = 1
	gM = bx + gL
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if base.B2i32(uint32(ck) <= 127)&(int32(uint32(gB)>>(uint(int32(uint32(ck)>>(uint(gJ)%32)))%32))&gL) == 0 {
		goto cI
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN + 1
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(ck)
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dO == dN {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = ar
	gO = dO + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gO
	gP = gO
	gQ = gM
	dP = ar
cK:
	gR = D - 1
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(be) <= uint32(gS) {
		goto cL
	}
	cl = gR
	cm = gS
	gT = dN
	gU = gP
	by = gQ
	cn = bx + 2
	co = dP
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cl <= 0 {
		cx = gT
		cy = gH
		cz = d
		cA = co
		cB = gI
		goto q
	}
	gV = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + gV
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if base.B2i32(127 < uint32(cp))|base.B2i32(int32(uint32(gB)>>(uint(int32(uint32(cp)>>(uint(gV)%32)))%32))&1 == 0) != 0 {
		goto cN
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW + 1
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(cp)
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dR == dQ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	gX = dR + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	gY = gX
	gZ = cn
	dS = by
cP:
	g0 = 1
	g1 = cl - g0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g2) < uint32(be) {
		cl = g1
		cm = g2
		gT = dQ
		gU = gY
		by = gZ
		cn = cn + g0
		co = dS
		goto cM
	}
	aV = dQ
	aW = g1
	az = d
	bk = dS
	goto h
cH:
	aV = aR
	aW = D
	az = d
	bk = R
	goto h
Z:
	g3 = 0
	if base.B2i32(dH == g3)|base.B2i32(55295 < uint32(z)) == g3 {
		goto cQ
	}
	if ci&2|base.B2i32(z&63488 != 55296) != 0 {
		bA = h
		A = z
		dZ = s
		bB = k
		bC = l
		bD = i
		d0 = at
		goto Y
	}
	if z&1024 != 0 {
		hq = h
		hr = z
		hs = i
		goto aM
	}
	ar = k
	D = h
	as = at
	aR = z
	cj = s
	dM = 1
	bx = l
	R = i
	goto A
cI:
	h = D
	z = ck
	s = cj
	k = ar
	l = gM
	i = R
	at = gK
	goto Z
cJ:
	gP = 0
	gQ = ar
	dP = R
	goto cK
cL:
	aV = dN
	aW = gR
	az = d
	bk = dP
	goto h
cN:
	h = cl
	z = cp
	s = gU
	k = by
	l = cn
	i = co
	at = cm + 2
	goto Z
cO:
	gY = 0
	gZ = by
	dS = co
	goto cP
cQ:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(dH+int32(uint32(z)>>5)&2046))))
	cq = 0
	switch aN - 1 {
	case 0:
		goto cR
	case 1:
		goto cS
	case 2:
		goto cT
	case 3, 4, 5, 6, 9, 10:
		f = cq
		p = h
		n = cq
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	case 7:
		goto cU
	case 8:
		goto cV
	case 11:
		goto cW
	default:
	}
	if aN == 219 {
		goto cX
	}
	f = cq
	p = h
	n = cq
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cY:
	hm = base.I32_extend8_s(hk)
	if hm == 0 {
		f = bz
		p = h
		n = 2
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if 0 <= hm {
		goto cZ
	}
	le = base.B2i32(0 <= base.I32_extend8_s(cs))
	if 0 <= base.I32_extend8_s(cs) {
		goto c0
	}
	hn = bz
c1:
	if 0 <= base.I32_extend8_s(cs) {
		goto c2
	}
	ho = 3
c3:
	f = hn
	p = h
	n = ho
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
x:
	if ct == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = ct
	p = h
	n = 1
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cV:
	dX = B + (z&63+aS)*3
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+1)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	hl = cs<<8 | hk<<16
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+2)))
	bz = hl | ld
	if hl != 0 {
		goto cY
	}
	ct = bz
	goto x
cU:
	dW = 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(dW)%32)+aS<<(uint(dW)%32)))))
	if uint32(au) <= 255 {
		goto c4
	}
	if 0 <= base.I32_extend16_s(au) {
		goto c5
	}
	hh = au & 128
	if hh != 0 {
		goto c6
	}
	hi = au | 9371776
c7:
	if hh != 0 {
		goto c8
	}
	hj = 3
c9:
	f = hi
	p = h
	n = hj
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cT:
	dV = 2
	bg = *(*int32)(unsafe.Add(a, uint32(B+z&63<<(uint(dV)%32)+aS<<(uint(dV)%32))))
	if uint32(bg) <= 255 {
		ct = bg
		goto x
	}
	if uint32(bg) < 65536 {
		f = bg
		p = h
		n = dV
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if uint32(bg) < 16777216 {
		goto da
	}
	hg = 4
db:
	f = bg
	p = h
	n = hg
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cS:
	dU = B + (z&63+aS)*3
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	hd = lb<<8 | hc<<16
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+2)))
	he = hd | lc
	if hd == 0 {
		ct = he
		goto x
	}
	if hc != 0 {
		goto dc
	}
	hf = 2
dd:
	f = he
	p = h
	n = hf
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cX:
	ha = 1
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(ha)%32)+aS<<(uint(ha)%32)))))
	if uint32(hb) < 256 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = hb
	p = h
	n = 2
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	g4 = 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(g4)%32)+aS<<(uint(g4)%32)))))
	if uint32(bf) <= 255 {
		goto de
	}
	g7 = 2
	if d == g7 {
		goto df
	}
	if bd != 0 {
		goto dg
	}
	g8 = 4
dh:
	if bd != 0 {
		goto di
	}
	g9 = aQ<<24 | bw
dj:
	f = g9 | bf
	p = h
	n = g8
	v = s
	g = k
	w = l
	x = 2
	y = i
	goto a
cR:
	dT = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(dT)%32)+aS<<(uint(dT)%32)))))
	if uint32(cr) <= 255 {
		goto cy
	}
	f = cr
	p = h
	n = 2
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
de:
	if bf == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	if d < 2 {
		f = bf
		p = h
		n = 1
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if ap == 1 {
		goto dk
	}
	g5 = aq<<8 | ab<<16
	g6 = 3
dl:
	f = bf | g5
	p = h
	n = g6
	v = s
	g = k
	w = l
	x = 1
	y = i
	goto a
dk:
	g5 = ab << 8
	g6 = 2
	goto dl
df:
	f = bf
	p = h
	n = g7
	v = s
	g = k
	w = l
	x = 2
	y = i
	goto a
dg:
	g8 = 3
	goto dh
di:
	g9 = aQ << 16
	goto dj
dc:
	hf = 3
	goto dd
da:
	hg = 3
	goto db
c4:
	if au == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = au
	p = h
	n = dW
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c5:
	f = au | 9338880
	p = h
	n = 3
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c6:
	hi = au
	goto c7
c8:
	hj = 2
	goto c9
cZ:
	f = bz | -1904214016
	p = h
	n = 4
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c0:
	hn = bz | -1895792640
	goto c1
c2:
	ho = 4
	goto c3
aK:
	aV = aR
	aW = D
	az = d
	bk = R
	goto h
cE:
	bE = A & 15
	d5 = B + (bE|j<<4&1048560)*3
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+1)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	hP = cw<<8 | hO<<16
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	bF = hP | li
	if hP == 0 {
		o = bF
		q = bh
		t = j
		r = d
		u = bE
		goto b
	}
	hQ = base.I32_extend8_s(hO)
	if hQ == 0 {
		o = bF
		q = 2
		t = j
		r = d
		u = bE
		goto b
	}
	if 0 <= hQ {
		goto dm
	}
	lj = base.B2i32(0 <= base.I32_extend8_s(cw))
	if 0 <= base.I32_extend8_s(cw) {
		goto dn
	}
	hR = bF
do:
	if 0 <= base.I32_extend8_s(cw) {
		goto dp
	}
	hS = 3
dq:
	o = hR
	q = hS
	t = j
	r = d
	u = bE
	goto b
cD:
	cv = A & 15
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+cv<<1))))
	if uint32(aU) < 256 {
		o = aU
		q = bh
		t = j
		r = d
		u = cv
		goto b
	}
	if 0 <= base.I32_extend16_s(aU) {
		goto dr
	}
	hL = aU & 128
	if hL != 0 {
		goto ds
	}
	hM = aU | 9371776
dt:
	if hL != 0 {
		goto du
	}
	hN = 3
dv:
	o = hM
	q = hN
	t = j
	r = d
	u = cv
	goto b
cB:
	cu = A & 15
	bi = *(*int32)(unsafe.Add(a, uint32(B+j<<6&4194240+cu<<2)))
	if uint32(bi) < 256 {
		o = bi
		q = bh
		t = j
		r = d
		u = cu
		goto b
	}
	if uint32(bi) < 65536 {
		o = bi
		q = 2
		t = j
		r = d
		u = cu
		goto b
	}
	if uint32(bi) < 16777216 {
		goto dw
	}
	hK = 4
dx:
	o = bi
	q = hK
	t = j
	r = d
	u = cu
	goto b
cA:
	d3 = A & 15
	d4 = B + (d3|j<<4&1048560)*3
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+1)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	hH = lg<<8 | hG<<16
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+2)))
	hI = hH | lh
	if hH == 0 {
		o = hI
		q = bh
		t = j
		r = d
		u = d3
		goto b
	}
	if hG != 0 {
		goto dy
	}
	hJ = 2
dz:
	o = hI
	q = hJ
	t = j
	r = d
	u = d3
	goto b
cG:
	d2 = A & 15
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+d2<<1))))
	if uint32(hE) < 256 {
		goto dA
	}
	o = hE
	q = 2
	t = j
	r = d
	u = d2
	goto b
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	av = A & 15
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+av<<1))))
	if uint32(aT) <= 255 {
		goto dB
	}
	hD = 2
	if d == hD {
		goto dC
	}
	if bd != 0 {
		goto dD
	}
	o = aQ<<24 | bw | aT
	q = 4
	t = j
	r = 2
	u = av
	goto b
cz:
	hx = 1
	hy = A & 15
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+hy<<(uint(hx)%32)))))
	if uint32(hz) < 256 {
		goto dE
	}
	hA = 2
dF:
	o = hz
	q = hA
	t = j
	r = d
	u = hy
	goto b
dE:
	hA = hx
	goto dF
dB:
	if aT != 0 {
		goto dG
	}
	if int32(uint32(j)>>(uint(av)%32))&65536 == 0 {
		o = 0
		q = 0
		t = j
		r = d
		u = av
		goto b
	}
dG:
	if d < 2 {
		o = aT
		q = 1
		t = j
		r = d
		u = av
		goto b
	}
	if ap == 1 {
		goto dH
	}
	hB = aq<<8 | ab<<16
	hC = 3
dI:
	o = aT | hB
	q = hC
	t = j
	r = 1
	u = av
	goto b
dH:
	hB = ab << 8
	hC = 2
	goto dI
dC:
	o = aT
	q = hD
	t = j
	r = 2
	u = av
	goto b
dD:
	o = aQ<<16 | aT
	q = 3
	t = j
	r = 2
	u = av
	goto b
dA:
	hF = 0
	o = hF
	q = 0
	t = hF
	r = d
	u = d2
	goto b
dy:
	hJ = 3
	goto dz
dw:
	hK = 3
	goto dx
dr:
	o = aU | 9338880
	q = 3
	t = j
	r = d
	u = cv
	goto b
ds:
	hM = aU
	goto dt
du:
	hN = 2
	goto dv
dm:
	o = bF | -1904214016
	q = 4
	t = j
	r = d
	u = bE
	goto b
dn:
	hR = bF | -1895792640
	goto do
dp:
	hS = 4
	goto dq
cs:
	if v == 0 {
		goto dJ
	}
	switch n - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto dK
	default:
		bj = v
	}
y:
	if bj != 0 {
		goto dL
	}
	h6 = g
dM:
	if bj != 0 {
		goto dN
	}
	h7 = y
dO:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+12))
	in = h6
	io = p - n
	ip = ls
	iq = 0
	ir = bj
	is = w
	it = x
	iu = h7
	goto U
dJ:
	switch n - 1 {
	case 0:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto dP
	default:
		bj = 0
		goto y
	}
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hW + 1
	*(*uint8)(unsafe.Add(a, uint32(hW))) = uint8(f)
	lo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = lo
	goto y
ad:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hV + 1
	ln = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(ln)
	goto dQ
ae:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hU + 1
	lm = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(lm)
	goto ad
dP:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hT + 1
	ll = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(ll)
	goto ae
aa:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h3 + 1
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(f)
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h4))) = g
	h5 = h4 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h5
	bj = h5
	goto y
ab:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1 + 1
	lr = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(lr)
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h2))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2 + 4
	goto aa
ac:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hZ + 1
	lq = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hZ))) = uint8(lq)
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h0))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0 + 4
	goto ab
dK:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX + 1
	lp = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(lp)
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(hY))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY + 4
	goto ac
dL:
	h6 = w
	goto dM
dN:
	h7 = g
	goto dO
V:
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(f)
	goto cu
W:
	lu = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(lu)
	h9 = d7 + 1
	goto V
ct:
	lt = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(lt)
	d7 = e + 77
	goto W
w:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ib + 1
	lw = int32(uint32(d8) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(lw)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ea == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea + 4
	goto X
cv:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia + 1
	lv = int32(uint32(d8) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(lv)
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d9 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9 + 4
	goto w
cw:
	*(*int32)(unsafe.Add(a, uint32(eb))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb + 4
	goto cx
cm:
	aV = id
	aW = ac
	az = ie
	bk = ad
	goto h
cn:
	ig = S
	goto co
cp:
	ij = ii
	goto cq
aN:
	aA = 2
	goto e
aO:
	aA = 2
	goto e
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ik + 1
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(ab)
	if ap != 2 {
		goto af
	}
	if aW == 1 {
		goto dR
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il + 1
	*(*uint8)(unsafe.Add(a, uint32(il))) = uint8(aq)
af:
	im = 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ed == 0 {
		aA = im
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed + 4
	aA = im
	goto e
dR:
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(aq)
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(lH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto af
aQ:
	*(*uint8)(unsafe.Add(a, uint32(e)+77)) = uint8(aq)
	goto aR
dS:
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if er != 0 {
		goto dT
	}
dU:
	*(*uint8)(unsafe.Add(a, uint32(aa)+76)) = uint8(aD)
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+63)) = uint8(lX)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	lY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 0
	ai = lY
	goto c
bS:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iV + 1
	lV = int32(uint32(aD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iV))) = uint8(lV)
	if uint32(bR) < 2 {
		goto dS
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iW + 1
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(aD)
	iX = -2
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cJ == 0 {
		cK = iX
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a1
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ + 8
	cK = iX
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	lO = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	iT = Fn22713(m, aa, lO, cF, b+12, bu, b+8, lP+cI, b+4, cE, lQ, l1)
	a = m.M
	c = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < lR {
		ah = iT
		ai = eq
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iU = (eq-lU)>>1 + cH
	iY = iU
	iZ = iT
	i0 = eq
	i1 = iU
	i2 = lS - lT
	goto bT
bR:
	if bP&65535 == 0 {
		cE = aY
		cF = af
		cG = cD
		cH = aZ
		cI = a0
		goto o
	}
	a1 = aY
	aD = bP
	bQ = aZ
	bR = a0
	goto u
dV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = ae
	ai = bm
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = aX
	ai = E
	goto c
bP:
	if uint32(bu) <= uint32(E) {
		ah = aX
		ai = E
		goto c
	}
	if aC <= 0 {
		jN = aX
		jO = E
		goto L
	}
	ef = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	eg = bG + 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 127 < uint32(bH) {
		goto dW
	}
	if int32(uint32(gg)>>(uint(int32(uint32(bH)>>2))%32))&1 == 0 {
		goto dX
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw + 1
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(bH)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eh == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh + 4
	ix = eg
dZ:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bu) <= uint32(ei) {
		goto d0
	}
	bl = ei
	bI = ix
	bJ = bG + 2
	bK = aC
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bK < 2 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if 127 < uint32(bL) {
		goto d3
	}
	if int32(uint32(gg)>>(uint(int32(uint32(bL)>>2))%32))&1 == 0 {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iy + 1
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(bL)
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ej != 0 {
		goto d5
	}
	iz = bI
d6:
	iA = 1
	ek = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ek) < uint32(bu) {
		bl = ek
		bI = iz
		bJ = bJ + iA
		bK = bK - iA
		goto d1
	}
	ah = 0
	ai = ek
	goto c
d7:
	if gi&2 != 0 {
		goto d8
	}
	if ae&1024 != 0 {
		goto dV
	}
	aB = bM
	aX = ae
	E = bm
	ee = 1
	bG = bN
	aC = bO
	goto S
ag:
	iH = 1
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(k6+int32(uint32(cC)>>5)&2046))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(gf+cC&63<<(uint(iH)%32)+lL<<(uint(iH)%32)))))
	if iI != 0 {
		a1 = el
		aD = iI
		bQ = em
		bR = en
		goto u
	}
	cE = el
	cF = cC
	cG = iG
	cH = em
	cI = en
	goto o
ah:
	el = iD
	cC = iB
	iG = iC
	em = iE
	en = iF
	goto ag
d4:
	iB = bL
	iC = bl + 2
	iD = bI
	iE = bJ
	iF = bK - 1
	goto ah
ai:
	if uint32(ae) < 55296 {
		iB = ae
		iC = bm
		iD = bM
		iE = bN
		iF = bO
		goto ah
	}
	if ae&63488 == 55296 {
		goto d7
	}
	aY = bM
	af = ae
	cD = bm
	aZ = bN
	a0 = bO
	goto T
dW:
	ae = bH
	bM = aB
	bN = eg
	bO = aC
	bm = ef
	goto ai
dX:
	el = aB
	cC = bH
	iG = ef
	em = eg
	en = aC
	goto ag
dY:
	ix = aB
	goto dZ
d0:
	ah = 0
	ai = ei
	goto c
d3:
	ae = bL
	bM = bI
	bN = bJ
	bO = bK - 1
	bm = bl + 2
	goto ai
d2:
	jN = 0
	jO = bl
	goto L
d5:
	*(*int32)(unsafe.Add(a, uint32(ej))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej + 4
	iz = bJ
	goto d6
d8:
	aY = bM
	af = ae
	cD = bm
	aZ = bN
	a0 = bO
	goto T
dT:
	*(*int32)(unsafe.Add(a, uint32(er))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er + 4
	goto dU
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = cS
	mb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mc
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ez
	cR = ex
	cS = ey
	goto n
d9:
	ex = cN
	ey = bS
	ez = 12
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jc
	l5 = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	l6 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	jf = Fn22713(m, aP, l5, jd, b+12, dF, b+8, jb+cM, b+4, es, l6, l1)
	a = m.M
	c = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l7 {
		cR = ew
		cS = jf
		goto n
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jg = (ew-ma)>>1 + je
	jh = jg
	ji = ew
	jj = jf
	jk = jg
	jl = l8 - l9
	goto bO
bK:
	if uint32(dF) <= uint32(F) {
		cR = F
		cS = a2
		goto n
	}
	if cM <= 0 {
		ex = F
		ey = a2
		ez = 15
		goto t
	}
	cN = F + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	i4 = cL + 1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if bS&63488 != 55296 {
		goto ea
	}
	if bS&1024 != 0 {
		goto d9
	}
	F = cN
	et = 1
	a2 = bS
	cL = i4
	goto P
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = lZ
	i9 = cN
	bT = bS
	cP = i4
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(ev))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev + 4
	goto bN
aj:
	if uint32(eG) < 65536 {
		goto eb
	}
	bU = 2
ec:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU != 0 {
		goto ed
	}
	eQ = H
ee:
	mh = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	jI = Fn22713(m, aO, mh, eG, b+12, bs, b+8, mi, b+4, eQ, mj, l1)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jJ = eQ + bU + (bV-cT)>>1
	mk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < mk {
		goto ef
	}
	jK = (bs - bV) >> 1
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jL = ml - mm
	if jK < jL {
		goto eg
	}
	jM = jL
eh:
	ag = bV
	eA = 0
	H = jJ
	a3 = jI
	aE = cT
	eB = jM
	goto N
bI:
	if eB <= 0 {
		goto ei
	}
	if kT != 0 {
		goto ej
	}
	jo = 3072
ek:
	jp = eB + 1
el:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eC + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if uint32(I) <= 127 {
		goto em
	}
en:
	eD = 1
	jq = 126
	md = int32(*(*uint16)(unsafe.Add(a, uint32(f0+int32(uint32(I)>>9)&jq))))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(f0+int32(uint32(I)>>3)&jq+md<<(uint(eD)%32)))))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(kS+I&15<<(uint(eD)%32)+me<<(uint(eD)%32)))))
	if uint32(jo) <= uint32(jr) {
		js = jr
		goto ak
	}
	eE = eC + 2
	if I&63488 != 55296 {
		eG = I
		cT = eE
		goto aj
	}
	if I&1024 == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aF = ag
	aG = H
	a4 = I
	V = eE
	goto f
ei:
	aF = ag
	aG = H
	a4 = a3
	V = ag
	goto f
ej:
	jo = 2048
	goto ek
ep:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = ag
	aG = H
	a4 = 0
	V = mf
	goto f
ak:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt + eF
	*(*uint8)(unsafe.Add(a, uint32(jt))) = uint8(js)
	ju = jp - eF
	if eF < ju {
		jp = ju
		goto el
	}
	goto ep
em:
	if int32(uint32(kU)>>(uint(int32(uint32(I)>>2))%32))&1 != 0 {
		js = I
		goto ak
	}
	goto en
eo:
	eA = 1
	a3 = I
	aE = eE
	goto N
eq:
	jw = aE + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jw
	eG = a3<<10 + jv - 56613888
	cT = jw
	goto aj
bJ:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if jv&64512 == 56320 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aF = ag
	aG = H
	a4 = a3
	V = aE
	goto f
eb:
	bU = 1
	goto ec
ed:
	eH = (cT - ag) >> 1
	eI = eH - bU
	if eI <= 0 {
		eO = cU
		eP = H
		goto al
	}
	eJ = eI & 7
	if eJ != 0 {
		goto er
	}
	jC = eI
	eM = cU
	eN = H
es:
	if 4294967288 < uint32(bU-eH) {
		eO = eM
		eP = eN
		goto al
	}
	T = eM
	jD = jC + 8
	U = eN
et:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(T+28))) = U + 7
	*(*int32)(unsafe.Add(a, uint32(T+24))) = U + 6
	*(*int32)(unsafe.Add(a, uint32(T+20))) = U + 5
	jE = 4
	*(*int32)(unsafe.Add(a, uint32(T+16))) = U + jE
	*(*int32)(unsafe.Add(a, uint32(T+12))) = U + 3
	cV = 8
	*(*int32)(unsafe.Add(a, uint32(T+cV))) = U + 2
	*(*int32)(unsafe.Add(a, uint32(T+jE))) = U + 1
	jF = T + 32
	jG = U + cV
	jH = jD - cV
	if cV < jH {
		T = jF
		jD = jH
		U = jG
		goto et
	}
	eO = jF
	eP = jG
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eQ = eP
	goto ee
er:
	eK = cU
	jx = eJ
	eL = H
eu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	jy = eK + 4
	jz = 1
	jA = eL + jz
	jB = jx - jz
	if jB != 0 {
		eK = jy
		jx = jB
		eL = jA
		goto eu
	}
	jC = eH - bU - eJ
	eM = jy
	eN = jA
	goto es
ef:
	aF = bV
	aG = jJ
	a4 = jI
	V = bV
	goto f
eg:
	jM = jK
	goto eh
bB:
	bX = bW
	goto m
bC:
	bX = bW
	goto m
bD:
	jS = -1
	goto bE
bF:
	jU = cX
	eT = bW
	eU = aG
ev:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	eV = eT + 4
	jV = 1
	jW = eU + jV
	jX = jU - jV
	if jX != 0 {
		jU = jX
		eT = eV
		eU = jW
		goto ev
	}
	jY = eV
	jZ = eV
	j0 = jW
	j1 = jT - cX
	goto bG
}
func Fn25149(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fi, c, d, fj, q, fk, r, fl, j, fm, fn, fo, fp, k, fq, fr int32
	var fs, ft, aQ, fu, fv, fw, fx, aR, fy, aS, fz, u, fA, G, fB, v int32
	var fC, aT, fD, H, fE, w, fF, x, fG, y, fH, g, fI, z, fJ, A int32
	var fK, fL, fM, fN, fO, cx, fP, cy, cz, fQ, fR, fS, fT, fU, fV, B int32
	var cA, aU, fW, cB, ac, fX, cC, aV, fY, cD, ad, aW, cE, fZ, aX, cF int32
	var cG, cH, aY, ae, cI, f0, cJ, cK, af, ag, cL, cM, f1, ah, I, f2 int32
	var J, f3, aZ, f4, a0, f5, f6, cN, f7, a1, cO, f8, cP, f9, cQ, cR int32
	var cS, ga, a2, gb, cT, K, gc, gd, ge, a3, cU, cV, gf, cW, gg, gh int32
	var gi, gj, gk, cX, gl, a4, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, cY, gz, cZ, c0, gA, gB, gC, gD, gE, gF, C, c1, a5, gG int32
	var c2, ai, gH, c3, a6, gI, c4, aj, a7, c5, gJ, a8, c6, c7, c8, a9 int32
	var ak, c9, gK, da, db, al, am, dc, dd, gL, an, L, gM, N, gN, ba int32
	var gO, bb, gP, gQ, de, gR, bc, df, gS, dg, gT, dh, di, gU, dj, bd int32
	var gV, gW, O, gX, gY, gZ, be, dk, dl, g0, dm, g1, g2, g3, g4, g5 int32
	var dn, g6, bf, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, do int32
	var bg, hj, hk, dp, dq, hl, hm, hn, ho, hp, hq, dr, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, ds, D, hC, hD, dt, du, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, P, e, hP, hQ, dv, hR, hS, l int32
	var dw, bh, hT, hU, hV, bi, hW, hX, bj, hY, dx, ao, bk, bl, hZ, ap int32
	var dy, h0, bm, aq, bn, dz, dA, dB, ar, h1, dC, h2, as, dD, at, h3 int32
	var bo, bp, dE, bq, Q, dF, br, h4, dG, dH, h5, bs, bt, dI, au, h6 int32
	var h7, h8, dJ, h9, ia, ib, ic, id, dK, ie, bu, ig, ih, dL, h, ii int32
	var ij, av, ik, il, dM, im, in, io, ip, iq, R, ir, is, dN, dO, dP int32
	var aw, it, dQ, iu, iv, iw, ix, iy, iz, iA, iB, bv, iC, iD, iE, iF int32
	var iG, bw, iH, iI, iJ, iK, iL, iM, iN, iO, iP, dR, bx, iQ, iR, iS int32
	var ax, S, iT, iU, dS, iV, iW, dT, T, iX, iY, dU, i, iZ, i0, i1 int32
	var i2, i3, dV, i4, i5, i6, i7, i8, i9, ja, dW, dX, jb, by, jc, dY int32
	var jd, je, jf, f, jg, jh, dZ, ji, jj, n, jk, jl, bz, jm, d0, ay int32
	var bA, bB, jn, az, d1, jo, bC, aA, bD, d2, d3, d4, aB, jp, d5, jq int32
	var jr, aC, d6, aD, js, bE, bF, d7, bG, U, d8, bH, jt, d9, ea, ju int32
	var bI, bJ, eb, aE, jv, jw, E, bK, jx, jy, jz, jA, jB, jC, ec, bL int32
	var ed, jD, bM, V, aF, ee, jE, ef, eg, jF, jG, jH, jI, W, aG, eh int32
	var bN, bO, jJ, ei, jK, ej, jL, bP, jM, jN, jO, jP, jQ, jR, ek, el int32
	var em, jS, aH, aI, bQ, en, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, eo, p, j5, j6, j7, j8, ep, j9, eq, ka, er, es, kb, kc int32
	var kd, ke, kf, kg, kh, et, ki, kj, kk, kl, km, kn, eu, ev, ko, kp int32
	var kq, kr, ks, kt, aJ, ku, aK, X, ew, aL, kv, bR, bS, ex, bT, Y int32
	var ey, bU, kw, ez, eA, kx, bV, bW, eB, aM, ky, kz, bX, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, eC, kO, eD, kP, eE int32
	var eF, kQ, eG, kR, kS, Z, bY, kT, kU, kV, bZ, eH, kW, eI, kX, kY int32
	var aa, b0, kZ, k0, k1, b1, eJ, k2, eK, k3, eL, eM, k4, eN, k5, k6 int32
	var k7, eO, o, k8, k9, eP, la, F, b2, eQ, b3, b4, b5, aN, eR, b6 int32
	var b7, b8, eS, b9, ca, cb, aO, eT, cc, cd, eU, eV, lb, s, lc, ld int32
	var eW, ce, le, eX, lf, lg, lh, li, lj, lk, cf, ll, lm, cg, ln, lo int32
	var lp, lq, lr, t, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var eY, lE, eZ, lF, lG, lH, lI, lJ, ch, lK, lL, ab, lM, e0, lN, lO int32
	var e1, e2, e3, lP, ci, e4, cj, e5, e6, e7, lQ, ck, e8, aP, lR, lS int32
	var cl, lT, lU, lV, lW, lX, e9, lY, lZ, cm, l1, l2, l3, l4, l5, l6 int32
	var l7, l8, fa, fb, l9, cn, fc, co, fd, fe, ff, ma, cp, cq, mb, mc int32
	var md, me, mf, mg, mh, mi, cr, cs, ct, mj, mk, ml, mm, mn, mo, cu int32
	var cv, cw, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, mI, mJ, mK int32
	var mL, mM, fg, fh, mN, mO, mP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fn, fr, fv, f5, gn, gt, gP, g8, hd, hs, hu, hW, h2, im, iI, iN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iQ, i0, je, jk, jq, jF, jN, jU, jW, kB, kF, kH, kJ, lw, lC, lI
	_, _, _, _, _, _ = lK, lU, me, mj, ml, mn
	fi = m.G0
	c = fi - 480
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn22776(m, 14426, 14265, 0, l0)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn22776(m, 15184, 14311, 0, l0)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn22776(m, 14426, 14265, 0, l0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if j != 0 {
		goto Y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fp {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
n:
	m.StepsLeft = b - 1
	k = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if k != 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ft {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
o:
	m.StepsLeft = b - 1
	aQ = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if aQ != 0 {
		goto aa
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fx {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
p:
	*(*int32)(unsafe.Add(a, _consts[16])) = aQ
	m.StepsLeft = b - 1
	aR = Fn23176(m, 0, 8829239, l0)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn23163(m, aR, 8519535, 0, l0)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn23163(m, aS, 8394401, 0, l0)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn23176(m, 0, 8832666, l0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn23163(m, G, 8503895, 0, l0)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn23163(m, G, 8393479, 0, l0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn23163(m, aT, 8605520, 0, l0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn23163(m, H, 8564221, 0, l0)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn23163(m, H, 8605414, 0, l0)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn23163(m, H, 8579886, 0, l0)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn23163(m, G, 8447500, 0, l0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn23163(m, g, 8990166, 0, l0)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23163(m, g, 8664183, 0, l0)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22872(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = 16727
	*(*int32)(unsafe.Add(a, _consts[18])) = 16380
	fL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fL {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 14264
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 14264
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fM {
		goto b
	}
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto ac
	}
	fN = *(*int32)(unsafe.Add(a, uint32(w)+104))
	fO = *(*int32)(unsafe.Add(a, uint32(w)+108))
	cx = base.B2i32(fN < fO-1)
ad:
	if cx != 0 {
		goto ae
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gw {
		goto b
	}
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto ag
	}
	gx = *(*int32)(unsafe.Add(a, uint32(x)+104))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+108))
	cY = base.B2i32(gx < gy-1)
ah:
	if cY != 0 {
		goto ai
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hg {
		goto b
	}
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto ak
	}
	hh = *(*int32)(unsafe.Add(a, uint32(y)+104))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+108))
	do = base.B2i32(hh < hi-1)
al:
	if do != 0 {
		goto am
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hz {
		goto b
	}
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto ao
	}
	hA = *(*int32)(unsafe.Add(a, uint32(z)+104))
	hB = *(*int32)(unsafe.Add(a, uint32(z)+108))
	ds = base.B2i32(hA < hB-1)
ap:
	if ds != 0 {
		goto aq
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hM {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, _consts[16]))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if 0 < hO {
		goto ar
	}
as:
	bu = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto au
	}
	ig = *(*int32)(unsafe.Add(a, uint32(A)+104))
	ih = *(*int32)(unsafe.Add(a, uint32(A)+108))
	dL = base.B2i32(ig < ih-1)
av:
	if dL == 0 {
		S = bu
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn23151(m, A, bu, l0)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ij {
		S = h
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if av != 0 {
		goto aw
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < io {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
q:
	m.StepsLeft = b - 1
	Fn23378(m, k, av, l0)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < iq {
		S = h
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn22786(m, d, av)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if R != 0 {
		goto ax
	}
ay:
	iS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = iS
h:
	if ax <= 0 {
		bu = h
		goto at
	}
	S = h
e:
	m.StepsLeft = b - 1
	Fn23138(m, S)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < iU {
		goto f
	}
	dS = c + 414
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto aA
	}
	iV = *(*int32)(unsafe.Add(a, uint32(u)+104))
	iW = *(*int32)(unsafe.Add(a, uint32(u)+108))
	dT = base.B2i32(iV < iW-1)
aB:
	if dT != 0 {
		goto aC
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j2 {
		goto f
	}
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto aE
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+104))
	j4 = *(*int32)(unsafe.Add(a, uint32(v)+108))
	eo = base.B2i32(j3 < j4-1)
aF:
	if eo == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn23151(m, v, 0, l0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j6 {
		goto i
	}
	if p == 0 {
		goto aG
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	j8 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(j7)>>28))+uint32(_consts[19]))))
	ep = j8
aH:
	if ep != 8 {
		goto i
	}
	if p == 0 {
		goto aI
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	eq = j9
aJ:
	if eq != 3 {
		goto i
	}
	ka = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(ka)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	er = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = er
	m.StepsLeft = b - 1
	es = Fn23153(m, p, er, c+336, l0)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = es
	kc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kc <= 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
aL:
	kh = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(kh)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 0
	m.StepsLeft = b - 1
	et = Fn23153(m, p, 1, c+272, l0)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = et
	kj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kj <= 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+336)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
aN:
	eu = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	m.StepsLeft = b - 1
	ev = Fn23153(m, p, eu, c+208, l0)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ev
	kp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kp <= 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+272)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
aP:
	m.StepsLeft = b - 1
	aJ = Fn22786(m, d, c+408)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if aJ != 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	kF = Fn23021(m, c+272)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kH = Fn23021(m, c+336)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kJ = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn23138(m, p)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kM <= 0 {
		goto aD
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 57602378
	kN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(kN)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	mN = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mN
	eC = c + 408
	m.StepsLeft = b - 1
	Fn23060(m, eC, c+32)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eD = Fn22786(m, d, eC)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if eD != 0 {
		goto aS
	}
aT:
	eE = 2
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = eE
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 57602386
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25677816
	mO = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mO
	eF = c + 336
	m.StepsLeft = b - 1
	Fn23060(m, eF, c+24)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eG = Fn22786(m, d, eF)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if eG != 0 {
		goto aU
	}
aV:
	kS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 0 < kS {
		goto aW
	}
aX:
	kY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < kY {
		goto aY
	}
aZ:
	eL = 2
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 57602392
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 25677816
	mP = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mP
	eM = c + 272
	m.StepsLeft = b - 1
	Fn23060(m, eM, c+16)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eN = Fn22786(m, d, eM)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if eN != 0 {
		goto a0
	}
a1:
	if g == 0 {
		goto a2
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	eO = base.B2i32(k6 < k7-1)
a3:
	if eO != 0 {
		goto r
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = -1
	e2 = c + 208
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	lP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = e3 * 12
	e4 = e3
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = e4 + 1
	if lP <= cj {
		ck = 0
		goto a6
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	e6 = 12
	e7 = ci + e6
	lQ = *(*int32)(unsafe.Add(a, uint32(e5+ci+e6)))
	if lQ < 0 {
		ci = e7
		e4 = cj
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = cj
	ck = e7 + e5
a6:
	if ck != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	*(*int32)(unsafe.Add(a, _consts[21])) = q
	*(*int32)(unsafe.Add(a, _consts[22])) = r
	cq = 0
	cr = cq
	cs = cq
	ct = cq
s:
	m.StepsLeft = b - 1
	mj = Fn23021(m, c+272)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn23021(m, c+336)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mn = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	cu = ct
	cv = cr
	cw = cs
a9:
	if A != 0 {
		goto ba
	}
bb:
	if z != 0 {
		goto bc
	}
bd:
	if g != 0 {
		goto be
	}
bf:
	if y != 0 {
		goto bg
	}
bh:
	if x != 0 {
		goto bi
	}
bj:
	if w != 0 {
		goto bk
	}
bl:
	if H != 0 {
		goto bm
	}
bn:
	if aT != 0 {
		goto bo
	}
bp:
	if v != 0 {
		goto bq
	}
br:
	if G != 0 {
		goto bs
	}
bt:
	if u != 0 {
		goto bu
	}
bv:
	if aS != 0 {
		goto bw
	}
bx:
	if aR != 0 {
		goto by
	}
bz:
	if k != 0 {
		goto bA
	}
bB:
	if j != 0 {
		goto bC
	}
bD:
	if cu != 0 {
		goto bE
	}
bF:
	if cw != 0 {
		goto bG
	}
bH:
	if cv != 0 {
		goto bI
	}
t:
	m.G0 = c + 480
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	fn = Fn23371(m, j, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto n
Z:
	m.StepsLeft = b - 1
	fr = Fn23371(m, k, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto o
aa:
	m.StepsLeft = b - 1
	fv = Fn23371(m, aQ, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto p
j:
	cr = d
	cs = q
	ct = r
	goto s
b:
	cu = r
	cv = d
	cw = q
	goto a9
ac:
	cx = 0
	goto ad
ae:
	fP = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(fP)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cy
	m.StepsLeft = b - 1
	cz = Fn23148(m, w, c+336, cy, l0)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cz
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fR <= 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
bK:
	B = c + 408
	cA = 126
	aU = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+416))
	cB = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	if cB < aU {
		goto bL
	}
	ac = cB >> 5
bM:
	fX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if cC&2 != 0 {
		goto bN
	}
	aV = fX
bO:
	fY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = base.I32_extend16_s(cC)
	if cD < 0 {
		goto bP
	}
	ad = cD >> 5
bQ:
	if aU < ad {
		goto bR
	}
	aW = ad
bS:
	cE = 0
	fZ = m.G0
	aX = fZ - 16
	m.G0 = aX
	*(*uint16)(unsafe.Add(a, uint32(aX)+14)) = uint16(cA)
	cF = ad - aW
	if ac < cF {
		goto bT
	}
	cG = cF
bU:
	cH = 0
	if cH <= ac {
		goto bV
	}
	aY = cH
bW:
	if aY <= 0 {
		af = cE
		goto u
	}
	ae = aV + aW<<1
	cI = aY << 1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cA == f0 {
		goto bY
	}
	cJ = 2
	cK = cI - cJ
	if cK != 0 {
		ae = ae + cJ
		cI = cK
		goto bX
	}
	af = cE
u:
	m.G0 = aX + 16
	if af != 0 {
		goto bZ
	}
	ag = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c + 336
	cL = c + 404
	cM = 6
	f1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if ah < 0 {
		goto b1
	}
	I = ah >> 5
b2:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f2 <= 0 {
		goto b3
	}
v:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f6
	if 0 < ag {
		goto b4
	}
	m.StepsLeft = b - 1
	a4 = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if a4 != 0 {
		goto b5
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
w:
	gr = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn23378(m, gr, a4, l0)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	gt = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gv <= 0 {
		goto ab
	}
	goto b
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cz
	fS = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, fS)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = fU
	goto bK
bL:
	ac = fW
	goto bM
bN:
	aV = c + 414
	goto bO
bP:
	ad = fY
	goto bQ
bR:
	aW = aU
	goto bS
bT:
	cG = ac
	goto bU
bV:
	aY = cG
	goto bW
bY:
	af = ae
	goto u
bZ:
	ag = (af - aV) >> 1
	goto b0
b1:
	I = f1
	goto b2
b3:
	if ah&1|0 == 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto v
b8:
	if base.B2i32(cM < I)|base.B2i32(I <= 0) != 0 {
		a0 = J
		goto x
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ah&2 != 0 {
		goto b9
	}
	aZ = f3
ca:
	if aZ == J {
		a0 = J
		goto x
	}
	m.StepsLeft = b - 1
	Fn23280(m, J, aZ, I)
	a = m.M
	b = m.StepsLeft
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	a0 = f4
x:
	m.StepsLeft = b - 1
	f5 = Fn23284(m, a0, cM, I, l0)
	a = m.M
	b = m.StepsLeft
	goto v
b6:
	J = *(*int32)(unsafe.Add(a, uint32(cL)))
	if J|0 != 0 {
		goto b8
	}
	goto b7
b9:
	aZ = c + 414
	goto ca
b4:
	cN = ag + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	if a1 < 0 {
		goto cb
	}
	cO = a1 >> 5
cc:
	if uint32(cN) < uint32(cO) {
		goto cd
	}
	cQ = 65535
ce:
	cR = c + 336 + ag<<1
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(cR))) = uint16(cS)
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS < ga {
		goto k
	}
	a2 = cR - 2
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cT = gb
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cQ&65535) < uint32(cT&65535) {
		goto k
	}
	m.StepsLeft = b - 1
	K = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if K != 0 {
		goto cg
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gh {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
y:
	gi = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn23378(m, gi, K, l0)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cX = gk + 1
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(cX)
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gl <= 0 {
		cT = cX
		goto cf
	}
	goto k
cb:
	cO = f7
	goto cc
cd:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if a1&2 != 0 {
		goto ch
	}
	cP = f8
ci:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(cN<<1+cP))))
	cQ = f9
	goto ce
ch:
	cP = c + 414
	goto ci
cg:
	gd = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(gd)
	*(*int32)(unsafe.Add(a, uint32(K))) = 25677816
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c)+336)))
	if ge == 0 {
		goto cj
	}
	a3 = c + 338
	cU = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU + 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if gf != 0 {
		a3 = a3 + 2
		cU = cV
		goto ck
	}
	cW = cV
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cW
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c + 336
	mL = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = mL
	m.StepsLeft = b - 1
	Fn23060(m, K, c+120)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto y
cj:
	cW = 0
	goto cl
b5:
	m.StepsLeft = b - 1
	gn = Fn23015(m, a4, c+408)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto w
ag:
	cY = 0
	goto ah
ai:
	gz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(gz)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = cZ
	m.StepsLeft = b - 1
	c0 = Fn23148(m, x, c+336, cZ, l0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c0
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gB <= 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
cn:
	C = c + 408
	c1 = 126
	a5 = 0
	gG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	if c2 < a5 {
		goto co
	}
	ai = c2 >> 5
cp:
	gH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if c3&2 != 0 {
		goto cq
	}
	a6 = gH
cr:
	gI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c4 = base.I32_extend16_s(c3)
	if c4 < 0 {
		goto cs
	}
	aj = c4 >> 5
ct:
	if a5 < aj {
		goto cu
	}
	a7 = aj
cv:
	c5 = 0
	gJ = m.G0
	a8 = gJ - 16
	m.G0 = a8
	*(*uint16)(unsafe.Add(a, uint32(a8)+14)) = uint16(c1)
	c6 = aj - a7
	if ai < c6 {
		goto cw
	}
	c7 = c6
cx:
	c8 = 0
	if c8 <= ai {
		goto cy
	}
	a9 = c8
cz:
	if a9 <= 0 {
		al = c5
		goto z
	}
	ak = a6 + a7<<1
	c9 = a9 << 1
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if c1 == gK {
		goto cB
	}
	da = 2
	db = c9 - da
	if db != 0 {
		ak = ak + da
		c9 = db
		goto cA
	}
	al = c5
z:
	m.G0 = a8 + 16
	if al != 0 {
		goto cC
	}
	am = -1
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = c + 336
	dc = c + 400
	dd = 6
	gL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if an < 0 {
		goto cE
	}
	L = an >> 5
cF:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gM <= 0 {
		goto cG
	}
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = gQ
	if 0 < am {
		goto cH
	}
	m.StepsLeft = b - 1
	bf = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if bf != 0 {
		goto cI
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ha {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
B:
	hb = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn23378(m, hb, bf, l0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	hd = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hf <= 0 {
		goto af
	}
	goto b
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c0
	gC = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, gC)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = gE
	goto cn
co:
	ai = gG
	goto cp
cq:
	a6 = c + 414
	goto cr
cs:
	aj = gI
	goto ct
cu:
	a7 = a5
	goto cv
cw:
	c7 = ai
	goto cx
cy:
	a9 = c7
	goto cz
cB:
	al = ak
	goto z
cC:
	am = (al - a6) >> 1
	goto cD
cE:
	L = gL
	goto cF
cG:
	if an&1|0 == 0 {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto A
cL:
	if base.B2i32(dd < L)|base.B2i32(L <= 0) != 0 {
		bb = N
		goto C
	}
	gN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if an&2 != 0 {
		goto cM
	}
	ba = gN
cN:
	if ba == N {
		bb = N
		goto C
	}
	m.StepsLeft = b - 1
	Fn23280(m, N, ba, L)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(dc)))
	bb = gO
C:
	m.StepsLeft = b - 1
	gP = Fn23284(m, bb, dd, L, l0)
	a = m.M
	b = m.StepsLeft
	goto A
cJ:
	N = *(*int32)(unsafe.Add(a, uint32(dc)))
	if N|0 != 0 {
		goto cL
	}
	goto cK
cM:
	ba = c + 414
	goto cN
cH:
	de = am + 1
	gR = *(*int32)(unsafe.Add(a, uint32(c)+416))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	if bc < 0 {
		goto cO
	}
	df = bc >> 5
cP:
	if uint32(de) < uint32(df) {
		goto cQ
	}
	dh = 65535
cR:
	di = c + 336 + am<<1
	gU = 0
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(gU)
	dj = dh & 65535
	bd = di - 2
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if uint32(dj) < uint32(gV) {
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < gW {
		goto g
	}
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	O = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if O != 0 {
		goto cT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < g2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
D:
	g3 = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn23378(m, g3, O, l0)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	dn = g5 + 1
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(dn)
	if uint32(dj) < uint32(dn&65535) {
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g6 <= 0 {
		goto cS
	}
	goto g
cO:
	df = gR
	goto cP
cQ:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if bc&2 != 0 {
		goto cU
	}
	dg = gS
cV:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1+dg))))
	dh = gT
	goto cR
cU:
	dg = c + 414
	goto cV
cT:
	gY = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(gY)
	*(*int32)(unsafe.Add(a, uint32(O))) = 25677816
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+336)))
	if gZ == 0 {
		goto cW
	}
	be = c + 338
	dk = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = dk + 1
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if g0 != 0 {
		be = be + 2
		dk = dl
		goto cX
	}
	dm = dl
cY:
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c + 336
	mM = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = mM
	m.StepsLeft = b - 1
	Fn23060(m, O, c+96)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto D
cW:
	dm = 0
	goto cY
cI:
	m.StepsLeft = b - 1
	g8 = Fn23015(m, bf, c+408)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto B
ak:
	do = 0
	goto al
am:
	m.StepsLeft = b - 1
	bg = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if bg != 0 {
		goto cZ
	}
c0:
	hw = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn23378(m, hw, bg, l0)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hy <= 0 {
		goto aj
	}
	goto b
cZ:
	hk = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = dp
	m.StepsLeft = b - 1
	dq = Fn23148(m, y, c+336, dp, l0)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dq
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hm <= 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
c2:
	dr = c + 408
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hs = Fn23017(m, bg, dr, hr)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hu = Fn23021(m, dr)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = dq
	hn = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, hn)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hp
	goto c2
ao:
	ds = 0
	goto ap
aq:
	m.StepsLeft = b - 1
	D = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if D == 0 {
		goto E
	}
	hD = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25677816
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = dt
	m.StepsLeft = b - 1
	du = Fn23148(m, z, c+408, dt, l0)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = du
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hF <= 0 {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn23004(m, D)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn23378(m, j, D, l0)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hL <= 0 {
		goto an
	}
	goto b
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = du
	hG = *(*int32)(unsafe.Add(a, uint32(c)+408))
	m.StepsLeft = b - 1
	Fn23014(m, D, 1, c+336, hG)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hI
	goto E
ar:
	P = 0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = Fn21882(m, 92)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if e == 0 {
		goto c5
	}
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = fg
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dv)
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(hR)
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = fg
	*(*int32)(unsafe.Add(a, uint32(e))) = 57602408
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25677816
	hS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hS <= dv {
		goto c6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	m.StepsLeft = b - 1
	m.T0[ic].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto b
c7:
	dK = 0
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dK < ie {
		S = dK
		goto e
	}
	goto as
c5:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hQ {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto b
c6:
	l = e + 8
	dw = *(*int32)(unsafe.Add(a, _consts[16]))
	bh = 0
	if P < bh {
		bi = bh
		goto F
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if hT <= P {
		bi = bh
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(hU+P<<2)))
	bi = hV
F:
	m.StepsLeft = b - 1
	hW = Fn23027(m, l, bi)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bj = 0
	hY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	if dx < bj {
		goto c8
	}
	ao = dx >> 5
c9:
	bk = 4
	bl = e + bk
	hZ = m.G0
	ap = hZ - 16
	m.G0 = ap
	dy = 0
	if base.B2i32(bl == dy)|0 == dy {
		goto da
	}
db:
	m.G0 = ap + 16
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 1
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = as
	dD = c + 408
	at = *(*int32)(unsafe.Add(a, uint32(dD)))
	h3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bo < as {
		goto dc
	}
	bp = bo >> 5
dd:
	if base.B2i32(bp <= at)|base.B2i32(uint32(bp) <= uint32(at)) != 0 {
		au = as
		goto G
	}
	dE = 1
	bq = at << (uint(dE) % 32)
	Q = at + dE
	dF = bo
	br = as
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if dF&2 != 0 {
		goto df
	}
	dG = h4
dg:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG+bq))))
	if 9 < uint32((dH-48)&65535) {
		au = br
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = Q
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bs < 0 {
		goto dh
	}
	bt = bs >> 5
di:
	dI = br*10 + dH - 48
	if base.B2i32(Q < bt)&base.B2i32(uint32(Q) < uint32(bt)) != 0 {
		bq = bq + 2
		Q = Q + 1
		dF = bs
		br = dI
		goto de
	}
	au = dI
G:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if 0 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = -1
dk:
	m.StepsLeft = b - 1
	Fn22788(m, d, l, e, l0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	dJ = P + 1
	h9 = *(*int32)(unsafe.Add(a, _consts[16]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if ia <= dJ {
		goto c7
	}
	P = dJ
	goto c4
c8:
	ao = hY
	goto c9
da:
	h0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if bm < 0 {
		goto dl
	}
	aq = bm >> 5
dm:
	if bj < aq {
		goto dn
	}
	bn = aq
do:
	dz = aq - bn
	if ao < dz {
		goto dp
	}
	dA = dz
dq:
	dB = 0
	if dB <= ao {
		goto dr
	}
	ar = dB
ds:
	if ar <= bk {
		goto dt
	}
du:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	m.StepsLeft = b - 1
	h2 = Fn23285(m, bl, bk, ar, ap+12)
	a = m.M
	b = m.StepsLeft
	goto db
dl:
	aq = h0
	goto dm
dn:
	bn = bj
	goto do
dp:
	dA = ao
	goto dq
dr:
	ar = dA
	goto ds
dt:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bm&2 != 0 {
		goto dv
	}
	dC = h1
dw:
	m.StepsLeft = b - 1
	Fn22807(m, bn<<1+dC, bl, ar)
	a = m.M
	b = m.StepsLeft
	goto du
dv:
	dC = e + 14
	goto dw
dc:
	bp = h3
	goto dd
df:
	dG = e + 14
	goto dg
dh:
	bt = h5
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = au
	m.StepsLeft = b - 1
	Fn22790(m, q, au, e, l0)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 4
	goto dk
au:
	dL = 0
	goto av
aw:
	if h == 0 {
		goto dx
	}
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	dM = il
dy:
	m.StepsLeft = b - 1
	im = Fn23013(m, av, dM, -1)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto q
dx:
	dM = 0
	goto dy
ax:
	if h == 0 {
		goto dz
	}
	is = *(*int32)(unsafe.Add(a, uint32(h)+108))
	dN = is
dA:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(dN <= dO)|base.B2i32(dO < dP) != 0 {
		ax = dP
		goto h
	}
	aw = 1
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(it)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 0
	m.StepsLeft = b - 1
	dQ = Fn23153(m, h, aw-1, c+336, l0)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dQ
	iv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iv <= 0 {
		goto dC
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
dD:
	iA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iA <= 0 {
		goto dE
	}
dF:
	m.StepsLeft = b - 1
	iN = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if h == 0 {
		goto dG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(h)+108))
	dR = iP
dH:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dR <= aw {
		ax = bx
		goto h
	}
	if bx <= 0 {
		aw = aw + 1
		goto dB
	}
	ax = bx
	goto h
dz:
	dN = 0
	goto dA
dI:
	m.StepsLeft = b - 1
	iQ = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto ay
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = dQ
	iw = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, iw)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iy
	goto dD
H:
	goto dI
dE:
	iB = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if iB == 0 {
		goto dJ
	}
dK:
	m.StepsLeft = b - 1
	bw = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if bw != 0 {
		goto dL
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < iK {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
I:
	iL = *(*int32)(unsafe.Add(a, uint32(R)+84))
	m.StepsLeft = b - 1
	Fn23378(m, iL, bw, l0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto dF
dJ:
	m.StepsLeft = b - 1
	bv = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if bv == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	iE = Fn23371(m, bv, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+84)) = iE
	iG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < iG {
		goto H
	}
	goto dK
dM:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if iD <= 0 {
		goto dN
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(R)+84)) = bv
	goto H
dN:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto dO
dL:
	m.StepsLeft = b - 1
	iI = Fn23015(m, bw, c+408)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto I
dG:
	dR = 0
	goto dH
d:
	m.StepsLeft = b - 1
	me = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	mg = *(*int32)(unsafe.Add(a, uint32(i)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	m.StepsLeft = b - 1
	m.T0[mh].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto b
dP:
	mb = *(*int32)(unsafe.Add(a, uint32(f)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	m.StepsLeft = b - 1
	m.T0[mc].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto d
aA:
	dT = 0
	goto aB
aC:
	m.StepsLeft = b - 1
	T = Fn23151(m, u, 0, l0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if T == 0 {
		goto dQ
	}
	iY = *(*int32)(unsafe.Add(a, uint32(T)))
	dU = iY
dR:
	m.StepsLeft = b - 1
	i = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if i != 0 {
		goto dS
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < i2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
J:
	i3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+412)) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 0
	m.StepsLeft = b - 1
	dV = Fn23165(m, T, 8450496, c+336, l0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dV
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i5 <= 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+408)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
dU:
	if T != 0 {
		goto dV
	}
dW:
	dW = c + 408
	m.StepsLeft = b - 1
	dX = Fn22786(m, d, dW)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	by = Fn22786(m, d, i)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	dY = 0
	if by|base.B2i32(dX == dY) == dY {
		goto dX
	}
	if by != 0 {
		E = by
		goto K
	}
	m.StepsLeft = b - 1
	f = Fn21882(m, 92)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if f == 0 {
		goto dY
	}
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = fh
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(dZ)
	ji = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ji)
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = fh
	*(*int32)(unsafe.Add(a, uint32(f))) = 57602408
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25677816
	jj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dZ < jj {
		goto dP
	}
	n = f + 8
	m.StepsLeft = b - 1
	jk = Fn23003(m, n, i, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	bz = 0
	jm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	if d0 < bz {
		goto dZ
	}
	ay = d0 >> 5
d0:
	bA = 4
	bB = f + bA
	jn = m.G0
	az = jn - 16
	m.G0 = az
	d1 = 0
	if base.B2i32(bB == d1)|0 == d1 {
		goto d1
	}
d2:
	m.G0 = az + 16
	m.StepsLeft = b - 1
	Fn22788(m, d, n, f, l0)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aC
	d6 = c + 336
	aD = *(*int32)(unsafe.Add(a, uint32(d6)))
	js = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bE < aC {
		goto d3
	}
	bF = bE >> 5
d4:
	if base.B2i32(bF <= aD)|base.B2i32(uint32(bF) <= uint32(aD)) != 0 {
		aE = aC
		goto L
	}
	d7 = 1
	bG = aD << (uint(d7) % 32)
	U = aD + d7
	d8 = bE
	bH = aC
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if d8&2 != 0 {
		goto d6
	}
	d9 = jt
d7:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9+bG))))
	if 9 < uint32((ea-48)&65535) {
		aE = bH
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = U
	ju = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bI < 0 {
		goto d8
	}
	bJ = bI >> 5
d9:
	eb = bH*10 + ea - 48
	if base.B2i32(U < bJ)&base.B2i32(uint32(U) < uint32(bJ)) != 0 {
		bG = bG + 2
		U = U + 1
		d8 = bI
		bH = eb
		goto d5
	}
	aE = eb
L:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if 0 < jv {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	E = f
K:
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = 6
	m.StepsLeft = b - 1
	bK = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if bK == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	jz = Fn23371(m, bK, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = jz
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jB {
		goto d
	}
	jC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(jC)
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 25677816
	ec = *(*int32)(unsafe.Add(a, uint32(c)+416))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	if bL < 0 {
		goto ec
	}
	ed = bL >> 5
ed:
	if ed <= 0 {
		goto l
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jD {
		goto l
	}
	bM = bL
	V = 1
	aF = 0
	ee = ec
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if bM&2 != 0 {
		goto ef
	}
	ef = jE
eg:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(ef+aF))))
	if eg != 32 {
		goto eh
	}
	W = bM
	aG = ee
ei:
	eh = base.I32_extend16_s(W)
	bN = eh >> 5
	if eh < 0 {
		goto ej
	}
	bO = bN
ek:
	if uint32(bO) <= uint32(V-1) {
		goto el
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if W&2 != 0 {
		goto em
	}
	ei = jJ
en:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(ei+aF))))
	if base.B2i32(jK != 32)&base.B2i32(V != bO) != 0 {
		aH = W
		aI = aG
		bQ = bN
		goto M
	}
	m.StepsLeft = b - 1
	ej = Fn22786(m, d, c+336)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if ej != 0 {
		goto eo
	}
ep:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c)+340)))
	if ek&1 != 0 {
		goto eq
	}
	el = ek & 30
er:
	*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(el)
	em = int32(*(*int16)(unsafe.Add(a, uint32(c)+412)))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+416))
	aH = em
	aI = jS
	bQ = em >> 5
M:
	if base.I32_extend16_s(aH) < 0 {
		goto es
	}
	en = bQ
et:
	if en <= V {
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jT <= 0 {
		bM = aH
		V = V + 1
		aF = aF + 2
		ee = aI
		goto ee
	}
l:
	m.StepsLeft = b - 1
	jU = Fn23021(m, c+336)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jW = Fn23021(m, c+408)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if i == 0 {
		goto N
	}
	jY = *(*int32)(unsafe.Add(a, uint32(i)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	m.StepsLeft = b - 1
	m.T0[jZ].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
N:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j1 <= 0 {
		goto az
	}
	goto f
dQ:
	dU = 0
	goto dR
dS:
	m.StepsLeft = b - 1
	i0 = Fn23013(m, i, dU, -1)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto J
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = dV
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, i6)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i8
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn23138(m, T)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn22788(m, r, i, dX, l0)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	je = Fn23021(m, dW)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto N
dY:
	jh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jh {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto d
dZ:
	ay = jm
	goto d0
d1:
	jo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bC < 0 {
		goto eu
	}
	aA = bC >> 5
ev:
	if bz < aA {
		goto ew
	}
	bD = aA
ex:
	d2 = aA - bD
	if ay < d2 {
		goto ey
	}
	d3 = d2
ez:
	d4 = 0
	if d4 <= ay {
		goto eA
	}
	aB = d4
eB:
	if aB <= bA {
		goto eC
	}
eD:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	m.StepsLeft = b - 1
	jq = Fn23285(m, bB, bA, aB, az+12)
	a = m.M
	b = m.StepsLeft
	goto d2
eu:
	aA = jo
	goto ev
ew:
	bD = bz
	goto ex
ey:
	d3 = ay
	goto ez
eA:
	aB = d3
	goto eB
eC:
	jp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bC&2 != 0 {
		goto eE
	}
	d5 = jp
eF:
	m.StepsLeft = b - 1
	Fn22807(m, bD<<1+d5, bB, aB)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	d5 = f + 14
	goto eF
d3:
	bF = js
	goto d4
d6:
	d9 = f + 14
	goto d7
d8:
	bJ = ju
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aE
	m.StepsLeft = b - 1
	Fn22790(m, q, aE, f, l0)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	E = f
	goto K
eb:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if jy <= 0 {
		goto eG
	}
eH:
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = bK
	goto d
eG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto eH
ec:
	ed = ec
	goto ed
ef:
	ef = dS
	goto eg
eh:
	*(*uint16)(unsafe.Add(a, uint32(c)+272)) = uint16(eg)
	m.StepsLeft = b - 1
	jF = Fn23002(m, c+336, c+272, 0, 1)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+412)))
	W = jI
	aG = jH
	goto ei
ej:
	bO = aG
	goto ek
el:
	aH = W
	aI = aG
	bQ = bN
	goto M
em:
	ei = dS
	goto en
eo:
	m.StepsLeft = b - 1
	bP = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if bP != 0 {
		goto eI
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < jP {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
O:
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+88))
	m.StepsLeft = b - 1
	Fn23378(m, jQ, bP, l0)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto ep
eI:
	m.StepsLeft = b - 1
	jN = Fn23015(m, bP, ej+8)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto O
eq:
	el = 2
	goto er
es:
	en = aI
	goto et
aE:
	eo = 0
	goto aF
aG:
	ep = -1
	goto aH
aI:
	eq = 0
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = es
	kd = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn23014(m, c+408, 1, c+272, kd)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = kf
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = et
	kk = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	Fn23014(m, c+336, 1, c+208, kk)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = km
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ev
	kq = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn23014(m, c+272, 1, c+144, kq)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ks
	goto aP
aQ:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aK
	X = c + 336
	ew = c + 208
	aL = *(*int32)(unsafe.Add(a, uint32(ew)))
	kv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(X)+4)))
	if bR < aK {
		goto eJ
	}
	bS = bR >> 5
eK:
	if base.B2i32(bS <= aL)|base.B2i32(uint32(bS) <= uint32(aL)) != 0 {
		aM = aK
		goto P
	}
	ex = 1
	bT = aL << (uint(ex) % 32)
	Y = aL + ex
	ey = bR
	bU = aK
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ey&2 != 0 {
		goto eM
	}
	ez = kw
eN:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+bT))))
	if 9 < uint32((eA-48)&65535) {
		aM = bU
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = Y
	kx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(X)+4)))
	if bV < 0 {
		goto eO
	}
	bW = bV >> 5
eP:
	eB = bU*10 + eA - 48
	if base.B2i32(Y < bW)&base.B2i32(uint32(Y) < uint32(bW)) != 0 {
		bT = bT + 2
		Y = Y + 1
		ey = bV
		bU = eB
		goto eL
	}
	aM = eB
P:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if 0 < ky {
		goto eQ
	}
eR:
	m.StepsLeft = b - 1
	bX = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if bX != 0 {
		goto eS
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < kD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
Q:
	m.StepsLeft = b - 1
	Fn22788(m, r, bX, aJ, l0)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto aR
eJ:
	bS = kv
	goto eK
eM:
	ez = c + 342
	goto eN
eO:
	bW = kx
	goto eP
eQ:
	*(*int32)(unsafe.Add(a, uint32(aJ)+72)) = aM
	m.StepsLeft = b - 1
	Fn22790(m, q, aM, aJ, l0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto eR
eS:
	m.StepsLeft = b - 1
	kB = Fn23015(m, bX, c+272)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto Q
aS:
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = 2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(eG)+76)) = 0
	goto aV
aW:
	Z = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 0
	if Z < bY {
		bZ = bY
		goto R
	}
	kT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if kT <= Z {
		bZ = bY
		goto R
	}
	kU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(kU+Z<<2)))
	bZ = kV
R:
	m.StepsLeft = b - 1
	eH = Fn22786(m, d, bZ)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if eH != 0 {
		goto eU
	}
eV:
	eI = Z + 1
	kX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eI < kX {
		Z = eI
		goto eT
	}
	goto aX
eU:
	*(*int32)(unsafe.Add(a, uint32(eH)+76)) = 3
	goto eV
aY:
	aa = 0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 0
	if aa < b0 {
		b1 = b0
		goto S
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if kZ <= aa {
		b1 = b0
		goto S
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0+aa<<2)))
	b1 = k1
S:
	m.StepsLeft = b - 1
	eJ = Fn22786(m, d, b1)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if eJ != 0 {
		goto eX
	}
eY:
	eK = aa + 1
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eK < k3 {
		aa = eK
		goto eW
	}
	goto aZ
eX:
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = 5
	goto eY
a0:
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = 4
	goto a1
a2:
	eO = 0
	goto a3
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	o = Fn23151(m, g, 0, l0)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k9 {
		ab = 1
		goto m
	}
	eP = 35
	if o == 0 {
		goto eZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(o)))
	F = la
e0:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if base.B2i32(b2 == 0)|base.B2i32(b2 != eQ) != 0 {
		b6 = b2
		b7 = eQ
		goto T
	}
	b3 = F + 1
	b4 = 8503799
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if aN == 0 {
		b6 = aN
		b7 = b5
		goto T
	}
	eR = 1
	if aN == b5 {
		b3 = b3 + eR
		b4 = b4 + eR
		goto e1
	}
	b6 = aN
	b7 = b5
T:
	if b6-b7 == 0 {
		ab = eP
		goto m
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(b8 == 0)|base.B2i32(b8 != eS) != 0 {
		cc = b8
		cd = eS
		goto U
	}
	b9 = F + 1
	ca = 8785862
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aO == 0 {
		cc = aO
		cd = cb
		goto U
	}
	eT = 1
	if aO == cb {
		b9 = b9 + eT
		ca = ca + eT
		goto e2
	}
	cc = aO
	cd = cb
U:
	if cc-cd == 0 {
		ab = eP
		goto m
	}
	eU = 0
	m.StepsLeft = b - 1
	eV = Fn23013(m, c+208, F, -1)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn22786(m, d, eV)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if o == 0 {
		goto e3
	}
	ld = *(*int32)(unsafe.Add(a, uint32(o)+108))
	eW = ld
e4:
	if eW <= 0 {
		ch = eU
		goto V
	}
	ce = eU
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(le)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 0
	m.StepsLeft = b - 1
	eX = Fn23153(m, o, ce, c+476, l0)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eX
	lg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lg <= 0 {
		goto e6
	}
	m.StepsLeft = b - 1
	Fn23004(m, c+144)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
e7:
	m.StepsLeft = b - 1
	cf = Fn22786(m, d, c+144)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if base.B2i32(s == 0)|base.B2i32(cf == 0) != 0 {
		goto W
	}
	lm = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if lm == 0 {
		goto e8
	}
e9:
	m.StepsLeft = b - 1
	t = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if t == 0 {
		goto fa
	}
	lu = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(lu)
	*(*int32)(unsafe.Add(a, uint32(t))) = 25677816
	lv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lv {
		goto fb
	}
	m.StepsLeft = b - 1
	lw = Fn23028(m, t, cf+8)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(s)+84))
	m.StepsLeft = b - 1
	Fn23378(m, ly, t, l0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lA {
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(s)+76))
	if lB == 5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+80)) = s
W:
	m.StepsLeft = b - 1
	lC = Fn23021(m, c+144)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	eY = ce + 1
	if o == 0 {
		goto fc
	}
	lE = *(*int32)(unsafe.Add(a, uint32(o)+108))
	eZ = lE
fd:
	if eY < eZ {
		ce = eY
		goto e5
	}
	ch = 0
V:
	m.StepsLeft = b - 1
	lK = Fn23021(m, eV)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ab = ch
m:
	if o != 0 {
		goto fe
	}
ff:
	if ab != 0 {
		goto fg
	}
	e0 = 0
fh:
	if e0 != 0 {
		goto j
	}
	if g == 0 {
		goto fi
	}
	lN = *(*int32)(unsafe.Add(a, uint32(g)+104))
	lO = *(*int32)(unsafe.Add(a, uint32(g)+108))
	e1 = base.B2i32(lN < lO-1)
fj:
	if e1 != 0 {
		goto r
	}
	goto a4
eZ:
	F = 0
	goto e0
e3:
	eW = 0
	goto e4
c:
	m.StepsLeft = b - 1
	lI = Fn23021(m, c+144)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	ch = 1
	goto V
fb:
	lF = *(*int32)(unsafe.Add(a, uint32(t)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto c
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = eX
	lh = *(*int32)(unsafe.Add(a, uint32(c)+476))
	m.StepsLeft = b - 1
	Fn23014(m, c+144, 1, c+472, lh)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lj
	goto e7
e8:
	m.StepsLeft = b - 1
	cg = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if cg == 0 {
		goto fk
	}
	m.StepsLeft = b - 1
	lp = Fn23371(m, cg, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = lp
	lr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lr {
		goto c
	}
	goto e9
fk:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lo <= 0 {
		goto fl
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = cg
	goto c
fl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto fm
fa:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lt {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto c
fc:
	eZ = 0
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn23138(m, o)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto ff
fg:
	e0 = base.B2i32(ab != 35)
	goto fh
fi:
	e1 = 0
	goto fj
a7:
	e8 = ck
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	lS = *(*int32)(unsafe.Add(a, uint32(lR<<2)+uint32(_consts[25])))
	if lS == 0 {
		goto fo
	}
fp:
	m.StepsLeft = b - 1
	e9 = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if e9 == 0 {
		goto fq
	}
	m.StepsLeft = b - 1
	cm = Fn23015(m, e9, aP+8)
	a = m.M
	b = m.StepsLeft
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l2 {
		goto fr
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6<<2)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	Fn23378(m, l7, cm, l0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	fa = c + 208
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = fb * 12
	fc = fb
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = fc + 1
	if l9 <= co {
		cp = 0
		goto ft
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	fe = 12
	ff = cn + fe
	ma = *(*int32)(unsafe.Add(a, uint32(fd+cn+fe)))
	if ma < 0 {
		cn = ff
		fc = co
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = co
	cp = ff + fd
ft:
	if cp != 0 {
		e8 = cp
		goto fn
	}
	goto a8
fo:
	m.StepsLeft = b - 1
	cl = Fn21882(m, 24)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if cl != 0 {
		goto fu
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
X:
	lX = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	*(*int32)(unsafe.Add(a, uint32(lX<<2)+uint32(_consts[25]))) = cl
	goto fp
fu:
	m.StepsLeft = b - 1
	lU = Fn23371(m, cl, 14264, 14265, l0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto X
fq:
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lZ {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	cr = d
	cs = q
	ct = r
	goto s
fr:
	l3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	m.T0[l4].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto j
ba:
	m.StepsLeft = b - 1
	Fn23138(m, A)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn23138(m, z)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn23138(m, g)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn23138(m, y)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn23138(m, x)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn23138(m, w)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn23138(m, H)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn23138(m, aT)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn23138(m, v)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn23138(m, G)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn23138(m, u)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn23138(m, aS)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn23138(m, aR)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto bz
bA:
	mC = *(*int32)(unsafe.Add(a, uint32(k)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	m.StepsLeft = b - 1
	m.T0[mD].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto bB
bC:
	mF = *(*int32)(unsafe.Add(a, uint32(j)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	m.StepsLeft = b - 1
	m.T0[mG].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn22781(m, cu)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn22781(m, cw)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn22781(m, cv)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn26013(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hL, h, hM, u, hN, dH, hO, bO, hP, hQ, dI, hR, bP, hS, hT, bQ int32
	var hU, dJ, hV, bR, hW, hX, hY, at, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var dK, dL, dM, dN, h7, au, h8, v, h9, bS, ia, av, dO, dP, ib, dQ int32
	var dR, ic, id, ie, ig, bT, bU, am, ih, ii, ij, dS, P, ik, dT, il int32
	var bV, T, aw, dU, an, im, ax, bW, in, dV, ay, bX, bY, dW, io, ip int32
	var bZ, b0, iq, az, b1, dX, dY, dZ, d0, d1, d2, d3, aA, Q, ir, is int32
	var d4, b2, b3, d5, it, d6, d7, iu, iv, d8, iw, ix, iy, iz, d9, iA int32
	var iB, iC, iD, iE, iF, iG, b4, ea, iH, eb, iI, ec, w, iJ, iK, iL int32
	var ah, iM, aB, iN, ed, ee, iO, iP, iQ, iR, ai, aC, ef, iS, q, U int32
	var iT, iU, eg, eh, iV, b5, iW, iX, b6, b7, aD, aE, aF, iY, iZ, b8 int32
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, b9, jd, je int32
	var jf, ei, ej, ca, jg, x, aj, jh, aG, ji, ek, el, jj, jk, jl, jm int32
	var ak, aH, em, jn, r, V, jo, jp, en, jq, cb, jr, js, cc, cd, aI int32
	var aJ, aK, jt, ju, ce, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, eo, jP, jQ, W, jR, jS, jT int32
	var X, jU, jV, Y, B, jW, cf, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var Z, j6, j7, aa, C, j8, cg, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ab, ki, kj, ac, D, kk, ch, kl, km, kn, ko, ep, kp, kq, kr, ks int32
	var ad, kt, ku, ae, E, kv, ci, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var af, kF, kG, A, z, kH, cj, kI, kJ, kK, kL, ck, kM, kN, kO, kP int32
	var F, kQ, cl, kR, R, kS, kT, al, aL, eq, aM, er, es, O, et, cm int32
	var cn, eu, co, cp, ev, kU, ew, ex, ey, ez, eA, eB, eC, G, H, eD int32
	var kV, eE, kW, eF, kX, eG, kY, aN, kZ, k0, k1, k2, eH, cq, eI, cr int32
	var eJ, k3, k4, k5, k6, eK, eL, ao, k7, k8, ag, I, k9, cs, la, lb int32
	var lc, ld, aO, le, lf, lg, lh, ct, li, lj, ap, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var eM, lF, lG, lH, cu, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, s, p, lX, cv, lY, aP, eN, eO, eP, lZ, l1, l2 int32
	var l3, l4, cw, l5, aQ, eQ, eR, J, l6, cx, l7, aR, eS, eT, l8, l9 int32
	var ma, mb, mc, md, me, mf, i, e, mg, cy, mh, aS, eU, eV, eW, mi int32
	var mj, mk, ml, mm, cz, mn, aT, eX, eY, eZ, mo, mp, mq, mr, ms, cA int32
	var mt, aU, e0, e1, e2, mu, mv, mw, mx, my, cB, mz, aV, e3, e4, e5 int32
	var mA, mB, mC, mD, mE, cC, mF, aW, e6, e7, e8, mG, mH, mI, mJ, mK int32
	var cD, mL, aX, e9, fa, fb, mM, mN, mO, mP, mQ, cE, mR, aY, fc, fd int32
	var fe, mS, mT, mU, mV, ff, mW, j, f, mX, cF, mY, aZ, fg, fh, fi int32
	var mZ, m0, m1, m2, m3, cG, m4, a0, fj, fk, fl, m5, m6, m7, m8, m9 int32
	var cH, na, a1, fm, fn, fo, nb, nc, nd, ne, nf, cI, ng, a2, fp, fq int32
	var fr, nh, ni, nj, nk, nl, cJ, nm, a3, fs, ft, fu, nn, no, np, nq int32
	var nr, cK, ns, a4, fv, fw, fx, nt, nu, nv, nw, nx, cL, ny, a5, fy int32
	var fz, fA, nz, nA, nB, nC, nD, d, c, nE, cM, nF, a6, fB, fC, fD int32
	var nG, nH, nI, nJ, nK, cN, nL, a7, fE, fF, fG, nM, nN, nO, nP, nQ int32
	var cO, nR, a8, fH, fI, fJ, nS, nT, nU, nV, nW, cP, nX, a9, fK, fL int32
	var fM, nY, nZ, n0, n1, n2, cQ, n3, ba, fN, fO, fP, n4, n5, n6, n7 int32
	var n8, cR, n9, bb, fQ, fR, fS, oa, ob, oc, od, oe, cS, of, bc, fT int32
	var fU, k, og, cT, oh, bd, fV, fW, oi, oj, ok, ol, om, on, oo, op int32
	var cU, oq, be, fX, fY, or, cV, os, bf, fZ, f0, ot, ou, ov, ow, ox int32
	var oy, oz, oA, cW, oB, bg, f1, f2, oC, cX, oD, bh, f3, f4, oE, oF int32
	var oG, oH, oI, oJ, oK, oL, cY, oM, bi, f5, f6, oN, cZ, oO, bj, f7 int32
	var f8, oP, oQ, oR, oS, oT, oU, oV, bk, oW, g, c0, oX, oY, oZ, o0 int32
	var f9, bl, o1, o2, K, o3, bm, ga, gb, gc, gd, ge, o4, c1, gf, c2 int32
	var gg, gh, gi, o5, c3, gj, gk, o6, o7, o8, c4, gl, o9, pa, pb, pc int32
	var c5, pd, gm, bn, c6, pe, bo, gn, pf, c7, bp, c8, gp, gq, gr, bq int32
	var pg, gs, gt, gu, br, gv, bs, ph, pi, gw, pj, pk, pl, c9, bt, pm int32
	var pn, y, po, bu, pp, gx, pq, gy, pr, ps, pt, da, gz, pu, gA, gB int32
	var gC, gD, gE, pv, db, gF, dc, gG, gH, gI, pw, dd, gJ, gK, px, py int32
	var pz, de, gL, pA, pB, pC, pD, pE, pF, pG, pH, df, pI, pJ, pK, pL int32
	var bv, gM, pM, gN, gO, pN, aq, bw, ar, gP, pO, gQ, bx, pP, dg, by int32
	var gR, bz, gS, pQ, bA, gT, pR, dh, bB, di, gU, gV, gW, bC, pS, gX int32
	var pT, pU, pV, pW, pX, gY, dj, pY, pZ, gZ, p0, p1, g0, p2, g1, dk int32
	var g2, g3, g4, bD, dl, p3, dm, t, g5, p4, g6, p5, g7, p6, p7, p8 int32
	var dn, g8, p9, qa, g9, qb, as, bE, do, ha, dp, qc, qd, qe, bF, qf int32
	var qg, hb, hc, hd, he, qh, qi, qj, dq, hf, qk, ql, hg, L, qm, dr int32
	var qn, qo, qp, qq, hh, qr, qs, qt, qu, ds, qv, hi, qw, bG, S, qx int32
	var qy, hj, qz, qA, hk, qB, qC, qD, hl, hm, qE, qF, qG, hn, qH, ho int32
	var hp, qI, qJ, qK, qL, qM, qN, qO, qP, bH, qQ, qR, N, qS, dt, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, hq, q5, q6, hr, q7 int32
	var q8, hs, l, ht, hu, hv, q9, n, ra, du, rb, bI, hw, hx, o, rc int32
	var dv, rd, bJ, hy, hz, hA, dw, re, rf, rg, rh, ri, rj, rk, rl, dx int32
	var rm, bK, hB, hC, rn, dy, ro, bL, hD, hE, rp, rq, rr, rs, rt, ru int32
	var rv, rw, dz, rx, bM, hF, hG, ry, dA, rz, bN, hH, hI, hJ, rA, rB int32
	var rC, rD, rE, rF, rG, dB, dC, dD, rH, rI, dE, dF int32
	var dG, hK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iJ, i2, i4, i6, i8, ja, jx, jz, jB, jD, jF, jJ, jN, jS, j3, kf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kq, kC, kN, lf, l1, l9, mc, mj, mp, mv, mB, mH, mN, mT, m0, m6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nc, ni, no, nu, nA, nH, nN, nT, nZ, n5, ob, oj, om, ou, ox, oF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oI, oQ, oT, pb, pC, pJ, pT, qf, qs, qB, qI, qY, q1, q3, q5, q7
	_, _, _, _, _, _, _ = rf, ri, rq, rt, rB, rE, rH
	hL = m.G0
	h = hL - 304
	m.G0 = h
	hM = *(*int32)(unsafe.Add(a, _consts[26]))
	if hM != 0 {
		dE = h
		dF = 1
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn21882(m, 196)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if u != 0 {
		goto R
	}
S:
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = dK
	dE = h
	dF = dK
k:
	m.G0 = dE + 304
	m.StepsLeft = b
	return dF
T:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+292)) = dL
	dM = h + 292
	m.StepsLeft = b - 1
	dN = Fn23155(m, 8455258, dL, dM)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn23163(m, dN, 57617936, 0, dM)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = 57617964
	v = h + 228
	h9 = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(h9)
	*(*int32)(unsafe.Add(a, uint32(v))) = 25677816
	bS = *(*int32)(unsafe.Add(a, uint32(h+224)))
	if bS == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	av = Fn23270(m, bS)
	a = m.M
	b = m.StepsLeft
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if av <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = av
	dP = dO | -32
W:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bS
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av + 1
X:
	ib = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ib
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if dQ == 7 {
		goto Y
	}
	if 0 < dQ {
		goto l
	}
	if au == 0 {
		goto Z
	}
	ig = *(*int32)(unsafe.Add(a, uint32(au)+108))
	bT = ig
aa:
	if bT <= 0 {
		goto l
	}
	bU = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn23150(m, au, bU, 0, h+292)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if ii <= 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn23138(m, am)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
ae:
	eo = bU + 1
	if bT != eo {
		bU = eo
		goto ab
	}
l:
	m.StepsLeft = b - 1
	Fn23138(m, au)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23138(m, dN)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn21882(m, 76)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if W != 0 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	X = Fn21882(m, 80)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if X != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Z = Fn21882(m, 80)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if Z != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	ab = Fn21882(m, 80)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if ab != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	ad = Fn21882(m, 76)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ad != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	af = Fn21882(m, 228)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if af != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	ao = Fn21882(m, 148)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	k8 = m.G0
	ag = k8 - 80
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 57616090
	I = ag + 16
	k9 = 8
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(k9)
	*(*int32)(unsafe.Add(a, uint32(I))) = 25677816
	cs = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if cs == 0 {
		goto ar
	}
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(cs+34))))
	if lb != 0 {
		goto as
	}
	ld = 552
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cs
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(ld)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 18
n:
	m.StepsLeft = b - 1
	aO = Fn25996(m, ao, I, 0)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn23021(m, I)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = lh
	*(*int64)(unsafe.Add(a, uint32(aO)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 57616136
	ct = aO + 84
	li = 32
	*(*uint16)(unsafe.Add(a, uint32(ct)+6)) = uint16(li)
	lj = 34
	*(*uint16)(unsafe.Add(a, uint32(ct)+4)) = uint16(lj)
	*(*int32)(unsafe.Add(a, uint32(ct))) = 25677816
	m.G0 = ag + 80
	ap = 0
	if base.B2i32(ab == ap)|(base.B2i32(af == ap)|base.B2i32(W == ap)|(base.B2i32(X == ap)|base.B2i32(Z == ap))) != 0 {
		goto m
	}
	if ad != 0 {
		goto at
	}
m:
	if W != 0 {
		goto au
	}
av:
	if X != 0 {
		goto aw
	}
ax:
	if Z != 0 {
		goto ay
	}
az:
	if ab != 0 {
		goto aA
	}
aB:
	if ad != 0 {
		goto aC
	}
aD:
	if af != 0 {
		goto aE
	}
aF:
	if ao != 0 {
		goto aG
	}
aH:
	eM = *(*int32)(unsafe.Add(a, _consts[26]))
	if eM != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	dB = h
	dC = 0
	dD = v
o:
	m.StepsLeft = b - 1
	rH = Fn23021(m, dD)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI == 0 {
		dE = dB
		dF = dC
		goto k
	}
a:
	m.StepsLeft = b
	return 0
R:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dH
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hO <= dH {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = 0
e:
	m.StepsLeft = b - 1
	bQ = Fn23370(m, u+116, 11, l0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+140)) = dJ
	hV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dJ < hV {
		goto aM
	}
	bR = u + 144
	m.StepsLeft = b - 1
	Fn22780(m, bR, 641, l0)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < hX) {
		*(*int32)(unsafe.Add(a, uint32(u)+140)) = bR
		*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 14264
	}
aM:
	hY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(hY)+20)) = 16931
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 14264
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 15387
	m.StepsLeft = b - 1
	at = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if at != 0 {
		goto aN
	}
aO:
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	*(*int32)(unsafe.Add(a, uint32(h2)+20)) = 14564
	*(*int32)(unsafe.Add(a, _consts[26])) = u
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h3 <= 0 {
		goto T
	}
	m.StepsLeft = b - 1
	h4 = Fn25918(m, u)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, h4)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto S
aP:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 14264
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = dI
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dI < hR {
		goto e
	}
	bP = u - -64
	m.StepsLeft = b - 1
	Fn22780(m, bP, 149, l0)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hT {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 14264
	goto e
aK:
	bO = u + 8
	m.StepsLeft = b - 1
	Fn22779(m, bO, 15386, 15387, 0, l0)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hQ <= 0 {
		goto aP
	}
	goto aL
aN:
	h0 = 2
	*(*uint16)(unsafe.Add(a, uint32(at)+4)) = uint16(h0)
	*(*int32)(unsafe.Add(a, uint32(at))) = 25677816
	m.StepsLeft = b - 1
	Fn23378(m, bQ, at, l0)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto aO
U:
	ia = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ia)
	goto X
V:
	dP = dO&31 | av<<5
	goto W
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	if dR != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	dB = h
	dC = 0
	dD = v
	goto o
aQ:
	m.StepsLeft = b - 1
	ic = Fn25918(m, dR)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, ic)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto aR
Z:
	bT = 0
	goto aa
aS:
	m.StepsLeft = b - 1
	Fn23138(m, am)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jN = Fn23021(m, P)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto ae
ac:
	if am == 0 {
		goto aT
	}
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	dS = ij
aU:
	m.StepsLeft = b - 1
	P = Fn23013(m, h+160, dS, -1)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if dT&1 != 0 {
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = base.I32_extend16_s(dT)
	if bV < 0 {
		goto aV
	}
	T = bV >> 5
aW:
	if T < 0 {
		goto f
	}
	aw = T >> 31 & T
	dU = T - aw
	if uint32(T) < uint32(dU) {
		goto aX
	}
	an = dU
aY:
	if an == 0 {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bV&2 != 0 {
		goto aZ
	}
	ax = im
a0:
	bW = 0
	in = *(*int32)(unsafe.Add(a, uint32(h)+168))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(h)+164)))
	if dV < bW {
		goto a1
	}
	ay = dV >> 5
a2:
	bX = 0
	bY = -1
	if base.B2i32(ax == bX)|(base.B2i32(an == bX)|base.B2i32(aw < bX)) != 0 {
		aA = bY
		goto g
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if dW&1 != 0 {
		aA = bY
		goto g
	}
	if an < 0 {
		goto a3
	}
a4:
	ip = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bZ = base.I32_extend16_s(dW)
	if bZ&2 != 0 {
		goto a5
	}
	b0 = ip
a6:
	iq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bZ < 0 {
		goto a7
	}
	az = bZ >> 5
a8:
	if bW < az {
		goto a9
	}
	b1 = az
ba:
	dX = az - b1
	if ay < dX {
		goto bb
	}
	dY = dX
bc:
	dZ = 0
	if dZ <= ay {
		goto bd
	}
	d0 = dZ
be:
	d1 = 1
	m.StepsLeft = b - 1
	d2 = Fn23268(m, b0+b1<<1, d0, ax+aw<<(uint(d1)%32), an)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto bf
	}
	d3 = -1
bg:
	aA = d3
g:
	if aA != -1 {
		goto aS
	}
f:
	m.StepsLeft = b - 1
	Q = Fn23151(m, am, 0, h+292)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if Q == 0 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(Q)))
	d4 = is
bi:
	b2 = d4
	b3 = h + 158
	d5 = 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(it)
	d6 = 1
	d7 = d5 - d6
	if d7 != 0 {
		b2 = b2 + d6
		b3 = b3 + 2
		d5 = d7
		goto bj
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if 0 < iu {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = 0
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(h)+158)))
	switch iv - 97 {
	case 0:
		goto bk
	default:
	case 5, 8:
		goto bl
	}
h:
	m.StepsLeft = b - 1
	Fn23138(m, Q)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn23021(m, P)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto ad
aT:
	dS = 0
	goto aU
aV:
	T = il
	goto aW
aX:
	an = T
	goto aY
aZ:
	ax = h + 234
	goto a0
a1:
	ay = in
	goto a2
a3:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(ax+aw<<1))))
	if io == 0 {
		aA = bY
		goto g
	}
	goto a4
a5:
	b0 = P + 6
	goto a6
a7:
	az = iq
	goto a8
a9:
	b1 = bW
	goto ba
bb:
	dY = ay
	goto bc
bd:
	d0 = dY
	goto be
bf:
	d3 = (d2 - b0) >> (uint(d1) % 32)
	goto bg
bh:
	d4 = 0
	goto bi
bk:
	b9 = h + 292
	if b9 != 0 {
		goto bm
	}
bn:
	ca = 0
p:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ca
	jg = *(*int32)(unsafe.Add(a, _consts[26]))
	x = h + 88
	aj = *(*int32)(unsafe.Add(a, uint32(h)+152))
	jh = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(jh)
	*(*int32)(unsafe.Add(a, uint32(x))) = 25677816
	aG = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if aG == 0 {
		goto bo
	}
	ek = -1
	el = base.B2i32(aj == ek)
	if el&0|base.B2i32(aj < ek) != 0 {
		goto q
	}
	if el|0 != 0 {
		goto bp
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(aG+aj<<1))))
	if jj != 0 {
		goto q
	}
	ak = aj
	aH = 8
r:
	if ak <= 1023 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	em = aH | -32
br:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aG
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak + 1
s:
	jn = m.G0
	r = jn - 272
	m.G0 = r
	m.StepsLeft = b - 1
	V = Fn21882(m, 84)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if V != 0 {
		goto bs
	}
bt:
	m.G0 = r + 272
	m.StepsLeft = b - 1
	jF = Fn23021(m, x)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jH
	goto h
bl:
	d8 = h + 292
	m.StepsLeft = b - 1
	iw = Fn23165(m, Q, 8748917, h+152, d8)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+158)))
	iz = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+92)) = uint16(iz)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = 0
	m.StepsLeft = b - 1
	d9 = Fn23165(m, Q, 8590637, h+300, d8)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = d9
	iB = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if iB <= 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn23004(m, h+88)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
bv:
	iG = *(*int32)(unsafe.Add(a, uint32(h)+96))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(h)+92)))
	if b4 < 0 {
		goto bw
	}
	ea = b4 >> 5
bx:
	if ea != 0 {
		goto by
	}
	ec = 1
bz:
	w = h + 88
	m.StepsLeft = b - 1
	iJ = Fn23021(m, w)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = iw
	iL = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+152))
	iM = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iM)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25677816
	aB = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if aB == 0 {
		goto bA
	}
	ed = -1
	ee = base.B2i32(ah == ed)
	if ee&0|base.B2i32(ah < ed) != 0 {
		goto t
	}
	if ee|0 != 0 {
		goto bB
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(aB+ah<<1))))
	if iO != 0 {
		goto t
	}
	ai = ah
	aC = 8
u:
	if ai <= 1023 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ai
	ef = aC | -32
bD:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai + 1
v:
	iS = m.G0
	q = iS - 272
	m.G0 = q
	m.StepsLeft = b - 1
	U = Fn21882(m, 84)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if U == 0 {
		goto bE
	}
	iU = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+8)) = uint16(iU)
	*(*int64)(unsafe.Add(a, uint32(U)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 25677816
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = base.B2i32(ec != eg)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if eh&17 != 0 {
		b5 = eg
		goto w
	}
	if eh&2 != 0 {
		b5 = h + 94
		goto w
	}
	iV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b5 = iV
w:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b5
	m.StepsLeft = b - 1
	Fn23014(m, U+4, 1, q+8, -1)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iX
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+212)) = uint16(b6)
	b7 = 25677816
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+148)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = b7
	aD = q + 208
	aE = q + 144
	aF = q + 80
	m.StepsLeft = b - 1
	Fn25800(m, P, aD, aE, aF, q+79)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(iZ)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 25677816
	b8 = q + 12
	m.StepsLeft = b - 1
	Fn25801(m, aD, aE, aF, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25922(m, iL, b8, aD, aE, aF, U, base.B2i32(iy == 102))
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn23021(m, b8)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn23021(m, aF)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn23021(m, aE)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn23021(m, aD)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
bF:
	m.G0 = q + 272
	m.StepsLeft = b - 1
	ja = Fn23021(m, w)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = jc
	goto h
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+296)) = d9
	iC = *(*int32)(unsafe.Add(a, uint32(h)+300))
	m.StepsLeft = b - 1
	Fn23014(m, h+88, 1, h+296, iC)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(h)+296))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = iE
	goto bv
bw:
	ea = iG
	goto bx
by:
	iH = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if b4&2 != 0 {
		goto bG
	}
	eb = iH
bH:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	ec = base.B2i32(iI != 70)
	goto bz
bG:
	eb = h + 94
	goto bH
bA:
	iN = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iN)
	goto v
bB:
	if ah != -1 {
		ai = ah
		aC = 8
		goto u
	}
	m.StepsLeft = b - 1
	iQ = Fn23270(m, aB)
	a = m.M
	b = m.StepsLeft
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	ai = iQ
	aC = iR
	goto u
t:
	iP = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iP)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	goto v
bC:
	ef = aC&31 | ai<<5
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(h+292))) = 7
	goto bF
bm:
	jd = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 0 < jd {
		ca = 0
		goto p
	}
	if Q != 0 {
		goto bI
	}
	ej = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ej
	goto bn
bI:
	je = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	m.StepsLeft = b - 1
	ei = Fn23191(m, je+20, jf, h+152)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		ca = ei
		goto p
	}
	ej = 17
	goto bJ
bo:
	ji = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(ji)
	goto s
bp:
	if aj != -1 {
		ak = aj
		aH = 8
		goto r
	}
	m.StepsLeft = b - 1
	jl = Fn23270(m, aG)
	a = m.M
	b = m.StepsLeft
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	ak = jl
	aH = jm
	goto r
q:
	jk = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(jk)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	goto s
bq:
	em = aH&31 | ak<<5
	goto br
bs:
	jp = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+8)) = uint16(jp)
	*(*int64)(unsafe.Add(a, uint32(V)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 6
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 25677816
	en = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if en&17 != 0 {
		cb = 0
		goto x
	}
	if en&2 != 0 {
		cb = h + 94
		goto x
	}
	jq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cb = jq
x:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cb
	m.StepsLeft = b - 1
	Fn23014(m, V+4, 1, r+8, -1)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = js
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+212)) = uint16(cc)
	cd = 25677816
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+148)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cd
	aI = r + 208
	aJ = r + 144
	aK = r + 80
	m.StepsLeft = b - 1
	Fn25800(m, P, aI, aJ, aK, r+79)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 25677816
	ce = r + 12
	m.StepsLeft = b - 1
	Fn25801(m, aI, aJ, aK, ce)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25922(m, jg, ce, aI, aJ, aK, V, 1)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jx = Fn23021(m, ce)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jz = Fn23021(m, aK)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn23021(m, aJ)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn23021(m, aI)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto bt
af:
	m.StepsLeft = b - 1
	jS = Fn25927(m, W)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto ag
ah:
	jV = m.G0
	Y = jV - 80
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 57615346
	B = Y + 16
	jW = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jW)
	*(*int32)(unsafe.Add(a, uint32(B))) = 25677816
	cf = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if cf == 0 {
		goto bK
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(cf+18))))
	if jY != 0 {
		goto bL
	}
	j0 = 296
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cf
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(j0)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 10
y:
	m.StepsLeft = b - 1
	j1 = Fn25933(m, X, B, 16945)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j3 = Fn23021(m, B)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(j1))) = 57615376
	m.G0 = Y + 80
	goto ai
bK:
	jX = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jX)
	goto y
bL:
	jZ = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jZ)
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	goto y
aj:
	j7 = m.G0
	aa = j7 - 80
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 57615492
	C = aa + 16
	j8 = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(j8)
	*(*int32)(unsafe.Add(a, uint32(C))) = 25677816
	cg = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if cg == 0 {
		goto bM
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(cg+18))))
	if ka != 0 {
		goto bN
	}
	kc = 296
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cg
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kc)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 10
z:
	m.StepsLeft = b - 1
	kd = Fn25933(m, Z, C, 16950)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kf = Fn23021(m, C)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(kd))) = 57615520
	m.G0 = aa + 80
	goto ak
bM:
	j9 = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(j9)
	goto z
bN:
	kb = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kb)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	goto z
al:
	kj = m.G0
	ac = kj - 80
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 57615636
	D = ac + 16
	kk = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kk)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25677816
	ch = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if ch == 0 {
		goto bO
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(ch+18))))
	if km != 0 {
		goto bP
	}
	ko = 296
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ch
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(ko)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 10
A:
	m.StepsLeft = b - 1
	ep = Fn25933(m, ab, D, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kq = Fn23021(m, D)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(ep))) = 57615664
	*(*int32)(unsafe.Add(a, uint32(ep)+72)) = 2
	m.G0 = ac + 80
	goto am
bO:
	kl = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kl)
	goto A
bP:
	kn = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kn)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto A
an:
	ku = m.G0
	ae = ku - 80
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 57615780
	E = ae + 16
	kv = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(E))) = 25677816
	ci = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if ci == 0 {
		goto bQ
	}
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(ci+16))))
	if kx != 0 {
		goto bR
	}
	kz = 264
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ci
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kz)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 9
B:
	m.StepsLeft = b - 1
	kA = Fn25996(m, ad, E, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kC = Fn23021(m, E)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(kA))) = 57615808
	m.G0 = ae + 80
	goto ao
bQ:
	kw = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kw)
	goto B
bR:
	ky = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(ky)
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	goto B
ap:
	kG = m.G0
	A = kG - 80
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 57615934
	z = A + 16
	kH = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(z))) = 25677816
	cj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cj == 0 {
		goto bS
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(cj+16))))
	if kJ != 0 {
		goto bT
	}
	kL = 264
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cj
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kL)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 9
C:
	m.StepsLeft = b - 1
	ck = Fn25996(m, af, z, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kN = Fn23021(m, z)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(ck))) = 57615960
	F = ck + 76
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dG
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(F))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ck + 128
	hK = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = hK
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 16965
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = hK
	cl = 0
	kR = m.G0
	R = kR - 784
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cl
	m.StepsLeft = b - 1
	kS = Fn22889(m, R+12)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if kS == 0 {
		goto D
	}
	al = cl
	aL = cl
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>3)&536870908)+uint32(_consts[27])))
	if int32(uint32(eq)>>(uint(al&30)%32))&1 != 0 {
		goto bV
	}
	aM = aL
bW:
	er = 1
	es = al + er
	if int32(uint32(eq)>>(uint(es)%32))&er != 0 {
		goto bX
	}
	O = aM
bY:
	et = al + 2
	if et != 256 {
		al = et
		aL = O
		goto bU
	}
	cm = R + 16
	cn = R + 272
	if O <= 0 {
		goto E
	}
	eu = O & 7
	if eu == 0 {
		goto bZ
	}
	co = cm
	cp = cn
	ev = eu
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(kU)
	ew = cp + 2
	ex = 1
	ey = co + ex
	ez = ev - ex
	if ez != 0 {
		co = ey
		cp = ew
		ev = ez
		goto b0
	}
	eA = ey
	eB = ew
	eC = O & -8
b1:
	if uint32(O) < 8 {
		goto E
	}
	G = eA
	H = eB
	eD = eC + 8
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(kV)
	eE = 2
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*uint16)(unsafe.Add(a, uint32(H+eE))) = uint16(kW)
	eF = 4
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(G+eE))))
	*(*uint16)(unsafe.Add(a, uint32(H+eF))) = uint16(kX)
	eG = 6
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*uint16)(unsafe.Add(a, uint32(H+eG))) = uint16(kY)
	aN = 8
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+eF))))
	*(*uint16)(unsafe.Add(a, uint32(H+aN))) = uint16(kZ)
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(k0)
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(G+eG))))
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(k1)
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+14))) = uint16(k2)
	eH = eD - aN
	if aN < eH {
		G = G + aN
		H = H + 16
		eD = eH
		goto b2
	}
E:
	if O <= 0 {
		goto D
	}
	cq = cn
	eI = O
	cr = cm
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if eJ == 0 {
		goto b4
	}
b5:
	k4 = *(*int32)(unsafe.Add(a, uint32(z)))
	k5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[k5].(func(*base.Module, int32, int32))(m, k4, eJ)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
b6:
	eK = 1
	eL = eI - eK
	if eL != 0 {
		cq = cq + 2
		eI = eL
		cr = cr + eK
		goto b3
	}
D:
	m.G0 = R + 784
	m.G0 = A + 80
	goto aq
bS:
	kI = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kI)
	goto C
bT:
	kK = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kK)
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	goto C
bV:
	*(*uint8)(unsafe.Add(a, uint32(R+16+aL))) = uint8(al)
	aM = aL + 1
	goto bW
bX:
	*(*uint8)(unsafe.Add(a, uint32(R+16+aM))) = uint8(es)
	O = aM + 1
	goto bY
bZ:
	eA = cm
	eB = cn
	eC = O
	goto b1
b4:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if k3 != 0 {
		goto b6
	}
	goto b5
at:
	cu = 1
	lI = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lI, W, cu, l0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lK, X, 1, l0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lM, Z, 1, l0)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lO, ab, 1, l0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lQ, ad, 1, l0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lS, af, 1, l0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, lU, aO, 0, l0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = m.G0
	s = lW - 160
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+92)) = 57616256
	p = s + 96
	lX = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(lX)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25677816
	cv = *(*int32)(unsafe.Add(a, uint32(s+92)))
	if cv == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	aP = Fn23270(m, cv)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aP <= 1023 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aP
	eO = eN | -32
b9:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cv
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP + 1
ca:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = eP
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = eP
	m.StepsLeft = b - 1
	Fn26018(m, p, 16978, s+12)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l1 = Fn23021(m, p)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = 57616278
	l4 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25677816
	cw = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if cw == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	aQ = Fn23270(m, cw)
	a = m.M
	b = m.StepsLeft
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aQ <= 1023 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ
	eR = eQ | -32
cd:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cw
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 57616292
	J = s + 20
	l6 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(l6)
	*(*int32)(unsafe.Add(a, uint32(J))) = 25677816
	cx = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if cx == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	aR = Fn23270(m, cx)
	a = m.M
	b = m.StepsLeft
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if aR <= 1023 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
	eT = eS | -32
ch:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cx
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(eT)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aR + 1
ci:
	m.StepsLeft = b - 1
	Fn26019(m, p, J, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn23021(m, J)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = mb
	m.StepsLeft = b - 1
	mc = Fn23021(m, p)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(s)+84))
	*(*int32)(unsafe.Add(a, uint32(s))) = me
	m.G0 = s + 160
	mf = m.G0
	i = mf - 176
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 57616424
	e = i + 112
	mg = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cy = *(*int32)(unsafe.Add(a, uint32(i+108)))
	if cy == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	aS = Fn23270(m, cy)
	a = m.M
	b = m.StepsLeft
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aS <= 1023 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	eV = eU | -32
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cy
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aS + 1
cm:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = eW
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = eW
	m.StepsLeft = b - 1
	Fn26018(m, e, 16984, i+52)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = 57616456
	mm = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mm)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cz = *(*int32)(unsafe.Add(a, uint32(i+100)))
	if cz == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	aT = Fn23270(m, cz)
	a = m.M
	b = m.StepsLeft
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aT <= 1023 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	eY = eX | -32
cp:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cz
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT + 1
cq:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = eZ
	m.StepsLeft = b - 1
	Fn26018(m, e, 16985, i+44)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(i)+100))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = mr
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 57616482
	ms = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cA = *(*int32)(unsafe.Add(a, uint32(i+92)))
	if cA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	aU = Fn23270(m, cA)
	a = m.M
	b = m.StepsLeft
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aU <= 1023 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	e1 = e0 | -32
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cA
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU + 1
cu:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e2
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = e2
	m.StepsLeft = b - 1
	Fn26018(m, e, 16986, i+36)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mv = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = mx
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = 57616502
	my = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(my)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cB = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if cB == 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	aV = Fn23270(m, cB)
	a = m.M
	b = m.StepsLeft
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aV <= 1023 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	e4 = e3 | -32
cx:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV + 1
cy:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e5
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = e5
	m.StepsLeft = b - 1
	Fn26018(m, e, 16987, i+28)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mB = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = mD
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 57616526
	mE = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mE)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cC = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if cC == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	aW = Fn23270(m, cC)
	a = m.M
	b = m.StepsLeft
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aW <= 1023 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	e7 = e6 | -32
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cC
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW + 1
cC:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e8
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = e8
	m.StepsLeft = b - 1
	Fn26018(m, e, 16988, i+20)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mH = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(i)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = mJ
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 57616554
	mK = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mK)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cD = *(*int32)(unsafe.Add(a, uint32(i+68)))
	if cD == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	aX = Fn23270(m, cD)
	a = m.M
	b = m.StepsLeft
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aX <= 1023 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	fa = e9 | -32
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cD
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX + 1
cG:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = fb
	m.StepsLeft = b - 1
	Fn26018(m, e, 16989, i+12)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mN = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = mP
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 57616580
	mQ = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mQ)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	cE = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if cE == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	aY = Fn23270(m, cE)
	a = m.M
	b = m.StepsLeft
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aY <= 1023 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	fd = fc | -32
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cE
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY + 1
cK:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = fe
	m.StepsLeft = b - 1
	Fn26018(m, e, 16985, i+4)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mT = Fn23021(m, e)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(i))) = mV
	ff = 176
	m.G0 = i + ff
	mW = m.G0
	j = mW - ff
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = 57616756
	f = j + 112
	mX = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(mX)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cF = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cF == 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	aZ = Fn23270(m, cF)
	a = m.M
	b = m.StepsLeft
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aZ <= 1023 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aZ
	fh = fg | -32
cN:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cF
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ + 1
cO:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = fi
	m.StepsLeft = b - 1
	Fn26018(m, f, 16995, j+52)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m0 = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = m2
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 57616788
	m3 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cG = *(*int32)(unsafe.Add(a, uint32(j+100)))
	if cG == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	a0 = Fn23270(m, cG)
	a = m.M
	b = m.StepsLeft
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a0 <= 1023 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	fk = fj | -32
cR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cG
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0 + 1
cS:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fl
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = fl
	m.StepsLeft = b - 1
	Fn26018(m, f, 16996, j+44)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = m8
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = 57616814
	m9 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cH = *(*int32)(unsafe.Add(a, uint32(j+92)))
	if cH == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	a1 = Fn23270(m, cH)
	a = m.M
	b = m.StepsLeft
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a1 <= 1023 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	fn = fm | -32
cV:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cH
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a1 + 1
cW:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = fo
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = fo
	m.StepsLeft = b - 1
	Fn26018(m, f, 16997, j+36)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nc = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(j)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ne
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = 57616834
	nf = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nf)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cI = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if cI == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	a2 = Fn23270(m, cI)
	a = m.M
	b = m.StepsLeft
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a2 <= 1023 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a2
	fq = fp | -32
cZ:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cI
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fq)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a2 + 1
c0:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = fr
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = fr
	m.StepsLeft = b - 1
	Fn26018(m, f, 16998, j+28)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ni = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(j)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nk
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 57616858
	nl = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nl)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cJ = *(*int32)(unsafe.Add(a, uint32(j+76)))
	if cJ == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	a3 = Fn23270(m, cJ)
	a = m.M
	b = m.StepsLeft
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a3 <= 1023 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	ft = fs | -32
c3:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3 + 1
c4:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = fu
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = fu
	m.StepsLeft = b - 1
	Fn26018(m, f, 16999, j+20)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	no = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = nq
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 57616886
	nr = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cK = *(*int32)(unsafe.Add(a, uint32(j+68)))
	if cK == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	a4 = Fn23270(m, cK)
	a = m.M
	b = m.StepsLeft
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a4 <= 1023 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	fw = fv | -32
c7:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cK
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 + 1
c8:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = fx
	m.StepsLeft = b - 1
	Fn26018(m, f, 17000, j+12)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = nw
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = 57616912
	nx = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nx)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	cL = *(*int32)(unsafe.Add(a, uint32(j+60)))
	if cL == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	a5 = Fn23270(m, cL)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a5 <= 1023 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5
	fz = fy | -32
db:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cL
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fz)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5 + 1
dc:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = fA
	m.StepsLeft = b - 1
	Fn26018(m, f, 17001, j+4)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nA = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(j))) = nC
	m.G0 = j + 176
	nD = m.G0
	d = nD - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 57617312
	c = d + 224
	nE = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cM = *(*int32)(unsafe.Add(a, uint32(d+220)))
	if cM == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	a6 = Fn23270(m, cM)
	a = m.M
	b = m.StepsLeft
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a6 <= 1023 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	fC = fB | -32
df:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 + 1
dg:
	fD = 57617328
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fD
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = fD
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+76)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nH = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = nJ
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 57617334
	nK = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cN = *(*int32)(unsafe.Add(a, uint32(d+212)))
	if cN == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	a7 = Fn23270(m, cN)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a7 <= 1023 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	fF = fE | -32
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cN
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fF)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7 + 1
dk:
	fG = 57617352
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fG
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = fG
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+68)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nN = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nP
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 57617360
	nQ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cO = *(*int32)(unsafe.Add(a, uint32(d+204)))
	if cO == 0 {
		goto dl
	}
	m.StepsLeft = b - 1
	a8 = Fn23270(m, cO)
	a = m.M
	b = m.StepsLeft
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a8 <= 1023 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	fI = fH | -32
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8 + 1
do:
	fJ = 57617376
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fJ
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = fJ
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+60)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nT = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 57617382
	nW = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nW)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cP = *(*int32)(unsafe.Add(a, uint32(d+196)))
	if cP == 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	a9 = Fn23270(m, cP)
	a = m.M
	b = m.StepsLeft
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a9 <= 1023 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	fL = fK | -32
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 1
ds:
	fM = 57617400
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = fM
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+52)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n1
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 57617408
	n2 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n2)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cQ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if cQ == 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	ba = Fn23270(m, cQ)
	a = m.M
	b = m.StepsLeft
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ba <= 1023 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	fO = fN | -32
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba + 1
dw:
	fP = 57617424
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fP
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = fP
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+44)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n5 = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n7
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 57617430
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cR = *(*int32)(unsafe.Add(a, uint32(d+180)))
	if cR == 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	bb = Fn23270(m, cR)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bb <= 1023 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	fR = fQ | -32
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb + 1
dA:
	fS = 57617446
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fS
	m.StepsLeft = b - 1
	Fn26018(m, c, 17007, d+36)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ob = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = od
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 57617452
	oe = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oe)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cS = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if cS == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	bc = Fn23270(m, cS)
	a = m.M
	b = m.StepsLeft
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bc <= 1023 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	fU = fT | -32
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 57617460
	k = d + 108
	og = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(og)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	cT = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if cT == 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	bd = Fn23270(m, cT)
	a = m.M
	b = m.StepsLeft
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bd <= 1023 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bd
	fW = fV | -32
dH:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cT
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd + 1
dI:
	m.StepsLeft = b - 1
	Fn26019(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ol
	m.StepsLeft = b - 1
	om = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = oo
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 57617468
	op = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(op)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cU = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if cU == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	be = Fn23270(m, cU)
	a = m.M
	b = m.StepsLeft
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if be <= 1023 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	fY = fX | -32
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 57617478
	or = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(or)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	cV = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cV == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	bf = Fn23270(m, cV)
	a = m.M
	b = m.StepsLeft
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bf <= 1023 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bf
	f0 = fZ | -32
dP:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cV
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f0)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf + 1
dQ:
	m.StepsLeft = b - 1
	Fn26019(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ow
	m.StepsLeft = b - 1
	ox = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oz
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 57617488
	oA = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oA)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cW = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if cW == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	bg = Fn23270(m, cW)
	a = m.M
	b = m.StepsLeft
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bg <= 1023 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	f2 = f1 | -32
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cW
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 57617460
	oC = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	cX = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if cX == 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	bh = Fn23270(m, cX)
	a = m.M
	b = m.StepsLeft
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bh <= 1023 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh
	f4 = f3 | -32
dX:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cX
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f4)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh + 1
dY:
	m.StepsLeft = b - 1
	Fn26019(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oF = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = oH
	m.StepsLeft = b - 1
	oI = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 57617496
	oL = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oL)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	cY = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if cY == 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	bi = Fn23270(m, cY)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bi <= 1023 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	f6 = f5 | -32
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f6)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 57617496
	oN = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oN)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25677816
	cZ = *(*int32)(unsafe.Add(a, uint32(d+80)))
	if cZ == 0 {
		goto d3
	}
	m.StepsLeft = b - 1
	bj = Fn23270(m, cZ)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bj <= 1023 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bj
	f8 = f7 | -32
d5:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f8)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj + 1
d6:
	m.StepsLeft = b - 1
	Fn26019(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oS
	m.StepsLeft = b - 1
	oT = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d))) = oV
	m.G0 = d + 288
	bk = 0
	oW = m.G0
	g = oW - 464
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = bk
	c0 = g + 280
	m.StepsLeft = b - 1
	Fn22779(m, c0, 15386, 15387, bk, g+332)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if oY <= 0 {
		goto d7
	}
d8:
	oZ = *(*int32)(unsafe.Add(a, _consts[26]))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+60))
	f9 = *(*int32)(unsafe.Add(a, uint32(o0)+24))
	if 0 < f9 {
		goto d9
	}
	l = h
	ht = cu
	hu = v
ea:
	hv = *(*int32)(unsafe.Add(a, uint32(g)+276))
	if hv != 0 {
		goto eb
	}
ec:
	m.G0 = g + 464
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 57617972
	n = l + 160
	ra = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ra)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25677816
	du = *(*int32)(unsafe.Add(a, uint32(l+76)))
	if du == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	bI = Fn23270(m, du)
	a = m.M
	b = m.StepsLeft
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bI <= 1023 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bI
	hx = hw | -32
ef:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = du
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bI + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = 57617972
	o = l + 88
	rc = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rc)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	dv = *(*int32)(unsafe.Add(a, uint32(l+72)))
	if dv == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	bJ = Fn23270(m, dv)
	a = m.M
	b = m.StepsLeft
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bJ <= 1023 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bJ
	hz = hy | -32
ej:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dv
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bJ + 1
ek:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = hA
	dw = l + 300
	m.StepsLeft = b - 1
	Fn25802(m, n, o, hA, dw)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rf = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(l)+72))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = rh
	m.StepsLeft = b - 1
	ri = Fn23021(m, n)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = rk
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 57617982
	rl = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25677816
	dx = *(*int32)(unsafe.Add(a, uint32(l+68)))
	if dx == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	bK = Fn23270(m, dx)
	a = m.M
	b = m.StepsLeft
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bK <= 1023 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bK
	hC = hB | -32
en:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dx
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hC)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bK + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 57617994
	rn = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rn)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	dy = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	if dy == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	bL = Fn23270(m, dy)
	a = m.M
	b = m.StepsLeft
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bL <= 1023 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bL
	hE = hD | -32
er:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dy
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bL + 1
es:
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = 0
	m.StepsLeft = b - 1
	Fn25802(m, n, o, 1, dw)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rq = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = rs
	m.StepsLeft = b - 1
	rt = Fn23021(m, n)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rv
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 57618006
	rw = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25677816
	dz = *(*int32)(unsafe.Add(a, uint32(l+60)))
	if dz == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	bM = Fn23270(m, dz)
	a = m.M
	b = m.StepsLeft
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bM <= 1023 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bM
	hG = hF | -32
ev:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dz
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hG)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bM + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 57617994
	ry = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	dA = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if dA == 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	bN = Fn23270(m, dA)
	a = m.M
	b = m.StepsLeft
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bN <= 1023 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bN
	hI = hH | -32
ez:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dA
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bN + 1
eA:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = hJ
	m.StepsLeft = b - 1
	Fn25802(m, n, o, hJ, dw)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rB = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = rD
	m.StepsLeft = b - 1
	rE = Fn23021(m, n)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l)+60))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = rG
	m.StepsLeft = b - 1
	Fn22872(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = 16727
	*(*int32)(unsafe.Add(a, _consts[28])) = 16814
	dB = l
	dC = ht
	dD = hu
	goto o
ar:
	la = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(la)
	goto n
as:
	lc = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(lc)
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	goto n
au:
	lk = *(*int32)(unsafe.Add(a, uint32(W)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	m.StepsLeft = b - 1
	m.T0[ll].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	goto av
aw:
	ln = *(*int32)(unsafe.Add(a, uint32(X)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	m.StepsLeft = b - 1
	m.T0[lo].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto ax
ay:
	lq = *(*int32)(unsafe.Add(a, uint32(Z)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	m.StepsLeft = b - 1
	m.T0[lr].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto az
aA:
	lt = *(*int32)(unsafe.Add(a, uint32(ab)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	m.StepsLeft = b - 1
	m.T0[lu].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto aB
aC:
	lw = *(*int32)(unsafe.Add(a, uint32(ad)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	m.StepsLeft = b - 1
	m.T0[lx].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto aD
aE:
	lz = *(*int32)(unsafe.Add(a, uint32(af)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	m.StepsLeft = b - 1
	m.T0[lA].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	goto aF
aG:
	lC = *(*int32)(unsafe.Add(a, uint32(ao)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	m.StepsLeft = b - 1
	m.T0[lD].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	lF = Fn25918(m, eM)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, lF)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto aJ
b7:
	lY = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(lY)
	goto ca
b8:
	eO = eN&31 | aP<<5
	goto b9
cb:
	l5 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(l5)
	goto ce
cc:
	eR = eQ&31 | aQ<<5
	goto cd
cf:
	l7 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(l7)
	goto ci
cg:
	eT = eS&31 | aR<<5
	goto ch
cj:
	mh = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mh)
	goto cm
ck:
	eV = eU&31 | aS<<5
	goto cl
cn:
	mn = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mn)
	goto cq
co:
	eY = eX&31 | aT<<5
	goto cp
cr:
	mt = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mt)
	goto cu
cs:
	e1 = e0&31 | aU<<5
	goto ct
cv:
	mz = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mz)
	goto cy
cw:
	e4 = e3&31 | aV<<5
	goto cx
cz:
	mF = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mF)
	goto cC
cA:
	e7 = e6&31 | aW<<5
	goto cB
cD:
	mL = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mL)
	goto cG
cE:
	fa = e9&31 | aX<<5
	goto cF
cH:
	mR = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mR)
	goto cK
cI:
	fd = fc&31 | aY<<5
	goto cJ
cL:
	mY = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(mY)
	goto cO
cM:
	fh = fg&31 | aZ<<5
	goto cN
cP:
	m4 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m4)
	goto cS
cQ:
	fk = fj&31 | a0<<5
	goto cR
cT:
	na = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(na)
	goto cW
cU:
	fn = fm&31 | a1<<5
	goto cV
cX:
	ng = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ng)
	goto c0
cY:
	fq = fp&31 | a2<<5
	goto cZ
c1:
	nm = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nm)
	goto c4
c2:
	ft = fs&31 | a3<<5
	goto c3
c5:
	ns = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ns)
	goto c8
c6:
	fw = fv&31 | a4<<5
	goto c7
c9:
	ny = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ny)
	goto dc
da:
	fz = fy&31 | a5<<5
	goto db
dd:
	nF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nF)
	goto dg
de:
	fC = fB&31 | a6<<5
	goto df
dh:
	nL = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nL)
	goto dk
di:
	fF = fE&31 | a7<<5
	goto dj
dl:
	nR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nR)
	goto do
dm:
	fI = fH&31 | a8<<5
	goto dn
dp:
	nX = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nX)
	goto ds
dq:
	fL = fK&31 | a9<<5
	goto dr
dt:
	n3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n3)
	goto dw
du:
	fO = fN&31 | ba<<5
	goto dv
dx:
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n9)
	goto dA
dy:
	fR = fQ&31 | bb<<5
	goto dz
dB:
	of = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(of)
	goto dE
dC:
	fU = fT&31 | bc<<5
	goto dD
dF:
	oh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oh)
	goto dI
dG:
	fW = fV&31 | bd<<5
	goto dH
dJ:
	oq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oq)
	goto dM
dK:
	fY = fX&31 | be<<5
	goto dL
dN:
	os = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(os)
	goto dQ
dO:
	f0 = fZ&31 | bf<<5
	goto dP
dR:
	oB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oB)
	goto dU
dS:
	f2 = f1&31 | bg<<5
	goto dT
dV:
	oD = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oD)
	goto dY
dW:
	f4 = f3&31 | bh<<5
	goto dX
dZ:
	oM = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oM)
	goto d2
d0:
	f6 = f5&31 | bi<<5
	goto d1
d3:
	oO = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oO)
	goto d6
d4:
	f8 = f7&31 | bj<<5
	goto d5
d7:
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = 14264
	goto d8
d9:
	bl = bk
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+216)) = uint16(o1)
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = 25677816
	o2 = *(*int32)(unsafe.Add(a, _consts[26]))
	K = g + 212
	o3 = m.G0
	bm = o3 - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = -1
	if bl < 0 {
		goto F
	}
	ga = bl + 1
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(o2)+60))
	gc = 12
	gd = bm + gc
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	o4 = *(*int32)(unsafe.Add(a, uint32(gb)+28))
	c1 = ge * gc
	gf = ge
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = gf + 1
	if o4 <= c2 {
		c3 = 0
		goto eE
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gb)))
	gh = 12
	gi = c1 + gh
	o5 = *(*int32)(unsafe.Add(a, uint32(gg+c1+gh)))
	if o5 < 0 {
		c1 = gi
		gf = c2
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = c2
	c3 = gi + gg
eE:
	if c3 == 0 {
		goto F
	}
	gj = ga - 1
	if 0 < gj {
		ga = gj
		goto eC
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	m.StepsLeft = b - 1
	pb = Fn23027(m, K, pa)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
i:
	m.G0 = bm + 16
	c5 = 0
	pd = *(*int32)(unsafe.Add(a, uint32(g)+220))
	gm = int32(*(*int16)(unsafe.Add(a, uint32(g)+216)))
	if gm < c5 {
		goto eF
	}
	bn = gm >> 5
eG:
	c6 = 3
	pe = m.G0
	bo = pe - 16
	m.G0 = bo
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if gn&1 != 0 {
		bs = 255
		goto j
	}
	pf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c7 = base.I32_extend16_s(gn)
	if c7 < 0 {
		goto eH
	}
	bp = c7 >> 5
eI:
	if c5 < bp {
		goto eJ
	}
	c8 = bp
eK:
	gp = bp - c8
	if bn < gp {
		goto eL
	}
	gq = gp
eM:
	gr = 0
	if gr <= bn {
		goto eN
	}
	bq = gr
eO:
	pg = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c7&2 != 0 {
		goto eP
	}
	gs = pg
eQ:
	gt = c8<<1 + gs
	gu = 57617736
	if gt != gu {
		goto eR
	}
	if bq == c6 {
		goto G
	}
	bs = int32(uint32(bq-c6)>>24) | 1
j:
	m.G0 = bo + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 57617736
	if base.I32_extend8_s(bs) == 0 {
		goto H
	}
	ph = *(*int32)(unsafe.Add(a, _consts[26]))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+60))
	m.StepsLeft = b - 1
	gw = Fn22786(m, pi, K)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if gw != 0 {
		goto eS
	}
	c9 = 0
eT:
	if c9 <= 0 {
		goto H
	}
	bt = 0
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+152)) = uint16(pm)
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = 25677816
	pn = *(*int32)(unsafe.Add(a, _consts[26]))
	y = g + 148
	po = m.G0
	bu = po - 16
	m.G0 = bu
	pp = *(*int32)(unsafe.Add(a, uint32(pn)+60))
	m.StepsLeft = b - 1
	gx = Fn22786(m, pp, g+212)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if gx == 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = -1
	if bt < 0 {
		goto I
	}
	gA = bt + 1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gx)))
	gC = 12
	gD = bu + gC
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	pv = *(*int32)(unsafe.Add(a, uint32(gB)+28))
	db = gE * gC
	gF = gE
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = gF + 1
	if pv <= dc {
		dd = 0
		goto eY
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gB)))
	gH = 12
	gI = db + gH
	pw = *(*int32)(unsafe.Add(a, uint32(gG+db+gH)))
	if pw < 0 {
		db = gI
		gF = dc
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = dc
	dd = gI + gG
eY:
	if dd == 0 {
		goto I
	}
	gJ = gA - 1
	if 0 < gJ {
		gA = gJ
		goto eW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	m.StepsLeft = b - 1
	pC = Fn23027(m, y, pB)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
b:
	m.G0 = bu + 16
	pE = *(*int32)(unsafe.Add(a, uint32(g)+276))
	m.StepsLeft = b - 1
	pF = Fn22786(m, pE, y)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(g)+276))
	m.StepsLeft = b - 1
	df = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if df != 0 {
		goto eZ
	}
e0:
	m.StepsLeft = b - 1
	Fn22791(m, pH, df, 1, g+332)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	bv = int32(*(*int16)(unsafe.Add(a, uint32(g)+152)))
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gM
	pM = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if bv&2 != 0 {
		goto e1
	}
	gN = pM
e2:
	if bv&17 != 0 {
		goto e3
	}
	gO = gN
e4:
	pN = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if bv < 0 {
		goto e5
	}
	aq = bv >> 5
e6:
	bw = gO
	ar = aq
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar < 0 {
		goto e8
	}
	if ar == 0 {
		goto e9
	}
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	gQ = ar - 1
	bx = pO
fa:
	if uint32(bx) <= 127 {
		goto fb
	}
fc:
	dg = 0
J:
	if dg == 0 {
		goto c
	}
	by = g + 148
	gR = 0
	bz = g + 336
	gS = 128
	pQ = m.G0
	bA = pQ - 16
	m.G0 = bA
	gT = 0
	if base.B2i32(bz == gT)|0 == gT {
		goto fd
	}
fe:
	m.G0 = bA + 16
	pU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+463)) = uint8(pU)
	m.StepsLeft = b - 1
	pV = Fn25735(m, bz, g+84, 1, g+20)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if pV != 1 {
		goto c
	}
	pX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 0 < pX {
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if gY == -1 {
		goto c
	}
	dj = 0
	pY = *(*int32)(unsafe.Add(a, _consts[26]))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+60))
	m.StepsLeft = b - 1
	gZ = Fn22786(m, pZ, g+212)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if gZ == 0 {
		bD = dj
		goto K
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.StepsLeft = b - 1
	g0 = Fn22786(m, p1, by)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if g0 == 0 {
		bD = dj
		goto K
	}
	g1 = dj
	dk = g0
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = 1
	g3 = g1 + dk&g2
	g4 = int32(uint32(dk) >> (uint(g2) % 32))
	if g4 != 0 {
		g1 = g3
		dk = g4
		goto ff
	}
	bD = g3
K:
	if bD <= 0 {
		goto c
	}
	dl = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p3 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+340)) = uint16(p3)
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = 25677816
	dm = g + 148
	t = g + 336
	g5 = *(*int32)(unsafe.Add(a, _consts[26]))
	p4 = *(*int32)(unsafe.Add(a, uint32(g5)+60))
	m.StepsLeft = b - 1
	g6 = Fn22786(m, p4, g+212)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if g6 == 0 {
		goto fh
	}
	qa = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.StepsLeft = b - 1
	g9 = Fn22786(m, qa, dm)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if g9 == 0 {
		goto L
	}
	as = 0
	bE = 0
	do = g9
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do&1 != 0 {
		goto fj
	}
	hb = bE
fk:
	hc = 1
	hd = int32(uint32(do) >> (uint(hc) % 32))
	if hd != 0 {
		as = as + hc
		bE = hb
		do = hd
		goto fi
	}
L:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if he&1 != 0 {
		goto fl
	}
	qj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dq = base.I32_extend16_s(he)
	if dq < 0 {
		goto fm
	}
	hf = dq >> 5
fn:
	if hf == 0 {
		goto d
	}
	qk = dq & 30
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(qk)
d:
	ql = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+88)) = uint16(ql)
	hg = 25677816
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = hg
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57617736
	L = g + 20
	qm = 8
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qm)
	*(*int32)(unsafe.Add(a, uint32(L))) = hg
	dr = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if dr == 0 {
		goto fo
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(dr+6))))
	if qo != 0 {
		goto fp
	}
	qq = 104
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = dr
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qq)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 4
M:
	hh = g + 84
	m.StepsLeft = b - 1
	Fn25801(m, L, dm, t, hh)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qs = Fn23021(m, L)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = qu
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = 0
	m.StepsLeft = b - 1
	ds = Fn21882(m, 148)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if ds != 0 {
		goto fq
	}
	qO = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if 0 < qO {
		goto N
	}
fr:
	qP = m.G0
	bH = qP - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = 0
	qQ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn25921(m, qQ, ds, 1, bH+12)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.G0 = bH + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 57617744
	N = g + 20
	qS = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(N))) = 25677816
	dt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dt == 0 {
		goto fs
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(dt+8))))
	if qU != 0 {
		goto ft
	}
	qW = 136
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dt
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qW)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 5
O:
	m.StepsLeft = b - 1
	Fn26019(m, g+148, N, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qY = Fn23021(m, N)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = q0
N:
	m.StepsLeft = b - 1
	q1 = Fn23021(m, g+84)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q3 = Fn23021(m, g+336)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	hq = dl + 1
	if bD != hq {
		dl = hq
		goto fg
	}
c:
	m.StepsLeft = b - 1
	q5 = Fn23021(m, g+148)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	hr = bt + 1
	if hr != c9 {
		bt = hr
		goto eU
	}
H:
	m.StepsLeft = b - 1
	q7 = Fn23021(m, g+212)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	hs = bl + 1
	if hs != f9 {
		bl = hs
		goto eB
	}
	l = h
	ht = cu
	hu = v
	goto ea
F:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if gk&1 != 0 {
		goto fu
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c4 = base.I32_extend16_s(gk)
	if c4 < 0 {
		goto fv
	}
	gl = c4 >> 5
fw:
	if gl == 0 {
		goto i
	}
	o9 = c4 & 30
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(o9)
	goto i
fu:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if o6&1 != 0 {
		goto fx
	}
fy:
	goto i
fx:
	o7 = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(o7)
	goto fy
fv:
	gl = o8
	goto fw
eF:
	bn = pd
	goto eG
eH:
	bp = pf
	goto eI
eJ:
	c8 = c5
	goto eK
eL:
	gq = bn
	goto eM
eN:
	bq = gq
	goto eO
G:
	bs = 0
	goto j
eP:
	gs = g + 218
	goto eQ
eR:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = br
	m.StepsLeft = b - 1
	gv = Fn23250(m, gt, bq, gu, c6, 65536, br, br, bo+12)
	a = m.M
	b = m.StepsLeft
	if gv == br {
		goto G
	}
	bs = int32(uint32(gv)>>24) | 1
	goto j
eS:
	pk = *(*int32)(unsafe.Add(a, uint32(gw)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+24))
	c9 = pl
	goto eT
eV:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if gy&1 != 0 {
		goto fz
	}
	pt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	da = base.I32_extend16_s(gy)
	if da < 0 {
		goto fA
	}
	gz = da >> 5
fB:
	if gz == 0 {
		goto b
	}
	pu = da & 30
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pu)
	goto b
fz:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if pr&1 != 0 {
		goto fC
	}
fD:
	goto b
fC:
	ps = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(ps)
	goto fD
fA:
	gz = pt
	goto fB
I:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if gK&1 != 0 {
		goto fE
	}
	pz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	de = base.I32_extend16_s(gK)
	if de < 0 {
		goto fF
	}
	gL = de >> 5
fG:
	if gL == 0 {
		goto b
	}
	pA = de & 30
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pA)
	goto b
fE:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if px&1 != 0 {
		goto fH
	}
fI:
	goto b
fH:
	py = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(py)
	goto fI
fF:
	gL = pz
	goto fG
eZ:
	m.StepsLeft = b - 1
	pJ = Fn23015(m, df, y)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto e0
e1:
	gN = g + 154
	goto e2
e3:
	gO = gM
	goto e4
e5:
	aq = pN
	goto e6
e8:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if gP != 0 {
		gQ = ar
		bx = gP
		goto fa
	}
	dg = 1
	goto J
e9:
	dg = 1
	goto J
fb:
	pP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>3)&8188)+uint32(_consts[29])))
	if int32(uint32(pP)>>(uint(bx)%32))&1 != 0 {
		bw = bw + 2
		ar = gQ
		goto e7
	}
	goto fc
fd:
	pR = *(*int32)(unsafe.Add(a, uint32(by)+8))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if dh < 0 {
		goto fJ
	}
	bB = dh >> 5
fK:
	if gR < bB {
		goto fL
	}
	di = bB
fM:
	gU = bB - di
	if aq < gU {
		goto fN
	}
	gV = gU
fO:
	gW = 0
	if gW <= aq {
		goto fP
	}
	bC = gW
fQ:
	if bC <= gS {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 0
	m.StepsLeft = b - 1
	pT = Fn23285(m, bz, gS, bC, bA+12)
	a = m.M
	b = m.StepsLeft
	goto fe
fJ:
	bB = pR
	goto fK
fL:
	di = gR
	goto fM
fN:
	gV = aq
	goto fO
fP:
	bC = gV
	goto fQ
fR:
	pS = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if dh&2 != 0 {
		goto fT
	}
	gX = pS
fU:
	m.StepsLeft = b - 1
	Fn22807(m, di<<1+gX, bz, bC)
	a = m.M
	b = m.StepsLeft
	goto fS
fT:
	gX = g + 154
	goto fU
fh:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if g7&1 != 0 {
		goto fV
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dn = base.I32_extend16_s(g7)
	if dn < 0 {
		goto fW
	}
	g8 = dn >> 5
fX:
	if g8 == 0 {
		goto d
	}
	p9 = dn & 30
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(p9)
	goto d
fV:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if p6&1 != 0 {
		goto fY
	}
fZ:
	goto d
fY:
	p7 = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(p7)
	goto fZ
fW:
	g8 = p8
	goto fX
fj:
	if dl != bE {
		hb = bE + 1
		goto fk
	}
	ha = g5 + 116
	dp = 0
	if as < dp {
		bF = dp
		goto P
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if qc <= as {
		bF = dp
		goto P
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(qd+as<<2)))
	bF = qe
P:
	if bF == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	qf = Fn23027(m, t, bF)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	goto d
fl:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if qh&1 != 0 {
		goto f0
	}
f1:
	goto d
f0:
	qi = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(qi)
	goto f1
fm:
	hf = qj
	goto fn
fo:
	qn = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qn)
	goto M
fp:
	qp = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qp)
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	goto M
fq:
	hi = g + 332
	qw = m.G0
	bG = qw - 16
	m.G0 = bG
	m.StepsLeft = b - 1
	S = Fn25996(m, ds, hh, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = gY
	qy = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+84)) = uint16(qy)
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(S))) = 57617640
	m.StepsLeft = b - 1
	hj = Fn22778(m, 15184, 14311, 0, 7, hi)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = hj
	qA = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 0 < qA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(hj)+20)) = 17013
	hk = S + 80
	m.StepsLeft = b - 1
	qB = Fn23027(m, hk, dm)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hl = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if hl < 0 {
		goto f2
	}
	hm = hl >> 5
f3:
	if hm <= 0 {
		goto Q
	}
	qE = 47
	*(*uint16)(unsafe.Add(a, uint32(bG)+14)) = uint16(qE)
	m.StepsLeft = b - 1
	qF = Fn23002(m, hk, bG+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	hn = 0
	qH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ho = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ho < hn {
		goto f4
	}
	hp = ho >> 5
f5:
	m.StepsLeft = b - 1
	qI = Fn23059(m, qF, t, hn, hp)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
Q:
	m.G0 = bG + 16
	qK = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if qK <= 0 {
		goto fr
	}
	qL = *(*int32)(unsafe.Add(a, uint32(S)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	m.StepsLeft = b - 1
	m.T0[qM].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto N
f2:
	hm = qD
	goto f3
f4:
	hp = qH
	goto f5
fs:
	qT = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qT)
	goto O
ft:
	qV = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qV)
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	goto O
eb:
	m.StepsLeft = b - 1
	Fn22781(m, hv)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	goto ec
ed:
	rb = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rb)
	goto eg
ee:
	hx = hw&31 | bI<<5
	goto ef
eh:
	rd = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rd)
	goto ek
ei:
	hz = hy&31 | bJ<<5
	goto ej
el:
	rm = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rm)
	goto eo
em:
	hC = hB&31 | bK<<5
	goto en
ep:
	ro = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ro)
	goto es
eq:
	hE = hD&31 | bL<<5
	goto er
et:
	rx = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rx)
	goto ew
eu:
	hG = hF&31 | bM<<5
	goto ev
ex:
	rz = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rz)
	goto eA
ey:
	hI = hH&31 | bN<<5
	goto ez
}
