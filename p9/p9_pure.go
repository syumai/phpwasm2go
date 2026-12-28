package p9

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p3"
	"unsafe"
)

func Fn286(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, jO, c, W, ar, ej, ek, el, B, a2, as, em, a3, ch, en, C int32
	var f, a4, N, O, ci, cj, ck, eo, jP, ep, a5, eq, jQ, cl, a6, a7 int32
	var er, es, et, eu, at, X, au, ev, jR, cm, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, cn, av, a8, co, a9, cp, cq, cr, cs, ct int32
	var ba, cu, aw, cv, Y, cw, ax, cx, cy, cz, eI, cA, eJ, cB, Z, cC int32
	var P, aa, jS, eK, eL, eM, eN, cD, eO, cE, cF, cG, eP, eQ, eR, eS int32
	var eT, eU, jT, eV, eW, cH, cI, u, ay, Q, l, D, bb, bc, az, aA int32
	var bd, cJ, eX, eY, jU, eZ, cK, e0, aB, be, jV, bf, bg, e1, e2, cL int32
	var e3, cM, e4, R, aC, aD, e5, e6, e7, q, e8, cN, e9, fa, G, H int32
	var fb, fc, fd, aE, bh, fe, ff, aF, fg, fh, fi, fj, bi, bj, bk, ab int32
	var fk, cO, o, I, E, cP, fl, fm, aG, J, fn, fo, fp, jW, K, fq int32
	var aH, jX, fr, fs, cQ, cR, cS, ft, jY, cT, cU, cV, fu, jZ, S, aI int32
	var F, cW, j0, cX, cY, fv, bl, j1, fw, fx, cZ, fy, j2, fz, j3, fA int32
	var fB, fC, fD, fE, fF, fG, c0, p, c1, aJ, j4, bm, fH, bn, j5, c2 int32
	var j6, j7, fI, c3, T, j8, fJ, j9, ac, ad, ka, fK, fL, fM, fN, bo int32
	var aK, fO, c4, aL, aM, bp, c5, c6, c7, c8, fP, bq, fQ, fR, kb, kc int32
	var kd, fS, fT, ke, c9, da, kf, kg, h, kh, ki, db, fU, kj, kk, i int32
	var fV, kl, km, e, d, kn, n, ko, fW, fX, aN, fY, fZ, f0, f1, f2 int32
	var br, kp, f3, bs, kq, dc, dd, kr, ks, bt, kt, ku, f4, f5, aO, f6 int32
	var f7, f8, f9, ga, gb, ae, gc, gd, ge, gf, de, df, kv, gg, af, gh int32
	var dg, gi, gj, kw, gk, kx, gl, dh, gm, di, dj, aP, ag, ky, gn, gp int32
	var gq, kz, bu, dk, dl, gr, kA, gs, dm, dn, do, gt, dp, dq, aQ, ah int32
	var kB, gu, gv, gw, kC, bv, dr, ds, gx, kD, gy, dt, du, kE, kF, kG int32
	var kH, dv, gz, gA, gB, ai, gC, gD, gE, gF, gG, gH, dw, gI, gJ, v int32
	var gK, gL, kI, gM, gN, kJ, gO, gP, kK, gQ, gR, kL, kM, kN, kO, gS int32
	var gT, gU, gV, bw, bx, r, j, s, gW, gX, kP, gY, gZ, kQ, g0, g1 int32
	var kR, g2, g3, kS, g4, g5, kT, aR, g6, kU, kV, kW, kX, kY, g7, kZ int32
	var g8, g9, dx, dy, k0, k1, by, ha, bz, hb, hc, aS, dz, k2, k3, k4 int32
	var k5, k6, bA, aj, aT, k7, bB, k8, k9, la, hd, he, hf, hg, hh, lb int32
	var lc, t, hi, ld, le, k, hj, lf, hk, bC, hl, dA, hm, hn, ho, dB int32
	var dC, lg, hp, dD, hq, bD, dE, hr, hs, lh, bE, bF, li, bG, lj, bH int32
	var dF, ht, hu, hv, hw, lk, bI, dG, ll, aU, w, lm, hx, ln, hy, bJ int32
	var hz, dH, hA, hB, hC, dI, dJ, lo, hD, dK, hE, bK, dL, hF, hG, lp int32
	var bL, bM, lq, bN, lr, bO, dM, hH, hI, hJ, hK, ls, bP, dN, lt, bQ int32
	var hL, hM, hN, dO, dP, U, aV, lu, hO, lv, lw, x, lx, hP, ly, hQ int32
	var bR, hR, dQ, hS, hT, hU, dR, dS, lz, hV, dT, hW, bS, dU, hX, hY int32
	var lA, bT, bU, lB, bV, lC, bW, dV, hZ, h0, h1, h2, lD, bX, dW, lE int32
	var bY, bZ, dX, y, dY, lF, h3, lG, lH, h4, z, lI, h5, lJ, h6, b0 int32
	var h7, dZ, h8, h9, ia, d0, d1, lK, ib, d2, ic, b1, d3, id, ie, lL int32
	var b2, b3, lM, b4, lN, b5, d4, ig, ih, ii, ij, lO, b6, d5, lP, b7 int32
	var lQ, lR, L, A, ik, il, lS, im, in, lT, io, b8, lU, ip, lV, iq int32
	var lW, ir, is, lX, it, iu, lY, iv, iw, b9, ca, cb, cc, cd, aW, aX int32
	var aY, aZ, a0, ak, V, al, am, an, ix, iy, lZ, iz, iA, l2, iB, iC int32
	var l3, iD, iE, l4, iF, iG, l5, ce, cf int32
	var d6, l6, d7, ao, l7, l8, l9, ma, ap, mb, iH, iI, a1, mc, iJ, md float64
	var me, iK, mf, iL, iM, aq, mg, iN, mh, iO, d8, cg, iP, iQ, iR, iS float64
	var iT, iU, iV, mi, mj, d9, mk, ea, iW, ml, mm, iX, mn, mo, eb, iY float64
	var mp, mq, iZ, mr, ms, i0, i1, ec, mt, i2, i3, ed, ee, mu, mv, ef float64
	var eg, eh, mw, mx, i4, i5 float64
	var i6, i7, i8, i9, ja, jb, jc, my, jd, je, ei, jf, jg, jh, ji, jj int64
	var jk, mz, mA, jl, jm, jn, jo, mB, mC, jp, jq, jr, js, mD, mE, jt int64
	var ju, jv, jw, mF, mG, jx, jy, jz, jA, mH, mI, jB, jC, jD, jE, mJ int64
	var mK, jF, jG, jH, jI, mL, mM, jJ, jK, jL, jM, mN, mO, jN int64
	_, _, _, _, _ = jS, jX, j4, ka, k7
	g = 0
	jO = m.G0
	c = jO - 96
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	W = l0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch ar {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8:
		B = ar
		a2 = W
		as = g
		goto E
	case 9, 10, 11, 12, 13:
		goto F
	default:
	}
	if ar == 32 {
		goto F
	}
	switch ar - 43 {
	case 0:
		goto aG
	default:
		B = ar
		a2 = W
		as = g
	case 2:
		goto aH
	}
E:
	if B != 48 {
		goto aI
	}
	em = a2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = em + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ch == 48 {
		em = a3
		goto aJ
	}
	if ch != 0 {
		en = ch
		C = a3
		goto G
	}
	ce = a3
	cf = as
o:
	if l1 != 0 {
		goto aK
	}
aL:
	i4 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	m.G0 = c + 96
	if cf != 0 {
		goto aM
	}
	i5 = i4
aN:
	m.StepsLeft = b
	return i5
n:
	ce = l0
	cf = 0
	goto o
F:
	W = W + 1
	goto aF
H:
	ek = W + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el != 0 {
		B = el
		a2 = ek
		as = ej
		goto E
	}
	goto n
aH:
	ej = 1
	goto H
aG:
	ej = 0
	goto H
G:
	f = g
	a4 = en
	N = g
	O = g
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = base.I32_extend8_s(a4)
	if uint32((a4-48)&255) <= 9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	ep = f + C
	a5 = g
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = ep + a5
	if uint32(eq) <= uint32(C) {
		goto I
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(eq-1))))
	if jQ != 48 {
		goto I
	}
	a5 = a5 - 1
	goto aQ
aI:
	en = B
	C = a2
	goto G
aP:
	if uint32(f) <= 8 {
		goto aR
	}
	if 16 < uint32(f) {
		cj = N
		ck = O
		goto J
	}
	cj = N*10 + ci - 48
	ck = O
J:
	eo = 1
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(f+C+eo))))
	f = f + eo
	a4 = jP
	N = cj
	O = ck
	goto aO
aR:
	cj = N
	ck = O*10 + ci - 48
	goto J
aS:
	cl = 0 - a5
	if a4&255 != 46 {
		goto aT
	}
	a6 = 1
	a7 = f + a6
	er = a7 + C
	es = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	if f != 0 {
		goto aU
	}
	eu = f + C
	at = es
	X = g
	au = f ^ -1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 48 {
		goto aW
	}
	cm = eu + X + 1
	if 8 < uint32(at-49) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	ew = 1
	ex = au + ew
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ex
	ey = 0
	ez = ew
	eA = at
	eB = cm
	eC = ey
	eD = X
	eE = cm
	eF = au
	eG = ex
	eH = ey
aY:
	av = ez
	co = eA
	cp = N
	cr = eB
	ct = er
	cu = O
	cv = eC
	cw = eH
	cx = eD
	cz = cl
	cn = av
	a8 = co
	a9 = cp
	cq = cr
	cs = ct
	ba = cu
	aw = cv
	Y = cw
	ax = cx
	cy = cz
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto aZ
	}
	eI = aw + 1
	cA = a8 - 48
	if cA == 0 {
		goto a0
	}
	eJ = 0
	if eJ < aw {
		goto a1
	}
	cB = eJ
a2:
	Z = Y
	cC = cB
	P = a9
	aa = ba
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cC != 0 {
		goto a4
	}
	cD = cB + Y
	if cD <= 8 {
		goto a5
	}
	eO = 0
	if 16 < uint32(cD) {
		cE = P
		cF = aa
		cG = eO
		goto L
	}
	cE = P*10 + cA
	cF = aa
	cG = eO
L:
	eP = cE
	eQ = cF
	eR = cG
	eS = cD + 1
	eT = eI + ax
	eU = 0
a6:
	jT = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	av = 0
	co = jT
	cp = eP
	ct = cq + 1
	cu = eQ
	cv = eR
	cw = eS
	cx = eT
	cz = eU
	cn = av
	a8 = co
	a9 = cp
	cs = ct
	ba = cu
	aw = cv
	Y = cw
	ax = cx
	cy = cz
	goto K
I:
	goto aS
p:
	if cH&-33 != 69 {
		goto a7
	}
	if base.B2i32(B == 48)|l|Q == 0 {
		goto n
	}
	cJ = 1
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	switch eX - 43 {
	case 0:
		eY = cJ
		goto M
	default:
		eZ = u + cJ
		cK = eX
		e0 = cJ
	case 2:
		goto a8
	}
a9:
	if 9 < uint32((cK-48)&255) {
		goto ba
	}
	aB = eZ
	be = cK
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be&255 == 48 {
		goto bc
	}
	if 8 < uint32((be-49)&255) {
		goto bd
	}
	bf = 1
	bg = (be - 48) & 255
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = aB + bf
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if uint32((e2-48)&255) <= 9 {
		goto bf
	}
	cL = 19999
	if cL <= bg {
		goto bg
	}
	e3 = bg
bh:
	if 8 < bf {
		goto bi
	}
	cM = e3
bj:
	if e0 != 0 {
		goto bk
	}
	e4 = 0 - cM
bl:
	R = u
	aC = e1
	aD = e4
q:
	if l == 0 {
		goto bm
	}
	d6 = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d6
	q = aD - bc
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	e8 = 17
	if e8 <= l {
		goto bn
	}
	cN = l
bo:
	if 10 <= l {
		goto bp
	}
	ao = d6
bq:
	if q == 0 {
		goto c
	}
	if 0 < q {
		goto br
	}
	if uint32(q) < 4294967274 {
		ap = ao
		goto r
	}
	ma = *(*float64)(unsafe.Add(a, uint32(8597840-q<<3)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_div(ao, ma)
c:
	ce = aC
	cf = as
	goto o
aT:
	cH = ci
	cI = N
	u = ep
	ay = O
	Q = 0
	l = f
	D = C
	bb = f
	bc = g
	az = f
	aA = g
	bd = cl
	goto p
aU:
	et = 0
	ez = et
	eA = es
	eB = g
	eC = et
	eD = g
	eE = C
	eF = f
	eG = a7
	eH = f
	goto aY
aW:
	ev = 1
	jR = int32(*(*int8)(unsafe.Add(a, uint32(eu+X+2))))
	at = jR
	X = X + ev
	au = au - ev
	goto aV
aX:
	cH = at
	cI = N
	u = cm
	ay = O
	Q = X
	l = g
	D = C
	bb = f
	bc = g
	az = a7
	aA = a6
	bd = cl
	goto p
bs:
	av = 1
	cr = cs
	cn = av
	cq = cr
	goto K
bt:
	if ax < 0 {
		goto bu
	}
	eV = ax
bv:
	if Y < 0 {
		goto bw
	}
	eW = Y
bx:
	cH = a8
	cI = a9
	u = cs
	ay = ba
	Q = aw
	l = eW
	D = eE
	bb = eF
	bc = eV
	az = eG
	aA = a6
	bd = cy
	goto p
aZ:
	if 9 < uint32(a8-48) {
		goto bt
	}
	goto bs
a0:
	eP = a9
	eQ = ba
	eR = eI
	eS = Y
	eT = ax
	eU = cy
	goto a6
a1:
	cB = aw
	goto a2
a4:
	jS = base.B2i32(Z < 9)
	if Z < 9 {
		goto by
	}
	eK = aa
bz:
	if Z < 17 {
		goto bA
	}
	eL = P
bB:
	if Z < 9 {
		goto bC
	}
	eM = eL
bD:
	eN = 1
	Z = Z + eN
	cC = cC - eN
	P = eM
	aa = eK
	goto a3
by:
	eK = aa * 10
	goto bz
bA:
	eL = P * 10
	goto bB
bC:
	eM = P
	goto bD
a5:
	cE = P
	cF = aa*10 + cA
	cG = 0
	goto L
bu:
	eV = 17
	goto bv
bw:
	eW = 17
	goto bx
a7:
	R = l0
	aC = u
	aD = g
	goto q
M:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	eZ = u + 2
	cK = jU
	e0 = eY
	goto a9
a8:
	eY = 0
	goto M
ba:
	R = u
	aC = u
	aD = g
	goto q
bc:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	aB = aB + 1
	be = jV
	goto bb
bd:
	R = u
	aC = aB
	aD = g
	goto q
bf:
	bf = bf + 1
	bg = bg*10 + e2 - 48
	goto be
bg:
	e3 = cL
	goto bh
bi:
	cM = cL
	goto bj
bk:
	e4 = cM
	goto bl
bm:
	e5 = base.B2i32(B == 48) | base.B2i32(Q != 0)
	if e5 != 0 {
		goto bE
	}
	e6 = R
bF:
	if e5 != 0 {
		goto bG
	}
	e7 = 0
bH:
	ce = e6
	cf = e7
	goto o
bE:
	e6 = aC
	goto bF
bG:
	e7 = as
	goto bH
bn:
	cN = e8
	goto bo
r:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = G
	H = q + (l - cN)
	if G < H {
		goto bI
	}
	if 0 <= H {
		o = G
		goto d
	}
	aF = 0 - H
	fg = aF & 15
	if fg != 0 {
		goto bJ
	}
	iM = ap
bK:
	fh = int32(uint32(aF) >> 4)
	if fh == 0 {
		o = G
		goto d
	}
	if 511 < uint32(aF) {
		cO = H
		goto N
	}
	if 256 <= uint32(aF) {
		goto bL
	}
	fj = G
bM:
	bi = 8598080
	bj = fh
	aq = iM
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj != 0 {
		goto bO
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = aq
	if 256 <= uint32(aF) {
		goto bP
	}
	fk = bi
	iO = aq
bQ:
	if base.F64_ne(iO, float64(0)) != 0 {
		o = fj
		goto d
	}
	cO = fk
N:
	b9 = cO
	ca = 0
	cb = R
	cc = Q
	cd = B
s:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	ak = b9
	V = ca
	al = cb
	am = cc
	an = cd
bR:
	if V == 0 {
		goto c
	}
	if al != 0 {
		goto bS
	}
O:
	if an != 0 {
		goto bT
	}
P:
	if ak != 0 {
		goto bU
	}
Q:
	if V != 0 {
		goto bV
	}
R:
	if am != 0 {
		goto bW
	}
S:
	goto c
bp:
	l6 = *(*float64)(unsafe.Add(a, uint32(cN<<3)+uint32(_consts[0])))
	d7 = base.F64_add(base.F64_mul(l6, d6), base.F64_convert_i32_u(cI))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d7
	if 15 < uint32(l) {
		ap = d7
		goto r
	}
	ao = d7
	goto bq
br:
	if uint32(q) <= 22 {
		goto bX
	}
	if 37-l < q {
		ap = ao
		goto r
	}
	e9 = 15 - l
	fa = 3
	l8 = *(*float64)(unsafe.Add(a, uint32(e9<<(uint(fa)%32))+uint32(_consts[1])))
	l9 = *(*float64)(unsafe.Add(a, uint32((q-e9)<<(uint(fa)%32))+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(base.F64_mul(l8, ao), l9)
	goto c
bX:
	l7 = *(*float64)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(l7, ao)
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405312
	ak = aW
	V = aX
	al = aY
	am = aZ
	an = a0
	goto bR
d:
	if f != 0 {
		goto bY
	}
	I = l
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	E = l - bd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	if l < 41 {
		goto b0
	}
	cP = 18
	if cP <= I {
		goto b1
	}
	fl = aA | cP
b2:
	fm = 19
	aG = fl
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = fm - 1
	if aG < bb {
		goto b4
	}
	fn = bb
b5:
	if az < aG {
		goto b6
	}
	fo = fn
b7:
	fp = fo - 1
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(D+fp))))
	if jW == 48 {
		fm = J
		aG = fp
		goto b3
	}
	if I < J {
		goto b8
	}
	K = J
b9:
	fq = l + aD - bc - J
	if 8 < J {
		S = fq
		aI = K
		F = J
		cW = ay
		goto t
	}
	aH = 0
	jX = base.B2i32(aH < K)
	if aH < K {
		goto ca
	}
	fr = aH
cb:
	if aH < K {
		goto cc
	}
	fs = 0
cd:
	cQ = fr
	cR = aH
	cS = D
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ != 0 {
		goto cf
	}
	cT = D + az
	cU = cR
	cV = fs
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J <= cV {
		S = fq
		aI = K
		F = J
		cW = cU
		goto t
	}
	fu = 1
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	cT = cT + fu
	cU = jZ + cU*10 - 48
	cV = cV + fu
	goto cg
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fe + 55574528
	o = G
	goto d
bI:
	fb = H & 15
	if fb != 0 {
		goto ci
	}
	iI = ap
cj:
	fc = H & 2147483632
	if fc == 0 {
		o = G
		goto d
	}
	fd = 0
	if 309 <= uint32(fc) {
		aW = H
		aX = fd
		aY = R
		aZ = Q
		a0 = B
		goto g
	}
	aE = int32(uint32(H) >> 4)
	bh = 8598032
	a1 = iI
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(aE) {
		goto cl
	}
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = a1
	i6 = 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a1))>>(uint(i6)%64))) - 55574528
	md = *(*float64)(unsafe.Add(a, uint32(bh)))
	me = *(*float64)(unsafe.Add(a, uint32(c)+56))
	iK = base.F64_mul(md, me)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iK
	fe = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(iK)) >> (uint(i6) % 64)))
	ff = fe & 2146435072
	if 2090860544 < uint32(ff) {
		aW = aE
		aX = fd
		aY = R
		aZ = Q
		a0 = B
		goto g
	}
	if uint32(ff) < 2089811969 {
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	o = G
	goto d
ci:
	mb = *(*float64)(unsafe.Add(a, uint32(fb<<3)+uint32(_consts[1])))
	iH = base.F64_mul(mb, ap)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iH
	iI = iH
	goto cj
cl:
	if aE&1 != 0 {
		goto cm
	}
	iJ = a1
cn:
	aE = int32(uint32(aE) >> 1)
	bh = bh + 8
	a1 = iJ
	goto ck
cm:
	mc = *(*float64)(unsafe.Add(a, uint32(bh)))
	iJ = base.F64_mul(mc, a1)
	goto cn
bJ:
	mf = *(*float64)(unsafe.Add(a, uint32(fg<<3)+uint32(_consts[1])))
	iL = base.F64_div(ap, mf)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iL
	iM = iL
	goto bK
bL:
	fi = 106
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fi
	fj = fi
	goto bM
bO:
	if bj&1 != 0 {
		goto co
	}
	iN = aq
cp:
	bi = bi + 8
	bj = int32(uint32(bj) >> 1)
	aq = iN
	goto bN
co:
	mg = *(*float64)(unsafe.Add(a, uint32(bi)))
	iN = base.F64_mul(mg, aq)
	goto cp
bP:
	i7 = base.I64_reinterpret_f64(aq)
	bk = base.I32_wrap_i64(int64(uint64(i7) >> 32))
	ab = int32(uint32(bk)>>20) & 2047
	if 106 < uint32(ab) {
		goto u
	}
	if uint32(ab) <= 75 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = base.I32_wrap_i64(i7) & (int32(-1) << (uint(107-ab) % 32))
u:
	mh = *(*float64)(unsafe.Add(a, uint32(c)+56))
	fk = bk
	iO = mh
	goto bQ
cq:
	if uint32(ab) < 53 {
		cO = bk
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if !(uint32(ab) <= 54) {
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(-1) << (uint(75-ab) % 32) & bk
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
	goto u
bY:
	I = f
	goto bZ
t:
	j0 = base.I32_div_s(F+8, int32(9))
	cX = 1
	cY = 0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cX < j0 {
		goto cs
	}
	m.StepsLeft = b - 1
	bl = Fn287(m, cY)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = cW
	if 10 <= aI {
		goto ct
	}
	fD = 9
	fE = fD
	fF = bl
	fG = D + aA + fD
cu:
	c0 = fE
	p = fF
	c1 = fG
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= c0 {
		goto cw
	}
	kM = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	m.StepsLeft = b - 1
	kN = Fn288(m, p, 10, kM-48)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	c0 = c0 + 1
	p = kN
	c1 = c1 + 1
	goto cv
b0:
	S = q
	aI = I
	F = l
	cW = ay
	goto t
b1:
	fl = cP
	goto b2
b4:
	fn = aG
	goto b5
b6:
	fo = aG
	goto b7
b8:
	K = I
	goto b9
ca:
	fr = K
	goto cb
cc:
	fs = K
	goto cd
cf:
	ft = 1
	jY = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	cQ = cQ - ft
	cR = jY + cR*10 - 48
	cS = cS + ft
	goto ce
cs:
	fv = 1
	cX = cX << (uint(fv) % 32)
	cY = cY + fv
	goto cr
a:
	m.StepsLeft = b
	return float64(0)
ct:
	fw = 9
	fx = bl
	cZ = D + fw
	fy = aI - fw
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	m.StepsLeft = b - 1
	fz = Fn288(m, fx, 10, j2-48)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fA = 1
	fB = cZ + fA
	fC = fy - fA
	if fC != 0 {
		fx = fz
		cZ = fB
		fy = fC
		goto cx
	}
	fE = aI
	fF = fz
	fG = fB + aA
	goto cu
b:
	if h != 0 {
		goto cy
	}
T:
	if i != 0 {
		goto cz
	}
U:
	if e != 0 {
		goto cA
	}
V:
	if p != 0 {
		goto cB
	}
W:
	if j != 0 {
		goto cC
	}
X:
	if s != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q + bd
	aR = q + l
	i2 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	kW = Fn289(m, c+56, c+88, c+92)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	g7 = 53 - kY
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g8 = kZ - o
	g9 = g8 + 1074
	if g7 < g9 {
		goto cE
	}
	dx = g9
cF:
	m.StepsLeft = b - 1
	dy = Fn294(m, kW, dx+1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = k1 | 1
	by = dy
	ha = g8
	bz = base.B2i32(r == 0)
	hb = dx ^ -1
cG:
	hc = 1
	aS = hb + (ha - aR) + hc
	m.StepsLeft = b - 1
	dz = Fn290(m, hc)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if 2 <= aR {
		goto cH
	}
	if aR == 1 {
		bA = by
		aj = dz
		goto Y
	}
	m.StepsLeft = b - 1
	k5 = Fn291(m, by, 1-aR)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	bA = k5
	aj = dz
Y:
	aT = 0
	k7 = base.B2i32(aT < aS)
	if aT < aS {
		goto cI
	}
	bB = aT - aS
cJ:
	k8 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(aj+16+k8<<2)))
	m.StepsLeft = b - 1
	la = Fn302(m, k9)
	a = m.M
	b = m.StepsLeft
	hd = 0
	if hd < bB {
		goto cK
	}
	he = hd
cL:
	hf = (la - he + 28) & 31
	if aT < aS {
		goto cM
	}
	hg = 0
cN:
	hh = hf + hg
	if hh != 0 {
		goto cO
	}
	t = bA
cP:
	hi = hf + bB
	if hi != 0 {
		goto cQ
	}
	k = aj
cR:
	ji = 0
	hj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if lf < hj {
		aU = 0
		goto i
	}
	hk = 1
	bC = hj - hk
	hl = bC << 2
	dA = 20
	hm = hl + dA
	hn = t + hm
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dB = k + dA
	dC = dB + hl
	lg = *(*int32)(unsafe.Add(a, uint32(dC)))
	hp = lg + hk
	dD = base.I32_div_u_s(ho, hp)
	hq = t + dA
	if uint32(ho) < uint32(hp) {
		bG = bC
		goto w
	}
	bD = hq
	dE = dB
	jj = ji
	jk = ji
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = int64(*(*uint32)(unsafe.Add(a, uint32(bD))))
	mA = int64(*(*uint32)(unsafe.Add(a, uint32(dE))))
	jl = mA*base.I64_extend_i32_u(dD) + jk
	jm = mz - (jj + jl&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bD))) = uint32(jm)
	hr = 4
	jn = 32
	hs = dE + hr
	if uint32(hs) <= uint32(dC) {
		bD = bD + hr
		dE = hs
		jj = int64(uint64(jm)>>(uint(jn)%64)) & 1
		jk = int64(uint64(jl) >> (uint(jn) % 64))
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(hn)))
	if lh != 0 {
		bG = bC
		goto w
	}
	bE = bC
	bF = hm
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF < 25 {
		goto Z
	}
	li = *(*int32)(unsafe.Add(a, uint32(t+bF-4)))
	if li != 0 {
		goto Z
	}
	bE = bE - 1
	bF = bF - 4
	goto cT
aa:
	r = n
	j = d
	s = 0
	goto b
j:
	r = bw
	j = bx
	s = 1
	goto b
ab:
	r = 0
	j = gV
	s = 1
	goto b
ac:
	gT = 1
	gU = gT - n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gU
	r = gU
	j = d
	s = gT
	goto b
cU:
	if E <= F {
		b9 = e
		ca = p
		cb = h
		cc = d
		cd = i
		goto s
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gS
	r = 0
	j = d
	s = gS
	goto b
ad:
	goto cU
cw:
	aJ = 0
	j4 = base.B2i32(aJ <= S)
	if aJ <= S {
		goto cV
	}
	bm = aJ - S
cW:
	fH = 0
	if aJ <= S {
		goto cX
	}
	bn = fH
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	c2 = Fn287(m, j5)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fI = j7<<2 + 8
	if fI != 0 {
		goto cY
	}
cZ:
	c3 = 1
	m.StepsLeft = b - 1
	T = Fn289(m, c+56, c+84, c+80)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fJ = Fn290(m, 1)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ka = base.B2i32(ac <= ad)
	if ac <= ad {
		goto c0
	}
	fK = ad
c1:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fM = 54 - fL
	if ac <= ad {
		goto c2
	}
	fN = 0
c3:
	bo = fN + bm
	aK = ad - o + fL
	if -1022 < aK {
		aL = fM
		aM = ac
		bp = c3
		goto x
	}
	fO = -1021 - aK
	c4 = fM - fO
	if 4294966244 <= uint32(aK) {
		goto c4
	}
	if uint32(aK) < 4294966224 {
		aL = c4
		aM = 2146435072
		bp = c3
		goto x
	}
	aL = c4
	aM = int32(1) << (uint(-1053-aK) % 32)
	bp = c3
x:
	c5 = aL + bo
	c6 = bn + o - fK + aL
	if c5 < c6 {
		goto c5
	}
	c7 = c6
c6:
	if c7 < bo {
		goto c7
	}
	c8 = bo
c8:
	fP = 0
	if fP < c8 {
		goto c9
	}
	bq = fP
da:
	fQ = c5 - bq
	if bm == 0 {
		goto db
	}
	m.StepsLeft = b - 1
	fR = Fn291(m, fJ, bm)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kc = Fn292(m, fR, T)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if T != 0 {
		goto dc
	}
af:
	c9 = fR
	da = kc
dd:
	if 0 < fQ {
		goto de
	}
	h = da
df:
	if 0 < bn {
		goto dg
	}
	db = c2
dh:
	fU = c6 - bq
	if 0 < fU {
		goto di
	}
	i = db
dj:
	fV = bo - bq
	if 0 < fV {
		goto dk
	}
	e = c9
dl:
	m.StepsLeft = b - 1
	d = Fn295(m, h, i)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	ko = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fX = ko - fW
	if fX != 0 {
		goto dm
	}
	aN = fW<<2 + 16
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d+aN)))
	fZ = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	if fY != fZ {
		goto do
	}
	f1 = 4
	if 24 < aN+f1 {
		aN = aN - f1
		goto dn
	}
	f2 = 0
dp:
	br = f2
dq:
	kp = base.B2i32(E <= F)
	f3 = 0
	if kp|base.B2i32(f3 < br) == f3 {
		goto dr
	}
	if 0 <= br {
		goto ds
	}
dt:
	bs = 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n|kq != 0 {
		r = n
		j = d
		s = bs
		goto b
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if dd&1048575|base.B2i32(uint32(dd&2146435072) < 112197633) != 0 {
		r = dc
		j = d
		s = bs
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if kr == 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	bt = Fn294(m, d, 1)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f5 = ku - f4
	if f5 != 0 {
		goto dw
	}
	aO = f4<<2 + 16
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bt+aO)))
	f7 = *(*int32)(unsafe.Add(a, uint32(e+aO)))
	if f6 != f7 {
		goto dy
	}
	f9 = 4
	if 24 < aO+f9 {
		aO = aO - f9
		goto dx
	}
	ga = 0
dz:
	gb = ga
dA:
	if 0 < gb {
		gg = dd
		af = bt
		goto ag
	}
	r = dc
	j = bt
	s = bs
	goto b
cV:
	bm = aJ
	goto cW
cX:
	bn = S
	goto ae
cY:
	base.MemoryCopy(m, c2+12, p+12, fI)
	goto cZ
c0:
	fK = ac
	goto c1
c2:
	fN = ad
	goto c3
c4:
	aL = c4
	aM = ac
	bp = int32(1) << (uint(fO) % 32)
	goto x
c5:
	c7 = c5
	goto c6
c7:
	c8 = c7
	goto c8
c9:
	bq = c8
	goto da
db:
	c9 = fJ
	da = T
	goto dd
dc:
	fS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if !(8 <= fS) {
		fT = fS << 2
		ke = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(T))) = ke
		*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2]))) = T
		goto af
	}
	m.StepsLeft = b - 1
	Fn6405(m, T)
	a = m.M
	b = m.StepsLeft
	goto af
de:
	m.StepsLeft = b - 1
	kf = Fn294(m, da, fQ)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	h = kf
	goto df
dg:
	m.StepsLeft = b - 1
	kh = Fn291(m, c2, bn)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	db = kh
	goto dh
di:
	m.StepsLeft = b - 1
	kj = Fn294(m, db, fU)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	i = kj
	goto dj
dk:
	m.StepsLeft = b - 1
	kl = Fn294(m, c9, fV)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	e = kl
	goto dl
dm:
	f2 = fX
	goto dp
do:
	if uint32(fY) < uint32(fZ) {
		goto dB
	}
	f0 = 1
dC:
	br = f0
	goto dq
dB:
	f0 = -1
	goto dC
e:
	if h != 0 {
		goto dD
	}
ah:
	if i != 0 {
		goto dE
	}
ai:
	if e != 0 {
		goto dF
	}
aj:
	if v != 0 {
		goto dG
	}
ak:
	goto ae
dH:
	dh = d + 20
	gm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	di = dh + gm<<2
	dj = di - 4
	aP = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.StepsLeft = b - 1
	ag = Fn302(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+92))) = 32 - ag
	if uint32(ag) <= 10 {
		goto dI
	}
	if 2 <= gm {
		goto dJ
	}
	bu = 0
	dk = dj
dK:
	dl = ag - 11
	if dl == 0 {
		goto dL
	}
	gr = 43 - ag
	if uint32(dh) < uint32(dk) {
		goto dM
	}
	gs = 0
dN:
	dm = int32(int64(bu<<(uint(dl)%32)) | int64(int32(uint32(gs)>>(uint(gr)%32))))
	dn = int32(int64(aP<<(uint(dl)%32)) | int64(int32(uint32(bu)>>(uint(gr)%32))))
al:
	iR = base.F64_reinterpret_i64(base.I64_extend_i32_u(dm) | base.I64_extend_i32_u(dn|1072693248)<<32)
	do = e + 20
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = do + gt<<2
	dq = dp - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.StepsLeft = b - 1
	ah = Fn302(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+88))) = 32 - ah
	if uint32(ah) <= 10 {
		goto dO
	}
	if 2 <= gt {
		goto dP
	}
	bv = 0
	dr = dq
dQ:
	ds = ah - 11
	if ds == 0 {
		goto dR
	}
	gx = 43 - ah
	if uint32(do) < uint32(dr) {
		goto dS
	}
	gy = 0
dT:
	dt = int32(int64(bv<<(uint(ds)%32)) | int64(int32(uint32(gy)>>(uint(gx)%32))))
	du = int32(int64(aQ<<(uint(ds)%32)) | int64(int32(uint32(bv)>>(uint(gx)%32))))
am:
	iS = base.F64_reinterpret_i64(base.I64_extend_i32_u(dt) | base.I64_extend_i32_u(du|1072693248)<<32)
	kE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dv = kE - kF + (kG-kH)<<5
	if 0 < dv {
		goto dU
	}
	ja = base.I64_reinterpret_f64(iS)
	jb = 32
	iT = iR
	iU = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(ja)>>(uint(jb)%64)))-dv<<20)<<(uint(jb)%64) | ja&4294967295)
dV:
	iV = base.F64_div(iT, iU)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = iV
	if base.F64_le(iV, float64(2)) != 0 {
		goto dW
	}
	mk = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ea = base.F64_mul(mk, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ea
	if n != 0 {
		goto dX
	}
	iW = base.F64_neg(ea)
dY:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iW
y:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = gB & 2146435072
	if ai == 2145386496 {
		goto dZ
	}
	gE = 0
	if base.B2i32(o == gE)|base.B2i32(111149056 < uint32(ai)) == gE {
		goto d0
	}
	mr = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ms = *(*float64)(unsafe.Add(a, uint32(c)+64))
	jf = 32
	i0 = base.F64_add(mr, base.F64_mul(ms, base.F64_reinterpret_i64(base.I64_extend_i32_u(ai-54525952)<<(uint(jf)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = i0
	jg = base.I64_reinterpret_f64(i0)
	dw = base.I32_wrap_i64(int64(uint64(jg) >> (uint(jf) % 64)))
	jh = jg
d1:
	if base.B2i32(o != fH)|base.B2i32(F != E)|base.B2i32(ai != dw&2146435072) != 0 {
		v = d
		goto e
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(c)+72))
	ec = base.F64_sub(i1, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(i1)))
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ec
	gI = 0
	if base.B2i32(dw&1048575|n == gI)&base.B2i32(jh&4294967295 == 0) == gI {
		goto d2
	}
	if base.F64_lt(ec, float64(0.24999995)) != 0 {
		gV = d
		goto ab
	}
	v = d
	goto e
z:
	if aM != 0 {
		goto d3
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if kw&bp == 0 {
		bw = n
		bx = d
		goto j
	}
d4:
	gk = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	d8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(gk&2146435072-54525952) << 32)
	kx = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if kx == 0 {
		cg = d8
		goto an
	}
	gl = int32(uint32(gk)>>20) & 2047
	if 106 < uint32(gl) {
		cg = d8
		goto an
	}
	cg = base.F64_mul(d8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-gl<<20)<<32))
an:
	iP = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if n != 0 {
		goto d5
	}
	iQ = base.F64_sub(iP, cg)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iQ
	if base.F64_ne(iQ, float64(0)) != 0 {
		goto ac
	}
	goto ad
ag:
	gh = 0
	dg = gg & 2146435072
	if base.B2i32(o == gh)|base.B2i32(112197632 < uint32(dg)) == gh {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dg - 1
	if F < E {
		v = af
		goto e
	}
	gV = af
	goto ab
ds:
	if br != 0 {
		goto dH
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gc = ae & 1048575
	if n != 0 {
		goto d7
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gc|kv != 0 {
		goto z
	}
	gg = ae
	af = d
	goto ag
dr:
	if n == 0 {
		goto dt
	}
	goto aa
du:
	ks = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ks < 2 {
		r = dc
		j = d
		s = bs
		goto b
	}
	goto dv
dw:
	ga = f5
	goto dz
dy:
	if uint32(f6) < uint32(f7) {
		goto d8
	}
	f8 = 1
d9:
	gb = f8
	goto dA
d8:
	f8 = -1
	goto d9
d7:
	if gc != 1048575 {
		goto z
	}
	gd = -1
	ge = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if o == 0 {
		de = gd
		goto ao
	}
	gf = ae & 2146435072
	if 111149056 < uint32(gf) {
		de = gd
		goto ao
	}
	de = int32(-1) << (uint(107-int32(uint32(gf)>>20)) % 32)
ao:
	if de != ge {
		goto z
	}
	if base.B2i32(ae == 2146435071)&base.B2i32(ge == -1) != 0 {
		aW = e
		aX = p
		aY = h
		aZ = d
		a0 = i
		goto g
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae&2146435072 - -1048576
	bw = df
	bx = d
	goto j
d6:
	gi = 0
	if 57671680 < uint32(dg) {
		bw = gi
		bx = af
		goto j
	}
	if E <= F {
		b9 = e
		ca = p
		cb = h
		cc = af
		cd = i
		goto s
	}
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gj
	r = gi
	j = af
	s = gj
	goto b
d3:
	if ae&aM == 0 {
		bw = n
		bx = d
		goto j
	}
	goto d4
d5:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_add(cg, iP)
	goto ac
dI:
	if uint32(dh) < uint32(dj) {
		goto ea
	}
	gn = 0
eb:
	gp = 11 - ag
	dm = int32(int64(aP<<(uint(ag+21)%32)) | int64(int32(uint32(gn)>>(uint(gp)%32))))
	dn = int32(uint32(aP) >> (uint(gp) % 32))
	goto al
ea:
	ky = *(*int32)(unsafe.Add(a, uint32(di-8)))
	gn = ky
	goto eb
dJ:
	gq = di - 8
	kz = *(*int32)(unsafe.Add(a, uint32(gq)))
	bu = kz
	dk = gq
	goto dK
dL:
	dm = bu
	dn = aP
	goto al
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(dk-4)))
	gs = kA
	goto dN
dO:
	if uint32(do) < uint32(dq) {
		goto ec
	}
	gu = 0
ed:
	gv = 11 - ah
	dt = int32(int64(aQ<<(uint(ah+21)%32)) | int64(int32(uint32(gu)>>(uint(gv)%32))))
	du = int32(uint32(aQ) >> (uint(gv) % 32))
	goto am
ec:
	kB = *(*int32)(unsafe.Add(a, uint32(dp-8)))
	gu = kB
	goto ed
dP:
	gw = dp - 8
	kC = *(*int32)(unsafe.Add(a, uint32(gw)))
	bv = kC
	dr = gw
	goto dQ
dR:
	dt = bv
	du = aQ
	goto am
dS:
	kD = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	gy = kD
	goto dT
dU:
	i8 = base.I64_reinterpret_f64(iR)
	i9 = 32
	iT = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(i8)>>(uint(i9)%64)))+dv<<20)<<(uint(i9)%64) | i8&4294967295)
	iU = iS
	goto dV
A:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -4616189618054758400
	goto y
dW:
	if n != 0 {
		goto ee
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if gA == 0 {
		goto ef
	}
	if gA != 1 {
		goto A
	}
	if gz == 0 {
		goto ad
	}
	goto A
ee:
	jc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jc
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jc
	goto y
eg:
	mi = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_lt(mi, float64(1)) != 0 {
		goto eh
	}
	mj = *(*float64)(unsafe.Add(a, uint32(c)+72))
	d9 = base.F64_mul(mj, float64(0.5))
ei:
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_neg(d9)
	goto y
ef:
	if gz&1048575 == 0 {
		goto eg
	}
	goto A
eh:
	d9 = float64(0.5)
	goto ei
dX:
	iW = ea
	goto dY
dZ:
	my = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gB - 55574528
	ml = *(*float64)(unsafe.Add(a, uint32(c)+56))
	mm = *(*float64)(unsafe.Add(a, uint32(c)+64))
	iX = base.F64_add(ml, base.F64_mul(mm, float64(2.2158278651204453e+276)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iX
	jd = base.I64_reinterpret_f64(iX)
	gC = base.I32_wrap_i64(int64(uint64(jd) >> 32))
	if !(2090860544 <= uint32(gC&2145386496)) {
		gD = gC + 55574528
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = gD
		dw = gD
		jh = jd
		goto d1
	}
	if my == 9218868437227405311 {
		aW = e
		aX = p
		aY = h
		aZ = d
		a0 = i
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 9218868437227405311
	v = d
	goto e
d0:
	mn = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_le(mn, float64(2.147483647e+09)) != 0 {
		goto ej
	}
ek:
	je = *(*int64)(unsafe.Add(a, uint32(c)+64))
	ei = 32
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(je)>>(uint(ei)%64)))-ai+112197632)<<(uint(ei)%64) | je&4294967295
	mp = *(*float64)(unsafe.Add(a, uint32(c)+56))
	mq = *(*float64)(unsafe.Add(a, uint32(c)+64))
	iZ = base.F64_add(mp, base.F64_mul(mq, base.F64_reinterpret_i64(base.I64_extend_i32_u(ai-54525952)<<(uint(ei)%64))))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = iZ
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto aa
	}
	v = d
	goto e
ej:
	gF = 1
	mo = *(*float64)(unsafe.Add(a, uint32(c)+72))
	gG = base.I32_trunc_sat_f64_u(mo)
	if uint32(gG) <= uint32(gF) {
		goto el
	}
	gH = gG
em:
	eb = base.F64_convert_i32_u(gH)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eb
	if n != 0 {
		goto en
	}
	iY = base.F64_neg(eb)
eo:
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = iY
	goto ek
el:
	gH = gF
	goto em
en:
	iY = eb
	goto eo
d2:
	gJ = 1
	if base.F64_lt(ec, float64(0.4999999)) != 0 {
		r = n
		j = d
		s = gJ
		goto b
	}
	mt = *(*float64)(unsafe.Add(a, uint32(c)+72))
	if base.F64_gt(mt, float64(0.5000001)) == 0 {
		v = d
		goto e
	}
	r = n
	j = d
	s = gJ
	goto b
dD:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(8 <= gK) {
		gL = gK << 2
		kI = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(h))) = kI
		*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[2]))) = h
		goto ah
	}
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto ah
dE:
	gM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(8 <= gM) {
		gN = gM << 2
		kJ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(i))) = kJ
		*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[2]))) = i
		goto ai
	}
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto ai
dF:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(8 <= gO) {
		gP = gO << 2
		kK = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(e))) = kK
		*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[2]))) = e
		goto aj
	}
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
dG:
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if !(8 <= gQ) {
		gR = gQ << 2
		kL = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(v))) = kL
		*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[2]))) = v
		goto ak
	}
	m.StepsLeft = b - 1
	Fn6405(m, v)
	a = m.M
	b = m.StepsLeft
	goto ak
cy:
	gW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(8 <= gW) {
		gX = gW << 2
		kP = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(h))) = kP
		*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2]))) = h
		goto T
	}
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto T
cz:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(8 <= gY) {
		gZ = gY << 2
		kQ = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(i))) = kQ
		*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[2]))) = i
		goto U
	}
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto U
cA:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(8 <= g0) {
		g1 = g0 << 2
		kR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(e))) = kR
		*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[2]))) = e
		goto V
	}
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto V
cB:
	g2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(8 <= g2) {
		g3 = g2 << 2
		kS = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(p))) = kS
		*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[2]))) = p
		goto W
	}
	m.StepsLeft = b - 1
	Fn6405(m, p)
	a = m.M
	b = m.StepsLeft
	goto W
cC:
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(8 <= g4) {
		g5 = g4 << 2
		kT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(j))) = kT
		*(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[2]))) = j
		goto X
	}
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto X
v:
	if o == 0 {
		goto c
	}
	mx = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_mul(mx, float64(1.232595164407831e-32))
	goto c
cD:
	g6 = 1
	m.StepsLeft = b - 1
	kU = Fn290(m, g6)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 57671680
	by = kU
	ha = -1075
	bz = g6
	hb = 0
	goto cG
cE:
	dx = g7
	goto cF
cH:
	m.StepsLeft = b - 1
	k3 = Fn291(m, dz, aR-1)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	bA = by
	aj = k3
	goto Y
cI:
	bB = aT
	goto cJ
cK:
	he = bB
	goto cL
cM:
	hg = aS
	goto cN
cO:
	m.StepsLeft = b - 1
	lb = Fn294(m, bA, hh)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	t = lb
	goto cP
cQ:
	m.StepsLeft = b - 1
	ld = Fn294(m, aj, hi)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	k = ld
	goto cR
ep:
	if aU == 0 {
		goto eq
	}
	hL = aU
	hM = t
er:
	hN = 0
	if hN < I {
		goto es
	}
	dO = hN
et:
	dP = hL
	U = hM
	aV = 0
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == aV {
		goto ev
	}
	lu = int32(*(*int8)(unsafe.Add(a, uint32(aV+D))))
	hO = lu - dP - 48
	if hO != 0 {
		L = hO
		A = U
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if lv != 0 {
		goto ap
	}
	lw = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if lw != 1 {
		goto ap
	}
	L = base.B2i32(aV+1 < E)
	A = U
h:
	if A != 0 {
		goto ew
	}
aq:
	if k != 0 {
		goto ex
	}
ar:
	i3 = float64(0)
	if base.F64_eq(i2, i3) != 0 {
		goto ey
	}
	if L < 0 {
		goto ez
	}
	if L != 0 {
		goto eA
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+60))
	b8 = int32(uint32(io)>>20)&2047 - o
	if b8 <= 0 {
		goto eB
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if lV&1 == 0 {
		goto f
	}
as:
	if bz != 0 {
		goto at
	}
eC:
	iq = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	ed = base.F64_reinterpret_i64(base.I64_extend_i32_u(iq&2146435072-54525952) << 32)
	lW = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lW == 0 {
		ee = ed
		goto au
	}
	ir = int32(uint32(iq)>>20) & 2047
	if 106 < uint32(ir) {
		ee = ed
		goto au
	}
	ee = base.F64_mul(ed, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-ir<<20)<<32))
au:
	mu = *(*float64)(unsafe.Add(a, uint32(c)+56))
	eh = base.F64_add(ee, mu)
av:
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eh
f:
	iu = 0
	lY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iv = 2146435072
	iw = lY & iv
	if iw == iv {
		aW = e
		aX = iu
		aY = h
		aZ = j
		a0 = i
		goto g
	}
	if iw != 0 {
		goto v
	}
	mw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_eq(mw, float64(0)) != 0 {
		b9 = e
		ca = iu
		cb = h
		cc = j
		cd = i
		goto s
	}
	goto v
i:
	goto ep
w:
	m.StepsLeft = b - 1
	lj = Fn296(m, t, k)
	a = m.M
	b = m.StepsLeft
	if lj < 0 {
		aU = dD
		goto i
	}
	bH = hq
	dF = dB
	jo = 0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = int64(*(*uint32)(unsafe.Add(a, uint32(bH))))
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(dF))))
	jp = mB - (jo + mC)
	*(*uint32)(unsafe.Add(a, uint32(bH))) = uint32(jp)
	ht = 4
	hu = dF + ht
	if uint32(hu) <= uint32(dC) {
		bH = bH + ht
		dF = hu
		jo = int64(uint64(jp)>>32) & 1
		goto eD
	}
	hv = dD + 1
	hw = bG<<2 + 20
	lk = *(*int32)(unsafe.Add(a, uint32(t+hw)))
	if lk != 0 {
		aU = hv
		goto i
	}
	bI = hw
	dG = bG
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI < 25 {
		goto aw
	}
	ll = *(*int32)(unsafe.Add(a, uint32(t+bI-4)))
	if ll != 0 {
		goto aw
	}
	bI = bI - 4
	dG = dG - 1
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bE
	bG = bE
	goto w
Z:
	goto eF
eG:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dG
	aU = hv
	goto i
aw:
	goto eG
eq:
	m.StepsLeft = b - 1
	w = Fn288(m, t, 10, 0)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	jq = 0
	hx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ln < hx {
		bQ = 0
		goto k
	}
	hy = 1
	bJ = hx - hy
	hz = bJ << 2
	dH = 20
	hA = hz + dH
	hB = w + hA
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dI = k + dH
	dJ = dI + hz
	lo = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hD = lo + hy
	dK = base.I32_div_u_s(hC, hD)
	hE = w + dH
	if uint32(hC) < uint32(hD) {
		bN = bJ
		goto B
	}
	bK = hE
	dL = dI
	jr = jq
	js = jq
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(dL))))
	jt = mE*base.I64_extend_i32_u(dK) + js
	ju = mD - (jr + jt&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bK))) = uint32(ju)
	hF = 4
	jv = 32
	hG = dL + hF
	if uint32(hG) <= uint32(dJ) {
		bK = bK + hF
		dL = hG
		jr = int64(uint64(ju)>>(uint(jv)%64)) & 1
		js = int64(uint64(jt) >> (uint(jv) % 64))
		goto eH
	}
	lp = *(*int32)(unsafe.Add(a, uint32(hB)))
	if lp != 0 {
		bN = bJ
		goto B
	}
	bL = bJ
	bM = hA
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM < 25 {
		goto ax
	}
	lq = *(*int32)(unsafe.Add(a, uint32(w+bM-4)))
	if lq != 0 {
		goto ax
	}
	bL = bL - 1
	bM = bM - 4
	goto eI
eJ:
	hL = bQ
	hM = w
	goto er
k:
	goto eJ
B:
	m.StepsLeft = b - 1
	lr = Fn296(m, w, k)
	a = m.M
	b = m.StepsLeft
	if lr < 0 {
		bQ = dK
		goto k
	}
	bO = hE
	dM = dI
	jw = 0
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(bO))))
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(dM))))
	jx = mF - (jw + mG)
	*(*uint32)(unsafe.Add(a, uint32(bO))) = uint32(jx)
	hH = 4
	hI = dM + hH
	if uint32(hI) <= uint32(dJ) {
		bO = bO + hH
		dM = hI
		jw = int64(uint64(jx)>>32) & 1
		goto eK
	}
	hJ = dK + 1
	hK = bN<<2 + 20
	ls = *(*int32)(unsafe.Add(a, uint32(w+hK)))
	if ls != 0 {
		bQ = hJ
		goto k
	}
	bP = hK
	dN = bN
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP < 25 {
		goto ay
	}
	lt = *(*int32)(unsafe.Add(a, uint32(w+bP-4)))
	if lt != 0 {
		goto ay
	}
	bP = bP - 4
	dN = dN - 1
	goto eL
eM:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bL
	bN = bL
	goto B
ax:
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dN
	bQ = hJ
	goto k
ay:
	goto eN
es:
	dO = I
	goto et
ev:
	bZ = dO
	dX = dP
	y = U
	dY = D + az
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= bZ {
		goto eP
	}
	lF = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	h3 = lF - dX - 48
	if h3 != 0 {
		L = h3
		A = y
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if lG == 0 {
		goto eQ
	}
eR:
	h4 = 1
	m.StepsLeft = b - 1
	z = Fn288(m, y, 10, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	jG = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if lJ < h5 {
		b7 = 0
		goto l
	}
	h6 = 1
	b0 = h5 - h6
	h7 = b0 << 2
	dZ = 20
	h8 = h7 + dZ
	h9 = z + h8
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	d0 = k + dZ
	d1 = d0 + h7
	lK = *(*int32)(unsafe.Add(a, uint32(d1)))
	ib = lK + h6
	d2 = base.I32_div_u_s(ia, ib)
	ic = z + dZ
	if uint32(ia) < uint32(ib) {
		b4 = b0
		goto C
	}
	b1 = ic
	d3 = d0
	jH = jG
	jI = jG
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(b1))))
	mM = int64(*(*uint32)(unsafe.Add(a, uint32(d3))))
	jJ = mM*base.I64_extend_i32_u(d2) + jI
	jK = mL - (jH + jJ&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(b1))) = uint32(jK)
	id = 4
	jL = 32
	ie = d3 + id
	if uint32(ie) <= uint32(d1) {
		b1 = b1 + id
		d3 = ie
		jH = int64(uint64(jK)>>(uint(jL)%64)) & 1
		jI = int64(uint64(jJ) >> (uint(jL) % 64))
		goto eS
	}
	lL = *(*int32)(unsafe.Add(a, uint32(h9)))
	if lL != 0 {
		b4 = b0
		goto C
	}
	b2 = b0
	b3 = h8
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 < 25 {
		goto az
	}
	lM = *(*int32)(unsafe.Add(a, uint32(z+b3-4)))
	if lM != 0 {
		goto az
	}
	b2 = b2 - 1
	b3 = b3 - 4
	goto eT
ap:
	m.StepsLeft = b - 1
	x = Fn288(m, U, 10, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	jy = 0
	hP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ly = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ly < hP {
		bY = 0
		goto m
	}
	hQ = 1
	bR = hP - hQ
	hR = bR << 2
	dQ = 20
	hS = hR + dQ
	hT = x + hS
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	dR = k + dQ
	dS = dR + hR
	lz = *(*int32)(unsafe.Add(a, uint32(dS)))
	hV = lz + hQ
	dT = base.I32_div_u_s(hU, hV)
	hW = x + dQ
	if uint32(hU) < uint32(hV) {
		bV = bR
		goto D
	}
	bS = hW
	dU = dR
	jz = jy
	jA = jy
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(dU))))
	jB = mI*base.I64_extend_i32_u(dT) + jA
	jC = mH - (jz + jB&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(jC)
	hX = 4
	jD = 32
	hY = dU + hX
	if uint32(hY) <= uint32(dS) {
		bS = bS + hX
		dU = hY
		jz = int64(uint64(jC)>>(uint(jD)%64)) & 1
		jA = int64(uint64(jB) >> (uint(jD) % 64))
		goto eU
	}
	lA = *(*int32)(unsafe.Add(a, uint32(hT)))
	if lA != 0 {
		bV = bR
		goto D
	}
	bT = bR
	bU = hS
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU < 25 {
		goto aA
	}
	lB = *(*int32)(unsafe.Add(a, uint32(x+bU-4)))
	if lB != 0 {
		goto aA
	}
	bT = bT - 1
	bU = bU - 4
	goto eV
eW:
	dP = bY
	U = x
	aV = aV + 1
	goto eu
m:
	goto eW
D:
	m.StepsLeft = b - 1
	lC = Fn296(m, x, k)
	a = m.M
	b = m.StepsLeft
	if lC < 0 {
		bY = dT
		goto m
	}
	bW = hW
	dV = dR
	jE = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(dV))))
	jF = mJ - (jE + mK)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(jF)
	hZ = 4
	h0 = dV + hZ
	if uint32(h0) <= uint32(dS) {
		bW = bW + hZ
		dV = h0
		jE = int64(uint64(jF)>>32) & 1
		goto eX
	}
	h1 = dT + 1
	h2 = bV<<2 + 20
	lD = *(*int32)(unsafe.Add(a, uint32(x+h2)))
	if lD != 0 {
		bY = h1
		goto m
	}
	bX = h2
	dW = bV
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX < 25 {
		goto aB
	}
	lE = *(*int32)(unsafe.Add(a, uint32(x+bX-4)))
	if lE != 0 {
		goto aB
	}
	bX = bX - 4
	dW = dW - 1
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bT
	bV = bT
	goto D
aA:
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dW
	bY = h1
	goto m
aB:
	goto e0
eP:
	if 0 < dX {
		goto aC
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if lQ != 0 {
		goto aC
	}
	lR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if lR < 2 {
		L = 0
		A = y
		goto h
	}
aC:
	L = -1
	A = y
	goto h
e1:
	L = base.B2i32(bZ+1 < E)
	A = y
	goto h
eQ:
	lH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if lH == 1 {
		goto e1
	}
	goto eR
e2:
	bZ = bZ + h4
	dX = b7
	y = z
	dY = dY + h4
	goto eO
l:
	goto e2
C:
	m.StepsLeft = b - 1
	lN = Fn296(m, z, k)
	a = m.M
	b = m.StepsLeft
	if lN < 0 {
		b7 = d2
		goto l
	}
	b5 = ic
	d4 = d0
	jM = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mN = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	mO = int64(*(*uint32)(unsafe.Add(a, uint32(d4))))
	jN = mN - (jM + mO)
	*(*uint32)(unsafe.Add(a, uint32(b5))) = uint32(jN)
	ig = 4
	ih = d4 + ig
	if uint32(ih) <= uint32(d1) {
		b5 = b5 + ig
		d4 = ih
		jM = int64(uint64(jN)>>32) & 1
		goto e3
	}
	ii = d2 + 1
	ij = b4<<2 + 20
	lO = *(*int32)(unsafe.Add(a, uint32(z+ij)))
	if lO != 0 {
		b7 = ii
		goto l
	}
	b6 = ij
	d5 = b4
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 < 25 {
		goto aD
	}
	lP = *(*int32)(unsafe.Add(a, uint32(z+b6-4)))
	if lP != 0 {
		goto aD
	}
	b6 = b6 - 4
	d5 = d5 - 1
	goto e4
e5:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = b2
	b4 = b2
	goto C
az:
	goto e5
e6:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d5
	b7 = ii
	goto l
aD:
	goto e6
ew:
	ik = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if !(8 <= ik) {
		il = ik << 2
		lS = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(A))) = lS
		*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2]))) = A
		goto aq
	}
	m.StepsLeft = b - 1
	Fn6405(m, A)
	a = m.M
	b = m.StepsLeft
	goto aq
ex:
	im = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(8 <= im) {
		in = im << 2
		lT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(k))) = lT
		*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[2]))) = k
		goto ar
	}
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto ar
ey:
	if 0 < L {
		goto f
	}
	eh = i3
	goto av
at:
	mv = *(*float64)(unsafe.Add(a, uint32(c)+56))
	is = *(*int32)(unsafe.Add(a, uint32(c+56)+4))
	ef = base.F64_reinterpret_i64(base.I64_extend_i32_u(is&2146435072-54525952) << 32)
	lX = *(*int32)(unsafe.Add(a, uint32(c+12)+36))
	if lX == 0 {
		eg = ef
		goto aE
	}
	it = int32(uint32(is)>>20) & 2047
	if 106 < uint32(it) {
		eg = ef
		goto aE
	}
	eg = base.F64_mul(ef, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-it<<20)<<32))
aE:
	eh = base.F64_sub(mv, eg)
	goto av
ez:
	if bz == 0 {
		goto f
	}
	goto at
eA:
	if bz != 0 {
		goto f
	}
	goto eC
eB:
	if -30 <= b8 {
		goto e7
	}
	if int32(uint32(io)>>(uint(-31-b8)%32))&1 != 0 {
		goto as
	}
	goto f
e7:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ip = 1
	if int32(uint32(lU)>>(uint(ip-b8)%32))&ip == 0 {
		goto f
	}
	goto as
bS:
	ix = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if !(8 <= ix) {
		iy = ix << 2
		lZ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(al))) = lZ
		*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[2]))) = al
		goto O
	}
	m.StepsLeft = b - 1
	Fn6405(m, al)
	a = m.M
	b = m.StepsLeft
	goto O
bT:
	iz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if !(8 <= iz) {
		iA = iz << 2
		l2 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(an))) = l2
		*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[2]))) = an
		goto P
	}
	m.StepsLeft = b - 1
	Fn6405(m, an)
	a = m.M
	b = m.StepsLeft
	goto P
bU:
	iB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if !(8 <= iB) {
		iC = iB << 2
		l3 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(ak))) = l3
		*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2]))) = ak
		goto Q
	}
	m.StepsLeft = b - 1
	Fn6405(m, ak)
	a = m.M
	b = m.StepsLeft
	goto Q
bV:
	iD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if !(8 <= iD) {
		iE = iD << 2
		l4 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(V))) = l4
		*(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[2]))) = V
		goto R
	}
	m.StepsLeft = b - 1
	Fn6405(m, V)
	a = m.M
	b = m.StepsLeft
	goto R
bW:
	iF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if !(8 <= iF) {
		iG = iF << 2
		l5 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(am))) = l5
		*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[2]))) = am
		goto S
	}
	m.StepsLeft = b - 1
	Fn6405(m, am)
	a = m.M
	b = m.StepsLeft
	goto S
aK:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ce
	goto aL
aM:
	i5 = base.F64_neg(i4)
	goto aN
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, gv, c, gw, gx, aA, Z, b7, gy, b8, b9, a7, a8, gz, gA, ca int32
	var l, cb, cc, aB, a9, gB, aC, gC, gD, gE, gF, cd, ba, gG, ce, aD int32
	var bb, gH, cf, bc, bd, be, cg, ch, ci, bf, cj, bg, ck, h, gI, gJ int32
	var gK, gL, gM, gN, cl, cm, bh, gO, gP, cn, co, aE, cp, cq, gQ, v int32
	var cr, gR, cs, ct, gS, gT, gU, gV, cu, gW, cv, cw, gX, cx, gY, w int32
	var cy, gZ, cz, g0, g1, g2, g3, cA, aa, g4, g5, g6, g7, cB, cC, bi int32
	var cD, cE, cF, g8, cG, g9, x, cH, ha, cI, hb, hc, hd, he, hf, hg int32
	var hh, hi, cJ, cK, cL, cM, y, ab, n, ac, ad, k, ae, bj, aF, bk int32
	var cN, hj, hk, cO, hl, hm, cP, bl, r, bm, cQ, hn, ho, hp, hq, hr int32
	var hs, af, ht, e, bn, cR, o, hu, hv, cS, hw, hx, cT, bo, s, bp int32
	var cU, hy, hz, hA, hB, hC, hD, aG, hE, bq, i, hF, j, ag, cV, hG int32
	var cW, cX, cY, hH, hI, br, cZ, hJ, c0, c1, c2, hK, hL, bs, c3, hM int32
	var c4, c5, c6, hN, hO, bt, c7, hP, c8, c9, da, hQ, hR, db, hS, f int32
	var hT, hU, ah, hV, dc, hW, dd, hX, de, df, hY, dg, dh, di, hZ, dj int32
	var h0, z, dk, h1, dl, h2, h3, h4, h5, aH, h6, ai, dm, h7, dn, bu int32
	var do, h8, h9, ia, dp, bv, ib, ic, dq, dr, aI, id, ds, dt, ie, A int32
	var du, ig, dv, dw, ih, ii, ij, ik, dx, il, dy, dz, im, dA, in, B int32
	var dB, io, dC, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, C int32
	var iB, iC, dD, dE, dF, iD, iE, bw, aJ, iF, dG, iG, iH, iI, dH, dI int32
	var dJ, iJ, iK, bx, aK, iL, dK, iM, iN, iO, dL, dM, dN, iP, iQ, by int32
	var aL, iR, dO, iS, iT, iU, iV, dP, dQ, dR, dS, iW, dT, iX, D, dU int32
	var iY, dV, iZ, i0, i1, i2, i3, i4, i5, d, i6, i7, aM, i8, E, dW int32
	var i9, dX, bz, dY, ja, dZ, jb, d0, jc, d1, d2, jd, je, d3, d4, aN int32
	var jf, d5, d6, jg, F, d7, jh, d8, d9, ji, jj, jk, jl, ea, jm, eb int32
	var ec, jn, ed, jo, G, ee, jp, ef, jq, jr, js, jt, H, aO, bA, ju int32
	var jv, I, bB, jw, aj, jx, eg, jy, eh, jz, ei, ej, jA, jB, ek, el int32
	var aP, jC, em, en, jD, J, eo, jE, ep, eq, jF, jG, jH, jI, jJ, er int32
	var jK, es, et, eu, jL, ev, jM, K, ew, jN, ex, jO, jP, jQ, jR, p int32
	var aQ, L, jS, ey, jT, ez, jU, eA, eB, jV, eC, eD, eE, jW, eF, jX int32
	var N, eG, jY, eH, jZ, j0, j1, j2, j3, t, eI, aR, j4, j5, j6, eJ int32
	var j7, aS, j8, j9, eK, ka, kb, eL, eM, ak, eN, eO, kc, kd, ke, al int32
	var eP, kf, eQ, kg, kh, O, eR, ki, eS, kj, aT, eT, eU, eV, kk, kl int32
	var km, eW, kn, ko, kp, kq, eX, eY, eZ, e0, kr, am, e1, ks, e2, kt int32
	var ku, kv, kw, kx, an, aU, e3, e4, e5, e6, ky, e7, kz, P, e8, kA int32
	var e9, kB, kC, kD, kE, kF, ao, kG, fa, fb, fc, bC, fd, kH, ap, fe int32
	var kI, ff, kJ, kK, kL, kM, kN, bD, bE, bF, aV, kO, fg, fh, fi, kP int32
	var fj, kQ, Q, fk, kR, fl, kS, kT, kU, kV, fm, fn, fo, fp, fq, fr int32
	var fs, kW, ft, kX, R, fu, kY, fv, kZ, k0, k1, k2, k3, u, fw, g int32
	var k4, fx, k5, k6, k7, k8, aq, bG, bH, k9, la, fy, ar, lb, fz, as int32
	var aW, S, lc, ld, bI, le, fA, bJ, fB, fC, lf, aX, bK, aY, lg, lh int32
	var li, fD, lj, lk, ll, lm, ln, lo, lp, lq, bL, lr, ls, fE, lt, fF int32
	var fG, lu, fH, fI, q, at, bM, fJ, lv, lw, au, bN, fK, lx, fL, bO int32
	var fM, aZ, a0, ly, fN, lz, lA, fO, bP, fP, bQ, av, lB, fQ, lC, fR int32
	var T, lD, lE, bR, lF, lG, lH, a1, a2, lI, bS, lJ, lK, fS, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, bT, lT, lU, fT, lV, fU, fV, lW, fW, fX int32
	var lX, fY, lY, bU, fZ, a3, bV, bW, U, V, a4, aw, f0, bX, f1, lZ int32
	var f2, l4, l5, f3, l6, f4, f5, l7, l8, f6, bY, f7, f8, f9, l9, a5 int32
	var bZ, a6, ma, mb, mc, ga, md, b0, b1, me, gb, mf, mg, mh, mi, mj int32
	var mk, ml, mm, gc, gd, mn, mo, ge, b2, mp, gf, mq, mr, ms, mt, mu int32
	var ax, mv, mw, mx, my, mz, gg, mA, mB, b3, W, gh, mC, ay, gi, gj int32
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, gk, mM, mN, mO, mP, gl, gm int32
	var mQ, b4, mR, gn, gp, gq, gr, mS, az, gs, mT, gt, mU, mV, mW, mX int32
	var mY, mZ, m0, X, Y, m1, m2, gu, m3, m4, m5, m6, b5, m7 int32
	var m8, m9, na, nb, nc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gO, hg, ib, iv, iz, iH, iN, iT, i4, jd, jA, kn, kp, le, lk
	_, _, _, _ = lF, lM, mg, mE
	b6 = 0
	gv = m.G0
	c = gv - 48
	m.G0 = c
	m.StepsLeft = b - 1
	gw = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = gw
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	if aA == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	if Z != 0 {
		goto ac
	}
ad:
	if l1 == 0 {
		goto ae
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	cJ = hi
	cK = aA
af:
	cL = l2 & 2
	cM = 0
	y = cK
	ab = cM
	n = cM
	ac = cJ
	ad = b6
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac
	ae = ab
	bj = 0
	aF = ad
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 0
	if base.B2i32(k == bk)|base.B2i32(base.B2i32(l3 == bk)|base.B2i32(aF < l3) == bk) != 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cN == 0 {
		goto ah
	}
	e = k
	bn = cN
ai:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if o == 0 {
		goto aj
	}
	if cR&16777216 == 0 {
		bq = bn
		i = o
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if hu != 0 {
		aG = o
		goto i
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if hv != 8 {
		aG = o
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	hx = *(*int32)(unsafe.Add(a, _consts[5]))
	if hw != hx {
		aG = o
		goto i
	}
	bo = o + 32
	bp = cS
	cT = bo
	s = bp
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	hy = *(*int32)(unsafe.Add(a, uint32(s)+128))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+128))
	if hz != 0 {
		goto al
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hC)+32)) = cU
	hD = *(*int32)(unsafe.Add(a, uint32(s)+48))
	aG = hD
i:
	hE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = hE
	i = aG
t:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hF == 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if ag&252 != 204 {
		goto b
	}
	cV = 0
	hG = base.B2i32(ag == 204)
	if ag == 204 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	cX = j + 4
	cY = 0
	if base.I32_popcnt(cW) != 1 {
		br = cY
		goto v
	}
	switch base.I32_ctz(cW) {
	case 0:
		goto am
	case 1, 2, 3:
		goto an
	default:
		br = cY
	}
v:
	cZ = br
ao:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	if hJ == 0 {
		goto b
	}
	if uint32(ag) < 206 {
		goto u
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	c1 = j + 8
	c2 = 0
	if base.I32_popcnt(c0) != 1 {
		bs = c2
		goto w
	}
	switch base.I32_ctz(c0) {
	case 0:
		goto ap
	case 1, 2, 3:
		goto aq
	default:
		bs = c2
	}
w:
	c3 = bs
ar:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+8)))
	if hM == 0 {
		goto b
	}
	if ag == 207 {
		goto as
	}
	c8 = cV
at:
	c9 = c8
	da = 1
au:
	hQ = *(*int32)(unsafe.Add(a, _consts[6]))
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	db = *(*int32)(unsafe.Add(a, uint32(hQ+hR<<2)))
	if y != 0 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	f = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, f)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(db)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if hV&64 != 0 {
		goto ax
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = hW + 1
	dd = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	de = hX
	df = dd
ay:
	hY = *(*int32)(unsafe.Add(a, _consts[7]))
	dg = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	di = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dh + di
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = dh * 24
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = dj + h0
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	dk = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dk
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dl = (dk | h1) << 2
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dl+h2)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h4+dl))) = dj
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h5 + di
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH == 0 {
		goto j
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if h6 == 1 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aH)+104))
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+24)))
	if h7 == 149 {
		goto az
	}
	bu = dm + 20
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if h8&64 == 0 {
		goto aA
	}
	dp = ai
	bv = 6
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	ib = 11293492
	ic = *(*int32)(unsafe.Add(a, _consts[7]))
	dq = *(*int32)(unsafe.Add(a, uint32(ic)))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dr + aI
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = 24
	dt = dr * ds
	ie = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = dt + ie
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	du = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = du
	ig = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = 2
	dw = (du | ig) << (uint(dv) % 32)
	ih = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(dw+ih)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ij+dw))) = dt
	ik = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ik + aI
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dx
	il = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(il)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dz + aI
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = dz * ds
	in = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = dA + in
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	dB = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dB
	io = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dC = (dB | io) << (uint(dv) % 32)
	ip = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(dC+ip)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ir+dC))) = dA
	is = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = is + aI
	if ae == 0 {
		goto j
	}
	it = *(*int32)(unsafe.Add(a, _consts[7]))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.StepsLeft = b - 1
	iv = Fn4459(m, ae, iu)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[7]))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	m.StepsLeft = b - 1
	iz = Fn4459(m, ae, iy)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
j:
	if cL == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i4 = Fn4452(m, i3, c)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	d = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, d)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aM == 0 {
		goto k
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if i8 == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(aM)+104))
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+24)))
	if i9 == 149 {
		goto aE
	}
	bz = dW + 20
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	dY = *(*int32)(unsafe.Add(a, uint32(bz)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if ja&64 != 0 {
		goto aF
	}
	jb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = jb + 1
	d0 = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = d0
	d2 = jc
aG:
	jd = 11293492
	je = *(*int32)(unsafe.Add(a, _consts[7]))
	d3 = *(*int32)(unsafe.Add(a, uint32(je)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d4 + aN
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = 24
	d6 = d4 * d5
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = d6 + jg
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = d3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	d7 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d7
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d8 = 2
	d9 = (d7 | jh) << (uint(d8) % 32)
	ji = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(d9+ji)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jk+d9))) = d6
	jl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jl + aN
	ea = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ea
	jm = *(*int32)(unsafe.Add(a, _consts[7]))
	eb = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec + aN
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = ec * d5
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = ed + jo
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = jn
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	ee = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ee
	jp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ef = (ee | jp) << (uint(d8) % 32)
	jq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ef+jq)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(js+ef))) = ed
	jt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jt + aN
	p = E
l:
	if bj != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if L == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if jS&64 != 0 {
		goto aH
	}
	jT = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = jT + 1
	ez = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	eA = jU
	eB = ez
aI:
	jV = *(*int32)(unsafe.Add(a, _consts[7]))
	eC = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eD + eE
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = eD * 24
	jX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = eF + jX
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = eC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(N))) = eA
	eG = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eG
	jY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = (eG | jY) << 2
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j0 = *(*int32)(unsafe.Add(a, uint32(eH+jZ)))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+eH))) = eF
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j2 + eE
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j3 == 8 {
		goto aJ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eM == 0 {
		goto aK
	}
	ak = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	eN = 28
	eO = 12
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if kc&64 != 0 {
		bD = ak
		bE = eN
		bF = eO
		aV = 6
		goto A
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = kd + 1
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = ke
	bE = eN
	bF = eO
	aV = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	kO = *(*int32)(unsafe.Add(a, _consts[7]))
	fg = *(*int32)(unsafe.Add(a, uint32(kO+bF)))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fh + fi
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = fh * 24
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = fj + kQ
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = kP
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	fk = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = fk
	kR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fl = (fk | kR) << 2
	kS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(fl+kS)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kU+fl))) = fj
	kV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kV + fi
	fm = bE
aL:
	fn = *(*int32)(unsafe.Add(a, _consts[7]))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+fm)))
	fp = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fq + fr
	fs = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = fq * 24
	kX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = ft + kX
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	fu = *(*int32)(unsafe.Add(a, uint32(fp)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = fu
	kY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = (fu | kY) << 2
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(fv+kZ)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k1+fv))) = ft
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k2 + fr
aK:
	if cL != 0 {
		goto m
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if k3 == 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	fH = 10215564
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	b2 = fH
aN:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	if mp&8 == 0 {
		b4 = b2
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+5)))
	if mq&64 == 0 {
		b4 = b2
		goto B
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gf)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+32))
	m.StepsLeft = b - 1
	mu = Fn243(m, mt, 8438990, 18, mr)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	mv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(mv) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	mw = Fn4433(m, ax)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = mw
	my = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if my&64 != 0 {
		goto C
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = mz - 1
C:
	gg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	mB = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	b3 = mA * 24
	W = mB
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 != 0 {
		goto aP
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = mQ
B:
	mR = *(*int32)(unsafe.Add(a, _consts[7]))
	gn = *(*int32)(unsafe.Add(a, uint32(mR)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gp + gq
	nc = *(*int64)(unsafe.Add(a, uint32(c)+4))
	gr = gp * 24
	mS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = gr + mS
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = gn
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = nc
	*(*int32)(unsafe.Add(a, uint32(az))) = b4
	gs = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = gs
	mT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gt = (gs | mT) << 2
	mU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mV = *(*int32)(unsafe.Add(a, uint32(gt+mU)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(mW+gt))) = gr
	mX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = mX + gq
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	mZ = Fn4454(m, mY, c)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if mZ == -1 {
		goto D
	}
	X = d
	Y = aF + 1
aQ:
	m1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if m1 != 0 {
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if base.B2i32(i == 0)|bj|base.B2i32(m2&196608 != 131072) != 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gu == 0 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if m3 == 1 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(i)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+24)))
	if m5 != 73 {
		y = e
		ab = X
		n = p
		ac = i
		ad = Y
		goto d
	}
	k = e
	ae = X
	bj = 1
	aF = Y
	goto ag
a:
	m.StepsLeft = b
	return
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ac:
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	gy = 11296596
	*(*int64)(unsafe.Add(a, _consts[4])) = -4294967296
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if b8 != 0 {
		goto aR
	}
	b9 = 11295648
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if a7 == 0 {
		goto aT
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if a8 != 0 {
		goto aU
	}
aV:
	b9 = a7 + 32
	goto aS
E:
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	if cb == -1 {
		goto aW
	}
	ce = cb
aX:
	aD = ce
aY:
	if l == 0 {
		goto F
	}
	if Z == l {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if bb != gH {
		goto G
	}
	cf = 16
	bc = 0
	if bb == bc {
		bg = bc
		goto H
	}
	bd = l + cf
	be = Z + cf
	cg = bb
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ch == ci {
		goto a1
	}
	bg = ch - ci
H:
	ck = base.B2i32(bg == 0)
a2:
	if ck == 0 {
		goto G
	}
	if aD == b7 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, h)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if gK&64 != 0 {
		goto a3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = gL + 1
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = gN
	cm = gM
	bh = 262
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	gO = 11293492
	gP = *(*int32)(unsafe.Add(a, _consts[7]))
	cn = *(*int32)(unsafe.Add(a, uint32(gP)))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = co + aE
	cp = 24
	cq = co * cp
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = cq + gQ
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	cr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = 2
	ct = (cr | gR) << (uint(cs) % 32)
	gS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(ct+gS)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(gU+ct))) = cq
	gV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = gV + aE
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu
	gW = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cw + aE
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = cw * cp
	gY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = cx + gY
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = gX
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	cy = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cy
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cz = (cy | gZ) << (uint(cs) % 32)
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(cz+g0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(g2+cz))) = cx
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g3 + aE
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(cA)+332))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if g4&64 == 0 {
		goto a5
	}
	cB = aa
	cC = cA
	bi = 6
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cE + cF
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = cE * 24
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = cG + g9
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cH
	ha = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = (cH | ha) << 2
	hb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(cI+hb)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(hd+cI))) = cG
	he = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = he + cF
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	hf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hg = Fn4452(m, hf, c)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, _consts[9])) = b7
	*(*int32)(unsafe.Add(a, _consts[4])) = Z
	goto ad
aR:
	ca = b8
a7:
	l = ca
	goto E
a8:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)+104))
	ca = gA
	goto a7
aT:
	l = 0
	goto E
aU:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if gz != 1 {
		goto a8
	}
	goto aV
aW:
	cc = 11295648
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aB == 0 {
		goto ba
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if a9 != 0 {
		goto bb
	}
bc:
	cc = aB + 32
	goto a9
bd:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto be
	}
	gD = *(*int32)(unsafe.Add(a, _consts[10]))
	if gD == 0 {
		goto n
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+24)))
	if gE != 149 {
		goto n
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if gF != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	if cd != 0 {
		ba = cd
		goto I
	}
n:
	ba = aC
I:
	gG = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ce = gG
	goto aX
ba:
	aD = 0
	goto aY
bb:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if gB != 1 {
		goto bd
	}
	goto bc
be:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)+68))
	ba = gC
	goto I
aZ:
	ck = 1
	goto a2
a1:
	bf = 1
	cj = cg - bf
	if cj != 0 {
		bd = bd + bf
		be = be + bf
		cg = cj
		goto a0
	}
	bg = bc
	goto H
a3:
	cl = l
	cm = b6
	bh = 6
	goto a4
a5:
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5 + 1
	g6 = *(*int32)(unsafe.Add(a, _consts[7]))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = g7
	cC = g6
	bi = 262
	goto a6
ae:
	cJ = aA
	cK = 0
	goto af
D:
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	goto D
bf:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
	b5 = 7
	goto o
ah:
	hj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hj != 0 {
		af = k
		goto p
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if hk != 8 {
		af = k
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	hm = *(*int32)(unsafe.Add(a, _consts[5]))
	if hl != hm {
		af = k
		goto p
	}
	bl = k + 32
	bm = cO
	cP = bl
	r = bm
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	hn = *(*int32)(unsafe.Add(a, uint32(r)+128))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+128))
	if ho != 0 {
		goto bh
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hr)+32)) = cQ
	hs = *(*int32)(unsafe.Add(a, uint32(r)+48))
	af = hs
p:
	ht = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e = af
	bn = ht
	goto ai
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(r)+48))
	*(*int32)(unsafe.Add(a, uint32(hp)+32)) = cQ
	hq = *(*int32)(unsafe.Add(a, uint32(r)+128))
	bl = r + 48
	bm = hq
	cP = bl
	r = bm
	goto bg
aj:
	if cR&131072 == 0 {
		goto c
	}
	bq = bn
	i = 0
	goto t
al:
	hA = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(hA)+32)) = cU
	hB = *(*int32)(unsafe.Add(a, uint32(s)+128))
	bo = s + 48
	bp = hB
	cT = bo
	s = bp
	goto ak
u:
	c9 = cV
	da = 0
	goto au
an:
	hI = *(*int32)(unsafe.Add(a, uint32(cX)))
	br = e + hI
	goto v
am:
	hH = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = hH
	goto ao
aq:
	hL = *(*int32)(unsafe.Add(a, uint32(c1)))
	bs = e + hL
	goto w
ap:
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = hK
	goto ar
as:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	c5 = j + 32
	c6 = 0
	if base.I32_popcnt(c4) != 1 {
		bt = c6
		goto J
	}
	switch base.I32_ctz(c4) {
	case 0:
		goto bi
	case 1, 2, 3:
		goto bj
	default:
		bt = c6
	}
J:
	c7 = bt
bk:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+8)))
	if hP == 0 {
		goto b
	}
	c8 = 1
	goto at
bj:
	hO = *(*int32)(unsafe.Add(a, uint32(c5)))
	bt = e + hO
	goto J
bi:
	hN = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = hN
	goto bk
av:
	hS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hS == db {
		goto b
	}
	goto aw
ax:
	dc = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	de = ah
	df = dc
	goto ay
az:
	dn = *(*int32)(unsafe.Add(a, _consts[11]))
	if dn == 0 {
		bu = aH + 112
		goto x
	}
	bu = dn + 20
	goto x
aA:
	h9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = ia
	bv = 262
	goto aB
aC:
	m.StepsLeft = b - 1
	C = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, C)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if hG == 0 {
		goto bl
	}
bm:
	if da != 0 {
		goto bn
	}
bo:
	if c9 != 0 {
		goto bp
	}
bq:
	iV = *(*int32)(unsafe.Add(a, _consts[7]))
	dP = *(*int32)(unsafe.Add(a, uint32(iV)+32))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dQ + dR
	dS = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = dQ * 24
	iX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = dT + iX
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dP
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iW
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	dU = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dU
	iY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dV = (dU | iY) << 2
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(dV+iZ)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i1+dV))) = dT
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i2 + dR
	goto aD
bl:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	dE = j + 4
	dF = 0
	if base.I32_popcnt(dD) != 1 {
		bw = dF
		goto K
	}
	switch base.I32_ctz(dD) {
	case 0:
		goto br
	case 1, 2, 3:
		goto bs
	default:
		bw = dF
	}
K:
	aJ = bw
bt:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+9)))
	if iF != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	iH = Fn4452(m, C, aJ)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto bm
bs:
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	bw = e + iE
	goto K
br:
	iD = *(*int32)(unsafe.Add(a, uint32(dE)))
	aJ = iD
	goto bt
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	iG = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = iG + 1
	goto bv
bn:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	dI = j + 8
	dJ = 0
	if base.I32_popcnt(dH) != 1 {
		bx = dJ
		goto L
	}
	switch base.I32_ctz(dH) {
	case 0:
		goto bw
	case 1, 2, 3:
		goto bx
	default:
		bx = dJ
	}
L:
	aK = bx
by:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+9)))
	if iL != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	iN = Fn4452(m, C, aK)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bo
bx:
	iK = *(*int32)(unsafe.Add(a, uint32(dI)))
	bx = e + iK
	goto L
bw:
	iJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aK = iJ
	goto by
bz:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	iM = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = iM + 1
	goto bA
bp:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+53)))
	dM = j + 32
	dN = 0
	if base.I32_popcnt(dL) != 1 {
		by = dN
		goto M
	}
	switch base.I32_ctz(dL) {
	case 0:
		goto bB
	case 1, 2, 3:
		goto bC
	default:
		by = dN
	}
M:
	aL = by
bD:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+9)))
	if iR != 0 {
		goto bE
	}
bF:
	m.StepsLeft = b - 1
	iT = Fn4452(m, C, aL)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto bq
bC:
	iQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	by = e + iQ
	goto M
bB:
	iP = *(*int32)(unsafe.Add(a, uint32(dM)))
	aL = iP
	goto bD
bE:
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	iS = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = iS + 1
	goto bF
k:
	H = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if H == aO {
		p = aO
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bA == 0 {
		goto N
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ju != 1 {
		goto N
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	if jv&4 == 0 {
		p = aO
		goto l
	}
N:
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if I == 0 {
		H = I
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bB == 0 {
		H = I
		goto q
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if jw == 1 {
		H = I
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if jx&64 != 0 {
		goto bG
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = jy + 1
	eh = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eh
	jz = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = jz
	ej = eh
bH:
	jA = 11293492
	jB = *(*int32)(unsafe.Add(a, _consts[7]))
	ek = *(*int32)(unsafe.Add(a, uint32(jB)))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el + aP
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = 24
	en = el * em
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = en + jD
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ek
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = jC
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	eo = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = eo
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ep = 2
	eq = (eo | jE) << (uint(ep) % 32)
	jF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(eq+jF)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jH+eq))) = en
	jI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jI + aP
	jJ = *(*int32)(unsafe.Add(a, uint32(I)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = er
	jK = *(*int32)(unsafe.Add(a, _consts[7]))
	es = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jJ)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = eu * em
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = ev + jM
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = es
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(K))) = et
	ew = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ew
	jN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ex = (ew | jN) << (uint(ep) % 32)
	jO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jP = *(*int32)(unsafe.Add(a, uint32(ex+jO)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jQ+ex))) = ev
	jR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = jR + aP
	p = aO
	goto l
aE:
	dX = *(*int32)(unsafe.Add(a, _consts[11]))
	if dX == 0 {
		bz = aM + 112
		goto y
	}
	bz = dX + 20
	goto y
aF:
	dZ = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ
	d1 = dZ
	d2 = E
	goto aG
bG:
	eg = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eg
	ei = aj
	ej = eg
	goto bH
e:
	goto bf
f:
	kG = *(*int32)(unsafe.Add(a, _consts[7]))
	fa = *(*int32)(unsafe.Add(a, uint32(kG)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fb + fc
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	bC = 24
	m8 = *(*int64)(unsafe.Add(a, uint32(c)))
	fd = fb * bC
	kH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = fd + kH
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = fa
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(ap))) = m8
	fe = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = fe
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ff = (fe | kI) << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kK = *(*int32)(unsafe.Add(a, uint32(ff+kJ)))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kL+ff))) = fd
	kM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kM + fc
	if l2&1 == 0 {
		fm = bC
		goto aL
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = kN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	bD = t
	bE = bC
	bF = 16
	aV = 776
	goto A
O:
	ao = 6
	goto f
z:
	al = 0
	if i == al {
		O = al
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eP == 0 {
		O = al
		goto g
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if kf == 1 {
		O = al
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+24)))
	if kg != 73 {
		O = al
		goto g
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	O = kh
g:
	if base.I32_popcnt(O) != 1 {
		goto bI
	}
	switch base.I32_ctz(O) {
	case 0:
		goto bJ
	case 1:
		aT = 60
		goto h
	case 2:
		goto bK
	case 3:
		goto bL
	case 4:
		goto bM
	default:
	}
bI:
	if p == 0 {
		goto bN
	}
	eS = *(*int32)(unsafe.Add(a, _consts[7]))
	kj = *(*int32)(unsafe.Add(a, uint32(eS)+40))
	an = kj
	aU = eS
r:
	e3 = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e5 + e6
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = e5 * 24
	kz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = e7 + kz
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	e8 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = e8
	kA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e9 = (e8 | kA) << 2
	kB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(e9+kB)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kD+e9))) = e7
	kE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kE + e6
	goto m
aH:
	ey = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	eA = L
	eB = ey
	goto aI
aJ:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eI != 0 {
		goto bO
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+68))
	if eJ == 161 {
		goto bP
	}
	m.StepsLeft = b - 1
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+4)))
	if kb&64 != 0 {
		goto bQ
	}
	eL = 262
bR:
	ao = eL
	goto f
bO:
	aR = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if j4&64 != 0 {
		goto O
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = j5 + 1
	ao = 262
	goto f
bP:
	j7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if j8&64 != 0 {
		goto O
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = j9 + 1
	ao = 262
	goto f
bQ:
	eL = 6
	goto bR
bN:
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	X = ae
	Y = aF
	goto aQ
h:
	eT = *(*int32)(unsafe.Add(a, _consts[7]))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+aT)))
	if n == 0 {
		an = eU
		aU = eT
		goto r
	}
	m.StepsLeft = b - 1
	eV = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if kl&64 != 0 {
		goto bS
	}
	km = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = km + 1
	eW = 262
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eW
	m.StepsLeft = b - 1
	kn = Fn4452(m, eV, c)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = 11293492
	kq = *(*int32)(unsafe.Add(a, _consts[7]))
	eX = *(*int32)(unsafe.Add(a, uint32(kq)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eZ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eY + eZ
	e0 = eY * 24
	kr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = e0 + kr
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eX
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = e1
	ks = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e2 = (e1 | ks) << 2
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(e2+kt)))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(kv+e2))) = e0
	kw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kw + eZ
	kx = *(*int32)(unsafe.Add(a, _consts[7]))
	an = eU
	aU = kx
	goto r
bL:
	aT = 64
	goto h
bM:
	aT = 72
	goto h
bK:
	aT = 68
	goto h
bJ:
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
	ki = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	an = ki
	aU = eR
	goto r
bS:
	eW = 6
	goto bT
P:
	bW = bV + u - bU
	U = 0
	V = bU
	a4 = 0 - bV
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != u {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bW
	l8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l8 + (bW - l7)
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f6)+24)) = u
	b2 = f6
	goto aN
Q:
	bU = 0
	fZ = bG
	a3 = e + 48
	bV = aq
	goto P
R:
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+60))
	fY = 4
	lY = *(*int32)(unsafe.Add(a, uint32(fX)+44))
	bU = ar
	fZ = fW
	a3 = e + lX<<(uint(fY)%32) + lY<<(uint(fY)%32) + 48
	bV = ar + aq
	goto P
bW:
	fI = 0
	q = bG
	at = fI
	bM = fI
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == at {
		goto bY
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+80))
	au = *(*int32)(unsafe.Add(a, uint32(lw+bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(bN+(fK|lx)<<2)))
	if fL == -1 {
		goto S
	}
	bO = fL + bN
	fM = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if fM == au {
		bQ = bO
		goto T
	}
	aZ = bO
	a0 = fM
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if base.B2i32(a0 == 0)|base.B2i32(ly != fK) != 0 {
		goto U
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	lz = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fN != lz {
		goto U
	}
	m.StepsLeft = b - 1
	lA = Fn6380(m, a0+16, au+16, fN)
	a = m.M
	b = m.StepsLeft
	if lA == 0 {
		bQ = aZ
		goto T
	}
U:
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if fO == -1 {
		goto S
	}
	bP = fO + bN
	fP = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if fP != au {
		aZ = bP
		a0 = fP
		goto bZ
	}
	bQ = bP
T:
	av = bQ
b0:
	if av == 0 {
		goto b1
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if lB != 12 {
		T = av
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+8)))
	if lC != 0 {
		goto b2
	}
	fR = 0
b3:
	T = fR
V:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+32))
	m.StepsLeft = b - 1
	bR = Fn243(m, lE, 8438990, 18, at)
	a = m.M
	b = m.StepsLeft
	lF = base.B2i32(bR != 0)
	if T != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bR != 0 {
		goto W
	}
	fT = 1
b5:
	lV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fU = fT
	fV = lV
b6:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fU
	*(*int32)(unsafe.Add(a, uint32(q+4))) = lW
b7:
	q = q + 16
	at = at + 1
	bM = bM + 4
	goto bX
aM:
	fw = 1
	m.StepsLeft = b - 1
	g = Fn4410(m, u)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if g == 0 {
		b5 = fw
		goto o
	}
	fx = 1
	m.StepsLeft = b - 1
	k5 = Fn4414(m, g, fx, fx)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if k5 == -1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bG = k8 + aq<<4
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if k9 != 2 {
		goto Q
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+6)))
	if la&4 != 0 {
		goto Q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if uint32(u) < uint32(fy) {
		goto b9
	}
	ar = fy
ca:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if lb&16 != 0 {
		goto bW
	}
	fz = 0
	as = fz
	aW = fz
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bG + aW
	if ar == as {
		fW = S
		goto R
	}
	lc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	m.StepsLeft = b - 1
	bI = Fn243(m, ld, 8438990, 18, as)
	a = m.M
	b = m.StepsLeft
	le = base.B2i32(bI != 0)
	fA = e + aW
	bJ = *(*int32)(unsafe.Add(a, uint32(fA+56)))
	if bJ != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if bI != 0 {
		goto X
	}
	fE = 1
cd:
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fF = fE
	fG = lt
ce:
	lu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	*(*int32)(unsafe.Add(a, uint32(S+8))) = fF
	*(*int32)(unsafe.Add(a, uint32(S+4))) = lu
cf:
	as = as + 1
	aW = aW + 16
	goto cb
b8:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	b5 = fw
	goto o
b9:
	ar = u
	goto ca
X:
	fD = c + 16
	lj = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	lk = Fn707(m, fD, lj)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn235(m, lm, c+32)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(S+4))) = m9
	*(*int32)(unsafe.Add(a, uint32(S))) = lo
	lp = *(*int32)(unsafe.Add(a, _consts[8]))
	if lp == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn4547(m, fD)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bL = as + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bL
	lr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bL
	ls = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL + (ls - lr)
	goto e
cc:
	fB = fA + 48
	if bJ&255 == 10 {
		goto cg
	}
	aX = bJ
	bK = fB
ch:
	aY = *(*int32)(unsafe.Add(a, uint32(bK)))
	lg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	if bI != 0 {
		goto X
	}
	if aX&65280 == 0 {
		fF = aX
		fG = aY
		goto ce
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fE = li
	goto cd
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	lf = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	aX = lf
	bK = fC + 8
	goto ch
bY:
	fW = q
	goto R
S:
	av = 0
	goto b0
b1:
	T = 0
	goto V
b2:
	fR = fQ
	goto b3
W:
	fS = c + 16
	lL = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	lM = Fn707(m, fS, lL)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn235(m, lO, c+32)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(c)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = lQ
	*(*int64)(unsafe.Add(a, uint32(q))) = na
	lR = *(*int32)(unsafe.Add(a, _consts[8]))
	if lR == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	Fn4547(m, fS)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bT = at + aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bT
	lT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bT
	lU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bT + (lU - lT)
	goto e
b4:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if lG == 10 {
		goto ci
	}
	a1 = T
cj:
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	lI = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = lI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	if bR != 0 {
		goto W
	}
	if bS&65280 == 0 {
		fU = bS
		fV = a2
		goto b6
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = lJ + 1
	lK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fT = lK
	goto b5
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = lH + 8
	goto cj
Y:
	ge = 1
	U = U + 16
	V = V + ge
	a4 = a4 - ge
	goto bU
Z:
	gb = c + 16
	mf = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	mg = Fn707(m, gb, mf)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn235(m, mi, c+32)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nb = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(aw+4))) = nb
	*(*int32)(unsafe.Add(a, uint32(aw))) = mk
	ml = *(*int32)(unsafe.Add(a, _consts[8]))
	if ml == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4547(m, gb)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gc
	gd = gc - a4
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gd
	mn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gd
	mo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = mo - mn - a4
	goto e
s:
	me = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = b0
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = me
	goto Y
aa:
	md = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = ga
	b1 = md
	goto s
ab:
	f8 = U + a3
	if bY&255 == 10 {
		goto ck
	}
	a5 = bY
	bZ = f8
cl:
	a6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ma = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ma
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6
	if f7 != 0 {
		goto Z
	}
	if a5&65280 == 0 {
		b0 = a5
		b1 = a6
		goto s
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = mb + 1
	mc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ga = mc
	goto aa
bV:
	aw = U + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	f1 = base.B2i32(uint32(V) < uint32(bX))
	if f1 == 0 {
		goto cm
	}
cn:
	if uint32(V) < uint32(bX) {
		goto co
	}
	f2 = bX
cp:
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	m.StepsLeft = b - 1
	f3 = Fn243(m, l5, 8438990, 18, f2)
	a = m.M
	b = m.StepsLeft
	l6 = base.B2i32(f3 != 0)
	f4 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f4 != 0 {
		bY = f4
		f7 = l6
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	if f3 != 0 {
		goto Z
	}
	ga = 1
	goto aa
cq:
	f5 = *(*int32)(unsafe.Add(a, uint32(U+a3+8)))
	if f5 != 0 {
		bY = f5
		f7 = 0
		goto ab
	}
	b0 = 1
	b1 = f1
	goto s
cm:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+5)))
	if lZ&64 == 0 {
		goto cq
	}
	goto cn
co:
	f2 = V
	goto cp
ck:
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(f9)+16))
	a5 = l9
	bZ = f9 + 8
	goto cl
aP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if gh != 0 {
		goto cr
	}
cs:
	gm = 24
	b3 = b3 - gm
	W = W + gm
	goto aO
cr:
	if gh == 10 {
		goto ct
	}
	ay = W
cu:
	gi = *(*int32)(unsafe.Add(a, uint32(W+20)))
	if mu != 0 {
		goto cv
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if mL != 0 {
		goto cw
	}
cx:
	mN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mO = Fn4441(m, mN, gi, ay)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	gl = mO
cy:
	if gl == -1 {
		goto e
	}
	goto cs
ct:
	mC = *(*int32)(unsafe.Add(a, uint32(W)))
	ay = mC + 8
	goto cu
cv:
	gj = c + 32
	mD = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	mE = Fn707(m, gj, mD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn235(m, mG, ay)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	mJ = Fn4441(m, mI, gi, gj)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	gl = mJ
	goto cy
cw:
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	mM = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = mM + 1
	goto cx
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fl, c, cl, fm, fn, fo, k, fp, cm, fq, fr, a8, a9, fs, cn, ba int32
	var co, ak, al, ft, cp, fu, fv, cq, bb, cr, bc, bd, fw, be, cs, fx int32
	var ct, fy, fz, fA, fB, fC, cu, bf, bg, bh, fD, bi, fE, fF, y, cv int32
	var fG, z, D, fH, fI, fJ, cw, fK, cx, fL, cy, fM, cz, fN, fO, E int32
	var F, fP, fQ, cA, fR, cB, fS, fT, fU, fV, cC, bj, G, fW, fX, fY int32
	var cD, cE, am, bk, fZ, an, f0, f1, f2, f3, cF, bl, f4, cG, cH, cI int32
	var cJ, e, ao, U, cK, bm, cL, cM, bn, H, f5, cN, n, cO, bo, ap int32
	var V, cP, bp, cQ, cR, bq, I, f6, cS, aq, cT, br, W, bs, J, A int32
	var f7, f8, cU, cV, B, cW, f9, ga, bt, bu, gb, cX, bv, cY, ar, as int32
	var gc, cZ, gd, ge, c0, bw, c1, bx, by, gf, c2, c3, c4, c5, at, bz int32
	var K, X, L, gg, Y, gh, c6, gi, c7, bA, bB, gj, gk, o, c8, c9 int32
	var au, Z, da, bC, db, dc, bD, N, gl, dd, d, de, df, av, bE, aw int32
	var bF, gm, gn, gp, ax, gq, gr, bG, dg, aa, p, C, gs, gt, gu, bH int32
	var f, ay, bI, bJ, az, dh, di, gv, gw, aA, dj, dk, gx, gy, aB, dl int32
	var dm, gz, gA, aC, dn, do, gB, gC, q, dp, gD, dq, gE, gF, gG, gH int32
	var ab, gI, gJ, gK, bK, g, aD, bL, bM, aE, dr, ds, gL, gM, aF, dt int32
	var du, gN, gO, aG, dv, dw, gP, gQ, aH, dx, dy, gR, gS, r, dz, gT int32
	var dA, gU, gV, gW, dB, gX, dC, gY, ac, gZ, g0, aI, g1, g2, g3, g4 int32
	var g5, g6, dD, bN, aJ, ad, dE, bO, dF, dG, bP, O, g7, dH, ae, l int32
	var bQ, af, w, bR, bS, aK, g8, g9, ha, dI, bT, dJ, hb, dK, dL, hc int32
	var dM, hd, he, bU, dN, hf, dO, dP, hg, hh, hi, hj, bV, bW, hk, hl int32
	var hm, hn, dQ, dR, dS, dT, ho, hp, aL, hq, hr, hs, ht, hu, hv, dU int32
	var aM, hw, hx, dV, hy, bX, dW, hz, dX, dY, hA, dZ, hB, hC, bY, hD int32
	var hE, hF, aN, aO, hG, hH, hI, hJ, hK, hL, ag, bZ, d0, d1, b0, d2 int32
	var hM, d3, d4, hN, d5, hO, hP, b1, hQ, d6, hR, hS, hT, hU, hV, aP int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, d7, ah, h5, h6, h7, ai, h8 int32
	var h9, ia, ib, ic, b2, id, d8, d9, ie, ig, ih, aQ, ii, ij, ea, ik int32
	var il, im, in, io, ip, iq, ir, eb, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, ec, iC, aR, aS, aT, aU, iD, iE, iF, iG, ed, iH, iI, ee int32
	var b3, ef, eg, iJ, iK, iL, iM, iN, iO, b4, iP, iQ, eh, b5, iR, iS int32
	var iT, iU, iV, iW, b6, b7, b8, P, ei, iX, ej, Q, ek, iY, el, iZ int32
	var i0, R, em, i1, en, i2, S, eo, i3, ep, i4, i5, b9, eq, i6, er int32
	var es, et, eu, ev, i7, j, i8, i9, ja, jb, ca, h, aV, cb, cc, aW int32
	var ew, ex, jc, jd, aX, ey, ez, je, jf, aY, eA, eB, jg, jh, aZ, eC int32
	var eD, ji, jj, s, eE, jk, eF, jl, jm, jn, eG, jo, eH, jp, jq, eI int32
	var jr, js, t, jt, ju, cd, i, jv, a0, ce, cf, a1, eJ, eK, jw, jx int32
	var a2, eL, eM, jy, jz, a3, eN, eO, jA, jB, a4, eP, eQ, jC, jD, u int32
	var eR, jE, eS, eT, jF, eU, jG, jH, jI, jJ, a5, jK, jL, a6, jM, jN int32
	var jO, eV, eW, jP, cg, ch, jQ, jR, eX, eY, eZ, jS, ci, e0, e1, jT int32
	var e2, e3, jU, e4, jV, cj, jW, jX, e5, x, v, aj, e6, e7, e8, e9 int32
	var jY, fa, fb, jZ, fc, j0, j1, j2, T, j3, fd, fe, j4, ff, ck, j5 int32
	var j6, j7, j8, fg, a7, j9, fh, ka, fi, kb, kc, kd, ke, fj, kf, kg int32
	var kh, ki, kj, kk, fk, kl, km, kn, ko int64
	_, _, _, _ = fo, fq, fX, f9
	fl = m.G0
	c = fl - 272
	m.G0 = c
	cl = *(*int32)(unsafe.Add(a, uint32(l11)))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if fm == 1 {
		goto as
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if cl == fn {
		goto C
	}
at:
	fo = 11296688
	m.StepsLeft = b - 1
	k = Fn561(m, l9, l3)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm == 0 {
		goto au
	}
	a8 = cm
av:
	a9 = *(*int32)(unsafe.Add(a, _consts[13]))
	fs = *(*int32)(unsafe.Add(a, _consts[14]))
	cn = *(*int32)(unsafe.Add(a, uint32(a9+(fs|a8)<<2)))
	if cn == -1 {
		goto D
	}
	ba = cn + a9
	co = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if co == k {
		bc = ba
		goto E
	}
	ak = ba
	al = co
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if base.B2i32(al == 0)|base.B2i32(ft != a8) != 0 {
		goto F
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cp != fu {
		goto F
	}
	m.StepsLeft = b - 1
	fv = Fn6380(m, al+16, k+16, cp)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		bc = ak
		goto E
	}
F:
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cq == -1 {
		goto D
	}
	bb = cq + a9
	cr = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if cr != k {
		ak = bb
		al = cr
		goto aw
	}
	bc = bb
E:
	bd = bc
ax:
	if bd != 0 {
		goto ay
	}
	be = 0
az:
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cs&64 != 0 {
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	ct = fx - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto o
	}
	if cs&128 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
o:
	if be != 0 {
		a6 = be
		goto G
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if fz&1 != 0 {
		goto aB
	}
	if l6 == 0 {
		goto H
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	bf = fC * 24
	bg = cu + 20
	bh = cu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == 0 {
		goto H
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if fD != 20 {
		goto aD
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fE
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8527666, c+224)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn559(m, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
p:
	m.G0 = c + 272
	m.StepsLeft = b
	return
q:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if jQ != 8 {
		goto aE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eY = 4194320
	if eX&eY != eY {
		goto aF
	}
	eZ = 0
aG:
	jS = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	ci = eX
	e0 = eZ
	e1 = jS
aH:
	if ci&262144 != 0 {
		goto aI
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e2 = jT
aJ:
	if int32(uint32(ci&4194304)>>22) != 0 {
		goto aK
	}
	e3 = 536870912
aL:
	m.StepsLeft = b - 1
	Fn171(m, l0, cg, e2, e1, e0, 0, e3)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if jV&64 != 0 {
		goto aM
	}
	e5 = 0
aN:
	x = l5
	v = 0
	aj = e5
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 != v {
		goto aP
	}
	if l6 == 0 {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = kf + 1
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = l6
	m.StepsLeft = b - 1
	Fn194(m, l0, aj, c+256)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto p
C:
	eW = *(*int32)(unsafe.Add(a, uint32(l11)+4))
	if eW != 0 {
		cg = eW
		goto q
	}
	goto f
as:
	if l3 != cl {
		goto at
	}
	goto C
G:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if jM&8 != 0 {
		cg = a6
		goto q
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if jN != 1 {
		goto aQ
	}
	eV = l3
aR:
	*(*int32)(unsafe.Add(a, uint32(l11)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l11))) = eV
	cg = a6
	goto q
a:
	m.StepsLeft = b
	return
au:
	m.StepsLeft = b - 1
	fq = Fn4386(m, k)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = fr
	goto av
D:
	bd = 0
	goto ax
ay:
	fw = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = fw
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto o
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = fA
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8392288, c+240)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto f
H:
	y = l13 & 1
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(l4) < uint32(cv) {
		goto aS
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(l4) <= uint32(cz) {
		goto r
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if fN&64 != 0 {
		goto r
	}
	fO = m.G0
	E = fO - 16
	m.G0 = E
	m.StepsLeft = b - 1
	F = Fn3095(m, l3)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	m.StepsLeft = b - 1
	Fn4374(m, 8457689, E)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cA&64 != 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	cB = fR - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = cB
	if cB != 0 {
		goto s
	}
	if cA&128 != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn4827(m, F)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
s:
	m.G0 = E + 16
	goto f
aD:
	bi = 24
	bf = bf - bi
	bg = bg + bi
	bh = bh + bi
	goto aC
r:
	fT = *(*int32)(unsafe.Add(a, _consts[15]))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if fU == 8 {
		goto aU
	}
	cC = l2
aV:
	bj = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.StepsLeft = b - 1
	G = Fn4865(m, 4096)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = G + 4096
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 16
	fX = 11294912
	fY = *(*int32)(unsafe.Add(a, _consts[16]))
	cD = *(*int32)(unsafe.Add(a, _consts[9]))
	if cD == -1 {
		goto aW
	}
	cG = cD
aX:
	cH = cG
aY:
	*(*int32)(unsafe.Add(a, _consts[16])) = cH
	if y != 0 {
		goto aZ
	}
	e = l4
a0:
	if uint32(e) < 268435456 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567614, c+16)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if y != 0 {
		goto r
	}
	fG = m.G0
	z = fG - 16
	m.G0 = z
	m.StepsLeft = b - 1
	D = Fn3095(m, l3)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(z))) = D
	if uint32(fI) < uint32(fJ) {
		goto a2
	}
	cw = 8391812
a3:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cw
	m.StepsLeft = b - 1
	Fn4374(m, 8457757, z)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cx&64 != 0 {
		goto t
	}
	fL = *(*int32)(unsafe.Add(a, uint32(D)))
	cy = fL - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto t
	}
	if cx&128 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
t:
	m.G0 = z + 16
	goto f
a2:
	cw = 8401762
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn6405(m, D)
	a = m.M
	b = m.StepsLeft
	goto t
aT:
	m.StepsLeft = b - 1
	Fn6405(m, F)
	a = m.M
	b = m.StepsLeft
	goto s
aU:
	fV = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = fV + 16
	goto aV
aW:
	cE = 11295648
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(cE)))
	if am == 0 {
		goto a6
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bk != 0 {
		goto a7
	}
a8:
	cE = am + 32
	goto a5
a9:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto ba
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if f1 == 0 {
		goto u
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	if f2 != 149 {
		goto u
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if f3 != 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	if cF != 0 {
		bl = cF
		goto I
	}
u:
	bl = an
I:
	f4 = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	cG = f4
	goto aX
a6:
	cH = 0
	goto aY
a7:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if fZ != 1 {
		goto a9
	}
	goto a8
ba:
	f0 = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bl = f0
	goto I
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(cI) < uint32(l4) {
		goto bb
	}
	cJ = cI
bc:
	e = cJ
	goto a0
bb:
	cJ = l4
	goto bc
J:
	c9 = bo + 12
	au = (bo + 19) & 2147483640
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(au) <= uint32(da-bC) {
		goto bd
	}
	db = au + 16
	dc = da - Z
	if uint32(dc) < uint32(db) {
		goto be
	}
	bD = dc
bf:
	m.StepsLeft = b - 1
	N = Fn4873(m, bD)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = Z
	*(*int32)(unsafe.Add(a, _consts[15])) = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = N + bD
	dd = N + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = dd + au
	d = dd
bg:
	if c9 != 0 {
		goto bh
	}
bi:
	de = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(de) {
		goto bj
	}
	df = de
bk:
	av = d + 12
	bE = n + 8
	aw = 0
	bF = av
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == df {
		goto bm
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if jI == 20 {
		goto bn
	}
bo:
	bE = bE + 16
	aw = aw + 1
	bF = bF + 4
	goto bl
bp:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567614, c+32)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ao = e << 4
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	cK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(ao) <= uint32(cK-bm) {
		goto bq
	}
	cL = ao + 16
	cM = cK - U
	if uint32(cM) < uint32(cL) {
		goto br
	}
	bn = cM
bs:
	m.StepsLeft = b - 1
	H = Fn4873(m, bn)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[15])) = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = H + bn
	cN = H + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = cN + ao
	n = cN
bt:
	if 268435456 <= uint32(l4) {
		goto bp
	}
	cO = l4 << 4
	if cO != 0 {
		goto bu
	}
bv:
	bo = e << 2
	ap = (bo + 7) & 2147483640
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(ap) <= uint32(cP-bp) {
		goto bw
	}
	cQ = ap + 16
	cR = cP - V
	if uint32(cR) < uint32(cQ) {
		goto bx
	}
	bq = cR
by:
	m.StepsLeft = b - 1
	I = Fn4873(m, bq)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = V
	*(*int32)(unsafe.Add(a, _consts[15])) = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = I + bq
	cS = I + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = cS + ap
	aq = cS
bz:
	cT = 0
	br = n + 8
	W = cT
	bs = aq
	J = 0
	A = cT
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l4 == W {
		goto bB
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if f7 == 20 {
		goto bC
	}
	c4 = J
	c5 = A
bD:
	br = br + 16
	W = W + 1
	bs = bs + 4
	J = c4
	A = c5
	goto bA
bq:
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + bm
	n = bm
	goto bt
br:
	bn = cL
	goto bs
bu:
	base.MemoryCopy(m, n, l5, cO)
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + bp
	aq = bp
	goto bz
bx:
	bq = cQ
	goto by
bE:
	at = n + 8
	bz = aq
	K = 0
	X = A
	L = A
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == e {
		o = X
		c8 = L
		goto J
	}
	if uint32(K) < uint32(l4) {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(at))) = 20
	*(*int32)(unsafe.Add(a, uint32(bz))) = X
	Y = X + 1
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(gh) <= uint32(K) {
		goto bI
	}
	if uint32(Y) < uint32(L) {
		goto bJ
	}
	c6 = Y
bK:
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if uint32(K) < uint32(gi) {
		goto bL
	}
	c7 = L
bM:
	bA = Y
	bB = c7
K:
	at = at + 16
	bz = bz + 4
	K = K + 1
	X = bA
	L = bB
	goto bF
bB:
	if y != 0 {
		goto bE
	}
	o = A
	c8 = A
	goto J
bC:
	if l7 == 0 {
		goto L
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(W) < uint32(cU) {
		goto bN
	}
	cV = cU
bO:
	B = *(*int32)(unsafe.Add(a, uint32(f8+cV*20)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cW == 0 {
		goto bP
	}
	bt = cW
bQ:
	bu = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bu+(gb|bt)<<2)))
	if cX == -1 {
		goto M
	}
	bv = cX + bu
	cY = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	if cY == B {
		bx = bv
		goto N
	}
	ar = bv
	as = cY
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if base.B2i32(as == 0)|base.B2i32(gc != bt) != 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cZ != gd {
		goto O
	}
	m.StepsLeft = b - 1
	ge = Fn6380(m, as+16, B+16, cZ)
	a = m.M
	b = m.StepsLeft
	if ge == 0 {
		bx = ar
		goto N
	}
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if c0 == -1 {
		goto M
	}
	bw = c0 + bu
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if c1 != B {
		ar = bw
		as = c1
		goto bR
	}
	bx = bw
N:
	by = bx
bS:
	if by == 0 {
		goto L
	}
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	c2 = gf + J
	c3 = J
bT:
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2
	c4 = c3
	c5 = A + 1
	goto bD
L:
	c2 = J
	c3 = J + 1
	goto bT
bN:
	cV = W
	goto bO
bP:
	m.StepsLeft = b - 1
	f9 = Fn4386(m, B)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bt = ga
	goto bQ
M:
	by = 0
	goto bS
bG:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gg != 0 {
		bA = X
		bB = L
		goto K
	}
	goto bH
bI:
	bA = Y
	bB = Y
	goto K
bJ:
	c6 = L
	goto bK
bL:
	c7 = c6
	goto bM
bd:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC + au
	d = bC
	goto bg
be:
	bD = db
	goto bf
bh:
	base.MemoryFill(m, d, int32(0), c9)
	goto bi
bj:
	df = e
	goto bk
bm:
	if y == 0 {
		goto P
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if gm&64 == 0 {
		goto P
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(gp+gn*20)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if gq&64 == 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
P:
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(bG) {
		goto bW
	}
	dg = e
bX:
	aa = bG
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == dg {
		goto bZ
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(n+aa<<4)+8)))
	if jq != 20 {
		goto g
	}
	eI = 0
	jr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	js = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	t = *(*int32)(unsafe.Add(a, uint32(js+jr*20)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if jt&64 == eI {
		goto b0
	}
b1:
	cd = eI
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = t
	m.StepsLeft = b - 1
	i = Fn4348(m, 0, 8397815, c+208)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	a0 = i + 16
	ce = e
	cf = d + 12
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce != 0 {
		goto b4
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 0 {
		goto Q
	}
	eL = 1
	if a2 == i {
		u = eL
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eM != jy {
		goto Q
	}
	m.StepsLeft = b - 1
	jz = Fn6380(m, a2+16, a0, eM)
	a = m.M
	b = m.StepsLeft
	if jz == 0 {
		u = eL
		goto b
	}
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 == 0 {
		goto R
	}
	eN = 1
	if a3 == i {
		u = eN
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eO != jA {
		goto R
	}
	m.StepsLeft = b - 1
	jB = Fn6380(m, a3+16, a0, eO)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		u = eN
		goto b
	}
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 0 {
		goto S
	}
	eP = 1
	if a4 == i {
		u = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eQ != jC {
		goto S
	}
	m.StepsLeft = b - 1
	jD = Fn6380(m, a4+16, a0, eQ)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		u = eP
		goto b
	}
S:
	u = 0
b:
	if u == 0 {
		goto b5
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if eT&64 != 0 {
		goto v
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)))
	eU = jF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto v
	}
	if eT&128 != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
v:
	cd = cd + 1
	goto b2
bU:
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = gr + 1
	goto bV
bW:
	dg = bG
	goto bX
bZ:
	p = 0
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == e {
		goto b8
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(n+p<<4)+8)))
	es = 0
	if int32(1)<<(uint(p)%32)&l14 != 0 {
		goto b9
	}
	et = es
ca:
	if base.B2i32(er == es)|base.B2i32(er == 20)|et != 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(p) < uint32(eu) {
		goto cb
	}
	ev = eu
cc:
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	j = *(*int32)(unsafe.Add(a, uint32(i7+ev*20)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if i8&64 == 0 {
		goto cd
	}
ce:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ja&64 == 0 {
		goto cf
	}
cg:
	ca = 2
	h = j
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = h + 16
	cb = e
	cc = d + 12
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb != 0 {
		goto cj
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		goto T
	}
	ey = 1
	if aX == h {
		s = ey
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	je = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ez != je {
		goto T
	}
	m.StepsLeft = b - 1
	jf = Fn6380(m, aX+16, aV, ez)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		s = ey
		goto c
	}
T:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == 0 {
		goto U
	}
	eA = 1
	if aY == h {
		s = eA
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eB != jg {
		goto U
	}
	m.StepsLeft = b - 1
	jh = Fn6380(m, aY+16, aV, eB)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		s = eA
		goto c
	}
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ == 0 {
		goto V
	}
	eC = 1
	if aZ == h {
		s = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eD != ji {
		goto V
	}
	m.StepsLeft = b - 1
	jj = Fn6380(m, aZ+16, aV, eD)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		s = eC
		goto c
	}
V:
	s = 0
c:
	if s != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(av+p<<2))) = h
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eG&64 != 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(j)))
	eH = jo - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto i
	}
	if eG&128 != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
i:
	p = p + 1
	goto b7
b8:
	if l6 != 0 {
		goto cm
	}
cn:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if gH&64 != 0 {
		goto co
	}
cp:
	m.StepsLeft = b - 1
	dB = Fn580(m, 137)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dC = Fn580(m, 128)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn580(m, 132)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if g0&64 != 0 {
		goto cq
	}
	dD = dB
cr:
	if uint32(o) < 1073741824 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 4
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8567743, c+48)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	C = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+34)) = uint8(gt)
	kh = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ki
	gu = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(C)+32)) = uint16(gu)
	bH = 2
	f = C
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = f + 16
	bI = e
	bJ = d + 12
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto cv
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA == 0 {
		goto W
	}
	dj = 1
	if aA == f {
		q = dj
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dk != gx {
		goto W
	}
	m.StepsLeft = b - 1
	gy = Fn6380(m, aA+16, ay, dk)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		q = dj
		goto d
	}
W:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == 0 {
		goto X
	}
	dl = 1
	if aB == f {
		q = dl
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dm != gz {
		goto X
	}
	m.StepsLeft = b - 1
	gA = Fn6380(m, aB+16, ay, dm)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		q = dl
		goto d
	}
X:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC == 0 {
		goto Y
	}
	dn = 1
	if aC == f {
		q = dn
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if do != gB {
		goto Y
	}
	m.StepsLeft = b - 1
	gC = Fn6380(m, aC+16, ay, do)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		q = dn
		goto d
	}
Y:
	q = 0
d:
	if q != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	goto cn
cv:
	az = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if az == 0 {
		goto Z
	}
	dh = 1
	if f == az {
		q = dh
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if di != gv {
		goto Z
	}
	m.StepsLeft = b - 1
	gw = Fn6380(m, az+16, ay, di)
	a = m.M
	b = m.StepsLeft
	if gw == 0 {
		q = dh
		goto d
	}
Z:
	bI = bI - 1
	bJ = bJ + 4
	goto cu
cw:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dp&64 != 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	dq = gD - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto w
	}
	if dp&128 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 8422096
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = bH
	m.StepsLeft = b - 1
	gF = Fn4348(m, 0, 8397810, c+176)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	bH = bH + 1
	f = gF
	goto ct
cx:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto w
co:
	m.StepsLeft = b - 1
	ab = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+18)) = uint8(gJ)
	gK = 28262
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(gK)
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(ab))) = 94489280513
	bK = 2
	g = ab
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = g + 16
	bL = e
	bM = d + 12
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL != 0 {
		goto cA
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF == 0 {
		goto aa
	}
	dt = 1
	if aF == g {
		r = dt
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if du != gN {
		goto aa
	}
	m.StepsLeft = b - 1
	gO = Fn6380(m, aF+16, aD, du)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		r = dt
		goto e
	}
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG == 0 {
		goto ab
	}
	dv = 1
	if aG == g {
		r = dv
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dw != gP {
		goto ab
	}
	m.StepsLeft = b - 1
	gQ = Fn6380(m, aG+16, aD, dw)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		r = dv
		goto e
	}
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == 0 {
		goto ac
	}
	dx = 1
	if aH == g {
		r = dx
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dy != gR {
		goto ac
	}
	m.StepsLeft = b - 1
	gS = Fn6380(m, aH+16, aD, dy)
	a = m.M
	b = m.StepsLeft
	if gS == 0 {
		r = dx
		goto e
	}
ac:
	r = 0
e:
	if r != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto cp
cA:
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if aE == 0 {
		goto ad
	}
	dr = 1
	if g == aE {
		r = dr
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ds != gL {
		goto ad
	}
	m.StepsLeft = b - 1
	gM = Fn6380(m, aE+16, aD, ds)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		r = dr
		goto e
	}
ad:
	bL = bL - 1
	bM = bM + 4
	goto cz
cB:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dz&64 != 0 {
		goto x
	}
	gT = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = gT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto x
	}
	if dz&128 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8455548
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bK
	m.StepsLeft = b - 1
	gV = Fn4348(m, 0, 8397810, c+160)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bK = bK + 1
	g = gV
	goto cy
cC:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto x
cq:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if g1&64 == 0 {
		goto cD
	}
cE:
	m.StepsLeft = b - 1
	g3 = Fn569(m, aI)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g5 = Fn585(m, dB, g3)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dD = g5
	goto cr
cD:
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = g2 + 1
	goto cE
ae:
	b7 = e
	b8 = av
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 == 0 {
		goto cG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b8)))
	if Q == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ek&64 != 0 {
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Q)))
	el = iY - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = el
	if el != 0 {
		goto j
	}
	if ek&128 != 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn4827(m, Q)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
j:
	b7 = b7 - 1
	b8 = b8 + 4
	goto cF
af:
	b3 = 0
	ef = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if ef == b3 {
		b4 = b3
		goto ag
	}
	m.StepsLeft = b - 1
	eg = Fn242(m, ef, 8496744, 9, 0)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		b4 = b3
		goto ag
	}
	m.StepsLeft = b - 1
	iJ = Fn557(m, eg)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iL = Fn581(m, 147, iJ)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iN = Fn581(m, 146, iL)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	b4 = iN
ag:
	iP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	iQ = *(*int32)(unsafe.Add(a, _consts[16]))
	eh = 0
	m.StepsLeft = b - 1
	b5 = Fn574(m, 69, iP&4096, iQ, eh, eh, ah, ag, ee, ai, b4)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if iS == 8 {
		goto ah
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if iT&4194320 == 4194304 {
		goto ah
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = iU | 16
ah:
	m.StepsLeft = b - 1
	iV = Fn558(m, b5, l8, l9, l10, l3, l12)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	b6 = iV
	goto ae
cs:
	bN = o << 2
	aJ = (bN + 7) & -8
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	dE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(aJ) <= uint32(dE-bO) {
		goto cI
	}
	dF = aJ + 16
	dG = dE - ad
	if uint32(dG) < uint32(dF) {
		goto cJ
	}
	bP = dG
cK:
	m.StepsLeft = b - 1
	O = Fn4873(m, bP)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ad
	*(*int32)(unsafe.Add(a, _consts[15])) = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = O + bP
	dH = O + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = dH + aJ
	ae = dH
cL:
	if bN != 0 {
		goto cM
	}
cN:
	l = 0
	bQ = n + 8
	af = 0
	w = dD
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == e {
		goto cP
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if dI == 0 {
		aN = w
		goto y
	}
	if dI == 20 {
		goto cQ
	}
	if int32(1)<<(uint(l)%32)&l14 != 0 {
		goto cR
	}
	dU = 0
cS:
	if dU != 0 {
		aN = w
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+af+12)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if hw&64 == 0 {
		goto cT
	}
cU:
	m.StepsLeft = b - 1
	dV = Fn569(m, aM)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	bX = l + 1
	if uint32(bX) <= 12 {
		goto cV
	}
	dX = bX - 1
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(dY) <= uint32(dX) {
		goto cW
	}
	dZ = dX
cX:
	hB = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB+dZ*20)+11)))
	if hC&2 != 0 {
		bY = 1
		goto ai
	}
aj:
	bY = 0
ai:
	if bY != 0 {
		goto cY
	}
cZ:
	m.StepsLeft = b - 1
	hE = Fn585(m, w, dV)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aN = hE
y:
	l = l + 1
	bQ = bQ + 16
	af = af + 4
	w = aN
	goto cO
cI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO + aJ
	ae = bO
	goto cL
cJ:
	bP = dF
	goto cK
cM:
	base.MemoryFill(m, ae, int32(0), bN)
	goto cN
k:
	m.StepsLeft = b - 1
	Fn592(m, aS)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn592(m, aT)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn592(m, aR)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn592(m, aU)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ed = 0
	m.StepsLeft = b - 1
	Fn592(m, ed)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	b6 = ed
	goto ae
c0:
	aR = 0
	aS = w
	aT = dC
	aU = ac
	goto k
c1:
	if l6 != 0 {
		goto c2
	}
	ag = w
c3:
	bZ = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(y == bZ)|base.B2i32(d0&16384 == bZ) == bZ {
		goto c4
	}
	d7 = d0
	ah = aK
c5:
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	if d7&8192 != 0 {
		goto c6
	}
	ai = 0
c7:
	if y == 0 {
		goto ak
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if h8&64 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	h9 = Fn580(m, 132)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ib = Fn580(m, 132)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = kl
	m.StepsLeft = b - 1
	b2 = Fn556(m, l2, l3, e, n, l6, d, 1, o, bj, c+72, 0, h9, l14)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if b2 == 0 {
		aR = ai
		aS = ag
		aT = ah
		aU = ac
		goto k
	}
	km = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = km
	d8 = 1
	m.StepsLeft = b - 1
	d9 = Fn556(m, l2, l3, e, n, l6, d, d8, o, bj, c - -64, d8, ib, l14)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if d9 == 0 {
		goto c8
	}
	ih = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(ih)+308))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if ii&64 == 0 {
		goto c9
	}
da:
	m.StepsLeft = b - 1
	ea = Fn569(m, aQ)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(ea)+2)) = uint16(il)
	m.StepsLeft = b - 1
	im = Fn580(m, 128)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	io = Fn573(m, 516, ea, im)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iq = Fn570(m, o)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eb = Fn573(m, 521, io, iq)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = 21
	*(*uint16)(unsafe.Add(a, uint32(eb)+2)) = uint16(it)
	m.StepsLeft = b - 1
	iu = Fn573(m, 535, eb, b2)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iw = Fn573(m, 535, 0, d9)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iy = Fn582(m, 133, iu, iw)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iA = Fn585(m, ac, iy)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ee = iA
	goto af
cP:
	bR = ae
	bS = o
	aK = dC
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto c1
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	g9 = Fn585(m, aK, g8)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	bR = bR + 4
	bS = bS - 1
	aK = g9
	goto db
cQ:
	bT = l + 1
	if uint32(bT) <= 12 {
		goto dc
	}
	dK = bT - 1
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(dL) <= uint32(dK) {
		goto dd
	}
	dM = dK
de:
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+dM*20)+11)))
	if he&2 != 0 {
		bU = 1
		goto al
	}
am:
	bU = 0
al:
	dN = *(*int32)(unsafe.Add(a, uint32(af+aq)))
	hf = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(l) < uint32(dO) {
		goto df
	}
	dP = dO
dg:
	kj = *(*int64)(unsafe.Add(a, uint32(hf+dP*20)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = kj
	m.StepsLeft = b - 1
	hg = Fn553(m, c+152)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if uint32(c8) <= uint32(dN) {
		goto dh
	}
	dQ = 0
di:
	if bU != 0 {
		goto dj
	}
	dR = 0
dk:
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(l) < uint32(dS) {
		goto dl
	}
	dT = dS
dm:
	m.StepsLeft = b - 1
	ho = Fn555(m, l3, dT)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+af+12)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if hq&64 == 0 {
		goto dn
	}
do:
	m.StepsLeft = b - 1
	hs = Fn569(m, aL)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ho
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dQ
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hs
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = hg
	m.StepsLeft = b - 1
	hu = Fn579(m, dR, c+128)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae+dN<<2))) = hu
	aN = w
	goto y
dc:
	dJ = 1
	hb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if int32(uint32(hb)>>(uint(bT<<(uint(dJ)%32))%32))&64 == 0 {
		goto am
	}
	bU = dJ
	goto al
dd:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if hc&64 == 0 {
		goto am
	}
	dM = dL
	goto de
df:
	dP = l
	goto dg
dh:
	m.StepsLeft = b - 1
	hi = Fn554(m, c+256, l3, l)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == -1 {
		goto dp
	}
	m.StepsLeft = b - 1
	hm = Fn568(m, c+256)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dQ = hm
	goto di
dp:
	bV = ae
	bW = o
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 0 {
		goto c0
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.StepsLeft = b - 1
	Fn592(m, hk)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	bV = bV + 4
	bW = bW - 1
	goto dq
dj:
	dR = 8
	goto dk
dl:
	dT = l
	goto dm
dn:
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr + 1
	goto do
cR:
	dU = base.B2i32(uint32(l) <= 31)
	goto cS
cT:
	hx = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = hx + 1
	goto cU
cV:
	dW = 1
	hz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if int32(uint32(hz)>>(uint(bX<<(uint(dW)%32))%32))&64 == 0 {
		goto aj
	}
	bY = dW
	goto ai
cW:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if hA&64 == 0 {
		goto aj
	}
	dZ = dY
	goto cX
cY:
	hD = 1
	*(*uint16)(unsafe.Add(a, uint32(dV)+2)) = uint16(hD)
	goto cZ
c2:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if hG&64 == 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	hI = Fn569(m, aO)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hK = Fn585(m, w, hI)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ag = hK
	goto c3
dr:
	hH = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH + 1
	goto ds
c4:
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b0 = d1 + 1
	if uint32(b0) <= 12 {
		goto dt
	}
	d3 = b0 - 1
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(d4) <= uint32(d3) {
		goto du
	}
	d5 = d3
dv:
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+d5*20)+11)))
	if hP&2 != 0 {
		b1 = 1
		goto an
	}
ao:
	b1 = 0
an:
	hQ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	kk = *(*int64)(unsafe.Add(a, uint32(hQ+d1*20)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = kk
	if b1 != 0 {
		goto dw
	}
	d6 = 16
dx:
	m.StepsLeft = b - 1
	hR = Fn553(m, c+120)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	m.StepsLeft = b - 1
	hU = Fn555(m, l3, hT)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if hW&64 == 0 {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	hY = Fn569(m, aP)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hU
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hY
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hR
	m.StepsLeft = b - 1
	h0 = Fn579(m, d6, c+96)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h2 = Fn585(m, aK, h0)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d7 = h4
	ah = h2
	goto c5
dt:
	d2 = 1
	hM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if int32(uint32(hM)>>(uint(b0<<(uint(d2)%32))%32))&64 == 0 {
		goto ao
	}
	b1 = d2
	goto an
du:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if hN&64 == 0 {
		goto ao
	}
	d5 = d4
	goto dv
dw:
	d6 = 24
	goto dx
dy:
	hX = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX + 1
	goto dz
c6:
	h5 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	fk = *(*int64)(unsafe.Add(a, uint32(h5-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = fk
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fk
	m.StepsLeft = b - 1
	h6 = Fn553(m, c+88)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	ai = h6
	goto c7
ak:
	kn = *(*int64)(unsafe.Add(a, uint32(c)+248))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = kn
	m.StepsLeft = b - 1
	ec = Fn556(m, l2, l3, e, n, l6, d, y, o, bj, c+80, 0, ac, l14)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if ec != 0 {
		ee = ec
		goto af
	}
	aR = ai
	aS = ag
	aT = ah
	aU = 0
	goto k
c8:
	m.StepsLeft = b - 1
	Fn592(m, b2)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	aR = ai
	aS = ag
	aT = ah
	aU = ac
	goto k
c9:
	ij = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ij + 1
	goto da
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if em&64 != 0 {
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(R)))
	en = i1 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	if en != 0 {
		goto l
	}
	if em&128 != 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	Fn4827(m, R)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if eo&64 != 0 {
		goto m
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(S)))
	ep = i3 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ep
	if ep != 0 {
		goto m
	}
	if eo&128 != 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	Fn4827(m, S)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
m:
	i5 = *(*int32)(unsafe.Add(a, _consts[15]))
	b9 = i5
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	m.StepsLeft = b - 1
	Fn4827(m, b9)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if eq != 0 {
		b9 = eq
		goto dC
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = fY
	*(*int32)(unsafe.Add(a, _consts[15])) = fT
	if b6 == 0 {
		goto f
	}
	a6 = b6
	goto G
dD:
	m.StepsLeft = b - 1
	Fn4827(m, P)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto h
cG:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ei&64 != 0 {
		goto h
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)))
	ej = iX - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ej
	if ej != 0 {
		goto h
	}
	if ei&128 == 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	Fn6405(m, P)
	a = m.M
	b = m.StepsLeft
	goto h
cH:
	m.StepsLeft = b - 1
	Fn6405(m, Q)
	a = m.M
	b = m.StepsLeft
	goto j
dA:
	m.StepsLeft = b - 1
	Fn6405(m, R)
	a = m.M
	b = m.StepsLeft
	goto l
dB:
	m.StepsLeft = b - 1
	Fn6405(m, S)
	a = m.M
	b = m.StepsLeft
	goto m
b9:
	et = base.B2i32(uint32(p) <= 31)
	goto ca
cb:
	ev = p
	goto cc
cd:
	i9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = i9 + 1
	goto ce
cf:
	jb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = jb + 1
	goto cg
cj:
	aW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aW == 0 {
		goto ap
	}
	ew = 1
	if h == aW {
		s = ew
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ex != jc {
		goto ap
	}
	m.StepsLeft = b - 1
	jd = Fn6380(m, aW+16, aV, ex)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		s = ew
		goto c
	}
ap:
	cb = cb - 1
	cc = cc + 4
	goto ci
ck:
	eE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eE&64 != 0 {
		goto z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(h)))
	eF = jk - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto z
	}
	if eE&128 != 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ca
	m.StepsLeft = b - 1
	jm = Fn4348(m, 0, 8397815, c+192)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	ca = ca + 1
	h = jm
	goto ch
dE:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto z
cl:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto i
g:
	aa = aa + 1
	goto bY
b0:
	ju = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ju + 1
	goto b1
dF:
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto g
b4:
	a1 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if a1 == 0 {
		goto aq
	}
	eJ = 1
	if i == a1 {
		u = eJ
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eK != jw {
		goto aq
	}
	m.StepsLeft = b - 1
	jx = Fn6380(m, a1+16, a0, eK)
	a = m.M
	b = m.StepsLeft
	if jx == 0 {
		u = eJ
		goto b
	}
aq:
	ce = ce - 1
	cf = cf + 4
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(av+aa<<2))) = i
	eR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eR&64 != 0 {
		goto g
	}
	jE = *(*int32)(unsafe.Add(a, uint32(t)))
	eS = jE - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto g
	}
	if eR&128 == 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	Fn6405(m, t)
	a = m.M
	b = m.StepsLeft
	goto g
b6:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto v
bn:
	jJ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(jJ+aw*20)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if jK&64 == 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(bF))) = a5
	goto bo
dG:
	jL = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = jL + 1
	goto dH
aQ:
	jO = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	eV = jO
	goto aR
aE:
	jR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ci = jR
	e0 = 0
	e1 = ch
	goto aH
aF:
	eZ = ch
	goto aG
aI:
	e2 = l1
	goto aJ
aK:
	e3 = 805306368
	goto aL
aM:
	cj = l3 - 48
	jW = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = jW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = cj
	m.StepsLeft = b - 1
	Fn194(m, l0, 0, c+256)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	e5 = 24
	goto aN
aP:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	e7 = 0
	if int32(1)<<(uint(v)%32)&l14 != 0 {
		goto dI
	}
	e8 = e7
dJ:
	if base.B2i32(e6 == e7)|base.B2i32(e6 == 20)|e8 == 0 {
		goto dK
	}
	fj = aj
dL:
	x = x + 16
	v = v + 1
	aj = fj
	goto aO
dI:
	e8 = base.B2i32(uint32(v) <= 31)
	goto dJ
dK:
	e9 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e9) <= uint32(v) {
		goto dM
	}
	fa = v
dN:
	if e4 == 0 {
		goto n
	}
	fb = e4 + fa*20
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if jZ&33554431 == 0 {
		goto n
	}
	fc = fb + 4
	m.StepsLeft = b - 1
	j0 = Fn3141(m, fc, x)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 != 0 {
		goto n
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ko = *(*int64)(unsafe.Add(a, uint32(fc)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ko
	m.StepsLeft = b - 1
	T = Fn4658(m, c+8, j2)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if fd == 10 {
		goto dO
	}
	ff = x
	ck = fd
dP:
	switch ck {
	case 0:
		fg = 8463158
		goto ar
	default:
	case 2:
		goto dQ
	case 3:
		goto dR
	case 8:
		goto dS
	}
	m.StepsLeft = b - 1
	j8 = Fn656(m, ck)
	a = m.M
	b = m.StepsLeft
	a7 = j8
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	Fn672(m, l3, v+1, 8457226, c)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if fh&64 != 0 {
		goto B
	}
	ka = *(*int32)(unsafe.Add(a, uint32(T)))
	fi = ka - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto B
	}
	if fh&128 != 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	Fn4827(m, T)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	m.StepsLeft = b - 1
	Fn559(m, v, l4, l5)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto p
n:
	m.StepsLeft = b - 1
	Fn194(m, l0, aj, x)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	fj = aj + 24
	goto dL
dM:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	if jY&64 == 0 {
		goto n
	}
	fa = e9
	goto dN
dO:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+16)))
	ff = fe + 8
	ck = j4
	goto dP
ar:
	a7 = fg
	goto A
dR:
	fg = 8477279
	goto ar
dQ:
	a7 = 8481381
	goto A
dS:
	j5 = *(*int32)(unsafe.Add(a, uint32(ff)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+16))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	a7 = j7 + 16
	goto A
dT:
	m.StepsLeft = b - 1
	Fn6405(m, T)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, c, E, bo, ag, bp, bq, br, aF, bs, F, aG, bt, bu, G, h int32
	var H, bv, ah, bw, bx, by, aH, bz, aI, bA, bB, I, w, aJ, x, d int32
	var g, e, p, J, bC, K, ai, L, bD, N, aj, O, bE, aK, P, ak int32
	var Q, bF, aL, j, k, y, aM, bG, R, al, bH, aN, aO, aP, aQ, am int32
	var aR, an, q, r, S, aS, bI, aT, aU, aV, ao, aW, aX, aY, aZ, bJ int32
	var f, s, i, T, bK, a0, U, ap, V, bL, a1, W, aq, X, bM, ar int32
	var Y, as, Z, bN, a2, a3, l, n, z, a4, bO, aa, at, bP, a5, a6 int32
	var a7, a8, au, a9, av, t, u, ab, ba, bQ, bb, bc, v, bR, aw, ax int32
	var ay, bd, be, bf, az, bg, aA, bS, A, ac, ad, aB, bT, bh, bi, o int32
	var B, bU, bV, bW, bX, bj, aC, bY, ae, aD, C, D, bZ, bk, b0, af int32
	var bl, bm, b1, aE, b2 int32
	bn = m.G0
	c = bn - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bo == 6 {
		G = l1
		h = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bp
	if ag&65280 != 0 {
		goto r
	}
	aF = ag
s:
	if aF&255 == 6 {
		goto t
	}
	F = c + 16
	m.StepsLeft = b - 1
	aG = Fn691(m, F, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aG != 0 {
		G = F
		h = aG
		goto g
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bl = F
	bm = l2
u:
	m.StepsLeft = b - 1
	Fn4547(m, bl)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = bm
v:
	if aE == c {
		goto w
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bv == 6 {
		I = l2
		w = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	if ah&65280 != 0 {
		goto x
	}
	aH = ah
y:
	if aH&255 == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	aI = Fn691(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aI != 0 {
		I = c
		w = aI
		goto h
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	af = c
l:
	if G != c+16 {
		aE = af
		goto v
	}
	bl = G
	bm = af
	goto u
r:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bq + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = br
	goto s
t:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 16
	h = bs
	goto g
a:
	m.StepsLeft = b
	return
h:
	aJ = 16
	x = w + aJ
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h + aJ
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch e {
	case 0:
		ae = g
		aD = d
		goto i
	case 1:
		goto A
	default:
	}
	if uint32(d) < uint32(e) {
		goto d
	}
	ao = g + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(e)) == 0 {
		goto B
	}
	bS = m.G0
	A = bS - 1024
	m.G0 = A
	if uint32(ao-g) <= uint32(e-1) {
		goto j
	}
	ac = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 1024 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac+A))) = e + 1
	ac = ac + 4
	goto C
x:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aH = by
	goto y
z:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c
	w = bz
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	af = I
	goto l
i:
	C = g - ae + aD
	m.StepsLeft = b - 1
	D = Fn4873(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	bk = D + 16
	if C != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(C+bk))) = uint8(b0)
	af = I
	goto l
m:
	if aC == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aC
	aD = bY
	goto i
A:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	J = 0
	if base.B2i32(g&3 == J)|base.B2i32(d == J) == J {
		goto G
	}
	j = g
	k = d
	y = base.B2i32(d != J)
e:
	if y == 0 {
		goto n
	}
	aM = p & 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aM == bG)|base.B2i32(uint32(k) < 4) == 0 {
		goto H
	}
	aR = j
	an = k
I:
	if an == 0 {
		goto n
	}
	q = aR
	r = an
b:
	S = q
	aS = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p&255 == bI {
		goto K
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto J
	}
n:
	aV = 0
L:
	aC = aV
	goto m
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == p&255 {
		goto M
	}
	K = d - 1
	ai = 0
	L = h + 17
	if base.B2i32(L&3 == ai)|base.B2i32(K == ai) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ai)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == p&255 {
		q = L
		r = K
		goto b
	}
	N = d - 2
	aj = 0
	O = h + 18
	if base.B2i32(O&3 == aj)|base.B2i32(N == aj) != 0 {
		j = O
		k = N
		y = base.B2i32(N != aj)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == p&255 {
		q = O
		r = N
		goto b
	}
	aK = 3
	P = d - aK
	ak = 0
	Q = h + 19
	if base.B2i32(Q&aK == ak)|base.B2i32(P == ak) != 0 {
		j = Q
		k = P
		y = base.B2i32(P != ak)
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bF == p&255 {
		q = Q
		r = P
		goto b
	}
	aL = d - 4
	j = h + 20
	k = aL
	y = base.B2i32(aL != 0)
	goto e
M:
	q = g
	r = d
	goto b
H:
	R = j
	al = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = bH ^ aM*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = al
		goto b
	}
	aP = 4
	aQ = R + aP
	am = al - aP
	if 3 < uint32(am) {
		R = aQ
		al = am
		goto N
	}
	aR = aQ
	an = am
	goto I
K:
	aV = S
	goto L
B:
	aW = e - 2
	aX = ao - e
	aY = 1
	aZ = e - aY
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aZ))))
	f = g
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(f) {
		goto d
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aX + aY - f
	T = 0
	if base.B2i32(f&3 == T)|base.B2i32(i == T) == T {
		goto P
	}
	l = f
	n = i
	z = base.B2i32(i != T)
f:
	if z == 0 {
		goto o
	}
	a4 = s & 255
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a4 == bO)|base.B2i32(uint32(n) < 4) == 0 {
		goto Q
	}
	a9 = l
	av = n
R:
	if av == 0 {
		goto o
	}
	t = a9
	u = av
c:
	ab = t
	ba = u
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if s&255 == bQ {
		goto T
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		ab = ab + bb
		ba = bc
		goto S
	}
o:
	v = 0
U:
	if v == 0 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+v))))
	if bR == bJ {
		goto V
	}
W:
	f = v + 1
	goto O
P:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == s&255 {
		goto X
	}
	a0 = 1
	U = i - a0
	ap = 0
	V = f + a0
	if base.B2i32(V&3 == ap)|base.B2i32(U == ap) != 0 {
		l = V
		n = U
		z = base.B2i32(U != ap)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bL == s&255 {
		t = V
		u = U
		goto c
	}
	a1 = 2
	W = i - a1
	aq = 0
	X = f + a1
	if base.B2i32(X&3 == aq)|base.B2i32(W == aq) != 0 {
		l = X
		n = W
		z = base.B2i32(W != aq)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bM == s&255 {
		t = X
		u = W
		goto c
	}
	ar = 3
	Y = i - ar
	as = 0
	Z = f + ar
	if base.B2i32(Z&ar == as)|base.B2i32(Y == as) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != as)
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN == s&255 {
		t = Z
		u = Y
		goto c
	}
	a2 = 4
	a3 = i - a2
	l = f + a2
	n = a3
	z = base.B2i32(a3 != 0)
	goto f
X:
	t = f
	u = i
	goto c
Q:
	aa = l
	at = n
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	a5 = bP ^ a4*16843009
	a6 = -2139062144
	if (16843008-a5|a5)&a6 != a6 {
		t = aa
		u = at
		goto c
	}
	a7 = 4
	a8 = aa + a7
	au = at - a7
	if 3 < uint32(au) {
		aa = a8
		at = au
		goto Y
	}
	a9 = a8
	av = au
	goto R
T:
	v = ab
	goto U
V:
	aw = 0
	if aW == aw {
		aA = aw
		goto p
	}
	ax = w + 17
	ay = v + 1
	bd = aW
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if be == bf {
		goto aa
	}
	aA = be - bf
p:
	if aA == 0 {
		ae = v
		aD = d
		goto i
	}
	goto W
aa:
	az = 1
	bg = bd - az
	if bg != 0 {
		ax = ax + az
		ay = ay + az
		bd = bg
		goto Z
	}
	aA = aw
	goto p
ab:
	aC = bj
	goto m
q:
	m.G0 = A + 1024
	goto ab
j:
	bj = 0
	goto q
D:
	ad = e
	aB = x
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto ad
	}
	bi = ao - e
	o = g
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bi) < uint32(o) {
		goto j
	}
	B = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		bj = o
		goto q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bU == bV {
		B = B + 1
		goto af
	}
	if o == bi {
		goto j
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	bX = *(*int32)(unsafe.Add(a, uint32(A+bW<<2)))
	o = o + bX
	goto ae
ad:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*int32)(unsafe.Add(a, uint32(A+bT<<2))) = ad
	bh = 1
	ad = ad - bh
	aB = aB + bh
	goto ac
E:
	base.MemoryCopy(m, bk, ae, C)
	goto F
w:
	m.StepsLeft = b - 1
	Fn4547(m, aE)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g4, c, i, g5, am, c8, an, g6, ao, g7, g8, c9, g9, da, db int32
	var dc, dd, ha, hb, hc, ap, de, aq, hd, ar, he, hf, df, hg, dg, dh int32
	var di, hh, as, dj, at, hi, au, hj, hk, dk, hl, dl, dm, dn, hm, C int32
	var hn, D, av, do, dp, ho, E, dq, hp, aw, ax, dr, ay, hq, az, hr int32
	var hs, ds, ht, dt, du, dv, hu, aA, dw, aB, hv, aC, hw, hx, dx, hy int32
	var dy, dz, dA, hz, hA, dB, dC, F, aD, dD, dE, hB, aE, hC, hD, G int32
	var dF, aF, dG, dH, hE, aG, H, aH, dI, aI, hF, aJ, hG, hH, dJ, hI int32
	var dK, dL, dM, hJ, hK, hL, hM, s, hN, hO, t, hP, aK, hQ, aL, hR int32
	var aM, hS, hT, hU, aN, dN, hV, hW, I, aO, dO, aP, hX, aQ, hY, hZ int32
	var dP, h0, dQ, dR, dS, dT, h1, aR, h2, aS, h3, aT, h4, h5, h6, aU int32
	var dU, h7, h8, dV, h9, aV, dW, ia, g, aW, aX, dX, aY, ib, aZ, ic int32
	var id, dY, ie, dZ, d0, d1, ig, d2, ih, ii, a0, ij, a1, ik, a2, il int32
	var im, in, a3, d3, io, ip, J, iq, ir, a4, d4, a5, is, a6, it, iu int32
	var d5, iv, d6, d7, d8, iw, ix, iy, a7, d9, a8, iz, a9, iA, iB, ea int32
	var iC, eb, ec, ed, iD, ee, ef, iE, iF, K, n, ba, eg, iG, iH, iI int32
	var L, eh, N, ei, iJ, O, iK, iL, bb, ej, bc, iM, bd, iN, iO, ek int32
	var iP, el, em, en, iQ, iR, iS, eo, P, be, ep, eq, iT, bf, iU, iV int32
	var Q, er, bg, es, et, iW, bh, R, bi, eu, bj, iX, bk, iY, iZ, ev int32
	var i0, ew, ex, ey, i1, bl, ez, bm, i2, bn, i3, i4, eA, i5, eB, eC int32
	var eD, i6, u, i7, i8, v, i9, eE, S, ja, jb, bo, eF, bp, jc, bq int32
	var jd, je, eG, jf, eH, eI, eJ, jg, jh, ji, br, jj, bs, jk, bt, jl int32
	var jm, jn, bu, eK, jo, jp, T, bv, eL, bw, jq, bx, jr, js, eM, jt int32
	var eN, eO, eP, eQ, ju, by, eR, bz, jv, bA, jw, jx, eS, jy, eT, eU int32
	var eV, eW, jz, jA, jB, eX, jC, eY, jD, jE, jF, bB, jG, bC, jH, bD int32
	var jI, jJ, jK, bE, eZ, jL, jM, bF, jN, bG, jO, bH, jP, jQ, jR, bI int32
	var e0, jS, jT, e1, e2, jU, e3, jV, U, jW, jX, bJ, e4, bK, jY, bL int32
	var jZ, j0, e5, j1, e6, e7, e8, j2, j3, j4, bM, j5, bN, j6, bO, j7 int32
	var j8, j9, bP, e9, ka, kb, h, fa, kc, kd, f, fb, fc, bQ, fd, bR int32
	var ke, bS, kf, kg, fe, kh, ff, fg, fh, ki, fi, kj, d, kk, kl, km int32
	var kn, V, ko, kp, fj, kq, bT, kr, bU, ks, bV, kt, ku, kv, bW, fk int32
	var kw, kx, W, ky, kz, bX, fl, bY, kA, bZ, kB, kC, fm, kD, fn, fo int32
	var fp, kE, kF, kG, kH, X, kI, Y, o, kJ, fq, b0, kK, b1, kL, kM int32
	var fr, kN, fs, ft, fu, fv, kO, kP, b2, kQ, b3, kR, kS, kT, fw, b4 int32
	var kU, kV, fx, Z, b5, fy, b6, kW, b7, kX, kY, fz, kZ, fA, fB, fC int32
	var fD, k0, k1, b8, fE, b9, k2, ca, k3, k4, fF, k5, fG, fH, fI, k6 int32
	var k7, fJ, aa, cb, fK, cc, k8, cd, k9, la, fL, lb, fM, fN, fO, fP int32
	var lc, ce, fQ, cf, ld, cg, le, lf, fR, lg, fS, fT, fU, ch, lh, fV int32
	var fW, li, lj, j, w, ci, fX, lk, fY, fZ, f0, ll, lm, x, y, cj int32
	var ck, z, f1, ab, ln, lo, lp, lq, lr, ls, k, lt, ac, lu, ad, lv int32
	var f2, ae, lw, cl, p, f3, f4, f5, f6, cm, f7, f8, f9, cn, ga, gb int32
	var lx, A, q, l, ly, gc, lz, lA, lB, lC, lD, lE, gd, lF, lG, lH int32
	var lI, lJ, lK, ge, af, ag, lL, lM, co, gf, cp, lN, cq, lO, lP, gg int32
	var lQ, gh, gi, gj, lR, lS, lT, lU, lV, lW, lX, r, lY, cr, lZ, cs int32
	var l3, ct, l4, l5, l6, cu, gk, l7, l8, ah, cv, gl, cw, l9, cx, ma int32
	var mb, gm, mc, gn, gp, gq, gr, md, cy, me, cz, mf, cA, mg, mh, mi int32
	var cB, gs, mj, mk, ml, mm, gt, mn, gu, ai, cC, gv, gw, mo, cD, mp int32
	var mq, aj, gx, cE, gy, gz, mr, cF, ak, cG, gA, cH, ms, cI, mt, mu int32
	var gB, mv, gC, gD, gE, mw, cJ, gF, cK, mx, cL, my, mz, gG, mA, gH int32
	var gI, gJ, mB, mC, mD, cM, mE, cN, mF, cO, mG, mH, mI, cP, gK, mJ int32
	var mK, cQ, mL, cR, mM, cS, mN, mO, mP, cT, gL, mQ, mR, mS, mT, mU int32
	var mV, mW, gM, mX, mY, cU, gN, cV, mZ, cW, m0, m1, gO, m2, gP, gQ int32
	var gR, m3, m4, m5, gS, m6, m7, m8, al, m9, na, cX, gT, cY, nb, cZ int32
	var nc, nd, gU, ne, gV, gW, gX, nf, ng, nh, c0, ni, c1, nj, c2, nk int32
	var c3, nl, nm, nn, c4, gY, no, np, c5, gZ, c6, nq, c7, nr, ns, g0 int32
	var nt, g1, g2, g3, nu, nv, e int32
	var nw float64
	var nx, ny, nz, nA, nB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g7, he, hj, hr, hw, hG, hS, hY, h4, ic, il, it, iA, iN, iY, i3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jd, jl, jr, jw, jI, jP, jZ, j7, kf, kt, kB, kL, kR, kX, k3, k9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, lr, lO, lU, l4, ma, mg, mt, my, mG, mN, m0, nc, nl, nr
	B = 0
	g4 = m.G0
	c = g4 - 160
	m.G0 = c
	i = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch g5 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	default:
	case 9:
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cU == 0 {
		goto D
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = gN + 4
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cV) < uint32(mZ) {
		gP = cU
		gQ = cV
		gR = gN
		goto E
	}
	cW = cV
F:
	m.StepsLeft = b - 1
	m0 = Fn4905(m, l2, cW, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l2)))
	m2 = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	gP = gO
	gQ = cW
	gR = m2
E:
	*(*int32)(unsafe.Add(a, uint32(gP+gR)+16)) = 1280070990
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(m3)+12)) = gQ
c:
	e = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return e
d:
	if f != 0 {
		goto G
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = m8 & -33
H:
	if base.B2i32(l1 < 2)|Y == 0 {
		goto I
	}
J:
	c0 = 0
	ni = *(*int32)(unsafe.Add(a, _consts[20]))
	if ni == X {
		goto K
	}
	if Y != 0 {
		e = c0
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c5 == 0 {
		goto L
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	c6 = gZ + 2
	nq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c6) < uint32(nq) {
		g1 = c5
		g2 = c6
		g3 = gZ
		goto M
	}
	c7 = c6
N:
	m.StepsLeft = b - 1
	nr = Fn4905(m, l2, c7, 0)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	nt = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g1 = g0
	g2 = c7
	g3 = nt
M:
	nu = 10537
	*(*uint16)(unsafe.Add(a, uint32(g1+g3)+16)) = uint16(nu)
	nv = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(nv)+12)) = g2
	e = c0
	goto b
h:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if m4&64 != 0 {
		goto d
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(d)))
	gS = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gS
	if gS != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto d
C:
	mY = *(*int32)(unsafe.Add(a, uint32(i)))
	i = mY + 8
	goto t
B:
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+19)))
	if kc&64 != 0 {
		goto O
	}
	f = 0
P:
	if f != 0 {
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fc&32 == 0 {
		goto R
	}
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bQ == 0 {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = fd + 4
	ke = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bR) < uint32(ke) {
		ff = bQ
		fg = bR
		fh = fd
		goto U
	}
	bS = bR
V:
	m.StepsLeft = b - 1
	kf = Fn4905(m, l2, bS, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l2)))
	kh = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = fe
	fg = bS
	fh = kh
U:
	*(*int32)(unsafe.Add(a, uint32(ff+fh)+16)) = 1280070990
	ki = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ki)+12)) = fg
	fi = 0
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8427203, fi)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	e = fi
	goto b
A:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW&64 == 0 {
		goto W
	}
X:
	if 2 <= l1 {
		goto Y
	}
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 == 0 {
		goto aa
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = d9 + 8
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a8) < uint32(iz) {
		eb = a7
		ec = a8
		ed = d9
		goto ab
	}
	a9 = a8
ac:
	m.StepsLeft = b - 1
	iA = Fn4905(m, l2, a9, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l2)))
	iC = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	eb = ea
	ec = a9
	ed = iC
ab:
	*(*int64)(unsafe.Add(a, uint32(eb+ed)+16)) = 731870645145727585
	iD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iD)+12)) = ec
	ee = l1 + 1
	ef = c + 159
	iE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = 0
	n = iF
	ba = iE
	eg = B
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		goto ae
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e3&64 == 0 {
		goto af
	}
ag:
	if 2 <= l1 {
		goto ah
	}
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM == 0 {
		goto aj
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = j5 + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bN) < uint32(j6) {
		bP = bN
		e9 = bM
		goto ak
	}
	bO = bN
al:
	m.StepsLeft = b - 1
	j7 = Fn4905(m, l2, bO, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = bO
	e9 = j9
ak:
	ka = 41
	*(*uint8)(unsafe.Add(a, uint32(bP+e9+15))) = uint8(ka)
	kb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kb)+12)) = bP
	goto c
z:
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	s = Fn1606(m, hM)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	t = Fn1589(m, s+16, hO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto am
	}
	aM = 1
an:
	m.StepsLeft = b - 1
	hS = Fn4905(m, l2, aM, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = aM
	dN = hU
ao:
	hV = 39
	*(*uint8)(unsafe.Add(a, uint32(aN+dN+15))) = uint8(hV)
	hW = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hW)+12)) = aN
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO != 0 {
		goto ap
	}
	aQ = I
aq:
	m.StepsLeft = b - 1
	hY = Fn4905(m, l2, aQ, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = aQ
	dR = dP
	dS = h0
ar:
	if I != 0 {
		goto as
	}
at:
	h1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h1)+12)) = dQ
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR == 0 {
		goto au
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = h2 + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aS) < uint32(h3) {
		aU = aS
		dU = aR
		goto av
	}
	aT = aS
aw:
	m.StepsLeft = b - 1
	h4 = Fn4905(m, l2, aT, 0)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = aT
	dU = h6
av:
	h7 = 39
	*(*uint8)(unsafe.Add(a, uint32(aU+dU+15))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = aU
	dV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dV&64 != 0 {
		goto l
	}
	if dV&128 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
l:
	aV = 0
	dW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dW&64 != 0 {
		e = aV
		goto b
	}
	if dW&128 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	e = aV
	goto b
y:
	nw = *(*float64)(unsafe.Add(a, uint32(i)))
	hK = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn4907(m, l2, nw, hK, 1)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto c
x:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C == -2147483648 {
		goto az
	}
	dB = c + 159
	if C < 0 {
		goto aA
	}
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(hD)
	G = C
	dF = dB
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = dF - 1
	dG = 10
	dH = base.I32_div_u_s(G, dG)
	hE = G - dH*dG | 48
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(hE)
	if 9 < uint32(G) {
		G = dH
		dF = aF
		goto aB
	}
	aG = aF
aC:
	H = dB - aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aH != 0 {
		goto aD
	}
	aJ = H
aE:
	m.StepsLeft = b - 1
	hG = Fn4905(m, l2, aJ, 0)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hI = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	dK = aJ
	dL = dJ
	dM = hI
aF:
	if H != 0 {
		goto aG
	}
aH:
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hJ)+12)) = dK
	goto c
u:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as == 0 {
		goto aI
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = dj + 4
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(at) < uint32(hi) {
		dl = as
		dm = at
		dn = dj
		goto aJ
	}
	au = at
aK:
	m.StepsLeft = b - 1
	hj = Fn4905(m, l2, au, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	hl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = au
	dn = hl
aJ:
	*(*int32)(unsafe.Add(a, uint32(dl+dn)+16)) = 1280070990
	hm = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = dm
	goto c
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = de + 4
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aq) < uint32(hd) {
		dg = ap
		dh = aq
		di = de
		goto aM
	}
	ar = aq
aN:
	m.StepsLeft = b - 1
	he = Fn4905(m, l2, ar, 0)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	hg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = df
	dh = ar
	di = hg
aM:
	*(*int32)(unsafe.Add(a, uint32(dg+di)+16)) = 1702195828
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hh)+12)) = dh
	goto c
v:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am == 0 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = c8 + 5
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(an) < uint32(g6) {
		da = am
		db = an
		dc = c8
		goto aP
	}
	ao = an
aQ:
	m.StepsLeft = b - 1
	g7 = Fn4905(m, l2, ao, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = c9
	db = ao
	dc = g9
aP:
	dd = da + dc
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(dd)+20)) = uint8(ha)
	hb = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(dd)+16)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hc)+12)) = db
	e = 0
	goto b
aO:
	ao = 5
	goto aQ
a:
	m.StepsLeft = b
	return 0
aL:
	ar = 4
	goto aN
aI:
	au = 4
	goto aK
az:
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(hn)
	D = 2147483647
	av = B
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 10
	dp = base.I32_div_u_s(D, do)
	ho = D - dp*do | 48
	*(*uint8)(unsafe.Add(a, uint32(av+(c+158)))) = uint8(ho)
	E = av - 1
	if 9 < uint32(D) {
		D = dp
		av = E
		goto aR
	}
	dq = E + c + 158
	hp = 45
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(hp)
	aw = 1 - E
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax == 0 {
		goto aS
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = dr - E + 1
	hq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ay) < uint32(hq) {
		dt = ay
		du = ax
		dv = dr
		goto aT
	}
	az = ay
aU:
	m.StepsLeft = b - 1
	hr = Fn4905(m, l2, az, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	ht = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dt = az
	du = ds
	dv = ht
aT:
	if aw != 0 {
		goto aV
	}
aW:
	hu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hu)+12)) = dt
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA == 0 {
		goto aX
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = dw + 2
	hv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aB) < uint32(hv) {
		dy = aA
		dz = aB
		dA = dw
		goto aY
	}
	aC = aB
aZ:
	m.StepsLeft = b - 1
	hw = Fn4905(m, l2, aC, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	hy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = aC
	dA = hy
aY:
	hz = 12589
	*(*uint16)(unsafe.Add(a, uint32(dy+dA)+16)) = uint16(hz)
	hA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(hA)+12)) = dz
	goto c
aS:
	az = aw
	goto aU
aV:
	base.MemoryCopy(m, du+dv+16, dq, aw)
	goto aW
aX:
	aC = 2
	goto aZ
aA:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(dC)
	F = dC - C
	aD = c + 158
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 10
	dE = base.I32_div_u_s(F, dD)
	hB = F - dE*dD | 48
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(hB)
	aE = aD - 1
	if 9 < uint32(F) {
		F = dE
		aD = aE
		goto a0
	}
	hC = 45
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(hC)
	aG = aE
	goto aC
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = dI + H
	hF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aI) < uint32(hF) {
		dK = aI
		dL = aH
		dM = dI
		goto aF
	}
	aJ = aI
	goto aE
aG:
	base.MemoryCopy(m, dL+dM+16, aG, H)
	goto aH
am:
	hQ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = hQ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aL) < uint32(hR) {
		aN = aL
		dN = aK
		goto ao
	}
	aM = aL
	goto an
ap:
	dO = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = dO + I
	hX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aP) < uint32(hX) {
		dQ = aP
		dR = aO
		dS = dO
		goto ar
	}
	aQ = aP
	goto aq
as:
	dT = 16
	base.MemoryCopy(m, dR+dS+dT, t+dT, I)
	goto at
au:
	aT = 1
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6405(m, s)
	a = m.M
	b = m.StepsLeft
	goto l
ay:
	m.StepsLeft = b - 1
	Fn6405(m, t)
	a = m.M
	b = m.StepsLeft
	e = aV
	goto b
W:
	if aW&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = aW | 32
		ii = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ii + 1
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aX == 0 {
		goto a1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = dX + 4
	ib = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aY) < uint32(ib) {
		dZ = aX
		d0 = aY
		d1 = dX
		goto a2
	}
	aZ = aY
a3:
	m.StepsLeft = b - 1
	ic = Fn4905(m, l2, aZ, 0)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	ie = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = dY
	d0 = aZ
	d1 = ie
a2:
	*(*int32)(unsafe.Add(a, uint32(dZ+d1)+16)) = 1280070990
	ig = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ig)+12)) = d0
	d2 = 0
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8427203, d2)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	e = d2
	goto b
a1:
	aZ = 4
	goto a3
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 == 0 {
		goto a4
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = ij + 1
	ik = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a1) < uint32(ik) {
		a3 = a1
		d3 = a0
		goto a5
	}
	a2 = a1
a6:
	m.StepsLeft = b - 1
	il = Fn4905(m, l2, a2, 0)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = a2
	d3 = in
a5:
	io = 10
	*(*uint8)(unsafe.Add(a, uint32(a3+d3+15))) = uint8(io)
	ip = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ip)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 32
	m.StepsLeft = b - 1
	J = Fn4346(m, c+128, 8519111, c+48)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+128))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a4 != 0 {
		goto a7
	}
	a6 = J
a8:
	m.StepsLeft = b - 1
	it = Fn4905(m, l2, a6, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iv = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = a6
	d7 = d5
	d8 = iv
a9:
	if J != 0 {
		goto ba
	}
bb:
	iw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iw)+12)) = d6
	ix = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, ix)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto Z
a4:
	a2 = 1
	goto a6
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = d4 + J
	is = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(a5) < uint32(is) {
		d6 = a5
		d7 = a4
		d8 = d4
		goto a9
	}
	a6 = a5
	goto a8
ba:
	base.MemoryCopy(m, d7+d8+16, ir, J)
	goto bb
aa:
	a9 = 8
	goto ac
ae:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if iG&4 != 0 {
		goto bc
	}
	iH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	L = iI
	eh = K
	N = iH
	ei = n + 24
bd:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if iJ == 0 {
		goto m
	}
	if N == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	u = Fn1606(m, N)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	v = Fn1589(m, u+16, i8)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ee
	eE = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eE
	m.StepsLeft = b - 1
	S = Fn4346(m, c+128, 8519111, c+eE)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo != 0 {
		goto bf
	}
	bq = S
bg:
	m.StepsLeft = b - 1
	jd = Fn4905(m, l2, bq, 0)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	jf = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = jf
	eI = bq
	eJ = eG
bh:
	if S != 0 {
		goto bi
	}
bj:
	jg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = eI
	jh = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, jh)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br == 0 {
		goto bk
	}
	jj = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = jj + 1
	jk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bs) < uint32(jk) {
		bu = bs
		eK = br
		goto bl
	}
	bt = bs
bm:
	m.StepsLeft = b - 1
	jl = Fn4905(m, l2, bt, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = bt
	eK = jn
bl:
	jo = 39
	*(*uint8)(unsafe.Add(a, uint32(bu+eK+15))) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jp)+12)) = bu
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv != 0 {
		goto bn
	}
	bx = T
bo:
	m.StepsLeft = b - 1
	jr = Fn4905(m, l2, bx, 0)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l2)))
	jt = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = jt
	eO = bx
	eP = eM
bp:
	if T != 0 {
		goto bq
	}
br:
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ju)+12)) = eO
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if by == 0 {
		goto bs
	}
	eR = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = eR + 5
	jv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bz) < uint32(jv) {
		eT = by
		eU = bz
		eV = eR
		goto bt
	}
	bA = bz
bu:
	m.StepsLeft = b - 1
	jw = Fn4905(m, l2, bA, 0)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l2)))
	jy = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eT = eS
	eU = bA
	eV = jy
bt:
	eW = eT + eV
	jz = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(eW)+20)) = uint8(jz)
	jA = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(eW)+16)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = eU
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eX&64 != 0 {
		goto n
	}
	if eX&128 != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
n:
	eY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eY&64 != 0 {
		goto i
	}
	if eY&128 != 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn4827(m, v)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	jE = Fn1867(m, n, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bB == 0 {
		goto bx
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = jG + 1
	jH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bC) < uint32(jH) {
		bE = bC
		eZ = bB
		goto by
	}
	bD = bC
bz:
	m.StepsLeft = b - 1
	jI = Fn4905(m, l2, bD, 0)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = bD
	eZ = jK
by:
	jL = 44
	*(*uint8)(unsafe.Add(a, uint32(bE+eZ+15))) = uint8(jL)
	jM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jM)+12)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bF == 0 {
		goto bA
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = jN + 1
	jO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bG) < uint32(jO) {
		bI = bG
		e0 = bF
		goto bB
	}
	bH = bG
bC:
	m.StepsLeft = b - 1
	jP = Fn4905(m, l2, bH, 0)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = bH
	e0 = jR
bB:
	jS = 10
	*(*uint8)(unsafe.Add(a, uint32(bI+e0+15))) = uint8(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(jT)+12)) = bI
	if jE != -1 {
		goto m
	}
	e1 = -1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e2&64 != 0 {
		e = e1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e2 & -97
	jU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jU - 1
	e = e1
	goto b
bc:
	L = K
	eh = K + 1
	N = eg
	ei = n + 16
	goto bd
m:
	K = eh
	n = ei
	ba = ba - 1
	eg = N
	goto ad
be:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 32
	m.StepsLeft = b - 1
	O = Fn4346(m, c+128, 8519111, c+16)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bb != 0 {
		goto bD
	}
	bd = O
bE:
	m.StepsLeft = b - 1
	iN = Fn4905(m, l2, bd, 0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l2)))
	iP = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = bd
	em = ek
	en = iP
bF:
	if O != 0 {
		goto bG
	}
bH:
	iQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(iQ)+12)) = el
	iR = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, iR)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if L < 0 {
		goto bI
	}
	iV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(iV)
	Q = L
	er = ef
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = er - 1
	es = 10
	et = base.I32_div_u_s(Q, es)
	iW = Q - et*es | 48
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(iW)
	if 9 < uint32(Q) {
		Q = et
		er = bg
		goto bJ
	}
	bh = bg
bK:
	R = ef - bh
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi != 0 {
		goto bL
	}
	bk = R
bM:
	m.StepsLeft = b - 1
	iY = Fn4905(m, l2, bk, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	ew = bk
	ex = ev
	ey = i0
bN:
	if R != 0 {
		goto bO
	}
bP:
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i1)+12)) = ew
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl == 0 {
		goto bQ
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ez + 4
	i2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bm) < uint32(i2) {
		eB = bl
		eC = bm
		eD = ez
		goto bR
	}
	bn = bm
bS:
	m.StepsLeft = b - 1
	i3 = Fn4905(m, l2, bn, 0)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	i5 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	eB = eA
	eC = bn
	eD = i5
bR:
	*(*int32)(unsafe.Add(a, uint32(eB+eD)+16)) = 540949792
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i6)+12)) = eC
	goto i
bD:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = ej + O
	iM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bc) < uint32(iM) {
		el = bc
		em = bb
		en = ej
		goto bF
	}
	bd = bc
	goto bE
bG:
	base.MemoryCopy(m, em+en+16, iL, O)
	goto bH
bI:
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(eo)
	P = eo - L
	be = c + 158
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 10
	eq = base.I32_div_u_s(P, ep)
	iT = P - eq*ep | 48
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(iT)
	bf = be - 1
	if 9 < uint32(P) {
		P = eq
		be = bf
		goto bT
	}
	iU = 45
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(iU)
	bh = bf
	goto bK
bL:
	eu = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = eu + R
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bj) < uint32(iX) {
		ew = bj
		ex = bi
		ey = eu
		goto bN
	}
	bk = bj
	goto bM
bO:
	base.MemoryCopy(m, ex+ey+16, bh, R)
	goto bP
bQ:
	bn = 4
	goto bS
bf:
	eF = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = eF + S
	jc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bp) < uint32(jc) {
		eH = eF
		eI = bp
		eJ = bo
		goto bh
	}
	bq = bp
	goto bg
bi:
	base.MemoryCopy(m, eH+eJ+16, jb, S)
	goto bj
bk:
	bt = 1
	goto bm
bn:
	eL = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = eL + T
	jq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bw) < uint32(jq) {
		eN = eL
		eO = bw
		eP = bv
		goto bp
	}
	bx = bw
	goto bo
bq:
	eQ = 16
	base.MemoryCopy(m, eN+eP+eQ, v+eQ, T)
	goto br
bs:
	bA = 5
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6405(m, u)
	a = m.M
	b = m.StepsLeft
	goto n
bw:
	m.StepsLeft = b - 1
	Fn6405(m, v)
	a = m.M
	b = m.StepsLeft
	goto i
bx:
	bD = 1
	goto bz
bA:
	bH = 1
	goto bC
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e3 & -97
	jV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = jV - 1
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 - 1
	m.StepsLeft = b - 1
	U = Fn4346(m, c+128, 8519111, c)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bJ != 0 {
		goto bU
	}
	bL = U
bV:
	m.StepsLeft = b - 1
	jZ = Fn4905(m, l2, bL, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = bL
	e7 = e5
	e8 = j1
bW:
	if U != 0 {
		goto bX
	}
bY:
	j2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(j2)+12)) = e6
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, j3)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto ai
bU:
	e4 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = e4 + U
	jY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bK) < uint32(jY) {
		e6 = bK
		e7 = bJ
		e8 = e4
		goto bW
	}
	bL = bK
	goto bV
bX:
	base.MemoryCopy(m, e7+e8+16, jX, U)
	goto bY
aj:
	bO = 1
	goto al
o:
	m.StepsLeft = b - 1
	d = Fn4341(m, i, 3)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, _consts[10]))
	if kl != 0 {
		goto bZ
	}
	if 2 <= l1 {
		goto b0
	}
b1:
	kH = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = kI & 268435456
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	kJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if kJ == X {
		goto b2
	}
	if o == 0 {
		goto b3
	}
	kP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b2 = kP + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b2) < uint32(kQ) {
		fw = o
		b4 = b2
		goto b4
	}
	b3 = b2
b5:
	m.StepsLeft = b - 1
	kR = Fn4905(m, l2, b3, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l2)))
	fw = kT
	b4 = b3
b4:
	kU = 92
	*(*uint8)(unsafe.Add(a, uint32(fw+b4+15))) = uint8(kU)
	kV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kV)+12)) = b4
	fx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 != 0 {
		goto b6
	}
	b7 = Z
b7:
	m.StepsLeft = b - 1
	kX = Fn4905(m, l2, b7, 0)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l2)))
	kZ = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	fA = b7
	fB = fz
	fC = kZ
b8:
	if Z != 0 {
		goto b9
	}
ca:
	k0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = fA
	if Y != 0 {
		goto cb
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ce == 0 {
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = fQ + 21
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cf) < uint32(ld) {
		fS = ce
		fT = cf
		fU = fQ
		goto cd
	}
	cg = cf
ce:
	m.StepsLeft = b - 1
	le = Fn4905(m, l2, cg, 0)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l2)))
	lg = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fS = fR
	fT = cg
	fU = lg
cd:
	ch = fS + fU
	nz = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(ch)+29)) = nz
	nA = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(ch)+24)) = nA
	nB = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ch)+16)) = nB
	lh = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lh)+12)) = fT
	if d == 0 {
		goto d
	}
cf:
	fV = l1 + 2
	fW = c + 159
	li = *(*int32)(unsafe.Add(a, uint32(d)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = lj
	w = B
	ci = li
	fX = B
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 0 {
		goto h
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if lk&4 != 0 {
		goto ch
	}
	fY = j + 24
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ll != 12 {
		x = f0
		y = j
		cj = fY
		ck = w
		z = fZ
		goto p
	}
	lm = *(*int32)(unsafe.Add(a, uint32(j)))
	x = f0
	y = lm
	cj = fY
	ck = w
	z = fZ
p:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if f1 == 0 {
		goto j
	}
	if f1 != 13 {
		af = y
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if ln&2 != 0 {
		goto ci
	}
cj:
	lq = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	lr = Fn4664(m, lq, c+128, c+124, 0)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if k&3 == 0 {
		p = k
		goto e
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if lt == 0 {
		goto ck
	}
	ac = k + 1
	if ac&3 == 0 {
		p = ac
		goto e
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if lu == 0 {
		A = ac
		goto f
	}
	ad = k + 2
	if ad&3 == 0 {
		p = ad
		goto e
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if lv == 0 {
		A = ad
		goto f
	}
	f2 = 3
	ae = k + f2
	if ae&f2 == 0 {
		p = ae
		goto e
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if lw == 0 {
		A = ae
		goto f
	}
	cl = k + 4
	if cl&3 != 0 {
		A = cl
		goto f
	}
	p = cl
e:
	f3 = p - 5
	f4 = p - 4
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 4
	f6 = f3 + f5
	cm = f4 + f5
	f7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	f8 = -2139062144
	if (16843008-f7|f7)&f8 == f8 {
		f3 = f6
		f4 = cm
		goto cl
	}
	f9 = f6
	cn = cm
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = 1
	gb = f9 + ga
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if lx != 0 {
		f9 = gb
		cn = cn + ga
		goto cm
	}
	A = gb
f:
	q = A - k
cn:
	m.StepsLeft = b - 1
	l = Fn4873(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	gc = l + 16
	if q != 0 {
		goto co
	}
cp:
	lz = 0
	*(*uint8)(unsafe.Add(a, uint32(q+gc))) = uint8(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	lB = Fn777(m, lA, h, l, 1, c+104)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if lD&64 != 0 {
		goto r
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l)))
	gd = lE - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
r:
	lG = *(*int32)(unsafe.Add(a, _consts[10]))
	if lG == 0 {
		af = lB
		goto q
	}
	if f != 0 {
		goto cq
	}
	lI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = lI & -33
cr:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if lJ&64 != 0 {
		goto g
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)))
	ge = lK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ge
	if ge == 0 {
		goto s
	}
g:
	e = -1
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fc | 32
	goto o
O:
	kd = *(*int32)(unsafe.Add(a, uint32(fa)+24))
	f = h + kd<<4 + 44
	goto P
Q:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if fb&64 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fb | 64
	goto o
T:
	bS = 4
	goto V
bZ:
	if f != 0 {
		goto cs
	}
	kn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kn & -33
ct:
	V = -1
	if d == 0 {
		e = V
		goto b
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ko&64 != 0 {
		e = V
		goto b
	}
	kp = *(*int32)(unsafe.Add(a, uint32(d)))
	fj = kp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	if fj != 0 {
		e = V
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	e = V
	goto b
cs:
	km = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = km & -65
	goto ct
b0:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bT == 0 {
		goto cu
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bU) < uint32(ks) {
		bW = bU
		fk = bT
		goto cv
	}
	bV = bU
cw:
	m.StepsLeft = b - 1
	kt = Fn4905(m, l2, bV, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = bV
	fk = kv
cv:
	kw = 10
	*(*uint8)(unsafe.Add(a, uint32(bW+fk+15))) = uint8(kw)
	kx = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kx)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 32
	m.StepsLeft = b - 1
	W = Fn4346(m, c+128, 8519111, c+96)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bX != 0 {
		goto cx
	}
	bZ = W
cy:
	m.StepsLeft = b - 1
	kB = Fn4905(m, l2, bZ, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	kD = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	fn = bZ
	fo = fm
	fp = kD
cz:
	if W != 0 {
		goto cA
	}
cB:
	kE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kE)+12)) = fn
	kF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, kF)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b1
cu:
	bV = 1
	goto cw
cx:
	fl = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = fl + W
	kA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bY) < uint32(kA) {
		fn = bY
		fo = bX
		fp = fl
		goto cz
	}
	bZ = bY
	goto cy
cA:
	base.MemoryCopy(m, fo+fp+16, kz, W)
	goto cB
b2:
	if o == 0 {
		goto cC
	}
	fq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b0 = fq + 16
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b0) < uint32(kK) {
		fs = b0
		ft = o
		fu = fq
		goto cD
	}
	b1 = b0
cE:
	m.StepsLeft = b - 1
	kL = Fn4905(m, l2, b1, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	kN = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = b1
	ft = fr
	fu = kN
cD:
	fv = ft + fu
	nx = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(fv)+24)) = nx
	ny = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(fv)+16)) = ny
	kO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(kO)+12)) = fs
	if d == 0 {
		goto d
	}
	if Y == 0 {
		goto cf
	}
	goto h
cC:
	b1 = 16
	goto cE
b3:
	b3 = 1
	goto b5
b6:
	fy = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fy + Z
	kW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b6) < uint32(kW) {
		fA = b6
		fB = b5
		fC = fy
		goto b8
	}
	b7 = b6
	goto b7
b9:
	fD = 16
	base.MemoryCopy(m, fB+fC+fD, fx+fD, Z)
	goto ca
cb:
	k1 = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 == 0 {
		goto cF
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = fE + 2
	k2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(b9) < uint32(k2) {
		fG = b8
		fH = b9
		fI = fE
		goto cG
	}
	ca = b9
cH:
	m.StepsLeft = b - 1
	k3 = Fn4905(m, l2, ca, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	k5 = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	fG = fF
	fH = ca
	fI = k5
cG:
	k6 = 14906
	*(*uint16)(unsafe.Add(a, uint32(fG+fI)+16)) = uint16(k6)
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(k7)+12)) = fH
	fJ = *(*int32)(unsafe.Add(a, uint32(k1)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb != 0 {
		goto cI
	}
	cd = aa
cJ:
	m.StepsLeft = b - 1
	k9 = Fn4905(m, l2, cd, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l2)))
	lb = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	fM = cd
	fN = fL
	fO = lb
cK:
	if aa != 0 {
		goto cL
	}
cM:
	lc = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lc)+12)) = fM
	if d != 0 {
		goto h
	}
	goto d
cF:
	ca = 2
	goto cH
cI:
	fK = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fK + aa
	k8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cc) < uint32(k8) {
		fM = cc
		fN = cb
		fO = fK
		goto cK
	}
	cd = cc
	goto cJ
cL:
	fP = 16
	base.MemoryCopy(m, fN+fO+fP, fJ+fP, aa)
	goto cM
cc:
	cg = 21
	goto ce
ch:
	x = w
	y = j
	cj = j + 16
	ck = w + 1
	z = fX
	goto p
j:
	j = cj
	w = ck
	ci = ci - 1
	fX = z
	goto cg
s:
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fV
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 32
	m.StepsLeft = b - 1
	ag = Fn4346(m, c+128, 8519111, c+80)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if co != 0 {
		goto cN
	}
	cq = ag
cO:
	m.StepsLeft = b - 1
	lO = Fn4905(m, l2, cq, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	gh = cq
	gi = gg
	gj = lQ
cP:
	if ag != 0 {
		goto cQ
	}
cR:
	lR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lR)+12)) = gh
	lS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, lS)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if z != 0 {
		goto cS
	}
	if x < 0 {
		goto cT
	}
	mq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(mq)
	aj = x
	gx = fW
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = gx - 1
	gy = 10
	gz = base.I32_div_u_s(aj, gy)
	mr = aj - gz*gy | 48
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(mr)
	if 9 < uint32(aj) {
		aj = gz
		gx = cE
		goto cU
	}
	cF = cE
cV:
	ak = fW - cF
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cG != 0 {
		goto cW
	}
	cI = ak
cX:
	m.StepsLeft = b - 1
	mt = Fn4905(m, l2, cI, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l2)))
	mv = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	gC = cI
	gD = gB
	gE = mv
cY:
	if ak != 0 {
		goto cZ
	}
c0:
	mw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mw)+12)) = gC
k:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cJ == 0 {
		goto c1
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cK = gF + 4
	mx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cK) < uint32(mx) {
		gH = cJ
		gI = cK
		gJ = gF
		goto c2
	}
	cL = cK
c3:
	m.StepsLeft = b - 1
	my = Fn4905(m, l2, cL, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l2)))
	mA = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	gH = gG
	gI = cL
	gJ = mA
c2:
	*(*int32)(unsafe.Add(a, uint32(gH+gJ)+16)) = 540949792
	mB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mB)+12)) = gI
	m.StepsLeft = b - 1
	mC = Fn1867(m, af, fV, l2)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cM == 0 {
		goto c4
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = mE + 1
	mF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cN) < uint32(mF) {
		cP = cN
		gK = cM
		goto c5
	}
	cO = cN
c6:
	m.StepsLeft = b - 1
	mG = Fn4905(m, l2, cO, 0)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = cO
	gK = mI
c5:
	mJ = 44
	*(*uint8)(unsafe.Add(a, uint32(cP+gK+15))) = uint8(mJ)
	mK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mK)+12)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cQ == 0 {
		goto c7
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = mL + 1
	mM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cR) < uint32(mM) {
		cT = cR
		gL = cQ
		goto c8
	}
	cS = cR
c9:
	m.StepsLeft = b - 1
	mN = Fn4905(m, l2, cS, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = cS
	gL = mP
c8:
	mQ = 10
	*(*uint8)(unsafe.Add(a, uint32(cT+gL+15))) = uint8(mQ)
	mR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mR)+12)) = cT
	if c+104 == af {
		goto da
	}
db:
	if mC != -1 {
		goto j
	}
	if f != 0 {
		goto dc
	}
	mU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = mU & -33
dd:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if mV&64 != 0 {
		goto g
	}
	mW = *(*int32)(unsafe.Add(a, uint32(d)))
	gM = mW - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gM
	if gM != 0 {
		goto g
	}
	goto s
ci:
	lo = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	if lp == 0 {
		goto j
	}
	goto cj
ck:
	q = 0
	goto cn
co:
	base.MemoryCopy(m, gc, k, q)
	goto cp
cq:
	lH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lH & -65
	goto cr
cN:
	gf = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = gf + ag
	lN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cp) < uint32(lN) {
		gh = cp
		gi = co
		gj = gf
		goto cP
	}
	cq = cp
	goto cO
cQ:
	base.MemoryCopy(m, gi+gj+16, lM, ag)
	goto cR
cS:
	m.StepsLeft = b - 1
	lU = Fn4664(m, z, c+128, c+124, c+120)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	r = Fn1601(m, lW, lX, 8522896, 2)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cr == 0 {
		goto de
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = lZ + 1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cs) < uint32(l3) {
		cu = cs
		gk = cr
		goto df
	}
	ct = cs
dg:
	m.StepsLeft = b - 1
	l4 = Fn4905(m, l2, ct, 0)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cu = ct
	gk = l6
df:
	l7 = 39
	*(*uint8)(unsafe.Add(a, uint32(cu+gk+15))) = uint8(l7)
	l8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = cu
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cv != 0 {
		goto dh
	}
	cx = ah
di:
	m.StepsLeft = b - 1
	ma = Fn4905(m, l2, cx, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	mc = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	gn = cx
	gp = gm
	gq = mc
dj:
	if ah != 0 {
		goto dk
	}
dl:
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(md)+12)) = gn
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cy == 0 {
		goto dm
	}
	me = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = me + 1
	mf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cz) < uint32(mf) {
		cB = cz
		gs = cy
		goto dn
	}
	cA = cz
do:
	m.StepsLeft = b - 1
	mg = Fn4905(m, l2, cA, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l2)))
	cB = cA
	gs = mi
dn:
	mj = 39
	*(*uint8)(unsafe.Add(a, uint32(cB+gs+15))) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = cB
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ml&64 != 0 {
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(r)))
	gt = mm - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto k
de:
	ct = 1
	goto dg
dh:
	gl = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	cw = gl + ah
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cw) < uint32(l9) {
		gn = cw
		gp = cv
		gq = gl
		goto dj
	}
	cx = cw
	goto di
dk:
	gr = 16
	base.MemoryCopy(m, gp+gq+gr, r+gr, ah)
	goto dl
dm:
	cA = 1
	goto do
cT:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(gu)
	ai = gu - x
	cC = c + 158
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 10
	gw = base.I32_div_u_s(ai, gv)
	mo = ai - gw*gv | 48
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(mo)
	cD = cC - 1
	if 9 < uint32(ai) {
		ai = gw
		cC = cD
		goto dp
	}
	mp = 45
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(mp)
	cF = cD
	goto cV
cW:
	gA = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = gA + ak
	ms = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cH) < uint32(ms) {
		gC = cH
		gD = cG
		gE = gA
		goto cY
	}
	cI = cH
	goto cX
cZ:
	base.MemoryCopy(m, gD+gE+16, cF, ak)
	goto c0
c1:
	cL = 4
	goto c3
c4:
	cO = 1
	goto c6
c7:
	cS = 1
	goto c9
da:
	m.StepsLeft = b - 1
	Fn4547(m, af)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto db
dc:
	mT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mT & -65
	goto dd
D:
	cW = 4
	goto F
G:
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = m7 & -65
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1 - 1
	m.StepsLeft = b - 1
	al = Fn4346(m, c+128, 8519111, c - -64)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cX != 0 {
		goto dq
	}
	cZ = al
dr:
	m.StepsLeft = b - 1
	nc = Fn4905(m, l2, cZ, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l2)))
	ne = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	gV = cZ
	gW = gU
	gX = ne
ds:
	if al != 0 {
		goto dt
	}
du:
	nf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(nf)+12)) = gV
	ng = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn4827(m, ng)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto J
dq:
	gT = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = gT + al
	nb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(cY) < uint32(nb) {
		gV = cY
		gW = cX
		gX = gT
		goto ds
	}
	cZ = cY
	goto dr
dt:
	base.MemoryCopy(m, gW+gX+16, na, al)
	goto du
K:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c1 == 0 {
		goto dv
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = nj + 1
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c2) < uint32(nk) {
		c4 = c2
		gY = c1
		goto dw
	}
	c3 = c2
dx:
	m.StepsLeft = b - 1
	nl = Fn4905(m, l2, c3, 0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l2)))
	c4 = c3
	gY = nn
dw:
	no = 41
	*(*uint8)(unsafe.Add(a, uint32(c4+gY+15))) = uint8(no)
	np = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(np)+12)) = c4
	e = c0
	goto b
dv:
	c3 = 1
	goto dx
L:
	c7 = 2
	goto N
}
func Fn3087(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, dv, bc, ax, e, bd, X, q, Y, dw, dx, dy, dz, dA, ay, dB int32
	var be, bf, bg, r, Z, dC, dD, K, az, dE, dF, dG, dH, C, bh, bi int32
	var bj, bk, dI, dJ, aa, bl, bm, bn, aA, L, aB, bo, bp, bq, br, aC int32
	var ab, dK, dL, bs, dM, bt, dN, dO, dP, bu, bv, aD, bw, aE, bx, dQ int32
	var aF, dR, by, bz, dS, j, dT, dU, dV, bA, s, D, bB, dW, dX, ac int32
	var t, dY, bC, dZ, bD, d0, d1, N, d2, d3, bE, d4, O, d5, d6, bF int32
	var d7, k, d8, d9, bG, ea, eb, ec, ed, ee, ef, bH, eg, eh, bI, bJ int32
	var bK, ei, ej, bL, bM, bN, bO, bP, ek, el, em, bQ, bR, bS, en, ad int32
	var aG, eo, ae, ep, af, eq, bT, bU, er, bV, es, bW, et, bX, aH, aI int32
	var bY, eu, f, ev, P, ew, bZ, aJ, ex, ey, ag, b0, l, ez, aK, aL int32
	var b1, b2, b3, eA, b4, b5, ah, aM, eB, eC, eD, eE, eF, u, eG, b6 int32
	var eH, b7, eI, b8, eJ, b9, ca, eK, cb, eL, eM, eN, eO, v, Q, cc int32
	var eP, eQ, ai, aN, eR, R, eS, eT, eU, cd, eV, ce, eW, eX, cf, eY int32
	var aj, eZ, e0, E, e1, cg, e2, ch, e3, e4, n, e5, e6, ci, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, ak, aO, fg, S, fh, fi, cj, fj, ck int32
	var fk, fl, cl, cm, fm, T, aP, fn, w, fo, cn, fp, co, fq, cp, fr int32
	var cq, cr, fs, cs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, o int32
	var fE, fF, ct, fG, fH, fI, fJ, fK, fL, al, aQ, fM, am, fN, an, fO int32
	var cu, cv, fP, cw, fQ, cx, fR, cy, fS, U, fT, aR, fU, fV, ao, fW int32
	var ap, aq, fX, cz, cA, fY, cB, fZ, aS, F, cC, f0, cD, cE, cF, cG int32
	var ar, aT, aU, f1, f2, f3, f4, f5, aV, cH, cI, cJ, aW, x, cK, f6 int32
	var f7, f8, f9, cL, aX, y, aY, cM, ga, gb, gc, gd, cN, V, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, aZ, cO, cP, cQ, c, h, g, a0 int32
	var gp, gq, i, G, cR, gr, cS, cT, cU, cV, as, a1, a2, gs, gt, gu int32
	var gv, gw, a3, H, cW, gx, cX, cY, cZ, c0, at, a4, a5, gy, gz, gA int32
	var gB, gC, a6, gD, au, gE, gF, a7, gG, gH, a8, gI, gJ, p, gK, gL int32
	var gM, gN, gO, c1, z, I, c2, gP, gQ, av, gR, gS, gT, gU, c3, gV int32
	var gW, c4, c5, c6, gX, gY, c7, c8, c9, da, db, gZ, g0, A, g1, dc int32
	var B, J, dd, g2, g3, aw, g4, g5, g6, de, g7, g8, df, dg, dh, g9 int32
	var ha, di, dj, dk, dl, dm, hb, hc, dn, do, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, dp, hq, hr, hs, dq, d, ht, dr, ds int32
	var a9, dt, ba, du, hu, bb, hv, hw, hx, hy int32
	var hz, hA int64
	_, _, _, _ = dz, dE, gk, gm
	W = 0
	dv = m.G0
	bc = dv - 368
	m.G0 = bc
	ax = W
	e = bc
	bd = -1
	X = W
	q = W
	Y = W
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bd - 1 {
	case 0:
		cQ = ax
		c = e
		h = X
		g = q
		a0 = Y
		goto u
	case 1:
		bg = ax
		r = X
		Z = Y
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	dw = Y & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, _consts[31]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = 11295584
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
	ay = e + 192
	*(*int32)(unsafe.Add(a, _consts[32])) = ay
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	be = e + 12
	bf = 0
	if 0|base.B2i32(be == bf) == bf {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = c + 368
	m.StepsLeft = b
	return
a:
	ht = int32(m.ExcTag)
	hA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ht == 0 {
		goto V
	}
	m.ExcPending = 1
W:
	m.StepsLeft = b
	return
u:
	if cQ == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[32])) = g
	i = a0 & 1
	if i != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gD = *(*int32)(unsafe.Add(a, _consts[34]))
	au = gD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a7 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a8 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	gK = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if gK == 1 {
		goto ag
	}
	gO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	z = gO + c1*24
	I = c1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto w
	}
	c2 = z - 24
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(z-16))))
	if gP == 0 {
		goto x
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if I == gQ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	av = *(*int32)(unsafe.Add(a, uint32(z-4)))
	gR = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.StepsLeft = b - 1
	Fn152(m, gR)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		d = c
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if gT&64 != 0 {
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = gU - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4827(m, av)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		d = c
		goto a
	}
y:
	gW = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = gW - 1
	c4 = 24
	c5 = I*c4 - c4
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(z-8)))
	c7 = c6 + (gX|gY)<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c5 != c8 {
		goto ai
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = g0
x:
	z = c2
	I = I - 1
	goto ah
v:
	if bg == 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[32])) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	K = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	az = 0
	dE = 11296105
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	dG = dF | 4
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(dG)
	dH = m.G0
	C = dH - 192
	m.G0 = C
	bh = az
	bi = -1
	bj = az
	bk = az
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 1 {
		goto am
	}
	aa = bj
	bl = bk
	bm = 1
an:
	bn = bh
	aA = bm
	L = bl
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto ao
	}
	if bn != 0 {
		goto ap
	}
	aC = L
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aC - 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != -1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aa
	m.G0 = C + 192
	bz = 0
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(bz)
	if K == bz {
		goto at
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = aS
	*(*int32)(unsafe.Add(a, _consts[44])) = aS
	base.MemoryFill(m, int32(11295872), aS, int32(48))
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	f0 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cC
	cD = 24
	cE = f0 * cD
	cF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cG = cF + cE
	ar = cG - 12
	aT = cC*cD - cE
	aU = cG
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto av
	}
aw:
	cH = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(cH) < 2 {
		goto A
	}
	cI = cH << 2
	cJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if K == 0 {
		goto ax
	}
	aX = cI - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aX+cJ)))
	if y&1 != 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aY&512 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aY | 512
	cM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aY&128 == 0 {
		goto az
	}
aA:
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gb + 1
	gc = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		d = e
		goto a
	}
n:
	cN = aX - 4
	if cN != 0 {
		aX = cN
		goto ay
	}
A:
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[51])) = V
	*(*int32)(unsafe.Add(a, _consts[52])) = V
	*(*int32)(unsafe.Add(a, _consts[10])) = V
	*(*int32)(unsafe.Add(a, _consts[53])) = V
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	m.StepsLeft = b - 1
	Fn4463(m, 11296504)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(K)
	gf = *(*int32)(unsafe.Add(a, _consts[54]))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+16))
	m.StepsLeft = b - 1
	Fn4827(m, gg)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		d = e
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn4827(m, gi)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		d = e
		goto a
	}
	gk = 11201000
	gl = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = gl + 1
	gm = 11295584
	gn = *(*int32)(unsafe.Add(a, _consts[32]))
	aZ = e + 16
	*(*int32)(unsafe.Add(a, _consts[32])) = aZ
	cO = e + 12
	cP = 0
	if 0|base.B2i32(cO == cP) == cP {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bg = 0
	r = dA
	Z = base.B2i32(dy == 0) & (dB ^ 1)
	goto v
T:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay))) = be
	goto aC
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+360)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = q
	dC = Z & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+367)) = uint8(dC)
	m.StepsLeft = b - 1
	Fn72(m, 11294940)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		d = e
		goto a
	}
	goto ak
am:
	dI = *(*int32)(unsafe.Add(a, _consts[32]))
	dJ = *(*int32)(unsafe.Add(a, _consts[56]))
	aa = dI
	bl = dJ
	bm = 0
	goto an
ao:
	aB = C + 16
	*(*int32)(unsafe.Add(a, _consts[32])) = aB
	bo = C + 12
	bp = 0
	if 0|base.B2i32(bo == bp) == bp {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bn = 0
	aA = 1
	goto z
aD:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	goto aE
ap:
	*(*int32)(unsafe.Add(a, _consts[32])) = aa
	bq = *(*int32)(unsafe.Add(a, _consts[56]))
	if L != bq {
		goto aF
	}
	br = L
aG:
	aA = 0
	L = br
	goto z
aF:
	br = bq
	goto aG
o:
	ab = ab - 1
	goto ar
aH:
	by = *(*int32)(unsafe.Add(a, _consts[56]))
	if by != aC {
		aC = by
		goto aq
	}
	goto o
as:
	dK = *(*int32)(unsafe.Add(a, _consts[57]))
	dL = *(*int32)(unsafe.Add(a, _consts[58]))
	bs = dK + (dL<<1&8^24)*ab
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if dM == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	dN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if dN < 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn80(m, bt)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO == 0 {
		goto aH
	}
	dP = int32(m.ExcTag)
	hz = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dP != 0 {
		m.ExcPending = 1
		d = e
		goto a
	}
	bu = int32(hz)
	m.G0 = C
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = C + 12
	aE = 0
	bx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if base.B2i32(bx == aE)|base.B2i32(bw == aE) == aE {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if aF == 0 {
		goto aK
	}
	bh = bv
	bi = aF
	bj = aa
	bk = L
	goto al
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dQ == bw {
		goto aL
	}
	aF = 0
aM:
	goto aJ
aL:
	aF = bx
	goto aM
aK:
	m.StepsLeft = b - 1
	Fn6208(m, aD, bv)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		d = e
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn4467(m, 11295496)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if dT == 1 {
		goto aN
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = dV + bA*24
	D = bA
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto B
	}
	bB = s - 24
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s-16))))
	if dW == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, _consts[46]))
	if D == dX {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s-4)))
	t = *(*int32)(unsafe.Add(a, uint32(bB)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if dY == 0 {
		goto D
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto D
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, d0)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		d = e
		goto a
	}
D:
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if N == 0 {
		goto p
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if d2&64 != 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bE
	if bE != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		d = e
		goto a
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		goto q
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if d5&64 != 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	bF = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		d = e
		goto a
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if k == 0 {
		goto d
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if d8&64 != 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4463(m, k)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		d = e
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if eb&128 != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		d = e
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		d = e
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ee&64 != 0 {
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	bH = ef - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bH
	if bH != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4827(m, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		d = e
		goto a
	}
E:
	eh = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = eh - 1
	bI = 24
	bJ = D*bI - bI
	bK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(s-8)))
	bL = bK + (ei|ej)<<2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bJ != bM {
		goto aQ
	}
	el = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = el
C:
	s = bB
	D = D - 1
	goto aO
F:
	m.StepsLeft = b - 1
	Fn4547(m, 11295600)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[39]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	bS = 24
	en = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	ad = bR*bS + en - bS
	aG = bR
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 0 {
		goto G
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if eo == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ep == 1 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if af == 0 {
		goto e
	}
	if af&1 != 0 {
		goto aS
	}
	bU = af
aT:
	m.StepsLeft = b - 1
	Fn4465(m, bU)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		d = e
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if bV&1 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = 0
e:
	ad = ad - 24
	aG = aG - 1
	goto aR
aN:
	m.StepsLeft = b - 1
	Fn4470(m, j, 1726)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		d = e
		goto a
	}
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	goto F
B:
	goto aV
aP:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto d
aQ:
	bN = bM
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN + bK
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != bJ {
		bN = bP
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s-12)))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = ek
	goto C
aX:
	bW = *(*int32)(unsafe.Add(a, _consts[59]))
	et = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	aH = et + bX*24
	aI = bX
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 0 {
		goto aZ
	}
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ft != 0 {
		goto a0
	}
a1:
	fv = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if fv != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn414(m, 11295872, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn414(m, 11295888, 131)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn414(m, 11295904, 131)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4466(m, 11296644)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4466(m, 11296688)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn414(m, 11296732, 1727)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		d = e
		goto a
	}
	goto aw
G:
	goto aX
aS:
	eq = *(*int32)(unsafe.Add(a, _consts[60]))
	bT = *(*int32)(unsafe.Add(a, uint32(eq+af)))
	if bT == 0 {
		goto e
	}
	bU = bT
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(es+bV))) = 0
	goto e
f:
	aH = bY
	aI = aI - 1
	goto aY
g:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if fJ&64 == 0 {
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+60))
	al = fL
	aQ = fK * 24
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 0 {
		goto a5
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+280))
	if fR == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+104))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+108))
	U = cy
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == cy+fS*24 {
		goto f
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if fT == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	fU = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if fU != f {
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	if fV == 0 {
		goto h
	}
	ao = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 8 {
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(fW+ao)))
	if ap == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if aq == 0 {
		goto i
	}
	if aq&1 != 0 {
		goto a8
	}
	cA = aq
a9:
	m.StepsLeft = b - 1
	Fn4465(m, cA)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		d = e
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if cB&1 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+72)) = 0
i:
	ao = ao + 4
	goto a7
b:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fD != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+312))
	if o == 0 {
		goto g
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fE&64 != 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = fF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4463(m, o)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		d = e
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if fH&128 != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		d = e
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+312)) = 0
	goto g
aZ:
	bY = aH - 24
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aH-16))))
	if eu == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ev != 0 {
		goto bc
	}
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if cb != 0 {
		goto be
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fc != 2 {
		goto g
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fd&128 != 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+152))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+148))
	ak = ff
	aO = fe * 24
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO != 0 {
		goto bg
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cm == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	T = cm
	aP = fm << 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 0 {
		goto b
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	if fn == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	fo = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = fo - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn == 0 {
		goto bi
	}
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co == 26 {
		goto bj
	}
	cq = w
	cr = co
bk:
	if cr&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4530(m, cq)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		d = e
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 0
	cs = 16
	T = T + cs
	aP = aP - cs
	goto bh
bc:
	P = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if P == 0 {
		goto H
	}
	if P&1 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ag = P
	b0 = P + ey<<4
bm:
	l = ag
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != b0 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn4827(m, ag)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		d = e
		goto a
	}
H:
	goto bd
bl:
	ew = *(*int32)(unsafe.Add(a, _consts[60]))
	bZ = ew + P
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if aJ == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	ag = aJ
	b0 = aJ + ex<<4
	goto bm
k:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if eF == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = eG - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 == 0 {
		goto bp
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b7 == 26 {
		goto bq
	}
	b9 = u
	ca = b7
br:
	if ca&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4530(m, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		d = e
		goto a
	}
l:
	l = l + 16
	goto bn
bo:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ez != 10 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if aL == 0 {
		goto k
	}
	b1 = aK + 24
	if aL&1 != 0 {
		goto bs
	}
	b4 = b1
	b5 = aK + 28
bt:
	ah = b4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b5) <= uint32(ah) {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ah)))
	eB = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if eB != f {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if (l-ag)>>4 != eC {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3178(m, b1, aM)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		d = e
		goto a
	}
	goto k
bs:
	b2 = aL & -2
	b3 = b2 + 8
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = b3
	b5 = b3 + eA<<2
	goto bt
I:
	ah = ah + 4
	goto bu
bp:
	m.StepsLeft = b - 1
	Fn4546(m, u)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		d = e
		goto a
	}
	goto l
bq:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if eI&2 == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = b8
	ca = eJ
	goto br
be:
	eL = *(*int32)(unsafe.Add(a, _consts[60]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+cb)))
	if eM == 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[60]))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+176))
	v = *(*int32)(unsafe.Add(a, uint32(eN+eO)))
	if v != 0 {
		goto bv
	}
bw:
	goto b
bv:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cc = 0
	if base.B2i32(Q == cc)|base.B2i32(Q == f+132) == cc {
		goto bx
	}
by:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if aj == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aj == eZ {
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aj
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) < uint32(aj+e0<<4) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
J:
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if n != 0 {
		goto bB
	}
bC:
	fa = *(*int32)(unsafe.Add(a, _consts[60]))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(fa+fb))) = 0
	goto bw
bx:
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ai = eQ
	aN = eP * 24
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4463(m, Q)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto by
bE:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if eR == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if f != eS {
		goto bF
	}
bG:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if eU == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	eV = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = eV - 1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4546(m, eW)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		d = e
		goto a
	}
m:
	cf = 24
	ai = ai + cf
	aN = aN - cf
	goto bD
bF:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if eT&8 == 0 {
		goto m
	}
	goto bG
bA:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if e1 == 0 {
		goto K
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn4546(m, e3)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		d = e
		goto a
	}
K:
	E = E + 16
	goto bz
bB:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e5&64 != 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4463(m, n)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		d = e
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e8&128 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		d = e
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	goto bC
bH:
	m.StepsLeft = b - 1
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	goto s
bg:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+8))))
	if fg == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(ak)))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if fh != f {
		goto L
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if fi == 0 {
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	fj = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fj - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn4546(m, fk)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		d = e
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
L:
	cl = 24
	ak = ak + cl
	aO = aO - cl
	goto bf
bi:
	m.StepsLeft = b - 1
	Fn4546(m, w)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		d = e
		goto a
	}
	goto j
bj:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if fq&2 == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = cp
	cr = fr
	goto bk
a0:
	m.StepsLeft = b - 1
	Fn4547(m, 11295840)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn4547(m, 11295856)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	goto a3
bb:
	m.StepsLeft = b - 1
	Fn6405(m, o)
	a = m.M
	b = m.StepsLeft
	goto r
a5:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(al+8))))
	if fM == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fN != 2 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if an == 0 {
		goto c
	}
	if an&1 != 0 {
		goto bI
	}
	cv = an
bJ:
	m.StepsLeft = b - 1
	Fn4465(m, cv)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		d = e
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if cw&1 != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = 0
c:
	cx = 24
	al = al + cx
	aQ = aQ - cx
	goto a4
bI:
	fO = *(*int32)(unsafe.Add(a, _consts[60]))
	cu = *(*int32)(unsafe.Add(a, uint32(fO+an)))
	if cu == 0 {
		goto c
	}
	cv = cu
	goto bJ
bK:
	fQ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(fQ+cw))) = 0
	goto c
h:
	U = U + 24
	goto a6
a8:
	fX = *(*int32)(unsafe.Add(a, _consts[60]))
	cz = *(*int32)(unsafe.Add(a, uint32(fX+aq)))
	if cz == 0 {
		goto i
	}
	cA = cz
	goto a9
ba:
	fZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(fZ+cB))) = 0
	goto i
av:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU-16))))
	if f1 != 0 {
		goto bL
	}
bM:
	aV = 24
	ar = ar - aV
	aT = aT + aV
	aU = aU - aV
	goto au
bL:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f2 - 1
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(cF+(f3|f4)<<2))) = f5
	goto bM
ax:
	aW = cI - 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aW+cJ)))
	if x&1 != 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cK&512 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cK | 512
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f6 + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	m.StepsLeft = b - 1
	m.T0[f8].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		d = e
		goto a
	}
N:
	cL = aW - 4
	if cL != 0 {
		aW = cL
		goto bN
	}
	goto A
az:
	ga = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if ga == 2719 {
		goto n
	}
	goto aA
bO:
	cQ = 0
	c = e
	h = r
	g = gn
	a0 = Z
	goto u
aB:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO
	goto bO
X:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	gp = a0 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(gp)
	m.StepsLeft = b - 1
	Fn73(m, 11292156, 1728)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		d = c
		goto a
	}
	goto Y
O:
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	*(*int32)(unsafe.Add(a, _consts[62])) = dq
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	G = *(*int32)(unsafe.Add(a, _consts[39]))
	cR = *(*int32)(unsafe.Add(a, _consts[40]))
	gr = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cR
	cS = 24
	cT = gr * cS
	cU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cV = cU + cT
	as = cV - 12
	a1 = cR*cS - cT
	a2 = cV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	cW = *(*int32)(unsafe.Add(a, _consts[63]))
	gx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cW
	cX = 24
	cY = gx * cX
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c0 = cZ + cY
	at = c0 - 12
	a4 = cW*cX - cY
	a5 = c0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[48])) = 4294967296
	goto O
bQ:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if gs != 0 {
		goto bT
	}
bU:
	a3 = 24
	as = as - a3
	a1 = a1 + a3
	a2 = a2 - a3
	goto bP
bT:
	gt = *(*int32)(unsafe.Add(a, uint32(G)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = gt - 1
	gu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(as+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(cU+(gu|gv)<<2))) = gw
	goto bU
bS:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a5-16))))
	if gy != 0 {
		goto bV
	}
bW:
	a6 = 24
	at = at - a6
	a4 = a4 + a6
	a5 = a5 - a6
	goto bR
bV:
	gz = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = gz - 1
	gA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(at+4)))
	gC = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(cZ+(gA|gB)<<2))) = gC
	goto bW
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(au)+8))
	m.StepsLeft = b - 1
	Fn4827(m, au)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		d = c
		goto a
	}
	au = gE
	goto aa
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, _consts[35])) = gG
	m.StepsLeft = b - 1
	Fn4827(m, a7)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		d = c
		goto a
	}
	goto ac
af:
	gI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, _consts[37])) = gI
	m.StepsLeft = b - 1
	Fn4827(m, a8)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		d = c
		goto a
	}
	goto ae
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, _consts[64]))
	if 11295360 < uint32(dn) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4463(m, 11295540)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4463(m, 11295688)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn412(m, 11295872)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn412(m, 11295888)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn412(m, 11295904)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4463(m, 11295964)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	ho = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn4827(m, ho)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	dp = *(*int32)(unsafe.Add(a, _consts[65]))
	if dp != 11296124 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4463(m, 11296644)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4463(m, 11296688)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		d = c
		goto a
	}
	goto O
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4470(m, p, 1729)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	gM = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn4470(m, gM, 1730)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		d = c
		goto a
	}
	goto t
b0:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = I
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	g1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(A)+20))
	B = g1 + dc*24
	J = dc
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto P
	}
	dd = B - 24
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(B-16))))
	if g2 == 0 {
		goto Q
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[63]))
	if J == g3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	aw = *(*int32)(unsafe.Add(a, uint32(B-4)))
	m.StepsLeft = b - 1
	Fn156(m, dd)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		d = c
		goto a
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if g5&64 != 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	de = g6 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = de
	if de != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4827(m, aw)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		d = c
		goto a
	}
R:
	g8 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = g8 - 1
	df = 24
	dg = J*df - df
	dh = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(B-8)))
	di = dh + (g9|ha)<<2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dg != dj {
		goto b2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(di))) = hc
Q:
	B = dd
	J = J - 1
	goto b1
w:
	goto b0
ai:
	c9 = c8
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = c9 + c6
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if db != c5 {
		c9 = db
		goto b3
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z-12)))
	*(*int32)(unsafe.Add(a, uint32(da)+12)) = gZ
	goto x
b4:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = J
	goto t
P:
	goto b4
b2:
	dk = dj
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = dk + dh
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if dm != dg {
		dk = dm
		goto b5
	}
	hb = *(*int32)(unsafe.Add(a, uint32(B-12)))
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = hb
	goto Q
bX:
	do = dn - 4
	*(*int32)(unsafe.Add(a, _consts[64])) = do
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	hd = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	Fn4463(m, hd)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	hf = *(*int32)(unsafe.Add(a, _consts[64]))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.StepsLeft = b - 1
	Fn4870(m, hg)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		d = c
		goto a
	}
	goto t
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+367)) = uint8(i)
	m.StepsLeft = b - 1
	Fn4827(m, dp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		d = c
		goto a
	}
	goto bZ
V:
	dr = int32(hA)
	m.G0 = d
	ds = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = d + 12
	ba = 0
	du = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if base.B2i32(du == ba)|base.B2i32(dt == ba) == ba {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	if bb != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn6208(m, a9, ds)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	hu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if hu == dt {
		goto b9
	}
	bb = 0
ca:
	goto b7
b9:
	bb = du
	goto ca
b8:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+367)))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+360))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+356))
	ax = ds
	e = d
	bd = bb
	X = hw
	q = hx
	Y = hv
	goto S
}
func Fn4433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, gf, bO, gg, ah, gh, c1, gi, gj, bP, c2, c3, gk, gl, gm int32
	var c4, gn, gp, c5, c6, c7, gq, gr, gs, c8, gt, gu, c9, da, gv, gw int32
	var db, gx, gy, gz, aR, dc, bQ, dd, de, gA, gB, aS, bR, Q, bS, aT int32
	var gC, bT, gD, gE, gF, ai, df, gG, aj, gH, gI, gJ, dg, dh, gK, di int32
	var gL, dj, dk, gM, dl, dm, gN, gO, dn, ak, do, d, e, aU, aV, dp int32
	var gP, gQ, k, al, H, bU, dq, dr, ds, R, bV, aW, gR, bW, gS, gT int32
	var gU, am, dt, gV, aX, gW, du, dv, dw, dx, gX, gY, gZ, dy, g0, dz int32
	var dA, bX, g1, dB, aY, l, I, bY, aZ, dC, dD, dE, dF, S, bZ, a0 int32
	var g2, b0, g3, g4, g5, an, dG, g6, a1, g7, dH, g8, g9, dI, ha, hb int32
	var hc, dJ, dK, dL, dM, hd, he, T, a2, b1, hf, b2, dN, dO, dP, dQ int32
	var n, ao, o, p, ap, dR, dS, dT, b3, U, a3, hg, b4, hh, hi, hj int32
	var aq, dU, hk, a4, hl, dV, hm, hn, dW, ho, hp, hq, dX, b5, hr, hs int32
	var ht, a5, b6, hu, dY, hv, dZ, hw, hx, hy, q, a6, b7, hz, b8, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, hA, r, ar, J, b9, d8, d9, hB, V int32
	var a7, a8, hC, ca, hD, hE, hF, as, ea, hG, a9, hH, eb, ec, ed, ee int32
	var hI, hJ, hK, ef, hL, eg, eh, cb, hM, ei, s, ba, K, cc, bb, ej int32
	var ek, el, hN, W, bc, bd, hO, cd, hP, hQ, hR, at, em, hS, be, hT int32
	var en, hU, hV, eo, hW, hX, hY, ep, eq, er, es, hZ, h0, X, bf, ce int32
	var h1, cf, et, eu, ev, ew, t, u, au, v, av, ex, ey, h2, bg, Y int32
	var bh, h3, cg, h4, h5, h6, aw, ez, h7, bi, h8, eA, h9, ia, eB, ib int32
	var ic, id, eC, ch, ie, ig, ih, bj, ci, ii, eD, ij, eE, ik, il, im int32
	var w, bk, cj, in, ck, eF, eG, eH, eI, eJ, eK, eL, eM, io, x, ax int32
	var L, cl, eN, eO, eP, Z, cm, bl, ip, cn, iq, ir, is, ay, eQ, it int32
	var bm, iu, eR, eS, eT, co, eU, az, iv, iw, ix, cp, iy, iz, eV, iA int32
	var eW, eX, cq, iB, eY, bn, g, N, cr, bo, eZ, e0, e1, e2, aa, cs int32
	var bp, iC, ct, iD, iE, iF, aA, e3, iG, bq, iH, cu, aB, iI, iJ, iK int32
	var cv, iL, e4, iM, iN, iO, e5, e6, e7, e8, iP, iQ, ab, br, cw, iR int32
	var cx, e9, fa, fb, fc, y, aC, h, z, aD, fd, fe, ff, cy, ac, bs int32
	var iS, cz, iT, iU, iV, aE, fg, iW, bt, iX, cA, aF, iY, iZ, i0, cB int32
	var i1, fh, i2, i3, i4, fi, cC, i5, i6, i7, bu, cD, i8, fj, i9, fk int32
	var ja, jb, jc, A, bv, cE, jd, cF, fl, fm, fn, fo, fp, fq, fr, fs int32
	var je, B, aG, O, cG, ft, fu, jf, ad, bw, bx, jg, cH, jh, ji, jj int32
	var aH, fv, jk, by, jl, fw, fx, fy, cI, fz, aI, jm, jn, jo, cJ, jp int32
	var jq, fA, jr, fB, fC, cK, js, fD, i, bz, P, cL, bA, fE, fF, fG int32
	var jt, ae, bB, bC, ju, cM, jv, jw, jx, aJ, fH, jy, bD, jz, cN, aK int32
	var jA, jB, jC, cO, jD, fI, jE, jF, jG, fJ, fK, fL, fM, jH, jI, af int32
	var bE, cP, jJ, cQ, fN, fO, fP, fQ, j, C, aL, D, aM, fR, fS, jK int32
	var bF, ag, bG, jL, cR, jM, jN, jO, aN, fT, jP, bH, jQ, cS, aO, jR int32
	var jS, jT, cT, jU, fU, jV, jW, jX, fV, cU, jY, jZ, j0, bI, cV, j1 int32
	var fW, j2, fX, j3, j4, j5, E, bJ, cW, j6, cX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, aP, j7, j8, j9, bK, cY, ka, f6, kb, f7, f, bL, f8 int32
	var F, f9, bM, kc, cZ, kd, ke, kf, aQ, ga, kg, bN, kh, c0, gb, ki int32
	var kj, gc, gd, ge, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int64
	G = 0
	m.StepsLeft = b - 1
	c = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bO == 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if gh&64 != 0 {
		goto V
	}
	if ah&4 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 219
	di = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gL
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dk) < uint32(gM) {
		goto X
	}
	dl = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dl
	m.StepsLeft = b - 1
	dm = Fn4873(m, dj*24-di<<2)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = gO << 2
	ak = dm - dn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	do = 0 - dn
	if do != 0 {
		goto Z
	}
aa:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aU = d + e*24
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gP&20 != 0 {
		goto ab
	}
	if dp == e {
		goto ac
	}
	if aV != 0 {
		goto ad
	}
ae:
	B = G
	aG = G
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = B + ak
	cG = B + d
	ft = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	if ft == 12 {
		goto ag
	}
	ad = cG
	bw = ft
ah:
	if bw != 0 {
		goto ai
	}
	cK = aG + 1
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if js == 0 {
		goto aj
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fM
	jH = *(*int32)(unsafe.Add(a, _consts[61]))
	jI = *(*int32)(unsafe.Add(a, _consts[65]))
	af = fM
	bE = jI
	cP = jH * 12
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP != 0 {
		goto al
	}
	j = O
	C = B + d + 24
	aL = af
	D = aG
	aM = cK
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aU {
		aP = D
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fR == 12 {
		goto an
	}
	bF = fR
	ag = C
ao:
	if bF != 0 {
		goto ap
	}
	f3 = j
	f4 = aL
	f5 = D
aq:
	j = f3
	C = C + 24
	aL = f4
	D = f5
	aM = aM + 1
	goto am
a:
	m.StepsLeft = b
	return 0
U:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10215564
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gg
	m.StepsLeft = b
	return c
s:
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, ge, kk+gd, gc)
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return c
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 223
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gj
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	c2 = c1 << 2
	if ah&4 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	c7 = Fn4873(m, bP*24-c2)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c7 - gs<<(uint(c8)%32)
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = gu << (uint(c8) % 32)
	da = gt*24 - c9
	if da == 0 {
		goto c
	}
	gc = da
	gd = c9
	ge = c7
	goto s
ar:
	m.StepsLeft = b - 1
	c3 = Fn4873(m, bP<<4-c2)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c3 - gm<<(uint(c4)%32)
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c5 = gp << (uint(c4) % 32)
	c6 = gn<<4 - c5
	if c6 == 0 {
		goto c
	}
	gc = c6
	gd = c5
	ge = c3
	goto s
t:
	m.StepsLeft = b - 1
	Fn4434(m, l0, c)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
as:
	bL = aR
	f8 = bQ << 4
	F = de
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if f9&65280 == 0 {
		bN = F
		goto u
	}
	if f9&255 != 10 {
		aQ = F
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	kc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if kc != 1 {
		aQ = F
		goto e
	}
	cZ = bM + 8
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if kd == 7 {
		goto au
	}
v:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+17)))
	if kf == 0 {
		bN = cZ
		goto u
	}
	aQ = cZ
e:
	ga = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kg = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = kg + 1
	bN = aQ
u:
	kx = *(*int64)(unsafe.Add(a, uint32(bN)))
	kh = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(bL+8))) = kh
	*(*int64)(unsafe.Add(a, uint32(bL))) = kx
	c0 = 16
	gb = f8 - c0
	if gb != 0 {
		bL = bL + c0
		f8 = gb
		F = F + c0
		goto at
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ki == 0 {
		goto c
	}
	goto t
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah & 223
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gw
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = db
	m.StepsLeft = b - 1
	gx = Fn4873(m, db<<4|8)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = gx - gz<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dc) < uint32(bQ) {
		goto av
	}
	dd = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dd
	*(*int64)(unsafe.Add(a, uint32(aR-8))) = -1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if gA == gB {
		goto as
	}
	aS = G
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = aR + aS
	Q = aS + de
	bS = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if bS == 0 {
		goto ay
	}
	if bS&65280 == 0 {
		aj = Q
		goto w
	}
	if bS&255 != 10 {
		ai = Q
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	gC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if gC != 1 {
		ai = Q
		goto f
	}
	bT = aT + 8
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+16)))
	if gD == 7 {
		goto az
	}
aA:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+17)))
	if gF == 0 {
		aj = bT
		goto w
	}
	ai = bT
f:
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	gG = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = gG + 1
	aj = ai
w:
	gH = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = gJ
	*(*int32)(unsafe.Add(a, uint32(bR+4))) = gI
	dg = gH
aB:
	*(*int32)(unsafe.Add(a, uint32(bR+8))) = dg
	dh = aS + 16
	if bQ<<4 != dh {
		aS = dh
		goto ax
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if gK != 0 {
		goto t
	}
	goto c
av:
	dd = dc
	goto aw
ay:
	dg = 0
	goto aB
az:
	gE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if gE == l0 {
		ai = Q
		goto f
	}
	goto aA
X:
	dl = dk
	goto Y
Z:
	base.MemoryFill(m, dm, int32(255), do)
	goto aa
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	goto c
d:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j8 = *(*int32)(unsafe.Add(a, _consts[61]))
	j9 = *(*int32)(unsafe.Add(a, _consts[65]))
	bK = j9
	cY = j8 * 12
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY != 0 {
		goto aD
	}
	f = aP
	goto b
ab:
	if dp == e {
		goto aE
	}
	if aV != 0 {
		goto aF
	}
aG:
	r = G
	ar = G
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = r + ak
	b9 = r + d
	d8 = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	if d8 == 12 {
		goto aI
	}
	V = b9
	a7 = d8
aJ:
	if a7 != 0 {
		goto aK
	}
	cb = ar + 1
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hM == 0 {
		goto aL
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = es
	hZ = *(*int32)(unsafe.Add(a, _consts[61]))
	h0 = *(*int32)(unsafe.Add(a, _consts[65]))
	X = es
	bf = h0
	ce = hZ * 12
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce != 0 {
		goto aN
	}
	t = J
	u = r + d + 24
	au = X
	v = ar
	av = cb
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aU {
		aP = v
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ex == 12 {
		goto aP
	}
	bg = ex
	Y = u
aQ:
	if bg != 0 {
		goto aR
	}
	eK = t
	eL = au
	eM = v
aS:
	t = eK
	u = u + 24
	au = eL
	v = eM
	av = av + 1
	goto aO
aE:
	if aV != 0 {
		goto aT
	}
aU:
	k = 0
	al = G
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = k + ak
	bU = k + d
	dq = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	if dq == 12 {
		goto aW
	}
	R = bU
	bV = dq
aX:
	if bV&65280 == 0 {
		aX = R
		goto x
	}
	if bV&255 != 10 {
		am = R
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	gR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if gR != 1 {
		am = R
		goto g
	}
	bW = aW + 8
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if gS == 7 {
		goto aY
	}
aZ:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+17)))
	if gU == 0 {
		aX = bW
		goto x
	}
	am = bW
g:
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	gV = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = gV + 1
	aX = am
x:
	kl = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gW
	*(*int64)(unsafe.Add(a, uint32(H+4))) = kl
	du = 16
	dv = k + d
	dw = *(*int32)(unsafe.Add(a, uint32(dv+du)))
	*(*int32)(unsafe.Add(a, uint32(H+du))) = dw
	dx = 20
	gX = *(*int32)(unsafe.Add(a, uint32(dv+dx)))
	*(*int32)(unsafe.Add(a, uint32(H+dx))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = gY + (dw|gZ)<<2
	g0 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = g0
	*(*int32)(unsafe.Add(a, uint32(dy))) = k
	dz = al + 1
	dA = k + 24
	if e*24 != dA {
		k = dA
		al = dz
		goto aV
	}
	f = dz
	goto b
aT:
	m.StepsLeft = b - 1
	Fn4434(m, l0, c)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto aU
a0:
	bX = al + 1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if g1 == 0 {
		goto a1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dM
	hd = *(*int32)(unsafe.Add(a, _consts[61]))
	he = *(*int32)(unsafe.Add(a, _consts[65]))
	T = dM
	a2 = he
	b1 = hd * 12
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 != 0 {
		goto a3
	}
	n = k + d + 24
	ao = T
	o = H
	p = al
	ap = bX
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == aU {
		aP = p
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dR == 12 {
		goto a5
	}
	b3 = dR
	U = n
a6:
	if b3&65280 == 0 {
		a4 = U
		goto y
	}
	if b3&255 != 10 {
		aq = U
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	hg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hg != 1 {
		aq = U
		goto h
	}
	b4 = a3 + 8
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if hh == 7 {
		goto a7
	}
a8:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+17)))
	if hj == 0 {
		a4 = b4
		goto y
	}
	aq = b4
h:
	dU = *(*int32)(unsafe.Add(a, uint32(aq)))
	hk = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = hk + 1
	a4 = aq
y:
	kn = *(*int64)(unsafe.Add(a, uint32(a4)))
	hl = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hl
	*(*int64)(unsafe.Add(a, uint32(o))) = kn
	dV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dV
	hm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dW = (dV | hn) << 2
	ho = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(dW+ho)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hq+dW))) = p * 24
	dX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(dX) <= uint32(p))|base.B2i32(uint32(ap) < uint32(dX)) == 0 {
		goto a9
	}
ba:
	if uint32(ao) <= uint32(ap) {
		goto bb
	}
	d4 = ao
bc:
	d5 = d4
	d6 = o + 24
	d7 = p + 1
bd:
	n = n + 24
	ao = d5
	o = d6
	p = d7
	ap = ap + 1
	goto a4
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(bU)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if ds == 0 {
		goto a0
	}
	R = dr
	bV = ds
	goto aX
aY:
	gT = *(*int32)(unsafe.Add(a, uint32(bW)))
	if gT == l0 {
		am = R
		goto g
	}
	goto aZ
a1:
	dB = 24
	aY = k
	l = H
	I = al
	bY = bX
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == e*dB-dB {
		f = I
		goto b
	}
	aZ = aY + d
	dC = aZ + 24
	dD = *(*int32)(unsafe.Add(a, uint32(aZ+32)))
	if dD == 12 {
		goto bf
	}
	S = dC
	bZ = dD
bg:
	if bZ&65280 == 0 {
		a1 = S
		goto z
	}
	if bZ&255 != 10 {
		an = S
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	g2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if g2 != 1 {
		an = S
		goto i
	}
	b0 = a0 + 8
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if g3 == 7 {
		goto bh
	}
bi:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+17)))
	if g5 == 0 {
		a1 = b0
		goto z
	}
	an = b0
i:
	dG = *(*int32)(unsafe.Add(a, uint32(an)))
	g6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = g6 + 1
	a1 = an
z:
	km = *(*int64)(unsafe.Add(a, uint32(a1)))
	g7 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g7
	*(*int64)(unsafe.Add(a, uint32(l))) = km
	dH = *(*int32)(unsafe.Add(a, uint32(aZ+40)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dH
	g8 = *(*int32)(unsafe.Add(a, uint32(aZ+44)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dI = (dH | g9) << 2
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(dI+ha)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hc+dI))) = I * 24
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(dJ) <= uint32(I))|base.B2i32(uint32(bY) < uint32(dJ)) == 0 {
		goto bj
	}
bk:
	dK = l + 24
	dL = I + 1
bl:
	aY = aY + 24
	l = dK
	I = dL
	bY = bY + 1
	goto be
bf:
	dE = *(*int32)(unsafe.Add(a, uint32(dC)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if dF == 0 {
		dK = l
		dL = I
		goto bl
	}
	S = dE
	bZ = dF
	goto bg
bh:
	g4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if g4 == l0 {
		an = S
		goto i
	}
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	goto bk
a3:
	hf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if c == hf {
		goto bm
	}
	dP = T
bn:
	dQ = 12
	T = dP
	a2 = a2 + dQ
	b1 = b1 - dQ
	goto a2
bm:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if uint32(b2) < uint32(T) {
		goto bo
	}
	dN = T
bp:
	if uint32(b2) < uint32(bX) {
		goto bq
	}
	dO = dN
br:
	dP = dO
	goto bn
bo:
	dN = b2
	goto bp
bq:
	dO = T
	goto br
a5:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if dT == 0 {
		d5 = ao
		d6 = o
		d7 = p
		goto bd
	}
	b3 = dT
	U = dS
	goto a6
a7:
	hi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hi == l0 {
		aq = U
		goto h
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	goto ba
bb:
	b5 = ao
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if hr != 0 {
		goto bt
	}
bu:
	hw = *(*int32)(unsafe.Add(a, _consts[61]))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hy = *(*int32)(unsafe.Add(a, _consts[65]))
	q = hx
	a6 = hy
	b7 = hw * 12
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 != 0 {
		goto bw
	}
	if uint32(q) <= uint32(ap) {
		b5 = q
		goto bs
	}
	d4 = q
	goto bc
bt:
	hs = *(*int32)(unsafe.Add(a, _consts[61]))
	ht = *(*int32)(unsafe.Add(a, _consts[65]))
	a5 = ht
	b6 = hs * 12
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 0 {
		goto bu
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hu != c {
		goto A
	}
	dY = a5 + 4
	hv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if hv != b5 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = p
A:
	dZ = 12
	a5 = a5 + dZ
	b6 = b6 - dZ
	goto bx
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if c == hz {
		goto by
	}
	d2 = q
bz:
	d3 = 12
	q = d2
	a6 = a6 + d3
	b7 = b7 - d3
	goto bv
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if uint32(b8) < uint32(q) {
		goto bA
	}
	d0 = q
bB:
	if uint32(b8) < uint32(b5+1) {
		goto bC
	}
	d1 = d0
bD:
	d2 = d1
	goto bz
bA:
	d0 = b8
	goto bB
bC:
	d1 = q
	goto bD
aF:
	m.StepsLeft = b - 1
	Fn4434(m, l0, c)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto aG
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	hB = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	V = d9
	a7 = hB
	goto aJ
aK:
	if a7&65280 == 0 {
		a9 = V
		goto B
	}
	if a7&255 != 10 {
		as = V
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	hC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hC != 1 {
		as = V
		goto j
	}
	ca = a8 + 8
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	if hD == 7 {
		goto bE
	}
bF:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+17)))
	if hF == 0 {
		a9 = ca
		goto B
	}
	as = ca
j:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	hG = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = hG + 1
	a9 = as
B:
	ko = *(*int64)(unsafe.Add(a, uint32(a9)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(J))) = hH
	*(*int64)(unsafe.Add(a, uint32(J+4))) = ko
	eb = 16
	ec = r + d
	ed = *(*int32)(unsafe.Add(a, uint32(ec+eb)))
	*(*int32)(unsafe.Add(a, uint32(J+eb))) = ed
	ee = 20
	hI = *(*int32)(unsafe.Add(a, uint32(ec+ee)))
	*(*int32)(unsafe.Add(a, uint32(J+ee))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ef = hJ + (ed|hK)<<2
	hL = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = hL
	*(*int32)(unsafe.Add(a, uint32(ef))) = r
	eg = ar + 1
	eh = r + 24
	if e*24 != eh {
		r = eh
		ar = eg
		goto aH
	}
	f = eg
	goto b
bE:
	hE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if hE == l0 {
		as = V
		goto j
	}
	goto bF
aL:
	ei = 24
	s = J
	ba = r
	K = ar
	cc = cb
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba == e*ei-ei {
		f = K
		goto b
	}
	bb = ba + d
	ej = bb + 24
	ek = *(*int32)(unsafe.Add(a, uint32(bb+32)))
	if ek == 12 {
		goto bH
	}
	W = ej
	bc = ek
bI:
	if bc != 0 {
		goto bJ
	}
	eq = s
	er = K
bK:
	s = eq
	ba = ba + 24
	K = er
	cc = cc + 1
	goto bG
bH:
	el = *(*int32)(unsafe.Add(a, uint32(ej)))
	hN = *(*int32)(unsafe.Add(a, uint32(el)+8))
	W = el
	bc = hN
	goto bI
bJ:
	if bc&65280 == 0 {
		be = W
		goto C
	}
	if bc&255 != 10 {
		at = W
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	hO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if hO != 1 {
		at = W
		goto k
	}
	cd = bd + 8
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+16)))
	if hP == 7 {
		goto bL
	}
bM:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+17)))
	if hR == 0 {
		be = cd
		goto C
	}
	at = cd
k:
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	hS = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = hS + 1
	be = at
C:
	kp = *(*int64)(unsafe.Add(a, uint32(be)))
	hT = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hT
	*(*int64)(unsafe.Add(a, uint32(s))) = kp
	en = *(*int32)(unsafe.Add(a, uint32(bb+40)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = en
	hU = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eo = (en | hV) << 2
	hW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(eo+hW)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(hY+eo))) = K * 24
	ep = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(ep) <= uint32(K))|base.B2i32(uint32(cc) < uint32(ep)) == 0 {
		goto bN
	}
bO:
	eq = s + 24
	er = K + 1
	goto bK
bL:
	hQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if hQ == l0 {
		at = W
		goto k
	}
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	goto bO
aN:
	h1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c == h1 {
		goto bP
	}
	ev = X
bQ:
	ew = 12
	X = ev
	bf = bf + ew
	ce = ce - ew
	goto aM
bP:
	cf = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if uint32(cf) < uint32(X) {
		goto bR
	}
	et = X
bS:
	if uint32(cf) < uint32(cb) {
		goto bT
	}
	eu = et
bU:
	ev = eu
	goto bQ
bR:
	et = cf
	goto bS
bT:
	eu = X
	goto bU
aP:
	ey = *(*int32)(unsafe.Add(a, uint32(u)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	bg = h2
	Y = ey
	goto aQ
aR:
	if bg&65280 == 0 {
		bi = Y
		goto D
	}
	if bg&255 != 10 {
		aw = Y
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if h3 != 1 {
		aw = Y
		goto l
	}
	cg = bh + 8
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	if h4 == 7 {
		goto bV
	}
bW:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+17)))
	if h6 == 0 {
		bi = cg
		goto D
	}
	aw = cg
l:
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = h7 + 1
	bi = aw
D:
	kq = *(*int64)(unsafe.Add(a, uint32(bi)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(t))) = kq
	eA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eA
	h9 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eB = (eA | ia) << 2
	ib = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(eB+ib)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(id+eB))) = v * 24
	eC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(eC) <= uint32(v))|base.B2i32(uint32(av) < uint32(eC)) == 0 {
		goto bX
	}
bY:
	if uint32(au) <= uint32(av) {
		goto bZ
	}
	eJ = au
b0:
	eK = t + 24
	eL = eJ
	eM = v + 1
	goto aS
bV:
	h5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if h5 == l0 {
		aw = Y
		goto l
	}
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	goto bY
bZ:
	ch = au
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ie != 0 {
		goto b2
	}
b3:
	ik = *(*int32)(unsafe.Add(a, _consts[61]))
	il = *(*int32)(unsafe.Add(a, uint32(c)+20))
	im = *(*int32)(unsafe.Add(a, _consts[65]))
	w = il
	bk = im
	cj = ik * 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj != 0 {
		goto b5
	}
	if uint32(w) <= uint32(av) {
		ch = w
		goto b1
	}
	eJ = w
	goto b0
b2:
	ig = *(*int32)(unsafe.Add(a, _consts[61]))
	ih = *(*int32)(unsafe.Add(a, _consts[65]))
	bj = ih
	ci = ig * 12
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 0 {
		goto b3
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ii != c {
		goto E
	}
	eD = bj + 4
	ij = *(*int32)(unsafe.Add(a, uint32(eD)))
	if ij != ch {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = v
E:
	eE = 12
	bj = bj + eE
	ci = ci - eE
	goto b6
b5:
	in = *(*int32)(unsafe.Add(a, uint32(bk)))
	if c == in {
		goto b7
	}
	eH = w
b8:
	eI = 12
	w = eH
	bk = bk + eI
	cj = cj - eI
	goto b4
b7:
	ck = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if uint32(ck) < uint32(w) {
		goto b9
	}
	eF = w
ca:
	if uint32(ck) < uint32(ch+1) {
		goto cb
	}
	eG = eF
cc:
	eH = eG
	goto b8
b9:
	eF = ck
	goto ca
cb:
	eG = w
	goto cc
ac:
	if aV != 0 {
		goto cd
	}
ce:
	x = 0
	ax = G
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = x + ak
	cl = x + d
	eN = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	if eN == 12 {
		goto cg
	}
	Z = cl
	cm = eN
ch:
	if cm&65280 == 0 {
		bm = Z
		goto F
	}
	if cm&255 != 10 {
		ay = Z
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	ip = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ip != 1 {
		ay = Z
		goto m
	}
	cn = bl + 8
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	if iq == 7 {
		goto ci
	}
cj:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+17)))
	if is == 0 {
		bm = cn
		goto F
	}
	ay = cn
m:
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	it = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = it + 1
	bm = ay
F:
	kr = *(*int64)(unsafe.Add(a, uint32(bm)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(L))) = iu
	*(*int64)(unsafe.Add(a, uint32(L+4))) = kr
	eR = 16
	eS = L + eR
	eT = x + d
	co = *(*int32)(unsafe.Add(a, uint32(eT+eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = co
	eU = 20
	az = *(*int32)(unsafe.Add(a, uint32(eT+eU)))
	*(*int32)(unsafe.Add(a, uint32(L+eU))) = az
	if az == 0 {
		cp = co
		goto G
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if iv&64 != 0 {
		cp = co
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = iw + 1
	ix = *(*int32)(unsafe.Add(a, uint32(eS)))
	cp = ix
G:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = iy + (iz|cp)<<2
	iA = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = iA
	*(*int32)(unsafe.Add(a, uint32(eV))) = x
	eW = ax + 1
	eX = x + 24
	if e*24 != eX {
		x = eX
		ax = eW
		goto cf
	}
	f = eW
	goto b
cd:
	m.StepsLeft = b - 1
	Fn4434(m, l0, c)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto ce
ck:
	cq = ax + 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if iB == 0 {
		goto cl
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e8
	iP = *(*int32)(unsafe.Add(a, _consts[61]))
	iQ = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = e8
	br = iQ
	cw = iP * 12
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw != 0 {
		goto cn
	}
	y = x + d + 24
	aC = ab
	h = L
	z = ax
	aD = cq
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == aU {
		aP = z
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fd == 12 {
		goto cp
	}
	cy = fd
	ac = y
cq:
	if cy&65280 == 0 {
		bt = ac
		goto H
	}
	if cy&255 != 10 {
		aE = ac
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	iS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iS != 1 {
		aE = ac
		goto n
	}
	cz = bs + 8
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if iT == 7 {
		goto cr
	}
cs:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+17)))
	if iV == 0 {
		bt = cz
		goto H
	}
	aE = cz
n:
	fg = *(*int32)(unsafe.Add(a, uint32(aE)))
	iW = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = iW + 1
	bt = aE
H:
	kt = *(*int64)(unsafe.Add(a, uint32(bt)))
	iX = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = iX
	*(*int64)(unsafe.Add(a, uint32(h))) = kt
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cA
	aF = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	if aF == 0 {
		cB = cA
		goto I
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if iY&64 != 0 {
		cB = cA
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = iZ + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = i0
I:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fh = (i1 | cB) << 2
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(fh+i2)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(i4+fh))) = z * 24
	fi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(fi) <= uint32(z))|base.B2i32(uint32(aD) < uint32(fi)) == 0 {
		goto ct
	}
cu:
	if uint32(aC) <= uint32(aD) {
		goto cv
	}
	fp = aC
cw:
	fq = fp
	fr = h + 24
	fs = z + 1
cx:
	y = y + 24
	aC = fq
	h = fr
	z = fs
	aD = aD + 1
	goto co
cg:
	eO = *(*int32)(unsafe.Add(a, uint32(cl)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if eP == 0 {
		goto ck
	}
	Z = eO
	cm = eP
	goto ch
ci:
	ir = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ir == l0 {
		ay = Z
		goto m
	}
	goto cj
cl:
	eY = 24
	bn = x
	g = L
	N = ax
	cr = cq
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn == e*eY-eY {
		f = N
		goto b
	}
	bo = bn + d
	eZ = bo + 24
	e0 = *(*int32)(unsafe.Add(a, uint32(bo+32)))
	if e0 == 12 {
		goto cz
	}
	aa = eZ
	cs = e0
cA:
	if cs&65280 == 0 {
		bq = aa
		goto J
	}
	if cs&255 != 10 {
		aA = aa
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	iC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if iC != 1 {
		aA = aa
		goto o
	}
	ct = bp + 8
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if iD == 7 {
		goto cB
	}
cC:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+17)))
	if iF == 0 {
		bq = ct
		goto J
	}
	aA = ct
o:
	e3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	iG = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = iG + 1
	bq = aA
J:
	ks = *(*int64)(unsafe.Add(a, uint32(bq)))
	iH = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iH
	*(*int64)(unsafe.Add(a, uint32(g))) = ks
	cu = *(*int32)(unsafe.Add(a, uint32(bo+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cu
	aB = *(*int32)(unsafe.Add(a, uint32(bo+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aB
	if aB == 0 {
		cv = cu
		goto K
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if iI&64 != 0 {
		cv = cu
		goto K
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = iJ + 1
	iK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cv = iK
K:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e4 = (iL | cv) << 2
	iM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(e4+iM)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(iO+e4))) = N * 24
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(e5) <= uint32(N))|base.B2i32(uint32(cr) < uint32(e5)) == 0 {
		goto cD
	}
cE:
	e6 = g + 24
	e7 = N + 1
cF:
	bn = bn + 24
	g = e6
	N = e7
	cr = cr + 1
	goto cy
cz:
	e1 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	if e2 == 0 {
		e6 = g
		e7 = N
		goto cF
	}
	aa = e1
	cs = e2
	goto cA
cB:
	iE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if iE == l0 {
		aA = aa
		goto o
	}
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	goto cE
cn:
	iR = *(*int32)(unsafe.Add(a, uint32(br)))
	if c == iR {
		goto cG
	}
	fb = ab
cH:
	fc = 12
	ab = fb
	br = br + fc
	cw = cw - fc
	goto cm
cG:
	cx = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if uint32(cx) < uint32(ab) {
		goto cI
	}
	e9 = ab
cJ:
	if uint32(cx) < uint32(cq) {
		goto cK
	}
	fa = e9
cL:
	fb = fa
	goto cH
cI:
	e9 = cx
	goto cJ
cK:
	fa = ab
	goto cL
cp:
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	if ff == 0 {
		fq = aC
		fr = h
		fs = z
		goto cx
	}
	cy = ff
	ac = fe
	goto cq
cr:
	iU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if iU == l0 {
		aE = ac
		goto n
	}
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	goto cu
cv:
	cC = aC
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if i5 != 0 {
		goto cN
	}
cO:
	ja = *(*int32)(unsafe.Add(a, _consts[61]))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jc = *(*int32)(unsafe.Add(a, _consts[65]))
	A = jb
	bv = jc
	cE = ja * 12
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE != 0 {
		goto cQ
	}
	if uint32(A) <= uint32(aD) {
		cC = A
		goto cM
	}
	fp = A
	goto cw
cN:
	i6 = *(*int32)(unsafe.Add(a, _consts[61]))
	i7 = *(*int32)(unsafe.Add(a, _consts[65]))
	bu = i7
	cD = i6 * 12
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cD == 0 {
		goto cO
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if i8 != c {
		goto L
	}
	fj = bu + 4
	i9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if i9 != cC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = z
L:
	fk = 12
	bu = bu + fk
	cD = cD - fk
	goto cR
cQ:
	jd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if c == jd {
		goto cS
	}
	fn = A
cT:
	fo = 12
	A = fn
	bv = bv + fo
	cE = cE - fo
	goto cP
cS:
	cF = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if uint32(cF) < uint32(A) {
		goto cU
	}
	fl = A
cV:
	if uint32(cF) < uint32(cC+1) {
		goto cW
	}
	fm = fl
cX:
	fn = fm
	goto cT
cU:
	fl = cF
	goto cV
cW:
	fm = A
	goto cX
ad:
	m.StepsLeft = b - 1
	Fn4434(m, l0, c)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto ae
ag:
	fu = *(*int32)(unsafe.Add(a, uint32(cG)))
	jf = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	ad = fu
	bw = jf
	goto ah
ai:
	if bw&65280 == 0 {
		by = ad
		goto M
	}
	if bw&255 != 10 {
		aH = ad
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	jg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if jg != 1 {
		aH = ad
		goto p
	}
	cH = bx + 8
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	if jh == 7 {
		goto cY
	}
cZ:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+17)))
	if jj == 0 {
		by = cH
		goto M
	}
	aH = cH
p:
	fv = *(*int32)(unsafe.Add(a, uint32(aH)))
	jk = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = jk + 1
	by = aH
M:
	ku = *(*int64)(unsafe.Add(a, uint32(by)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(O))) = jl
	*(*int64)(unsafe.Add(a, uint32(O+4))) = ku
	fw = 16
	fx = O + fw
	fy = B + d
	cI = *(*int32)(unsafe.Add(a, uint32(fy+fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cI
	fz = 20
	aI = *(*int32)(unsafe.Add(a, uint32(fy+fz)))
	*(*int32)(unsafe.Add(a, uint32(O+fz))) = aI
	if aI == 0 {
		cJ = cI
		goto N
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if jm&64 != 0 {
		cJ = cI
		goto N
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = jn + 1
	jo = *(*int32)(unsafe.Add(a, uint32(fx)))
	cJ = jo
N:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = jp + (jq|cJ)<<2
	jr = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(O+12))) = jr
	*(*int32)(unsafe.Add(a, uint32(fA))) = B
	fB = aG + 1
	fC = B + 24
	if e*24 != fC {
		B = fC
		aG = fB
		goto af
	}
	f = fB
	goto b
cY:
	ji = *(*int32)(unsafe.Add(a, uint32(cH)))
	if ji == l0 {
		aH = ad
		goto p
	}
	goto cZ
aj:
	fD = 24
	i = O
	bz = B
	P = aG
	cL = cK
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == e*fD-fD {
		f = P
		goto b
	}
	bA = bz + d
	fE = bA + 24
	fF = *(*int32)(unsafe.Add(a, uint32(bA+32)))
	if fF == 12 {
		goto c1
	}
	ae = fE
	bB = fF
c2:
	if bB != 0 {
		goto c3
	}
	fK = i
	fL = P
c4:
	i = fK
	bz = bz + 24
	P = fL
	cL = cL + 1
	goto c0
c1:
	fG = *(*int32)(unsafe.Add(a, uint32(fE)))
	jt = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	ae = fG
	bB = jt
	goto c2
c3:
	if bB&65280 == 0 {
		bD = ae
		goto O
	}
	if bB&255 != 10 {
		aJ = ae
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	ju = *(*int32)(unsafe.Add(a, uint32(bC)))
	if ju != 1 {
		aJ = ae
		goto q
	}
	cM = bC + 8
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if jv == 7 {
		goto c5
	}
c6:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+17)))
	if jx == 0 {
		bD = cM
		goto O
	}
	aJ = cM
q:
	fH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jy = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = jy + 1
	bD = aJ
O:
	kv = *(*int64)(unsafe.Add(a, uint32(bD)))
	jz = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jz
	*(*int64)(unsafe.Add(a, uint32(i))) = kv
	cN = *(*int32)(unsafe.Add(a, uint32(bA+40)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cN
	aK = *(*int32)(unsafe.Add(a, uint32(bA+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aK
	if aK == 0 {
		cO = cN
		goto P
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if jA&64 != 0 {
		cO = cN
		goto P
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = jB + 1
	jC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cO = jC
P:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fI = (jD | cO) << 2
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(fI+jE)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jG+fI))) = P * 24
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(fJ) <= uint32(P))|base.B2i32(uint32(cL) < uint32(fJ)) == 0 {
		goto c7
	}
c8:
	fK = i + 24
	fL = P + 1
	goto c4
c5:
	jw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if jw == l0 {
		aJ = ae
		goto q
	}
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	goto c8
al:
	jJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if c == jJ {
		goto c9
	}
	fP = af
da:
	fQ = 12
	af = fP
	bE = bE + fQ
	cP = cP - fQ
	goto ak
c9:
	cQ = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if uint32(cQ) < uint32(af) {
		goto db
	}
	fN = af
dc:
	if uint32(cQ) < uint32(cK) {
		goto dd
	}
	fO = fN
de:
	fP = fO
	goto da
db:
	fN = cQ
	goto dc
dd:
	fO = af
	goto de
an:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	jK = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	bF = jK
	ag = fS
	goto ao
ap:
	if bF&65280 == 0 {
		bH = ag
		goto Q
	}
	if bF&255 != 10 {
		aN = ag
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	jL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if jL != 1 {
		aN = ag
		goto r
	}
	cR = bG + 8
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+16)))
	if jM == 7 {
		goto df
	}
dg:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+17)))
	if jO == 0 {
		bH = cR
		goto Q
	}
	aN = cR
r:
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	jP = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = jP + 1
	bH = aN
Q:
	kw = *(*int64)(unsafe.Add(a, uint32(bH)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jQ
	*(*int64)(unsafe.Add(a, uint32(j))) = kw
	cS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cS
	aO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	if aO == 0 {
		cT = cS
		goto R
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if jR&64 != 0 {
		cT = cS
		goto R
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS + 1
	jT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cT = jT
R:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fU = (jU | cT) << 2
	jV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(fU+jV)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(jX+fU))) = D * 24
	fV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(uint32(fV) <= uint32(D))|base.B2i32(uint32(aM) < uint32(fV)) == 0 {
		goto dh
	}
di:
	if uint32(aL) <= uint32(aM) {
		goto dj
	}
	f2 = aL
dk:
	f3 = j + 24
	f4 = f2
	f5 = D + 1
	goto aq
df:
	jN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if jN == l0 {
		aN = ag
		goto r
	}
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	goto di
dj:
	cU = aL
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if jY != 0 {
		goto dm
	}
dn:
	j3 = *(*int32)(unsafe.Add(a, _consts[61]))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j5 = *(*int32)(unsafe.Add(a, _consts[65]))
	E = j4
	bJ = j5
	cW = j3 * 12
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cW != 0 {
		goto dp
	}
	if uint32(E) <= uint32(aM) {
		cU = E
		goto dl
	}
	f2 = E
	goto dk
dm:
	jZ = *(*int32)(unsafe.Add(a, _consts[61]))
	j0 = *(*int32)(unsafe.Add(a, _consts[65]))
	bI = j0
	cV = jZ * 12
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == 0 {
		goto dn
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if j1 != c {
		goto S
	}
	fW = bI + 4
	j2 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if j2 != cU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = D
S:
	fX = 12
	bI = bI + fX
	cV = cV - fX
	goto dq
dp:
	j6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if c == j6 {
		goto dr
	}
	f0 = E
ds:
	f1 = 12
	E = f0
	bJ = bJ + f1
	cW = cW - f1
	goto do
dr:
	cX = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if uint32(cX) < uint32(E) {
		goto dt
	}
	fY = E
du:
	if uint32(cX) < uint32(cU+1) {
		goto dv
	}
	fZ = fY
dw:
	f0 = fZ
	goto ds
dt:
	fY = cX
	goto du
dv:
	fZ = E
	goto dw
aD:
	ka = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ka != c {
		goto T
	}
	f6 = bK + 4
	kb = *(*int32)(unsafe.Add(a, uint32(f6)))
	if kb != j7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = aP
T:
	f7 = 12
	bK = bK + f7
	cY = cY - f7
	goto aC
au:
	ke = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ke == l0 {
		aQ = F
		goto e
	}
	goto v
	goto v
}
func Fn4533(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e4, i0, v, e5, cA, i1, be, i2, e6, i3, i4, e7, ag, ah, i5, e8 int32
	var i6, e9, fa, i7, fb, fc, cB, cC, i8, i9, cD, ja, jb, fd, fe, jc int32
	var ai, jd, ff, fg, je, jf, cE, jg, cF, fh, jh, cG, ji, jj, fi, fj int32
	var jk, jl, jm, jn, jo, cH, fk, jp, jq, fl, jr, js, jt, d, cI, cJ int32
	var cK, ju, jv, jw, bf, jx, fm, cL, jy, jz, fn, cM, bg, fo, fp, aj int32
	var bh, cN, fq, fr, fs, ak, jA, cO, bi, cP, ft, fu, jB, cQ, fv, jC int32
	var fw, fx, jD, al, w, cR, fy, jE, am, i, j, jF, p, bj, jG, jH int32
	var jI, cS, cT, K, L, bk, jJ, fz, an, jK, fA, jL, jM, cU, cV, cW int32
	var cX, ao, ap, jN, fB, jO, jP, jQ, cY, cZ, N, O, bl, jR, fC, aq int32
	var jS, fD, jT, jU, c0, c1, c2, c3, P, jV, c4, c5, jW, fE, c6, bm int32
	var Q, R, jX, ar, jY, fF, jZ, j0, c7, c8, c9, da, bn, bo, bp, fG int32
	var fH, j1, bq, S, j2, j3, db, j4, as, j5, fI, br, at, bs, bt, au int32
	var bu, j6, j7, dc, j8, av, j9, fJ, ka, kb, dd, de, kc, aw, kd, fK int32
	var fL, df, dg, bv, bw, bx, ax, ke, ay, kf, fM, by, az, bz, bA, bB int32
	var bC, kg, aA, kh, fN, ki, kj, dh, di, n, q, dj, fO, fP, fQ, fR int32
	var fS, dk, dl, dm, kk, dn, do, aB, fT, fU, dp, fV, kl, km, kn, dq int32
	var ko, fW, dr, fX, kp, kq, kr, ks, aC, bD, bE, fY, ds, fZ, f0, f1 int32
	var f2, f3, dt, du, f4, dv, bF, f5, f6, aD, bG, dw, f7, f8, f9, aE int32
	var kt, dx, bH, dy, ga, gb, ku, dz, gc, kv, gd, ge, kw, c, kx, bI int32
	var ky, gf, aF, bJ, gg, kz, gh, gi, bK, gj, gk, gl, x, g, y, z int32
	var bL, A, dA, aG, kA, kB, bM, kC, kD, kE, kF, kG, dB, T, kH, kI int32
	var kJ, dC, dD, B, C, bN, kK, gm, aH, kL, gn, kM, kN, dE, dF, bO int32
	var bP, aI, aJ, kO, gp, kP, kQ, kR, dG, dH, D, E, bQ, kS, gq, aK int32
	var kT, gr, kU, kV, dI, dJ, bR, bS, F, kW, dK, dL, kX, dM, kY, bT int32
	var dN, U, V, kZ, aL, k0, gs, k1, k2, dO, dP, dQ, dR, gt, k3, aM int32
	var aN, aO, aP, aQ, gu, gv, k4, W, bU, k5, k6, dS, k7, aR, k8, gw int32
	var aS, bV, bW, bX, aT, bY, k9, la, dT, lb, aU, lc, gx, ld, le, dU int32
	var dV, lf, lg, aV, lh, gy, gz, dW, dX, bZ, b0, b1, b2, aW, b3, li int32
	var aX, lj, gA, aY, b4, b5, b6, b7, b8, lk, aZ, ll, gB, lm, ln, dY int32
	var dZ, X, G, Y, Z, d0, gC, gD, gE, gF, gG, b9, d1, d2, d3, d4 int32
	var lo, gH, gI, lp, a0, gJ, ca, d5, gK, cb, d6, gL, gM, gN, d7, d8 int32
	var h, k, l, aa, d9, gO, gP, lq, lr, ea, ls, eb, gQ, lt, ec, lu int32
	var lv, gR, gS, lw, lx, ly, lz, lA, ed, gT, lB, lC, gU, lD, lE, lF int32
	var ab, ee, lG, lH, lI, lJ, lK, ef, eg, a1, a2, gV, lL, lM, lN, lO int32
	var eh, ei, gW, gX, ej, ek, lP, lQ, r, lR, gY, gZ, cc, el, ac, ad int32
	var lS, lT, lU, lV, em, en, g0, g1, g2, g3, g4, lW, lX, eo, lY, ep int32
	var g5, lZ, eq, l0, l1, g6, g7, l2, l3, l4, l5, l6, er, g8, l7, l8 int32
	var g9, l9, ma, mb, a3, a4, a5, ha, hb, mc, ae, cd, md, me, es, mf int32
	var mg, hc, hd, ce, cf, a6, he, et, mh, mi, eu, hf, mj, mk, ml, mm int32
	var ev, ew, hg, hh, ex, ey, a7, cg, mn, mo, ch, ez, ci, cj, eA, eB int32
	var mp, mq, mr, ms, eC, eD, H, s, I, eE, hi, hj, hk, hl, hm, eF int32
	var eG, eH, eI, mt, ck, mu, hn, mv, eJ, eK, mw, ho, hp, hq, o, hr int32
	var mx, my, mz, mA, mB, mC, t, mD, a8, mE, mF, mG, mH, mI, mJ, u int32
	var mK, hs, ht, mL, mM, mN, af, mO, mP, mQ, mR, hu, hv, mS, hw, mT int32
	var mU, mV, mW, mX, mY, hx, cl, hy, mZ, hz, m0, m1, cm, m2, hA, m3 int32
	var hB, m4, m5, m6, cn, m7, hC, hD, eL, a9, hE, m8, m9, na, nb, nc int32
	var hF, nd, ne, f, hG, hH, eM, nf, ng, co, nh, hI, eN, eO, hJ, hK int32
	var hL, e, hM, ni, nj, hN, nk, nl, nm, hO, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, hP, nw, nx, hQ, hR, cp, eP, eQ, hS, ny, nz, hT, hU int32
	var nA, nB, nC, nD, eR, nE, cq, nF, hV, nG, nH, nI, nJ, eS, hW, hX int32
	var eT, hY, hZ, eU, cr, h0, h1, ba, cs, eV, h2, h3, h4, bb, nK, eW int32
	var ct, eX, h5, h6, nL, eY, h7, nM, h8, J, h9, nN, nO, ia, bc, bd int32
	var nP, ib, nQ, ic, id, nR, ie, ig, eZ, e0, nS, nT, e1, nU, nV, ih int32
	var ii, nW, cu, ij, nX, ik, nY, il, im, nZ, n0, in, e2, n1, cv, n2 int32
	var io, n3, cw, n4, ip, iq int32
	var ir, is, it, iu, n5, n6, n7, cx, iv, iw, ix, iy, n8, cy, iz, iA int64
	var iB, iC, n9, oa, ob, cz, iD, iE, iF, iG, oc, od, oe, of, iH, iI int64
	var iJ, iK, og, iL, iM, iN, iO, iP, oh, oi, oj, iQ, iR, iS, iT, ok int64
	var ol, om, on, e3, iU, iV, iW, iX, iY, oo, op, oq, or, iZ, os, ot int64
	var ou int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ji, jk, jn, jp, jr, jy, lu, lw, lz, lB, lD, l0, l2, l5, l7, l9
	_, _, _, _, _, _, _, _, _ = mQ, m3, nu, ny, nA, nG, nI, n3, n4
	e4 = 0
	ir = 0
	i0 = m.G0
	v = i0 - 4128
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ir
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ir
	e5 = 8
	cA = v + e5
	i1 = m.G0
	be = i1 - 16
	m.G0 = be
	i2 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	e6 = Fn6234(m, i2, 1, be+e5)
	a = m.M
	b = m.StepsLeft
	if e6 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 0
	is = *(*int64)(unsafe.Add(a, uint32(be)+8))
	it = 1000000000
	iu = base.I64_div_u_s(is, it)
	*(*int64)(unsafe.Add(a, uint32(cA))) = iu
	n5 = is - iu*it
	*(*uint32)(unsafe.Add(a, uint32(cA)+8)) = uint32(n5)
ae:
	m.G0 = be + 16
	n6 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	n7 = int64(*(*int32)(unsafe.Add(a, uint32(v)+16)))
	i3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if i3 == 0 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if i4&1 != 0 {
		goto k
	}
	e7 = 11295648
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah == 0 {
		goto c
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if i5 == 1 {
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+24)))
	if i6 == 149 {
		goto ag
	}
	fa = e8
ah:
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	fb = base.I32_div_s(fa-i7, int32(28))
	fc = 0
	cB = fc
	cC = fc
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if uint32(i8) <= uint32(cB) {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)+96))
	cD = i9 + cC
	ja = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if uint32(fb) < uint32(ja) {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	if uint32(jb) <= uint32(fb) {
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fd&6 != 0 {
		goto d
	}
	fe = ag + fd&-8
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+9)))
	if jc&2 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fe)))
	jd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if uint32(jd) < 1024 {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ff & 1023
	fg = int32(uint32(ff)>>10) & 1048575
	je = *(*int32)(unsafe.Add(a, _consts[69]))
	if 524288 <= uint32(je) {
		goto aj
	}
	jn = 11294792
	jo = *(*int32)(unsafe.Add(a, _consts[70]))
	cH = 2
	fk = jo + fg<<(uint(cH)%32)
	jp = 11294800
	jq = *(*int32)(unsafe.Add(a, _consts[71]))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = jq<<(uint(cH)%32) | fl
	jr = 11294816
	js = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = js - fl
	jt = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (fk - jt) >> (uint(cH) % 32)
d:
	cB = cB + 1
	cC = cC + 12
	goto ai
ad:
	*(*int32)(unsafe.Add(a, _consts[72])) = e6
	goto ae
k:
	d = v
	cI = e4
	cJ = 1
	cK = e4
	cx = n6*-1000000000 - n7
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = *(*int32)(unsafe.Add(a, _consts[67]))
	if ju != 0 {
		goto al
	}
	eS = d
	hW = cI
	hX = cJ
	eT = cK
	e3 = cx
am:
	hY = 1
	hZ = *(*int32)(unsafe.Add(a, _consts[69]))
	eU = *(*int32)(unsafe.Add(a, _consts[67]))
	if hZ != eU+hY {
		goto an
	}
ao:
	if hW&hX&1 != 0 {
		d = eS
		cI = hY
		cJ = 0
		cK = eT
		cx = e3
		goto ak
	}
	J = eS
	h9 = eT
	iU = e3
ap:
	m.StepsLeft = b - 1
	Fn4538(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(nO)
	ia = 11295648
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ia)))
	if bc != 0 {
		goto ar
	}
	n0 = 0
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(n0)
	iV = 0
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = iV
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = iV
	in = 8
	e2 = J + in
	n1 = m.G0
	cv = n1 - 16
	m.G0 = cv
	n2 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	io = Fn6234(m, n2, 1, cv+in)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = 0
	iW = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	iX = 1000000000
	iY = base.I64_div_u_s(iW, iX)
	*(*int64)(unsafe.Add(a, uint32(e2))) = iY
	oo = iW - iY*iX
	*(*uint32)(unsafe.Add(a, uint32(e2)+8)) = uint32(oo)
at:
	m.G0 = cv + 16
	n3 = 11294840
	op = *(*int64)(unsafe.Add(a, _consts[73]))
	oq = int64(*(*int32)(unsafe.Add(a, uint32(J)+16)))
	or = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, _consts[73])) = op + (oq + (or*1000000000 + iU))
	ip = J
	iq = h9
au:
	m.G0 = ip + 4128
	m.StepsLeft = b
	return iq
c:
	e7 = ag + 32
	goto af
ag:
	e9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if e9 == 0 {
		goto c
	}
	fa = e9
	goto ah
aj:
	jf = *(*int32)(unsafe.Add(a, _consts[70]))
	cE = jf + fg<<2
	jg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if jg&-4 != ai {
		goto av
	}
	cG = cE
aw:
	ji = 11294800
	jj = *(*int32)(unsafe.Add(a, _consts[71]))
	fi = 2
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jj<<(uint(fi)%32) | fj
	jk = 11294816
	jl = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = jl - fj
	jm = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (cG - jm) >> (uint(fi) % 32)
	goto d
av:
	cF = cE
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = cF + 2097152
	jh = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[74])))
	if ai != jh&-4 {
		cF = fh
		goto ax
	}
	cG = fh
	goto aw
A:
	n4 = 11294840
	os = *(*int64)(unsafe.Add(a, _consts[73]))
	ot = int64(*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[75]))))
	ou = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, _consts[73])) = os + (ot + (ou*1000000000 + iZ))
	ip = cw
	iq = 0
	goto au
al:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if jv == 1 {
		goto ay
	}
	cL = 1
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(cL)
	jy = 11294820
	jz = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = jz + cL
	fn = *(*int32)(unsafe.Add(a, _consts[69]))
	cM = *(*int32)(unsafe.Add(a, _consts[67]))
	if fn != cM+cL {
		goto az
	}
aA:
	fx = *(*int32)(unsafe.Add(a, _consts[70]))
	jD = *(*int32)(unsafe.Add(a, _consts[69]))
	al = fx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = al + 4
	if fx+jD<<2 != w {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, _consts[69]))
	dl = 4
	dm = dk - 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm == 0 {
		goto aD
	}
	ko = *(*int32)(unsafe.Add(a, _consts[70]))
	fW = ko + dl
	dr = *(*int32)(unsafe.Add(a, uint32(fW)))
	if dr&3 != 0 {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if -1073741825 < fX {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = fX&1073741823 | 1073741824
	kp = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.StepsLeft = b - 1
	Fn4536(m, kp, d+8)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
B:
	dl = dl + 4
	dm = dm - 1
	goto aC
ay:
	iv = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = iv
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = iv
	jw = m.G0
	bf = jw - 16
	m.G0 = bf
	jx = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	fm = Fn6234(m, jx, 1, bf+8)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = 0
	iw = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	ix = 1000000000
	iy = base.I64_div_u_s(iw, ix)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = iy
	n8 = iw - iy*ix
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = uint32(n8)
aF:
	m.G0 = bf + 16
	cw = d
	iZ = cx
	goto A
aE:
	*(*int32)(unsafe.Add(a, _consts[72])) = fm
	goto aF
az:
	if cM != 0 {
		goto aG
	}
	fw = 1
aH:
	*(*int32)(unsafe.Add(a, _consts[69])) = fw
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto aA
aG:
	bg = *(*int32)(unsafe.Add(a, _consts[70]))
	fo = 2
	fp = 4
	aj = bg + fp
	bh = bg + fn<<(uint(fo)%32) - fp
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aj) < uint32(bh) {
		goto aI
	}
aJ:
	jC = *(*int32)(unsafe.Add(a, _consts[67]))
	fw = jC + 1
	goto aH
aI:
	cN = aj - 4
	fq = aj + (-4 - bg)
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = 4
	fs = fq + fr
	ak = cN + fr
	jA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jA&3 != 1 {
		cN = ak
		fq = fs
		goto aK
	}
	cO = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = cO - 4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP&3 == 1 {
		cO = bi
		goto aL
	}
	ft = bi + 4
	if uint32(ft) <= uint32(ak) {
		aj = ak
		bh = ft
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cP
	fu = cP & -4
	jB = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	cQ = fs >> 2
	if 524288 <= uint32(cQ) {
		goto aM
	}
	fv = cQ
aN:
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = jB&-1073740801 + fv<<10
	if uint32(bg+cM<<(uint(fo)%32)) < uint32(bi) {
		aj = cN + 8
		bh = bi
		goto C
	}
	goto aJ
aM:
	fv = cQ&524287 | 524288
	goto aN
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if cR&3 != 0 {
		al = w
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if uint32(fy) < 3221225472 {
		al = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = fy & -1073741825
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	am = jE
	i = d + 8
	j = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = am
	bj = jF
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bj&15 - 7 {
	case 0:
		bn = p
		bo = i
		bp = j
		goto D
	case 1:
		goto aP
	default:
		n = i
		q = j
	case 3:
		goto aQ
	}
b:
	if q == 0 {
		goto aR
	}
	fO = q - 1
	fP = n
	fQ = fO
	fR = n + fO<<2 + 8
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if fS != 0 {
		am = fS
		i = fP
		j = fQ
		goto l
	}
	al = w
	goto j
aT:
	bx = df
	ax = dg
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == 0 {
		n = bv
		q = bw
		goto b
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(ax+9))))
	if ke&2 != 0 {
		goto aV
	}
aW:
	bx = bx - 1
	ax = ax + 16
	goto aU
m:
	goto aT
aQ:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if kc&2 == 0 {
		n = i
		q = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = kd - 1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if fK < -1073741824 {
		n = i
		q = j
		goto b
	}
	fL = fK&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fL
	p = aw
	bj = fL
	goto aO
D:
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if j1&4 != 0 {
		df = fH
		dg = fG
		bv = bo
		bw = bp
		goto m
	}
	bq = fH
	S = fG
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		n = bo
		q = bp
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if j2 == 12 {
		goto aY
	}
	db = S
aZ:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(db)+9)))
	if j4&2 == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(db)))
	j5 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j5 - 1
	fI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if fI < -1073741824 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = fI&1073741823 | -2147483648
	br = bq
	at = S
	bs = bo
	bt = bp
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = at + 24
	bu = br - 1
	if bu == 0 {
		am = as
		i = bs
		j = bt
		goto l
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+32))))
	if j6 == 12 {
		goto a0
	}
	dc = au
a1:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+9)))
	if j8&2 == 0 {
		br = bu
		at = au
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	j9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j9 - 1
	fJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if fJ <= -1073741825 {
		br = bu
		at = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fJ&1073741823 | -2147483648
	if bt == 1022 {
		goto a2
	}
	dd = bs
	de = bt
a3:
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2)+8)) = av
	br = bu
	at = au
	bs = dd
	bt = de + 1
	goto n
aP:
	if bj&512 != 0 {
		n = i
		q = j
		goto b
	}
	if bj&128 == 0 {
		ao = i
		ap = j
		goto F
	}
	m.StepsLeft = b - 1
	Fn4503(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	cS = jH
	cT = jI
	K = i
	L = j
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT == 0 {
		ao = K
		ap = L
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cS)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+9)))
	if jJ&2 == 0 {
		cW = K
		cX = L
		goto G
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = fz | 65536
	an = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fz&131072 == 0 {
		goto a5
	}
a6:
	fA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if fA < -1073741824 {
		cW = K
		cX = L
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fA&1073741823 | -2147483648
	if L == 1022 {
		goto a7
	}
	cU = K
	cV = L
a8:
	*(*int32)(unsafe.Add(a, uint32(cU+cV<<2)+8)) = an
	cW = cU
	cX = cV + 1
G:
	cS = cS + 32
	cT = cT - 2
	K = cW
	L = cX
	goto a4
F:
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(jN)+88))
	if fB == 2780 {
		goto a9
	}
	m.StepsLeft = b - 1
	P = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	if P == 0 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	jW = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jW - 1
	fE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if fE < -1073741824 {
		df = c5
		dg = c4
		bv = ao
		bw = ap
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fE&1073741823 | -2147483648
	c6 = c5
	bm = c4
	Q = ao
	R = ap
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 == 0 {
		bn = P
		bo = Q
		bp = R
		goto D
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(bm+9))))
	if jX&2 == 0 {
		c9 = Q
		da = R
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bm)))
	jY = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY - 1
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if fF < -1073741824 {
		c9 = Q
		da = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fF&1073741823 | -2147483648
	if R == 1022 {
		goto bb
	}
	c7 = Q
	c8 = R
bc:
	*(*int32)(unsafe.Add(a, uint32(c7+c8<<2)+8)) = ar
	c9 = c7
	da = c8 + 1
H:
	c6 = c6 - 1
	bm = bm + 16
	Q = c9
	R = da
	goto ba
a:
	m.StepsLeft = b
	return 0
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = jK - 1
	goto a6
a7:
	m.StepsLeft = b - 1
	jL = Fn4535(m, K)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	cU = jL
	cV = 0
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn4502(m, p, d+4104, d+4124)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	cY = jQ
	cZ = jP
	N = ao
	O = ap
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY == 0 {
		n = N
		q = O
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+9)))
	if jR&2 == 0 {
		c2 = N
		c3 = O
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = fC | 131072
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fC&65536 == 0 {
		goto be
	}
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if fD < -1073741824 {
		c2 = N
		c3 = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD&1073741823 | -2147483648
	if O == 1022 {
		goto bg
	}
	c0 = N
	c1 = O
bh:
	*(*int32)(unsafe.Add(a, uint32(c0+c1<<2)+8)) = aq
	c2 = c0
	c3 = c1 + 1
I:
	cY = cY - 1
	cZ = cZ + 16
	N = c2
	O = c3
	goto bd
be:
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS - 1
	goto bf
bg:
	m.StepsLeft = b - 1
	jT = Fn4535(m, N)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	c0 = jT
	c1 = 0
	goto bh
bb:
	m.StepsLeft = b - 1
	jZ = Fn4535(m, Q)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	c7 = jZ
	c8 = 0
	goto bc
aY:
	j3 = *(*int32)(unsafe.Add(a, uint32(S)))
	db = j3
	goto aZ
E:
	bq = bq - 1
	S = S + 24
	goto aX
a0:
	j7 = *(*int32)(unsafe.Add(a, uint32(au)))
	dc = j7
	goto a1
a2:
	m.StepsLeft = b - 1
	ka = Fn4535(m, bs)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	dd = ka
	de = 0
	goto a3
bi:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fM&1073741823 | -2147483648
	by = bx
	az = ax
	bz = bv
	bA = bw
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = az + 16
	bC = by - 1
	if bC == 0 {
		am = ay
		i = bz
		j = bA
		goto l
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(az+25))))
	if kg&2 == 0 {
		by = bC
		az = bB
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bB)))
	kh = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = kh - 1
	fN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if fN <= -1073741825 {
		by = bC
		az = bB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fN&1073741823 | -2147483648
	if bA == 1022 {
		goto bj
	}
	dh = bz
	di = bA
bk:
	*(*int32)(unsafe.Add(a, uint32(dh+di<<2)+8)) = aA
	by = bC
	az = bB
	bz = dh
	bA = di + 1
	goto o
aV:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = kf - 1
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if -1073741824 <= fM {
		goto bi
	}
	goto aW
bj:
	m.StepsLeft = b - 1
	ki = Fn4535(m, bz)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	dh = ki
	di = 0
	goto bk
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if dj == 0 {
		al = w
		goto j
	}
	fP = dj
	fQ = 1021
	fR = dj + 4092
	goto aS
bl:
	kr = *(*int32)(unsafe.Add(a, _consts[67]))
	ks = *(*int32)(unsafe.Add(a, _consts[71]))
	aC = 4
	bD = ks
	bE = kr
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC != aB<<2 {
		goto bn
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[69]))
	dv = *(*int32)(unsafe.Add(a, _consts[67]))
	if f4 != dv+1 {
		goto bo
	}
bp:
	ge = 0
	kw = *(*int32)(unsafe.Add(a, _consts[69]))
	c = d
	kx = kw
	bI = 1
	ky = cI
	gf = cJ
	aF = ge
	bJ = ge
	gg = cK
	cy = cx
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kx != bI {
		goto br
	}
	lp = *(*int32)(unsafe.Add(a, _consts[67]))
	if lp != 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn4539(m, c+8)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = 0
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(ne)
	J = c
	h9 = gg
	iU = cy
	goto ap
aD:
	kk = *(*int32)(unsafe.Add(a, _consts[69]))
	dn = dk
	do = dk << 2
	aB = kk
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, _consts[70]))
	if dn == aB {
		goto bl
	}
	fU = do + fT
	dp = *(*int32)(unsafe.Add(a, uint32(fU)))
	if dp&3 != 0 {
		dq = aB
		goto J
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if -1073741825 < fV {
		dq = aB
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = fV&1073741823 | 1073741824
	kl = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.StepsLeft = b - 1
	Fn4536(m, kl, d+8)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, _consts[69]))
	dq = kn
J:
	dn = dn + 1
	do = do + 4
	aB = dq
	goto bt
bn:
	fY = aC + fT
	ds = *(*int32)(unsafe.Add(a, uint32(fY)))
	if ds&3 != 0 {
		dt = bD
		du = bE
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	if 1073741823 < uint32(fZ) {
		dt = bD
		du = bE
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = fZ & 1023
	f0 = 2
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(fY))) = bD<<(uint(f0)%32) | f1
	f2 = bE - f1
	*(*int32)(unsafe.Add(a, _consts[67])) = f2
	f3 = aC >> (uint(f0) % 32)
	*(*int32)(unsafe.Add(a, _consts[71])) = f3
	dt = f3
	du = f2
K:
	aC = aC + 4
	bD = dt
	bE = du
	goto bm
bo:
	if dv != 0 {
		goto bu
	}
	gd = 1
bv:
	*(*int32)(unsafe.Add(a, _consts[69])) = gd
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto bp
bu:
	bF = *(*int32)(unsafe.Add(a, _consts[70]))
	f5 = 2
	f6 = 4
	aD = bF + f6
	bG = bF + f4<<(uint(f5)%32) - f6
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(bG) {
		goto bw
	}
bx:
	kv = *(*int32)(unsafe.Add(a, _consts[67]))
	gd = kv + 1
	goto bv
bw:
	dw = aD - 4
	f7 = aD + (-4 - bF)
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 4
	f9 = f7 + f8
	aE = dw + f8
	kt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if kt&3 != 1 {
		dw = aE
		f7 = f9
		goto by
	}
	dx = bG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = dx - 4
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy&3 == 1 {
		dx = bH
		goto bz
	}
	ga = bH + 4
	if uint32(ga) <= uint32(aE) {
		aD = aE
		bG = ga
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	gb = dy & -4
	ku = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	dz = f9 >> 2
	if 524288 <= uint32(dz) {
		goto bA
	}
	gc = dz
bB:
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = ku&-1073740801 + gc<<10
	if uint32(bF+dv<<(uint(f5)%32)) < uint32(bH) {
		aD = dw + 8
		bG = bH
		goto L
	}
	goto bx
bA:
	gc = dz&524287 | 524288
	goto bB
br:
	kz = *(*int32)(unsafe.Add(a, _consts[70]))
	gh = 2
	gi = kz + bI<<(uint(gh)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bK | gh
	gj = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if gj&-1073741824 == 1073741824 {
		goto bC
	}
	gH = aF
	gI = bJ
bD:
	bI = bI + 1
	aF = gH
	bJ = gI
	goto bq
bC:
	gk = gj & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gk
	gl = 0
	x = gk
	g = bK
	y = gl
	z = c + 8
	bL = gl
	A = bJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = x & 15
	switch dA - 7 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
	lf = base.B2i32(dA != 10)
	if dA != 10 {
		goto p
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if lg&2 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = lh + 1
	gy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if gy&-1073741824 != 1073741824 {
		goto p
	}
	gz = gy & 1073741823
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = gz
	x = gz
	g = aV
	goto M
bG:
	gH = Y + aF
	gI = Z
	goto bD
N:
	goto bG
q:
	lo = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	x = lo
	g = b9
	y = d1
	z = d2
	bL = d3
	A = d4
	goto M
e:
	if X == 0 {
		goto bH
	}
	gC = X - 1
	gD = gC
	gE = G
	gF = G + gC<<2 + 8
bI:
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if gG == 0 {
		goto N
	}
	b9 = gG
	d1 = gD
	d2 = gE
	d3 = Y
	d4 = Z
	goto q
r:
	aW = dW
	b3 = dX
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 == 0 {
		X = bZ
		G = b0
		Y = b1
		Z = b2
		goto e
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aW+9))))
	if li&2 != 0 {
		goto bK
	}
bL:
	aW = aW + 16
	b3 = b3 - 1
	goto bJ
s:
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if k4&4 != 0 {
		dW = gu
		dX = gv
		bZ = aN
		b0 = aO
		b1 = aP
		b2 = aQ
		goto r
	}
	W = gu
	bU = gv
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU == 0 {
		X = aN
		G = aO
		Y = aP
		Z = aQ
		goto e
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if k5 == 12 {
		goto bN
	}
	dS = W
bO:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+9)))
	if k7&2 == 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dS)))
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k8 + 1
	gw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if gw&-1073741824 != 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gw & 1073741823
	aS = W
	bV = bU
	bW = aN
	bX = aO
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aS + 24
	bY = bV - 1
	if bY == 0 {
		b9 = aR
		d1 = bW
		d2 = bX
		d3 = aP
		d4 = aQ
		goto q
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+32))))
	if k9 == 12 {
		goto bP
	}
	dT = aT
bQ:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+9)))
	if lb&2 == 0 {
		aS = aT
		bV = bY
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(dT)))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lc + 1
	gx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gx&-1073741824 != 1073741824 {
		aS = aT
		bV = bY
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gx & 1073741823
	if bW == 1022 {
		goto bR
	}
	dU = bW
	dV = bX
bS:
	*(*int32)(unsafe.Add(a, uint32(dV+dU<<2)+8)) = aU
	aS = aT
	bV = bY
	bW = dU + 1
	bX = dV
	goto t
bE:
	gt = bL + 1
	if 1023 < uint32(x) {
		aM = g
		aN = y
		aO = z
		aP = gt
		aQ = A
		goto s
	}
	m.StepsLeft = b - 1
	Fn4537(m, g)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	aM = g
	aN = y
	aO = z
	aP = gt
	aQ = A
	goto s
bF:
	aG = bL + 1
	if x&512 != 0 {
		X = y
		G = z
		Y = aG
		Z = A
		goto e
	}
	if uint32(x) <= 1023 {
		goto bT
	}
	bM = x
bU:
	if bM&256 != 0 {
		dB = bM
		T = A
		goto P
	}
	kC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	if kD == 2718 {
		goto bV
	}
bW:
	kG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dB = kG
	T = 1
P:
	if dB&128 == 0 {
		aI = y
		aJ = z
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4504(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	dC = kJ
	dD = kI
	B = y
	C = z
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 0 {
		aI = B
		aJ = C
		goto Q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(dD)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	if kK&2 == 0 {
		bO = B
		bP = C
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if gm&65536 == 0 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = gm & -196609
	aH = *(*int32)(unsafe.Add(a, uint32(bN)))
	kL = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL + 1
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn&-1073741824 != 1073741824 {
		bO = B
		bP = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gn & 1073741823
	if B == 1022 {
		goto bY
	}
	dE = B
	dF = C
bZ:
	*(*int32)(unsafe.Add(a, uint32(dF+dE<<2)+8)) = aH
	bO = dE + 1
	bP = dF
u:
	dC = dC - 1
	dD = dD + 16
	B = bO
	C = bP
	goto bX
bT:
	m.StepsLeft = b - 1
	Fn4537(m, g)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bM = kB
	goto bU
bV:
	kE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+192))
	if kF == 0 {
		dB = bM
		T = A
		goto P
	}
	goto bW
Q:
	kO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(kO)+88))
	if gp == 2780 {
		goto b0
	}
	m.StepsLeft = b - 1
	F = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if F == 0 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kX + 1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dM&-1073741824 != 1073741824 {
		dW = dK
		dX = dL
		bZ = aI
		b0 = aJ
		b1 = aG
		b2 = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dM & 1073741823
	if dM&1073740800 == 0 {
		goto b1
	}
b2:
	bT = dK
	dN = dL
	U = aI
	V = aJ
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN == 0 {
		aM = F
		aN = U
		aO = V
		aP = aG
		aQ = T
		goto s
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bT+9))))
	if kZ&2 == 0 {
		dQ = U
		dR = V
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bT)))
	k0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = k0 + 1
	gs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if gs&-1073741824 != 1073741824 {
		dQ = U
		dR = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gs & 1073741823
	if U == 1022 {
		goto b4
	}
	dO = U
	dP = V
b5:
	*(*int32)(unsafe.Add(a, uint32(dP+dO<<2)+8)) = aL
	dQ = dO + 1
	dR = dP
R:
	bT = bT + 16
	dN = dN - 1
	U = dQ
	V = dR
	goto b3
bY:
	m.StepsLeft = b - 1
	kM = Fn4535(m, C)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dE = 0
	dF = kM
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4502(m, g, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	dG = kR
	dH = kQ
	D = aI
	E = aJ
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG == 0 {
		X = D
		G = E
		Y = aG
		Z = T
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+9)))
	if kS&2 == 0 {
		bR = D
		bS = E
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if gq&131072 == 0 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = gq & -196609
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kT = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = kT + 1
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if gr&-1073741824 != 1073741824 {
		bR = D
		bS = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gr & 1073741823
	if D == 1022 {
		goto b7
	}
	dI = D
	dJ = E
b8:
	*(*int32)(unsafe.Add(a, uint32(dJ+dI<<2)+8)) = aK
	bR = dI + 1
	bS = dJ
v:
	dG = dG - 1
	dH = dH + 16
	D = bR
	E = bS
	goto b6
b7:
	m.StepsLeft = b - 1
	kU = Fn4535(m, E)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dI = 0
	dJ = kU
	goto b8
b1:
	m.StepsLeft = b - 1
	Fn4537(m, F)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b2
b4:
	m.StepsLeft = b - 1
	k1 = Fn4535(m, V)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	dO = 0
	dP = k1
	goto b5
bN:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	dS = k6
	goto bO
O:
	W = W + 24
	bU = bU - 1
	goto bM
bP:
	la = *(*int32)(unsafe.Add(a, uint32(aT)))
	dT = la
	goto bQ
bR:
	m.StepsLeft = b - 1
	ld = Fn4535(m, bX)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	dU = 0
	dV = ld
	goto bS
p:
	X = y
	G = z
	Y = lf + bL
	Z = A
	goto e
b9:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = gA & 1073741823
	aY = aW
	b4 = b3
	b5 = bZ
	b6 = b0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = aY + 16
	b8 = b4 - 1
	if b8 == 0 {
		b9 = aX
		d1 = b5
		d2 = b6
		d3 = b1
		d4 = b2
		goto q
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aY+25))))
	if lk&2 == 0 {
		aY = b7
		b4 = b8
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	ll = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ll + 1
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if gB&-1073741824 != 1073741824 {
		aY = b7
		b4 = b8
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gB & 1073741823
	if b5 == 1022 {
		goto ca
	}
	dY = b5
	dZ = b6
cb:
	*(*int32)(unsafe.Add(a, uint32(dZ+dY<<2)+8)) = aZ
	aY = b7
	b4 = b8
	b5 = dY + 1
	b6 = dZ
	goto w
bK:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	lj = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj + 1
	gA = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if gA&-1073741824 == 1073741824 {
		goto b9
	}
	goto bL
ca:
	m.StepsLeft = b - 1
	lm = Fn4535(m, b6)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	dY = 0
	dZ = lm
	goto cb
bH:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d0 == 0 {
		goto N
	}
	gD = 1021
	gE = d0
	gF = d0 + 4092
	goto bI
S:
	m.StepsLeft = b - 1
	Fn4539(m, f+8)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = iM
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = iM
	ng = m.G0
	co = ng - 16
	m.G0 = co
	nh = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	hI = Fn6234(m, nh, 1, co+8)
	a = m.M
	b = m.StepsLeft
	if hI != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = 0
	iN = *(*int64)(unsafe.Add(a, uint32(co)+8))
	iO = 1000000000
	iP = base.I64_div_u_s(iN, iO)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = iP
	oh = iN - iP*iO
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = uint32(oh)
cd:
	m.G0 = co + 16
	oi = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))))
	oj = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	eN = 4
	eO = a0 - 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[70]))
	if eO == 0 {
		goto cf
	}
	hK = hJ + eN
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hL&3 != 2 {
		goto x
	}
	e = hL & -4
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch hM&15 - 7 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
x:
	eN = eN + 4
	eO = eO - 1
	goto ce
bs:
	a0 = *(*int32)(unsafe.Add(a, _consts[69]))
	if bJ == 0 {
		f = c
		hG = ky
		hH = gf
		eM = aF
		iL = cy
		goto S
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[70]))
	ca = gJ + 4
	d5 = 1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == a0 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if eL&3 != 2 {
		goto T
	}
	a9 = eL & -4
	hE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if hE&271 != 8 {
		goto T
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	if m9 == 2718 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(ca))) = eL | 3
	nc = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hF = nc | -1073741824
cm:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = hF
T:
	ca = ca + 4
	d5 = d5 + 1
	goto ci
cj:
	gK = gJ
	cb = aF
	d6 = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 != d6 {
		goto co
	}
	iz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = iz
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iz
	mt = m.G0
	ck = mt - 16
	m.G0 = ck
	mu = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	hn = Fn6234(m, mu, 1, ck+8)
	a = m.M
	b = m.StepsLeft
	if hn != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
	iA = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	iB = 1000000000
	iC = base.I64_div_u_s(iA, iB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iC
	n9 = iA - iC*iB
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint32(n9)
cq:
	m.G0 = ck + 16
	oa = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	ob = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	mv = *(*int32)(unsafe.Add(a, _consts[80]))
	if mv == 0 {
		goto cr
	}
	mC = m.G0
	t = mC - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	mD = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[82])) = mD
	a8 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	mE = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn4540(m, t+12)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a8 == 0 {
		goto cs
	}
	mJ = m.G0
	u = mJ - 32
	m.G0 = u
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+184))
	hs = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(mK)+32)) = hs
	ht = *(*int32)(unsafe.Add(a, _consts[80]))
	if ht != 0 {
		goto ct
	}
cu:
	mL = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(a8)+104)) = mL
	*(*int32)(unsafe.Add(a, _consts[80])) = a8
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cz
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+108))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	m.StepsLeft = b - 1
	Fn269(m, u)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gK = gL
	cb = hD
	d6 = d6 + 1
	goto cn
co:
	gL = gK + 4
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = 3
	if gM&gN != gN {
		hD = cb
		goto U
	}
	d7 = 0
	d8 = d7
	h = gM & -4
	k = d7
	l = c + 8
	aa = d7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8&1 != 0 {
		goto cv
	}
cw:
	ab = aa + 1
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch ee&15 - 7 {
	case 0:
		a3 = h
		a4 = k
		a5 = l
		goto y
	case 1:
		goto cx
	default:
		H = k
		s = l
		I = ab
	}
f:
	if H == 0 {
		goto cy
	}
	hi = H - 1
	hj = hi
	hk = s
	hl = s + hi<<2 + 8
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if hm != 0 {
		d8 = 1
		h = hm
		k = hj
		l = hk
		aa = I
		goto V
	}
cA:
	hD = cb - I
	goto U
z:
	d8 = 1
	h = eF
	k = eG
	l = eH
	aa = eI
	goto V
W:
	a7 = hg
	cg = hh
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cg == 0 {
		H = ex
		s = ey
		I = ab
		goto f
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a7+9))))
	if mn&2 == 0 {
		goto cC
	}
	mo = *(*int32)(unsafe.Add(a, uint32(a7)))
	ch = a7
	ez = cg
	ci = ex
	cj = ey
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = ez - 1
	if eA == 0 {
		eF = mo
		eG = ci
		eH = cj
		eI = ab
		goto z
	}
	eB = ch + 16
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ch+25))))
	if mp&2 == 0 {
		ch = eB
		ez = eA
		goto X
	}
	mq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ci == 1022 {
		goto cD
	}
	eC = ci
	eD = cj
cE:
	*(*int32)(unsafe.Add(a, uint32(eD+eC<<2)+8)) = mq
	ch = eB
	ez = eA
	ci = eC + 1
	cj = eD
	goto X
y:
	ha = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if mc&4 != 0 {
		hg = ha
		hh = hb
		ex = a4
		ey = a5
		goto W
	}
	ae = ha
	cd = hb
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		H = a4
		s = a5
		I = ab
		goto f
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ae+8))))
	if md == 12 {
		goto cG
	}
	es = ae
cH:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(es)+9)))
	if mf&2 != 0 {
		goto cI
	}
	ae = ae + 24
	cd = cd - 1
	goto cF
cx:
	if ee&512 != 0 {
		H = k
		s = l
		I = ab
		goto f
	}
	if ee&128 == 0 {
		ej = k
		ek = l
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4504(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	ef = lK
	eg = lJ
	a1 = k
	a2 = l
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ef == 0 {
		ej = a1
		ek = a2
		goto Y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(eg)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+9)))
	if lL&2 != 0 {
		goto cK
	}
	gW = a1
	gX = a2
cL:
	ef = ef - 1
	eg = eg + 16
	a1 = gW
	a2 = gX
	goto cJ
cM:
	if d9&15 != 10 {
		H = k
		s = l
		I = aa
		goto f
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if lG&2 == 0 {
		H = k
		s = l
		I = aa
		goto f
	}
	lH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = lH
	eG = k
	eH = l
	eI = aa
	goto z
cv:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(1073741823 < uint32(d9))|base.B2i32(d9&1073740800 == 0) != 0 {
		goto cM
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gO & 1023
	gP = int32(uint32(gO)>>10) & 1048575
	lq = *(*int32)(unsafe.Add(a, _consts[69]))
	if 524288 <= uint32(lq) {
		goto cN
	}
	lz = 11294792
	lA = *(*int32)(unsafe.Add(a, _consts[70]))
	ed = 2
	gT = lA + gP<<(uint(ed)%32)
	lB = 11294800
	lC = *(*int32)(unsafe.Add(a, _consts[71]))
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(gT))) = lC<<(uint(ed)%32) | gU
	lD = 11294816
	lE = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = lE - gU
	lF = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (gT - lF) >> (uint(ed) % 32)
cO:
	goto cw
cN:
	lr = *(*int32)(unsafe.Add(a, _consts[70]))
	ea = lr + gP<<2
	ls = *(*int32)(unsafe.Add(a, uint32(ea)))
	if ls&-4 != h {
		goto cP
	}
	ec = ea
cQ:
	lu = 11294800
	lv = *(*int32)(unsafe.Add(a, _consts[71]))
	gR = 2
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = lv<<(uint(gR)%32) | gS
	lw = 11294816
	lx = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = lx - gS
	ly = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (ec - ly) >> (uint(gR) % 32)
	goto cO
cP:
	eb = ea
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = eb + 2097152
	lt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[74])))
	if h != lt&-4 {
		eb = gQ
		goto cR
	}
	ec = gQ
	goto cQ
Y:
	lP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+88))
	m.StepsLeft = b - 1
	r = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, h, c+4124, c+4104)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if r == 0 {
		hg = gY
		hh = gZ
		ex = ej
		ey = ek
		goto W
	}
	cc = gY
	el = gZ
	ac = ej
	ad = ek
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if el != 0 {
		goto cT
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(1073741823 < uint32(g2))|base.B2i32(g2&1073740800 == 0) != 0 {
		a3 = r
		a4 = ac
		a5 = ad
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g3 & 1023
	g4 = int32(uint32(g3)>>10) & 1048575
	lW = *(*int32)(unsafe.Add(a, _consts[69]))
	if 524288 <= uint32(lW) {
		goto cU
	}
	l5 = 11294792
	l6 = *(*int32)(unsafe.Add(a, _consts[70]))
	er = 2
	g8 = l6 + g4<<(uint(er)%32)
	l7 = 11294800
	l8 = *(*int32)(unsafe.Add(a, _consts[71]))
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = l8<<(uint(er)%32) | g9
	l9 = 11294816
	ma = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ma - g9
	mb = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (g8 - mb) >> (uint(er) % 32)
cV:
	a3 = r
	a4 = ac
	a5 = ad
	goto y
cK:
	lM = *(*int32)(unsafe.Add(a, uint32(gV)))
	if a1 == 1022 {
		goto cW
	}
	eh = a1
	ei = a2
cX:
	*(*int32)(unsafe.Add(a, uint32(ei+eh<<2)+8)) = lM
	gW = eh + 1
	gX = ei
	goto cL
cW:
	m.StepsLeft = b - 1
	lN = Fn4535(m, a2)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	eh = 0
	ei = lN
	goto cX
cT:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cc+9))))
	if lS&2 != 0 {
		goto cY
	}
	g0 = ac
	g1 = ad
cZ:
	cc = cc + 16
	el = el - 1
	ac = g0
	ad = g1
	goto cS
cY:
	lT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ac == 1022 {
		goto c0
	}
	em = ac
	en = ad
c1:
	*(*int32)(unsafe.Add(a, uint32(en+em<<2)+8)) = lT
	g0 = em + 1
	g1 = en
	goto cZ
c0:
	m.StepsLeft = b - 1
	lU = Fn4535(m, ad)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	em = 0
	en = lU
	goto c1
cU:
	lX = *(*int32)(unsafe.Add(a, _consts[70]))
	eo = lX + g4<<2
	lY = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lY&-4 != r {
		goto c2
	}
	eq = eo
c3:
	l0 = 11294800
	l1 = *(*int32)(unsafe.Add(a, _consts[71]))
	g6 = 2
	g7 = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = l1<<(uint(g6)%32) | g7
	l2 = 11294816
	l3 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = l3 - g7
	l4 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (eq - l4) >> (uint(g6) % 32)
	goto cV
c2:
	ep = eo
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = ep + 2097152
	lZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	if r != lZ&-4 {
		ep = g5
		goto c4
	}
	eq = g5
	goto c3
cG:
	me = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = me
	goto cH
cI:
	mg = *(*int32)(unsafe.Add(a, uint32(es)))
	hc = ae
	hd = cd
	ce = a4
	cf = a5
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = hc + 24
	he = hd
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = he - 1
	if et == 0 {
		eF = mg
		eG = ce
		eH = cf
		eI = ab
		goto z
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(a6+8))))
	if mh == 12 {
		goto c7
	}
	eu = a6
c8:
	hf = a6 + 24
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+9)))
	if mj&2 == 0 {
		a6 = hf
		he = et
		goto c6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ce == 1022 {
		goto c9
	}
	ev = ce
	ew = cf
da:
	*(*int32)(unsafe.Add(a, uint32(ew+ev<<2)+8)) = mk
	hc = hf - 24
	hd = et
	ce = ev + 1
	cf = ew
	goto c5
c7:
	mi = *(*int32)(unsafe.Add(a, uint32(a6)))
	eu = mi
	goto c8
c9:
	m.StepsLeft = b - 1
	ml = Fn4535(m, cf)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	ev = 0
	ew = ml
	goto da
cC:
	a7 = a7 + 16
	cg = cg - 1
	goto cB
cD:
	m.StepsLeft = b - 1
	mr = Fn4535(m, cj)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	eC = 0
	eD = mr
	goto cE
cy:
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if eE == 0 {
		goto cA
	}
	hj = 1021
	hk = eE
	hl = eE + 4092
	goto cz
cp:
	*(*int32)(unsafe.Add(a, _consts[72])) = hn
	goto cq
Z:
	iD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = iD
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iD
	m1 = m.G0
	cm = m1 - 16
	m.G0 = cm
	m2 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	hA = Fn6234(m, m2, 1, cm+8)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
	iE = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	iF = 1000000000
	iG = base.I64_div_u_s(iE, iF)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iG
	oc = iE - iG*iF
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint32(oc)
dc:
	m.G0 = cm + 16
	m3 = 11294848
	od = *(*int64)(unsafe.Add(a, _consts[85]))
	oe = int64(*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))))
	of = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, _consts[85])) = od + (oe - oa + (of-ob)*1000000000)
	hB = 1
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if m4 != hB {
		f = c
		hG = hB
		hH = gf
		eM = cb
		iL = cy
		goto S
	}
	m.StepsLeft = b - 1
	Fn4538(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = iH
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iH
	m6 = m.G0
	cn = m6 - 16
	m.G0 = cn
	m7 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	hC = Fn6234(m, m7, 1, cn+8)
	a = m.M
	b = m.StepsLeft
	if hC != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
	iI = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	iJ = 1000000000
	iK = base.I64_div_u_s(iI, iJ)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = iK
	og = iI - iK*iJ
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint32(og)
de:
	m.G0 = cn + 16
	cw = c
	iZ = cy
	goto A
cr:
	eJ = a0 - 1
	eK = 4
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ == 0 {
		goto Z
	}
	mw = *(*int32)(unsafe.Add(a, _consts[70]))
	ho = mw + eK
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = 3
	if hp&hq != hq {
		goto aa
	}
	o = hp & -4
	*(*int32)(unsafe.Add(a, uint32(ho))) = o
	hr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hr&256 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hr | 256
	mx = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mx + 1
	my = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	m.StepsLeft = b - 1
	m.T0[mz].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = mB - 1
aa:
	eJ = eJ - 1
	eK = eK + 4
	goto df
dg:
	af = mH
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn4540(m, t+12)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if mP != 1 {
		goto di
	}
	mQ = 11294864
	mR = *(*int32)(unsafe.Add(a, _consts[81]))
	hu = 1
	*(*int32)(unsafe.Add(a, _consts[81])) = mR + hu
	hv = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = hv
	mS = *(*int32)(unsafe.Add(a, uint32(af)))
	hw = mS - hu
	*(*int32)(unsafe.Add(a, uint32(af))) = hw
	if hw == hv {
		goto dj
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if mU&-1008 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4530(m, af)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
ab:
	m.StepsLeft = b - 1
	Fn4540(m, t+12)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mX = Fn4541(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	af = mX
	goto dh
cs:
	m.StepsLeft = b - 1
	mH = Fn4541(m)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto dg
ct:
	*(*int32)(unsafe.Add(a, uint32(ht)+180)) = hs
	goto cu
di:
	*(*int32)(unsafe.Add(a, _consts[11])) = mE
	hx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, _consts[10])) = hx
	if base.B2i32(hx == 0)|mG != 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	if cl == 0 {
		goto g
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if hy == 0 {
		goto g
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hy))))
	if mZ == 1 {
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cl)))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+24)))
	if m0 == 149 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = hz
	*(*int32)(unsafe.Add(a, uint32(cl))) = 11296016
g:
	m.G0 = t + 16
	goto Z
dj:
	m.StepsLeft = b - 1
	Fn4270(m, af)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ab
db:
	*(*int32)(unsafe.Add(a, _consts[72])) = hA
	goto dc
dd:
	*(*int32)(unsafe.Add(a, _consts[72])) = hC
	goto de
dk:
	hF = hE | 256
	goto cm
ck:
	na = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+192))
	if nb == 0 {
		goto dk
	}
	goto cl
cc:
	*(*int32)(unsafe.Add(a, _consts[72])) = hI
	goto cd
cf:
	hQ = 4
	hR = hJ + hQ
	cp = hR
	eP = hR
	eQ = a0<<2 - hQ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eQ != 0 {
		goto dm
	}
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = iQ
	nE = m.G0
	cq = nE - 16
	m.G0 = cq
	nF = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	hV = Fn6234(m, nF, 1, cq+8)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = 0
	iR = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	iS = 1000000000
	iT = base.I64_div_u_s(iR, iS)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = iT
	ok = iR - iT*iS
	*(*uint32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = uint32(ok)
do:
	m.G0 = cq + 16
	nG = 11294824
	nH = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = nH + eM
	nI = 11294856
	ol = *(*int64)(unsafe.Add(a, _consts[89]))
	om = int64(*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))))
	on = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, _consts[89])) = ol + (om - oi + (on-oj)*1000000000)
	nJ = 0
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(nJ)
	eS = f
	hW = hG
	hX = hH
	eT = eM + gg
	e3 = iL
	goto am
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hM&-32 | 17
	m.StepsLeft = b - 1
	Fn4463(m, e)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto x
ch:
	ni = *(*int32)(unsafe.Add(a, _consts[48]))
	nj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hN = 2
	*(*int32)(unsafe.Add(a, uint32(ni+nj<<(uint(hN)%32)))) = e | 1
	nk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = nk&-32 | 17
	nl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = e - nm | hN
	hO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hO&512 == 0 {
		goto dp
	}
dq:
	ns = *(*int32)(unsafe.Add(a, _consts[48]))
	nt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	nu = 11295960
	nv = *(*int32)(unsafe.Add(a, _consts[90]))
	hP = 1
	*(*int32)(unsafe.Add(a, uint32(ns+nt<<2))) = nv<<(uint(hP)%32) | hP
	nw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[90])) = nw
	goto x
dp:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hO | 512
	nn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nn + 1
	no = *(*int32)(unsafe.Add(a, uint32(e)+20))
	np = *(*int32)(unsafe.Add(a, uint32(no)+4))
	m.StepsLeft = b - 1
	m.T0[np].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nr - 1
	goto dq
dm:
	hS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if hS&3 == 2 {
		goto dr
	}
ds:
	eR = 4
	cp = cp + eR
	eP = eP + eR
	eQ = eQ - eR
	goto dl
dr:
	ny = 11294800
	nz = *(*int32)(unsafe.Add(a, _consts[71]))
	hT = 2
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nz<<(uint(hT)%32) | hU
	nA = 11294816
	nB = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = nB - hU
	nC = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = (eP - nC) >> (uint(hT) % 32)
	m.StepsLeft = b - 1
	Fn4827(m, hS&-4)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto ds
dn:
	*(*int32)(unsafe.Add(a, _consts[72])) = hV
	goto do
an:
	if eU != 0 {
		goto dt
	}
	h8 = 1
du:
	*(*int32)(unsafe.Add(a, _consts[69])) = h8
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto ao
dt:
	cr = *(*int32)(unsafe.Add(a, _consts[70]))
	h0 = 2
	h1 = 4
	ba = cr + h1
	cs = cr + hZ<<(uint(h0)%32) - h1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ba) < uint32(cs) {
		goto dv
	}
dw:
	nM = *(*int32)(unsafe.Add(a, _consts[67]))
	h8 = nM + 1
	goto du
dv:
	eV = ba - 4
	h2 = ba + (-4 - cr)
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = 4
	h4 = h2 + h3
	bb = eV + h3
	nK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if nK&3 != 1 {
		eV = bb
		h2 = h4
		goto dx
	}
	eW = cs
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	if eX&3 == 1 {
		eW = ct
		goto dy
	}
	h5 = ct + 4
	if uint32(h5) <= uint32(bb) {
		ba = bb
		cs = h5
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	h6 = eX & -4
	nL = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	eY = h4 >> 2
	if 524288 <= uint32(eY) {
		goto dz
	}
	h7 = eY
dA:
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = nL&-1073740801 + h7<<10
	if uint32(cr+eU<<(uint(h0)%32)) < uint32(ct) {
		ba = eV + 8
		cs = ct
		goto ac
	}
	goto dw
dz:
	h7 = eY&524287 | 524288
	goto dA
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		goto h
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nP == 1 {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+24)))
	if nQ == 149 {
		goto dB
	}
	id = ib
dC:
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	ie = base.I32_div_s(id-nR, int32(28))
	ig = 0
	eZ = ig
	e0 = ig
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	if uint32(nS) <= uint32(eZ) {
		goto h
	}
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+96))
	e1 = nT + e0
	nU = *(*int32)(unsafe.Add(a, uint32(e1+4)))
	if uint32(ie) < uint32(nU) {
		goto h
	}
	nV = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	if uint32(nV) <= uint32(ie) {
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ih&6 != 0 {
		goto i
	}
	ii = bc + ih&-8
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+9)))
	if nW&2 == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ij == 26 {
		goto dE
	}
	il = cu
	im = ij
dF:
	if im&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4530(m, il)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
i:
	eZ = eZ + 1
	e0 = e0 + 12
	goto dD
h:
	ia = bc + 32
	goto aq
dB:
	ic = *(*int32)(unsafe.Add(a, _consts[11]))
	if ic == 0 {
		goto h
	}
	id = ic
	goto dC
dE:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+17)))
	if nX&2 == 0 {
		goto i
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	il = ik
	im = nY
	goto dF
as:
	*(*int32)(unsafe.Add(a, _consts[72])) = io
	goto at
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, fH, c, cF, fI, y, az, q, u, z, J, cG, aA, cH, cI, aB int32
	var v, fJ, d, fK, cJ, fL, cK, cL, fM, cM, fN, fO, fP, K, fQ, fR int32
	var fS, fT, fU, Z, fV, fW, e, fX, i, L, fY, cN, fZ, cO, f0, cP int32
	var f1, aC, f2, f3, aD, f4, f5, cQ, aE, f6, f7, f8, f9, ga, gb, gc int32
	var l, gd, ge, gf, gg, gh, k, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, gz, aF, aG, cR, cS, cT, aH, cU, cV int32
	var gA, cW, aI, aJ, gB, cX, gC, aK, aL, cY, cZ, c0, aM, c1, c2, gD int32
	var c3, gE, gF, c4, aN, N, gG, aO, c5, c6, gH, gI, c7, gJ, gK, c8 int32
	var gL, gM, gN, A, gO, gP, gQ, gR, gS, B, gT, gU, gV, gW, gX, gY int32
	var aP, aa, gZ, g0, g1, g2, g3, g4, g5, c9, g6, g7, da, g8, g9, ha int32
	var hb, hc, ab, ac, db, dc, dd, de, df, hd, n, ad, j, he, dg, aQ int32
	var hf, C, hg, dh, di, dj, aR, aS, aT, aU, hh, hi, dk, dl, aV, hj int32
	var aW, aX, dm, dn, do, aY, dp, dq, dr, ds, dt, aZ, a0, a1, a2, hk int32
	var hl, du, dv, a3, hm, a4, dw, dx, a5, a6, a7, a8, hn, ho, dy, dz int32
	var a9, hp, ba, dA, dB, bb, bc, bd, be, hq, hr, dC, dD, bf, hs, ht int32
	var dE, dF, dG, bg, bh, bi, bj, hu, hv, dH, dI, bk, hw, hx, ae, af int32
	var dJ, hy, dK, hz, hA, dL, dM, hB, bl, hC, hD, hE, hF, dN, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, dO, bm, bn, bo, hP, hQ, dP, hR, hS int32
	var hT, hU, dQ, bp, hV, hW, hX, hY, bq, hZ, h0, h1, h2, br, bs, h3 int32
	var ag, w, h4, h5, bt, h6, bu, h7, dR, bv, bw, bx, dS, dT, dU, by int32
	var dV, bz, h8, h9, ia, dW, ib, ic, dX, id, dY, bA, ie, ig, ih, ii int32
	var ij, ik, h, dZ, bB, il, im, in, d0, d1, d2, d3, d4, d5, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, d6, iA, d7, bC, bD, d8 int32
	var d9, ea, bE, eb, ec, ed, ah, bF, g, r, iB, iC, iD, bG, ee, O int32
	var iE, D, iF, iG, ef, iH, eg, iI, iJ, iK, x, eh, ai, aj, bH, E int32
	var bI, bJ, ak, F, bK, bL, s, al, am, G, t, iL, f, iM, an, iN int32
	var iO, iP, ei, iQ, iR, bM, ao, iS, ej, bN, bO, bP, ek, el, em, bQ int32
	var en, bR, bS, bT, eo, ep, eq, bU, er, es, iT, et, eu, ap, bV, ev int32
	var iU, iV, iW, iX, ew, ex, iY, iZ, aq, P, i0, i1, o, bW, bX, Q int32
	var i2, i3, bY, ey, ez, i4, bZ, i5, i6, i7, eA, R, eB, i8, b0, H int32
	var i9, ja, eC, jb, eD, jc, eE, jd, je, b1, jf, I, jg, jh, ji, jj int32
	var jk, eF, jl, eG, jm, jn, jo, ar, eH, as, jp, eI, eJ, jq, eK, eL int32
	var eM, b2, p, eN, jr, eO, js, eP, jt, ju, eQ, eR, jv, jw, b3, b4 int32
	var jx, eS, b5, eT, at, au, jy, eU, jz, jA, eV, b6, eW, b7, eX, jB int32
	var jC, b8, jD, jE, av, b9, ca, eY, S, cb, cc, jF, jG, eZ, jH, e0 int32
	var cd, ce, jI, cf, cg, jJ, aw, e1, jK, jL, jM, T, jN, jO, jP, e2 int32
	var jQ, jR, jS, e3, jT, jU, e4, e5, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, ch, U int32
	var kh, ki, ci, kj, kk, e6, V, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var e7, ku, e8, kv, e9, kw, kx, ky, kz, kA, cj, kB, kC, fa, kD, fb int32
	var kE, fc, kF, fd, kG, fe, ff, ck, cl, cm, cn, kH, kI, fg, fh, co int32
	var fi, kJ, kK, kL, kM, kN, kO, kP, fj, cp, cq, cr, kQ, kR, kS, cs int32
	var fk, ax, kT, ay, W, ct, fl, fm, cu, cv, kU, cw, cx, kV, cy, cz int32
	var cA, fn, fo, fp, cB, fq, cC, kW, fr, kX, kY, fs, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, ft, k8, X, fu, cD, k9, la, fv, lb, lc, ld int32
	var le, Y, lf, fw, lg, fx, lh, fy, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF int32
	var lG, fz, lH, lI, lJ, fA, lK, lL, fB, lM, lN, lO int32
	var lP, lQ, fC, fD, lR, lS, fE, fF, fG, lT int64
	_, _, _, _, _, _, _ = im, iy, iX, jv, jV, lu, lD
	cE = 0
	fH = m.G0
	c = fH - 608
	m.G0 = c
	cF = *(*int32)(unsafe.Add(a, _consts[91]))
	fI = *(*int32)(unsafe.Add(a, _consts[92]))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	cG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 160 <= uint32(cG-aA) {
		goto ac
	}
	cH = 176
	cI = cG - J
	if uint32(cI) <= uint32(cH) {
		goto ad
	}
	aB = cI
ae:
	m.StepsLeft = b - 1
	v = Fn4873(m, aB)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[93])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + aB
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 176
	d = v + 16
af:
	m.StepsLeft = b - 1
	Fn149(m, d, 2)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if fL&128 != 0 {
		goto ag
	}
	cL = cJ
ah:
	fM = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cM = cL | fM&-2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cM
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fN | cM
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = fP
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != 0 {
		goto ai
	}
aj:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch fS - 69 {
	case 0, 3:
		goto ak
	default:
	}
al:
	if y == 73 {
		goto am
	}
	if y == 70 {
		goto an
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if gD&64 != 0 {
		goto ao
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	gJ = Fn4702(m, c7)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	n = c7
	ad = gJ
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	m.StepsLeft = b - 1
	j = Fn4626(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[95]))
	if dg == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aQ = Fn4403(m, dg, n)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if aQ == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C != hg {
		goto r
	}
	dh = 16
	di = j + dh
	dj = aQ + dh
	if di == dj {
		goto aq
	}
	aR = di
	aS = dj
	aT = C
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == 0 {
		goto as
	}
	aU = 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[96]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(hh)+uint32(_consts[96]))))
	if dk == dl {
		aR = aR + aU
		aS = aS + aU
		aT = aT - aU
		goto ar
	}
	aV = dk - dl
s:
	if aV != 0 {
		goto r
	}
q:
	hj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hj == 10 {
		goto at
	}
au:
	dr = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dr == 8 {
		goto av
	}
	a4 = dr
aw:
	if a4 == 3 {
		goto ax
	}
	ba = a4
ay:
	if ba != 2 {
		dE = ba
		goto az
	}
	dA = n + 16
	dB = 8422795
	if dA == dB {
		goto aA
	}
	bb = dA
	bc = dB
	bd = 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd == 0 {
		goto aC
	}
	be = 1
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[96]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[96]))))
	if dC == dD {
		bb = bb + be
		bc = bc + be
		bd = bd - be
		goto aB
	}
	bf = dC - dD
t:
	if bf != 0 {
		goto aD
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = n
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8560734, c+384)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
aD:
	ht = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dE = ht
az:
	if dE != 6 {
		goto v
	}
	dF = n + 16
	dG = 8402482
	if dF == dG {
		goto aE
	}
	bg = dF
	bh = dG
	bi = 6
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 0 {
		goto aG
	}
	bj = 1
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[96]))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[96]))))
	if dH == dI {
		bg = bg + bj
		bh = bh + bj
		bi = bi - bj
		goto aF
	}
	bk = dH - dI
w:
	if bk != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4365(m, 64, 8427804, 0)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	Fn4703(m, j, 2)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if l2 != 1 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, _consts[91]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+120))
	dJ = af + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+120)) = dJ
	hy = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	m.StepsLeft = b - 1
	dK = Fn4874(m, hy, dJ<<2)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+128)) = dK
	*(*int32)(unsafe.Add(a, uint32(dK+af<<2))) = d
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if hA&64 != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	bl = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = 397
	*(*uint16)(unsafe.Add(a, uint32(bl)+24)) = uint16(hD)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if hE&64 != 0 {
		goto aI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hF + 1
	dN = 262
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = j
	m.StepsLeft = b - 1
	hG = Fn4675(m, c+488)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = af
x:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if hI == 72 {
		goto aK
	}
	if u == 0 {
		h = j
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hZ == 0 {
		h = j
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if h0 == 0 {
		goto aL
	}
aM:
	br = 0
	bs = u + 12
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(h3) <= uint32(br) {
		h = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	w = Fn4648(m, ag+8)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[7]))
	bt = *(*int32)(unsafe.Add(a, uint32(h5)+88))
	if w == bt {
		goto y
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu == h7 {
		goto aO
	}
aP:
	m.StepsLeft = b - 1
	h8 = Fn4666(m, w)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 != 0 {
		goto aQ
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	dW = Fn4436(m, ia, w, 11295328)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if dW == 0 {
		goto aR
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ic&65534 == 64 {
		goto aS
	}
	dX = 4
aT:
	id = *(*int32)(unsafe.Add(a, uint32(ag+dX)))
	*(*int32)(unsafe.Add(a, _consts[16])) = id
	dY = 0
	m.StepsLeft = b - 1
	bA = Fn4673(m, dY, 182, l0, dY)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = 8
	*(*uint8)(unsafe.Add(a, uint32(bA)+26)) = uint8(ig)
	m.StepsLeft = b - 1
	ih = Fn4716(m, w)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ih
	ij = *(*int32)(unsafe.Add(a, uint32(d)+76))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = dW - ik | h6
	br = br + 1
	bs = bs + 4
	goto aN
ac:
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 160
	d = aA
	goto af
ad:
	aB = cH
	goto ae
a:
	m.StepsLeft = b
	return 0
ag:
	cK = cJ | 1024
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cK
	cL = cK
	goto ah
ai:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fQ&64 == 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	goto aj
aU:
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = fR + 1
	goto aV
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fT | 4194304
	goto al
z:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+7)))
	if kB&1 != 0 {
		goto aW
	}
aX:
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kO == 72 {
		goto aY
	}
	if u == 0 {
		X = q
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, _consts[91]))
	ax = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(kT) <= uint32(ax) {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+12+ax<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 1
	ct = 0
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+60))
	if ct < fl {
		goto a0
	}
	fm = ct
a1:
	cu = fm
	cv = ct
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto a3
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if kW&65534 == 64 {
		goto a4
	}
	fr = 4
a5:
	kX = *(*int32)(unsafe.Add(a, uint32(ay+fr)))
	*(*int32)(unsafe.Add(a, _consts[16])) = kX
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if kY != 0 {
		goto a6
	}
	fs = 4
a7:
	m.StepsLeft = b - 1
	Fn4715(m, W, c+584, fs)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ax = ax + 1
	goto aZ
r:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ad
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8567869, c+400)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8515187, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8490109, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8490146, 0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = w
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8495373, c+368)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[91])) = d
	dZ = c + 488
	bB = 0
	il = 11294988
	base.MemoryCopy(m, dZ, il, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(bB)
	*(*int64)(unsafe.Add(a, _consts[98])) = -1
	*(*int64)(unsafe.Add(a, _consts[99])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[100])) = 64
	*(*uint16)(unsafe.Add(a, _consts[101])) = uint16(bB)
	fC = 0
	*(*int64)(unsafe.Add(a, _consts[102])) = fC
	*(*int64)(unsafe.Add(a, _consts[103])) = fC
	*(*int32)(unsafe.Add(a, _consts[104])) = -1
	im = 11294992
	in = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, _consts[105])) = d
	if in != 0 {
		goto a9
	}
	d0 = bB
ba:
	*(*int32)(unsafe.Add(a, _consts[106])) = d0
	*(*int32)(unsafe.Add(a, _consts[104])) = l4
	*(*int32)(unsafe.Add(a, _consts[107])) = l3
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d1 == 0 {
		goto B
	}
	d2 = d + 32
	d3 = 4
	if y == 73 {
		goto bb
	}
	d4 = 2
bc:
	if y == 70 {
		goto bd
	}
	d5 = d4
be:
	m.StepsLeft = b - 1
	Fn4705(m, d2, d1, 0, d5, 0)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	iq = Fn242(m, ip, 8493484, 8, 0)
	a = m.M
	b = m.StepsLeft
	if iq != 0 {
		goto bf
	}
bg:
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.StepsLeft = b - 1
	it = Fn242(m, is, 8506338, 10, 0)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto B
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iu | 2048
B:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if iv == 68 {
		goto bh
	}
bi:
	if l2 == 0 {
		goto bj
	}
bk:
	ix = 62
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ix)
	m.StepsLeft = b - 1
	iy = Fn408(m, 11294888, c+584)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	d6 = 0
	if y != 70 {
		ah = d6
		goto C
	}
	iA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iA != 10 {
		ah = d6
		goto C
	}
	d7 = 0
	bC = h + 16
	bD = 8470657
	d8 = 10
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if d9 == ea {
		goto bm
	}
	ec = d9 - ea
bn:
	if ec != 0 {
		goto bo
	}
	ed = 6
bp:
	ah = ed
C:
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if ah|az != 0 {
		goto bq
	}
	if bF == 0 {
		cj = g
		goto z
	}
	m.StepsLeft = b - 1
	iJ = Fn4876(m, 20, bF, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	x = iJ
f:
	eh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ai = z + 12
	aj = 0
	bH = ai
	E = -1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == eh {
		goto bs
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(e7)+2)))
	if int32(uint32(ku&16)>>4) != 0 {
		goto bt
	}
	e8 = aj
bu:
	kv = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	if kv != 0 {
		goto bv
	}
	e9 = e8
bw:
	aj = aj + 1
	bH = bH + 4
	E = e9
	goto br
am:
	fU = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fU
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if fV&64 == 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	h = cE
	goto c
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fW + 1
	goto by
D:
	*(*int32)(unsafe.Add(a, uint32(c+432))) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = de
	m.StepsLeft = b - 1
	df = Fn4348(m, 0, 8388670, c+416)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	n = df
	ad = df
	goto ap
h:
	db = c3
	dc = ab
	dd = ac
	de = c3
	goto D
E:
	ab = gF
	ac = c4
	goto h
bz:
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = hb
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8572732, c+240)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g9
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8393159, c+224)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = g7
	if aD != 0 {
		goto bC
	}
	da = 8411784
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = da
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8393208, c+256)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = g5
	if aD != 0 {
		goto bF
	}
	c9 = 8411784
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c9
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8480310, c+272)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = g3
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8465252, c+304)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = g1
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8518347, c+288)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aP&2 != 0 {
		goto bK
	}
	if aP&1 != 0 {
		goto bL
	}
	if aP&268435456 != 0 {
		goto bM
	}
	aa = 8418044
m:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = aa
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8411534, c+336)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = i
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8411576, c+352)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	c8 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = c8
	gL = *(*int32)(unsafe.Add(a, uint32(e)+288))
	m.StepsLeft = b - 1
	gM = Fn4874(m, gL, c8<<3)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = gM
	m.StepsLeft = b - 1
	A = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+26)) = uint8(gP)
	lP = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = lP
	gQ = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gS = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gR+gS<<3-8))) = A
	m.StepsLeft = b - 1
	B = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+26)) = uint8(gU)
	lQ = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = lQ
	gV = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	*(*uint16)(unsafe.Add(a, uint32(B)+24)) = uint16(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(e)+288))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+272))
	*(*int32)(unsafe.Add(a, uint32(gW+gX<<3-4))) = B
	h = l
	goto c
an:
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&128 != 0 {
		goto bP
	}
bQ:
	cN = 36
	if L&cN != cN {
		goto F
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fZ == 11 {
		goto bR
	}
	cP = 1
bS:
	if cP == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4365(m, 128, 8424908, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
F:
	if L&64 == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aC&66 != 0 {
		goto G
	}
	if aC&4 != 0 {
		goto bN
	}
	if aC&268435457 != 0 {
		goto bJ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f2
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8411674, c+320)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	Fn4365(m, 64, 8440517, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bQ
bR:
	cO = 11
	m.StepsLeft = b - 1
	f0 = Fn4594(m, i+16, cO, 8409324, cO)
	a = m.M
	b = m.StepsLeft
	cP = f0
	goto bS
G:
	aD = fX & 1
	if aD == 0 {
		goto bT
	}
	if L&1 == 0 {
		goto bI
	}
	if L&32 != 0 {
		goto bH
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = f5 | 64
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cQ
	aE = cQ
bU:
	if aE&64 != 0 {
		goto bV
	}
	if q == 0 {
		goto bA
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if f8&64 == 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	ga = Fn4626(m, i, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	l = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = d
	m.StepsLeft = b - 1
	ge = Fn4436(m, e+44, l, c+488)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto bz
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gg != 95 {
		goto b
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if gh != 95 {
		goto b
	}
	k = l + 16
	gi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch gi - 5 {
	case 0:
		goto bZ
	case 1:
		goto b0
	case 2:
		goto b1
	default:
	case 5:
		goto b2
	case 6:
		goto b3
	case 7:
		goto b4
	case 8:
		goto b5
	}
b:
	gz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gz != 10 {
		h = l
		goto c
	}
	aF = l + 16
	aG = 8470657
	cR = 10
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cS == cT {
		goto b7
	}
	cV = cS - cT
b8:
	if cV != 0 {
		h = l
		goto c
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if gA&2 != 0 {
		h = l
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+272))
	aI = cW
	aJ = 4
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto bO
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)+288))
	cX = *(*int32)(unsafe.Add(a, uint32(gB+aJ)))
	gC = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if gC == 10 {
		goto ca
	}
cb:
	aI = aI - 1
	aJ = aJ + 8
	goto b9
bT:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = f4
	goto bU
bV:
	if aE&4 != 0 {
		goto cc
	}
cd:
	if q != 0 {
		goto bB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f7 | 16
	goto bW
cc:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if f6&2 == 0 {
		goto bE
	}
	goto cd
bX:
	f9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f9 + 1
	goto bY
g:
	gy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gy | 1073741824
	goto b
b5:
	m.StepsLeft = b - 1
	gx = Fn6380(m, k, 8475985, 13)
	a = m.M
	b = m.StepsLeft
	if gx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = d
	goto b
ce:
	m.StepsLeft = b - 1
	gv = Fn6380(m, k, 8447050, 11)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	gw = Fn6380(m, k, 8476013, 11)
	a = m.M
	b = m.StepsLeft
	if gw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = d
	goto b
cg:
	m.StepsLeft = b - 1
	gu = Fn6380(m, k, 8470657, 10)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = d
	goto b
b4:
	m.StepsLeft = b - 1
	gt = Fn6380(m, k, 8517853, 12)
	a = m.M
	b = m.StepsLeft
	if gt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = d
	goto b
ch:
	m.StepsLeft = b - 1
	gr = Fn6380(m, k, 8408146, 7)
	a = m.M
	b = m.StepsLeft
	if gr == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	gs = Fn6380(m, k, 8408025, 7)
	a = m.M
	b = m.StepsLeft
	if gs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = d
	goto g
b0:
	m.StepsLeft = b - 1
	gq = Fn6380(m, k, 8463508, 6)
	a = m.M
	b = m.StepsLeft
	if gq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = d
	goto b
bZ:
	m.StepsLeft = b - 1
	gn = Fn6380(m, k, 8409131, 5)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	gp = Fn6380(m, k, 8408511, 5)
	a = m.M
	b = m.StepsLeft
	if gp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	goto g
b2:
	m.StepsLeft = b - 1
	gm = Fn6380(m, k, 8409336, 10)
	a = m.M
	b = m.StepsLeft
	if gm != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d
	goto b
b3:
	m.StepsLeft = b - 1
	gk = Fn6380(m, k, 8409324, 11)
	a = m.M
	b = m.StepsLeft
	if gk != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gl | 2097152
	goto b
b1:
	m.StepsLeft = b - 1
	gj = Fn6380(m, k, 8484978, 7)
	a = m.M
	b = m.StepsLeft
	if gj != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = d
	goto g
ci:
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	goto g
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = d
	goto g
b7:
	aH = 1
	cU = cR - aH
	if cU != 0 {
		aF = aF + aH
		aG = aG + aH
		cR = cU
		goto b6
	}
	cV = 0
	goto b8
ca:
	aK = cX + 16
	aL = 8490270
	cY = 10
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cZ == c0 {
		goto cl
	}
	c2 = cZ - c0
cm:
	if c2 == 0 {
		h = l
		goto c
	}
	goto cb
cl:
	aM = 1
	c1 = cY - aM
	if c1 != 0 {
		aK = aK + aM
		aL = aL + aM
		cY = c1
		goto ck
	}
	c2 = 0
	goto cm
ao:
	c3 = *(*int32)(unsafe.Add(a, _consts[113]))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+104))
	c4 = 8593637
	aN = *(*int32)(unsafe.Add(a, _consts[91]))
	if aN == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if N == 0 {
		goto E
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	if gG&64 != 0 {
		ab = N
		ac = c4
		goto h
	}
	aO = 8573058
	c5 = *(*int32)(unsafe.Add(a, _consts[92]))
	if c5 == 0 {
		ab = N
		ac = aO
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		ab = N
		ac = aO
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, _consts[7]))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+28))
	db = gI
	dc = N
	dd = aO
	de = c6
	goto D
bK:
	aa = 8407547
	goto m
bL:
	aa = 8496289
	goto m
bM:
	aa = 8460057
	goto m
bF:
	c9 = 8496289
	goto bG
bC:
	da = 8496289
	goto bD
aq:
	aV = 0
	goto s
as:
	aV = base.B2i32(uint32(C) < uint32(C)) - base.B2i32(uint32(C) < uint32(C))
	goto s
at:
	aW = j + 16
	aX = 8511928
	dm = 10
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dn == do {
		goto co
	}
	dq = dn - do
cp:
	if dq == 0 {
		goto a8
	}
	goto au
co:
	aY = 1
	dp = dm - aY
	if dp != 0 {
		aW = aW + aY
		aX = aX + aY
		dm = dp
		goto cn
	}
	dq = 0
	goto cp
av:
	ds = n + 16
	dt = 8392012
	if ds == dt {
		goto cq
	}
	aZ = ds
	a0 = dt
	a1 = 8
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 0 {
		goto cs
	}
	a2 = 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[96]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(hk)+uint32(_consts[96]))))
	if du == dv {
		aZ = aZ + a2
		a0 = a0 + a2
		a1 = a1 - a2
		goto cr
	}
	a3 = du - dv
H:
	if a3 == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = hm
	goto aw
cq:
	a3 = 0
	goto H
cs:
	a3 = 0
	goto H
ax:
	dw = n + 16
	dx = 8408626
	if dw == dx {
		goto ct
	}
	a5 = dw
	a6 = dx
	a7 = 3
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto cv
	}
	a8 = 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[96]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+uint32(_consts[96]))))
	if dy == dz {
		a5 = a5 + a8
		a6 = a6 + a8
		a7 = a7 - a8
		goto cu
	}
	a9 = dy - dz
I:
	if a9 == 0 {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ba = hp
	goto ay
ct:
	a9 = 0
	goto I
cv:
	a9 = 0
	goto I
aA:
	bf = 0
	goto t
aC:
	bf = 0
	goto t
aE:
	bk = 0
	goto w
aG:
	bk = 0
	goto w
aH:
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn4728(m, l0, 142, dL, dL)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dM)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = af
	goto x
aI:
	dN = 6
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4764(m, c+440, z, q)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if hK == 0 {
		h = j
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if hL == 0 {
		goto cw
	}
cx:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+460))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+456))
	bm = hO * 24
	bn = dO
	bo = dO + 20
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 0 {
		h = j
		goto c
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if hP != 0 {
		goto cz
	}
cA:
	bq = 24
	bm = bm - bq
	bn = bn + bq
	bo = bo + bq
	goto cy
cw:
	m.StepsLeft = b - 1
	hM = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = hM
	goto cx
cz:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dP = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	hR = Fn4436(m, hQ, dP, 11295328)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+16))
	dQ = 0
	m.StepsLeft = b - 1
	bp = Fn4673(m, dQ, 182, l0, dQ)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = 8
	*(*uint8)(unsafe.Add(a, uint32(bp)+26)) = uint8(hW)
	m.StepsLeft = b - 1
	hX = Fn4716(m, dP)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = hR - hU | 2
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = hX
	goto cA
aL:
	m.StepsLeft = b - 1
	h1 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h1
	goto aM
aO:
	dR = 16
	bv = 0
	if bu == bv {
		bz = bv
		goto J
	}
	bw = w + dR
	bx = bt + dR
	dS = bu
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dT == dU {
		goto cC
	}
	bz = dT - dU
J:
	if bz == 0 {
		goto y
	}
	goto aP
cC:
	by = 1
	dV = dS - by
	if dV != 0 {
		bw = bw + by
		bx = bx + by
		dS = dV
		goto cB
	}
	bz = bv
	goto J
aS:
	dX = 20
	goto aT
a9:
	d0 = dZ
	goto ba
bb:
	d4 = d3
	goto bc
bd:
	d5 = d3
	goto be
bf:
	ir = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ir | 268435456
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	goto bi
bj:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iw | 512
	goto bk
bm:
	bE = 1
	eb = d8 - bE
	if eb != 0 {
		bC = bC + bE
		bD = bD + bE
		d8 = eb
		goto bl
	}
	ec = d7
	goto bn
bo:
	ed = d7
	goto bp
bq:
	m.StepsLeft = b - 1
	r = Fn4876(m, 20, bF+1, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if az != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(1) << (uint(ah) % 32)
cE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bG
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ee | 8192
	O = r + 20
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if base.B2i32(iE&64 == bG)|base.B2i32(ee&4096 == bG) != 0 {
		x = O
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn3095(m, g)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = D
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505200, c+208)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ef&64 != 0 {
		x = O
		goto f
	}
	iH = *(*int32)(unsafe.Add(a, uint32(D)))
	eg = iH - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		x = O
		goto f
	}
	if ef&128 != 0 {
		goto cF
	}
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	x = O
	goto f
cD:
	m.StepsLeft = b - 1
	Fn4706(m, c+584, az)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = fD
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = base.I32_wrap_i64(int64(uint64(fD)>>32)) | iD<<13&33554432
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn6405(m, D)
	a = m.M
	b = m.StepsLeft
	x = O
	goto f
bs:
	bI = c + 592
	bJ = ai
	ak = eh
	F = 1
	bK = cE
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = F - 1
	if uint32(bL) < uint32(ak) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if jE&64 != 0 {
		goto cI
	}
cJ:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(av)
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(av)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if b9 == av {
		goto i
	}
	ca = 12
	eY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(ca) <= uint32(eY) {
		goto cK
	}
	S = eY
cL:
	cb = b9 + 8
	cc = av
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc != S<<1 {
		goto cN
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if jH&64 == 0 {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b9+S*20)+8))
	if e0&100663296 == 0 {
		goto i
	}
	cd = S<<1 + 2
	ce = ca - S
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ce == 0 {
		goto i
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(jI) | int64(int32(uint32(e0)>>19)&192<<(uint(cd)%32)))
	cd = cd + 2
	ce = ce - 1
	goto cO
cP:
	ks = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ks
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8483587, c+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	goto cP
j:
	kr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = bJ + 4
	ak = kr
	F = F + 1
	bK = bK + 20
	goto cG
n:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = ch
	if al == 0 {
		goto cR
	}
	U = *(*int32)(unsafe.Add(a, uint32(al)+8))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if kh&64 != 0 {
		ci = U
		goto K
	}
	ki = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ki + 1
	ci = U
K:
	m.StepsLeft = b - 1
	kj = Fn4756(m, p, f, t)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = lT
	if kj != 0 {
		goto cS
	}
	e6 = 0
cT:
	m.StepsLeft = b - 1
	V = Fn755(m, p, f, c+544, b8|e6|256, ci, c+8)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if t != 0 {
		goto cU
	}
cV:
	if am == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4705(m, V+16, am, 0, 8, 32)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.StepsLeft = b - 1
	kp = Fn242(m, ko, 8493484, 8, 0)
	a = m.M
	b = m.StepsLeft
	if kp == 0 {
		goto j
	}
	kq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = kq | 268435456
	goto j
L:
	if b8&128 != 0 {
		goto cQ
	}
	ch = 1
	goto n
cW:
	fG = *(*int64)(unsafe.Add(a, uint32(o+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fG
	m.StepsLeft = b - 1
	kd = Fn4658(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kf
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8530932, c+32)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	kb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kb
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527518, c - -64)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8389292, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8433793, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8434436, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	fF = *(*int64)(unsafe.Add(a, uint32(o+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fF
	m.StepsLeft = b - 1
	j4 = Fn4658(m, c+112, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j6
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8530825, c+96)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8483341, 0)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8483382, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8518517, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8439140, 0)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8527575, c+144)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8531090, c)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+24))
	am = *(*int32)(unsafe.Add(a, uint32(s)+20))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+28))
	iL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	f = Fn4648(m, iL+8)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	iN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, _consts[16])) = iN
	m.StepsLeft = b - 1
	iO = Fn4666(m, f)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO != 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	ei = Fn4716(m, f)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if bL != int32(uint32(ei)>>4)-3 {
		goto c3
	}
	iR = *(*int32)(unsafe.Add(a, _consts[7]))
	bM = *(*int32)(unsafe.Add(a, uint32(iR)+88))
	if f == bM {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if ao == iS {
		goto c5
	}
c6:
	if ao != 20 {
		goto P
	}
	bS = f + 16
	bT = 8441550
	eo = 20
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ep == eq {
		goto c8
	}
	es = ep - eq
c9:
	if es != 0 {
		goto P
	}
	iT = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(iT)
P:
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if et&16384 != 0 {
		goto c2
	}
	eu = 16
	ap = s + eu
	bV = an & eu
	if bV != 0 {
		goto da
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iW != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(iZ)
	aq = 63
Q:
	P = an & 7335
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if i0&64 == 0 {
		goto dc
	}
dd:
	o = x + bK
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bW
	bX = o + 4
	*(*int64)(unsafe.Add(a, uint32(bX))) = 0
	if al == bW {
		bY = bW
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, uint32(al)+8))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if i2&64 != 0 {
		bY = Q
		goto R
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3 + 1
	bY = Q
R:
	ey = base.B2i32(t|P != 0)
	*(*int32)(unsafe.Add(a, uint32(o+16))) = bY
	if am != 0 {
		goto de
	}
df:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+583)) = uint8(bZ)
	if G == bZ {
		b1 = bZ
		goto S
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+600)))
	i7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i7 | 256
	eA = 0
	if i5 != 0 {
		goto dg
	}
	R = eA
dh:
	eB = base.B2i32(ey == eA) & base.B2i32(R == 1)
	m.StepsLeft = b - 1
	Fn4765(m, c+544, G, eB, c+583)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	lR = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(bX))) = lR
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+583)))
	if b0 != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3095(m, g)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = H
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513786, c+128)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if eC&64 != 0 {
		goto k
	}
	jb = *(*int32)(unsafe.Add(a, uint32(H)))
	eD = jb - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto k
	}
	if eC&128 != 0 {
		goto di
	}
	m.StepsLeft = b - 1
	Fn4827(m, H)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
k:
	eE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if eE&16384 != 0 {
		goto c1
	}
	if eE&131072 != 0 {
		goto c0
	}
	if eB|base.B2i32(R == 0)|base.B2i32(R == 11) != 0 {
		b1 = b0
		goto S
	}
	lS = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = lS
	m.StepsLeft = b - 1
	jd = Fn4755(m, c+120, bI)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd == 0 {
		goto cZ
	}
	b1 = b0
S:
	if base.B2i32(E == -1)|base.B2i32(uint32(E) <= uint32(bL)) != 0 {
		ar = aq
		goto T
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if jf != 1 {
		ar = aq
		goto T
	}
	if b1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	I = Fn3095(m, g)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ai+E<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jj
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8439242, c+80)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if eF&64 != 0 {
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(I)))
	eG = jl - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto l
	}
	if eF&128 != 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	Fn4827(m, I)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
l:
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(jn)
	m.StepsLeft = b - 1
	Fn4547(m, bI)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ar = 63
T:
	eH = 0
	m.StepsLeft = b - 1
	as = Fn4673(m, eH, ar, eH, c+584)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ei
	eI = 8
	*(*uint8)(unsafe.Add(a, uint32(as)+27)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = F
	eJ = o + eI
	jq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if t|P != 0 {
		goto dk
	}
	eK = 0
dl:
	eL = jq | (an<<22&33554432 | bV<<23 | eK)
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL
	if ar == 63 {
		goto dm
	}
dn:
	if ey == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[91]))
	p = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if p == 0 {
		goto N
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if jr == 11 {
		goto do
	}
	eP = 1
dp:
	if base.B2i32(eP == 0) == 0 {
		goto N
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if jt&64 != 0 {
		goto M
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ju&1 != 0 {
		goto M
	}
	if bV != 0 {
		goto cY
	}
	eQ = p + 88
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR == 0 {
		goto dq
	}
	b3 = eR
dr:
	b4 = *(*int32)(unsafe.Add(a, uint32(eQ)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(b4+(jx|b3)<<2)))
	if eS == -1 {
		goto U
	}
	b5 = eS + b4
	eT = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if eT == f {
		b7 = b5
		goto V
	}
	at = b5
	au = eT
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if base.B2i32(au == 0)|base.B2i32(jy != b3) != 0 {
		goto W
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eU != jz {
		goto W
	}
	m.StepsLeft = b - 1
	jA = Fn6380(m, au+16, f+16, eU)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		b7 = at
		goto V
	}
W:
	eV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if eV == -1 {
		goto U
	}
	b6 = eV + b4
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if eW != f {
		at = b6
		au = eW
		goto ds
	}
	b7 = b6
V:
	eX = b7
dt:
	if eX != 0 {
		goto cX
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if jB&16 != 0 {
		goto cW
	}
	if an&128 == 0 {
		goto du
	}
	b8 = P
dv:
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 0
	if G != 0 {
		goto dw
	}
	if t == 0 {
		goto L
	}
	ch = 0
	goto n
c5:
	ej = 16
	bN = 0
	if ao == bN {
		bR = bN
		goto X
	}
	bO = f + ej
	bP = bM + ej
	ek = ao
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if el == em {
		goto dy
	}
	bR = el - em
X:
	if bR == 0 {
		goto O
	}
	goto c6
dy:
	bQ = 1
	en = ek - bQ
	if en != 0 {
		bO = bO + bQ
		bP = bP + bQ
		ek = en
		goto dx
	}
	bR = bN
	goto X
c8:
	bU = 1
	er = eo - bU
	if er != 0 {
		bS = bS + bU
		bT = bT + bU
		eo = er
		goto c7
	}
	es = 0
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = et | 16384
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ev)
	iU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if iU == ev {
		aq = 164
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8477757, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
db:
	iX = 11294984
	ew = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ew | 320
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(ex)
	m.StepsLeft = b - 1
	Fn4681(m, bI, ap, ex)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = ew
	aq = 64
	goto Q
dc:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i1 + 1
	goto dd
de:
	if t|P != 0 {
		goto dz
	}
	ez = 0
dA:
	m.StepsLeft = b - 1
	Fn4705(m, g+32, am, F, 32, ez)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto df
dz:
	ez = 8
	goto dA
dg:
	R = i6
	goto dh
di:
	m.StepsLeft = b - 1
	Fn6405(m, H)
	a = m.M
	b = m.StepsLeft
	goto k
dj:
	m.StepsLeft = b - 1
	Fn6405(m, I)
	a = m.M
	b = m.StepsLeft
	goto l
dk:
	eK = 268435456
	goto dl
dm:
	if G != 0 {
		goto dB
	}
	eM = 1022
dC:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = eM
	goto dn
dB:
	eM = eL
	goto dC
do:
	eO = 11
	m.StepsLeft = b - 1
	js = Fn4594(m, eN+16, eO, 8409324, eO)
	a = m.M
	b = m.StepsLeft
	eP = js
	goto dp
dq:
	m.StepsLeft = b - 1
	jv = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b3 = jw
	goto dr
U:
	eX = 0
	goto dt
du:
	jC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b8 = int32(uint32(jC)>>9)&128 | P
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4706(m, c+544, G)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = fE
	if base.B2i32(fE&144115183780888576 != 0)|t != 0 {
		ch = 0
		goto n
	}
	goto L
cI:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak - 1
	goto cJ
dD:
	cf = ai
	cg = 0
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(cg) < uint32(jJ) {
		goto dF
	}
	jX = *(*int32)(unsafe.Add(a, _consts[91]))
	cj = jX
	goto z
i:
	goto dD
cK:
	S = ca
	goto cL
cN:
	jF = *(*int32)(unsafe.Add(a, uint32(g)))
	jG = *(*int32)(unsafe.Add(a, uint32(cb)))
	eZ = cc + 2
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(jF) | int64(int32(uint32(jG)>>19)&192<<(uint(eZ)%32)))
	cb = cb + 20
	cc = eZ
	goto cM
dF:
	aw = *(*int32)(unsafe.Add(a, uint32(cf)))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	if e1&7335 == 0 {
		goto dG
	}
dH:
	jL = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, _consts[16])) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	T = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = T
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(jN)
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if jO&64 != 0 {
		goto dI
	}
	jP = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = jP + 1
	e2 = 262
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = e2
	jQ = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(jQ)
	m.StepsLeft = b - 1
	jR = Fn4716(m, T)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = jR
	e3 = 0
	m.StepsLeft = b - 1
	jT = Fn4673(m, e3, e1&8+24, e3, c+584)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[91]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	*(*int32)(unsafe.Add(a, uint32(e4)+56)) = e5 + 12
	*(*int32)(unsafe.Add(a, uint32(jT)+16)) = e5
	m.StepsLeft = b - 1
	jV = Fn4751(m, c+544)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
dK:
	cf = cf + 4
	cg = cg + 1
	goto dE
dG:
	jK = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if jK == 0 {
		goto dK
	}
	goto dH
dI:
	e2 = 6
	goto dJ
cR:
	ci = 0
	goto K
cS:
	e6 = 512
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn4757(m, V, f, G, t)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto cV
bt:
	e8 = E
	goto bu
bv:
	e9 = E
	goto bw
aW:
	kC = *(*int32)(unsafe.Add(a, _consts[92]))
	if kC == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	if kD == 11 {
		goto dL
	}
	fc = 1
dM:
	if fc == 0 {
		goto dN
	}
	kF = *(*int32)(unsafe.Add(a, _consts[91]))
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if kG != 10 {
		goto o
	}
	fe = fd + 16
	ff = 8409336
	if fe == ff {
		goto dO
	}
	ck = fe
	cl = ff
	cm = 10
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm == 0 {
		goto dQ
	}
	cn = 1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[96]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+uint32(_consts[96]))))
	if fg == fh {
		ck = ck + cn
		cl = cl + cn
		cm = cm - cn
		goto dP
	}
	co = fg - fh
Y:
	if co != 0 {
		goto o
	}
	fi = 8505154
dR:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, fi, 0)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4766(m)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kL = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = 139
	*(*uint8)(unsafe.Add(a, uint32(kL)+24)) = uint8(kN)
	goto aX
dL:
	fb = 11
	m.StepsLeft = b - 1
	kE = Fn4594(m, fa+16, fb, 8409324, fb)
	a = m.M
	b = m.StepsLeft
	fc = kE
	goto dM
dN:
	fi = 8505107
	goto dR
dO:
	co = 0
	goto Y
dQ:
	co = 0
	goto Y
dS:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[16])) = lN
	m.StepsLeft = b - 1
	Fn4656(m, h, d, 1)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	lL = *(*int32)(unsafe.Add(a, _consts[92]))
	if lL != 0 {
		goto dU
	}
	fB = 8451407
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8478008, c+160)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	lJ = *(*int32)(unsafe.Add(a, _consts[92]))
	if lJ != 0 {
		goto dX
	}
	fA = 8451407
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fA
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8478096, c+176)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = W
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487295, c+192)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = 0
	if base.B2i32(fu&536870912 == cD)|base.B2i32(fu&8192 == cD) == cD {
		goto dZ
	}
d0:
	m.StepsLeft = b - 1
	Fn4700(m, X)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch lc - 69 {
	case 0, 3:
		goto d1
	default:
	}
d:
	if y == 70 {
		goto d2
	}
	if l2 != 0 {
		goto d3
	}
	ll = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = d
	m.StepsLeft = b - 1
	lm = Fn4436(m, ll, h, c+584)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto dS
	}
d4:
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[16])) = lo
	m.StepsLeft = b - 1
	Fn4710(m, 0)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4671(m, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	lr = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	Fn162(m, lr)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4639(m, c+488)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = 11294888
	lv = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = lv - 1
	if l2 != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4655(m, d, h)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
aa:
	if h == 0 {
		goto p
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if lF&64 != 0 {
		goto p
	}
	lG = *(*int32)(unsafe.Add(a, uint32(h)))
	fz = lG - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, _consts[92])) = fI
	*(*int32)(unsafe.Add(a, _consts[91])) = cF
	m.G0 = c + 608
	m.StepsLeft = b
	return d
A:
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if k1 != 72 {
		X = q
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(k2))))
	if k3 == 278 {
		X = q
		goto e
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if k4&32 != 0 {
		goto d5
	}
d6:
	m.StepsLeft = b - 1
	ft = Fn572(m, 278, q)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ft
	X = ft
	goto e
d7:
	m.StepsLeft = b - 1
	Fn4463(m, c+440)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto A
aY:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+460))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+456))
	cp = kP * 24
	cq = fj
	cr = fj + 20
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp == 0 {
		goto d7
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if kQ != 0 {
		goto d9
	}
ea:
	cs = 24
	cp = cp - cs
	cq = cq + cs
	cr = cr + cs
	goto d8
d9:
	kR = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 1
	m.StepsLeft = b - 1
	Fn4715(m, kR, c+584, 2)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto ea
a0:
	fm = fl
	goto a1
a3:
	kU = *(*int32)(unsafe.Add(a, uint32(fk)+80))
	cw = *(*int32)(unsafe.Add(a, uint32(kU+cv)))
	if cw == W {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cx == kV {
		goto eb
	}
ec:
	cu = cu - 1
	cv = cv + 4
	goto a2
eb:
	cy = 0
	if cx == cy {
		cC = cy
		goto ab
	}
	cz = cw + 16
	cA = W + 16
	fn = cx
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if fo == fp {
		goto ee
	}
	cC = fo - fp
ab:
	if cC == 0 {
		goto Z
	}
	goto ec
ee:
	cB = 1
	fq = fn - cB
	if fq != 0 {
		cz = cz + cB
		cA = cA + cB
		fn = fq
		goto ed
	}
	cC = cy
	goto ab
a4:
	fr = 20
	goto a5
a6:
	fs = 5
	goto a7
d5:
	k5 = *(*int32)(unsafe.Add(a, _consts[91]))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+28))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6-10))))
	if k7&2 != 0 {
		X = q
		goto e
	}
	goto d6
dZ:
	k9 = *(*int32)(unsafe.Add(a, _consts[91]))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(la-12)))
	if fv&16384 != 0 {
		goto dW
	}
	if fv&131072 != 0 {
		goto dT
	}
	goto d0
d1:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ld&16 == 0 {
		goto d
	}
	le = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if le != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+492))
	lf = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lf == 0 {
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	if fw == 0 {
		goto d
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	fx = lg + fw*28
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(fx-4))))
	if lh != 142 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	*(*int32)(unsafe.Add(a, uint32(fx-12))) = fy
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = fy + 8
	goto d
d3:
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, _consts[16])) = lx
	m.StepsLeft = b - 1
	Fn4710(m, 0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4671(m, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	Fn162(m, lA)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4639(m, c+488)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = 11294888
	lE = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = lE - 1
	goto aa
d2:
	li = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, _consts[16])) = li
	lj = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	Fn733(m, lj, d, h, 64)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto d4
dX:
	fA = 8497057
	goto dY
dU:
	fB = 8497057
	goto dV
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bS, d, p, ay, bT, f, bU, y, az, z, bV, A, bW, bX, aA, bY int32
	var aB, aC, aD, bZ, B, aE, C, b0, D, b1, b2, aF, b3, aG, aH, aI int32
	var b4, E, aJ, F, b5, G, b6, b7, aK, b8, aL, aM, aN, aO, b9, ca int32
	var cb, aP, H, aQ, q, I, aR, aS, cc, J, cd, ce, r, aT, K, aU int32
	var aV, cf, L, s, N, aW, O, cg, P, ch, ci, aX, cj, aY, aZ, a0 int32
	var ck, cl, Q, cm, R, cn, S, co, cp, cq, T, a1, cr, cs, a2, ct int32
	var cu, cv, a3, l, n, cw, a4, a5, U, V, a6, a7, cx, cy, a8, t int32
	var a9, u, ba, W, X, e, Y, bb, cz, cA, i, bc, bd, Z, be, aa int32
	var cB, ab, cC, cD, bf, cE, bg, bh, bi, cF, cG, bj, ac, ad, bk, h int32
	var g, o, bl, cH, cI, cJ, cK, cL, cM, cN, cO, j, bm, k, cP, bn int32
	var ae, cQ, bo, af, cR, bp, ag, cS, bq, ah, cT, br, ai, cU, bs, bt int32
	var cV, aj, bu, cW, bv, bw, v, cX, ak, cY, cZ, bx, c0, w, c1, by int32
	var al, bz, am, c2, an, c3, c4, bA, c5, bB, bC, bD, c6, c7, ao, c8 int32
	var bE, c9, da, db, dc, dd, de, df, dg, x, dh, di, bF, dj, bG, dk int32
	var dl, dm, ap, dn, aq, do, ar, dp, dq, dr, as, bH, ds, dt, at, du int32
	var bI, dv, au, dw, dx, bJ, dy, bK, dz, dA, dB, av, bL, aw, dC, ax int32
	var dD, dE, bM, dF, bN, bO, bP, dG, bQ, dH, c int32
	var bR float64
	_, _, _, _, _, _, _, _, _ = bW, b1, b6, ch, co, cC, c3, dp, dD
	bS = m.G0
	d = bS - 32
	m.G0 = d
	p = -1
	ay = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	if bT != 0 {
		c = p
		goto a
	}
	f = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bU - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto e
	case 7:
		goto w
	default:
	case 9:
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 8
	if l2&512 == 0 {
		c = p
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = bL + 4
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aw) < uint32(dC) {
		bN = av
		bO = bL
		bP = aw
		goto z
	}
	ax = aw
A:
	m.StepsLeft = b - 1
	dD = Fn4905(m, l0, ax, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = bM
	bO = dF
	bP = ax
z:
	*(*int32)(unsafe.Add(a, uint32(bN+bO)+16)) = 1819047278
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = bP
	c = p
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	c = bQ
	goto a
x:
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	f = dB + 8
	goto p
e:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if bI&65280 != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	au = Fn5243(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dx == 0 {
		c = au
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = dy - 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bK != 0 {
		c = au
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, dz)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	c = au
	goto a
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	if l != n {
		goto D
	}
	e = a3
	Y = l
E:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+19)))
	if cz&64 != 0 {
		goto F
	}
	i = 0
G:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if bc&128 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc | 128
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
	bj = Y + 44
	ac = 8475999
	ad = 13
	bk = 0
	h = 5381
	g = bk
	o = bk
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = ad + o
	if 8 <= uint32(bl) {
		goto J
	}
	k = ac - o
	switch bl - 1 {
	case 0:
		goto K
	case 1:
		br = h
		ai = k
		goto g
	case 2:
		goto L
	case 3:
		bp = h
		ag = k
		goto h
	case 4:
		goto M
	case 5:
		bn = h
		ae = k
		goto i
	case 6:
		goto N
	default:
		aj = h
	}
O:
	bu = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bv = bu + (cW|aj)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == -1 {
		goto Q
	}
	v = bw + bu
	cX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if cX != aj|-2147483648 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ak == 0 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cY != ad {
		goto c
	}
	m.StepsLeft = b - 1
	cZ = Fn6380(m, ak+16, ac, ad)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		bx = v
		goto j
	}
c:
	bv = v + 12
	goto P
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	m.StepsLeft = b - 1
	cu = Fn5240(m, l0, a2+16, ct, l2, l3)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	c = cu
	goto a
u:
	bR = *(*float64)(unsafe.Add(a, uint32(f)))
	if uint64(base.I64_reinterpret_f64(bR)&9223372036854775807) <= 9218868437227405311 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 7
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cm + 1
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(R) < uint32(cn) {
		T = R
		a1 = Q
		goto T
	}
	S = R
U:
	m.StepsLeft = b - 1
	co = Fn4905(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = S
	a1 = cq
T:
	cr = 48
	*(*uint8)(unsafe.Add(a, uint32(T+a1+15))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = T
	c = 0
	goto a
t:
	aP = d + 31
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H < 0 {
		goto V
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(ce)
	r = H
	aT = aP
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = aT - 1
	aU = 10
	aV = base.I32_div_u_s(r, aU)
	cf = r - aV*aU | 48
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cf)
	if 9 < uint32(r) {
		r = aV
		aT = K
		goto W
	}
	L = K
X:
	s = aP - L
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto Y
	}
	P = s
Z:
	m.StepsLeft = b - 1
	ch = Fn4905(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = aX
	aZ = P
	a0 = cj
aa:
	if s != 0 {
		goto ab
	}
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aZ
	c = 0
	goto a
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = aJ + 5
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(b5) {
		aL = E
		aM = aJ
		aN = F
		goto ae
	}
	G = F
af:
	m.StepsLeft = b - 1
	b6 = Fn4905(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = aK
	aM = b8
	aN = G
ae:
	aO = aL + aM
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+20)) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aN
	c = 0
	goto a
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto ag
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aE + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(b0) {
		aG = B
		aH = aE
		aI = C
		goto ah
	}
	D = C
ai:
	m.StepsLeft = b - 1
	b1 = Fn4905(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = aF
	aH = b3
	aI = D
ah:
	*(*int32)(unsafe.Add(a, uint32(aG+aH)+16)) = 1702195828
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = aI
	c = 0
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto aj
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = az + 4
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bV) {
		aB = y
		aC = az
		aD = z
		goto ak
	}
	A = z
al:
	m.StepsLeft = b - 1
	bW = Fn4905(m, l0, A, 0)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = aA
	aC = bY
	aD = A
ak:
	*(*int32)(unsafe.Add(a, uint32(aB+aC)+16)) = 1819047278
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = aD
	c = 0
	goto a
aj:
	A = 4
	goto al
b:
	m.StepsLeft = b
	return 0
ag:
	D = 4
	goto ai
ad:
	G = 5
	goto af
V:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aQ)
	q = aQ - H
	I = d + 30
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 10
	aS = base.I32_div_u_s(q, aR)
	cc = q - aS*aR | 48
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(cc)
	J = I - 1
	if 9 < uint32(q) {
		q = aS
		I = J
		goto am
	}
	cd = 45
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cd)
	L = J
	goto X
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aW + s
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(cg) {
		aY = N
		aZ = O
		a0 = aW
		goto aa
	}
	P = O
	goto Z
ab:
	base.MemoryCopy(m, aY+a0+16, L, s)
	goto ac
R:
	m.StepsLeft = b - 1
	Fn5241(m, l0, bR, l2)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	c = 0
	goto a
S:
	S = 1
	goto U
an:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	if dl&16 == 0 {
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(X)+308))
	if dm != 0 {
		ay = W + 48
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 11
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dn + 1
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(do) {
		as = aq
		bH = ap
		goto ap
	}
	ar = aq
aq:
	m.StepsLeft = b - 1
	dp = Fn4905(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bH = dr
ap:
	ds = 48
	*(*uint8)(unsafe.Add(a, uint32(as+bH+15))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = as
	c = p
	goto a
D:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cw&1 != 0 {
		goto ar
	}
	a8 = l
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = base.B2i32(t == n)
	if t == n {
		u = a9
		goto d
	}
	if t != 0 {
		a8 = t
		goto as
	}
	u = a9
d:
	ba = u
at:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ba == 0 {
		goto an
	}
	e = W
	Y = X
	goto E
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if a4 == 0 {
		goto au
	}
	a5 = a4 + 1
	U = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = a5 - 1
	a6 = 0
	a7 = base.B2i32(V != a6)
	if V == a6 {
		u = a7
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)+288))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+U)))
	if cy != n {
		a5 = V
		U = U + 4
		goto av
	}
	u = a7
	goto d
au:
	ba = 0
	goto at
F:
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	i = e + cA<<4 + 44
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	bd = -1
	if l2&512 == 0 {
		c = bd
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = be + 4
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(cB) {
		bg = Z
		bh = be
		bi = aa
		goto ax
	}
	ab = aa
ay:
	m.StepsLeft = b - 1
	cC = Fn4905(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = bf
	bh = cE
	bi = ab
ax:
	*(*int32)(unsafe.Add(a, uint32(bg+bh)+16)) = 1819047278
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = bi
	c = bd
	goto a
aw:
	ab = 4
	goto ay
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	w = 0
	m.StepsLeft = b - 1
	Fn3107(m, c0, e, Y, d, w, w, w, w)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if by == 0 {
		goto aA
	}
	if by != 8 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if da != e {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = db & -129
	m.StepsLeft = b - 1
	dc = Fn5243(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	x = dc
aB:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = di - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF == 0 {
		bQ = x
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dj&-1008 != 0 {
		c = x
		goto a
	}
	bG = x
aC:
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	c = bG
	goto a
J:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))))
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[124]))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))))
	j = 33
	bm = 8
	h = cH + (cI+(cJ+(cK+(cL+(cM+(cN+(cO+h*j)*j)*j)*j)*j)*j)*j)*j
	g = g + bm
	o = o - bm
	goto I
l:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	aj = cV + bs*33
	goto O
g:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bs = cU + br*33
	bt = ai + 1
	goto l
m:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	br = cT + bq*33
	ai = ah + 1
	goto g
h:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bq = cS + bp*33
	ah = ag + 1
	goto m
n:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bp = cR + bo*33
	ag = af + 1
	goto h
i:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bo = cQ + bn*33
	af = ae + 1
	goto n
N:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[126]))))
	bn = cP + h*33
	ae = ac - o + 1
	goto i
K:
	bs = h
	bt = k
	goto l
L:
	bq = h
	ah = k
	goto m
M:
	bo = h
	af = k
	goto n
j:
	goto az
Q:
	bx = 0
	goto j
aA:
	if l2&512 != 0 {
		goto aD
	}
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 & -129
	ao = -1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE == 0 {
		bQ = ao
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c9&-1008 == 0 {
		bG = ao
		goto aC
	}
	c = ao
	goto a
aD:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		goto aF
	}
	bz = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = bz + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(am) < uint32(c2) {
		bB = bz
		bC = am
		bD = al
		goto aG
	}
	an = am
aH:
	m.StepsLeft = b - 1
	c3 = Fn4905(m, l0, an, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = c5
	bC = an
	bD = bA
aG:
	*(*int32)(unsafe.Add(a, uint32(bB+bD)+16)) = 1819047278
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = bC
	goto aE
aF:
	an = 4
	goto aH
k:
	m.StepsLeft = b - 1
	de = Fn5242(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dg & -129
	x = de
	goto aB
ao:
	ar = 1
	goto aq
B:
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dv + 1
	goto C
y:
	ax = 4
	goto A
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dS, i, dT, l, cg, dU, ch, dV, X, aT, Y, aU, ci, cj, dW int32
	var ck, cl, dX, cm, Z, aa, ab, aV, cn, aW, dY, dZ, d0, co, aX, j int32
	var d1, cp, d2, d3, aY, d4, d5, aZ, a0, cq, a1, d6, a2, d7, d8, cr int32
	var d9, cs, ct, cu, ea, a3, eb, a4, ec, a5, ed, ee, ef, a6, cv, eg int32
	var eh, ei, a7, cw, a8, a9, ej, ek, ac, cx, el, em, en, cy, eo, ep int32
	var eq, cz, er, es, et, eu, cA, cB, ba, ev, bb, cC, bc, ew, bd, ex int32
	var ey, cD, ez, cE, cF, cG, eA, eB, be, eC, bf, eD, bg, cH, cI, cJ int32
	var cK, eE, eF, eG, bh, eH, bi, eI, bj, eJ, eK, eL, bk, cL, eM, eN int32
	var bl, eO, eP, eQ, bm, cM, eR, eS, eT, eU, eV, cN, cO, bn, eW, bo int32
	var eX, bp, eY, eZ, e0, cP, bq, e1, e2, cQ, ad, e3, e4, e5, w, x int32
	var y, br, bs, ae, cR, C, af, cS, bt, bu, cT, bv, e6, bw, e7, e8 int32
	var cU, e9, cV, cW, cX, fa, ag, fb, fc, cY, cZ, c0, ah, ai, G, aj int32
	var bx, c1, fd, by, fe, bz, c2, bA, c3, ff, bB, fg, Q, ak, al, fh int32
	var fi, fj, am, bC, bD, R, fk, an, fl, fm, fn, fo, c, D, k, p int32
	var v, e, n, H, d, E, c4, u, I, z, bE, J, F, K, S, fp int32
	var c5, c6, c7, fq, fr, T, A, L, q, N, fs, c8, ft, fu, fv, fw int32
	var fx, c9, ao, fy, fz, fA, fB, fC, fD, fE, fF, fG, da, fH, fI, db int32
	var ap, bF, fJ, fK, fL, fM, fN, fO, dc, fP, fQ, dd, bG, fR, bH, de int32
	var bI, fS, bJ, fT, fU, df, fV, dg, dh, di, fW, fX, fY, bK, fZ, bL int32
	var f0, bM, f1, f2, f3, bN, dj, f4, f5, dk, aq, bO, dl, dm, f6, bP int32
	var f7, f8, ar, dn, bQ, do, dp, f9, bR, as, bS, dq, bT, ga, bU, gb int32
	var gc, dr, gd, ds, dt, du, ge, bV, gf, bW, gg, bX, gh, gi, gj, dv int32
	var bY, gk, dw, dx, dy, gl, at, au, bZ, gm, b0, gn, b1, dz, gp, dA int32
	var dB, dC, b2, dD, gq, gr, gs, dE, b3, dF, dG, gt, gu, gv, dH, dI int32
	var gw, gx, dJ, gy, gz, dK, gA, b4, gB, b5, gC, b6, gD, gE, gF, b7 int32
	var dL, gG, gH, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, r, O, B, o, U, s, aN, aO, aP, dM, dN int32
	var gI, aQ, gJ, gK, dO, gL, gM, P, dP, gN, b8, gO, dQ, gP, b9, gQ int32
	var V, aR, gR, gS, gT, ca, aS, cb, gU, W, gV, gW, dR, cc, cd, ce int32
	var gX, cf, gY, t, gZ, g, h int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, ed, ex, eJ, eO, eY, e7, fh, fT, f1, gb, gh, gq, gD, gR
	f = 0
	dS = m.G0
	i = dS - 48
	m.G0 = i
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if dT == 7 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if d1 != 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(cp)+100))
	if d2 != 0 {
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	if d3 != 253 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(aY)+280))
	if d4 != 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1073741823 < uint32(d5) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aZ&32 != 0 {
		goto H
	}
	if aZ&64 == 0 {
		goto I
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 == 0 {
		goto K
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = eb + 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(ec) {
		a6 = a4
		cv = a3
		goto L
	}
	a5 = a4
M:
	m.StepsLeft = b - 1
	ed = Fn4905(m, l0, a5, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = a5
	cv = ef
L:
	eg = 123
	*(*uint8)(unsafe.Add(a, uint32(a6+cv+15))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = a6
	ei = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ei + 1
	a7 = l2 & 512
	cw = 0
	a8 = cw
	a9 = cw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if a8 < ej {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bg+cH+15))))
	if cI == 44 {
		goto P
	}
Q:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cJ&64 == 0 {
		goto R
	}
S:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eE < cK {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cK - 1
	if cI == 44 {
		goto V
	}
W:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == 0 {
		goto X
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = eH + 1
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(eI) {
		bk = bi
		cL = bh
		goto Y
	}
	bj = bi
Z:
	m.StepsLeft = b - 1
	eJ = Fn4905(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = bj
	cL = eL
Y:
	eM = 125
	*(*uint8)(unsafe.Add(a, uint32(bk+cL+15))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = bk
	g = 0
	h = i
b:
	m.G0 = h + 48
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	Fn4547(m, t)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g = -1
	h = t
	goto b
h:
	m.StepsLeft = b - 1
	Fn4465(m, e)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	t = cf
	goto c
i:
	m.StepsLeft = b - 1
	Fn4465(m, cd)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	g = cc
	h = ce
	goto b
n:
	if c0 == 0 {
		goto aa
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		goto ab
	}
	bA = 1
	c3 = 123
	ff = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = ff + bA
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bB) < uint32(fg) {
		am = bB
		bC = bz
		bD = c3
		R = bA
		goto o
	}
	Q = bB
	ak = c3
	al = bA
j:
	m.StepsLeft = b - 1
	fh = Fn4905(m, l0, Q, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Q
	bC = fj
	bD = ak
	R = al
o:
	*(*uint8)(unsafe.Add(a, uint32(am+bC+15))) = uint8(bD)
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = am
	an = 1
	fl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fl + an
	if G == 0 {
		r = l0
		O = l2
		B = l3
		o = ah
		U = ai
		s = i
		aN = aj
		aO = R
		aP = an
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if fm == 0 {
		r = l0
		O = l2
		B = l3
		o = ah
		U = ai
		s = i
		aN = aj
		aO = R
		aP = an
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	c = l0
	D = l1
	k = l2
	p = l3
	v = fo
	e = ah
	n = ai
	H = G
	d = i
	E = i + 47
	c4 = f
	u = aj
	I = i + 46
	z = R
	bE = fn
	J = an
	F = l2 & 512
	K = l2 & -33
	S = f
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE != 0 {
		goto ad
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b1+dz+15))))
	if gp != 44 {
		r = c
		O = k
		B = p
		o = e
		U = n
		s = d
		aN = u
		aO = z
		aP = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dz - 1
	r = c
	O = k
	B = p
	o = e
	U = n
	s = d
	aN = u
	aO = z
	aP = 0
k:
	if aN != 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dM&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dM & -97
p:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	gI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dN <= gI {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
	if O&512 != 0 {
		goto q
	}
	aQ = -1
	if o == 0 {
		g = aQ
		h = s
		goto b
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gJ&64 != 0 {
		g = aQ
		h = s
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	dO = gK - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO == 0 {
		cc = aQ
		cd = o
		ce = s
		goto i
	}
	g = aQ
	h = s
	goto b
ae:
	cZ = 0
	c0 = w
	ah = x
	ai = cZ
	G = cZ
	aj = 1
	goto n
r:
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bt&32 != 0 {
		goto af
	}
	if bt&64 == 0 {
		goto ag
	}
ah:
	c0 = cR
	ah = C
	ai = af
	G = cS
	aj = 0
	goto n
l:
	cR = br
	C = bs
	af = ae
	cS = ae
	goto r
d:
	if y == 0 {
		goto ae
	}
	br = w
	bs = x
	ae = y
	goto l
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&16 != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if cg == 0 {
		br = f
		bs = f
		ae = l
		goto l
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dU&4 != 0 {
		goto aj
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Z = dX * 24
	aa = cm + 20
	ab = f
	aV = cm
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 0
	aW = base.B2i32(Z != cn)
	if Z == cn {
		w = aW
		x = f
		y = l
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if dY != 0 {
		goto al
	}
	co = ab
am:
	aX = 24
	Z = Z - aX
	aa = aa + aX
	ab = co
	aV = aV + aX
	goto ak
ai:
	w = 1
	x = f
	y = l
	goto d
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cg == ch {
		br = f
		bs = f
		ae = l
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	X = ch << 4
	aT = dV
	Y = f
	aU = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 0
	cj = base.B2i32(X != ci)
	if X == ci {
		w = cj
		x = f
		y = l
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if dW != 0 {
		goto ao
	}
	ck = Y
ap:
	cl = 16
	X = X - cl
	aT = aT + cl
	Y = ck
	aU = aU + 1
	goto an
ao:
	if Y != aU {
		w = cj
		x = f
		y = l
		goto d
	}
	ck = Y + 1
	goto ap
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dZ != 0 {
		w = aW
		x = f
		y = l
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if d0 != ab {
		w = aW
		x = f
		y = l
		goto d
	}
	co = ab + 1
	goto am
e:
	cQ = 1
	m.StepsLeft = b - 1
	ad = Fn4341(m, l1, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+280))
	if e5 != 0 {
		cR = cQ
		C = ad
		af = j
		cS = ad
		goto r
	}
	w = cQ
	x = ad
	y = ad
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto aq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = cq + 4
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(d6) {
		cs = a0
		ct = a1
		cu = cq
		goto ar
	}
	a2 = a1
as:
	m.StepsLeft = b - 1
	d7 = Fn4905(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = a2
	cu = d9
ar:
	*(*int32)(unsafe.Add(a, uint32(cs+cu)+16)) = 1819047278
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = ct
	g = -1
	h = i
	goto b
aq:
	a2 = 4
	goto as
a:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aZ | 32
	goto J
K:
	a5 = 1
	goto M
f:
	a8 = a8 + 1
	a9 = a9 + 4
	goto N
s:
	eR = 58
	*(*uint8)(unsafe.Add(a, uint32(bm+cM+15))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = bm
	m.StepsLeft = b - 1
	Fn5244(m, l0, l2, 32)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eU = Fn5242(m, l0, cy, l2, l3)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if a7|base.B2i32(eU != -1) == 0 {
		goto at
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) < uint32(eX) {
		cP = bn
		bq = bo
		goto av
	}
	bp = bo
aw:
	m.StepsLeft = b - 1
	eY = Fn4905(m, l0, bp, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = e0
	bq = bp
av:
	e1 = 44
	*(*uint8)(unsafe.Add(a, uint32(cP+bq+15))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = bq
	goto f
t:
	m.StepsLeft = b - 1
	eO = Fn4905(m, l0, bl, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = bl
	cM = eQ
	goto s
u:
	bl = 1
	goto t
O:
	ek = *(*int32)(unsafe.Add(a, uint32(aY)+184))
	ac = *(*int32)(unsafe.Add(a, uint32(ek+a9)))
	if ac == 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if el == 0 {
		goto ax
	}
ay:
	en = *(*int32)(unsafe.Add(a, uint32(ac)))
	cy = j + en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if eo == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5244(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	er = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	m.StepsLeft = b - 1
	es = Fn5240(m, l0, cz+16, er, l2&-33, l3)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == -1 {
		goto az
	}
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = eC + 1
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(eD) {
		bm = bf
		cM = be
		goto s
	}
	bl = bf
	goto t
ax:
	em = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if em != 0 {
		goto f
	}
	goto ay
az:
	if a7 != 0 {
		goto aB
	}
aC:
	cA = -1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cB&64 != 0 {
		g = cA
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cB & -97
	g = cA
	h = i
	goto b
aD:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ev - 4
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bb == 0 {
		goto aE
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = cC + 2
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bc) < uint32(ew) {
		cE = bb
		cF = bc
		cG = cC
		goto aF
	}
	bd = bc
aG:
	m.StepsLeft = b - 1
	ex = Fn4905(m, l0, bd, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = bd
	cG = ez
aF:
	eA = 8738
	*(*uint16)(unsafe.Add(a, uint32(cE+cG)+16)) = uint16(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = cF
	goto aA
aB:
	eu = *(*int32)(unsafe.Add(a, _consts[8]))
	if eu == 0 {
		goto aD
	}
	goto aC
aE:
	bd = 2
	goto aG
P:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cH - 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cJ & -97
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	if a7 == 0 {
		g = -1
		h = i
		goto b
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5244(m, l0, l2, 10)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto W
X:
	bj = 1
	goto Z
at:
	cN = -1
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cO&64 != 0 {
		g = cN
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cO & -97
	g = cN
	h = i
	goto b
au:
	bp = 1
	goto aw
af:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bu == 0 {
		goto aH
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = cT + 4
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bv) < uint32(e6) {
		cV = bu
		cW = bv
		cX = cT
		goto aI
	}
	bw = bv
aJ:
	m.StepsLeft = b - 1
	e7 = Fn4905(m, l0, bw, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cV = cU
	cW = bw
	cX = e9
aI:
	*(*int32)(unsafe.Add(a, uint32(cV+cX)+16)) = 1819047278
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = cW
	ag = -1
	if C == 0 {
		g = ag
		h = i
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fb&64 != 0 {
		g = ag
		h = i
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	cY = fc - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY == 0 {
		cc = ag
		cd = C
		ce = i
		goto i
	}
	g = ag
	h = i
	goto b
aH:
	bw = 4
	goto aJ
ag:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bt | 32
	goto ah
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx == 0 {
		goto aK
	}
	c1 = 91
	fd = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	by = fd + 1
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fe) <= uint32(by) {
		Q = by
		ak = c1
		al = f
		goto j
	}
	am = by
	bC = bx
	bD = c1
	R = f
	goto o
aK:
	Q = 1
	ak = 91
	al = f
	goto j
ab:
	c2 = 1
	Q = c2
	ak = 123
	al = c2
	goto j
g:
	c = av
	D = aw
	k = ax
	p = ay
	v = aE
	e = az
	n = aA
	H = aB
	d = aC
	E = aD
	c4 = aF
	u = aG
	I = aH
	z = aI
	bE = bE - 1
	J = aJ
	F = aK
	K = aL
	S = aM
	goto ac
v:
	m.StepsLeft = b - 1
	gw = Fn5242(m, c, dI, k, p)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if F|base.B2i32(gw != -1) == 0 {
		goto aL
	}
	if dH != 0 {
		goto aM
	}
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4 == 0 {
		goto aO
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = gB + 1
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b5) < uint32(gC) {
		b7 = b5
		dL = b4
		goto aP
	}
	b6 = b5
aQ:
	m.StepsLeft = b - 1
	gD = Fn4905(m, c, b6, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6
	dL = gF
aP:
	gG = 44
	*(*uint8)(unsafe.Add(a, uint32(b7+dL+15))) = uint8(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = b7
	av = c
	aw = D
	ax = k
	ay = p
	az = e
	aA = n
	aB = H
	aC = d
	aD = E
	aE = L
	aF = q
	aG = u
	aH = I
	aI = z
	aJ = J
	aK = F
	aL = K
	aM = N
	goto g
w:
	gt = 58
	*(*uint8)(unsafe.Add(a, uint32(b3+dF+15))) = uint8(gt)
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = b3
	m.StepsLeft = b - 1
	Fn5244(m, c, k, 32)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	dH = dE
	dI = dG
	goto v
x:
	m.StepsLeft = b - 1
	gq = Fn4905(m, c, b2, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = dC
	b3 = b2
	dF = gs
	dG = dD
	goto w
y:
	dC = dA
	b2 = 1
	dD = dB
	goto x
ad:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if fp&4 != 0 {
		goto aR
	}
	c5 = v + 24
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if fq != 12 {
		T = c7
		A = v
		L = c5
		q = c6
		N = S
		goto z
	}
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	T = c7
	A = fr
	L = c5
	q = c6
	N = S
z:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if fs == 0 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c8
	if z == c8 {
		goto aS
	}
	if q != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn5244(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK == 0 {
		goto aU
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = fZ + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bL) < uint32(f0) {
		bN = bL
		dj = bK
		goto aV
	}
	bM = bL
aW:
	m.StepsLeft = b - 1
	f1 = Fn4905(m, c, bM, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = bM
	dj = f3
aV:
	f4 = 34
	*(*uint8)(unsafe.Add(a, uint32(bN+dj+15))) = uint8(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = bN
	if T < 0 {
		goto aX
	}
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(f8)
	ar = T
	dn = E
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = dn - 1
	do = 10
	dp = base.I32_div_u_s(ar, do)
	f9 = ar - dp*do | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(f9)
	if 9 < uint32(ar) {
		ar = dp
		dn = bQ
		goto aY
	}
	bR = bQ
aZ:
	as = E - bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS != 0 {
		goto a0
	}
	bU = as
a1:
	m.StepsLeft = b - 1
	gb = Fn4905(m, c, bU, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	gd = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = bU
	dt = dr
	du = gd
a2:
	if as != 0 {
		goto a3
	}
a4:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = ds
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		goto a5
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = gf + 1
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bW) < uint32(gg) {
		dv = bV
		bY = bW
		goto a6
	}
	bX = bW
a7:
	m.StepsLeft = b - 1
	gh = Fn4905(m, c, bX, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = gj
	bY = bX
a6:
	gk = 34
	*(*uint8)(unsafe.Add(a, uint32(dv+bY+15))) = uint8(gk)
	dw = 0
	dx = bY
	dy = A
a8:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gl)+12)) = dx
	at = dw
	au = dy
a9:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ == 0 {
		dA = at
		dB = au
		goto y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = gm + 1
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b0) < uint32(gn) {
		dE = at
		b3 = b0
		dF = bZ
		dG = au
		goto w
	}
	dC = at
	b2 = b0
	dD = au
	goto x
aR:
	T = S
	A = v
	L = v + 16
	q = c4
	N = S + 1
	goto z
aS:
	m.StepsLeft = b - 1
	Fn5244(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	dH = 0
	dI = A
	goto v
aT:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fv != 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fw == 0 {
		goto A
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if fx == 8 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
A:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if c9 != 13 {
		ap = A
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+5)))
	if fy&2 != 0 {
		goto ba
	}
bb:
	fB = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(D)))
	fD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.StepsLeft = b - 1
	fE = Fn777(m, fB, fC, fD, 1, d)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[10]))
	if fG == 0 {
		ap = fE
		goto B
	}
	if u != 0 {
		goto C
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if da&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = da & -97
C:
	if e == 0 {
		t = d
		goto c
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fH&64 != 0 {
		t = d
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	db = fI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		t = d
		goto c
	}
	cf = d
	goto h
B:
	bF = base.B2i32(c9 == 13)
	m.StepsLeft = b - 1
	Fn5244(m, c, k, 10)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, c, k, p)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	fM = Fn5240(m, c, q+16, fL, K, p)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != -1 {
		at = bF
		au = ap
		goto a9
	}
	if F != 0 {
		goto bc
	}
bd:
	if u != 0 {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dc&64 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dc & -97
D:
	if e == 0 {
		t = d
		goto c
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fP&64 != 0 {
		t = d
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dd = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd == 0 {
		cf = d
		goto h
	}
	t = d
	goto c
ba:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fA == 0 {
		av = c
		aw = D
		ax = k
		ay = p
		az = e
		aA = n
		aB = H
		aC = d
		aD = E
		aE = L
		aF = q
		aG = u
		aH = I
		aI = z
		aJ = J
		aK = F
		aL = K
		aM = N
		goto g
	}
	goto bb
be:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 0 {
		dA = bF
		dB = ap
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = fR - 4
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH == 0 {
		goto bf
	}
	de = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = de + 2
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bI) < uint32(fS) {
		dg = bI
		dh = bH
		di = de
		goto bg
	}
	bJ = bI
bh:
	m.StepsLeft = b - 1
	fT = Fn4905(m, c, bJ, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	fV = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = bJ
	dh = df
	di = fV
bg:
	fW = 8738
	*(*uint16)(unsafe.Add(a, uint32(dh+di)+16)) = uint16(fW)
	dw = bF
	dx = dg
	dy = ap
	goto a8
bc:
	fO = *(*int32)(unsafe.Add(a, _consts[8]))
	if fO == 0 {
		goto be
	}
	goto bd
bf:
	bJ = 2
	goto bh
aU:
	bM = 1
	goto aW
aX:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dk)
	aq = dk - T
	bO = I
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 10
	dm = base.I32_div_u_s(aq, dl)
	f6 = aq - dm*dl | 48
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(f6)
	bP = bO - 1
	if 9 < uint32(aq) {
		aq = dm
		bO = bP
		goto bi
	}
	f7 = 45
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(f7)
	bR = bP
	goto aZ
a0:
	dq = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = dq + as
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bT) < uint32(ga) {
		ds = bT
		dt = bS
		du = dq
		goto a2
	}
	bU = bT
	goto a1
a3:
	base.MemoryCopy(m, dt+du+16, bR, as)
	goto a4
a5:
	bX = 1
	goto a7
aL:
	if u != 0 {
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dJ&64 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dJ & -97
E:
	if e == 0 {
		t = d
		goto c
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gy&64 != 0 {
		t = d
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	dK = gz - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK == 0 {
		cf = d
		goto h
	}
	t = d
	goto c
aM:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto aN
aO:
	b6 = 1
	goto aQ
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = dN - 1
	if aP == 0 {
		goto bj
	}
bk:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if aO == 0 {
		goto bl
	}
	if P == 0 {
		goto bm
	}
	dQ = 125
	gP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b9 = gP + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(b9) < uint32(gQ) {
		ca = P
		aS = b9
		cb = dQ
		goto F
	}
	V = b9
	aR = dQ
m:
	m.StepsLeft = b - 1
	gR = Fn4905(m, r, V, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = gT
	aS = V
	cb = aR
F:
	*(*uint8)(unsafe.Add(a, uint32(ca+aS+15))) = uint8(cb)
	gU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(gU)+12)) = aS
	W = 0
	if o == W {
		g = W
		h = s
		goto b
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gV&64 != 0 {
		g = W
		h = s
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(o)))
	dR = gW - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		g = W
		h = s
		goto b
	}
	cc = W
	cd = o
	ce = s
	goto i
bj:
	m.StepsLeft = b - 1
	Fn5244(m, r, O, 10)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5245(m, r, O, B)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto bk
bl:
	if P == 0 {
		goto bn
	}
	dP = 93
	gN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b8 = gN + 1
	gO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(gO) <= uint32(b8) {
		V = b8
		aR = dP
		goto m
	}
	ca = P
	aS = b8
	cb = dP
	goto F
bn:
	V = 1
	aR = 93
	goto m
bm:
	V = 1
	aR = 125
	goto m
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, gr, c, gs, gt, P, gu, Q, gv, cK, R, gw, av, j, cL, cM int32
	var cN, cO, aw, cP, cQ, cR, ax, cS, cT, gx, q, r, ay, cU, az, gy int32
	var aA, gz, gA, cV, gB, cW, cX, cY, gC, cZ, S, aB, c0, aC, gD, aD int32
	var gE, gF, c1, gG, c2, c3, c4, c5, gH, aE, gI, aF, gJ, aG, gK, gL int32
	var gM, c6, aH, gN, gO, gP, aI, c7, aJ, gQ, aK, gR, s, aL, c8, aM int32
	var gS, aN, gT, gU, c9, gV, da, db, dc, dd, gW, gX, de, gY, gZ, aO int32
	var df, aP, g0, aQ, g1, g2, dg, g3, dh, di, dj, g4, g5, g6, aR, dk int32
	var aS, g7, aT, g8, g9, dl, ha, dm, dn, do, dp, hb, t, aU, dq, aV int32
	var hc, aW, hd, he, dr, hf, ds, dt, du, dv, hg, aX, dw, aY, hh, aZ int32
	var hi, hj, dx, hk, dy, dz, dA, dB, hl, hm, a0, dC, a1, hn, a2, ho int32
	var hp, dD, hq, dE, dF, dG, dH, hr, hs, a3, dI, a4, ht, a5, hu, hv int32
	var dJ, hw, dK, dL, dM, dN, hx, hy, hz, a6, a7, dO, a8, hA, a9, hB int32
	var hC, dP, hD, dQ, dR, dS, dT, hE, hF, hG, hH, dU, ba, dV, bb, hI int32
	var bc, hJ, hK, dW, hL, dX, dY, dZ, d0, hM, hN, bd, d1, be, hO, bf int32
	var hP, hQ, d2, hR, d3, d4, d5, d6, hS, hT, T, hU, d7, U, bg, d8 int32
	var bh, hV, bi, hW, hX, d9, hY, ea, eb, ec, ed, hZ, ee, h0, h1, h2 int32
	var V, h3, u, bj, ef, bk, h4, bl, h5, h6, eg, h7, eh, ei, ej, ek int32
	var h8, h9, ia, ib, ic, id, el, ie, bm, bn, ig, ih, ii, ij, ik, bo int32
	var em, bp, il, bq, im, in, en, io, eo, ep, eq, er, ip, iq, ir, is int32
	var it, iu, d, iv, iw, es, ix, et, iy, eu, ev, iz, iA, v, g, iB int32
	var iC, br, w, k, l, iD, bs, f, iE, iF, iG, iH, iI, iJ, iK, W int32
	var iL, X, iM, Y, iN, bt, n, ew, ex, ey, ez, bu, eA, eB, eC, bv int32
	var eD, eE, iO, x, y, bw, eF, bx, iP, by, iQ, iR, eG, iS, eH, eI int32
	var Z, eJ, eK, bz, aa, iT, iU, iV, eL, iW, eM, eN, eO, eP, ab, iX int32
	var iY, iZ, i0, eQ, i1, i2, i3, i4, i5, bA, i6, bB, i7, bC, i8, i9 int32
	var ja, bD, eR, jb, jc, eS, eT, jd, je, eU, jf, o, bE, bF, eV, bG int32
	var jg, bH, jh, ji, eW, jj, ac, eX, eY, eZ, jk, jl, e0, bI, ad, jm int32
	var jn, jo, e1, jp, e2, e3, e4, e5, ae, jq, jr, js, jt, e6, ju, jv int32
	var jw, jx, e7, jy, jz, e8, e9, jA, fa, jB, fb, jC, z, jD, jE, fc int32
	var jF, fd, A, jG, jH, fe, ff, fg, fh, bJ, jI, bK, jJ, bL, jK, jL int32
	var jM, fi, bM, jN, jO, jP, bN, B, bO, fj, bP, jQ, bQ, jR, jS, fk int32
	var jT, fl, fm, fn, fo, jU, jV, bR, bS, jW, bT, jX, bU, jY, jZ, j0 int32
	var fp, bV, j1, j2, j3, bW, C, bX, fq, bY, j4, bZ, j5, j6, fr, j7 int32
	var fs, ft, fu, fv, j8, j9, D, ka, kb, fw, kc, b0, E, kd, ke, fx int32
	var kf, af, kg, kh, ki, b1, ag, F, G, kj, fy, fz, kk, b2, b3, fA int32
	var ah, fB, kl, km, kn, b4, ai, ko, b5, fC, kp, kq, fD, kr, ks, kt int32
	var ku, b6, aj, p, kv, fE, fF, kw, ak, fG, al, kx, ky, kz, b7, am int32
	var kA, b8, fH, kB, b9, kC, ca, kD, cb, kE, kF, kG, cc, fI, kH, kI int32
	var kJ, fJ, cd, kK, ce, kL, cf, kM, kN, kO, fK, cg, kP, kQ, kR, fL int32
	var fM, kS, kT, kU, ch, an, kV, ci, fN, kW, kX, fO, kY, H, kZ, ao int32
	var k0, fP, k1, k2, cj, fQ, I, h, k3, k4, e, fR, k5, fS, k6, k7 int32
	var fT, k8, k9, ck, cl, la, fU, cm, fV, ap, aq, lb, fW, lc, ld, fX int32
	var cn, fY, co, fZ, le, J, cp, lf, cq, K, cr, f0, cs, lg, ct, lh int32
	var li, f1, lj, f2, f3, f4, f5, lk, ll, L, lm, ln, f6, lo, lp, lq int32
	var lr, cu, ar, i, ls, as, f7, lt, f8, lu, lv, f9, cv, lw, ga, lx int32
	var cw, cx, ly, gb, gc, cy, lz, cz, lA, cA, lB, lC, lD, cB, gd, lE int32
	var lF, lG, lH, at, ge, lI, cC, N, cD, gf, cE, lJ, cF, lK, lL, gg int32
	var lM, gh, gi, gj, gk, lN, cG, lO, cH, lP, cI, lQ, lR, lS, cJ, gl int32
	var lT, lU, O, lV, lW, gm, lX, lY, lZ, l4, l5, l6, gn, gp, l7 int32
	var l8, l9, ma, mb, mc, md, gq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gz, gE, gK, gR, gT, g1, g8, hd, hi, ho, hu, hB, hJ, hP, hW, h3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h5, im, iQ, iU, iY, i8, jh, jn, jr, jK, jR, jY, j5, kE, kM, k8
	_, _, _, _ = lh, lB, lK, lQ
	au = 0
	gr = m.G0
	c = gr - 416
	m.G0 = c
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if gs != 0 {
		goto S
	}
T:
	if l2 != 0 {
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI&1 != 0 {
		aJ = 8496289
		goto t
	}
	if aI&2 != 0 {
		aJ = 8407547
		goto t
	}
	if aI&268435456 != 0 {
		goto V
	}
	c7 = 8418044
W:
	aJ = c7
t:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579705, c+368)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
X:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	gR = base.B2i32(aK == 2)
	if aK == 2 {
		goto Y
	}
	s = 9
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL != 0 {
		goto aa
	}
	aN = s
ab:
	m.StepsLeft = b - 1
	gT = Fn4905(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = aN
	db = c9
	dc = gV
ac:
	if s != 0 {
		goto ad
	}
ae:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = da
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if gX != 1 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if de == 0 {
		goto u
	}
	gY = *(*int32)(unsafe.Add(a, uint32(de)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = gY
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8429249, c+352)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		goto af
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = df + 2
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(g0) {
		dh = aP
		di = df
		dj = aO
		goto ag
	}
	aQ = aP
ah:
	m.StepsLeft = b - 1
	g1 = Fn4905(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	dh = aQ
	di = g3
	dj = dg
ag:
	g4 = 8254
	*(*uint16)(unsafe.Add(a, uint32(di+dj)+16)) = uint16(g4)
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = dh
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if g6 != 0 {
		goto ai
	}
aj:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&1 != 0 {
		goto ak
	}
	if t&2 != 0 {
		goto al
	}
	if t&268435456 != 0 {
		goto am
	}
	if t&80 != 0 {
		goto an
	}
	a6 = t
ao:
	if a6&32 != 0 {
		goto ap
	}
	dU = a6
aq:
	if dU&65536 != 0 {
		goto ar
	}
as:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bd == 0 {
		goto at
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = d1 + 6
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(hO) {
		d3 = bd
		d4 = d1
		d5 = be
		goto au
	}
	bf = be
av:
	m.StepsLeft = b - 1
	hP = Fn4905(m, l0, bf, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hR = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = hR
	d5 = bf
au:
	d6 = d3 + d4
	hS = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(d6)+20)) = uint16(hS)
	hT = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = hT
	T = d5
k:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hU)+12)) = T
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg != 0 {
		goto aw
	}
	bi = U
ax:
	m.StepsLeft = b - 1
	hW = Fn4905(m, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hY = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = bi
	eb = d9
	ec = hY
ay:
	if U != 0 {
		goto az
	}
aA:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = ea
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ee != 0 {
		goto aB
	}
aC:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if h2&16 == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if V == 0 {
		goto v
	}
	h3 = base.B2i32(V == 6)
	if V == 6 {
		goto aD
	}
	u = 5
aE:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj != 0 {
		goto aF
	}
	bl = u
aG:
	m.StepsLeft = b - 1
	h5 = Fn4905(m, l0, bl, 0)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	h7 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	eh = bl
	ei = eg
	ej = h7
aH:
	if u != 0 {
		goto aI
	}
aJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h8)+12)) = eh
v:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if h9 == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = id
	if ia&1 != 0 {
		goto aK
	}
	el = 8528025
aL:
	m.StepsLeft = b - 1
	Fn4908(m, l0, el, c+320)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bm = 4
	bn = 1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(ig) <= uint32(bn) {
		goto w
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+bm)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = ij
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8531685, c+304)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bm = bm + 4
	bn = bn + 1
	goto aM
S:
	if l3&3 == 0 {
		j = l3
		goto e
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if gt == 0 {
		goto aN
	}
	P = l3 + 1
	if P&3 == 0 {
		j = P
		goto e
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if gu == 0 {
		q = P
		goto f
	}
	Q = l3 + 2
	if Q&3 == 0 {
		j = Q
		goto e
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if gv == 0 {
		q = Q
		goto f
	}
	cK = 3
	R = l3 + cK
	if R&cK == 0 {
		j = R
		goto e
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if gw == 0 {
		q = R
		goto f
	}
	av = l3 + 4
	if av&3 != 0 {
		q = av
		goto f
	}
	j = av
e:
	cL = j - 5
	cM = j - 4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 4
	cO = cL + cN
	aw = cM + cN
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	cQ = -2139062144
	if (16843008-cP|cP)&cQ == cQ {
		cL = cO
		cM = aw
		goto aO
	}
	cR = cO
	ax = aw
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = 1
	cT = cR + cS
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if gx != 0 {
		cR = cT
		ax = ax + cS
		goto aP
	}
	q = cT
f:
	r = q - l3
aQ:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay != 0 {
		goto aR
	}
	aA = r
aS:
	m.StepsLeft = b - 1
	gz = Fn4905(m, l0, aA, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	gB = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	cW = aA
	cX = cV
	cY = gB
aT:
	if r != 0 {
		goto aU
	}
aV:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gC)+12)) = cW
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	S = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB != 0 {
		goto aW
	}
	aD = S
aX:
	m.StepsLeft = b - 1
	gE = Fn4905(m, l0, aD, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gG = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = aD
	c3 = c1
	c4 = gG
aY:
	if S != 0 {
		goto aZ
	}
a0:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = c2
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto a1
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = gI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aF) < uint32(gJ) {
		c6 = aE
		aH = aF
		goto a2
	}
	aG = aF
a3:
	m.StepsLeft = b - 1
	gK = Fn4905(m, l0, aG, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = gM
	aH = aG
a2:
	gN = 10
	*(*uint8)(unsafe.Add(a, uint32(c6+aH+15))) = uint8(gN)
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gO)+12)) = aH
	goto T
aN:
	r = 0
	goto aQ
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = cU + r
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(az) < uint32(gy) {
		cW = az
		cX = ay
		cY = cU
		goto aT
	}
	aA = az
	goto aS
a:
	m.StepsLeft = b
	return
aU:
	base.MemoryCopy(m, cX+cY+16, l3, r)
	goto aV
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = c0 + S
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aC) < uint32(gD) {
		c2 = aC
		c3 = aB
		c4 = c0
		goto aY
	}
	aD = aC
	goto aX
aZ:
	c5 = 16
	base.MemoryCopy(m, c3+c4+c5, cZ+c5, S)
	goto a0
a1:
	aG = 1
	goto a3
U:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8579684, c+384)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto X
V:
	c7 = 8460057
	goto W
Y:
	s = 5
	goto Z
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = c8 + s
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(gS) {
		da = aM
		db = aL
		dc = c8
		goto ac
	}
	aN = aM
	goto ab
ad:
	if aK == 2 {
		goto a4
	}
	dd = 8465062
a5:
	base.MemoryCopy(m, db+dc+16, dd, s)
	goto ae
a4:
	dd = 8439694
	goto a5
af:
	aQ = 2
	goto ah
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR == 0 {
		goto a6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = dk + 14
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(g7) {
		dm = aS
		dn = dk
		do = aR
		goto a7
	}
	aT = aS
a8:
	m.StepsLeft = b - 1
	g8 = Fn4905(m, l0, aT, 0)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ha = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	dm = aT
	dn = ha
	do = dl
a7:
	dp = dn + do
	l8 = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(dp)+22)) = l8
	l9 = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(dp)+16)) = l9
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = dm
	goto aj
a6:
	aT = 14
	goto a8
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto a9
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = dq + 10
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(hc) {
		ds = aU
		dt = dq
		du = aV
		goto ba
	}
	aW = aV
bb:
	m.StepsLeft = b - 1
	hd = Fn4905(m, l0, aW, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	hf = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = hf
	du = aW
ba:
	dv = ds + dt
	hg = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(dv)+24)) = uint16(hg)
	ma = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(dv)+16)) = ma
	T = du
	goto k
a9:
	aW = 10
	goto bb
al:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 0 {
		goto bc
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = dw + 6
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(hh) {
		dy = aX
		dz = dw
		dA = aY
		goto bd
	}
	aZ = aY
be:
	m.StepsLeft = b - 1
	hi = Fn4905(m, l0, aZ, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	hk = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = dx
	dz = hk
	dA = aZ
bd:
	dB = dy + dz
	hl = int32(*(*uint16)(unsafe.Add(a, _consts[133])))
	*(*uint16)(unsafe.Add(a, uint32(dB)+20)) = uint16(hl)
	hm = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(dB)+16)) = hm
	T = dA
	goto k
bc:
	aZ = 6
	goto be
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto bf
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = dC + 5
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(hn) {
		dE = a0
		dF = dC
		dG = a1
		goto bg
	}
	a2 = a1
bh:
	m.StepsLeft = b - 1
	ho = Fn4905(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = hq
	dG = a2
bg:
	dH = dE + dF
	hr = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	*(*uint8)(unsafe.Add(a, uint32(dH)+20)) = uint8(hr)
	hs = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(dH)+16)) = hs
	T = dG
	goto k
bf:
	a2 = 5
	goto bh
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 == 0 {
		goto bi
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = dI + 9
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(ht) {
		dK = a4
		dL = dI
		dM = a3
		goto bj
	}
	a5 = a4
bk:
	m.StepsLeft = b - 1
	hu = Fn4905(m, l0, a5, 0)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	hw = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	dK = a5
	dL = hw
	dM = dJ
bj:
	dN = dL + dM
	hx = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	*(*uint8)(unsafe.Add(a, uint32(dN)+24)) = uint8(hx)
	mb = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(dN)+16)) = mb
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = dK
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = hz
	goto ao
bi:
	a5 = 9
	goto bk
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 == 0 {
		goto bl
	}
	dO = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = dO + 6
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(hA) {
		dQ = a8
		dR = dO
		dS = a7
		goto bm
	}
	a9 = a8
bn:
	m.StepsLeft = b - 1
	hB = Fn4905(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	hD = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = a9
	dR = hD
	dS = dP
bm:
	dT = dR + dS
	hE = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(dT)+20)) = uint16(hE)
	hF = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(dT)+16)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hG)+12)) = dQ
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = hH
	goto aq
bl:
	a9 = 6
	goto bn
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == 0 {
		goto bo
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = dV + 9
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(hI) {
		dX = bb
		dY = dV
		dZ = ba
		goto bp
	}
	bc = bb
bq:
	m.StepsLeft = b - 1
	hJ = Fn4905(m, l0, bc, 0)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)))
	hL = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	dX = bc
	dY = hL
	dZ = dW
bp:
	d0 = dY + dZ
	hM = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	*(*uint8)(unsafe.Add(a, uint32(d0)+24)) = uint8(hM)
	mc = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(d0)+16)) = mc
	hN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = dX
	goto as
bo:
	bc = 9
	goto bq
at:
	bf = 6
	goto av
aw:
	d8 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = d8 + U
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(hV) {
		ea = bh
		eb = bg
		ec = d8
		goto ay
	}
	bi = bh
	goto ax
az:
	ed = 16
	base.MemoryCopy(m, eb+ec+ed, d7+ed, U)
	goto aA
aB:
	h0 = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = h0
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8528860, c+336)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto aC
aD:
	u = 8
	goto aE
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = ef + u
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(h4) {
		eh = bk
		ei = bj
		ej = ef
		goto aH
	}
	bl = bk
	goto aG
aI:
	if V == 6 {
		goto br
	}
	ek = 8404150
bs:
	base.MemoryCopy(m, ei+ej+16, ek, u)
	goto aJ
br:
	ek = 8472112
	goto bs
w:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bo == 0 {
		goto bt
	}
	em = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = em + 5
	il = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bp) < uint32(il) {
		eo = bp
		ep = em
		eq = bo
		goto bu
	}
	bq = bp
bv:
	m.StepsLeft = b - 1
	im = Fn4905(m, l0, bq, 0)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	io = *(*int32)(unsafe.Add(a, uint32(en)+12))
	eo = bq
	ep = io
	eq = en
bu:
	er = ep + eq
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	*(*uint8)(unsafe.Add(a, uint32(er)+20)) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = eo
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if is == 2 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = l3
	m.StepsLeft = b - 1
	d = Fn4348(m, 0, 8581087, c+272)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = gq
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = gq
	if iw == 0 {
		bR = au
		goto x
	}
	es = l1 + 132
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if ix&1 == 0 {
		v = es
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if et == 0 {
		v = es
		goto l
	}
	iy = *(*int32)(unsafe.Add(a, _consts[60]))
	eu = *(*int32)(unsafe.Add(a, uint32(iy+et)))
	if eu != 0 {
		goto by
	}
bz:
	m.StepsLeft = b - 1
	iz = Fn700(m, l1)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	v = iz
l:
	g = d + 16
	iB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	br = iB * 24
	w = iC
	k = au
	l = au
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br != 0 {
		goto bB
	}
	if l == 0 {
		bR = k
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bJ == 0 {
		goto bC
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = jI + 1
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bK) < uint32(jJ) {
		fi = bJ
		bM = bK
		goto bD
	}
	bL = bK
bE:
	m.StepsLeft = b - 1
	jK = Fn4905(m, l0, bL, 0)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fi = jM
	bM = bL
bD:
	jN = 10
	*(*uint8)(unsafe.Add(a, uint32(fi+bM+15))) = uint8(jN)
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jO)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582753, c+240)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bN == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if B == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != 0 {
		goto bF
	}
	bQ = B
bG:
	m.StepsLeft = b - 1
	jR = Fn4905(m, l0, bQ, 0)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = bQ
	fm = fk
	fn = jT
bH:
	if B != 0 {
		goto bI
	}
bJ:
	jU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(jU)+12)) = fl
y:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+224)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	bR = k
x:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS == 0 {
		goto bK
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = jW + 1
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bT) < uint32(jX) {
		fp = bS
		bV = bT
		goto bL
	}
	bU = bT
bM:
	m.StepsLeft = b - 1
	jY = Fn4905(m, l0, bU, 0)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fp = j0
	bV = bU
bL:
	j1 = 10
	*(*uint8)(unsafe.Add(a, uint32(fp+bV+15))) = uint8(j1)
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j2)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582683, c+208)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if bW == 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if C == 0 {
		goto z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX != 0 {
		goto bN
	}
	bZ = C
bO:
	m.StepsLeft = b - 1
	j5 = Fn4905(m, l0, bZ, 0)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	j7 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = bZ
	ft = fr
	fu = j7
bP:
	if C != 0 {
		goto bQ
	}
bR:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = fs
z:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+192)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if D != 0 {
		goto bS
	}
bT:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = b0
	E = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if E != 0 {
		goto bU
	}
bV:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = af
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if kg == af {
		ah = af
		fB = b0
		goto A
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	b1 = kh * 24
	ag = ki
	F = af
	G = b0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b1 == 0 {
		ah = F
		fB = G
		goto A
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	if kj == 0 {
		b2 = F
		b3 = G
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ag)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if fz&4 == 0 {
		goto C
	}
	kk = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	if kk == l1 {
		goto C
	}
	b2 = F
	b3 = G + 1
B:
	fA = 24
	b1 = b1 - fA
	ag = ag + fA
	F = b2
	G = b3
	goto bW
aK:
	el = 8528860
	goto aL
bt:
	bq = 5
	goto bv
bw:
	md = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	it = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = it
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = md
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8583082, c+288)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bx
b:
	m.G0 = c + 416
	m.StepsLeft = b
	return
D:
	m.StepsLeft = b - 1
	Fn4827(m, gp)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	goto b
by:
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ev != 0 {
		v = ev
		goto l
	}
	goto bz
bB:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if iD == 0 {
		ff = k
		fg = l
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w+20)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if iE&64 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn5395(m, c+408, bs, f, g)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	e8 = k + 1
	e9 = l
bY:
	jA = *(*int32)(unsafe.Add(a, _consts[10]))
	if jA == 0 {
		ff = e8
		fg = e9
		goto E
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fa&64 != 0 {
		goto m
	}
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = jB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fb
	if fb != 0 {
		goto m
	}
	if fa&128 != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if z != 0 {
		goto b0
	}
b1:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = fd
	A = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if A == fd {
		goto b
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if jG&64 != 0 {
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(A)))
	fe = jH - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe == 0 {
		gp = A
		goto D
	}
	goto b
E:
	fh = 24
	br = br - fh
	w = w + fh
	k = ff
	l = fg
	goto bA
bX:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if iF == 11 {
		goto b2
	}
b3:
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if iJ != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = g
	m.StepsLeft = b - 1
	Fn4908(m, c+400, 8529916, c+256)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+308))
	if i5 == 0 {
		goto b6
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	eT = eS + 48
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+56)))
	if jd == 6 {
		goto b7
	}
	m.StepsLeft = b - 1
	eU = Fn4570(m, eT)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	o = eU
	bE = eU
b8:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bF == 0 {
		goto b9
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = eV + 3
	jg = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(bG) < uint32(jg) {
		ac = bG
		eX = bF
		eY = eV
		goto ca
	}
	bH = bG
cb:
	m.StepsLeft = b - 1
	jh = Fn4905(m, c+400, bH, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+400))
	jj = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ac = bH
	eX = eW
	eY = jj
ca:
	eZ = eX + eY
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	*(*uint8)(unsafe.Add(a, uint32(eZ)+18)) = uint8(jk)
	jl = int32(*(*uint16)(unsafe.Add(a, _consts[146])))
	*(*uint16)(unsafe.Add(a, uint32(eZ)+16)) = uint16(jl)
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = ac
	bI = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ad = bI + ac
	jm = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(jm) <= uint32(ad) {
		goto cc
	}
	e2 = ac
	e3 = e0
cd:
	if bI != 0 {
		goto ce
	}
cf:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = ad
	ae = ad + 1
	jq = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(jq) <= uint32(ae) {
		goto cg
	}
	e6 = e5
ch:
	ju = 10
	*(*uint8)(unsafe.Add(a, uint32(e6+ae+15))) = uint8(ju)
	jv = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(jv)+12)) = ae
	if o == 0 {
		goto c
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if jw&64 != 0 {
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	e7 = jx - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	if e7 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
c:
	e8 = k
	e9 = l + 1
	goto bY
b2:
	iG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	iH = Fn702(m, f, bs, iG)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH == -1 {
		goto c
	}
	goto b3
b4:
	if g&3 == 0 {
		n = g
		goto g
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iK == 0 {
		goto ci
	}
	W = d + 17
	if W&3 == 0 {
		n = W
		goto g
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if iL == 0 {
		x = W
		goto h
	}
	X = d + 18
	if X&3 == 0 {
		n = X
		goto g
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if iM == 0 {
		x = X
		goto h
	}
	Y = d + 19
	if Y&3 == 0 {
		n = Y
		goto g
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if iN == 0 {
		x = Y
		goto h
	}
	bt = d + 20
	if bt&3 != 0 {
		x = bt
		goto h
	}
	n = bt
g:
	ew = n - 5
	ex = n - 4
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 4
	ez = ew + ey
	bu = ex + ey
	eA = *(*int32)(unsafe.Add(a, uint32(bu)))
	eB = -2139062144
	if (16843008-eA|eA)&eB == eB {
		ew = ez
		ex = bu
		goto cj
	}
	eC = ez
	bv = bu
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 1
	eE = eC + eD
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if iO != 0 {
		eC = eE
		bv = bv + eD
		goto ck
	}
	x = eE
h:
	y = x - g
cl:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bw != 0 {
		goto cm
	}
	by = y
cn:
	m.StepsLeft = b - 1
	iQ = Fn4905(m, c+400, by, 0)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+400))
	iS = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	eH = iS
	eI = eG
	Z = by
co:
	if y != 0 {
		goto cp
	}
cq:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = Z
	eK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	aa = bz + Z
	iT = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(iT) <= uint32(aa) {
		goto cr
	}
	eM = eJ
	eN = Z
cs:
	if bz != 0 {
		goto ct
	}
cu:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = aa
	ab = aa + 1
	iX = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(iX) <= uint32(ab) {
		goto cv
	}
	eQ = eP
cw:
	i1 = 10
	*(*uint8)(unsafe.Add(a, uint32(eQ+ab+15))) = uint8(i1)
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(i2)+12)) = ab
	goto b5
ci:
	y = 0
	goto cl
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = eF + y
	iP = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(bx) < uint32(iP) {
		eH = eF
		eI = bw
		Z = bx
		goto co
	}
	by = bx
	goto cn
cp:
	base.MemoryCopy(m, eH+eI+16, g, y)
	goto cq
cr:
	m.StepsLeft = b - 1
	iU = Fn4905(m, c+400, aa, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+400))
	iW = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	eM = eL
	eN = iW
	goto cs
ct:
	eO = 16
	base.MemoryCopy(m, eM+eN+eO, eK+eO, bz)
	goto cu
cv:
	m.StepsLeft = b - 1
	iY = Fn4905(m, c+400, ab, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	eQ = i0
	goto cw
b6:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bA == 0 {
		goto cx
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = i6 + 1
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if uint32(bB) < uint32(i7) {
		bD = bB
		eR = bA
		goto cy
	}
	bC = bB
cz:
	m.StepsLeft = b - 1
	i8 = Fn4905(m, c+400, bC, 0)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+400))
	bD = bC
	eR = ja
cy:
	jb = 10
	*(*uint8)(unsafe.Add(a, uint32(bD+eR+15))) = uint8(jb)
	jc = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(jc)+12)) = bD
	goto c
cx:
	bC = 1
	goto cz
b7:
	je = *(*int32)(unsafe.Add(a, uint32(eT)))
	o = 0
	bE = je
	goto b8
b9:
	bH = 3
	goto cb
cc:
	m.StepsLeft = b - 1
	jn = Fn4905(m, c+400, ad, 0)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	jp = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = jp
	e3 = e1
	goto cd
ce:
	e4 = 16
	base.MemoryCopy(m, e2+e3+e4, bE+e4, bI)
	goto cf
cg:
	m.StepsLeft = b - 1
	jr = Fn4905(m, c+400, ae, 0)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+400))
	e6 = jt
	goto ch
bZ:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
b0:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if jD&64 != 0 {
		goto F
	}
	jE = *(*int32)(unsafe.Add(a, uint32(z)))
	fc = jE - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fc
	if fc != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4827(m, z)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 0
	goto b1
bC:
	bL = 1
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = fj + B
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bP) < uint32(jQ) {
		fl = bP
		fm = bO
		fn = fj
		goto bH
	}
	bQ = bP
	goto bG
bI:
	fo = 16
	base.MemoryCopy(m, fm+fn+fo, bN+fo, B)
	goto bJ
bK:
	bU = 1
	goto bM
bN:
	fq = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = fq + C
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bY) < uint32(j4) {
		fs = bY
		ft = bX
		fu = fq
		goto bP
	}
	bZ = bY
	goto bO
bQ:
	fv = 16
	base.MemoryCopy(m, ft+fu+fv, bW+fv, C)
	goto bR
bS:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if ka&64 != 0 {
		goto G
	}
	kb = *(*int32)(unsafe.Add(a, uint32(D)))
	fw = kb - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = fw
	if fw != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4827(m, D)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 0
	goto bT
bU:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if kd&64 != 0 {
		goto H
	}
	ke = *(*int32)(unsafe.Add(a, uint32(E)))
	fx = ke - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, E)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 0
	goto bV
A:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582806, c+176)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if ah == 0 {
		goto I
	}
	km = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	kn = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	b4 = km * 24
	ai = kn
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		goto I
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if ko == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	fC = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if fC&16 == 0 {
		goto n
	}
	if fC&4 != 0 {
		goto cB
	}
cC:
	m.StepsLeft = b - 1
	Fn5421(m, l0, b5, 0, d+16)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
n:
	fD = 24
	b4 = b4 - fD
	ai = ai + fD
	goto cA
C:
	b2 = int32(uint32(fz)>>4)&1 + F
	b3 = G
	goto B
I:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+160)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if ks == 0 {
		goto cD
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	b6 = kt * 24
	aj = ku
	p = 0
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == 0 {
		al = p
		goto J
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(aj+8))))
	if kv == 0 {
		ak = p
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aj)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF&16 == 0 {
		ak = p
		goto o
	}
	if fF&4 != 0 {
		goto cF
	}
cG:
	ak = p + 1
o:
	fG = 24
	b6 = b6 - fG
	aj = aj + fG
	p = ak
	goto cE
cB:
	kp = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	if kp != l1 {
		goto n
	}
	goto cC
J:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8388889, c+144)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if al != 0 {
		goto cH
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cd == 0 {
		goto cI
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = kK + 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ce) < uint32(kL) {
		fK = cd
		cg = ce
		goto cJ
	}
	cf = ce
cK:
	m.StepsLeft = b - 1
	kM = Fn4905(m, l0, cf, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = kO
	cg = cf
cJ:
	kP = 10
	*(*uint8)(unsafe.Add(a, uint32(fK+cg+15))) = uint8(kP)
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kQ)+12)) = cg
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+128)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	fM = ah + fB
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = fL - fM
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582839, c+112)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fM == fL {
		goto K
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	ch = kT * 24
	an = kU
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 0 {
		goto K
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if kV == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	fN = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if fN&16 != 0 {
		goto p
	}
	if fN&4 != 0 {
		goto cN
	}
cO:
	m.StepsLeft = b - 1
	Fn5421(m, l0, ci, 0, d+16)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
p:
	fO = 24
	ch = ch - fO
	an = an + fO
	goto cM
cD:
	al = 0
	goto J
cF:
	kw = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	if kw != l1 {
		ak = p
		goto o
	}
	goto cG
cH:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	kz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	b7 = ky * 24
	am = kz
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 == 0 {
		goto cL
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if kA == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	fH = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if fH&16 == 0 {
		goto q
	}
	if fH&4 != 0 {
		goto cQ
	}
cR:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b9 == 0 {
		goto cS
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = kC + 1
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ca) < uint32(kD) {
		cc = ca
		fI = b9
		goto cT
	}
	cb = ca
cU:
	m.StepsLeft = b - 1
	kE = Fn4905(m, l0, cb, 0)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = cb
	fI = kG
cT:
	kH = 10
	*(*uint8)(unsafe.Add(a, uint32(cc+fI+15))) = uint8(kH)
	kI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kI)+12)) = cc
	m.StepsLeft = b - 1
	Fn5282(m, l0, b8, l1, d+16)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
q:
	fJ = 24
	b7 = b7 - fJ
	am = am + fJ
	goto cP
cQ:
	kB = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if kB != l1 {
		goto q
	}
	goto cR
cS:
	cb = 1
	goto cU
cI:
	cf = 1
	goto cK
K:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+96)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn4287(m, l2)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 0
	ao = 0
	if H == ao {
		cp = ao
		goto r
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if k0 == 0 {
		cp = ao
		goto r
	}
	fP = l1 + 88
	k1 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	k2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cj = k1
	fQ = 0
	I = k2
	h = ao
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cj == 0 {
		cp = h
		goto r
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if k3&4 != 0 {
		goto cW
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = k4
	fR = I + 24
cX:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	fS = 0
	if base.B2i32(k5 == fS)|base.B2i32(e == fS) != 0 {
		J = h
		goto i
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k6 == 0 {
		J = h
		goto i
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if k7 == 0 {
		J = h
		goto i
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fT == 0 {
		goto cY
	}
	ck = fT
cZ:
	cl = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	la = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cl+(la|ck)<<2)))
	if fU == -1 {
		goto L
	}
	cm = fU + cl
	fV = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if fV == e {
		co = cm
		goto M
	}
	ap = cm
	aq = fV
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if base.B2i32(aq == 0)|base.B2i32(lb != ck) != 0 {
		goto N
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fW != lc {
		goto N
	}
	m.StepsLeft = b - 1
	ld = Fn6380(m, aq+16, e+16, fW)
	a = m.M
	b = m.StepsLeft
	if ld == 0 {
		co = ap
		goto M
	}
N:
	fX = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if fX == -1 {
		goto L
	}
	cn = fX + cl
	fY = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if fY != e {
		ap = cn
		aq = fY
		goto c0
	}
	co = cn
M:
	fZ = co
c1:
	if fZ != 0 {
		J = h
		goto i
	}
	m.StepsLeft = b - 1
	Fn5421(m, c+392, 0, e, d+16)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	J = h + 1
i:
	cj = cj - 1
	fQ = e
	I = fR
	h = J
	goto cV
cN:
	kW = *(*int32)(unsafe.Add(a, uint32(ci)+20))
	if kW != l1 {
		goto p
	}
	goto cO
d:
	lp = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if al != lp {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582899, c+32)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c+16)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8581111, c)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l5&64 != 0 {
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = l6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gn
	if gn != 0 {
		goto b
	}
	gp = d
	goto D
r:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582865, c+80)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if cq == 0 {
		goto O
	}
	K = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if K == 0 {
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr != 0 {
		goto c3
	}
	ct = K
c4:
	m.StepsLeft = b - 1
	lh = Fn4905(m, l0, ct, 0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lj = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	f2 = ct
	f3 = f1
	f4 = lj
c5:
	if K != 0 {
		goto c6
	}
c7:
	lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lk)+12)) = f2
O:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8582144, c - -64)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if L == 0 {
		goto d
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if lm&64 != 0 {
		goto d
	}
	ln = *(*int32)(unsafe.Add(a, uint32(L)))
	f6 = ln - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = f6
	if f6 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, L)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	goto d
cW:
	e = fQ
	fR = I + 16
	goto cX
cY:
	m.StepsLeft = b - 1
	k8 = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = k9
	goto cZ
L:
	fZ = 0
	goto c1
c3:
	f0 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = f0 + K
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cs) < uint32(lg) {
		f2 = cs
		f3 = cr
		f4 = f0
		goto c5
	}
	ct = cs
	goto c4
c6:
	f5 = 16
	base.MemoryCopy(m, f3+f4+f5, cq+f5, K)
	goto c7
c2:
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 0
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cu = lq * 24
	ar = lr
	i = 0
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cu != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	Fn4908(m, l0, 8388918, c+48)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if cC == 0 {
		goto P
	}
	N = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if N == 0 {
		goto P
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cD != 0 {
		goto da
	}
	cF = N
db:
	m.StepsLeft = b - 1
	lK = Fn4905(m, l0, cF, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	lM = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	gh = cF
	gi = gg
	gj = lM
dc:
	if N != 0 {
		goto dd
	}
de:
	lN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lN)+12)) = gh
P:
	if i == 0 {
		goto df
	}
dg:
	O = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if O == 0 {
		goto j
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if lV&64 != 0 {
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, uint32(O)))
	gm = lW - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = gm
	if gm != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto j
c9:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ar+8))))
	if ls == 0 {
		at = i
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	f7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if f7&16 != 0 {
		at = i
		goto s
	}
	if f7&4 != 0 {
		goto dh
	}
di:
	if l2 == 0 {
		goto Q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	lu = *(*int32)(unsafe.Add(a, _consts[147]))
	if l1 != lu {
		cw = 0
		goto R
	}
	lv = *(*int32)(unsafe.Add(a, _consts[7]))
	f9 = *(*int32)(unsafe.Add(a, uint32(lv)+100))
	cv = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	if cv != lw {
		cw = 0
		goto R
	}
	ga = 16
	m.StepsLeft = b - 1
	lx = Fn4594(m, f8+ga, cv, f9+ga, cv)
	a = m.M
	b = m.StepsLeft
	cw = base.B2i32(lx == 0)
R:
	if cw == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	cx = Fn180(m, l2)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if cx != 0 {
		gb = cx
		gc = cx
		goto dj
	}
Q:
	gb = as
	gc = 0
dj:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if cy == 0 {
		goto dk
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = lz + 1
	lA = *(*int32)(unsafe.Add(a, uint32(c)+396))
	if uint32(cz) < uint32(lA) {
		cB = cz
		gd = cy
		goto dl
	}
	cA = cz
dm:
	m.StepsLeft = b - 1
	lB = Fn4905(m, c+392, cA, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)+392))
	cB = cA
	gd = lD
dl:
	lE = 10
	*(*uint8)(unsafe.Add(a, uint32(cB+gd+15))) = uint8(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(c)+392))
	*(*int32)(unsafe.Add(a, uint32(lF)+12)) = cB
	m.StepsLeft = b - 1
	Fn5282(m, c+392, gb, l1, d+16)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5326(m, gc)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	at = i + 1
s:
	ge = 24
	cu = cu - ge
	ar = ar + ge
	i = at
	goto c8
dh:
	lt = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if lt != l1 {
		at = i
		goto s
	}
	goto di
dk:
	cA = 1
	goto dm
da:
	gf = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = gf + N
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cE) < uint32(lJ) {
		gh = cE
		gi = cD
		gj = gf
		goto dc
	}
	cF = cE
	goto db
dd:
	gk = 16
	base.MemoryCopy(m, gi+gj+gk, cC+gk, N)
	goto de
df:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cG == 0 {
		goto dn
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = lO + 1
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cH) < uint32(lP) {
		cJ = cH
		gl = cG
		goto do
	}
	cI = cH
dp:
	m.StepsLeft = b - 1
	lQ = Fn4905(m, l0, cI, 0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = cI
	gl = lS
do:
	lT = 10
	*(*uint8)(unsafe.Add(a, uint32(cJ+gl+15))) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = cJ
	goto dg
dn:
	cI = 1
	goto dp
}
func Fn6404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e0, au, bR, bS, bT, bU, bV, bW, bX, aM, l, bY, bZ, b0, b1, b2 int32
	var e1, b3, B, Q, p, b4, av, aw, b5, b6, ad, b7, ax, aN, b8, e2 int32
	var C, b9, ca, ae, cb, af, aO, cc, aP, aQ, cd, aR, ce, ay, cf, e3 int32
	var aS, aT, aU, e4, aV, h, v, cg, ch, az, e5, aA, e6, ci, cj, ag int32
	var aB, ck, cl, cm, cn, co, D, ah, aW, ai, cp, cq, cr, q, E, cs int32
	var ct, cu, aj, cv, cw, cx, cy, F, aX, aY, aZ, cz, e7, a0, a1, a2 int32
	var a3, a4, cA, a5, a6, a7, a8, a9, cB, cC, e8, ba, bb, cD, cE, cF int32
	var ak, al, cG, e9, aC, fa, bc, bd, cH, fb, be, k, i, fc, am, aD int32
	var cI, cJ, cK, cL, cM, G, an, bf, ao, cN, cO, e, ap, R, aE, cP int32
	var cQ, fd, cR, cS, cT, bg, cU, cV, cW, fe, ff, bh, cX, bi, cY, cZ int32
	var A, c0, c1, c2, fg, S, c3, fh, c4, T, c5, c6, y, c7, c8, c9 int32
	var da, db, dc, dd, aF, H, de, df, dg, dh, U, fi, fj, V, I, di int32
	var W, dj, dk, dl, dm, bj, dn, aG, do, dp, dq, fk, fl, fm, dr, ds int32
	var dt, du, X, bk, dv, g, n, fn, fo, bl, fp, d, Y, dw, dx, dy int32
	var dz, dA, fq, o, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, fr, fs int32
	var dL, dM, ft, fu, dN, dO, fv, fw, J, bm, dP, fx, aH, dQ, fy, aI int32
	var fz, dR, dS, dT, dU, dV, dW, dX, w, fA, fB, fC, bn, dY, fD, z int32
	var bo, dZ, d0, d1, fE, bp, d2, d3, Z, bq, d4, d5, d6, fF, br, K int32
	var fG, d7, d8, d9, ea, bs, bt, bu, bv, eb, fH, bw, ec, ed, fI, ee int32
	var ef, bx, j, c, aJ, fJ, fK, fL, eg, fM, fN, fO, aK, aq, eh, L int32
	var by, fP, fQ, ar, ei, ej, ek, el, em, bz, as, N, at, en, eo, r int32
	var ep, eq, fR, fS, fT, fU, bA, bB, er, fV, es, et, s, bC, eu, ev int32
	var ew, fW, bD, ex, ey, aa, bE, ez, eA, eB, fX, O, bF, fY, eC, eD int32
	var eE, t, eF, eG, fZ, eH, f0, bG, bH, ab, eI, eJ, f1, f, bI, eK int32
	var eL, eM, f2, bJ, eN, eO, ac, bK, eP, eQ, f3, P, bL, f4, eR, eS int32
	var eT, u, eU, eV, f5, f6, bM, bN, eW, eX, f7, bO, bP, eY, aL, eZ int32
	var f8, bQ, x int32
	var f9, ga int64
	_, _, _, _, _, _, _, _, _, _, _, _ = e6, fa, fl, fn, ft, fB, fC, fH, fK, fN, fP, fS
	e0 = m.G0
	au = e0 - 16
	m.G0 = au
	bR = *(*int32)(unsafe.Add(a, _consts[148]))
	if bR == 0 {
		goto D
	}
	B = bR
E:
	if uint32(l0) <= 236 {
		goto F
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto b
	}
	cr = l0 + 19
	q = cr & -16
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	if E == 0 {
		e = q
		goto b
	}
	cs = 0 - q
	if uint32(l0) <= 16777196 {
		goto G
	}
	aj = 31
H:
	cv = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[150])))
	if cv == 0 {
		goto I
	}
	cx = 0
	if aj != 31 {
		goto J
	}
	cy = cx
K:
	F = cv
	aX = cx
	aY = q << (uint(cy) % 32)
	aZ = cs
	cz = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = e7&-8 - q
	if uint32(aZ) <= uint32(a0) {
		a1 = aZ
		a2 = cz
		goto s
	}
	if a0 != 0 {
		a1 = a0
		a2 = F
		goto s
	}
	cD = F
	cE = 0
	cF = F
M:
	ak = cD
	al = cE
	cG = cF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aC = e9&-8 - q
	fa = base.B2i32(uint32(aC) < uint32(al))
	if uint32(aC) < uint32(al) {
		goto O
	}
	bc = al
P:
	if uint32(aC) < uint32(al) {
		goto Q
	}
	bd = cG
R:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if cH != 0 {
		goto S
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	be = fb
T:
	if be != 0 {
		ak = be
		al = bc
		cG = bd
		goto N
	}
	k = bc
	i = bd
U:
	if i == 0 {
		e = q
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(fc-q) <= uint32(k) {
		e = q
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if i != aD {
		goto V
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cJ != 0 {
		goto W
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cK == 0 {
		goto X
	}
	cL = cK
	cM = i + 16
Y:
	an = cL
	ao = cM
	G = an
	bf = ao
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if cN != 0 {
		an = cN
		ao = G + 20
		G = an
		bf = ao
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if cO != 0 {
		an = cO
		ao = G + 16
		G = an
		bf = ao
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	t = G
u:
	if am == 0 {
		ab = E
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eG = eF << 2
	fZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[150])))
	if fZ == i {
		goto Z
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if i == f0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = t
ab:
	if t == 0 {
		ab = E
		goto g
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bG != 0 {
		goto ad
	}
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bH == 0 {
		ab = E
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+24)) = t
	ab = E
g:
	if uint32(k) <= 15 {
		goto af
	}
	f = i + q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q | 3
	*(*int32)(unsafe.Add(a, uint32(f+k))) = k
	if uint32(k) <= 255 {
		goto ag
	}
	if uint32(k) <= 16777215 {
		goto ah
	}
	ac = 31
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bK = ac << 2
	eP = int32(1) << (uint(ac) % 32)
	if ab&eP == 0 {
		goto aj
	}
	if ac != 31 {
		goto ak
	}
	eQ = 0
al:
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[150])))
	P = f3
	bL = k << (uint(eQ) % 32)
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if f4&-8 == k {
		goto an
	}
	eR = P + int32(uint32(bL)>>29)&4
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eS != 0 {
		P = eS
		bL = bL << 1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(eR+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
h:
	x = i + 8
a:
	m.G0 = au + 16
	m.StepsLeft = b
	return x
D:
	bS = *(*int32)(unsafe.Add(a, _consts[152]))
	if bS == 0 {
		goto ao
	}
	bW = bS
ap:
	bX = 28079504
	*(*int32)(unsafe.Add(a, _consts[153])) = bX
	*(*int32)(unsafe.Add(a, _consts[154])) = bX
	*(*int32)(unsafe.Add(a, _consts[155])) = bW
	*(*int32)(unsafe.Add(a, _consts[156])) = -1
	aM = 35440
	*(*int32)(unsafe.Add(a, _consts[157])) = aM
	*(*int32)(unsafe.Add(a, _consts[158])) = aM
	*(*int32)(unsafe.Add(a, _consts[159])) = aM
	l = -256
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + 28079308
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160]))) = bY
	bZ = l + 28079300
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))) = bZ
	b0 = l + 28079316
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163]))) = bY
	b1 = l + 28079324
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = b1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = b0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))) = b1
	b2 = l + 32
	if b2 != 0 {
		l = b2
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = 56
	e1 = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[169])) = e1
	b3 = 28079512
	*(*int32)(unsafe.Add(a, _consts[148])) = b3
	*(*int32)(unsafe.Add(a, _consts[170])) = 35376
	*(*int32)(unsafe.Add(a, _consts[171])) = 35377
	B = b3
	goto E
ao:
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[172])) = bT
	*(*int64)(unsafe.Add(a, _consts[173])) = -1
	*(*int32)(unsafe.Add(a, _consts[174])) = bT
	bU = (au+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[152])) = bU
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = bV
	*(*int32)(unsafe.Add(a, _consts[176])) = bV
	bW = bU
	goto ap
k:
	if ag == 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eV = eU << 2
	f5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[150])))
	if f5 == h {
		goto ar
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if h == f6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
at:
	if u == 0 {
		goto i
	}
au:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bM != 0 {
		goto av
	}
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bN == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = u
i:
	if uint32(v) <= 15 {
		goto ax
	}
	bO = h + p
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = v | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(v+bO))) = v
	if C != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[177])) = bO
	*(*int32)(unsafe.Add(a, _consts[151])) = v
aA:
	x = h + 8
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	fI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = fI + n
	ee = -8
	ef = 15
	bx = g + (ee-g)&ef
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e | 3
	j = bm + (ee-bm)&ef
	c = e + bx
	aJ = j - c
	fJ = *(*int32)(unsafe.Add(a, _consts[148]))
	if fJ == j {
		goto aC
	}
	fM = *(*int32)(unsafe.Add(a, _consts[177]))
	if fM == j {
		goto aD
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aq&3 == 1 {
		goto aE
	}
	es = aq
	et = j
	s = aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = es & -2
	*(*int32)(unsafe.Add(a, uint32(c+s))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 1
	if uint32(s) <= 255 {
		goto aG
	}
	if uint32(s) <= 16777215 {
		goto aH
	}
	aa = 31
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bE = aa << 2
	ez = *(*int32)(unsafe.Add(a, _consts[149]))
	eA = int32(1) << (uint(aa) % 32)
	if ez&eA == 0 {
		goto aJ
	}
	if aa != 31 {
		goto aK
	}
	eB = 0
aL:
	fX = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150])))
	O = fX
	bF = s << (uint(eB) % 32)
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fY&-8 == s {
		goto aN
	}
	eC = O + int32(uint32(bF)>>29)&4
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	if eD != 0 {
		O = eD
		bF = bF << 1
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(eC+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
f:
	x = bx + 8
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	x = 0
	goto a
d:
	fn = 28079436
	fo = *(*int32)(unsafe.Add(a, _consts[159]))
	bl = fo + n
	*(*int32)(unsafe.Add(a, _consts[159])) = bl
	fp = *(*int32)(unsafe.Add(a, _consts[158]))
	if uint32(fp) < uint32(bl) {
		goto aO
	}
aP:
	d = *(*int32)(unsafe.Add(a, _consts[148]))
	if d != 0 {
		goto aQ
	}
	dz = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(dz) <= uint32(g) {
		goto aR
	}
	dA = 0
aS:
	if dA == 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[157])) = n
	*(*int32)(unsafe.Add(a, _consts[153])) = g
	*(*int32)(unsafe.Add(a, _consts[156])) = -1
	fq = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[155])) = fq
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	o = -256
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = o + 28079308
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160]))) = dB
	dC = o + 28079300
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = dC
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161]))) = dC
	dD = o + 28079316
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))) = dD
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163]))) = dB
	dE = o + 28079324
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164]))) = dE
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))) = dD
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166]))) = dE
	dF = o + 32
	if dF != 0 {
		o = dF
		goto aV
	}
	dG = (-8 - g) & 15
	dH = g + dG
	dI = 56
	dJ = n - dI
	dK = dJ - dG
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dK | 1
	fr = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[169])) = fr
	*(*int32)(unsafe.Add(a, _consts[170])) = dK
	*(*int32)(unsafe.Add(a, _consts[148])) = dH
	*(*int32)(unsafe.Add(a, uint32(g+dJ)+4)) = dI
l:
	eb = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(eb) <= uint32(e) {
		goto j
	}
	fH = 28079028
	bw = *(*int32)(unsafe.Add(a, _consts[148]))
	ec = bw + e
	ed = eb - e
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ed | 1
	*(*int32)(unsafe.Add(a, _consts[170])) = ed
	*(*int32)(unsafe.Add(a, _consts[148])) = ec
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = e | 3
	x = bw + 8
	goto a
v:
	if 2147483646 < uint32(A) {
		goto j
	}
	if A == 0 {
		goto aW
	}
	dr = 16
	ds = int32(uint32(A) >> (uint(dr) % 32))
	dt = 0
	if A-ds<<(uint(dr)%32)|base.B2i32(A < dt) == dt {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fl = 28079448
	fm = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[176])) = fm | 4
	goto v
aY:
	if U != -1 {
		g = U
		n = H
		goto d
	}
	goto c
X:
	t = 0
	goto u
aZ:
	u = 0
	goto k
b:
	ap = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(e) <= uint32(ap) {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(e) < uint32(bg) {
		goto a1
	}
	cW = e + 71
	fe = *(*int32)(unsafe.Add(a, _consts[152]))
	if fe != 0 {
		goto a2
	}
	bh = 65536
	*(*int32)(unsafe.Add(a, _consts[172])) = bh
	*(*int64)(unsafe.Add(a, _consts[173])) = -1
	*(*int32)(unsafe.Add(a, _consts[174])) = bh
	*(*int32)(unsafe.Add(a, _consts[152])) = (au+12)&-16 ^ 1431655768
	cX = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = cX
	*(*int32)(unsafe.Add(a, _consts[176])) = cX
	bi = bh
a3:
	cY = cW + bi
	cZ = 0 - bi
	A = cY & cZ
	if uint32(A) <= uint32(e) {
		goto a4
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[179]))
	if c0 == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[159]))
	c2 = c1 + A
	if base.B2i32(uint32(c1) < uint32(c2))&base.B2i32(uint32(c2) <= uint32(c0)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	x = 0
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, _consts[180]))
	if uint32(l0) < 11 {
		goto a5
	}
	p = (l0 + 19) & 496
a6:
	b4 = 3
	av = int32(uint32(p) >> (uint(b4) % 32))
	aw = int32(uint32(Q) >> (uint(av) % 32))
	if aw&b4 != 0 {
		goto a7
	}
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	if uint32(p) <= uint32(C) {
		e = p
		goto b
	}
	if aw != 0 {
		goto a8
	}
	aT = *(*int32)(unsafe.Add(a, _consts[149]))
	if aT == 0 {
		e = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aT)<<2)+uint32(_consts[150])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = aU
	h = aU
	v = e4&-8 - p
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if cg == 0 {
		goto ba
	}
	az = cg
bb:
	e5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = e5&-8 - p
	e6 = base.B2i32(uint32(aA) < uint32(v))
	if uint32(aA) < uint32(v) {
		goto bc
	}
	ci = v
bd:
	if uint32(aA) < uint32(v) {
		goto be
	}
	cj = h
bf:
	aV = az
	h = cj
	v = ci
	goto a9
a5:
	p = 16
	goto a6
a7:
	b5 = 1
	b6 = aw&b5 | av ^ b5
	ad = b6 << 3
	b7 = ad + 28079044
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181])))
	aN = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if b7 == aN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b7
bh:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ad | 3
	b8 = ad + ax
	e2 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = e2 | 1
	x = ax + 8
	goto a
bg:
	*(*int32)(unsafe.Add(a, _consts[180])) = Q & base.I32_rotl(int32(-2), b6)
	goto bh
a8:
	b9 = int32(2) << (uint(av) % 32)
	ca = base.I32_ctz(int32(int64(b9)|int64(0-b9)) & (aw << (uint(av) % 32)))
	ae = ca << 3
	cb = ae + 28079044
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181])))
	aO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cb == aO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181]))) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cb
	aP = Q
bj:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = p | 3
	aQ = ae - p
	*(*int32)(unsafe.Add(a, uint32(af+ae))) = aQ
	cd = af + p
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aQ | 1
	if C != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, _consts[177])) = cd
	*(*int32)(unsafe.Add(a, _consts[151])) = aQ
	x = af + 8
	goto a
bi:
	cc = Q & base.I32_rotl(int32(-2), ca)
	*(*int32)(unsafe.Add(a, _consts[180])) = cc
	aP = cc
	goto bj
bk:
	aR = C & -8
	ce = aR + 28079044
	ay = *(*int32)(unsafe.Add(a, _consts[177]))
	cf = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if aP&cf == 0 {
		goto bm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[181])))
	aS = e3
bn:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[181]))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aS
	goto bl
bm:
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(int64(aP) | int64(cf))
	aS = ce
	goto bn
bo:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aB {
		goto bp
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cl != 0 {
		goto bq
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cm == 0 {
		goto aZ
	}
	cn = cm
	co = h + 16
br:
	ah = cn
	ai = co
	D = ah
	aW = ai
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if cp != 0 {
		ah = cp
		ai = D + 20
		D = ah
		aW = ai
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cq != 0 {
		ah = cq
		ai = D + 16
		D = ah
		aW = ai
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	u = D
	goto k
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if ch == 0 {
		goto bo
	}
	az = ch
	goto bb
bc:
	ci = aA
	goto bd
be:
	cj = az
	goto bf
bp:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ck
	u = aB
	goto k
bq:
	cn = cl
	co = h + 20
	goto br
G:
	ct = base.I32_clz(int32(uint32(cr) >> 8))
	cu = 1
	aj = int32(uint32(q)>>(uint(38-ct)%32))&cu - ct<<(uint(cu)%32) + 62
	goto H
y:
	if a6|a8 == 0 {
		goto bs
	}
	ba = a6
	bb = a8
bt:
	if ba == 0 {
		k = a7
		i = bb
		goto U
	}
	cD = ba
	cE = a7
	cF = bb
	goto M
I:
	cw = 0
	a6 = cw
	a7 = cs
	a8 = cw
	goto y
J:
	cy = 25 - int32(uint32(aj)>>1)
	goto K
bu:
	a6 = a5
	a7 = a1
	a8 = a2
	goto y
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(aY)>>29)&4)+16))
	if a3 == a4 {
		goto bv
	}
	cA = a3
bw:
	if a3 != 0 {
		goto bx
	}
	a5 = aX
by:
	if a4 != 0 {
		F = a4
		aX = a5
		aY = aY << 1
		aZ = a1
		cz = a2
		goto L
	}
	goto bu
bv:
	cA = aX
	goto bw
bx:
	a5 = cA
	goto by
bs:
	a9 = 0
	cB = int32(2) << (uint(aj) % 32)
	cC = int32(int64(cB)|int64(a9-cB)) & E
	if cC == a9 {
		e = q
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cC)<<2)+uint32(_consts[150])))
	ba = e8
	bb = a9
	goto bt
O:
	bc = aC
	goto P
Q:
	bd = ak
	goto R
S:
	be = cH
	goto T
V:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cI
	t = aD
	goto u
W:
	cL = cJ
	cM = i + 20
	goto Y
a0:
	R = *(*int32)(unsafe.Add(a, _consts[177]))
	aE = ap - e
	if 16 <= uint32(aE) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap | 3
	cQ = R + ap
	fd = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = fd | 1
	cR = 0
	cS = cR
	cT = cR
bA:
	*(*int32)(unsafe.Add(a, _consts[151])) = cS
	*(*int32)(unsafe.Add(a, _consts[177])) = cT
	x = R + 8
	goto a
bz:
	cP = R + e
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aE | 1
	*(*int32)(unsafe.Add(a, uint32(R+ap))) = aE
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	cS = aE
	cT = cP
	goto bA
a1:
	cU = e + B
	cV = bg - e
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cV | 1
	*(*int32)(unsafe.Add(a, _consts[148])) = cU
	*(*int32)(unsafe.Add(a, _consts[170])) = cV
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e | 3
	x = B + 8
	goto a
a2:
	ff = *(*int32)(unsafe.Add(a, _consts[172]))
	bi = ff
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	x = 0
	goto a
w:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if fg&4 != 0 {
		goto v
	}
	if B != 0 {
		goto bB
	}
bC:
	T = base.MemorySize(m) << 16
	if T == -1 {
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[174]))
	c6 = c5 - 1
	if c6&T != 0 {
		goto bD
	}
	y = A
bE:
	if base.B2i32(uint32(y) <= uint32(e))|base.B2i32(2147483646 < uint32(y)) != 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[179]))
	if c7 != 0 {
		goto bF
	}
bG:
	if y == 0 {
		goto bH
	}
	da = 16
	db = int32(uint32(y) >> (uint(da) % 32))
	dc = 0
	if y-db<<(uint(da)%32)|base.B2i32(y < dc) == dc {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if base.B2i32(V == -1)|base.B2i32(uint32(e+72) <= uint32(I)) == 0 {
		goto bJ
	}
	if V != -1 {
		g = V
		n = I
		goto d
	}
	goto c
bK:
	H = (cY - bg) & cZ
	if 2147483646 < uint32(H) {
		goto c
	}
	if H == 0 {
		goto bL
	}
	de = 16
	df = int32(uint32(H) >> (uint(de) % 32))
	dg = 0
	if H-df<<(uint(de)%32)|base.B2i32(H < dg) == dg {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	S = 28079452
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(c3) <= uint32(B) {
		goto bO
	}
bP:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if c4 != 0 {
		S = c4
		goto bN
	}
	goto bC
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(B) < uint32(c3+fh) {
		goto bK
	}
	goto bP
bD:
	y = A - T + (T+c6)&(0-c5)
	goto bE
bF:
	c8 = *(*int32)(unsafe.Add(a, _consts[159]))
	c9 = c8 + y
	if base.B2i32(uint32(c9) <= uint32(c8))|base.B2i32(uint32(c7) < uint32(c9)) != 0 {
		goto c
	}
	goto bG
m:
	if aF != T {
		V = aF
		I = y
		goto z
	}
	g = T
	n = y
	goto d
bH:
	aF = base.MemorySize(m) << 16
	goto m
bI:
	dd = base.MemoryGrow(m, db)
	a = m.M
	if dd != -1 {
		aF = dd << 16
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	aF = -1
	goto m
n:
	fi = *(*int32)(unsafe.Add(a, uint32(S)))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if U == fi+fj {
		goto aY
	}
	V = U
	I = H
	goto z
bL:
	U = base.MemorySize(m) << 16
	goto n
bM:
	dh = base.MemoryGrow(m, df)
	a = m.M
	if dh != -1 {
		U = dh << 16
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	U = -1
	goto n
bJ:
	di = *(*int32)(unsafe.Add(a, _consts[172]))
	W = (di + (cW - I)) & (0 - di)
	if 2147483646 < uint32(W) {
		goto bQ
	}
	if W == 0 {
		goto bR
	}
	dj = 16
	dk = int32(uint32(W) >> (uint(dj) % 32))
	dl = 0
	if W-dk<<(uint(dj)%32)|base.B2i32(W < dl) == dl {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	g = V
	n = I
	goto d
o:
	if bj != -1 {
		goto bT
	}
	dn = 0
	aG = dn - I
	if aG == dn {
		goto p
	}
	do = 16
	dp = int32(uint32(aG) >> (uint(do) % 32))
	dq = 0
	if aG-dp<<(uint(do)%32)|base.B2i32(aG < dq) == dq {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	bj = base.MemorySize(m) << 16
	goto o
bS:
	dm = base.MemoryGrow(m, dk)
	a = m.M
	if dm != -1 {
		bj = dm << 16
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	bj = -1
	goto o
bT:
	g = V
	n = W + I
	goto d
p:
	goto c
bU:
	fk = base.MemoryGrow(m, dp)
	a = m.M
	if fk != -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	goto p
q:
	bk = base.MemorySize(m) << 16
	if base.B2i32(X == -1)|base.B2i32(bk == -1)|base.B2i32(uint32(bk) <= uint32(X)) != 0 {
		goto j
	}
	dv = bk - X
	if uint32(dv) <= uint32(e+56) {
		goto j
	}
	g = X
	n = dv
	goto d
aW:
	X = base.MemorySize(m) << 16
	goto q
aX:
	du = base.MemoryGrow(m, ds)
	a = m.M
	if du != -1 {
		X = du << 16
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 48
	X = -1
	goto q
aO:
	*(*int32)(unsafe.Add(a, _consts[158])) = bl
	goto aP
r:
	fw = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(g) < uint32(fw) {
		goto bV
	}
bW:
	J = 28079452
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if g+n != bm {
		goto bY
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fx&8 == 0 {
		goto aB
	}
bZ:
	aH = 28079452
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(dQ) <= uint32(d) {
		goto b1
	}
b2:
	fz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aH = fz
	goto b0
b3:
	if base.B2i32(uint32(g) <= uint32(d))|base.B2i32(uint32(d) < uint32(dw)) != 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if fs&8 != 0 {
		goto r
	}
	dL = (-8 - d) & 15
	dM = d + dL
	ft = 28079016
	fu = *(*int32)(unsafe.Add(a, _consts[170]))
	dN = fu + n
	dO = dN - dL
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dO | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = n + dx
	fv = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[169])) = fv
	*(*int32)(unsafe.Add(a, _consts[170])) = dO
	*(*int32)(unsafe.Add(a, _consts[148])) = dM
	*(*int32)(unsafe.Add(a, uint32(d+dN)+4)) = 56
	goto l
aQ:
	Y = 28079452
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if g == dw+dx {
		goto b3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dy != 0 {
		Y = dy
		goto b4
	}
	goto r
aR:
	dA = dz
	goto aS
aT:
	*(*int32)(unsafe.Add(a, _consts[154])) = g
	goto aU
bV:
	*(*int32)(unsafe.Add(a, _consts[154])) = g
	goto bW
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dP != 0 {
		J = dP
		goto bX
	}
	goto bZ
b5:
	dR = 15
	dS = (-8 - g) & dR
	dT = g + dS
	dU = 56
	dV = n - dU
	dW = dV - dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dW | 1
	*(*int32)(unsafe.Add(a, uint32(g+dV)+4)) = dU
	dX = aI + (55-aI)&dR - 63
	if uint32(dX) < uint32(d+16) {
		goto b6
	}
	w = dX
b7:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 35
	fA = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[169])) = fA
	*(*int32)(unsafe.Add(a, _consts[170])) = dW
	*(*int32)(unsafe.Add(a, _consts[148])) = dT
	fB = 28079460
	f9 = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = f9
	fC = 28079452
	ga = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ga
	*(*int32)(unsafe.Add(a, _consts[182])) = w + 8
	*(*int32)(unsafe.Add(a, _consts[157])) = n
	*(*int32)(unsafe.Add(a, _consts[153])) = g
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	bn = w + 36
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 7
	dY = bn + 4
	if uint32(dY) < uint32(aI) {
		bn = dY
		goto b8
	}
	if w == d {
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fD & -2
	z = w - d
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto b9
	}
	if uint32(z) <= 16777215 {
		goto ca
	}
	Z = 31
cb:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bq = Z << 2
	d4 = *(*int32)(unsafe.Add(a, _consts[149]))
	d5 = int32(1) << (uint(Z) % 32)
	if d4&d5 == 0 {
		goto cc
	}
	if Z != 31 {
		goto cd
	}
	d6 = 0
ce:
	fF = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[150])))
	br = z << (uint(d6) % 32)
	K = fF
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if fG&-8 == z {
		goto cg
	}
	d7 = K + int32(uint32(br)>>29)&4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if d8 != 0 {
		br = br << 1
		K = d8
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d7+16))) = d
	d9 = K
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d9
	bs = d
	bt = d
	bu = 8
	bv = 12
A:
	*(*int32)(unsafe.Add(a, uint32(bv+d))) = bs
	*(*int32)(unsafe.Add(a, uint32(bu+d))) = bt
	goto l
b1:
	fy = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = dQ + fy
	if uint32(d) < uint32(aI) {
		goto b5
	}
	goto b2
b6:
	w = d
	goto b7
b9:
	bo = z & 248
	dZ = bo + 28079044
	d0 = *(*int32)(unsafe.Add(a, _consts[180]))
	d1 = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if d0&d1 == 0 {
		goto ci
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[181])))
	bp = fE
cj:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[181]))) = d
	bs = bp
	bt = dZ
	bu = 12
	bv = 8
	goto A
ci:
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(int64(d0) | int64(d1))
	bp = dZ
	goto cj
ca:
	d2 = base.I32_clz(int32(uint32(z) >> 8))
	d3 = 1
	Z = int32(uint32(z)>>(uint(38-d2)%32))&d3 | d2<<(uint(d3)%32) ^ 62
	goto cb
cg:
	ea = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ea
	bs = K
	bt = 0
	bu = 24
	bv = 12
	goto A
cc:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[150]))) = d
	*(*int32)(unsafe.Add(a, _consts[149])) = int32(int64(d5) | int64(d4))
	d9 = bq + 28079308
	goto ch
cd:
	d6 = 25 - int32(uint32(Z)>>1)
	goto ce
aC:
	*(*int32)(unsafe.Add(a, _consts[148])) = c
	fK = 28079016
	fL = *(*int32)(unsafe.Add(a, _consts[170]))
	eg = fL + aJ
	*(*int32)(unsafe.Add(a, _consts[170])) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eg | 1
	goto f
aD:
	*(*int32)(unsafe.Add(a, _consts[177])) = c
	fN = 28079012
	fO = *(*int32)(unsafe.Add(a, _consts[151]))
	aK = fO + aJ
	*(*int32)(unsafe.Add(a, _consts[151])) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK | 1
	*(*int32)(unsafe.Add(a, uint32(aK+c))) = aK
	goto f
aE:
	eh = aq & -8
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aq) <= 255 {
		goto ck
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if L != j {
		goto cl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ej != 0 {
		goto cm
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ek == 0 {
		goto cn
	}
	el = ek
	em = j + 16
co:
	as = em
	at = el
	bz = as
	N = at
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if en != 0 {
		as = N + 20
		at = en
		bz = as
		N = at
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if eo != 0 {
		as = N + 16
		at = eo
		bz = as
		N = at
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	r = N
C:
	if ar == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eq = ep << 2
	fR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[150])))
	if fR == j {
		goto cp
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if j == fU {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = r
cr:
	if r == 0 {
		goto e
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ar
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bA != 0 {
		goto ct
	}
cu:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bB == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+24)) = r
e:
	er = j + eh
	fV = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = fV
	et = er
	s = aJ + eh
	goto aF
ck:
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if by != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
		*(*int32)(unsafe.Add(a, uint32(by)+12)) = L
		goto e
	}
	fP = 28079004
	fQ = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = fQ & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto e
cl:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ei
	r = L
	goto C
cn:
	r = 0
	goto C
cm:
	el = ej
	em = j + 20
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[150]))) = r
	if r != 0 {
		goto cs
	}
	fS = 28079008
	fT = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = fT & base.I32_rotl(int32(-2), ep)
	goto e
cq:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = r
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = r
	goto cu
aG:
	bC = s & 248
	eu = bC + 28079044
	ev = *(*int32)(unsafe.Add(a, _consts[180]))
	ew = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if ev&ew == 0 {
		goto cv
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[181])))
	bD = fW
cw:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[181]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	goto f
cv:
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(int64(ev) | int64(ew))
	bD = eu
	goto cw
aH:
	ex = base.I32_clz(int32(uint32(s) >> 8))
	ey = 1
	aa = int32(uint32(s)>>(uint(38-ex)%32))&ey | ex<<(uint(ey)%32) ^ 62
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150]))) = c
	*(*int32)(unsafe.Add(a, _consts[149])) = int32(int64(ez) | int64(eA))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 28079308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
aK:
	eB = 25 - int32(uint32(aa)>>1)
	goto aL
aN:
	eE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eE
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[150]))) = t
	if t != 0 {
		goto ac
	}
	eH = E & base.I32_rotl(int32(-2), eF)
	*(*int32)(unsafe.Add(a, _consts[149])) = eH
	ab = eH
	goto g
aa:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = t
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = t
	goto ae
af:
	eI = k | q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eI | 3
	eJ = eI + i
	f1 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = f1 | 1
	goto h
ag:
	bI = k & 248
	eK = bI + 28079044
	eL = *(*int32)(unsafe.Add(a, _consts[180]))
	eM = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if eL&eM == 0 {
		goto cx
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181])))
	bJ = f2
cy:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto h
cx:
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(int64(eL) | int64(eM))
	bJ = eK
	goto cy
ah:
	eN = base.I32_clz(int32(uint32(k) >> 8))
	eO = 1
	ac = int32(uint32(k)>>(uint(38-eN)%32))&eO | eN<<(uint(eO)%32) ^ 62
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[150]))) = f
	*(*int32)(unsafe.Add(a, _consts[149])) = int32(int64(eP) | int64(ab))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bK + 28079308
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto h
ak:
	eQ = 25 - int32(uint32(ac)>>1)
	goto al
an:
	eT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eT
	goto h
ar:
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[150]))) = u
	if u != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = aT & base.I32_rotl(int32(-2), eU)
	goto i
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = u
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = u
	goto aw
ax:
	eW = v | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eW | 3
	eX = eW + h
	f7 = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = f7 | 1
	goto aA
ay:
	bP = C & -8
	eY = bP + 28079044
	aL = *(*int32)(unsafe.Add(a, _consts[177]))
	eZ = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if eZ&Q == 0 {
		goto cz
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[181])))
	bQ = f8
cA:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[181]))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bQ
	goto az
cz:
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(int64(Q) | int64(eZ))
	bQ = eY
	goto cA
}
