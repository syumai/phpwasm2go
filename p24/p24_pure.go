//go:build !arm64 && !amd64

package p24

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p18"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fy, lU, c, F, fz, fA, aq, D, fB, fC, fD, h, j, k, l, f int32
	var fE, aC, fF, fG, bX, cO, lV, fH, cP, lW, X, cQ, bY, fI, lX, lY int32
	var fJ, fK, cR, fL, lZ, l5, a3, a4, aD, a5, cS, fM, fN, fO, a6, fP int32
	var cT, cU, fQ, fR, fS, fT, Q, a7, Y, l6, cV, l7, l8, fU, fV, fW int32
	var fX, l9, cW, bZ, cX, fY, fZ, aE, aF, b0, b1, ma, cY, mb, f0, f1 int32
	var mc, f2, f3, md, f4, f5, f6, f7, f8, f9, ga, gb, gc, R, cZ, me int32
	var gd, w, ar, d, i, mf, ge, mg, c0, mh, gf, gg, gh, gi, gj, gk int32
	var gl, gm, c1, c2, gn, gp, c3, c4, mi, gq, as, S, e, c5, b2, gr int32
	var gs, n, aG, gt, gu, c6, b3, g, gv, c7, gw, G, Z, mj, mk, ml int32
	var mm, mn, mo, mp, gx, gy, b4, a8, c8, gz, gA, gB, b5, mq, mr, gC int32
	var c9, ms, b6, da, gD, gE, gF, gG, gH, a9, ba, gI, db, mt, dc, b7 int32
	var gJ, dd, gK, gL, mu, aa, K, ab, ac, ad, de, gM, gN, mv, gO, gP int32
	var gQ, gR, gS, mw, mx, my, gT, gU, aH, gV, df, gW, b8, dg, dh, gX int32
	var mz, mA, gY, mB, gZ, di, dj, bb, dk, p, x, g0, g1, g2, mC, mD int32
	var mE, g3, g4, mF, mG, mH, dl, dm, mI, mJ, mK, mL, aI, g5, b9, dn int32
	var L, mM, g6, do, q, s, g7, g8, g9, mN, mO, mP, ha, hb, mQ, mR int32
	var mS, dp, dq, mT, mU, mV, mW, aJ, hc, dr, ds, mX, mY, at, mZ, hd int32
	var m0, dt, he, ae, aK, ca, hf, hg, hh, hi, bc, hj, du, hk, hl, aL int32
	var bd, dv, m1, dw, hm, m2, m3, dx, m4, hn, dy, m5, m6, cb, m7, m8 int32
	var ho, hp, hq, hr, hs, m9, be, dz, na, dA, ht, nb, nc, dB, hu, nd int32
	var ne, hv, hw, bf, nf, af, hx, hy, dC, ng, nh, hz, hA, hB, hC, hD int32
	var bg, hE, hF, hG, ni, hH, hI, hJ, au, cc, av, cd, nj, hK, H, dD int32
	var hL, nk, bh, dE, bi, nl, aw, hM, hN, nm, bj, hO, hP, nn, hQ, bk int32
	var dF, hR, hS, hT, hU, bl, dG, dH, aM, hV, dI, hW, ce, hX, hY, bm int32
	var bn, hZ, no, np, cf, dJ, dK, dL, nq, h0, ax, h1, aN, h2, h3, bo int32
	var nr, h4, h5, cg, h6, h7, dM, h8, ns, dN, ch, dO, nt, dP, dQ, dR int32
	var h9, dS, ag, N, ia, ib, ic, id, ie, ig, aO, ih, ii, ij, ik, il int32
	var im, in, dT, T, dU, dV, io, ip, iq, ir, is, dW, it, iu, iv, iw int32
	var ix, iy, ay, dX, iz, ci, iA, nu, iB, nv, iC, iD, iE, iF, iG, iH int32
	var dY, bp, iI, aP, cj, iJ, dZ, nw, iK, iL, bq, d0, iM, iN, iO, iP int32
	var iQ, iR, ck, cl, cm, iS, iT, d1, O, E, P, d2, nx, iU, iV, ny int32
	var iW, d3, iX, iY, br, iZ, cn, i0, i1, d4, i2, nz, i3, i4, i5, i6 int32
	var nA, bs, i7, d5, i8, d6, i9, d7, ja, d8, jb, y, aQ, bt, d9, jc int32
	var jd, ea, nB, je, jf, jg, co, jh, ji, jj, eb, jk, jl, nC, jm, ec int32
	var cp, ed, jn, cq, ee, jo, jp, jq, ef, jr, eg, ah, bu, eh, nD, ei int32
	var js, nE, nF, ej, jt, nG, nH, nI, nJ, bv, ek, nK, el, ju, nL, nM int32
	var em, jv, nN, nO, cr, bw, jw, cs, en, jx, jy, jz, nP, ct, jA, jB int32
	var jC, nQ, eo, ep, jD, bx, jE, aR, nR, nS, cu, nT, nU, eq, by, jF int32
	var cv, jG, jH, jI, bz, jJ, jK, nV, jL, jM, er, jN, es, jO, et, nW int32
	var jP, jQ, nX, eu, jR, cw, jS, nY, jT, cx, bA, jU, cy, jV, ev, ew int32
	var jW, nZ, n0, aS, ex, jX, n1, n2, ey, n3, n4, aT, ez, n5, jY, n6 int32
	var cz, jZ, eA, j0, n7, n8, n9, bB, eB, oa, eC, j1, ob, oc, eD, j2 int32
	var od, oe, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, of int32
	var kg, og, kh, bC, ki, oh, kj, bD, cA, kk, cB, kl, eE, eF, km, oi int32
	var oj, eG, kn, ko, eH, ok, kp, kq, bE, ol, bF, eI, bG, kr, ks, az int32
	var kt, om, on, ku, oo, bH, kv, kw, kx, eJ, ky, op, bI, kz, kA, kB int32
	var kC, bJ, kD, kE, kF, oq, eK, kG, kH, kI, kJ, bK, kK, kL, eL, kM int32
	var bL, kN, eM, ai, bM, eN, or, eO, kO, os, ot, eP, kP, ou, ov, ow int32
	var ox, bN, eQ, oy, eR, kQ, oz, oA, eS, kR, oB, oC, oD, oE, aU, eT int32
	var oF, eU, kS, oG, oH, eV, kT, oI, oJ, oK, oL, bO, eW, oM, eX, kU int32
	var oN, oO, eY, kV, oP, oQ, kW, kX, aV, aA, aj, ak, aW, aX, bP, cC int32
	var al, am, eZ, bQ, e0, oR, e1, kY, oS, oT, e2, kZ, oU, oV, oW, oX int32
	var bR, e3, oY, e4, k0, oZ, o0, e5, k1, o1, o2, bS, e6, o3, e7, k2 int32
	var o4, o5, e8, k3, o6, o7, o8, o9, bT, e9, pa, fa, k4, pb, pc, fb int32
	var k5, pd, pe, aY int32
	var pf, pg, ph, k6, fc, k7, k8, fd, k9, cD, la, aZ, cE, lb, fe, ff int64
	var lc, ld, t, cF, o, a0, U, fg, le, lf, lg, lh, li, lj, lk, pi int64
	var pj, pk, pl, cG, cH, ll, lm, I, z, A, fh, ln, pm, pn, lo, lp int64
	var bU, cI, cJ, lq, fi, fj, po, pp, lr, ls, pq, pr, ps, pt, pu, pv int64
	var u, aB, V, fk, lt, lu, pw, fl, lv, fm, px, lw, lx, W, cK, ly int64
	var lz, lA, cL, J, fn, lB, a1, an, fo, lC, fp, lD, lE, lF, lG, lH int64
	var fq, fr, lI, lJ, ao, ap, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int64
	var pI, pJ, pK, pL, lK, lL, bV, bW, lM, pM, pN, pO, pP, pQ, pR, pS int64
	var pT, pU, pV, pW, pX, fs, ft, a2, cM, cN, lN, fu, fv, lO, pY, lP int64
	var pZ, lQ, lR, p0, p1, p2, p3, p4, p5, v, B, r, fw, lS, C, fx int64
	var lT int64
	_, _, _ = ma, nj, nx
	fy = 0
	lU = m.G0
	c = lU - 8128
	m.G0 = c
	F = c + 448
	fz = c + 447
	fA = F | 8
	aq = F | 9
	D = c + 408
	fB = l1
	fC = fy
	fD = fy
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = fB
	j = 0
	k = fC
	l = fD
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k^2147483647 < j {
		goto c
	}
	f = j + k
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fE != 0 {
		goto ay
	}
	if l0 != 0 {
		aY = f
		goto i
	}
	if l == 0 {
		goto az
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if f4 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+16, f4, l2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f5 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+32, f5, l2)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if f6 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+48, f6, l2)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn38(m, l3 - -64, f7, l2)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f8 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+80, f8, l2)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f9 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+96, f9, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ga == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+112, ga, l2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gb == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+128, gb, l2)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn38(m, l3+144, gc, l2)
	a = m.M
	b = m.StepsLeft
	aY = 1
i:
	m.G0 = c + 8128
	m.StepsLeft = b
	return aY
n:
	aY = -1
	goto i
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 61
	goto n
c:
	goto aJ
f:
	bP = aV - aA
	if bP < ak {
		goto aK
	}
	cC = bP
aL:
	if aj^2147483647 < cC {
		goto c
	}
	al = aj + cC
	if al < d {
		goto aM
	}
	am = al
aN:
	if uint32(fI) < uint32(am) {
		goto c
	}
	eZ = aW & 73728
	if eZ|base.B2i32(d <= al) != 0 {
		goto F
	}
	bQ = am - al
	e0 = 256
	oR = base.B2i32(uint32(bQ) < uint32(e0))
	if uint32(bQ) < uint32(e0) {
		goto aO
	}
	e1 = e0
aP:
	if e1 != 0 {
		goto aQ
	}
aR:
	if oR == 0 {
		goto aS
	}
	kZ = bQ
aT:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oU&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+496, kZ, l0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
F:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oW&32 == 0 {
		goto aU
	}
aV:
	if base.B2i32(eZ != 65536)|base.B2i32(d <= al) != 0 {
		goto G
	}
	bR = am - al
	e3 = 256
	oY = base.B2i32(uint32(bR) < uint32(e3))
	if uint32(bR) < uint32(e3) {
		goto aW
	}
	e4 = e3
aX:
	if e4 != 0 {
		goto aY
	}
aZ:
	if oY == 0 {
		goto a0
	}
	k1 = bR
a1:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o1&32 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+496, k1, l0)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
G:
	if ak <= bP {
		goto H
	}
	bS = cC - bP
	e6 = 256
	o3 = base.B2i32(uint32(bS) < uint32(e6))
	if uint32(bS) < uint32(e6) {
		goto a2
	}
	e7 = e6
a3:
	if e7 != 0 {
		goto a4
	}
a5:
	if o3 == 0 {
		goto a6
	}
	k3 = bS
a7:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o6&32 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+496, k3, l0)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
H:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o8&32 == 0 {
		goto a8
	}
a9:
	if base.B2i32(eZ != 8192)|base.B2i32(d <= al) != 0 {
		h = n
		j = am
		k = f
		l = i
		goto b
	}
	bT = am - al
	e9 = 256
	pa = base.B2i32(uint32(bT) < uint32(e9))
	if uint32(bT) < uint32(e9) {
		goto ba
	}
	fa = e9
bb:
	if fa != 0 {
		goto bc
	}
bd:
	if pa == 0 {
		goto be
	}
	k5 = bT
bf:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pd&32 != 0 {
		h = n
		j = am
		k = f
		l = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+496, k5, l0)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	h = n
	j = am
	k = f
	l = i
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+407)) = uint8(kX)
	aV = D
	aA = c + 407
	aj = 0
	ak = 1
	aW = b3
	aX = 8413440
	goto f
J:
	j4 = 26
	j5 = aK + G<<(uint(j4)%32)>>31&9
	if uint32(j4) < uint32(e) {
		fs = z
		ft = I
		goto K
	}
	j6 = 27 - e
	j7 = j6 & 7
	if j7 == 0 {
		goto bg
	}
	j8 = e - 27
	j9 = j7
	lE = 4612530443357519872
	lF = 0
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn23739(m, c+240, lF, lE, 0, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	ka = 1
	kb = j8 + ka
	lG = *(*int64)(unsafe.Add(a, uint32(c)+248))
	lH = *(*int64)(unsafe.Add(a, uint32(c)+240))
	kc = j9 - ka
	if kc != 0 {
		j8 = kb
		j9 = kc
		lE = lG
		lF = lH
		goto bh
	}
	kd = 0 - kb
	fq = lG
	fr = lH
bi:
	if uint32(e) <= 19 {
		goto bj
	}
	bV = fq
	bW = fr
bk:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if of == 45 {
		goto bl
	}
	m.StepsLeft = b - 1
	Fn23731(m, c+96, I, z, bW, bV)
	a = m.M
	b = m.StepsLeft
	ki = c + 80
	pS = *(*int64)(unsafe.Add(a, uint32(c)+96))
	pT = *(*int64)(unsafe.Add(a, uint32(c)+104))
	oh = m.G0
	kj = 16
	bD = oh - kj
	m.G0 = bD
	m.StepsLeft = b - 1
	Fn23731(m, bD, pS, pT, bW, bV^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	pU = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	pV = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(ki))) = pV
	*(*int64)(unsafe.Add(a, uint32(ki)+8)) = pU
	m.G0 = bD + kj
	pW = *(*int64)(unsafe.Add(a, uint32(c)+88))
	pX = *(*int64)(unsafe.Add(a, uint32(c)+80))
	fs = pW
	ft = pX
K:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if cA != 0 {
		goto bm
	}
	oj = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(oj)
	eG = fz
bn:
	kn = 2
	ko = ae | kn
	eH = eG - kn
	ok = G + 15
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(ok)
	if cA < 0 {
		goto bo
	}
	kp = 43
bp:
	*(*uint8)(unsafe.Add(a, uint32(eG-1))) = uint8(kp)
	kq = 0
	bE = c + 448
	a2 = fs
	cM = ft
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = m.G0
	bF = ol - 16
	m.G0 = bF
	eI = base.I32_wrap_i64(int64(uint64(a2)>>48)) & 32767
	if uint32(eI) < 16383 {
		az = 0
		goto L
	}
	if uint32(eI-16415) <= 4294967263 {
		az = base.I32_wrap_i64(a2>>63) ^ 2147483647
		goto L
	}
	cN = a2&281474976710655 | 281474976710656
	bG = 16495 - eI
	if bG&64 != 0 {
		goto br
	}
	if bG == 0 {
		fu = cM
		fv = cN
		goto M
	}
	lN = base.I64_extend_i32_u(bG)
	fu = cN<<(uint(base.I64_extend_i32_u(64-bG))%64) | int64(uint64(cM)>>(uint(lN)%64))
	fv = int64(uint64(cN) >> (uint(lN) % 64))
M:
	*(*int64)(unsafe.Add(a, uint32(bF))) = fu
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = fv
	kr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 0 <= a2 {
		goto bs
	}
	ks = 0 - kr
bt:
	az = ks
L:
	kt = 16
	m.G0 = bF + kt
	om = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[1]))))
	on = om | G&32
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(on)
	ku = c + 32
	oo = m.G0
	bH = oo - kt
	m.G0 = bH
	if az != 0 {
		goto bu
	}
	lQ = 0
	lR = 0
bv:
	*(*int64)(unsafe.Add(a, uint32(ku))) = lR
	*(*int64)(unsafe.Add(a, uint32(ku)+8)) = lQ
	m.G0 = bH + 16
	eJ = 16
	ky = c + eJ
	p0 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	p1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	op = m.G0
	bI = op - eJ
	m.G0 = bI
	m.StepsLeft = b - 1
	Fn23731(m, bI, cM, a2, p0, p1^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	p2 = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	p3 = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = p3
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = p2
	m.G0 = bI + eJ
	p4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	p5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	v = 0
	m.StepsLeft = b - 1
	Fn23739(m, c, p4, p5, v, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fw = r & 9223372036854775807
	lS = 9223090561878065152
	if fw == lS {
		goto bw
	}
	kz = base.B2i32(uint64(lS) < uint64(fw))
bx:
	if kz != 0 {
		kC = 1
		goto by
	}
	if B|v|(fw|0) == 0 {
		goto bz
	}
	if 0 <= r&v {
		goto bA
	}
	if r == v {
		goto bB
	}
	kB = base.B2i32(v < r)
bC:
	if kB != 0 {
		goto bD
	}
	kC = base.B2i32(B^v|(r^v) != 0)
by:
	bJ = kC
o:
	kD = 0
	kE = 1
	kF = bE + kE
	if base.B2i32(g&8 == kq)&base.B2i32(e <= kq)&base.B2i32(bJ == kD)|base.B2i32(kF-(c+448) != kE) == kD {
		goto bE
	}
	eK = kF
bF:
	C = 0
	fx = r & 9223372036854775807
	lT = 9223090561878065152
	if fx == lT {
		goto bG
	}
	kG = base.B2i32(uint64(lT) < uint64(fx))
bH:
	if kG != 0 {
		kJ = 1
		goto bI
	}
	if B|C|(fx|0) == 0 {
		goto bJ
	}
	if 0 <= r&C {
		goto bK
	}
	if r == C {
		goto bL
	}
	kI = base.B2i32(C < r)
bM:
	if kI != 0 {
		goto bN
	}
	kJ = base.B2i32(B^C|(r^C) != 0)
bI:
	bK = kJ
p:
	if bK != 0 {
		bE = eK
		a2 = r
		cM = B
		goto bq
	}
	kK = F - eH
	kL = kK + ko
	if 2147483645-kL < e {
		goto c
	}
	eL = g & 73728
	kM = 2
	bL = eK - (c + 448)
	if bL-kM < e {
		goto bO
	}
	kN = bL
bP:
	if e != 0 {
		goto bQ
	}
	eM = bL
bR:
	ai = eM + kL
	if eL|base.B2i32(d <= ai) != 0 {
		goto N
	}
	bM = d - ai
	eN = 256
	or = base.B2i32(uint32(bM) < uint32(eN))
	if uint32(bM) < uint32(eN) {
		goto bS
	}
	eO = eN
bT:
	if eO != 0 {
		goto bU
	}
bV:
	if or == 0 {
		goto bW
	}
	kP = bM
bX:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ou&32 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, kP, l0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
N:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 == 0 {
		goto bY
	}
bZ:
	if base.B2i32(eL != 65536)|base.B2i32(d <= ai) != 0 {
		goto O
	}
	bN = d - ai
	eQ = 256
	oy = base.B2i32(uint32(bN) < uint32(eQ))
	if uint32(bN) < uint32(eQ) {
		goto b0
	}
	eR = eQ
b1:
	if eR != 0 {
		goto b2
	}
b3:
	if oy == 0 {
		goto b4
	}
	kR = bN
b5:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oB&32 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, kR, l0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
O:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oD&32 == 0 {
		goto b6
	}
b7:
	aU = eM - bL
	if aU <= 0 {
		goto P
	}
	eT = 256
	oF = base.B2i32(uint32(aU) < uint32(eT))
	if uint32(aU) < uint32(eT) {
		goto b8
	}
	eU = eT
b9:
	if eU != 0 {
		goto ca
	}
cb:
	if oF == 0 {
		goto cc
	}
	kT = aU
cd:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, kT, l0)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
P:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 == 0 {
		goto ce
	}
cf:
	if base.B2i32(eL != 8192)|base.B2i32(d <= ai) != 0 {
		goto Q
	}
	bO = d - ai
	eW = 256
	oM = base.B2i32(uint32(bO) < uint32(eW))
	if uint32(bO) < uint32(eW) {
		goto cg
	}
	eX = eW
ch:
	if eX != 0 {
		goto ci
	}
cj:
	if oM == 0 {
		goto ck
	}
	kV = bO
cl:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oP&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, kV, l0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
Q:
	if ai < d {
		goto cm
	}
	kW = ai
cn:
	h = n
	j = kW
	k = f
	l = i
	goto b
x:
	if base.B2i32(eg != 8192)|base.B2i32(d <= ah) != 0 {
		goto R
	}
	bB = d - ah
	eB = 256
	oa = base.B2i32(uint32(bB) < uint32(eB))
	if uint32(bB) < uint32(eB) {
		goto co
	}
	eC = eB
cp:
	if eC != 0 {
		goto cq
	}
cr:
	if oa == 0 {
		goto cs
	}
	j2 = bB
ct:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if od&32 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, j2, l0)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
R:
	if ah < d {
		goto cu
	}
	j3 = ah
cv:
	h = n
	j = j3
	k = f
	l = i
	goto b
cw:
	if y < 0 {
		eA = y
		goto S
	}
	if uint32(O) < uint32(P) {
		goto cx
	}
	jT = O + 4
cy:
	cx = O
	bA = y
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jU != 0 {
		goto cA
	}
	n0 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(n0)
	aS = fA
cB:
	if O != cx {
		goto cC
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n1&32 == 0 {
		goto cD
	}
cE:
	ey = aS + 1
	if bA|bt == 0 {
		aT = ey
		goto q
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n3&32 != 0 {
		aT = ey
		goto q
	}
	m.StepsLeft = b - 1
	Fn23677(m, 8966392, 1, l0)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	aT = ey
q:
	ez = aq - aT
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n5&32 == 0 {
		goto cF
	}
cG:
	cz = bA - ez
	jZ = cx + 4
	if uint32(jT) <= uint32(jZ) {
		eA = cz
		goto S
	}
	if 0 <= cz {
		cx = jZ
		bA = cz
		goto cz
	}
	eA = cz
S:
	j0 = 18
	m.StepsLeft = b - 1
	Fn39(m, l0, 48, eA+j0, j0, 0)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n8&32 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn23677(m, ef, F-ef, l0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto x
cH:
	aV = D
	aA = h
	aj = 0
	ak = e
	aW = g
	aX = 8413440
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	goto n
j:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if mf != 46 {
		goto cI
	}
	ge = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if ge == 42 {
		goto cJ
	}
	gk = w + 1
	gl = ge - 48
	if 9 < uint32(gl) {
		goto cK
	}
	gm = gk
	c1 = 0
	c2 = gl
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c1) <= 214748364 {
		goto cM
	}
	c3 = -1
cN:
	c4 = gm + 1
	mi = int32(*(*int8)(unsafe.Add(a, uint32(c4))))
	gq = mi - 48
	if uint32(gq) < 10 {
		gm = c4
		c1 = c3
		c2 = gq
		goto cL
	}
	as = c4
	S = 1
	e = c3
h:
	c5 = as
	b2 = 0
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	if uint32(gr-123) < 4294967238 {
		goto g
	}
	gs = 1
	n = c5 + gs
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b2*58+gr)+uint32(_consts[2]))))
	if uint32((aG-gs)&255) < 8 {
		c5 = n
		b2 = aG
		goto cO
	}
	if aG != 27 {
		goto cP
	}
	if 0 <= aD {
		goto g
	}
	gu = 0
	if l0 == gu {
		h = n
		j = gu
		k = f
		l = i
		goto b
	}
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c6&32 != 0 {
		goto n
	}
	b3 = ar & -65537
	if ar&8192 != 0 {
		goto cQ
	}
	g = ar
cR:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	c7 = base.I32_extend8_s(gv)
	if gv&15 == 3 {
		goto cS
	}
	gw = c7
cT:
	if b2 != 0 {
		goto cU
	}
	G = c7
cV:
	switch G - 65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto cW
	default:
		goto cH
	case 2:
		goto cX
	case 18:
		goto cY
	case 23, 55:
		b4 = e
		a8 = g
		c8 = G
		goto U
	case 34:
		goto cZ
	case 35, 40:
		goto c0
	case 44:
		goto c1
	case 45:
		goto c2
	case 46:
		goto c3
	case 47:
		goto c4
	case 50:
		goto c5
	case 52:
		goto c6
	}
ay:
	aC = h
	fF = fE
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = fF & 255
	if fG != 0 {
		goto c8
	}
	X = aC
	cQ = aC
V:
	bY = cQ - h
	fI = f ^ 2147483647
	if fI < bY {
		goto c
	}
	if l0 == 0 {
		goto W
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if lX&32 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn23677(m, h, bY, l0)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
W:
	if bY != 0 {
		h = X
		j = bY
		k = f
		goto b
	}
	fJ = X + 1
	fK = -1
	cR = int32(*(*int8)(unsafe.Add(a, uint32(X)+1)))
	fL = cR - 48
	if 9 < uint32(fL) {
		a3 = fJ
		a4 = cR
		aD = fK
		a5 = l
		goto X
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if lZ != 36 {
		a3 = fJ
		a4 = cR
		aD = fK
		a5 = l
		goto X
	}
	l5 = int32(*(*int8)(unsafe.Add(a, uint32(X)+3)))
	a3 = X + 3
	a4 = l5
	aD = fL
	a5 = 1
X:
	cS = 0
	fM = a4 - 32
	if 31 < uint32(fM) {
		goto c9
	}
	fN = int32(1) << (uint(fM) % 32)
	if fN&75913 == 0 {
		goto da
	}
	fO = fN
	a6 = a3 + 1
	fP = cS
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = fO | fP
	cU = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	fQ = 32
	fR = cU - fQ
	if uint32(fQ) <= uint32(fR) {
		Q = a6
		a7 = cU
		Y = cT
		goto y
	}
	fS = 1
	fT = fS << (uint(fR) % 32)
	if fT&75913 != 0 {
		fO = fT
		a6 = a6 + fS
		fP = cT
		goto db
	}
	Q = a6
	a7 = cU
	Y = cT
y:
	if a7 == 42 {
		goto dc
	}
	fY = 0
	fZ = a7 - 48
	if 9 < uint32(fZ) {
		w = Q
		ar = Y
		d = fY
		i = a5
		goto j
	}
	aE = Q
	aF = fZ
	b0 = fY
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b0) <= 214748364 {
		goto dd
	}
	mc = int32(*(*int8)(unsafe.Add(a, uint32(aE)+1)))
	f2 = mc - 48
	if uint32(f2) < 10 {
		aE = aE + 1
		aF = f2
		b0 = -1
		goto Y
	}
	goto c
de:
	f3 = aC + 1
	md = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	aC = f3
	fF = md
	goto c7
c8:
	if fG != 37 {
		goto de
	}
	bX = aC
	cO = aC
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if lV != 37 {
		X = bX
		cQ = cO
		goto V
	}
	fH = cO + 1
	cP = bX + 2
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if lW == 37 {
		bX = cP
		cO = fH
		goto df
	}
	X = cP
	cQ = fH
	goto V
a:
	m.StepsLeft = b
	return 0
c9:
	Q = a3
	a7 = a4
	Y = cS
	goto y
da:
	Q = a3
	a7 = a4
	Y = cS
	goto y
dc:
	l6 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	cV = l6 - 48
	if 9 < uint32(cV) {
		goto Z
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if l7 != 36 {
		goto Z
	}
	if l0 == 0 {
		goto dg
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l3+cV<<4)))
	fU = l8
dh:
	cW = Q + 3
	bZ = fU
	cX = 1
di:
	if 0 <= bZ {
		w = cW
		ar = Y
		d = bZ
		i = cX
		goto j
	}
	w = cW
	ar = Y | 8192
	d = 0 - bZ
	i = cX
	goto j
Z:
	if a5 != 0 {
		goto g
	}
	fV = Q + 1
	if l0 == 0 {
		goto dj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = fX + 4
	l9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	cW = fV
	bZ = l9
	cX = 0
	goto di
dg:
	*(*int32)(unsafe.Add(a, uint32(l4+cV<<2))) = 10
	fU = 0
	goto dh
dj:
	fW = 0
	w = fV
	ar = Y
	d = fW
	i = fW
	goto j
dd:
	b1 = b0 * 10
	ma = base.B2i32(uint32(b1^2147483647) < uint32(aF))
	if uint32(b1^2147483647) < uint32(aF) {
		goto dk
	}
	cY = b1 + aF
dl:
	mb = int32(*(*int8)(unsafe.Add(a, uint32(aE)+1)))
	f0 = aE + 1
	f1 = mb - 48
	if uint32(f1) < 10 {
		aE = f0
		aF = f1
		b0 = cY
		goto Y
	}
	if uint32(b1^2147483647) < uint32(aF) {
		goto c
	}
	w = f0
	ar = Y
	d = cY
	i = a5
	goto j
dk:
	cY = -1
	goto dl
az:
	aY = 0
	goto i
d:
	cZ = R << 2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(cZ+l4)))
	if me != 0 {
		goto g
	}
	gd = cZ + 4
	if gd != 40 {
		cZ = gd
		goto dm
	}
	aY = 1
	goto i
aA:
	R = 1
	goto d
aB:
	R = 2
	goto d
aC:
	R = 3
	goto d
aD:
	R = 4
	goto d
aE:
	R = 5
	goto d
aF:
	R = 6
	goto d
aG:
	R = 7
	goto d
aH:
	R = 8
	goto d
aI:
	R = 9
	goto d
cI:
	as = w
	S = 0
	e = -1
	goto h
cJ:
	mg = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	c0 = mg - 48
	if 9 < uint32(c0) {
		goto aa
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if mh != 36 {
		goto aa
	}
	if l0 == 0 {
		goto dn
	}
	gf = 4
	gg = *(*int32)(unsafe.Add(a, uint32(l3+c0<<(uint(gf)%32))))
	as = w + gf
	S = base.B2i32(0 <= gg)
	e = gg
	goto h
aa:
	if i != 0 {
		goto g
	}
	gh = w + 2
	if l0 == 0 {
		goto do
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gi + 4
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	as = gh
	S = base.B2i32(0 <= gj)
	e = gj
	goto h
dn:
	*(*int32)(unsafe.Add(a, uint32(l4+c0<<2))) = 10
	as = w + 4
	S = 1
	e = 0
	goto h
do:
	as = gh
	S = 1
	e = 0
	goto h
cK:
	as = gk
	S = 1
	e = 0
	goto h
cM:
	gn = c1 * 10
	if uint32(gn^2147483647) < uint32(c2) {
		goto dp
	}
	gp = gn + c2
dq:
	c3 = gp
	goto cN
dp:
	gp = -1
	goto dq
cP:
	if aG == 0 {
		goto g
	}
	if 0 <= aD {
		goto dr
	}
	if l0 == 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	Fn38(m, c+416, aG, l2)
	a = m.M
	b = m.StepsLeft
	goto T
dr:
	if l0 != 0 {
		gt = l3 + aD<<4
		pf = *(*int64)(unsafe.Add(a, uint32(gt)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+424)) = pf
		pg = *(*int64)(unsafe.Add(a, uint32(gt)))
		*(*int64)(unsafe.Add(a, uint32(c)+416)) = pg
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aD<<2))) = aG
	fB = n
	fC = f
	fD = i
	goto ax
ds:
	aY = 0
	goto i
cQ:
	g = b3
	goto cR
cW:
	m0 = base.B2i32(e < 0)
	if S&m0 != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+416))
	cF = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 0
	if cF < 0 {
		goto dt
	}
	if g&2048 != 0 {
		goto du
	}
	dt = g & 1
	if dt != 0 {
		goto dv
	}
	he = 8413455
dw:
	ae = dt
	aK = he
	o = cF
	ca = base.B2i32(dt == 0)
ab:
	a0 = 0
	U = 9223090561878065152
	fg = o & 9223372036854775807
	if fg == U {
		goto dx
	}
	hf = base.B2i32(uint64(U) < uint64(fg))
dy:
	if hf != 0 {
		hi = 1
		goto dz
	}
	if t|a0|(fg|9223090561878065152) == 0 {
		goto dA
	}
	if 0 <= o&U {
		goto dB
	}
	if o == U {
		goto dC
	}
	hh = base.B2i32(U < o)
dD:
	if hh != 0 {
		goto dE
	}
	hi = base.B2i32(t^a0|(o^U) != 0)
dz:
	bc = hi
r:
	le = 9223090561878065152
	lf = o & 9223372036854775807
	if lf == le {
		goto dF
	}
	hj = base.B2i32(uint64(le) < uint64(lf))
dG:
	du = 0
	if base.B2i32(hj|0 == du)&base.B2i32(bc != du) == du {
		goto dH
	}
	hw = c + 352
	bf = c + 492
	nf = m.G0
	af = nf - 32
	m.G0 = af
	hx = base.I32_wrap_i64(int64(uint64(o) >> 48))
	hy = 32767
	dC = hx & hy
	if dC == hy {
		cG = t
		cH = o
		goto z
	}
	if dC == 0 {
		goto dI
	}
	hz = 16382
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC - hz
	cG = t
	cH = o&281474976710655 | base.I64_extend_i32_u(hx&32768|hz)<<48
z:
	*(*int64)(unsafe.Add(a, uint32(hw))) = cG
	*(*int64)(unsafe.Add(a, uint32(hw)+8)) = cH
	m.G0 = af + 32
	ll = *(*int64)(unsafe.Add(a, uint32(c)+352))
	lm = *(*int64)(unsafe.Add(a, uint32(c)+360))
	m.StepsLeft = b - 1
	Fn23731(m, c+336, ll, lm, ll, lm)
	a = m.M
	b = m.StepsLeft
	I = *(*int64)(unsafe.Add(a, uint32(c)+336))
	z = *(*int64)(unsafe.Add(a, uint32(c)+344))
	A = 0
	fh = z & 9223372036854775807
	ln = 9223090561878065152
	if fh == ln {
		goto dJ
	}
	hA = base.B2i32(uint64(ln) < uint64(fh))
dK:
	if hA != 0 {
		hD = 1
		goto dL
	}
	if I|A|(fh|0) == 0 {
		goto dM
	}
	if 0 <= z&A {
		goto dN
	}
	if z == A {
		goto dO
	}
	hC = base.B2i32(A < z)
dP:
	if hC != 0 {
		goto dQ
	}
	hD = base.B2i32(I^A|(z^A) != 0)
dL:
	bg = hD
s:
	if bg != 0 {
		goto dR
	}
	hG = G | 32
	if hG == 97 {
		goto J
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if e < 0 {
		goto dS
	}
	hH = e
dT:
	au = ni
	cc = hG
	lo = z
	lp = I
	av = hH
dU:
	cd = 0
	nj = base.B2i32(au < cd)
	if au < cd {
		goto dV
	}
	hK = 6912
dW:
	H = c + 496 + hK
	dD = H
	bU = lo
	cI = lp
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 0
	nk = m.G0
	bh = nk - 16
	m.G0 = bh
	if bU < 0 {
		aw = hL
		goto A
	}
	dE = base.I32_wrap_i64(int64(uint64(bU)>>48)) & 32767
	if uint32(dE) < 16383 {
		aw = hL
		goto A
	}
	if uint32(dE-16415) < 4294967264 {
		aw = -1
		goto A
	}
	cJ = bU&281474976710655 | 281474976710656
	bi = 16495 - dE
	if bi&64 != 0 {
		goto dY
	}
	if bi == 0 {
		fi = cI
		fj = cJ
		goto ac
	}
	lq = base.I64_extend_i32_u(bi)
	fi = cJ<<(uint(base.I64_extend_i32_u(64-bi))%64) | int64(uint64(cI)>>(uint(lq)%64))
	fj = int64(uint64(cJ) >> (uint(lq) % 64))
ac:
	*(*int64)(unsafe.Add(a, uint32(bh))) = fi
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = fj
	nl = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = nl
A:
	hM = 16
	m.G0 = bh + hM
	*(*int32)(unsafe.Add(a, uint32(dD))) = aw
	hN = c + 304
	nm = m.G0
	bj = nm - hM
	m.G0 = bj
	if aw != 0 {
		goto dZ
	}
	lr = 0
	ls = 0
d0:
	*(*int64)(unsafe.Add(a, uint32(hN))) = ls
	*(*int64)(unsafe.Add(a, uint32(hN)+8)) = lr
	m.G0 = bj + 16
	hP = c + 288
	pq = *(*int64)(unsafe.Add(a, uint32(c)+304))
	pr = *(*int64)(unsafe.Add(a, uint32(c)+312))
	nn = m.G0
	hQ = 16
	bk = nn - hQ
	m.G0 = bk
	m.StepsLeft = b - 1
	Fn23731(m, bk, cI, bU, pq, pr^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	ps = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	pt = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(hP))) = pt
	*(*int64)(unsafe.Add(a, uint32(hP)+8)) = ps
	m.G0 = bk + hQ
	pu = *(*int64)(unsafe.Add(a, uint32(c)+288))
	pv = *(*int64)(unsafe.Add(a, uint32(c)+296))
	u = 0
	m.StepsLeft = b - 1
	Fn23739(m, c+272, pu, pv, u, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	dF = dD + 4
	aB = *(*int64)(unsafe.Add(a, uint32(c)+272))
	V = *(*int64)(unsafe.Add(a, uint32(c)+280))
	fk = V & 9223372036854775807
	lt = 9223090561878065152
	if fk == lt {
		goto d1
	}
	hR = base.B2i32(uint64(lt) < uint64(fk))
d2:
	if hR != 0 {
		hU = 1
		goto d3
	}
	if aB|u|(fk|0) == 0 {
		goto d4
	}
	if 0 <= V&u {
		goto d5
	}
	if V == u {
		goto d6
	}
	hT = base.B2i32(u < V)
d7:
	if hT != 0 {
		goto d8
	}
	hU = base.B2i32(aB^u|(V^u) != 0)
d3:
	bl = hU
t:
	if bl != 0 {
		dD = dF
		bU = V
		cI = aB
		goto dX
	}
	if au <= 0 {
		goto d9
	}
	dG = dF
	dH = au
	aM = H
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = 29
	if uint32(hV) <= uint32(dH) {
		goto eb
	}
	dI = dH
ec:
	hW = dG - 4
	if uint32(hW) < uint32(aM) {
		bm = aM
		goto ad
	}
	ce = hW
	lu = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pw = int64(*(*uint32)(unsafe.Add(a, uint32(ce))))
	fl = pw<<(uint(base.I64_extend_i32_u(dI))%64) + lu
	lv = 1000000000
	fm = base.I64_div_u_s(fl, lv)
	px = fl - fm*lv
	*(*uint32)(unsafe.Add(a, uint32(ce))) = uint32(px)
	hX = ce - 4
	if uint32(aM) <= uint32(hX) {
		ce = hX
		lu = fm
		goto ed
	}
	if uint64(fl) < 1000000000 {
		bm = aM
		goto ad
	}
	hY = aM - 4
	*(*uint32)(unsafe.Add(a, uint32(hY))) = uint32(fm)
	bm = hY
ad:
	bn = dG
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bm) < uint32(bn) {
		goto ef
	}
eg:
	np = *(*int32)(unsafe.Add(a, uint32(c)+492))
	cf = np - dI
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = cf
	if 0 < cf {
		dG = bn
		dH = cf
		aM = bm
		goto ea
	}
	dJ = bn
	dK = cf
	dL = bm
eh:
	if dK < 0 {
		goto ei
	}
	ag = dJ
	N = dL
ej:
	if uint32(ag) <= uint32(N) {
		aO = 0
		goto ae
	}
	ia = (H - N) >> 2 * 9
	ib = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ib) < 10 {
		aO = ia
		goto ae
	}
	ic = 10
	id = ia
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = id + 1
	ig = ic * 10
	if uint32(ig) <= uint32(ib) {
		ic = ig
		id = ie
		goto ek
	}
	aO = ie
ae:
	if cc != 102 {
		goto el
	}
	ih = 0
em:
	ii = base.B2i32(cc == 103)
	ij = av - ih - ii&base.B2i32(av != 0)
	ik = 9
	if ij < (ag-H)>>2*ik-ik {
		goto en
	}
	d1 = ag
	O = N
	E = aO
eo:
	P = d1
	d2 = d1 - H
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = base.B2i32(uint32(P) <= uint32(O))
	if uint32(P) <= uint32(O) {
		goto eq
	}
	iU = 4
	iV = P - iU
	ny = *(*int32)(unsafe.Add(a, uint32(iV)))
	if ny == 0 {
		P = iV
		d2 = d2 - iU
		goto ep
	}
eq:
	if ii == 0 {
		goto er
	}
	iW = -1
	if av != 0 {
		goto es
	}
	d3 = 1
et:
	iX = base.B2i32(E < d3) & base.B2i32(-5 < E)
	if iX != 0 {
		goto eu
	}
	iY = iW
ev:
	br = iY + d3
	if iX != 0 {
		goto ew
	}
	iZ = -2
ex:
	cn = iZ + G
	i0 = g & 8
	if i0 != 0 {
		y = br
		aQ = cn
		bt = i0
		goto B
	}
	i1 = -9
	if uint32(P) <= uint32(O) {
		bs = i1
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if d4 == 0 {
		bs = i1
		goto C
	}
	i2 = 0
	nz = base.I32_rem_u_s(d4, int32(10))
	if nz != 0 {
		bs = i2
		goto C
	}
	i3 = i2
	i4 = 10
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = i3 - 1
	i6 = i4 * 10
	nA = base.I32_rem_u_s(d4, i6)
	if nA == 0 {
		i3 = i5
		i4 = i6
		goto ey
	}
	bs = i5
C:
	i7 = d2 >> 2 * 9
	if cn&-33 == 70 {
		goto ez
	}
	d7 = 0
	ja = i7 + E + bs - 9
	if d7 < ja {
		goto eA
	}
	d8 = d7
eB:
	if br < d8 {
		goto eC
	}
	jb = d8
eD:
	y = jb
	aQ = cn
	bt = d7
B:
	d9 = y | bt
	if d9 != 0 {
		goto eE
	}
	jc = 2147483646
eF:
	if jc < y {
		goto c
	}
	jd = 0
	ea = y + base.B2i32(d9 != jd) + 1
	nB = base.B2i32(aQ&-33 != 70)
	if nB == jd {
		goto eG
	}
	if E == 0 {
		goto eH
	}
	jg = E >> 31
	co = E ^ jg - jg
	jh = F
	ji = F
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = 1
	eb = jh - jj
	jk = 10
	jl = base.I32_div_u_s(co, jk)
	nC = co - jl*jk | 48
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(nC)
	jm = ji - jj
	if 9 < uint32(co) {
		co = jl
		jh = eb
		ji = jm
		goto eI
	}
	ec = eb
	cp = jm
eJ:
	if 1 < F-cp {
		cq = ec
		goto af
	}
	ed = ec + (c + 446 - cp)
	jn = cp - c - 446
	if jn == 0 {
		cq = ed
		goto af
	}
	base.MemoryFill(m, ed, int32(48), jn)
	cq = ed
af:
	ee = cq - 2
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(aQ)
	if E < 0 {
		goto eK
	}
	jo = 43
eL:
	*(*uint8)(unsafe.Add(a, uint32(cq-1))) = uint8(jo)
	jp = F - ee
	if ea^2147483647 < jp {
		goto c
	}
	jq = jp
	ef = ee
eM:
	jr = jq + ea
	if ae^2147483647 < jr {
		goto c
	}
	eg = g & 73728
	ah = jr + ae
	if eg|base.B2i32(d <= ah) != 0 {
		goto ag
	}
	bu = d - ah
	eh = 256
	nD = base.B2i32(uint32(bu) < uint32(eh))
	if uint32(bu) < uint32(eh) {
		goto eN
	}
	ei = eh
eO:
	if ei != 0 {
		goto eP
	}
eQ:
	if nD == 0 {
		goto eR
	}
	jt = bu
eS:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nG&32 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, jt, l0)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
ag:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 == 0 {
		goto eT
	}
eU:
	if base.B2i32(eg != 65536)|base.B2i32(d <= ah) != 0 {
		goto ah
	}
	bv = d - ah
	ek = 256
	nK = base.B2i32(uint32(bv) < uint32(ek))
	if uint32(bv) < uint32(ek) {
		goto eV
	}
	el = ek
eW:
	if el != 0 {
		goto eX
	}
eY:
	if nK == 0 {
		goto eZ
	}
	jv = bv
e0:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nN&32 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, jv, l0)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
ah:
	if aQ&-33 != 70 {
		goto cw
	}
	if uint32(H) < uint32(O) {
		goto e1
	}
	cr = O
e2:
	bw = cr
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if jw != 0 {
		goto e4
	}
	if bw != cr {
		eo = 9
		goto ai
	}
e5:
	nQ = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(nQ)
	aR = fA
u:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nR&32 == 0 {
		goto e6
	}
e7:
	cu = bw + 4
	if uint32(cu) <= uint32(H) {
		bw = cu
		goto e3
	}
	if d9 == 0 {
		goto aj
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nT&32 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn23677(m, 8966392, 1, l0)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
aj:
	if y <= 0 {
		goto e8
	}
	if uint32(P) <= uint32(cu) {
		goto e9
	}
	eq = cu
	by = y
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jF = *(*int32)(unsafe.Add(a, uint32(eq)))
	if jF == 0 {
		goto fb
	}
	cv = jF
	jG = aq
	jH = aq
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = 1
	bz = jG - jI
	jJ = 10
	jK = base.I32_div_u_s(cv, jJ)
	nV = cv - jK*jJ | 48
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nV)
	jL = jH - jI
	if 9 < uint32(cv) {
		cv = jK
		jG = bz
		jH = jL
		goto fc
	}
	if uint32(bz) <= uint32(c+448) {
		et = bz
		goto ak
	}
	jM = bz
	er = jL
fd:
	jN = c + 448
	es = jM + jN - er
	jO = er - jN
	if jO == 0 {
		et = es
		goto ak
	}
	base.MemoryFill(m, es, int32(48), jO)
	et = es
ak:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nW&32 == 0 {
		goto fe
	}
ff:
	eu = by - 9
	jR = eq + 4
	if uint32(P) <= uint32(jR) {
		cw = eu
		goto D
	}
	if 9 < by {
		eq = jR
		by = eu
		goto fa
	}
	cw = eu
D:
	jS = 9
	m.StepsLeft = b - 1
	Fn39(m, l0, 48, cw+jS, jS, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn39(m, l0, 32, d, at, g^8192)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if at < d {
		goto fg
	}
	hd = at
fh:
	h = n
	j = hd
	k = f
	l = i
	goto b
al:
	bb = 0
	dk = dj
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(dk)))
	if p == 0 {
		L = bb
		goto am
	}
	x = c + 372
	if x == 0 {
		goto fj
	}
	if x != 0 {
		goto fk
	}
	g5 = 1
fl:
	b9 = g5
fm:
	if b9 < 0 {
		goto n
	}
	if uint32(di-bb) < uint32(b9) {
		L = bb
		goto am
	}
	dn = bb + b9
	if uint32(dn) < uint32(di) {
		bb = dn
		dk = dk + 4
		goto fi
	}
	L = dn
am:
	if L < 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn39(m, l0, 32, d, L, g)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if L == 0 {
		goto fn
	}
	g6 = 0
	do = dj
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(do)))
	if q == 0 {
		at = L
		goto k
	}
	s = c + 372
	if s == 0 {
		goto fp
	}
	if s != 0 {
		goto fq
	}
	hc = 1
fr:
	dr = hc
fs:
	ds = dr + g6
	if uint32(L) < uint32(ds) {
		at = L
		goto k
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mX&32 == 0 {
		goto ft
	}
fu:
	if uint32(ds) < uint32(L) {
		g6 = ds
		do = do + 4
		goto fo
	}
	at = L
	goto k
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(c)+376)) = uint32(ld)
	gZ = c + 376
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = gZ
	di = -1
	dj = gZ
	goto al
cY:
	if e != 0 {
		goto fw
	}
	gY = 0
	m.StepsLeft = b - 1
	Fn39(m, l0, 32, d, gY, g)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	at = gY
	goto k
cX:
	ld = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if base.B2i32(ld == 0) == 0 {
		goto fv
	}
	kX = 0
	goto I
an:
	gV = 2147483647
	if uint32(gV) <= uint32(e) {
		goto fx
	}
	df = e
fy:
	m.StepsLeft = b - 1
	gW = Fn23699(m, aH, 0, df)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto fz
	}
	b8 = df
fA:
	dg = b8 + aH
	dh = 0
	gX = 8413440
	if dh <= e {
		aV = dg
		aA = aH
		aj = dh
		ak = b8
		aW = b3
		aX = gX
		goto f
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if mz == 0 {
		aV = dg
		aA = aH
		aj = dh
		ak = b8
		aW = b3
		aX = gX
		goto f
	}
	goto c
c5:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if gT != 0 {
		goto fB
	}
	gU = 8972994
fC:
	aH = gU
	goto an
c1:
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*int32)(unsafe.Add(a, _consts[3]))
	if gP == 0 {
		goto fD
	}
	gR = gP
fE:
	if uint32(gO) <= 76 {
		goto fF
	}
	gS = 0
fG:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[4]))))
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	m.StepsLeft = b - 1
	my = Fn23601(m, mw+44714472, mx)
	a = m.M
	b = m.StepsLeft
	aH = my
	goto an
cZ:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	kX = mv
	goto I
e:
	if S&base.B2i32(K < 0) != 0 {
		goto c
	}
	if S != 0 {
		goto fH
	}
	de = ad
fI:
	lc = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if lc != 0 {
		goto ao
	}
	if K != 0 {
		goto ao
	}
	aV = D
	aA = D
	aj = ab
	ak = 0
	aW = de
	aX = ac
	goto f
v:
	if uint64(aZ) < 4294967296 {
		goto fJ
	}
	gI = D
	cE = aZ
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = gI - 1
	lb = 10
	fe = base.I64_div_u_s(cE, lb)
	mt = base.I32_wrap_i64(cE-fe*lb) | 48
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(mt)
	if 42949672959 < uint64(cE) {
		gI = db
		cE = fe
		goto fK
	}
	dc = db
	ff = fe
fL:
	if ff == 0 {
		aa = dc
		K = e
		ab = a9
		ac = ba
		ad = g
		goto e
	}
	b7 = base.I32_wrap_i64(ff)
	gJ = dc
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = gJ - 1
	gK = 10
	gL = base.I32_div_u_s(b7, gK)
	mu = b7 - gL*gK | 48
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(mu)
	if 9 < uint32(b7) {
		b7 = gL
		gJ = dd
		goto fM
	}
	aa = dd
	K = e
	ab = a9
	ac = ba
	ad = g
	goto e
c0:
	cD = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if cD < 0 {
		goto fN
	}
	if g&2048 != 0 {
		goto fO
	}
	gG = g & 1
	if gG != 0 {
		goto fP
	}
	gH = 8413440
fQ:
	a9 = gG
	aZ = cD
	ba = gH
	goto v
c3:
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if base.B2i32(k8 == 0) == 0 {
		goto fR
	}
	b6 = D
fS:
	da = 0
	gD = 8413440
	if g&8 == da {
		aa = b6
		K = e
		ab = da
		ac = gD
		ad = g
		goto e
	}
	gE = c + 409 - b6
	if gE < e {
		goto fT
	}
	gF = gE
fU:
	aa = b6
	K = gF
	ab = da
	ac = gD
	ad = g
	goto e
U:
	gz = 0
	gA = 8413440
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if k6 == 0 {
		goto fV
	}
	gB = D
	fc = k6
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = gB - 1
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc)&15)+uint32(_consts[1]))))
	mr = mq | c8&32
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mr)
	k7 = int64(uint64(fc) >> 4)
	if k7 != 0 {
		gB = b5
		fc = k7
		goto fW
	}
	if a8&8 == 0 {
		aa = b5
		K = b4
		ab = gz
		ac = gA
		ad = a8
		goto e
	}
	aa = b5
	K = b4
	ab = 2
	ac = int32(uint32(c8)>>4) + 8413440
	ad = a8
	goto e
c4:
	gx = 8
	if uint32(e) <= uint32(gx) {
		goto fX
	}
	gy = e
fY:
	b4 = gy
	a8 = g | 8
	c8 = 120
	goto U
c2:
	Z = 0
	switch b2 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2:
		goto f1
	case 3:
		goto f2
	case 4:
		goto f3
	default:
		h = n
		j = Z
		k = f
		l = i
		goto b
	case 6:
		goto f4
	case 7:
		goto f5
	}
c6:
	ph = *(*int64)(unsafe.Add(a, uint32(c)+416))
	a9 = 0
	aZ = ph
	ba = 8413440
	goto v
cS:
	gw = c7 & -45
	goto cT
cU:
	G = gw
	goto cV
f5:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(mp))) = base.I64_extend_i32_s(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f4:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mo))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
f3:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint8)(unsafe.Add(a, uint32(mn))) = uint8(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f2:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint16)(unsafe.Add(a, uint32(mm))) = uint16(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f1:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(ml))) = base.I64_extend_i32_s(f)
	h = n
	j = Z
	k = f
	l = i
	goto b
f0:
	mk = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mk))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
fZ:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(mj))) = f
	h = n
	j = Z
	k = f
	l = i
	goto b
fX:
	gy = gx
	goto fY
fV:
	aa = D
	K = b4
	ab = gz
	ac = gA
	ad = a8
	goto e
fR:
	gC = D
	fd = k8
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = gC - 1
	ms = base.I32_wrap_i64(fd)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(ms)
	k9 = int64(uint64(fd) >> 3)
	if k9 != 0 {
		gC = c9
		fd = k9
		goto f6
	}
	b6 = c9
	goto fS
fT:
	gF = e
	goto fU
fN:
	la = 0 - cD
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = la
	a9 = 1
	aZ = la
	ba = 8413440
	goto v
fO:
	a9 = 1
	aZ = cD
	ba = 8413441
	goto v
fP:
	gH = 8413442
	goto fQ
fJ:
	dc = D
	ff = aZ
	goto fL
fH:
	de = ad & -65537
	goto fI
ao:
	gM = base.B2i32(lc == 0) + (D - aa)
	if gM < K {
		goto f7
	}
	gN = gM
f8:
	aV = D
	aA = aa
	aj = ab
	ak = gN
	aW = de
	aX = ac
	goto f
f7:
	gN = K
	goto f8
fD:
	gQ = 62910020
	*(*int32)(unsafe.Add(a, _consts[3])) = gQ
	gR = gQ
	goto fE
fF:
	gS = gO
	goto fG
fB:
	gU = gT
	goto fC
fx:
	df = gV
	goto fy
fz:
	b8 = gW - aH
	goto fA
fw:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+416))
	di = e
	dj = mA
	goto al
fj:
	b9 = 0
	goto fm
fk:
	if uint32(p) <= 127 {
		goto f9
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if g0 != 0 {
		goto ga
	}
	g1 = 62910020
	*(*int32)(unsafe.Add(a, _consts[3])) = g1
	g2 = g1
gb:
	mC = *(*int32)(unsafe.Add(a, uint32(g2)))
	if mC == 0 {
		goto gc
	}
	if uint32(p) <= 2047 {
		goto gd
	}
	if base.B2i32(p&-8192 != 57344)&base.B2i32(55296 <= uint32(p)) == 0 {
		goto ge
	}
	if uint32(p-65536) <= 1048575 {
		goto gf
	}
gg:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	aI = -1
l:
	g5 = aI
	goto fl
f9:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(p)
	aI = 1
	goto l
ga:
	g2 = g0
	goto gb
gc:
	if p&-128 != 57216 {
		goto gg
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(p)
	aI = 1
	goto l
gd:
	mD = p&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mD)
	mE = int32(uint32(p)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mE)
	aI = 2
	goto l
ge:
	g3 = 63
	g4 = 128
	mF = p&g3 | g4
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(mF)
	mG = int32(uint32(p)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mG)
	mH = int32(uint32(p)>>6)&g3 | g4
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mH)
	aI = 3
	goto l
gf:
	dl = 63
	dm = 128
	mI = p&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(mI)
	mJ = int32(uint32(p)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(mJ)
	mK = int32(uint32(p)>>6)&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(mK)
	mL = int32(uint32(p)>>12)&dl | dm
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(mL)
	aI = 4
	goto l
fn:
	at = 0
	goto k
fp:
	dr = 0
	goto fs
fq:
	if uint32(q) <= 127 {
		goto gh
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[3]))
	if g7 != 0 {
		goto gi
	}
	g8 = 62910020
	*(*int32)(unsafe.Add(a, _consts[3])) = g8
	g9 = g8
gj:
	mN = *(*int32)(unsafe.Add(a, uint32(g9)))
	if mN == 0 {
		goto gk
	}
	if uint32(q) <= 2047 {
		goto gl
	}
	if base.B2i32(q&-8192 != 57344)&base.B2i32(55296 <= uint32(q)) == 0 {
		goto gm
	}
	if uint32(q-65536) <= 1048575 {
		goto gn
	}
gp:
	*(*int32)(unsafe.Add(a, _consts[0])) = 25
	aJ = -1
m:
	hc = aJ
	goto fr
gh:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(q)
	aJ = 1
	goto m
gi:
	g9 = g7
	goto gj
gk:
	if q&-128 != 57216 {
		goto gp
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(q)
	aJ = 1
	goto m
gl:
	mO = q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mO)
	mP = int32(uint32(q)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mP)
	aJ = 2
	goto m
gm:
	ha = 63
	hb = 128
	mQ = q&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(mQ)
	mR = int32(uint32(q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mR)
	mS = int32(uint32(q)>>6)&ha | hb
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mS)
	aJ = 3
	goto m
gn:
	dp = 63
	dq = 128
	mT = q&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(mT)
	mU = int32(uint32(q)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(mU)
	mV = int32(uint32(q)>>6)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(mV)
	mW = int32(uint32(q)>>12)&dp | dq
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(mW)
	aJ = 4
	goto m
ft:
	m.StepsLeft = b - 1
	Fn23677(m, s, dr, l0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto fu
fg:
	hd = d
	goto fh
dt:
	ae = 1
	aK = 8413454
	o = cF ^ int64(-9223372036854775807-1)
	ca = 0
	goto ab
du:
	ae = 1
	aK = 8413457
	o = cF
	ca = 0
	goto ab
dv:
	he = 8413460
	goto dw
dx:
	hf = base.B2i32(t != a0)
	goto dy
dA:
	bc = 0
	goto r
dB:
	if o == U {
		goto gq
	}
	hg = base.B2i32(o < U)
gr:
	if hg != 0 {
		goto gs
	}
	bc = base.B2i32(t^a0|(o^U) != 0)
	goto r
gq:
	hg = base.B2i32(uint64(t) < uint64(a0))
	goto gr
gs:
	bc = -1
	goto r
dC:
	hh = base.B2i32(uint64(a0) < uint64(t))
	goto dD
dE:
	bc = -1
	goto r
dF:
	hj = base.B2i32(t != 0)
	goto dG
dH:
	lg = o & 9223372036854775807
	lh = 9223090561878065152
	if lg == lh {
		goto gt
	}
	hk = base.B2i32(uint64(lh) < uint64(lg))
gu:
	li = o & 9223372036854775807
	lj = 9223090561878065152
	if li == lj {
		goto gv
	}
	hl = base.B2i32(uint64(lj) < uint64(li))
gw:
	aL = ae + 3
	if g&8192|base.B2i32(uint32(d) <= uint32(aL)) != 0 {
		cb = c6
		goto ap
	}
	bd = d - aL
	dv = 256
	m1 = base.B2i32(uint32(bd) < uint32(dv))
	if uint32(bd) < uint32(dv) {
		goto gx
	}
	dw = dv
gy:
	if dw != 0 {
		goto gz
	}
gA:
	if m1 == 0 {
		goto gB
	}
	hn = bd
	dy = c6
gC:
	if dy&32 != 0 {
		cb = dy
		goto ap
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, hn, l0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = m6
ap:
	if cb&32 != 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	Fn23677(m, aK, ae, l0)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ho = m8
gE:
	if ho&32 == 0 {
		goto gF
	}
gG:
	if base.B2i32(g&73728 != 8192)|base.B2i32(uint32(d) <= uint32(aL)) != 0 {
		goto aq
	}
	be = d - aL
	dz = 256
	na = base.B2i32(uint32(be) < uint32(dz))
	if uint32(be) < uint32(dz) {
		goto gH
	}
	dA = dz
gI:
	if dA != 0 {
		goto gJ
	}
gK:
	if na == 0 {
		goto gL
	}
	hu = be
gM:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, hu, l0)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
aq:
	if uint32(aL) < uint32(d) {
		goto gN
	}
	hv = aL
gO:
	h = n
	j = hv
	k = f
	l = i
	goto b
gt:
	hk = base.B2i32(t != 0)
	goto gu
gv:
	hl = base.B2i32(t != 0)
	goto gw
gx:
	dw = bd
	goto gy
gz:
	base.MemoryFill(m, c+7872, int32(32), dw)
	goto gA
gB:
	hm = bd
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if m2&32 == 0 {
		goto gQ
	}
gR:
	dx = hm - 256
	if 255 < uint32(dx) {
		hm = dx
		goto gP
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hn = dx
	dy = m4
	goto gC
gQ:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto gR
gD:
	ho = cb
	goto gE
gF:
	hp = G & 32
	if hp != 0 {
		goto gS
	}
	hq = 8854248
gT:
	if hp != 0 {
		goto gU
	}
	hr = 8870414
gV:
	if hk|hl != 0 {
		goto gW
	}
	hs = hr
gX:
	m.StepsLeft = b - 1
	Fn23677(m, hs, 3, l0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto gG
gS:
	hq = 8602006
	goto gT
gU:
	hr = 8653104
	goto gV
gW:
	hs = hq
	goto gX
gH:
	dA = be
	goto gI
gJ:
	base.MemoryFill(m, c+7872, int32(32), dA)
	goto gK
gL:
	ht = be
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nb&32 == 0 {
		goto gZ
	}
g0:
	dB = ht - 256
	if 255 < uint32(dB) {
		ht = dB
		goto gY
	}
	hu = dB
	goto gM
gZ:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto g0
gN:
	hv = d
	goto gO
dI:
	lk = 0
	m.StepsLeft = b - 1
	ng = Fn23732(m, t, o, lk, lk)
	a = m.M
	b = m.StepsLeft
	if ng != 0 {
		m.StepsLeft = b - 1
		Fn23739(m, af, t, o, 0, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		pi = *(*int64)(unsafe.Add(a, uint32(af)))
		pj = *(*int64)(unsafe.Add(a, uint32(af)+8))
		m.StepsLeft = b - 1
		Fn23630(m, af+16, pi, pj, bf)
		a = m.M
		b = m.StepsLeft
		pk = *(*int64)(unsafe.Add(a, uint32(af)+24))
		pl = *(*int64)(unsafe.Add(a, uint32(af)+16))
		nh = *(*int32)(unsafe.Add(a, uint32(bf)))
		*(*int32)(unsafe.Add(a, uint32(bf))) = nh - 120
		cG = pl
		cH = pk
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	cG = t
	cH = o
	goto z
g1:
	m.StepsLeft = b - 1
	Fn23739(m, c+320, I, z, 0, 4619285842798575616)
	a = m.M
	b = m.StepsLeft
	hI = hE - 29
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = hI
	pm = *(*int64)(unsafe.Add(a, uint32(c)+328))
	pn = *(*int64)(unsafe.Add(a, uint32(c)+320))
	if e < 0 {
		goto g2
	}
	hJ = e
g3:
	au = hI
	cc = hF
	lo = pm
	lp = pn
	av = hJ
	goto dU
dJ:
	hA = base.B2i32(I != A)
	goto dK
dM:
	bg = 0
	goto s
dN:
	if z == A {
		goto g4
	}
	hB = base.B2i32(z < A)
g5:
	if hB != 0 {
		goto g6
	}
	bg = base.B2i32(I^A|(z^A) != 0)
	goto s
g4:
	hB = base.B2i32(uint64(I) < uint64(A))
	goto g5
g6:
	bg = -1
	goto s
dO:
	hC = base.B2i32(uint64(A) < uint64(I))
	goto dP
dQ:
	bg = -1
	goto s
dR:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = hE - 1
	hF = G | 32
	if hF != 97 {
		goto g1
	}
	goto J
dS:
	hH = 6
	goto dT
g2:
	hJ = 6
	goto g3
dV:
	hK = cd
	goto dW
dY:
	fi = int64(uint64(cJ) >> (uint(base.I64_extend_i32_u(bi+-64)) % 64))
	fj = 0
	goto ac
dZ:
	hO = base.I32_clz(aw)
	m.StepsLeft = b - 1
	Fn23742(m, bj, base.I64_extend_i32_u(aw), 0, 112-(hO^31))
	a = m.M
	b = m.StepsLeft
	po = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	pp = *(*int64)(unsafe.Add(a, uint32(bj)))
	lr = po ^ 281474976710656 + base.I64_extend_i32_u(16414-hO)<<48
	ls = pp
	goto d0
d1:
	hR = base.B2i32(aB != u)
	goto d2
d4:
	bl = 0
	goto t
d5:
	if V == u {
		goto g7
	}
	hS = base.B2i32(V < u)
g8:
	if hS != 0 {
		goto g9
	}
	bl = base.B2i32(aB^u|(V^u) != 0)
	goto t
g7:
	hS = base.B2i32(uint64(aB) < uint64(u))
	goto g8
g9:
	bl = -1
	goto t
d6:
	hT = base.B2i32(uint64(u) < uint64(aB))
	goto d7
d8:
	bl = -1
	goto t
d9:
	dJ = dF
	dK = au
	dL = H
	goto eh
eb:
	dI = hV
	goto ec
ef:
	hZ = bn - 4
	no = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if no == 0 {
		bn = hZ
		goto ee
	}
	goto eg
ei:
	nq = base.I32_div_u_s(av+45, int32(9))
	h0 = nq + 1
	ax = dJ
	h1 = dK
	aN = dL
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = 9
	h3 = 0 - h1
	if uint32(h2) <= uint32(h3) {
		goto hb
	}
	bo = h3
hc:
	if uint32(ax) <= uint32(aN) {
		goto hd
	}
	h5 = -1
	cg = aN
	h6 = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = h6 + int32(uint32(h7)>>(uint(bo)%32))
	dM = int32(int64(h5<<(uint(bo)%32))^int64(h5)) & h7 * int32(base.Ui32(int32(1000000000))>>(uint(bo)%32))
	h8 = cg + 4
	if uint32(h8) < uint32(ax) {
		cg = h8
		h6 = dM
		goto he
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ns != 0 {
		goto hf
	}
	dN = 4
hg:
	if dM == 0 {
		ch = ax
		dO = dN
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dM
	ch = ax + 4
	dO = dN
ar:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+492))
	dP = nt + bo
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dP
	dQ = dO + aN
	if cc == 102 {
		goto hh
	}
	dR = dQ
hi:
	h9 = 2
	if h0 < (ch-dR)>>(uint(h9)%32) {
		goto hj
	}
	dS = ch
hk:
	if dP < 0 {
		ax = dS
		h1 = dP
		aN = dQ
		goto ha
	}
	ag = dS
	N = dQ
	goto ej
hb:
	bo = h2
	goto hc
hd:
	nr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if nr != 0 {
		goto hl
	}
	h4 = 4
hm:
	ch = ax
	dO = h4
	goto ar
hl:
	h4 = 0
	goto hm
hf:
	dN = 0
	goto hg
hh:
	dR = H
	goto hi
hj:
	dS = dR + h0<<(uint(h9)%32)
	goto hk
el:
	ih = aO
	goto em
en:
	il = ij + 147456
	im = base.I32_div_s(il, int32(9))
	in = im << 2
	if au < cd {
		goto hn
	}
	dT = -58620
ho:
	T = in + (dT + (c + 496))
	dU = 10
	dV = il - im*9
	if 7 < dV {
		ay = dU
		goto as
	}
	io = 8 - dV
	ip = 7
	iq = io & ip
	if uint32(ip) <= uint32(dV-1) {
		goto hp
	}
	iu = dU
hq:
	iv = iu
	iw = iq
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = iv * 10
	iy = iw - 1
	if iy != 0 {
		iv = ix
		iw = iy
		goto hr
	}
	ay = ix
as:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	iz = base.I32_div_u_s(dX, ay)
	ci = dX - iz*ay
	iA = T + 4
	if base.B2i32(ci == 0)&base.B2i32(iA == ag) != 0 {
		ck = N
		cl = aO
		cm = T
		goto E
	}
	if iz&1 == 0 {
		goto hs
	}
ht:
	W = 1
	cK = 4643211215818981376
at:
	ly = 4611545280939032576
	if ag == iA {
		goto hu
	}
	lz = ly
hv:
	iB = int32(uint32(ay) >> 1)
	if ci != iB {
		goto hw
	}
	lA = lz
hx:
	if uint32(ci) < uint32(iB) {
		goto hy
	}
	cL = lA
hz:
	if ca != 0 {
		J = cK
		fn = cL
		goto au
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if nv != 45 {
		J = cK
		fn = cL
		goto au
	}
	J = -4580160821035794432
	fn = cL | int64(-9223372036854775807-1)
au:
	iC = dX - ci
	*(*int32)(unsafe.Add(a, uint32(T))) = iC
	lB = 0
	m.StepsLeft = b - 1
	Fn23731(m, c+256, W, J, lB, fn)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	an = *(*int64)(unsafe.Add(a, uint32(c)+264))
	iD = 1
	fo = an & 9223372036854775807
	lC = 9223090561878065152
	if fo == lC {
		goto hA
	}
	iE = base.B2i32(uint64(lC) < uint64(fo))
hB:
	if iE != 0 {
		dY = iD
		goto av
	}
	fp = J & 9223372036854775807
	lD = 9223090561878065152
	if fp == lD {
		goto hC
	}
	iF = base.B2i32(uint64(lD) < uint64(fp))
hD:
	if iF != 0 {
		dY = iD
		goto av
	}
	if a1|W|(fo|fp) == 0 {
		goto hE
	}
	if 0 <= an&J {
		goto hF
	}
	if an == J {
		goto hG
	}
	iH = base.B2i32(J < an)
hH:
	if iH != 0 {
		goto hI
	}
	dY = base.B2i32(a1^W|(an^J) != 0)
av:
	bp = dY
w:
	if bp == 0 {
		ck = N
		cl = aO
		cm = T
		goto E
	}
	iI = ay + iC
	*(*int32)(unsafe.Add(a, uint32(T))) = iI
	if 1000000000 <= uint32(iI) {
		goto hJ
	}
	bq = N
	d0 = T
hK:
	iM = (H - bq) >> 2 * 9
	iN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(iN) < 10 {
		ck = bq
		cl = iM
		cm = d0
		goto E
	}
	iO = 10
	iP = iM
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = iP + 1
	iR = iO * 10
	if uint32(iR) <= uint32(iN) {
		iO = iR
		iP = iQ
		goto hL
	}
	ck = bq
	cl = iQ
	cm = d0
E:
	iS = cm + 4
	if uint32(iS) < uint32(ag) {
		goto hM
	}
	iT = ag
hN:
	d1 = iT
	O = ck
	E = cl
	goto eo
hn:
	dT = -65532
	goto ho
hp:
	ir = dU
	is = io & -8
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = ir * 100000000
	it = is - 8
	if it != 0 {
		ir = dW
		is = it
		goto hO
	}
	if iq == 0 {
		ay = dW
		goto as
	}
	iu = dW
	goto hq
hs:
	lw = 4643211215818981376
	lx = 0
	if base.B2i32(ay != 1000000000)|base.B2i32(uint32(T) <= uint32(N)) != 0 {
		W = lx
		cK = lw
		goto at
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(T-4))))
	if nu&1 == 0 {
		W = lx
		cK = lw
		goto at
	}
	goto ht
hu:
	lz = 4611404543450677248
	goto hv
hw:
	lA = ly
	goto hx
hy:
	cL = 4611123068473966592
	goto hz
hA:
	iE = base.B2i32(a1 != lB)
	goto hB
hC:
	iF = base.B2i32(W != 0)
	goto hD
hE:
	bp = 0
	goto w
hF:
	if an == J {
		goto hP
	}
	iG = base.B2i32(an < J)
hQ:
	if iG != 0 {
		goto hR
	}
	bp = base.B2i32(a1^W|(an^J) != 0)
	goto w
hP:
	iG = base.B2i32(uint64(a1) < uint64(W))
	goto hQ
hR:
	bp = -1
	goto w
hG:
	iH = base.B2i32(uint64(W) < uint64(a1))
	goto hH
hI:
	bp = -1
	goto w
hJ:
	aP = c + 492 + (dT + in)
	cj = N
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 0
	if uint32(aP) < uint32(cj) {
		goto hT
	}
	dZ = cj
hU:
	nw = *(*int32)(unsafe.Add(a, uint32(aP)))
	iK = nw + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iK
	iL = aP - 4
	if 999999999 < uint32(iK) {
		aP = iL
		cj = dZ
		goto hS
	}
	bq = dZ
	d0 = iL + 4
	goto hK
hT:
	iJ = cj - 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	dZ = iJ
	goto hU
hM:
	iT = iS
	goto hN
er:
	y = av
	aQ = G
	bt = g & 8
	goto B
es:
	d3 = av
	goto et
eu:
	iY = E ^ iW
	goto ev
ew:
	iZ = -1
	goto ex
ez:
	d5 = 0
	i8 = bs + i7 - 9
	if d5 < i8 {
		goto hV
	}
	d6 = d5
hW:
	if br < d6 {
		goto hX
	}
	i9 = d6
hY:
	y = i9
	aQ = cn
	bt = d5
	goto B
hV:
	d6 = i8
	goto hW
hX:
	i9 = br
	goto hY
eA:
	d8 = ja
	goto eB
eC:
	jb = br
	goto eD
eE:
	jc = 2147483645
	goto eF
eG:
	if ea^2147483647 < E {
		goto c
	}
	je = 0
	if je < E {
		goto hZ
	}
	jf = je
h0:
	jq = jf
	ef = ca
	goto eM
hZ:
	jf = E
	goto h0
eH:
	ec = F
	cp = F
	goto eJ
eK:
	jo = 45
	goto eL
eN:
	ei = bu
	goto eO
eP:
	base.MemoryFill(m, c+7872, int32(32), ei)
	goto eQ
eR:
	js = bu
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nE&32 == 0 {
		goto h2
	}
h3:
	ej = js - 256
	if 255 < uint32(ej) {
		js = ej
		goto h1
	}
	jt = ej
	goto eS
h2:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h3
eT:
	m.StepsLeft = b - 1
	Fn23677(m, aK, ae, l0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto eU
eV:
	el = bv
	goto eW
eX:
	base.MemoryFill(m, c+7872, int32(48), el)
	goto eY
eZ:
	ju = bv
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nL&32 == 0 {
		goto h5
	}
h6:
	em = ju - 256
	if 255 < uint32(em) {
		ju = em
		goto h4
	}
	jv = em
	goto e0
h5:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto h6
e1:
	cr = H
	goto e2
ai:
	ep = c + 448
	jD = eo + fz
	if uint32(ep) < uint32(jD) {
		goto h7
	}
	bx = jD
h8:
	jE = eo + ep - bx
	if jE == 0 {
		aR = bx
		goto u
	}
	base.MemoryFill(m, bx, int32(48), jE)
	aR = bx
	goto u
e4:
	cs = jw
	en = 8
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = c + 448
	jy = 10
	jz = base.I32_div_u_s(cs, jy)
	nP = cs - jz*jy | 48
	*(*uint8)(unsafe.Add(a, uint32(jx+en))) = uint8(nP)
	ct = en - 1
	if 9 < uint32(cs) {
		cs = jz
		en = ct
		goto h9
	}
	jA = ct + 1
	jB = jx + jA
	if bw != cr {
		goto ia
	}
	if ct != 8 {
		aR = jB
		goto u
	}
	goto e5
ia:
	jC = 2
	if ct+jC < jC {
		aR = jB
		goto u
	}
	eo = jA
	goto ai
h7:
	bx = ep
	goto h8
e6:
	m.StepsLeft = b - 1
	Fn23677(m, aR, aq-aR, l0)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto e7
e8:
	cw = y
	goto D
e9:
	cw = y
	goto D
fb:
	jM = aq
	er = aq
	goto fd
fe:
	jP = 9
	if uint32(jP) <= uint32(by) {
		goto ib
	}
	jQ = by
ic:
	m.StepsLeft = b - 1
	Fn23677(m, et, jQ, l0)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto ff
ib:
	jQ = jP
	goto ic
cx:
	jT = P
	goto cy
cA:
	cy = jU
	jV = aq
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = jV - 1
	ew = 10
	jW = base.I32_div_u_s(cy, ew)
	nZ = cy - jW*ew | 48
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(nZ)
	if base.B2i32(uint32(cy) < uint32(ew)) == 0 {
		cy = jW
		jV = ev
		goto id
	}
	aS = ev
	goto cB
cC:
	ex = c + 448
	if uint32(aS) <= uint32(ex) {
		aT = aS
		goto q
	}
	jX = aS - ex
	if jX != 0 {
		goto ie
	}
ig:
	aT = c + 448
	goto q
ie:
	base.MemoryFill(m, ex, int32(48), jX)
	goto ig
cD:
	m.StepsLeft = b - 1
	Fn23677(m, aS, 1, l0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	goto cE
cF:
	if ez < bA {
		goto ih
	}
	jY = bA
ii:
	m.StepsLeft = b - 1
	Fn23677(m, aT, jY, l0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto cG
ih:
	jY = ez
	goto ii
co:
	eC = bB
	goto cp
cq:
	base.MemoryFill(m, c+7872, int32(32), eC)
	goto cr
cs:
	j1 = bB
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ob&32 == 0 {
		goto ik
	}
il:
	eD = j1 - 256
	if 255 < uint32(eD) {
		j1 = eD
		goto ij
	}
	j2 = eD
	goto ct
ik:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto il
cu:
	j3 = d
	goto cv
bg:
	kd = j6
	fq = 4612530443357519872
	fr = 0
	goto bi
bj:
	ke = kd
	lI = fq
	lJ = fr
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	ap = 4612530443357519872
	m.StepsLeft = b - 1
	Fn23739(m, c+224, lJ, lI, ao, ap)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(c)+224))
	pz = *(*int64)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn23739(m, c+208, py, pz, ao, ap)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn23739(m, c+192, pA, pB, ao, ap)
	a = m.M
	b = m.StepsLeft
	pC = *(*int64)(unsafe.Add(a, uint32(c)+192))
	pD = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn23739(m, c+176, pC, pD, ao, ap)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(c)+176))
	pF = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn23739(m, c+160, pE, pF, ao, ap)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(c)+160))
	pH = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn23739(m, c+144, pG, pH, ao, ap)
	a = m.M
	b = m.StepsLeft
	pI = *(*int64)(unsafe.Add(a, uint32(c)+144))
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn23739(m, c+128, pI, pJ, ao, ap)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint32(c)+128))
	pL = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn23739(m, c+112, pK, pL, ao, ap)
	a = m.M
	b = m.StepsLeft
	lK = *(*int64)(unsafe.Add(a, uint32(c)+120))
	lL = *(*int64)(unsafe.Add(a, uint32(c)+112))
	kf = ke - 8
	if kf != 0 {
		ke = kf
		lI = lK
		lJ = lL
		goto im
	}
	bV = lK
	bW = lL
	goto bk
bl:
	kg = c - -64
	lM = int64(-9223372036854775807 - 1)
	og = m.G0
	kh = 16
	bC = og - kh
	m.G0 = bC
	m.StepsLeft = b - 1
	Fn23731(m, bC, I, z^lM, bW, bV^lM)
	a = m.M
	b = m.StepsLeft
	pM = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	pN = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(kg))) = pN
	*(*int64)(unsafe.Add(a, uint32(kg)+8)) = pM
	m.G0 = bC + kh
	pO = *(*int64)(unsafe.Add(a, uint32(c)+64))
	pP = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn23731(m, c+48, bW, bV, pO, pP)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	pR = *(*int64)(unsafe.Add(a, uint32(c)+48))
	fs = pQ ^ int64(-9223372036854775807-1)
	ft = pR
	goto K
bm:
	kk = cA >> 31
	cB = cA ^ kk - kk
	kl = F
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = kl - 1
	eF = 10
	km = base.I32_div_u_s(cB, eF)
	oi = cB - km*eF | 48
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(oi)
	if base.B2i32(uint32(cB) < uint32(eF)) == 0 {
		cB = km
		kl = eE
		goto in
	}
	eG = eE
	goto bn
bo:
	kp = 45
	goto bp
br:
	fu = int64(uint64(cN) >> (uint(base.I64_extend_i32_u(bG+-64)) % 64))
	fv = 0
	goto M
bs:
	ks = kr
	goto bt
bu:
	kv = az >> 31
	kw = az ^ kv - kv
	lO = 0
	kx = base.I32_clz(kw)
	m.StepsLeft = b - 1
	Fn23742(m, bH, base.I64_extend_i32_u(kw), lO, kx+81)
	a = m.M
	b = m.StepsLeft
	pY = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if az < 0 {
		goto io
	}
	lP = lO
ip:
	pZ = *(*int64)(unsafe.Add(a, uint32(bH)))
	lQ = pY ^ 281474976710656 + base.I64_extend_i32_u(16414-kx)<<48 | lP
	lR = pZ
	goto bv
io:
	lP = int64(-9223372036854775807 - 1)
	goto ip
bw:
	kz = base.B2i32(B != v)
	goto bx
bz:
	bJ = 0
	goto o
bA:
	if r == v {
		goto iq
	}
	kA = base.B2i32(r < v)
ir:
	if kA != 0 {
		goto is
	}
	bJ = base.B2i32(B^v|(r^v) != 0)
	goto o
iq:
	kA = base.B2i32(uint64(B) < uint64(v))
	goto ir
is:
	bJ = -1
	goto o
bB:
	kB = base.B2i32(uint64(v) < uint64(B))
	goto bC
bD:
	bJ = -1
	goto o
bE:
	oq = 46
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(oq)
	eK = bE + 2
	goto bF
bG:
	kG = base.B2i32(B != C)
	goto bH
bJ:
	bK = 0
	goto p
bK:
	if r == C {
		goto it
	}
	kH = base.B2i32(r < C)
iu:
	if kH != 0 {
		goto iv
	}
	bK = base.B2i32(B^C|(r^C) != 0)
	goto p
it:
	kH = base.B2i32(uint64(B) < uint64(C))
	goto iu
iv:
	bK = -1
	goto p
bL:
	kI = base.B2i32(uint64(C) < uint64(B))
	goto bM
bN:
	bK = -1
	goto p
bO:
	kN = e + kM
	goto bP
bQ:
	eM = kN
	goto bR
bS:
	eO = bM
	goto bT
bU:
	base.MemoryFill(m, c+7872, int32(32), eO)
	goto bV
bW:
	kO = bM
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if os&32 == 0 {
		goto ix
	}
iy:
	eP = kO - 256
	if 255 < uint32(eP) {
		kO = eP
		goto iw
	}
	kP = eP
	goto bX
ix:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto iy
bY:
	m.StepsLeft = b - 1
	Fn23677(m, j5, ko, l0)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	goto bZ
b0:
	eR = bN
	goto b1
b2:
	base.MemoryFill(m, c+7872, int32(48), eR)
	goto b3
b4:
	kQ = bN
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oz&32 == 0 {
		goto iA
	}
iB:
	eS = kQ - 256
	if 255 < uint32(eS) {
		kQ = eS
		goto iz
	}
	kR = eS
	goto b5
iA:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto iB
b6:
	m.StepsLeft = b - 1
	Fn23677(m, c+448, bL, l0)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto b7
b8:
	eU = aU
	goto b9
ca:
	base.MemoryFill(m, c+7872, int32(48), eU)
	goto cb
cc:
	kS = aU
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 == 0 {
		goto iD
	}
iE:
	eV = kS - 256
	if 255 < uint32(eV) {
		kS = eV
		goto iC
	}
	kT = eV
	goto cd
iD:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto iE
ce:
	m.StepsLeft = b - 1
	Fn23677(m, eH, kK, l0)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto cf
cg:
	eX = bO
	goto ch
ci:
	base.MemoryFill(m, c+7872, int32(32), eX)
	goto cj
ck:
	kU = bO
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oN&32 == 0 {
		goto iG
	}
iH:
	eY = kU - 256
	if 255 < uint32(eY) {
		kU = eY
		goto iF
	}
	kV = eY
	goto cl
iG:
	m.StepsLeft = b - 1
	Fn23677(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	goto iH
cm:
	kW = d
	goto cn
aK:
	cC = ak
	goto aL
aM:
	am = d
	goto aN
aO:
	e1 = bQ
	goto aP
aQ:
	base.MemoryFill(m, c+496, int32(32), e1)
	goto aR
aS:
	kY = bQ
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 == 0 {
		goto iJ
	}
iK:
	e2 = kY - 256
	if 255 < uint32(e2) {
		kY = e2
		goto iI
	}
	kZ = e2
	goto aT
iJ:
	m.StepsLeft = b - 1
	Fn23677(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto iK
aU:
	m.StepsLeft = b - 1
	Fn23677(m, aX, aj, l0)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	goto aV
aW:
	e4 = bR
	goto aX
aY:
	base.MemoryFill(m, c+496, int32(48), e4)
	goto aZ
a0:
	k0 = bR
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oZ&32 == 0 {
		goto iM
	}
iN:
	e5 = k0 - 256
	if 255 < uint32(e5) {
		k0 = e5
		goto iL
	}
	k1 = e5
	goto a1
iM:
	m.StepsLeft = b - 1
	Fn23677(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto iN
a2:
	e7 = bS
	goto a3
a4:
	base.MemoryFill(m, c+496, int32(48), e7)
	goto a5
a6:
	k2 = bS
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o4&32 == 0 {
		goto iP
	}
iQ:
	e8 = k2 - 256
	if 255 < uint32(e8) {
		k2 = e8
		goto iO
	}
	k3 = e8
	goto a7
iP:
	m.StepsLeft = b - 1
	Fn23677(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto iQ
a8:
	m.StepsLeft = b - 1
	Fn23677(m, aA, bP, l0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto a9
ba:
	fa = bT
	goto bb
bc:
	base.MemoryFill(m, c+496, int32(32), fa)
	goto bd
be:
	k4 = bT
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pb&32 == 0 {
		goto iS
	}
aw:
	fb = k4 - 256
	if 255 < uint32(fb) {
		k4 = fb
		goto iR
	}
	k5 = fb
	goto bf
iS:
	m.StepsLeft = b - 1
	Fn23677(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto aw
	goto aw
}
func Fn5651(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, f, c, k, z, A, B, C, g, l, n, o, p, j, D, E int32
	var F, h, G, q, r, H, I, J, K, d, L, N, O, i, s, t int32
	var u, v, w, P, x, Q, e, R, S, T int32
	_, _ = L, R
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = C
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	n = l - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	if l != 111 {
		goto c
	}
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(j)+1)))
	if D != 114 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	h = j + 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = G - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5653(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+12))
	d = 0
	m.StepsLeft = a - 1
	L = Fn5654(m, l0, F, K, 2, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = O
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	t = s - 9
	u = 0
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == u) == u {
		goto m
	}
	if s == 111 {
		j = i
		goto i
	}
c:
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P+x*40)))
	if Q == 11 {
		goto d
	}
	e = 0
	m.StepsLeft = a - 1
	R = Fn5654(m, l0, x, -1, 17, e, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+212))
	*(*int32)(unsafe.Add(b, uint32(c)+212)) = T - 10
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if !(5000 <= k) {
		*(*int32)(unsafe.Add(b, uint32(c)+212)) = k + 10
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 8777039
	m.StepsLeft = a - 1
	Fn5569(m, l0, 26, 9031526, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	p = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
	g = p
	goto g
k:
	h = h + 1
	goto j
m:
	v = i + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = v
	i = v
	goto l
}
func Fn5653(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, d, h, i, j, k, e, v, w, x, y, f, z, l int32
	var n, A, B, C, D, c, E, F, G, g, o, p, q, r int32
	_ = E
	m.StepsLeft = a - 1
	Fn5660(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	if h != 97 {
		goto a
	}
	e = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if v != 110 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if w != 100 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+12))
	f = e + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	l = z - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5660(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	c = 0
	m.StepsLeft = a - 1
	E = Fn5654(m, l0, y, D, 1, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = G
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	p = o - 9
	q = 0
	if base.B2i32(23 < uint32(p))|base.B2i32(int32(1)<<(uint(p)%32)&8388627 == q) == q {
		goto i
	}
	if o == 97 {
		e = g
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	k = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	d = k
	goto c
g:
	f = f + 1
	goto f
i:
	r = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	g = r
	goto h
}
func Fn5660(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, G, H, c, k, l, n, o, d, p, q, I, J, r, K, h int32
	var L, s, i, N, t, u, v, w, x, y, z, j, e, O, A, B int32
	var P, Q, R, S, f, T, U, V, g, C, D, E int32
	_ = T
	m.StepsLeft = a - 1
	Fn5661(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = H
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto f
	}
	d = c
	p = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p & 255
	if q != 33 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if K != 61 {
		goto a
	}
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(b, uint32(L)+12))
	i = 0
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == i {
		goto i
	}
	t = s
	u = 2
	v = i
j:
	w = d + u
	x = t
	y = v
	z = 0
k:
	j = z
	e = w
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = O - 9
	B = 0
	if base.B2i32(23 < uint32(A))|base.B2i32(int32(1)<<(uint(A)%32)&8388627 == B) == B {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5661(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	f = 0
	m.StepsLeft = a - 1
	T = Fn5654(m, l0, x, S, 3, y, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = V
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	D = C - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		d = g
		p = C
		goto g
	}
	E = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	g = E
	goto m
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto e
i:
	w = h
	x = s
	y = i
	z = 1
	goto k
h:
	if q != 61 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	r = 1
	t = J
	u = r
	v = r
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	j = 1
	goto c
d:
	j = 0
	e = e + 1
	goto c
	goto d
}
func Fn5661(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, c, k, l, n, o, d, g, p, h, A, B, C, D int32
	var q, r, i, e, E, s, t, F, G, H, I, j, J, K, L, f int32
	var u, v, w int32
	_ = J
	m.StepsLeft = a - 1
	Fn5662(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	l = k - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto g
	}
	d = c
	g = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 60 {
	case 0, 2:
		goto i
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	o = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	c = o
	goto f
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	h = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	C = base.B2i32(p != 61)
	if p != 61 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		goto c
	}
	q = d + 2
	r = 0
j:
	i = r
	e = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = E - 9
	t = 0
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == t) == t {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5662(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	j = 0
	m.StepsLeft = a - 1
	J = Fn5654(m, l0, B, I, 4, base.B2i32(g == 60), C, j, j, j)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = u - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		d = f
		g = u
		goto h
	}
	w = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	f = w
	goto l
c:
	q = h
	r = 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	i = 1
	goto d
e:
	i = 0
	e = e + 1
	goto d
	goto e
}
func Fn5662(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, u, c, h, i, j, k, l, g, v, w, d, x, n, o int32
	var y, z, A, B, e, C, D, E, f, p, q, r int32
	_ = C
	m.StepsLeft = a - 1
	Fn5663(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = h - 9
	j = 0
	if base.B2i32(23 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&8388627 == j) == j {
		goto d
	}
	l = c
	g = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	c = k
	goto c
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	d = l + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = x - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5663(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	e = 0
	m.StepsLeft = a - 1
	C = Fn5654(m, l0, w, B, 5, base.B2i32(g == 43), e, e, e, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = E
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	q = p - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		l = f
		g = p
		goto e
	}
	r = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	f = r
	goto i
h:
	d = d + 1
	goto g
}
func Fn5663(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, d, i, j, k, l, c, h, y, z, A, B, n, o int32
	var p, C, D, e, E, q, r, F, G, H, I, f, J, K, L, g int32
	var s, t, u int32
	_ = J
	m.StepsLeft = a - 1
	Fn5664(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = i - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388627 == k) == k {
		goto e
	}
	c = d
	h = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch h - 100 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto h
	default:
	}
	if h != 42 {
		goto a
	}
	o = 0
	p = 1
i:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	e = p + c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = E - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5664(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
	f = 0
	m.StepsLeft = a - 1
	J = Fn5654(m, l0, D, I, 6, o, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = L
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = s - 9
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == 0) != 0 {
		c = g
		h = s
		goto f
	}
	u = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	goto l
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	l = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	d = l
	goto d
c:
	o = n
	p = 3
	goto i
h:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if B != 100 {
		goto a
	}
	n = 2
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y != 105 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if z != 118 {
		goto a
	}
	n = 1
	goto c
k:
	e = e + 1
	goto j
}
func Fn5664(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, e, h, o, p, q, r, i, s, f, t, u, v, w, N, O int32
	var P, j, x, y, z, A, Q, R, B, c, S, T, C, U, k, l int32
	var D, E, V, F, G, W, X, Y, d, Z, aa, ab, n, H, I, J int32
	var ac, K, ad, ae, g, af, ag int32
	_, _, _ = S, Z, af
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = L
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = h - 9
	if int32(1)<<(uint(o)%32)&8388627 != 0 {
		goto f
	}
	p = 0
g:
	if p != 0 {
		goto h
	}
	if h != 45 {
		w = 3
		goto i
	}
	r = e
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = t - 9
	if 23 < uint32(u) {
		goto l
	}
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		s = f
		goto k
	}
l:
	if t == 45 {
		r = f
		i = i ^ 1
		goto j
	}
	if i == 1 {
		goto m
	}
	v = 2
n:
	w = v
i:
	m.StepsLeft = a - 1
	Fn5665(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = P
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = x - 9
	z = 0
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == z) == z {
		goto p
	}
	if x == 124 {
		goto c
	}
	K = 0
q:
	if K|base.B2i32(h != 45) != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	g = 0
	m.StepsLeft = a - 1
	af = Fn5654(m, l0, ae, -1, 5, w, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	p = base.B2i32(uint32(o) <= 23)
	goto g
h:
	q = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	e = q
	goto e
m:
	v = 3
	goto n
a:
	m.StepsLeft = a
	return
p:
	A = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	j = A
	goto o
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	B = -1
	c = 0
	m.StepsLeft = a - 1
	S = Fn5654(m, l0, B, B, 9, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	k = base.B2i32(U == 0)
	l = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	F = V - 9
	if int32(1)<<(uint(F)%32)&8388627 != 0 {
		goto s
	}
	G = 0
t:
	if G == 0 {
		goto u
	}
	k = 0
	goto d
v:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	K = base.B2i32(ac != 0)
	goto q
w:
	if H == 124 {
		goto c
	}
	goto v
r:
	D = 1
	E = l + D
	*(*int32)(unsafe.Add(b, uint32(l0))) = E
	k = D
	l = E
	goto d
s:
	G = base.B2i32(uint32(F) <= 23)
	goto t
u:
	m.StepsLeft = a - 1
	Fn5665(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	d = 0
	m.StepsLeft = a - 1
	Z = Fn5654(m, l0, R, Y, 7, d, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = ab
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	I = H - 9
	if base.B2i32(23 < uint32(I))|base.B2i32(int32(1)<<(uint(I)%32)&8388627 == 0) != 0 {
		goto w
	}
	J = n + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	n = J
	goto x
}
func Fn5665(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, bo, bp, I, bq, br, dq, bs, dr, v, ds, bt float64
	var dt, c, du, g, w, bu, bv, bw, av, bx, dv, x, by, bz, bA, dw int32
	var r, bB, aw, dx, e, bC, bD, bE, bF, bG, dy, ax, n, ay, bH, bI int32
	var bJ, bK, dz, az, h, dA, aA, d, dB, J, dC, dD, dE, dF, bL, aB int32
	var bM, bN, bO, dG, i, bP, y, bQ, dH, bR, z, dI, dJ, dK, bS, bT int32
	var bU, bV, dL, K, aC, j, aD, bW, aE, aF, bX, dM, bY, L, bZ, aG int32
	var aH, b0, dN, b1, N, b2, aI, aJ, b3, dO, b4, O, b5, aK, aL, b6 int32
	var dP, b7, P, Q, b8, dQ, dR, R, S, dS, dT, aM, b9, T, dU, ca int32
	var cb, cc, A, dV, dW, dX, aN, dY, cd, U, dZ, d0, V, d1, ce, cf int32
	var d2, d3, aO, d4, d5, W, X, cg, ch, ci, d6, d7, B, k, o, Y int32
	var Z, d8, cj, ck, aa, d9, cl, ea, cm, eb, ec, ed, ee, ef, eg, cn int32
	var eh, ab, ei, co, ac, ej, ek, ad, cp, cq, cr, aP, cs, s, aQ, aR int32
	var C, aS, ct, aT, cu, ae, D, E, af, cv, cw, cx, cy, cz, aU, aV int32
	var aW, cA, ag, cB, cC, aX, el, aY, em, en, eo, aZ, ep, eq, er, es int32
	var et, eu, ah, ev, a0, ew, cD, ex, ey, cE, p, f, ai, ez, a1, cF int32
	var t, eA, cG, eB, eC, eD, eE, eF, cH, eG, cI, a2, a3, cJ, eH, cK int32
	var aj, eI, a4, ak, eJ, cL, a5, cM, eK, eL, cN, cO, eM, eN, F, eO int32
	var eP, cP, cQ, cR, eQ, eR, eS, eT, eU, al, eV, eW, eX, cS, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, cT, cU, cV, fa, fb, fc int32
	var fd, fe, ff, cW, fg, a6, a7, cX, cY, fh, cZ, q, am, c0, a8, c1 int32
	var fi, a9, c2, c3, an, ao, c4, ba, c5, bb, c6, c7, G, ap, fj, fk int32
	var fl, l, fm, aq, fn, fo, fp, H, c8, fq, fr, bc, fs, ft, fu, fv int32
	var fw, bd, be, fx, bf, bg, fy, fz, fA, fB, fC, fD, fE, bh, fF, c9 int32
	var da, db, dc, fG, fH, fI, bi, fJ, dd, de, fK, fL, ar, bj, df, dg int32
	var dh, fM, fN, as, bk, di, dj, dk, fO, bl, dl, fP, at, fQ, dm, dn int32
	var fR, fS, bm, fT, fU, fV, fW, bn, fX, do, dp int32
	var u int64
	_, _, _, _ = dV, d4, eO, fT
	au = float64(0)
	dt = m.G0
	c = dt - 160
	m.G0 = c
	du = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = du
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	bu = w - 9
	if uint32(bu) <= 31 {
		goto R
	}
S:
	if uint32((w-48)&255) < 10 {
		B = g
		goto d
	}
	bw = g + 1
	av = w - 34
	if 30 < uint32(av) {
		goto v
	}
	bx = int32(1) << (uint(av) % 32)
	if bx&1073750272 != 0 {
		ca = w
		goto T
	}
	if bx&33 != 0 {
		B = g
		goto d
	}
	if av != 12 {
		goto v
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if uint32((dv-48)&255) < 10 {
		B = g
		goto d
	}
	T = g
h:
	dU = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	ca = dU
T:
	cb = -1
	if ca&255 == 47 {
		goto U
	}
	cc = 9
V:
	A = 0
	m.StepsLeft = a - 1
	dV = Fn5654(m, l0, cb, cb, cc, A, A, A, A, A)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(l0)))
	aN = dX
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	switch dY - 9 {
	case 0, 1, 4, 23:
		goto X
	default:
	case 38:
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn5666(m, l0)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
i:
	fW = *(*int32)(unsafe.Add(b, uint32(l0)))
	bn = fW
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	do = fX - 9
	if base.B2i32(23 < uint32(do))|base.B2i32(int32(1)<<(uint(do)%32)&8388627 == 0) == 0 {
		dp = bn + 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = dp
		bn = dp
		goto Y
	}
j:
	m.G0 = c + 160
	m.StepsLeft = a
	return
d:
	k = B
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	Y = o - 9
	if 31 < uint32(Y) {
		goto y
	}
	if int32(1)<<(uint(Y)%32)&8388627 == 0 {
		goto aa
	}
	ck = k + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = ck
	k = ck
	goto Z
ab:
	b9 = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9
	g = b9
	goto Q
R:
	bv = int32(1) << (uint(bu) % 32)
	if bv&8388627 != 0 {
		goto ab
	}
	if bv&-2013265920 != 0 {
		B = g
		goto d
	}
	goto S
v:
	x = bw
	by = w
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = by&255 - 9
	bA = 0
	if base.B2i32(23 < uint32(bz))|base.B2i32(int32(1)<<(uint(bz)%32)&8388627 == bA) == bA {
		goto ad
	}
	r = x - 1
	bB = 50000
	aw = 0
	dx = m.G0
	e = dx - 16
	m.G0 = e
	bC = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if bC < aw {
		goto ae
	}
	bE = bC & 255
	if aw == bE {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bF = bE
af:
	bG = 0
	m.StepsLeft = a - 1
	dy = Fn6117(m, bF, bG)
	b = m.M
	a = m.StepsLeft
	if dy == 0 {
		h = r
		goto c
	}
	ax = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(bB) < uint32(ax) {
		goto z
	}
	n = r + ax
	ay = bB - ax
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if 0 <= bH {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bJ = Fn5091(m, n, e+12)
	b = m.M
	a = m.StepsLeft
	if bJ < 0 {
		h = n
		goto c
	}
	bK = bJ
ai:
	m.StepsLeft = a - 1
	dz = Fn6116(m, bK, bG)
	b = m.M
	a = m.StepsLeft
	if dz == 0 {
		h = n
		goto c
	}
	az = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(ay) < uint32(az) {
		goto z
	}
	n = n + az
	ay = ay - az
	goto ag
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	x = x + 1
	by = dw
	goto ac
aj:
	bL = 8913241
	if base.B2i32(d == 0)|0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aB = Fn23713(m, bL)
	b = m.M
	a = m.StepsLeft
	if aB <= 0 {
		goto ak
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bM == 0 {
		goto k
	}
	bN = 0
	if bN < aB {
		goto al
	}
	bO = bN
am:
	dG = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	i = d
	bP = bM
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP&255 != dG {
		goto A
	}
	if i == bL {
		goto ao
	}
	y = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(i+y))))
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[5]))))
	if bQ != dH {
		goto A
	}
	if y == bO-1 {
		goto aq
	}
	if bQ != 0 {
		y = y + 1
		goto ap
	}
	z = i
e:
	if z != 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bS = Fn23713(m, d)
	b = m.M
	a = m.StepsLeft
	bT = 0
	if bT < bS {
		goto at
	}
	bU = bT
au:
	bV = bU
av:
	dL = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = bV
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(K+dL))))
	switch j - 32 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto C
	case 15:
		R = j
		S = aC
		goto l
	default:
	}
	if j != 0 {
		goto C
	}
	R = j
	S = aC
l:
	dS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dS].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R&255 == 0 {
		T = aM
		goto h
	}
	if S != 0 {
		B = aM
		goto d
	}
	T = aM
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c+128)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto j
ax:
	if h == 0 {
		goto ay
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == aA {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5073(m, aA, h-aA)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if d != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if J == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(b, uint32(J)+132))
	dD = *(*int32)(unsafe.Add(b, uint32(J)+128))
	m.StepsLeft = a - 1
	Fn5532(m, dC, 0, dD, 12, J+136)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
c:
	m.G0 = e + 16
	goto ax
ae:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	bD = Fn5091(m, r, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bD {
		bF = bD
		goto af
	}
	h = r
	goto c
z:
	h = 0
	goto c
ah:
	bI = bH & 255
	if aw == bI {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	bK = bI
	goto ai
ay:
	*(*int32)(unsafe.Add(b, uint32(c)+144)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c+144)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
k:
	z = 0
	goto e
ak:
	z = d
	goto e
al:
	bO = aB
	goto am
A:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if bR != 0 {
		i = i + 1
		bP = bR
		goto an
	}
	goto k
ao:
	z = i
	goto e
aq:
	z = i
	goto e
ar:
	dI = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dI].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dK
	goto h
as:
	bV = 0
	goto av
at:
	bU = bS
	goto au
B:
	K = K + 1
	goto aw
C:
	if base.B2i32(j == 13)|base.B2i32(uint32((j-9)&255) < 2) != 0 {
		goto B
	}
	if j != 40 {
		R = j
		S = aC
		goto l
	}
	if d != 0 {
		goto az
	}
	b8 = 0
aA:
	dQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(dQ+K))))
	R = dR
	S = base.B2i32(b8 == 0)
	goto l
az:
	aD = 1
	bW = 8711767
	if d == bW {
		goto aB
	}
	if d == 0 {
		goto aC
	}
	aE = d
	aF = bW
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if bX != dM {
		goto aE
	}
	bY = 1
	if bX != 0 {
		aE = aE + bY
		aF = aF + bY
		goto aD
	}
	L = 1
m:
	if L != 0 {
		Q = aD
		goto n
	}
	bZ = 8421766
	if d == bZ {
		goto aF
	}
	if d == 0 {
		goto aG
	}
	aG = d
	aH = bZ
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	dN = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if b0 != dN {
		goto aI
	}
	b1 = 1
	if b0 != 0 {
		aG = aG + b1
		aH = aH + b1
		goto aH
	}
	N = 1
o:
	if N != 0 {
		Q = aD
		goto n
	}
	b2 = 8443081
	if d == b2 {
		goto aJ
	}
	if d == 0 {
		goto aK
	}
	aI = d
	aJ = b2
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if b3 != dO {
		goto aM
	}
	b4 = 1
	if b3 != 0 {
		aI = aI + b4
		aJ = aJ + b4
		goto aL
	}
	O = 1
p:
	if O != 0 {
		Q = aD
		goto n
	}
	b5 = 8575756
	if d == b5 {
		goto aN
	}
	if d == 0 {
		goto aO
	}
	aK = d
	aL = b5
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if b6 != dP {
		goto aQ
	}
	b7 = 1
	if b6 != 0 {
		aK = aK + b7
		aL = aL + b7
		goto aP
	}
	P = 1
q:
	Q = base.B2i32(P != 0)
n:
	b8 = Q
	goto aA
aB:
	L = 1
	goto m
aC:
	L = 0
	goto m
aE:
	L = 0
	goto m
aF:
	N = 1
	goto o
aG:
	N = 0
	goto o
aI:
	N = 0
	goto o
aJ:
	O = 1
	goto p
aK:
	O = 0
	goto p
aM:
	O = 0
	goto p
aN:
	P = 1
	goto q
aO:
	P = 0
	goto q
aQ:
	P = 0
	goto q
U:
	cc = 8
	goto V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if dZ != 47 {
		goto i
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	if d0 != 47 {
		goto aR
	}
	V = U + 2
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = V
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	ce = d1 - 9
	cf = 0
	if base.B2i32(23 < uint32(ce))|base.B2i32(int32(1)<<(uint(ce)%32)&8388627 == cf) == cf {
		goto aT
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	d3 = *(*int32)(unsafe.Add(b, uint32(d2)+12))
	aO = 0
	m.StepsLeft = a - 1
	d4 = Fn5654(m, l0, d3, -1, 10, 6, 1, aO, aO, aO)
	b = m.M
	a = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5666(m, l0)
	b = m.M
	a = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
D:
	d7 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d7 == 0 {
		goto w
	}
	goto i
X:
	cd = aN + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cd
	aN = cd
	goto W
aR:
	W = U + 1
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = W
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	switch X {
	case 0:
		goto D
	default:
	case 9, 10, 13, 32:
		goto aV
	}
	cg = base.I32_extend8_s(X)
	if base.B2i32(cg < 0)|base.B2i32(uint32((cg|32-97)&255) < 26) != 0 {
		goto r
	}
	ch = X - 42
	if int32(1)<<(uint(ch)%32)&4194321 != 0 {
		goto aW
	}
	ci = 0
aX:
	if ci != 0 {
		goto r
	}
	if X != 95 {
		goto D
	}
	goto r
aT:
	V = V + 1
	goto aS
aV:
	W = W + 1
	goto aU
aW:
	ci = base.B2i32(uint32(ch) <= 22)
	goto aX
s:
	fK = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fK != 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(b, uint32(l0)))
	ar = fL
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	df = bj - 9
	dg = 0
	if base.B2i32(23 < uint32(df))|base.B2i32(int32(1)<<(uint(df)%32)&8388627 == dg) == dg {
		goto aZ
	}
	if bj == 91 {
		goto E
	}
	bl = ar
	dl = bj
a0:
	if dl != 47 {
		goto i
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+1)))
	if fP != 47 {
		goto x
	}
	at = bl + 2
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = at
	fQ = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	dm = fQ - 9
	dn = 0
	if base.B2i32(23 < uint32(dm))|base.B2i32(int32(1)<<(uint(dm)%32)&8388627 == dn) == dn {
		goto a2
	}
	fR = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fS = *(*int32)(unsafe.Add(b, uint32(fR)+12))
	bm = 0
	m.StepsLeft = a - 1
	fT = Fn5654(m, l0, fS, -1, 10, 6, 1, bm, bm, bm)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto x
b:
	fI = *(*int32)(unsafe.Add(b, uint32(l0)))
	bi = fI
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fJ = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	dd = fJ - 9
	if base.B2i32(23 < uint32(dd))|base.B2i32(int32(1)<<(uint(dd)%32)&8388627 == 0) != 0 {
		goto s
	}
	de = bi + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = de
	bi = de
	goto a3
F:
	fx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bf = -1
	*(*int32)(unsafe.Add(b, uint32(fx)+12)) = bf
	bg = 0
	m.StepsLeft = a - 1
	fy = Fn5654(m, l0, bf, bf, 12, bg, bg, bg, be, bd)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy == -1 {
		goto a4
	}
a5:
	fE = *(*int32)(unsafe.Add(b, uint32(l0)))
	bh = fE
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	c9 = fF - 9
	da = 0
	if base.B2i32(23 < uint32(c9))|base.B2i32(int32(1)<<(uint(c9)%32)&8388627 == da) == da {
		goto a7
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if dc == 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(dc)+196)))
	if fG&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 8704662
	m.StepsLeft = a - 1
	Fn5569(m, l0, 24, 9031526, c+96)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8648959
	m.StepsLeft = a - 1
	Fn5569(m, l0, 1, 9031526, c+16)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
g:
	if (am|32)&255 == 101 {
		goto a8
	}
	bt = v
a9:
	c7 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c7 == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(b, uint32(c7)+200))
	if G == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(b, uint32(G)+4))
	if ap == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = fj
	*(*int32)(unsafe.Add(b, uint32(ap)+24)) = 0
	fk = *(*int32)(unsafe.Add(b, uint32(G)+16))
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = fk - 1
	H = ap
ba:
	*(*float64)(unsafe.Add(b, uint32(H)+16)) = bt
	c8 = 3
	*(*int32)(unsafe.Add(b, uint32(H))) = c8
	fq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	fr = *(*int32)(unsafe.Add(b, uint32(fq)+12))
	bc = 0
	m.StepsLeft = a - 1
	fs = Fn5654(m, l0, fr, -1, 11, c8, bc, bc, H, bc)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs != -1 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5574(m, fu, H)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
H:
	cV = 0
	m.StepsLeft = a - 1
	fa = Fn5654(m, l0, cU, -1, 13, cT, cV, cV, f, p)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == -1 {
		goto bb
	}
bc:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)))
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	a6 = base.B2i32(fg == 0)
	a7 = cW
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == 0 {
		goto bd
	}
	fh = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	cZ = fh - 9
	if base.B2i32(23 < uint32(cZ))|base.B2i32(int32(1)<<(uint(cZ)%32)&8388627 == 0) != 0 {
		goto b
	}
	a6 = 0
	goto I
be:
	*(*int32)(unsafe.Add(b, uint32(c)+112)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c+112)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto s
y:
	ac = o - 48
	if 10 <= uint32(ac&255) {
		goto bf
	}
bg:
	ek = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ek != 0 {
		goto b
	}
	if base.B2i32(o != 46)&base.B2i32(uint32(o) < 48) != 0 {
		goto bh
	}
	if uint32(ac&255) <= 9 {
		goto bi
	}
	s = k
	aQ = o
	I = au
bj:
	if aQ&255 != 46 {
		goto bk
	}
	aR = s + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+1)))
	if 48 <= uint32(C) {
		goto bl
	}
	if 10 <= uint32(ac&255) {
		goto G
	}
	ae = aR
	D = C
	E = 0
J:
	if 9 < uint32((D-48)&255) {
		goto bm
	}
	af = ae + 1
	cv = D
	cw = E
	bq = au
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = af
	cx = 255
	cy = 48
	br = base.F64_add(base.F64_mul(bq, float64(10)), base.F64_convert_i32_u(cv&cx-cy))
	cz = 1
	aU = af + cz
	aV = cw + cz
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cA = aW - cy
	if 9 < uint32(cA&cx) {
		goto bo
	}
	if uint32(aV) < uint32(E+20) {
		af = aU
		cv = aW
		cw = aV
		bq = br
		goto bn
	}
bo:
	m.StepsLeft = a - 1
	dq = Fn23636(m, float64(10), base.F64_convert_i32_u(aV))
	b = m.M
	a = m.StepsLeft
	bs = base.F64_add(I, base.F64_div(br, dq))
	if 9 < uint32(cA&255) {
		goto bp
	}
	ag = aU
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cC = ag + 1
	if uint32((cB-48)&255) < 10 {
		ag = cC
		goto bq
	}
	q = cC - 1
	am = cB
	v = bs
	goto g
br:
	m.StepsLeft = a - 1
	Fn5651(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eg != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(l0)))
	eh = int32(*(*uint8)(unsafe.Add(b, uint32(cn))))
	if eh != 41 {
		goto be
	}
	ab = cn + 1
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ab
	ei = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	co = ei - 9
	if base.B2i32(23 < uint32(co))|base.B2i32(int32(1)<<(uint(co)%32)&8388627 == 0) != 0 {
		goto b
	}
	ab = ab + 1
	goto bs
bt:
	*(*int32)(unsafe.Add(b, uint32(l0))) = k + 1
	m.StepsLeft = a - 1
	aa = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if aa != 0 {
		goto bu
	}
bv:
	ec = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[ec].(func(*base.Module, int32))(m, aa)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 8728724
	m.StepsLeft = a - 1
	Fn5569(m, l0, 4, 9031526, c+80)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
aa:
	if Y == 27 {
		goto bt
	}
	if Y != 31 {
		goto y
	}
	Z = k + 1
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = Z
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cj = d8 - 9
	if base.B2i32(23 < uint32(cj))|base.B2i32(int32(1)<<(uint(cj)%32)&8388627 == 0) != 0 {
		goto br
	}
	Z = Z + 1
	goto bw
bu:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if ea != 58 {
		goto bx
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = cl + 1
	m.StepsLeft = a - 1
	cm = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if cm != 0 {
		bd = aa
		be = cm
		goto F
	}
	goto bv
bx:
	bd = 0
	be = aa
	goto F
bh:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8648959
	m.StepsLeft = a - 1
	Fn5569(m, l0, 1, 9031526, c)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto b
bm:
	m.StepsLeft = a - 1
	dr = Fn23636(m, float64(10), base.F64_convert_i32_u(E))
	b = m.M
	a = m.StepsLeft
	q = ae
	am = D
	v = base.F64_add(I, base.F64_div(float64(0), dr))
	goto g
K:
	m.StepsLeft = a - 1
	ah = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if ah == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if ew != 58 {
		goto by
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a0 + 1
	m.StepsLeft = a - 1
	cD = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if cD == 0 {
		goto L
	}
	ey = *(*int32)(unsafe.Add(b, uint32(l0)))
	cE = ey
	p = ah
	f = cD
bz:
	ai = cE
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	a1 = ez - 9
	if 31 < uint32(a1) {
		goto M
	}
	if int32(1)<<(uint(a1)%32)&8388627 != 0 {
		goto bB
	}
	if a1 != 31 {
		goto M
	}
	t = ai + 1
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	cG = eA - 9
	if base.B2i32(23 < uint32(cG))|base.B2i32(int32(1)<<(uint(cG)%32)&8388627 == 0) != 0 {
		goto bD
	}
	t = t + 1
	goto bC
bE:
	m.StepsLeft = a - 1
	aX = Fn5667(m, l0)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aY = Fn5600(m, l0, aX)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if aY == 0 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eo = *(*int32)(unsafe.Add(b, uint32(en)+12))
	aZ = 0
	m.StepsLeft = a - 1
	ep = Fn5654(m, l0, eo, -1, 11, 4, aZ, aZ, aY, aZ)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != -1 {
		goto N
	}
	er = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5574(m, er, aY)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
N:
	et = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[et].(func(*base.Module, int32))(m, aX)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
bf:
	switch o - 34 {
	case 0, 5:
		goto bE
	default:
		goto K
	case 12:
	}
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(k+1))))
	if 9 < uint32((ej-48)&255) {
		goto K
	}
	goto bg
bi:
	ad = k + 1
	cp = o
	bo = au
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ad
	cq = 255
	cr = 48
	bp = base.F64_add(base.F64_mul(bo, float64(10)), base.F64_convert_i32_u(cp&cq-cr))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	cs = ad + 1
	if uint32((aP-cr)&cq) < 10 {
		ad = cs
		cp = aP
		bo = bp
		goto bG
	}
	s = cs - 1
	aQ = aP
	I = bp
	goto bj
bk:
	q = s
	am = aQ
	v = I
	goto g
bH:
	if C != 48 {
		goto bI
	}
	aS = 2
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = s + aS
	*(*int32)(unsafe.Add(b, uint32(l0))) = ct
	aT = aS + 1
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct))))
	if cu == 48 {
		aS = aT
		goto bJ
	}
	ae = s + aT - 1
	D = cu
	E = aT - 2
	goto J
bl:
	if base.B2i32(uint32(ac&255) < 10)|base.B2i32(uint32(C) < 58) != 0 {
		goto bH
	}
	goto G
bI:
	ae = aR
	D = C
	E = 0
	goto J
bp:
	q = aU - 1
	am = aW
	v = bs
	goto g
bF:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto N
L:
	e5 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e5].(func(*base.Module, int32))(m, ah)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c+32)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto b
by:
	cE = a0
	p = 0
	f = ah
	goto bz
bD:
	cH = 1
	if p != 0 {
		a4 = t
		ak = cH
		goto O
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if eG != 99 {
		a4 = t
		ak = cH
		goto O
	}
	cI = 8435706
	if f == cI {
		goto bK
	}
	if f == 0 {
		goto bL
	}
	a2 = f
	a3 = cI
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	if cJ != eH {
		goto bN
	}
	cK = 1
	if cJ != 0 {
		a2 = a2 + cK
		a3 = a3 + cK
		goto bM
	}
	aj = 1
u:
	eI = *(*int32)(unsafe.Add(b, uint32(l0)))
	a4 = eI
	ak = base.B2i32(aj == 0)
O:
	eJ = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cL = -1
	*(*int32)(unsafe.Add(b, uint32(eJ)+12)) = cL
	a5 = 0
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if base.B2i32(cM == a5)|base.B2i32(cM == 41) != 0 {
		cT = a5
		cU = cL
		goto H
	}
	m.StepsLeft = a - 1
	Fn5651(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if eL == 0 {
		goto bO
	}
bP:
	e1 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e1].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[e3].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
bQ:
	eB = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eB].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eD].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c+48)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
M:
	goto bQ
bB:
	cF = ai + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cF
	ai = cF
	goto bA
bK:
	aj = 1
	goto u
bL:
	aj = 0
	goto u
bN:
	aj = 0
	goto u
bO:
	cN = -1
	cO = a5
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eN = *(*int32)(unsafe.Add(b, uint32(eM)+12))
	F = 0
	m.StepsLeft = a - 1
	eO = Fn5654(m, l0, cN, eN, 14, F, F, F, F, F)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cP = cO + 1
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if cR != 44 {
		goto bS
	}
	al = cQ + 1
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = al
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	switch eV {
	case 0:
		goto P
	default:
	case 9, 10, 13, 32:
		goto bU
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eY = *(*int32)(unsafe.Add(b, uint32(cS)+12))
	*(*int32)(unsafe.Add(b, uint32(cS)+12)) = -1
	m.StepsLeft = a - 1
	Fn5651(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e0 == 0 {
		cN = eY
		cO = cP
		goto bR
	}
	goto bP
P:
	eW = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	eX = *(*int32)(unsafe.Add(b, uint32(eW)+12))
	cT = cP
	cU = eX
	goto H
bS:
	if cR == 41 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eQ].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[eS].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, c - -64)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
bU:
	al = al + 1
	goto bT
bb:
	fc = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fc].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fe].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto bc
bd:
	cX = 1
	cY = a7 + cX
	*(*int32)(unsafe.Add(b, uint32(l0))) = cY
	a6 = cX
	a7 = cY
	goto I
a8:
	c0 = q + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = c0
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(q)+1)))
	switch a8 - 43 {
	case 0, 2:
		goto bV
	default:
		a9 = a8
		c2 = c0
	}
bW:
	c3 = 0
	if uint32((a9-48)&255) <= 9 {
		goto bX
	}
	bb = c3
bY:
	if a8 == 45 {
		goto bZ
	}
	c6 = bb
b0:
	m.StepsLeft = a - 1
	ds = Fn23636(m, float64(10), base.F64_convert_i32_s(c6))
	b = m.M
	a = m.StepsLeft
	bt = base.F64_mul(v, ds)
	goto a9
bV:
	c1 = q + 2
	*(*int32)(unsafe.Add(b, uint32(l0))) = c1
	fi = int32(*(*uint8)(unsafe.Add(b, uint32(q)+2)))
	a9 = fi
	c2 = c1
	goto bW
bX:
	an = c3
	ao = c2 + 1
	c4 = a9
b1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = ao
	if an < 1000000 {
		goto b2
	}
	ba = an
b3:
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if uint32((c5-48)&255) < 10 {
		an = ba
		ao = ao + 1
		c4 = c5
		goto b1
	}
	bb = ba
	goto bY
b2:
	ba = an*10 + c4&255 - 48
	goto b3
bZ:
	c6 = 0 - bb
	goto b0
t:
	fl = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	l = m.T0[fl].(func(*base.Module, int32) int32)(m, 48)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if l != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aq != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	goto b
b4:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(l)+40)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(l))) = u
	H = l
	goto ba
b5:
	fn = *(*int32)(unsafe.Add(b, uint32(aq)+132))
	fo = *(*int32)(unsafe.Add(b, uint32(aq)+128))
	m.StepsLeft = a - 1
	Fn5532(m, fn, 0, fo, 12, aq+136)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b6
a4:
	fA = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fA].(func(*base.Module, int32))(m, bd)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[fC].(func(*base.Module, int32))(m, be)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto a5
a7:
	db = bh + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = db
	bh = db
	goto a6
aZ:
	dh = ar + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dh
	ar = dh
	goto aY
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5668(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(l0)))
	as = fN
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	di = bk - 9
	dj = 0
	if base.B2i32(23 < uint32(di))|base.B2i32(int32(1)<<(uint(di)%32)&8388627 == dj) == dj {
		goto b8
	}
	if bk == 91 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if fO != 0 {
		goto j
	}
	bl = as
	dl = bk
	goto a0
b8:
	dk = as + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = dk
	as = dk
	goto b7
a2:
	at = at + 1
	goto a1
}
func Fn5666(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, d, y, n, e, z, o, p, A, B, k, C, D int32
	var E, F, G, f, H, g, I, h, J, q, i, K, r, s, L, N int32
	var l, O, P, Q, R, j, S, t, u int32
	_, _ = C, O
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = v + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	switch w - 9 {
	case 0, 1, 4, 23:
		goto e
	default:
	case 38:
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn5669(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = G
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch H - 9 {
	case 0, 1, 4, 23:
		goto h
	default:
	case 38:
		goto i
	}
c:
	m.StepsLeft = a
	return
f:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if x != 47 {
		goto j
	}
	e = c + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(b, uint32(A)+12))
	k = 0
	m.StepsLeft = a - 1
	C = Fn5654(m, l0, B, -1, 10, 6, 1, k, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto d
j:
	d = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = y - 9
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == 0) != 0 {
		goto b
	}
	d = d + 1
	goto m
l:
	e = e + 1
	goto k
a:
	m.StepsLeft = a
	return
h:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	f = u
	goto g
i:
	g = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if I != 47 {
		goto o
	}
	i = g + 2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = K - 9
	s = 0
	if base.B2i32(23 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&8388627 == s) == s {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	l = 0
	m.StepsLeft = a - 1
	O = Fn5654(m, l0, N, -1, 10, 6, 1, l, l, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
r:
	m.StepsLeft = a - 1
	Fn5669(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = R
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch S - 9 {
	case 0, 1, 4, 23:
		goto t
	default:
		goto c
	case 38:
		g = j
		goto n
	}
o:
	h = g + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = J - 9
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == 0) != 0 {
		goto r
	}
	h = h + 1
	goto u
q:
	i = i + 1
	goto p
t:
	t = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	j = t
	goto s
}
func Fn5668(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, i, y, e, j, k, l, n, f, z, o, p, A, B int32
	var C, D, E, F, q, c, G, H, r, I, J, s, g, h, t, u int32
	var K, v int32
	_ = G
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	e = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = j - 9
	l = 0
	if base.B2i32(23 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&8388627 == l) == l {
		goto f
	}
	if j != 91 {
		goto c
	}
	f = e + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	o = z - 9
	p = 0
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == p) == p {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = -1
	m.StepsLeft = a - 1
	Fn5651(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if D != 93 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if l1 != 0 {
		goto i
	}
	q = 15
j:
	c = 0
	m.StepsLeft = a - 1
	G = Fn5654(m, l0, y, F, q, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if I == 0 {
		goto k
	}
	s = 0
l:
	g = r
	h = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = K - 9
	if base.B2i32(23 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&8388627 == 0) != 0 {
		goto b
	}
	h = 0
	goto d
f:
	n = e + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	e = n
	goto e
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
k:
	s = 1
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8672445
	m.StepsLeft = a - 1
	Fn5569(m, l0, 6, 9031526, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	f = f + 1
	goto g
a:
	m.StepsLeft = a
	return
i:
	q = 16
	goto j
m:
	t = 1
	u = g + t
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	g = u
	h = t
	goto d
}
func Fn5669(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, cr, g, cs, r, ct, cu, z, cv, aQ, A, cw, aR, aS, cx, cy int32
	var aT, X, cz, cA, c, cB, i, cC, aU, Y, Z, aV, cD, aW, B, aX int32
	var aa, ab, aY, cE, aZ, C, a0, ac, ad, a1, cF, a2, D, a3, ae, af int32
	var a4, cG, a5, E, a6, ag, ah, a7, cH, a8, v, a9, ai, aj, ba, cI int32
	var bb, F, bc, bd, ak, al, be, cJ, bf, w, bg, am, an, bh, cK, bi int32
	var G, bj, bk, ao, ap, bl, cL, bm, H, bn, aq, ar, bo, cM, bp, I int32
	var bq, as, at, br, cN, bs, J, bt, au, av, bu, cO, bv, K, bw, aw int32
	var bx, ax, ay, by, cP, bz, L, az, h, cQ, s, cR, cS, cT, cU, bA int32
	var bB, cV, bC, e, f, cW, cX, cY, cZ, x, aA, bD, bE, bF, bG, bH int32
	var c0, bI, c1, bJ, d, y, o, aB, aC, bK, aD, aE, bL, c2, bM, N int32
	var bN, aF, aG, bO, c3, bP, O, bQ, aH, aI, bR, c4, bS, P, bT, aJ int32
	var aK, bU, c5, bV, Q, bW, aL, R, c6, S, bX, bY, bZ, b0, b1, c7 int32
	var c8, b2, c9, da, db, dc, T, b3, b4, b5, b6, b7, U, b8, aM, b9 int32
	var ca, cb, dd, de, df, cc, dg, cd, ce, dh, di, t, u, j, dj, V int32
	var dk, dl, cf, W, cg, ch, dm, ci, dn, do, dp, aN, cj, dq, dr, aO int32
	var ds, dt, du, ck, dv, dw, dx, dy, dz, dA, k, l, p, q, cl, dB int32
	var dC, aP, cm, cn, co, cp, dD, dE, dF, dG, dH, cq, dI, dJ, dK, dL int32
	var dM, dN int32
	_ = cz
	n = 0
	cr = m.G0
	g = cr - 80
	m.G0 = g
	cs = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = cs + 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	switch ct - 9 {
	case 0, 1, 4, 23:
		goto E
	default:
	case 33:
		bC = n
		goto w
	case 37:
		goto F
	}
	m.StepsLeft = a - 1
	c = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(b, uint32(l0)))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if cV != 64 {
		e = bA
		f = 4
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = bB + 1
	e = bA
	f = 3
b:
	cW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if cW != 0 {
		goto H
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = cZ
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	bD = aA - 9
	bE = 0
	if base.B2i32(23 < uint32(bD))|base.B2i32(int32(1)<<(uint(bD)%32)&8388627 == bE) == bE {
		goto J
	}
	if e|base.B2i32(aA != 42) == 0 {
		goto K
	}
	if e == 0 {
		goto L
	}
	bJ = x
	d = e
	y = aA
M:
	o = bJ + 1
	aB = y
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = aB - 9
	if 31 < uint32(aC) {
		goto x
	}
	if int32(1)<<(uint(aC)%32)&8388627 != 0 {
		goto O
	}
	if aC != 31 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	bK = 8443081
	if d == bK {
		goto P
	}
	if d == 0 {
		goto Q
	}
	aD = d
	aE = bK
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bL != c2 {
		goto S
	}
	bM = 1
	if bL != 0 {
		aD = aD + bM
		aE = aE + bM
		goto R
	}
	N = 1
f:
	if N != 0 {
		goto T
	}
	bN = 8711767
	if d == bN {
		goto U
	}
	if d == 0 {
		goto V
	}
	aF = d
	aG = bN
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bO != c3 {
		goto X
	}
	bP = 1
	if bO != 0 {
		aF = aF + bP
		aG = aG + bP
		goto W
	}
	O = 1
g:
	if O != 0 {
		aL = 0
		R = n
		goto y
	}
	bQ = 8575756
	if d == bQ {
		goto Y
	}
	if d == 0 {
		goto Z
	}
	aH = d
	aI = bQ
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bR != c4 {
		goto ab
	}
	bS = 1
	if bR != 0 {
		aH = aH + bS
		aI = aI + bS
		goto aa
	}
	P = 1
h:
	if P != 0 {
		goto ac
	}
	bT = 8421766
	if d == bT {
		goto ad
	}
	if d == 0 {
		goto ae
	}
	aJ = d
	aK = bT
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bU != c5 {
		goto ag
	}
	bV = 1
	if bU != 0 {
		aJ = aJ + bV
		aK = aK + bV
		goto af
	}
	Q = 1
i:
	if Q == 0 {
		goto ah
	}
	bW = 3
ai:
	aL = 0
	R = bW
y:
	c6 = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = c6
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bY = bX - 9
	bZ = 0
	if base.B2i32(23 < uint32(bY))|base.B2i32(int32(1)<<(uint(bY)%32)&8388627 == bZ) == bZ {
		goto ak
	}
	b1 = 1
	if aL != 0 {
		goto al
	}
	b7 = S
	U = d
	b8 = bX
	aM = b1
am:
	if b8 != 41 {
		goto an
	}
	b9 = b7
	ca = U
	cb = aM
ao:
	*(*int32)(unsafe.Add(b, uint32(l0))) = b9 + 1
	k = ca
	l = 0
	p = cb
	q = R
d:
	cl = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dB = *(*int32)(unsafe.Add(b, uint32(cl)+12))
	*(*int32)(unsafe.Add(b, uint32(cl)+12)) = -1
	dC = *(*int32)(unsafe.Add(b, uint32(l0)))
	aP = dC
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	cn = cm - 9
	co = 0
	if base.B2i32(23 < uint32(cn))|base.B2i32(int32(1)<<(uint(cn)%32)&8388627 == co) == co {
		goto aq
	}
	if cm == 91 {
		goto z
	}
	cq = -1
ar:
	m.StepsLeft = a - 1
	dI = Fn5654(m, l0, dB, cq, 10, f, p, q, l, k)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != -1 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dM].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
e:
	m.G0 = g + 80
	m.StepsLeft = a
	return
w:
	e = bC
	f = 4
	goto b
F:
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cu != 46 {
		goto as
	}
	A = r + 1
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aR = cw - 9
	aS = 0
	if base.B2i32(23 < uint32(aR))|base.B2i32(int32(1)<<(uint(aR)%32)&8388627 == aS) == aS {
		goto au
	}
	cx = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cy = *(*int32)(unsafe.Add(b, uint32(cx)+12))
	aT = 10
	X = 0
	m.StepsLeft = a - 1
	cz = Fn5654(m, l0, cy, -1, aT, aT, 1, X, X, X)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto e
E:
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	r = r + 1
	goto D
as:
	z = r
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = z
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aQ = cv - 9
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == 0) != 0 {
		goto e
	}
	z = z + 1
	goto av
au:
	A = A + 1
	goto at
a:
	m.StepsLeft = a
	return
G:
	i = 4
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch cC - 97 {
	case 0:
		goto aw
	default:
		e = c
		f = i
		goto b
	case 2:
		goto ax
	case 3:
		goto ay
	case 5:
		goto az
	case 13:
		goto aA
	case 15:
		goto aB
	case 18:
		goto aC
	}
c:
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = cQ + 1
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(s-1))))
	switch cR - 9 {
	case 0, 1, 4, 23:
		goto aE
	default:
		e = c
		f = i
		goto b
	case 49:
		goto aF
	}
aG:
	h = 6
	goto c
aH:
	if C != 0 {
		goto aI
	}
	az = base.B2i32(B != 0)
aJ:
	if az != 0 {
		h = az
		goto c
	}
	e = c
	f = i
	goto b
aC:
	bx = 8653987
	if c == bx {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	ax = c
	ay = bx
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if by != cP {
		goto aN
	}
	bz = 1
	if by != 0 {
		ax = ax + bz
		ay = ay + bz
		goto aM
	}
	L = 1
j:
	if L == 0 {
		e = c
		f = i
		goto b
	}
	h = 13
	goto c
aB:
	bn = 8440786
	if c == bn {
		goto aO
	}
	if c == 0 {
		goto aP
	}
	aq = c
	ar = bn
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bo != cM {
		goto aR
	}
	bp = 1
	if bo != 0 {
		aq = aq + bp
		ar = ar + bp
		goto aQ
	}
	I = 1
k:
	bq = 8650012
	if c == bq {
		goto aS
	}
	if c == 0 {
		goto aT
	}
	as = c
	at = bq
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if br != cN {
		goto aV
	}
	bs = 1
	if br != 0 {
		as = as + bs
		at = at + bs
		goto aU
	}
	J = 1
l:
	bt = 8647326
	if c == bt {
		goto aW
	}
	if c == 0 {
		goto aX
	}
	au = c
	av = bt
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if bu != cO {
		goto aZ
	}
	bv = 1
	if bu != 0 {
		au = au + bv
		av = av + bv
		goto aY
	}
	K = 1
m:
	if K == 0 {
		goto a0
	}
	h = 12
	goto c
aA:
	bk = 8731247
	if c == bk {
		goto a1
	}
	if c == 0 {
		goto a2
	}
	ao = c
	ap = bk
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if bl != cL {
		goto a4
	}
	bm = 1
	if bl != 0 {
		ao = ao + bm
		ap = ap + bm
		goto a3
	}
	H = 1
n:
	if H == 0 {
		e = c
		f = i
		goto b
	}
	h = 9
	goto c
az:
	bd = 8640316
	if c == bd {
		goto a5
	}
	if c == 0 {
		goto a6
	}
	ak = c
	al = bd
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if be != cJ {
		goto a8
	}
	bf = 1
	if be != 0 {
		ak = ak + bf
		al = al + bf
		goto a7
	}
	w = 1
o:
	bg = 8647308
	if c == bg {
		goto a9
	}
	if c == 0 {
		goto ba
	}
	am = c
	an = bg
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if bh != cK {
		goto bc
	}
	bi = 1
	if bh != 0 {
		am = am + bi
		an = an + bi
		goto bb
	}
	G = 1
p:
	if G == 0 {
		goto bd
	}
	h = 8
	goto c
ay:
	a6 = 8447018
	if c == a6 {
		goto be
	}
	if c == 0 {
		goto bf
	}
	ag = c
	ah = a6
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if a7 != cH {
		goto bh
	}
	a8 = 1
	if a7 != 0 {
		ag = ag + a8
		ah = ah + a8
		goto bg
	}
	v = 1
q:
	a9 = 8653956
	if c == a9 {
		goto bi
	}
	if c == 0 {
		goto bj
	}
	ai = c
	aj = a9
bk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ba != cI {
		goto bl
	}
	bb = 1
	if ba != 0 {
		ai = ai + bb
		aj = aj + bb
		goto bk
	}
	F = 1
r:
	if F != 0 {
		goto aG
	}
	if v != 0 {
		goto bm
	}
	bc = 0
bn:
	if v != 0 {
		h = bc
		goto c
	}
	e = c
	f = i
	goto b
ax:
	a3 = 8740477
	if c == a3 {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	ae = c
	af = a3
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if a4 != cG {
		goto br
	}
	a5 = 1
	if a4 != 0 {
		ae = ae + a5
		af = af + a5
		goto bq
	}
	E = 1
s:
	if E != 0 {
		h = 4
		goto c
	}
	bC = c
	goto w
aw:
	aU = 8526118
	if c == aU {
		goto bs
	}
	if c == 0 {
		goto bt
	}
	Y = c
	Z = aU
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aV != cD {
		goto bv
	}
	aW = 1
	if aV != 0 {
		Y = Y + aW
		Z = Z + aW
		goto bu
	}
	B = 1
t:
	aX = 8653975
	if c == aX {
		goto bw
	}
	if c == 0 {
		goto bx
	}
	aa = c
	ab = aX
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if aY != cE {
		goto bz
	}
	aZ = 1
	if aY != 0 {
		aa = aa + aZ
		ab = ab + aZ
		goto by
	}
	C = 1
u:
	a0 = 8665854
	if c == a0 {
		goto bA
	}
	if c == 0 {
		goto bB
	}
	ac = c
	ad = a0
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if a1 != cF {
		goto bD
	}
	a2 = 1
	if a1 != 0 {
		ac = ac + a2
		ad = ad + a2
		goto bC
	}
	D = 1
v:
	if D == 0 {
		goto aH
	}
	h = 3
	goto c
bs:
	B = 1
	goto t
bt:
	B = 0
	goto t
bv:
	B = 0
	goto t
bw:
	C = 1
	goto u
bx:
	C = 0
	goto u
bz:
	C = 0
	goto u
bA:
	D = 1
	goto v
bB:
	D = 0
	goto v
bD:
	D = 0
	goto v
bo:
	E = 1
	goto s
bp:
	E = 0
	goto s
br:
	E = 0
	goto s
be:
	v = 1
	goto q
bf:
	v = 0
	goto q
bh:
	v = 0
	goto q
bi:
	F = 1
	goto r
bj:
	F = 0
	goto r
bl:
	F = 0
	goto r
bm:
	bc = 5
	goto bn
a5:
	w = 1
	goto o
a6:
	w = 0
	goto o
a8:
	w = 0
	goto o
a9:
	G = 1
	goto p
ba:
	G = 0
	goto p
bc:
	G = 0
	goto p
bd:
	if w != 0 {
		goto bE
	}
	bj = 0
bF:
	if w != 0 {
		h = bj
		goto c
	}
	e = c
	f = i
	goto b
bE:
	bj = 7
	goto bF
a1:
	H = 1
	goto n
a2:
	H = 0
	goto n
a4:
	H = 0
	goto n
aO:
	I = 1
	goto k
aP:
	I = 0
	goto k
aR:
	I = 0
	goto k
aS:
	J = 1
	goto l
aT:
	J = 0
	goto l
aV:
	J = 0
	goto l
aW:
	K = 1
	goto m
aX:
	K = 0
	goto m
aZ:
	K = 0
	goto m
a0:
	if I != 0 {
		goto bG
	}
	bw = 0
bH:
	if J != 0 {
		goto bI
	}
	aw = bw
bJ:
	if aw != 0 {
		h = aw
		goto c
	}
	e = c
	f = i
	goto b
bG:
	bw = 10
	goto bH
bI:
	aw = 11
	goto bJ
aK:
	L = 1
	goto j
aL:
	L = 0
	goto j
aN:
	L = 0
	goto j
aI:
	az = 2
	goto aJ
aF:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if cS != 58 {
		e = c
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s + 1
	cT = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cT].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = 0
	f = h
	goto b
aE:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	s = s + 1
	goto aD
H:
	cX = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[cX].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
J:
	bF = x + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = bF
	x = bF
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(l0))) = x + 1
	bG = 0
	k = bG
	l = bG
	p = 3
	q = n
	goto d
bK:
	*(*int32)(unsafe.Add(b, uint32(g))) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, g)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = a - 1
	bH = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bH == 0 {
		goto bK
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)))
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	bJ = bI
	d = bH
	y = c1
	goto M
ah:
	dx = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dx].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, g+48)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto e
O:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	o = o + 1
	aB = dw
	goto N
x:
	if base.B2i32(base.B2i32(y != 13)&base.B2i32(uint32((y-11)&255) < 254)&base.B2i32(y != 32) == 0)|base.B2i32(aB != 58) != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dg == 42 {
		goto bM
	}
	cd = 5
	m.StepsLeft = a - 1
	ce = Fn5649(m, l0)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		u = cd
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = 8587427
	m.StepsLeft = a - 1
	Fn5569(m, l0, 7, 9031526, g+32)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	t = 0
	u = cd
A:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(j)+196)))
	if dj&1 == 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	V = 0
	if base.B2i32(j == V)|base.B2i32(d == V) != 0 {
		aO = V
		goto B
	}
	m.StepsLeft = a - 1
	dk = Fn5077(m, d, 8614254)
	b = m.M
	a = m.StepsLeft
	if dk != 0 {
		aO = 8730950
		goto B
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if dl == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(b, uint32(j)+60))
	if cf <= 0 {
		goto C
	}
	W = 0
	cg = cf
	ch = V
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = *(*int32)(unsafe.Add(b, uint32(j)+56))
	ci = *(*int32)(unsafe.Add(b, uint32(dm+W)))
	if ci != 0 {
		goto bO
	}
	aN = cg
bP:
	cj = ch + 1
	if cj < aN {
		W = W + 4
		cg = aN
		ch = cj
		goto bN
	}
C:
	dq = *(*int32)(unsafe.Add(b, uint32(j)+88))
	m.StepsLeft = a - 1
	dr = Fn5160(m, dq, d)
	b = m.M
	a = m.StepsLeft
	aO = dr
B:
	ck = aO
bQ:
	if ck != 0 {
		k = t
		l = d
		p = u
		q = n
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = d
	m.StepsLeft = a - 1
	Fn5569(m, l0, 19, 9030351, g+16)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	k = t
	l = d
	p = u
	q = n
	goto d
P:
	N = 1
	goto f
Q:
	N = 0
	goto f
S:
	N = 0
	goto f
T:
	bW = 8
	goto ai
U:
	O = 1
	goto g
V:
	O = 0
	goto g
X:
	O = 0
	goto g
Y:
	P = 1
	goto h
Z:
	P = 0
	goto h
ab:
	P = 0
	goto h
ac:
	aL = 1
	R = 7
	goto y
ad:
	Q = 1
	goto i
ae:
	Q = 0
	goto i
ag:
	Q = 0
	goto i
ak:
	b0 = S + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b0
	S = b0
	goto aj
an:
	if U != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(b, uint32(g)+64)) = 8730723
	m.StepsLeft = a - 1
	Fn5569(m, l0, 8, 9031526, g - -64)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cc = 0
	k = cc
	l = cc
	p = aM
	q = R
	goto d
al:
	c7 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[c7].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(l0)))
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if c9 == 41 {
		b9 = b2
		ca = 0
		cb = b1
		goto ao
	}
	m.StepsLeft = a - 1
	da = Fn5667(m, l0)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l0)))
	T = dc
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	b4 = b3 - 9
	b5 = 0
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388627 == b5) != b5 {
		b7 = T
		U = da
		b8 = b3
		aM = 2
		goto am
	}
	b6 = T + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = b6
	T = b6
	goto bT
bR:
	dd = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[dd].(func(*base.Module, int32))(m, U)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bS
bL:
	k = d
	l = 0
	p = 5
	q = n
	goto d
bM:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o + 1
	t = 0
	u = 3
	goto A
bU:
	ds = *(*int32)(unsafe.Add(b, uint32(j)+56))
	dt = *(*int32)(unsafe.Add(b, uint32(ds+W)))
	du = *(*int32)(unsafe.Add(b, uint32(dt)+8))
	ck = du
	goto bQ
bO:
	dn = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	do = Fn5077(m, dn, d)
	b = m.M
	a = m.StepsLeft
	if do != 0 {
		goto bU
	}
	dp = *(*int32)(unsafe.Add(b, uint32(j)+60))
	aN = dp
	goto bP
aq:
	cp = aP + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = cp
	aP = cp
	goto ap
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5668(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(b, uint32(l0)))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(dE))))
	if dF == 91 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	dH = *(*int32)(unsafe.Add(b, uint32(dG)+12))
	cq = dH
	goto ar
}
func Fn5738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, e, au, D, av, E, aw, ax, ay, az, F, aA, aB, r, G int32
	var s, t, H, aC, I, o, aD, u, J, v, w, K, aE, L, p, aF int32
	var N, aG, aH, aI, f, aJ, O, aK, P, aL, aM, aN, aO, i, Q, x int32
	var R, aP, aQ, aR, aS, aT, S, aU, aV, aW, aX, aY, T, U, V, j int32
	var aZ, a0, c, k, y, a1, W, X, a2, Y, Z, a3, z, a4, a5, a6 int32
	var aa, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var ab, bm, bn, bo, ac, bp, ad, bq, ae, br, bs, bt, bu, bv, bw, af int32
	var bx, by, bz, ag, bA, bB, ah, bC, bD, bE, bF, bG, bH, ai, bI, bJ int32
	var bK, bL, bM, bN, bO, aj, bP, bQ, bR, bS, bT, bU, ak, bV, al, bW int32
	var bX, bY, am, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca int32
	var ao, cb, A, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, d, l, ap, aq, ar, as, g, h, B int32
	var n, q int64
	_, _, _, _, _, _ = aP, aR, aU, bu, b2, b8
	C = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	e = m.T0[at].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA == F {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 8552323
	if r == G {
		goto m
	}
	if r == 0 {
		goto n
	}
	s = r
	t = G
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H != aC {
		goto p
	}
	I = 1
	if H != 0 {
		s = s + I
		t = t + I
		goto o
	}
	o = 1
f:
	if o == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	J = 8958035
	if u == J {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K != aE {
		goto t
	}
	L = 1
	if K != 0 {
		v = v + L
		w = w + L
		goto s
	}
	p = 1
g:
	if p == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	N = Fn5742(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	if N != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5716(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto u
	}
	E = C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, D, E, ax, 18, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = av
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if S == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aU = Fn5744(m, l0, S, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aW&128 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = 0
	m.StepsLeft = b - 1
	Fn5745(m, l0, aY, T)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == T {
		goto e
	}
	j = V
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == -1 {
		goto x
	}
y:
	c = j
	k = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto H
	case 11, 13:
		goto I
	case 15, 16:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 19:
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ck = Fn5746(m, l0, cj, 16, y)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = ck
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == -1 {
		goto N
	}
	if d == -1 {
		goto O
	}
	if k == 0 {
		goto P
	}
	if d == 0 {
		g = l
		h = k
		goto c
	}
	ap = -1
	aq = 2
	if d == aq {
		goto Q
	}
	ar = ap
R:
	if k != 2 {
		goto S
	}
	as = ar
T:
	g = l
	h = as
c:
	if g != 0 {
		c = g
		k = h
		goto z
	}
e:
	m.StepsLeft = b
	return e
d:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	f = m.T0[aI].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if f == 0 {
		goto U
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aR = Fn5743(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto h
m:
	o = 1
	goto f
n:
	o = 0
	goto f
p:
	o = 0
	goto f
q:
	p = 1
	goto g
r:
	p = 0
	goto g
t:
	p = 0
	goto g
U:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto W
	}
	P = C
X:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, O, P, aM, 18, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn5716(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aK
	goto X
V:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q == 0 {
		goto Y
	}
	x = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if R != 0 {
		x = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	m.StepsLeft = b - 1
	aP = Fn5743(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	goto aa
ab:
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = B
	if B != 0 {
		j = B
		goto w
	}
	goto e
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if a0 != 0 {
		goto ab
	}
	goto y
ac:
	d = base.I32_extend16_s(z + 15)
	goto b
j:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = cp
	h = -1
	goto c
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, cm, 1016, 9031794, cn, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto j
K:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ch = Fn5746(m, l0, cf, 16, cg)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = ch
	goto b
A:
	A = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5735(m, l0, cc, 1090, 9020277, A, A)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = A
	goto b
C:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, ca, 1095, 9022252, ao, ao)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = 2
	goto b
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, b4, 1096, 9035065, an, an)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b8 = Fn5746(m, l0, b6, 16, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = 1
	goto b
E:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bY, 1089, 9040831, am, am)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b2 = Fn5746(m, l0, b0, 16, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 1
	goto b
B:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ak != 0 {
		goto ae
	}
af:
	al = 16
ag:
	m.StepsLeft = b - 1
	bW = Fn5746(m, l0, bU, al, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bW
	goto b
M:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bO, 1073, 9034832, aj, aj)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bS = Fn5746(m, l0, bQ, 16, bR)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	d = bS
	goto b
L:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bH, 1091, 9032246, ai, ai)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bL = Fn5746(m, l0, bJ, 16, bK)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5747(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d = bL
	goto b
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bB, 1093, 9022544, ah, ah)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bF = Fn5746(m, l0, bD, 20, bE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = bF
	goto b
J:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bw, 1094, 9036268, af, af)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5746(m, l0, by, 18, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	switch ag {
	case 0, 2:
		d = ag
		goto b
	default:
		goto j
	}
H:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, bl, 1088, 9035435, ab, ab)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bo != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp == 0 {
		goto ah
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, ac, 1056, 9031582, ae, ae)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bu = Fn5746(m, l0, bs, 17, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = 0
	goto b
D:
	m.StepsLeft = b - 1
	Fn5747(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bc = Fn5748(m, l0, ba, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bj = Fn5748(m, l0, bh, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == -1 {
		goto ad
	}
	d = 2
	goto b
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 13 {
		goto ak
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto al
	}
	Z = 8615200
am:
	m.StepsLeft = b - 1
	Fn5735(m, l0, W, 1101, 9029105, Z, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= z {
		goto an
	}
	if z != -4 {
		goto ac
	}
	d = 2
	goto b
ak:
	X = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, W, 1101, 9025740, X, X)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
al:
	Z = Y
	goto am
an:
	a4 = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aa = Fn5746(m, l0, a5, 16, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = aa - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(a8)
	d = aa
	goto b
ai:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, be, 1015, 9031831, bf, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto aj
ah:
	ad = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, ac, 1000, 9031530, ad, ad)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bV == 5 {
		al = 24
		goto ag
	}
	goto af
N:
	g = l
	h = -1
	goto c
O:
	g = l
	h = -1
	goto c
P:
	g = l
	h = d
	goto c
Q:
	ar = aq
	goto R
S:
	as = ap
	goto T
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, g, al, c, am, F, an, G, ao, ap, aq, h, H, r, I int32
	var ar, as, J, K, at, L, l, au, e, i, s, N, t, O, u, P int32
	var v, w, Q, av, R, n, S, x, T, aw, ax, d, ay, U, y, z int32
	var V, az, W, o, A, aA, aB, X, B, C, Y, aC, Z, p, aD, aa int32
	var aE, aF, aG, j, aH, aI, aJ, ab, aK, k, ac, ad, aL, f, aM, aN int32
	var aO, ae, aP, af, aQ, aR, ag, aS, ah, D, aT, aU, aV, aW, aX, aY int32
	var aZ, ai, a0, aj, a1 int32
	var q int64
	_, _, _ = ar, aO, aT
	E = 0
	ak = m.G0
	g = ak - 48
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H == 0 {
		goto l
	}
	r = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I != 0 {
		r = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b - 1
	ar = Fn5777(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto n
	}
	l = J
o:
	au = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if au == 0 {
		goto b
	}
	e = l
	i = -1
	s = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == N {
		x = N
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == 0 {
		x = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = 8432405
	if u == P {
		goto q
	}
	if u == 0 {
		goto r
	}
	v = u
	w = P
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Q != av {
		goto t
	}
	R = 1
	if Q != 0 {
		v = v + R
		w = w + R
		goto s
	}
	n = 1
d:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto u
	}
	x = S
h:
	T = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, x, 1107, 9038045, T, T)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
v:
	if s != 0 {
		goto w
	}
x:
	k = i
	ac = 1
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		e = ad
		i = k
		s = ac
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	f = Fn5740(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aN
	aO = base.B2i32(k == 1)
	if k == 1 {
		goto z
	}
	ae = 19
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if k == 1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aP != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn5148(m, 10)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = af
	if af != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, aR, 1046, 9037456, ag, ag)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai != 0 {
		goto B
	}
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj != 0 {
		goto D
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
E:
	m.G0 = g + 48
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto F
	}
	G = E
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, F, G, ap, 18, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = an
	goto G
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto g
n:
	K = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1039, 9042456, K, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		goto b
	}
	l = L
	goto o
u:
	ax = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	d = Fn5518(m, ax, 8690459)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	U = 8730563
	if d == U {
		goto H
	}
	if d == 0 {
		goto I
	}
	y = d
	z = U
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != az {
		goto K
	}
	W = 1
	if V != 0 {
		y = y + W
		z = z + W
		goto J
	}
	o = 1
e:
	if o != 0 {
		goto L
	}
	X = 8660649
	if d == X {
		goto M
	}
	if d == 0 {
		goto N
	}
	B = d
	C = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Y != aC {
		goto P
	}
	Z = 1
	if Y != 0 {
		B = B + Z
		C = C + Z
		goto O
	}
	p = 1
f:
	if p != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5735(m, l0, aF, 1114, 9056022, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = i
c:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = j
	ac = s
	goto y
q:
	n = 1
	goto d
r:
	n = 0
	goto d
t:
	n = 0
	goto d
H:
	o = 1
	goto e
I:
	o = 0
	goto e
K:
	o = 0
	goto e
L:
	if i != 0 {
		goto R
	}
	A = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn5735(m, l0, aA, 1104, 9055373, A, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = A
	goto c
R:
	j = 1
	goto c
M:
	p = 1
	goto f
N:
	p = 0
	goto f
P:
	p = 0
	goto f
Q:
	if i != 1 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, aD, 1104, 9055373, aa, aa)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 1
	goto c
S:
	j = 0
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, aJ, 1054, 9035948, ab, ab)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto x
z:
	ae = 17
	goto A
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	D = g + 16
	m.StepsLeft = b - 1
	aT = Fn23681(m, D, 32, 8786812, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	aW = Fn5157(m, aV, D, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn5735(m, l0, aY, 1046, 9037497, D, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn5163(m, ai, 2973, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn5163(m, aj, 2974, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, j, x, k, l, y, W, z, d, A, n, B, o, p, C int32
	var X, D, e, Y, E, Z, q, F, r, s, G, aa, H, f, ab, t int32
	var I, u, v, J, ac, K, g, h, ad, ae, L, af, i, ag, N, ah int32
	var O, ai, aj, ak, c, P, Q, w, R, S, T, al int32
	U = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if U == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if V != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	x = 8391365
	if j == x {
		goto i
	}
	if j == 0 {
		goto j
	}
	k = j
	l = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if y != W {
		goto l
	}
	z = 1
	if y != 0 {
		k = k + z
		l = l + z
		goto k
	}
	d = 1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if d != 0 {
		goto m
	}
	E = A
n:
	if E == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if Z != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	F = 8748524
	if q == F {
		goto o
	}
	if q == 0 {
		goto p
	}
	r = q
	s = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if G != aa {
		goto r
	}
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		goto q
	}
	f = 1
e:
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	I = 8958035
	if t == I {
		goto s
	}
	if t == 0 {
		goto t
	}
	u = t
	v = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if J != ac {
		goto v
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto u
	}
	g = 1
f:
	if g == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5740(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ae == 0 {
		c = h
		goto c
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, l1, 1055, 9020479, L, L)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = h
c:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if Q != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = c
x:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == 0 {
		goto y
	}
	T = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, S, 1105, 9033457, T, T)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
h:
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a - 1
	aj = Fn5780(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	c = aj
	goto c
i:
	d = 1
	goto d
j:
	d = 0
	goto d
l:
	d = 0
	goto d
z:
	m.StepsLeft = a - 1
	i = Fn5740(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah == N {
		c = i
		goto c
	}
	O = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, l1, 1024, 9020359, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = i
	goto c
m:
	n = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = 8958035
	if n == B {
		goto A
	}
	if n == 0 {
		goto B
	}
	o = n
	p = B
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if C != X {
		goto D
	}
	D = 1
	if C != 0 {
		o = o + D
		p = p + D
		goto C
	}
	e = 1
g:
	if e != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	E = Y
	goto n
A:
	e = 1
	goto g
B:
	e = 0
	goto g
D:
	e = 0
	goto g
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	g = 1
	goto f
t:
	g = 0
	goto f
v:
	g = 0
	goto f
b:
	m.StepsLeft = a
	return 0
w:
	w = Q
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if R != 0 {
		w = R
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(w)+32)) = c
	goto x
y:
	m.StepsLeft = a
	return 0
}
func Fn5777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, bH, bI, z, ao, A, B, ap, bJ, aq, o, ar, C, as, D int32
	var E, at, bK, au, p, bL, av, bM, F, aw, G, H, ax, bN, ay, q int32
	var az, I, aA, J, K, aB, bO, aC, r, bP, aD, bQ, L, aE, N, O int32
	var aF, bR, aG, s, bS, P, aH, Q, R, aI, bT, aJ, t, bU, bV, aK int32
	var aL, bW, bX, bY, aM, d, bZ, aN, b0, aO, u, aP, b1, aQ, aR, j int32
	var aS, aT, S, aU, b2, l, v, T, U, V, aV, b3, aW, aX, aY, W int32
	var b4, b5, b6, k, b7, b8, b9, aZ, a0, ca, cb, cc, cd, ce, a1, X int32
	var cf, cg, a2, ch, a3, ci, cj, ck, n, h, a4, a5, a6, a7, a8, a9 int32
	var ba, Y, bb, Z, bc, bd, aa, be, bf, bg, bh, ab, ac, ad, ae, bi int32
	var bj, af, bk, bl, bm, g, ag, bn, cl, bo, cm, cn, co, cp, cq, bp int32
	var ah, ai, bq, cr, i, cs, aj, br, bs, bt, ct, bu, bv, w, cu, bw int32
	var x, bx, cv, ak, by, al, am, bz, cw, bA, y, bB, cx, bC, cy, cz int32
	var bD, bE, bF, cA, cB, e, bG, an, cC int32
	if l1 != 0 {
		goto u
	}
	an = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, an, 1037, 9033251, an, an)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
u:
	c = l1
	f = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bH == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bI != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = 8432405
	if z == ao {
		goto w
	}
	if z == 0 {
		goto x
	}
	A = z
	B = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ap != bJ {
		goto z
	}
	aq = 1
	if ap != 0 {
		A = A + aq
		B = B + aq
		goto y
	}
	o = 1
e:
	ar = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if o != 0 {
		goto A
	}
	av = ar
B:
	if av == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bM != 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aw = 8690446
	if F == aw {
		goto C
	}
	if F == 0 {
		goto D
	}
	G = F
	H = aw
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ax != bN {
		goto F
	}
	ay = 1
	if ax != 0 {
		G = G + ay
		H = H + ay
		goto E
	}
	q = 1
f:
	az = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto G
	}
	aD = az
H:
	if aD == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if bQ != 1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aE = 8711452
	if L == aE {
		goto I
	}
	if L == 0 {
		goto J
	}
	N = L
	O = aE
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aF != bR {
		goto L
	}
	aG = 1
	if aF != 0 {
		N = N + aG
		O = O + aG
		goto K
	}
	s = 1
g:
	if s == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(b, uint32(c)+36))
	P = *(*int32)(unsafe.Add(b, uint32(bS)+8))
	aH = 8958035
	if P == aH {
		goto M
	}
	if P == 0 {
		goto N
	}
	Q = P
	R = aH
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aI != bT {
		goto P
	}
	aJ = 1
	if aI != 0 {
		Q = Q + aJ
		R = R + aJ
		goto O
	}
	t = 1
h:
	if t != 0 {
		goto Q
	}
c:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1036, 9029931, bU, 0)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = -1
b:
	bG = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bG != 0 {
		c = bG
		f = e
		goto v
	}
	m.StepsLeft = a
	return e
Q:
	bs = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if bs == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(b, uint32(bs)+8))
	if bu == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(b, uint32(bu)+12))
	if bv == 0 {
		goto o
	}
	w = bv
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if cu == 1 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(b, uint32(w)+24))
	if bw != 0 {
		w = bw
		goto S
	}
o:
	x = 0
U:
	if x == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(b, uint32(x)+8))
	by = 8552323
	if ak == by {
		goto W
	}
	if ak == 0 {
		goto X
	}
	al = ak
	am = by
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bz != cw {
		goto Z
	}
	bA = 1
	if bz != 0 {
		al = al + bA
		am = am + bA
		goto Y
	}
	y = 1
i:
	if y == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(b, uint32(x)+12))
	if bC != 0 {
		goto ab
	}
	bE = f
ac:
	bF = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bF != 0 {
		goto ad
	}
p:
	e = bE
	goto b
ae:
	m.StepsLeft = a - 1
	d = Fn5518(m, c, 8696541)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if d == 0 {
		goto af
	}
	aO = 0
	if d == aO {
		goto j
	}
	u = aO
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = d + u
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	aQ = b1 - 9
	aR = 0
	if base.B2i32(23 < uint32(aQ))|base.B2i32(int32(1)<<(uint(aQ)%32)&8388627 == aR) == aR {
		goto ah
	}
	if u == 0 {
		goto ai
	}
	l = d
	v = aP
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch T {
	case 0:
		W = l
		goto k
	default:
		aW = T
		aX = v
	case 9, 10, 13, 32:
		goto ak
	}
al:
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(aW)
	aY = 1
	l = l + aY
	v = aX + aY
	goto aj
am:
	aK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aK == 0 {
		goto an
	}
	m.StepsLeft = a - 1
	bX = Fn5743(m, l0, aK)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto ao
	}
	aM = f
ap:
	e = aM
	goto b
w:
	o = 1
	goto e
x:
	o = 0
	goto e
z:
	o = 0
	goto e
A:
	C = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	as = 8958035
	if C == as {
		goto aq
	}
	if C == 0 {
		goto ar
	}
	D = C
	E = as
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at != bK {
		goto at
	}
	au = 1
	if at != 0 {
		D = D + au
		E = E + au
		goto as
	}
	p = 1
l:
	if p != 0 {
		goto am
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+36))
	av = bL
	goto B
aq:
	p = 1
	goto l
ar:
	p = 0
	goto l
at:
	p = 0
	goto l
C:
	q = 1
	goto f
D:
	q = 0
	goto f
F:
	q = 0
	goto f
G:
	I = *(*int32)(unsafe.Add(b, uint32(az)+8))
	aA = 8958035
	if I == aA {
		goto au
	}
	if I == 0 {
		goto av
	}
	J = I
	K = aA
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aB != bO {
		goto ax
	}
	aC = 1
	if aB != 0 {
		J = J + aC
		K = K + aC
		goto aw
	}
	r = 1
m:
	if r != 0 {
		goto ae
	}
	bP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	aD = bP
	goto H
au:
	r = 1
	goto m
av:
	r = 0
	goto m
ax:
	r = 0
	goto m
I:
	s = 1
	goto g
J:
	s = 0
	goto g
L:
	s = 0
	goto g
M:
	t = 1
	goto h
N:
	t = 0
	goto h
P:
	t = 0
	goto h
a:
	m.StepsLeft = a
	return 0
an:
	aL = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1106, 9033179, aL, aL)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = f
	goto b
ao:
	aM = -1
	goto ap
af:
	aN = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1014, 9036960, aN, aN)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = f
	goto b
ay:
	m.StepsLeft = a - 1
	b5 = Fn24003(m, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	if b5 != 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	k = Fn5740(m, l0, c)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if k == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = 10
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aZ == 0 {
		goto aC
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = d
	m.StepsLeft = a - 1
	cc = Fn5780(m, l0, aZ, 0)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = cb
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = cc
aD:
	ce = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(b, uint32(ce)+24))
	if a1 != 0 {
		a3 = a1
		goto q
	}
	m.StepsLeft = a - 1
	X = Fn5148(m, 10)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(cg)+24)) = X
	if X != 0 {
		a3 = X
		goto q
	}
	a2 = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1011, 9034087, a2, a2)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	e = -1
	goto b
j:
	goto ay
ah:
	u = u + 1
	goto ag
k:
	b4 = 0
	*(*uint8)(unsafe.Add(b, uint32(W))) = uint8(b4)
	goto j
ai:
	j = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch aS {
	case 0:
		goto j
	default:
	case 9, 10, 13, 32:
		goto aE
	}
	j = j + 1
	goto r
aE:
	aT = aS
	S = j
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch aT & 255 {
	case 0:
		W = j
		goto k
	default:
	case 9, 10, 13, 32:
		goto aG
	}
	j = S
	goto r
aG:
	aU = S + 1
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	aT = b2
	S = aU
	goto aF
ak:
	U = T
	V = v
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch U & 255 {
	case 0:
		W = l
		goto k
	default:
		aW = U
		aX = V
		goto al
	case 9, 10, 13, 32:
	}
	aV = V + 1
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	U = b3
	V = aV
	goto aH
az:
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1049, 9037400, d, 0)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[b8].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	e = -1
	goto b
aC:
	a0 = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1012, 9033329, a0, a0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aD
q:
	m.StepsLeft = a - 1
	ci = Fn5157(m, a3, d, k)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if 0 <= ci {
		e = f
		goto b
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(b, uint32(ck)+24))
	h = 0
	if base.B2i32(n == h)|base.B2i32(d == h) != 0 {
		i = h
		goto d
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if a4 == 0 {
		i = h
		goto d
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a8 != 0 {
		goto aI
	}
	aa = a7
	be = a6
aJ:
	bf = *(*int32)(unsafe.Add(b, uint32(n)))
	bg = aa * 81
	bh = 7
	ab = 5
	ac = base.I32_rotl(bg+base.I32_rotl(be+aa*9, bh)*ab, bh) * ab
	ad = ac ^ bg + base.I32_rotl(ac, int32(14))
	ae = ad ^ ac + base.I32_rotl(ad, int32(26))
	bi = ae ^ ad + base.I32_rotl(ae, ab)
	bj = bi ^ ae + base.I32_rotl(bi, int32(24))
	af = a4 - 1
	bk = bj & af
	bl = bf + bk*20
	bm = *(*int32)(unsafe.Add(b, uint32(bl)))
	if bm == 0 {
		i = h
		goto d
	}
	g = bl
	ag = 0
	bn = bm
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bn != bj|-2147483648 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(b, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(cl == 0)|base.B2i32(bo != d) != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cm != 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cn == 0 {
		goto t
	}
s:
	m.StepsLeft = a - 1
	co = Fn23706(m, bo, d)
	b = m.M
	a = m.StepsLeft
	if co != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if cp != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if cq == 0 {
		goto t
	}
n:
	bp = ag + (bk + 1)
	if bp&af != 0 {
		goto aL
	}
	ah = bf
aM:
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai == 0 {
		i = h
		goto d
	}
	bq = ag + 1
	if uint32(bq) <= uint32((bp-ai)&af) {
		g = ah
		ag = bq
		bn = ai
		goto aK
	}
	i = h
d:
	if i == 0 {
		goto aN
	}
	aj = i
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(aj)+44))
	if br != 0 {
		aj = br
		goto aO
	}
	*(*int32)(unsafe.Add(b, uint32(aj)+44)) = k
	e = f
	goto b
aI:
	a9 = a8
	ba = a7
	Y = d + 1
	bb = a6
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = (ba + a9&255) * 9
	bc = base.I32_rotl(Z+bb, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if bd != 0 {
		a9 = bd
		ba = Z
		Y = Y + 1
		bb = bc
		goto aP
	}
	aa = Z
	be = bc
	goto aJ
aQ:
	cr = *(*int32)(unsafe.Add(b, uint32(g)+16))
	i = cr
	goto d
t:
	goto aQ
aL:
	ah = g + 20
	goto aM
aN:
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1011, 9028958, d, 0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = -1
	goto b
R:
	bt = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1042, 9040987, bt, bt)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e = -1
	goto b
T:
	x = w
	goto U
V:
	bx = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1022, 9020512, bx, bx)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = -1
	goto b
W:
	y = 1
	goto i
X:
	y = 0
	goto i
Z:
	y = 0
	goto i
aa:
	bB = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, c, 1038, 9032124, bB, bB)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = -1
	goto b
ab:
	m.StepsLeft = a - 1
	cy = Fn5777(m, l0, bC)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto aR
	}
	bD = f
aS:
	bE = bD
	goto ac
aR:
	bD = -1
	goto aS
ad:
	m.StepsLeft = a - 1
	cA = Fn5777(m, l0, bF)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		e = -1
		goto b
	}
	goto p
	goto p
}
func Fn5780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, I, d, c, f, J, K, q, x, r, s, y, L, z, h, N int32
	var t, A, u, v, B, O, C, i, D, e, P, Q, j, R, k, S int32
	var l, g, n, o, E, F, G, H, w int32
	p = 0
	if l1 == p {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	d = l1
	c = p
	f = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if K != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = 8444999
	if q == x {
		goto j
	}
	if q == 0 {
		goto k
	}
	r = q
	s = x
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if y != L {
		goto m
	}
	z = 1
	if y != 0 {
		r = r + z
		s = s + z
		goto l
	}
	h = 1
b:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+36))
	t = *(*int32)(unsafe.Add(b, uint32(N)+8))
	A = 8958035
	if t == A {
		goto n
	}
	if t == 0 {
		goto o
	}
	u = t
	v = A
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if B != O {
		goto q
	}
	C = 1
	if B != 0 {
		u = u + C
		v = v + C
		goto p
	}
	i = 1
c:
	if i == 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	e = Fn5781(m, l0, d)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if e == 0 {
		w = D
		goto f
	}
	if c == 0 {
		n = e
		o = e
		goto g
	}
	if l2 == 0 {
		l = c
		g = e
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if base.B2i32(Q != 4)|base.B2i32(c != f) != 0 {
		l = c
		g = e
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn5740(m, l0, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if j == 0 {
		w = D
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(j)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(j))) = 18
	l = j
	g = e
e:
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = g
	n = g
	o = l
g:
	*(*int32)(unsafe.Add(b, uint32(n)+28)) = I
	E = o
	F = o
	G = n
r:
	H = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if H != 0 {
		d = H
		c = E
		f = G
		goto i
	}
	w = F
f:
	m.StepsLeft = a
	return w
h:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	k = Fn5782(m, l0, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	if k == 0 {
		goto s
	}
	if c == 0 {
		n = k
		o = k
		goto g
	}
	l = c
	g = k
	goto e
j:
	h = 1
	goto b
k:
	h = 0
	goto b
m:
	h = 0
	goto b
n:
	i = 1
	goto c
o:
	i = 0
	goto c
q:
	i = 0
	goto c
d:
	m.StepsLeft = a
	return 0
s:
	E = c
	F = c
	G = f
	goto r
}
func Fn5781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, g, j, v, w, x, k, l, y, n, z, d, i, e int32
	var A, B, C, D, h, E, F, o, G, p, H, q, I, r, J, f int32
	var s int32
	m.StepsLeft = b - 1
	c = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5783(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		n = g
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		n = k
		goto d
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1020, 9022872, l, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
g:
	j = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1017, 9033202, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	d = 0
	i = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = Fn5782(m, l0, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	switch B + 1 {
	case 0:
		goto i
	case 1, 2, 4, 5, 6, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto j
	case 3:
		goto k
	case 7:
		goto l
	case 10:
		goto m
	case 21:
		goto n
	default:
		f = d
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if s != 0 {
		d = f
		i = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto f
i:
	r = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1018, 9023410, r, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = d
	goto b
k:
	q = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1018, 9023365, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = d
	goto b
l:
	p = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1018, 9023453, p, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
n:
	o = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1018, 9023321, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	f = d
	goto b
j:
	if d == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 4 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D != d {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	f = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	f = e
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto c
}
func Fn5782(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, kT, N, kU, kV, bm, eR, bn, bo, eS, kW, eT, ag, eU, bp, eV int32
	var bq, br, eW, kX, eX, ah, kY, eY, kZ, bs, eZ, bt, bu, e0, k0, e1 int32
	var ai, e2, bv, e3, bw, bx, e4, k1, e5, aj, k2, e6, k3, by, e7, bz int32
	var bA, e8, k4, e9, ak, fa, bB, fb, bC, bD, fc, k5, fd, al, k6, fe int32
	var k7, bE, ff, bF, bG, fg, k8, fh, am, fi, bH, fj, bI, bJ, fk, k9 int32
	var fl, an, la, fm, lb, bK, fn, bL, bM, fo, lc, fp, ao, fq, bN, fr int32
	var bO, bP, fs, ld, ft, ap, le, fu, lf, bQ, fv, bR, bS, fw, lg, fx int32
	var aq, fy, bT, fz, bU, bV, fA, lh, fB, ar, li, fC, lj, bW, fD, bX int32
	var bY, fE, lk, fF, as, fG, bZ, fH, b0, b1, fI, ll, fJ, at, lm, fK int32
	var ln, b2, fL, b3, b4, fM, lo, fN, au, fO, b5, fP, b6, b7, fQ, lp int32
	var fR, av, lq, fS, lr, b8, fT, b9, ca, fU, ls, fV, aw, fW, cb, fX int32
	var cc, cd, fY, lt, fZ, ax, lu, f0, lv, ce, f1, cf, cg, f2, lw, f3 int32
	var ay, f4, ch, f5, ci, cj, f6, lx, f7, az, ly, f8, lz, ck, f9, cl int32
	var cm, ga, lA, gb, aA, gc, cn, gd, co, cp, ge, lB, gf, aB, lC, gg int32
	var lD, cq, gh, cr, cs, gi, lE, gj, aC, gk, ct, gl, cu, cv, gm, lF int32
	var gn, aD, lG, gp, lH, cw, gq, cx, cy, gr, lI, gs, aE, gt, cz, gu int32
	var cA, cB, gv, lJ, gw, aF, lK, gx, lL, cC, gy, cD, cE, gz, lM, gA int32
	var aG, gB, cF, gC, cG, cH, gD, lN, gE, aH, lO, gF, lP, cI, gG, cJ int32
	var cK, gH, lQ, gI, aI, gJ, cL, gK, cM, cN, gL, lR, gM, aJ, lS, gN int32
	var lT, cO, gO, cP, cQ, gP, lU, gQ, aK, gR, cR, gS, cS, cT, gT, lV int32
	var gU, aL, lW, gV, lX, cU, gW, cV, cW, gX, lY, gY, aM, gZ, cX, g0 int32
	var cY, cZ, g1, lZ, g2, aN, l2, g3, l3, c0, g4, c1, c2, g5, l4, g6 int32
	var aO, g7, c3, g8, c4, c5, g9, l5, ha, aP, l6, hb, l7, c6, hc, c7 int32
	var c8, hd, l8, he, aQ, l9, c9, hf, da, db, hg, ma, hh, aR, mb, mc int32
	var p, md, me, aS, hi, mf, hj, mg, mh, hk, dc, aT, mi, mj, hl, hm int32
	var hn, mk, ho, ml, aU, mm, hp, mn, hq, mo, aV, mp, mq, hr, mr, O int32
	var ms, hs, mt, mu, mv, mw, P, mx, ht, my, mz, mA, mB, Q, mC, hu int32
	var mD, mE, mF, mG, D, mH, hv, mI, mJ, mK, mL, R, mM, hw, mN, mO int32
	var mP, mQ, h, mR, E, mS, hx, mT, hy, aW, hz, mU, hA, hB, F, hC int32
	var hD, dd, hE, mV, S, aX, de, df, dg, hF, mW, hG, hH, hI, dh, mX int32
	var mY, mZ, m0, m1, m2, hJ, m3, m4, hK, di, m5, m6, dj, m7, hL, m8 int32
	var m9, na, nb, T, U, z, hM, hN, hO, hP, hQ, hR, hS, dk, hT, dl int32
	var hU, hV, dm, hW, hX, hY, hZ, dn, do, dp, dq, h0, h1, dr, h2, h3 int32
	var h4, q, ds, h5, nc, h6, nd, ne, nf, ng, nh, h7, dt, du, h8, ni int32
	var r, h9, ia, nj, dv, nk, nl, n, nm, ib, nn, ic, aY, id, no, ie int32
	var ig, G, ih, ii, dw, ij, np, V, aZ, dx, dy, dz, ik, nq, il, im int32
	var in, dA, nr, ns, nt, io, nu, nv, nw, e, f, nx, ny, nz, nA, nB int32
	var W, A, ip, iq, ir, is, it, iu, iv, dB, iw, dC, ix, iy, dD, iz int32
	var iA, iB, iC, dE, dF, dG, dH, iD, iE, dI, iF, iG, iH, s, dJ, iI int32
	var nC, iJ, nD, nE, nF, nG, nH, iK, dK, dL, iL, nI, o, nJ, iM, nK int32
	var nL, nM, nN, nO, nP, nQ, iN, dM, dN, iO, nR, iP, a0, dO, iQ, dP int32
	var dQ, iR, nS, iS, a1, dR, iT, dS, dT, iU, nT, iV, a2, iW, i, X int32
	var dU, iX, dV, dW, iY, nU, iZ, a3, i0, dX, dY, i1, nV, i2, a4, nW int32
	var i3, a5, dZ, i4, d0, d1, i5, nX, i6, a6, B, nY, i7, nZ, i8, n0 int32
	var n1, n2, i9, n3, d2, ja, d3, jb, d4, d5, jc, n4, jd, a7, a8, n5 int32
	var je, jf, n6, d6, a9, ba, n7, jg, jh, ji, d7, n8, n9, d, oa, t int32
	var ob, jj, bb, jk, oc, jl, jm, H, jn, jo, d8, jp, od, Y, bc, d9 int32
	var ea, eb, jq, oe, jr, js, jt, ec, of, og, oh, ju, oi, oj, ok, j int32
	var u, Z, jv, jw, jx, jy, jz, jA, jB, ed, jC, ee, jD, jE, ef, jF int32
	var jG, jH, jI, eg, eh, ei, ej, jJ, jK, ek, jL, jM, jN, v, el, jO int32
	var ol, jP, om, on, oo, op, oq, jQ, em, en, jR, or, k, os, jS, ot int32
	var ou, ov, ow, ox, oy, oz, eo, aa, ep, eq, oA, oB, oC, oD, jT, oE int32
	var er, oF, jU, oG, jV, oH, oI, oJ, oK, oL, oM, oN, jW, ab, oO, jX int32
	var oP, oQ, oR, oS, bd, oT, oU, jY, oV, oW, es, oX, jZ, oY, oZ, o0 int32
	var j0, o1, g, o2, I, o3, j1, o4, j2, be, j3, o5, j4, j5, J, j6 int32
	var j7, et, j8, o6, ac, bf, eu, ev, ew, j9, o7, ka, kb, kc, ex, o8 int32
	var o9, pa, pb, pc, pd, kd, pe, pf, ke, ey, pg, ph, ez, pi, kf, kg int32
	var pj, pk, pl, ad, ae, C, kh, ki, kj, kk, kl, km, kn, eA, ko, eB int32
	var kp, kq, eC, kr, ks, kt, ku, eD, eE, eF, eG, kv, kw, eH, kx, ky int32
	var kz, w, eI, kA, pm, kB, pn, po, pp, pq, pr, kC, eJ, eK, kD, ps int32
	var x, pt, kE, pu, pv, pw, kF, px, y, py, kG, pz, bg, pA, pB, bh int32
	var pC, pD, pE, pF, pG, pH, af, K, bi, pI, pJ, kH, kI, bj, pK, kJ int32
	var L, pL, pM, eL, pN, bk, pO, eM, pP, kK, pQ, pR, kL, pS, pT, eN int32
	var kM, eO, pU, bl, pV, kN, kO, pW, kP, pX, pY, pZ, kQ, p0, eP, p1 int32
	var p2, p3, eQ, kR, p4, kS, p5, c int32
	_ = pQ
	l = 0
	kT = m.G0
	N = kT - 16
	m.G0 = N
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kU == l {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kV != 1 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = 8444999
	if bm == eR {
		goto aN
	}
	if bm == 0 {
		goto aO
	}
	bn = bm
	bo = eR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eS != kW {
		goto aQ
	}
	eT = 1
	if eS != 0 {
		bn = bn + eT
		bo = bo + eT
		goto aP
	}
	ag = 1
k:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ag != 0 {
		goto aR
	}
	eY = eU
aS:
	if eY == 0 {
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if kZ != 1 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eZ = 8665854
	if bs == eZ {
		goto aT
	}
	if bs == 0 {
		goto aU
	}
	bt = bs
	bu = eZ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e0 != k0 {
		goto aW
	}
	e1 = 1
	if e0 != 0 {
		bt = bt + e1
		bu = bu + e1
		goto aV
	}
	ai = 1
l:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ai != 0 {
		goto aX
	}
	e6 = e2
aY:
	if e6 == 0 {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k3 != 1 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e7 = 8391365
	if by == e7 {
		goto aZ
	}
	if by == 0 {
		goto a0
	}
	bz = by
	bA = e7
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if e8 != k4 {
		goto a2
	}
	e9 = 1
	if e8 != 0 {
		bz = bz + e9
		bA = bA + e9
		goto a1
	}
	ak = 1
m:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak != 0 {
		goto a3
	}
	fe = fa
a4:
	if fe == 0 {
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k7 != 1 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ff = 8421766
	if bE == ff {
		goto a5
	}
	if bE == 0 {
		goto a6
	}
	bF = bE
	bG = ff
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fg != k8 {
		goto a8
	}
	fh = 1
	if fg != 0 {
		bF = bF + fh
		bG = bG + fh
		goto a7
	}
	am = 1
n:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am != 0 {
		goto a9
	}
	fm = fi
ba:
	if fm == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lb != 1 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = 8679799
	if bK == fn {
		goto bb
	}
	if bK == 0 {
		goto bc
	}
	bL = bK
	bM = fn
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fo != lc {
		goto be
	}
	fp = 1
	if fo != 0 {
		bL = bL + fp
		bM = bM + fp
		goto bd
	}
	ao = 1
o:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ao != 0 {
		goto bf
	}
	fu = fq
bg:
	if fu == 0 {
		goto c
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lf != 1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = 8679810
	if bQ == fv {
		goto bh
	}
	if bQ == 0 {
		goto bi
	}
	bR = bQ
	bS = fv
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw != lg {
		goto bk
	}
	fx = 1
	if fw != 0 {
		bR = bR + fx
		bS = bS + fx
		goto bj
	}
	aq = 1
p:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aq != 0 {
		goto bl
	}
	fC = fy
bm:
	if fC == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lj != 1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = 8620226
	if bW == fD {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	bX = bW
	bY = fD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fE != lk {
		goto bq
	}
	fF = 1
	if fE != 0 {
		bX = bX + fF
		bY = bY + fF
		goto bp
	}
	as = 1
q:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if as != 0 {
		goto br
	}
	fK = fG
bs:
	if fK == 0 {
		goto c
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ln != 1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fL = 8730563
	if b2 == fL {
		goto bt
	}
	if b2 == 0 {
		goto bu
	}
	b3 = b2
	b4 = fL
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fM != lo {
		goto bw
	}
	fN = 1
	if fM != 0 {
		b3 = b3 + fN
		b4 = b4 + fN
		goto bv
	}
	au = 1
r:
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if au != 0 {
		goto bx
	}
	fS = fO
by:
	if fS == 0 {
		goto c
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lr != 1 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fT = 8555779
	if b8 == fT {
		goto bz
	}
	if b8 == 0 {
		goto bA
	}
	b9 = b8
	ca = fT
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if fU != ls {
		goto bC
	}
	fV = 1
	if fU != 0 {
		b9 = b9 + fV
		ca = ca + fV
		goto bB
	}
	aw = 1
s:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aw != 0 {
		goto bD
	}
	f0 = fW
bE:
	if f0 == 0 {
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lv != 1 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f1 = 8654559
	if ce == f1 {
		goto bF
	}
	if ce == 0 {
		goto bG
	}
	cf = ce
	cg = f1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if f2 != lw {
		goto bI
	}
	f3 = 1
	if f2 != 0 {
		cf = cf + f3
		cg = cg + f3
		goto bH
	}
	ay = 1
t:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay != 0 {
		goto bJ
	}
	f8 = f4
bK:
	if f8 == 0 {
		goto c
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lz != 1 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f9 = 8802967
	if ck == f9 {
		goto bL
	}
	if ck == 0 {
		goto bM
	}
	cl = ck
	cm = f9
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ga != lA {
		goto bO
	}
	gb = 1
	if ga != 0 {
		cl = cl + gb
		cm = cm + gb
		goto bN
	}
	aA = 1
u:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aA != 0 {
		goto bP
	}
	gg = gc
bQ:
	if gg == 0 {
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lD != 1 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = 8663963
	if cq == gh {
		goto bR
	}
	if cq == 0 {
		goto bS
	}
	cr = cq
	cs = gh
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if gi != lE {
		goto bU
	}
	gj = 1
	if gi != 0 {
		cr = cr + gj
		cs = cs + gj
		goto bT
	}
	aC = 1
v:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aC != 0 {
		goto bV
	}
	gp = gk
bW:
	if gp == 0 {
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lH != 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gq = 8427159
	if cw == gq {
		goto bX
	}
	if cw == 0 {
		goto bY
	}
	cx = cw
	cy = gq
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gr != lI {
		goto b0
	}
	gs = 1
	if gr != 0 {
		cx = cx + gs
		cy = cy + gs
		goto bZ
	}
	aE = 1
w:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE != 0 {
		goto b1
	}
	gx = gt
b2:
	if gx == 0 {
		goto c
	}
	lL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lL != 1 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gy = 8660649
	if cC == gy {
		goto b3
	}
	if cC == 0 {
		goto b4
	}
	cD = cC
	cE = gy
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gz != lM {
		goto b6
	}
	gA = 1
	if gz != 0 {
		cD = cD + gA
		cE = cE + gA
		goto b5
	}
	aG = 1
x:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG != 0 {
		goto b7
	}
	gF = gB
b8:
	if gF == 0 {
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lP != 1 {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gG = 8654621
	if cI == gG {
		goto b9
	}
	if cI == 0 {
		goto ca
	}
	cJ = cI
	cK = gG
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gH != lQ {
		goto cc
	}
	gI = 1
	if gH != 0 {
		cJ = cJ + gI
		cK = cK + gI
		goto cb
	}
	aI = 1
y:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI != 0 {
		goto cd
	}
	gN = gJ
ce:
	if gN == 0 {
		goto c
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lT != 1 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gO = 8748524
	if cO == gO {
		goto cf
	}
	if cO == 0 {
		goto cg
	}
	cP = cO
	cQ = gO
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if gP != lU {
		goto ci
	}
	gQ = 1
	if gP != 0 {
		cP = cP + gQ
		cQ = cQ + gQ
		goto ch
	}
	aK = 1
z:
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aK != 0 {
		goto cj
	}
	gV = gR
ck:
	if gV == 0 {
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if lX != 1 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gW = 8552323
	if cU == gW {
		goto cl
	}
	if cU == 0 {
		goto cm
	}
	cV = cU
	cW = gW
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if gX != lY {
		goto co
	}
	gY = 1
	if gX != 0 {
		cV = cV + gY
		cW = cW + gY
		goto cn
	}
	aM = 1
A:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aM != 0 {
		goto cp
	}
	g3 = gZ
cq:
	if g3 == 0 {
		goto c
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != 1 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g4 = 8654611
	if c0 == g4 {
		goto cr
	}
	if c0 == 0 {
		goto cs
	}
	c1 = c0
	c2 = g4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if g5 != l4 {
		goto cu
	}
	g6 = 1
	if g5 != 0 {
		c1 = c1 + g6
		c2 = c2 + g6
		goto ct
	}
	aO = 1
B:
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aO != 0 {
		goto cv
	}
	hb = g7
cw:
	if hb == 0 {
		goto c
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l7 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hc = 8746765
	if c6 == hc {
		goto cx
	}
	if c6 == 0 {
		goto cy
	}
	c7 = c6
	c8 = hc
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hd != l8 {
		goto cA
	}
	he = 1
	if hd != 0 {
		c7 = c7 + he
		c8 = c8 + he
		goto cz
	}
	aQ = 1
C:
	if aQ == 0 {
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	hf = 8958035
	if c9 == hf {
		goto cB
	}
	if c9 == 0 {
		goto cC
	}
	da = c9
	db = hf
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if hg != ma {
		goto cE
	}
	hh = 1
	if hg != 0 {
		da = da + hh
		db = db + hh
		goto cD
	}
	aR = 1
D:
	if aR != 0 {
		goto cF
	}
c:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1115, 9032400, mb, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	c = l
b:
	m.G0 = N + 16
	m.StepsLeft = b
	return c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj
	c = p
	goto b
d:
	p4 = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if p4 == 0 {
		goto E
	}
	kS = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1002, 9033487, kS, kS)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto E
cG:
	af = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if K == af {
		eQ = af
		goto au
	}
	m.StepsLeft = b - 1
	bi = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if bi == 0 {
		eQ = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = 12
	pJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if pJ != 0 {
		goto av
	}
	kH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kH == 0 {
		goto aw
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	if kI == 0 {
		goto aw
	}
	bj = kI
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if pK == 1 {
		goto cI
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	if kJ != 0 {
		bj = kJ
		goto cH
	}
aw:
	L = 0
cJ:
	if L == 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	eL = Fn5518(m, L, 8489371)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if eL == 0 {
		goto cL
	}
	kL = eL
cM:
	pS = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pS].(func(*base.Module, int32))(m, kL)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	eN = base.B2i32(eL == 0)
ax:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM | 128
	m.StepsLeft = b - 1
	eO = Fn5738(m, l0, L)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = eO
	if eO == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if bl == 0 {
		goto e
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = pV
	kN = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	if kN == 0 {
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kO == 0 {
		goto e
	}
	pW = *(*int32)(unsafe.Add(a, uint32(kO)+28))
	if pW != 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	kP = Fn5148(m, 10)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(pY)+28)) = kP
	if kP == 0 {
		goto cO
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	kQ = pZ
cP:
	m.StepsLeft = b - 1
	Fn5163(m, kQ, 2976, l0)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
e:
	if eN == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn5521(m, L, 8489371)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
av:
	p3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = p3
	eQ = bi
au:
	kR = eQ
cQ:
	c = kR
	goto b
cR:
	m.StepsLeft = b - 1
	pG = Fn5785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	c = pG
	goto b
cS:
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aT
	goto d
cT:
	m.StepsLeft = b - 1
	pE = Fn5781(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	c = pE
	goto b
cF:
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pw == 0 {
		goto cU
	}
	m.StepsLeft = b - 1
	y = Fn5785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if y == 0 {
		goto cV
	}
	kG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if kG == 0 {
		goto F
	}
	pz = *(*int32)(unsafe.Add(a, uint32(kG)+32))
	if pz == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	bg = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if bg == 0 {
		goto F
	}
	pB = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = pB
	*(*int32)(unsafe.Add(a, uint32(bg))) = 18
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bg
F:
	m.StepsLeft = b - 1
	bh = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if bh == 0 {
		c = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 3
	pD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = pD
	c = y
	goto b
cW:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o0 == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	g = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if g == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
	m.StepsLeft = b - 1
	I = Fn5518(m, l1, 8696541)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if I == 0 {
		goto cZ
	}
	j2 = 0
	if I == j2 {
		goto G
	}
	be = j2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = I + be
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	j4 = o5 - 9
	j5 = 0
	if base.B2i32(23 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&8388627 == j5) == j5 {
		goto c1
	}
	if be == 0 {
		goto c2
	}
	ac = I
	bf = j3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	switch eu {
	case 0:
		ex = ac
		goto H
	default:
		ka = eu
		kb = bf
	case 9, 10, 13, 32:
		goto c4
	}
c5:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ka)
	kc = 1
	ac = ac + kc
	bf = kb + kc
	goto c3
c6:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = es
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	jZ = Fn5742(m, l0, oX)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if es != 0 {
		goto c7
	}
c8:
	if jZ == 0 {
		c = l
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(jZ)+12))
	c = oZ
	goto b
c9:
	m.StepsLeft = b - 1
	bd = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if bd == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if oU == 0 {
		c = bd
		goto b
	}
	jY = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1055, 9020387, jY, jY)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	c = bd
	goto b
db:
	m.StepsLeft = b - 1
	ab = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if ab == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if jX == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	oR = Fn5780(m, l0, jX, 0)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = oR
	c = ab
	goto b
de:
	m.StepsLeft = b - 1
	d = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	if d == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	m.StepsLeft = b - 1
	t = Fn5518(m, l1, 8686675)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if t == 0 {
		goto dg
	}
	jj = 0
	if t == jj {
		goto I
	}
	bb = jj
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = t + bb
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	jl = oc - 9
	jm = 0
	if base.B2i32(23 < uint32(jl))|base.B2i32(int32(1)<<(uint(jl)%32)&8388627 == jm) == jm {
		goto di
	}
	if bb == 0 {
		goto dj
	}
	Y = t
	bc = jk
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch d9 {
	case 0:
		ec = Y
		goto J
	default:
		jr = d9
		js = bc
	case 9, 10, 13, 32:
		goto dl
	}
dm:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(jr)
	jt = 1
	Y = Y + jt
	bc = js + jt
	goto dk
dn:
	m.StepsLeft = b - 1
	n = Fn5518(m, l1, 8686675)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if n == 0 {
		goto do
	}
	ic = 0
	if n == ic {
		goto K
	}
	aY = ic
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = n + aY
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	ie = no - 9
	ig = 0
	if base.B2i32(23 < uint32(ie))|base.B2i32(int32(1)<<(uint(ie)%32)&8388627 == ig) == ig {
		goto dq
	}
	if aY == 0 {
		goto dr
	}
	V = n
	aZ = id
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch dx {
	case 0:
		dA = V
		goto L
	default:
		il = dx
		im = aZ
	case 9, 10, 13, 32:
		goto dt
	}
du:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(il)
	in = 1
	V = V + in
	aZ = im + in
	goto ds
dv:
	m.StepsLeft = b - 1
	h = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if h == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 11
	m.StepsLeft = b - 1
	E = Fn5518(m, l1, 8696541)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	if E == 0 {
		goto dx
	}
	hy = 0
	if E == hy {
		goto M
	}
	aW = hy
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = E + aW
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = mU - 9
	hB = 0
	if base.B2i32(23 < uint32(hA))|base.B2i32(int32(1)<<(uint(hA)%32)&8388627 == hB) == hB {
		goto dz
	}
	if aW == 0 {
		goto dA
	}
	S = E
	aX = hz
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	switch de {
	case 0:
		dh = S
		goto N
	default:
		hG = de
		hH = aX
	case 9, 10, 13, 32:
		goto dC
	}
dD:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hG)
	hI = 1
	S = S + hI
	aX = hH + hI
	goto dB
dE:
	m.StepsLeft = b - 1
	R = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if R == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 18
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hw == 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	mP = Fn5780(m, l0, hw, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = mP
	c = R
	goto b
dH:
	m.StepsLeft = b - 1
	D = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if D == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 17
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hv == 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	m.StepsLeft = b - 1
	mK = Fn5780(m, l0, hv, 0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = mK
	c = D
	goto b
dK:
	m.StepsLeft = b - 1
	Q = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if Q == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 14
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hu == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	mF = Fn5780(m, l0, hu, 1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = mF
	c = Q
	goto b
dN:
	m.StepsLeft = b - 1
	P = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if P == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 16
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ht == 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	mA = Fn5780(m, l0, ht, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = mA
	c = P
	goto b
dQ:
	m.StepsLeft = b - 1
	O = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if O == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 15
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hs == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	mv = Fn5780(m, l0, hs, 1)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = mv
	c = O
	goto b
dT:
	m.StepsLeft = b - 1
	aV = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if aV == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 3
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mq == 0 {
		c = aV
		goto b
	}
	hr = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1109, 9037867, hr, hr)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	c = aV
	goto b
dV:
	m.StepsLeft = b - 1
	aU = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if aU == 0 {
		goto dW
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	mn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if mn == hp {
		c = aU
		goto b
	}
	hq = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1025, 9037842, hq, hq)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	c = aU
	goto b
dX:
	m.StepsLeft = b - 1
	p = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if p == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 9
	me = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = me
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS == 0 {
		goto dZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = hj | 1
	m.StepsLeft = b - 1
	mg = Fn5783(m, l0, aS, p)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if mg != 0 {
		goto d0
	}
	dc = aS
d1:
	m.StepsLeft = b - 1
	aT = Fn5782(m, l0, dc)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if aT == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	hl = mj + 1
	if 21 < uint32(hl) {
		goto d
	}
	hm = int32(1) << (uint(hl) % 32)
	if hm&2097014 != 0 {
		goto cS
	}
	if hm&2097288 != 0 {
		goto d2
	}
	ho = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1005, 9035803, ho, ho)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto d
aN:
	ag = 1
	goto k
aO:
	ag = 0
	goto k
aQ:
	ag = 0
	goto k
aR:
	bp = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	eV = 8958035
	if bp == eV {
		goto d3
	}
	if bp == 0 {
		goto d4
	}
	bq = bp
	br = eV
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eW != kX {
		goto d6
	}
	eX = 1
	if eW != 0 {
		bq = bq + eX
		br = br + eX
		goto d5
	}
	ah = 1
O:
	if ah != 0 {
		goto cT
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	eY = kY
	goto aS
d3:
	ah = 1
	goto O
d4:
	ah = 0
	goto O
d6:
	ah = 0
	goto O
aT:
	ai = 1
	goto l
aU:
	ai = 0
	goto l
aW:
	ai = 0
	goto l
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = 8958035
	if bv == e3 {
		goto d7
	}
	if bv == 0 {
		goto d8
	}
	bw = bv
	bx = e3
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if e4 != k1 {
		goto ea
	}
	e5 = 1
	if e4 != 0 {
		bw = bw + e5
		bx = bx + e5
		goto d9
	}
	aj = 1
P:
	if aj != 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e6 = k2
	goto aY
d7:
	aj = 1
	goto P
d8:
	aj = 0
	goto P
ea:
	aj = 0
	goto P
aZ:
	ak = 1
	goto m
a0:
	ak = 0
	goto m
a2:
	ak = 0
	goto m
a3:
	bB = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	fb = 8958035
	if bB == fb {
		goto eb
	}
	if bB == 0 {
		goto ec
	}
	bC = bB
	bD = fb
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if fc != k5 {
		goto ee
	}
	fd = 1
	if fc != 0 {
		bC = bC + fd
		bD = bD + fd
		goto ed
	}
	al = 1
Q:
	if al != 0 {
		goto dV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fe = k6
	goto a4
eb:
	al = 1
	goto Q
ec:
	al = 0
	goto Q
ee:
	al = 0
	goto Q
a5:
	am = 1
	goto n
a6:
	am = 0
	goto n
a8:
	am = 0
	goto n
a9:
	bH = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	fj = 8958035
	if bH == fj {
		goto ef
	}
	if bH == 0 {
		goto eg
	}
	bI = bH
	bJ = fj
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fk != k9 {
		goto ei
	}
	fl = 1
	if fk != 0 {
		bI = bI + fl
		bJ = bJ + fl
		goto eh
	}
	an = 1
R:
	if an != 0 {
		goto dT
	}
	la = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fm = la
	goto ba
ef:
	an = 1
	goto R
eg:
	an = 0
	goto R
ei:
	an = 0
	goto R
bb:
	ao = 1
	goto o
bc:
	ao = 0
	goto o
be:
	ao = 0
	goto o
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	fr = 8958035
	if bN == fr {
		goto ej
	}
	if bN == 0 {
		goto ek
	}
	bO = bN
	bP = fr
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if fs != ld {
		goto em
	}
	ft = 1
	if fs != 0 {
		bO = bO + ft
		bP = bP + ft
		goto el
	}
	ap = 1
S:
	if ap != 0 {
		goto dQ
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fu = le
	goto bg
ej:
	ap = 1
	goto S
ek:
	ap = 0
	goto S
em:
	ap = 0
	goto S
bh:
	aq = 1
	goto p
bi:
	aq = 0
	goto p
bk:
	aq = 0
	goto p
bl:
	bT = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	fz = 8958035
	if bT == fz {
		goto en
	}
	if bT == 0 {
		goto eo
	}
	bU = bT
	bV = fz
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if fA != lh {
		goto eq
	}
	fB = 1
	if fA != 0 {
		bU = bU + fB
		bV = bV + fB
		goto ep
	}
	ar = 1
T:
	if ar != 0 {
		goto dN
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fC = li
	goto bm
en:
	ar = 1
	goto T
eo:
	ar = 0
	goto T
eq:
	ar = 0
	goto T
bn:
	as = 1
	goto q
bo:
	as = 0
	goto q
bq:
	as = 0
	goto q
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fH = 8958035
	if bZ == fH {
		goto er
	}
	if bZ == 0 {
		goto es
	}
	b0 = bZ
	b1 = fH
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fI != ll {
		goto eu
	}
	fJ = 1
	if fI != 0 {
		b0 = b0 + fJ
		b1 = b1 + fJ
		goto et
	}
	at = 1
U:
	if at != 0 {
		goto dK
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fK = lm
	goto bs
er:
	at = 1
	goto U
es:
	at = 0
	goto U
eu:
	at = 0
	goto U
bt:
	au = 1
	goto r
bu:
	au = 0
	goto r
bw:
	au = 0
	goto r
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	fP = 8958035
	if b5 == fP {
		goto ev
	}
	if b5 == 0 {
		goto ew
	}
	b6 = b5
	b7 = fP
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fQ != lp {
		goto ey
	}
	fR = 1
	if fQ != 0 {
		b6 = b6 + fR
		b7 = b7 + fR
		goto ex
	}
	av = 1
V:
	if av != 0 {
		goto dH
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fS = lq
	goto by
ev:
	av = 1
	goto V
ew:
	av = 0
	goto V
ey:
	av = 0
	goto V
bz:
	aw = 1
	goto s
bA:
	aw = 0
	goto s
bC:
	aw = 0
	goto s
bD:
	cb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = 8958035
	if cb == fX {
		goto ez
	}
	if cb == 0 {
		goto eA
	}
	cc = cb
	cd = fX
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fY != lt {
		goto eC
	}
	fZ = 1
	if fY != 0 {
		cc = cc + fZ
		cd = cd + fZ
		goto eB
	}
	ax = 1
W:
	if ax != 0 {
		goto dE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f0 = lu
	goto bE
ez:
	ax = 1
	goto W
eA:
	ax = 0
	goto W
eC:
	ax = 0
	goto W
bF:
	ay = 1
	goto t
bG:
	ay = 0
	goto t
bI:
	ay = 0
	goto t
bJ:
	ch = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = 8958035
	if ch == f5 {
		goto eD
	}
	if ch == 0 {
		goto eE
	}
	ci = ch
	cj = f5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if f6 != lx {
		goto eG
	}
	f7 = 1
	if f6 != 0 {
		ci = ci + f7
		cj = cj + f7
		goto eF
	}
	az = 1
X:
	if az != 0 {
		goto dv
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f8 = ly
	goto bK
eD:
	az = 1
	goto X
eE:
	az = 0
	goto X
eG:
	az = 0
	goto X
bL:
	aA = 1
	goto u
bM:
	aA = 0
	goto u
bO:
	aA = 0
	goto u
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	gd = 8958035
	if cn == gd {
		goto eH
	}
	if cn == 0 {
		goto eI
	}
	co = cn
	cp = gd
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if ge != lB {
		goto eK
	}
	gf = 1
	if ge != 0 {
		co = co + gf
		cp = cp + gf
		goto eJ
	}
	aB = 1
Y:
	if aB != 0 {
		goto dn
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gg = lC
	goto bQ
eH:
	aB = 1
	goto Y
eI:
	aB = 0
	goto Y
eK:
	aB = 0
	goto Y
bR:
	aC = 1
	goto v
bS:
	aC = 0
	goto v
bU:
	aC = 0
	goto v
bV:
	ct = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	gl = 8958035
	if ct == gl {
		goto eL
	}
	if ct == 0 {
		goto eM
	}
	cu = ct
	cv = gl
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm != lF {
		goto eO
	}
	gn = 1
	if gm != 0 {
		cu = cu + gn
		cv = cv + gn
		goto eN
	}
	aD = 1
Z:
	if aD != 0 {
		goto de
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gp = lG
	goto bW
eL:
	aD = 1
	goto Z
eM:
	aD = 0
	goto Z
eO:
	aD = 0
	goto Z
bX:
	aE = 1
	goto w
bY:
	aE = 0
	goto w
b0:
	aE = 0
	goto w
b1:
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gu = 8958035
	if cz == gu {
		goto eP
	}
	if cz == 0 {
		goto eQ
	}
	cA = cz
	cB = gu
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gv != lJ {
		goto eS
	}
	gw = 1
	if gv != 0 {
		cA = cA + gw
		cB = cB + gw
		goto eR
	}
	aF = 1
aa:
	if aF != 0 {
		goto db
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gx = lK
	goto b2
eP:
	aF = 1
	goto aa
eQ:
	aF = 0
	goto aa
eS:
	aF = 0
	goto aa
b3:
	aG = 1
	goto x
b4:
	aG = 0
	goto x
b6:
	aG = 0
	goto x
b7:
	cF = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	gC = 8958035
	if cF == gC {
		goto eT
	}
	if cF == 0 {
		goto eU
	}
	cG = cF
	cH = gC
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gD != lN {
		goto eW
	}
	gE = 1
	if gD != 0 {
		cG = cG + gE
		cH = cH + gE
		goto eV
	}
	aH = 1
ab:
	if aH != 0 {
		goto cR
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gF = lO
	goto b8
eT:
	aH = 1
	goto ab
eU:
	aH = 0
	goto ab
eW:
	aH = 0
	goto ab
b9:
	aI = 1
	goto y
ca:
	aI = 0
	goto y
cc:
	aI = 0
	goto y
cd:
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gK = 8958035
	if cL == gK {
		goto eX
	}
	if cL == 0 {
		goto eY
	}
	cM = cL
	cN = gK
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gL != lR {
		goto e0
	}
	gM = 1
	if gL != 0 {
		cM = cM + gM
		cN = cN + gM
		goto eZ
	}
	aJ = 1
ac:
	if aJ != 0 {
		goto cG
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gN = lS
	goto ce
eX:
	aJ = 1
	goto ac
eY:
	aJ = 0
	goto ac
e0:
	aJ = 0
	goto ac
cf:
	aK = 1
	goto z
cg:
	aK = 0
	goto z
ci:
	aK = 0
	goto z
cj:
	cR = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	gS = 8958035
	if cR == gS {
		goto e1
	}
	if cR == 0 {
		goto e2
	}
	cS = cR
	cT = gS
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if gT != lV {
		goto e4
	}
	gU = 1
	if gT != 0 {
		cS = cS + gU
		cT = cT + gU
		goto e3
	}
	aL = 1
ad:
	if aL != 0 {
		goto c9
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	gV = lW
	goto ck
e1:
	aL = 1
	goto ad
e2:
	aL = 0
	goto ad
e4:
	aL = 0
	goto ad
cl:
	aM = 1
	goto A
cm:
	aM = 0
	goto A
co:
	aM = 0
	goto A
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	g0 = 8958035
	if cX == g0 {
		goto e5
	}
	if cX == 0 {
		goto e6
	}
	cY = cX
	cZ = g0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if g1 != lZ {
		goto e8
	}
	g2 = 1
	if g1 != 0 {
		cY = cY + g2
		cZ = cZ + g2
		goto e7
	}
	aN = 1
ae:
	if aN != 0 {
		goto c6
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g3 = l2
	goto cq
e5:
	aN = 1
	goto ae
e6:
	aN = 0
	goto ae
e8:
	aN = 0
	goto ae
cr:
	aO = 1
	goto B
cs:
	aO = 0
	goto B
cu:
	aO = 0
	goto B
cv:
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = 8958035
	if c3 == g8 {
		goto e9
	}
	if c3 == 0 {
		goto fa
	}
	c4 = c3
	c5 = g8
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if g9 != l5 {
		goto fc
	}
	ha = 1
	if g9 != 0 {
		c4 = c4 + ha
		c5 = c5 + ha
		goto fb
	}
	aP = 1
af:
	if aP != 0 {
		goto cW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = l6
	goto cw
e9:
	aP = 1
	goto af
fa:
	aP = 0
	goto af
fc:
	aP = 0
	goto af
cx:
	aQ = 1
	goto C
cy:
	aQ = 0
	goto C
cA:
	aQ = 0
	goto C
cB:
	aR = 1
	goto D
cC:
	aR = 0
	goto D
cE:
	aR = 0
	goto D
a:
	m.StepsLeft = b
	return 0
dY:
	c = 0
	goto b
dZ:
	hi = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1004, 9033276, hi, hi)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	c = p
	goto b
d0:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if hk == 0 {
		goto E
	}
	dc = hk
	goto d1
d2:
	hn = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1003, 9023030, hn, hn)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto d
dW:
	c = 0
	goto b
dU:
	c = 0
	goto b
dR:
	c = 0
	goto b
dS:
	mt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, mt, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	c = O
	goto b
dO:
	c = 0
	goto b
dP:
	my = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, my, 0)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	c = P
	goto b
dL:
	c = 0
	goto b
dM:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, mD, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	c = Q
	goto b
dI:
	c = 0
	goto b
dJ:
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, mI, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c = D
	goto b
dF:
	c = 0
	goto b
dG:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, mN, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	c = R
	goto b
dw:
	c = 0
	goto b
ag:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if m2 != 0 {
		goto fd
	}
fe:
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hK = *(*int32)(unsafe.Add(a, uint32(m4)+28))
	if hK != 0 {
		hL = hK
		goto ay
	}
	m.StepsLeft = b - 1
	di = Fn5148(m, 10)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(m6)+28)) = di
	if di != 0 {
		hL = di
		goto ay
	}
	dj = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1098, 9034053, dj, dj)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c = dj
	goto b
dx:
	hx = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1102, 9036920, hx, hx)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto ag
ff:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	mZ = Fn24003(m, mY, 0, 1)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		goto ag
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1100, 9037330, m0, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto ag
M:
	goto ff
dz:
	aW = aW + 1
	goto dy
N:
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mX)
	goto M
dA:
	F = E
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch hC {
	case 0:
		goto M
	default:
	case 9, 10, 13, 32:
		goto fg
	}
	F = F + 1
	goto az
fg:
	hD = hC
	dd = F
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch hD & 255 {
	case 0:
		dh = F
		goto N
	default:
	case 9, 10, 13, 32:
		goto fi
	}
	F = dd
	goto az
fi:
	hE = dd + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hD = mV
	dd = hE
	goto fh
dC:
	df = de
	dg = aX
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch df & 255 {
	case 0:
		dh = S
		goto N
	default:
		hG = df
		hH = dg
		goto dD
	case 9, 10, 13, 32:
	}
	hF = dg + 1
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	df = mW
	dg = hF
	goto fj
fd:
	hJ = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1103, 9020437, hJ, hJ)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto fe
ay:
	m8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	m9 = Fn5157(m, hL, m8, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if 0 <= m9 {
		c = h
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(nb)+28))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = 0
	if base.B2i32(T == z)|base.B2i32(U == z) != 0 {
		r = z
		goto f
	}
	hM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hM == 0 {
		r = z
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hO = base.I32_rotl(hN, int32(15))
	hP = hN ^ 15104
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if hQ != 0 {
		goto fk
	}
	dm = hP
	hW = hO
fl:
	hX = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = dm * 81
	hZ = 7
	dn = 5
	do = base.I32_rotl(hY+base.I32_rotl(hW+dm*9, hZ)*dn, hZ) * dn
	dp = do ^ hY + base.I32_rotl(do, int32(14))
	dq = dp ^ do + base.I32_rotl(dp, int32(26))
	h0 = dq ^ dp + base.I32_rotl(dq, dn)
	h1 = h0 ^ dq + base.I32_rotl(h0, int32(24))
	dr = hM - 1
	h2 = h1 & dr
	h3 = hX + h2*20
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if h4 == 0 {
		r = z
		goto f
	}
	q = h3
	ds = 0
	h5 = h4
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h5 != h1|-2147483648 {
		goto ah
	}
	nc = *(*int32)(unsafe.Add(a, uint32(T)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(nc == 0)|base.B2i32(h6 != U) != 0 {
		goto aA
	}
	nd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nd != 0 {
		goto aA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ne == 0 {
		goto aB
	}
aA:
	m.StepsLeft = b - 1
	nf = Fn23706(m, h6, U)
	a = m.M
	b = m.StepsLeft
	if nf != 0 {
		goto ah
	}
	ng = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ng != 0 {
		goto ah
	}
	nh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if nh == 0 {
		goto aB
	}
ah:
	h7 = ds + (h2 + 1)
	if h7&dr != 0 {
		goto fn
	}
	dt = hX
fo:
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == 0 {
		r = z
		goto f
	}
	h8 = ds + 1
	if uint32(h8) <= uint32((h7-du)&dr) {
		q = dt
		ds = h8
		h5 = du
		goto fm
	}
	r = z
f:
	if r == 0 {
		goto fp
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = nl
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = h
	c = h
	goto b
fk:
	hR = hQ
	hS = hP
	dk = U + 1
	hT = hO
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = (hS + hR&255) * 9
	hU = base.I32_rotl(dl+hT, int32(7)) * 5
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hV != 0 {
		hR = hV
		hS = dl
		dk = dk + 1
		hT = hU
		goto fq
	}
	dm = dl
	hW = hU
	goto fl
fr:
	ni = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = ni
	goto f
aB:
	goto fr
fn:
	dt = q + 20
	goto fo
fp:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h9 != 0 {
		goto fs
	}
	dv = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1098, 9025259, dv, dv)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = dv
	goto b
fs:
	ia = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1098, 9054579, h9, ia)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	c = ia
	goto b
do:
	ib = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1110, 9036454, ib, ib)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	c = l
	goto b
ft:
	m.StepsLeft = b - 1
	ns = Fn24003(m, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	if ns != 0 {
		goto fu
	}
fv:
	m.StepsLeft = b - 1
	io = Fn5784(m, l1)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if io == 0 {
		goto fw
	}
	e = io
fx:
	m.StepsLeft = b - 1
	f = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if f == 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	A = 0
	if base.B2i32(W == A)|base.B2i32(e == A) != 0 {
		o = A
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip == 0 {
		o = A
		goto g
	}
	iq = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ir = base.I32_rotl(iq, int32(15))
	is = iq ^ 15104
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if it != 0 {
		goto fz
	}
	dD = is
	iz = ir
fA:
	iA = *(*int32)(unsafe.Add(a, uint32(W)))
	iB = dD * 81
	iC = 7
	dE = 5
	dF = base.I32_rotl(iB+base.I32_rotl(iz+dD*9, iC)*dE, iC) * dE
	dG = dF ^ iB + base.I32_rotl(dF, int32(14))
	dH = dG ^ dF + base.I32_rotl(dG, int32(26))
	iD = dH ^ dG + base.I32_rotl(dH, dE)
	iE = iD ^ dH + base.I32_rotl(iD, int32(24))
	dI = ip - 1
	iF = iE & dI
	iG = iA + iF*20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if iH == 0 {
		o = A
		goto g
	}
	s = iG
	dJ = 0
	iI = iH
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iI != iE|-2147483648 {
		goto ai
	}
	nC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(nC == 0)|base.B2i32(iJ != e) != 0 {
		goto aC
	}
	nD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nD != 0 {
		goto aC
	}
	nE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nE == 0 {
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	nF = Fn23706(m, iJ, e)
	a = m.M
	b = m.StepsLeft
	if nF != 0 {
		goto ai
	}
	nG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nG != 0 {
		goto ai
	}
	nH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if nH == 0 {
		goto aD
	}
ai:
	iK = dJ + (iF + 1)
	if iK&dI != 0 {
		goto fC
	}
	dK = iA
fD:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if dL == 0 {
		o = A
		goto g
	}
	iL = dJ + 1
	if uint32(iL) <= uint32((iK-dL)&dI) {
		s = dK
		dJ = iL
		iI = dL
		goto fB
	}
	o = A
g:
	if o == 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	iM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iM == 0 {
		goto fF
	}
	nL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nN = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, nL, nM)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if nN != 1 {
		goto fG
	}
	iN = 8501376
	if e == iN {
		goto fH
	}
	if e == 0 {
		goto fI
	}
	dM = e
	dN = iN
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iO != nR {
		goto fK
	}
	iP = 1
	if iO != 0 {
		dM = dM + iP
		dN = dN + iP
		goto fJ
	}
	a0 = 1
aj:
	if a0 == 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iQ = 8871018
	if dO == iQ {
		goto fL
	}
	if dO == 0 {
		goto fM
	}
	dP = dO
	dQ = iQ
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if iR != nS {
		goto fO
	}
	iS = 1
	if iR != 0 {
		dP = dP + iS
		dQ = dQ + iS
		goto fN
	}
	a1 = 1
ak:
	if a1 == 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
h:
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if iW == 0 {
		c = f
		goto b
	}
	i = iW
	X = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iX = 8610534
	if dU == iX {
		goto fS
	}
	if dU == 0 {
		goto fT
	}
	dV = dU
	dW = iX
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iY != nU {
		goto fV
	}
	iZ = 1
	if iY != 0 {
		dV = dV + iZ
		dW = dW + iZ
		goto fU
	}
	a3 = 1
al:
	if a3 != 0 {
		goto fW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jb = 8434428
	if d3 == jb {
		goto fX
	}
	if d3 == 0 {
		goto fY
	}
	d4 = d3
	d5 = jb
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if jc != n4 {
		goto f0
	}
	jd = 1
	if jc != 0 {
		d4 = d4 + jd
		d5 = d5 + jd
		goto fZ
	}
	a7 = 1
am:
	if a7 != 0 {
		goto f1
	}
	d7 = i
f2:
	n8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, d7, 1009, 9027721, n8, 0)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	c = f
	goto b
K:
	goto ft
dq:
	aY = aY + 1
	goto dp
L:
	nr = 0
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(nr)
	goto K
dr:
	G = n
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ih {
	case 0:
		goto K
	default:
	case 9, 10, 13, 32:
		goto f3
	}
	G = G + 1
	goto aE
f3:
	ii = ih
	dw = G
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ii & 255 {
	case 0:
		dA = G
		goto L
	default:
	case 9, 10, 13, 32:
		goto f5
	}
	G = dw
	goto aE
f5:
	ij = dw + 1
	np = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	ii = np
	dw = ij
	goto f4
dt:
	dy = dx
	dz = aZ
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch dy & 255 {
	case 0:
		dA = V
		goto L
	default:
		il = dy
		im = dz
		goto du
	case 9, 10, 13, 32:
	}
	ik = dz + 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	dy = nq
	dz = ik
	goto f6
fu:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1112, 9037258, n, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto fv
fw:
	m.StepsLeft = b - 1
	nv = Fn5074(m, 8958035)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	e = nv
	goto fx
fy:
	ny = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ny].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nA].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	c = 0
	goto b
fz:
	iu = it
	iv = is
	dB = e + 1
	iw = ir
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = (iv + iu&255) * 9
	ix = base.I32_rotl(dC+iw, int32(7)) * 5
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if iy != 0 {
		iu = iy
		iv = dC
		dB = dB + 1
		iw = ix
		goto f7
	}
	dD = dC
	iz = ix
	goto fA
f8:
	nI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	o = nI
	goto g
aD:
	goto f8
fC:
	dK = s + 20
	goto fD
fE:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1116, 9054540, e, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto h
fF:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1026, 9055272, e, 0)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	goto h
fG:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1111, 9054486, nP, e)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto h
fH:
	a0 = 1
	goto aj
fI:
	a0 = 0
	goto aj
fK:
	a0 = 0
	goto aj
fL:
	a1 = 1
	goto ak
fM:
	a1 = 0
	goto ak
fO:
	a1 = 0
	goto ak
fP:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iT = 8836753
	if dR == iT {
		goto f9
	}
	if dR == 0 {
		goto ga
	}
	dS = dR
	dT = iT
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if iU != nT {
		goto gc
	}
	iV = 1
	if iU != 0 {
		dS = dS + iV
		dT = dT + iV
		goto gb
	}
	a2 = 1
an:
	if a2 == 0 {
		goto h
	}
	goto fQ
f9:
	a2 = 1
	goto an
ga:
	a2 = 0
	goto an
gc:
	a2 = 0
	goto an
fS:
	a3 = 1
	goto al
fT:
	a3 = 0
	goto al
fV:
	a3 = 0
	goto al
fW:
	i0 = 8958035
	if e == i0 {
		goto gd
	}
	if e == 0 {
		goto ge
	}
	dX = e
	dY = i0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if i1 != nV {
		goto gg
	}
	i2 = 1
	if i1 != 0 {
		dX = dX + i2
		dY = dY + i2
		goto gf
	}
	a4 = 1
ao:
	if a4 != 0 {
		goto gh
	}
	m.StepsLeft = b - 1
	B = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if B != 0 {
		goto gi
	}
	i9 = X
gj:
	n3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d2 = n3
	ja = i9
gk:
	if d2 != 0 {
		i = d2
		X = ja
		goto fR
	}
	c = f
	goto b
gd:
	a4 = 1
	goto ao
ge:
	a4 = 0
	goto ao
gg:
	a4 = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1058, 9025209, e, 0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	i3 = i
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i3)+24))
	if a5 == 0 {
		c = f
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	i4 = 8610534
	if dZ == i4 {
		goto gm
	}
	if dZ == 0 {
		goto gn
	}
	d0 = dZ
	d1 = i4
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if i5 != nX {
		goto gq
	}
	i6 = 1
	if i5 != 0 {
		d0 = d0 + i6
		d1 = d1 + i6
		goto gp
	}
	a6 = 1
ap:
	if a6 != 0 {
		i3 = a5
		goto gl
	}
	d2 = a5
	ja = X
	goto gk
gm:
	a6 = 1
	goto ap
gn:
	a6 = 0
	goto ap
gq:
	a6 = 0
	goto ap
gi:
	*(*int32)(unsafe.Add(a, uint32(B))) = 6
	m.StepsLeft = b - 1
	i7 = Fn5518(m, i, 8696541)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i7
	if i7 == 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	n1 = Fn5489(m, i)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n1
	if X == 0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = B
gu:
	i9 = B
	goto gj
gr:
	i8 = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1059, 9036901, i8, i8)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto gs
gt:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	goto gu
fX:
	a7 = 1
	goto am
fY:
	a7 = 0
	goto am
f0:
	a7 = 0
	goto am
f1:
	m.StepsLeft = b - 1
	a8 = Fn5740(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if a8 == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	je = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if je == 0 {
		goto gv
	}
	d6 = je
	a9 = 0
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ba = Fn5782(m, l0, d6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if ba != 0 {
		goto gx
	}
	jg = a9
gy:
	jh = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if jh != 0 {
		d6 = jh
		a9 = jg
		goto gw
	}
gz:
	ji = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ji == 0 {
		c = f
		goto b
	}
	d7 = ji
	goto f2
gv:
	jf = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, i, 1030, 9022849, jf, jf)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto gz
gx:
	if a9 == 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = ba
gB:
	jg = ba
	goto gy
gA:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = ba
	goto gB
df:
	c = 0
	goto b
aq:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eq == 0 {
		goto gC
	}
	oC = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if uint32(oC-3) <= 1 {
		goto gD
	}
gE:
	jT = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1108, 9022670, jT, jT)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	c = d
	goto b
dg:
	aa = 0
	ep = l
	goto aq
gF:
	m.StepsLeft = b - 1
	og = Fn24003(m, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	if og != 0 {
		goto gG
	}
gH:
	m.StepsLeft = b - 1
	ju = Fn5784(m, l1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if ju == 0 {
		goto gI
	}
	j = ju
gJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	if base.B2i32(Z == u)|base.B2i32(j == u) != 0 {
		k = u
		goto i
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if jv == 0 {
		k = u
		goto i
	}
	jw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jx = base.I32_rotl(jw, int32(15))
	jy = jw ^ 15104
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if jz != 0 {
		goto gK
	}
	ef = jy
	jF = jx
gL:
	jG = *(*int32)(unsafe.Add(a, uint32(Z)))
	jH = ef * 81
	jI = 7
	eg = 5
	eh = base.I32_rotl(jH+base.I32_rotl(jF+ef*9, jI)*eg, jI) * eg
	ei = eh ^ jH + base.I32_rotl(eh, int32(14))
	ej = ei ^ eh + base.I32_rotl(ei, int32(26))
	jJ = ej ^ ei + base.I32_rotl(ej, eg)
	jK = jJ ^ ej + base.I32_rotl(jJ, int32(24))
	ek = jv - 1
	jL = jK & ek
	jM = jG + jL*20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	if jN == 0 {
		k = u
		goto i
	}
	v = jM
	el = 0
	jO = jN
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jO != jK|-2147483648 {
		goto ar
	}
	ol = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.B2i32(ol == 0)|base.B2i32(jP != j) != 0 {
		goto aF
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if om != 0 {
		goto aF
	}
	on = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if on == 0 {
		goto aG
	}
aF:
	m.StepsLeft = b - 1
	oo = Fn23706(m, jP, j)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		goto ar
	}
	op = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if op != 0 {
		goto ar
	}
	oq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if oq == 0 {
		goto aG
	}
ar:
	jQ = el + (jL + 1)
	if jQ&ek != 0 {
		goto gN
	}
	em = jG
gO:
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		k = u
		goto i
	}
	jR = el + 1
	if uint32(jR) <= uint32((jQ-en)&ek) {
		v = em
		el = jR
		jO = en
		goto gM
	}
	k = u
i:
	if k == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	jS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jS == 0 {
		goto gQ
	}
	ou = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	ow = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ou, ov)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow == 1 {
		eo = 1
		goto aH
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1111, 9054486, oy, j)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	eo = 0
aH:
	aa = k
	ep = eo
	goto aq
I:
	goto gF
di:
	bb = bb + 1
	goto dh
J:
	of = 0
	*(*uint8)(unsafe.Add(a, uint32(ec))) = uint8(of)
	goto I
dj:
	H = t
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch jn {
	case 0:
		goto I
	default:
	case 9, 10, 13, 32:
		goto gR
	}
	H = H + 1
	goto aI
gR:
	jo = jn
	d8 = H
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch jo & 255 {
	case 0:
		ec = H
		goto J
	default:
	case 9, 10, 13, 32:
		goto gT
	}
	H = d8
	goto aI
gT:
	jp = d8 + 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	jo = od
	d8 = jp
	goto gS
dl:
	ea = d9
	eb = bc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ea & 255 {
	case 0:
		ec = Y
		goto J
	default:
		jr = ea
		js = eb
		goto dm
	case 9, 10, 13, 32:
	}
	jq = eb + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	ea = oe
	eb = jq
	goto gU
gG:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1112, 9037224, t, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto gH
gI:
	m.StepsLeft = b - 1
	oj = Fn5074(m, 8958035)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	j = oj
	goto gJ
gK:
	jA = jz
	jB = jy
	ed = j + 1
	jC = jx
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = (jB + jA&255) * 9
	jD = base.I32_rotl(ee+jC, int32(7)) * 5
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if jE != 0 {
		jA = jE
		jB = ee
		ed = ed + 1
		jC = jD
		goto gV
	}
	ef = ee
	jF = jD
	goto gL
gW:
	or = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = or
	goto i
aG:
	goto gW
gN:
	em = v + 20
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1116, 9054540, j, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aa = u
	ep = l
	goto aq
gQ:
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1026, 9055272, j, 0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	eo = l
	goto aH
gC:
	m.StepsLeft = b - 1
	oA = Fn5074(m, 9059171)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oA
	c = d
	goto b
gX:
	m.StepsLeft = b - 1
	er = Fn5489(m, l1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = er
	if er == 0 {
		goto gY
	}
	if aa == 0 {
		c = d
		goto b
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if base.B2i32(jV == 0)|(ep^1) != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	oJ = m.T0[jV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, oH, oI, er, N+12, l1)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if oJ != 1 {
		goto gZ
	}
	jW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jW == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = jW
	c = d
	goto b
gD:
	oD = *(*int32)(unsafe.Add(a, uint32(eq)+24))
	if oD == 0 {
		goto gX
	}
	goto gE
gY:
	jU = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1120, 9022920, jU, jU)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	c = d
	goto b
gZ:
	oL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1051, 9054867, oL, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	c = d
	goto b
dc:
	c = 0
	goto b
dd:
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020539, oP, 0)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	c = ab
	goto b
da:
	c = 0
	goto b
c7:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = oW
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = es
	goto c8
cX:
	j0 = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1063, 9031947, j0, j0)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	c = l
	goto b
cY:
	c = 0
	goto b
as:
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if pd != 0 {
		goto g0
	}
g1:
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(pf)+28))
	if ke != 0 {
		kf = ke
		goto aJ
	}
	m.StepsLeft = b - 1
	ey = Fn5148(m, 10)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ph)+28)) = ey
	if ey != 0 {
		kf = ey
		goto aJ
	}
	ez = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1060, 9034053, ez, ez)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	c = ez
	goto b
cZ:
	j1 = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1062, 9036937, j1, j1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto as
g2:
	o9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	pa = Fn24003(m, o9, 0, 1)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto as
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1061, 9037362, pb, 0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto as
G:
	goto g2
c1:
	be = be + 1
	goto c0
H:
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(o8)
	goto G
c2:
	J = I
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch j6 {
	case 0:
		goto G
	default:
	case 9, 10, 13, 32:
		goto g3
	}
	J = J + 1
	goto aK
g3:
	j7 = j6
	et = J
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch j7 & 255 {
	case 0:
		ex = J
		goto H
	default:
	case 9, 10, 13, 32:
		goto g5
	}
	J = et
	goto aK
g5:
	j8 = et + 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	j7 = o6
	et = j8
	goto g4
c4:
	ev = eu
	ew = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ev & 255 {
	case 0:
		ex = ac
		goto H
	default:
		ka = ev
		kb = ew
		goto c5
	case 9, 10, 13, 32:
	}
	j9 = ew + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	ev = o7
	ew = j9
	goto g6
g0:
	kd = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1064, 9020455, kd, kd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto g1
aJ:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kg == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	pj = Fn5157(m, kf, kg, g)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if 0 <= pj {
		c = g
		goto b
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(pl)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 0
	if base.B2i32(ad == C)|base.B2i32(ae == C) != 0 {
		x = C
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kh == 0 {
		x = C
		goto j
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kj = base.I32_rotl(ki, int32(15))
	kk = ki ^ 15104
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if kl != 0 {
		goto g7
	}
	eC = kk
	kr = kj
g8:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	kt = eC * 81
	ku = 7
	eD = 5
	eE = base.I32_rotl(kt+base.I32_rotl(kr+eC*9, ku)*eD, ku) * eD
	eF = eE ^ kt + base.I32_rotl(eE, int32(14))
	eG = eF ^ eE + base.I32_rotl(eF, int32(26))
	kv = eG ^ eF + base.I32_rotl(eG, eD)
	kw = kv ^ eG + base.I32_rotl(kv, int32(24))
	eH = kh - 1
	kx = kw & eH
	ky = ks + kx*20
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if kz == 0 {
		x = C
		goto j
	}
	w = ky
	eI = 0
	kA = kz
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kA != kw|-2147483648 {
		goto at
	}
	pm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(pm == 0)|base.B2i32(kB != ae) != 0 {
		goto aL
	}
	pn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pn != 0 {
		goto aL
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if po == 0 {
		goto aM
	}
aL:
	m.StepsLeft = b - 1
	pp = Fn23706(m, kB, ae)
	a = m.M
	b = m.StepsLeft
	if pp != 0 {
		goto at
	}
	pq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pq != 0 {
		goto at
	}
	pr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if pr == 0 {
		goto aM
	}
at:
	kC = eI + (kx + 1)
	if kC&eH != 0 {
		goto ha
	}
	eJ = ks
hb:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == 0 {
		x = C
		goto j
	}
	kD = eI + 1
	if uint32(kD) <= uint32((kC-eK)&eH) {
		w = eJ
		eI = kD
		kA = eK
		goto g9
	}
	x = C
j:
	if x == 0 {
		goto hc
	}
	pv = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = pv
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = g
	c = g
	goto b
g7:
	km = kl
	kn = kk
	eA = ae + 1
	ko = kj
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = (kn + km&255) * 9
	kp = base.I32_rotl(eB+ko, int32(7)) * 5
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if kq != 0 {
		km = kq
		kn = eB
		eA = eA + 1
		ko = kp
		goto hd
	}
	eC = eB
	kr = kp
	goto g8
he:
	ps = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = ps
	goto j
aM:
	goto he
ha:
	eJ = w + 20
	goto hb
hc:
	pt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kE = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1060, 9054608, pt, kE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	c = kE
	goto b
cU:
	kF = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1023, 9020644, kF, kF)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	c = l
	goto b
cV:
	c = 0
	goto b
cI:
	L = bj
	goto cJ
cK:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5735(m, l0, l1, 1031, 9020560, pL, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	kR = 0
	goto cQ
cL:
	bk = l1
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if pO != 1 {
		eN = af
		goto ax
	}
	m.StepsLeft = b - 1
	eM = Fn5518(m, bk, 8489371)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if eM == 0 {
		goto hg
	}
	m.StepsLeft = b - 1
	pQ = Fn5522(m, L, 8489371, eM)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	kL = eM
	goto cM
hg:
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kK != 0 {
		bk = kK
		goto hf
	}
	eN = af
	goto ax
cO:
	eP = 0
	m.StepsLeft = b - 1
	Fn5735(m, l0, eP, 1098, 9034053, eP, eP)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto e
cN:
	kQ = kN
	goto cP
}
func Fn5785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, G, H, r, I, s, J, t, K, L, N, u, j, O int32
	var P, Q, R, S, T, v, w, U, g, c, V, W, k, x, l, n int32
	var y, X, z, h, Y, o, A, p, q, B, Z, C, i, aa, ab, ac int32
	var ad, e, D, E int32
	_ = O
	F = m.G0
	f = F - 48
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn5740(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 19
	H = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn5148(m, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = r
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto h
	}
	t = 0
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = K + 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5532(m, s, t, L, 18, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v == 0 {
		goto j
	}
	g = 0
	c = v
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if W != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = 8444999
	if k == x {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y != X {
		goto o
	}
	z = 1
	if y != 0 {
		l = l + z
		n = n + z
		goto n
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	o = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	A = 8958035
	if o == A {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = o
	q = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != Z {
		goto s
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto r
	}
	i = 1
d:
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn5781(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
t:
	if e != 0 {
		goto u
	}
	D = g
v:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if E != 0 {
		g = D
		c = E
		goto k
	}
e:
	m.G0 = f + 48
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = u + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = u
	j = f + 16
	m.StepsLeft = a - 1
	O = Fn23681(m, j, 32, 8786812, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	R = Fn5157(m, Q, j, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= R {
		goto g
	}
	m.StepsLeft = a - 1
	Fn5735(m, l0, l1, 1045, 9037497, j, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = J
	goto i
j:
	w = 0
	m.StepsLeft = a - 1
	Fn5735(m, l0, l1, 1048, 9020590, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a - 1
	ac = Fn5782(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto t
l:
	h = 1
	goto c
m:
	h = 0
	goto c
o:
	h = 0
	goto c
p:
	i = 1
	goto d
q:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = d
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = e
x:
	D = e
	goto v
w:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = e
	goto x
}
func Fn5935(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b1, h, c, dP, ik, il, im, b2, dQ, b3, dR, dS, in, dT, dU, b4 int32
	var dV, io, dW, aa, ip, b5, aN, dX, iq, ab, dY, dZ, d0, ac, d1, d2 int32
	var ir, is, it, iu, iv, d3, b6, ad, d4, d5, d6, ae, d7, d8, iw, ix int32
	var d9, iy, iz, ea, iA, eb, iB, aO, iC, ec, iD, iE, iF, iG, af, iH int32
	var ed, g, iI, iJ, iK, iL, b7, iM, iN, ee, aP, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, b8, iW, iX, ef, aQ, iY, iZ, i0, Q, b9, eg, eh, ei int32
	var i1, bl, ej, i2, ca, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, cb, aR, jf, jg, jh, ji, ag, bm, ek, jj, ah, jk, jl, el, jm int32
	var em, jn, bn, jo, en, jp, jq, eo, jr, ep, js, eq, jt, er, ju, es int32
	var jv, jw, cc, jx, jy, cd, ce, jz, cf, jA, jB, jC, jD, cg, jE, et int32
	var jF, eu, aS, jG, jH, jI, ch, ev, jJ, ai, jK, jL, jM, ew, jN, y int32
	var ci, ex, cj, ey, jO, jP, ez, jQ, eA, jR, eB, aj, jS, eC, jT, jU int32
	var jV, eD, eE, bo, jW, aT, eF, ck, cl, jX, jY, jZ, eG, j0, j1, j2 int32
	var eH, eI, j3, j4, j5, cm, aU, eJ, eK, j6, cn, eL, eM, j7, eN, eO int32
	var j8, j9, ka, eP, kb, kc, eQ, kd, eR, ke, eS, ak, kf, eT, kg, kh int32
	var ki, eU, eV, eW, eX, co, kj, B, cp, kk, kl, km, kn, ko, bp, kp int32
	var kq, eY, kr, ks, eZ, kt, e0, ku, al, kv, e1, kw, kx, am, ky, kz int32
	var e2, e3, kA, an, R, ao, bq, aV, S, cq, i, ap, br, kB, e4, kC int32
	var e5, aW, aq, cr, bs, e6, cs, kD, kE, kF, e7, kG, kH, kI, T, U int32
	var kJ, kK, ar, kL, kM, as, w, ct, e8, aX, cu, kN, cv, e9, kO, kP int32
	var kQ, kR, kS, fa, kT, kU, kV, cw, kW, fb, t, cx, kX, at, K, cy int32
	var z, fc, bt, fd, kY, kZ, k0, fe, k1, k2, k3, ff, k4, fg, k5, C int32
	var D, aY, au, cz, bu, fh, cA, k6, k7, k8, fi, k9, la, lb, aZ, a0 int32
	var lc, ld, le, lf, lg, lh, a1, bv, a2, li, lj, cB, lk, ll, lm, ln int32
	var lo, lp, bw, fj, lq, lr, a3, fk, cC, cD, ls, lt, lu, fl, lv, lw int32
	var lx, fm, fn, ly, lz, lA, cE, av, fo, fp, lB, lC, fq, lD, fr, lE int32
	var cF, aw, lF, fs, lG, lH, a4, cG, lI, lJ, a5, cH, cI, lK, lL, lM int32
	var ft, lN, lO, lP, fu, fv, lQ, lR, lS, cJ, a6, lT, fw, lU, lV, fx int32
	var lW, fy, lX, ax, lY, fz, lZ, l1, cK, fA, l2, cL, fB, fC, l3, fD int32
	var l4, l5, l6, l7, l8, l9, ma, mb, fE, fF, mc, cM, fG, md, L, me int32
	var fH, mf, mg, fI, mh, fJ, mi, ay, mj, fK, mk, ml, cN, mm, a7, fL int32
	var mn, mo, fM, mp, fN, mq, cO, az, mr, fO, ms, mt, fP, mu, cP, fQ int32
	var bx, mv, fR, mw, mx, my, fS, fT, fU, mz, mA, mB, mC, mD, mE, aA int32
	var mF, cQ, cR, mG, mH, cS, mI, mJ, aB, mK, fV, mL, fW, mM, cT, fX int32
	var fY, mN, fZ, mO, mP, f0, f1, mQ, a8, f2, f3, mR, f4, aC, cU, mS int32
	var mT, f5, mU, f6, a9, mV, f7, f8, f9, ba, mW, by, mX, mY, V, mZ int32
	var m0, E, m1, m2, m3, m4, m5, m6, m7, ga, m8, cV, m9, na, nb, nc int32
	var nd, ne, nf, cW, ng, nh, gb, bb, ni, nj, nk, nl, N, cX, nm, gc int32
	var nn, no, gd, np, ge, nq, cY, aD, nr, gf, ns, nt, nu, nv, gg, nw int32
	var nx, gh, ny, gi, nz, cZ, aE, nA, gj, nB, nC, nD, nE, nF, gk, gl int32
	var nG, bz, nH, nI, nJ, nK, nL, f, gm, aF, nM, aG, aH, gn, c0, nN int32
	var aI, A, gp, c1, nO, W, nP, bA, nQ, bB, nR, c2, c3, gq, nS, gr int32
	var bc, c4, c5, c6, c7, gs, nT, gt, bd, nU, gu, nV, bC, nW, nX, nY int32
	var nZ, X, n0, n1, n2, n3, n4, gv, n5, bD, n6, gw, gx, c8, j, n7 int32
	var O, n8, bE, n9, Y, gy, c9, da, db, dc, gz, oa, gA, be, gB, gC int32
	var dd, de, df, gD, ob, gE, bf, oc, od, bg, dg, dh, oe, of, og, gF int32
	var oh, oi, oj, gG, gH, ok, ol, om, di, aJ, dj, bF, gI, dk, gJ, gK int32
	var on, dl, oo, op, gL, bG, gM, dm, gN, gO, gP, oq, or, gQ, bH, bI int32
	var k, gR, gS, gT, bJ, os, ot, ou, gU, dn, ov, gV, F, do, ow, gW int32
	var d, gX, ox, oy, gY, oz, oA, gZ, bK, g0, g1, g2, oB, g3, g4, bL int32
	var oC, g5, e, bM, g6, bh, oD, n, oE, g7, g8, oF, oG, oH, l, oI int32
	var g9, oJ, oK, ha, oL, oM, oN, o, oO, hb, hc, oP, oQ, oR, p, oS int32
	var hd, he, oT, oU, oV, q, oW, hf, hg, oX, oY, oZ, u, o0, s, dp int32
	var hh, o1, dq, o2, dr, ds, o3, hi, hj, dt, o4, o5, o6, o7, v, du int32
	var hk, o8, o9, pa, pb, pc, pd, hl, pe, bN, hm, pf, pg, ph, pi, pj int32
	var pk, pl, pm, pn, po, pp, hn, pq, pr, ps, pt, pu, ho, pv, hp, pw int32
	var px, hq, py, dv, dw, pz, pA, pB, pC, hr, pD, pE, pF, pG, pH, dx int32
	var pI, pJ, hs, ht, pK, dy, dz, hu, hv, pL, pM, hw, hx, pN, pO, pP int32
	var pQ, pR, pS, pT, hy, dA, hz, G, dB, pU, hA, hB, dC, pV, bO, dD int32
	var pW, dE, hC, hD, hE, hF, hG, pX, pY, pZ, p0, hH, hI, dF, p1, P int32
	var dG, hJ, p2, p3, p4, hK, bP, hL, hM, p5, p6, p7, p8, hN, p9, qa int32
	var qb, hO, qc, qd, hP, qe, hQ, qf, aK, qg, hR, qh, qi, qj, qk, hS int32
	var ql, qm, hT, qn, hU, qo, bQ, qp, hV, qq, qr, hW, qs, qt, hX, qu int32
	var hY, qv, aL, qw, hZ, qx, qy, qz, qA, qB, qC, h0, qD, qE, dH, dI int32
	var h1, h2, qF, qG, h3, qH, h4, qI, bi, qJ, h5, qK, qL, qM, qN, h6 int32
	var qO, qP, qQ, qR, bR, bS, bT, dJ, qS, h7, dK, h8, dL, h9, qT, dM int32
	var qU, qV, qW, dN, ia, qX, qY, qZ, H, bU, bj, q0, ib, ic, dO, id int32
	var q1, r, q2, ie, q3, q4, ig, q5, q6, q7, ih, q8, q9, ii, ra, ij int32
	var rb, rc, aM, rd, x, re, I, J int32
	var bk, bV, rf, rg, rh, ri, bW, rj, rk, rl, rm, bX, rn, ro, rp, rq int64
	var bY, rr, rs, rt, ru, bZ, rv, rw, rx, ry, b0, rz, rA, rB, rC, Z int64
	_, _, _ = jv, pf, pr
	b1 = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if dP == -1 {
		goto W
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ik < dP {
		goto W
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8667913)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	aM = c
o:
	I = -1
	J = aM
j:
	m.G0 = J - -64
	m.StepsLeft = b
	return I
d:
	re = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = re
	I = x
	J = c
	goto j
aQ:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8986940)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	I = gl
	J = c
	goto j
W:
	im = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if im != 0 {
		goto aR
	}
aS:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 0 < ew {
		goto aT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(fk)+16))
	if a3 == 0 {
		goto aU
	}
	if cC == 0 {
		goto aV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	lt = Fn5077(m, cD, ls)
	a = m.M
	b = m.StepsLeft
	if lt != 0 {
		goto aW
	}
aX:
	lv = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	m.StepsLeft = b - 1
	lw = Fn5167(m, lv)
	a = m.M
	b = m.StepsLeft
	if lw < 2 {
		goto aY
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if cD != 0 {
		goto aZ
	}
	fm = 8997934
a0:
	m.StepsLeft = b - 1
	fn = Fn5160(m, lx, fm)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		cE = 0
		goto X
	}
	ly = *(*int32)(unsafe.Add(a, uint32(fn)+52))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+40))
	m.StepsLeft = b - 1
	lA = Fn5160(m, lz, cC)
	a = m.M
	b = m.StepsLeft
	cE = lA
X:
	av = cE
F:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(fo)+44)) = av
	if av != 0 {
		a4 = av
		cG = fo
		goto Y
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fp
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, fp)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fq = Fn5088(m, lC, 8434622)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fq
	m.StepsLeft = b - 1
	fr = Fn5088(m, fq, 9053335)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fr
	cF = 1845
	aw = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cF, aw, aw, fr, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fs == 0 {
		x = cF
		goto d
	}
	lG = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, fs)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH == 0 {
		x = cF
		goto d
	}
a:
	m.StepsLeft = b
	return 0
aR:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b2 <= 0 {
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b3 = dQ
	dR = b2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b3)))
	in = *(*int32)(unsafe.Add(a, uint32(dS)+48))
	if in == 3 {
		aa = dS
		goto aa
	}
	dT = dR - 1
	if dT != 0 {
		b3 = b3 + 4
		dR = dT
		goto a1
	}
	dU = b2
	b4 = dQ
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	io = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	if io == 4 {
		aa = dV
		goto aa
	}
	dW = dU - 1
	if dW != 0 {
		dU = dW
		b4 = b4 + 4
		goto a2
	}
Z:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+48))
	m.StepsLeft = b - 1
	Fn5163(m, jL, 2989, l0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto aS
aa:
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	b5 = ip
	aN = b1
	dX = b1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if iq != 3 {
		goto a4
	}
	ab = b5
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	dZ = dY - 9
	d0 = 0
	if base.B2i32(23 < uint32(dZ))|base.B2i32(int32(1)<<(uint(dZ)%32)&8388627 == d0) == d0 {
		goto a6
	}
	ac = 0
	d1 = dY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d1 & 255 {
	case 0, 9, 10, 13, 32:
		goto a8
	default:
	}
	d2 = 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab+d2))))
	ac = ac + d2
	d1 = ir
	goto a7
a9:
	if ai == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	I = ai
	J = c
	goto j
p:
	goto a9
ab:
	ad = d3
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	d5 = d4 - 9
	if int32(1)<<(uint(d5)%32)&8388627 != 0 {
		goto bb
	}
	d6 = 0
bc:
	if d6 != 0 {
		goto bd
	}
	ae = 0
	d7 = d4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch d7 & 255 {
	case 0, 9, 10, 13, 32:
		goto bf
	default:
	}
	d8 = 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ae+d8))))
	ae = ae + d8
	d7 = iw
	goto be
a4:
	d3 = b5
	b6 = dX
	goto ab
a6:
	ab = ab + 1
	goto a5
a8:
	if ac == 0 {
		ai = aN
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	it = *(*int32)(unsafe.Add(a, uint32(is)+60))
	m.StepsLeft = b - 1
	iu = Fn5554(m, it, ab, ac)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	d3 = ac + ab
	b6 = iu
	goto ab
ac:
	ev = ad + ae
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if jJ != 0 {
		b5 = ev
		aN = ch
		dX = b6
		goto a3
	}
	ai = ch
	goto p
bg:
	ch = 0
	goto ac
bb:
	d6 = base.B2i32(uint32(d5) <= 23)
	goto bc
bd:
	ad = ad + 1
	goto ba
t:
	goto bg
bf:
	if ae == 0 {
		goto bh
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+60))
	m.StepsLeft = b - 1
	af = Fn5554(m, iG, ad, ae)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ed == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		goto bi
	}
	iR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if iR == 0 {
		goto bj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if Q == 0 {
		goto bk
	}
	if af == 0 {
		goto bl
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)+80))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	m.StepsLeft = b - 1
	ca = Fn5505(m, i2, Q)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if ca == 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	i8 = Fn5218(m, af, ca)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ja].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	cb = ej
	aR = i8
ad:
	if aR == 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	jf = Fn5554(m, cb, aR, -1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jh].(func(*base.Module, int32))(m, aR)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	ag = jf
u:
	bm = 0
	m.StepsLeft = b - 1
	ek = Fn5883(m, g, 1, ag, bm, bm, bm, Q, bm, b6, h+-52)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ek == 0 {
		goto bo
	}
	cf = ek
bp:
	if cf == -1 {
		goto k
	}
	ch = cf
	goto ac
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if ix != 3 {
		ai = aN
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, d9)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ea = Fn5088(m, iz, 8862708)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ea
	m.StepsLeft = b - 1
	eb = Fn5088(m, ea, 9053335)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eb
	aO = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 1, 1879, d9, aO, eb, aO, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ec == 0 {
		ai = aN
		goto p
	}
	iD = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iD].(func(*base.Module, int32))(m, ec)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	ai = aN
	goto p
k:
	m.StepsLeft = b - 1
	jA = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn5088(m, jA, 8800086)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cg = Fn5088(m, jC, 9053335)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	et = -1
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch jF - 1 {
	case 0:
		goto bq
	case 1:
		eu = 1818
		goto ae
	default:
	}
br:
	if cg == 0 {
		I = et
		J = c
		goto j
	}
	jH = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jH].(func(*base.Module, int32))(m, cg)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	I = et
	J = c
	goto j
bi:
	m.StepsLeft = b - 1
	iI = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iK = Fn5088(m, iI, 8703335)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b7 = Fn5088(m, iK, 9053335)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch iN - 1 {
	case 0:
		goto bs
	case 1:
		ee = 1818
		goto af
	default:
	}
bt:
	if b7 == 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iP].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto k
af:
	aP = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, ee, aP, aP, b7, 8584875, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bt
bs:
	ee = 3069
	goto af
bj:
	m.StepsLeft = b - 1
	iS = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iU = Fn5088(m, iS, 8526967)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b8 = Fn5088(m, iU, 9053335)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	switch iX - 1 {
	case 0:
		goto bu
	case 1:
		ef = 1818
		goto ag
	default:
	}
bv:
	if b8 == 0 {
		goto k
	}
	iZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[iZ].(func(*base.Module, int32))(m, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto k
ag:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5871(m, g, 2, ef, aQ, aQ, b8, 8584875, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto bv
bu:
	ef = 3069
	goto ag
bw:
	jc = *(*int32)(unsafe.Add(a, uint32(g)+80))
	m.StepsLeft = b - 1
	jd = Fn5218(m, af, bl)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	cb = jc
	aR = jd
	goto ad
bk:
	b9 = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eg == b9 {
		bl = b9
		goto ah
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+36))
	if ei == eh {
		bl = eh
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bl = i1
ah:
	if af == 0 {
		ag = b9
		goto u
	}
	if bl != 0 {
		goto bw
	}
	ag = af
	goto u
bl:
	ag = 0
	goto u
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	m.StepsLeft = b - 1
	i6 = Fn5218(m, af, i5)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	cb = ej
	aR = i6
	goto ad
bn:
	ag = 0
	goto u
bx:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	goto k
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto by
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if jr == 0 {
		goto bz
	}
bA:
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ep == 0 {
		goto t
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if js != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ep
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	eq = Fn5884(m, g, ed, ah)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	switch eq + 1 {
	case 0:
		goto bx
	case 1:
		goto bB
	default:
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if es != 0 {
		cd = es
		ce = eq
		goto ai
	}
bC:
	m.StepsLeft = b - 1
	jv = Fn5885(m, g, ah)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cc == 0 {
		goto aj
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if jx != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cc
aj:
	jy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cd = jy
	ce = cc
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jz + cd
	cf = ce
	goto bp
by:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, Q)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	el = Fn5088(m, jl, 8763604)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	m.StepsLeft = b - 1
	em = Fn5088(m, el, 9053335)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = em
	bn = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 1, 1879, Q, bn, em, ag, bn, bn, bn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if en == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jp].(func(*base.Module, int32))(m, en)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto t
bz:
	*(*int32)(unsafe.Add(a, uint32(eo)+16)) = ah
	goto bA
bB:
	er = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if er == 0 {
		goto bC
	}
	ju = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = er
	ce = ju
	goto ai
ae:
	aS = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, eu, aS, aS, cg, 8862547, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto br
bq:
	eu = 3069
	goto ae
v:
	cX = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if cX == 0 {
		goto bD
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+50)))
	if nu&16 != 0 {
		goto bE
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if nD != 0 {
		goto bF
	}
	bz = cX
bG:
	nH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if nH != 5 {
		goto bH
	}
bI:
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if nJ != 0 {
		goto ak
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bz)+116))
	if nK != 0 {
		goto ak
	}
	H = l0
	bU = 0
	bj = c
G:
	q0 = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if q0 != 0 {
		goto bJ
	}
bK:
	if bU == 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn5868(m, H, 8609740, 8584545)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	aM = bj
	goto o
Y:
	lI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if lI != 2 {
		L = a4
		goto al
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lJ != 1 {
		goto bM
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = l9
	I = 0
	J = c
	goto j
aT:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	y = *(*int32)(unsafe.Add(a, uint32(jN+ew<<2-4)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if ci&32 != 0 {
		goto bN
	}
	cj = ci
bO:
	if cj&4 != 0 {
		goto bP
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+28))
	jW = *(*int32)(unsafe.Add(a, uint32(bo)+88))
	if jW == 45 {
		goto bQ
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bo)+52))
	switch ka - 1 {
	case 0:
		goto bR
	case 1, 2:
		goto bS
	case 3, 5:
		goto bT
	default:
	}
q:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if lo == lp {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fj = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	if fj != 0 {
		a4 = fj
		cG = bw
		goto Y
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if lq != 0 {
		N = bw
		goto v
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8454830)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	aM = c
	goto o
bN:
	ex = ci & -33
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = ex
	cj = ex
	goto bO
am:
	m.StepsLeft = b - 1
	ll = Fn6031(m, 45)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(ln)+28)) = ll
	goto q
H:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8983655)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	aM = c
	goto o
an:
	if 0 <= cB {
		x = cB
		goto d
	}
	goto H
w:
	li = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = li | 512
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = bv
	lj = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = lj | 256
	if a2 == 0 {
		goto q
	}
	cB = a2
	goto an
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ey
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, ey)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ez = Fn5088(m, jP, 8993600)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ez
	m.StepsLeft = b - 1
	eA = Fn5088(m, ez, 9053335)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eA
	eB = 1848
	aj = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, eB, aj, aj, eA, aj, aj, aj, aj)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eC != 0 {
		goto bV
	}
bW:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(jV+eD<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eE
	a1 = eE
	bv = eD
	a2 = eB
	goto w
bV:
	jT = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int32))(m, eC)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	goto bW
bQ:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	if aT == 0 {
		goto bX
	}
	if ck == 0 {
		goto bY
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	jY = Fn5077(m, cl, jX)
	a = m.M
	b = m.StepsLeft
	if jY != 0 {
		goto bZ
	}
b0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	m.StepsLeft = b - 1
	j1 = Fn5167(m, j0)
	a = m.M
	b = m.StepsLeft
	if j1 < 2 {
		goto b1
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if cl != 0 {
		goto b2
	}
	eH = 8997934
b3:
	m.StepsLeft = b - 1
	eI = Fn5160(m, j2, eH)
	a = m.M
	b = m.StepsLeft
	if eI == 0 {
		cm = 0
		goto ao
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(eI)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+40))
	m.StepsLeft = b - 1
	j5 = Fn5160(m, j4, ck)
	a = m.M
	b = m.StepsLeft
	cm = j5
ao:
	aU = cm
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(eJ)+44)) = aU
	if aU != 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eK <= 0 {
		goto am
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cn = j6
	eL = eK
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eM)+48))
	if j7 != 1 {
		goto b5
	}
	m.StepsLeft = b - 1
	eO = Fn6015(m, l0, eM, eJ+28, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	switch eO + 1 {
	case 0:
		goto b6
	case 1:
		goto q
	default:
		cB = eO
		goto an
	}
bX:
	aU = 0
	goto I
bY:
	aU = 0
	goto I
bZ:
	jZ = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	m.StepsLeft = b - 1
	eG = Fn5160(m, jZ, ck)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		cm = eG
		goto ao
	}
	goto b0
b1:
	aU = 0
	goto I
b2:
	eH = cl
	goto b3
b5:
	eN = eL - 1
	if eN != 0 {
		cn = cn + 4
		eL = eN
		goto b4
	}
	goto am
b6:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609762, 8992963)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto H
b7:
	if 0 <= km {
		goto q
	}
	an = h + -48
	if B != 0 {
		goto b8
	}
b9:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6017(m, l0, 8755388, lc, ld, an)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	a1 = lg
	bv = lh
	a2 = lf
	goto w
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	kq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if kq == 5 {
		goto ca
	}
	am = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1828, am, am, 8698180, am, am, am, am)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	e3 = *(*int32)(unsafe.Add(a, uint32(kz+e2<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e3
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = e3
	bv = e2
	a2 = kA
	goto w
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	eW = *(*int32)(unsafe.Add(a, uint32(bo)+108))
	if eW == 0 {
		bp = 8618054
		goto J
	}
	if cj&256 != 0 {
		bp = 8743675
		goto J
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if eX == 0 {
		goto cb
	}
	B = eX
cc:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	m.StepsLeft = b - 1
	km = Fn5102(m, B, kk, kl, cp)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ko != 1818 {
		goto b7
	}
	bp = 8988225
J:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609762, bp)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto H
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eP
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, eP)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eQ = Fn5088(m, kc, 8390759)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eQ
	m.StepsLeft = b - 1
	eR = Fn5088(m, eQ, 9053335)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eR
	eS = 1841
	ak = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, eS, ak, ak, eR, ak, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eT != 0 {
		goto cd
	}
ce:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eV = *(*int32)(unsafe.Add(a, uint32(ki+eU<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eV
	a1 = eV
	bv = eU
	a2 = eS
	goto w
cd:
	kg = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[kg].(func(*base.Module, int32))(m, eT)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto ce
cb:
	m.StepsLeft = b - 1
	co = Fn5096(m, eW, 2990, l0)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if co == 0 {
		bp = 8419738
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = co
	B = co
	goto cc
ca:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eY
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, eY)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	eZ = Fn5088(m, ks, 8574637)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	m.StepsLeft = b - 1
	e0 = Fn5088(m, eZ, 9053335)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e0
	al = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1842, al, al, e0, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e1 == 0 {
		goto ap
	}
	kw = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[kw].(func(*base.Module, int32))(m, e1)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto ap
b8:
	R = h + -56
	ao = h + -60
	bq = h + -52
	aV = 0
	if base.B2i32(B == aV)|base.B2i32(R == aV)|(base.B2i32(ao == aV)|base.B2i32(an == aV)) != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S <= 0 {
		goto e
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq
	i = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if i == cq {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ap == 0 {
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if br != -1 {
		goto cf
	}
e:
	goto b9
ar:
	if base.B2i32(T <= 0)|base.B2i32(S <= U) != 0 {
		goto e
	}
	aY = T
	au = U
	cz = 1
	bu = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = aY + 1
	cA = *(*int32)(unsafe.Add(a, uint32(ap+4+(bu+br<<2*fh))))
	if cA <= 0 {
		aZ = aY
		a0 = au
		goto K
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if k6 < cA {
		aZ = aY
		a0 = au
		goto K
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ap+(cA-1)*fh<<2)))
	if k7 != 4 {
		aZ = aY
		a0 = au
		goto K
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k8 + fi
	k9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	la = *(*int32)(unsafe.Add(a, uint32(k9+bu)))
	*(*int32)(unsafe.Add(a, uint32(an+au<<2))) = la
	lb = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aZ = lb
	a0 = au + fi
K:
	if aZ <= cz {
		goto e
	}
	if a0 < S {
		aY = aZ
		au = a0
		cz = cz + 1
		bu = bu + 4
		goto cg
	}
	goto e
aq:
	if bq != 0 {
		goto ch
	}
ci:
	ar = *(*int32)(unsafe.Add(a, uint32(B)+76))
	if ar == 0 {
		goto e
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if kL <= 0 {
		goto e
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	as = kM
	w = 0
	ct = 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if e8 < 0 {
		t = w
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(as)))
	if aX == 0 {
		t = w
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cu == 0 {
		t = w
		goto l
	}
	kN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if kN&-2 == 1193046 {
		t = w
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if 0 <= cv {
		goto ck
	}
	if i == 0 {
		t = w
		goto l
	}
	kS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(kS+e8<<2)))
	if fa == 0 {
		t = w
		goto l
	}
	kT = *(*int32)(unsafe.Add(a, uint32(fa)))
	if kT == 4 {
		t = w
		goto l
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kU == 0 {
		cw = cu
		goto as
	}
cl:
	kV = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	cw = kV
as:
	*(*int32)(unsafe.Add(a, uint32(an+w<<2))) = cw
	kW = *(*int32)(unsafe.Add(a, uint32(R)))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kW + fb
	t = w + fb
l:
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if ct < cx {
		goto cm
	}
cn:
	if base.B2i32(cx <= 0)|base.B2i32(S <= t) != 0 {
		goto e
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = kX
	K = cx
	cy = 1
	z = t
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fc < 0 {
		C = K
		D = z
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(at)))
	if bt == 0 {
		C = K
		D = z
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if fd == 0 {
		C = K
		D = z
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if kY&-2 == 1193046 {
		C = K
		D = z
		goto m
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if 0 <= kZ {
		C = K
		D = z
		goto m
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(k0+fc<<2)))
	if fe == 0 {
		C = K
		D = z
		goto m
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if k1 != 4 {
		C = K
		D = z
		goto m
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	if k2 != 0 {
		goto cp
	}
	ff = fd
cq:
	k4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = k4 + fg
	*(*int32)(unsafe.Add(a, uint32(an+z<<2))) = ff
	k5 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	C = k5
	D = z + fg
m:
	if C <= cy {
		goto e
	}
	if D < S {
		at = at + 20
		K = C
		cy = cy + 1
		z = D
		goto co
	}
	goto e
cf:
	if bq != 0 {
		goto cr
	}
cs:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if e5 <= 0 {
		goto e
	}
	aW = e5
	aq = 0
	cr = 1
	bs = aV
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = aW + 1
	cs = *(*int32)(unsafe.Add(a, uint32(ap+4+(bs+br<<2*e6))))
	if cs <= 0 {
		T = aW
		U = aq
		goto L
	}
	kD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if kD < cs {
		T = aW
		U = aq
		goto L
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ap+(cs-1)*e6<<2)))
	if kE == 4 {
		T = aW
		U = aq
		goto L
	}
	kF = *(*int32)(unsafe.Add(a, uint32(R)))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = kF + e7
	kG = *(*int32)(unsafe.Add(a, uint32(i)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(kG+bs)))
	*(*int32)(unsafe.Add(a, uint32(an+aq<<2))) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(i)+48))
	T = kI
	U = aq + e7
L:
	if T <= cr {
		goto ar
	}
	if U < S {
		aW = T
		aq = U
		cr = cr + 1
		bs = bs + 4
		goto ct
	}
	goto ar
cr:
	kB = *(*int32)(unsafe.Add(a, uint32(i)+48))
	e4 = 2
	kC = *(*int32)(unsafe.Add(a, uint32(ap+(kB+1)*br<<(uint(e4)%32))))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kC == e4)
	goto cs
ch:
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.B2i32(kK == 2)
	goto ci
ck:
	if i == 0 {
		goto at
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if e9 == 0 {
		goto at
	}
	kO = *(*int32)(unsafe.Add(a, uint32(B+84)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+cv<<2)))
	kQ = *(*int32)(unsafe.Add(a, uint32(e9+cv<<3)+4))
	if kQ <= kP {
		t = w
		goto l
	}
at:
	kR = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if kR != 0 {
		goto cl
	}
	cw = cu
	goto as
cm:
	if t < S {
		as = as + 20
		w = t
		ct = ct + 1
		goto cj
	}
	goto cn
cp:
	k3 = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	ff = k3
	goto cq
bU:
	I = 0
	J = c
	goto j
aU:
	av = 0
	goto F
aV:
	av = 0
	goto F
aW:
	lu = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	m.StepsLeft = b - 1
	fl = Fn5160(m, lu, cC)
	a = m.M
	b = m.StepsLeft
	if fl != 0 {
		cE = fl
		goto X
	}
	goto aX
aY:
	av = 0
	goto F
aZ:
	fm = cD
	goto a0
al:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if me&16 != 0 {
		goto cu
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if a7 == 0 {
		goto cv
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fP <= 0 {
		a8 = a7
		goto x
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cP = mu
	fQ = fP
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(cP)))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+48))
	if mv != 2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bx
	m.StepsLeft = b - 1
	mw = Fn6031(m, 15)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	fS = bx + 24
	fT = 0
	m.StepsLeft = b - 1
	fU = Fn5869(m, l0, 0, mw, my, fS, 1, fT, fT)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	mC = *(*int32)(unsafe.Add(a, uint32(mA+mB<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = mC
	if fU < 0 {
		goto cy
	}
	if fU != 0 {
		goto r
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mE&1 == 0 {
		goto cz
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(fS)))
	if cR == cQ {
		cS = cQ
		goto au
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if mG != 15 {
		cS = cQ
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	cS = mH
au:
	if cS == 0 {
		goto r
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+48)))
	if mI&8 == 0 {
		goto av
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if mJ == 0 {
		goto av
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1849, aB, aB, 8451676, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
r:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fW <= 0 {
		a8 = a7
		goto x
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cT = mM
	fX = fW
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cT)))
	mN = *(*int32)(unsafe.Add(a, uint32(fY)+48))
	if mN != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	mO = Fn6015(m, l0, fY, h+-48, L)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == -1 {
		goto cC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f0 == 0 {
		a8 = a7
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mQ = *(*int32)(unsafe.Add(a, uint32(f1)+32))
	*(*int32)(unsafe.Add(a, uint32(f1)+32)) = mQ | 8
	a8 = f0
x:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if f3 != 0 {
		goto cD
	}
	cV = f2
cE:
	*(*int32)(unsafe.Add(a, uint32(cV)+28)) = a8
	N = cV
	goto v
M:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)+44))
	md = *(*int32)(unsafe.Add(a, uint32(fG)))
	if md == 14 {
		L = fG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+44)) = 0
	N = cM
	goto v
aw:
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mc+fF))) = fE
	goto M
ax:
	m.StepsLeft = b - 1
	ma = Fn6031(m, 45)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	fE = ma
	fF = 28
	goto aw
bM:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(cG)+16))
	if a5 == 0 {
		goto cF
	}
	if cH == 0 {
		goto cG
	}
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	lL = Fn5077(m, cI, lK)
	a = m.M
	b = m.StepsLeft
	if lL != 0 {
		goto cH
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	m.StepsLeft = b - 1
	lO = Fn5167(m, lN)
	a = m.M
	b = m.StepsLeft
	if lO < 2 {
		goto cJ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	if cI != 0 {
		goto cK
	}
	fu = 8997934
cL:
	m.StepsLeft = b - 1
	fv = Fn5160(m, lP, fu)
	a = m.M
	b = m.StepsLeft
	if fv == 0 {
		cJ = 0
		goto ay
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fv)+52))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+40))
	m.StepsLeft = b - 1
	lS = Fn5160(m, lR, cH)
	a = m.M
	b = m.StepsLeft
	cJ = lS
ay:
	a6 = cJ
N:
	if a6 != 0 {
		fE = a6
		fF = 44
		goto aw
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if lT == 3 {
		goto cM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fA <= 0 {
		goto ax
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cL = l2
	fB = fA
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fC)+48))
	if l3 != 1 {
		goto cO
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	l5 = Fn6015(m, l0, fC, l4+28, 0)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != -1 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8734288, 8992963)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
cP:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8987114)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	aM = c
	goto o
cF:
	a6 = 0
	goto N
cG:
	a6 = 0
	goto N
cH:
	lM = *(*int32)(unsafe.Add(a, uint32(a5)+40))
	m.StepsLeft = b - 1
	ft = Fn5160(m, lM, cH)
	a = m.M
	b = m.StepsLeft
	if ft != 0 {
		cJ = ft
		goto ay
	}
	goto cI
cJ:
	a6 = 0
	goto N
cK:
	fu = cI
	goto cL
cM:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fw
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, fw)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fx = Fn5088(m, lV, 8734114)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fx
	m.StepsLeft = b - 1
	fy = Fn5088(m, fx, 9053335)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fy
	ax = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1845, ax, ax, fy, ax, ax, ax, ax)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fz != 0 {
		goto cQ
	}
cR:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cK == 0 {
		goto M
	}
	if cK < 0 {
		goto cP
	}
	x = cK
	goto d
cQ:
	lZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[lZ].(func(*base.Module, int32))(m, fz)
	a = m.M
	b = m.StepsLeft
	l1 = m.ExcPending
	if l1 != 0 {
		goto a
	}
	goto cR
cO:
	fD = fB - 1
	if fD != 0 {
		cL = cL + 4
		fB = fD
		goto cN
	}
	goto ax
h:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8609740, 8986374)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	aM = c
	goto o
cS:
	m.StepsLeft = b - 1
	nc = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ne = Fn5088(m, nc, 8391321)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cW = Fn5088(m, ne, 9053335)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch nh - 1 {
	case 0:
		goto cT
	case 1:
		gb = 1818
		goto az
	default:
	}
cU:
	if cW == 0 {
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nj].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto h
cV:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8483274, 8575473)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	goto h
cW:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8483274, 8575473)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto h
cC:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8618673, 8993194)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto h
cX:
	if 0 <= cN {
		x = cN
		goto d
	}
	goto h
cu:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fH
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, fH)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fI = Fn5088(m, mg, 8461860)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fI
	m.StepsLeft = b - 1
	fJ = Fn5088(m, fI, 9053335)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fJ
	ay = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1846, ay, ay, fJ, ay, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fK != 0 {
		goto cY
	}
cZ:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cN != 0 {
		goto cX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = mm
	goto v
cY:
	mk = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[mk].(func(*base.Module, int32))(m, fK)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto cZ
cv:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fL
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, fL)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	fM = Fn5088(m, mo, 8439354)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fM
	m.StepsLeft = b - 1
	fN = Fn5088(m, fM, 9053335)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fN
	cO = 1875
	az = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cO, az, az, fN, az, az, az, az)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fO == 0 {
		x = cO
		goto d
	}
	ms = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ms].(func(*base.Module, int32))(m, fO)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	x = cO
	goto d
cx:
	fR = fQ - 1
	if fR != 0 {
		cP = cP + 4
		fQ = fR
		goto cw
	}
	goto r
cy:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8618673, 8993032)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto h
cz:
	aA = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1847, aA, aA, 8993397, aA, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto r
av:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mL = *(*int32)(unsafe.Add(a, uint32(fV)+32))
	*(*int32)(unsafe.Add(a, uint32(fV)+32)) = mL | 4
	goto r
cB:
	fZ = fX - 1
	if fZ != 0 {
		cT = cT + 4
		fX = fZ
		goto cA
	}
	a8 = a7
	goto x
cD:
	mR = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if mR != 0 {
		goto cS
	}
	f4 = l0 + 112
	aC = f3
	cU = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if mS != 24 {
		goto O
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	if f5 == 0 {
		goto O
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(mU)+76)) = 1
	f6 = f4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if a9 == 0 {
		goto cW
	}
	mV = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if mV != f5 {
		f6 = a9
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(f7 != -1)&base.B2i32(f7 <= f8) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = f8
O:
	f9 = f4
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f9)))
	if ba == 0 {
		goto cV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if mW != aC {
		f9 = ba
		goto c2
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if by != 0 {
		goto c3
	}
	mY = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	V = m.T0[mY].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if V == 0 {
		goto c4
	}
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(V))) = bk
	E = V
c5:
	if cU == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = E
c7:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ba
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	m.StepsLeft = b - 1
	m6 = Fn6018(m, l0, E, m5, 1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == -1 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if ga != 0 {
		aC = ga
		cU = E
		goto c0
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cV = m8
	goto cE
c3:
	mX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = mX
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = 0
	E = by
	goto c5
c4:
	m.StepsLeft = b - 1
	Fn5930(m, l0)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto h
c6:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(m1)+56)) = E
	goto c7
az:
	bb = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, gb, bb, bb, cW, 8483274, bb, bb, bb)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	goto cU
cT:
	gb = 3069
	goto az
bD:
	nm = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nm | 1024
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gc
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, gc)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gd = Fn5088(m, no, 8439354)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gd
	m.StepsLeft = b - 1
	ge = Fn5088(m, gd, 9053335)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ge
	cY = 1875
	aD = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cY, aD, aD, ge, aD, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gf == 0 {
		x = cY
		goto d
	}
	ns = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ns].(func(*base.Module, int32))(m, gf)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	x = cY
	goto d
bE:
	nv = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = nv | 1024
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gg
	m.StepsLeft = b - 1
	Fn5880(m, h+-48, l0, gg)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	gh = Fn5088(m, nx, 8461828)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gh
	m.StepsLeft = b - 1
	gi = Fn5088(m, gh, 9053335)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gi
	cZ = 1876
	aE = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cZ, aE, aE, gi, aE, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gj == 0 {
		x = cZ
		goto d
	}
	nB = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, gj)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	x = cZ
	goto d
bF:
	m.StepsLeft = b - 1
	nE = Fn6019(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(gk)+80)) = 1
	gl = -1
	if nE == gl {
		goto aQ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(gk)+28))
	bz = nG
	goto bG
c8:
	dJ = 0
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if qS == dJ {
		H = l0
		bU = dJ
		bj = c
		goto G
	}
	h7 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if dK != 0 {
		goto c9
	}
da:
	H = l0
	bU = dJ
	bj = c
	goto G
bH:
	nI = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if nI != 45 {
		goto c8
	}
	goto bI
ak:
	nL = m.G0
	f = nL - 32
	m.G0 = f
	gm = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(nM)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+116))
	if aH == gm {
		bD = aF
		goto aA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gn <= 0 {
		bD = aF
		goto aA
	}
	c0 = b1
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(nN+c0<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if base.B2i32(aF <= 0) == 0 {
		goto dc
	}
dd:
	nV = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	switch nV - 1 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
y:
	gv = c0 + 1
	if gv != gn {
		c0 = gv
		goto db
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bD = n5
aA:
	if bD == 0 {
		bR = l0
		bS = c
		bT = gm
		goto P
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	gw = 0
	if base.B2i32(n6 == gw)|base.B2i32(aF <= gw) != 0 {
		gT = bD
		goto aB
	}
	gx = 0
	c8 = gx
	j = gx
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	O = *(*int32)(unsafe.Add(a, uint32(n7+c8<<2)))
	n8 = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if n8 != 1 {
		k = j
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if bE == 0 {
		k = j
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	if n9 != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	if gy != 0 {
		goto dh
	}
	if Y == 0 {
		k = j
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	if gC == 0 {
		k = j
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	if dd == Y {
		goto di
	}
	if dd == 0 {
		goto dj
	}
	if Y == 0 {
		goto dk
	}
	de = dd
	df = Y
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if gD != ob {
		goto dm
	}
	gE = 1
	if gD != 0 {
		de = de + gE
		df = df + gE
		goto dl
	}
	bf = 1
z:
	if bf != 0 {
		k = j
		goto b
	}
aC:
	oc = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+24))
	if od == 1 {
		bH = j
		bI = 13
		goto Q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bg == 0 {
		goto dn
	}
	if dg == 0 {
		goto do
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	of = Fn5077(m, dh, oe)
	a = m.M
	b = m.StepsLeft
	if of != 0 {
		goto dp
	}
dq:
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	m.StepsLeft = b - 1
	oi = Fn5167(m, oh)
	a = m.M
	b = m.StepsLeft
	if oi < 2 {
		goto dr
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+48))
	if dh != 0 {
		goto ds
	}
	gG = 8997934
dt:
	m.StepsLeft = b - 1
	gH = Fn5160(m, oj, gG)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		di = 0
		goto aD
	}
	ok = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+32))
	m.StepsLeft = b - 1
	om = Fn5160(m, ol, dg)
	a = m.M
	b = m.StepsLeft
	di = om
aD:
	aJ = di
R:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = aJ
	if aJ != 0 {
		goto du
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+24))
	if or == 2 {
		goto dv
	}
	gQ = 10
dw:
	bH = j
	bI = gQ
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = bI
	k = bH
b:
	gR = c8 + 1
	if gR != aF {
		c8 = gR
		j = k
		goto dg
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gS != 0 {
		gT = gS
		goto aB
	}
	bR = l0
	bS = c
	bT = 0
P:
	m.G0 = f + 32
	H = bR
	bU = base.B2i32(bT == -1)
	bj = bS
	goto G
S:
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qR = *(*int32)(unsafe.Add(a, uint32(qP+qQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qR
	bR = l0
	bS = c
	bT = 0
	goto P
dx:
	if hG <= 0 {
		goto S
	}
	hH = 0
	hI = hH
	dF = hH
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	P = *(*int32)(unsafe.Add(a, uint32(p1+dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if int32(1)<<(uint(dG)%32)&155652 != 0 {
		goto dz
	}
	hJ = 0
dA:
	if hJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = P
	switch dG - 1 {
	case 0:
		goto dB
	default:
	case 3:
		goto dC
	case 5:
		goto dD
	case 6:
		goto dE
	case 9:
		goto dF
	}
c:
	h6 = hI + 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if h6 < qO {
		hI = h6
		dF = dF + 4
		goto dy
	}
	goto S
T:
	bR = l0
	bS = c
	bT = -1
	goto P
dc:
	gp = aF
	c1 = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	W = *(*int32)(unsafe.Add(a, uint32(nO+c1)))
	nP = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if nP != 0 {
		goto U
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if nQ != nR {
		goto U
	}
	if bA == bB {
		goto dH
	}
	if bA == 0 {
		goto dI
	}
	if bB == 0 {
		goto dJ
	}
	c2 = bA
	c3 = bB
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if gq != nS {
		goto dL
	}
	gr = 1
	if gq != 0 {
		c2 = c2 + gr
		c3 = c3 + gr
		goto dK
	}
	bc = 1
A:
	if bc == 0 {
		goto U
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if c4 == c5 {
		goto dM
	}
	if c4 == 0 {
		goto dN
	}
	if c5 == 0 {
		goto dO
	}
	c6 = c4
	c7 = c5
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gs != nT {
		goto dQ
	}
	gt = 1
	if gs != 0 {
		c6 = c6 + gt
		c7 = c7 + gt
		goto dP
	}
	bd = 1
B:
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(W)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(W)+44)) = 2
		*(*int32)(unsafe.Add(a, uint32(W)+36)) = A
		nU = *(*int32)(unsafe.Add(a, uint32(A)+48))
		*(*int32)(unsafe.Add(a, uint32(W)+28)) = nU
		goto y
	}
U:
	gu = gp - 1
	if gu != 0 {
		gp = gu
		c1 = c1 + 4
		goto dG
	}
	goto dd
dH:
	bc = 1
	goto A
dI:
	bc = 0
	goto A
dJ:
	bc = 0
	goto A
dL:
	bc = 0
	goto A
dM:
	bd = 1
	goto B
dN:
	bd = 0
	goto B
dO:
	bd = 0
	goto B
dQ:
	bd = 0
	goto B
df:
	nY = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if nY == 0 {
		goto dR
	}
dS:
	m.StepsLeft = b - 1
	X = Fn6014(m, l0)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if X == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = A
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+48))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = n4
	goto y
de:
	m.StepsLeft = b - 1
	bC = Fn6014(m, l0)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if bC != 0 {
		*(*int32)(unsafe.Add(a, uint32(bC)+40)) = aI
		*(*int32)(unsafe.Add(a, uint32(bC)+44)) = 4
		*(*int32)(unsafe.Add(a, uint32(bC)+36)) = A
		goto y
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8985882)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto T
dR:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if nZ == 0 {
		goto y
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8985882)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto T
aB:
	bJ = 0
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if os&1 == bJ {
		F = bJ
		goto V
	}
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gU = *(*int32)(unsafe.Add(a, uint32(ot+ou<<2)))
	if gU == 0 {
		F = bJ
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	if dn == 0 {
		F = bJ
		goto V
	}
	ov = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if ov != 0 {
		goto dU
	}
	gV = 0
dV:
	F = gV
V:
	if gT <= 0 {
		goto S
	}
	do = 0
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	gW = 2
	d = *(*int32)(unsafe.Add(a, uint32(ow+do<<(uint(gW)%32))))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	switch gX - gW {
	case 0, 6:
		goto dX
	default:
	}
s:
	hF = do + 1
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if hF < hG {
		do = hF
		goto dW
	}
	goto dx
dh:
	c9 = gy
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == Y {
		goto dZ
	}
	if da == 0 {
		goto d0
	}
	if Y == 0 {
		goto d1
	}
	db = da
	dc = Y
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if gz != oa {
		goto d3
	}
	gA = 1
	if gz != 0 {
		db = db + gA
		dc = dc + gA
		goto d2
	}
	be = 1
C:
	if be != 0 {
		goto aC
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if gB != 0 {
		c9 = gB
		goto dY
	}
	k = j
	goto b
dZ:
	be = 1
	goto C
d0:
	be = 0
	goto C
d1:
	be = 0
	goto C
d3:
	be = 0
	goto C
di:
	bf = 1
	goto z
dj:
	bf = 0
	goto z
dk:
	bf = 0
	goto z
dm:
	bf = 0
	goto z
dn:
	aJ = 0
	goto R
do:
	aJ = 0
	goto R
dp:
	og = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	m.StepsLeft = b - 1
	gF = Fn5160(m, og, dg)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		di = gF
		goto aD
	}
	goto dq
dr:
	aJ = 0
	goto R
ds:
	gG = dh
	goto dt
d4:
	bH = 1
	bI = 16
	goto Q
du:
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = 2
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = dj
	if dj == 0 {
		k = j
		goto b
	}
	bF = dj
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gI == 5 {
		k = j
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	if dk == 45 {
		k = j
		goto b
	}
	if gI == 1 {
		goto d6
	}
d7:
	gJ = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if gJ != 0 {
		bF = gJ
		goto d5
	}
	k = j
	goto b
d8:
	if j != 0 {
		goto d9
	}
	if aH == 0 {
		goto ea
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if gK <= 0 {
		k = 1
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(aH)))
	dl = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(on+dl<<2)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(op)+48))
	if gL == 0 {
		goto D
	}
	bG = gL
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gM == 5 {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	if dm == 45 {
		goto D
	}
	if gM == 1 {
		goto ed
	}
ee:
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	if gN != 0 {
		bG = gN
		goto ec
	}
D:
	gO = 1
	gP = dl + gO
	if gP != gK {
		dl = gP
		goto eb
	}
	k = gO
	goto b
d6:
	if dk == 23 {
		goto d8
	}
	if dk == 46 {
		k = j
		goto b
	}
	goto d7
d9:
	bH = 1
	bI = 15
	goto Q
ea:
	k = 1
	goto b
ed:
	if dm == 23 {
		goto d4
	}
	if dm == 46 {
		goto D
	}
	goto ee
dv:
	gQ = 14
	goto dw
dU:
	gV = dn
	goto dV
i:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p0 = *(*int32)(unsafe.Add(a, uint32(pY+pZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p0
	goto T
ef:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8986940)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	goto i
dX:
	ox = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ox == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if oy == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	gY = Fn6019(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if gY == -1 {
		goto ef
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gZ = oA
	bK = gY
ei:
	if gZ == 8 {
		goto ej
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ho != 0 {
		goto ek
	}
el:
	hp = 1
	pw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw)+61)))
	if px&2 != 0 {
		dw = hp
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if hq != 0 {
		goto em
	}
en:
	dv = 0
	if bK == dv {
		goto eo
	}
	dw = dv
aE:
	pz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = pz | 16
	pA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hr = 1
	m.StepsLeft = b - 1
	pD = Fn5869(m, l0, pA, pB, pC, d+24, hr, hr, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	hs = dw
	ht = pD
ep:
	switch ht + 1 {
	case 0:
		goto eq
	case 1:
		goto er
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 5
f:
	if bK == 0 {
		goto aF
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	pR = Fn6021(m, l0, pQ+1)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR != -1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8986940)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto i
eg:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 6
	goto s
eh:
	gZ = gX
	bK = 0
	goto ei
aF:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if hy == 0 {
		goto s
	}
	dA = hy
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if hz == 0 {
		goto et
	}
	G = hz
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)+16))
	pU = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if dB == pU {
		goto ev
	}
ew:
	if dB == 0 {
		goto ex
	}
	hA = dB - 1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = hA
	hB = hA
ey:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dC <= 0 {
		goto aG
	}
	pV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bO = dC - 1
	dD = pV + dC<<3 - 4
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if pW <= hB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	dE = 1
	if uint32(dE) < uint32(bO+dE) {
		bO = bO - dE
		dD = dD - 8
		goto ez
	}
aG:
	hC = *(*int32)(unsafe.Add(a, uint32(G)))
	if hC != 0 {
		G = hC
		goto eu
	}
	hD = 0
eA:
	if hD == -1 {
		goto s
	}
	hE = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if hE != 0 {
		dA = hE
		goto es
	}
	goto s
ej:
	if bK|F == 0 {
		goto aF
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+28))
	if g1 != 0 {
		goto eB
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	oB = *(*int32)(unsafe.Add(a, uint32(g2)+44))
	g3 = oB
	g4 = g2 + 68
eC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g3
	bL = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL
	if bL == 0 {
		goto eD
	}
	g5 = 0
	if bL != 0 {
		goto eE
	}
eF:
	dq = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dq
	if dq == 0 {
		goto eH
	}
	if F == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if o3 == 1 {
		goto eI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+48))
	if dt&64 != 0 {
		goto aH
	}
	if dt&16777600 != 256 {
		v = 0
		goto E
	}
	if dt&33554432 != 0 {
		goto aI
	}
aH:
	m.StepsLeft = b - 1
	o4 = Fn6038(m, dr)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	v = o4
E:
	if v != 0 {
		goto eJ
	}
	du = dr
eK:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hk == 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	hl = Fn5514(m, F, hk)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hl != 0 {
		goto eM
	}
	bN = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	hm = f + 16
	m.StepsLeft = b - 1
	pf = Fn23681(m, hm, 13, 8786792, f)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ph = Fn5513(m, F, hm)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if bN == 1000 {
		goto eO
	}
	if ph != 0 {
		bN = bN + 1
		goto eN
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	po = Fn5437(m, pm, pn, f+16)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	hn = po
eP:
	pq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	pr = Fn5458(m, F, hn, pq, du)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
eQ:
	if v == 0 {
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pt].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto f
eB:
	g3 = g1
	g4 = g0 + 32
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8748911)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto i
eE:
	e = bL
	bM = g5
	g6 = g5
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bh - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto eS
	case 2, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41:
		goto eT
	default:
	case 18, 24, 26, 44:
		goto n
	case 20, 27:
		goto eU
	case 42:
		goto eV
	case 43:
		goto eW
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	u = m.T0[oZ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	rz = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = rC
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	s = u
g:
	if bM != 0 {
		goto eX
	}
	dp = s
eY:
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hh != 0 {
		e = hh
		bM = dp
		g6 = s
		goto eR
	}
	dq = dp
	goto eG
eZ:
	m.StepsLeft = b - 1
	Fn6035(m, bM)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto eF
n:
	goto eZ
eT:
	oV = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	q = m.T0[oV].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	rv = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(q))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ry
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hg == hf {
		s = q
		goto g
	}
	m.StepsLeft = b - 1
	oX = Fn5074(m, hg)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = oX
	s = q
	goto g
eW:
	oR = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	p = m.T0[oR].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(p))) = 44
	rr = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ru
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if he == hd {
		s = p
		goto g
	}
	m.StepsLeft = b - 1
	oT = Fn5074(m, he)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = oT
	s = p
	goto g
eV:
	oN = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	o = m.T0[oN].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(o))) = 43
	rn = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(o))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = rq
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc == hb {
		s = o
		goto g
	}
	m.StepsLeft = b - 1
	oP = Fn5074(m, hc)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = oP
	s = o
	goto g
eU:
	oH = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	l = m.T0[oH].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	rj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = rm
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g9 != 0 {
		goto e0
	}
e1:
	ha = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ha == 0 {
		s = l
		goto g
	}
	m.StepsLeft = b - 1
	oL = Fn5074(m, ha)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = oL
	s = l
	goto g
eS:
	oD = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	n = m.T0[oD].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	rf = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ri
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g8 == g7 {
		s = n
		goto g
	}
	m.StepsLeft = b - 1
	oF = Fn5074(m, g8)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = oF
	s = n
	goto g
e0:
	m.StepsLeft = b - 1
	oJ = Fn5074(m, g9)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = oJ
	goto e1
eX:
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = s
	dp = bM
	goto eY
eH:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8986820)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto i
aI:
	m.StepsLeft = b - 1
	o6 = Fn6037(m, dr)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	v = o6
	goto E
eI:
	hi = 0
	hj = *(*int32)(unsafe.Add(a, uint32(ds)+88))
	switch hj - 1 {
	case 0:
		v = hi
		goto E
	case 1:
		goto aI
	default:
	}
	if hj != 46 {
		goto aH
	}
	v = hi
	goto E
eJ:
	du = v
	goto eK
eL:
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o9 = Fn5456(m, F, o8, du)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 != 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8985828)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pc = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pc].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto i
eM:
	hn = hl
	goto eP
eO:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8665742)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[pk].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	goto i
ek:
	m.StepsLeft = b - 1
	Fn6035(m, ho)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto el
er:
	if hs == 0 {
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dy == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dz == 0 {
		goto aJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dz)+28))
	if hu == 0 {
		goto aJ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dz)+32))
	if hv == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hu
	m.StepsLeft = b - 1
	pL = Fn6000(m, dy, hv)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if pL == 0 {
		goto aK
	}
	goto f
eq:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8411002, 8986849)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto i
eo:
	pF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = 0
	m.StepsLeft = b - 1
	pI = Fn5869(m, l0, pF, pG, pH, dx, 1, dx, dx)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	hs = dv
	ht = pI
	goto ep
em:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+17)))
	if py&2 != 0 {
		dw = hp
		goto aE
	}
	goto en
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	goto f
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+68))
	if hx == 0 {
		goto f
	}
	pN = *(*int32)(unsafe.Add(a, uint32(hw)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = pN
	m.StepsLeft = b - 1
	pO = Fn6000(m, dy, hx)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != 0 {
		goto f
	}
	goto aK
et:
	hD = -1
	goto eA
ev:
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = -1
	goto ew
ex:
	hB = 0
	goto ey
dz:
	hJ = base.B2i32(uint32(dG) <= 17)
	goto dA
aL:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h2
	m.StepsLeft = b - 1
	Fn5880(m, f+16, l0, h2)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	h3 = Fn5088(m, qG, 8641628)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h3
	m.StepsLeft = b - 1
	h4 = Fn5088(m, h3, 9053335)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h4
	bi = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1868, bi, bi, h4, h1, bi, bi, bi)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h5 != 0 {
		goto e2
	}
e3:
	if dI == 0 {
		goto c
	}
	qM = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qM].(func(*base.Module, int32))(m, dI)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto c
aM:
	dI = dH
	h1 = dH
	goto aL
aN:
	m.StepsLeft = b - 1
	qD = Fn5088(m, h0, 8979373)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	dH = qD
	goto aM
dB:
	qz = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if qz != 0 {
		goto c
	}
	qA = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if qA == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	Fn6025(m, l0, 1867, P)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	goto c
dF:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hW
	m.StepsLeft = b - 1
	Fn5880(m, f+16, l0, hW)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hX = Fn5088(m, qt, 8734200)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hX
	m.StepsLeft = b - 1
	hY = Fn5088(m, hX, 9053335)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hY
	aL = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1878, aL, aL, hY, aL, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hZ == 0 {
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qx].(func(*base.Module, int32))(m, hZ)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
dE:
	qj = *(*int32)(unsafe.Add(a, uint32(P)+52))
	qk = *(*int32)(unsafe.Add(a, uint32(P)+20))
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hS
	m.StepsLeft = b - 1
	Fn5880(m, f+16, l0, hS)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hT = Fn5088(m, qm, 8990691)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hT
	m.StepsLeft = b - 1
	hU = Fn5088(m, hT, 9053335)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hU
	bQ = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1874, bQ, bQ, hU, qk, qj, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hV == 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qq].(func(*base.Module, int32))(m, hV)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	goto c
dD:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hO
	m.StepsLeft = b - 1
	Fn5880(m, f+16, l0, hO)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	hP = Fn5088(m, qd, 8439354)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hP
	m.StepsLeft = b - 1
	hQ = Fn5088(m, hP, 9053335)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hQ
	aK = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, 1862, aK, aK, hQ, aK, aK, aK, aK)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if hR == 0 {
		goto c
	}
	qh = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qh].(func(*base.Module, int32))(m, hR)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	goto c
dC:
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p4 = *(*int32)(unsafe.Add(a, uint32(p2+p3<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p4
	hK = *(*int32)(unsafe.Add(a, uint32(P)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+56))
	if hL == 0 {
		goto e5
	}
	m.StepsLeft = b - 1
	p5 = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p7 = Fn5088(m, p5, hL)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hN = Fn5088(m, p7, 8389348)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if bP == 0 {
		h0 = hN
		goto aN
	}
	m.StepsLeft = b - 1
	qa = Fn5088(m, hN, bP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	dH = qa
	goto aM
e5:
	hM = 0
	if bP != 0 {
		dI = hM
		h1 = bP
		goto aL
	}
	h0 = hM
	goto aN
e4:
	m.StepsLeft = b - 1
	Fn6025(m, l0, 1866, P)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto c
e2:
	qK = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[qK].(func(*base.Module, int32))(m, h5)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto e3
c9:
	if 0 < dK {
		goto e6
	}
e7:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	qY = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qZ = *(*int32)(unsafe.Add(a, uint32(qX+qY<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = qZ
	goto da
e6:
	h8 = dK
	dL = h7
	h9 = h7
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dM = *(*int32)(unsafe.Add(a, uint32(qT+dL)))
	qU = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	if qU == 0 {
		goto e9
	}
	dN = h8
fa:
	ia = h9 + 1
	if ia < dN {
		h8 = dN
		dL = dL + 4
		h9 = ia
		goto e8
	}
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dM
	m.StepsLeft = b - 1
	Fn6025(m, l0, 1827, dM)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	dN = qW
	goto fa
bJ:
	ib = 0
	ic = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ic != 0 {
		goto fb
	}
fc:
	goto bK
fb:
	if 0 < ic {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = 0
	goto fc
fd:
	dO = ib
	id = ib
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)+164))
	r = *(*int32)(unsafe.Add(a, uint32(q1+dO)))
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q2&1 == 0 {
		goto aO
	}
	ie = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ie != 0 {
		goto fg
	}
fh:
	ig = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ig == 0 {
		goto aO
	}
	q5 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q5].(func(*base.Module, int32))(m, ig)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
aO:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if q7&2 == 0 {
		goto aP
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ih == 0 {
		goto aP
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q8].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
aP:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ii != 0 {
		goto fi
	}
fj:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	ij = id + 1
	rb = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if ij < rb {
		dO = dO + 4
		id = ij
		goto ff
	}
	goto fe
fg:
	q3 = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[q3].(func(*base.Module, int32))(m, ie)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn6035(m, ii)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	goto fj
bL:
	I = 0
	J = bj
	goto j
}
func Fn13844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bM, c, h, d, bN, bO, bP, bQ, bR, af, bS, bT, n, bU, ag int32
	var ah, ai, aj, bV, v, ak, al, am, an, ao, O, bW, w, ap, aq, ar int32
	var as, at, bX, P, bY, Q, au, av, aw, bZ, b0, b1, R, ax, ay, az int32
	var aA, x, aB, b2, aC, o, b3, b4, aD, b5, i, b6, b7, b8, aE, S int32
	var aF, aG, y, aH, b9, z, aI, aJ, aK, aL, ca, A, aM, aN, aO, aP int32
	var p, cb, T, aQ, cc, B, aR, aS, aT, aU, aV, aW, aX, cd, ce, aY int32
	var aZ, C, a0, U, a1, cf, D, a2, a3, a4, a5, a6, a7, V, a8, cg int32
	var E, a9, ba, bb, bc, bd, ch, F, be, ci, j, k, bf, g, q, cj int32
	var e, W, ck, X, Y, cl, cm, l, bg, cn, r, G, co, Z, bh, bi int32
	var bj, bk, cp, cq, aa, s, H, cr, bl, bm, I, cs, ab, ac, bn, bo int32
	var ct, bp, cu, bq, cv, J, ad, br, cw, bs, bt, cx, cy, bu, cz, bv int32
	var bw, bx, by, K, bz, bA, L, bB, t, cA, cB, bC, bD, bE, bF, cC int32
	var cD, bG, ae, bH, bI, bJ, cE, cF, cG, N, cH, cI, cJ, cK, cL, u int32
	var cM, bK, cN, bL int64
	f = 0
	bM = m.G0
	c = bM - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if d == f {
		u = f
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bN == 0 {
		u = f
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668702578, l1, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		u = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	af = Fn13705(m, l1, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if af != 0 {
		u = f
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(n+3) < uint32(bU) {
		goto k
	}
	ai = 0
	aj = n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aj
	if ai != 65536 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(v+1) < uint32(bV) {
		goto n
	}
	am = 0
	an = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = an
	ao = am & 65535
	O = ao & 4095
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(w+1) < uint32(bW) {
		goto p
	}
	ar = 0
	as = w
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = as
	at = ar & 65535
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bX) < uint32(O<<2+at) {
		goto r
	}
	P = n - bT + at
	if base.I32_extend16_s(ao) < 0 {
		goto s
	}
	aA = P
	x = f
t:
	aB = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = c + 12
	m.StepsLeft = b - 1
	o = Fn13680(m, h, 4, aB, b2*3, aB, aC)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b4 != 0 {
		N = f
		goto f
	}
	aD = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m.StepsLeft = b - 1
	i = Fn13627(m, h, 4, aD, b5, aD, aC)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b7 != 0 {
		N = i
		goto f
	}
	if O == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = b8 << 2
	S = o + aE
	aF = S + aE
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aA
	aH = f
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(z+1) < uint32(b9) {
		goto w
	}
	aK = 0
	aL = z
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aL
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(A+1) < uint32(ca) {
		goto y
	}
	aO = 0
	aP = A
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aP
	p = aO & 65535
	if base.I32_extend16_s(p) < 0 {
		goto A
	}
	aX = p & 4095
	cd = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(cd) <= uint32(aX) {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = aY
	C = ce + aY*aX<<2
C:
	a0 = 0
	if base.B2i32(p&16384 == a0)|base.B2i32(aZ == a0) != 0 {
		F = C
		goto g
	}
	U = S
	a1 = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(D+1) < uint32(cf) {
		goto E
	}
	a4 = 0
	a5 = D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(U))) = base.I32_extend16_s(a4&65535) << 2
	a6 = a1 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a6) < uint32(a7) {
		U = U + 4
		a1 = a6
		goto D
	}
	if a7 == 0 {
		F = C
		goto g
	}
	V = aF
	a8 = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(E+1) < uint32(cg) {
		goto H
	}
	bb = 0
	bc = E
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(V))) = base.I32_extend16_s(bb&65535) << 2
	bd = a8 + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bd) < uint32(ch) {
		V = V + 4
		a8 = bd
		goto G
	}
	F = C
g:
	be = 0
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if ci == be {
		goto J
	}
	j = 0
	k = 65536
	bf = be
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j+F)))
	if g == 0 {
		l = k
		goto c
	}
	q = 0
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(cj+j)))
	if e == q {
		r = q
		goto d
	}
	if e == g {
		l = k
		goto c
	}
	if p&16384 == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+S)))
	if e <= X {
		r = q
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+aF)))
	if Y <= e {
		r = q
		goto d
	}
	if e < g {
		goto M
	}
	m.StepsLeft = b - 1
	cm = Fn13656(m, k, Y-e, Y-g)
	a = m.M
	b = m.StepsLeft
	l = cm
c:
	bg = bf + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bg) < uint32(cn) {
		j = j + 4
		k = l
		bf = bg
		goto K
	}
	r = l
d:
	G = r
N:
	if G != 0 {
		goto O
	}
P:
	by = aH + 1
	if by != O {
		y = y + aK&65535
		aH = by
		goto v
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if K == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bA = 0
	if K != 1 {
		goto Q
	}
	bH = bA
R:
	bI = bH << 2
	bJ = bz + bI
	cE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cF = *(*int32)(unsafe.Add(a, uint32(bI+i)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cE + (cF+512)>>10
h:
	m.StepsLeft = b - 1
	Fn13728(m, l0+108, 8848, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	N = i
f:
	if x != -1 {
		goto S
	}
i:
	m.StepsLeft = b - 1
	Fn13624(m, h, N)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13624(m, h, o)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn13707(m, l1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cL
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return 0
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = 16711935
	ai = base.I32_rotr(ag&ah, int32(8)) | base.I32_rotr(ag, int32(24))&ah
	aj = n + 4
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto j
n:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	al = 8
	am = ak<<(uint(al)%32) | int32(uint32(ak)>>(uint(al)%32))
	an = v + 2
	goto o
p:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	aq = 8
	ar = ap<<(uint(aq)%32) | int32(uint32(ap)>>(uint(aq)%32))
	as = w + 2
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	goto j
s:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(P) < uint32(au-Q) {
		goto T
	}
	av = au
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = av
	aw = 0
	m.StepsLeft = b - 1
	bZ = Fn13846(m, l1, c, aw, aw)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = bY - Q
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(ax) < uint32(ay-R) {
		goto V
	}
	az = ay
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = az
	aA = b1 - R
	x = bZ
	goto t
T:
	av = Q + P
	goto U
V:
	az = R + ax
	goto W
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	N = i
	goto f
w:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aJ = 8
	aK = aI<<(uint(aJ)%32) | int32(uint32(aI)>>(uint(aJ)%32))
	aL = z + 2
	goto x
y:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aN = 8
	aO = aM<<(uint(aN)%32) | int32(uint32(aM)>>(uint(aN)%32))
	aP = A + 2
	goto z
A:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb == 0 {
		F = o
		goto g
	}
	T = o
	aQ = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(B+1) < uint32(cc) {
		goto Y
	}
	aT = 0
	aU = B
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(T))) = base.I32_extend16_s(aT&65535) << 2
	aV = aQ + 1
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aV) < uint32(aW) {
		T = T + 4
		aQ = aV
		goto X
	}
	aZ = aW
	C = o
	goto C
Y:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aS = 8
	aT = aR<<(uint(aS)%32) | int32(uint32(aR)>>(uint(aS)%32))
	aU = B + 2
	goto Z
E:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	a3 = 8
	a4 = a2<<(uint(a3)%32) | int32(uint32(a2)>>(uint(a3)%32))
	a5 = D + 2
	goto F
H:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	ba = 8
	bb = a9<<(uint(ba)%32) | int32(uint32(a9)>>(uint(ba)%32))
	bc = E + 2
	goto I
J:
	G = 65536
	goto N
L:
	W = 0
	if base.B2i32(base.B2i32(e < g)&base.B2i32(W < e) == W)&(base.B2i32(e <= g)|base.B2i32(W <= e)) != 0 {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	ck = Fn13656(m, k, e, g)
	a = m.M
	b = m.StepsLeft
	l = ck
	goto c
M:
	m.StepsLeft = b - 1
	cl = Fn13656(m, k, e-X, g-X)
	a = m.M
	b = m.StepsLeft
	l = cl
	goto c
O:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(y) < uint32(bh-Z) {
		goto aa
	}
	bi = bh
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bi
	if p&8192 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	aa = 0
	s = aG
	H = x
ad:
	if s != 0 {
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bl = cr
af:
	bm = 0
	m.StepsLeft = b - 1
	I = Fn13848(m, l1, bl, bm, bm)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if base.B2i32(H == 0)|base.B2i32(I == 0) != 0 {
		goto e
	}
	if H != -1 {
		goto ag
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if cv == 0 {
		goto e
	}
	J = i
	ad = I
	br = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	cN = int64(*(*int32)(unsafe.Add(a, uint32(ad))))
	bL = cN * base.I64_extend_i32_s(G)
	*(*int32)(unsafe.Add(a, uint32(J))) = cw + base.I32_wrap_i64(int64(uint64(bL+bL>>63+32768)>>16))
	bs = 4
	bt = br + 1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if uint32(bt) < uint32(cx) {
		J = J + bs
		ad = ad + bs
		br = bt
		goto ah
	}
e:
	if aa != -1 {
		goto ai
	}
aj:
	bu = co - Z
	m.StepsLeft = b - 1
	Fn13624(m, h, I)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(bu) < uint32(bw-bv) {
		goto ak
	}
	bx = bw
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bx
	goto P
aa:
	bi = Z + y
	goto ab
ac:
	bj = 0
	m.StepsLeft = b - 1
	bk = Fn13846(m, l1, c+4, bj, bj)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = bk
	s = cq
	H = bk
	goto ad
ae:
	bl = s
	goto af
ag:
	if s == 0 {
		goto e
	}
	ab = H
	ac = I
	bn = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if uint32(bo) < uint32(ct) {
		goto an
	}
ao:
	bq = bn - 1
	if bq != 0 {
		ab = ab + 2
		ac = ac + 4
		bn = bq
		goto am
	}
	goto e
an:
	bp = i + bo<<2
	cu = *(*int32)(unsafe.Add(a, uint32(bp)))
	cM = int64(*(*int32)(unsafe.Add(a, uint32(ac))))
	bK = cM * base.I64_extend_i32_s(G)
	*(*int32)(unsafe.Add(a, uint32(bp))) = cu + base.I32_wrap_i64(int64(uint64(bK+bK>>63+32768)>>16))
	goto ao
ai:
	m.StepsLeft = b - 1
	Fn13624(m, h, aa)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aj
ak:
	bx = bv + bu
	goto al
Q:
	L = i
	bB = bA
	t = bz
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = 512
	bD = 10
	*(*int32)(unsafe.Add(a, uint32(t))) = cA + (cB+bC)>>(uint(bD)%32)
	bE = 4
	bF = t + bE
	cC = *(*int32)(unsafe.Add(a, uint32(bF)))
	cD = *(*int32)(unsafe.Add(a, uint32(L+bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cC + (cD+bC)>>(uint(bD)%32)
	bG = 8
	ae = bB + 2
	if K&-2 != ae {
		L = L + bG
		bB = ae
		t = t + bG
		goto ap
	}
	if K&1 == 0 {
		goto h
	}
	bH = ae
	goto R
S:
	m.StepsLeft = b - 1
	Fn13624(m, h, x)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn14539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, oC, aM, oD, bc, dM, oE, oF, bd, dN, oG, hV, oH, aN, hW, oI int32
	var bT, oJ, oK, oL, w, oM, at, oN, dO, hX, dP, h, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var dQ, o8, p, bU, bV, hY, dR, o9, dS, hZ, dT, dU, pa, h0, pb, h1 int32
	var be, dV, B, dW, dX, C, h2, bW, bf, dY, h3, dZ, d0, h4, pc, h5 int32
	var h6, h7, bg, R, pd, pe, bh, S, bX, d1, bY, h8, d2, h9, d3, ia int32
	var d4, ib, d5, ic, id, ie, ig, bi, bj, af, pf, pg, T, bk, bZ, d6 int32
	var b0, ih, d7, ii, d8, ij, d9, ik, ea, il, im, in, io, bl, au, bm int32
	var ph, ip, iq, ir, eb, ec, is, it, b1, pi, pj, iu, ed, iv, ee, ef int32
	var eg, b2, iw, eh, ei, ej, bn, ix, pk, iy, iz, pl, iA, pm, pn, po int32
	var pp, ek, iB, iC, pq, iD, el, em, en, eo, ep, eq, er, es, et, eu int32
	var b3, ev, b4, ew, ex, ey, ez, eA, eB, eC, eD, pr, l, x, D, iE int32
	var iF, iG, d, i, iH, c, eE, y, iI, iJ, iK, iL, iM, iN, iO, b5 int32
	var ps, iP, pt, b6, pu, pv, pw, px, f, U, iQ, iR, b7, py, pz, eF int32
	var eG, pA, eH, pB, b8, b9, pC, pD, pE, pF, ca, cb, bo, iS, iT, iU int32
	var E, F, iV, cc, cd, iW, ce, iX, cf, iY, cg, iZ, eI, ch, ci, cj int32
	var ck, cl, i0, i1, i2, i3, i4, pG, pH, eJ, pI, pJ, i5, pK, pL, pM int32
	var eK, eL, pN, i6, i7, pO, pP, pQ, pR, eM, eN, pS, pT, pU, eO, i8 int32
	var i9, cm, eP, ja, cn, G, pV, s, co, jb, jc, pW, pX, bp, jd, je int32
	var jf, pY, cp, aO, eQ, jg, cq, pZ, jh, ji, p0, jj, jk, p1, p2, p3 int32
	var p4, p5, p6, jl, p7, n, p8, p9, o, qa, qb, eR, jm, jn, cr, t int32
	var bq, j, jo, av, z, br, bs, eS, jp, eT, jq, jr, js, jt, ju, bt int32
	var jv, cs, aw, jw, bu, V, jx, W, eU, ct, eV, jy, eW, cu, qc, cv int32
	var aP, eX, eY, eZ, e0, cw, cx, jz, e1, qd, e2, jA, e3, e4, qe, jB int32
	var qf, jC, bv, e5, cy, cz, jD, e6, qg, e7, jE, e8, e9, qh, jF, qi int32
	var jG, bw, fa, cA, cB, jH, fb, qj, fc, jI, fd, fe, qk, jJ, ql, jK int32
	var bx, ff, ag, jL, fg, jM, fh, fi, fj, cC, jN, fk, fl, fm, jO, fn int32
	var fo, fp, cD, jP, fq, fr, fs, jQ, ft, fu, fv, cE, jR, fw, fx, jS int32
	var by, jT, jU, jV, qm, qn, qo, qp, jW, cF, fy, jX, jY, jZ, j0, fz int32
	var j1, j2, j3, j4, fA, j5, j6, j7, j8, j9, fB, ka, ah, ax, ai, bz int32
	var qq, fC, cG, cH, fD, kb, fE, kc, kd, fF, cI, fG, cJ, ke, kf, kg int32
	var fH, fI, cK, kh, fJ, ki, kj, fK, aj, ay, kk, kl, km, cL, kn, ko int32
	var kp, fL, kq, kr, fM, cM, ks, kt, fN, fO, fP, ku, kv, kw, kx, cN int32
	var aQ, qr, qs, ky, qt, fQ, kz, ak, kA, cO, kB, cP, kC, kD, kE, fR int32
	var kF, fS, kG, cQ, fT, kH, kI, kJ, kK, qu, qv, fU, qw, fV, qx, kL int32
	var qy, fW, fX, kM, kN, fY, qz, kO, fZ, cR, kP, qA, f0, kQ, al, kR int32
	var cS, kS, cT, kT, kU, kV, f1, kW, f2, kX, cU, f3, kY, kZ, k0, k1 int32
	var qB, qC, f4, qD, f5, qE, k2, qF, f6, f7, k3, k4, f8, qG, k5, f9 int32
	var cV, qH, k6, ga, qI, k7, cW, H, qJ, qK, qL, gb, qM, k8, qN, gc int32
	var k9, qO, gd, la, lb, qP, ge, lc, az, aR, cX, ld, le, lf, gf, lg int32
	var lh, gg, cY, li, gh, cZ, c0, gi, lj, lk, ll, lm, qQ, qR, ln, c1 int32
	var qS, am, I, qT, lo, lp, lq, gj, lr, ls, lt, gk, lu, gl, lv, gm int32
	var lw, lx, aA, aS, c2, ly, lz, lA, gn, lB, lC, gp, c3, lD, gq, c4 int32
	var c5, gr, lE, lF, lG, lH, lI, an, X, gs, lJ, gt, bA, gu, qU, lK int32
	var gv, qV, lL, lM, c6, lN, lO, lP, gw, lQ, lR, gx, c7, lS, lT, gy int32
	var gz, gA, lU, lV, lW, lX, qW, c8, c9, da, lY, J, lZ, ma, mb, bB int32
	var gB, mc, qX, md, qY, me, qZ, mf, mg, q0, q1, q2, mh, mi, mj, gC int32
	var mk, ml, mm, gD, mn, gE, mo, gF, mp, mq, aB, aT, db, mr, ms, mt int32
	var gG, mu, mv, gH, dc, mw, gI, dd, de, gJ, mx, my, mz, mA, df, q3 int32
	var dg, mB, mC, mD, gK, mE, mF, gL, dh, mG, gM, di, dj, gN, mH, mI int32
	var mJ, mK, mL, mM, aU, aV, aW, mN, aX, aY, aC, gO, K, q4, ao, q5 int32
	var k, aD, u, q6, gP, mO, dk, bC, dl, aZ, mP, mQ, gQ, mR, q7, mS int32
	var q8, q9, ra, mT, mU, mV, mW, mX, rb, mY, mZ, m0, gR, m1, gS, gT int32
	var rc, dm, rd, gU, dn, do, gV, gW, re, bD, rf, rg, m2, gX, gY, Y int32
	var rh, ri, m3, rj, rk, dp, bE, bF, dq, rl, m4, m5, m6, dr, rm, m7 int32
	var m8, m9, na, nb, rn, ro, rp, a0, nc, nd, rq, rr, rs, ne, rt, nf int32
	var ru, rv, rw, aE, ng, nh, rx, a1, ni, aF, a2, bG, ap, aG, a3, Z int32
	var aa, aH, aI, gZ, g0, ry, nj, a4, rz, rA, nk, nl, rB, nm, g1, rC int32
	var nn, no, g2, rD, g3, ds, g4, rE, rF, g5, g6, rG, rH, np, g7, rI int32
	var g8, rJ, dt, rK, g9, nq, nr, ns, nt, ha, hb, hc, hd, rL, he, hf int32
	var rM, rN, rO, rP, du, nu, a5, bH, dv, nv, hg, nw, rQ, nx, hh, ab int32
	var rR, rS, A, rT, rU, rV, ny, nz, nA, rW, rX, rY, rZ, hi, r0, r1 int32
	var nB, r2, r3, nC, r4, r5, g, bI, aJ, bJ, a6, r6, nD, r7, r8, q int32
	var r9, nE, nF, sa, nG, sb, sc, sd, se, hj, sf, sg, sh, si, sj, sk int32
	var sl, nH, sm, sn, ac, nI, so, sp, sq, sr, ss, ad, hk, hl, dw, hm int32
	var nJ, nK, st, su, sv, sw, nL, dx, sx, nM, hn, bK, ho, sy, sz, hp int32
	var aK, sA, sB, nN, dy, sC, sD, dz, nO, sE, sF, sG, sH, nP, nQ, sI int32
	var aL, a7, nR, bL, nS, hq, dA, dB, hr, a8, dC, hs, ht, sJ, sK, hu int32
	var sL, sM, hv, nT, dD, hw, bM, hx, sN, sO, hy, nU, aq, sP, nV, sQ int32
	var hz, nW, nX, sR, sS, sT, sU, hA, sV, nY, sW, sX, sY, sZ, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, s0, s1, s2, nZ, s3, s4, s5, s6, s7 int32
	var s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, n0, bN, L, n1, n2 int32
	var n3, n4, dE, bO, bP, hK, n5, n6, n7, hL, hM, hN, r, v, tj, n8 int32
	var a9, ba, ae, tk, N, O int32
	var tl, dF, dG, tm, tn, to, tp, P, tq, dH, dI, tr, ts, tt, tu, Q float64
	var n9, tv, bb, hO, hP, hQ, hR, hS, oa, ar, as, ob, oc, bQ, bR, dJ float64
	var od, oe, of, og, dK, oh, oi, oj, ok, dL, ol, om, on, oo, op, oq float64
	var or, os float64
	var tw, tx, ty, tz, ot, ou, ov, ow, hT, tA, tB, ox, hU, oy, oz, tC int64
	var oA, oB, tD, bS, tE, tF, tG, tH, tI int64
	_, _, _, _, _, _ = pn, pL, pQ, rl, rm, s3
	e = 0
	oC = m.G0
	aM = oC - 96
	m.G0 = aM
	oD = m.G0
	bc = oD - 16
	m.G0 = bc
	dM = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dM) <= 1072243195 {
		goto bg
	}
	if 2146435072 <= uint32(dM) {
		P = base.F64_sub(l5, l5)
		goto h
	}
	m.StepsLeft = b - 1
	oE = Fn23617(m, l5, bc)
	a = m.M
	b = m.StepsLeft
	dF = *(*float64)(unsafe.Add(a, uint32(bc)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(bc)))
	switch oE&3 - 1 {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	}
	m.StepsLeft = b - 1
	tm = Fn23616(m, dG, dF)
	a = m.M
	b = m.StepsLeft
	P = tm
h:
	m.G0 = bc + 16
	oF = m.G0
	bd = oF - 16
	m.G0 = bd
	dN = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dN) <= 1072243195 {
		goto bk
	}
	if 2146435072 <= uint32(dN) {
		goto bl
	}
	m.StepsLeft = b - 1
	oG = Fn23617(m, l5, bd)
	a = m.M
	b = m.StepsLeft
	dH = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	dI = *(*float64)(unsafe.Add(a, uint32(bd)))
	switch oG&3 - 1 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	default:
	}
	m.StepsLeft = b - 1
	tr = Fn23618(m, dI, dH, 1)
	a = m.M
	b = m.StepsLeft
	Q = tr
i:
	m.G0 = bd + 16
	hV = 0
	if l0 == hV {
		aN = hV
		goto af
	}
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if oH != 0 {
		aN = 1
		goto af
	}
	aN = base.B2i32(uint32(l2+255) < 511)
af:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+40)) = hW
	n9 = float64(1.05)
	if l9 == hW {
		bb = n9
		goto ag
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	if oI&1 == 0 {
		bb = n9
		goto ag
	}
	tv = *(*float64)(unsafe.Add(a, uint32(l9)+8))
	bb = tv
ag:
	m.StepsLeft = b - 1
	bT = Fn13614(m, 32, 9429, 9430, 9431)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, _consts[10]))
	if oK != 0 {
		l = l0
		x = l1
		D = l2
		iE = l3
		hS = l4
		oa = bb
		iF = l6
		iG = l7
		d = l8
		i = l9
		iH = e
		c = aM
		eE = e
		y = bT
		iI = e
		iJ = e
		iK = e
		iL = e
		iM = e
		iN = e
		iO = e
		b5 = aN
		ar = P
		as = Q
		goto ah
	}
	oL = *(*int32)(unsafe.Add(a, _consts[10]))
	if oL != 0 {
		el = l0
		em = l1
		en = l2
		eo = l3
		hO = l4
		hP = bb
		ep = l6
		eq = l7
		er = l8
		es = l9
		et = e
		eu = e
		b3 = aM
		ev = e
		b4 = bT
		ew = e
		ex = e
		ey = e
		ez = e
		eA = e
		eB = e
		eC = e
		eD = aN
		hQ = P
		hR = Q
		goto N
	}
	m.StepsLeft = b - 1
	w = Fn23725(m, 16)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto bp
	}
bq:
	if w == 0 {
		iB = 7
		goto ai
	}
	if w != 0 {
		goto br
	}
	dP = 6
bs:
	if dP != 0 {
		goto bt
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn13684(m, h, 11311168)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11323000)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11325208)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11327472)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11332160)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11334472)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11334608)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11334920)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11335904)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11336504)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11337100)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11339156)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11401856)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11402028)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11402256)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11404164)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11404272)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11404356)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11404440)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13684(m, h, 11404564)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
bu:
	dQ = *(*int32)(unsafe.Add(a, _consts[11]))
	o8 = m.G0
	p = o8 - 432
	m.G0 = p
	bU = 8837452
	bV = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hY = Fn23705(m, bU, 61)
	a = m.M
	b = m.StepsLeft
	if bU == hY {
		goto bv
	}
	dR = hY - bU
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[12]))))
	if o9 != 0 {
		be = bV
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, _consts[13]))
	if dS == 0 {
		be = bV
		goto v
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hZ == 0 {
		be = bV
		goto v
	}
	dT = hZ
	dU = dS + 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pa = Fn23715(m, bU, dT, dR)
	a = m.M
	b = m.StepsLeft
	if pa == 0 {
		goto bx
	}
by:
	h1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if h1 != 0 {
		dT = h1
		dU = dU + 4
		goto bw
	}
	be = bV
v:
	dV = be
bz:
	if dV == 0 {
		goto e
	}
	B = dV
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch dW {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bB
	case 9:
		ek = B
		goto aj
	default:
	}
	if dW == 32 {
		ek = B
		goto aj
	}
bB:
	dX = dW
	C = 0
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = dX & 255
	if base.B2i32(h2 == 0)|base.B2i32(h2 == 58) != 0 {
		goto bD
	}
	bW = p + 288 + C
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(dX)
	bf = B + C
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bf+1))))
	h3 = 0
	if base.B2i32(dY == h3)|base.B2i32(dY == 58) == h3 {
		goto bE
	}
	h5 = C + 1
	bg = h5
	R = h5 + B
w:
	pd = 0
	*(*uint8)(unsafe.Add(a, uint32(p+288+bg))) = uint8(pd)
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(B == R)|base.B2i32(pe != 58) != 0 {
		goto e
	}
	bh = 1
	S = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = S + R
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if base.B2i32(d1 == 0)|base.B2i32(d1 == 61) != 0 {
		goto bG
	}
	bY = p + 144 + S
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(d1)
	h8 = bX + 2
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if base.B2i32(d2 == 0)|base.B2i32(d2 == 61) != 0 {
		goto bH
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+1))) = uint8(d2)
	h9 = bX + 3
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if base.B2i32(d3 == 0)|base.B2i32(d3 == 61) != 0 {
		goto bI
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+2))) = uint8(d3)
	ia = bX + 4
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if base.B2i32(d4 == 0)|base.B2i32(d4 == 61) != 0 {
		goto bJ
	}
	*(*uint8)(unsafe.Add(a, uint32(bY+3))) = uint8(d4)
	ib = 4
	d5 = S + ib
	if d5 != 128 {
		bh = bh + ib
		S = d5
		goto bF
	}
	bi = 129
	bj = 128
	af = d5 + R + 1
x:
	pf = 0
	*(*uint8)(unsafe.Add(a, uint32(p+144+bj))) = uint8(pf)
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if base.B2i32(bi == 1)|base.B2i32(pg != 61) != 0 {
		goto e
	}
	T = 0
	bk = 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = T + af
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	switch d6 {
	case 0, 9:
		goto ak
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bL
	default:
	}
	if d6 == 32 {
		goto ak
	}
bL:
	b0 = T + p
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(d6)
	ih = bZ + 2
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	switch d7 {
	case 0, 9:
		goto al
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bM
	default:
	}
	if d7 == 32 {
		goto al
	}
bM:
	*(*uint8)(unsafe.Add(a, uint32(b0+1))) = uint8(d7)
	ii = bZ + 3
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	switch d8 {
	case 0, 9:
		goto am
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bN
	default:
	}
	if d8 == 32 {
		goto am
	}
bN:
	*(*uint8)(unsafe.Add(a, uint32(b0+2))) = uint8(d8)
	ij = bZ + 4
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	switch d9 {
	case 0, 9:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bO
	default:
	}
	if d9 == 32 {
		goto an
	}
bO:
	*(*uint8)(unsafe.Add(a, uint32(b0+3))) = uint8(d9)
	ik = 4
	ea = T + ik
	if ea != 128 {
		T = ea
		bk = bk + ik
		goto bK
	}
	bl = 128
	au = ea + af + 1
	bm = 129
y:
	ph = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+p))) = uint8(ph)
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch ip {
	case 0, 9:
		goto bP
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto e
	default:
	}
	if ip != 32 {
		goto e
	}
bP:
	if bm == 1 {
		goto e
	}
	iq = p + 288
	ir = p + 144
	if dQ == 0 {
		goto j
	}
	eb = 0
	if base.B2i32(p == eb)|(base.B2i32(iq == eb)|base.B2i32(ir == eb)) != 0 {
		goto j
	}
	ec = dQ + 20
	is = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	it = ec + is<<2
	if is == 0 {
		bn = ec
		goto ao
	}
	b1 = ec
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b1)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	iu = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if base.B2i32(ed == 0)|base.B2i32(ed != iv) != 0 {
		eh = ed
		ei = iv
		goto ap
	}
	ee = iu + 1
	ef = p + 289
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if b2 == 0 {
		eh = b2
		ei = eg
		goto ap
	}
	iw = 1
	if b2 == eg {
		ee = ee + iw
		ef = ef + iw
		goto bR
	}
	eh = b2
	ei = eg
ap:
	if eh-ei == 0 {
		bn = b1
		goto ao
	}
	ej = b1 + 4
	if uint32(ej) < uint32(it) {
		b1 = ej
		goto bQ
	}
	bn = ej
ao:
	if bn == it {
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bn)))
	pk = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(pk)+32))
	if iy == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	iz = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, ix, 8505588)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if iz == 0 {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if iA == 0 {
		goto j
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = b - 1
	pn = m.T0[iA].(func(*base.Module, int32, int32, int32, int32) int32)(m, pm, ir, p, 1)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
j:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if pp == 0 {
		goto e
	}
	ek = au
aj:
	B = ek + 1
	goto bA
bg:
	if uint32(dM) < 1044816030 {
		P = float64(1)
		goto h
	}
	m.StepsLeft = b - 1
	tl = Fn23616(m, l5, float64(0))
	a = m.M
	b = m.StepsLeft
	P = tl
	goto h
bj:
	m.StepsLeft = b - 1
	tp = Fn23618(m, dG, dF, 1)
	a = m.M
	b = m.StepsLeft
	P = tp
	goto h
bi:
	m.StepsLeft = b - 1
	to = Fn23616(m, dG, dF)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(to)
	goto h
bh:
	m.StepsLeft = b - 1
	tn = Fn23618(m, dG, dF, 1)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(tn)
	goto h
bk:
	if uint32(dN) < 1045430272 {
		Q = l5
		goto i
	}
	m.StepsLeft = b - 1
	tq = Fn23618(m, l5, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	Q = tq
	goto i
bl:
	Q = base.F64_sub(l5, l5)
	goto i
bo:
	m.StepsLeft = b - 1
	tu = Fn23616(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_neg(tu)
	goto i
bn:
	m.StepsLeft = b - 1
	tt = Fn23618(m, dI, dH, 1)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_neg(tt)
	goto i
bm:
	m.StepsLeft = b - 1
	ts = Fn23616(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	Q = ts
	goto i
a:
	m.StepsLeft = b
	return 0
d:
	m.G0 = N + 96
	m.StepsLeft = b
	return O
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iE
	if i != 0 {
		goto bS
	}
	iP = iH
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 46120084
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iP
	pt = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	b6 = Fn13616(m, pt, c+44)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if b6 == 0 {
		goto bU
	}
	f = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if i == 0 {
		goto bV
	}
	iR = 96
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7&4 != 0 {
		goto bW
	}
	eF = iR
	eG = iR
bX:
	if b7&16 != 0 {
		goto bY
	}
bZ:
	if b7&2 != 0 {
		goto b0
	}
	eH = eE
b1:
	if b7&128 == 0 {
		ca = eF
		cb = eG
		bo = eH
		goto aq
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	m.StepsLeft = b - 1
	b8 = Fn23713(m, pB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b9 = Fn5042(m, b8+1)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b9
	if b9 == 0 {
		goto b2
	}
	if b8 != 0 {
		goto b3
	}
b4:
	pF = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+b8))) = uint8(pF)
	ca = eF
	cb = eG
	bo = eH
aq:
	ob = float64(65536)
	iS = base.I32_trunc_sat_f64_s(base.F64_mul(ar, ob))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iS
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iS
	iT = base.I32_trunc_sat_f64_s(base.F64_mul(as, ob))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iT
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = iU - iT
	E = c + 56
	if f == iU {
		goto ar
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = iV
	if E == iV {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cd = 31
	iW = cc >> (uint(cd) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iX = ce >> (uint(cd) % 32)
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iY = cf >> (uint(cd) % 32)
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	iZ = cg >> (uint(cd) % 32)
	eI = cc ^ iW - iW | (ce ^ iX - iX | (cf ^ iY - iY | (cg ^ iZ - iZ)))
	if eI <= 0 {
		goto as
	}
	if 32768 <= uint32(eI) {
		goto b5
	}
	ci = cg
	cj = cf
	ck = ce
	cl = cc
b6:
	i0 = 0
	i1 = cj * ck
	i2 = ci * cl
	i3 = i2 - i1
	if i3 < i0 {
		goto b7
	}
	i4 = i3
b8:
	if uint32(int32(uint32(ck*ck+cl*cl+cj*cj+ci*ci)>>5)) < uint32(i4) {
		goto b9
	}
as:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(F))) = 65536
	eJ = F
ca:
	pI = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if pI != 65536 {
		goto at
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if pJ == 65536 {
		i5 = 2
		goto cb
	}
at:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	i5 = 3
cb:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	pK = *(*int32)(unsafe.Add(a, uint32(F+16)+4))
	if pK == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i5
ar:
	m.StepsLeft = b - 1
	pL = Fn13665(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eK == 0 {
		goto O
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL == 0 {
		goto O
	}
	pN = *(*int32)(unsafe.Add(a, uint32(eL)+96))
	if pN == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+88)) = eK
O:
	i6 = base.I32_trunc_sat_f64_s(base.F64_mul(hS, float64(64)))
	i7 = 300
	m.StepsLeft = b - 1
	pO = Fn13678(m, f, i6, i7, i7)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if pO != 0 {
		goto au
	}
	if b5 != 0 {
		goto cc
	}
cd:
	eO = *(*int32)(unsafe.Add(a, uint32(f)+36))
	i8 = 0
	if i8 < eO {
		goto ce
	}
	i9 = i8
cf:
	cm = 0
	eP = cm
	ja = cm
	cn = cm
	G = cm
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == i9 {
		bp = ja
		goto q
	}
	pV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = *(*int32)(unsafe.Add(a, uint32(pV+eP)))
	switch bo {
	case 0:
		goto ch
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	default:
		ae = G
	}
f:
	eP = eP + 4
	ja = s
	cn = cn + 1
	G = ae
	goto cg
N:
	if eu == 0 {
		l = el
		x = em
		D = en
		iE = eo
		hS = hO
		oa = hP
		iF = ep
		iG = eq
		d = er
		i = es
		iH = et
		c = b3
		eE = ev
		y = b4
		iI = ew
		iJ = ex
		iK = ey
		iL = ez
		iM = eA
		iN = eB
		iO = eC
		b5 = eD
		ar = hQ
		as = hR
		goto ah
	}
	m.StepsLeft = b - 1
	Fn13615(m, b4)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	N = b3
	O = 8397553
	goto d
ai:
	if iB != 0 {
		el = l0
		em = l1
		en = l2
		eo = l3
		hO = l4
		hP = bb
		ep = l6
		eq = l7
		er = l8
		es = l9
		et = e
		eu = -1
		b3 = aM
		ev = e
		b4 = bT
		ew = e
		ex = e
		ey = e
		ez = e
		eA = e
		eB = e
		eC = e
		eD = aN
		hQ = P
		hR = Q
		goto N
	}
	m.StepsLeft = b - 1
	iC = Fn13614(m, 6, 9433, 9434, 9435)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = iC
	if iC != 0 {
		goto cl
	}
	iD = -2
cm:
	el = l0
	em = l1
	en = l2
	eo = l3
	hO = l4
	hP = bb
	ep = l6
	eq = l7
	er = l8
	es = l9
	et = e
	eu = iD
	b3 = aM
	ev = e
	b4 = bT
	ew = e
	ex = e
	ey = e
	ez = e
	eA = e
	eB = e
	eC = e
	eD = aN
	hQ = P
	hR = Q
	goto N
bp:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 8772
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 8773
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 8774
	goto bq
br:
	oM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	at = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, w, 208)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if at != 0 {
		goto cn
	}
	hX = 64
co:
	dP = hX
	goto bs
cn:
	dO = 0
	base.MemoryFill(m, at+16, dO, int32(188))
	*(*int32)(unsafe.Add(a, uint32(at)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dO
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 64424509442
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, _consts[11])) = at
	hX = dO
	goto co
bt:
	m.StepsLeft = b - 1
	Fn23726(m, w)
	a = m.M
	b = m.StepsLeft
	goto bu
e:
	m.G0 = p + 432
	iB = dP
	goto ai
bv:
	dV = 0
	goto bz
cp:
	be = h0 + 1
	goto v
bx:
	h0 = dT + dR
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	if pb == 61 {
		goto cp
	}
	goto by
bD:
	bg = C
	R = B + C
	goto w
cq:
	bg = 128
	R = bf + 4
	goto w
cr:
	h7 = C + 2
	bg = h7
	R = h7 + B
	goto w
cs:
	h6 = C + 3
	bg = h6
	R = h6 + B
	goto w
bE:
	*(*uint8)(unsafe.Add(a, uint32(bW+1))) = uint8(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bf+2))))
	if base.B2i32(dZ == 0)|base.B2i32(dZ == 58) != 0 {
		goto cr
	}
	*(*uint8)(unsafe.Add(a, uint32(bW+2))) = uint8(dZ)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+3))))
	if base.B2i32(d0 == 0)|base.B2i32(d0 == 58) != 0 {
		goto cs
	}
	*(*uint8)(unsafe.Add(a, uint32(bW+3))) = uint8(d0)
	if C == 124 {
		goto cq
	}
	h4 = 4
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(bf+h4))))
	dX = pc
	C = C + h4
	goto bC
bG:
	ig = S + 1
	bi = ig
	bj = S
	af = ig + R
	goto x
bJ:
	ie = 3
	bi = bh + ie
	bj = S | ie
	af = ia
	goto x
bI:
	id = 2
	bi = bh + id
	bj = S | id
	af = h9
	goto x
bH:
	ic = 1
	bi = bh + ic
	bj = S | ic
	af = h8
	goto x
ak:
	io = T + 1
	bl = T
	au = af + io
	bm = io
	goto y
an:
	in = 3
	bl = T | in
	au = ij
	bm = bk + in
	goto y
am:
	im = 2
	bl = T | im
	au = ii
	bm = bk + im
	goto y
al:
	il = 1
	bl = T | il
	au = ih
	bm = bk + il
	goto y
cl:
	iD = 0
	goto cm
bS:
	ps = *(*int32)(unsafe.Add(a, uint32(i)))
	iP = ps & 96
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	pw = *(*int32)(unsafe.Add(a, _consts[10]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+8))
	N = c
	O = px
	goto d
bV:
	iQ = 96
	ca = iQ
	cb = iQ
	bo = eE
	goto aq
bW:
	py = *(*int32)(unsafe.Add(a, uint32(i)+24))
	pz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eF = pz
	eG = py
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bZ
b0:
	pA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eH = pA
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	N = c
	O = 8468688
	goto d
b3:
	pE = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	base.MemoryCopy(m, b9, pE, b8)
	goto b4
b9:
	tw = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = tx
	pG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if pG|pH != 0 {
		goto at
	}
	eJ = E
	goto ca
b5:
	ch = 17 - base.I32_clz(eI)
	ci = cg >> (uint(ch) % 32)
	cj = cf >> (uint(ch) % 32)
	ck = ce >> (uint(ch) % 32)
	cl = cc >> (uint(ch) % 32)
	goto b6
b7:
	i4 = i0 - (i1 + i2)
	goto b8
au:
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	N = c
	O = 8656010
	goto d
cc:
	m.StepsLeft = b - 1
	pQ = Fn13665(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eM == 0 {
		goto P
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN == 0 {
		goto P
	}
	pS = *(*int32)(unsafe.Add(a, uint32(eN)+96))
	if pS == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(eN)+88)) = eM
P:
	m.StepsLeft = b - 1
	pT = Fn13678(m, f, i6, ca, cb)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if pT != 0 {
		goto au
	}
	goto cd
ce:
	i9 = eO
	goto cf
q:
	jd = base.B2i32(eO <= cn)
	je = 0
	jf = jd & base.B2i32(G != je)
	if jd^jf == je {
		goto ct
	}
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	N = c
	O = 8736252
	goto d
cj:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pX != 1651074869 {
		ae = G
		goto f
	}
	bp = s
	goto q
ci:
	pW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pW == 1936353651 {
		bp = s
		goto q
	}
	ae = G
	goto f
ck:
	jb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if jb == 1094992451 {
		bp = s
		goto q
	}
	if G != 0 {
		ae = G
		goto f
	}
	if jb == 1634889070 {
		goto cu
	}
	jc = 0
cv:
	ae = jc
	goto f
ch:
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if co == 1970170211 {
		bp = s
		goto q
	}
	if G != 0 {
		ae = G
		goto f
	}
	if base.B2i32(co == 1094992451)|base.B2i32(co == 1937337698) != 0 {
		ae = s
		goto f
	}
	if co != 1094995778 {
		ae = 0
		goto f
	}
	ae = s
	goto f
cu:
	jc = s
	goto cv
av:
	m.StepsLeft = b - 1
	q4 = Fn23713(m, gO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn5043(m, 4, q4)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	k = gO
	aD = iJ
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		goto cx
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gS == 0 {
		goto Q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if gT == 0 {
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(gT)+96))
	if rc == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(gT)+88)) = gS
Q:
	if aD == 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	dm = Fn5042(m, aD*24)
	a = m.M
	b = m.StepsLeft
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if dm == 0 {
		goto aw
	}
	gU = 0
	dn = gU
	do = ao
	gV = gU
	gW = gU
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dn == aD {
		aE = dm
		ng = aD
		goto ax
	}
	re = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	bD = Fn13659(m, f, re)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if i != 0 {
		goto cA
	}
cB:
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gX = 0
	if m2&4|base.B2i32(m2&64 == gX)|(base.B2i32(gV == gX)|base.B2i32(bD == gX)) != 0 {
		goto ay
	}
	gY = 0
	Y = c + 80
	if base.B2i32(f == gY)|base.B2i32(Y == gY) == gY {
		goto cC
	}
az:
	m.StepsLeft = b - 1
	rn = Fn13621(m, f, bD, 0)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if rn != 0 {
		goto cD
	}
	a0 = gW + dm
	*(*int32)(unsafe.Add(a, uint32(a0))) = bD
	*(*int64)(unsafe.Add(a, uint32(a0+12))) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if nc != 0 {
		goto cE
	}
cF:
	rr = *(*int32)(unsafe.Add(a, uint32(f)+84))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+40))
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = dn
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = ne
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(do)))
	switch rt - 10 {
	case 0, 3:
		nf = ne
		goto cG
	default:
	}
	nf = bD
cG:
	dn = dn + 1
	do = do + 4
	gV = nf
	gW = gW + 24
	goto cz
aA:
	gO = d
	K = 0
	goto av
cH:
	m.StepsLeft = b - 1
	n = Fn5042(m, 1024)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	if n == 0 {
		goto aA
	}
	p9 = m.G0
	o = p9 - 48
	m.G0 = o
	m.StepsLeft = b - 1
	qa = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(qa) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 46119056
	eR = *(*int32)(unsafe.Add(a, _consts[14]))
	if 4294967293 < uint32(eR-9) {
		goto cJ
	}
	jm = 8
	*(*int32)(unsafe.Add(a, _consts[14])) = jm
	jn = jm
	cr = eR
cK:
	t = 1
	bq = jn
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = 0
	if base.B2i32(t == jo)|base.B2i32(1 < uint32(bq-7)) == jo {
		goto cL
	}
	if base.B2i32(cr == 8)|base.B2i32(bq != 7) == 0 {
		goto cM
	}
	e0 = bq
cN:
	if e0 == 7 {
		goto cO
	}
	jT = e0
cP:
	jU = 8919143
	switch jT - 2 {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	case 5:
		goto cV
	case 6:
		goto cW
	default:
		cN = 8965933
		aQ = jU
	}
R:
	m.StepsLeft = b - 1
	Fn14473(m, 7, cN, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	qs = 8847487
	ky = 44716880
	qt = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if qt != 0 {
		goto cX
	}
	fQ = ky
cY:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	ak = ky
	kA = 117
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kz == 0 {
		kI = ak
		goto aB
	}
	cO = kz
	kB = kA
	cP = fQ
	kC = ak
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 255
	kE = cO | 32
	if base.B2i32(244 < uint32((cO-59)&kD))|base.B2i32(228 < uint32((kE-124)&kD)) != 0 {
		goto c0
	}
	fR = cP + 1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	if kF != 0 {
		cO = kF
		cP = fR
		goto aC
	}
	fS = fR
	kG = 32
c1:
	if kG&255 != kB {
		goto aD
	}
	cQ = kC + 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+1)))
	if fT == 0 {
		kI = cQ
		goto aB
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if kH != 0 {
		cO = fT
		kB = kH
		cP = fS + 1
		kC = cQ
		goto aC
	}
	kJ = fT
	kK = cQ
c2:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	if kJ != qu {
		goto aD
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if qv != 0 {
		goto c3
	}
	kL = ak
c4:
	cR = kL - 44716879
c5:
	if cR == -1 {
		goto aE
	}
	kP = 44716880
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if qA != 0 {
		goto c6
	}
	f0 = kP
c7:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	al = kP
	kR = 117
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kQ == 0 {
		kZ = al
		goto aF
	}
	cS = kQ
	kS = kR
	cT = f0
	kT = al
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = 255
	kV = cS | 32
	if base.B2i32(244 < uint32((cS-59)&kU))|base.B2i32(228 < uint32((kV-124)&kU)) != 0 {
		goto c9
	}
	f1 = cT + 1
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if kW != 0 {
		cS = kW
		cT = f1
		goto aG
	}
	f2 = f1
	kX = 32
da:
	if kX&255 != kS {
		goto aH
	}
	cU = kT + 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	if f3 == 0 {
		kZ = cU
		goto aF
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if kY != 0 {
		cS = f3
		kS = kY
		cT = f2 + 1
		kT = cU
		goto aG
	}
	k0 = f3
	k1 = cU
db:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	if k0 != qB {
		goto aH
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if qC != 0 {
		goto dc
	}
	k2 = al
dd:
	cV = k2 - 44716879
de:
	if cV == -1 {
		goto aE
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[16]))))
	if uint32(qH) < 216 {
		goto df
	}
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	H = -1
z:
	if H == -1 {
		goto dg
	}
	m.StepsLeft = b - 1
	qQ = Fn23713(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 1024
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = qQ + 1
	m.StepsLeft = b - 1
	qR = Fn23603(m, H, o+36, o+44, o+32, o+40)
	a = m.M
	b = m.StepsLeft
	if qR == -1 {
		goto dh
	}
	if H&1 == 0 {
		goto di
	}
A:
	lI = 0
	an = lI
	X = lI
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[17]))))
	lJ = 0
	if base.B2i32(gs == lJ)|base.B2i32(1023 < X) == lJ {
		goto dk
	}
	if 1024 <= X {
		goto dl
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = uint8(qW)
aI:
	m.StepsLeft = b - 1
	q0 = Fn23713(m, 46118032)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(q0) {
		goto dm
	}
	df = 46118032
	if (df^n)&3 != 0 {
		goto dn
	}
	dg = *(*int32)(unsafe.Add(a, _consts[18]))
	mB = -2139062144
	if (16843008-dg|dg)&mB != mB {
		gM = df
		di = dg
		dj = n
		goto aJ
	}
	mC = df
	mD = dg
	gK = n
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = mD
	mE = 4
	mF = gK + mE
	gL = mC + mE
	dh = *(*int32)(unsafe.Add(a, uint32(gL)))
	mG = -2139062144
	if (16843008-dh|dh)&mG == mG {
		mC = gL
		mD = dh
		gK = mF
		goto do
	}
	gM = gL
	di = dh
	dj = mF
aJ:
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(di)
	if di&255 == 0 {
		goto S
	}
	gN = gM + 1
	mH = dj
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = 1
	mJ = mH + mI
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(mK)
	if mK != 0 {
		gN = gN + mI
		mH = mJ
		goto dp
	}
S:
	m.G0 = o + 48
	gO = n
	K = n
	goto av
ct:
	pY = m.G0
	cp = pY - 16
	m.G0 = cp
	if jf != 0 {
		goto dq
	}
	aO = bp
dr:
	if base.B2i32(f == 0)|base.B2i32(aO == 0) != 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if eQ == 0 {
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if jg <= 0 {
		goto B
	}
	cq = eQ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if pZ != aO {
		goto aK
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if jh == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+96))
	p0 = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(p0)+32))
	if jj == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ji, 8485385)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if jk == 0 {
		goto C
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(jk)))
	m.StepsLeft = b - 1
	p3 = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, aO, cp+8)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	if p3 != 0 {
		goto C
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if p5&-2 == 14 {
		goto aK
	}
C:
	p6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = p6
B:
	m.G0 = cp + 16
	if bo == 1 {
		goto cH
	}
	goto aA
dq:
	aO = G
	goto dr
aK:
	jl = cq + 4
	if uint32(jl) < uint32(eQ+jg<<2) {
		cq = jl
		goto ds
	}
	goto B
cI:
	m.StepsLeft = b - 1
	Fn14472(m, 8707251, 0)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto S
cJ:
	jn = eR
	cr = 8
	goto cK
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = aC
	t = aX
	bq = aC
	j = aY
	goto c
aL:
	aX = z
	aY = av
	aC = mN
	goto k
l:
	aX = aU
	aY = aV
	aC = aW
	goto k
aM:
	aU = mL
	aV = mM
	aW = 5
	goto l
cL:
	av = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
	if z == 0 {
		t = z
		j = av
		goto c
	}
	if z == 27 {
		goto dt
	}
	bt = 6
	jv = 255
	if base.B2i32(uint32((z+127)&jv) < 13)|base.B2i32(uint32((z+113)&jv) < 17) != 0 {
		mN = bt
		goto aL
	}
	if z == 142 {
		goto du
	}
	if uint32((z+95)&255) <= 62 {
		goto dv
	}
	if uint32((z+16)&255) < 15 {
		goto dw
	}
	if z&240 != 224 {
		t = z
		j = av
		goto c
	}
	cv = j + 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	eX = base.I32_extend8_s(aP)
	if base.B2i32(eX < -95)|base.B2i32(uint32((aP+-64)&255) < 63) != 0 {
		aU = aP
		aV = cv
		aW = bt
		goto l
	}
	if uint32((eX+3)&255) < 2 {
		mL = aP
		mM = cv
		goto aM
	}
	if -4 < eX {
		t = aP
		j = cv
		goto c
	}
	eY = aP
	eZ = cv
aN:
	aU = eY
	aV = eZ
	aW = 7
	goto l
dt:
	br = j + 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	switch bs - 36 {
	case 0:
		goto dx
	case 1, 2, 3:
		t = bs
		j = br
		goto c
	case 4:
		goto dy
	default:
	}
	if bs != 75 {
		t = bs
		j = br
		goto c
	}
	aU = bs
	aV = br
	aW = 4
	goto l
dy:
	jr = 3
	js = 73
	jt = j + jr
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(br+d))))
	if ju != js {
		t = ju
		j = jt
		goto c
	}
	aX = js
	aY = jt
	aC = jr
	goto k
dx:
	eS = j + 3
	jp = 66
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(br+d))))
	if eT == jp {
		goto dz
	}
	jq = 64
	if eT != jq {
		t = eT
		j = eS
		goto c
	}
	aX = jq
	aY = eS
	aC = 2
	goto k
dz:
	aX = jp
	aY = eS
	aC = 1
	goto k
du:
	cs = j + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	if uint32((aw+32)&255) < 29 {
		aU = aw
		aV = cs
		aW = bt
		goto l
	}
	jw = base.I32_extend8_s(aw)
	if base.B2i32(jw < -95)|base.B2i32(uint32((aw+-64)&255) < 63) != 0 {
		aU = aw
		aV = cs
		aW = bt
		goto l
	}
	if -32 <= jw {
		t = aw
		j = cs
		goto c
	}
	eY = aw
	eZ = cs
	goto aN
dv:
	bu = j + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(av+d))))
	if uint32((V+16)&255) < 15 {
		mL = V
		mM = bu
		goto aM
	}
	if uint32((V+95)&255) < 63 {
		eY = V
		eZ = bu
		goto aN
	}
	if V&240 == 224 {
		goto dA
	}
	if 160 <= uint32(V) {
		t = V
		j = bu
		goto c
	}
	aX = V
	aY = bu
	aC = bt
	goto k
dA:
	jx = 7
	*(*int32)(unsafe.Add(a, _consts[14])) = jx
	W = V
	eU = jx
	ct = bu
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(eU != 7)|base.B2i32(uint32(W) < 64) != 0 {
		t = W
		bq = eU
		j = ct
		goto c
	}
	eV = 7
	if uint32(W) < 129 {
		cu = eV
		goto T
	}
	jy = 142
	if base.B2i32(W != jy)&base.B2i32(uint32(W) < 160)|base.B2i32(uint32(W) < uint32(jy)) == 0 {
		goto dC
	}
	eW = 6
dD:
	*(*int32)(unsafe.Add(a, _consts[14])) = eW
	cu = eW
T:
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(ct+d))))
	W = qc
	eU = cu
	ct = ct + 1
	goto dB
dC:
	if uint32(W) < 253 {
		cu = eV
		goto T
	}
	if W == 255 {
		cu = eV
		goto T
	}
	eW = 5
	goto dD
dw:
	mN = 5
	goto aL
cM:
	*(*int32)(unsafe.Add(a, _consts[14])) = cr
	e0 = cr
	goto cN
cO:
	cw = 8859023
	cx = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jz = Fn23705(m, cw, 61)
	a = m.M
	b = m.StepsLeft
	if cw == jz {
		goto dE
	}
	e1 = jz - cw
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[19]))))
	if qd != 0 {
		bv = cx
		goto D
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[13]))
	if e2 == 0 {
		bv = cx
		goto D
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e2)))
	if jA == 0 {
		bv = cx
		goto D
	}
	e3 = jA
	e4 = e2 + 4
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qe = Fn23715(m, cw, e3, e1)
	a = m.M
	b = m.StepsLeft
	if qe == 0 {
		goto dG
	}
dH:
	jC = *(*int32)(unsafe.Add(a, uint32(e4)))
	if jC != 0 {
		e3 = jC
		e4 = e4 + 4
		goto dF
	}
	bv = cx
D:
	e5 = bv
dI:
	if e5 != 0 {
		ag = e5
		goto U
	}
	cy = 8875364
	cz = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jD = Fn23705(m, cy, 61)
	a = m.M
	b = m.StepsLeft
	if cy == jD {
		goto dJ
	}
	e6 = jD - cy
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[20]))))
	if qg != 0 {
		bw = cz
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if e7 == 0 {
		bw = cz
		goto E
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jE == 0 {
		bw = cz
		goto E
	}
	e8 = jE
	e9 = e7 + 4
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qh = Fn23715(m, cy, e8, e6)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto dL
	}
dM:
	jG = *(*int32)(unsafe.Add(a, uint32(e9)))
	if jG != 0 {
		e8 = jG
		e9 = e9 + 4
		goto dK
	}
	bw = cz
E:
	fa = bw
dN:
	if fa != 0 {
		ag = fa
		goto U
	}
	cA = 8869574
	cB = 0
	m.StepsLeft = b - 1
	Fn23540(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jH = Fn23705(m, cA, 61)
	a = m.M
	b = m.StepsLeft
	if cA == jH {
		goto dO
	}
	fb = jH - cA
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[21]))))
	if qj != 0 {
		bx = cB
		goto F
	}
	fc = *(*int32)(unsafe.Add(a, _consts[13]))
	if fc == 0 {
		bx = cB
		goto F
	}
	jI = *(*int32)(unsafe.Add(a, uint32(fc)))
	if jI == 0 {
		bx = cB
		goto F
	}
	fd = jI
	fe = fc + 4
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qk = Fn23715(m, cA, fd, fb)
	a = m.M
	b = m.StepsLeft
	if qk == 0 {
		goto dQ
	}
dR:
	jK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if jK != 0 {
		fd = jK
		fe = fe + 4
		goto dP
	}
	bx = cB
F:
	ff = bx
dS:
	if ff != 0 {
		ag = ff
		goto U
	}
	by = 5
V:
	*(*int32)(unsafe.Add(a, _consts[14])) = by
	jT = by
	goto cP
U:
	jL = 6
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jM = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if base.B2i32(fg == 0)|base.B2i32(fg != jM) != 0 {
		fk = fg
		fl = jM
		goto aO
	}
	fh = ag + 1
	fi = 8836120
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if cC == 0 {
		fk = cC
		fl = fj
		goto aO
	}
	jN = 1
	if cC == fj {
		fh = fh + jN
		fi = fi + jN
		goto dT
	}
	fk = cC
	fl = fj
aO:
	if fk-fl == 0 {
		by = jL
		goto V
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jO = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if base.B2i32(fm == 0)|base.B2i32(fm != jO) != 0 {
		fq = fm
		fr = jO
		goto aP
	}
	fn = ag + 1
	fo = 8713726
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if cD == 0 {
		fq = cD
		fr = fp
		goto aP
	}
	jP = 1
	if cD == fp {
		fn = fn + jP
		fo = fo + jP
		goto dU
	}
	fq = cD
	fr = fp
aP:
	if fq-fr == 0 {
		by = jL
		goto V
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	jQ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(fs == 0)|base.B2i32(fs != jQ) != 0 {
		fw = fs
		fx = jQ
		goto aQ
	}
	ft = ag + 1
	fu = 8861710
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if cE == 0 {
		fw = cE
		fx = fv
		goto aQ
	}
	jR = 1
	if cE == fv {
		ft = ft + jR
		fu = fu + jR
		goto dV
	}
	fw = cE
	fx = fv
aQ:
	if fw-fx != 0 {
		goto dW
	}
	jS = 6
dX:
	by = jS
	goto V
dE:
	e5 = 0
	goto dI
dY:
	bv = jB + 1
	goto D
dG:
	jB = e3 + e1
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if qf == 61 {
		goto dY
	}
	goto dH
dJ:
	fa = 0
	goto dN
dZ:
	bw = jF + 1
	goto E
dL:
	jF = e8 + e6
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	if qi == 61 {
		goto dZ
	}
	goto dM
dO:
	ff = 0
	goto dS
d0:
	bx = jJ + 1
	goto F
dQ:
	jJ = fd + fb
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if ql == 61 {
		goto d0
	}
	goto dR
dW:
	jS = 5
	goto dX
cQ:
	cN = 8965956
	aQ = 8494469
	goto R
aR:
	cF = 46119056
	fy = 1024
	if (cF^d)&3 != 0 {
		goto d1
	}
	if d&3 == 0 {
		goto d2
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(jX)
	if jX == 0 {
		goto d3
	}
	jY = 46119057
	jZ = 1023
	j0 = 0
	fz = d + 1
	if base.B2i32(fz&3 == j0)|0 == j0 {
		goto d4
	}
	ah = jZ
	ax = fz
	ai = jY
	bz = 1
G:
	if bz == 0 {
		fK = ai
		goto aS
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if qq == 0 {
		goto d5
	}
	if uint32(ah) < 4 {
		cI = ah
		fG = ax
		cJ = ai
		goto aT
	}
	fC = ah
	cG = ax
	cH = ai
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cG)))
	kb = -2139062144
	if (16843008-fD|fD)&kb != kb {
		ke = fC
		kf = cG
		kg = cH
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fD
	fE = 4
	kc = cH + fE
	kd = cG + fE
	fF = fC - fE
	if 3 < uint32(fF) {
		fC = fF
		cG = kd
		cH = kc
		goto d6
	}
	cI = fF
	fG = kd
	cJ = kc
aT:
	if cI == 0 {
		fK = cJ
		goto aS
	}
	ke = cI
	kf = fG
	kg = cJ
d7:
	fH = ke
	fI = kf
	cK = kg
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(kh)
	if kh == 0 {
		goto d9
	}
	fJ = 1
	ki = cK + fJ
	kj = fH - fJ
	if kj != 0 {
		fH = kj
		fI = fI + fJ
		cK = ki
		goto d8
	}
	fK = ki
aS:
	aj = 0
	ay = fK
m:
	if aj != 0 {
		goto ea
	}
eb:
	kk = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(kk)
	if jW == kk {
		goto A
	}
	kl = 46118032
	km = 46119056
	cL = *(*int32)(unsafe.Add(a, _consts[17]))
	kn = -2139062144
	if (16843008-cL|cL)&kn != kn {
		kt = km
		fN = cL
		fO = kl
		goto ec
	}
	ko = km
	kp = cL
	fL = kl
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = kp
	kq = 4
	kr = fL + kq
	fM = ko + kq
	cM = *(*int32)(unsafe.Add(a, uint32(fM)))
	ks = -2139062144
	if (16843008-cM|cM)&ks == ks {
		ko = fM
		kp = cM
		fL = kr
		goto ed
	}
	kt = fM
	fN = cM
	fO = kr
ec:
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(fN)
	if fN&255 == 0 {
		goto ee
	}
	fP = kt + 1
	ku = fO
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = 1
	kw = ku + kv
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(kx)
	if kx != 0 {
		fP = fP + kv
		ku = kw
		goto ef
	}
ee:
	goto aI
aU:
	jW = 1
	goto aR
cS:
	m.StepsLeft = b - 1
	Fn14473(m, 7, 8964126, 0)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14472(m, 8964100, 0)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto aU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn14473(m, 7, 8964385, 0)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	goto aU
cU:
	cN = 8965913
	aQ = 8836125
	goto R
cT:
	jV = 0
	m.StepsLeft = b - 1
	Fn14473(m, 7, 8966062, jV)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	jW = jV
	goto aR
cR:
	cN = 8965986
	aQ = jU
	goto R
d1:
	cI = fy
	fG = d
	cJ = cF
	goto aT
d2:
	ah = fy
	ax = d
	ai = cF
	bz = 1
	goto G
d3:
	aj = fy
	ay = cF
	goto m
d4:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(j1)
	if j1 == 0 {
		aj = jZ
		ay = jY
		goto m
	}
	j2 = 46119058
	j3 = 1022
	j4 = 0
	fA = d + 2
	if base.B2i32(fA&3 == j4)|0 != j4 {
		ah = j3
		ax = fA
		ai = j2
		bz = 1
		goto G
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(j5)
	if j5 == 0 {
		aj = j3
		ay = j2
		goto m
	}
	j6 = 3
	j7 = 46119059
	j8 = 1021
	j9 = 0
	fB = d + j6
	if base.B2i32(fB&j6 == j9)|0 != j9 {
		ah = j8
		ax = fB
		ai = j7
		bz = 1
		goto G
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(ka)
	if ka == 0 {
		aj = j8
		ay = j7
		goto m
	}
	ah = 1020
	ax = d + 4
	ai = 46119060
	bz = 1
	goto G
d5:
	aj = ah
	ay = ai
	goto m
d9:
	aj = fH
	ay = cK
	goto m
ea:
	base.MemoryFill(m, ay, int32(0), aj)
	goto eb
df:
	k6 = 1
	ga = cR<<(uint(k6)%32) | cV<<16 | k6
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[16]))))
	k7 = qI - 202
	if 8 < uint32(k7) {
		H = ga
		goto z
	}
	if int32(1)<<(uint(k7)%32)&263 == 0 {
		H = ga
		goto z
	}
	m.StepsLeft = b - 1
	cW = Fn23725(m, 8)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		H = -1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cW))) = ga
	H = cW
	goto z
cX:
	fQ = qs
	goto cY
eg:
	cR = -1
	goto c5
aD:
	m.StepsLeft = b - 1
	qy = Fn23713(m, ak)
	a = m.M
	b = m.StepsLeft
	fW = qy + ak
	fX = fW + 1
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if kM == 0 {
		goto eh
	}
	kO = fX
	fZ = kM
ei:
	if fZ != 0 {
		ak = kO
		kA = fZ
		goto cZ
	}
	goto eg
aB:
	kJ = 0
	kK = kI
	goto c2
c0:
	fS = cP
	kG = kE
	goto c1
c3:
	fU = ak
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qw = Fn23713(m, fU)
	a = m.M
	b = m.StepsLeft
	fV = qw + fU + 1
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	if qx != 0 {
		fU = fV
		goto ej
	}
	kL = fV
	goto c4
eh:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(fW+2))))
	if 128 < uint32(kN) {
		goto ek
	}
	fY = fX + kN*-5 + 322
el:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	kO = fY
	fZ = qz
	goto ei
ek:
	fY = fW + 3
	goto el
c6:
	f0 = aQ
	goto c7
em:
	cV = -1
	goto de
aH:
	m.StepsLeft = b - 1
	qF = Fn23713(m, al)
	a = m.M
	b = m.StepsLeft
	f6 = qF + al
	f7 = f6 + 1
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	if k3 == 0 {
		goto en
	}
	k5 = f7
	f9 = k3
eo:
	if f9 != 0 {
		al = k5
		kR = f9
		goto c8
	}
	goto em
aF:
	k0 = 0
	k1 = kZ
	goto db
c9:
	f2 = cT
	kX = kV
	goto da
dc:
	f4 = al
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qD = Fn23713(m, f4)
	a = m.M
	b = m.StepsLeft
	f5 = qD + f4 + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if qE != 0 {
		f4 = f5
		goto ep
	}
	k2 = f5
	goto dd
en:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+2))))
	if 128 < uint32(k4) {
		goto eq
	}
	f8 = f7 + k4*-5 + 322
er:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	k5 = f8
	f9 = qG
	goto eo
eq:
	f8 = f6 + 3
	goto er
dg:
	m.StepsLeft = b - 1
	Fn14472(m, 8534789, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, _consts[0]))
	if qK == 28 {
		goto es
	}
et:
	gb = 46119056
	if (d^gb)&3 != 0 {
		goto eu
	}
	if d&3 == 0 {
		az = d
		aR = gb
		goto H
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(k8)
	if k8 == 0 {
		goto r
	}
	qN = 46119057
	gc = d + 1
	if gc&3 == 0 {
		goto ev
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(k9)
	if k9 == 0 {
		goto r
	}
	qO = 46119058
	gd = d + 2
	if gd&3 == 0 {
		goto ew
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(la)
	if la == 0 {
		goto r
	}
	lb = 3
	qP = 46119059
	ge = d + lb
	if ge&lb == 0 {
		goto ex
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(lc)
	if lc == 0 {
		goto r
	}
	az = d + 4
	aR = 46119060
H:
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	ld = -2139062144
	if (16843008-cX|cX)&ld != ld {
		gh = az
		cZ = cX
		c0 = aR
		goto aV
	}
	le = az
	lf = cX
	gf = aR
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = lf
	lg = 4
	lh = gf + lg
	gg = le + lg
	cY = *(*int32)(unsafe.Add(a, uint32(gg)))
	li = -2139062144
	if (16843008-cY|cY)&li == li {
		le = gg
		lf = cY
		gf = lh
		goto ey
	}
	gh = gg
	cZ = cY
	c0 = lh
aV:
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(cZ)
	if cZ&255 == 0 {
		goto r
	}
	gi = gh + 1
	lj = c0
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 1
	ll = lj + lk
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(lm)
	if lm != 0 {
		gi = gi + lk
		lj = ll
		goto ez
	}
r:
	goto A
es:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8847487
	m.StepsLeft = b - 1
	Fn14472(m, 8999106, o+16)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	goto et
eu:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gh = d
	cZ = qM
	c0 = gb
	goto aV
ev:
	az = gc
	aR = qN
	goto H
ew:
	az = gd
	aR = qO
	goto H
ex:
	az = ge
	aR = qP
	goto H
I:
	m.StepsLeft = b - 1
	Fn14472(m, c1, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+32))
	I = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if (I^am)&3 != 0 {
		goto eA
	}
	if I&3 == 0 {
		aA = I
		aS = am
		goto J
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(lo)
	if lo == 0 {
		goto s
	}
	lp = 1
	lq = am + lp
	gj = I + lp
	if gj&3 == 0 {
		goto eB
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	*(*uint8)(unsafe.Add(a, uint32(lq))) = uint8(lr)
	if lr == 0 {
		goto s
	}
	ls = 2
	lt = am + ls
	gk = I + ls
	if gk&3 == 0 {
		goto eC
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(lu)
	if lu == 0 {
		goto s
	}
	gl = 3
	lv = am + gl
	gm = I + gl
	if gm&gl == 0 {
		goto eD
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(lw)
	if lw == 0 {
		goto s
	}
	lx = 4
	aA = I + lx
	aS = am + lx
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ly = -2139062144
	if (16843008-c2|c2)&ly != ly {
		gq = aA
		c4 = c2
		c5 = aS
		goto aW
	}
	lz = aA
	lA = c2
	gn = aS
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = lA
	lB = 4
	lC = gn + lB
	gp = lz + lB
	c3 = *(*int32)(unsafe.Add(a, uint32(gp)))
	lD = -2139062144
	if (16843008-c3|c3)&lD == lD {
		lz = gp
		lA = c3
		gn = lC
		goto eE
	}
	gq = gp
	c4 = c3
	c5 = lC
aW:
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(c4)
	if c4&255 == 0 {
		goto s
	}
	gr = gq + 1
	lE = c5
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = 1
	lG = lE + lF
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	*(*uint8)(unsafe.Add(a, uint32(lG))) = uint8(lH)
	if lH != 0 {
		gr = gr + lF
		lE = lG
		goto eF
	}
s:
	if H&1 == 0 {
		goto eG
	}
eH:
	goto A
eI:
	c1 = 8983605
	goto I
dh:
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	switch ln - 25 {
	case 0:
		goto eJ
	case 1, 2:
		goto eK
	case 3:
		c1 = 8643469
		goto I
	default:
	}
	if ln == 1 {
		goto eI
	}
eK:
	c1 = 8599894
	goto I
eJ:
	c1 = 8643440
	goto I
di:
	m.StepsLeft = b - 1
	Fn23726(m, H)
	a = m.M
	b = m.StepsLeft
	goto A
eA:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	gq = I
	c4 = qT
	c5 = am
	goto aW
eB:
	aA = gj
	aS = lq
	goto J
eC:
	aA = gk
	aS = lt
	goto J
eD:
	aA = gm
	aS = lv
	goto J
eG:
	m.StepsLeft = b - 1
	Fn23726(m, H)
	a = m.M
	b = m.StepsLeft
	goto eH
aX:
	an = mf + 1
	X = mg
	goto dj
K:
	lY = bA << 3
	J = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[29])))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+uint32(_consts[30]))))
	if c9 == 0 {
		goto eL
	}
	if uint32(J-110) < 13 {
		goto eM
	}
	ma = J
eN:
	if da != 0 {
		goto eO
	}
	mb = J
eP:
	bB = mb
W:
	gB = bB & 255
	if 127 < uint32(gB) {
		goto eQ
	}
	mc = 225
eR:
	qX = base.B2i32(uint32(gB) < 159)
	if uint32(gB) < 159 {
		goto eS
	}
	md = 130
eT:
	qY = bB + md ^ 128
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[31]))) = uint8(qY)
	if uint32(lZ) < 160 {
		goto eU
	}
	me = -176
eV:
	qZ = (me+lZ)<<1 - qX ^ 128
	*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = uint8(qZ)
	mf = c8
	mg = X + 2
	goto aX
aY:
	c8 = an + gt
	c9 = gt
	da = gu
	goto K
dk:
	if gs != 142 {
		*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[18]))) = uint8(gs)
		mf = an
		mg = X + 1
		goto aX
	}
	gt = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[26]))))
	gu = 0
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[27]))))
	if qU != 142 {
		goto aY
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[28]))))
	if lK&254 != 222 {
		goto aY
	}
	gv = an + 3
	if lK != 222 {
		c8 = gv
		c9 = gt
		da = base.B2i32(uint32((bA+54)&255) < 5)
		goto K
	}
	if !(uint32((bA+74)&255) < 15) {
		c8 = gv
		c9 = base.B2i32(bA != 179) & base.B2i32(uint32((bA+49)&255) < 251)
		da = gu
		goto K
	}
	c8 = gv
	c9 = 0
	da = gu
	goto K
dl:
	m.StepsLeft = b - 1
	Fn14472(m, 8418324, 0)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	lL = 46118032
	lM = 46119056
	c6 = *(*int32)(unsafe.Add(a, _consts[17]))
	lN = -2139062144
	if (16843008-c6|c6)&lN != lN {
		lT = lM
		gy = c6
		gz = lL
		goto eW
	}
	lO = lM
	lP = c6
	gw = lL
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = lP
	lQ = 4
	lR = gw + lQ
	gx = lO + lQ
	c7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	lS = -2139062144
	if (16843008-c7|c7)&lS == lS {
		lO = gx
		lP = c7
		gw = lR
		goto eX
	}
	lT = gx
	gy = c7
	gz = lR
eW:
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gy)
	if gy&255 == 0 {
		goto eY
	}
	gA = lT + 1
	lU = gz
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = 1
	lW = lU + lV
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(lX)
	if lX != 0 {
		gA = gA + lV
		lU = lW
		goto eZ
	}
eY:
	goto aI
eL:
	if base.B2i32(12 < uint32(J-110))&base.B2i32(30 <= uint32(J-74)) == 0 {
		goto e0
	}
	if base.B2i32(J != 69)&base.B2i32(J != 131) != 0 {
		bB = J
		goto W
	}
	bB = 148
	goto W
e0:
	bB = J + 1
	goto W
eM:
	ma = J + 2
	goto eN
eO:
	mb = ma
	goto eP
eQ:
	mc = 224
	goto eR
eS:
	md = mc
	goto eT
eU:
	me = -112
	goto eV
dm:
	m.StepsLeft = b - 1
	Fn14472(m, 8415096, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if (d^n)&3 != 0 {
		goto e1
	}
	if d&3 == 0 {
		aB = d
		aT = n
		goto L
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(mh)
	if mh == 0 {
		goto t
	}
	mi = 1
	mj = n + mi
	gC = d + mi
	if gC&3 == 0 {
		goto e2
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	*(*uint8)(unsafe.Add(a, uint32(mj))) = uint8(mk)
	if mk == 0 {
		goto t
	}
	ml = 2
	mm = n + ml
	gD = d + ml
	if gD&3 == 0 {
		goto e3
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	*(*uint8)(unsafe.Add(a, uint32(mm))) = uint8(mn)
	if mn == 0 {
		goto t
	}
	gE = 3
	mo = n + gE
	gF = d + gE
	if gF&gE == 0 {
		goto e4
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	*(*uint8)(unsafe.Add(a, uint32(mo))) = uint8(mp)
	if mp == 0 {
		goto t
	}
	mq = 4
	aB = d + mq
	aT = n + mq
L:
	db = *(*int32)(unsafe.Add(a, uint32(aB)))
	mr = -2139062144
	if (16843008-db|db)&mr != mr {
		gI = aB
		dd = db
		de = aT
		goto aZ
	}
	ms = aB
	mt = db
	gG = aT
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = mt
	mu = 4
	mv = gG + mu
	gH = ms + mu
	dc = *(*int32)(unsafe.Add(a, uint32(gH)))
	mw = -2139062144
	if (16843008-dc|dc)&mw == mw {
		ms = gH
		mt = dc
		gG = mv
		goto e5
	}
	gI = gH
	dd = dc
	de = mv
aZ:
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(dd)
	if dd&255 == 0 {
		goto t
	}
	gJ = gI + 1
	mx = de
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = 1
	mz = mx + my
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(mA)
	if mA != 0 {
		gJ = gJ + my
		mx = mz
		goto e6
	}
t:
	goto S
e1:
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gI = d
	dd = q2
	de = n
	goto aZ
e2:
	aB = gC
	aT = mj
	goto L
e3:
	aB = gD
	aT = mm
	goto L
e4:
	aB = gF
	aT = mo
	goto L
dn:
	q3 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	gM = df
	di = q3
	dj = n
	goto aJ
n:
	*(*int32)(unsafe.Add(a, uint32(ao+aD<<2))) = ba
	k = a9
	aD = aD + 1
	goto cw
b:
	tj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if tj == 1937337698 {
		goto e7
	}
	n8 = r
e8:
	a9 = k + v
	ba = n8
	goto n
X:
	if hL != 59 {
		goto e9
	}
	r = hM
	v = hN + 1
	goto b
a0:
	hL = n6
	hM = n7
	hN = 8
	goto X
fa:
	n4 = gP
	dE = 0
	bO = 3
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO == 8 {
		n6 = n4
		n7 = dE
		goto a0
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(k+bO))))
	if uint32((bP-65)&255) < 6 {
		goto fc
	}
	if uint32((bP-97)&255) < 6 {
		goto fd
	}
	if 9 < uint32((bP-48)&255) {
		hL = bP
		hM = dE
		hN = bO
		goto X
	}
	hK = -48
a1:
	n5 = bP + hK
	n4 = n5
	dE = n5 + dE<<4
	bO = bO + 1
	goto fb
a2:
	bN = 1
	L = n0 & 255
	if uint32(L) < 192 {
		r = L
		v = bN
		goto b
	}
	if uint32(L) <= 223 {
		goto fe
	}
	if 239 < uint32(L) {
		r = L
		v = bN
		goto b
	}
	n2 = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if n2&192 != 128 {
		r = L
		v = bN
		goto b
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if n3&192 != 128 {
		r = L
		v = bN
		goto b
	}
	r = n3&63 | (n2<<6&4032 | L<<12&61440)
	v = 3
	goto b
cx:
	switch bo {
	case 0:
		goto ff
	case 1:
		goto fg
	case 2:
		goto fh
	default:
	}
	a9 = k + 1
	ba = u
	goto n
fh:
	gR = k + 1
	if uint32(u) < 161 {
		a9 = gR
		ba = u
		goto n
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	if m1 == 0 {
		a9 = gR
		ba = u
		goto n
	}
	a9 = k + 2
	ba = u<<8 | m1
	goto n
fg:
	if 93 < uint32((u+95)&255) {
		goto fi
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if u&1 != 0 {
		goto fj
	}
	mU = 125
fk:
	mV = mT&127 + mU
	mW = u & 127
	if 94 < uint32(mW) {
		goto fl
	}
	mX = 129
fm:
	rb = base.I32_div_s(base.I32_extend8_s(mW-33), int32(2))
	mY = k + 1
	mZ = mV | (mX+base.I32_extend8_s(rb))<<8 + base.B2i32(126 < uint32(mV))
	m0 = base.B2i32(mT != 0)
fn:
	a9 = mY + m0
	ba = mZ
	goto n
ff:
	if u != 38 {
		n0 = u
		goto a2
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if q6 == 35 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 80
	aZ = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = 38
	if aZ == 9 {
		goto fq
	}
	mQ = 1
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+aZ+mQ))))
	if gQ == 0 {
		r = mP
		v = mQ
		goto b
	}
	mR = c + 80 + aZ
	if gQ == 59 {
		goto fr
	}
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(gQ)
	aZ = aZ + 1
	goto fp
fo:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gP&223 == 88 {
		goto fa
	}
	mO = gP
	dk = 0
	bC = 2
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC == 8 {
		n6 = mO
		n7 = dk
		goto a0
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(k+bC))))
	if 9 < uint32((dl-48)&255) {
		hL = dl
		hM = dk
		hN = bC
		goto X
	}
	mO = dl
	dk = dk*10 + dl - 48
	bC = bC + 1
	goto fs
fq:
	r = mP
	v = 1
	goto b
fr:
	q7 = 0
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(q7)
	m.StepsLeft = b - 1
	mS = Fn23690(m, c+72, 45871552, 252, 8, 9432)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if mS != 0 {
		ra = *(*int32)(unsafe.Add(a, uint32(mS)+4))
		r = ra
		v = aZ + 2
		goto b
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n0 = q9
	goto a2
fi:
	mY = k
	mZ = u
	m0 = 1
	goto fn
fj:
	mU = 31
	goto fk
fl:
	mX = 193
	goto fm
ax:
	nh = D >> 31
	rx = D ^ nh - nh
	a1 = 0
	ni = D & 16777215
	oc = base.F64_convert_i32_s(cb)
	bQ = base.F64_convert_i32_s(iG)
	bR = base.F64_convert_i32_s(iF)
	dJ = base.F64_convert_i32_s(ca)
	aF = a1
	a2 = a1
	bG = a1
	ap = a1
	aG = a1
	a3 = iK
	Z = iL
	aa = iM
	aH = iN
	aI = iO
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != ng {
		goto fu
	}
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	if aE != 0 {
		goto fv
	}
fw:
	if i == 0 {
		goto Y
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s2&16 == 0 {
		goto Y
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if nZ == 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_mul(dJ, base.F64_convert_i32_s(ap-bG)), float64(19200))
	m.StepsLeft = b - 1
	s3 = Fn23682(m, nZ+Z, 8652247, c)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
Y:
	if x != 0 {
		goto fx
	}
fy:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn13670(m, s5)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto fz
	}
fA:
	if K != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	N = c
	O = 0
	goto d
cy:
	aE = iI
	ng = 0
	goto ax
aw:
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	N = c
	O = 8422455
	goto d
ay:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	goto az
cA:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rg&8 != 0 {
		goto ay
	}
	goto cB
cC:
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	rh = *(*int32)(unsafe.Add(a, uint32(f)+96))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(ri)+76))
	if m3 != 0 {
		goto fD
	}
fE:
	goto az
fD:
	m.StepsLeft = b - 1
	rj = m.T0[m3].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, gV, bD, Y)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	if rj == 0 {
		goto fF
	}
fG:
	goto fE
fF:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ty = int64(*(*int32)(unsafe.Add(a, uint32(dp)+16)))
	tz = int64(*(*int32)(unsafe.Add(a, uint32(Y))))
	ot = ty * tz
	ou = 63
	ov = 32768
	ow = 16
	hT = int64(uint64(ot+ot>>(uint(ou)%64)+ov) >> (uint(ow) % 64))
	bE = base.I32_wrap_i64(hT)
	*(*int32)(unsafe.Add(a, uint32(Y))) = bE
	tA = int64(*(*int32)(unsafe.Add(a, uint32(dp)+20)))
	tB = int64(*(*int32)(unsafe.Add(a, uint32(Y)+4)))
	ox = tA * tB
	hU = int64(uint64(ox+ox>>(uint(ou)%64)+ov) >> (uint(ow) % 64))
	bF = base.I32_wrap_i64(hU)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bF
	oy = int64(*(*uint16)(unsafe.Add(a, uint32(dp)+12)))
	if uint64(oy) <= 24 {
		goto fH
	}
	m6 = bE
fI:
	oA = int64(*(*uint16)(unsafe.Add(a, uint32(dp)+14)))
	if uint64(oA) <= 24 {
		goto fJ
	}
	m9 = bF
fK:
	na = 32
	nb = -64
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = (m9 + na) & nb
	*(*int32)(unsafe.Add(a, uint32(Y))) = (m6 + na) & nb
	goto fG
fH:
	dq = 0
	rl = base.B2i32(bE < dq)
	if bE < dq {
		goto fL
	}
	oz = hT & 4294967295
fM:
	tC = base.I64_div_u_s(oz*oy+12, int64(25))
	m4 = base.I32_wrap_i64(tC)
	if bE < dq {
		goto fN
	}
	m5 = m4
fO:
	m6 = m5
	goto fI
fL:
	oz = 0 - base.I64_extend32_s(hT)
	goto fM
fN:
	m5 = dq - m4
	goto fO
fJ:
	dr = 0
	rm = base.B2i32(bF < dr)
	if bF < dr {
		goto fP
	}
	oB = hU & 4294967295
fQ:
	tD = base.I64_div_u_s(oB*oA+12, int64(25))
	m7 = base.I32_wrap_i64(tD)
	if bF < dr {
		goto fR
	}
	m8 = m7
fS:
	m9 = m8
	goto fK
fP:
	oB = 0 - base.I64_extend32_s(hU)
	goto fQ
fR:
	m8 = dr - m7
	goto fS
cD:
	m.StepsLeft = b - 1
	Fn4982(m, dm)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto aw
cE:
	nd = a0 - 20
	rq = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = rq + nc
	goto cF
a3:
	if K != 0 {
		goto fT
	}
fU:
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, aE)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	N = c
	O = 8395392
	goto d
a4:
	if K != 0 {
		goto fV
	}
fW:
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, aE)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	N = c
	O = 8634180
	goto d
fu:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gZ == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 == 0 {
		goto Z
	}
	ry = *(*int32)(unsafe.Add(a, uint32(g0)+96))
	if ry == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+88)) = gZ
Z:
	nj = 0
	a4 = aE + a2*24
	rz = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	rA = *(*int32)(unsafe.Add(a, uint32(ao+rz<<2)))
	switch rA - 10 {
	case 0:
		goto fX
	default:
	case 3:
		hB = aF
		hC = bG
		hD = nj
		hE = aG
		hF = a3
		hG = Z
		hH = aa
		hI = aH
		hJ = aI
		goto a5
	}
	nk = *(*int32)(unsafe.Add(a, uint32(a4)))
	nl = 0
	if base.B2i32(i == nl)|base.B2i32(a2 == nl) != 0 {
		g5 = Z
		g6 = aa
		goto a6
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rB&16 == 0 {
		g5 = Z
		g6 = aa
		goto a6
	}
	if aa == 0 {
		goto fY
	}
	nn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if Z+20 <= aa {
		g3 = nn
		ds = Z
		g4 = aa
		goto a7
	}
	no = aa + 100
	m.StepsLeft = b - 1
	g2 = Fn14471(m, nn, no)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g2
	if g2 == 0 {
		goto a3
	}
	g3 = g2
	ds = Z
	g4 = no
a7:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(base.F64_mul(dJ, base.F64_convert_i32_s(ap-bG)), float64(19200))
	m.StepsLeft = b - 1
	rE = Fn23682(m, g3+ds, 9013255, c+16)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	g5 = rE + ds
	g6 = g4
a6:
	m.StepsLeft = b - 1
	rG = Fn13621(m, f, nk, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if rG != 0 {
		goto a4
	}
	np = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if x == 0 {
		ha = aF
		hb = aG
		hc = aH
		hd = aI
		goto a8
	}
	g7 = ap + np
	rI = *(*int32)(unsafe.Add(a, uint32(U)+32))
	g8 = rI + ap
	rJ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	dt = a3 - rJ
	rK = *(*int32)(unsafe.Add(a, uint32(U)+28))
	g9 = dt + rK
	if a2 == 0 {
		goto fZ
	}
	if aF < g9 {
		goto f0
	}
	nq = aF
f1:
	if aG < g7 {
		goto f2
	}
	nr = aG
f3:
	if dt < aH {
		goto f4
	}
	ns = aH
f5:
	if g8 < aI {
		goto f6
	}
	nt = aI
f7:
	ha = nq
	hb = nr
	hc = ns
	hd = nt
a8:
	rL = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if b5 != 0 {
		goto f8
	}
f9:
	hB = ha
	hC = ap
	hD = ap + np
	hE = hb
	hF = a3 + rL
	hG = g5
	hH = g6
	hI = hc
	hJ = hd
a5:
	aF = hB
	a2 = a2 + 1
	bG = hC
	ap = hD
	aG = hE
	a3 = hF
	Z = hG
	aa = hH
	aH = hI
	aI = hJ
	goto ft
fX:
	hB = aF
	hC = bG
	hD = nj
	hE = aG
	hF = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(base.F64_mul(hS, oa), float64(64)), float64(300)), float64(72)), base.F64_convert_i32_s(a3))) & -64
	hG = Z
	hH = aa
	hI = aH
	hJ = aI
	goto a5
fY:
	nm = 100
	m.StepsLeft = b - 1
	g1 = Fn5042(m, nm)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g1
	if g1 != 0 {
		g3 = g1
		ds = 0
		g4 = nm
		goto a7
	}
	goto a3
fZ:
	ha = g9
	hb = g7
	hc = dt
	hd = g8
	goto a8
f0:
	nq = g9
	goto f1
f2:
	nr = g7
	goto f3
f4:
	ns = dt
	goto f5
f6:
	nt = g8
	goto f7
f8:
	he = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if he == 0 {
		goto aa
	}
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	if hf == 0 {
		goto aa
	}
	rM = *(*int32)(unsafe.Add(a, uint32(hf)+96))
	if rM == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(hf)+88)) = he
aa:
	m.StepsLeft = b - 1
	rN = Fn13621(m, f, nk, int32(uint32(D)>>19)&4096)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	if rN != 0 {
		goto a4
	}
	rP = m.G0
	du = rP - 16
	m.G0 = du
	nu = 0
	a5 = c + 72
	if base.B2i32(U == nu)|base.B2i32(a5 == nu) != 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if bH == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if dv != 1398163232 {
		goto ga
	}
	ab = 11408136
ab:
	rR = *(*int32)(unsafe.Add(a, uint32(bH)))
	rS = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	A = Fn13622(m, rR, rS, du+12)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	rU = *(*int32)(unsafe.Add(a, uint32(du)+12))
	if rU != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	rV = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = rV
	ny = *(*int32)(unsafe.Add(a, uint32(U)+64))
	if uint32(ny-2097152) < 4290772993 {
		hi = ab
		goto a9
	}
	nz = *(*int32)(unsafe.Add(a, uint32(U)+68))
	if uint32(nz-2097152) < 4290772993 {
		hi = ab
		goto a9
	}
	nA = 10
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = nz << (uint(nA) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ny << (uint(nA) % 32)
	rW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	m.StepsLeft = b - 1
	rX = m.T0[rW].(func(*base.Module, int32, int32) int32)(m, A, U)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	if rX == 0 {
		goto gb
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hi = rZ
a9:
	r0 = *(*int32)(unsafe.Add(a, uint32(A)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	nB = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	if nB != 0 {
		goto gc
	}
gd:
	m.StepsLeft = b - 1
	Fn13624(m, r1, A)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
u:
	m.G0 = du + 16
	nC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	r4 = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	if r4 == 1651078259 {
		ad = nC
		goto ba
	}
	r5 = m.G0
	g = r5 - 224
	m.G0 = g
	bI = 6
	if a5 == 0 {
		ac = bI
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if aJ == 0 {
		ac = bI
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bJ == 0 {
		ac = bI
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if a6 == 0 {
		ac = bI
		goto g
	}
	if a6 == 11408072 {
		goto ge
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	if r6 == 0 {
		ac = bI
		goto g
	}
	nD = 0
	base.MemoryFill(m, g+68, nD, int32(152))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = nD
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bS
	r7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = r7
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bJ
	r8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.StepsLeft = b - 1
	q = Fn13622(m, r8, 52, g+8)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nE != 0 {
		ac = nE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1651078259
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 11408072
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	nF = g - -64
	sa = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	m.StepsLeft = b - 1
	nG = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, aJ, nF)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if nG == 0 {
		goto gf
	}
	hj = nG
gg:
	if a6 == 11408136 {
		goto gh
	}
gi:
	if hj == 0 {
		goto gj
	}
	sj = *(*int32)(unsafe.Add(a, uint32(q)))
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(sl)+12))
	if nH != 0 {
		goto gk
	}
gl:
	m.StepsLeft = b - 1
	Fn13624(m, sk, q)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	ac = hj
g:
	m.G0 = g + 224
	nI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ac == 0 {
		ad = nI
		goto ba
	}
	m.StepsLeft = b - 1
	Fn14538(m, nI)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if K != 0 {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	Fn4982(m, ao)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13615(m, y)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, aE)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	N = c
	O = 8634156
	goto d
ga:
	if dv == 1651078259 {
		ab = 11408072
		goto ab
	}
	if dv == 1869968492 {
		ab = 11408104
		goto ab
	}
	if bH == 0 {
		goto bb
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bH)+148))
	if nv == 0 {
		goto bb
	}
	hg = nv
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(nw)+16))
	if dv == rQ {
		hh = nw
		goto gq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if nx != 0 {
		hg = nx
		goto gp
	}
bb:
	hh = 0
gq:
	if hh != 0 {
		ab = hh + 20
		goto ab
	}
	goto u
gb:
	*(*int32)(unsafe.Add(a, uint32(a5))) = A
	goto u
gc:
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto gd
ba:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+46)))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+44)))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	nJ = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	nK = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	st = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	su = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	sv = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	od = base.F64_convert_i32_s(ap + sv)
	oe = base.F64_convert_i32_s(a3 - sw)
	of = float64(19200)
	nL = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_sub(bQ, base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(as, od), base.F64_mul(ar, oe)), oc), of)), base.F64_convert_i32_s(su)))
	dx = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(ar, od), base.F64_mul(as, oe)), dJ), of), bR), base.F64_convert_i32_s(st)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	sx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if sx != 0 {
		goto gr
	}
	hw = 1
	bM = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM == nK {
		goto M
	}
	hx = bM + nL
	sN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if sN < hx {
		goto ac
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if hx < sO {
		goto ac
	}
	hy = bM * hm
	if hk == 1 {
		goto gt
	}
	nU = hy
gu:
	aq = 0
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == nJ {
		goto ac
	}
	switch hk - hw {
	case 0:
		goto gw
	case 1:
		goto gx
	default:
	}
M:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn14538(m, sY)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	goto f9
ge:
	ac = 0
	goto g
gf:
	sc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	sd = Fn13655(m, sc, nF, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	hj = sd
	goto gg
gh:
	sf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	sg = *(*int32)(unsafe.Add(a, uint32(g)+216))
	m.StepsLeft = b - 1
	Fn13624(m, sf, sg)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+216)) = 0
	goto gi
gj:
	tE = *(*int64)(unsafe.Add(a, uint32(g)+164))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(g)+156))
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(g)+148))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(g)+140))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = tI
	m.StepsLeft = b - 1
	Fn14538(m, aJ)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = q
	ac = 0
	goto g
gk:
	m.StepsLeft = b - 1
	m.T0[nH].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	goto gn
gr:
	nM = 1
	hn = dw
	bK = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK == nK {
		goto M
	}
	ho = nL + bK
	sy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if sy < ho {
		goto ad
	}
	sz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if ho < sz {
		goto ad
	}
	hp = dx << 2
	aK = 0
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == nJ {
		goto ad
	}
	switch hk - nM {
	case 0:
		goto gA
	case 1:
		goto gB
	default:
		goto M
	}
ad:
	hn = hn + hm
	bK = bK + 1
	goto gy
o:
	hp = hp + 4
	aK = aK + 1
	goto gz
bc:
	if D < 0 {
		dz = dy
		goto bd
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if sC == 0 {
		dz = dy
		goto bd
	}
	sD = base.I32_div_s(dy*(127-int32(uint32(D)>>24)), int32(127))
	dz = sD
bd:
	nO = aK + dx
	sE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if sE < nO {
		goto o
	}
	sF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if nO < sF {
		goto o
	}
	sG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	sH = *(*int32)(unsafe.Add(a, uint32(sG+ho<<2)))
	nP = sH + hp
	if D < 0 {
		goto gC
	}
	nQ = 127 - dz
	sI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	if sI != 0 {
		goto gD
	}
	dD = nQ<<24 | ni
ae:
	*(*int32)(unsafe.Add(a, uint32(nP))) = dD
	goto o
gB:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(aK+hn))))
	nN = base.I32_div_s(sB*127, hl-nM)
	if nN == 0 {
		goto o
	}
	dy = nN
	goto bc
gA:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(dw+bK*hm+int32(uint32(aK)>>3)))))
	if int32(uint32(sA)>>(uint((aK^-1)&7)%32))&1 != 0 {
		dy = 127
		goto bc
	}
	goto o
gC:
	if 64 < dz {
		dD = a1 - D
		goto ae
	}
	goto o
gD:
	aL = nQ<<24 | ni
	a7 = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = 2130706432
	if a7&nR == nR {
		dD = aL
		goto ae
	}
	bL = int32(uint32(aL)>>24) & 127
	if bL == 0 {
		hv = aL
		goto be
	}
	if bL == 127 {
		goto gE
	}
	nS = 127
	hq = int32(uint32(a7)>>24) & nS
	if hq == nS {
		hv = aL
		goto be
	}
	dA = 127
	dB = base.I32_div_u_s((hq^dA)*bL, dA)
	hr = 16
	a8 = 255
	dC = bL ^ dA
	hs = 65535
	ht = dB + dC
	sJ = base.I32_div_u_s((dB*(int32(uint32(a7)>>(uint(hr)%32))&a8)+dC*(int32(uint32(aL)>>(uint(hr)%32))&a8))&hs, ht)
	sK = base.I32_div_u_s(bL*hq, dA)
	hu = 8
	sL = base.I32_div_u_s((int32(uint32(a7)>>(uint(hu)%32))&a8*dB+dC*(int32(uint32(aL)>>(uint(hu)%32))&a8))&hs, ht)
	sM = base.I32_div_u_s((a7&a8*dB+dC*(aL&a8))&hs, ht)
	hv = sJ<<(uint(hr)%32) + sK<<24 + sL<<(uint(hu)%32) + sM
be:
	nT = hv
gF:
	dD = nT
	goto ae
gE:
	nT = a7
	goto gF
ac:
	bM = bM + 1
	goto gs
gt:
	nU = hy << 3
	goto gu
p:
	aq = aq + 1
	goto gv
bf:
	nX = aq + dx
	sR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if sR < nX {
		goto p
	}
	sS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	if nX < sS {
		goto p
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT+hx<<2)))
	hA = sU + dx + aq
	if nW == 8 {
		goto gG
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sV
	m.StepsLeft = b - 1
	nY = Fn13616(m, y, c+80)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if nY == 0 {
		goto M
	}
	sX = *(*int32)(unsafe.Add(a, uint32(nY)+16))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(sX)
	goto p
gx:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq+(dw+nU)))))
	hz = base.I32_div_s(sQ<<3+int32(uint32(hl)>>(uint(hw)%32)), hl-hw)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hz
	if hz == 0 {
		goto p
	}
	nW = hz
	goto bf
gw:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(hy+dw+int32(uint32(aq)>>3)))))
	if int32(uint32(sP)>>(uint((aq^-1)&7)%32))&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
		goto p
	}
	nV = 8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nV
	nW = nV
	goto bf
gG:
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(rx)
	goto p
fv:
	m.StepsLeft = b - 1
	Fn4982(m, aE)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto fw
fx:
	og = float64(19200)
	dK = base.F64_div(oc, og)
	oh = base.F64_convert_i32_s(aI)
	oi = base.F64_mul(as, oh)
	oj = base.F64_convert_i32_s(aH)
	ok = base.F64_mul(ar, oj)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oi, ok))))
	dL = base.F64_div(dJ, og)
	ol = base.F64_mul(as, oj)
	om = base.F64_mul(ar, oh)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(ol, om)), bR))
	on = base.F64_convert_i32_s(aG)
	oo = base.F64_mul(as, on)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oo, ok))))
	op = base.F64_mul(ar, on)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(op, ol)), bR))
	oq = base.F64_convert_i32_s(aF)
	or = base.F64_mul(ar, oq)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oo, or))))
	os = base.F64_mul(as, oq)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(os, op)), bR))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = base.I32_trunc_sat_f64_s(base.F64_sub(bQ, base.F64_mul(dK, base.F64_sub(oi, or))))
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dL, base.F64_add(os, om)), bR))
	goto fy
fz:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn13670(m, s7)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	goto fC
fV:
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto fW
fT:
	m.StepsLeft = b - 1
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto fU
fe:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if n1&192 != 128 {
		r = L
		v = bN
		goto b
	}
	r = n1&63 | L<<6&1984
	v = 2
	goto b
fc:
	hK = -55
	goto a1
fd:
	hK = -87
	goto a1
e9:
	r = 38
	v = 1
	goto b
e7:
	n8 = r | 61440
	goto e8
}
func Fn18364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mO, BW, mP, BX, gb, gc, c, gd, e, ge, mQ, mR, BY, mS, BZ, V int32
	var gf, B0, gg, mT, B1, mU, B2, K, B3, mV, gh, cu, B4, gi, gj, cv int32
	var gk, mW, gl, mX, B5, mY, B6, ap, gm, B7, gn, mZ, aK, gp, B8, gq int32
	var gr, o, aq, ar, m0, B9, gs, cw, m1, m2, gt, m3, aL, Ca, m4, Cb int32
	var gu, gv, m5, m6, gw, m7, gx, m8, m9, na, nb, nc, aM, as, at, gy int32
	var Cc, gz, gA, Cd, nd, Ce, au, gB, Cf, gC, ne, aN, gD, nf, cx, ng int32
	var gE, gF, cy, nh, ni, gG, Cg, nj, Ch, av, gH, Ci, gI, nk, ad, nl int32
	var Cj, gJ, nm, cz, nn, gK, ae, gL, aw, cA, gM, gN, cB, Ck, gO, no int32
	var Cl, cC, gP, Cm, gQ, gR, cD, gS, np, gT, nq, Cn, nr, Co, ns, Cp int32
	var gU, gV, Cq, gW, gX, gY, Cr, w, I, W, nt, nu, nv, Cs, Ct, Cu int32
	var cE, cF, aO, aP, cG, Cv, gZ, nw, Cw, nx, Cx, ny, cH, nz, nA, nB int32
	var nC, nD, aQ, Cy, g0, g1, g2, nE, nF, Cz, nG, CA, nH, cI, nI, nJ int32
	var CB, CC, CD, g3, nK, CE, nL, CF, g4, CG, i, CH, CI, cJ, CJ, cK int32
	var CK, g5, nM, CL, nN, CM, CN, g6, g7, g8, CO, g9, CP, nO, CQ, CR int32
	var CS, nP, CT, nQ, ha, CU, hb, nR, CV, CW, nS, CX, nT, CY, CZ, nU int32
	var C0, C1, C2, nV, hc, p, C3, hd, C4, cL, nW, nX, nY, nZ, C5, n0 int32
	var C6, n1, he, C7, hf, n2, C8, n3, C9, hg, n4, Da, Db, Dc, Dd, De int32
	var Df, Dg, Dh, hh, q, n5, hi, Di, cM, n6, n7, n8, n9, Dj, oa, Dk int32
	var ob, hj, Dl, hk, oc, Dm, od, Dn, hl, oe, Do, Dp, Dq, Dr, Ds, Dt int32
	var Du, Dv, Dw, Dx, Dy, cN, cO, aR, aS, cP, Dz, hm, of, DA, og, DB int32
	var oh, cQ, oi, oj, ok, ol, om, aT, DC, hn, ho, hp, on, oo, DD, op int32
	var DE, oq, cR, or, os, DF, DG, DH, DI, DJ, DK, DL, cS, DM, DN, ot int32
	var DO, DP, ou, ov, DQ, DR, DS, DT, DU, cT, cU, aU, aV, cV, DV, hq int32
	var ow, DW, ox, DX, oy, cW, oz, oA, oB, oC, oD, aW, DY, hr, hs, ht int32
	var oE, oF, DZ, oG, D0, oH, cX, oI, oJ, D1, D2, D3, D4, af, D5, D6 int32
	var aX, aY, cY, cZ, D7, hu, ag, D8, oK, oL, D9, hv, c0, hw, c1, oM int32
	var oN, oO, aZ, Ea, Eb, Ec, a0, Ed, j, hx, hy, hz, ax, Ee, Ef, c2 int32
	var Eg, hA, hB, Eh, oP, oQ, Ei, Ej, a1, Ek, El, c3, Em, hC, hD, En int32
	var oR, Eo, hE, oS, Ep, Eq, c4, Er, hF, oT, Es, hG, hH, Et, hI, ah int32
	var oU, a2, oV, c5, oW, Eu, hJ, hK, Ev, hL, ai, oX, a3, oY, oZ, Ew int32
	var Ex, Ey, Ez, o0, EA, EB, EC, ED, EE, EF, EG, c6, c7, a4, a5, c8 int32
	var EH, hM, o1, EI, o2, EJ, o3, c9, o4, o5, o6, o7, o8, a6, EK, hN int32
	var hO, hP, o9, pa, EL, pb, EM, pc, da, pd, pe, EN, EO, pf, EP, EQ int32
	var ER, ES, ET, db, dc, a7, a8, dd, EU, hQ, pg, EV, ph, EW, pi, de int32
	var pj, pk, pl, pm, pn, a9, EX, hR, hS, hT, po, pp, EY, pq, EZ, pr int32
	var df, ps, pt, E0, E1, E2, E3, E4, E5, E6, E7, E8, h, pu, pv, hU int32
	var E9, hV, hW, hX, pw, dg, hY, px, Fa, py, Fb, ay, hZ, Fc, h0, pz int32
	var h1, h2, Fd, h3, h4, h5, Fe, Ff, Fg, pA, pB, N, h6, pC, Fh, pD int32
	var pE, az, dh, Fi, h7, h8, Fj, h9, pF, O, pG, pH, pI, aj, P, pJ int32
	var Fk, Fl, Fm, Fn, Fo, Fp, Fq, di, dj, ba, bb, dk, Fr, ia, pK, Fs int32
	var pL, Ft, pM, dl, pN, pO, pP, pQ, pR, bc, Fu, ib, ic, id, pS, pT int32
	var Fv, pU, Fw, pV, dm, pW, pX, Fx, Fy, pY, pZ, Fz, FA, p0, p1, p2 int32
	var FB, FC, FD, FE, FF, FG, FH, dn, do, bd, be, dp, FI, ie, p3, FJ int32
	var p4, FK, p5, dq, p6, p7, p8, p9, qa, bf, FL, ig, ih, ii, qb, qc int32
	var FM, qd, FN, qe, dr, qf, qg, FO, FP, qh, qi, FQ, qj, qk, ds, dt int32
	var FR, ij, ik, FS, ql, FT, FU, FV, FW, du, dv, bg, bh, dw, FX, il int32
	var qm, FY, qn, FZ, qo, dx, qp, qq, qr, qs, qt, bi, F0, im, in, io int32
	var qu, qv, F1, qw, F2, qx, dy, qy, qz, F3, F4, F5, F6, F7, F8, F9 int32
	var Ga, dz, dA, bj, bk, dB, Gb, ip, qA, Gc, qB, Gd, qC, dC, qD, qE int32
	var qF, qG, qH, bl, Ge, iq, ir, is, qI, qJ, Gf, qK, Gg, qL, dD, qM int32
	var qN, Gh, Gi, dE, qO, Gj, it, iu, Gk, iv, ak, qP, bm, dF, Gl, Gm int32
	var Gn, dG, dH, bn, bo, dI, Go, iw, qQ, Gp, qR, Gq, qS, dJ, qT, qU int32
	var qV, qW, qX, bp, Gr, ix, iy, iz, qY, qZ, Gs, q0, Gt, q1, dK, q2 int32
	var q3, Gu, Gv, Gw, iA, q4, iB, Gx, Gy, Gz, GA, GB, GC, GD, GE, q5 int32
	var GF, GG, GH, GI, q6, GJ, q7, q8, q9, GK, ra, rb, GL, GM, GN, GO int32
	var GP, dL, dM, bq, br, dN, GQ, iC, rc, GR, rd, GS, re, dO, rf, rg int32
	var rh, ri, rj, bs, GT, iD, iE, iF, rk, rl, GU, rm, GV, rn, dP, ro int32
	var rp, GW, GX, GY, GZ, rq, G1, G2, G3, iG, G4, iH, iI, dQ, iJ, rr int32
	var iK, rs, G5, rt, G6, ru, G7, iL, iM, G8, iN, iO, iP, G9, Ha, dR int32
	var dS, bt, bu, dT, Hb, iQ, rv, Hc, rw, Hd, rx, dU, ry, rz, rA, rB int32
	var rC, bv, He, iR, iS, iT, rD, rE, Hf, rF, Hg, rG, dV, rH, rI, Hh int32
	var Hi, Hj, Hk, Hl, Hm, rJ, Hn, iU, Ho, Hp, Hq, Hr, dW, dX, bw, bx int32
	var dY, Hs, iV, rK, Ht, rL, Hu, rM, dZ, rN, rO, rP, rQ, rR, by, Hv int32
	var iW, iX, iY, rS, rT, Hw, rU, Hx, rV, d0, rW, rX, Hy, Hz, rY, iZ int32
	var d1, HA, i0, bz, rZ, i1, d2, HB, r0, d3, r1, r2, r3, HC, HD, HE int32
	var d4, d5, bA, bB, d6, HF, i2, r4, HG, r5, HH, r6, d7, r7, r8, r9 int32
	var sa, sb, bC, HI, i3, i4, i5, sc, sd, HJ, se, HK, sf, d8, sg, sh int32
	var HL, HM, HN, aA, si, sj, HO, HP, HQ, sk, HR, HS, d, HT, HU, HV int32
	var sl, x, HW, HX, HY, HZ, H0, H1, d9, ea, bD, bE, eb, H2, i6, sm int32
	var H3, sn, H4, so, ec, sp, sq, sr, ss, st, bF, H5, i7, i8, i9, su int32
	var sv, H6, sw, H7, sx, ed, sy, sz, H8, H9, ee, Ia, ja, sA, Ib, sB int32
	var Ic, l, Id, jb, Ie, ef, sC, sD, jc, J, If, sE, sF, jd, je, Ig int32
	var jf, X, Ih, jg, sG, jh, sH, Ii, ji, eg, jj, sI, sJ, sK, bG, Ij int32
	var sL, jk, Ik, sM, sN, sO, sP, Il, jl, eh, Im, jm, jn, In, sQ, Io int32
	var Ip, Iq, Ir, Is, It, Iu, y, Iv, n, Iw, Ix, sR, sS, jo, sT, L int32
	var Iy, Iz, jp, IA, sU, IB, ei, IC, sV, jq, sW, bH, bI, jr, ID, sX int32
	var js, IE, sY, ej, sZ, s0, jt, s1, IF, ju, s2, s3, s4, jv, ek, s5 int32
	var IG, s6, s7, el, jw, IH, s8, s9, jx, jy, II, al, jz, IJ, IK, ta int32
	var jA, em, tb, tc, en, td, te, tf, jB, tg, th, ti, aB, tj, tk, IL int32
	var tl, tm, tn, to, tp, IM, IN, IO, IP, IQ, k, tq, tr, jC, jD, bJ int32
	var eo, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, jE, tC, tD, jF, jG int32
	var bK, ep, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, jH, tO, tP, jI int32
	var jJ, bL, eq, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, jK, t0, t1 int32
	var jL, jM, bM, er, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, jN, uc int32
	var ud, jO, jP, bN, es, ue, uf, ug, uh, ui, uj, uk, ul, um, un, jQ int32
	var uo, IR, up, uq, jR, jS, bO, et, ur, us, ut, uu, uv, uw, ux, uy int32
	var uz, uA, jT, uB, uC, am, IS, IT, IU, eu, ev, bP, bQ, ew, IV, jU int32
	var uD, IW, uE, IX, uF, ex, uG, uH, uI, uJ, uK, bR, IY, jV, jW, jX int32
	var uL, uM, IZ, uN, I0, uO, ey, uP, uQ, I1, I2, ez, I3, I4, I5, I6 int32
	var uR, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, r int32
	var Jl, uS, jY, Q, R, Jm, jZ, bS, eA, bT, eB, Jn, uT, Jo, uU, eC int32
	var uV, eD, Jp, Jq, uW, j0, eE, uX, uY, eF, uZ, u0, u1, j1, u2, u3 int32
	var u4, aC, u5, u6, Jr, u7, u8, u9, va, vb, Js, bU, Jt, Ju, Jv, Jw int32
	var Jx, eG, eH, bV, bW, eI, Jy, j2, vc, Jz, vd, JA, ve, eJ, vf, vg int32
	var vh, vi, vj, bX, JB, j3, j4, j5, vk, vl, JC, vm, JD, vn, eK, vo int32
	var vp, JE, JF, eL, vq, eM, vr, j6, eN, j7, vs, j8, vt, JG, vu, JH int32
	var aD, j9, JI, ka, vv, an, vw, JJ, kb, vx, eO, vy, kc, Y, kd, ke int32
	var eP, eQ, vz, JK, vA, JL, JM, JN, JO, eR, eS, bY, bZ, eT, JP, kf int32
	var vB, JQ, vC, JR, vD, eU, vE, vF, vG, vH, vI, b0, JS, kg, kh, ki int32
	var vJ, vK, JT, vL, JU, vM, eV, vN, vO, JV, JW, eW, JX, JY, JZ, eX int32
	var eY, b1, b2, eZ, J0, kj, vP, J1, vQ, J2, vR, e0, vS, vT, vU, vV int32
	var vW, b3, J3, kk, kl, km, vX, vY, J4, vZ, J5, v0, e1, v1, v2, J6 int32
	var J7, S, J8, s, J9, kn, Ka, e2, v3, v4, v5, Kb, v6, Kc, v7, ko int32
	var Kd, kp, v8, v9, Ke, wa, Kf, Kg, wb, Kh, wc, Ki, Kj, Kk, wd, Kl int32
	var Km, Kn, Ko, Kp, Kq, Kr, kq, z, Ks, kr, Kt, e3, we, wf, wg, wh int32
	var Ku, wi, Kv, wj, ks, Kw, kt, wk, Kx, wl, Ky, ku, wm, Kz, KA, KB int32
	var wn, KC, KD, KE, KF, KG, e4, e5, b4, b5, e6, KH, kv, wo, KI, wp int32
	var KJ, wq, e7, wr, ws, wt, wu, wv, b6, KK, kw, kx, ky, ww, wx, KL int32
	var wy, KM, wz, e8, wA, wB, KN, KO, KP, KQ, KR, KS, KT, KU, KV, t int32
	var KW, kz, KX, e9, wC, wD, wE, KY, wF, KZ, wG, kA, K0, kB, wH, wI int32
	var K1, wJ, K2, K3, wK, K4, wL, K5, K6, K7, aE, wM, wN, K8, K9, La int32
	var wO, Lb, Lc, Ld, Le, aF, kC, Lf, wP, fa, wQ, Lg, kD, kE, Lh, fb int32
	var kF, wR, wS, wT, wU, wV, wW, Z, kG, Li, Lj, wX, Lk, wY, wZ, w0 int32
	var Ll, w1, fc, kH, Lm, Ln, w2, w3, Lo, Lp, Lq, fd, w4, Lr, Ls, u int32
	var Lt, kI, Lu, fe, w5, w6, w7, Lv, w8, Lw, w9, kJ, Lx, kK, xa, xb int32
	var Ly, xc, Lz, LA, xd, LB, LC, xe, LD, LE, LF, xf, LG, kL, xg, LH int32
	var xh, kM, xi, kN, kO, LI, LJ, xj, LK, LL, LM, v, LN, kP, LO, ff int32
	var xk, xl, xm, LP, xn, LQ, xo, kQ, LR, kR, xp, xq, LS, xr, LT, LU int32
	var xs, LV, xt, LW, LX, LY, kS, A, LZ, kT, L0, fg, xu, xv, xw, xx int32
	var L2, xy, L4, xz, kU, L6, kV, xA, L8, xB, Ma, kW, xC, Mb, Mc, Md int32
	var kX, B, Me, kY, Mf, fh, xD, xE, xF, xG, Mg, xH, Mh, xI, kZ, Mi int32
	var k0, xJ, Mj, xK, Mk, k1, xL, Ml, Mm, Mn, xM, fi, Mo, Mp, k2, Mq int32
	var Mr, Ms, k3, f, Mt, k4, Mu, fj, xN, xO, xP, xQ, Mv, xR, Mw, xS int32
	var k5, Mx, k6, xT, My, xU, Mz, k7, xV, MA, MB, MC, T, MD, k8, ME int32
	var fk, xW, xX, xY, xZ, MF, x0, MG, x1, k9, MH, la, x2, MI, x3, MJ int32
	var lb, x4, MK, ML, MM, MN, lc, MO, fl, x5, x6, x7, x8, MP, x9, MQ int32
	var ya, ld, MR, le, yb, MS, yc, MT, lf, yd, MU, MV, MW, MX, lg, MY int32
	var fm, ye, yf, yg, yh, MZ, yi, M0, yj, lh, M1, li, yk, M2, yl, M3 int32
	var lj, ym, M4, M5, M6, lk, C, M7, ll, M8, fn, yn, yo, yp, yq, M9 int32
	var yr, Na, ys, lm, Nb, ln, yt, Nc, yu, Nd, lo, yv, Ne, Nf, Ng, ao int32
	var lp, Nh, Ni, yw, fo, b7, fp, yx, Nj, Nk, yy, yz, yA, Nl, yB, Nm int32
	var fq, Nn, lq, g, No, lr, Np, fr, yC, yD, yE, yF, Nq, yG, Nr, yH int32
	var ls, Ns, lt, yI, Nt, yJ, Nu, lu, yK, Nv, Nw, Nx, U, Ny, lv, Nz int32
	var fs, yL, yM, yN, yO, NA, yP, NB, yQ, lw, NC, lx, yR, ND, yS, NE int32
	var ly, yT, NF, NG, NH, NI, lz, NJ, ft, yU, yV, yW, yX, NK, yY, NL int32
	var yZ, lA, NM, lB, y0, NN, y1, NO, lC, y2, NP, NQ, NR, NS, lD, NT int32
	var fu, y3, y4, y5, y6, NU, y7, NV, y8, lE, NW, lF, y9, NX, za, NY int32
	var lG, zb, NZ, N0, N1, lH, b8, N2, zc, lI, lJ, D, N3, lK, N4, fv int32
	var zd, ze, zf, zg, N5, zh, N6, zi, lL, N7, lM, zj, N8, zk, N9, lN int32
	var zl, Oa, Ob, Oc, zm, Od, aG, zn, zo, Oe, Of, Og, zp, lO, E, Oh int32
	var lP, Oi, fw, zq, zr, zs, zt, Oj, zu, Ok, zv, lQ, Ol, lR, zw, Om int32
	var zx, On, lS, zy, Oo, Op, Oq, zz, Or, aH, zA, zB, Os, Ot, Ou, zC int32
	var lT, F, Ov, lU, Ow, fx, zD, zE, zF, zG, Ox, zH, Oy, zI, lV, Oz int32
	var lW, zJ, OA, zK, OB, lX, zL, OC, OD, OE, zM, OF, aI, zN, zO, OG int32
	var OH, OI, zP, lY, G, OJ, lZ, OK, fy, zQ, zR, zS, zT, OL, zU, OM int32
	var zV, l3, ON, l4, zW, OO, zX, OP, l5, zY, OQ, OR, OS, OT, OU, zZ int32
	var OV, OW, OX, fz, fA, b9, ca, fB, OY, l6, z0, OZ, z1, O0, z2, fC int32
	var z3, z4, z5, z6, z7, cb, O1, l7, l8, l9, z8, z9, O2, Aa, O3, Ab int32
	var fD, Ac, Ad, O4, O5, ma, H, O6, mb, O7, fE, Ae, Af, Ag, Ah, O8 int32
	var Ai, O9, Aj, mc, Pa, md, Ak, Pb, Al, Pc, me, Am, Pd, Pe, Pf, fF int32
	var Pg, An, Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, fG, fH, cc int32
	var cd, fI, Ps, mf, Ao, Pt, Ap, Pu, Aq, fJ, Ar, As, At, Au, Av, ce int32
	var Pv, mg, mh, mi, Aw, Ax, Pw, Ay, Px, Az, fK, AA, AB, Py, Pz, PA int32
	var mj, PB, mk, PC, aa, AC, PD, PE, PF, aJ, PG, AD, AE, PH, AF, PI int32
	var AG, AH, ml, fL, PJ, AI, PK, PL, fM, fN, cf, cg, fO, PM, mm, AJ int32
	var PN, AK, PO, AL, fP, AM, AN, AO, AP, AQ, ch, PP, mn, mo, mp, AR int32
	var AS, PQ, AT, PR, AU, fQ, AV, AW, PS, PT, PU, PV, PW, AX, AY, PX int32
	var PY, PZ, P0, P1, P2, P3, fR, fS, ci, cj, fT, P4, mq, AZ, P5, A0 int32
	var P6, A1, fU, A2, A3, A4, A5, A6, ck, P7, mr, ms, mt, A7, A8, P8 int32
	var A9, P9, Ba, fV, Bb, Bc, Qa, Qb, mu, Qc, Qd, fW, fX, cl, cm, fY int32
	var Qe, mv, Bd, Qf, Be, Qg, Bf, fZ, Bg, Bh, Bi, Bj, Bk, cn, Qh, mw int32
	var mx, my, Bl, Bm, Qi, Bn, Qj, Bo, f0, Bp, Bq, Qk, Ql, Qm, Qn, Qo int32
	var Br, mz, Qp, Qq, Qr, Qs, Qt, Qu, f1, f2, co, cp, f3, Qv, mA, Bs int32
	var Qw, Bt, Qx, Bu, f4, Bv, Bw, Bx, By, Bz, cq, Qy, mB, mC, mD, BA int32
	var BB, Qz, BC, QA, BD, f5, BE, BF, QB, QC, QD, QE, QF, QG, BG, QH int32
	var QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR, QS, f6, f7, cr, cs, f8 int32
	var QT, mE, BH, QU, BI, QV, BJ, f9, BK, BL, BM, BN, BO, ct, QW, mF int32
	var mG, mH, BP, BQ, QX, BR, QY, BS, ga, BT, BU, QZ, Q0, Q1, Q2, ab int32
	var ac, Q3, Q4, mI, BV, mJ, mK, Q5, mL, mM int32
	var mN, Q6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CR, CV, C1, Da, Dg, Do, Du, DK, DM, D3, Ei, E2, E4, E6, FE, GY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G1, Hj, Hl, Ip, Is, IM, IO, Jg, Ji, Jt, Ki, Kp, Kz, KP, KR, KT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K5, Lb, Lm, LD, LK, LW, Mb, Ml, Mq, MA, MK, MU, M4, Ne, Nv, NF
	_, _, _, _, _, _, _, _, _, _, _, _ = NP, NZ, Oa, Oo, OC, OQ, Pd, Pi, QH, QM, QO, Q1
	mO = 0
	BW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mO < BW {
		goto l
	}
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	BX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gb < mP {
		goto b0
	}
	gc = gb >> 5
b1:
	if gc <= 0 {
		goto l
	}
	c = l0
	gd = l1
	e = l2
	ge = mO
	mQ = gc
	mR = gb
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ge) < uint32(mQ) {
		goto b3
	}
	V = 65535
b4:
	gf = 0
	if V < gf {
		gg = gf
		goto Y
	}
	if uint32(V) <= 255 {
		goto b5
	}
	if 27 < uint32(V-8206) {
		gg = gf
		goto Y
	}
	gg = base.B2i32(uint32(V-8232) < 4294967272)
Y:
	mT = gg
b6:
	if mT != 0 {
		goto b7
	}
	switch V - 33 {
	case 0:
		goto b8
	case 1, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30:
		goto b9
	case 2:
		goto ca
	case 5:
		goto cb
	case 31:
		goto cc
	default:
	}
	if V == 91 {
		goto cd
	}
b9:
	HC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < HC {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8442979
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	HD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if HD == 0 {
		goto l
	}
	HE = m.G0
	d4 = HE - 16
	m.G0 = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d5 != 0 {
		goto ce
	}
cf:
	m.G0 = d4 + 16
	ab = c
	ac = e
g:
	Q3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 0 < Q3 {
		goto l
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	mI = ab
	BV = ac
	mJ = Q4
cg:
	mK = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	Q5 = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	mL = int32(*(*int16)(unsafe.Add(a, uint32(mK)+4)))
	if mL < 0 {
		goto ch
	}
	mM = mL >> 5
ci:
	if mJ < mM {
		c = mI
		gd = mK
		e = BV
		ge = mJ
		mQ = mM
		mR = mL
		goto b2
	}
l:
	m.StepsLeft = b
	return
b0:
	gc = BX
	goto b1
b3:
	BY = *(*int32)(unsafe.Add(a, uint32(gd)+16))
	if mR&2 != 0 {
		goto cj
	}
	mS = BY
ck:
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(ge<<1+mS))))
	V = BZ
	goto b4
cj:
	mS = gd + 6
	goto ck
b5:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[38]))))
	mT = int32(uint32(B0)>>2) & 1
	goto b6
b7:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mU = B1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mU
	mI = c
	BV = e
	mJ = mU
	goto cg
cd:
	HS = m.G0
	d = HS - 768
	m.G0 = d
	HT = *(*int32)(unsafe.Add(a, uint32(e)))
	if HT <= 0 {
		goto cl
	}
cm:
	m.G0 = d + 768
	ab = c
	ac = e
	goto g
cc:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	si = 2048
	sj = 0
	HO = *(*int32)(unsafe.Add(a, uint32(e)))
	if HO <= sj {
		goto cn
	}
r:
	HR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = HR + 1
	ab = c
	ac = e
	goto g
b8:
	HN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = HN + 1
	ab = c
	ac = e
	goto g
ca:
	rY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iZ = rY + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	HA = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	i0 = int32(*(*int16)(unsafe.Add(a, uint32(d1)+4)))
	if i0 < 0 {
		goto co
	}
	bz = i0 >> 5
cp:
	if iZ < bz {
		goto cq
	}
	r3 = iZ
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r3
	ab = c
	ac = e
	goto g
cb:
	B2 = m.G0
	K = B2 + -64
	m.G0 = K
	B3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < B3 {
		goto cs
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gh = mV + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B4 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	gi = int32(*(*int16)(unsafe.Add(a, uint32(cu)+4)))
	if gi < 0 {
		goto ct
	}
	gj = gi >> 5
cu:
	if gj <= gh {
		o = gh
		aq = cu
		goto Z
	}
	cv = gh
	gk = cu
	mW = gj
	gl = mV<<1 + 2
	mX = gi
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cv) < uint32(mW) {
		goto cw
	}
	ap = 65535
cx:
	gm = 0
	if ap < gm {
		gn = gm
		goto aa
	}
	if uint32(ap) <= 255 {
		goto cy
	}
	if 27 < uint32(ap-8206) {
		gn = gm
		goto aa
	}
	gn = base.B2i32(uint32(ap-8232) < 4294967272)
aa:
	mZ = gn
cz:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mZ == 0 {
		o = cv
		aq = aK
		goto Z
	}
	gp = cv + 1
	B8 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(aK)+4)))
	if gq < 0 {
		goto cA
	}
	gr = gq >> 5
cB:
	if gp < gr {
		cv = gp
		gk = aK
		mW = gr
		gl = gl + 2
		mX = gq
		goto cv
	}
	o = gp
	aq = aK
Z:
	ar = 7
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if m0&1 != 0 {
		aM = 255
		goto s
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gs = base.I32_extend16_s(m0)
	if gs < 0 {
		goto cC
	}
	cw = gs >> 5
cD:
	if o < cw {
		goto cE
	}
	m1 = cw
cF:
	m2 = 0
	if m2 <= o {
		goto cG
	}
	gt = m2
cH:
	m3 = cw - gt
	if ar < m3 {
		goto cI
	}
	aL = m3
cJ:
	Ca = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m4 = 43754176
	Cb = base.B2i32(aL < ar)
	gu = base.B2i32(ar < aL) - Cb
	if aL < ar {
		goto cK
	}
	gv = ar
cL:
	if gv <= 0 {
		aM = gu
		goto s
	}
	if gs&2 != 0 {
		goto cM
	}
	m5 = Ca
cN:
	m6 = gt<<1 + m5
	if m6 == m4 {
		aM = gu
		goto s
	}
	gw = m6
	m7 = gv + 1
	gx = m4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(gw))))
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	if m8 == m9 {
		goto cP
	}
	aM = int32(uint32(m8-m9)>>15) | 1
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = 15
	if base.I32_extend8_s(aM) != 0 {
		w = o
		I = as
		W = at
		goto h
	}
	gy = o + 7
	Cc = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gz = int32(*(*int16)(unsafe.Add(a, uint32(as)+4)))
	if gz < 0 {
		goto cQ
	}
	gA = gz >> 5
cR:
	if gA <= gy {
		w = o
		I = as
		W = at
		goto h
	}
	if uint32(gy) < uint32(gA) {
		goto cS
	}
	au = 65535
cT:
	gB = 0
	if au < gB {
		gC = gB
		goto ab
	}
	if uint32(au) <= 255 {
		goto cU
	}
	if 27 < uint32(au-8206) {
		gC = gB
		goto ab
	}
	gC = base.B2i32(uint32(au-8232) < 4294967272)
ab:
	ne = gC
cV:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ne == 0 {
		w = o
		I = aN
		W = at
		goto h
	}
	gD = o + 8
	nf = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(aN)+4)))
	ng = cx >> 5
	if cx < 0 {
		goto cW
	}
	gE = ng
cX:
	if gE <= gD {
		ae = aN
		gL = nf
		aw = gD
		cA = cx
		gM = ng
		goto ac
	}
	gF = aN
	cy = gD
	nh = gE
	ni = cx
	gG = o<<1 + 16
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cy) < uint32(nh) {
		goto cZ
	}
	av = 65535
c0:
	gH = 0
	if av < gH {
		gI = gH
		goto ad
	}
	if uint32(av) <= 255 {
		goto c1
	}
	if 27 < uint32(av-8206) {
		gI = gH
		goto ad
	}
	gI = base.B2i32(uint32(av-8232) < 4294967272)
ad:
	nk = gI
c2:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nk == 0 {
		goto c3
	}
	gJ = cy + 1
	nm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	nn = cz >> 5
	if cz < 0 {
		goto c4
	}
	gK = nn
c5:
	if gJ < gK {
		gF = ad
		cy = gJ
		nh = gK
		ni = cz
		gG = gG + 2
		goto cY
	}
	ae = ad
	gL = nm
	aw = gJ
	cA = cz
	gM = nn
ac:
	gN = aw + 1
	if cA < 0 {
		goto c6
	}
	cB = gM
c7:
	if base.B2i32(cB <= gN)|base.B2i32(uint32(cB) <= uint32(aw))|base.B2i32(uint32(cB) <= uint32(gN)) != 0 {
		w = o
		I = ae
		W = at
		goto h
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cA&2 != 0 {
		goto c8
	}
	gO = Ck
c9:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(gO+aw<<1))))
	if 2 < uint32((no-49)&65535) {
		w = o
		I = ae
		W = at
		goto h
	}
	Cl = int32(*(*uint16)(unsafe.Add(a, uint32(gO+gN<<1))))
	if Cl != 93 {
		w = o
		I = ae
		W = at
		goto h
	}
	cC = aw + 2
	gP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Cm = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(gP)+4)))
	if gQ < 0 {
		goto da
	}
	gR = gQ >> 5
db:
	if gR <= cC {
		gY = cC
		goto ae
	}
	cD = cC
	gS = gP
	np = gQ
	gT = cC << 1
	nq = gR
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cD) < uint32(nq) {
		goto dd
	}
	ns = 65535
de:
	m.StepsLeft = b - 1
	Cp = Fn15659(m, ns)
	a = m.M
	b = m.StepsLeft
	if Cp == 0 {
		gY = cD
		goto ae
	}
	gU = cD + 1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	gW = int32(*(*int16)(unsafe.Add(a, uint32(gV)+4)))
	if gW < 0 {
		goto df
	}
	gX = gW >> 5
dg:
	if gU < gX {
		cD = gU
		gS = gV
		np = gW
		gT = gT + 2
		nq = gX
		goto dc
	}
	gY = gU
ae:
	Cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = gY
	I = Cr
	W = no - 49
h:
	nt = *(*int32)(unsafe.Add(a, uint32(I)+8))
	nu = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if nu < 0 {
		goto dh
	}
	nv = nu >> 5
di:
	if nv <= w {
		goto dj
	}
	CD = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(CD)
	*(*int32)(unsafe.Add(a, uint32(K))) = 11519572
	g3 = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if g3 < 0 {
		goto dk
	}
	nK = g3 >> 5
dl:
	if uint32(nK) <= uint32(w) {
		goto af
	}
	CE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g3&2 != 0 {
		goto dm
	}
	nL = CE
dn:
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1+nL))))
	if CF != 91 {
		goto af
	}
	g4 = 0
	CG = m.G0
	i = CG - 144
	m.G0 = i
	CH = *(*int32)(unsafe.Add(a, uint32(e)))
	if CH <= g4 {
		goto do
	}
	ot = g4
dp:
	m.G0 = i + 144
	ou = ot
dq:
	ov = *(*int32)(unsafe.Add(a, uint32(c)+28))
	DQ = *(*int32)(unsafe.Add(a, uint32(ov)))
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+12))
	m.StepsLeft = b - 1
	m.T0[DR].(func(*base.Module, int32, int32, int32, int32, int32))(m, ov, W, K, c+24, e)
	a = m.M
	b = m.StepsLeft
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	DT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < DT {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ou
	m.StepsLeft = b - 1
	D3 = Fn15607(m, K)
	a = m.M
	b = m.StepsLeft
	D4 = m.ExcPending
	if D4 != 0 {
		goto a
	}
	af = W
t:
	m.G0 = K - -64
	m.StepsLeft = b - 1
	D5 = Fn18366(m, c, e)
	a = m.M
	b = m.StepsLeft
	D6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < D6 {
		goto f
	}
	aX = D5
	aY = 1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX < 0 {
		goto du
	}
	aZ = aX & 15
	if 14 < af {
		goto H
	}
	if aY != 0 {
		goto dv
	}
	if af <= aZ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8584154
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Eb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Eb != 0 {
		goto I
	}
f:
	ab = c
	ac = e
	goto g
cs:
	af = -1
	goto t
ct:
	gj = B4
	goto cu
cw:
	B5 = *(*int32)(unsafe.Add(a, uint32(gk)+16))
	if mX&2 != 0 {
		goto dw
	}
	mY = B5
dx:
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(mY+gl))))
	ap = B6
	goto cx
dw:
	mY = gk + 6
	goto dx
cy:
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))))
	mZ = int32(uint32(B7)>>2) & 1
	goto cz
cA:
	gr = B8
	goto cB
cC:
	cw = B9
	goto cD
cE:
	m1 = o
	goto cF
cG:
	gt = m1
	goto cH
cI:
	aL = ar
	goto cJ
cK:
	gv = aL
	goto cL
cM:
	m5 = aq + 6
	goto cN
cP:
	na = 2
	nb = 1
	nc = m7 - nb
	if nb < nc {
		gw = gw + na
		m7 = nc
		gx = gx + na
		goto cO
	}
	aM = gu
	goto s
cQ:
	gA = Cc
	goto cR
cS:
	Cd = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if gz&2 != 0 {
		goto dy
	}
	nd = Cd
dz:
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1+nd))))
	au = Ce
	goto cT
dy:
	nd = as + 6
	goto dz
cU:
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[38]))))
	ne = int32(uint32(Cf)>>2) & 1
	goto cV
cW:
	gE = nf
	goto cX
cZ:
	Cg = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	if ni&2 != 0 {
		goto dA
	}
	nj = Cg
dB:
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(nj+gG))))
	av = Ch
	goto c0
dA:
	nj = gF + 6
	goto dB
c1:
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[38]))))
	nk = int32(uint32(Ci)>>2) & 1
	goto c2
c3:
	nl = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	Cj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = ad
	gL = Cj
	aw = cy
	cA = nl
	gM = nl >> 5
	goto ac
c4:
	gK = nm
	goto c5
c6:
	cB = gL
	goto c7
c8:
	gO = ae + 6
	goto c9
da:
	gR = Cm
	goto db
dd:
	Cn = *(*int32)(unsafe.Add(a, uint32(gS)+16))
	if np&2 != 0 {
		goto dC
	}
	nr = Cn
dD:
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(nr+gT))))
	ns = Co
	goto de
dC:
	nr = gS + 6
	goto dD
df:
	gX = Cq
	goto dg
dh:
	nv = nt
	goto di
dj:
	Cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Cs {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8573475
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ct == 0 {
		goto dF
	}
	Cu = m.G0
	cE = Cu - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cF != 0 {
		goto dG
	}
dH:
	m.G0 = cE + 16
	af = -1
	goto t
dE:
	af = -1
	goto t
dF:
	af = -1
	goto t
dG:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO < 16 {
		cH = 0
		goto ag
	}
	cG = aO - 15
	Cv = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	gZ = int32(*(*int16)(unsafe.Add(a, uint32(aP)+4)))
	if gZ < 0 {
		goto dI
	}
	nw = gZ >> 5
dJ:
	if uint32(nw) <= uint32(cG) {
		cH = cG
		goto ag
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if gZ&2 != 0 {
		goto dK
	}
	nx = Cw
dL:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1+nx))))
	if Cx&64512 == 56320 {
		goto dM
	}
	ny = cG
dN:
	cH = ny
ag:
	nz = aO - cH
	nA = 8
	nB = cF + nA
	m.StepsLeft = b - 1
	Fn15628(m, aP, cH, nz, nB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nD = 0
	*(*uint16)(unsafe.Add(a, uint32(nC+nz<<1+nA))) = uint16(nD)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Cy = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	g0 = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if g0 < nD {
		goto dO
	}
	g1 = g0 >> 5
dP:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nE = g1 - g2
	if nE < 16 {
		cI = nE
		goto ah
	}
	nF = g2 + 14
	if uint32(g1) <= uint32(nF) {
		cI = 15
		goto ah
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if g0&2 != 0 {
		goto dQ
	}
	nG = Cz
dR:
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(nF<<1+nG))))
	if CA&64512 == 55296 {
		goto dS
	}
	nH = 15
dT:
	cI = nH
ah:
	nI = 40
	nJ = nC + nI
	m.StepsLeft = b - 1
	Fn15628(m, aQ, g2, cI, nJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = nJ
	CB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	CC = 0
	*(*uint16)(unsafe.Add(a, uint32(CB+cI<<1+nI))) = uint16(CC)
	goto dH
dI:
	nw = Cv
	goto dJ
dK:
	nx = aP + 6
	goto dL
dM:
	ny = aO - 14
	goto dN
dO:
	g1 = Cy
	goto dP
dQ:
	nG = aQ + 6
	goto dR
dS:
	nH = 14
	goto dT
af:
	m.StepsLeft = b - 1
	DO = Fn18370(m, c, w, K, e)
	a = m.M
	b = m.StepsLeft
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	ou = DO
	goto dq
dk:
	nK = nt
	goto dl
dm:
	nL = I + 6
	goto dn
do:
	CI = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(CI)
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 11519572
	m.StepsLeft = b - 1
	cJ = Fn18367(m, c, w+1, i+80)
	a = m.M
	b = m.StepsLeft
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	if cJ <= w {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	CK = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	g5 = int32(*(*int16)(unsafe.Add(a, uint32(cK)+4)))
	if g5 < 0 {
		goto dU
	}
	nM = g5 >> 5
dV:
	if uint32(nM) <= uint32(cJ) {
		goto m
	}
	CL = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if g5&2 != 0 {
		goto dW
	}
	nN = CL
dX:
	CM = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1+nN))))
	if CM != 93 {
		goto m
	}
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if uint32(CN) < 32 {
		goto m
	}
	g6 = cJ + 1
	g7 = 43754192
	g8 = g4
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CO = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.StepsLeft = b - 1
	g9 = Fn15599(m, i+16, CO, -1)
	a = m.M
	b = m.StepsLeft
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if nO&1 != 0 {
		goto dZ
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	if nP&1 == 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	CV = Fn15607(m, g9)
	a = m.M
	b = m.StepsLeft
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
ai:
	nV = g8 + 1
	if nV != 14 {
		g7 = g7 + 4
		g8 = nV
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 43754248
	hc = i + 80
	p = i + 16
	C3 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(C3)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	hd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if hd == 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	cL = Fn15534(m, hd)
	a = m.M
	b = m.StepsLeft
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if cL <= 1023 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cL
	nX = nW | -32
d4:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = hd
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(nX)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cL + 1
d5:
	nY = 0
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(hc)+4)))
	if nZ&1 != 0 {
		goto d6
	}
	n0 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if n0&1 != 0 {
		hg = nY
		goto aj
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	n1 = base.I32_extend16_s(nZ)
	if n1 < 0 {
		goto d7
	}
	he = n1 >> 5
d8:
	C7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hf = base.I32_extend16_s(n0)
	if hf < 0 {
		goto d9
	}
	n2 = hf >> 5
ea:
	if he != n2 {
		hg = nY
		goto aj
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if hf&2 != 0 {
		goto eb
	}
	n3 = C8
ec:
	m.StepsLeft = b - 1
	C9 = Fn15619(m, hc, n3, he)
	a = m.M
	b = m.StepsLeft
	hg = base.B2i32(C9 != 0)
aj:
	n4 = hg
ed:
	m.StepsLeft = b - 1
	Da = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Dc
	if n4 != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 43754256
	hh = i + 80
	q = i + 16
	n5 = 8
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(n5)
	*(*int32)(unsafe.Add(a, uint32(q))) = 11519572
	hi = *(*int32)(unsafe.Add(a, uint32(i+n5)))
	if hi == 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	cM = Fn15534(m, hi)
	a = m.M
	b = m.StepsLeft
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if cM <= 1023 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cM
	n7 = n6 | -32
eh:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hi
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(n7)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cM + 1
ei:
	n8 = 0
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(hh)+4)))
	if n9&1 != 0 {
		goto ej
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if oa&1 != 0 {
		hl = n8
		goto ak
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	ob = base.I32_extend16_s(n9)
	if ob < 0 {
		goto ek
	}
	hj = ob >> 5
el:
	Dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hk = base.I32_extend16_s(oa)
	if hk < 0 {
		goto em
	}
	oc = hk >> 5
en:
	if hj != oc {
		hl = n8
		goto ak
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if hk&2 != 0 {
		goto eo
	}
	od = Dm
ep:
	m.StepsLeft = b - 1
	Dn = Fn15619(m, hh, od, hj)
	a = m.M
	b = m.StepsLeft
	hl = base.B2i32(Dn != 0)
ak:
	oe = hl
eq:
	m.StepsLeft = b - 1
	Do = Fn15607(m, q)
	a = m.M
	b = m.StepsLeft
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = Dq
	if oe == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Dr = Fn18372(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	Dt = 10247
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Dt)
	m.StepsLeft = b - 1
	Du = Fn15588(m, Dr, q, 0, 1)
	a = m.M
	b = m.StepsLeft
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	cS = g6
J:
	m.StepsLeft = b - 1
	DM = Fn15607(m, i+80)
	a = m.M
	b = m.StepsLeft
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	ot = cS
	goto dp
al:
	m.StepsLeft = b - 1
	DH = Fn18372(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	DI = m.ExcPending
	if DI != 0 {
		goto a
	}
	DJ = g8 | 10240
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(DJ)
	m.StepsLeft = b - 1
	DK = Fn15588(m, DH, i+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	DL = m.ExcPending
	if DL != 0 {
		goto a
	}
	cS = g6
	goto J
m:
	Dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Dw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8573550
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Dx == 0 {
		goto am
	}
	Dy = m.G0
	cN = Dy - 16
	m.G0 = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cO != 0 {
		goto er
	}
es:
	m.G0 = cN + 16
am:
	cS = w
	goto J
a:
	m.StepsLeft = b
	return
dU:
	nM = CK
	goto dV
dW:
	nN = cK + 6
	goto dX
dZ:
	CQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	m.StepsLeft = b - 1
	CR = Fn15607(m, g9)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	if CQ&1 == 0 {
		goto ai
	}
	goto al
et:
	nS = i + 80
	CX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if hb&2 != 0 {
		goto eu
	}
	nT = CX
ev:
	CY = *(*int32)(unsafe.Add(a, uint32(nS)+16))
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(nS)+4)))
	if CZ&2 != 0 {
		goto ew
	}
	nU = CY
ex:
	m.StepsLeft = b - 1
	C0 = Fn23700(m, nU, nT, ha<<1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C1 = Fn15607(m, g9)
	a = m.M
	b = m.StepsLeft
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	if C0 == 0 {
		goto al
	}
	goto ai
d0:
	CT = *(*int32)(unsafe.Add(a, uint32(i)+88))
	nQ = base.I32_extend16_s(nO)
	if nQ < 0 {
		goto ey
	}
	ha = nQ >> 5
ez:
	CU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hb = base.I32_extend16_s(nP)
	if hb < 0 {
		goto eA
	}
	nR = hb >> 5
eB:
	if ha == nR {
		goto et
	}
	goto d1
ey:
	ha = CT
	goto ez
eA:
	nR = CU
	goto eB
eu:
	nT = i + 22
	goto ev
ew:
	nU = i + 86
	goto ex
d2:
	C4 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(C4)
	goto d5
d3:
	nX = nW&31 | cL<<5
	goto d4
d6:
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	n4 = C5 & 1
	goto ed
d7:
	he = C6
	goto d8
d9:
	n2 = C7
	goto ea
eb:
	n3 = i + 22
	goto ec
ee:
	m.StepsLeft = b - 1
	Dd = Fn18372(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	Df = 10249
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Df)
	m.StepsLeft = b - 1
	Dg = Fn15588(m, Dd, p, 0, 1)
	a = m.M
	b = m.StepsLeft
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	cS = g6
	goto J
ef:
	Di = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(Di)
	goto ei
eg:
	n7 = n6&31 | cM<<5
	goto eh
ej:
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	oe = Dj & 1
	goto eq
ek:
	hj = Dk
	goto el
em:
	oc = Dl
	goto en
eo:
	od = i + 22
	goto ep
er:
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR < 16 {
		cQ = 0
		goto an
	}
	cP = aR - 15
	Dz = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hm = int32(*(*int16)(unsafe.Add(a, uint32(aS)+4)))
	if hm < 0 {
		goto eC
	}
	of = hm >> 5
eD:
	if uint32(of) <= uint32(cP) {
		cQ = cP
		goto an
	}
	DA = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if hm&2 != 0 {
		goto eE
	}
	og = DA
eF:
	DB = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1+og))))
	if DB&64512 == 56320 {
		goto eG
	}
	oh = cP
eH:
	cQ = oh
an:
	oi = aR - cQ
	oj = 8
	ok = cO + oj
	m.StepsLeft = b - 1
	Fn15628(m, aS, cQ, oi, ok)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(c)+20))
	om = 0
	*(*uint16)(unsafe.Add(a, uint32(ol+oi<<1+oj))) = uint16(om)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	DC = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hn = int32(*(*int16)(unsafe.Add(a, uint32(aT)+4)))
	if hn < om {
		goto eI
	}
	ho = hn >> 5
eJ:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	on = ho - hp
	if on < 16 {
		cR = on
		goto ao
	}
	oo = hp + 14
	if uint32(ho) <= uint32(oo) {
		cR = 15
		goto ao
	}
	DD = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if hn&2 != 0 {
		goto eK
	}
	op = DD
eL:
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(oo<<1+op))))
	if DE&64512 == 55296 {
		goto eM
	}
	oq = 15
eN:
	cR = oq
ao:
	or = 40
	os = ol + or
	m.StepsLeft = b - 1
	Fn15628(m, aT, hp, cR, os)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = os
	DF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	DG = 0
	*(*uint16)(unsafe.Add(a, uint32(DF+cR<<1+or))) = uint16(DG)
	goto es
eC:
	of = Dz
	goto eD
eE:
	og = aS + 6
	goto eF
eG:
	oh = aR - 14
	goto eH
eI:
	ho = DC
	goto eJ
eK:
	op = aT + 6
	goto eL
eM:
	oq = 14
	goto eN
dr:
	DU = m.G0
	cT = DU - 16
	m.G0 = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cU != 0 {
		goto eO
	}
eP:
	m.G0 = cT + 16
	goto ds
eO:
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU < 16 {
		cW = 0
		goto ap
	}
	cV = aU - 15
	DV = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hq = int32(*(*int16)(unsafe.Add(a, uint32(aV)+4)))
	if hq < 0 {
		goto eQ
	}
	ow = hq >> 5
eR:
	if uint32(ow) <= uint32(cV) {
		cW = cV
		goto ap
	}
	DW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if hq&2 != 0 {
		goto eS
	}
	ox = DW
eT:
	DX = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1+ox))))
	if DX&64512 == 56320 {
		goto eU
	}
	oy = cV
eV:
	cW = oy
ap:
	oz = aU - cW
	oA = 8
	oB = cU + oA
	m.StepsLeft = b - 1
	Fn15628(m, aV, cW, oz, oB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oD = 0
	*(*uint16)(unsafe.Add(a, uint32(oC+oz<<1+oA))) = uint16(oD)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	DY = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hr = int32(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if hr < oD {
		goto eW
	}
	hs = hr >> 5
eX:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oE = hs - ht
	if oE < 16 {
		cX = oE
		goto aq
	}
	oF = ht + 14
	if uint32(hs) <= uint32(oF) {
		cX = 15
		goto aq
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if hr&2 != 0 {
		goto eY
	}
	oG = DZ
eZ:
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(oF<<1+oG))))
	if D0&64512 == 55296 {
		goto e0
	}
	oH = 15
e1:
	cX = oH
aq:
	oI = 40
	oJ = oC + oI
	m.StepsLeft = b - 1
	Fn15628(m, aW, ht, cX, oJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = oJ
	D1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D2 = 0
	*(*uint16)(unsafe.Add(a, uint32(D1+cX<<1+oI))) = uint16(D2)
	goto eP
eQ:
	ow = DV
	goto eR
eS:
	ox = aV + 6
	goto eT
eU:
	oy = aU - 14
	goto eV
eW:
	hs = DY
	goto eX
eY:
	oG = aW + 6
	goto eZ
e0:
	oH = 14
	goto e1
I:
	Hr = m.G0
	dW = Hr - 16
	m.G0 = dW
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dX != 0 {
		goto e2
	}
e3:
	m.G0 = dW + 16
	goto f
e4:
	if aY == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8584208
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Hq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Hq == 0 {
		goto f
	}
	goto I
ar:
	goto e4
K:
	m.StepsLeft = b - 1
	Ho = Fn18366(m, c, e)
	a = m.M
	b = m.StepsLeft
	Hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if Hp <= 0 {
		aX = Ho
		aY = iU
		goto dt
	}
	goto f
du:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D7 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	hu = int32(*(*int16)(unsafe.Add(a, uint32(cZ)+4)))
	if hu < 0 {
		goto e5
	}
	ag = hu >> 5
e6:
	if base.B2i32(ag <= cY)|base.B2i32(uint32(ag) <= uint32(cY)) != 0 {
		goto ar
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if hu&2 != 0 {
		goto e7
	}
	oK = D8
e8:
	oL = cY<<1 + oK
	D9 = int32(*(*uint16)(unsafe.Add(a, uint32(oL))))
	if D9 != 35 {
		goto ar
	}
	hv = cY + 1
	if hv < ag {
		goto e9
	}
	oO = hv
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = oO
	iU = aY
	goto K
e5:
	ag = D7
	goto e6
e7:
	oK = cZ + 6
	goto e8
e9:
	c0 = hv
	hw = oL + 2
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c0) < uint32(ag) {
		goto fc
	}
fd:
	oN = c0 + 1
	if ag != oN {
		c0 = oN
		hw = hw + 2
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	iU = aY
	goto K
fe:
	oO = c0 + 1
	goto fa
fc:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(hw))))
	if int32(1)<<(uint(c1)%32)&13312 != 0 {
		goto ff
	}
	oM = 0
fg:
	if oM|(base.B2i32(c1 == 133)|base.B2i32(uint32(c1-8232) < 2)) != 0 {
		goto fe
	}
	goto fd
ff:
	oM = base.B2i32(uint32(c1) <= 13)
	goto fg
H:
	Ec = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = Ec + int32(uint32(aX)>>8)
	if aX&16 == 0 {
		goto fh
	}
	E8 = m.G0
	h = E8 - 192
	m.G0 = h
	pu = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+132)) = uint16(pu)
	pv = 11519572
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = pv
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(pu)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = pv
	hU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E9 = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	hV = int32(*(*int16)(unsafe.Add(a, uint32(hU)+4)))
	if hV < 0 {
		goto fi
	}
	hW = hV >> 5
fj:
	if hW <= a0 {
		h5 = a0
		goto as
	}
	hX = a0 << 1
	pw = hW
	dg = a0
	hY = hU
	px = hV
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dg) < uint32(pw) {
		goto fl
	}
	ay = 65535
fm:
	hZ = 0
	if ay < hZ {
		h0 = hZ
		goto at
	}
	if uint32(ay) <= 255 {
		goto fn
	}
	if 27 < uint32(ay-8206) {
		h0 = hZ
		goto at
	}
	h0 = base.B2i32(uint32(ay-8232) < 4294967272)
at:
	pz = h0
fo:
	if pz == 0 {
		h5 = dg
		goto as
	}
	h1 = dg + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fd = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	h3 = int32(*(*int16)(unsafe.Add(a, uint32(h2)+4)))
	if h3 < 0 {
		goto fp
	}
	h4 = h3 >> 5
fq:
	if h1 < h4 {
		hX = hX + 2
		pw = h4
		dg = h1
		hY = h2
		px = h3
		goto fk
	}
	h5 = h1
as:
	m.StepsLeft = b - 1
	Fe = Fn18371(m, c, h5, h - -64, e)
	a = m.M
	b = m.StepsLeft
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Fg {
		goto b
	}
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if 32 <= uint32(pA) {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8643988
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	G9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G9 == 0 {
		goto b
	}
	Ha = m.G0
	dR = Ha - 16
	m.G0 = dR
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dS != 0 {
		goto fs
	}
ft:
	m.G0 = dR + 16
b:
	m.StepsLeft = b - 1
	Hj = Fn15607(m, h - -64)
	a = m.M
	b = m.StepsLeft
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Hl = Fn15607(m, h+128)
	a = m.M
	b = m.StepsLeft
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	m.G0 = h + 192
fu:
	rJ = 0
	Hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if rJ < Hn {
		goto f
	}
	iU = rJ
	goto K
dv:
	if aZ == af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8584100
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ea == 0 {
		goto f
	}
	goto I
fh:
	Ed = m.G0
	j = Ed - 192
	m.G0 = j
	hx = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+132)) = uint16(hx)
	hy = 11519572
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = hy
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = hy
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(j))) = hy
	hz = j - -64
	m.StepsLeft = b - 1
	ax = Fn18370(m, c, a0, hz, e)
	a = m.M
	b = m.StepsLeft
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Ef {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Eg = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	hA = int32(*(*int16)(unsafe.Add(a, uint32(c2)+4)))
	if hA < 0 {
		goto fv
	}
	hB = hA >> 5
fw:
	if base.B2i32(hB <= ax)|base.B2i32(uint32(hB) <= uint32(ax)) != 0 {
		c4 = ax
		goto L
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if hA&2 != 0 {
		goto fx
	}
	oP = Eh
fy:
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1+oP))))
	if oQ == 124 {
		goto fz
	}
	hE = ax
	oS = oQ
fA:
	if oS&65535 != 47 {
		c4 = hE
		goto L
	}
	m.StepsLeft = b - 1
	Ep = Fn18370(m, c, hE+1, j, e)
	a = m.M
	b = m.StepsLeft
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	c4 = Ep
L:
	Er = int32(*(*uint16)(unsafe.Add(a, uint32(j)+132)))
	if uint32(Er) < 32 {
		goto au
	}
	hF = j + 128
	oT = 0
	Es = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	hG = int32(*(*int16)(unsafe.Add(a, uint32(hF)+4)))
	if hG < oT {
		goto fB
	}
	hH = hG >> 5
fC:
	if uint32(hH) <= uint32(oT) {
		a2 = 65535
		goto u
	}
	Et = *(*int32)(unsafe.Add(a, uint32(hF)+16))
	if hG&2 != 0 {
		goto fD
	}
	hI = Et
fE:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(hI+0))))
	if ah&63488 != 55296 {
		a2 = ah
		goto u
	}
	if ah&1024 == 0 {
		goto fF
	}
	a2 = ah
u:
	oV = a2
fG:
	c5 = j - -64
	oW = 0
	Eu = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	hJ = int32(*(*int16)(unsafe.Add(a, uint32(c5)+4)))
	if hJ < oW {
		goto fH
	}
	hK = hJ >> 5
fI:
	if uint32(hK) <= uint32(oW) {
		a3 = 65535
		goto v
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	if hJ&2 != 0 {
		goto fJ
	}
	hL = Ev
fK:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(hL+0))))
	if ai&63488 != 55296 {
		a3 = ai
		goto v
	}
	if ai&1024 == 0 {
		goto fL
	}
	a3 = ai
v:
	oY = a3
fM:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(oZ)))
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+60))
	m.StepsLeft = b - 1
	Ey = m.T0[Ex].(func(*base.Module, int32, int32) int32)(m, oZ, oV)
	a = m.M
	b = m.StepsLeft
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	if Ey != 0 {
		goto fN
	}
fO:
	EE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < EE {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8397942
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	EF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if EF == 0 {
		goto n
	}
	EG = m.G0
	c6 = EG - 16
	m.G0 = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c7 != 0 {
		goto fP
	}
fQ:
	m.G0 = c6 + 16
n:
	m.StepsLeft = b - 1
	E2 = Fn15607(m, j)
	a = m.M
	b = m.StepsLeft
	E3 = m.ExcPending
	if E3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E4 = Fn15607(m, j - -64)
	a = m.M
	b = m.StepsLeft
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E6 = Fn15607(m, j+128)
	a = m.M
	b = m.StepsLeft
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	m.G0 = j + 192
	goto fu
fv:
	hB = Eg
	goto fw
fx:
	oP = c2 + 6
	goto fy
fz:
	m.StepsLeft = b - 1
	Ei = Fn15613(m, j+128, hz)
	a = m.M
	b = m.StepsLeft
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn18370(m, c, ax+1, hz, e)
	a = m.M
	b = m.StepsLeft
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	El = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < El {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Em = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	hC = int32(*(*int16)(unsafe.Add(a, uint32(c3)+4)))
	if hC < 0 {
		goto fR
	}
	hD = hC >> 5
fS:
	if base.B2i32(hD <= a1)|base.B2i32(uint32(hD) <= uint32(a1)) != 0 {
		c4 = a1
		goto L
	}
	En = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if hC&2 != 0 {
		goto fT
	}
	oR = En
fU:
	Eo = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1+oR))))
	hE = a1
	oS = Eo
	goto fA
fR:
	hD = Em
	goto fS
fT:
	oR = c3 + 6
	goto fU
au:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	EP = *(*int32)(unsafe.Add(a, uint32(pf)))
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+16))
	m.StepsLeft = b - 1
	m.T0[EQ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, pf, aZ, j+128, j - -64, j, c+24, e)
	a = m.M
	b = m.StepsLeft
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	ES = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ES {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c4
	goto n
fB:
	hH = Es
	goto fC
fD:
	hI = j + 134
	goto fE
fF:
	if 1 == hH {
		a2 = ah
		goto u
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(hI+2))))
	if oU&64512 != 56320 {
		a2 = ah
		goto u
	}
	oV = ah<<10 + oU - 56613888
	goto fG
fH:
	hK = Eu
	goto fI
fJ:
	hL = c5 + 6
	goto fK
fL:
	if 1 == hK {
		a3 = ai
		goto v
	}
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(hL+2))))
	if oX&64512 != 56320 {
		a3 = ai
		goto v
	}
	oY = ai<<10 + oX - 56613888
	goto fM
fN:
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EA = *(*int32)(unsafe.Add(a, uint32(o0)))
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+60))
	m.StepsLeft = b - 1
	EC = m.T0[EB].(func(*base.Module, int32, int32) int32)(m, o0, oY)
	a = m.M
	b = m.StepsLeft
	ED = m.ExcPending
	if ED != 0 {
		goto a
	}
	if EC != 0 {
		goto au
	}
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 < 16 {
		c9 = 0
		goto av
	}
	c8 = a4 - 15
	EH = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hM = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if hM < 0 {
		goto fX
	}
	o1 = hM >> 5
fY:
	if uint32(o1) <= uint32(c8) {
		c9 = c8
		goto av
	}
	EI = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if hM&2 != 0 {
		goto fZ
	}
	o2 = EI
f0:
	EJ = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1+o2))))
	if EJ&64512 == 56320 {
		goto f1
	}
	o3 = c8
f2:
	c9 = o3
av:
	o4 = a4 - c9
	o5 = 8
	o6 = c7 + o5
	m.StepsLeft = b - 1
	Fn15628(m, a5, c9, o4, o6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o8 = 0
	*(*uint16)(unsafe.Add(a, uint32(o7+o4<<1+o5))) = uint16(o8)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EK = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hN = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if hN < o8 {
		goto f3
	}
	hO = hN >> 5
f4:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o9 = hO - hP
	if o9 < 16 {
		da = o9
		goto aw
	}
	pa = hP + 14
	if uint32(hO) <= uint32(pa) {
		da = 15
		goto aw
	}
	EL = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if hN&2 != 0 {
		goto f5
	}
	pb = EL
f6:
	EM = int32(*(*uint16)(unsafe.Add(a, uint32(pa<<1+pb))))
	if EM&64512 == 55296 {
		goto f7
	}
	pc = 15
f8:
	da = pc
aw:
	pd = 40
	pe = o7 + pd
	m.StepsLeft = b - 1
	Fn15628(m, a6, hP, da, pe)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = pe
	EN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	EO = 0
	*(*uint16)(unsafe.Add(a, uint32(EN+da<<1+pd))) = uint16(EO)
	goto fQ
fX:
	o1 = EH
	goto fY
fZ:
	o2 = a5 + 6
	goto f0
f1:
	o3 = a4 - 14
	goto f2
f3:
	hO = EK
	goto f4
f5:
	pb = a6 + 6
	goto f6
f7:
	pc = 14
	goto f8
fV:
	ET = m.G0
	db = ET - 16
	m.G0 = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dc != 0 {
		goto f9
	}
ga:
	m.G0 = db + 16
	goto fW
f9:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a7 < 16 {
		de = 0
		goto ax
	}
	dd = a7 - 15
	EU = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	hQ = int32(*(*int16)(unsafe.Add(a, uint32(a8)+4)))
	if hQ < 0 {
		goto gb
	}
	pg = hQ >> 5
gc:
	if uint32(pg) <= uint32(dd) {
		de = dd
		goto ax
	}
	EV = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if hQ&2 != 0 {
		goto gd
	}
	ph = EV
ge:
	EW = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1+ph))))
	if EW&64512 == 56320 {
		goto gf
	}
	pi = dd
gg:
	de = pi
ax:
	pj = a7 - de
	pk = 8
	pl = dc + pk
	m.StepsLeft = b - 1
	Fn15628(m, a8, de, pj, pl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pn = 0
	*(*uint16)(unsafe.Add(a, uint32(pm+pj<<1+pk))) = uint16(pn)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hR = int32(*(*int16)(unsafe.Add(a, uint32(a9)+4)))
	if hR < pn {
		goto gh
	}
	hS = hR >> 5
gi:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	po = hS - hT
	if po < 16 {
		df = po
		goto ay
	}
	pp = hT + 14
	if uint32(hS) <= uint32(pp) {
		df = 15
		goto ay
	}
	EY = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if hR&2 != 0 {
		goto gj
	}
	pq = EY
gk:
	EZ = int32(*(*uint16)(unsafe.Add(a, uint32(pp<<1+pq))))
	if EZ&64512 == 55296 {
		goto gl
	}
	pr = 15
gm:
	df = pr
ay:
	ps = 40
	pt = pm + ps
	m.StepsLeft = b - 1
	Fn15628(m, a9, hT, df, pt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = pt
	E0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E1 = 0
	*(*uint16)(unsafe.Add(a, uint32(E0+df<<1+ps))) = uint16(E1)
	goto ga
gb:
	pg = EU
	goto gc
gd:
	ph = a8 + 6
	goto ge
gf:
	pi = a7 - 14
	goto gg
gh:
	hS = EX
	goto gi
gj:
	pq = a9 + 6
	goto gk
gl:
	pr = 14
	goto gm
fi:
	hW = E9
	goto fj
fl:
	Fa = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	if px&2 != 0 {
		goto gn
	}
	py = Fa
gp:
	Fb = int32(*(*uint16)(unsafe.Add(a, uint32(py+hX))))
	ay = Fb
	goto fm
gn:
	py = hY + 6
	goto gp
fn:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[38]))))
	pz = int32(uint32(Fc)>>2) & 1
	goto fo
fp:
	h4 = Fd
	goto fq
fr:
	pB = c + 24
	N = Fe
	h6 = 0
	pC = pA
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(h)+72))
	pD = base.I32_extend16_s(pC)
	if pD < 0 {
		goto gr
	}
	pE = pD >> 5
gs:
	if h6 < pE {
		goto gt
	}
	ds = -1
gu:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FR = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ij = int32(*(*int16)(unsafe.Add(a, uint32(dt)+4)))
	if ij < 0 {
		goto gv
	}
	ik = ij >> 5
gw:
	if base.B2i32(ik <= N)|base.B2i32(uint32(ik) <= uint32(N)) != 0 {
		goto az
	}
	FS = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	if ij&2 != 0 {
		goto gx
	}
	ql = FS
gy:
	FT = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1+ql))))
	if FT != 45 {
		goto az
	}
	if ds < 0 {
		goto gz
	}
	m.StepsLeft = b - 1
	F5 = Fn18371(m, c, N+1, h - -64, e)
	a = m.M
	b = m.StepsLeft
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < F7 {
		goto b
	}
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if uint32(F8) <= 31 {
		goto gA
	}
	dE = h - -64
	qO = 0
	Gj = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	it = int32(*(*int16)(unsafe.Add(a, uint32(dE)+4)))
	if it < qO {
		goto gB
	}
	iu = it >> 5
gC:
	if uint32(iu) <= uint32(qO) {
		bm = 65535
		goto w
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	if it&2 != 0 {
		goto gD
	}
	iv = Gk
gE:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(iv+0))))
	if ak&63488 != 55296 {
		bm = ak
		goto w
	}
	if ak&1024 == 0 {
		goto gF
	}
	bm = ak
w:
	dF = bm
gG:
	if dF < ds {
		goto gH
	}
	Gw = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(Gw)
	*(*int32)(unsafe.Add(a, uint32(h))) = 11519572
	iA = ds
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF == iA {
		goto gJ
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c)))
	iB = iA + 1
	Gx = *(*int32)(unsafe.Add(a, uint32(q4)))
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+68))
	m.StepsLeft = b - 1
	Gz = m.T0[Gy].(func(*base.Module, int32, int32) int32)(m, q4, iB)
	a = m.M
	b = m.StepsLeft
	GA = m.ExcPending
	if GA != 0 {
		goto a
	}
	if Gz == 0 {
		goto gK
	}
	if iB&2147481600 == 55296 {
		goto gL
	}
	q5 = iB - 65533
	if uint32(q5) <= 2 {
		goto gM
	}
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if GH&1 != 0 {
		goto gN
	}
gO:
	q6 = 0
	GJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q7 = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if q7 < q6 {
		goto gP
	}
	q8 = q7 >> 5
gQ:
	q9 = q5 + 65533
	m.StepsLeft = b - 1
	Fn15642(m, h, q6, q8, q9)
	a = m.M
	b = m.StepsLeft
	GK = m.ExcPending
	if GK != 0 {
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rb = h + 128
	GL = *(*int32)(unsafe.Add(a, uint32(ra)))
	GM = *(*int32)(unsafe.Add(a, uint32(GL)+16))
	m.StepsLeft = b - 1
	m.T0[GM].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, ra, aZ, rb, h, rb, pB, e)
	a = m.M
	b = m.StepsLeft
	GN = m.ExcPending
	if GN != 0 {
		goto a
	}
	GO = *(*int32)(unsafe.Add(a, uint32(e)))
	if GO <= 0 {
		iA = q9
		goto gI
	}
M:
	GP = m.G0
	dL = GP - 16
	m.G0 = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dM != 0 {
		goto gR
	}
gS:
	m.G0 = dL + 16
i:
	m.StepsLeft = b - 1
	GY = Fn15607(m, h)
	a = m.M
	b = m.StepsLeft
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	goto b
gT:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G4 = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	iH = int32(*(*int16)(unsafe.Add(a, uint32(iG)+4)))
	if iH < 0 {
		goto gU
	}
	iI = iH >> 5
gV:
	if iI <= N {
		iP = N
		goto aA
	}
	dQ = N
	iJ = iG
	rr = iH
	iK = N << 1
	rs = iI
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dQ) < uint32(rs) {
		goto gX
	}
	ru = 65535
gY:
	m.StepsLeft = b - 1
	G7 = Fn15659(m, ru)
	a = m.M
	b = m.StepsLeft
	if G7 == 0 {
		iP = dQ
		goto aA
	}
	iL = dQ + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G8 = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	iN = int32(*(*int16)(unsafe.Add(a, uint32(iM)+4)))
	if iN < 0 {
		goto gZ
	}
	iO = iN >> 5
g0:
	if iL < iO {
		dQ = iL
		iJ = iM
		rr = iN
		iK = iK + 2
		rs = iO
		goto gW
	}
	iP = iL
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iP
	goto b
gr:
	pE = Fh
	goto gs
gt:
	az = h6
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = h - -64
	Fi = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	h7 = int32(*(*int16)(unsafe.Add(a, uint32(dh)+4)))
	if h7 < 0 {
		goto g2
	}
	h8 = h7 >> 5
g3:
	if uint32(h8) <= uint32(az) {
		aj = 65535
		goto j
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if h7&2 != 0 {
		goto g4
	}
	h9 = Fj
g5:
	pF = h9 + az<<1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(pF))))
	if O&63488 != 55296 {
		aj = O
		goto j
	}
	if O&1024 == 0 {
		goto g6
	}
	if az <= 0 {
		aj = O
		goto j
	}
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pF-2))))
	if pI&64512 != 55296 {
		aj = O
		goto j
	}
	aj = O + pI<<10 - 56613888
j:
	P = aj
g7:
	pJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Fk = *(*int32)(unsafe.Add(a, uint32(pJ)))
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)+68))
	m.StepsLeft = b - 1
	Fm = m.T0[Fl].(func(*base.Module, int32, int32) int32)(m, pJ, P)
	a = m.M
	b = m.StepsLeft
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	if Fm == 0 {
		goto g8
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pZ = h + 128
	Fz = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(Fz)
	*(*int32)(unsafe.Add(a, uint32(h))) = 11519572
	if uint32(P) <= 65535 {
		goto g9
	}
	if 1114111 < uint32(P) {
		goto ha
	}
	FA = int32(uint32(P)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(FA)
	p0 = P&1023 | -9216
	p1 = 8
	p2 = 66
hb:
	*(*uint16)(unsafe.Add(a, uint32(h+p1))) = uint16(p0)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(p2)
ha:
	FB = *(*int32)(unsafe.Add(a, uint32(pY)))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+16))
	m.StepsLeft = b - 1
	m.T0[FC].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, pY, aZ, pZ, h, pZ, pB, e)
	a = m.M
	b = m.StepsLeft
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	FE = Fn15607(m, h)
	a = m.M
	b = m.StepsLeft
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	FG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < FG {
		goto hc
	}
	if uint32(P) < 65536 {
		goto hd
	}
	qh = 2
he:
	qi = qh + az
	FQ = *(*int32)(unsafe.Add(a, uint32(h)+72))
	qj = int32(*(*int16)(unsafe.Add(a, uint32(h)+68)))
	if qj < 0 {
		goto hf
	}
	qk = qj >> 5
hg:
	if qi < qk {
		az = qi
		goto g1
	}
	ds = P
	goto gu
g2:
	h8 = Fi
	goto g3
g4:
	h9 = dh + 6
	goto g5
g6:
	pG = az + 1
	if pG == h8 {
		aj = O
		goto j
	}
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(h9+pG<<1))))
	if pH&64512 != 56320 {
		aj = O
		goto j
	}
	P = O<<10 + pH - 56613888
	goto g7
g8:
	Fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Fo {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8431436
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Fp == 0 {
		goto b
	}
	Fq = m.G0
	di = Fq - 16
	m.G0 = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dj != 0 {
		goto hh
	}
hi:
	m.G0 = di + 16
	goto b
hh:
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba < 16 {
		dl = 0
		goto aB
	}
	dk = ba - 15
	Fr = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ia = int32(*(*int16)(unsafe.Add(a, uint32(bb)+4)))
	if ia < 0 {
		goto hj
	}
	pK = ia >> 5
hk:
	if uint32(pK) <= uint32(dk) {
		dl = dk
		goto aB
	}
	Fs = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if ia&2 != 0 {
		goto hl
	}
	pL = Fs
hm:
	Ft = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1+pL))))
	if Ft&64512 == 56320 {
		goto hn
	}
	pM = dk
ho:
	dl = pM
aB:
	pN = ba - dl
	pO = 8
	pP = dj + pO
	m.StepsLeft = b - 1
	Fn15628(m, bb, dl, pN, pP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pR = 0
	*(*uint16)(unsafe.Add(a, uint32(pQ+pN<<1+pO))) = uint16(pR)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fu = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ib = int32(*(*int16)(unsafe.Add(a, uint32(bc)+4)))
	if ib < pR {
		goto hp
	}
	ic = ib >> 5
hq:
	id = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pS = ic - id
	if pS < 16 {
		dm = pS
		goto aC
	}
	pT = id + 14
	if uint32(ic) <= uint32(pT) {
		dm = 15
		goto aC
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if ib&2 != 0 {
		goto hr
	}
	pU = Fv
hs:
	Fw = int32(*(*uint16)(unsafe.Add(a, uint32(pT<<1+pU))))
	if Fw&64512 == 55296 {
		goto ht
	}
	pV = 15
hu:
	dm = pV
aC:
	pW = 40
	pX = pQ + pW
	m.StepsLeft = b - 1
	Fn15628(m, bc, id, dm, pX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = pX
	Fx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fy = 0
	*(*uint16)(unsafe.Add(a, uint32(Fx+dm<<1+pW))) = uint16(Fy)
	goto hi
hj:
	pK = Fr
	goto hk
hl:
	pL = bb + 6
	goto hm
hn:
	pM = ba - 14
	goto ho
hp:
	ic = Fu
	goto hq
hr:
	pU = bc + 6
	goto hs
ht:
	pV = 14
	goto hu
g9:
	p0 = P
	p1 = 6
	p2 = 34
	goto hb
hc:
	FH = m.G0
	dn = FH - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if do != 0 {
		goto hv
	}
hw:
	m.G0 = dn + 16
	goto b
hv:
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd < 16 {
		dq = 0
		goto aD
	}
	dp = bd - 15
	FI = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ie = int32(*(*int16)(unsafe.Add(a, uint32(be)+4)))
	if ie < 0 {
		goto hx
	}
	p3 = ie >> 5
hy:
	if uint32(p3) <= uint32(dp) {
		dq = dp
		goto aD
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if ie&2 != 0 {
		goto hz
	}
	p4 = FJ
hA:
	FK = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1+p4))))
	if FK&64512 == 56320 {
		goto hB
	}
	p5 = dp
hC:
	dq = p5
aD:
	p6 = bd - dq
	p7 = 8
	p8 = do + p7
	m.StepsLeft = b - 1
	Fn15628(m, be, dq, p6, p8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qa = 0
	*(*uint16)(unsafe.Add(a, uint32(p9+p6<<1+p7))) = uint16(qa)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FL = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ig = int32(*(*int16)(unsafe.Add(a, uint32(bf)+4)))
	if ig < qa {
		goto hD
	}
	ih = ig >> 5
hE:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qb = ih - ii
	if qb < 16 {
		dr = qb
		goto aE
	}
	qc = ii + 14
	if uint32(ih) <= uint32(qc) {
		dr = 15
		goto aE
	}
	FM = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if ig&2 != 0 {
		goto hF
	}
	qd = FM
hG:
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(qc<<1+qd))))
	if FN&64512 == 55296 {
		goto hH
	}
	qe = 15
hI:
	dr = qe
aE:
	qf = 40
	qg = p9 + qf
	m.StepsLeft = b - 1
	Fn15628(m, bf, ii, dr, qg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = qg
	FO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	FP = 0
	*(*uint16)(unsafe.Add(a, uint32(FO+dr<<1+qf))) = uint16(FP)
	goto hw
hx:
	p3 = FI
	goto hy
hz:
	p4 = be + 6
	goto hA
hB:
	p5 = bd - 14
	goto hC
hD:
	ih = FL
	goto hE
hF:
	qd = bf + 6
	goto hG
hH:
	qe = 14
	goto hI
hd:
	qh = 1
	goto he
hf:
	qk = FQ
	goto hg
az:
	goto gT
gv:
	ik = FR
	goto gw
gx:
	ql = dt + 6
	goto gy
gz:
	FU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < FU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8643840
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	FV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if FV == 0 {
		goto b
	}
	FW = m.G0
	du = FW - 16
	m.G0 = du
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dv != 0 {
		goto hJ
	}
hK:
	m.G0 = du + 16
	goto b
hJ:
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg < 16 {
		dx = 0
		goto aF
	}
	dw = bg - 15
	FX = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	il = int32(*(*int16)(unsafe.Add(a, uint32(bh)+4)))
	if il < 0 {
		goto hL
	}
	qm = il >> 5
hM:
	if uint32(qm) <= uint32(dw) {
		dx = dw
		goto aF
	}
	FY = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if il&2 != 0 {
		goto hN
	}
	qn = FY
hO:
	FZ = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1+qn))))
	if FZ&64512 == 56320 {
		goto hP
	}
	qo = dw
hQ:
	dx = qo
aF:
	qp = bg - dx
	qq = 8
	qr = dv + qq
	m.StepsLeft = b - 1
	Fn15628(m, bh, dx, qp, qr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = qr
	qs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qt = 0
	*(*uint16)(unsafe.Add(a, uint32(qs+qp<<1+qq))) = uint16(qt)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F0 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	im = int32(*(*int16)(unsafe.Add(a, uint32(bi)+4)))
	if im < qt {
		goto hR
	}
	in = im >> 5
hS:
	io = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qu = in - io
	if qu < 16 {
		dy = qu
		goto aG
	}
	qv = io + 14
	if uint32(in) <= uint32(qv) {
		dy = 15
		goto aG
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if im&2 != 0 {
		goto hT
	}
	qw = F1
hU:
	F2 = int32(*(*uint16)(unsafe.Add(a, uint32(qv<<1+qw))))
	if F2&64512 == 55296 {
		goto hV
	}
	qx = 15
hW:
	dy = qx
aG:
	qy = 40
	qz = qs + qy
	m.StepsLeft = b - 1
	Fn15628(m, bi, io, dy, qz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = qz
	F3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F4 = 0
	*(*uint16)(unsafe.Add(a, uint32(F3+dy<<1+qy))) = uint16(F4)
	goto hK
hL:
	qm = FX
	goto hM
hN:
	qn = bh + 6
	goto hO
hP:
	qo = bg - 14
	goto hQ
hR:
	in = F0
	goto hS
hT:
	qw = bi + 6
	goto hU
hV:
	qx = 14
	goto hW
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8643887
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	F9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F9 == 0 {
		goto b
	}
	Ga = m.G0
	dz = Ga - 16
	m.G0 = dz
	dA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dA != 0 {
		goto hX
	}
hY:
	m.G0 = dz + 16
	goto b
hX:
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj < 16 {
		dC = 0
		goto aH
	}
	dB = bj - 15
	Gb = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ip = int32(*(*int16)(unsafe.Add(a, uint32(bk)+4)))
	if ip < 0 {
		goto hZ
	}
	qA = ip >> 5
h0:
	if uint32(qA) <= uint32(dB) {
		dC = dB
		goto aH
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if ip&2 != 0 {
		goto h1
	}
	qB = Gc
h2:
	Gd = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1+qB))))
	if Gd&64512 == 56320 {
		goto h3
	}
	qC = dB
h4:
	dC = qC
aH:
	qD = bj - dC
	qE = 8
	qF = dA + qE
	m.StepsLeft = b - 1
	Fn15628(m, bk, dC, qD, qF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qH = 0
	*(*uint16)(unsafe.Add(a, uint32(qG+qD<<1+qE))) = uint16(qH)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ge = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	iq = int32(*(*int16)(unsafe.Add(a, uint32(bl)+4)))
	if iq < qH {
		goto h5
	}
	ir = iq >> 5
h6:
	is = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qI = ir - is
	if qI < 16 {
		dD = qI
		goto aI
	}
	qJ = is + 14
	if uint32(ir) <= uint32(qJ) {
		dD = 15
		goto aI
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if iq&2 != 0 {
		goto h7
	}
	qK = Gf
h8:
	Gg = int32(*(*uint16)(unsafe.Add(a, uint32(qJ<<1+qK))))
	if Gg&64512 == 55296 {
		goto h9
	}
	qL = 15
ia:
	dD = qL
aI:
	qM = 40
	qN = qG + qM
	m.StepsLeft = b - 1
	Fn15628(m, bl, is, dD, qN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = qN
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gi = 0
	*(*uint16)(unsafe.Add(a, uint32(Gh+dD<<1+qM))) = uint16(Gi)
	goto hY
hZ:
	qA = Gb
	goto h0
h1:
	qB = bk + 6
	goto h2
h3:
	qC = bj - 14
	goto h4
h5:
	ir = Ge
	goto h6
h7:
	qK = bl + 6
	goto h8
h9:
	qL = 14
	goto ia
gB:
	iu = Gj
	goto gC
gD:
	iv = dE + 6
	goto gE
gF:
	if 1 == iu {
		bm = ak
		goto w
	}
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(iv+2))))
	if qP&64512 != 56320 {
		bm = ak
		goto w
	}
	dF = ak<<10 + qP - 56613888
	goto gG
gH:
	Gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Gl {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8643932
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Gm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Gm == 0 {
		goto b
	}
	Gn = m.G0
	dG = Gn - 16
	m.G0 = dG
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dH != 0 {
		goto ib
	}
ic:
	m.G0 = dG + 16
	goto b
ib:
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn < 16 {
		dJ = 0
		goto aJ
	}
	dI = bn - 15
	Go = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	iw = int32(*(*int16)(unsafe.Add(a, uint32(bo)+4)))
	if iw < 0 {
		goto id
	}
	qQ = iw >> 5
ie:
	if uint32(qQ) <= uint32(dI) {
		dJ = dI
		goto aJ
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if iw&2 != 0 {
		goto ig
	}
	qR = Gp
ih:
	Gq = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1+qR))))
	if Gq&64512 == 56320 {
		goto ii
	}
	qS = dI
ij:
	dJ = qS
aJ:
	qT = bn - dJ
	qU = 8
	qV = dH + qU
	m.StepsLeft = b - 1
	Fn15628(m, bo, dJ, qT, qV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qX = 0
	*(*uint16)(unsafe.Add(a, uint32(qW+qT<<1+qU))) = uint16(qX)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gr = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ix = int32(*(*int16)(unsafe.Add(a, uint32(bp)+4)))
	if ix < qX {
		goto ik
	}
	iy = ix >> 5
il:
	iz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qY = iy - iz
	if qY < 16 {
		dK = qY
		goto aK
	}
	qZ = iz + 14
	if uint32(iy) <= uint32(qZ) {
		dK = 15
		goto aK
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if ix&2 != 0 {
		goto im
	}
	q0 = Gs
in:
	Gt = int32(*(*uint16)(unsafe.Add(a, uint32(qZ<<1+q0))))
	if Gt&64512 == 55296 {
		goto io
	}
	q1 = 15
ip:
	dK = q1
aK:
	q2 = 40
	q3 = qW + q2
	m.StepsLeft = b - 1
	Fn15628(m, bp, iz, dK, q3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = q3
	Gu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gv = 0
	*(*uint16)(unsafe.Add(a, uint32(Gu+dK<<1+q2))) = uint16(Gv)
	goto ic
id:
	qQ = Go
	goto ie
ig:
	qR = bo + 6
	goto ih
ii:
	qS = bn - 14
	goto ij
ik:
	iy = Gr
	goto il
im:
	q0 = bp + 6
	goto in
io:
	q1 = 14
	goto ip
gJ:
	if uint32(dF) < 65536 {
		goto iq
	}
	rq = 2
ir:
	m.StepsLeft = b - 1
	G1 = Fn15607(m, h)
	a = m.M
	b = m.StepsLeft
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	G3 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	N = F5
	h6 = rq
	pC = G3
	goto gq
gK:
	GB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GB {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8431481
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GC != 0 {
		goto M
	}
	goto i
gL:
	GD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GD {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8669057
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GE != 0 {
		goto M
	}
	goto i
gM:
	GF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GF {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8870708
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GG != 0 {
		goto M
	}
	goto i
gN:
	GI = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(GI)
	goto gO
gP:
	q8 = GJ
	goto gQ
gR:
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq < 16 {
		dO = 0
		goto aL
	}
	dN = bq - 15
	GQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	iC = int32(*(*int16)(unsafe.Add(a, uint32(br)+4)))
	if iC < 0 {
		goto is
	}
	rc = iC >> 5
it:
	if uint32(rc) <= uint32(dN) {
		dO = dN
		goto aL
	}
	GR = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if iC&2 != 0 {
		goto iu
	}
	rd = GR
iv:
	GS = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1+rd))))
	if GS&64512 == 56320 {
		goto iw
	}
	re = dN
ix:
	dO = re
aL:
	rf = bq - dO
	rg = 8
	rh = dM + rg
	m.StepsLeft = b - 1
	Fn15628(m, br, dO, rf, rh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rj = 0
	*(*uint16)(unsafe.Add(a, uint32(ri+rf<<1+rg))) = uint16(rj)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	GT = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	iD = int32(*(*int16)(unsafe.Add(a, uint32(bs)+4)))
	if iD < rj {
		goto iy
	}
	iE = iD >> 5
iz:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rk = iE - iF
	if rk < 16 {
		dP = rk
		goto aM
	}
	rl = iF + 14
	if uint32(iE) <= uint32(rl) {
		dP = 15
		goto aM
	}
	GU = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if iD&2 != 0 {
		goto iA
	}
	rm = GU
iB:
	GV = int32(*(*uint16)(unsafe.Add(a, uint32(rl<<1+rm))))
	if GV&64512 == 55296 {
		goto iC
	}
	rn = 15
iD:
	dP = rn
aM:
	ro = 40
	rp = ri + ro
	m.StepsLeft = b - 1
	Fn15628(m, bs, iF, dP, rp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = rp
	GW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	GX = 0
	*(*uint16)(unsafe.Add(a, uint32(GW+dP<<1+ro))) = uint16(GX)
	goto gS
is:
	rc = GQ
	goto it
iu:
	rd = br + 6
	goto iv
iw:
	re = bq - 14
	goto ix
iy:
	iE = GT
	goto iz
iA:
	rm = bs + 6
	goto iB
iC:
	rn = 14
	goto iD
iq:
	rq = 1
	goto ir
gU:
	iI = G4
	goto gV
gX:
	G5 = *(*int32)(unsafe.Add(a, uint32(iJ)+16))
	if rr&2 != 0 {
		goto iE
	}
	rt = G5
iF:
	G6 = int32(*(*uint16)(unsafe.Add(a, uint32(rt+iK))))
	ru = G6
	goto gY
iE:
	rt = iJ + 6
	goto iF
gZ:
	iO = G8
	goto g0
fs:
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt < 16 {
		dU = 0
		goto aN
	}
	dT = bt - 15
	Hb = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	iQ = int32(*(*int16)(unsafe.Add(a, uint32(bu)+4)))
	if iQ < 0 {
		goto iG
	}
	rv = iQ >> 5
iH:
	if uint32(rv) <= uint32(dT) {
		dU = dT
		goto aN
	}
	Hc = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if iQ&2 != 0 {
		goto iI
	}
	rw = Hc
iJ:
	Hd = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<1+rw))))
	if Hd&64512 == 56320 {
		goto iK
	}
	rx = dT
iL:
	dU = rx
aN:
	ry = bt - dU
	rz = 8
	rA = dS + rz
	m.StepsLeft = b - 1
	Fn15628(m, bu, dU, ry, rA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rC = 0
	*(*uint16)(unsafe.Add(a, uint32(rB+ry<<1+rz))) = uint16(rC)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	He = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	iR = int32(*(*int16)(unsafe.Add(a, uint32(bv)+4)))
	if iR < rC {
		goto iM
	}
	iS = iR >> 5
iN:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rD = iS - iT
	if rD < 16 {
		dV = rD
		goto aO
	}
	rE = iT + 14
	if uint32(iS) <= uint32(rE) {
		dV = 15
		goto aO
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if iR&2 != 0 {
		goto iO
	}
	rF = Hf
iP:
	Hg = int32(*(*uint16)(unsafe.Add(a, uint32(rE<<1+rF))))
	if Hg&64512 == 55296 {
		goto iQ
	}
	rG = 15
iR:
	dV = rG
aO:
	rH = 40
	rI = rB + rH
	m.StepsLeft = b - 1
	Fn15628(m, bv, iT, dV, rI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = rI
	Hh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Hi = 0
	*(*uint16)(unsafe.Add(a, uint32(Hh+dV<<1+rH))) = uint16(Hi)
	goto ft
iG:
	rv = Hb
	goto iH
iI:
	rw = bu + 6
	goto iJ
iK:
	rx = bt - 14
	goto iL
iM:
	iS = He
	goto iN
iO:
	rF = bv + 6
	goto iP
iQ:
	rG = 14
	goto iR
e2:
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw < 16 {
		dZ = 0
		goto aP
	}
	dY = bw - 15
	Hs = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iV = int32(*(*int16)(unsafe.Add(a, uint32(bx)+4)))
	if iV < 0 {
		goto iS
	}
	rK = iV >> 5
iT:
	if uint32(rK) <= uint32(dY) {
		dZ = dY
		goto aP
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if iV&2 != 0 {
		goto iU
	}
	rL = Ht
iV:
	Hu = int32(*(*uint16)(unsafe.Add(a, uint32(dY<<1+rL))))
	if Hu&64512 == 56320 {
		goto iW
	}
	rM = dY
iX:
	dZ = rM
aP:
	rN = bw - dZ
	rO = 8
	rP = dX + rO
	m.StepsLeft = b - 1
	Fn15628(m, bx, dZ, rN, rP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rR = 0
	*(*uint16)(unsafe.Add(a, uint32(rQ+rN<<1+rO))) = uint16(rR)
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Hv = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iW = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if iW < rR {
		goto iY
	}
	iX = iW >> 5
iZ:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rS = iX - iY
	if rS < 16 {
		d0 = rS
		goto aQ
	}
	rT = iY + 14
	if uint32(iX) <= uint32(rT) {
		d0 = 15
		goto aQ
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if iW&2 != 0 {
		goto i0
	}
	rU = Hw
i1:
	Hx = int32(*(*uint16)(unsafe.Add(a, uint32(rT<<1+rU))))
	if Hx&64512 == 55296 {
		goto i2
	}
	rV = 15
i3:
	d0 = rV
aQ:
	rW = 40
	rX = rQ + rW
	m.StepsLeft = b - 1
	Fn15628(m, by, iY, d0, rX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = rX
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Hz = 0
	*(*uint16)(unsafe.Add(a, uint32(Hy+d0<<1+rW))) = uint16(Hz)
	goto e3
iS:
	rK = Hs
	goto iT
iU:
	rL = bx + 6
	goto iV
iW:
	rM = bw - 14
	goto iX
iY:
	iX = Hv
	goto iZ
i0:
	rU = by + 6
	goto i1
i2:
	rV = 14
	goto i3
co:
	bz = HA
	goto cp
cq:
	rZ = 2
	i1 = rY<<1 + rZ
	d2 = iZ
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d2) < uint32(bz) {
		goto i5
	}
i6:
	r2 = d2 + 1
	if bz != r2 {
		i1 = i1 + 2
		d2 = r2
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bz
	ab = c
	ac = e
	goto g
i7:
	r3 = d2 + 1
	goto cr
i5:
	HB = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	if i0&rZ != 0 {
		goto i8
	}
	r0 = HB
i9:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(r0+i1))))
	if int32(1)<<(uint(d3)%32)&13312 != 0 {
		goto ja
	}
	r1 = 0
jb:
	if r1|(base.B2i32(d3 == 133)|base.B2i32(uint32(d3-8232) < 2)) != 0 {
		goto i7
	}
	goto i6
i8:
	r0 = d1 + 6
	goto i9
ja:
	r1 = base.B2i32(uint32(d3) <= 13)
	goto jb
ce:
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA < 16 {
		d7 = 0
		goto aR
	}
	d6 = bA - 15
	HF = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	i2 = int32(*(*int16)(unsafe.Add(a, uint32(bB)+4)))
	if i2 < 0 {
		goto jc
	}
	r4 = i2 >> 5
jd:
	if uint32(r4) <= uint32(d6) {
		d7 = d6
		goto aR
	}
	HG = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if i2&2 != 0 {
		goto je
	}
	r5 = HG
jf:
	HH = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1+r5))))
	if HH&64512 == 56320 {
		goto jg
	}
	r6 = d6
jh:
	d7 = r6
aR:
	r7 = bA - d7
	r8 = 8
	r9 = d5 + r8
	m.StepsLeft = b - 1
	Fn15628(m, bB, d7, r7, r9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sb = 0
	*(*uint16)(unsafe.Add(a, uint32(sa+r7<<1+r8))) = uint16(sb)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	HI = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	i3 = int32(*(*int16)(unsafe.Add(a, uint32(bC)+4)))
	if i3 < sb {
		goto ji
	}
	i4 = i3 >> 5
jj:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sc = i4 - i5
	if sc < 16 {
		d8 = sc
		goto aS
	}
	sd = i5 + 14
	if uint32(i4) <= uint32(sd) {
		d8 = 15
		goto aS
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if i3&2 != 0 {
		goto jk
	}
	se = HJ
jl:
	HK = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1+se))))
	if HK&64512 == 55296 {
		goto jm
	}
	sf = 15
jn:
	d8 = sf
aS:
	sg = 40
	sh = sa + sg
	m.StepsLeft = b - 1
	Fn15628(m, bC, i5, d8, sh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = sh
	HL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HM = 0
	*(*uint16)(unsafe.Add(a, uint32(HL+d8<<1+sg))) = uint16(HM)
	goto cf
jc:
	r4 = HF
	goto jd
je:
	r5 = bB + 6
	goto jf
jg:
	r6 = bA - 14
	goto jh
ji:
	i4 = HI
	goto jj
jk:
	se = bC + 6
	goto jl
jm:
	sf = 14
	goto jn
cn:
	switch int32(18) {
	case 0:
		goto jo
	default:
	case 17:
		goto jp
	case 18:
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto r
jo:
	sk = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = (sj^sk)&si ^ sk
	goto r
jp:
	HQ = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = HQ & -2049
	goto r
jq:
	HP = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = HP | si
	goto r
cl:
	HU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(HU)
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = 11519572
	HV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sl = HV + 1
	m.StepsLeft = b - 1
	x = Fn18367(m, c, sl, d+704)
	a = m.M
	b = m.StepsLeft
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	if sl < x {
		goto jr
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < HZ {
		goto x
	}
js:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8996274
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	H0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H0 == 0 {
		goto x
	}
	H1 = m.G0
	d9 = H1 - 16
	m.G0 = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ea != 0 {
		goto jt
	}
ju:
	m.G0 = d9 + 16
x:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ia = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	ja = int32(*(*int16)(unsafe.Add(a, uint32(ee)+4)))
	if ja < 0 {
		goto jv
	}
	sA = ja >> 5
jw:
	if uint32(sA) <= uint32(x) {
		goto N
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	if ja&2 != 0 {
		goto jx
	}
	sB = Ib
jy:
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1+sB))))
	switch Ic - 91 {
	case 0:
		goto jz
	default:
	case 2:
		goto jA
	}
N:
	QQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < QQ {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8571347
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	QR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if QR == 0 {
		goto k
	}
	QS = m.G0
	f6 = QS - 16
	m.G0 = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f7 != 0 {
		goto jB
	}
jC:
	m.G0 = f6 + 16
k:
	m.StepsLeft = b - 1
	Q1 = Fn15607(m, d+704)
	a = m.M
	b = m.StepsLeft
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	goto cm
jr:
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if 31 < uint32(HX) {
		goto x
	}
	HY = *(*int32)(unsafe.Add(a, uint32(e)))
	if HY <= 0 {
		goto js
	}
	goto x
jt:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD < 16 {
		ec = 0
		goto aT
	}
	eb = bD - 15
	H2 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	i6 = int32(*(*int16)(unsafe.Add(a, uint32(bE)+4)))
	if i6 < 0 {
		goto jD
	}
	sm = i6 >> 5
jE:
	if uint32(sm) <= uint32(eb) {
		ec = eb
		goto aT
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if i6&2 != 0 {
		goto jF
	}
	sn = H3
jG:
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1+sn))))
	if H4&64512 == 56320 {
		goto jH
	}
	so = eb
jI:
	ec = so
aT:
	sp = bD - ec
	sq = 8
	sr = ea + sq
	m.StepsLeft = b - 1
	Fn15628(m, bE, ec, sp, sr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(c)+20))
	st = 0
	*(*uint16)(unsafe.Add(a, uint32(ss+sp<<1+sq))) = uint16(st)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H5 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	i7 = int32(*(*int16)(unsafe.Add(a, uint32(bF)+4)))
	if i7 < st {
		goto jJ
	}
	i8 = i7 >> 5
jK:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	su = i8 - i9
	if su < 16 {
		ed = su
		goto aU
	}
	sv = i9 + 14
	if uint32(i8) <= uint32(sv) {
		ed = 15
		goto aU
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if i7&2 != 0 {
		goto jL
	}
	sw = H6
jM:
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(sv<<1+sw))))
	if H7&64512 == 55296 {
		goto jN
	}
	sx = 15
jO:
	ed = sx
aU:
	sy = 40
	sz = ss + sy
	m.StepsLeft = b - 1
	Fn15628(m, bF, i9, ed, sz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = sz
	H8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H9 = 0
	*(*uint16)(unsafe.Add(a, uint32(H8+ed<<1+sy))) = uint16(H9)
	goto ju
jD:
	sm = H2
	goto jE
jF:
	sn = bE + 6
	goto jG
jH:
	so = bD - 14
	goto jI
jJ:
	i8 = H5
	goto jK
jL:
	sw = bF + 6
	goto jM
jN:
	sx = 14
	goto jO
jv:
	sA = Ia
	goto jw
O:
	*(*int32)(unsafe.Add(a, uint32(d)+696)) = 43754298
	t = d + 272
	KW = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(KW)
	*(*int32)(unsafe.Add(a, uint32(t))) = 11519572
	kz = *(*int32)(unsafe.Add(a, uint32(d+696)))
	if kz == 0 {
		goto jP
	}
	m.StepsLeft = b - 1
	e9 = Fn15534(m, kz)
	a = m.M
	b = m.StepsLeft
	wC = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if e9 <= 1023 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e9
	wD = wC | -32
jR:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = kz
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(wD)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e9 + 1
jS:
	wE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if wE&1 != 0 {
		goto jT
	}
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if wF&1 != 0 {
		goto aV
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wG = base.I32_extend16_s(wE)
	if wG < 0 {
		goto jU
	}
	kA = wG >> 5
jV:
	K0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	kB = base.I32_extend16_s(wF)
	if kB < 0 {
		goto jW
	}
	wH = kB >> 5
jX:
	if kA != wH {
		goto aV
	}
	wI = d + 704
	K1 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if kB&2 != 0 {
		goto jY
	}
	wJ = K1
jZ:
	K2 = *(*int32)(unsafe.Add(a, uint32(wI)+16))
	K3 = int32(*(*uint16)(unsafe.Add(a, uint32(wI)+4)))
	if K3&2 != 0 {
		goto j0
	}
	wK = K2
j1:
	m.StepsLeft = b - 1
	K4 = Fn23700(m, wK, wJ, kA<<1)
	a = m.M
	b = m.StepsLeft
	wL = base.B2i32(base.B2i32(K4 == 0) != 0)
j2:
	m.StepsLeft = b - 1
	K5 = Fn15607(m, t)
	a = m.M
	b = m.StepsLeft
	K6 = m.ExcPending
	if K6 != 0 {
		goto a
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = K7
	if wL == 0 {
		goto aW
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wM = 2048
	wN = 0
	K8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if K8 <= wN {
		goto j3
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto k
P:
	m.StepsLeft = b - 1
	KT = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	KV = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = KV
	goto O
jz:
	r = d + 272
	mN = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mN
	Jl = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(Jl)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(r))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mN
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = mN
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d + 324
	uS = 0
	jY = m.G0
	Q = jY + -64
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Jm = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jZ = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if jZ < uS {
		goto j4
	}
	bS = jZ >> 5
j5:
	if x == bS {
		eW = x
		goto j6
	}
	eA = x << 1
	bT = 0
	eB = uS
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bS) <= uint32(x+eB) {
		eC = bT
		goto Q
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if jZ&2 != 0 {
		goto j8
	}
	uT = Jn
j9:
	Jo = int32(*(*uint16)(unsafe.Add(a, uint32(uT+eA))))
	switch Jo - 91 {
	case 0:
		goto ka
	default:
		eC = bT
	case 2:
		goto kb
	}
Q:
	uV = eB + 1
	if x-bS+uV != 0 {
		eA = eA + 2
		bT = eC
		eB = uV
		goto j7
	}
	eW = bS
j6:
	JX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < JX {
		S = eW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8473889
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	JY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if JY == 0 {
		S = eW
		goto d
	}
	JZ = m.G0
	eX = JZ - 16
	m.G0 = eX
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eY != 0 {
		goto kc
	}
kd:
	m.G0 = eX + 16
	S = eW
d:
	m.G0 = Q - -64
	J8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if J8 <= 0 {
		goto ke
	}
kf:
	m.StepsLeft = b - 1
	KR = Fn16079(m, r)
	a = m.M
	b = m.StepsLeft
	KS = m.ExcPending
	if KS != 0 {
		goto a
	}
	goto k
jA:
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 43754282
	l = d + 272
	Id = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Id)
	*(*int32)(unsafe.Add(a, uint32(l))) = 11519572
	jb = *(*int32)(unsafe.Add(a, uint32(d+700)))
	if jb == 0 {
		goto kg
	}
	m.StepsLeft = b - 1
	ef = Fn15534(m, jb)
	a = m.M
	b = m.StepsLeft
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if ef <= 1023 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ef
	sD = sC | -32
ki:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = jb
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(sD)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ef + 1
kj:
	jc = 1
	J = x + jc
	If = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	sE = If & jc
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if sF&jc != 0 {
		goto kk
	}
	if sE != 0 {
		goto P
	}
	jd = d + 704
	je = 0
	Ig = *(*int32)(unsafe.Add(a, uint32(l)+8))
	jf = base.I32_extend16_s(sF)
	if jf < je {
		goto kl
	}
	X = jf >> 5
km:
	Ih = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if jf&2 != 0 {
		goto kn
	}
	jg = Ih
ko:
	sG = 0
	if sG < X {
		goto kp
	}
	jh = sG
kq:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(jd)+4)))
	if sH&1 != 0 {
		goto kr
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	ji = base.I32_extend16_s(sH)
	if ji < 0 {
		goto ks
	}
	eg = ji >> 5
kt:
	if je < eg {
		goto ku
	}
	jj = eg
kv:
	sI = eg - jj
	if X < sI {
		goto kw
	}
	sJ = sI
kx:
	sK = 0
	if sK <= X {
		goto ky
	}
	bG = sK
kz:
	if jg == 0 {
		goto kA
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(jd)+16))
	sL = X & (X >> 31) << 1
	jk = jg + sL
	if jh < 0 {
		goto kB
	}
	sM = jh
kC:
	if sM != bG {
		goto kD
	}
	sN = 1
	if bG == 0 {
		jl = sN
		goto aX
	}
	if ji&2 != 0 {
		goto kE
	}
	sO = Ij
kF:
	sP = jj<<1 + sO
	if sP == jk {
		jl = sN
		goto aX
	}
	m.StepsLeft = b - 1
	Il = Fn15545(m, sP, jk, bG)
	a = m.M
	b = m.StepsLeft
	jl = base.B2i32(Il == 0)
aX:
	eh = jl
R:
	if eh == 0 {
		goto P
	}
kG:
	Im = *(*int32)(unsafe.Add(a, uint32(d)+712))
	jm = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if jm < 0 {
		goto kH
	}
	jn = jm >> 5
kI:
	if jn != 7 {
		goto kJ
	}
	m.StepsLeft = b - 1
	Is = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Iu
kK:
	y = d + 704
	Iv = m.G0
	n = Iv - 144
	m.G0 = n
	Iw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Iw {
		goto aY
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(y)+8))
	sR = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if sR < 0 {
		goto kL
	}
	sS = sR >> 5
kM:
	if sS == 7 {
		goto kN
	}
	m.StepsLeft = b - 1
	L = Fn16009(m, n+124, e)
	a = m.M
	b = m.StepsLeft
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if Iz <= 0 {
		goto kO
	}
kP:
	m.StepsLeft = b - 1
	Jg = Fn16011(m, L)
	a = m.M
	b = m.StepsLeft
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
aY:
	m.G0 = n + 144
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto k
jx:
	sB = ee + 6
	goto jy
kg:
	Ie = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Ie)
	goto kj
kh:
	sD = sC&31 | ef<<5
	goto ki
kk:
	if sE != 0 {
		goto kG
	}
	goto P
kl:
	X = Ig
	goto km
kn:
	jg = d + 278
	goto ko
kp:
	jh = X
	goto kq
kr:
	eh = 0
	goto R
ks:
	eg = Ii
	goto kt
ku:
	jj = je
	goto kv
kw:
	sJ = X
	goto kx
ky:
	bG = sJ
	goto kz
kA:
	eh = base.B2i32(bG == 0)
	goto R
kB:
	m.StepsLeft = b - 1
	Ik = Fn15534(m, jk+sL)
	a = m.M
	b = m.StepsLeft
	sM = Ik
	goto kC
kD:
	eh = 0
	goto R
kE:
	sO = d + 710
	goto kF
kQ:
	m.StepsLeft = b - 1
	Ji = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Jk
	goto O
kH:
	jn = Im
	goto kI
kJ:
	if uint32(jn) < 8 {
		goto kQ
	}
	In = *(*int32)(unsafe.Add(a, uint32(d)+720))
	if jm&2 != 0 {
		goto kR
	}
	sQ = In + 14
kS:
	Io = int32(*(*uint16)(unsafe.Add(a, uint32(sQ))))
	m.StepsLeft = b - 1
	Ip = Fn15607(m, l)
	a = m.M
	b = m.StepsLeft
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = Ir
	if Io == 32 {
		goto kK
	}
	goto O
kR:
	sQ = d + 724
	goto kS
kL:
	sS = Ix
	goto kM
kN:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sT = 0
	*(*int32)(unsafe.Add(a, uint32(jo)+44)) = sT
	*(*int32)(unsafe.Add(a, uint32(jo)+36)) = sT
	*(*int64)(unsafe.Add(a, uint32(jo)+24)) = 0
	goto aY
kO:
	jp = n + 68
	IA = 0
	*(*uint8)(unsafe.Add(a, uint32(jp)+8)) = uint8(IA)
	*(*int32)(unsafe.Add(a, uint32(jp)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(jp))) = n + 77
	sU = 0
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = sU
	IB = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*uint8)(unsafe.Add(a, uint32(IB))) = uint8(sU)
	ei = 7
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	sV = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if sV < 0 {
		goto kU
	}
	jq = sV >> 5
kV:
	if ei < jq {
		goto kW
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Jb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Jc = *(*int32)(unsafe.Add(a, uint32(L)+16))
	Jd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	Fn16028(m, Ja, Jb, Jc, Jd, e)
	a = m.M
	b = m.StepsLeft
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn15975(m, n+68)
	a = m.M
	b = m.StepsLeft
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	goto kP
kU:
	jq = IC
	goto kV
kW:
	sW = 32
	bH = ei + 1
	if -1 <= ei {
		goto kX
	}
	bI = 0
kY:
	jr = jq - bI
	ID = *(*int32)(unsafe.Add(a, uint32(y)+16))
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if sX&2 != 0 {
		goto kZ
	}
	js = ID
k0:
	IE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	sY = base.I32_extend16_s(sX)
	if sY < 0 {
		goto k1
	}
	ej = sY >> 5
k2:
	if bI < ej {
		goto k3
	}
	sZ = ej
k4:
	s0 = 0
	if s0 <= bI {
		goto k5
	}
	jt = s0
k6:
	s1 = 0
	IF = m.G0
	ju = IF - 16
	m.G0 = ju
	*(*uint16)(unsafe.Add(a, uint32(ju)+14)) = uint16(sW)
	s2 = ej - jt
	if jr < s2 {
		goto k7
	}
	s3 = s2
k8:
	s4 = 0
	if s4 <= jr {
		goto k9
	}
	jv = s4
la:
	if jv <= 0 {
		el = s1
		goto aZ
	}
	ek = js + jt<<1
	s5 = jv << 1
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IG = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if sW == IG {
		goto lc
	}
	s6 = 2
	s7 = s5 - s6
	if s7 != 0 {
		ek = ek + s6
		s5 = s7
		goto lb
	}
	el = s1
aZ:
	m.G0 = ju + 16
	if el != 0 {
		goto ld
	}
	jw = -1
le:
	if jw < 0 {
		goto lf
	}
	jx = jw
lg:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = jy
	II = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*uint8)(unsafe.Add(a, uint32(II))) = uint8(jy)
	al = n + 4
	jz = jx - bH
	IJ = m.G0
	IK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	jA = base.I32_extend16_s(ta)
	if jA < jy {
		goto lh
	}
	em = jA >> 5
li:
	if bH < em {
		goto lj
	}
	tb = em
lk:
	tc = 0
	if tc <= bH {
		goto ll
	}
	en = tc
lm:
	if ta&17 == 0 {
		goto ln
	}
lo:
	*(*int32)(unsafe.Add(a, uint32(al))) = 11519572
	tj = n + 8
	tk = y + en<<1 + 6
lp:
	IL = 1
	*(*uint16)(unsafe.Add(a, uint32(tj))) = uint16(IL)
	tl = 0
	tn = tl
	to = tl
	tp = tk
lq:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = tn
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = to
	*(*int32)(unsafe.Add(a, uint32(IJ-16)+12)) = tp
	m.StepsLeft = b - 1
	IM = Fn15564(m, n+68, al, e)
	a = m.M
	b = m.StepsLeft
	IN = m.ExcPending
	if IN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	IO = Fn15607(m, al)
	a = m.M
	b = m.StepsLeft
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < IQ {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if k == 0 {
		goto lr
	}
	tq = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tr != 0 {
		goto ls
	}
	tz = tq
lt:
	if tz&255 != 0 {
		goto lu
	}
	tA = 0
lv:
	tB = tA
lw:
	jE = tB
a0:
	if jE == 0 {
		am = 4096
		goto p
	}
	if k == 0 {
		goto lx
	}
	tC = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tD != 0 {
		goto ly
	}
	tL = tC
lz:
	if tL&255 != 0 {
		goto lA
	}
	tM = 0
lB:
	tN = tM
lC:
	jH = tN
a1:
	if jH == 0 {
		am = 4097
		goto p
	}
	if k == 0 {
		goto lD
	}
	tO = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tP != 0 {
		goto lE
	}
	tX = tO
lF:
	if tX&255 != 0 {
		goto lG
	}
	tY = 0
lH:
	tZ = tY
lI:
	jK = tZ
a2:
	if jK == 0 {
		am = 4098
		goto p
	}
	if k == 0 {
		goto lJ
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t1 != 0 {
		goto lK
	}
	t9 = t0
lL:
	if t9&255 != 0 {
		goto lM
	}
	ua = 0
lN:
	ub = ua
lO:
	jN = ub
a3:
	if jN == 0 {
		am = 4099
		goto p
	}
	if k == 0 {
		goto lP
	}
	uc = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ud != 0 {
		goto lQ
	}
	ul = uc
lR:
	if ul&255 != 0 {
		goto lS
	}
	um = 0
lT:
	un = um
lU:
	jQ = un
a4:
	if jQ == 0 {
		am = 4100
		goto p
	}
	m.StepsLeft = b - 1
	uo = Fn15889(m, 4106, k)
	a = m.M
	b = m.StepsLeft
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	if uo < 0 {
		goto lV
	}
	uC = uo
lW:
	am = uC
p:
	if am < 0 {
		goto lX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if -1 <= ez {
		goto lY
	}
lZ:
	m.StepsLeft = b - 1
	I4 = Fn16017(m, L, ez+1, e)
	a = m.M
	b = m.StepsLeft
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	if I4 == 0 {
		goto l0
	}
	I6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uR = I6
l1:
	I7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(I7+uR<<2))) = am
	I8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I8 + 1
l0:
	I9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if I9 <= 0 {
		ei = jx
		goto kT
	}
	goto o
kX:
	bI = bH
	goto kY
kZ:
	js = d + 710
	goto k0
k1:
	ej = IE
	goto k2
k3:
	sZ = bI
	goto k4
k5:
	jt = sZ
	goto k6
k7:
	s3 = jr
	goto k8
k9:
	jv = s3
	goto la
lc:
	el = ek
	goto aZ
ld:
	jw = (el - js) >> 1
	goto le
lf:
	IH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	s8 = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if s8 < 0 {
		goto l2
	}
	s9 = s8 >> 5
l3:
	jx = s9
	goto lg
l2:
	s9 = IH
	goto l3
lh:
	em = IK
	goto li
lj:
	tb = bH
	goto lk
ll:
	en = tb
	goto lm
l4:
	if uint32(aB) <= 1023 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aB
	tm = 65512
l6:
	*(*uint16)(unsafe.Add(a, uint32(tf))) = uint16(tm)
	tn = aB
	to = jB
	tp = jB
	goto lq
a5:
	*(*int32)(unsafe.Add(a, uint32(al))) = 11519572
	tf = n + 8
	jB = te + en<<1
	tg = em - en
	if jz < tg {
		goto l7
	}
	th = tg
l8:
	ti = 0
	if ti <= jz {
		goto l9
	}
	aB = ti
ma:
	if 0 <= aB {
		goto l4
	}
	tj = tf
	tk = jB
	goto lp
ln:
	if jA&2 != 0 {
		goto mb
	}
	td = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if td != 0 {
		te = td
		goto a5
	}
	goto lo
mb:
	te = d + 710
	goto a5
l7:
	th = jz
	goto l8
l9:
	aB = th
	goto ma
l5:
	tm = aB<<5 | 8
	goto l6
lr:
	jE = -1
	goto a0
ls:
	jC = k + 1
	jD = 8731711
	bJ = tq
	eo = tr
mc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ&255 == 0 {
		goto md
	}
	if uint32((eo-65)&255) < 26 {
		goto me
	}
	ts = eo
mf:
	tt = 255
	if uint32((bJ-65)&tt) < 26 {
		goto mg
	}
	tu = bJ
mh:
	tv = ts&tt - tu&255
	if tv != 0 {
		tB = tv
		goto lw
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	ty = 1
	if tx != 0 {
		jC = jC + ty
		jD = jD + ty
		bJ = tw
		eo = tx
		goto mc
	}
	tz = tw
	goto lt
md:
	jE = 1
	goto a0
me:
	ts = eo | 32
	goto mf
mg:
	tu = bJ | 32
	goto mh
lu:
	tA = -1
	goto lv
lx:
	jH = -1
	goto a1
ly:
	jF = k + 1
	jG = 8457970
	bK = tC
	ep = tD
mi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK&255 == 0 {
		goto mj
	}
	if uint32((ep-65)&255) < 26 {
		goto mk
	}
	tE = ep
ml:
	tF = 255
	if uint32((bK-65)&tF) < 26 {
		goto mm
	}
	tG = bK
mn:
	tH = tE&tF - tG&255
	if tH != 0 {
		tN = tH
		goto lC
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	tK = 1
	if tJ != 0 {
		jF = jF + tK
		jG = jG + tK
		bK = tI
		ep = tJ
		goto mi
	}
	tL = tI
	goto lz
mj:
	jH = 1
	goto a1
mk:
	tE = ep | 32
	goto ml
mm:
	tG = bK | 32
	goto mn
lA:
	tM = -1
	goto lB
lD:
	jK = -1
	goto a2
lE:
	jI = k + 1
	jJ = 8614079
	bL = tO
	eq = tP
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL&255 == 0 {
		goto mp
	}
	if uint32((eq-65)&255) < 26 {
		goto mq
	}
	tQ = eq
mr:
	tR = 255
	if uint32((bL-65)&tR) < 26 {
		goto ms
	}
	tS = bL
mt:
	tT = tQ&tR - tS&255
	if tT != 0 {
		tZ = tT
		goto lI
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	tW = 1
	if tV != 0 {
		jI = jI + tW
		jJ = jJ + tW
		bL = tU
		eq = tV
		goto mo
	}
	tX = tU
	goto lF
mp:
	jK = 1
	goto a2
mq:
	tQ = eq | 32
	goto mr
ms:
	tS = bL | 32
	goto mt
lG:
	tY = -1
	goto lH
lJ:
	jN = -1
	goto a3
lK:
	jL = k + 1
	jM = 8406901
	bM = t0
	er = t1
mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM&255 == 0 {
		goto mv
	}
	if uint32((er-65)&255) < 26 {
		goto mw
	}
	t2 = er
mx:
	t3 = 255
	if uint32((bM-65)&t3) < 26 {
		goto my
	}
	t4 = bM
mz:
	t5 = t2&t3 - t4&255
	if t5 != 0 {
		ub = t5
		goto lO
	}
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(jL))))
	t8 = 1
	if t7 != 0 {
		jL = jL + t8
		jM = jM + t8
		bM = t6
		er = t7
		goto mu
	}
	t9 = t6
	goto lL
mv:
	jN = 1
	goto a3
mw:
	t2 = er | 32
	goto mx
my:
	t4 = bM | 32
	goto mz
lM:
	ua = -1
	goto lN
lP:
	jQ = -1
	goto a4
lQ:
	jO = k + 1
	jP = 8450388
	bN = uc
	es = ud
mA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN&255 == 0 {
		goto mB
	}
	if uint32((es-65)&255) < 26 {
		goto mC
	}
	ue = es
mD:
	uf = 255
	if uint32((bN-65)&uf) < 26 {
		goto mE
	}
	ug = bN
mF:
	uh = ue&uf - ug&255
	if uh != 0 {
		un = uh
		goto lU
	}
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	uk = 1
	if uj != 0 {
		jO = jO + uk
		jP = jP + uk
		bN = ui
		es = uj
		goto mA
	}
	ul = ui
	goto lR
mB:
	jQ = 1
	goto a4
mC:
	ue = es | 32
	goto mD
mE:
	ug = bN | 32
	goto mF
lS:
	um = -1
	goto lT
lV:
	if k == 0 {
		goto mG
	}
	up = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uq != 0 {
		goto mH
	}
	uy = up
mI:
	if uy&255 != 0 {
		goto mJ
	}
	uz = 0
mK:
	uA = uz
mL:
	jT = uA
a6:
	if jT != 0 {
		goto mM
	}
	uB = 103
mN:
	uC = uB
	goto lW
mG:
	jT = -1
	goto a6
mH:
	jR = k + 1
	jS = 8483189
	bO = up
	et = uq
mO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&255 == 0 {
		goto mP
	}
	if uint32((et-65)&255) < 26 {
		goto mQ
	}
	ur = et
mR:
	us = 255
	if uint32((bO-65)&us) < 26 {
		goto mS
	}
	ut = bO
mT:
	uu = ur&us - ut&255
	if uu != 0 {
		uA = uu
		goto mL
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	ux = 1
	if uw != 0 {
		jR = jR + ux
		jS = jS + ux
		bO = uv
		et = uw
		goto mO
	}
	uy = uv
	goto mI
mP:
	jT = 1
	goto a6
mQ:
	ur = et | 32
	goto mR
mS:
	ut = bO | 32
	goto mT
mJ:
	uz = -1
	goto mK
mM:
	uB = -1
	goto mN
lX:
	IS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < IS {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8724803
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	IT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if IT == 0 {
		goto o
	}
	IU = m.G0
	eu = IU - 16
	m.G0 = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ev != 0 {
		goto mU
	}
mV:
	m.G0 = eu + 16
	goto o
mU:
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP < 16 {
		ex = 0
		goto a7
	}
	ew = bP - 15
	IV = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jU = int32(*(*int16)(unsafe.Add(a, uint32(bQ)+4)))
	if jU < 0 {
		goto mW
	}
	uD = jU >> 5
mX:
	if uint32(uD) <= uint32(ew) {
		ex = ew
		goto a7
	}
	IW = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if jU&2 != 0 {
		goto mY
	}
	uE = IW
mZ:
	IX = int32(*(*uint16)(unsafe.Add(a, uint32(ew<<1+uE))))
	if IX&64512 == 56320 {
		goto m0
	}
	uF = ew
m1:
	ex = uF
a7:
	uG = bP - ex
	uH = 8
	uI = ev + uH
	m.StepsLeft = b - 1
	Fn15628(m, bQ, ex, uG, uI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uK = 0
	*(*uint16)(unsafe.Add(a, uint32(uJ+uG<<1+uH))) = uint16(uK)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	IY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jV = int32(*(*int16)(unsafe.Add(a, uint32(bR)+4)))
	if jV < uK {
		goto m2
	}
	jW = jV >> 5
m3:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	uL = jW - jX
	if uL < 16 {
		ey = uL
		goto a8
	}
	uM = jX + 14
	if uint32(jW) <= uint32(uM) {
		ey = 15
		goto a8
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if jV&2 != 0 {
		goto m4
	}
	uN = IZ
m5:
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(uM<<1+uN))))
	if I0&64512 == 55296 {
		goto m6
	}
	uO = 15
m7:
	ey = uO
a8:
	uP = 40
	uQ = uJ + uP
	m.StepsLeft = b - 1
	Fn15628(m, bR, jX, ey, uQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = uQ
	I1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I2 = 0
	*(*uint16)(unsafe.Add(a, uint32(I1+ey<<1+uP))) = uint16(I2)
	goto mV
mW:
	uD = IV
	goto mX
mY:
	uE = bQ + 6
	goto mZ
m0:
	uF = bP - 14
	goto m1
m2:
	jW = IY
	goto m3
m4:
	uN = bR + 6
	goto m5
m6:
	uO = 14
	goto m7
lY:
	I3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ez < I3 {
		uR = ez
		goto l1
	}
	goto lZ
j4:
	bS = Jm
	goto j5
m8:
	eD = eB + 1
	Jp = m.G0
	Jq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	j0 = base.I32_extend16_s(uW)
	if j0 < 0 {
		goto m9
	}
	eE = j0 >> 5
na:
	if x < eE {
		goto nb
	}
	uX = eE
nc:
	uY = 0
	if uY <= x {
		goto nd
	}
	eF = uY
ne:
	if uW&17 == 0 {
		goto nf
	}
ng:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 11519572
	u5 = jY + -60
	u6 = R + eF<<1 + 6
nh:
	Jr = 1
	*(*uint16)(unsafe.Add(a, uint32(u5))) = uint16(Jr)
	u7 = 0
	u9 = u7
	va = u7
	vb = u6
ni:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = u9
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = va
	*(*int32)(unsafe.Add(a, uint32(Jp-16)+12)) = vb
	m.StepsLeft = b - 1
	Fn16827(m, r, Q, e)
	a = m.M
	b = m.StepsLeft
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	bU = x + eD
	m.StepsLeft = b - 1
	Jt = Fn15607(m, Q)
	a = m.M
	b = m.StepsLeft
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Jv {
		goto nj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vq = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(eL)+4)))
	vr = eM >> 5
	if eM < 0 {
		goto nk
	}
	j6 = vr
nl:
	if j6 <= bU {
		Y = bU
		kd = vr
		ke = vq
		eP = eL
		eQ = eM
		goto a9
	}
	eN = bU
	j7 = eA + 2
	vs = j6
	j8 = eL
	vt = eM
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eN) < uint32(vs) {
		goto nn
	}
	aD = 65535
no:
	j9 = 0
	if aD < j9 {
		ka = j9
		goto ba
	}
	if uint32(aD) <= 255 {
		goto np
	}
	if 27 < uint32(aD-8206) {
		ka = j9
		goto ba
	}
	ka = base.B2i32(uint32(aD-8232) < 4294967272)
ba:
	vv = ka
nq:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if vv == 0 {
		goto nr
	}
	kb = eN + 1
	vx = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	vy = eO >> 5
	if eO < 0 {
		goto ns
	}
	kc = vy
nt:
	if kb < kc {
		eN = kb
		j7 = j7 + 2
		vs = kc
		j8 = an
		vt = eO
		goto nm
	}
	Y = kb
	kd = vy
	ke = vx
	eP = an
	eQ = eO
a9:
	if eQ < 0 {
		goto nu
	}
	vz = kd
nv:
	if uint32(Y) < uint32(vz) {
		goto nw
	}
nx:
	JM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < JM {
		S = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8568691
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	JN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if JN == 0 {
		S = Y
		goto d
	}
	JO = m.G0
	eR = JO - 16
	m.G0 = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eS != 0 {
		goto ny
	}
nz:
	m.G0 = eR + 16
	S = Y
	goto d
kb:
	uU = bT - 1
	if uU == 0 {
		goto m8
	}
	eC = uU
	goto Q
ka:
	eC = bT + 1
	goto Q
j8:
	uT = R + 6
	goto j9
m9:
	eE = Jq
	goto na
nb:
	uX = x
	goto nc
nd:
	eF = uX
	goto ne
nA:
	if uint32(aC) <= 1023 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	u8 = 65512
nC:
	*(*uint16)(unsafe.Add(a, uint32(u1))) = uint16(u8)
	u9 = aC
	va = j1
	vb = j1
	goto ni
bb:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 11519572
	u1 = jY + -60
	j1 = u0 + eF<<1
	u2 = eE - eF
	if eD < u2 {
		goto nD
	}
	u3 = u2
nE:
	u4 = 0
	if u4 <= eD {
		goto nF
	}
	aC = u4
nG:
	if 0 <= aC {
		goto nA
	}
	u5 = u1
	u6 = j1
	goto nh
nf:
	if j0&2 != 0 {
		goto nH
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uZ != 0 {
		u0 = uZ
		goto bb
	}
	goto ng
nH:
	u0 = R + 6
	goto bb
nD:
	u3 = eD
	goto nE
nF:
	aC = u3
	goto nG
nB:
	u8 = aC<<5 | 8
	goto nC
nj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8568747
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Jw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Jw == 0 {
		S = bU
		goto d
	}
	Jx = m.G0
	eG = Jx - 16
	m.G0 = eG
	eH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eH != 0 {
		goto nI
	}
nJ:
	m.G0 = eG + 16
	S = bU
	goto d
nI:
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bV < 16 {
		eJ = 0
		goto bc
	}
	eI = bV - 15
	Jy = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	j2 = int32(*(*int16)(unsafe.Add(a, uint32(bW)+4)))
	if j2 < 0 {
		goto nK
	}
	vc = j2 >> 5
nL:
	if uint32(vc) <= uint32(eI) {
		eJ = eI
		goto bc
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if j2&2 != 0 {
		goto nM
	}
	vd = Jz
nN:
	JA = int32(*(*uint16)(unsafe.Add(a, uint32(eI<<1+vd))))
	if JA&64512 == 56320 {
		goto nO
	}
	ve = eI
nP:
	eJ = ve
bc:
	vf = bV - eJ
	vg = 8
	vh = eH + vg
	m.StepsLeft = b - 1
	Fn15628(m, bW, eJ, vf, vh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vj = 0
	*(*uint16)(unsafe.Add(a, uint32(vi+vf<<1+vg))) = uint16(vj)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JB = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	j3 = int32(*(*int16)(unsafe.Add(a, uint32(bX)+4)))
	if j3 < vj {
		goto nQ
	}
	j4 = j3 >> 5
nR:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vk = j4 - j5
	if vk < 16 {
		eK = vk
		goto bd
	}
	vl = j5 + 14
	if uint32(j4) <= uint32(vl) {
		eK = 15
		goto bd
	}
	JC = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if j3&2 != 0 {
		goto nS
	}
	vm = JC
nT:
	JD = int32(*(*uint16)(unsafe.Add(a, uint32(vl<<1+vm))))
	if JD&64512 == 55296 {
		goto nU
	}
	vn = 15
nV:
	eK = vn
bd:
	vo = 40
	vp = vi + vo
	m.StepsLeft = b - 1
	Fn15628(m, bX, j5, eK, vp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = vp
	JE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	JF = 0
	*(*uint16)(unsafe.Add(a, uint32(JE+eK<<1+vo))) = uint16(JF)
	goto nJ
nK:
	vc = Jy
	goto nL
nM:
	vd = bW + 6
	goto nN
nO:
	ve = bV - 14
	goto nP
nQ:
	j4 = JB
	goto nR
nS:
	vm = bX + 6
	goto nT
nU:
	vn = 14
	goto nV
nk:
	j6 = vq
	goto nl
nn:
	JG = *(*int32)(unsafe.Add(a, uint32(j8)+16))
	if vt&2 != 0 {
		goto nW
	}
	vu = JG
nX:
	JH = int32(*(*uint16)(unsafe.Add(a, uint32(vu+j7))))
	aD = JH
	goto no
nW:
	vu = j8 + 6
	goto nX
np:
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[38]))))
	vv = int32(uint32(JI)>>2) & 1
	goto nq
nr:
	vw = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	JJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Y = eN
	kd = vw >> 5
	ke = JJ
	eP = an
	eQ = vw
	goto a9
ns:
	kc = vx
	goto nt
nY:
	S = Y + 1
	goto d
nu:
	vz = ke
	goto nv
nw:
	JK = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if eQ&2 != 0 {
		goto nZ
	}
	vA = JK
n0:
	JL = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1+vA))))
	if JL == 93 {
		goto nY
	}
	goto nx
nZ:
	vA = eP + 6
	goto n0
ny:
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bY < 16 {
		eU = 0
		goto be
	}
	eT = bY - 15
	JP = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if kf < 0 {
		goto n1
	}
	vB = kf >> 5
n2:
	if uint32(vB) <= uint32(eT) {
		eU = eT
		goto be
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if kf&2 != 0 {
		goto n3
	}
	vC = JQ
n4:
	JR = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<1+vC))))
	if JR&64512 == 56320 {
		goto n5
	}
	vD = eT
n6:
	eU = vD
be:
	vE = bY - eU
	vF = 8
	vG = eS + vF
	m.StepsLeft = b - 1
	Fn15628(m, bZ, eU, vE, vG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vI = 0
	*(*uint16)(unsafe.Add(a, uint32(vH+vE<<1+vF))) = uint16(vI)
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JS = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	kg = int32(*(*int16)(unsafe.Add(a, uint32(b0)+4)))
	if kg < vI {
		goto n7
	}
	kh = kg >> 5
n8:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vJ = kh - ki
	if vJ < 16 {
		eV = vJ
		goto bf
	}
	vK = ki + 14
	if uint32(kh) <= uint32(vK) {
		eV = 15
		goto bf
	}
	JT = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if kg&2 != 0 {
		goto n9
	}
	vL = JT
oa:
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(vK<<1+vL))))
	if JU&64512 == 55296 {
		goto ob
	}
	vM = 15
oc:
	eV = vM
bf:
	vN = 40
	vO = vH + vN
	m.StepsLeft = b - 1
	Fn15628(m, b0, ki, eV, vO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = vO
	JV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	JW = 0
	*(*uint16)(unsafe.Add(a, uint32(JV+eV<<1+vN))) = uint16(JW)
	goto nz
n1:
	vB = JP
	goto n2
n3:
	vC = bZ + 6
	goto n4
n5:
	vD = bY - 14
	goto n6
n7:
	kh = JS
	goto n8
n9:
	vL = b0 + 6
	goto oa
ob:
	vM = 14
	goto oc
kc:
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 < 16 {
		e0 = 0
		goto bg
	}
	eZ = b1 - 15
	J0 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kj = int32(*(*int16)(unsafe.Add(a, uint32(b2)+4)))
	if kj < 0 {
		goto od
	}
	vP = kj >> 5
oe:
	if uint32(vP) <= uint32(eZ) {
		e0 = eZ
		goto bg
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if kj&2 != 0 {
		goto of
	}
	vQ = J1
og:
	J2 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1+vQ))))
	if J2&64512 == 56320 {
		goto oh
	}
	vR = eZ
oi:
	e0 = vR
bg:
	vS = b1 - e0
	vT = 8
	vU = eY + vT
	m.StepsLeft = b - 1
	Fn15628(m, b2, e0, vS, vU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vW = 0
	*(*uint16)(unsafe.Add(a, uint32(vV+vS<<1+vT))) = uint16(vW)
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J3 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	kk = int32(*(*int16)(unsafe.Add(a, uint32(b3)+4)))
	if kk < vW {
		goto oj
	}
	kl = kk >> 5
ok:
	km = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vX = kl - km
	if vX < 16 {
		e1 = vX
		goto bh
	}
	vY = km + 14
	if uint32(kl) <= uint32(vY) {
		e1 = 15
		goto bh
	}
	J4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if kk&2 != 0 {
		goto ol
	}
	vZ = J4
om:
	J5 = int32(*(*uint16)(unsafe.Add(a, uint32(vY<<1+vZ))))
	if J5&64512 == 55296 {
		goto on
	}
	v0 = 15
oo:
	e1 = v0
bh:
	v1 = 40
	v2 = vV + v1
	m.StepsLeft = b - 1
	Fn15628(m, b3, km, e1, v2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = v2
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J7 = 0
	*(*uint16)(unsafe.Add(a, uint32(J6+e1<<1+v1))) = uint16(J7)
	goto kd
od:
	vP = J0
	goto oe
of:
	vQ = b2 + 6
	goto og
oh:
	vR = b1 - 14
	goto oi
oj:
	kl = J3
	goto ok
ol:
	vZ = b3 + 6
	goto om
on:
	v0 = 14
	goto oo
ke:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 43754650
	s = d + 632
	J9 = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(J9)
	*(*int32)(unsafe.Add(a, uint32(s))) = 11519572
	kn = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if kn == 0 {
		goto op
	}
	m.StepsLeft = b - 1
	e2 = Fn15534(m, kn)
	a = m.M
	b = m.StepsLeft
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if e2 <= 1023 {
		goto oq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e2
	v4 = v3 | -32
or:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = kn
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(v4)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e2 + 1
os:
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if v5&1 != 0 {
		goto ot
	}
	v6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if v6&1 != 0 {
		goto bi
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(d)+712))
	v7 = base.I32_extend16_s(v5)
	if v7 < 0 {
		goto ou
	}
	ko = v7 >> 5
ov:
	Kd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kp = base.I32_extend16_s(v6)
	if kp < 0 {
		goto ow
	}
	v8 = kp >> 5
ox:
	if ko != v8 {
		goto bi
	}
	v9 = d + 704
	Ke = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if kp&2 != 0 {
		goto oy
	}
	wa = Ke
oz:
	Kf = *(*int32)(unsafe.Add(a, uint32(v9)+16))
	Kg = int32(*(*uint16)(unsafe.Add(a, uint32(v9)+4)))
	if Kg&2 != 0 {
		goto oA
	}
	wb = Kf
oB:
	m.StepsLeft = b - 1
	Kh = Fn23700(m, wb, wa, ko<<1)
	a = m.M
	b = m.StepsLeft
	wc = base.B2i32(base.B2i32(Kh == 0) != 0)
oC:
	m.StepsLeft = b - 1
	Ki = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	Kj = m.ExcPending
	if Kj != 0 {
		goto a
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Kk
	if wc == 0 {
		goto bj
	}
	wd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Kl = *(*int32)(unsafe.Add(a, uint32(wd)))
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+24))
	m.StepsLeft = b - 1
	m.T0[Km].(func(*base.Module, int32, int32, int32, int32))(m, wd, r, c+24, e)
	a = m.M
	b = m.StepsLeft
	Kn = m.ExcPending
	if Kn != 0 {
		goto a
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Ko {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	goto kf
op:
	Ka = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(Ka)
	goto os
oq:
	v4 = v3&31 | e2<<5
	goto or
oD:
	m.StepsLeft = b - 1
	KP = Fn16079(m, r)
	a = m.M
	b = m.StepsLeft
	KQ = m.ExcPending
	if KQ != 0 {
		goto a
	}
	goto N
bk:
	KG = m.G0
	e4 = KG - 16
	m.G0 = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e5 != 0 {
		goto oE
	}
oF:
	m.G0 = e4 + 16
	goto bl
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 43754668
	kq = d + 704
	z = d + 632
	Ks = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Ks)
	*(*int32)(unsafe.Add(a, uint32(z))) = 11519572
	kr = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if kr == 0 {
		goto oG
	}
	m.StepsLeft = b - 1
	e3 = Fn15534(m, kr)
	a = m.M
	b = m.StepsLeft
	we = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if e3 <= 1023 {
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e3
	wf = we | -32
oI:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = kr
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(wf)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e3 + 1
oJ:
	wg = 0
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(kq)+4)))
	if wh&1 != 0 {
		goto oK
	}
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if wi&1 != 0 {
		ku = wg
		goto bm
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	wj = base.I32_extend16_s(wh)
	if wj < 0 {
		goto oL
	}
	ks = wj >> 5
oM:
	Kw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kt = base.I32_extend16_s(wi)
	if kt < 0 {
		goto oN
	}
	wk = kt >> 5
oO:
	if ks != wk {
		ku = wg
		goto bm
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if kt&2 != 0 {
		goto oP
	}
	wl = Kx
oQ:
	m.StepsLeft = b - 1
	Ky = Fn15619(m, kq, wl, ks)
	a = m.M
	b = m.StepsLeft
	ku = base.B2i32(Ky != 0)
bm:
	wm = ku
oR:
	m.StepsLeft = b - 1
	Kz = Fn15607(m, z)
	a = m.M
	b = m.StepsLeft
	KA = m.ExcPending
	if KA != 0 {
		goto a
	}
	KB = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = KB
	if wm == 0 {
		goto oD
	}
	wn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	KC = *(*int32)(unsafe.Add(a, uint32(wn)))
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+20))
	m.StepsLeft = b - 1
	m.T0[KD].(func(*base.Module, int32, int32, int32, int32))(m, wn, r, c+24, e)
	a = m.M
	b = m.StepsLeft
	KE = m.ExcPending
	if KE != 0 {
		goto a
	}
	KF = *(*int32)(unsafe.Add(a, uint32(e)))
	if KF <= 0 {
		goto bl
	}
	goto bk
bi:
	m.StepsLeft = b - 1
	Kp = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = Kr
	goto bj
ot:
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	wc = Kb & 1
	goto oC
ou:
	ko = Kc
	goto ov
ow:
	v8 = Kd
	goto ox
oy:
	wa = d + 638
	goto oz
oA:
	wb = d + 710
	goto oB
oG:
	Kt = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Kt)
	goto oJ
oH:
	wf = we&31 | e3<<5
	goto oI
oK:
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	wm = Ku & 1
	goto oR
oL:
	ks = Kv
	goto oM
oN:
	wk = Kw
	goto oO
oP:
	wl = d + 638
	goto oQ
oE:
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 < 16 {
		e7 = 0
		goto bn
	}
	e6 = b4 - 15
	KH = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	kv = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	if kv < 0 {
		goto oS
	}
	wo = kv >> 5
oT:
	if uint32(wo) <= uint32(e6) {
		e7 = e6
		goto bn
	}
	KI = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if kv&2 != 0 {
		goto oU
	}
	wp = KI
oV:
	KJ = int32(*(*uint16)(unsafe.Add(a, uint32(e6<<1+wp))))
	if KJ&64512 == 56320 {
		goto oW
	}
	wq = e6
oX:
	e7 = wq
bn:
	wr = b4 - e7
	ws = 8
	wt = e5 + ws
	m.StepsLeft = b - 1
	Fn15628(m, b5, e7, wr, wt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = wt
	wu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	wv = 0
	*(*uint16)(unsafe.Add(a, uint32(wu+wr<<1+ws))) = uint16(wv)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	KK = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	kw = int32(*(*int16)(unsafe.Add(a, uint32(b6)+4)))
	if kw < wv {
		goto oY
	}
	kx = kw >> 5
oZ:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ww = kx - ky
	if ww < 16 {
		e8 = ww
		goto bo
	}
	wx = ky + 14
	if uint32(kx) <= uint32(wx) {
		e8 = 15
		goto bo
	}
	KL = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if kw&2 != 0 {
		goto o0
	}
	wy = KL
o1:
	KM = int32(*(*uint16)(unsafe.Add(a, uint32(wx<<1+wy))))
	if KM&64512 == 55296 {
		goto o2
	}
	wz = 15
o3:
	e8 = wz
bo:
	wA = 40
	wB = wu + wA
	m.StepsLeft = b - 1
	Fn15628(m, b6, ky, e8, wB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = wB
	KN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	KO = 0
	*(*uint16)(unsafe.Add(a, uint32(KN+e8<<1+wA))) = uint16(KO)
	goto oF
oS:
	wo = KH
	goto oT
oU:
	wp = b5 + 6
	goto oV
oW:
	wq = b4 - 14
	goto oX
oY:
	kx = KK
	goto oZ
o0:
	wy = b6 + 6
	goto o1
o2:
	wz = 14
	goto o3
jP:
	KX = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(KX)
	goto jS
jQ:
	wD = wC&31 | e9<<5
	goto jR
aW:
	Le = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+636)) = uint16(Le)
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = 11519572
	aF = d + 704
	kC = 0
	Lf = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wP = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if wP < kC {
		goto o4
	}
	fa = wP >> 5
o5:
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+4)))
	if wQ&1 != 0 {
		goto o6
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kD = base.I32_extend16_s(wQ)
	if kD&2 != 0 {
		goto o7
	}
	kE = Lg
o8:
	Lh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if kD < 0 {
		goto o9
	}
	fb = kD >> 5
pa:
	if kC < fb {
		goto pb
	}
	kF = fb
pc:
	wR = fb - kF
	if fa < wR {
		goto pd
	}
	wS = wR
pe:
	wT = 0
	if wT <= fa {
		goto pf
	}
	wU = wT
pg:
	m.StepsLeft = b - 1
	wV = Fn15537(m, kE+kF<<1, 32, wU)
	a = m.M
	b = m.StepsLeft
	if wV != 0 {
		goto ph
	}
	wW = -1
pi:
	Z = wW
pj:
	if Z < 0 {
		goto z
	}
	kG = d + 632
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+4)))
	if Li&1 != 0 {
		goto pk
	}
pl:
	wX = 0
	Lk = *(*int32)(unsafe.Add(a, uint32(d)+640))
	wY = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	if wY < wX {
		goto pm
	}
	wZ = wY >> 5
pn:
	w0 = Z + 1
	Ll = *(*int32)(unsafe.Add(a, uint32(d)+712))
	w1 = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if w1 < 0 {
		goto po
	}
	fc = w1 >> 5
pp:
	if w0 < fc {
		goto pq
	}
	kH = fc
pr:
	m.StepsLeft = b - 1
	Lm = Fn15643(m, kG, wX, wZ, aF, kH, fc-kH)
	a = m.M
	b = m.StepsLeft
	Ln = m.ExcPending
	if Ln != 0 {
		goto a
	}
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	w3 = 0
	if Z|base.B2i32(w2&1 == w3) == w3 {
		goto ps
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(d)+712))
	fd = base.I32_extend16_s(w2)
	if fd < 0 {
		goto pt
	}
	w4 = fd >> 5
pu:
	if uint32(w4) <= uint32(Z) {
		goto z
	}
	if uint32(Z) <= 1023 {
		goto pv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = Z
	Ls = fd | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(Ls)
z:
	*(*int32)(unsafe.Add(a, uint32(d)+628)) = 43754322
	u = d + 272
	Lt = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(Lt)
	*(*int32)(unsafe.Add(a, uint32(u))) = 11519572
	kI = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if kI == 0 {
		goto pw
	}
	m.StepsLeft = b - 1
	fe = Fn15534(m, kI)
	a = m.M
	b = m.StepsLeft
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if fe <= 1023 {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fe
	w6 = w5 | -32
py:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = kI
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(w6)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fe + 1
pz:
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if w7&1 != 0 {
		goto pA
	}
	w8 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if w8&1 != 0 {
		goto A
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(d)+712))
	w9 = base.I32_extend16_s(w7)
	if w9 < 0 {
		goto pB
	}
	kJ = w9 >> 5
pC:
	Lx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	kK = base.I32_extend16_s(w8)
	if kK < 0 {
		goto pD
	}
	xa = kK >> 5
pE:
	if kJ != xa {
		goto A
	}
	xb = d + 704
	Ly = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if kK&2 != 0 {
		goto pF
	}
	xc = Ly
pG:
	Lz = *(*int32)(unsafe.Add(a, uint32(xb)+16))
	LA = int32(*(*uint16)(unsafe.Add(a, uint32(xb)+4)))
	if LA&2 != 0 {
		goto pH
	}
	xd = Lz
pI:
	m.StepsLeft = b - 1
	LB = Fn23700(m, xd, xc, kJ<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(LB == 0) == 0 {
		goto A
	}
pJ:
	LC = *(*int32)(unsafe.Add(a, uint32(d)+640))
	xe = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	m.StepsLeft = b - 1
	LD = Fn15607(m, u)
	a = m.M
	b = m.StepsLeft
	LE = m.ExcPending
	if LE != 0 {
		goto a
	}
	LF = *(*int32)(unsafe.Add(a, uint32(d)+628))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = LF
	if xe < 0 {
		goto pK
	}
	xf = xe >> 5
pL:
	if xf != 1 {
		goto bp
	}
	LG = *(*int32)(unsafe.Add(a, uint32(d)+640))
	kL = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	if kL < 0 {
		goto pM
	}
	xg = kL >> 5
pN:
	if xg == 0 {
		goto c
	}
	LH = *(*int32)(unsafe.Add(a, uint32(d)+648))
	if kL&2 != 0 {
		goto pO
	}
	xh = LH
pP:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(xh))))
	if kM != 73 {
		goto pQ
	}
	kN = 15
pR:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	LI = *(*int32)(unsafe.Add(a, uint32(e)))
	if LI <= 0 {
		goto pS
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
e:
	m.StepsLeft = b - 1
	QM = Fn15607(m, d+632)
	a = m.M
	b = m.StepsLeft
	QN = m.ExcPending
	if QN != 0 {
		goto a
	}
	goto k
aV:
	m.StepsLeft = b - 1
	Lb = Fn15607(m, t)
	a = m.M
	b = m.StepsLeft
	Lc = m.ExcPending
	if Lc != 0 {
		goto a
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = Ld
	goto aW
jT:
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	wL = KY & 1
	goto j2
jU:
	kA = KZ
	goto jV
jW:
	wH = K0
	goto jX
jY:
	wJ = d + 278
	goto jZ
j0:
	wK = d + 710
	goto j1
j3:
	switch int32(18) {
	case 0:
		goto pT
	default:
	case 17:
		goto pU
	case 18:
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto y
pT:
	wO = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = (wN^wO)&wM ^ wO
	goto y
pU:
	La = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = La & -2049
	goto y
pV:
	K9 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = K9 | wM
	goto y
o4:
	fa = Lf
	goto o5
o6:
	Z = -1
	goto pj
o7:
	kE = d + 710
	goto o8
o9:
	fb = Lh
	goto pa
pb:
	kF = kC
	goto pc
pd:
	wS = fa
	goto pe
pf:
	wU = wS
	goto pg
ph:
	wW = (wV - kE) >> 1
	goto pi
pk:
	Lj = 2
	*(*uint16)(unsafe.Add(a, uint32(kG)+4)) = uint16(Lj)
	goto pl
pm:
	wZ = Lk
	goto pn
po:
	fc = Ll
	goto pp
pq:
	kH = w0
	goto pr
ps:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if Lo&1 != 0 {
		goto pW
	}
pX:
	goto z
pW:
	Lp = 2
	*(*uint16)(unsafe.Add(a, uint32(aF)+4)) = uint16(Lp)
	goto pX
pt:
	w4 = Lq
	goto pu
pv:
	Lr = fd&31 | Z<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(Lr)
	goto z
pw:
	Lu = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(Lu)
	goto pz
px:
	w6 = w5&31 | fe<<5
	goto py
c:
	m.StepsLeft = b - 1
	QO = Fn15607(m, d+632)
	a = m.M
	b = m.StepsLeft
	QP = m.ExcPending
	if QP != 0 {
		goto a
	}
	goto N
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+624)) = 43754340
	v = d + 272
	LN = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(LN)
	*(*int32)(unsafe.Add(a, uint32(v))) = 11519572
	kP = *(*int32)(unsafe.Add(a, uint32(d+624)))
	if kP == 0 {
		goto pY
	}
	m.StepsLeft = b - 1
	ff = Fn15534(m, kP)
	a = m.M
	b = m.StepsLeft
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if ff <= 1023 {
		goto pZ
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ff
	xl = xk | -32
p0:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = kP
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(xl)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ff + 1
p1:
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if xm&1 != 0 {
		goto p2
	}
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if xn&1 != 0 {
		goto bq
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(d)+712))
	xo = base.I32_extend16_s(xm)
	if xo < 0 {
		goto p3
	}
	kQ = xo >> 5
p4:
	LR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	kR = base.I32_extend16_s(xn)
	if kR < 0 {
		goto p5
	}
	xp = kR >> 5
p6:
	if kQ != xp {
		goto bq
	}
	xq = d + 704
	LS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if kR&2 != 0 {
		goto p7
	}
	xr = LS
p8:
	LT = *(*int32)(unsafe.Add(a, uint32(xq)+16))
	LU = int32(*(*uint16)(unsafe.Add(a, uint32(xq)+4)))
	if LU&2 != 0 {
		goto p9
	}
	xs = LT
qa:
	m.StepsLeft = b - 1
	LV = Fn23700(m, xs, xr, kQ<<1)
	a = m.M
	b = m.StepsLeft
	xt = base.B2i32(base.B2i32(LV == 0) != 0)
qb:
	m.StepsLeft = b - 1
	LW = Fn15607(m, v)
	a = m.M
	b = m.StepsLeft
	LX = m.ExcPending
	if LX != 0 {
		goto a
	}
	LY = *(*int32)(unsafe.Add(a, uint32(d)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = LY
	if xt == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+620)) = 43754360
	kS = d + 632
	A = d + 272
	LZ = 8
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(LZ)
	*(*int32)(unsafe.Add(a, uint32(A))) = 11519572
	kT = *(*int32)(unsafe.Add(a, uint32(d+620)))
	if kT == 0 {
		goto qc
	}
	m.StepsLeft = b - 1
	fg = Fn15534(m, kT)
	a = m.M
	b = m.StepsLeft
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if fg <= 1023 {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fg
	xv = xu | -32
qe:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = kT
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(xv)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fg + 1
qf:
	xw = 0
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(kS)+4)))
	if xx&1 != 0 {
		goto qg
	}
	xy = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if xy&1 != 0 {
		kW = xw
		goto bs
	}
	L4 = *(*int32)(unsafe.Add(a, uint32(kS)+8))
	xz = base.I32_extend16_s(xx)
	if xz < 0 {
		goto qh
	}
	kU = xz >> 5
qi:
	L6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kV = base.I32_extend16_s(xy)
	if kV < 0 {
		goto qj
	}
	xA = kV >> 5
qk:
	if kU != xA {
		kW = xw
		goto bs
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if kV&2 != 0 {
		goto ql
	}
	xB = L8
qm:
	m.StepsLeft = b - 1
	Ma = Fn15619(m, kS, xB, kU)
	a = m.M
	b = m.StepsLeft
	kW = base.B2i32(Ma != 0)
bs:
	xC = kW
qn:
	m.StepsLeft = b - 1
	Mb = Fn15607(m, A)
	a = m.M
	b = m.StepsLeft
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	Md = *(*int32)(unsafe.Add(a, uint32(d)+620))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Md
	if xC != 0 {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = 43754388
	kX = d + 632
	B = d + 272
	Me = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Me)
	*(*int32)(unsafe.Add(a, uint32(B))) = 11519572
	kY = *(*int32)(unsafe.Add(a, uint32(d+616)))
	if kY == 0 {
		goto qp
	}
	m.StepsLeft = b - 1
	fh = Fn15534(m, kY)
	a = m.M
	b = m.StepsLeft
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if fh <= 1023 {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fh
	xE = xD | -32
qr:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = kY
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(xE)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fh + 1
qs:
	xF = 0
	xG = int32(*(*uint16)(unsafe.Add(a, uint32(kX)+4)))
	if xG&1 != 0 {
		goto qt
	}
	xH = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if xH&1 != 0 {
		k1 = xF
		goto bt
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(kX)+8))
	xI = base.I32_extend16_s(xG)
	if xI < 0 {
		goto qu
	}
	kZ = xI >> 5
qv:
	Mi = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k0 = base.I32_extend16_s(xH)
	if k0 < 0 {
		goto qw
	}
	xJ = k0 >> 5
qx:
	if kZ != xJ {
		k1 = xF
		goto bt
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if k0&2 != 0 {
		goto qy
	}
	xK = Mj
qz:
	m.StepsLeft = b - 1
	Mk = Fn15619(m, kX, xK, kZ)
	a = m.M
	b = m.StepsLeft
	k1 = base.B2i32(Mk != 0)
bt:
	xL = k1
qA:
	m.StepsLeft = b - 1
	Ml = Fn15607(m, B)
	a = m.M
	b = m.StepsLeft
	Mm = m.ExcPending
	if Mm != 0 {
		goto a
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(d)+616))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Mn
	if xL == 0 {
		goto c
	}
	xM = 20
qB:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Mo = *(*int32)(unsafe.Add(a, uint32(e)))
	if Mo <= 0 {
		goto qC
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
A:
	m.StepsLeft = b - 1
	LK = Fn15607(m, u)
	a = m.M
	b = m.StepsLeft
	LL = m.ExcPending
	if LL != 0 {
		goto a
	}
	LM = *(*int32)(unsafe.Add(a, uint32(d)+628))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = LM
	goto bp
pA:
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if Lv&1 != 0 {
		goto pJ
	}
	goto A
pB:
	kJ = Lw
	goto pC
pD:
	xa = Lx
	goto pE
pF:
	xc = d + 278
	goto pG
pH:
	xd = d + 710
	goto pI
pK:
	xf = LC
	goto pL
pM:
	xg = LG
	goto pN
pO:
	xh = d + 638
	goto pP
pQ:
	if uint32((kM-53)&65535) < 65532 {
		goto c
	}
	xi = kM - 49
	if xi == -1 {
		goto c
	}
	kN = xi
	goto pR
pS:
	LJ = *(*int32)(unsafe.Add(a, uint32(kO)+16))
	xj = LJ & -61441
	switch kN + 1 {
	case 0:
		goto qD
	case 1, 2, 3, 4, 16:
		goto qE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto S
qD:
	*(*int32)(unsafe.Add(a, uint32(kO)+16)) = xj | 0
	goto S
qE:
	*(*int32)(unsafe.Add(a, uint32(kO)+16)) = xj | kN<<12
	goto S
pY:
	LO = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(LO)
	goto p1
pZ:
	xl = xk&31 | ff<<5
	goto p0
br:
	*(*int32)(unsafe.Add(a, uint32(d)+612)) = 43754404
	k3 = d + 704
	f = d + 272
	Mt = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Mt)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	k4 = *(*int32)(unsafe.Add(a, uint32(d+612)))
	if k4 == 0 {
		goto qF
	}
	m.StepsLeft = b - 1
	fj = Fn15534(m, k4)
	a = m.M
	b = m.StepsLeft
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fj <= 1023 {
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fj
	xO = xN | -32
qH:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k4
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(xO)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fj + 1
qI:
	xP = 0
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(k3)+4)))
	if xQ&1 != 0 {
		goto qJ
	}
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if xR&1 != 0 {
		k7 = xP
		goto bu
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(k3)+8))
	xS = base.I32_extend16_s(xQ)
	if xS < 0 {
		goto qK
	}
	k5 = xS >> 5
qL:
	Mx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k6 = base.I32_extend16_s(xR)
	if k6 < 0 {
		goto qM
	}
	xT = k6 >> 5
qN:
	if k5 != xT {
		k7 = xP
		goto bu
	}
	My = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k6&2 != 0 {
		goto qO
	}
	xU = My
qP:
	m.StepsLeft = b - 1
	Mz = Fn15619(m, k3, xU, k5)
	a = m.M
	b = m.StepsLeft
	k7 = base.B2i32(Mz != 0)
bu:
	xV = k7
qQ:
	m.StepsLeft = b - 1
	MA = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	MB = m.ExcPending
	if MB != 0 {
		goto a
	}
	MC = *(*int32)(unsafe.Add(a, uint32(d)+612))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = MC
	if xV != 0 {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = 43754484
	lq = d + 704
	g = d + 272
	No = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(No)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	lr = *(*int32)(unsafe.Add(a, uint32(d+592)))
	if lr == 0 {
		goto qS
	}
	m.StepsLeft = b - 1
	fr = Fn15534(m, lr)
	a = m.M
	b = m.StepsLeft
	yC = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fr <= 1023 {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fr
	yD = yC | -32
qU:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lr
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yD)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fr + 1
qV:
	yE = 0
	yF = int32(*(*uint16)(unsafe.Add(a, uint32(lq)+4)))
	if yF&1 != 0 {
		goto qW
	}
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yG&1 != 0 {
		lu = yE
		goto bv
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	yH = base.I32_extend16_s(yF)
	if yH < 0 {
		goto qX
	}
	ls = yH >> 5
qY:
	Ns = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lt = base.I32_extend16_s(yG)
	if lt < 0 {
		goto qZ
	}
	yI = lt >> 5
q0:
	if ls != yI {
		lu = yE
		goto bv
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lt&2 != 0 {
		goto q1
	}
	yJ = Nt
q2:
	m.StepsLeft = b - 1
	Nu = Fn15619(m, lq, yJ, ls)
	a = m.M
	b = m.StepsLeft
	lu = base.B2i32(Nu != 0)
bv:
	yK = lu
q3:
	m.StepsLeft = b - 1
	Nv = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	Nw = m.ExcPending
	if Nw != 0 {
		goto a
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(d)+592))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Nx
	if yK != 0 {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+576)) = 43754536
	lJ = d + 704
	D = d + 272
	N3 = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(N3)
	*(*int32)(unsafe.Add(a, uint32(D))) = 11519572
	lK = *(*int32)(unsafe.Add(a, uint32(d+576)))
	if lK == 0 {
		goto q5
	}
	m.StepsLeft = b - 1
	fv = Fn15534(m, lK)
	a = m.M
	b = m.StepsLeft
	zd = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if fv <= 1023 {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fv
	ze = zd | -32
q7:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = lK
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(ze)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = fv + 1
q8:
	zf = 0
	zg = int32(*(*uint16)(unsafe.Add(a, uint32(lJ)+4)))
	if zg&1 != 0 {
		goto q9
	}
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if zh&1 != 0 {
		lN = zf
		goto bw
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	zi = base.I32_extend16_s(zg)
	if zi < 0 {
		goto ra
	}
	lL = zi >> 5
rb:
	N7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	lM = base.I32_extend16_s(zh)
	if lM < 0 {
		goto rc
	}
	zj = lM >> 5
rd:
	if lL != zj {
		lN = zf
		goto bw
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if lM&2 != 0 {
		goto re
	}
	zk = N8
rf:
	m.StepsLeft = b - 1
	N9 = Fn15619(m, lJ, zk, lL)
	a = m.M
	b = m.StepsLeft
	lN = base.B2i32(N9 != 0)
bw:
	zl = lN
rg:
	m.StepsLeft = b - 1
	Oa = Fn15607(m, D)
	a = m.M
	b = m.StepsLeft
	Ob = m.ExcPending
	if Ob != 0 {
		goto a
	}
	Oc = *(*int32)(unsafe.Add(a, uint32(d)+576))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Oc
	if zl != 0 {
		goto rh
	}
	*(*int32)(unsafe.Add(a, uint32(d)+572)) = 43754556
	lO = d + 704
	E = d + 272
	Oh = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(Oh)
	*(*int32)(unsafe.Add(a, uint32(E))) = 11519572
	lP = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if lP == 0 {
		goto ri
	}
	m.StepsLeft = b - 1
	fw = Fn15534(m, lP)
	a = m.M
	b = m.StepsLeft
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if fw <= 1023 {
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fw
	zr = zq | -32
rk:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = lP
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(zr)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fw + 1
rl:
	zs = 0
	zt = int32(*(*uint16)(unsafe.Add(a, uint32(lO)+4)))
	if zt&1 != 0 {
		goto rm
	}
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if zu&1 != 0 {
		lS = zs
		goto bx
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(lO)+8))
	zv = base.I32_extend16_s(zt)
	if zv < 0 {
		goto rn
	}
	lQ = zv >> 5
ro:
	Ol = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lR = base.I32_extend16_s(zu)
	if lR < 0 {
		goto rp
	}
	zw = lR >> 5
rq:
	if lQ != zw {
		lS = zs
		goto bx
	}
	Om = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if lR&2 != 0 {
		goto rr
	}
	zx = Om
rs:
	m.StepsLeft = b - 1
	On = Fn15619(m, lO, zx, lQ)
	a = m.M
	b = m.StepsLeft
	lS = base.B2i32(On != 0)
bx:
	zy = lS
rt:
	m.StepsLeft = b - 1
	Oo = Fn15607(m, E)
	a = m.M
	b = m.StepsLeft
	Op = m.ExcPending
	if Op != 0 {
		goto a
	}
	Oq = *(*int32)(unsafe.Add(a, uint32(d)+572))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Oq
	if zy != 0 {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = 43754584
	lT = d + 704
	F = d + 272
	Ov = 8
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(Ov)
	*(*int32)(unsafe.Add(a, uint32(F))) = 11519572
	lU = *(*int32)(unsafe.Add(a, uint32(d+568)))
	if lU == 0 {
		goto rv
	}
	m.StepsLeft = b - 1
	fx = Fn15534(m, lU)
	a = m.M
	b = m.StepsLeft
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if fx <= 1023 {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fx
	zE = zD | -32
rx:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = lU
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(zE)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = fx + 1
ry:
	zF = 0
	zG = int32(*(*uint16)(unsafe.Add(a, uint32(lT)+4)))
	if zG&1 != 0 {
		goto rz
	}
	zH = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if zH&1 != 0 {
		lX = zF
		goto by
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	zI = base.I32_extend16_s(zG)
	if zI < 0 {
		goto rA
	}
	lV = zI >> 5
rB:
	Oz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	lW = base.I32_extend16_s(zH)
	if lW < 0 {
		goto rC
	}
	zJ = lW >> 5
rD:
	if lV != zJ {
		lX = zF
		goto by
	}
	OA = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if lW&2 != 0 {
		goto rE
	}
	zK = OA
rF:
	m.StepsLeft = b - 1
	OB = Fn15619(m, lT, zK, lV)
	a = m.M
	b = m.StepsLeft
	lX = base.B2i32(OB != 0)
by:
	zL = lX
rG:
	m.StepsLeft = b - 1
	OC = Fn15607(m, F)
	a = m.M
	b = m.StepsLeft
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	OE = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = OE
	if zL != 0 {
		goto rH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = 43754616
	lY = d + 704
	G = d + 272
	OJ = 8
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(OJ)
	*(*int32)(unsafe.Add(a, uint32(G))) = 11519572
	lZ = *(*int32)(unsafe.Add(a, uint32(d+564)))
	if lZ == 0 {
		goto rI
	}
	m.StepsLeft = b - 1
	fy = Fn15534(m, lZ)
	a = m.M
	b = m.StepsLeft
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if fy <= 1023 {
		goto rJ
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = fy
	zR = zQ | -32
rK:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = lZ
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(zR)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fy + 1
rL:
	zS = 0
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(lY)+4)))
	if zT&1 != 0 {
		goto rM
	}
	zU = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if zU&1 != 0 {
		l5 = zS
		goto bz
	}
	OM = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	zV = base.I32_extend16_s(zT)
	if zV < 0 {
		goto rN
	}
	l3 = zV >> 5
rO:
	ON = *(*int32)(unsafe.Add(a, uint32(G)+8))
	l4 = base.I32_extend16_s(zU)
	if l4 < 0 {
		goto rP
	}
	zW = l4 >> 5
rQ:
	if l3 != zW {
		l5 = zS
		goto bz
	}
	OO = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if l4&2 != 0 {
		goto rR
	}
	zX = OO
rS:
	m.StepsLeft = b - 1
	OP = Fn15619(m, lY, zX, l3)
	a = m.M
	b = m.StepsLeft
	l5 = base.B2i32(OP != 0)
bz:
	zY = l5
rT:
	m.StepsLeft = b - 1
	OQ = Fn15607(m, G)
	a = m.M
	b = m.StepsLeft
	OR = m.ExcPending
	if OR != 0 {
		goto a
	}
	OS = *(*int32)(unsafe.Add(a, uint32(d)+564))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = OS
	if zY != 0 {
		goto rU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+560)) = 43754636
	ma = d + 704
	H = d + 272
	O6 = 8
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(O6)
	*(*int32)(unsafe.Add(a, uint32(H))) = 11519572
	mb = *(*int32)(unsafe.Add(a, uint32(d+560)))
	if mb == 0 {
		goto rV
	}
	m.StepsLeft = b - 1
	fE = Fn15534(m, mb)
	a = m.M
	b = m.StepsLeft
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if fE <= 1023 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fE
	Af = Ae | -32
rX:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = mb
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(Af)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = fE + 1
rY:
	Ag = 0
	Ah = int32(*(*uint16)(unsafe.Add(a, uint32(ma)+4)))
	if Ah&1 != 0 {
		goto rZ
	}
	Ai = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if Ai&1 != 0 {
		me = Ag
		goto bA
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	Aj = base.I32_extend16_s(Ah)
	if Aj < 0 {
		goto r0
	}
	mc = Aj >> 5
r1:
	Pa = *(*int32)(unsafe.Add(a, uint32(H)+8))
	md = base.I32_extend16_s(Ai)
	if md < 0 {
		goto r2
	}
	Ak = md >> 5
r3:
	if mc != Ak {
		me = Ag
		goto bA
	}
	Pb = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if md&2 != 0 {
		goto r4
	}
	Al = Pb
r5:
	m.StepsLeft = b - 1
	Pc = Fn15619(m, ma, Al, mc)
	a = m.M
	b = m.StepsLeft
	me = base.B2i32(Pc != 0)
bA:
	Am = me
r6:
	m.StepsLeft = b - 1
	Pd = Fn15607(m, H)
	a = m.M
	b = m.StepsLeft
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	Pf = *(*int32)(unsafe.Add(a, uint32(d)+560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Pf
	if Am == 0 {
		goto c
	}
	fF = d + 504
	Pg = 0
	*(*uint8)(unsafe.Add(a, uint32(fF)+8)) = uint8(Pg)
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(fF))) = d + 513
	An = 0
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = An
	Ph = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*uint8)(unsafe.Add(a, uint32(Ph))) = uint8(An)
	m.StepsLeft = b - 1
	Pi = Fn15564(m, fF, d+632, e)
	a = m.M
	b = m.StepsLeft
	Pj = m.ExcPending
	if Pj != 0 {
		goto a
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(e)))
	if Pk != 7 {
		goto r7
	}
r8:
	m.StepsLeft = b - 1
	Fn15975(m, d+504)
	a = m.M
	b = m.StepsLeft
	QL = m.ExcPending
	if QL != 0 {
		goto a
	}
	goto e
bq:
	m.StepsLeft = b - 1
	Mq = Fn15607(m, v)
	a = m.M
	b = m.StepsLeft
	Mr = m.ExcPending
	if Mr != 0 {
		goto a
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(d)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = Ms
	goto br
p2:
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	xt = LP & 1
	goto qb
p3:
	kQ = LQ
	goto p4
p5:
	xp = LR
	goto p6
p7:
	xr = d + 278
	goto p8
p9:
	xs = d + 710
	goto qa
qc:
	L0 = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(L0)
	goto qf
qd:
	xv = xu&31 | fg<<5
	goto qe
qg:
	L2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	xC = L2 & 1
	goto qn
qh:
	kU = L4
	goto qi
qj:
	xA = L6
	goto qk
ql:
	xB = d + 278
	goto qm
qo:
	xM = 21
	goto qB
qp:
	Mf = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Mf)
	goto qs
qq:
	xE = xD&31 | fh<<5
	goto qr
qt:
	Mg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	xL = Mg & 1
	goto qA
qu:
	kZ = Mh
	goto qv
qw:
	xJ = Mi
	goto qx
qy:
	xK = d + 278
	goto qz
qC:
	Mp = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	k2 = Mp & -13
	switch xM + 1 {
	case 0:
		goto r9
	default:
	case 21:
		goto sa
	case 22:
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto B
r9:
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = k2 | 0
	goto B
sa:
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = k2 | 4
	goto B
sb:
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = k2
	goto B
qF:
	Mu = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Mu)
	goto qI
qG:
	xO = xN&31 | fj<<5
	goto qH
qJ:
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	xV = Mv & 1
	goto qQ
qK:
	k5 = Mw
	goto qL
qM:
	xT = Mx
	goto qN
qO:
	xU = d + 278
	goto qP
qR:
	*(*int32)(unsafe.Add(a, uint32(d)+608)) = 43754428
	T = d + 632
	MD = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MD)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	k8 = *(*int32)(unsafe.Add(a, uint32(d+608)))
	if k8 == 0 {
		goto sc
	}
	m.StepsLeft = b - 1
	fk = Fn15534(m, k8)
	a = m.M
	b = m.StepsLeft
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fk <= 1023 {
		goto sd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fk
	xX = xW | -32
se:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(xX)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fk + 1
sf:
	xY = 0
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if xZ&1 != 0 {
		goto sg
	}
	x0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if x0&1 != 0 {
		lb = xY
		goto bB
	}
	MG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	x1 = base.I32_extend16_s(xZ)
	if x1 < 0 {
		goto sh
	}
	k9 = x1 >> 5
si:
	MH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	la = base.I32_extend16_s(x0)
	if la < 0 {
		goto sj
	}
	x2 = la >> 5
sk:
	if k9 != x2 {
		lb = xY
		goto bB
	}
	MI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if la&2 != 0 {
		goto sl
	}
	x3 = MI
sm:
	m.StepsLeft = b - 1
	MJ = Fn15619(m, T, x3, k9)
	a = m.M
	b = m.StepsLeft
	lb = base.B2i32(MJ != 0)
bB:
	x4 = lb
sn:
	m.StepsLeft = b - 1
	MK = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	ML = m.ExcPending
	if ML != 0 {
		goto a
	}
	MM = *(*int32)(unsafe.Add(a, uint32(d)+608))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = MM
	if x4 != 0 {
		ao = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+604)) = 43754440
	MN = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MN)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	lc = *(*int32)(unsafe.Add(a, uint32(d+604)))
	if lc == 0 {
		goto so
	}
	m.StepsLeft = b - 1
	fl = Fn15534(m, lc)
	a = m.M
	b = m.StepsLeft
	x5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fl <= 1023 {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fl
	x6 = x5 | -32
sq:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = lc
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(x6)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fl + 1
sr:
	x7 = 0
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if x8&1 != 0 {
		goto ss
	}
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if x9&1 != 0 {
		lf = x7
		goto bC
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ya = base.I32_extend16_s(x8)
	if ya < 0 {
		goto st
	}
	ld = ya >> 5
su:
	MR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	le = base.I32_extend16_s(x9)
	if le < 0 {
		goto sv
	}
	yb = le >> 5
sw:
	if ld != yb {
		lf = x7
		goto bC
	}
	MS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if le&2 != 0 {
		goto sx
	}
	yc = MS
sy:
	m.StepsLeft = b - 1
	MT = Fn15619(m, T, yc, ld)
	a = m.M
	b = m.StepsLeft
	lf = base.B2i32(MT != 0)
bC:
	yd = lf
sz:
	m.StepsLeft = b - 1
	MU = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	MV = m.ExcPending
	if MV != 0 {
		goto a
	}
	MW = *(*int32)(unsafe.Add(a, uint32(d)+604))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = MW
	if yd != 0 {
		ao = 1
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+600)) = 43754452
	MX = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MX)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	lg = *(*int32)(unsafe.Add(a, uint32(d+600)))
	if lg == 0 {
		goto sA
	}
	m.StepsLeft = b - 1
	fm = Fn15534(m, lg)
	a = m.M
	b = m.StepsLeft
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fm <= 1023 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fm
	yf = ye | -32
sC:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = lg
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(yf)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fm + 1
sD:
	yg = 0
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if yh&1 != 0 {
		goto sE
	}
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if yi&1 != 0 {
		lj = yg
		goto bD
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	yj = base.I32_extend16_s(yh)
	if yj < 0 {
		goto sF
	}
	lh = yj >> 5
sG:
	M1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	li = base.I32_extend16_s(yi)
	if li < 0 {
		goto sH
	}
	yk = li >> 5
sI:
	if lh != yk {
		lj = yg
		goto bD
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if li&2 != 0 {
		goto sJ
	}
	yl = M2
sK:
	m.StepsLeft = b - 1
	M3 = Fn15619(m, T, yl, lh)
	a = m.M
	b = m.StepsLeft
	lj = base.B2i32(M3 != 0)
bD:
	ym = lj
sL:
	m.StepsLeft = b - 1
	M4 = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(d)+600))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = M6
	if ym != 0 {
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 43754466
	lk = d + 632
	C = d + 272
	M7 = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(M7)
	*(*int32)(unsafe.Add(a, uint32(C))) = 11519572
	ll = *(*int32)(unsafe.Add(a, uint32(d+596)))
	if ll == 0 {
		goto sN
	}
	m.StepsLeft = b - 1
	fn = Fn15534(m, ll)
	a = m.M
	b = m.StepsLeft
	yn = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if fn <= 1023 {
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fn
	yo = yn | -32
sP:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ll
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(yo)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fn + 1
sQ:
	yp = 0
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(lk)+4)))
	if yq&1 != 0 {
		goto sR
	}
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if yr&1 != 0 {
		lo = yp
		goto bE
	}
	Na = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	ys = base.I32_extend16_s(yq)
	if ys < 0 {
		goto sS
	}
	lm = ys >> 5
sT:
	Nb = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ln = base.I32_extend16_s(yr)
	if ln < 0 {
		goto sU
	}
	yt = ln >> 5
sV:
	if lm != yt {
		lo = yp
		goto bE
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if ln&2 != 0 {
		goto sW
	}
	yu = Nc
sX:
	m.StepsLeft = b - 1
	Nd = Fn15619(m, lk, yu, lm)
	a = m.M
	b = m.StepsLeft
	lo = base.B2i32(Nd != 0)
bE:
	yv = lo
sY:
	m.StepsLeft = b - 1
	Ne = Fn15607(m, C)
	a = m.M
	b = m.StepsLeft
	Nf = m.ExcPending
	if Nf != 0 {
		goto a
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(d)+596))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Ng
	if yv == 0 {
		goto c
	}
	ao = 3
T:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Nh = *(*int32)(unsafe.Add(a, uint32(e)))
	if Nh <= 0 {
		goto sZ
	}
U:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = ao | 4096
	fp = 0
	if b7 < fp {
		fq = fp
		goto V
	}
	yx = *(*int32)(unsafe.Add(a, uint32(fo)+60))
	if b7 < yx {
		goto s0
	}
	if b7&2147483640 != 4096 {
		fq = fp
		goto V
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(fo)+64))
	yy = 1
	yz = Nk + yx<<(uint(yy)%32) + b7<<(uint(yy)%32) + -8192
s1:
	yA = int32(*(*uint16)(unsafe.Add(a, uint32(yz))))
	if yA == 0 {
		fq = fp
		goto V
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(fo)+68))
	yB = 1
	Nm = int32(*(*uint16)(unsafe.Add(a, uint32(Nl+yA<<(uint(yB)%32))+2)))
	fq = Nm<<16 - yB
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	Nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(Nn)+20)) = fq
	goto e
sc:
	ME = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ME)
	goto sf
sd:
	xX = xW&31 | fk<<5
	goto se
sg:
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	x4 = MF & 1
	goto sn
sh:
	k9 = MG
	goto si
sj:
	x2 = MH
	goto sk
sl:
	x3 = d + 278
	goto sm
so:
	MO = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MO)
	goto sr
sp:
	x6 = x5&31 | fl<<5
	goto sq
ss:
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	yd = MP & 1
	goto sz
st:
	ld = MQ
	goto su
sv:
	yb = MR
	goto sw
sx:
	yc = d + 278
	goto sy
sA:
	MY = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MY)
	goto sD
sB:
	yf = ye&31 | fm<<5
	goto sC
sE:
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ym = MZ & 1
	goto sL
sF:
	lh = M0
	goto sG
sH:
	yk = M1
	goto sI
sJ:
	yl = d + 278
	goto sK
sM:
	ao = 2
	goto T
sN:
	M8 = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(M8)
	goto sQ
sO:
	yo = yn&31 | fn<<5
	goto sP
sR:
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	yv = M9 & 1
	goto sY
sS:
	lm = Na
	goto sT
sU:
	yt = Nb
	goto sV
sW:
	yu = d + 278
	goto sX
s2:
	*(*int32)(unsafe.Add(a, uint32(lp)+16)) = yw | ao<<4
	goto U
sZ:
	Ni = *(*int32)(unsafe.Add(a, uint32(lp)+16))
	yw = Ni & -113
	if uint32(ao) < 4 {
		goto s2
	}
	if ao != -1 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(lp)+16)) = yw | 0
	goto U
s0:
	Nj = *(*int32)(unsafe.Add(a, uint32(fo)+64))
	yz = Nj + b7<<1
	goto s1
qS:
	Np = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Np)
	goto qV
qT:
	yD = yC&31 | fr<<5
	goto qU
qW:
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	yK = Nq & 1
	goto q3
qX:
	ls = Nr
	goto qY
qZ:
	yI = Ns
	goto q0
q1:
	yJ = d + 278
	goto q2
q4:
	*(*int32)(unsafe.Add(a, uint32(d)+588)) = 43754504
	U = d + 632
	Ny = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Ny)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	lv = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if lv == 0 {
		goto s3
	}
	m.StepsLeft = b - 1
	fs = Fn15534(m, lv)
	a = m.M
	b = m.StepsLeft
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fs <= 1023 {
		goto s4
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fs
	yM = yL | -32
s5:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lv
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yM)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fs + 1
s6:
	yN = 0
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if yO&1 != 0 {
		goto s7
	}
	yP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yP&1 != 0 {
		ly = yN
		goto bF
	}
	NB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	yQ = base.I32_extend16_s(yO)
	if yQ < 0 {
		goto s8
	}
	lw = yQ >> 5
s9:
	NC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lx = base.I32_extend16_s(yP)
	if lx < 0 {
		goto ta
	}
	yR = lx >> 5
tb:
	if lw != yR {
		ly = yN
		goto bF
	}
	ND = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lx&2 != 0 {
		goto tc
	}
	yS = ND
td:
	m.StepsLeft = b - 1
	NE = Fn15619(m, U, yS, lw)
	a = m.M
	b = m.StepsLeft
	ly = base.B2i32(NE != 0)
bF:
	yT = ly
te:
	m.StepsLeft = b - 1
	NF = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	NG = m.ExcPending
	if NG != 0 {
		goto a
	}
	NH = *(*int32)(unsafe.Add(a, uint32(d)+588))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = NH
	if yT != 0 {
		lH = 16
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+584)) = 43754512
	NI = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NI)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	lz = *(*int32)(unsafe.Add(a, uint32(d+584)))
	if lz == 0 {
		goto tf
	}
	m.StepsLeft = b - 1
	ft = Fn15534(m, lz)
	a = m.M
	b = m.StepsLeft
	yU = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ft <= 1023 {
		goto tg
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ft
	yV = yU | -32
th:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lz
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yV)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ft + 1
ti:
	yW = 0
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if yX&1 != 0 {
		goto tj
	}
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yY&1 != 0 {
		lC = yW
		goto bH
	}
	NL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	yZ = base.I32_extend16_s(yX)
	if yZ < 0 {
		goto tk
	}
	lA = yZ >> 5
tl:
	NM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lB = base.I32_extend16_s(yY)
	if lB < 0 {
		goto tm
	}
	y0 = lB >> 5
tn:
	if lA != y0 {
		lC = yW
		goto bH
	}
	NN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lB&2 != 0 {
		goto to
	}
	y1 = NN
tp:
	m.StepsLeft = b - 1
	NO = Fn15619(m, U, y1, lA)
	a = m.M
	b = m.StepsLeft
	lC = base.B2i32(NO != 0)
bH:
	y2 = lC
tq:
	m.StepsLeft = b - 1
	NP = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	NQ = m.ExcPending
	if NQ != 0 {
		goto a
	}
	NR = *(*int32)(unsafe.Add(a, uint32(d)+584))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = NR
	if y2 != 0 {
		lH = 24
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+580)) = 43754524
	NS = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NS)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	lD = *(*int32)(unsafe.Add(a, uint32(d+580)))
	if lD == 0 {
		goto tr
	}
	m.StepsLeft = b - 1
	fu = Fn15534(m, lD)
	a = m.M
	b = m.StepsLeft
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fu <= 1023 {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fu
	y4 = y3 | -32
tt:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lD
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(y4)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fu + 1
tu:
	y5 = 0
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if y6&1 != 0 {
		goto tv
	}
	y7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if y7&1 != 0 {
		lG = y5
		goto bI
	}
	NV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y8 = base.I32_extend16_s(y6)
	if y8 < 0 {
		goto tw
	}
	lE = y8 >> 5
tx:
	NW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lF = base.I32_extend16_s(y7)
	if lF < 0 {
		goto ty
	}
	y9 = lF >> 5
tz:
	if lE != y9 {
		lG = y5
		goto bI
	}
	NX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lF&2 != 0 {
		goto tA
	}
	za = NX
tB:
	m.StepsLeft = b - 1
	NY = Fn15619(m, U, za, lE)
	a = m.M
	b = m.StepsLeft
	lG = base.B2i32(NY != 0)
bI:
	zb = lG
tC:
	m.StepsLeft = b - 1
	NZ = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	N0 = m.ExcPending
	if N0 != 0 {
		goto a
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(d)+580))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N1
	if zb == 0 {
		goto c
	}
	lH = 25
bG:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if N2 <= 0 {
		goto tD
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
s3:
	Nz = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Nz)
	goto s6
s4:
	yM = yL&31 | fs<<5
	goto s5
s7:
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	yT = NA & 1
	goto te
s8:
	lw = NB
	goto s9
ta:
	yR = NC
	goto tb
tc:
	yS = d + 278
	goto td
tf:
	NJ = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NJ)
	goto ti
tg:
	yV = yU&31 | ft<<5
	goto th
tj:
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	y2 = NK & 1
	goto tq
tk:
	lA = NL
	goto tl
tm:
	y0 = NM
	goto tn
to:
	y1 = d + 278
	goto tp
tr:
	NT = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NT)
	goto tu
ts:
	y4 = y3&31 | fu<<5
	goto tt
tv:
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	zb = NU & 1
	goto tC
tw:
	lE = NV
	goto tx
ty:
	y9 = NW
	goto tz
tA:
	za = d + 278
	goto tB
tD:
	zc = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	lI = zc & -769
	switch lH + 1 {
	case 0:
		goto tE
	default:
	case 17:
		goto tF
	case 25:
		goto tG
	case 26:
		goto tH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto q
tE:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lI | 0
	goto q
tH:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = zc | 768
	goto q
tG:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lI | 512
	goto q
tF:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lI
	goto q
q5:
	N4 = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(N4)
	goto q8
q6:
	ze = zd&31 | fv<<5
	goto q7
q9:
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	zl = N5 & 1
	goto rg
ra:
	lL = N6
	goto rb
rc:
	zj = N7
	goto rd
re:
	zk = d + 278
	goto rf
rh:
	m.StepsLeft = b - 1
	zm = Fn18368(m, d+632)
	a = m.M
	b = m.StepsLeft
	Od = m.ExcPending
	if Od != 0 {
		goto a
	}
	if zm == -1 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zn = 1024
	zo = 0
	Oe = *(*int32)(unsafe.Add(a, uint32(e)))
	if Oe <= zo {
		goto tI
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tI:
	switch zm + 1 {
	case 0:
		goto tJ
	default:
	case 17:
		goto tK
	case 18:
		goto tL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto C
tJ:
	zp = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = (zo^zp)&zn ^ zp
	goto C
tK:
	Og = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = Og & -1025
	goto C
tL:
	Of = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = Of | zn
	goto C
ri:
	Oi = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(Oi)
	goto rl
rj:
	zr = zq&31 | fw<<5
	goto rk
rm:
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	zy = Oj & 1
	goto rt
rn:
	lQ = Ok
	goto ro
rp:
	zw = Ol
	goto rq
rr:
	zx = d + 278
	goto rs
ru:
	m.StepsLeft = b - 1
	zz = Fn18368(m, d+632)
	a = m.M
	b = m.StepsLeft
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	if zz == -1 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zA = 1
	zB = 0
	Os = *(*int32)(unsafe.Add(a, uint32(e)))
	if Os <= zB {
		goto tM
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tM:
	switch zz + 1 {
	case 0:
		goto tN
	default:
	case 17:
		goto tO
	case 18:
		goto tP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto D
tN:
	zC = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = (zB^zC)&zA ^ zC
	goto D
tO:
	Ou = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = Ou & -2
	goto D
tP:
	Ot = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = Ot | zA
	goto D
rv:
	Ow = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(Ow)
	goto ry
rw:
	zE = zD&31 | fx<<5
	goto rx
rz:
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	zL = Ox & 1
	goto rG
rA:
	lV = Oy
	goto rB
rC:
	zJ = Oz
	goto rD
rE:
	zK = d + 278
	goto rF
rH:
	m.StepsLeft = b - 1
	zM = Fn18368(m, d+632)
	a = m.M
	b = m.StepsLeft
	OF = m.ExcPending
	if OF != 0 {
		goto a
	}
	if zM == -1 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zN = 2
	zO = 0
	OG = *(*int32)(unsafe.Add(a, uint32(e)))
	if OG <= zO {
		goto tQ
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tQ:
	switch zM + 1 {
	case 0:
		goto tR
	default:
	case 17:
		goto tS
	case 18:
		goto tT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto E
tR:
	zP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = (zO^zP)&zN ^ zP
	goto E
tS:
	OI = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = OI & -3
	goto E
tT:
	OH = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = OH | zN
	goto E
rI:
	OK = 2
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(OK)
	goto rL
rJ:
	zR = zQ&31 | fy<<5
	goto rK
rM:
	OL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	zY = OL & 1
	goto rT
rN:
	l3 = OM
	goto rO
rP:
	zW = ON
	goto rQ
rR:
	zX = d + 278
	goto rS
rU:
	m.StepsLeft = b - 1
	OT = Fn18368(m, d+632)
	a = m.M
	b = m.StepsLeft
	OU = m.ExcPending
	if OU != 0 {
		goto a
	}
	zZ = OT + 1
	if zZ == 0 {
		goto c
	}
	if zZ != 18 {
		goto W
	}
	OV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < OV {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8750639
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	OW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if OW == 0 {
		goto W
	}
	OX = m.G0
	fz = OX - 16
	m.G0 = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fA != 0 {
		goto tU
	}
tV:
	m.G0 = fz + 16
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tU:
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 < 16 {
		fC = 0
		goto bJ
	}
	fB = b9 - 15
	OY = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	l6 = int32(*(*int16)(unsafe.Add(a, uint32(ca)+4)))
	if l6 < 0 {
		goto tW
	}
	z0 = l6 >> 5
tX:
	if uint32(z0) <= uint32(fB) {
		fC = fB
		goto bJ
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if l6&2 != 0 {
		goto tY
	}
	z1 = OZ
tZ:
	O0 = int32(*(*uint16)(unsafe.Add(a, uint32(fB<<1+z1))))
	if O0&64512 == 56320 {
		goto t0
	}
	z2 = fB
t1:
	fC = z2
bJ:
	z3 = b9 - fC
	z4 = 8
	z5 = fA + z4
	m.StepsLeft = b - 1
	Fn15628(m, ca, fC, z3, z5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z7 = 0
	*(*uint16)(unsafe.Add(a, uint32(z6+z3<<1+z4))) = uint16(z7)
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O1 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	l7 = int32(*(*int16)(unsafe.Add(a, uint32(cb)+4)))
	if l7 < z7 {
		goto t2
	}
	l8 = l7 >> 5
t3:
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z8 = l8 - l9
	if z8 < 16 {
		fD = z8
		goto bK
	}
	z9 = l9 + 14
	if uint32(l8) <= uint32(z9) {
		fD = 15
		goto bK
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if l7&2 != 0 {
		goto t4
	}
	Aa = O2
t5:
	O3 = int32(*(*uint16)(unsafe.Add(a, uint32(z9<<1+Aa))))
	if O3&64512 == 55296 {
		goto t6
	}
	Ab = 15
t7:
	fD = Ab
bK:
	Ac = 40
	Ad = z6 + Ac
	m.StepsLeft = b - 1
	Fn15628(m, cb, l9, fD, Ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = Ad
	O4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O5 = 0
	*(*uint16)(unsafe.Add(a, uint32(O4+fD<<1+Ac))) = uint16(O5)
	goto tV
tW:
	z0 = OY
	goto tX
tY:
	z1 = ca + 6
	goto tZ
t0:
	z2 = b9 - 14
	goto t1
t2:
	l8 = O1
	goto t3
t4:
	Aa = cb + 6
	goto t5
t6:
	Ab = 14
	goto t7
rV:
	O7 = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(O7)
	goto rY
rW:
	Af = Ae&31 | fE<<5
	goto rX
rZ:
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	Am = O8 & 1
	goto r6
r0:
	mc = O9
	goto r1
r2:
	Ak = Pa
	goto r3
r4:
	Al = d + 278
	goto r5
r7:
	Pl = *(*int32)(unsafe.Add(a, uint32(d)+504))
	m.StepsLeft = b - 1
	Fn15712(m, d+444, Pl, -1, d+500, e)
	a = m.M
	b = m.StepsLeft
	Pm = m.ExcPending
	if Pm != 0 {
		goto a
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(e)))
	if Pn <= 0 {
		goto t8
	}
t9:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8809207
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Pq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Pq == 0 {
		goto F
	}
	Pr = m.G0
	fG = Pr - 16
	m.G0 = fG
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fH != 0 {
		goto ua
	}
ub:
	m.G0 = fG + 16
F:
	m.StepsLeft = b - 1
	Fn15975(m, d+444)
	a = m.M
	b = m.StepsLeft
	QK = m.ExcPending
	if QK != 0 {
		goto a
	}
	goto r8
uc:
	PA = *(*int32)(unsafe.Add(a, uint32(d)+444))
	mj = 0
	PB = m.G0
	mk = PB - 32
	m.G0 = mk
	PC = *(*int32)(unsafe.Add(a, uint32(e)))
	if PC <= mj {
		goto ud
	}
	fL = mj
ue:
	m.G0 = mk + 32
	PJ = *(*int32)(unsafe.Add(a, uint32(e)))
	AI = 0
	if base.B2i32(fL < 96)&base.B2i32(PJ <= AI) == AI {
		goto uf
	}
	if fL == 0 {
		goto ug
	}
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if PW != 95 {
		goto bL
	}
	AX = fL + 1
	if AX != 0 {
		goto uh
	}
ui:
	PX = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(d)+274)) = uint8(PX)
	PY = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(d)+272)) = uint16(PY)
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 9
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 8584040
	Q6 = *(*int64)(unsafe.Add(a, uint32(d)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Q6
	PZ = *(*int32)(unsafe.Add(a, uint32(d)+444))
	m.StepsLeft = b - 1
	Fn15981(m, d+216, PZ, d+48, e)
	a = m.M
	b = m.StepsLeft
	P0 = m.ExcPending
	if P0 != 0 {
		goto a
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P1 {
		goto uj
	}
	mu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if mu == 0 {
		goto uk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 11519572
	Qm = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(Qm)
	Qn = *(*int32)(unsafe.Add(a, uint32(d)+216))
	Qo = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if Qo != 0 {
		goto ul
	}
	Br = 8734085
um:
	mz = c + 24
	Qp = *(*int32)(unsafe.Add(a, uint32(mu)))
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)+12))
	m.StepsLeft = b - 1
	m.T0[Qq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, mu, d+272, Br, d+144, mz, e)
	a = m.M
	b = m.StepsLeft
	Qr = m.ExcPending
	if Qr != 0 {
		goto a
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Qs {
		goto un
	}
	QD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	QE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn18364(m, c, d+144, e)
	a = m.M
	b = m.StepsLeft
	QF = m.ExcPending
	if QF != 0 {
		goto a
	}
	QG = *(*int32)(unsafe.Add(a, uint32(e)))
	if QG <= 0 {
		goto bM
	}
	BG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if BG == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(BG)+4)) = QD
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = QE
uo:
	m.StepsLeft = b - 1
	QH = Fn15607(m, d+144)
	a = m.M
	b = m.StepsLeft
	QI = m.ExcPending
	if QI != 0 {
		goto a
	}
G:
	m.StepsLeft = b - 1
	Fn15975(m, d+216)
	a = m.M
	b = m.StepsLeft
	QJ = m.ExcPending
	if QJ != 0 {
		goto a
	}
	goto F
t8:
	Po = *(*int32)(unsafe.Add(a, uint32(d)+500))
	Pp = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if Po == Pp {
		goto uc
	}
	goto t9
ua:
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc < 16 {
		fJ = 0
		goto bN
	}
	fI = cc - 15
	Ps = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	mf = int32(*(*int16)(unsafe.Add(a, uint32(cd)+4)))
	if mf < 0 {
		goto up
	}
	Ao = mf >> 5
uq:
	if uint32(Ao) <= uint32(fI) {
		fJ = fI
		goto bN
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if mf&2 != 0 {
		goto ur
	}
	Ap = Pt
us:
	Pu = int32(*(*uint16)(unsafe.Add(a, uint32(fI<<1+Ap))))
	if Pu&64512 == 56320 {
		goto ut
	}
	Aq = fI
uu:
	fJ = Aq
bN:
	Ar = cc - fJ
	As = 8
	At = fH + As
	m.StepsLeft = b - 1
	Fn15628(m, cd, fJ, Ar, At)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = At
	Au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Av = 0
	*(*uint16)(unsafe.Add(a, uint32(Au+Ar<<1+As))) = uint16(Av)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Pv = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	mg = int32(*(*int16)(unsafe.Add(a, uint32(ce)+4)))
	if mg < Av {
		goto uv
	}
	mh = mg >> 5
uw:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Aw = mh - mi
	if Aw < 16 {
		fK = Aw
		goto bO
	}
	Ax = mi + 14
	if uint32(mh) <= uint32(Ax) {
		fK = 15
		goto bO
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if mg&2 != 0 {
		goto ux
	}
	Ay = Pw
uy:
	Px = int32(*(*uint16)(unsafe.Add(a, uint32(Ax<<1+Ay))))
	if Px&64512 == 55296 {
		goto uz
	}
	Az = 15
uA:
	fK = Az
bO:
	AA = 40
	AB = Au + AA
	m.StepsLeft = b - 1
	Fn15628(m, ce, mi, fK, AB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = AB
	Py = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Pz = 0
	*(*uint16)(unsafe.Add(a, uint32(Py+fK<<1+AA))) = uint16(Pz)
	goto ub
up:
	Ao = Ps
	goto uq
ur:
	Ap = cd + 6
	goto us
ut:
	Aq = cc - 14
	goto uu
uv:
	mh = Pv
	goto uw
ux:
	Ay = ce + 6
	goto uy
uz:
	Az = 14
	goto uA
ud:
	aa = mk + 8
	AC = d + 272
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = AC
	*(*int32)(unsafe.Add(a, uint32(aa))) = 11520320
	PD = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+20)) = uint8(PD)
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 157
	m.StepsLeft = b - 1
	Fn15994(m, PA, aa, 2, e)
	a = m.M
	b = m.StepsLeft
	PE = m.ExcPending
	if PE != 0 {
		goto a
	}
	PF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < PF {
		ml = mj
		goto bP
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+20)))
	if PG != 0 {
		goto uB
	}
	AD = 157
	AE = 0
	if base.B2i32(e == AE)|base.B2i32(aJ < AE) != 0 {
		goto X
	}
	PH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < PH {
		goto X
	}
	if aJ < AD {
		goto uC
	}
	if AD == aJ {
		goto uD
	}
	AG = 15
uE:
	AH = AG
uF:
	*(*int32)(unsafe.Add(a, uint32(e))) = AH
X:
	ml = aJ
bP:
	fL = ml
	goto ue
uB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	ml = aJ
	goto bP
uC:
	AF = 0
	*(*uint8)(unsafe.Add(a, uint32(AC+aJ))) = uint8(AF)
	PI = *(*int32)(unsafe.Add(a, uint32(e)))
	if PI == -124 {
		AH = AF
		goto uF
	}
	goto X
uD:
	AG = -124
	goto uE
uf:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8809207
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	PK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if PK == 0 {
		goto F
	}
	PL = m.G0
	fM = PL - 16
	m.G0 = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fN != 0 {
		goto uG
	}
uH:
	m.G0 = fM + 16
	goto F
uG:
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cf < 16 {
		fP = 0
		goto bQ
	}
	fO = cf - 15
	PM = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	mm = int32(*(*int16)(unsafe.Add(a, uint32(cg)+4)))
	if mm < 0 {
		goto uI
	}
	AJ = mm >> 5
uJ:
	if uint32(AJ) <= uint32(fO) {
		fP = fO
		goto bQ
	}
	PN = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if mm&2 != 0 {
		goto uK
	}
	AK = PN
uL:
	PO = int32(*(*uint16)(unsafe.Add(a, uint32(fO<<1+AK))))
	if PO&64512 == 56320 {
		goto uM
	}
	AL = fO
uN:
	fP = AL
bQ:
	AM = cf - fP
	AN = 8
	AO = fN + AN
	m.StepsLeft = b - 1
	Fn15628(m, cg, fP, AM, AO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	AQ = 0
	*(*uint16)(unsafe.Add(a, uint32(AP+AM<<1+AN))) = uint16(AQ)
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	PP = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	mn = int32(*(*int16)(unsafe.Add(a, uint32(ch)+4)))
	if mn < AQ {
		goto uO
	}
	mo = mn >> 5
uP:
	mp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	AR = mo - mp
	if AR < 16 {
		fQ = AR
		goto bR
	}
	AS = mp + 14
	if uint32(mo) <= uint32(AS) {
		fQ = 15
		goto bR
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if mn&2 != 0 {
		goto uQ
	}
	AT = PQ
uR:
	PR = int32(*(*uint16)(unsafe.Add(a, uint32(AS<<1+AT))))
	if PR&64512 == 55296 {
		goto uS
	}
	AU = 15
uT:
	fQ = AU
bR:
	AV = 40
	AW = AP + AV
	m.StepsLeft = b - 1
	Fn15628(m, ch, mp, fQ, AW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = AW
	PS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	PT = 0
	*(*uint16)(unsafe.Add(a, uint32(PS+fQ<<1+AV))) = uint16(PT)
	goto uH
uI:
	AJ = PM
	goto uJ
uK:
	AK = cg + 6
	goto uL
uM:
	AL = cf - 14
	goto uN
uO:
	mo = PP
	goto uP
uQ:
	AT = ch + 6
	goto uR
uS:
	AU = 14
	goto uT
ug:
	PU = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	*(*uint8)(unsafe.Add(a, uint32(d)+276)) = uint8(PU)
	PV = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = PV
	goto bL
uh:
	AY = d + 272
	base.MemoryCopy(m, AY|3, AY, AX)
	goto ui
uj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8809207
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	P2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P2 == 0 {
		goto G
	}
	P3 = m.G0
	fR = P3 - 16
	m.G0 = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fS != 0 {
		goto uU
	}
uV:
	m.G0 = fR + 16
	goto G
uU:
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ci < 16 {
		fU = 0
		goto bS
	}
	fT = ci - 15
	P4 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	mq = int32(*(*int16)(unsafe.Add(a, uint32(cj)+4)))
	if mq < 0 {
		goto uW
	}
	AZ = mq >> 5
uX:
	if uint32(AZ) <= uint32(fT) {
		fU = fT
		goto bS
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if mq&2 != 0 {
		goto uY
	}
	A0 = P5
uZ:
	P6 = int32(*(*uint16)(unsafe.Add(a, uint32(fT<<1+A0))))
	if P6&64512 == 56320 {
		goto u0
	}
	A1 = fT
u1:
	fU = A1
bS:
	A2 = ci - fU
	A3 = 8
	A4 = fS + A3
	m.StepsLeft = b - 1
	Fn15628(m, cj, fU, A2, A4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fR)+12)) = A4
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A6 = 0
	*(*uint16)(unsafe.Add(a, uint32(A5+A2<<1+A3))) = uint16(A6)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P7 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	mr = int32(*(*int16)(unsafe.Add(a, uint32(ck)+4)))
	if mr < A6 {
		goto u2
	}
	ms = mr >> 5
u3:
	mt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A7 = ms - mt
	if A7 < 16 {
		fV = A7
		goto bT
	}
	A8 = mt + 14
	if uint32(ms) <= uint32(A8) {
		fV = 15
		goto bT
	}
	P8 = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if mr&2 != 0 {
		goto u4
	}
	A9 = P8
u5:
	P9 = int32(*(*uint16)(unsafe.Add(a, uint32(A8<<1+A9))))
	if P9&64512 == 55296 {
		goto u6
	}
	Ba = 15
u7:
	fV = Ba
bT:
	Bb = 40
	Bc = A5 + Bb
	m.StepsLeft = b - 1
	Fn15628(m, ck, mt, fV, Bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = Bc
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Qb = 0
	*(*uint16)(unsafe.Add(a, uint32(Qa+fV<<1+Bb))) = uint16(Qb)
	goto uV
uW:
	AZ = P4
	goto uX
uY:
	A0 = cj + 6
	goto uZ
u0:
	A1 = ci - 14
	goto u1
u2:
	ms = P7
	goto u3
u4:
	A9 = ck + 6
	goto u5
u6:
	Ba = 14
	goto u7
uk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8750671
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Qc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Qc == 0 {
		goto G
	}
	Qd = m.G0
	fW = Qd - 16
	m.G0 = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fX != 0 {
		goto u8
	}
u9:
	m.G0 = fW + 16
	goto G
u8:
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl < 16 {
		fZ = 0
		goto bU
	}
	fY = cl - 15
	Qe = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	mv = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if mv < 0 {
		goto va
	}
	Bd = mv >> 5
vb:
	if uint32(Bd) <= uint32(fY) {
		fZ = fY
		goto bU
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if mv&2 != 0 {
		goto vc
	}
	Be = Qf
vd:
	Qg = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1+Be))))
	if Qg&64512 == 56320 {
		goto ve
	}
	Bf = fY
vf:
	fZ = Bf
bU:
	Bg = cl - fZ
	Bh = 8
	Bi = fX + Bh
	m.StepsLeft = b - 1
	Fn15628(m, cm, fZ, Bg, Bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Bk = 0
	*(*uint16)(unsafe.Add(a, uint32(Bj+Bg<<1+Bh))) = uint16(Bk)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Qh = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	mw = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if mw < Bk {
		goto vg
	}
	mx = mw >> 5
vh:
	my = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Bl = mx - my
	if Bl < 16 {
		f0 = Bl
		goto bV
	}
	Bm = my + 14
	if uint32(mx) <= uint32(Bm) {
		f0 = 15
		goto bV
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if mw&2 != 0 {
		goto vi
	}
	Bn = Qi
vj:
	Qj = int32(*(*uint16)(unsafe.Add(a, uint32(Bm<<1+Bn))))
	if Qj&64512 == 55296 {
		goto vk
	}
	Bo = 15
vl:
	f0 = Bo
bV:
	Bp = 40
	Bq = Bj + Bp
	m.StepsLeft = b - 1
	Fn15628(m, cn, my, f0, Bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = Bq
	Qk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ql = 0
	*(*uint16)(unsafe.Add(a, uint32(Qk+f0<<1+Bp))) = uint16(Ql)
	goto u9
va:
	Bd = Qe
	goto vb
vc:
	Be = cm + 6
	goto vd
ve:
	Bf = cl - 14
	goto vf
vg:
	mx = Qh
	goto vh
vi:
	Bn = cn + 6
	goto vj
vk:
	Bo = 14
	goto vl
ul:
	Br = Qn
	goto um
un:
	Qt = *(*int32)(unsafe.Add(a, uint32(mz)))
	if Qt == 0 {
		goto vm
	}
vn:
	Qu = m.G0
	f1 = Qu - 16
	m.G0 = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f2 != 0 {
		goto vo
	}
vp:
	m.G0 = f1 + 16
	goto uo
vm:
	*(*int32)(unsafe.Add(a, uint32(mz))) = 8770699
	goto vn
vo:
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	co = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if co < 16 {
		f4 = 0
		goto bW
	}
	f3 = co - 15
	Qv = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	mA = int32(*(*int16)(unsafe.Add(a, uint32(cp)+4)))
	if mA < 0 {
		goto vq
	}
	Bs = mA >> 5
vr:
	if uint32(Bs) <= uint32(f3) {
		f4 = f3
		goto bW
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if mA&2 != 0 {
		goto vs
	}
	Bt = Qw
vt:
	Qx = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1+Bt))))
	if Qx&64512 == 56320 {
		goto vu
	}
	Bu = f3
vv:
	f4 = Bu
bW:
	Bv = co - f4
	Bw = 8
	Bx = f2 + Bw
	m.StepsLeft = b - 1
	Fn15628(m, cp, f4, Bv, Bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Bz = 0
	*(*uint16)(unsafe.Add(a, uint32(By+Bv<<1+Bw))) = uint16(Bz)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Qy = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	mB = int32(*(*int16)(unsafe.Add(a, uint32(cq)+4)))
	if mB < Bz {
		goto vw
	}
	mC = mB >> 5
vx:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	BA = mC - mD
	if BA < 16 {
		f5 = BA
		goto bX
	}
	BB = mD + 14
	if uint32(mC) <= uint32(BB) {
		f5 = 15
		goto bX
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if mB&2 != 0 {
		goto vy
	}
	BC = Qz
vz:
	QA = int32(*(*uint16)(unsafe.Add(a, uint32(BB<<1+BC))))
	if QA&64512 == 55296 {
		goto vA
	}
	BD = 15
vB:
	f5 = BD
bX:
	BE = 40
	BF = By + BE
	m.StepsLeft = b - 1
	Fn15628(m, cq, mD, f5, BF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = BF
	QB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	QC = 0
	*(*uint16)(unsafe.Add(a, uint32(QB+f5<<1+BE))) = uint16(QC)
	goto vp
vq:
	Bs = Qv
	goto vr
vs:
	Bt = cp + 6
	goto vt
vu:
	Bu = co - 14
	goto vv
vw:
	mC = Qy
	goto vx
vy:
	BC = cq + 6
	goto vz
vA:
	BD = 14
	goto vB
jB:
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cr < 16 {
		f9 = 0
		goto bY
	}
	f8 = cr - 15
	QT = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	mE = int32(*(*int16)(unsafe.Add(a, uint32(cs)+4)))
	if mE < 0 {
		goto vC
	}
	BH = mE >> 5
vD:
	if uint32(BH) <= uint32(f8) {
		f9 = f8
		goto bY
	}
	QU = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if mE&2 != 0 {
		goto vE
	}
	BI = QU
vF:
	QV = int32(*(*uint16)(unsafe.Add(a, uint32(f8<<1+BI))))
	if QV&64512 == 56320 {
		goto vG
	}
	BJ = f8
vH:
	f9 = BJ
bY:
	BK = cr - f9
	BL = 8
	BM = f7 + BL
	m.StepsLeft = b - 1
	Fn15628(m, cs, f9, BK, BM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	BO = 0
	*(*uint16)(unsafe.Add(a, uint32(BN+BK<<1+BL))) = uint16(BO)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QW = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	mF = int32(*(*int16)(unsafe.Add(a, uint32(ct)+4)))
	if mF < BO {
		goto vI
	}
	mG = mF >> 5
vJ:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	BP = mG - mH
	if BP < 16 {
		ga = BP
		goto bZ
	}
	BQ = mH + 14
	if uint32(mG) <= uint32(BQ) {
		ga = 15
		goto bZ
	}
	QX = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if mF&2 != 0 {
		goto vK
	}
	BR = QX
vL:
	QY = int32(*(*uint16)(unsafe.Add(a, uint32(BQ<<1+BR))))
	if QY&64512 == 55296 {
		goto vM
	}
	BS = 15
vN:
	ga = BS
bZ:
	BT = 40
	BU = BN + BT
	m.StepsLeft = b - 1
	Fn15628(m, ct, mH, ga, BU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = BU
	QZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q0 = 0
	*(*uint16)(unsafe.Add(a, uint32(QZ+ga<<1+BT))) = uint16(Q0)
	goto jC
vC:
	BH = QT
	goto vD
vE:
	BI = cs + 6
	goto vF
vG:
	BJ = cr - 14
	goto vH
vI:
	mG = QW
	goto vJ
vK:
	BR = ct + 6
	goto vL
vM:
	BS = 14
	goto vN
ch:
	mM = Q5
	goto ci
}
func Fn22146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mr, aA, aZ, cc, E, cd, ms, mt, mu, gE, ce, gF, Z, mv, df, aa int32
	var mw, dg, dh, mx, my, gG, mz, a0, gH, gI, mA, gJ, mB, mC, mD, mE int32
	var gK, mF, di, mG, x, mH, c, e, gL, d, i, cf, mI, gM, mJ, mK int32
	var mL, cg, mM, mN, gN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, gO, mX int32
	var mY, mZ, m0, gP, m1, m2, m3, ch, m4, m5, m6, m7, m8, dj, m9, na int32
	var nb, dk, nc, nd, ne, nf, dl, gQ, gR, ng, nh, ni, gS, am, gT, dm int32
	var y, gU, ci, dn, gV, gW, nj, nk, nl, gX, nm, gY, nn, no, gZ, g0 int32
	var np, aB, z, nq, g1, a1, nr, ns, nt, nu, nv, cj, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, C, nH, g2, nI, nJ, nK, nL, do, g3 int32
	var nM, dp, an, dq, g4, aC, dr, ab, ac, g5, g6, nN, nO, nP, ds, dt int32
	var du, g7, nQ, nR, nS, g8, g9, dv, nT, nU, nV, ha, nW, nX, ao, ap int32
	var hb, hc, nY, dw, nZ, n0, a2, hd, n1, he, n2, n3, hf, n4, n5, n6 int32
	var ck, n7, n8, n9, oa, ob, oc, od, hg, oe, of, og, dx, hh, dy, cl int32
	var hi, hj, oh, oi, dz, hk, hl, oj, hm, hn, ok, n, ol, ho, om, on int32
	var hp, dA, oo, op, oq, or, hq, os, hr, ot, ou, ov, hs, ht, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, hu, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, hv, oP, oQ, oR, oS, oT, oU, oV, dB, oW, oX, hw, oY, oZ int32
	var D, dC, dD, o0, dE, o1, o2, o3, o4, a3, o5, o6, cm, dF, hx, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, hy, pf, hz, cn, pg, dG, dH, dI, hA int32
	var ph, pi, hB, hC, pj, pk, pl, hD, pm, co, cp, cq, hE, dJ, dK, dL int32
	var dM, dN, pn, aD, po, hF, hG, pp, R, k, F, cr, j, pq, cs, aE int32
	var pr, dO, a4, ps, pt, pu, pv, pw, px, ad, hH, py, pz, hI, hJ, ct int32
	var a5, a6, pA, hK, pB, ae, dP, hL, cu, cv, hM, dQ, hN, hO, pC, hP int32
	var hQ, cw, pD, hR, hS, hT, hU, pE, pF, dR, dS, dT, hV, pG, pH, hW int32
	var hX, hY, hZ, cx, h0, pI, pJ, dU, dV, dW, h1, pK, pL, h2, h3, cy int32
	var pM, pN, h4, cz, pO, dX, pP, dY, h5, pQ, pR, pS, pT, cA, dZ, pU int32
	var pV, cB, a7, h6, pW, pX, h7, h8, pY, d0, a8, aF, pZ, p0, d1, aG int32
	var d2, l, cC, h9, d3, ia, ib, p1, ic, id, cD, p2, ie, ig, ih, ii int32
	var p3, p4, d4, d5, d6, ij, p5, p6, ik, il, im, in, cE, io, p7, p8 int32
	var d7, d8, d9, ip, p9, qa, iq, ir, S, qb, N, cF, is, cG, cH, it int32
	var ea, iu, iv, qc, iw, ix, cI, qd, iy, iz, iA, iB, qe, qf, eb, ec int32
	var ed, iC, qg, qh, iD, iE, iF, iG, cJ, iH, qi, qj, ee, ef, eg, iI int32
	var qk, ql, iJ, iK, G, qm, qn, iL, qo, qp, qq, qr, iM, qs, qt, h int32
	var qu, a9, qv, qw, qx, qy, qz, iN, qA, qB, qC, qD, iO, iP, qE, qF int32
	var qG, qH, iQ, qI, qJ, qK, qL, qM, eh, aH, O, qN, ei, H, iR, cK int32
	var cL, iS, ej, iT, iU, qO, iV, iW, cM, qP, iX, iY, iZ, i0, qQ, qR int32
	var ek, el, em, i1, qS, qT, i2, i3, i4, i5, cN, i6, qU, qV, en, eo int32
	var ep, i7, qW, qX, i8, i9, I, qY, qZ, ja, jb, q0, q1, q2, jc, q3 int32
	var q4, q5, jd, je, jf, jg, eq, q6, er, es, et, jh, q7, q8, q9, ra int32
	var rb, ji, jj, rc, eu, rd, re, rf, rg, ev, cO, o, rh, ba, ri, rj int32
	var rk, rl, rm, rn, ro, rp, jk, jl, jm, rq, rr, rs, rt, jn, ru, rv int32
	var jo, rw, rx, ry, bb, T, ew, rz, rA, rB, rC, ex, jp, jq, ey, rD int32
	var rE, aq, p, rF, bc, rG, rH, rI, rJ, rK, rL, rM, rN, jr, js, rO int32
	var rP, rQ, rR, jt, rS, rT, bd, rU, rV, rW, rX, rY, rZ, r0, ju, r1 int32
	var ez, af, jv, eA, r2, jw, eB, jx, r3, jy, jz, r4, r5, jA, r6, r7 int32
	var r8, r9, sa, sb, sc, jB, sd, se, be, sf, sg, jC, sh, cP, eC, jD int32
	var jE, si, aI, bf, cQ, cR, jF, jG, cS, jH, jI, sj, jJ, eD, jK, eE int32
	var eF, jL, sk, sl, sm, jM, jN, sn, so, jO, bg, ar, P, bh, aJ, bi int32
	var bj, bk, aK, aL, bl, aM, aN, U, cT, jP, jQ, sp, sq, sr, jR, eG int32
	var jS, ss, jT, bm, bn, as, jU, Q, at, au, cU, ag, bo, V, bp, bq int32
	var ah, br, bs, bt, bu, bv, bw, bx, jV, st, eH, su, sv, sw, sx, sy int32
	var eI, eJ, eK, jW, sz, sA, jX, eL, jY, sB, eM, sC, jZ, sD, eN, eO int32
	var j0, eP, sE, j1, by, sF, eQ, j2, ai, cV, sG, bz, q, sH, sI, sJ int32
	var eR, sK, sL, sM, sN, eS, sO, sP, sQ, sR, eT, eU, cW, sS, j3, j4 int32
	var sT, sU, j5, sV, sW, eV, j6, sX, bA, bB, sY, sZ, eW, j7, eX, eY int32
	var J, aj, r, W, eZ, cX, X, bC, av, A, j8, K, ak, s0, s1, j9 int32
	var bD, ka, s2, s3, cY, kb, e0, e1, kc, kd, ke, kf, s4, e2, kg, kh int32
	var e3, ki, kj, s5, kk, kl, e4, s6, km, kn, ko, kp, s7, s8, e5, e6 int32
	var e7, kq, s9, ta, kr, ks, kt, ku, cZ, kv, tb, tc, e8, e9, fa, kw int32
	var td, te, kx, ky, fb, fc, kz, kA, fd, kB, kC, tf, kD, kE, fe, tg int32
	var kF, kG, kH, kI, th, ti, ff, fg, fh, kJ, tj, tk, kK, kL, kM, kN int32
	var c0, kO, tl, tm, fi, fj, fk, kP, tn, to, kQ, kR, fl, fm, kS, kT int32
	var fn, kU, kV, tp, kW, kX, fo, tq, kY, kZ, k0, k1, tr, ts, fp, fq int32
	var fr, k2, tt, tu, k3, k4, k5, k6, c1, k7, tv, tw, fs, ft, fu, k8 int32
	var tx, ty, k9, la, fv, tz, lb, lc, ld, tA, le, lf, tB, bE, lg, lh int32
	var bF, fw, li, lj, lk, ll, c2, lm, ln, lo, tC, lp, fx, lq, tD, tE int32
	var lr, ls, tF, tG, lt, lu, lv, s, tH, lw, lx, fy, tI, fz, fA, fB int32
	var ly, tJ, tK, lz, lA, tL, bG, t, tM, tN, tO, fC, tP, lB, tQ, lC int32
	var fD, c3, tR, fE, lD, fF, tS, fG, fH, fI, lE, tT, tU, lF, lG, lH int32
	var tV, tW, bH, u, tX, tY, tZ, fJ, t0, lI, t1, t2, lJ, lK, c4, t3 int32
	var lL, t4, c5, B, t5, t6, t7, fK, t8, t9, ua, al, ub, uc, ud, ue int32
	var fL, uf, ug, uh, ui, fM, fN, Y, uj, L, uk, fO, fP, ul, fQ, um int32
	var un, uo, up, bI, uq, ur, bJ, us, ut, lM, lN, uu, lO, lP, fR, uv int32
	var fS, fT, fU, lQ, uw, ux, lR, lS, lT, fV, uy, fW, fX, fY, lU, uz int32
	var uA, lV, lW, lX, uB, uC, uD, uE, uF, uG, uH, uI, fZ, uJ, f0, uK int32
	var uL, uM, uN, c6, f1, lY, uO, lZ, uP, uQ, v, w, l2, bK, bL, c7 int32
	var bM, bN, c8, bO, bP, bQ, bR, bS, bT, aO, c9, bU, bV, bW, bX, bY int32
	var l3, f2, f3, f4, f5, l4, f6, f7, l5, f8, f9, ga, gb, gc, gd, ge int32
	var gf, bZ, gg, b0, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, uR, uS int32
	var uT, uU, uV, gs, uW, uX, uY, uZ, gt, l6, gu, da, u0, l7, l8, u1 int32
	var l9, u2, u3, u4, ma, aw, aP, ax, aQ, b1, ay, b2, b3, b4, b5, az int32
	var b6, b7, mb, mc, u5, u6, db, gv, dc, aR, gw, gx, dd, u7, u8, u9 int32
	var va, vb, f, g int32
	var de, md, me, mf, mg, vc, mh, mi, aS, gy, mj, mk, vd, aT, gz, ml int64
	var mm, ve, aU, gA, mn, mo, vf, vg, b8, b9, aV, gB, aW, aX, aY, mp int64
	var mq, ca, gC, gD, cb int64
	_, _, _, _, _, _ = na, nD, n9, oD, oS, oY
	mr = m.G0
	aA = mr - 288
	m.G0 = aA
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ | 64
	cc = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+83)))
	if ms != 0 {
		f = aA
		g = cc
		goto b
	}
	if aZ&64 != 0 {
		goto aU
	}
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if mt != 0 {
		goto aV
	}
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	mv = *(*int32)(unsafe.Add(a, uint32(E)+296))
	df = 0
	if base.B2i32(mv == df)|base.B2i32(aZ&2097152 == df) == df {
		goto aX
	}
	if ce == 0 {
		goto T
	}
	dh = ce
aY:
	mx = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if mx != 0 {
		goto T
	}
	my = *(*int32)(unsafe.Add(a, uint32(E)+296))
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(E)+296)) = dh
T:
	gG = 0
	if Z == gG {
		goto U
	}
	mz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if mz <= 0 {
		goto U
	}
	a0 = Z + 52
	gH = gG
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = a0 - 28
	mA = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 0 <= mA {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(a0-31))))
	if mB&4 == 0 {
		goto V
	}
	mC = *(*int32)(unsafe.Add(a, uint32(a0)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+24))
	m.StepsLeft = b - 1
	Fn21982(m, E, mE)
	a = m.M
	b = m.StepsLeft
V:
	gK = gH + 1
	mF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gK < mF {
		a0 = a0 + 48
		gH = gK
		goto aZ
	}
U:
	di = Z + 8
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 < mG {
		goto a0
	}
	co = l1
	cp = E
	cq = aA
	hE = cc
	dJ = cd
	dK = aZ
	dL = Z
	dM = gF
	dN = di
a1:
	pn = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if pn != 0 {
		f = cq
		g = hE
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(co)+24))
	po = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 2 <= po {
		goto a2
	}
	aI = co
	bf = cp
	cQ = cq
	cR = dJ
	jF = dK
	jG = dL
	cS = dM
	jH = dN
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if jI <= 0 {
		goto a4
	}
	jJ = cS + 8
	eD = jJ
	jK = jI
	eE = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eD)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jL != 142 {
		goto a6
	}
	sk = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	if sl == 180 {
		goto W
	}
a7:
	sm = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	jM = sm | eE
	jN = jK - 1
	if jN != 0 {
		eD = eD + 16
		jK = jN
		eE = jM
		goto a5
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sn
	aR = cQ
	gw = cR
	gx = jM
X:
	dd = 0
	if dc == dd {
		f = aR
		g = dd
		goto b
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(dc)))
	u8 = *(*int32)(unsafe.Add(a, uint32(gw)+136))
	if u8 < u7 {
		goto a8
	}
	if gx&4194312 == 0 {
		f = aR
		g = dd
		goto b
	}
	va = *(*int32)(unsafe.Add(a, uint32(db)+4))
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = va | 262144
	f = aR
	g = dd
b:
	m.G0 = f + 288
	m.StepsLeft = b
	return g
aU:
	f = aA
	g = 1
	goto b
aV:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+100))
	gE = mu + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(E)+100)) = gE
	goto aW
aX:
	if ce == 0 {
		goto a9
	}
	dg = ce
ba:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 1
	dh = dg
	goto aY
a9:
	m.StepsLeft = b - 1
	aa = Fn21377(m, cd, 36)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if aa == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+32)) = 0
	de = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(aa))) = de
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = aa
	dg = aa
	goto ba
a:
	m.StepsLeft = b
	return 0
bb:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	f = aA
	g = cc
	goto b
a0:
	x = l0
	mH = l1
	c = E
	e = di
	gL = 0
	d = aA
	i = cc
	cf = cd
	mI = aZ
	gM = Z
	mJ = gF
	mK = di
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mL != 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if cg == 0 {
		goto bd
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if gR == gQ {
		goto f
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ng != 0 {
		goto f
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nh&1 == 0 {
		goto be
	}
bf:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if gS&1024 != 0 {
		goto f
	}
	am = gR
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 0 < gT {
		goto bh
	}
bi:
	nm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if nm != 0 {
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if gY != 0 {
		am = gY
		goto bg
	}
f:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if nn&1 == 0 {
		goto bj
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)))
	gZ = *(*int32)(unsafe.Add(a, uint32(no)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if g0 != 0 {
		goto bk
	}
	hm = -32768
bl:
	hn = gZ + hm<<4
bm:
	ok = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.StepsLeft = b - 1
	n = Fn21511(m, c, gQ, cg, ok)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	if n == 0 {
		f = d
		g = i
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if 65535 <= uint32(ho) {
		goto bn
	}
	hp = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ho + hp
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if dA == hp {
		goto bo
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if op&8 != 0 {
		goto bp
	}
	if dA == 0 {
		goto t
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	os = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if 0 < os {
		hs = dA
		ht = hq
		goto bq
	}
	hr = hq
br:
	m.StepsLeft = b - 1
	ot = Fn21960(m, c, n)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot != 0 {
		f = d
		g = i
		goto b
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	hs = ov
	ht = hr
bq:
	switch hs&255 - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
g:
	oL = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(oL)
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	oN = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oN)
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if oO&4 != 0 {
		goto bu
	}
bv:
	*(*uint16)(unsafe.Add(a, uint32(n)+34)) = uint16(oM)
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(ht)
t:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if pe&2 == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	pf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(pf)+8))
	if hz != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = hy
	m.StepsLeft = b - 1
	Fn21414(m, c, 8519144, d+112)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	pl = pk | 256
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(pl)
	f = d
	g = i
	goto b
by:
	co = mH
	cp = c
	cq = d
	hE = i
	dJ = cf
	dK = mI
	dL = gM
	dM = mJ
	dN = mK
	goto a1
s:
	hD = gL + 1
	pm = *(*int32)(unsafe.Add(a, uint32(gM)))
	if hD < pm {
		e = e + 48
		gL = hD
		goto bc
	}
	goto by
u:
	base.MemoryFill(m, D, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dD != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = e
	m.StepsLeft = b - 1
	o5 = Fn21513(m, dC, 8838990, d+128)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cm = o5
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = cm
	dF = mW
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dF)+44))
	if hx != 0 {
		dF = hx
		goto bA
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	m.StepsLeft = b - 1
	Fn22130(m, c, o7, D+34, D+4)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+43)) = uint8(o9)
	pa = 65535
	*(*uint16)(unsafe.Add(a, uint32(D)+32)) = uint16(pa)
	pb = 200
	*(*uint16)(unsafe.Add(a, uint32(D)+38)) = uint16(pb)
	pc = *(*int32)(unsafe.Add(a, uint32(D)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = pc | 16896
	pd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pd != 0 {
		f = d
		g = i
		goto b
	}
	goto t
bd:
	mM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = mN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gN
	mO = *(*int32)(unsafe.Add(a, uint32(c)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+140))
	if mP <= gN {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(mM)))
	m.StepsLeft = b - 1
	mS = Fn21798(m, x, mR)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != 0 {
		f = d
		g = i
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mU - 1
	mV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if gO != 0 {
		goto bC
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if mZ != 0 {
		goto bD
	}
	nd = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	dl = ne
bE:
	if dl != 0 {
		D = dl
		goto u
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bB:
	m.StepsLeft = b - 1
	Fn21414(m, c, 8559260, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bC:
	m.StepsLeft = b - 1
	mX = Fn21377(m, gO, 80)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	dl = mX
	goto bE
bD:
	m0 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	gP = m.T0[m0].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(m2) <= 79 {
		goto bF
	}
bG:
	md = *(*int64)(unsafe.Add(a, _consts[53]))
	if md <= 0 {
		goto Z
	}
	me = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	mf = base.I64_extend_i32_s(gP)
	if md-mf <= me {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
Z:
	m3 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	ch = m.T0[m3].(func(*base.Module, int32) int32)(m, gP)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if ch == 0 {
		goto Y
	}
	m5 = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m6 = m.T0[m5].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, _consts[54]))
	dj = m6 + m8
	*(*int32)(unsafe.Add(a, _consts[54])) = dj
	m9 = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(m9) < uint32(dj) {
		goto bI
	}
bJ:
	na = 46129400
	nb = *(*int32)(unsafe.Add(a, _consts[58]))
	dk = nb + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = dk
	nc = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(dk) <= uint32(nc) {
		D = ch
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = dk
	D = ch
	goto u
bF:
	*(*int32)(unsafe.Add(a, _consts[52])) = 80
	goto bG
bH:
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	mg = *(*int64)(unsafe.Add(a, _consts[60]))
	if base.B2i32(mg == 0)|base.B2i32(me < mg-mf) != 0 {
		goto Z
	}
	goto Y
bI:
	*(*int32)(unsafe.Add(a, _consts[57])) = dj
	goto bJ
w:
	m.StepsLeft = b - 1
	Fn22130(m, c, dB, z+34, z+4)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if nM == 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	goto t
bk:
	dz = gZ + 12
	hk = -1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = hk + 1
	oj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if oj != g0 {
		dz = dz + 16
		hk = hl
		goto bM
	}
	hm = hl
	goto bl
bj:
	hn = e + 44
	goto bm
bN:
	if gS&8 != 0 {
		goto bO
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	z = Fn21499(m, aB, 80)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if z == 0 {
		f = d
		g = i
		goto b
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if g1 == 0 {
		goto bP
	}
	cj = g1
bQ:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	nw = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	nx = Fn21490(m, aB, nw)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	nz = 200
	*(*uint16)(unsafe.Add(a, uint32(z)+38)) = uint16(nz)
	nA = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+32)) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(z))) = nx
	nB = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = nB | 16896
	nC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	nD = Fn21981(m, c, e, nC, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+83)))
	if nF != 0 {
		f = d
		g = i
		goto b
	}
	nG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	C = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = nH | 67108864
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+13)))
	if g2&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cj
	nK = g2 | 512
	*(*uint16)(unsafe.Add(a, uint32(e)+13)) = uint16(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(cj)))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nL + do
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	nM = base.B2i32(uint32(do) < uint32((g3+121)&255))
	if uint32(do) < uint32((g3+121)&255) {
		a2 = C
		goto aa
	}
	dp = -1
	an = C
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 0 < g4 {
		goto bT
	}
	hc = dp
bU:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(an)+5)))
	if nY&32 == 0 {
		a2 = an
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)+44))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if nZ == n0 {
		dp = hc
		an = dw
		goto bS
	}
	a2 = dw
aa:
	hd = *(*int32)(unsafe.Add(a, uint32(aB)+188))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	he = 0
	if base.B2i32(n1 < hd)|base.B2i32(hd <= he) == he {
		goto bV
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hf = n3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hf
	n4 = *(*int32)(unsafe.Add(a, uint32(c)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+140))
	if n5 <= hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 8521188
	ck = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if n7&32 != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	oe = Fn22149(m, x, C)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
be:
	ni = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ni != 0 {
		goto f
	}
	goto bf
bh:
	dm = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = am + 12 + dm*24
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cg))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ci+gU))))
	if dn == gV {
		goto b0
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[61]))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[61]))))
	if nk != nl {
		goto b1
	}
b2:
	ci = ci + 1
	goto bZ
b1:
	gX = dm + 1
	if gX != gT {
		dm = gX
		goto bY
	}
	goto bi
b0:
	if dn != 0 {
		goto b2
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if gW == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = gU
	m.StepsLeft = b - 1
	Fn21414(m, c, gW, d+272)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = cg
	m.StepsLeft = b - 1
	Fn21414(m, c, 8576731, d+256)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bP:
	m.StepsLeft = b - 1
	a1 = Fn21499(m, aB, 20)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = a1
	if a1 != 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	Fn21379(m, aB, z)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	f = d
	g = i
	goto b
b5:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	*(*uint8)(unsafe.Add(a, uint32(a1)+18)) = uint8(nv)
	cj = a1
	goto bQ
b3:
	m.StepsLeft = b - 1
	ns = Fn21969(m, c, 14172, a1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	if ns != 0 {
		goto b5
	}
	goto b4
bR:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = nI
	m.StepsLeft = b - 1
	Fn21414(m, c, 9005131, d+240)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bT:
	aC = g4
	dr = 0
	ab = dp
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = dq + 8 + dr*48
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if g5 == 0 {
		ao = aC
		ap = ab
		goto e
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+15)))
	if g6&2 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+13)))
	if nN&4 != 0 {
		ao = aC
		ap = ab
		goto e
	}
	if g6&1 == 0 {
		goto b7
	}
b8:
	nP = *(*int32)(unsafe.Add(a, uint32(y)))
	ds = g5
	dt = nP
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du == g7 {
		goto ca
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[61]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[61]))))
	if nU != nV {
		ao = aC
		ap = ab
		goto e
	}
cb:
	ha = 1
	ds = ds + ha
	dt = dt + ha
	goto b9
cc:
	hc = ap
	goto bU
e:
	hb = dr + 1
	if hb < ao {
		aC = ao
		dr = hb
		ab = ap
		goto b6
	}
	goto cc
b7:
	nO = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if nO != 0 {
		ao = aC
		ap = ab
		goto e
	}
	goto b8
cd:
	nW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = nW
	m.StepsLeft = b - 1
	Fn21414(m, c, 8521036, d+224)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ca:
	if du != 0 {
		goto cb
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = nQ + 1
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+13)))
	nS = nR | 128
	*(*uint16)(unsafe.Add(a, uint32(ac)+13)) = uint16(nS)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = z
	g8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if g8&8192 != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g8 | 8192
	if ab < 0 {
		goto ce
	}
	dv = ab
cf:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = dv
	nT = *(*int32)(unsafe.Add(a, uint32(dq)))
	ao = nT
	ap = dv
	goto e
ce:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g9 + 1
	dv = g9
	goto cf
bV:
	m.StepsLeft = b - 1
	Fn21414(m, c, 8510795, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bW:
	m.StepsLeft = b - 1
	Fn21414(m, c, 8559260, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	f = d
	g = i
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = am
	og = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = og - 1
	dx = C
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	if hh != 0 {
		dx = hh
		goto cg
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cl == 0 {
		goto ch
	}
	if dy == 0 {
		dB = cl
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(dy)))
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hi == hj {
		dB = cl
		goto w
	}
	oh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = hj
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = hi
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = oh
	m.StepsLeft = b - 1
	Fn21414(m, c, 8488902, d+208)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
bX:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if n8&4 != 0 {
		goto ci
	}
cj:
	ob = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = ob
	m.StepsLeft = b - 1
	oc = Fn21798(m, x, a2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = hg
	if oc == hg {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = ck
	f = d
	g = i
	goto b
ci:
	vc = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 14188
	m.StepsLeft = b - 1
	n9 = Fn21798(m, x, C)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = vc
	goto cj
ch:
	dB = dy
	goto w
bn:
	om = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = om
	m.StepsLeft = b - 1
	Fn21414(m, c, 8929032, d+144)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = d
	g = i
	goto b
bo:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	hr = oo
	goto br
bp:
	oq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = oq
	m.StepsLeft = b - 1
	Fn21414(m, c, 8576731, d+192)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	f = d
	g = i
	goto b
bs:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if oF&1 == 0 {
		goto ck
	}
cl:
	hu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if hu == 0 {
		goto g
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+18)))
	oI = *(*int32)(unsafe.Add(a, uint32(cf)+32))
	if uint32(oH) <= uint32(int32(uint32(oI)>>7)&1) {
		goto g
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = oJ
	m.StepsLeft = b - 1
	Fn21414(m, c, 9004839, d+176)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto g
bt:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+35)))
	if ow&128 != 0 {
		goto ac
	}
	ox = *(*int32)(unsafe.Add(a, uint32(n)+60))
	oy = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+28))
	if ox == oz {
		goto ac
	}
	oA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = oA
	m.StepsLeft = b - 1
	Fn21414(m, c, 8754092, d+160)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
ac:
	oC = *(*int32)(unsafe.Add(a, uint32(n)+44))
	m.StepsLeft = b - 1
	oD = Fn21981(m, c, e, oC, 1)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto g
ck:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if oG&32 == 0 {
		goto g
	}
	goto cl
bu:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oP = hv | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oP)
	oQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	m.StepsLeft = b - 1
	oS = Fn22149(m, x, oR)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	oV = oU&65531 | hv&4
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(oV)
	goto bv
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if oX&8192 != 0 {
		goto cm
	}
	hw = 8519064
cn:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hw
	m.StepsLeft = b - 1
	oY = Fn21798(m, x, C)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto bL
cm:
	hw = 8519495
	goto cn
bz:
	m.StepsLeft = b - 1
	o0 = Fn23713(m, dD)
	a = m.M
	b = m.StepsLeft
	dE = o0 + 1
	mh = base.I64_extend_i32_u(dE)
	if dC != 0 {
		goto co
	}
	m.StepsLeft = b - 1
	o3 = Fn21363(m, mh)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	a3 = o3
cp:
	if a3 == 0 {
		goto cq
	}
	if dE == 0 {
		cm = a3
		goto v
	}
	base.MemoryCopy(m, a3, dD, dE)
	cm = a3
	goto v
co:
	m.StepsLeft = b - 1
	o1 = Fn21377(m, dC, mh)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	a3 = o1
	goto cp
cq:
	cm = 0
	goto v
bw:
	cn = hz
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = *(*int32)(unsafe.Add(a, uint32(cn)))
	dG = pg
	dH = hy
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI == hA {
		goto ct
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[61]))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(hA)+uint32(_consts[61]))))
	if ph != pi {
		goto cu
	}
cv:
	hB = 1
	dG = dG + hB
	dH = dH + hB
	goto cs
cu:
	hC = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if hC != 0 {
		cn = hC
		goto cr
	}
	goto bx
ct:
	if dI != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cn
	goto s
ad:
	*(*int32)(unsafe.Add(a, uint32(F)+96)) = 0
	m.StepsLeft = b - 1
	Fn21414(m, k, 8672813, F+96)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
a2:
	hF = 0
	hG = aD + 8
	pp = aD + 16
	R = co
	k = cp
	F = cq
	cr = hF
	j = aD + 56
	pq = aD + 32
	cs = 1
	aE = hF
	pr = dJ
	dO = aD
	a4 = hG
	ps = hG
	pt = dK
	pu = dL
	pv = dM
	pw = dN
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if px == 0 {
		cP = cr
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad == 0 {
		cP = cr
		goto h
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if hH&4 == 0 {
		goto ae
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if py&8 != 0 {
		goto ad
	}
	pz = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if pz != 0 {
		goto ad
	}
	hI = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if hI <= 0 {
		goto i
	}
	hJ = 0
	ct = hI
	a5 = hJ
	a6 = hJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hK = pA + a6*12
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+10)))
	if pB&2 != 0 {
		cB = ct
		a7 = a5
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(hK)))
	dP = pp
	hL = cs
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(dP)))
	cv = 0
	if ae == cv {
		cw = cv
		goto ag
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if hM == 0 {
		cw = cv
		goto ag
	}
	dQ = ae + 1
	hN = hM
	hO = cv
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(hN&255)+uint32(_consts[61]))))
	hP = pC + hO
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if hQ != 0 {
		dQ = dQ + 1
		hN = hQ
		hO = hP
		goto cy
	}
	cw = hP
ag:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+34)))
	hR = cw & 255
	hS = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(cu+cw&15)+64)))
	hU = hS + hT*12
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(hU)+7)))
	if hR != pE {
		goto ah
	}
	pF = *(*int32)(unsafe.Add(a, uint32(hU)))
	dR = ae
	dS = pF
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dT == hV {
		goto cA
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[61]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[61]))))
	if pG != pH {
		goto ah
	}
cB:
	hW = 1
	dR = dR + hW
	dS = dS + hW
	goto cz
cC:
	aI = R
	bf = k
	cQ = F
	cR = pr
	jF = pt
	jG = pu
	cS = pv
	jH = pw
	goto a3
h:
	eC = 1
	jD = 48
	jE = aE + eC
	si = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jE < si-eC {
		cr = cP
		j = j + jD
		cs = cs + eC
		aE = jE
		a4 = a4 + jD
		goto cw
	}
	goto cC
ae:
	d0 = hH & 32
	if int32(uint32(d0)>>5) != 0 {
		goto cD
	}
	a8 = 2
cE:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+40))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if pZ&8 != 0 {
		goto cF
	}
	if aF == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aF != 0 {
		goto cG
	}
cH:
	r6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	r7 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = b - 1
	r8 = Fn21904(m, k, r6, r7)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = r8
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	sb = sa | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(sb)
	sc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sc | 1073741824
y:
	if cr != 0 {
		be = 1
		goto ai
	}
	jB = 0
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+13)))
	if sd&8 == jB {
		be = jB
		goto ai
	}
	se = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	be = base.B2i32(se != 0)
ai:
	if d0 == 0 {
		goto aj
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	if sf&8 == 0 {
		goto aj
	}
	sg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if sg != 0 {
		goto z
	}
	if be != 0 {
		goto z
	}
	cP = 0
	goto h
i:
	pY = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if pY == 0 {
		goto ae
	}
	f = F
	g = 2
	goto b
cI:
	h7 = a6 + 1
	h8 = int32(*(*int16)(unsafe.Add(a, uint32(ad)+34)))
	if h7 < h8 {
		ct = h8
		a5 = 0
		a6 = h7
		goto af
	}
	goto i
x:
	h6 = a6 + 1
	if h6 < base.I32_extend16_s(cB) {
		ct = cB
		a5 = a7
		a6 = h6
		goto af
	}
	if a7 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a7
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	pX = pW | 10240
	*(*uint16)(unsafe.Add(a, uint32(j)+13)) = uint16(pX)
	goto i
cJ:
	m.StepsLeft = b - 1
	cz = Fn21897(m, k, a5, 0)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if cz == 0 {
		goto cI
	}
	dX = 0
	if ae == dX {
		dZ = dX
		goto ak
	}
	m.StepsLeft = b - 1
	pP = Fn23713(m, ae)
	a = m.M
	b = m.StepsLeft
	dY = pP + 1
	mi = base.I64_extend_i32_u(dY)
	h5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h5 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	pS = Fn21363(m, mi)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	cA = pS
cL:
	if cA == 0 {
		dZ = dX
		goto ak
	}
	if dY != 0 {
		goto cM
	}
cN:
	dZ = cA
ak:
	pU = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz+pU<<2))) = dZ
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	cB = pV
	a7 = cz
	goto x
cO:
	if 0 <= cy {
		goto cP
	}
cQ:
	h4 = hL - 1
	if h4 != 0 {
		dP = dP + 48
		hL = h4
		goto cx
	}
	cB = ct
	a7 = a5
	goto x
A:
	goto cO
ah:
	hX = 1
	hY = base.I32_extend16_s(pD)
	if hY <= hX {
		goto cR
	}
	hZ = hY
cS:
	cx = 0
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = hS + cx*12
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+7)))
	if pI != hR {
		goto al
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(h0)))
	dU = ae
	dV = pJ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if dW == h1 {
		goto cV
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[61]))))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+uint32(_consts[61]))))
	if pK != pL {
		goto al
	}
cW:
	h2 = 1
	dU = dU + h2
	dV = dV + h2
	goto cU
cA:
	if dT != 0 {
		goto cB
	}
	cy = hT
	goto A
cR:
	hZ = hX
	goto cS
cX:
	cy = -1
	goto A
al:
	h3 = cx + 1
	if h3 != hZ {
		cx = h3
		goto cT
	}
	goto cX
cV:
	if dW != 0 {
		goto cW
	}
	cy = cx
	goto A
cP:
	pM = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM+cy*12)+10)))
	if pN&2 == 0 {
		goto cJ
	}
	goto cQ
cK:
	m.StepsLeft = b - 1
	pQ = Fn21377(m, h5, mi)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	cA = pQ
	goto cL
cM:
	base.MemoryCopy(m, cA, ae, dY)
	goto cN
cD:
	a8 = 1
	goto cE
cF:
	p0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if p0 <= 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = ps + aE*48
	d2 = 0
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aF+4+d2<<2)))
	cC = 0
	if l == cC {
		cD = cC
		goto am
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h9 == 0 {
		cD = cC
		goto am
	}
	d3 = l + 1
	ia = h9
	ib = cC
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(ia&255)+uint32(_consts[61]))))
	ic = p1 + ib
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if id != 0 {
		d3 = d3 + 1
		ia = id
		ib = ic
		goto cZ
	}
	cD = ic
am:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+34)))
	ie = cD & 255
	ig = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ad+cD&15)+64)))
	ii = ig + ih*12
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+7)))
	if ie != p3 {
		goto an
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ii)))
	d4 = l
	d5 = p4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d6 == ij {
		goto c1
	}
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[61]))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[61]))))
	if p5 != p6 {
		goto an
	}
c2:
	ik = 1
	d4 = d4 + ik
	d5 = d5 + ik
	goto c0
c3:
	f = F
	g = 2
	goto b
j:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qE&64 != 0 {
		goto c4
	}
c5:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+20)))
	if qK&64 == 0 {
		goto ao
	}
	qL = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if qL != 0 {
		goto ao
	}
	qM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = qM | 2097152
	if uint32(aE) <= uint32(cF) {
		aq = h
		goto d
	}
	eh = cF
	aH = h
	O = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	ei = eh
	H = dO + eh*48
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = H - -64
	cK = *(*int32)(unsafe.Add(a, uint32(iR)))
	cL = 0
	if l == cL {
		cM = cL
		goto ap
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iS == 0 {
		cM = cL
		goto ap
	}
	ej = l + 1
	iT = iS
	iU = cL
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(iT&255)+uint32(_consts[61]))))
	iV = qO + iU
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if iW != 0 {
		ej = ej + 1
		iT = iW
		iU = iV
		goto c8
	}
	cM = iV
ap:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+34)))
	iX = cM & 255
	iY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cM&15)+64)))
	i0 = iY + iZ*12
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+7)))
	if iX != qQ {
		goto aq
	}
	qR = *(*int32)(unsafe.Add(a, uint32(i0)))
	ek = l
	el = qR
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if em == i1 {
		goto da
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[61]))))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(i1)+uint32(_consts[61]))))
	if qS != qT {
		goto aq
	}
db:
	i2 = 1
	ek = ek + i2
	el = el + i2
	goto c9
dc:
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(G)
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+28)))
	if qB&96 == 0 {
		goto ar
	}
	qC = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC+G*12)+10)))
	if qD&96 == 0 {
		goto ar
	}
	gy = -1
	mj = int64(*(*int16)(unsafe.Add(a, uint32(a9)+34)))
	if 63 < mj {
		goto dd
	}
	mk = gy<<(uint(mj)%64) ^ gy
de:
	*(*int64)(unsafe.Add(a, uint32(N))) = mk
	goto j
df:
	if 0 <= S {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = l
	m.StepsLeft = b - 1
	Fn21414(m, k, 8504495, F - -64)
	a = m.M
	b = m.StepsLeft
	qA = m.ExcPending
	if qA != 0 {
		goto a
	}
	f = F
	g = 2
	goto b
B:
	goto df
an:
	il = 1
	im = base.I32_extend16_s(p2)
	if im <= il {
		goto di
	}
	in = im
dj:
	cE = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = ig + cE*12
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(io)+7)))
	if p7 != ie {
		goto as
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(io)))
	d7 = l
	d8 = p8
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d9 == ip {
		goto dm
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[61]))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+uint32(_consts[61]))))
	if p9 != qa {
		goto as
	}
dn:
	iq = 1
	d7 = d7 + iq
	d8 = d8 + iq
	goto dl
c1:
	if d6 != 0 {
		goto c2
	}
	S = ih
	goto B
di:
	in = il
	goto dj
do:
	S = -1
	goto B
as:
	ir = cE + 1
	if ir != in {
		cE = ir
		goto dk
	}
	goto do
dm:
	if d9 != 0 {
		goto dn
	}
	S = cE
	goto B
dg:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(j)+13)))
	N = pq
	cF = 0
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = N - 16
	cG = *(*int32)(unsafe.Add(a, uint32(is)))
	cH = 0
	if l == cH {
		cI = cH
		goto at
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if it == 0 {
		cI = cH
		goto at
	}
	ea = l + 1
	iu = it
	iv = cH
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(iu&255)+uint32(_consts[61]))))
	iw = qc + iv
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if ix != 0 {
		ea = ea + 1
		iu = ix
		iv = iw
		goto dq
	}
	cI = iw
at:
	qd = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+34)))
	iy = cI & 255
	iz = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cI&15)+64)))
	iB = iz + iA*12
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+7)))
	if iy != qe {
		goto au
	}
	qf = *(*int32)(unsafe.Add(a, uint32(iB)))
	eb = l
	ec = qf
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if ed == iC {
		goto ds
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[61]))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+uint32(_consts[61]))))
	if qg != qh {
		goto au
	}
dt:
	iD = 1
	eb = eb + iD
	ec = ec + iD
	goto dr
av:
	iN = cF + 1
	if cs != iN {
		N = N + 48
		cF = iN
		goto dp
	}
	goto dh
du:
	if G < 0 {
		goto av
	}
	if qb&8192 != 0 {
		goto dv
	}
dw:
	iL = N - 11
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if qo&64 != 0 {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	h = Fn21377(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	a9 = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a9
	qv = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(qv)
	qw = 168
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qw)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	qx = *(*int32)(unsafe.Add(a, uint32(N-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = qx
	qy = int32(*(*int16)(unsafe.Add(a, uint32(a9)+32)))
	if G != qy {
		goto dc
	}
	qz = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(qz)
	goto j
C:
	goto du
au:
	iE = 1
	iF = base.I32_extend16_s(qd)
	if iF <= iE {
		goto dz
	}
	iG = iF
dA:
	cJ = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = iz + cJ*12
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+7)))
	if qi != iy {
		goto aw
	}
	qj = *(*int32)(unsafe.Add(a, uint32(iH)))
	ee = l
	ef = qj
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if eg == iI {
		goto dD
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[61]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[61]))))
	if qk != ql {
		goto aw
	}
dE:
	iJ = 1
	ee = ee + iJ
	ef = ef + iJ
	goto dC
ds:
	if ed != 0 {
		goto dt
	}
	G = iA
	goto C
dz:
	iG = iE
	goto dA
dF:
	G = -1
	goto C
aw:
	iK = cJ + 1
	if iK != iG {
		cJ = iK
		goto dB
	}
	goto dF
dD:
	if eg != 0 {
		goto dE
	}
	G = cJ
	goto C
dv:
	qm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm+G*12)+10)))
	if qn&2 != 0 {
		goto av
	}
	goto dw
dx:
	qp = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+20))
	iM = qr + G<<4 + 17
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	qt = qs | 64
	*(*uint16)(unsafe.Add(a, uint32(iM))) = uint16(qt)
	goto dy
ar:
	vd = *(*int64)(unsafe.Add(a, uint32(N)))
	iO = 63
	if uint32(iO) <= uint32(G) {
		goto dG
	}
	iP = G
dH:
	*(*int64)(unsafe.Add(a, uint32(N))) = vd | int64(1)<<(uint(base.I64_extend_i32_u(iP))%64)
	goto j
dd:
	mk = gy
	goto de
dG:
	iP = iO
	goto dH
c4:
	qF = *(*int32)(unsafe.Add(a, uint32(N+20)))
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+20))
	iQ = qH + G<<4 + 17
	qI = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	qJ = qI | 64
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(qJ)
	goto c5
d:
	m.StepsLeft = b - 1
	p = Fn21377(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if p == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	bc = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bc
	rG = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+34)) = uint16(rG)
	rH = 168
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(rH)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	rI = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = rI
	rJ = int32(*(*int16)(unsafe.Add(a, uint32(bc)+32)))
	if rJ == S {
		goto dI
	}
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(S)
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+28)))
	if rL&96 == 0 {
		goto ax
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM+S*12)+10)))
	if rN&96 == 0 {
		goto ax
	}
	gA = -1
	mn = int64(*(*int16)(unsafe.Add(a, uint32(bc)+34)))
	if 63 < mn {
		goto dJ
	}
	mo = gA<<(uint(mn)%64) ^ gA
dK:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = mo
D:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if rO&64 != 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	bd = Fn21867(m, k, 54, aq, p)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if bd != 0 {
		goto dN
	}
dO:
	rX = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	rY = Fn21904(m, k, rX, bd)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = rY
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if r0 == 0 {
		goto dP
	}
	goto c3
E:
	if T == 0 {
		aq = bb
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	rz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if rz <= ew {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ew + 1
	ex = T + ew<<4
	*(*int32)(unsafe.Add(a, uint32(ex+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ex+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ex+8))) = bb
	jp = T
dR:
	jq = 0
	m.StepsLeft = b - 1
	ey = Fn21901(m, k, jp, 44662360, jq)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if ey == 0 {
		aq = jq
		goto d
	}
	rE = 88
	*(*uint8)(unsafe.Add(a, uint32(ey)+1)) = uint8(rE)
	aq = ey
	goto d
ao:
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+60)))
	if rw&8 == 0 {
		aq = h
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if rx != 0 {
		aq = h
		goto d
	}
	ry = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ry | 2097152
	aq = h
	goto d
dS:
	bb = aH
	T = O
	goto E
ay:
	jo = ei + 1
	if aE != jo {
		ei = jo
		H = H + 48
		goto c7
	}
	goto dS
dT:
	if I < 0 {
		goto ay
	}
	if qN&8192 != 0 {
		goto dU
	}
dV:
	ja = H + 69
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	if jb&16384 != 0 {
		goto dW
	}
	jd = jb
dX:
	if jd&2048 == 0 {
		goto F
	}
	je = *(*int32)(unsafe.Add(a, uint32(H+96)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf <= 0 {
		goto F
	}
	jg = ei + 1
	eq = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(je+4+eq<<2)))
	er = q6
	es = l
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if et == jh {
		goto d0
	}
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[61]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+uint32(_consts[61]))))
	if ra != rb {
		goto d1
	}
d2:
	ji = 1
	er = er + ji
	es = es + ji
	goto dZ
G:
	goto dT
aq:
	i3 = 1
	i4 = base.I32_extend16_s(qP)
	if i4 <= i3 {
		goto d3
	}
	i5 = i4
d4:
	cN = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = iY + cN*12
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+7)))
	if qU != iX {
		goto az
	}
	qV = *(*int32)(unsafe.Add(a, uint32(i6)))
	en = l
	eo = qV
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if ep == i7 {
		goto d7
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[61]))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[61]))))
	if qW != qX {
		goto az
	}
d8:
	i8 = 1
	en = en + i8
	eo = eo + i8
	goto d6
da:
	if em != 0 {
		goto db
	}
	I = iZ
	goto G
d3:
	i5 = i3
	goto d4
d9:
	I = -1
	goto G
az:
	i9 = cN + 1
	if i9 != i5 {
		cN = i9
		goto d5
	}
	goto d9
d7:
	if ep != 0 {
		goto d8
	}
	I = cN
	goto G
dU:
	qY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(qY+I*12)+10)))
	if qZ&2 != 0 {
		goto ay
	}
	goto dV
H:
	m.StepsLeft = b - 1
	o = Fn21377(m, d1, 52)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if o == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	ba = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = ba
	ri = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+34)) = uint16(ri)
	rj = 168
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(rj)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1
	rk = *(*int32)(unsafe.Add(a, uint32(H+72)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = rk
	rl = int32(*(*int16)(unsafe.Add(a, uint32(ba)+32)))
	if rl == I {
		goto ea
	}
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(I)
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+28)))
	if rn&96 == 0 {
		goto aA
	}
	ro = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+I*12)+10)))
	if rp&96 == 0 {
		goto aA
	}
	gz = -1
	ml = int64(*(*int16)(unsafe.Add(a, uint32(ba)+34)))
	if 63 < ml {
		goto eb
	}
	mm = gz<<(uint(ml)%64) ^ gz
ec:
	*(*int64)(unsafe.Add(a, uint32(H+80))) = mm
I:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(H+70))))
	if rq&64 != 0 {
		goto ed
	}
ee:
	if jg < aE {
		eh = jg
		aH = o
		O = cO
		goto c6
	}
	bb = o
	T = cO
	goto E
ef:
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	rd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if rd <= eu {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eu + 1
	ev = O + eu<<4
	*(*int32)(unsafe.Add(a, uint32(ev+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ev+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ev+8))) = aH
	cO = O
	goto H
F:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = l
	m.StepsLeft = b - 1
	Fn21414(m, k, 8988188, F+80)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	bb = aH
	T = O
	goto E
dW:
	q0 = *(*int32)(unsafe.Add(a, uint32(H+100)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+20))
	jc = q2 + I<<4 + 17
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(jc))))
	q4 = q3 | 64
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(q4)
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	jd = q5
	goto dX
d1:
	jj = eq + 1
	if jj != jf {
		eq = jj
		goto dY
	}
	goto F
d0:
	if et != 0 {
		goto d2
	}
	if O != 0 {
		goto ef
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	q8 = Fn21889(m, q7, aH)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	cO = q8
	goto H
eg:
	re = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rf = Fn21958(m, re, O, aH)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	cO = rf
	goto H
ea:
	rm = 65535
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(rm)
	goto I
aA:
	jk = H + 80
	ve = *(*int64)(unsafe.Add(a, uint32(jk)))
	jl = 63
	if jl <= I {
		goto eh
	}
	jm = I
ei:
	*(*int64)(unsafe.Add(a, uint32(jk))) = ve | int64(1)<<(uint(base.I64_extend_i32_u(jm))%64)
	goto I
eb:
	mm = gz
	goto ec
eh:
	jm = jl
	goto ei
ed:
	rr = *(*int32)(unsafe.Add(a, uint32(H+100)))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+20))
	jn = rt + I<<4 + 17
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(jn))))
	rv = ru | 64
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(rv)
	goto ee
dQ:
	rA = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	rB = Fn21958(m, rA, T, bb)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	jp = rB
	goto dR
dI:
	rK = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+32)) = uint16(rK)
	goto D
ax:
	vf = *(*int64)(unsafe.Add(a, uint32(aG)+72))
	jr = 63
	if jr <= S {
		goto ej
	}
	js = S
ek:
	*(*int64)(unsafe.Add(a, uint32(aG)+72)) = vf | int64(1)<<(uint(base.I64_extend_i32_u(js))%64)
	goto D
dJ:
	mo = gA
	goto dK
ej:
	js = jr
	goto ek
dL:
	rP = *(*int32)(unsafe.Add(a, uint32(j)+44))
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+20))
	jt = rR + S<<4 + 17
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
	rT = rS | 64
	*(*uint16)(unsafe.Add(a, uint32(jt))) = uint16(rT)
	goto dM
dN:
	rV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(bd)+36)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = rW | a8
	goto dO
dP:
	ju = d2 + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if r1 <= ju {
		goto y
	}
	d2 = ju
	goto cY
cG:
	af = aF
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = ez
	jv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = jv | a8
	if jv&4096 != 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if eA == 0 {
		goto J
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if r2 <= 0 {
		goto J
	}
	jw = eA
	eB = 8
	jx = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(jw+eB)))
	m.StepsLeft = b - 1
	Fn22019(m, r3, ez, a8)
	a = m.M
	b = m.StepsLeft
	jy = jx + 1
	jz = *(*int32)(unsafe.Add(a, uint32(af)+20))
	r4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if jy < r4 {
		jw = jz
		eB = eB + 16
		jx = jy
		goto em
	}
J:
	r5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	Fn22019(m, r5, ez, a8)
	a = m.M
	b = m.StepsLeft
	jA = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if jA != 0 {
		af = jA
		goto el
	}
	goto cH
aB:
	cP = be
	goto h
z:
	sh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = sh | 1073741824
	goto aB
aj:
	jC = 0
	if base.B2i32(d0 == jC)|base.B2i32(be == jC) != 0 {
		goto aB
	}
	goto z
a4:
	sj = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	db = aI
	gv = bf
	dc = sj
	aR = cQ
	gw = cR
	gx = 0
	goto X
W:
	so = *(*int32)(unsafe.Add(a, uint32(bf)))
	vg = *(*int64)(unsafe.Add(a, uint32(so)+32))
	jO = 0
	bg = aI
	ar = bf
	P = jO
	bh = cQ
	aJ = jO
	bi = cR
	bj = eE
	bk = jF & 2048
	aK = jG
	aL = jJ
	bl = cS
	aM = jH
	b8 = vg & 68
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aL + aJ<<4
	U = *(*int32)(unsafe.Add(a, uint32(aN)))
	cT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if jP != 180 {
		goto eo
	}
	jR = U
	eG = 0
ep:
	jS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < jS {
		goto eq
	}
	gf = bg
	bZ = ar
	gg = P
	b0 = bh
	gh = eG
	gi = aJ
	gj = bi
	gk = bj
	gl = bk
	gm = aK
	gn = aL
	gp = bl
	gq = cT
	gr = aM
	gD = b8
er:
	if gh != 0 {
		goto es
	}
	m.StepsLeft = b - 1
	Fn21414(m, bZ, 8774184, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
k:
	mb = b2 | b6
	mc = b1 + 1
	u5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if mc < u5 {
		bg = aw
		ar = aP
		P = ax
		bh = aQ
		aJ = mc
		bi = ay
		bj = mb
		bk = b3
		aK = b4
		aL = b5
		bl = az
		aM = b7
		b8 = cb
		goto en
	}
	m.StepsLeft = b - 1
	Fn21535(m, ay, az)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = ax
	db = aw
	gv = aP
	dc = ax
	aR = aQ
	gw = ay
	gx = mb
	goto X
a6:
	if jL != 180 {
		goto a7
	}
	goto W
aC:
	if P == 0 {
		goto et
	}
	gs = *(*int32)(unsafe.Add(a, uint32(P)))
	uW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gs < uW {
		goto eu
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uY = Fn21958(m, uX, P, U)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	gt = uY
ev:
	if gt != 0 {
		da = gt
		goto aD
	}
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = l6
	aw = bg
	aP = ar
	ax = l6
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eo:
	if jP != 142 {
		goto aC
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if sp != 180 {
		goto aC
	}
	sq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+8))
	jR = jQ
	eG = sr
	goto ep
eq:
	ss = *(*int32)(unsafe.Add(a, uint32(jR)+36))
	jT = 0
	bm = jT
	bn = bg
	as = ar
	jU = jS
	Q = aM
	at = P
	au = bh
	cU = U
	ag = eG
	bo = aJ
	V = bi
	bp = jT
	bq = bj
	ah = bk
	br = aK
	bs = ss
	bt = aL
	bu = bl
	bv = cT
	bw = aM
	b9 = b8
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jV == 0 {
		goto ex
	}
	eH = jV
ey:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(V)+83)))
	if su == 0 {
		goto ez
	}
	f2 = bn
	f3 = as
	f4 = at
	f5 = au
	l4 = ag
	f6 = bo
	f7 = V
	l5 = bp
	f8 = bq
	f9 = ah
	ga = br
	gb = bt
	gc = bu
	gd = bv
	ge = bw
	gC = b9
eA:
	if l5 != 0 {
		aw = f2
		aP = f3
		ax = f4
		aQ = f5
		b1 = f6
		ay = f7
		b2 = f8
		b3 = f9
		b4 = ga
		b5 = gb
		az = gc
		b6 = gd
		b7 = ge
		cb = gC
		goto k
	}
	gf = f2
	bZ = f3
	gg = f4
	b0 = f5
	gh = l4
	gi = f6
	gj = f7
	gk = f8
	gl = f9
	gm = ga
	gn = gb
	gp = gc
	gq = gd
	gr = ge
	gD = gC
	goto er
ex:
	st = *(*int32)(unsafe.Add(a, uint32(bx)))
	eH = st
	goto ey
ez:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+14)))
	if sv&64 != 0 {
		goto eB
	}
	if ag == 0 {
		goto aE
	}
	eI = eH
	eJ = ag
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if eK == jW {
		goto eD
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[61]))))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+uint32(_consts[61]))))
	if sz != sA {
		goto eE
	}
eF:
	jX = 1
	eI = eI + jX
	eJ = eJ + jX
	goto eC
l:
	l3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bY < l3 {
		bm = bY
		bn = bK
		as = bL
		jU = l3
		Q = c7 + 48
		at = bM
		au = bN
		cU = c8
		ag = bO
		bo = bP
		V = bQ
		bp = bR
		bq = bS
		ah = bT
		br = aO
		bs = c9
		bt = bU
		bu = bV
		bv = bW
		bw = bX
		b9 = ca
		goto ew
	}
	f2 = bK
	f3 = bL
	f4 = bM
	f5 = bN
	l4 = bO
	f6 = bP
	f7 = bQ
	l5 = bR
	f8 = bS
	f9 = bT
	ga = aO
	gb = bU
	gc = bV
	gd = bW
	ge = bX
	gC = ca
	goto eA
K:
	j0 = 0
	eP = bm + 1
	if jU <= eP {
		bA = at
		bB = j0
		goto L
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+62)))
	j1 = 0
	if base.B2i32(sE&8 == j1)|base.B2i32(ah == j1) != 0 {
		bA = at
		bB = j0
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	sF = *(*int32)(unsafe.Add(a, uint32(by)))
	if sF <= 0 {
		bA = at
		bB = by
		goto L
	}
	eQ = by + 4
	j2 = 0
	ai = at
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if cV != 0 {
		goto eH
	}
	bz = 0
eI:
	m.StepsLeft = b - 1
	q = Fn21377(m, V, base.I64_extend_i32_u(bz+53))
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if q != 0 {
		goto eJ
	}
eK:
	if ai == 0 {
		goto eL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	sO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if eS < sO {
		goto eM
	}
	sP = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sQ = Fn21958(m, sP, ai, q)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	eT = sQ
eN:
	if eT != 0 {
		cW = eT
		goto aF
	}
	eV = 0
eO:
	j6 = j2 + 1
	sX = *(*int32)(unsafe.Add(a, uint32(by)))
	if j6 < sX {
		eQ = eQ + 4
		j2 = j6
		ai = eV
		goto eG
	}
	bA = eV
	bB = by
L:
	sY = int32(*(*int16)(unsafe.Add(a, uint32(bx)+34)))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+29)))
	eW = 0
	j7 = sY + base.B2i32(sZ&2 == eW)&base.B2i32(ah != eW)
	if j7 <= eW {
		bK = bn
		bL = as
		c7 = Q
		bM = bA
		bN = au
		c8 = cU
		bO = ag
		bP = bo
		bQ = V
		bR = bp
		bS = bq
		bT = ah
		aO = br
		c9 = bs
		bU = bt
		bV = bu
		bW = bv
		bX = bw
		ca = b9
		bY = eP
		goto l
	}
	eX = 0
	eY = bn
	J = as
	aj = Q
	r = bA
	W = au
	eZ = cU
	cX = eN
	X = eX
	bC = eH
	av = ag
	A = bx
	j8 = bo
	K = V
	ak = bp
	s0 = j7
	s1 = base.B2i32(ag|ah == eX) & base.B2i32(bm != eX)
	j9 = bq
	bD = ah
	ka = bB
	s2 = bB + 4
	s3 = bm ^ -1
	cY = eO
	kb = eP
	e0 = br
	e1 = bs
	kc = bt
	kd = bu
	ke = bv
	kf = bw
	gB = b9
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if s4 == X {
		goto eQ
	}
	tz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lb = tz + X*12
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if cX == 0 {
		goto aG
	}
	ld = cX + X<<4
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(ld)+17)))
	le = 3
	lf = tA & le
	if lf == le {
		v = r
		w = ak
		goto c
	}
	if av == 0 {
		goto aG
	}
	if lf != 2 {
		v = r
		w = ak
		goto c
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	bE = tB + 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bE-1))))
	lh = 0
	if base.B2i32(lg == lh)|base.B2i32(lg == 46) == lh {
		goto eS
	}
	bF = 0
	fw = 1
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(bE+bF))))
	lj = 0
	if base.B2i32(li == lj)|base.B2i32(li == 46) == lj {
		goto eU
	}
	if bF == 0 {
		goto aH
	}
	ll = fw
	c2 = 0
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = av + c2
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(bE+c2))))
	if ln == 0 {
		goto eW
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ln)+uint32(_consts[61]))))
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(tC)+uint32(_consts[61]))))
	if lo != lp {
		lr = lp
		ls = lo
		goto aI
	}
	fx = 1
	lq = ll - fx
	if uint32(fx) < uint32(lq) {
		ll = lq
		c2 = c2 + fx
		goto eV
	}
aH:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(bF+av))))
	if tF != 0 {
		v = r
		w = ak
		goto c
	}
aG:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+6)))
	lt = 2
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+10)))
	if lu&lt != 0 {
		goto eX
	}
	lv = 1
eY:
	if lv == 0 {
		v = r
		w = ak
		goto c
	}
	if base.B2i32(lu&1024 == 0)|av != 0 {
		s = lc
		goto m
	}
	if bD == 0 {
		v = r
		w = ak
		goto c
	}
	s = lc
m:
	if s1 == 0 {
		goto n
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if tH&8 == 0 {
		goto n
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	if lx <= 0 {
		goto n
	}
	fy = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(lw+4+fy<<2)))
	fz = tI
	fA = s
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if fB == ly {
		goto e1
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[61]))))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+uint32(_consts[61]))))
	if tJ != tK {
		goto e2
	}
e3:
	lz = 1
	fz = fz + lz
	fA = fA + lz
	goto e0
eB:
	sw = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+20))
	eN = sy
	eO = 0
	goto K
aE:
	eL = 0
	jY = *(*int32)(unsafe.Add(a, uint32(bx)+60))
	if jY == eL {
		eN = eL
		eO = 8966902
		goto K
	}
	sB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eM = sB + 12
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = *(*int32)(unsafe.Add(a, uint32(eM)))
	jZ = eM + 16
	if sC != jY {
		eM = jZ
		goto e4
	}
	sD = *(*int32)(unsafe.Add(a, uint32(jZ-28)))
	eN = eL
	eO = sD
	goto K
eE:
	bK = bn
	bL = as
	c7 = Q
	bM = at
	bN = au
	c8 = cU
	bO = ag
	bP = bo
	bQ = V
	bR = bp
	bS = bq
	bT = ah
	aO = br
	c9 = bs
	bU = bt
	bV = bu
	bW = bv
	bX = bw
	ca = b9
	bY = bm + 1
	goto l
eD:
	if eK != 0 {
		goto eF
	}
	goto aE
eH:
	m.StepsLeft = b - 1
	sG = Fn23713(m, cV)
	a = m.M
	b = m.StepsLeft
	bz = sG & 1073741823
	goto eI
eJ:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(q))) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aV
	sI = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(sI)
	sJ = 60
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(sJ)
	eR = q + 52
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eR
	if bz != 0 {
		goto e5
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1
	sK = 0
	*(*uint8)(unsafe.Add(a, uint32(eR+bz))) = uint8(sK)
	goto eK
e5:
	base.MemoryCopy(m, eR, cV, bz)
	goto e6
aF:
	sS = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(au)+48)) = cV
	j3 = 4
	j4 = cW + sS<<(uint(j3)%32)
	m.StepsLeft = b - 1
	sT = Fn21513(m, V, 8514244, au+48)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j4-j3))) = sT
	j5 = j4 + 1
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(j5))))
	sW = sV&65404 | 130
	*(*uint16)(unsafe.Add(a, uint32(j5))) = uint16(sW)
	eV = cW
	goto eO
eM:
	*(*int32)(unsafe.Add(a, uint32(ai))) = eS + 1
	eU = ai + eS<<4
	*(*int32)(unsafe.Add(a, uint32(eU+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(eU+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(eU+8))) = q
	cW = ai
	goto aF
eL:
	sL = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	sM = Fn21889(m, sL, q)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	eT = sM
	goto eN
e7:
	bK = eY
	bL = J
	c7 = aj
	bM = v
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = w
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
c:
	l2 = X + 1
	if l2 != s0 {
		r = v
		X = l2
		ak = w
		goto eP
	}
	goto e7
eQ:
	e2 = 8808811
	kg = 0
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if kh == 0 {
		e4 = kg
		goto e8
	}
	e3 = 8808812
	ki = kh
	kj = kg
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(ki&255)+uint32(_consts[61]))))
	kk = s5 + kj
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if kl != 0 {
		e3 = e3 + 1
		ki = kl
		kj = kk
		goto e9
	}
	e4 = kk
e8:
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	km = e4 & 255
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(A+e4&15)+64)))
	kp = kn + ko*12
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(kp)+7)))
	if km != s7 {
		goto aJ
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(kp)))
	e5 = e2
	e6 = s8
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if e7 == kq {
		goto fb
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[61]))))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[61]))))
	if s9 != ta {
		goto aJ
	}
fc:
	kr = 1
	e5 = e5 + kr
	e6 = e6 + kr
	goto fa
fd:
	if fb < 0 {
		s = e2
		goto m
	}
	fc = 8882694
	kz = 0
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if kA == 0 {
		fe = kz
		goto fe
	}
	fd = 8882695
	kB = kA
	kC = kz
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(kB&255)+uint32(_consts[61]))))
	kD = tf + kC
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if kE != 0 {
		fd = fd + 1
		kB = kE
		kC = kD
		goto ff
	}
	fe = kD
fe:
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kF = fe & 255
	kG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(A+fe&15)+64)))
	kI = kG + kH*12
	th = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+7)))
	if kF != th {
		goto aK
	}
	ti = *(*int32)(unsafe.Add(a, uint32(kI)))
	ff = fc
	fg = ti
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if fh == kJ {
		goto fh
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[61]))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+uint32(_consts[61]))))
	if tj != tk {
		goto aK
	}
fi:
	kK = 1
	ff = ff + kK
	fg = fg + kK
	goto fg
M:
	goto fd
aJ:
	ks = 1
	kt = base.I32_extend16_s(s6)
	if kt <= ks {
		goto fj
	}
	ku = kt
fk:
	cZ = 0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = kn + cZ*12
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+7)))
	if tb != km {
		goto aL
	}
	tc = *(*int32)(unsafe.Add(a, uint32(kv)))
	e8 = e2
	e9 = tc
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	if fa == kw {
		goto fn
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[61]))))
	te = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+uint32(_consts[61]))))
	if td != te {
		goto aL
	}
fo:
	kx = 1
	e8 = e8 + kx
	e9 = e9 + kx
	goto fm
fb:
	if e7 != 0 {
		goto fc
	}
	fb = ko
	goto M
fj:
	ku = ks
	goto fk
fp:
	fb = -1
	goto M
aL:
	ky = cZ + 1
	if ky != ku {
		cZ = ky
		goto fl
	}
	goto fp
fn:
	if fa != 0 {
		goto fo
	}
	fb = cZ
	goto M
fq:
	if fl < 0 {
		s = fc
		goto m
	}
	fm = 8882787
	kS = 0
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if kT == 0 {
		fo = kS
		goto fr
	}
	fn = 8882788
	kU = kT
	kV = kS
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(kU&255)+uint32(_consts[61]))))
	kW = tp + kV
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if kX != 0 {
		fn = fn + 1
		kU = kX
		kV = kW
		goto fs
	}
	fo = kW
fr:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(A)+34)))
	kY = fo & 255
	kZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+fo&15)+64)))
	k1 = kZ + k0*12
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+7)))
	if kY != tr {
		goto aM
	}
	ts = *(*int32)(unsafe.Add(a, uint32(k1)))
	fp = fm
	fq = ts
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if fr == k2 {
		goto fu
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[61]))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(k2)+uint32(_consts[61]))))
	if tt != tu {
		goto aM
	}
fv:
	k3 = 1
	fp = fp + k3
	fq = fq + k3
	goto ft
N:
	goto fq
aK:
	kL = 1
	kM = base.I32_extend16_s(tg)
	if kM <= kL {
		goto fw
	}
	kN = kM
fx:
	c0 = 0
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = kG + c0*12
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+7)))
	if tl != kF {
		goto aN
	}
	tm = *(*int32)(unsafe.Add(a, uint32(kO)))
	fi = fc
	fj = tm
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fk == kP {
		goto fA
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[61]))))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+uint32(_consts[61]))))
	if tn != to {
		goto aN
	}
fB:
	kQ = 1
	fi = fi + kQ
	fj = fj + kQ
	goto fz
fh:
	if fh != 0 {
		goto fi
	}
	fl = kH
	goto N
fw:
	kN = kL
	goto fx
fC:
	fl = -1
	goto N
aN:
	kR = c0 + 1
	if kR != kN {
		c0 = kR
		goto fy
	}
	goto fC
fA:
	if fk != 0 {
		goto fB
	}
	fl = c0
	goto N
fD:
	if fv < 0 {
		s = fm
		goto m
	}
	v = r
	w = ak
	goto c
O:
	goto fD
aM:
	k4 = 1
	k5 = base.I32_extend16_s(tq)
	if k5 <= k4 {
		goto fE
	}
	k6 = k5
fF:
	c1 = 0
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = kZ + c1*12
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+7)))
	if tv != kY {
		goto aO
	}
	tw = *(*int32)(unsafe.Add(a, uint32(k7)))
	fs = fm
	ft = tw
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	if fu == k8 {
		goto fI
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[61]))))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[61]))))
	if tx != ty {
		goto aO
	}
fJ:
	k9 = 1
	fs = fs + k9
	ft = ft + k9
	goto fH
fu:
	if fr != 0 {
		goto fv
	}
	fv = k0
	goto O
fE:
	k6 = k4
	goto fF
fK:
	fv = -1
	goto O
aO:
	la = c1 + 1
	if la != k6 {
		c1 = la
		goto fG
	}
	goto fK
fI:
	if fu != 0 {
		goto fJ
	}
	fv = c1
	goto O
eS:
	bE = bE + 1
	goto eR
eU:
	lk = 1
	bF = bF + lk
	fw = fw + lk
	goto eT
aI:
	if ls != lr&255 {
		v = r
		w = ak
		goto c
	}
	goto aH
eW:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(tD)+uint32(_consts[61]))))
	lr = tE
	ls = 0
	goto aI
eX:
	lv = tG & lt
	goto eY
n:
	if s != 0 {
		goto fL
	}
	bG = 0
fM:
	m.StepsLeft = b - 1
	t = Fn21377(m, K, base.I64_extend_i32_u(bG+53))
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if t != 0 {
		goto fN
	}
fO:
	lB = *(*int32)(unsafe.Add(a, uint32(e0)))
	if lB < 2 {
		goto aP
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+12)))
	if bD|(base.B2i32(tQ&64 == 0)|av) != 0 {
		goto o
	}
	lC = lB + s3
	if lC <= 0 {
		goto o
	}
	fD = lC
	c3 = aj
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+62)))
	if tR&8 == 0 {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	if fE == 0 {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(fE)))
	if lD <= 0 {
		goto p
	}
	fF = 0
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = *(*int32)(unsafe.Add(a, uint32(fE+4+fF<<2)))
	fG = tS
	fH = s
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if fI == lE {
		goto fS
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+uint32(_consts[61]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+uint32(_consts[61]))))
	if tT != tU {
		goto fT
	}
fU:
	lF = 1
	fG = fG + lF
	fH = fH + lF
	goto fR
e2:
	lA = fy + 1
	if lA != lx {
		fy = lA
		goto eZ
	}
	goto n
e1:
	if fB != 0 {
		goto e3
	}
	v = r
	w = 1
	goto c
fL:
	m.StepsLeft = b - 1
	tL = Fn23713(m, s)
	a = m.M
	b = m.StepsLeft
	bG = tL & 1073741823
	goto fM
fN:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aW
	*(*int64)(unsafe.Add(a, uint32(t))) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aW
	tN = 65535
	*(*uint16)(unsafe.Add(a, uint32(t)+34)) = uint16(tN)
	tO = 60
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(tO)
	fC = t + 52
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fC
	if bG != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1
	tP = 0
	*(*uint8)(unsafe.Add(a, uint32(fC+bG))) = uint8(tP)
	goto fO
fV:
	base.MemoryCopy(m, fC, s, bG)
	goto fW
P:
	if al == 0 {
		goto aQ
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ub&3 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = e1
aQ:
	if r == 0 {
		goto fX
	}
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	uf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fL < uf {
		goto fY
	}
	ug = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	uh = Fn21958(m, ug, r, al)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	fM = uh
fZ:
	if fM != 0 {
		Y = fM
		goto aR
	}
	bK = eY
	bL = J
	c7 = aj
	bM = 0
	bN = W
	c8 = eZ
	bO = av
	bP = j8
	bQ = K
	bR = 1
	bS = j9
	bT = bD
	aO = e0
	c9 = e1
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	ca = gB
	bY = kb
	goto l
o:
	if bC != 0 {
		goto f0
	}
	bH = 0
f1:
	m.StepsLeft = b - 1
	u = Fn21377(m, K, base.I64_extend_i32_u(bH+53))
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if u != 0 {
		goto f2
	}
f3:
	m.StepsLeft = b - 1
	lI = Fn21867(m, J, 142, u, t)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(t2) < 2 {
		goto q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	if lJ == 0 {
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(J)+300))
	if lK == 0 {
		goto q
	}
	c4 = lK
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lJ == t3 {
		goto f5
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if lL != 0 {
		c4 = lL
		goto f4
	}
q:
	if cY == 0 {
		al = lI
		goto P
	}
	m.StepsLeft = b - 1
	t4 = Fn23713(m, cY)
	a = m.M
	b = m.StepsLeft
	c5 = t4 & 1073741823
	m.StepsLeft = b - 1
	B = Fn21377(m, K, base.I64_extend_i32_u(c5+53))
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	if B != 0 {
		goto f6
	}
f7:
	m.StepsLeft = b - 1
	t9 = Fn21867(m, J, 142, B, lI)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	al = t9
	goto P
aP:
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(tV) < 2 {
		al = t
		goto P
	}
	goto o
p:
	lH = 1
	if lH < fD {
		fD = fD - lH
		c3 = c3 + 48
		goto fP
	}
	goto o
fT:
	lG = fF + 1
	if lG != lD {
		fF = lG
		goto fQ
	}
	goto p
fS:
	if fI != 0 {
		goto fU
	}
	goto aP
f0:
	m.StepsLeft = b - 1
	tW = Fn23713(m, bC)
	a = m.M
	b = m.StepsLeft
	bH = tW & 1073741823
	goto f1
f2:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(u))) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aX
	tY = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+34)) = uint16(tY)
	tZ = 60
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(tZ)
	fJ = u + 52
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fJ
	if bH != 0 {
		goto f8
	}
f9:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fJ+bH))) = uint8(t0)
	goto f3
f8:
	base.MemoryCopy(m, fJ, bC, bH)
	goto f9
f5:
	*(*int32)(unsafe.Add(a, uint32(c4))) = u
	goto q
f6:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = aY
	*(*int64)(unsafe.Add(a, uint32(B))) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aY
	t6 = 65535
	*(*uint16)(unsafe.Add(a, uint32(B)+34)) = uint16(t6)
	t7 = 60
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(t7)
	fK = B + 52
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fK
	if c5 != 0 {
		goto ga
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	t8 = 0
	*(*uint8)(unsafe.Add(a, uint32(fK+c5))) = uint8(t8)
	goto f7
ga:
	base.MemoryCopy(m, fK, cY, c5)
	goto gb
aR:
	uj = *(*int32)(unsafe.Add(a, uint32(Y)))
	L = Y + uj<<4 - 8
	if bD == 0 {
		goto aS
	}
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if 1 < uint32(uk) {
		goto aS
	}
	if cX != 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = cY
	m.StepsLeft = b - 1
	uq = Fn21513(m, K, 8514049, W+32)
	a = m.M
	b = m.StepsLeft
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	bJ = uq
r:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bJ
	us = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	ut = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if X == ut {
		goto gd
	}
	lM = 2
ge:
	lN = us&-4 | lM
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(lN)
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+14)))
	if uu&8 == 0 {
		goto Q
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	if lP <= 0 {
		goto Q
	}
	fR = 0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(lO+4+fR<<2)))
	fS = uv
	fT = s
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if fU == lQ {
		goto gh
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[61]))))
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[61]))))
	if uw != ux {
		goto gi
	}
gj:
	lR = 1
	fS = fS + lR
	fT = fT + lR
	goto gg
fY:
	*(*int32)(unsafe.Add(a, uint32(r))) = fL + 1
	fN = r + fL<<4
	*(*int32)(unsafe.Add(a, uint32(fN+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(fN+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(fN+8))) = al
	Y = r
	goto aR
fX:
	uc = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ud = Fn21889(m, uc, al)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	fM = ud
	goto fZ
aS:
	if gB == 4 {
		goto gk
	}
	fZ = 0
	if s == fZ {
		f1 = fZ
		goto aT
	}
	m.StepsLeft = b - 1
	uJ = Fn23713(m, s)
	a = m.M
	b = m.StepsLeft
	f0 = uJ + 1
	mq = base.I64_extend_i32_u(f0)
	if K != 0 {
		goto gl
	}
	m.StepsLeft = b - 1
	uM = Fn21363(m, mq)
	a = m.M
	b = m.StepsLeft
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	c6 = uM
gm:
	if c6 == 0 {
		f1 = fZ
		goto aT
	}
	if f0 != 0 {
		goto gn
	}
gp:
	f1 = c6
aT:
	lY = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uO = lY & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uO)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f1
	lZ = 1
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+242)))
	if uint32(uP) < 2 {
		v = Y
		w = lZ
		goto c
	}
	uQ = lY&65276 | 256
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uQ)
	v = Y
	w = lZ
	goto c
gc:
	fO = 0
	fP = *(*int32)(unsafe.Add(a, uint32(cX+X<<4)+12))
	if fP == fO {
		bJ = fO
		goto r
	}
	m.StepsLeft = b - 1
	ul = Fn23713(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = ul + 1
	mp = base.I64_extend_i32_u(fQ)
	if K != 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	uo = Fn21363(m, mp)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	bI = uo
gr:
	if bI == 0 {
		bJ = fO
		goto r
	}
	if fQ == 0 {
		goto gs
	}
	base.MemoryCopy(m, bI, fP, fQ)
	bJ = bI
	goto r
gq:
	m.StepsLeft = b - 1
	um = Fn21377(m, K, mp)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	bI = um
	goto gr
gs:
	bJ = bI
	goto r
gd:
	lM = 3
	goto ge
R:
	uE = lN | 512
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uE)
	v = Y
	w = 1
	goto c
Q:
	if ka == 0 {
		goto S
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ka)))
	if lT <= 0 {
		goto S
	}
	fV = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uy = *(*int32)(unsafe.Add(a, uint32(s2+fV<<2)))
	fW = uy
	fX = s
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if fY == lU {
		goto gv
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[61]))))
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+uint32(_consts[61]))))
	if uz != uA {
		goto gw
	}
gx:
	lV = 1
	fW = fW + lV
	fX = fX + lV
	goto gu
gi:
	lS = fR + 1
	if lS != lP {
		fR = lS
		goto gf
	}
	goto Q
gh:
	if fU != 0 {
		goto gj
	}
	goto R
S:
	lX = 1
	uB = int32(*(*int16)(unsafe.Add(a, uint32(A)+34)))
	if uB <= X {
		v = Y
		w = lX
		goto c
	}
	uC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(uC+X*12)+11)))
	if uD&4 == 0 {
		v = Y
		w = lX
		goto c
	}
	goto R
gw:
	lW = fV + 1
	if lW != lT {
		fV = lW
		goto gt
	}
	goto S
gv:
	if fY != 0 {
		goto gx
	}
	goto R
gk:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bC
	m.StepsLeft = b - 1
	uF = Fn21513(m, K, 8514215, W+16)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = uF
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(L)+9)))
	uI = uH & 65532
	*(*uint16)(unsafe.Add(a, uint32(L)+9)) = uint16(uI)
	v = Y
	w = 1
	goto c
gl:
	m.StepsLeft = b - 1
	uK = Fn21377(m, K, mq)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	c6 = uK
	goto gm
gn:
	base.MemoryCopy(m, c6, s, f0)
	goto gp
es:
	*(*int32)(unsafe.Add(a, uint32(b0))) = gh
	m.StepsLeft = b - 1
	Fn21414(m, bZ, 8521018, b0)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	aw = gf
	aP = bZ
	ax = gg
	aQ = b0
	b1 = gi
	ay = gj
	b2 = gk
	b3 = gl
	b4 = gm
	b5 = gn
	az = gp
	b6 = gq
	b7 = gr
	cb = gD
	goto k
aD:
	u0 = *(*int32)(unsafe.Add(a, uint32(da)))
	l7 = 4
	l8 = da + u0<<(uint(l7)%32)
	u1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(l8-l7))) = u1
	l9 = l8 + 1
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(l9))))
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+9)))
	u4 = u2&65532 | u3&3
	*(*uint16)(unsafe.Add(a, uint32(l9))) = uint16(u4)
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ma
	*(*int32)(unsafe.Add(a, uint32(aN))) = ma
	aw = bg
	aP = ar
	ax = da
	aQ = bh
	b1 = aJ
	ay = bi
	b2 = bj
	b3 = bk
	b4 = aK
	b5 = aL
	az = bl
	b6 = cT
	b7 = aM
	cb = b8
	goto k
eu:
	*(*int32)(unsafe.Add(a, uint32(P))) = gs + 1
	gu = P + gs<<4
	*(*int32)(unsafe.Add(a, uint32(gu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(gu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(gu+8))) = U
	da = P
	goto aD
et:
	uT = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	uU = Fn21889(m, uT, U)
	a = m.M
	b = m.StepsLeft
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	gt = uU
	goto ev
a8:
	m.StepsLeft = b - 1
	Fn21414(m, gv, 8454620, 0)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	f = aR
	g = 2
	goto b
}
