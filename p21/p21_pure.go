//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p15"
	"math"
	"unsafe"
)

func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, oz, bR, cj, cU, hJ, hK, oA, oB, oC, oD, oE, hL, oF, oG, hM int32
	var oH, hN, oI, fh, fi, fj, cV, fk, hO, hP, hQ, ck, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, fl, h0, fm, h1, cu, fn, dE, bS, h2, h3, h4 int32
	var h5, dF, h6, h7, h8, h9, fo, fp, ia, ib, fq, ic, oJ, oK, oL, oM int32
	var id, fr, ie, dG, bC, ig, ih, fs, cW, ac, n, B, G, i, H, I int32
	var J, K, L, cX, C, e, k, cv, j, c, ft, h, ii, bh, o, l int32
	var ah, r, be, s, ai, D, dH, bf, w, q, N, O, x, u, dI, y int32
	var aj, p, U, z, V, E, v, F, ad, ae, P, Q, af, W, X, R int32
	var S, Y, bB, bv, oN, oO, ij, ik, dJ, il, im, g, d, Z, bi, in int32
	var io, ip, T, f, iq, ir, bj, oP, is, it, iu, oQ, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, bl, dK, iF, fu, iG, iH, oR, oS, fv, oT int32
	var oU, iI, iJ, dL, iK, fw, iL, fx, dM, fy, oV, dN, dO, dP, oW, oX int32
	var oY, iM, oZ, o0, o1, iN, o2, iO, o3, dQ, b8, cw, iP, o4, o5, o6 int32
	var o7, iQ, iR, o8, iS, iT, iU, iV, o9, pa, pb, pc, pd, iW, fz, iX int32
	var iY, dR, cx, fA, dS, pe, iZ, i0, fB, i1, fC, i2, fD, dT, fE, pf int32
	var dU, dV, dW, pg, ph, pi, cy, i3, i4, i5, dX, i6, i7, i8, pj, i9 int32
	var cl, dY, b9, pk, dZ, cz, pl, pm, pn, fF, fG, fH, ja, jb, jc, fI int32
	var jd, po, je, fJ, pp, pq, pr, jf, jg, ps, pt, fK, jh, d0, fL, cY int32
	var pu, ji, jj, pv, pw, fM, px, jk, fN, py, cZ, cA, pz, pA, pB, pC int32
	var pD, pE, d1, d2, pF, jl, pG, pH, d3, jm, pI, pJ, pK, jn, jo, pL int32
	var pM, jp, pN, pO, jq, d4, pP, jr, pQ, pR, pS, js, c0, pT, pU, pV int32
	var pW, fO, pX, pY, jt, pZ, ju, jv, p0, p1, jw, p2, p3, p4, p5, p6 int32
	var p7, jx, p8, p9, jy, qa, qb, jz, qc, qd, jA, qe, qf, fP, c1, qg int32
	var d5, cB, qh, fQ, fR, cC, d6, c2, qi, qj, qk, fS, fT, fU, jB, jC int32
	var jD, fV, jE, cm, jF, ql, jG, jH, qm, d7, d8, d9, qn, c3, cD, qo int32
	var qp, qq, qr, qs, qt, ea, eb, qu, jI, qv, qw, ec, jJ, qx, qy, qz int32
	var jK, jL, qA, qB, jM, jN, qC, jO, qD, qE, qF, qG, qH, jP, jQ, qI int32
	var qJ, qK, jR, qL, qM, qN, qO, qP, qQ, fW, qR, qS, qT, jS, qU, qV int32
	var qW, fX, qX, qY, qZ, q0, q1, q2, fY, q3, fZ, q4, jT, f0, jU, q5 int32
	var ed, ee, c4, f1, ef, jV, jW, q6, jX, jY, jZ, j0, j1, j2, q7, q8 int32
	var q9, t, A, f2, f3, aa, ag, j3, j4, cE, bD, f4, ra, bH, f5, j5 int32
	var f6, j6, j7, rb, j8, j9, rc, rd, re, rf, f7, rg, f8, ka, kb, cF int32
	var f9, ga, gb, eg, gc, rh, ri, kc, kd, gd, ge, gf, ke, kf, gg, gh int32
	var bI, gi, gj, rj, rk, gk, kg, rl, bT, b0, gl, bd, ca, c5, bU, gm int32
	var rm, rn, ro, rp, bV, kh, cb, gn, ki, rq, rr, kj, kk, rs, rt, gp int32
	var gq, gr, kl, eh, gs, ru, km, kn, ko, kp, kq, ei, ej, ek, el, c6 int32
	var em, gt, en, kr, gu, gv, c7, ks, rv, b1, c8, eo, rw, kt, gw, rx int32
	var ku, gx, kv, kw, kx, ry, cn, ky, kz, rz, kA, rA, kB, kC, kD, kE int32
	var kF, rB, kG, rC, gy, kH, rD, rE, kI, kJ, kK, kL, rF, kM, kN, gz int32
	var ep, kO, kP, kQ, rG, kR, kS, rH, kT, kU, rI, kV, kW, eq, rJ, c9 int32
	var rK, co, er, kX, kY, kZ, rL, rM, gA, rN, rO, k0, k1, k2, gB, gC int32
	var rP, k3, k4, k5, gD, es, et, k6, k7, k8, gE, k9, la, eu, ev, ew int32
	var ex, rQ, gF, da, rR, rS, gG, rT, gH, lb, lc, ld, le, lf, rU, lg int32
	var rV, lh, li, rW, rX, lj, rY, rZ, lk, ll, lm, ln, lo, lp, lq, lr int32
	var r0, ls, lt, lu, ey, lv, cp, db, gI, gJ, ez, r1, r2, gK, lw, lx int32
	var r3, ly, lz, gL, lA, lB, lC, lD, lE, lF, dc, bJ, dd, gM, de, df int32
	var lG, eA, r4, r5, lH, bE, gN, lI, r6, dg, r7, r8, r9, gO, cG, lJ int32
	var lK, lL, lM, lN, gP, lO, sa, sb, sc, gQ, sd, se, lP, gR, gS, lQ int32
	var lR, gT, lS, dh, sf, gU, lT, lU, sg, lV, lW, lX, lY, sh, si, bF int32
	var cH, cI, cc, b2, b3, cd, lZ, ma, sj, sk, sl, sm, sn, mb, so, sp int32
	var sq, sr, gV, bW, ss, gW, st, su, sv, bt, bK, bL, bM, bN, bO, bP int32
	var eB, ce, eC, eD, eE, eF, b4, cJ, mc, md, sw, me, sx, mf, sy, di int32
	var mg, sz, sA, sB, dj, b5, eG, mh, mi, sC, sD, eH, gX, sE, sF, sG int32
	var mj, mk, bm, bn, bo, bp, bq, br, gY, sH, ml, eI, eJ, mm, mn, mo int32
	var mp, eK, sI, mq, cK, cL, gZ, g0, g1, g2, g3, mr, ms, mt, mu, mv int32
	var mw, mx, g4, g5, g6, g7, g8, cf, g9, ha, sJ, sK, sL, sM, cq, sN int32
	var sO, sP, dk, sQ, sR, my, eL, eM, sS, sT, mz, sU, sV, mA, cM, sW int32
	var sX, mB, cN, mC, sY, sZ, mD, s0, mE, mF, s1, mG, mH, dl, mI, mJ int32
	var mK, mL, s2, mM, s3, mN, mO, mP, s4, mQ, mR, s5, mS, mT, s6, mU int32
	var s7, hb, s8, s9, hc, mV, mW, cO, dm, cP, cg, mX, hd, mY, he, eN int32
	var hf, ta, eO, eP, eQ, tb, tc, td, bG, eR, ch, mZ, eS, m0, m1, m2 int32
	var m3, m4, m5, cr, b6, bX, hg, bu, bs, bk, bQ, bY, hh, m6, hi, m7 int32
	var dn, m8, m9, na, nb, nc, nd, te, ne, nf, hj, tf, eT, hk, ng, nh int32
	var do, ni, tg, th, ti, dp, nj, tj, tk, tl, nk, tm, tn, to, tp, dq int32
	var nl, tq, tr, ts, dr, nm, tt, tu, tv, b7, nn, ds, no, tw, tx, ty int32
	var dt, np, tz, tA, tB, du, nq, tC, tD, tE, dv, nr, tF, tG, tH, dw int32
	var ns, tI, tJ, tK, dx, nt, tL, tM, tN, eU, hl, nu, nv, nw, eV, tO int32
	var nx, tP, tQ, ny, nz, tR, nA, tS, nB, hm, nC, nD, nE, nF, hn, eW int32
	var nG, tT, eX, ho, nH, nI, nJ, eY, tU, nK, tV, tW, nL, nM, tX, nN int32
	var tY, nO, hp, nP, nQ, nR, nS, hq, eZ, nT, tZ, nU, nV, nW, hr, t0 int32
	var nX, t1, ci, cs, t2, t3, nY, t4, e0, nZ, t5, t6, t7, n0, hs, n1 int32
	var n2, n3, t8, t9, ua, n4, e1, e2, n5, ub, uc, n6, n7, ht, n8, hu int32
	var e3, hv, ud, e4, e5, e6, ue, uf, ug, uh, hw, n9, hx, oa, hy, e7 int32
	var hz, ui, e8, e9, fa, uj, uk, ul, um, fb, un, ob, hA, uo, up, oc int32
	var od, fc, oe, uq, ur, us, hB, of, og, ut, oh, oi, oj, bw, bx, by int32
	var bz, bA, fd, uu, ok, cQ, ol, om, hC, uv, hD, on, hE, oo, uw, ux int32
	var uy, uz, dy, dz, dA, dB, dC, dD, op, oq, hF, hG, hH, cR, cS, cT int32
	var ct, or, os, hI, ot, ou, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, ab, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, uA, ov int32
	var bg, fe, ff int32
	var ow, ox, oy, fg, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM int64
	_, _, _, _, _, _, _ = s2, tQ, tS, tT, tW, tY, tZ
	bZ = 0
	oz = m.G0
	bR = oz - 144
	m.G0 = bR
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	hJ = *(*int32)(unsafe.Add(a, uint32(l12)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	if hK == bZ {
		goto K
	}
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+92)))
	oB = *(*int32)(unsafe.Add(a, uint32(hJ)+16))
	m.StepsLeft = b - 1
	oC = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, oA, oB)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto L
	}
	if oC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 133
	bg = bR
b:
	fe = 0
	ff = bg
r:
	m.G0 = ff + 144
	m.StepsLeft = b
	return fe
K:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = l10
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = cj
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	switch oE - 129 {
	case 0, 1, 3:
		goto aL
	default:
		fh = l11
		fi = bZ
		fj = cU
		cV = bZ
		fk = bZ
	case 8:
		goto aM
	}
M:
	hO = 0
	*(*uint16)(unsafe.Add(a, uint32(cj)+1)) = uint16(hO)
	if l13 != 0 {
		goto aN
	}
	hP = hO
aO:
	hQ = -1
	ck = l0
	hR = l1
	hS = l2
	hT = l3
	hU = l4
	hV = l5
	hW = l6
	hX = l7
	hY = l8
	hZ = l9
	fl = l5 + 6
	h0 = fh
	fm = l12
	h1 = l13
	cu = fi
	fn = fj
	dE = bR
	bS = l5 + cj + 3
	h2 = cj
	h3 = cj
	h4 = hQ
	h5 = hQ
	dF = cV
	h6 = bZ
	h7 = 1
	h8 = bZ
	h9 = base.B2i32(l13 == 0)
	fo = fk
	fp = int32(uint32(cV) >> 8)
	ia = hP
	ib = l12 + 44
	fq = base.B2i32(cV == 65535)
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cu != 0)&fo != 0 {
		goto aQ
	}
	ie = fl
	dG = bS
aR:
	*(*int32)(unsafe.Add(a, uint32(dE)+140)) = fn
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(dE)+136)) = bC
	ig = 1
	ih = int32(uint32(ck)>>18) & ig
	fs = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cW = -1
	ac = ck
	n = hR
	B = hS
	G = hT
	i = hU
	H = hV
	I = hW
	J = hX
	K = hY
	L = hZ
	cX = ie
	C = h0
	e = fm
	k = h1
	cv = dG
	j = fn
	c = dE
	ft = bC
	h = cW
	ii = bC
	bh = cW
	o = bC
	l = ck
	ah = bC
	r = cW
	be = cW
	s = bC
	ai = bC
	D = dG
	dH = cW
	bf = bC
	w = h2
	q = ck & 524288
	N = int32(uint32(ck)>>3) & ig
	O = h3
	x = h4
	u = h5
	dI = dG
	y = fs
	aj = bC
	p = bC
	U = dF
	z = h6
	V = h7
	E = ck & 655360
	v = h8
	F = h9
	ad = ih
	ae = base.B2i32(ih == bC)
	P = fs - -64
	Q = fs + 160
	af = bC
	W = fo
	X = fp
	R = ia
	S = ib
	Y = fq
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = bB & -65536
	if k == 0 {
		g = cX
		d = cv
		Z = dI
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ij = oN + oO
	if uint32(ij-100) < uint32(cv) {
		goto aT
	}
	if uint32(cv) < uint32(dI) {
		goto aU
	}
	dJ = cv
aV:
	if base.B2i32(uint32(bB) < 2150891520)|base.B2i32(2151612417 <= uint32(bv)) == 0 {
		goto aW
	}
	il = dJ - D
	if uint32(2147483627-cX) < uint32(il) {
		goto aX
	}
	im = cX + il
	if uint32(im) < 65537 {
		g = im
		d = D
		Z = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
L:
	m.StepsLeft = b
	return 0
aM:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(cj)+3)))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(l12)+94)))
	*(*uint16)(unsafe.Add(a, uint32(bR)+26)) = uint16(oH)
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = l11
	hN = 8
	oI = hM<<(uint(hN)%32) | int32(uint32(hM)>>(uint(hN)%32))
	*(*uint16)(unsafe.Add(a, uint32(bR)+24)) = uint16(oI)
	fh = bR + 20
	fi = bZ
	fj = cU
	cV = bZ
	fk = bZ
	goto M
aL:
	hL = 4
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(cU-hL))))
	oG = *(*int32)(unsafe.Add(a, uint32(cU)))
	fh = l11
	fi = oF
	fj = cU + hL
	cV = oG
	fk = 1
	goto M
aN:
	hP = bR + 136
	goto aO
aQ:
	ic = 0
	if base.B2i32(fq == ic)&base.B2i32(cu != dF) == ic {
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(fp)
	oL = 126
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oL)
	oM = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+3)) = uint8(oM)
	id = 4
	fr = 5
aZ:
	*(*uint8)(unsafe.Add(a, uint32(id+bS))) = uint8(cu)
	ie = fl + fr
	dG = fr + bS
	goto aR
aY:
	oJ = 125
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(oJ)
	oK = int32(uint32(cu) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(oK)
	id = 2
	fr = 3
	goto aZ
s:
	bi = bB & 65535
	if af != 0 {
		goto a0
	}
	in = 1
a1:
	if ft != 0 {
		goto a2
	}
	io = dH
a3:
	ip = base.B2i32(uint32(bB) < 2150891520) | base.B2i32(2151612416 < uint32(bv))
	if ip != 0 {
		goto a4
	}
	T = dH
a5:
	if ip != 0 {
		goto a6
	}
	f = ii
a7:
	iq = 65536
	ir = 139
	bj = 0
	switch int32(uint32(bB)>>16) - 32768 {
	case 0, 1, 25:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4, 33:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	case 9:
		goto bg
	case 10, 14:
		goto bh
	case 11, 12:
		goto bi
	default:
	case 15:
		g4 = F
		g5 = bj
		g6 = ir
		g7 = bj
		g8 = bj
		cf = ai
		g9 = bj
		ha = 1
		goto t
	case 16:
		goto bj
	case 17, 19, 20:
		goto bk
	case 18:
		goto bl
	case 21:
		goto bm
	case 22:
		goto bn
	case 23:
		goto bo
	case 24:
		goto bp
	case 26:
		goto bq
	case 27:
		goto br
	case 32:
		goto bs
	case 34:
		goto bt
	case 35:
		goto bu
	case 36:
		goto bv
	case 37:
		goto bw
	case 38:
		goto bx
	case 39:
		goto by
	case 40:
		goto bz
	case 41, 45:
		goto u
	case 42:
		goto bA
	case 43, 44:
		goto N
	case 46, 48:
		goto bB
	case 47, 49:
		goto bC
	case 50:
		goto bD
	case 51:
		goto bE
	case 52, 53, 54:
		t = iq
		A = bj
		goto j
	case 55, 56, 57:
		goto bF
	case 58, 59, 60:
		goto bG
	case 61, 62, 63:
		goto bH
	}
	if 0 <= bB {
		co = bB
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
aT:
	if uint32(cv) < uint32(ij) {
		goto bI
	}
	ik = 152
bJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	bg = c
	goto b
bI:
	ik = 186
	goto bJ
aU:
	dJ = dI
	goto aV
aW:
	g = cX
	d = dJ
	Z = dJ
	goto s
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
a0:
	in = dH
	goto a1
a2:
	io = in
	goto a3
a4:
	T = io
	goto a5
a6:
	f = d
	goto a7
a:
	uA = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	ov = uA + 4
	*(*int32)(unsafe.Add(a, uint32(ab)+140)) = ov
	ac = ak
	n = al
	B = am
	G = an
	i = ao
	H = ap
	I = aq
	J = ar
	K = as
	L = at
	cX = au
	C = av
	e = aw
	k = ax
	cv = ay
	j = ov
	c = ab
	ft = az
	h = aA
	ii = aB
	bh = aC
	o = aD
	l = aE
	ah = aF
	r = aG
	be = aH
	s = aI
	ai = aJ
	D = aK
	dH = aL
	bf = aM
	w = aN
	q = aO
	N = aP
	O = aQ
	x = aR
	u = aS
	dI = aT
	y = aU
	aj = aV
	p = aW
	U = aX
	z = aY
	V = aZ
	E = a0
	v = a1
	F = a2
	ad = a3
	ae = a4
	P = a5
	Q = a6
	af = a7
	W = a8
	X = a9
	R = ba
	S = bb
	Y = bc
	goto aS
O:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = or
	ab = c
	az = os
	aA = hI
	aB = f
	aC = hI
	aD = o
	aE = l
	aF = o
	aG = r
	aH = be
	aI = s
	aJ = ot
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = ou
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
g:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = cR
	av = C
	aw = e
	ax = k
	ay = cS
	ab = c
	az = cT
	aA = ct
	aB = f
	aC = ct
	aD = o
	aE = l
	aF = o
	aG = r
	aH = r
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
w:
	cR = hF
	cS = hG
	cT = 1
	ct = hH
	goto g
P:
	if cP&8 != 0 {
		goto bK
	}
	ol = 29
bL:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ol)
	om = d + 1
	if cQ != 0 {
		goto bM
	}
bN:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	switch hC - 10 {
	case 0, 3:
		goto bO
	default:
	}
bP:
	hD = cQ + om
	on = base.B2i32(cg == 0) | base.B2i32(cQ == 1)
	if h == -1 {
		goto bQ
	}
	if on == 0 {
		goto bR
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	uz = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uy
	dz = h
	dA = h
	dB = o
	dC = o
	dD = uz | cg
k:
	if dm != 0 {
		goto bS
	}
	op = 0
bT:
	if dm != 0 {
		goto bU
	}
	oq = cP & -9
bV:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = hD
	ab = c
	az = 1
	aA = dz
	aB = f
	aC = dA
	aD = dB
	aE = oq
	aF = dC
	aG = dD
	aH = r
	aI = dy
	aJ = ai
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = op
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bW:
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cO)
	cQ = 1
	goto P
i:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fg
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fg
	bG = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eR = 0
	ch = l & -9
	mZ = l & 131072
	eS = g
	m0 = eR
	m1 = j
	m2 = eR
	m3 = iE
	m4 = eR
	m5 = bj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m0
	b6 = m1
	bX = bG
	hg = m2
	bu = m3
	bs = m4
	bk = m5
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = b6 + 4
	bY = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if bY != -2146631680 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bQ
	n0 = -2
	if uint32(n0) <= uint32(h) {
		goto b0
	}
	hs = h
b1:
	if bu != 0 {
		goto b2
	}
	n1 = 1
b3:
	n2 = 0
	if base.B2i32(hg == 0)|base.B2i32(n1 == n2) == n2 {
		goto b4
	}
	if bu == base.B2i32(bv == -2146566144) {
		goto b5
	}
	n4 = 111
b6:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n4)
	if k == 0 {
		goto b7
	}
b8:
	cR = eS
	cS = d + 33
	cT = 1
	ct = hs
	goto g
l:
	if q == 0 {
		goto bW
	}
	mX = c + 68
	hd = 0
	mY = *(*int32)(unsafe.Add(a, _consts[0]))
	if hd < mY {
		goto b9
	}
	he = hd
ca:
	eN = hd
	hf = 10724288
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eN != he {
		goto cc
	}
	eO = he
cd:
	eP = cO
	eQ = eO
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < eQ {
		goto cf
	}
	tc = *(*int32)(unsafe.Add(a, uint32(eO<<2)+uint32(_consts[1])))
	td = tc | eP
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(td)
	cQ = eO + 1
	goto P
Q:
	if base.B2i32(bl == hc)|base.B2i32(dK != hc) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 12
	mV = l & 8
	if mV != 0 {
		goto cg
	}
	mW = 1
ch:
	cO = bl
	dm = int32(uint32(mV) >> 3)
	cP = l | 8
	cg = mW
	goto l
R:
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8+bl))))
	hc = s9
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = hb
	bg = c
	goto b
t:
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sK = sJ + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sK)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sL + 4
	sM = *(*int32)(unsafe.Add(a, uint32(e)+160))
	m.StepsLeft = b - 1
	cq = Fn2356(m, l, n, c+132, c+140, i, g5, c+84, c+76, c+88, c+80, c+12, C, e, R)
	a = m.M
	b = m.StepsLeft
	sN = m.ExcPending
	if sN != 0 {
		goto L
	}
	if cq == 0 {
		bg = c
		goto b
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+92)))
	sP = sO - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+92)) = uint16(sP)
	dk = g8 & base.B2i32(0 < cq)
	if g7 != 0 {
		goto ci
	}
	if g4 == 0 {
		cM = dk
		goto y
	}
	my = 1
	eL = d
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = my - 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+2)))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+1)))
	mz = sS + (eL + sT<<8)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	if sU != 121 {
		my = eM
		eL = mz
		goto cj
	}
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if sV == 168 {
		goto ck
	}
	if 2 <= uint32(0-eM) {
		goto cl
	}
	if eM == 0 {
		goto cm
	}
	cM = base.B2i32(0 < cq)
y:
	if k == 0 {
		goto cn
	}
	mT = cM
co:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mU = s6 - 6
	if uint32(2147483627-g) < uint32(mU) {
		goto cp
	}
	s7 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(s7)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = 7930624
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + mU
	av = C
	aw = e
	ax = k
	ay = d + 6
	ab = c
	az = mT
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
S:
	g4 = mr
	g5 = ms
	g6 = mt
	g7 = mu
	g8 = mv
	cf = mw
	g9 = bj
	ha = mx
	goto t
z:
	mr = g3
	ms = gZ
	mt = g0
	mu = bj
	mv = g1
	mw = g2
	mx = 1
	goto S
h:
	gZ = cK
	g0 = ir
	g1 = bj
	g2 = cL
	g3 = F
	goto z
T:
	cK = 1
	cL = mq
	goto h
m:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(eK)
	sI = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = sI + 12
	mq = ai
	goto T
U:
	eK = 149
	goto m
V:
	mp = 0
	g4 = mp
	g5 = bj
	g6 = mn
	g7 = mo
	g8 = bj
	cf = ai
	g9 = 1
	ha = mp
	goto t
n:
	mm = 0
	mr = mm
	ms = bj
	mt = eI
	mu = eJ
	mv = bj
	mw = ai
	mx = mm
	goto S
c:
	gY = 0
	sH = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t == A {
		goto cq
	}
	ml = 2
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = sH | ml
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = bm
	av = C
	aw = e
	ax = k
	ay = bn
	ab = c
	az = base.B2i32(ft != gY) & base.B2i32(A != gY)
	aA = f2
	aB = bo
	aC = bh
	aD = f3
	aE = l
	aF = ah
	aG = bp
	aH = be
	aI = bq
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = br
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
W:
	bm = g
	bn = f
	bo = f
	bp = mj
	bq = mk
	br = p
	goto c
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	mc = cJ - 29
	if int32(1)<<(uint(mc)%32)&33558543 != 0 {
		goto cs
	}
	md = 0
ct:
	if md != 0 {
		goto Y
	}
	switch cJ - 110 {
	case 0, 1:
		goto cu
	case 2:
		goto cv
	default:
	}
	if base.B2i32(cJ == 67)|base.B2i32(cJ == 80) != 0 {
		goto Y
	}
	if cJ != 93 {
		b5 = b4
		goto A
	}
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	me = 2
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+3)))
	if uint32((sx-15)&255) < uint32(me) {
		goto cw
	}
	mf = 0
cx:
	dj = sw + (b4 + mf)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = dj
	b5 = dj
A:
	eG = ce - b5
	if eG <= 0 {
		bm = eB
		bn = ce
		bo = eC
		bp = eD
		bq = eE
		br = eF
		goto c
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if 117 < uint32(mh) {
		goto Z
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[3]))))
	if mi == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(mi)
	bm = eB
	bn = ce
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
e:
	if f4 != 0 {
		bm = bK
		bn = bL
		bo = bM
		bp = bN
		bq = bO
		br = bP
		goto c
	}
	eB = bK
	ce = bL
	eC = bM
	eD = bN
	eE = bO
	eF = bP
	goto X
aa:
	if 4 <= uint32(bH-29) {
		goto cy
	}
	lP = 1
	if base.B2i32(t == lP)&base.B2i32(A == lP) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	gR = -1
	gS = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[4])))
	lQ = 0
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	gT = base.I32_extend8_s(lR)
	if base.B2i32(q == lQ)|base.B2i32(-65 < gT) == lQ {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(gT)
	lT = 255
	lU = 1
	if base.B2i32(uint32(A) < 2)|base.B2i32(30 < uint32(bH)) != 0 {
		bF = lU
		cH = lT
		cI = gS
		cc = gR
		b2 = aa
		b3 = ag
		goto o
	}
	sg = *(*int32)(unsafe.Add(a, uint32(e)+160))
	bF = lU
	cH = lT
	cI = gS
	cc = gR
	b2 = sg | base.B2i32(bH == 30)
	b3 = lR
o:
	if t == 0 {
		mj = b2
		mk = b3
		goto W
	}
	cd = cI + bD
	if A == 0 {
		goto cA
	}
	if A == 1 {
		goto cB
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(A)
	sq = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sq)
	sr = cI + 41
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sr)
	gV = f + 3
	if t == A {
		bt = gV
		goto f
	}
	if bF != 0 {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bH)
	if cc < 0 {
		bW = f + 4
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cc)
	bW = f + 6
ab:
	if t == 65536 {
		goto cD
	}
	gW = t - A
	if gW == 1 {
		goto cE
	}
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(gW)
	su = int32(uint32(gW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bW)+1)) = uint8(su)
	sv = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(sv)
	bt = bW + 3
f:
	if bF != 0 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bH)
	if cc < 0 {
		goto cG
	}
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(cc)
	bK = g
	bL = bt + 3
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
ac:
	lG = 1
	eA = bJ - 3
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-lG))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-2))))
	lH = r4 | r5<<8
	bE = eA - lH
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if cE^lG|base.B2i32(gN != 133) == 0 {
		goto cH
	}
	if 1 < uint32((gN+123)&255) {
		dg = gN
		goto ad
	}
	r6 = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(r6)
	bK = dc
	bL = bJ
	bM = dd
	bN = de
	bO = df
	bP = bU
	goto e
ae:
	dc = lA
	bJ = lB
	dd = lC
	gM = lD
	de = lE
	df = lF
	goto ac
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
ag:
	cp = ey
	db = lv
	gI = ey + 1
	gJ = ey ^ -1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db != 0 {
		goto cJ
	}
	bK = lu
	bL = cp
	bM = en
	bN = gu
	bO = gv
	bP = bU
	goto e
cK:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	oy = base.I64_extend_i32_s(r0+7) * base.I64_extend_i32_s(c7)
	if oy <= 4294967295 {
		goto cL
	}
	ls = 1
cM:
	if ls != 0 {
		goto af
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483633-c6) < uint32(lt) {
		goto af
	}
	lu = c6 + lt - 6
	ey = em
	lv = gt
	goto ag
ah:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = 0
	aA = kE
	aB = f
	aC = kF
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ky
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
a8:
	gB = 0
	if T == gB {
		fe = gB
		ff = c
		goto r
	}
	if T < 0 {
		goto cN
	}
	gC = V
cO:
	if k == 0 {
		goto cP
	}
	lb = *(*int32)(unsafe.Add(a, uint32(j)))
	if lb&-65536 == -2147418112 {
		goto cQ
	}
	lc = u
	ld = x
	le = z
	lf = v
cR:
	rU = 121
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rU)
	lg = d - O
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lg)
	rV = int32(uint32(lg) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rV)
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(I))) = lf
	*(*int32)(unsafe.Add(a, uint32(J))) = lc
	*(*int32)(unsafe.Add(a, uint32(K))) = le
	*(*int32)(unsafe.Add(a, uint32(L))) = ld
	if k == 0 {
		goto cS
	}
	lh = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(2147483627-lh) < uint32(g) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = lh + g
cS:
	fe = gC
	ff = c
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
v:
	er = 1
	kX = 0
	if base.B2i32(E == kX)|base.B2i32(l&8 == kX) != 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	kY = base.I32_div_s(co, int32(128))
	kZ = 1
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<(uint(kZ)%32))+uint32(_consts[5]))))
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(rL<<8+10768576+(co-kY<<7)<<(uint(kZ)%32)))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(rM*12)+uint32(_consts[6]))))
	if gA == 0 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	if n&128 != 0 {
		goto cU
	}
cV:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gA)
	rO = 2576
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(rO)
	if h == -1 {
		goto cW
	}
	k0 = bh
cX:
	k1 = -2
	if uint32(k1) <= uint32(h) {
		goto cY
	}
	k2 = h
cZ:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 3
	ab = c
	az = er
	aA = k2
	aB = f
	aC = k0
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	rK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = rK
	goto v
bp:
	kM = -2
	if uint32(kM) <= uint32(h) {
		goto c0
	}
	kN = h
c1:
	gz = base.B2i32(uint32(bi-6) < 17)
	if uint32(bi-6) < 17 {
		goto c2
	}
	ep = h
c3:
	if uint32(bi-15) <= 1 {
		goto c4
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	kT = 0
	if n&64|(base.B2i32(rH == kT)|base.B2i32(bi != 3)) == kT {
		goto c5
	}
	kU = bB & 65535
	switch kU - 1 {
	case 0:
		eq = bi
		goto C
	case 1, 2:
		c9 = bi
		goto p
	case 3, 4:
		goto c6
	default:
	}
	if kU != 14 {
		c9 = bi
		goto p
	}
	rI = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = rI | 4194304
	if q != 0 {
		goto c7
	}
	kV = 13
c8:
	c9 = kV
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c9)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
bf:
	kL = 8
	rF = bB<<(uint(kL)%32) | int32(uint32(bB&65280)>>(uint(kL)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(rF)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = bi
	gZ = 2
	g0 = 137
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gy)
	rD = 117
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rD)
	rE = int32(uint32(gy) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rE)
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = 1
	kI = -2
	if uint32(kI) <= uint32(h) {
		goto c9
	}
	kJ = h
da:
	kK = 0
	or = d + 3
	os = kK
	hI = kJ
	ot = kH
	ou = kK
	goto O
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(rC) {
		gy = bi
		kH = kG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kG
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cn)
	kz = 8
	rz = int32(uint32(cn) >> (uint(kz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rz)
	if l&kz != 0 {
		goto db
	}
	kA = 113
dc:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kA)
	rA = *(*int32)(unsafe.Add(a, uint32(e)+136))
	kB = 1
	if 32 <= uint32(cn) {
		goto dd
	}
	kC = kB << (uint(cn) % 32)
de:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = rA | kC
	kD = -2
	if uint32(kD) <= uint32(h) {
		goto df
	}
	kE = h
dg:
	if h == -1 {
		goto dh
	}
	kF = bh
di:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cn) <= uint32(rB) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cn
	goto ah
ba:
	if uint32(bi) <= 9 {
		goto dj
	}
	kv = j + 4
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = kv
	kw = kv
dk:
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ry = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(bi) <= uint32(ry) {
		cn = bi
		ky = kx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kx
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	bg = c
	goto b
j:
	if A == 0 {
		goto dl
	}
	f2 = h
	f3 = o
	aa = r
	ag = s
dm:
	j3 = int32(uint32(bB+2144010240) >> 16)
	if 10 < uint32(j3) {
		goto al
	}
	j4 = int32(1) << (uint(j3) % 32)
	if j4&585 != 0 {
		goto dn
	}
	if j4&1170 == 0 {
		goto al
	}
	cE = 0
	bD = ae
	f4 = 1
am:
	ra = base.B2i32(t == A)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	f5 = bH - 110
	if 29 < uint32(f5) {
		goto aa
	}
	j5 = int32(1) << (uint(f5) % 32)
	if j5&738066432 != 0 {
		goto do
	}
	if j5&127 == 0 {
		goto dp
	}
	if t == 0 {
		mj = aa
		mk = ag
		goto W
	}
	j7 = 1
	if base.B2i32(t == j7)&base.B2i32(A == j7) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A|base.B2i32(t != 65536) == 0 {
		goto dq
	}
	j8 = 1
	j9 = d + j8
	if base.B2i32(A != j8)|base.B2i32(t != 65536) == 0 {
		goto dr
	}
	if base.B2i32(t != 1)|A == 0 {
		goto ds
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(A)
	re = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(re)
	rf = bD + 104
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rf)
	if t != 65536 {
		goto dt
	}
	f7 = 0
du:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(f7)
	rg = int32(uint32(f7) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(rg)
	bK = g
	bL = d + 5
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
bG:
	t = 1
	A = bj
	goto j
bF:
	t = iq
	A = 1
	goto j
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = q8
	A = q9
	goto j
be:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto dv
	}
	qU = 119
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qU)
	qV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+4))
	fX = 8
	qX = int32(uint32(qW) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qX)
	qY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+8))
	q2 = int32(uint32(q1) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(q2)
	fY = *(*int32)(unsafe.Add(a, uint32(c)+140))
	q3 = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(q3)
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jT = fZ + q4
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	jU = fZ + 1
	q5 = int32(uint32(jU) >> (uint(fX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(q5)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fY + 16
	if f0 == 123 {
		goto dw
	}
	ed = f0
dx:
	ee = 0
	c4 = jT + 1
	f1 = jS
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = ee + d
	jV = f1 - 1
	if 2 <= uint32(jV) {
		goto dz
	}
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(j0)
	j1 = 11
	j2 = ee + j1
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(j2)
	q7 = int32(uint32(j2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(q7)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = ef + j1
	ab = c
	az = j0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = fZ
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bd:
	qI = 118
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(qI)
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	jR = 8
	qL = int32(uint32(qK) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qL)
	qM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+4))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+8))
	qQ = int32(uint32(qP) >> (uint(jR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qQ)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	qR = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qR)
	qS = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(qS)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fW + 12
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + qT
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d5 = c1 + qg
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fQ = 0
	fR = fQ
	cC = qh
	d6 = fQ
	c2 = fQ
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(fR) < uint32(qi) {
		goto dB
	}
	if c2 == 0 {
		goto dC
	}
	if d6 == 0 {
		cn = c2
		ky = c1
		goto ak
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d9
	if k == d9 {
		goto dD
	}
dE:
	if l&8 != 0 {
		goto dF
	}
	jN = 115
dG:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jN)
	qC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jO = 8
	qD = int32(uint32(qC) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(qD)
	qE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(qE)
	qF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qG = int32(uint32(qF) >> (uint(jO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(qH)
	jP = -2
	if uint32(jP) <= uint32(h) {
		goto dH
	}
	jQ = h
dI:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 5
	ab = c
	az = d9
	aA = jQ
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = c1
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
D:
	gZ = bj
	g0 = fP
	g1 = 1
	g2 = ai
	g3 = 0
	goto z
bq:
	fP = 135
	goto D
bt:
	fP = 134
	goto D
a9:
	fP = 133
	goto D
bz:
	jA = 1
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qf = qe + jA
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qf)
	eI = 132
	eJ = jA
	goto n
bx:
	jz = 1
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qd = qc + jz
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qd)
	eI = 130
	eJ = jz
	goto n
bw:
	jy = 1
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	qb = qa + jy
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(qb)
	eI = 129
	eJ = jy
	goto n
bv:
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p4 != -2145845248 {
		goto an
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 4294246398 < uint32(p5+2143354879) {
		goto an
	}
	p6 = 163
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p6)
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p7 + 4
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
by:
	jw = 1
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p3 = p2 + jw
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p3)
	mn = 131
	mo = jw
	goto V
bu:
	jv = 1
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p1 = p0 + jv
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p1)
	mn = 127
	mo = jv
	goto V
bm:
	fO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if pX != 0 {
		goto dJ
	}
	if fO != 10 {
		goto U
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if pZ == 44 {
		goto dK
	}
	ju = -107
dL:
	eK = ju
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	js = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(pT) < uint32(c0) {
		goto dM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pU) < uint32(c0) {
		goto dN
	}
dO:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(c0)
	pV = 145
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pV)
	pW = int32(uint32(c0) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pW)
	cK = 3
	cL = js - 2
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	pR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pS = 168
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pS)
	mq = pR
	goto T
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dY = i9 + cl
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(e)+96))
	dZ = 0
	cz = pk
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pl) <= uint32(dZ) {
		goto ao
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cz+8))))
	if b9 != pm {
		goto ap
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cz)))
	fF = dY
	fG = pn
	fH = b9
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fH == 0 {
		goto dR
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if ja != jb {
		goto dS
	}
	fI = 1
	fF = fF + fI
	fG = fG + fI
	fH = fH - fI
	goto dQ
br:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	dX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i6 = 1
	i7 = int32(uint32(dX)>>18) & i6
	i8 = 0
	pj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = dX
	al = pj
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = i8
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = dX
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = int32(uint32(dX)>>3) & i6
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = i7
	a4 = base.B2i32(i7 == i8)
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
u:
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pd)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iW + 4
	fz = 0
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if fz < iX {
		goto dT
	}
	iY = fz
dU:
	dR = g
	cx = d + 2
	fA = iY
	dS = fz
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 0 {
		goto dW
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i0 + 4
	fB = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	if q != 0 {
		goto dX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(fB)
	cy = 1
dY:
	if k != 0 {
		goto dZ
	}
	if cy != 0 {
		goto d0
	}
d1:
	i3 = dR
	i4 = cx + cy
	i5 = cy + dS
d2:
	dR = i3
	cx = i4
	fA = fA - 1
	dS = i5
	goto dV
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto u
bE:
	pc = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pc | 4096
	goto u
bD:
	pa = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = pa | 4096
	pb = 159
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(pb)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
N:
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o9)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = 1
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = 1
	dQ = g
	b8 = d
	cw = C
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	if cw == 0 {
		goto aq
	}
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+6)))
	if uint32(o4) < uint32(iP) {
		goto aq
	}
	if k != 0 {
		goto d4
	}
	o5 = 166
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(o5)
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(o6)
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(o7)
	iQ = dQ
	iR = b8 + 3
d5:
	o8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	dQ = iQ
	b8 = iR
	cw = o8
	goto d3
bh:
	iE = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bl < iE {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dK == -2146631680 {
		goto d6
	}
	if base.B2i32(bv != -2146828288)|base.B2i32(dK < 0) != 0 {
		goto i
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oZ != -2146631680 {
		goto i
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[5]))))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<8+10768576+bl&127<<1))))
	iN = o1 * 12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[6]))))
	if o2 != 0 {
		goto d7
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(bl) < 128) != 0 {
		goto R
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[9])))
	hc = o3 + bl
	goto Q
bi:
	if bv == -2146697216 {
		goto d8
	}
	iA = -93
d9:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iA)
	iB = -2
	if uint32(iB) <= uint32(h) {
		goto ea
	}
	iC = h
eb:
	iD = 1
	or = d + iD
	os = iD
	hI = iC
	ot = ai
	ou = aj
	goto O
bo:
	if l&32 != 0 {
		goto ec
	}
	iw = 12
ed:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iw)
	ix = -2
	if uint32(ix) <= uint32(h) {
		goto ee
	}
	iy = h
ef:
	iz = 1
	cR = g
	cS = d + iz
	cT = iz
	ct = iy
	goto g
bn:
	if l&1024 != 0 {
		goto eg
	}
	iv = 25
eh:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iv)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
bg:
	if l&1024 == 0 {
		oQ = 27
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oQ)
		ak = ac
		al = n
		am = B
		an = G
		ao = i
		ap = H
		aq = I
		ar = J
		as = K
		at = L
		au = g
		av = C
		aw = e
		ax = k
		ay = d + 1
		ab = c
		az = 0
		aA = h
		aB = f
		aC = bh
		aD = o
		aE = l
		aF = ah
		aG = r
		aH = be
		aI = s
		aJ = ai
		aK = D
		aL = T
		aM = bf
		aN = w
		aO = q
		aP = N
		aQ = O
		aR = x
		aS = u
		aT = Z
		aU = y
		aV = aj
		aW = p
		aX = U
		aY = z
		aZ = V
		a0 = E
		a1 = v
		a2 = F
		a3 = ad
		a4 = ae
		a5 = P
		a6 = Q
		a7 = af
		a8 = W
		a9 = X
		ba = R
		bb = S
		bc = Y
		goto a
	}
	oP = 28
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(oP)
	if h == -1 {
		goto ei
	}
	is = bh
ej:
	it = -2
	if uint32(it) <= uint32(h) {
		goto ek
	}
	iu = h
el:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = d + 1
	ab = c
	az = 0
	aA = iu
	aB = f
	aC = is
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ei:
	is = -2
	goto ej
ek:
	iu = it
	goto el
eg:
	iv = 26
	goto eh
ec:
	iw = 13
	goto ed
ee:
	iy = ix
	goto ef
d8:
	iA = 13
	goto d9
ea:
	iC = iB
	goto eb
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 8
	if bv == -2146828288 {
		co = bl
		goto v
	}
	iF = -2
	if uint32(iF) <= uint32(h) {
		goto em
	}
	fu = h
en:
	iG = 0
	iH = l & 8
	if base.B2i32(E == iG)|base.B2i32(iH == iG) != 0 {
		goto E
	}
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[5]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<8+10768576+bl&127<<1))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(oS*12)+uint32(_consts[6]))))
	if fv == 0 {
		goto E
	}
	if n&128 != 0 {
		goto eo
	}
ep:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(fv)
	oU = 2575
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(oU)
	hF = g
	hG = d + 3
	hH = fu
	goto w
em:
	fu = iF
	goto en
E:
	if iH != 0 {
		goto eq
	}
	iI = 31
er:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(iI)
	iJ = 1
	dL = d + iJ
	iK = 0
	if base.B2i32(q == iK)|base.B2i32(uint32(bl) < 128) == iK {
		goto es
	}
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(bl)
	iM = iJ
et:
	hF = g
	hG = iM + dL
	hH = fu
	goto w
eo:
	oT = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[10])))
	if uint32(oT) < 128 {
		goto E
	}
	goto ep
eq:
	iI = 32
	goto er
es:
	fw = 0
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	if fw < iL {
		goto eu
	}
	fx = fw
ev:
	dM = fw
	fy = 10724288
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != fx {
		goto ex
	}
	dN = fx
ey:
	dO = bl
	dP = dN
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dP {
		goto eA
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[1])))
	oY = oX | dO
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(oY)
	iM = dN + 1
	goto et
eu:
	fx = iL
	goto ev
eB:
	dM = dM + 1
	fy = fy + 4
	goto ew
ex:
	oV = *(*int32)(unsafe.Add(a, uint32(fy)))
	if oV < bl {
		goto eB
	}
	dN = dM
	goto ey
eA:
	oW = dO&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(dL+dP))) = uint8(oW)
	dO = int32(uint32(dO) >> 6)
	dP = dP - 1
	goto ez
d7:
	iO = 128
	if base.B2i32(n&iO == 0)|base.B2i32(uint32(iO) <= uint32(bl|dK)) != 0 {
		goto i
	}
	goto R
eC:
	if iP != 0 {
		goto eD
	}
	iS = -92
eE:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(iS)
	iT = -2
	if uint32(iT) <= uint32(h) {
		goto eF
	}
	iU = h
eG:
	iV = 1
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dQ
	av = C
	aw = e
	ax = k
	ay = b8 + iV
	ab = c
	az = 0
	aA = iU
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = iV
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
aq:
	goto eC
d4:
	iQ = dQ + 3
	iR = b8
	goto d5
eD:
	iS = -91
	goto eE
eF:
	iU = iT
	goto eG
dT:
	iY = iX
	goto dU
dW:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*uint8)(unsafe.Add(a, uint32(pe))) = uint8(dS)
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(iZ)
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = dR
	av = C
	aw = e
	ax = k
	ay = cx + 1
	ab = c
	az = iZ
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dX:
	i1 = c + 68
	fC = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if fC < i2 {
		goto eH
	}
	fD = fC
eI:
	dT = fC
	fE = 10724288
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != fD {
		goto eK
	}
	dU = fD
eL:
	dV = fB
	dW = dU
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dW {
		goto eN
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[1])))
	pi = ph | dV
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(pi)
	cy = dU + 1
	goto dY
eH:
	fD = i2
	goto eI
eO:
	dT = dT + 1
	fE = fE + 4
	goto eJ
eK:
	pf = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pf < fB {
		goto eO
	}
	dU = dT
	goto eL
eN:
	pg = dV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i1+dW))) = uint8(pg)
	dV = int32(uint32(dV) >> 6)
	dW = dW - 1
	goto eM
dZ:
	i3 = dR + cy
	i4 = cx
	i5 = dS
	goto d2
d0:
	base.MemoryCopy(m, cx, c+68, cy)
	goto d1
eP:
	if bv == -2146238464 {
		goto eQ
	}
	jk = -111
eR:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(jk)
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fN
	if k == fN {
		goto eS
	}
eT:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	pO = pN + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pO)
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	d4 = 8
	pP = jq<<(uint(d4)%32) | int32(uint32(jq)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(pP)
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	pQ = jr<<(uint(d4)%32) | int32(uint32(jr)>>(uint(d4)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(pQ)
	cK = 5
	cL = cl
	goto h
ao:
	if bv == -2146172928 {
		goto eU
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = cl
	goto x
eW:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(dZ) < uint32(pt) {
		goto eP
	}
	goto ao
ap:
	dZ = dZ + 1
	cz = cz + 12
	goto dP
ar:
	if jd != 0 {
		goto ap
	}
	po = int32(*(*uint16)(unsafe.Add(a, uint32(cz+10))))
	if po != 0 {
		goto eW
	}
	if bv == -2146238464 {
		goto eX
	}
	je = -111
eY:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(je)
	fJ = cz + 4
	pp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	pq = int32(uint32(pp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(pq)
	pr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(pr)
	jf = 3
	jg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(jg) <= uint32(ps) {
		cK = jf
		cL = cl
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = jg
	cK = jf
	cL = cl
	goto h
eZ:
	jd = jc
	goto ar
dR:
	jd = 0
	goto ar
dS:
	if uint32(jb) < uint32(ja) {
		goto e0
	}
	jc = -1
e1:
	goto eZ
e0:
	jc = 1
	goto e1
eX:
	je = -109
	goto eY
e2:
	pw = 147
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(pw)
	if cY != 0 {
		goto e3
	}
	fM = 65535
e4:
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(fM)
	px = int32(uint32(fM) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(px)
	cK = 3
	cL = cl
	goto h
eU:
	fK = 1
	if uint32(b9) <= uint32(fK) {
		goto e5
	}
	jh = b9
e6:
	d0 = cl + fK
	fL = jh - 1
	cY = 0
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL != 0 {
		goto e8
	}
	pv = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if uint32(cY) <= uint32(pv) {
		goto e2
	}
	goto eV
e5:
	jh = fK
	goto e6
e8:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(d0+i9))))
	ji = pu + cY*10 - 48
	if !(65536 <= uint32(ji)) {
		jj = 1
		d0 = d0 + jj
		fL = fL - jj
		cY = ji
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 161
	hb = d0
	goto x
e3:
	fM = cY
	goto e4
eQ:
	jk = -109
	goto eR
eS:
	py = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cZ = py
	cA = 0
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pz) <= uint32(cA) {
		goto as
	}
	m.StepsLeft = b - 1
	pA = Fn2327(m, dY, cZ+2, b9)
	a = m.M
	b = m.StepsLeft
	if pA == 0 {
		goto fa
	}
fb:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	cZ = cZ + pC
	cA = cA + 1
	goto e9
at:
	if jp == 0 {
		bg = c
		goto b
	}
	goto eT
fc:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cA
	d1 = 1
	d2 = cZ
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jl = 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = pG | pH<<8
	if 32 <= uint32(d3) {
		goto fe
	}
	jm = jl << (uint(d3) % 32)
ff:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = pF | jm
	pI = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(pI) < uint32(d3) {
		goto fg
	}
fh:
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(pJ) <= uint32(d1+cA) {
		goto au
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jn = d2 + pK
	jo = jn + 2
	m.StepsLeft = b - 1
	pL = Fn2327(m, dY, jo, b9)
	a = m.M
	b = m.StepsLeft
	if pL != 0 {
		goto au
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b9+jo))))
	if pM == 0 {
		d1 = d1 + 1
		d2 = jn
		goto fd
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = d1
	jp = 1
	goto at
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	pE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dY - pE
	jp = 0
	goto at
fi:
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cA) < uint32(pD) {
		goto fc
	}
	goto as
fa:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cZ+2))))
	if pB == 0 {
		goto fi
	}
	goto fb
fe:
	jm = jl
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = d3
	goto fh
dM:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = js
	bg = c
	goto b
dN:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = c0
	goto dO
dJ:
	if uint32(fO) < 10 {
		eK = 150
		goto m
	}
	if fO != 10 {
		goto U
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(pY) < 45 {
		goto fj
	}
	jt = -107
fk:
	eK = jt
	goto m
fj:
	jt = -106
	goto fk
dK:
	ju = -106
	goto dL
an:
	jx = 1
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	p9 = p8 + jx
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(p9)
	eI = 128
	eJ = jx
	goto n
dB:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(cC+8))))
	if cB != qj {
		d7 = d6
		d8 = c2
		goto q
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cC)))
	fS = d5
	fT = qk
	fU = cB
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fU == 0 {
		goto fm
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if jB != jC {
		goto fn
	}
	fV = 1
	fS = fS + fV
	fT = fT + fV
	fU = fU - fV
	goto fl
q:
	fR = fR + 1
	cC = cC + 12
	d6 = d7
	c2 = d8
	goto dA
av:
	if jE != 0 {
		d7 = d6
		d8 = c2
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	if bv == -2145320960 {
		gy = cm
		kH = c1
		goto aj
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cC+10))))
	ql = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jG = 1
	if 32 <= uint32(cm) {
		goto fo
	}
	jH = jG << (uint(cm) % 32)
fp:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ql | jH
	qm = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(cm) <= uint32(qm) {
		d7 = jF
		d8 = cm
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = cm
	d7 = jF
	d8 = cm
	goto q
fq:
	jE = jD
	goto av
fm:
	jE = 0
	goto av
fn:
	if uint32(jC) < uint32(jB) {
		goto fr
	}
	jD = -1
fs:
	goto fq
fr:
	jD = 1
	goto fs
fo:
	jH = jG
	goto fp
dC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 115
	hb = c1
	goto x
dD:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c3 = qn
	cD = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qo) <= uint32(cD) {
		goto aw
	}
	m.StepsLeft = b - 1
	qp = Fn2327(m, d5, c3+2, cB)
	a = m.M
	b = m.StepsLeft
	if qp == 0 {
		goto fu
	}
fv:
	qr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	c3 = c3 + qr
	cD = cD + 1
	goto ft
ax:
	if jM == 0 {
		bg = c
		goto b
	}
	goto dE
fw:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cD
	ea = 1
	eb = c3
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(e)+136))
	jI = 1
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = qv | qw<<8
	if 32 <= uint32(ec) {
		goto fy
	}
	jJ = jI << (uint(ec) % 32)
fz:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = qu | jJ
	qx = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if uint32(qx) < uint32(ec) {
		goto fA
	}
fB:
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(qy) <= uint32(ea+cD) {
		goto ay
	}
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+90)))
	jK = eb + qz
	jL = jK + 2
	m.StepsLeft = b - 1
	qA = Fn2327(m, d5, jL, cB)
	a = m.M
	b = m.StepsLeft
	if qA != 0 {
		goto ay
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(cB+jL))))
	if qB == 0 {
		ea = ea + 1
		eb = jK
		goto fx
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = ea
	jM = 1
	goto ax
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 153
	qt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d5 - qt
	jM = 0
	goto ax
fC:
	qs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	if uint32(cD) < uint32(qs) {
		goto fw
	}
	goto aw
fu:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(cB+c3+2))))
	if qq == 0 {
		goto fC
	}
	goto fv
fy:
	jJ = jI
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ec
	goto fB
dF:
	jN = 116
	goto dG
dH:
	jQ = jP
	goto dI
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 16
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g + jS + 9
	av = C
	aw = e
	ax = k
	ay = d
	ab = c
	az = 0
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = ai
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = p
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
dw:
	ed = 125
	goto dx
dz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if jW != ed {
		goto az
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+1)))
	if q6 != ed {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(ed)
	jX = 2
	jY = f1 - jX
	jZ = c4 + jX
fD:
	ee = ee + 1
	c4 = jZ
	f1 = jY
	goto dy
az:
	*(*uint8)(unsafe.Add(a, uint32(ef+10))) = uint8(jW)
	jY = jV
	jZ = c4 + 1
	goto fD
dl:
	f2 = bh
	f3 = ah
	aa = be
	ag = bf
	goto dm
al:
	cE = 0
	bD = ad
	f4 = 1
	goto am
dn:
	cE = 1
	bD = bj
	f4 = 0
	goto am
aA:
	gm = 1
	if cE|(base.B2i32(c5 != gm)|base.B2i32(ca != gm)) != gm {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
	if gl != 139 {
		goto aB
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	if rm != 149 {
		goto aB
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(rn+(bd+ro<<8)))))
	if rp != 120 {
		bm = bT
		bn = b0
		bo = bd
		bp = aa
		bq = ag
		br = bU
		goto c
	}
aB:
	bV = b0 - bd
	if c5 == 65536 {
		goto fE
	}
	kh = c5
fF:
	if uint32(gl) < 133 {
		goto fG
	}
	cb = c5
fH:
	switch ca {
	case 0:
		goto fI
	case 1:
		ei = bT
		ej = b0
		ek = aa
		el = ag
		goto aC
	default:
	}
	if k == 0 {
		goto fJ
	}
	ru = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ox = base.I64_extend_i32_s(ru) * base.I64_extend_i32_s(ca-1)
	if ox <= 4294967295 {
		goto fK
	}
	km = 1
fL:
	if km != 0 {
		goto aD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-bT) < uint32(kn) {
		goto aD
	}
	ei = bT + kn
	ej = b0
	ek = aa
	el = ag
aC:
	if cb == 65536 {
		goto fM
	}
	c6 = ei
	em = ej
	gt = 0
	en = bd
	kr = 0
	gu = ek
	gv = el
	c7 = cb - ca
fN:
	if c7 == 65536 {
		lA = c6
		lB = em
		lC = en
		lD = kr
		lE = gu
		lF = gv
		goto ae
	}
	if c7 != 0 {
		goto fO
	}
	ks = 0
fP:
	if ks != 0 {
		goto cK
	}
	rv = bD - 105
	b1 = em
	c8 = gt
	eo = c7
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo == 0 {
		lu = c6
		ey = b1
		lv = c8
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(rv)
	if eo == 1 {
		goto fR
	}
	rw = 135
	*(*uint8)(unsafe.Add(a, uint32(b1)+1)) = uint8(rw)
	kt = b1 + 2
	if c8 != 0 {
		goto fS
	}
	gw = 0
fT:
	*(*uint8)(unsafe.Add(a, uint32(b1)+3)) = uint8(gw)
	rx = int32(uint32(gw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b1)+2)) = uint8(rx)
	ku = kt
	gx = b1 + 4
fU:
	if bV != 0 {
		goto fV
	}
fW:
	b1 = gx + bV
	c8 = ku
	eo = eo - 1
	goto fQ
do:
	bT = g
	b0 = d
	gl = bH
	bd = f
	ca = A
	c5 = t
	bU = p
	goto aA
F:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bI)+5)) = uint8(rj)
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	*(*uint16)(unsafe.Add(a, uint32(bI)+3)) = uint16(rk)
	gk = 6
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(gk)
	kg = 135
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(kg)
	*(*uint8)(unsafe.Add(a, uint32(bI)+8)) = uint8(gk)
	rl = 121
	*(*uint16)(unsafe.Add(a, uint32(bI)+6)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 9
	bT = gg
	b0 = gh + gk
	gl = kg
	bd = bI
	ca = gi
	c5 = gj
	bU = -1
	goto aA
fX:
	f8 = A - ra
	if k == 0 {
		goto fY
	}
	ow = base.I64_extend_i32_s(int32(3)) * base.I64_extend_i32_s(f8)
	if ow <= 4294967295 {
		goto fZ
	}
	kc = 1
f0:
	if kc != 0 {
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(2147483627-g) < uint32(kd) {
		goto ai
	}
	gd = g + kd
	ge = d
	gf = f
f1:
	if t == A {
		bK = gd
		bL = ge
		bM = gf
		bN = aa
		bO = ag
		bP = p
		goto e
	}
	ke = 65536
	if t == ke {
		goto f2
	}
	kf = t - A
f3:
	gg = gd
	gh = ge
	bI = gf
	gi = bj
	gj = kf
	goto F
dp:
	if f5 != 7 {
		goto aa
	}
	f6 = 1
	j6 = base.B2i32(A != f6)
	if j6|base.B2i32(t != f6)|cE != f6 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if A == 0 {
		gg = g
		gh = d
		bI = f
		gi = bj
		gj = t
		goto F
	}
	if base.B2i32(t != 65536)|j6 != 0 {
		goto fX
	}
	gg = g
	gh = d
	bI = f
	gi = 1
	gj = 65536
	goto F
dq:
	rb = bD + 98
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rb)
	bK = g
	bL = d + 1
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dr:
	rc = bD + 100
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rc)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
ds:
	rd = bD + 102
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rd)
	bK = g
	bL = j9
	bM = f
	bN = aa
	bO = ag
	bP = p
	goto e
dt:
	f7 = t
	goto du
fY:
	ka = 0
	if ka < f8 {
		goto f4
	}
	kb = ka
f5:
	f9 = d
	gb = kb
	gc = f
	cF = f9
	ga = gb
	eg = gc
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ga == 0 {
		gd = g
		ge = cF
		gf = eg
		goto f1
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2)) = uint8(rh)
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ri)
	f9 = cF + 3
	gb = ga - 1
	gc = cF
	cF = f9
	ga = gb
	eg = gc
	goto f6
f4:
	kb = f8
	goto f5
fZ:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ow)
	kc = 0
	goto f0
f2:
	kf = ke
	goto f3
fE:
	kh = ca + 1
	goto fF
fG:
	cb = kh
	goto fH
fI:
	if base.B2i32(cb != 65536)&base.B2i32(2 <= uint32(cb)) == 0 {
		goto f7
	}
	kj = bd + 4
	if bV != 0 {
		goto f8
	}
f9:
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+3)) = uint8(kk)
	rs = 135
	*(*uint16)(unsafe.Add(a, uint32(bd)+1)) = uint16(rs)
	rt = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rt)
	gp = b0 + 4
	gq = kj
	gr = kk
	kl = bd + 2
ga:
	if cb == 65536 {
		lA = bT
		lB = gp
		lC = gq
		lD = gr
		lE = aa
		lF = ag
		goto ae
	}
	c6 = bT
	em = gp
	gt = kl
	en = gq
	kr = gr
	gu = aa
	gv = ag
	c7 = cb - 1
	goto fN
f7:
	gn = bd + 1
	if bV != 0 {
		goto gb
	}
gc:
	ki = b0 + 1
	if cb == 0 {
		goto gd
	}
	rr = bD - 105
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rr)
	gp = ki
	gq = gn
	gr = bd
	kl = 0
	goto ga
gb:
	base.MemoryCopy(m, gn, bd, bV)
	goto gc
gd:
	rq = 167
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(rq)
	bm = bT
	bn = ki
	bo = gn
	bp = aa
	bq = ag
	br = bU
	goto c
f8:
	base.MemoryCopy(m, kj, bd, bV)
	goto f9
ge:
	ko = aj & base.B2i32(4294967293 < uint32(aa))
	if ko != 0 {
		goto gf
	}
	kp = ag
gg:
	if ko != 0 {
		goto gh
	}
	kq = aa
gi:
	ei = bT
	ej = eh
	ek = kq
	el = kp
	goto aC
fJ:
	eh = b0
	gs = ca - 1
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gs == 0 {
		goto ge
	}
	if bV != 0 {
		goto gk
	}
gl:
	eh = eh + bV
	gs = gs - 1
	goto gj
gk:
	base.MemoryCopy(m, eh, bd, bV)
	goto gl
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
fK:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(ox)
	km = 0
	goto fL
gf:
	kp = f3
	goto gg
gh:
	kq = f2
	goto gi
fM:
	dc = ei
	bJ = ej
	dd = bd
	gM = 0
	de = ek
	df = el
	goto ac
fO:
	ks = k
	goto fP
fR:
	ku = c8
	gx = b1 + 1
	goto fU
fS:
	gw = kt - c8
	goto fT
fV:
	base.MemoryCopy(m, gx, en, bV)
	goto fW
dj:
	kw = S + bi<<2
	goto dk
db:
	kA = 114
	goto dc
dd:
	kC = kB
	goto de
df:
	kE = kD
	goto dg
dh:
	kF = -2
	goto di
c9:
	kJ = kI
	goto da
c0:
	kN = kM
	goto c1
c2:
	ep = kN
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j + 4
	kO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kP = 16
	kQ = int32(uint32(kO) >> (uint(kP) % 32))
	if kQ|base.B2i32(bi != kP) == 0 {
		goto gm
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(kO)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(kQ)
	kR = 16
	if bi == kR {
		goto gn
	}
	kS = 15
gp:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(kS)
	cR = g
	cS = d + 3
	cT = gz
	ct = ep
	goto g
gm:
	rG = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rG)
	cR = g
	cS = d + 1
	cT = gz
	ct = ep
	goto g
gn:
	kS = kR
	goto gp
c5:
	*(*int32)(unsafe.Add(a, uint32(i))) = 199
	bg = c
	goto b
C:
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if rJ != 0 {
		c9 = eq
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = 1
	c9 = eq
	goto p
c6:
	if base.B2i32(l&131072 == 0)|n&1024 != 0 {
		eq = bi
		goto C
	}
	if bi == 4 {
		goto gq
	}
	kW = 170
gr:
	eq = kW
	goto C
c7:
	kV = bi
	goto c8
gq:
	kW = 169
	goto gr
cU:
	rN = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[10])))
	if uint32(rN) < 128 {
		cO = co
		dm = er
		cP = l
		cg = N
		goto l
	}
	goto cV
cW:
	k0 = -2
	goto cX
cY:
	k2 = k1
	goto cZ
cN:
	gC = -1
	goto cO
aE:
	ck = ac
	hR = n
	hS = B
	hT = G
	hU = i
	hV = H
	hW = I
	hX = J
	hY = K
	hZ = L
	fl = lk
	h0 = C
	fm = e
	h1 = k
	cu = ll & 65535
	fn = j + 4
	dE = c
	bS = lr
	h2 = lm
	h3 = O
	h4 = ln
	h5 = lo
	dF = U
	h6 = lp
	h7 = gC
	h8 = lq
	h9 = F
	fo = W
	fp = X
	ia = R
	ib = S
	fq = Y
	goto aP
gs:
	rX = 120
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rX)
	lj = d - w
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(lj)
	rY = int32(uint32(lj) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	lk = g
	ll = rZ
	lm = d
	ln = ex
	lo = eu
	lp = ev
	lq = ew
	lr = d + 3
	goto aE
cQ:
	li = 3
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	lk = g + li
	ll = lb
	lm = w
	ln = x
	lo = u
	lp = z
	lq = v
	lr = rW + H + li
	goto aE
cP:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if rP != 120 {
		goto gt
	}
	if base.B2i32(h != u)|base.B2i32(o != v) != 0 {
		goto gu
	}
	gD = x
	es = z
	et = u
gv:
	k6 = -2
	k7 = -3
	k8 = base.B2i32(uint32(k7) < uint32(et)) & base.B2i32(uint32(k7) < uint32(r)) & base.B2i32(uint32(h) < uint32(k6))
	if k8 != 0 {
		goto gw
	}
	gE = r
gx:
	if (gE^gD)&-3 != 0 {
		eu = et
		ev = es
		ew = v
		ex = k6
		goto aF
	}
	if k8 != 0 {
		goto gy
	}
	k9 = s
gz:
	if es != k9 {
		goto gA
	}
	la = gE | gD
gB:
	eu = et
	ev = es
	ew = v
	ex = la
aF:
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if rQ<<16 == -2147418112 {
		goto gs
	}
	gF = d - w
	da = w
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	gG = 8
	rT = gF<<(uint(gG)%32) | int32(uint32(gF&65280)>>(uint(gG)%32))
	*(*uint16)(unsafe.Add(a, uint32(da)+1)) = uint16(rT)
	gH = rR | rS<<(uint(gG)%32)
	if gH != 0 {
		gF = gH
		da = da - gH
		goto gC
	}
	lc = eu
	ld = ex
	le = ev
	lf = ew
	goto cR
gt:
	eu = h
	ev = s
	ew = o
	ex = r
	goto aF
gu:
	k3 = base.B2i32(uint32(u) < 4294967294) & base.B2i32(4294967293 < uint32(x))
	if k3 != 0 {
		goto gD
	}
	k4 = x
gE:
	if k3 != 0 {
		goto gF
	}
	k5 = z
gG:
	gD = k4
	es = k5
	et = -2
	goto gv
gD:
	k4 = u
	goto gE
gF:
	k5 = v
	goto gG
gw:
	gE = h
	goto gx
gy:
	k9 = o
	goto gz
gA:
	la = -2
	goto gB
cT:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	fe = gB
	ff = c
	goto r
cL:
	*(*uint32)(unsafe.Add(a, uint32(c+32))) = uint32(oy)
	ls = 0
	goto cM
cJ:
	ez = cp + (db + gJ)
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	gK = gI - db
	*(*uint8)(unsafe.Add(a, uint32(cp+2))) = uint8(gK)
	lw = 8
	lx = int32(uint32(gK) >> (uint(lw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cp+1))) = uint8(lx)
	r3 = 121
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(ez)+2)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(ez)+1)) = uint8(lx)
	ly = r1 | r2<<(uint(lw)%32)
	if ly != 0 {
		goto gH
	}
	lz = 0
gI:
	gL = 3
	cp = cp + gL
	db = lz
	gI = gI + gL
	gJ = gJ - gL
	goto cI
gH:
	lz = db - ly
	goto gI
ad:
	if k != 0 {
		cG = dg
		goto G
	}
	if bU < 0 {
		goto gJ
	}
	if dg != 139 {
		cG = dg
		goto G
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r7+(bE+r8<<8)))))
	if r9 == 120 {
		cG = 139
		goto G
	}
	gO = 144
gK:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(gO)
	cG = gO
G:
	if cE != 0 {
		goto gL
	}
	se = bD + 122
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(se)
	bm = dc
	bn = bJ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
cH:
	lI = 135
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lI)
	dg = lI
	goto ad
gJ:
	gO = dg + 5
	goto gK
gL:
	lJ = cG & 255
	if base.B2i32(lJ != 144)&base.B2i32(lJ != 139) == 0 {
		goto gM
	}
	sb = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(sb)
	sc = 124
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(sc)
	gQ = bJ
gN:
	if gM != 0 {
		goto gO
	}
gP:
	if 2 <= uint32(ca) {
		eB = dc
		ce = gQ
		eC = dd
		eD = de
		eE = df
		eF = bU
		goto X
	}
	bm = dc
	bn = gQ
	bo = dd
	bp = de
	bq = df
	br = bU
	goto c
gM:
	lK = 0 - lH
	lL = 3 - lK
	if lL != 0 {
		goto gQ
	}
gR:
	if cG&255 == 139 {
		goto gS
	}
	lM = -115
gT:
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(lM)
	lN = 6
	gP = lN - lK
	*(*uint8)(unsafe.Add(a, uint32(bJ)+5)) = uint8(gP)
	lO = int32(uint32(gP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(lO)
	sa = 124
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(sa)
	*(*uint8)(unsafe.Add(a, uint32(bE)+2)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(bE)+1)) = uint8(lO)
	gQ = bJ + lN
	goto gN
gQ:
	base.MemoryCopy(m, bE+3, bE, lL)
	goto gR
gS:
	lM = -120
	goto gT
gO:
	sd = 153
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(sd)
	goto gP
gU:
	lV = 1
	if base.B2i32(t == lV)&base.B2i32(A == lV) != 0 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	lW = 255
	lX = 52
	lY = 0
	if 1 < uint32((bH-15)&lW) {
		bF = lY
		cH = lW
		cI = lX
		cc = -1
		b2 = aa
		b3 = ag
		goto o
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	si = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bF = lY
	cH = sh
	cI = lX
	cc = si
	b2 = aa
	b3 = ag
	goto o
cy:
	if bH == 163 {
		bm = g
		bn = d
		bo = f
		bp = aa
		bq = ag
		br = p
		goto c
	}
	if uint32(bH) < 23 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 110
	bg = c
	goto b
cz:
	lS = gT
	dh = 0
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.I32_extend8_s(lS) <= -65 {
		goto gW
	}
	gU = 1 - dh
	if gU != 0 {
		goto gX
	}
gY:
	bF = gU
	cH = 255
	cI = gS
	cc = gR
	b2 = aa
	b3 = ag
	goto o
gW:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh-2))))
	lS = sf
	dh = dh - 1
	goto gV
gX:
	base.MemoryCopy(m, c+68, d+dh-1, gU)
	goto gY
cA:
	lZ = 1
	ma = f + lZ
	if t != lZ {
		goto gZ
	}
	sk = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sk)
	bt = ma
	goto f
g0:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(t)
	sl = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(sl)
	sm = cd + 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sm)
	bt = f + 3
	goto f
gZ:
	if t != 65536 {
		goto g0
	}
	sj = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sj)
	bt = ma
	goto f
cB:
	if t == 1 {
		bm = g
		bn = d
		bo = f
		bp = b2
		bq = b3
		br = p
		goto c
	}
	if t != 65536 {
		mb = t - 1
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(mb)
		so = cd + 39
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(so)
		sp = int32(uint32(mb) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(sp)
		bt = d + 3
		goto f
	}
	sn = cd + 35
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(sn)
	bt = f + 1
	goto f
cC:
	if bF != 0 {
		goto g1
	}
g2:
	bW = bF + gV
	goto ab
g1:
	base.MemoryCopy(m, gV, c+68, bF)
	goto g2
cD:
	ss = cd + 33
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ss)
	bt = bW + 1
	goto f
cE:
	st = cd + 37
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(st)
	bt = bW + 1
	goto f
cF:
	if bF != 0 {
		goto g3
	}
g4:
	bK = g
	bL = bF + bt
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
g3:
	base.MemoryCopy(m, bt, c+68, bF)
	goto g4
cG:
	bK = g
	bL = bt + 1
	bM = f
	bN = b2
	bO = b3
	bP = p
	goto e
cv:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+2)))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+1)))
	dj = sA + (b4 + sB<<8)
	goto B
cu:
	dj = b4 + 33
	goto B
Y:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11]))))
	di = b4 + sy
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = di
	if q == 0 {
		b5 = di
		goto A
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(di-1))))
	if uint32(mg) < 192 {
		b5 = di
		goto A
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(mg&63)+uint32(_consts[12]))))
	dj = di + sz
	goto B
cs:
	md = base.B2i32(uint32(mc) <= 25)
	goto ct
cw:
	mf = me
	goto cx
Z:
	if eG != 0 {
		goto g5
	}
g6:
	sC = 133
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(sC)
	sD = 121
	*(*uint8)(unsafe.Add(a, uint32(ce)+3)) = uint8(sD)
	eH = eG + 3
	*(*uint8)(unsafe.Add(a, uint32(ce)+5)) = uint8(eH)
	gX = 8
	sE = int32(uint32(eH) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ce)+4)) = uint8(sE)
	sF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	sG = eH<<(uint(gX)%32) | int32(uint32(eH&65280)>>(uint(gX)%32))
	*(*uint16)(unsafe.Add(a, uint32(sF)+1)) = uint16(sG)
	bm = eB
	bn = ce + 6
	bo = eC
	bp = eD
	bq = eE
	br = eF
	goto c
g5:
	base.MemoryCopy(m, b5+3, b5, eG)
	goto g6
cq:
	ml = gY
	goto cr
cn:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ha != 0 {
		goto g7
	}
	mO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mP = -2
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mQ = g9 & base.B2i32(uint32(mO) < uint32(mP)) & base.B2i32(uint32(s4) < uint32(mP))
	if mQ != 0 {
		goto g8
	}
	mR = r
g9:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if mQ != 0 {
		goto ha
	}
	mS = s
hb:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = h
	aB = f
	aC = h
	aD = o
	aE = l
	aF = o
	aG = mR
	aH = r
	aI = mS
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = 0
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hc:
	sW = 149
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(sW)
	if k != 0 {
		mT = dk
		goto co
	}
	sX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = sX
	ab = c
	az = dk
	aA = h
	aB = f
	aC = bh
	aD = o
	aE = l
	aF = ah
	aG = r
	aH = be
	aI = s
	aJ = cf
	aK = D
	aL = T
	aM = bf
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = aj
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
ci:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+94)))
	sR = sQ - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+94)) = uint16(sR)
	cM = dk
	goto y
ck:
	if eM == 0 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 154
	bg = c
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(i))) = 127
	bg = c
	goto b
cm:
	mA = -2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = mA
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mA
	cM = dk
	goto y
g7:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mC = -1
	if base.B2i32(cN == mC)|base.B2i32(h != mC) == 0 {
		goto hd
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if base.B2i32(uint32(mF) < 4294967294)|base.B2i32(4294967293 < uint32(cN)) == mE {
		goto he
	}
	mH = mF
hf:
	dl = mH
	mI = o
	mJ = h
	mK = mE
	mL = h
hg:
	s2 = base.B2i32(uint32(dl) < 4294967294)
	if uint32(dl) < 4294967294 {
		goto hh
	}
	mM = r
hi:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(dl) < 4294967294 {
		goto hj
	}
	mN = s
hk:
	ak = ac
	al = n
	am = B
	an = G
	ao = i
	ap = H
	aq = I
	ar = J
	as = K
	at = L
	au = g
	av = C
	aw = e
	ax = k
	ay = mB
	ab = c
	az = cM
	aA = mJ
	aB = f
	aC = mL
	aD = mI
	aE = l
	aF = o
	aG = mM
	aH = r
	aI = mN
	aJ = cf
	aK = D
	aL = T
	aM = s
	aN = w
	aO = q
	aP = N
	aQ = O
	aR = x
	aS = u
	aT = Z
	aU = y
	aV = mK
	aW = cq
	aX = U
	aY = z
	aZ = V
	a0 = E
	a1 = v
	a2 = F
	a3 = ad
	a4 = ae
	a5 = P
	a6 = Q
	a7 = af
	a8 = W
	a9 = X
	ba = R
	bb = S
	bc = Y
	goto a
hd:
	sY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	sZ = base.B2i32(uint32(cN) < 4294967294)
	if uint32(cN) < 4294967294 {
		goto hl
	}
	mD = o
hm:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dl = s0
	mI = mD
	mJ = cN
	mK = sZ
	mL = -2
	goto hg
hl:
	mD = sY
	goto hm
he:
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s1
	mG = cN | sM
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mG
	mH = mG
	goto hf
hh:
	mM = dl
	goto hi
hj:
	mN = s3
	goto hk
g8:
	mR = mO
	goto g9
ha:
	mS = s5
	goto hb
cp:
	*(*int32)(unsafe.Add(a, uint32(i))) = 120
	bg = c
	goto b
cg:
	mW = N
	goto ch
b9:
	he = mY
	goto ca
hn:
	eN = eN + 1
	hf = hf + 4
	goto cb
cc:
	ta = *(*int32)(unsafe.Add(a, uint32(hf)))
	if ta < cO {
		goto hn
	}
	eO = eN
	goto cd
cf:
	tb = eP&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(mX+eQ))) = uint8(tb)
	eP = int32(uint32(eP) >> 6)
	eQ = eQ - 1
	goto ce
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bG
	eS = fd - bG + eS
	m0 = bw
	m1 = bx
	m2 = 1
	m3 = by
	m4 = bz
	m5 = bA
	goto bX
d:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	uu = base.B2i32(uint32(fd) <= uint32(bG))
	if uint32(fd) <= uint32(bG) {
		goto hp
	}
	ok = 1
hq:
	if base.B2i32(k == 0)|uu != 0 {
		cr = bw
		b6 = bx
		bX = fd
		hg = ok
		bu = by
		bs = bz
		bk = bA
		goto bY
	}
	goto ho
aG:
	bw = oj
	bx = b6 + 8
	by = hh
	bz = oh
	bA = oi
	goto d
aH:
	oh = bs
	oi = nf
	oj = 1
	goto aG
H:
	bw = b7
	bx = bQ
	by = 1
	bz = bs
	bA = bk
	goto d
bZ:
	if bY != -2147155968 {
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ci = t1
	cs = b6 + 8
hs:
	switch ci - 10 {
	case 0, 3:
		goto ht
	default:
	}
hu:
	t3 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if t3|65536 == -2145452032 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t7 = Fn2369(m, c+96, c+92, l, n, e, ci, ci)
	a = m.M
	b = m.StepsLeft
	bw = t7 + cr
	bx = cs
	by = bu
	bz = bs
	bA = bk
	goto d
hr:
	hh = base.B2i32(bY == -2145583104)
	m6 = 0
	if base.B2i32(hh == m6)&base.B2i32(bY != -2145648640) == m6 {
		goto hw
	}
	if 0 <= bY {
		ci = bY
		cs = bQ
		goto hs
	}
	if bY&-65536 != -2145910784 {
		goto hx
	}
	b7 = cr + 1
	nn = bY & 65535
	switch nn - 6 {
	case 0:
		goto hy
	case 1:
		goto hz
	case 2:
		goto hA
	case 3:
		goto hB
	case 4:
		goto hC
	case 5:
		goto hD
	default:
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	case 9, 10:
		goto hE
	case 12:
		goto hF
	case 13:
		goto hG
	case 14:
		goto hH
	case 15:
		goto hI
	}
hw:
	hi = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 3 <= hi {
		goto hJ
	}
	m7 = 0
hK:
	if l&8 != 0 {
		goto hL
	}
	dn = hi
hM:
	if base.B2i32(n&2048 == eR)&int32(uint32(l)>>17) != 0 {
		goto hN
	}
	nf = bk
hO:
	hj = dn * 12
	tf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[13])))
	eT = y + tf
	uB = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uE
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[14])))
	ng = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[15])))
	if ng < 0 {
		goto I
	}
	nh = ng + y
	if hk < 0 {
		goto hP
	}
	dp = 0
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 32 {
		goto I
	}
	nj = c + 32 + dp
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(dp+nh))))
	tl = tj | tk
	*(*uint8)(unsafe.Add(a, uint32(nj))) = uint8(tl)
	dp = dp + 1
	goto hQ
hJ:
	m7 = hi
	goto hK
hL:
	dn = m7
	goto hM
hN:
	if uint32(dn-8) <= 2 {
		goto hR
	}
	if q != 0 {
		goto hS
	}
	ne = 0
hT:
	nf = ne | bk
	goto hO
hR:
	m8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + m8
	if bY == -2145583104 {
		goto hU
	}
	m9 = 3
hV:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = na + 1
	if dn == 9 {
		goto hW
	}
	nb = 16
hX:
	if dn == 8 {
		goto hY
	}
	nc = nb
hZ:
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nd + 1
	te = 0
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(te)
	oh = m8
	oi = bk
	oj = cr
	goto aG
hU:
	m9 = 4
	goto hV
hW:
	nb = 15
	goto hX
hY:
	nc = 14
	goto hZ
hS:
	ne = hh
	goto hT
I:
	nk = hk >> 31
	switch nk ^ -1 + (hk ^ nk) {
	case 0:
		goto h0
	case 1:
		goto h1
	default:
	}
aI:
	if bY != -2145583104 {
		goto h2
	}
	dr = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr == 32 {
		goto aH
	}
	nm = c + 96 + dr
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dr))))
	tv = tt | (tu ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(tv)
	dr = dr + 1
	goto h3
hP:
	do = 0
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == 32 {
		goto I
	}
	ni = c + 32 + do
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	th = int32(*(*uint8)(unsafe.Add(a, uint32(do+nh))))
	ti = tg & (th ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(ti)
	do = do + 1
	goto h4
h1:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	tp = to & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(tp)
	goto aI
h0:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	tn = tm & 195
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(tn)
	goto aI
h2:
	dq = 0
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == 32 {
		goto aH
	}
	nl = c + 96 + dq
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c+32+dq))))
	ts = tq | tr
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(ts)
	dq = dq + 1
	goto h5
hx:
	*(*int32)(unsafe.Add(a, uint32(i))) = 189
	bg = c
	goto b
hE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	nU = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if nn == 16 {
		goto h6
	}
	nV = 4
h7:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(nV)
	nW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hr = 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nW + hr
	t0 = int32(uint32(nU) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(nW))) = uint8(t0)
	nX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = nX + hr
	*(*uint8)(unsafe.Add(a, uint32(nX))) = uint8(nU)
	bw = cr
	bx = b6 + 8
	by = bu
	bz = hr
	bA = bk
	goto d
hH:
	nL = c + 96
	nM = c + 92
	tX = 10724160
	nN = *(*int32)(unsafe.Add(a, _consts[16]))
	if nN != 0 {
		goto h8
	}
h9:
	if ch&524288 != 0 {
		goto ia
	}
	nO = -1
ib:
	hp = tX
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = *(*int32)(unsafe.Add(a, uint32(hp)))
	if nP != -1 {
		goto id
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hI:
	eX = 10724160
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(eX)))
	if ho != -1 {
		goto ig
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hF:
	ny = c + 96
	nz = c + 92
	tR = 10724080
	nA = *(*int32)(unsafe.Add(a, _consts[17]))
	if nA != 0 {
		goto ih
	}
ii:
	if ch&524288 != 0 {
		goto ij
	}
	nB = -1
ik:
	hm = tR
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(hm)))
	if nC != -1 {
		goto im
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hG:
	eU = 10724080
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(eU)))
	if hl != -1 {
		goto io
	}
	bw = b7
	bx = bQ
	by = bu
	bz = bs
	bA = bk
	goto d
hA:
	dx = 0
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx == 32 {
		goto H
	}
	nt = c + 96 + dx
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(dx+y))))
	tN = tL | (tM ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nt))) = uint8(tN)
	dx = dx + 1
	goto ip
hB:
	dw = 0
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	ns = c + 96 + dw
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(dw+y))))
	tK = tI | tJ
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(tK)
	dw = dw + 1
	goto iq
hC:
	dv = 0
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 32 {
		goto H
	}
	nr = c + 96 + dv
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(dv+Q))))
	tH = tF | (tG ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tH)
	dv = dv + 1
	goto ir
hD:
	du = 0
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	nq = c + 96 + du
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nq))))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(du+Q))))
	tE = tC | tD
	*(*uint8)(unsafe.Add(a, uint32(nq))) = uint8(tE)
	du = du + 1
	goto is
hy:
	dt = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 32 {
		goto H
	}
	np = c + 96 + dt
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(dt+P))))
	tB = tz | (tA ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tB)
	dt = dt + 1
	goto it
hz:
	ds = 0
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds == 32 {
		bw = b7
		bx = bQ
		by = bu
		bz = bs
		bA = bk
		goto d
	}
	no = c + 96 + ds
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ds+P))))
	ty = tw | tx
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(ty)
	ds = ds + 1
	goto iu
io:
	nu = hl
	nv = eU
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = nu + 1
	eV = nv + 4
	tO = *(*int32)(unsafe.Add(a, uint32(eV)))
	if nw == tO {
		nu = nw
		nv = eV
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = hl
	nx = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nx
	tP = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.StepsLeft = b - 1
	tQ = Fn2369(m, c+96, c+92, ch, n, e, tP, nx)
	a = m.M
	b = m.StepsLeft
	eU = eV
	goto in
ih:
	m.StepsLeft = b - 1
	tS = Fn2364(m, ny, nz, ch, n, e, 0, nA-1)
	a = m.M
	b = m.StepsLeft
	goto ii
ij:
	nB = 1114111
	goto ik
im:
	nD = hm
	nE = nC
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = nE + 1
	hn = nD + 4
	eW = *(*int32)(unsafe.Add(a, uint32(hn)))
	if nF == eW {
		nD = hn
		nE = eW
		goto iw
	}
	if eW == -1 {
		goto ix
	}
	nG = eW - 1
iy:
	m.StepsLeft = b - 1
	tT = Fn2364(m, ny, nz, ch, n, e, nF, nG)
	a = m.M
	b = m.StepsLeft
	hm = hn
	goto il
ix:
	nG = nB
	goto iy
ig:
	nH = ho
	nI = eX
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = nH + 1
	eY = nI + 4
	tU = *(*int32)(unsafe.Add(a, uint32(eY)))
	if nJ == tU {
		nH = nJ
		nI = eY
		goto iz
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ho
	nK = *(*int32)(unsafe.Add(a, uint32(eY-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = nK
	tV = *(*int32)(unsafe.Add(a, uint32(eX)))
	m.StepsLeft = b - 1
	tW = Fn2369(m, c+96, c+92, ch, n, e, tV, nK)
	a = m.M
	b = m.StepsLeft
	eX = eY
	goto ie
h8:
	m.StepsLeft = b - 1
	tY = Fn2364(m, nL, nM, ch, n, e, 0, nN-1)
	a = m.M
	b = m.StepsLeft
	goto h9
ia:
	nO = 1114111
	goto ib
id:
	nQ = hp
	nR = nP
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = nR + 1
	hq = nQ + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	if nS == eZ {
		nQ = hq
		nR = eZ
		goto iA
	}
	if eZ == -1 {
		goto iB
	}
	nT = eZ - 1
iC:
	m.StepsLeft = b - 1
	tZ = Fn2364(m, nL, nM, ch, n, e, nS, nT)
	a = m.M
	b = m.StepsLeft
	hp = hq
	goto ic
iB:
	nT = nO
	goto iC
h6:
	nV = 3
	goto h7
ht:
	t2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t2 | 2048
	goto hu
hv:
	nY = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if nY != -2147155968 {
		goto iD
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	e0 = t4
	nZ = cs + 12
iE:
	switch e0 - 10 {
	case 0, 3:
		goto iF
	default:
	}
iG:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = e0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = ci
	m.StepsLeft = b - 1
	t6 = Fn2369(m, c+96, c+92, l, n, e, ci, e0)
	a = m.M
	b = m.StepsLeft
	bw = t6 + cr
	bx = nZ
	by = bu
	bz = bs
	bA = bk
	goto d
iD:
	e0 = nY
	nZ = cs + 8
	goto iE
iF:
	t5 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = t5 | 2048
	goto iG
b0:
	hs = n0
	goto b1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = fb + 1
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(un)
	ob = base.B2i32(bv == -2146566144)
	if bs != 0 {
		goto iH
	}
	hA = ob
iI:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(hA)
	uo = 112
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(uo)
	if 0 < cr {
		goto iJ
	}
	us = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hB = us
iK:
	of = hB - f
	og = 8
	ut = of<<(uint(og)%32) | int32(uint32(of&65280)>>(uint(og)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+1)) = uint16(ut)
	hF = eS
	hG = hB
	hH = hs
	goto w
aJ:
	n6 = 256
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ht = 0
	n8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if ht < n8 {
		goto iL
	}
	hu = ht
iM:
	e3 = ht
	hv = 10724288
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e3 != hu {
		goto iO
	}
	e4 = hu
iP:
	e5 = n6
	e6 = e4
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < e6 {
		goto iR
	}
	uf = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[1])))
	ug = uf | e5
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = e4 + 1 + uh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hw
	n9 = 1114111
	hx = 0
	oa = *(*int32)(unsafe.Add(a, _consts[0]))
	if hx < oa {
		goto iS
	}
	hy = hx
iT:
	e7 = hx
	hz = 10724288
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e7 != hy {
		goto iV
	}
	e8 = hy
iW:
	e9 = n9
	fa = e8
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < fa {
		goto iY
	}
	uk = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[1])))
	ul = uk | e9
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = e8 + 1 + um
	goto J
b2:
	n1 = mZ | bs
	goto b3
b4:
	if bk == 0 {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t9)
	if q != 0 {
		goto aJ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fb = ua
	goto J
iZ:
	n3 = 0
	if mZ|base.B2i32(q == n3)|(base.B2i32(bu == n3)|base.B2i32(bv == -2146566144)) != 0 {
		fb = bX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX + 1
	t8 = 2
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(t8)
	goto aJ
b5:
	n4 = 110
	goto b6
b7:
	e1 = d + 1
	if bv != -2146566144 {
		goto i0
	}
	e2 = 0
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e2 != 32 {
		n5 = c + 96 + e2
		ub = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
		uc = ub ^ -1
		*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(uc)
		e2 = e2 + 1
		goto i1
	}
i0:
	uF = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(e1)+24)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(e1)+16)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(e1))) = uI
	goto b8
iL:
	hu = n8
	goto iM
i2:
	e3 = e3 + 1
	hv = hv + 4
	goto iN
iO:
	ud = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ud < n6 {
		goto i2
	}
	e4 = e3
	goto iP
iR:
	ue = e5&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n7+e6))) = uint8(ue)
	e5 = int32(uint32(e5) >> 6)
	e6 = e6 - 1
	goto iQ
iS:
	hy = oa
	goto iT
i3:
	e7 = e7 + 1
	hz = hz + 4
	goto iU
iV:
	ui = *(*int32)(unsafe.Add(a, uint32(hz)))
	if ui < n9 {
		goto i3
	}
	e8 = e7
	goto iW
iY:
	uj = e9&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(hw+fa))) = uint8(uj)
	e9 = int32(uint32(e9) >> 6)
	fa = fa - 1
	goto iX
iH:
	hA = ob | 4
	goto iI
iJ:
	up = hA | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(up)
	oc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	od = oc - bG
	if od != 0 {
		goto i4
	}
i5:
	if base.B2i32(bv != -2146566144)|bs != 0 {
		goto aK
	}
	fc = 0
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fc == 32 {
		goto aK
	}
	oe = c + 96 + fc
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	ur = uq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(ur)
	fc = fc + 1
	goto i6
i4:
	base.MemoryCopy(m, d+36, bG, od)
	goto i5
aK:
	uJ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(bG))) = uM
	hB = oc + 32
	goto iK
hp:
	ok = hg
	goto hq
bK:
	ol = 30
	goto bL
bM:
	base.MemoryCopy(m, om, c+68, cQ)
	goto bN
bO:
	uv = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = uv | 2048
	goto bP
bQ:
	hE = -2
	if on == 0 {
		goto i7
	}
	if cQ == 1 {
		goto i8
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(hD-1))))
	ux = *(*int32)(unsafe.Add(a, uint32(e)+160))
	dy = uw
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = ux
	goto k
i7:
	oo = -2
	dy = s
	dz = oo
	dA = hE
	dB = o
	dC = ah
	dD = oo
	goto k
i8:
	dy = s
	dz = cg
	dA = hE
	dB = hC
	dC = ah
	dD = r
	goto k
bR:
	dy = s
	dz = h
	dA = h
	dB = o
	dC = o
	dD = r
	goto k
bS:
	op = cg
	goto bT
bU:
	oq = cP
	goto bV
}
func Fn7693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L6, v, du, L8, L9, Ma, c, j, Mb, Mc, Md, t6, kE, u, n int32
	var t7, t8, w, kF, t9, Me, kG, ua, ub, dv, Mf, kH, dw, Mg, uc, kI int32
	var eS, dx, kJ, ud, Mh, kK, ue, uf, dy, Mi, kL, dz, Mj, ug, kM, kN int32
	var uh, Mk, kO, ui, uj, dA, Ml, kP, dB, Mm, uk, kQ, kR, ul, Mn, kS int32
	var um, un, dC, Mo, kT, dD, Mp, uo, kU, kV, up, Mq, kW, uq, ur, dE int32
	var Mr, kX, dF, Ms, us, kY, kZ, ut, Mt, k0, uu, uv, dG, Mu, k1, dH int32
	var Mv, uw, k2, C, dI, ux, uy, k3, Mw, uz, eT, uA, Mx, My, uB, uC int32
	var uD, uE, uF, Mz, MA, MB, MC, eU, MD, ME, MF, MG, MH, MI, MJ, MK int32
	var ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, dJ, cb, eV, uG, ay, k4 int32
	var uH, MV, k5, uI, uJ, dK, MW, k6, dL, MX, uK, k7, eW, cc, dM, dN int32
	var k8, uL, MY, k9, uM, uN, dO, MZ, la, dP, M0, uO, lb, M1, M2, eX int32
	var cd, dQ, eY, uP, eZ, lc, uQ, e0, uR, uS, e1, ld, uT, e2, uU, e3 int32
	var le, uV, uW, e4, uX, uY, az, bz, dR, bA, M3, e5, e6, lf, lg, uZ int32
	var lh, u0, u1, li, e7, e8, e9, ce, cf, cg, fa, fb, u2, u3, lj, u4 int32
	var u5, u6, fc, fd, M4, u7, M5, M6, M7, D, t, dS, u8, u9, lk, M8 int32
	var va, fe, vb, M9, Na, vc, vd, ve, vf, vg, Nb, Nc, Nd, Ne, ff, Nf int32
	var Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv int32
	var Nw, dT, vh, ll, vi, Nx, lm, vj, vk, dU, Ny, ln, dV, Nz, vl, lo int32
	var fg, dW, lp, vm, NA, lq, vn, vo, dX, NB, lr, dY, NC, vp, ls, vq int32
	var ND, lt, vr, NE, lu, vs, vt, dZ, NF, lv, d0, NG, vu, lw, NH, lx int32
	var vv, NI, ly, vw, vx, d1, NJ, lz, d2, NK, vy, lA, fh, d3, lB, vz int32
	var NL, lC, vA, vB, d4, NM, lD, d5, NN, vC, lE, lF, vD, NO, lG, vE int32
	var vF, d6, NP, lH, d7, NQ, vG, lI, vH, E, d8, vI, vJ, lJ, NR, vK int32
	var fi, vL, NS, NT, vM, vN, vO, vP, vQ, NU, NV, NW, NX, fj, NY, NZ int32
	var N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, lK, lL, lM, Oj, vR, Ok, Ol, Om, lN, lO, lP, On, vS int32
	var Oo, Op, Oq, lQ, lR, lS, Or, vT, Os, Ot, Ou, lT, lU, lV, Ov, vU int32
	var Ow, Ox, Oy, lW, lX, lY, Oz, vV, OA, lZ, l2, l3, OB, vW, OC, d9 int32
	var ea, OD, vX, OE, OF, aA, OG, OH, d, vY, vZ, v0, OI, l4, v1, eb int32
	var v2, v3, l5, fk, l6, l7, v4, v5, l8, v6, v7, v8, v9, wa, wb, OJ int32
	var wc, OK, wd, we, wf, wg, l9, at, wh, OL, OM, aB, ma, ON, OO, mb int32
	var mc, wi, OP, wj, wk, wl, md, me, OQ, mf, wm, fl, wn, h, wo, wp int32
	var OR, OS, mg, wq, mh, mi, F, mj, mk, ml, wr, q, ws, fm, fn, OT int32
	var K, mm, mn, mo, x, fo, mp, wt, bB, wu, ch, aC, wv, fp, mq, fq int32
	var ww, wx, mr, wy, fr, ms, wz, mt, wA, fs, mu, ft, mv, wB, bC, wC int32
	var ci, aD, wD, fu, mw, fv, wE, wF, mx, wG, fw, my, wH, mz, wI, fx int32
	var mA, k, fy, mB, wJ, bD, wK, cj, aE, wL, fz, mC, fA, wM, wN, mD int32
	var wO, fB, mE, wP, mF, wQ, fC, mG, fD, mH, wR, bE, wS, ck, aF, wT int32
	var fE, mI, fF, wU, wV, mJ, wW, fG, mK, wX, mL, wY, fH, mM, fI, mN int32
	var wZ, bF, w0, cl, aG, w1, fJ, mO, fK, w2, w3, mP, w4, fL, mQ, w5 int32
	var mR, w6, fM, mS, cm, cn, f, mT, fN, w7, w8, w9, ec, bG, fO, V int32
	var fP, mU, xa, bH, xb, co, aH, xc, fQ, mV, fR, xd, xe, mW, xf, fS int32
	var mX, xg, mY, xh, fT, mZ, W, fU, m0, xi, bI, xj, cp, aI, xk, fV int32
	var m1, fW, xl, xm, m2, xn, fX, m3, xo, m4, xp, fY, m5, fZ, f0, X int32
	var f1, m6, xq, bJ, xr, cq, aJ, xs, f2, m7, f3, xt, xu, m8, xv, f4 int32
	var m9, xw, na, xx, f5, nb, Y, f6, nc, xy, bK, xz, cr, aK, xA, f7 int32
	var nd, f8, xB, xC, ne, xD, f9, nf, xE, ng, xF, ga, nh, bL, ni, gb int32
	var xG, xH, xI, ed, nj, Z, gc, nk, xJ, bM, xK, cs, aL, xL, gd, nl int32
	var ge, xM, xN, nm, xO, gf, nn, xP, no, xQ, gg, np, bN, ct, nq, gh int32
	var xR, xS, xT, ee, OU, OV, nr, xU, H, ef, gi, xV, ns, OW, aa, gj int32
	var nt, xW, bO, xX, cu, aM, xY, gk, nu, gl, xZ, x0, nv, x1, gm, nw int32
	var x2, nx, x3, gn, ny, bP, nz, gp, x4, x5, x6, eg, cv, aN, OX, x7 int32
	var OY, x8, ab, gq, nA, x9, bQ, ya, cw, aO, yb, gr, nB, gs, yc, yd int32
	var nC, ye, gt, nD, yf, nE, yg, gu, nF, gv, ac, gw, nG, yh, bR, yi int32
	var cx, aP, yj, gx, nH, gy, yk, yl, nI, ym, gz, nJ, yn, nK, yo, gA int32
	var nL, ad, gB, nM, yp, bS, yq, cy, aQ, yr, gC, nN, gD, ys, yt, nO int32
	var yu, gE, nP, yv, nQ, yw, gF, nR, ae, gG, nS, yx, bT, yy, cz, aR int32
	var yz, gH, nT, gI, yA, yB, nU, yC, gJ, nV, yD, nW, yE, gK, nX, gL int32
	var af, gM, nY, yF, bU, yG, cA, aS, yH, gN, nZ, gO, yI, yJ, n0, yK int32
	var gP, n1, yL, n2, yM, gQ, n3, ag, gR, n4, yN, bV, yO, cB, aT, yP int32
	var gS, n5, gT, yQ, yR, n6, yS, gU, n7, yT, n8, yU, gV, n9, bW, oa int32
	var gW, yV, yW, yX, eh, yY, ob, yZ, OZ, y0, oc, y1, y2, O0, gX, y3 int32
	var y4, od, ei, y5, O1, y6, oe, of, O2, y7, y8, y9, O3, O4, O5, gY int32
	var og, gZ, oh, oi, oj, O6, O7, O8, O9, g0, g1, ok, za, zb, Pa, zc int32
	var Pb, Pc, Pd, g2, g3, ol, zd, ze, Pe, zf, Pf, Pg, Ph, g4, om, g5 int32
	var on, oo, op, Pi, Pj, Pk, Pl, g6, g7, oq, zg, zh, Pm, zi, Pn, Po int32
	var Pp, g8, g9, or, zj, zk, Pq, zl, Pr, Ps, Pt, ha, os, hb, ot, ou int32
	var ov, Pu, Pv, Pw, Px, hc, hd, ow, zm, zn, Py, zo, Pz, PA, PB, he int32
	var hf, ox, zp, zq, PC, zr, PD, PE, PF, hg, oy, hh, oz, oA, oB, PG int32
	var PH, PI, PJ, hi, hj, oC, zs, zt, PK, zu, PL, PM, PN, hk, hl, oD int32
	var zv, zw, PO, zx, PP, PQ, PR, hm, oE, hn, oF, oG, oH, PS, PT, PU int32
	var PV, ho, hp, oI, zy, zz, PW, zA, PX, PY, PZ, hq, hr, oJ, zB, zC int32
	var P0, zD, P1, P2, P3, hs, oK, ht, oL, oM, oN, P4, P5, P6, P7, hu int32
	var hv, oO, zE, zF, P8, zG, P9, Qa, Qb, hw, hx, oP, zH, zI, Qc, zJ int32
	var Qd, Qe, Qf, hy, oQ, hz, oR, oS, oT, Qg, Qh, Qi, Qj, hA, hB, oU int32
	var zK, zL, Qk, zM, Ql, Qm, Qn, hC, hD, oV, zN, zO, Qo, zP, Qp, hE int32
	var hF, oW, zQ, zR, Qq, zS, zT, Qr, oX, aU, oY, hG, zU, zV, zW, ej int32
	var zX, Qs, zY, Qt, Qu, oZ, Qv, ek, el, Qw, zZ, Qx, Qy, Qz, aV, QA int32
	var QB, e, z0, z1, z2, QC, o0, z3, em, z4, z5, o1, hH, o2, o3, z6 int32
	var z7, o4, z8, z9, Aa, Ab, Ac, Ad, QD, Ae, QE, Af, Ag, Ah, Ai, au int32
	var o5, Aj, QF, QG, aW, o6, QH, QI, o7, o8, Ak, QJ, Al, Am, An, o9 int32
	var pa, QK, pb, Ao, hI, Ap, i, Aq, Ar, QL, QM, pc, As, pd, pe, G int32
	var pf, pg, ph, At, r, Au, hJ, hK, QN, L, pi, pj, pk, y, hL, hM int32
	var Av, cC, pl, Aw, QO, pm, cD, aX, Ax, hN, pn, Ay, Az, AA, AB, po int32
	var AC, hO, pp, AD, pq, hP, pr, hQ, hR, AE, cE, ps, AF, QP, pt, cF int32
	var aY, AG, hS, pu, AH, AI, AJ, AK, pv, AL, hT, pw, AM, px, hU, py int32
	var l, hV, hW, AN, cG, pz, AO, QQ, pA, cH, aZ, AP, hX, pB, AQ, AR int32
	var AS, AT, pC, AU, hY, pD, AV, pE, hZ, pF, h0, h1, AW, cI, pG, AX int32
	var QR, pH, cJ, a0, AY, h2, pI, AZ, A0, A1, A2, pJ, A3, h3, pK, A4 int32
	var pL, h4, pM, h5, h6, A5, cK, pN, A6, QS, pO, cL, a1, A7, h7, pP int32
	var A8, A9, Ba, Bb, pQ, Bc, h8, pR, Bd, pS, h9, pT, g, Be, ia, bX int32
	var Bf, Bg, ib, pU, Bh, ic, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, en, Bq int32
	var Br, bY, id, ah, ie, ig, Bs, cM, pV, Bt, QT, pW, cN, a2, Bu, ih int32
	var pX, Bv, Bw, Bx, By, pY, Bz, ii, pZ, BA, p0, ij, p1, ai, ik, il int32
	var BB, cO, p2, BC, QU, p3, cP, a3, BD, im, p4, BE, BF, BG, BH, p5 int32
	var BI, in, p6, BJ, p7, io, p8, ip, iq, aj, ir, is, BK, cQ, p9, BL int32
	var QV, qa, cR, a4, BM, it, qb, BN, BO, BP, BQ, qc, BR, iu, qd, BS int32
	var qe, iv, qf, ak, iw, ix, BT, cS, qg, BU, QW, qh, cT, a5, BV, iy int32
	var qi, BW, BX, BY, BZ, qj, B0, iz, qk, B1, ql, iA, qm, bZ, B2, iB int32
	var b0, B3, B4, iC, qn, B5, iD, B6, B7, B8, B9, Ca, Cb, Cc, Cd, eo int32
	var Ce, Cf, qo, al, iE, iF, Cg, cU, qp, Ch, QX, qq, cV, a6, Ci, iG int32
	var qr, Cj, Ck, Cl, Cm, qs, Cn, iH, qt, Co, qu, iI, qv, b1, av, Cp int32
	var iJ, b2, Cq, Cr, iK, qw, Cs, iL, Ct, Cu, Cv, Cw, Cx, Cy, Cz, CA int32
	var ep, CB, CC, QY, QZ, qx, CD, I, b3, eq, CE, CF, qy, Q0, am, iM int32
	var iN, CG, cW, qz, CH, Q1, qA, cX, a7, CI, iO, qB, CJ, CK, CL, CM int32
	var qC, CN, iP, qD, CO, qE, iQ, qF, b4, CP, iR, b5, CQ, CR, iS, qG int32
	var CS, iT, CT, CU, CV, CW, CX, CY, CZ, C0, er, C1, C2, cY, a8, Q2 int32
	var C3, Q3, C4, an, iU, iV, C5, cZ, qH, C6, Q4, qI, c0, a9, C7, iW int32
	var qJ, C8, C9, Da, Db, qK, Dc, iX, qL, Dd, qM, iY, qN, iZ, ao, i0 int32
	var i1, De, c1, qO, Df, Q5, qP, c2, ba, Dg, i2, qQ, Dh, Di, Dj, Dk int32
	var qR, Dl, i3, qS, Dm, qT, i4, qU, ap, i5, i6, Dn, c3, qV, Do, Q6 int32
	var qW, c4, bb, Dp, i7, qX, Dq, Dr, Ds, Dt, qY, Du, i8, qZ, Dv, q0 int32
	var i9, q1, aq, ja, jb, Dw, c5, q2, Dx, Q7, q3, c6, bc, Dy, jc, q4 int32
	var Dz, DA, DB, DC, q5, DD, jd, q6, DE, q7, je, q8, jf, ar, jg, jh int32
	var DF, c7, q9, DG, Q8, ra, c8, bd, DH, ji, rb, DI, DJ, DK, DL, rc int32
	var DM, jj, rd, DN, re, jk, rf, as, jl, jm, DO, c9, rg, DP, Q9, rh int32
	var da, be, DQ, jn, ri, DR, DS, DT, DU, rj, DV, jo, rk, DW, rl, jp int32
	var rm, b6, DX, jq, b7, DY, DZ, jr, rn, D0, js, D1, D2, D3, D4, D5 int32
	var D6, D7, D8, es, D9, Ea, Eb, ro, Ec, Ra, Ed, rp, Ee, Ef, Rb, jt int32
	var Eg, Eh, rq, et, Ei, Rc, Ej, rr, rs, Rd, Ek, El, Em, Re, Rf, Rg int32
	var ju, rt, jv, En, Eo, Rh, Ep, Ri, Rj, Rk, jw, jx, ru, Eq, Er, Rl int32
	var Es, Rm, Rn, Ro, jy, rv, jz, rw, rx, ry, Rp, Rq, Rr, Rs, jA, jB int32
	var rz, Et, Eu, Rt, Ev, Ru, Rv, Rw, jC, jD, rA, Ew, Ex, Rx, Ey, Ry int32
	var Rz, RA, jE, rB, jF, rC, rD, rE, RB, RC, RD, RE, jG, jH, rF, Ez int32
	var EA, RF, EB, RG, RH, RI, jI, jJ, rG, EC, ED, RJ, EE, RK, RL, RM int32
	var jK, rH, jL, rI, rJ, rK, RN, RO, RP, RQ, jM, jN, rL, EF, EG, RR int32
	var EH, RS, jO, rM, jP, EI, EJ, RT, EK, EL, RU, rN, bf, EM, jQ, b8 int32
	var EN, EO, jR, rO, EP, jS, EQ, ER, ES, ET, EU, EV, EW, EX, eu, EY int32
	var EZ, E0, RV, E1, RW, RX, rP, RY, ev, ew, RZ, E2, R0, R1, R2, R3 int32
	var E3, R4, z, R5, R6, R7, R8, E4, E5, R9, Sa, E6, E7, rQ, Sb, E8 int32
	var rR, rS, rT, E9, Fa, Fb, rU, Fc, Fd, rV, rW, Fe, Ff, Fg, rX, Fh int32
	var Fi, rY, Fj, Fk, jT, rZ, Sc, db, Fl, jU, jV, r0, r1, jW, dc, r2 int32
	var r3, r4, Fm, Fn, Sd, Fo, Fp, Fq, Fr, Se, Fs, Ft, r5, Fu, Sf, Sg int32
	var r6, Fv, Fw, r7, Sh, dd, Fx, jX, jY, r8, r9, jZ, de, sa, sb, sc int32
	var Fy, Fz, Si, FA, FB, FC, FD, Sj, FE, FF, sd, FG, Sk, Sl, FH, FI int32
	var Sm, se, sf, FJ, FK, FL, sg, FM, FN, sh, si, FO, FP, FQ, sj, FR int32
	var FS, Sn, So, Sp, Sq, Sr, FT, ex, ey, Ss, FU, St, FV, FW, FX, s int32
	var FY, Su, Sv, Sw, B, sk, j0, FZ, sl, df, F0, F1, Sx, sm, sn, j1 int32
	var so, j2, Sy, ez, Sz, SA, b9, F2, SB, F3, F4, dg, eA, eB, sp, sq int32
	var sr, ss, j3, eC, j4, aw, j5, F5, F6, F7, F8, j6, j7, dh, j8, j9 int32
	var SC, F9, Ga, SD, Gb, SE, Gc, st, su, Gd, Ge, SF, Gf, SG, Gg, sv int32
	var sw, sx, sy, di, eD, ka, Gh, Gi, sz, sA, eE, eF, SH, sB, Gj, SI int32
	var Gk, SJ, Gl, Gm, Gn, eG, Go, Gp, sC, eH, sD, eI, SK, sE, Gq, SL int32
	var Gr, SM, Gs, Gt, Gu, sF, SN, SO, SP, eJ, SQ, Gv, sG, kb, eK, sH int32
	var Gw, sI, eL, SR, SS, ST, Gx, Gy, SU, o, SV, kc, kd, Gz, GA, SW int32
	var GB, GC, GD, GE, GF, GG, GH, sJ, GI, GJ, GK, GL, sK, SX, SY, bg int32
	var bh, GM, SZ, GN, S0, GO, S1, GP, S2, GQ, S3, GR, S4, GS, S5, GT int32
	var S6, GU, S7, S8, S9, Ta, Tb, Tc, Td, Te, GV, ke, kf, kg, GW, GX int32
	var Tf, kh, GY, ki, GZ, dj, G1, Tg, G2, G3, Th, G4, G5, Ti, G6, G7 int32
	var G8, Tj, kj, G9, Tk, Ha, Tl, Hb, Tm, Hc, Tn, Hd, To, Tp, Tq, Tr int32
	var Ts, Tt, Tu, Tv, He, Hf, sL, bi, sM, sN, kk, sO, kl, sP, sQ, Hg int32
	var Hh, Hi, Hj, Tw, Hk, sR, sS, km, sT, sU, sV, sW, Hl, Hm, Hn, Ho int32
	var Tx, sX, Ty, ca, Tz, sY, sZ, s0, s1, Hp, Hq, Hr, kn, s2, Hs, ko int32
	var Ht, kp, Hu, Hv, Hw, TA, Hx, dk, Hy, TB, Hz, HA, TC, HB, HC, TD int32
	var HD, TE, HE, TF, HF, TG, HG, TH, TI, TJ, TK, TL, TM, TN, TO, TP int32
	var TQ, dl, HH, dm, s3, s4, s5, eM, s6, s7, s8, N, s9, HI, HJ, HK int32
	var HL, TR, HM, HN, HO, HP, TS, kq, TT, HQ, TU, TV, TW, HR, TX, TY int32
	var TZ, T0, HS, HT, bj, HU, T1, HV, HW, T2, HX, HY, T3, HZ, H0, T4 int32
	var H1, T5, H2, T6, H3, T7, H4, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug int32
	var H5, kr, H6, H7, H8, eN, H9, Ia, Ib, Uh, Ic, Ui, Uj, Uk, Id, Ie int32
	var If, Ig, Ih, Ii, Ij, ta, Ik, Il, Im, In, tb, Ul, Um, bk, bl, Io int32
	var Un, Ip, Uo, Iq, Up, Ir, Uq, Is, Ur, It, Us, Iu, Ut, Iv, Uu, Iw int32
	var Uv, Uw, Ux, Uy, Uz, UA, UB, UC, Ix, ks, kt, ku, Iy, Iz, UD, kv int32
	var IA, kw, IB, dn, IC, UE, ID, IE, UF, IF, IG, UG, IH, II, IJ, UH int32
	var kx, IK, UI, IL, UJ, IM, UK, IN, UL, IO, UM, UN, UO, UP, UQ, UR int32
	var US, UT, IP, IQ, do, UU, IR, IS, IT, IU, ky, dp, J, UV, tc, td int32
	var te, tf, IV, IW, tg, IX, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5 int32
	var U6, U7, U8, U9, Va, Vb, Vc, IY, IZ, Vd, dq, I0, dr, th, ti, tj int32
	var eO, tk, tl, tm, O, tn, I1, I2, I3, I4, Ve, I5, I6, I7, I8, Vf int32
	var kz, Vg, I9, Vh, Vi, Vj, Ja, Vk, Vl, Vm, Vn, Jb, Jc, bm, Jd, Vo int32
	var Je, Jf, Vp, Jg, Jh, Vq, Ji, Jj, Vr, Jk, Vs, Jl, Vt, Jm, Vu, Jn int32
	var Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, ds, VF, ax, VG, VH, VI int32
	var eP, Jo, VJ, VK, VL, Jp, Jq, VM, VN, VO, VP, dt, VQ, VR, eQ, eR int32
	var VS, Jr, VT, A int32
	var kA, kB, to, tp, VU, Js, tq, tr, VV, Jt, kC, ts, tt, VW, Ju, tu int64
	var tv, VX, Jv, tw, tx, VY, Jw, Jx, ty, P, Jy, Jz, bn, JA, JB, JC int64
	var JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, bo, JO, JP, JQ, JR int64
	var JS, JT, JU, tz, tA, VZ, JV, tB, tC, V0, JW, tD, tE, V1, JX, tF int64
	var tG, V2, JY, JZ, tH, Q, J0, J1, bp, J2, J3, J4, J5, J6, J7, J8 int64
	var J9, Ka, Kb, Kc, Kd, Ke, Kf, bq, Kg, Kh, Ki, Kj, Kk, Kl, Km, tI int64
	var tJ, tK, V3, Kn, Ko, tL, R, Kp, Kq, br, Kr, Ks, Kt, Ku, Kv, Kw int64
	var Kx, Ky, Kz, KA, KB, KC, KD, KE, bs, KF, KG, KH, KI, KJ, KK, KL int64
	var tM, tN, tO, V4, KM, KN, tP, S, KO, KP, bt, KQ, KR, KS, KT, KU int64
	var KV, KW, KX, KY, KZ, K0, K1, K2, K3, bu, K4, K5, K6, K7, K8, K9 int64
	var La, tQ, tR, tS, V5, Lb, tT, tU, V6, Lc, tV, tW, V7, Ld, tX, tY int64
	var V8, Le, tZ, t0, V9, Lf, t1, t2, Wa, Lg, Lh, t3, T, Li, Lj, bv int64
	var Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, bw, Ly int64
	var Lz, LA, LB, LC, LD, LE, t4, LF, t5, U, LG, LH, bx, LI, LJ, LK int64
	var LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, by, LW, LX, LY, LZ int64
	var L0, L3, L4, kD, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mf, Mi, Ml, Mo, Mr, Mu, Mx, MA, MW, MZ, M5, M9, Nc, Ny, NB, NF
	_, _, _, _, _, _, _, _ = NJ, NM, NP, NS, NV, OL, QF, Vc
	p = 0
	L6 = m.G0
	v = L6 - 432
	m.G0 = v
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if du == 42 {
		goto bL
	}
	if du == 95 {
		goto x
	}
	if du == 36 {
		goto bM
	}
	FW = 255
	if base.B2i32(25 < uint32((du&223-65)&FW))&base.B2i32(12 <= uint32((du-46)&FW)) != 0 {
		A = p
		goto b
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((FX-46)&255) < 12 {
		goto x
	}
	if 25 < uint32((FX&-33-65)&255) {
		A = p
		goto b
	}
x:
	s = v + 132
	FY = 0
	base.MemoryFill(m, s, FY, int32(300))
	Su = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if Su == FY {
		goto bN
	}
bO:
	SU = m.G0
	o = SU - 16
	m.G0 = o
	SV = *(*int32)(unsafe.Add(a, uint32(s)))
	if SV == 0 {
		goto bP
	}
bQ:
	kc = l0
	kd = p
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kd) <= 7 {
		goto bS
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	GD = 8
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	GF = 16
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	GH = 24
	sJ = GB | (GC<<(uint(GD)%32) | GE<<(uint(GF)%32) | GG<<(uint(GH)%32))
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	sK = GI | (GJ<<(uint(GD)%32) | GK<<(uint(GF)%32) | GL<<(uint(GH)%32))
	if sJ|sK == 0 {
		goto y
	}
	SX = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if sK != SX {
		goto y
	}
	SY = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if sJ == SY {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = sJ
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = sK
	bg = 1
	bh = 508
	GM = GB << (uint(bg) % 32) & bh
	SZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[19])))
	GN = GC << (uint(bg) % 32) & bh
	S0 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[20])))
	GO = GE << (uint(bg) % 32) & bh
	S1 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[21])))
	GP = GG << (uint(bg) % 32) & bh
	S2 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[22])))
	GQ = GI << (uint(bg) % 32) & bh
	S3 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[23])))
	GR = GJ << (uint(bg) % 32) & bh
	S4 = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[24])))
	GS = GK << (uint(bg) % 32) & bh
	S5 = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[25])))
	GT = GL << (uint(bg) % 32) & bh
	S6 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[26])))
	GU = SZ | (S0 | (S1 | (S2 | (S3 | (S4 | (S5 | S6))))))
	S7 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[27])))
	S8 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[28])))
	S9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[29])))
	Ta = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[30])))
	Tb = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[31])))
	Tc = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[32])))
	Td = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[33])))
	Te = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[34])))
	GV = S7 | (S8 | (S9 | (Ta | (Tb | (Tc | (Td | Te))))))
	ke = -16
	kf = v + 208
	kg = v + 396
	GW = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke == 0 {
		goto z
	}
	GX = -64
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[35]))))
	kh = GW + Tf
	GY = 28 - kh
	ki = int32(int64(int32(uint32(GV)>>(uint(GY)%32))) | int64(GV<<(uint(kh)%32)))
	GZ = 12
	dj = 508
	G1 = int32(uint32(ki)>>(uint(GZ)%32)) & dj
	Tg = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[36])))
	G2 = 19
	G3 = int32(uint32(ki)>>(uint(G2)%32)) & dj
	Th = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[37])))
	G4 = 5
	G5 = int32(uint32(ki)>>(uint(G4)%32)) & dj
	Ti = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[38])))
	G6 = 127
	G7 = 2
	G8 = ki & G6 << (uint(G7) % 32)
	Tj = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[39])))
	kj = int32(int64(GU<<(uint(kh)%32)) | int64(int32(uint32(GU)>>(uint(GY)%32))))
	G9 = int32(uint32(kj)>>(uint(G2)%32)) & dj
	Tk = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[40])))
	Ha = int32(uint32(kj)>>(uint(GZ)%32)) & dj
	Tl = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[41])))
	Hb = int32(uint32(kj)>>(uint(G4)%32)) & dj
	Tm = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[42])))
	Hc = kj & G6 << (uint(G7) % 32)
	Tn = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[43])))
	Hd = Tg | Th | Ti | Tj | Tk | Tl | Tm | Tn
	*(*int32)(unsafe.Add(a, uint32(kf+GX))) = Hd
	*(*int32)(unsafe.Add(a, uint32(kg+GX))) = Hd
	To = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[44])))
	Tp = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[45])))
	Tq = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[46])))
	Tr = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[47])))
	Ts = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[48])))
	Tt = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[49])))
	Tu = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[50])))
	Tv = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[51])))
	He = To | (Tp | (Tq | (Tr | (Ts | (Tt | (Tu | Tv))))))
	*(*int32)(unsafe.Add(a, uint32(kf))) = He
	*(*int32)(unsafe.Add(a, uint32(kg))) = He
	Hf = 4
	ke = ke + 1
	kf = kf + Hf
	kg = kg - Hf
	GW = kh
	goto bT
b:
	m.G0 = v + 432
	m.StepsLeft = b
	return A
bL:
	A = p
	goto b
bM:
	L8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch L8 - 49 {
	case 0:
		goto bU
	case 1:
	default:
		A = p
		goto b
	case 4:
		goto bV
	case 5:
		goto bW
	}
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if R2 == 0 {
		A = p
		goto b
	}
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if R3 != 36 {
		A = p
		goto b
	}
	E3 = 0
	base.MemoryFill(m, v, E3, int32(124))
	R4 = m.G0
	z = R4 - 416
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(E3)
	R5 = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(R5)
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R6 != 42 {
		goto A
	}
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if R7 != 48 {
		goto A
	}
	R8 = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(R8)
A:
	m.StepsLeft = b - 1
	E4 = Fn8440(m, l0, l1, v, 124, 16)
	a = m.M
	b = m.StepsLeft
	Wf = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Wf
	Wg = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Wg
	Wh = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Wh
	Wi = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Wi
	if E4 != 0 {
		goto bX
	}
	E6 = 23202780
bY:
	E7 = *(*int32)(unsafe.Add(a, _consts[56]))
	rQ = z + 350
	base.MemoryFill(m, rQ, int32(85), int32(62))
	Sb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(Sb)
	E8 = z + 320
	m.StepsLeft = b - 1
	rR = Fn8440(m, 8388608, E8, rQ, 61, 1)
	a = m.M
	b = m.StepsLeft
	if rQ != rR {
		rY = p
		goto B
	}
	rS = rR
	rT = E8
	E9 = 29
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(rS))))
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(rT))))
	if Fa == Fb {
		goto b0
	}
	Fd = Fa - Fb
b1:
	if Fd != 0 {
		rY = p
		goto B
	}
	rV = rR + 29
	rW = E6
	Fe = 34
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(rV))))
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(rW))))
	if Ff == Fg {
		goto b3
	}
	Fi = Ff - Fg
b4:
	rY = base.B2i32(Fi == 0)
B:
	Fj = 8964955
	Fk = z + 240
	jT = z + 160
	rZ = 0
	Sc = m.G0
	db = Sc - 16
	Fl = Fj
	jU = rZ
	jV = rZ
	r0 = rZ
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jU != 18 {
		goto b6
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(jT)))
	r6 = 65536
	*(*int32)(unsafe.Add(a, uint32(jT))) = Sg ^ (r6-(jV&65535|int32(uint32(jV)>>16)))&(r6&(r0<<9))&r6
	Fv = 8964955
	Fw = z + 80
	r7 = 0
	Sh = m.G0
	dd = Sh - 16
	Fx = Fv
	jX = r7
	jY = r7
	r8 = r7
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX != 18 {
		goto b8
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(z)))
	FH = 65536
	*(*int32)(unsafe.Add(a, uint32(z))) = Sl ^ (FH-(jY&65535|int32(uint32(jY)>>16)))&(131072&(r8<<9))&FH
	FI = *(*int32)(unsafe.Add(a, uint32(z)+160))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = FI ^ 65536
	if base.B2i32(rY == 0)|base.B2i32(FI != -610444868) != 0 {
		goto f
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(z)+148))
	if Sm != 859059456 {
		goto f
	}
	se = Fk
	sf = Fw
	FJ = 72
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(se))))
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	if FK == FL {
		goto ca
	}
	FN = FK - FL
cb:
	if FN != 0 {
		goto f
	}
	sh = jT
	si = z
	FO = 72
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(sh))))
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(si))))
	if FP == FQ {
		goto cd
	}
	FS = FP - FQ
ce:
	*(*int32)(unsafe.Add(a, _consts[56])) = E7
	if FS != 0 {
		goto C
	}
	FT = E4
cf:
	m.G0 = z + 416
	if FT != 0 {
		goto cg
	}
	FV = p
ch:
	base.MemoryFill(m, v, int32(0), int32(124))
	A = FV
	goto b
bV:
	Qz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Qz != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn9555(m)
	a = m.M
	b = m.StepsLeft
	QA = m.ExcPending
	if QA != 0 {
		goto a
	}
	QB = m.G0
	e = QB - 416
	m.G0 = e
	z0 = 5000
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z1 != 36 {
		goto ci
	}
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z2 != 53 {
		goto cj
	}
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	o0 = 36 - QC
D:
	if o0 != 0 {
		goto ck
	}
	z3 = 3
cl:
	em = l1 + z3
	z4 = 23208228
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if z5 == 0 {
		goto cm
	}
	o1 = em + 1
	hH = z4
	o2 = 6
	o3 = z5
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z6 = 0
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	if base.B2i32(o2 == z6)|(base.B2i32(o3 != z7)|base.B2i32(z7 == z6)) != 0 {
		Aa = hH
		Ab = o3
		goto co
	}
	o4 = 1
	z8 = hH + o4
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	if z9 != 0 {
		o1 = o1 + o4
		hH = z8
		o2 = o2 - o4
		o3 = z9
		goto cn
	}
	Aa = z8
	Ab = 0
co:
	Ac = Aa
	Ad = Ab
cp:
	QD = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	if Ad-QD != 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Ae = Fn26266(m, em+7, e+180, 10)
	a = m.M
	b = m.StepsLeft
	QE = m.ExcPending
	if QE != 0 {
		goto a
	}
	Af = *(*int32)(unsafe.Add(a, uint32(e)+180))
	Ag = int32(*(*uint8)(unsafe.Add(a, uint32(Af))))
	if Ag == 36 {
		goto cr
	}
	Ah = em
	Ai = z0
cs:
	au = Ah
	o5 = Ai
	Aj = base.B2i32(Ag == 36)
ct:
	QF = 9040244
	QG = m.G0
	aW = QG - 32
	m.G0 = aW
	o6 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if o6 != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	QI = Fn26275(m, au, base.I32_extend8_s(o6))
	a = m.M
	b = m.StepsLeft
	hI = QI
g:
	m.G0 = aW + 32
	Ap = hI - au
	m.StepsLeft = b - 1
	i = Fn26283(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&3 != 0 {
		goto cw
	}
	G = l0
	pf = e
	pg = p
	ph = p
	At = p
cx:
	if uint32(Ap) < 16 {
		goto cy
	}
	r = 16
cz:
	Au = au & 3
	if Au != 0 {
		goto cA
	}
	L = au
	pi = pf
	pj = p
	pk = p
cB:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	y = e + 180
	hL = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hL != 0 {
		goto cC
	}
	cD = G
	aX = i
cD:
	if 64 <= uint32(aX) {
		goto cE
	}
	AB = cD
	po = aX
cF:
	if po != 0 {
		AC = AB
		hO = po
		goto E
	}
cG:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hQ != 0 {
		goto cH
	}
	cF = L
	aY = r
cI:
	if 64 <= uint32(aY) {
		goto cJ
	}
	AK = cF
	pv = aY
cK:
	if pv != 0 {
		AL = AK
		hT = pv
		goto F
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	l = e + 8
	hV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hV != 0 {
		goto cM
	}
	cH = G
	aZ = i
cN:
	if 64 <= uint32(aZ) {
		goto cO
	}
	AT = cH
	pC = aZ
cP:
	if pC != 0 {
		AU = AT
		hY = pC
		goto G
	}
cQ:
	h0 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h0 != 0 {
		goto cR
	}
	cJ = L
	a0 = r
cS:
	if 64 <= uint32(a0) {
		goto cT
	}
	A2 = cJ
	pJ = a0
cU:
	if pJ != 0 {
		A3 = A2
		h3 = pJ
		goto H
	}
cV:
	h5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h5 != 0 {
		goto cW
	}
	cL = G
	a1 = i
cX:
	if 64 <= uint32(a1) {
		goto cY
	}
	Bb = cL
	pQ = a1
cZ:
	if pQ != 0 {
		Bc = Bb
		h8 = pQ
		goto I
	}
c0:
	g = e + 384
	Be = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bX = Be + ia
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bX
	Bf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if uint32(bX) < uint32(Be) {
		goto c1
	}
	ib = Bf
c2:
	pU = e + 52
	Bh = 56
	if uint32(ia) < uint32(Bh) {
		goto c3
	}
	ic = 120
c4:
	Bi = ic - ia
	if Bi != 0 {
		goto c5
	}
c6:
	Bj = pU + ic
	Bk = 5
	Bl = 65280
	Bm = 11
	Bn = 16711680
	*(*int32)(unsafe.Add(a, uint32(Bj)+4)) = int32(uint32(bX)>>21)&255 | (int32(uint32(bX)>>(uint(Bk)%32))&Bl | (bX<<(uint(Bm)%32)&Bn | bX<<27))
	Bo = ib << 3
	Bp = 24
	*(*int32)(unsafe.Add(a, uint32(Bj))) = int32(uint32(ib)>>(uint(Bk)%32))&Bl | (ib<<(uint(Bm)%32)&Bn | (Bo|int32(uint32(bX)>>29))<<(uint(Bp)%32)) | int32(uint32(Bo)>>(uint(Bp)%32))
	m.StepsLeft = b - 1
	Fn8449(m, pU, ic+8, l)
	a = m.M
	b = m.StepsLeft
	en = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if en != 32 {
		goto c8
	}
	bY = i
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 33 <= uint32(bY) {
		goto da
	}
	ai = e + 180
	ik = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if ik != 0 {
		goto db
	}
	cP = g
	a3 = bY
dc:
	if 64 <= uint32(a3) {
		goto dd
	}
	BH = cP
	p5 = a3
de:
	if p5 != 0 {
		BI = BH
		in = p5
		goto J
	}
df:
	ip = i
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ip != 0 {
		goto dh
	}
	bZ = e + 180
	B2 = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(bZ)+40))
	b0 = B2 + iB
	*(*int32)(unsafe.Add(a, uint32(bZ)+32)) = b0
	B3 = *(*int32)(unsafe.Add(a, uint32(bZ)+36))
	if uint32(b0) < uint32(B2) {
		goto di
	}
	iC = B3
dj:
	qn = e + 224
	B5 = 56
	if uint32(iB) < uint32(B5) {
		goto dk
	}
	iD = 120
dl:
	B6 = iD - iB
	if B6 != 0 {
		goto dm
	}
dn:
	B7 = qn + iD
	B8 = 5
	B9 = 65280
	Ca = 11
	Cb = 16711680
	*(*int32)(unsafe.Add(a, uint32(B7)+4)) = int32(uint32(b0)>>21)&255 | (int32(uint32(b0)>>(uint(B8)%32))&B9 | (b0<<(uint(Ca)%32)&Cb | b0<<27))
	Cc = iC << 3
	Cd = 24
	*(*int32)(unsafe.Add(a, uint32(B7))) = int32(uint32(iC)>>(uint(B8)%32))&B9 | (iC<<(uint(Ca)%32)&Cb | (Cc|int32(uint32(b0)>>29))<<(uint(Cd)%32)) | int32(uint32(Cc)>>(uint(Cd)%32))
	m.StepsLeft = b - 1
	Fn8449(m, qn, iD+8, bZ)
	a = m.M
	b = m.StepsLeft
	eo = 0
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eo != 32 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qo = i
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qo != 0 {
		goto dr
	}
	b1 = e + 8
	av = e + 352
	Cp = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	b2 = Cp + iJ
	*(*int32)(unsafe.Add(a, uint32(b1)+32)) = b2
	Cq = *(*int32)(unsafe.Add(a, uint32(b1)+36))
	if uint32(b2) < uint32(Cp) {
		goto ds
	}
	iK = Cq
dt:
	qw = e + 52
	Cs = 56
	if uint32(iJ) < uint32(Cs) {
		goto du
	}
	iL = 120
dv:
	Ct = iL - iJ
	if Ct != 0 {
		goto dw
	}
dx:
	Cu = qw + iL
	Cv = 5
	Cw = 65280
	Cx = 11
	Cy = 16711680
	*(*int32)(unsafe.Add(a, uint32(Cu)+4)) = int32(uint32(b2)>>21)&255 | (int32(uint32(b2)>>(uint(Cv)%32))&Cw | (b2<<(uint(Cx)%32)&Cy | b2<<27))
	Cz = iK << 3
	CA = 24
	*(*int32)(unsafe.Add(a, uint32(Cu))) = int32(uint32(iK)>>(uint(Cv)%32))&Cw | (iK<<(uint(Cx)%32)&Cy | (Cz|int32(uint32(b2)>>29))<<(uint(CA)%32)) | int32(uint32(Cz)>>(uint(CA)%32))
	m.StepsLeft = b - 1
	Fn8449(m, qw, iL+8, b1)
	a = m.M
	b = m.StepsLeft
	ep = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ep != 32 {
		goto dz
	}
	if 32769 <= uint32(i) {
		goto dA
	}
	qx = pi - (i+15)&-16
	m.G0 = qx
	CD = qx
	I = qx
dB:
	b3 = I
	eq = i
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32 <= uint32(eq) {
		goto dD
	}
	if eq != 0 {
		goto dE
	}
dF:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4942790177982912921
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = CF
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	qy = CF
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(qy) < uint32(Q0+16) {
		goto dH
	}
	b4 = e + 8
	CP = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	iR = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	b5 = CP + iR
	*(*int32)(unsafe.Add(a, uint32(b4)+32)) = b5
	CQ = *(*int32)(unsafe.Add(a, uint32(b4)+36))
	if uint32(b5) < uint32(CP) {
		goto dI
	}
	iS = CQ
dJ:
	qG = e + 52
	CS = 56
	if uint32(iR) < uint32(CS) {
		goto dK
	}
	iT = 120
dL:
	CT = iT - iR
	if CT != 0 {
		goto dM
	}
dN:
	CU = qG + iT
	CV = 5
	CW = 65280
	CX = 11
	CY = 16711680
	*(*int32)(unsafe.Add(a, uint32(CU)+4)) = int32(uint32(b5)>>21)&255 | (int32(uint32(b5)>>(uint(CV)%32))&CW | (b5<<(uint(CX)%32)&CY | b5<<27))
	CZ = iS << 3
	C0 = 24
	*(*int32)(unsafe.Add(a, uint32(CU))) = int32(uint32(iS)>>(uint(CV)%32))&CW | (iS<<(uint(CX)%32)&CY | (CZ|int32(uint32(b5)>>29))<<(uint(C0)%32)) | int32(uint32(CZ)>>(uint(C0)%32))
	m.StepsLeft = b - 1
	Fn8449(m, qG, iT+8, b4)
	a = m.M
	b = m.StepsLeft
	er = 0
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er != 32 {
		goto dP
	}
	cY = CD - (r+15)&-16
	m.G0 = cY
	if r != 0 {
		goto dQ
	}
dR:
	a8 = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != o5 {
		goto dT
	}
	Eb = 23208224
	ro = 123
	m.StepsLeft = b - 1
	Ec = Fn26283(m, Eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ra = Fn26286(m, aV, Eb, ro)
	a = m.M
	b = m.StepsLeft
	if uint32(Ec) < uint32(ro) {
		goto dU
	}
	Ed = ro
dV:
	rp = Ra + Ed
	if Aj != 0 {
		goto dW
	}
	jt = 120
	Eg = rp
dX:
	Eh = 0
	if Eh < jt {
		goto dY
	}
	rq = Eh
dZ:
	if uint32(rq) < uint32(r) {
		goto d0
	}
	et = r
d1:
	m.StepsLeft = b - 1
	Ei = Fn26283(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Rc = Fn26286(m, Eg, L, et)
	a = m.M
	b = m.StepsLeft
	if uint32(Ei) < uint32(et) {
		goto d2
	}
	Ej = et
d3:
	rr = Rc + Ej
	rs = jt - et
	if 0 < rs {
		goto d4
	}
	El = rr
	Em = rs
d5:
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ju = El
	rt = Re | (Rf<<8 | Rg<<16)
	jv = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	En = jv + Em
	Eo = 0
	if base.B2i32(jv == -4)|base.B2i32(En <= Eo) == Eo {
		goto d7
	}
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+21)))
	jw = ju
	jx = 0
	ru = Ri | (Rj<<8 | Rk<<16)
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eq = jx + En
	Er = 0
	if base.B2i32(jx == -4)|base.B2i32(Eq <= Er) == Er {
		goto d9
	}
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	jy = jw
	rv = 4
	jz = Eq
	rw = Rm | (Rn<<8 | Ro<<16)
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = 0
	if base.B2i32(rv == rx)|base.B2i32(jz <= rx) == rx {
		goto eb
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+23)))
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	jA = jy
	jB = 0
	rz = Rq | (Rr<<8 | Rs<<16)
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Et = jB + jz
	Eu = 0
	if base.B2i32(jB == -4)|base.B2i32(Et <= Eu) == Eu {
		goto ed
	}
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	Rv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	jC = jA
	jD = 0
	rA = Ru | (Rv<<8 | Rw<<16)
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ew = jD + Et
	Ex = 0
	if base.B2i32(jD == -4)|base.B2i32(Ew <= Ex) == Ex {
		goto ef
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	Rz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	jE = jC
	rB = 4
	jF = Ew
	rC = Ry | (Rz<<8 | RA<<16)
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = 0
	if base.B2i32(rB == rD)|base.B2i32(jF <= rD) == rD {
		goto eh
	}
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	jG = jE
	jH = 0
	rF = RC | (RD<<8 | RE<<16)
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = jH + jF
	EA = 0
	if base.B2i32(jH == -4)|base.B2i32(Ez <= EA) == EA {
		goto ej
	}
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	jI = jG
	jJ = 0
	rG = RG | (RH<<8 | RI<<16)
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EC = jJ + Ez
	ED = 0
	if base.B2i32(jJ == -4)|base.B2i32(EC <= ED) == ED {
		goto el
	}
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	jK = jI
	rH = 4
	jL = EC
	rI = RK | (RL<<8 | RM<<16)
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = 0
	if base.B2i32(rH == rJ)|base.B2i32(jL <= rJ) == rJ {
		goto en
	}
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+19)))
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	jM = jK
	jN = 0
	rL = RO | (RP<<8 | RQ<<16)
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EF = jN + jL
	EG = 0
	if base.B2i32(jN == -4)|base.B2i32(EF <= EG) == EG {
		goto ep
	}
	RS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+30)))
	jO = jM
	rM = RS
	jP = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EI = jP + EF
	EJ = 0
	if base.B2i32(jP == -3)|base.B2i32(EI <= EJ) == EJ {
		goto er
	}
	EL = 0
	if EI <= EL {
		goto es
	}
	RU = 0
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RU)
	rN = aV
et:
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	bf = e + 180
	EM = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	b8 = EM + jQ
	*(*int32)(unsafe.Add(a, uint32(bf)+32)) = b8
	EN = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	if uint32(b8) < uint32(EM) {
		goto eu
	}
	jR = EN
ev:
	rO = e + 224
	EP = 56
	if uint32(jQ) < uint32(EP) {
		goto ew
	}
	jS = 120
ex:
	EQ = jS - jQ
	if EQ != 0 {
		goto ey
	}
ez:
	ER = rO + jS
	ES = 5
	ET = 65280
	EU = 11
	EV = 16711680
	*(*int32)(unsafe.Add(a, uint32(ER)+4)) = int32(uint32(b8)>>21)&255 | (int32(uint32(b8)>>(uint(ES)%32))&ET | (b8<<(uint(EU)%32)&EV | b8<<27))
	EW = jR << 3
	EX = 24
	*(*int32)(unsafe.Add(a, uint32(ER))) = int32(uint32(jR)>>(uint(ES)%32))&ET | (jR<<(uint(EU)%32)&EV | (EW|int32(uint32(b8)>>29))<<(uint(EX)%32)) | int32(uint32(EW)>>(uint(EX)%32))
	m.StepsLeft = b - 1
	Fn8449(m, rO, jS+8, bf)
	a = m.M
	b = m.StepsLeft
	eu = 0
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu != 32 {
		goto eB
	}
	base.MemoryFill(m, av, int32(0), int32(32))
	if i != 0 {
		goto eC
	}
eD:
	if r != 0 {
		goto eE
	}
eF:
	base.MemoryFill(m, bf, int32(0), int32(172))
	base.MemoryFill(m, e+8, int32(0), int32(172))
	if pg != 0 {
		goto eG
	}
eH:
	if pj != 0 {
		goto eI
	}
eJ:
	E0 = 0
	if base.B2i32(ph == E0)|At == E0 {
		goto eK
	}
eL:
	E1 = 0
	if Au|base.B2i32(pk == E1) == E1 {
		goto eM
	}
eN:
	if uint32(i) < 32769 {
		rP = rN
		goto K
	}
	m.StepsLeft = b - 1
	Fn9523(m, I)
	a = m.M
	b = m.StepsLeft
	RX = m.ExcPending
	if RX != 0 {
		goto a
	}
	rP = rN
K:
	m.G0 = e + 416
	if rP == 0 {
		goto eO
	}
	m.StepsLeft = b - 1
	ev = Fn26283(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn9571(m, ev&-8+24)
	a = m.M
	b = m.StepsLeft
	RZ = m.ExcPending
	if RZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = 94489280513
	E2 = ew + 16
	if ev != 0 {
		goto eP
	}
eQ:
	R0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ev+E2))) = uint8(R0)
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn9523(m, aV)
	a = m.M
	b = m.StepsLeft
	R1 = m.ExcPending
	if R1 != 0 {
		goto a
	}
	A = ew
	goto b
bW:
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if OF != 36 {
		A = p
		goto b
	}
	m.StepsLeft = b - 1
	aA = Fn9555(m)
	a = m.M
	b = m.StepsLeft
	OG = m.ExcPending
	if OG != 0 {
		goto a
	}
	OH = m.G0
	d = OH - 832
	m.G0 = d
	vY = 5000
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if vZ != 36 {
		goto eR
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v0 != 54 {
		goto eS
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	l4 = 36 - OI
L:
	if l4 != 0 {
		goto eT
	}
	v1 = 3
eU:
	eb = l1 + v1
	v2 = 23208628
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if v3 == 0 {
		goto eV
	}
	l5 = eb + 1
	fk = v2
	l6 = 6
	l7 = v3
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v4 = 0
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if base.B2i32(l6 == v4)|(base.B2i32(l7 != v5)|base.B2i32(v5 == v4)) != 0 {
		v8 = fk
		v9 = l7
		goto eX
	}
	l8 = 1
	v6 = fk + l8
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if v7 != 0 {
		l5 = l5 + l8
		fk = v6
		l6 = l6 - l8
		l7 = v7
		goto eW
	}
	v8 = v6
	v9 = 0
eX:
	wa = v8
	wb = v9
eY:
	OJ = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	if wb-OJ != 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	wc = Fn26266(m, eb+7, d+360, 10)
	a = m.M
	b = m.StepsLeft
	OK = m.ExcPending
	if OK != 0 {
		goto a
	}
	wd = *(*int32)(unsafe.Add(a, uint32(d)+360))
	we = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	if we == 36 {
		goto e0
	}
	wf = vY
	wg = eb
e1:
	l9 = wf
	at = wg
	wh = base.B2i32(we == 36)
e2:
	OL = 9040244
	OM = m.G0
	aB = OM - 32
	m.G0 = aB
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ma != 0 {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	OO = Fn26275(m, at, base.I32_extend8_s(ma))
	a = m.M
	b = m.StepsLeft
	fl = OO
h:
	m.G0 = aB + 32
	wn = fl - at
	m.StepsLeft = b - 1
	h = Fn26283(m, l0)
	a = m.M
	b = m.StepsLeft
	if l0&7 != 0 {
		goto e5
	}
	F = l0
	mj = d
	mk = p
	ml = p
	wr = p
e6:
	if uint32(wn) < 16 {
		goto e7
	}
	q = 16
e8:
	ws = at & 7
	if ws == 0 {
		goto e9
	}
	fm = mj - (q+24)&-16
	fn = fm + 8
	m.G0 = fm
	if q != 0 {
		goto fa
	}
fb:
	OT = 0
	*(*uint8)(unsafe.Add(a, uint32(fn+q))) = uint8(OT)
	K = fn
	mm = fm
	mn = fn
	mo = fm
fc:
	kB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = kB
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = kB
	x = d + 360
	to = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(to == kB) == 0 {
		goto fd
	}
	ch = F
	aC = h
fe:
	if 128 <= uint32(aC) {
		goto ff
	}
	wx = ch
	mr = aC
fg:
	if mr != 0 {
		wy = wx
		fr = mr
		goto M
	}
fh:
	tq = *(*int64)(unsafe.Add(a, uint32(x)+80))
	if base.B2i32(tq == 0) == 0 {
		goto fi
	}
	ci = K
	aD = q
fj:
	if 128 <= uint32(aD) {
		goto fk
	}
	wF = ci
	mx = aD
fl:
	if mx != 0 {
		wG = wF
		fw = mx
		goto N
	}
fm:
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = kC
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = kC
	k = d + 16
	ts = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(ts == kC) == 0 {
		goto fn
	}
	cj = F
	aE = h
fo:
	if 128 <= uint32(aE) {
		goto fp
	}
	wN = cj
	mD = aE
fq:
	if mD != 0 {
		wO = wN
		fB = mD
		goto O
	}
fr:
	tu = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tu == 0) == 0 {
		goto fs
	}
	ck = K
	aF = q
ft:
	if 128 <= uint32(aF) {
		goto fu
	}
	wV = ck
	mJ = aF
fv:
	if mJ != 0 {
		wW = wV
		fG = mJ
		goto P
	}
fw:
	tw = *(*int64)(unsafe.Add(a, uint32(k)+80))
	if base.B2i32(tw == 0) == 0 {
		goto fx
	}
	cl = F
	aG = h
fy:
	if 128 <= uint32(aG) {
		goto fz
	}
	w3 = cl
	mP = aG
fA:
	if mP != 0 {
		w4 = w3
		fL = mP
		goto Q
	}
fB:
	cm = d + 80
	cn = d + 424
	f = d + 768
	Jx = *(*int64)(unsafe.Add(a, uint32(k)+64))
	ty = *(*int64)(unsafe.Add(a, uint32(k)+80))
	P = Jx + ty
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = P
	Jy = *(*int64)(unsafe.Add(a, uint32(k)+72))
	if uint64(P) < uint64(Jx) {
		goto fC
	}
	bn = Jy
fD:
	mT = d + 104
	if 111 < uint64(ty) {
		goto fE
	}
	fN = 112
fF:
	w7 = base.I32_wrap_i64(ty)
	w8 = fN - w7
	if w8 != 0 {
		goto fG
	}
fH:
	w9 = mT + fN
	JA = 37
	JB = 65280
	JC = 21
	JD = 16711680
	JE = 5
	JF = 4278190080
	JG = 11
	JH = 1095216660480
	JI = 27
	JJ = 280375465082880
	JK = 43
	JL = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(w9+8))) = int64(uint64(P)>>53)&255 | (int64(uint64(P)>>(uint(JA)%64))&JB | (int64(uint64(P)>>(uint(JC)%64))&JD | (int64(uint64(P)>>(uint(JE)%64))&JF | (P<<(uint(JG)%64)&JH | (P<<(uint(JI)%64)&JJ | (P<<(uint(JK)%64)&JL | P<<59))))))
	JM = bn << 3
	JN = 56
	*(*int64)(unsafe.Add(a, uint32(w9))) = int64(uint64(bn)>>(uint(JA)%64))&JB | (int64(uint64(bn)>>(uint(JC)%64))&JD | (int64(uint64(bn)>>(uint(JE)%64))&JF | (bn<<(uint(JG)%64)&JH | (bn<<(uint(JI)%64)&JJ | (bn<<(uint(JK)%64)&JL | (JM|int64(uint64(P)>>61))<<(uint(JN)%64)))))) | int64(uint64(JM)>>(uint(JN)%64))
	m.StepsLeft = b - 1
	Fn8452(m, mT, fN+16, k)
	a = m.M
	b = m.StepsLeft
	ec = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec != 64 {
		goto fJ
	}
	bG = h
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 65 <= uint32(bG) {
		goto fL
	}
	W = d + 360
	tB = *(*int64)(unsafe.Add(a, uint32(W)+80))
	if base.B2i32(tB == 0) == 0 {
		goto fM
	}
	cp = f
	aI = bG
fN:
	if 128 <= uint32(aI) {
		goto fO
	}
	xm = cp
	m2 = aI
fP:
	if m2 != 0 {
		xn = xm
		fX = m2
		goto R
	}
fQ:
	fZ = h
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fZ != 0 {
		goto fS
	}
	bL = d + 360
	JZ = *(*int64)(unsafe.Add(a, uint32(bL)+64))
	tH = *(*int64)(unsafe.Add(a, uint32(bL)+80))
	Q = JZ + tH
	*(*int64)(unsafe.Add(a, uint32(bL)+64)) = Q
	J0 = *(*int64)(unsafe.Add(a, uint32(bL)+72))
	if uint64(Q) < uint64(JZ) {
		goto fT
	}
	bp = J0
fU:
	ni = d + 448
	if 111 < uint64(tH) {
		goto fV
	}
	gb = 112
fW:
	xG = base.I32_wrap_i64(tH)
	xH = gb - xG
	if xH != 0 {
		goto fX
	}
fY:
	xI = ni + gb
	J2 = 37
	J3 = 65280
	J4 = 21
	J5 = 16711680
	J6 = 5
	J7 = 4278190080
	J8 = 11
	J9 = 1095216660480
	Ka = 27
	Kb = 280375465082880
	Kc = 43
	Kd = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xI+8))) = int64(uint64(Q)>>53)&255 | (int64(uint64(Q)>>(uint(J2)%64))&J3 | (int64(uint64(Q)>>(uint(J4)%64))&J5 | (int64(uint64(Q)>>(uint(J6)%64))&J7 | (Q<<(uint(J8)%64)&J9 | (Q<<(uint(Ka)%64)&Kb | (Q<<(uint(Kc)%64)&Kd | Q<<59))))))
	Ke = bp << 3
	Kf = 56
	*(*int64)(unsafe.Add(a, uint32(xI))) = int64(uint64(bp)>>(uint(J2)%64))&J3 | (int64(uint64(bp)>>(uint(J4)%64))&J5 | (int64(uint64(bp)>>(uint(J6)%64))&J7 | (bp<<(uint(J8)%64)&J9 | (bp<<(uint(Ka)%64)&Kb | (bp<<(uint(Kc)%64)&Kd | (Ke|int64(uint64(Q)>>61))<<(uint(Kf)%64)))))) | int64(uint64(Ke)>>(uint(Kf)%64))
	m.StepsLeft = b - 1
	Fn8452(m, ni, gb+16, bL)
	a = m.M
	b = m.StepsLeft
	ed = 0
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ed != 64 {
		goto f0
	}
	tI = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tI
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tI
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	nj = h
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nj != 0 {
		goto f2
	}
	bN = d + 16
	ct = d + 704
	Ko = *(*int64)(unsafe.Add(a, uint32(bN)+64))
	tL = *(*int64)(unsafe.Add(a, uint32(bN)+80))
	R = Ko + tL
	*(*int64)(unsafe.Add(a, uint32(bN)+64)) = R
	Kp = *(*int64)(unsafe.Add(a, uint32(bN)+72))
	if uint64(R) < uint64(Ko) {
		goto f3
	}
	br = Kp
f4:
	nq = d + 104
	if 111 < uint64(tL) {
		goto f5
	}
	gh = 112
f6:
	xR = base.I32_wrap_i64(tL)
	xS = gh - xR
	if xS != 0 {
		goto f7
	}
f8:
	xT = nq + gh
	Kr = 37
	Ks = 65280
	Kt = 21
	Ku = 16711680
	Kv = 5
	Kw = 4278190080
	Kx = 11
	Ky = 1095216660480
	Kz = 27
	KA = 280375465082880
	KB = 43
	KC = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(xT+8))) = int64(uint64(R)>>53)&255 | (int64(uint64(R)>>(uint(Kr)%64))&Ks | (int64(uint64(R)>>(uint(Kt)%64))&Ku | (int64(uint64(R)>>(uint(Kv)%64))&Kw | (R<<(uint(Kx)%64)&Ky | (R<<(uint(Kz)%64)&KA | (R<<(uint(KB)%64)&KC | R<<59))))))
	KD = br << 3
	KE = 56
	*(*int64)(unsafe.Add(a, uint32(xT))) = int64(uint64(br)>>(uint(Kr)%64))&Ks | (int64(uint64(br)>>(uint(Kt)%64))&Ku | (int64(uint64(br)>>(uint(Kv)%64))&Kw | (br<<(uint(Kx)%64)&Ky | (br<<(uint(Kz)%64)&KA | (br<<(uint(KB)%64)&KC | (KD|int64(uint64(R)>>61))<<(uint(KE)%64)))))) | int64(uint64(KD)>>(uint(KE)%64))
	m.StepsLeft = b - 1
	Fn8452(m, nq, gh+16, bN)
	a = m.M
	b = m.StepsLeft
	ee = 0
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ee != 64 {
		goto ga
	}
	if 32769 <= uint32(h) {
		goto gb
	}
	nr = mm - (h+15)&-16
	m.G0 = nr
	xU = nr
	H = nr
gc:
	ef = h
	gi = H
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 <= uint32(ef) {
		goto ge
	}
	if ef != 0 {
		goto gf
	}
gg:
	tM = 0
	*(*int64)(unsafe.Add(a, uint32(cm))) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = tM
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = tM
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 7640891576956012808
	ns = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(ns) < uint32(OW+16) {
		goto gi
	}
	bP = d + 16
	KN = *(*int64)(unsafe.Add(a, uint32(bP)+64))
	tP = *(*int64)(unsafe.Add(a, uint32(bP)+80))
	S = KN + tP
	*(*int64)(unsafe.Add(a, uint32(bP)+64)) = S
	KO = *(*int64)(unsafe.Add(a, uint32(bP)+72))
	if uint64(S) < uint64(KN) {
		goto gj
	}
	bt = KO
gk:
	nz = d + 104
	if 111 < uint64(tP) {
		goto gl
	}
	gp = 112
gm:
	x4 = base.I32_wrap_i64(tP)
	x5 = gp - x4
	if x5 != 0 {
		goto gn
	}
gp:
	x6 = nz + gp
	KQ = 37
	KR = 65280
	KS = 21
	KT = 16711680
	KU = 5
	KV = 4278190080
	KW = 11
	KX = 1095216660480
	KY = 27
	KZ = 280375465082880
	K0 = 43
	K1 = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(x6+8))) = int64(uint64(S)>>53)&255 | (int64(uint64(S)>>(uint(KQ)%64))&KR | (int64(uint64(S)>>(uint(KS)%64))&KT | (int64(uint64(S)>>(uint(KU)%64))&KV | (S<<(uint(KW)%64)&KX | (S<<(uint(KY)%64)&KZ | (S<<(uint(K0)%64)&K1 | S<<59))))))
	K2 = bt << 3
	K3 = 56
	*(*int64)(unsafe.Add(a, uint32(x6))) = int64(uint64(bt)>>(uint(KQ)%64))&KR | (int64(uint64(bt)>>(uint(KS)%64))&KT | (int64(uint64(bt)>>(uint(KU)%64))&KV | (bt<<(uint(KW)%64)&KX | (bt<<(uint(KY)%64)&KZ | (bt<<(uint(K0)%64)&K1 | (K2|int64(uint64(S)>>61))<<(uint(K3)%64)))))) | int64(uint64(K2)>>(uint(K3)%64))
	m.StepsLeft = b - 1
	Fn8452(m, nz, gp+16, bP)
	a = m.M
	b = m.StepsLeft
	eg = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg != 64 {
		goto gr
	}
	cv = xU - (q+15)&-16
	m.G0 = cv
	if q != 0 {
		goto gs
	}
gt:
	aN = 0
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != l9 {
		goto gv
	}
	yY = 23208624
	ob = 123
	m.StepsLeft = b - 1
	yZ = Fn26283(m, yY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	OZ = Fn26286(m, aA, yY, ob)
	a = m.M
	b = m.StepsLeft
	if uint32(yZ) < uint32(ob) {
		goto gw
	}
	y0 = ob
gx:
	oc = OZ + y0
	if wh != 0 {
		goto gy
	}
	gX = 120
	y3 = oc
gz:
	y4 = 0
	if y4 < gX {
		goto gA
	}
	od = y4
gB:
	if uint32(od) < uint32(q) {
		goto gC
	}
	ei = q
gD:
	m.StepsLeft = b - 1
	y5 = Fn26283(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O1 = Fn26286(m, y3, K, ei)
	a = m.M
	b = m.StepsLeft
	if uint32(y5) < uint32(ei) {
		goto gE
	}
	y6 = ei
gF:
	oe = O1 + y6
	of = gX - ei
	if 0 < of {
		goto gG
	}
	y8 = oe
	y9 = of
gH:
	O3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	O4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	gY = y8
	og = 4
	gZ = y9
	oh = O3 | (O4<<8 | O5<<16)
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = 0
	if base.B2i32(og == oi)|base.B2i32(gZ <= oi) == oi {
		goto gJ
	}
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	g0 = gY
	g1 = 0
	ok = O7 | (O8<<8 | O9<<16)
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	za = g1 + gZ
	zb = 0
	if base.B2i32(g1 == -4)|base.B2i32(za <= zb) == zb {
		goto gL
	}
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	Pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	g2 = g0
	g3 = 0
	ol = Pb | (Pc<<8 | Pd<<16)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = g3 + za
	ze = 0
	if base.B2i32(g3 == -4)|base.B2i32(zd <= ze) == ze {
		goto gN
	}
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+45)))
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g4 = g2
	om = 4
	g5 = zd
	on = Pf | (Pg<<8 | Ph<<16)
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = 0
	if base.B2i32(om == oo)|base.B2i32(g5 <= oo) == oo {
		goto gP
	}
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	g6 = g4
	g7 = 0
	oq = Pj | (Pk<<8 | Pl<<16)
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zg = g7 + g5
	zh = 0
	if base.B2i32(g7 == -4)|base.B2i32(zg <= zh) == zh {
		goto gR
	}
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Pp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	g8 = g6
	g9 = 0
	or = Pn | (Po<<8 | Pp<<16)
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zj = g9 + zg
	zk = 0
	if base.B2i32(g9 == -4)|base.B2i32(zj <= zk) == zk {
		goto gT
	}
	Pr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	Pt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ha = g8
	os = 4
	hb = zj
	ot = Pr | (Ps<<8 | Pt<<16)
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = 0
	if base.B2i32(os == ou)|base.B2i32(hb <= ou) == ou {
		goto gV
	}
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	hc = ha
	hd = 0
	ow = Pv | (Pw<<8 | Px<<16)
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zm = hd + hb
	zn = 0
	if base.B2i32(hd == -4)|base.B2i32(zm <= zn) == zn {
		goto gX
	}
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	PA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	he = hc
	hf = 0
	ox = Pz | (PA<<8 | PB<<16)
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zp = hf + zm
	zq = 0
	if base.B2i32(hf == -4)|base.B2i32(zp <= zq) == zq {
		goto gZ
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+51)))
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	hg = he
	oy = 4
	hh = zp
	oz = PD | (PE<<8 | PF<<16)
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 0
	if base.B2i32(oy == oA)|base.B2i32(hh <= oA) == oA {
		goto g1
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	hi = hg
	hj = 0
	oC = PH | (PI<<8 | PJ<<16)
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = hj + hh
	zt = 0
	if base.B2i32(hj == -4)|base.B2i32(zs <= zt) == zt {
		goto g3
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	hk = hi
	hl = 0
	oD = PL | (PM<<8 | PN<<16)
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zv = hl + zs
	zw = 0
	if base.B2i32(hl == -4)|base.B2i32(zv <= zw) == zw {
		goto g5
	}
	PP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	hm = hk
	oE = 4
	hn = zv
	oF = PP | (PQ<<8 | PR<<16)
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = 0
	if base.B2i32(oE == oG)|base.B2i32(hn <= oG) == oG {
		goto g7
	}
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	ho = hm
	hp = 0
	oI = PT | (PU<<8 | PV<<16)
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = hp + hn
	zz = 0
	if base.B2i32(hp == -4)|base.B2i32(zy <= zz) == zz {
		goto g9
	}
	PX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+35)))
	PY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	hq = ho
	hr = 0
	oJ = PX | (PY<<8 | PZ<<16)
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = hr + zy
	zC = 0
	if base.B2i32(hr == -4)|base.B2i32(zB <= zC) == zC {
		goto hb
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	hs = hq
	oK = 4
	ht = zB
	oL = P1 | (P2<<8 | P3<<16)
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = 0
	if base.B2i32(oK == oM)|base.B2i32(ht <= oM) == oM {
		goto hd
	}
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+58)))
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	hu = hs
	hv = 0
	oO = P5 | (P6<<8 | P7<<16)
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zE = hv + ht
	zF = 0
	if base.B2i32(hv == -4)|base.B2i32(zE <= zF) == zF {
		goto hf
	}
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	Qa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+59)))
	hw = hu
	hx = 0
	oP = P9 | (Qa<<8 | Qb<<16)
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zH = hx + zE
	zI = 0
	if base.B2i32(hx == -4)|base.B2i32(zH <= zI) == zI {
		goto hh
	}
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	hy = hw
	oQ = 4
	hz = zH
	oR = Qd | (Qe<<8 | Qf<<16)
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = 0
	if base.B2i32(oQ == oS)|base.B2i32(hz <= oS) == oS {
		goto hj
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	Qj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	hA = hy
	hB = 0
	oU = Qh | (Qi<<8 | Qj<<16)
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = hB + hz
	zL = 0
	if base.B2i32(hB == -4)|base.B2i32(zK <= zL) == zL {
		goto hl
	}
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	hC = hA
	hD = 0
	oV = Ql | (Qm<<8 | Qn<<16)
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zN = hD + zK
	zO = 0
	if base.B2i32(hD == -4)|base.B2i32(zN <= zO) == zO {
		goto hn
	}
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
	hE = 0
	hF = zN
	oW = Qp
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zQ = hC + hE
	zR = 0
	if base.B2i32(hE == 2)|base.B2i32(hF <= zR) == zR {
		goto hp
	}
	zT = 0
	if hF <= zT {
		goto hq
	}
	Qr = 0
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qr)
	oX = aA
hr:
	t4 = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = t4
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = t4
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	aU = d + 360
	LF = *(*int64)(unsafe.Add(a, uint32(aU)+64))
	t5 = *(*int64)(unsafe.Add(a, uint32(aU)+80))
	U = LF + t5
	*(*int64)(unsafe.Add(a, uint32(aU)+64)) = U
	LG = *(*int64)(unsafe.Add(a, uint32(aU)+72))
	if uint64(U) < uint64(LF) {
		goto hs
	}
	bx = LG
ht:
	oY = d + 448
	if 111 < uint64(t5) {
		goto hu
	}
	hG = 112
hv:
	zU = base.I32_wrap_i64(t5)
	zV = hG - zU
	if zV != 0 {
		goto hw
	}
hx:
	zW = oY + hG
	LI = 37
	LJ = 65280
	LK = 21
	LL = 16711680
	LM = 5
	LN = 4278190080
	LO = 11
	LP = 1095216660480
	LQ = 27
	LR = 280375465082880
	LS = 43
	LT = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(zW+8))) = int64(uint64(U)>>53)&255 | (int64(uint64(U)>>(uint(LI)%64))&LJ | (int64(uint64(U)>>(uint(LK)%64))&LL | (int64(uint64(U)>>(uint(LM)%64))&LN | (U<<(uint(LO)%64)&LP | (U<<(uint(LQ)%64)&LR | (U<<(uint(LS)%64)&LT | U<<59))))))
	LU = bx << 3
	LV = 56
	*(*int64)(unsafe.Add(a, uint32(zW))) = int64(uint64(bx)>>(uint(LI)%64))&LJ | (int64(uint64(bx)>>(uint(LK)%64))&LL | (int64(uint64(bx)>>(uint(LM)%64))&LN | (bx<<(uint(LO)%64)&LP | (bx<<(uint(LQ)%64)&LR | (bx<<(uint(LS)%64)&LT | (LU|int64(uint64(U)>>61))<<(uint(LV)%64)))))) | int64(uint64(LU)>>(uint(LV)%64))
	m.StepsLeft = b - 1
	Fn8452(m, oY, hG+16, aU)
	a = m.M
	b = m.StepsLeft
	ej = 0
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ej != 64 {
		goto hz
	}
	base.MemoryFill(m, ct, int32(0), int32(64))
	if h != 0 {
		goto hA
	}
hB:
	if q != 0 {
		goto hC
	}
hD:
	base.MemoryFill(m, aU, int32(0), int32(344))
	base.MemoryFill(m, d+16, int32(0), int32(344))
	if mk != 0 {
		goto hE
	}
hF:
	if mn != 0 {
		goto hG
	}
hH:
	zX = 0
	if base.B2i32(ml == zX)|wr == zX {
		goto hI
	}
hJ:
	zY = 0
	if ws|base.B2i32(mo == zY) == zY {
		goto hK
	}
hL:
	if uint32(h) < 32769 {
		oZ = oX
		goto S
	}
	m.StepsLeft = b - 1
	Fn9523(m, H)
	a = m.M
	b = m.StepsLeft
	Qu = m.ExcPending
	if Qu != 0 {
		goto a
	}
	oZ = oX
S:
	m.G0 = d + 832
	if oZ == 0 {
		goto hM
	}
	m.StepsLeft = b - 1
	ek = Fn26283(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	el = Fn9571(m, ek&-8+24)
	a = m.M
	b = m.StepsLeft
	Qw = m.ExcPending
	if Qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(el))) = 94489280513
	zZ = el + 16
	if ek != 0 {
		goto hN
	}
hO:
	Qx = 0
	*(*uint8)(unsafe.Add(a, uint32(ek+zZ))) = uint8(Qx)
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn9523(m, aA)
	a = m.M
	b = m.StepsLeft
	Qy = m.ExcPending
	if Qy != 0 {
		goto a
	}
	A = el
	goto b
bU:
	L9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if L9 != 36 {
		A = p
		goto b
	}
	Ma = m.G0
	c = Ma - 320
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn26283(m, l0)
	a = m.M
	b = m.StepsLeft
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Mb != 36 {
		kE = 0
		goto T
	}
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Mc != 49 {
		kE = 0
		goto T
	}
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if Md == 36 {
		goto hP
	}
	t6 = 0
hQ:
	kE = t6
T:
	u = kE + l1
	n = p
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
	t8 = 0
	if base.B2i32(t7 == t8)|base.B2i32(t7 == 36)|base.B2i32(n == 8) == t8 {
		goto hS
	}
	w = c + 152
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(w)))
	t9 = (kF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = t9
	Me = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Me + base.B2i32(uint32(t9) < uint32(kF)) + int32(uint32(j)>>29)
	kG = kF & 63
	if kG != 0 {
		goto hT
	}
	kH = l0
	dw = j
hU:
	if uint32(dw) < 64 {
		goto hV
	}
	m.StepsLeft = b - 1
	Mg = Fn8093(m, w, kH, dw&-64)
	a = m.M
	b = m.StepsLeft
	uc = Mg
	kI = dw & 63
hW:
	if kI == 0 {
		goto i
	}
	base.MemoryCopy(m, c+176, uc, kI)
i:
	eS = 9040206
	dx = 3
	kJ = *(*int32)(unsafe.Add(a, uint32(w)))
	ud = (kJ + dx) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = ud
	Mh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mh + base.B2i32(uint32(ud) < uint32(kJ)) + 0
	kK = kJ & 63
	if kK != 0 {
		goto hX
	}
	kL = eS
	dz = dx
hY:
	if uint32(dz) < 64 {
		goto hZ
	}
	m.StepsLeft = b - 1
	Mj = Fn8093(m, w, kL, dz&-64)
	a = m.M
	b = m.StepsLeft
	ug = Mj
	kM = dz & 63
h0:
	if kM == 0 {
		goto U
	}
	base.MemoryCopy(m, c+176, ug, kM)
U:
	kN = *(*int32)(unsafe.Add(a, uint32(w)))
	uh = (kN + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(w))) = uh
	Mk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Mk + base.B2i32(uint32(uh) < uint32(kN)) + int32(uint32(n)>>29)
	kO = kN & 63
	if kO != 0 {
		goto h1
	}
	kP = u
	dB = n
h2:
	if uint32(dB) < 64 {
		goto h3
	}
	m.StepsLeft = b - 1
	Mm = Fn8093(m, w, kP, dB&-64)
	a = m.M
	b = m.StepsLeft
	uk = Mm
	kQ = dB & 63
h4:
	if kQ == 0 {
		goto j
	}
	base.MemoryCopy(m, c+176, uk, kQ)
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)))
	ul = (kR + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ul
	Mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mn + base.B2i32(uint32(ul) < uint32(kR)) + int32(uint32(j)>>29)
	kS = kR & 63
	if kS != 0 {
		goto h5
	}
	kT = l0
	dD = j
h6:
	if uint32(dD) < 64 {
		goto h7
	}
	m.StepsLeft = b - 1
	Mp = Fn8093(m, c, kT, dD&-64)
	a = m.M
	b = m.StepsLeft
	uo = Mp
	kU = dD & 63
h8:
	if kU == 0 {
		goto k
	}
	base.MemoryCopy(m, c+24, uo, kU)
k:
	kV = *(*int32)(unsafe.Add(a, uint32(c)))
	up = (kV + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = up
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mq + base.B2i32(uint32(up) < uint32(kV)) + int32(uint32(n)>>29)
	kW = kV & 63
	if kW != 0 {
		goto h9
	}
	kX = u
	dF = n
ia:
	if uint32(dF) < 64 {
		goto ib
	}
	m.StepsLeft = b - 1
	Ms = Fn8093(m, c, kX, dF&-64)
	a = m.M
	b = m.StepsLeft
	us = Ms
	kY = dF & 63
ic:
	if kY == 0 {
		goto l
	}
	base.MemoryCopy(m, c+24, us, kY)
l:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ut = (kZ + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = ut
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Mt + base.B2i32(uint32(ut) < uint32(kZ)) + int32(uint32(j)>>29)
	k0 = kZ & 63
	if k0 != 0 {
		goto id
	}
	k1 = l0
	dH = j
ie:
	if uint32(dH) < 64 {
		goto ig
	}
	m.StepsLeft = b - 1
	Mv = Fn8093(m, c, k1, dH&-64)
	a = m.M
	b = m.StepsLeft
	uw = Mv
	k2 = dH & 63
ih:
	if k2 == 0 {
		goto m
	}
	base.MemoryCopy(m, c+24, uw, k2)
m:
	C = c + 304
	dI = c + 24
	ux = *(*int32)(unsafe.Add(a, uint32(c)))
	uy = 63
	k3 = ux & uy
	Mw = 128
	*(*uint8)(unsafe.Add(a, uint32(dI+k3))) = uint8(Mw)
	uz = k3 + 1
	eT = k3 ^ uy
	if 7 < uint32(eT) {
		goto ii
	}
	if eT != 0 {
		goto ij
	}
ik:
	uA = 64
	m.StepsLeft = b - 1
	Mx = Fn8093(m, c, dI, uA)
	a = m.M
	b = m.StepsLeft
	My = *(*int32)(unsafe.Add(a, uint32(c)))
	uB = 0
	uC = uA
	uD = My
il:
	uE = uC - 8
	if uE != 0 {
		goto im
	}
in:
	uF = uD << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = uF
	*(*int32)(unsafe.Add(a, uint32(c))) = uF
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Mz
	m.StepsLeft = b - 1
	MA = Fn8093(m, c, dI, 64)
	a = m.M
	b = m.StepsLeft
	MB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(MB)
	MC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eU = 8
	MD = int32(uint32(MC) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(MD)
	ME = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ME)
	MF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(MF)
	MG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(MG)
	MH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	MI = int32(uint32(MH) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(MI)
	MJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(MJ)
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(MK)
	ML = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	MN = int32(uint32(MM) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+9)) = uint8(MN)
	MO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(C)+10)) = uint8(MO)
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(C)+11)) = uint8(MP)
	MQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(MQ)
	MR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	MS = int32(uint32(MR) >> (uint(eU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(C)+13)) = uint8(MS)
	MT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(C)+14)) = uint8(MT)
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(MU)
	m.StepsLeft = b - 1
	Fn26268(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dJ = j
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < dJ {
		goto ip
	}
	base.MemoryFill(m, c+304, int32(0), int32(16))
	eW = j
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eW != 0 {
		goto ir
	}
	M1 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(M1)
	M2 = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, _consts[61])) = uint16(M2)
	eX = 75653843
	cd = n + 1
	if cd == 0 {
		goto is
	}
	dQ = cd - 1
	if (eX^u)&3 != 0 {
		goto it
	}
	eY = 0
	if base.B2i32(u&3 == eY)|base.B2i32(dQ == eY) == eY {
		goto iu
	}
	az = u
	bz = dQ
	dR = base.B2i32(dQ != eY)
	bA = eX
d:
	if dR == 0 {
		fc = az
		fd = bA
		goto n
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(M3 == 0)|base.B2i32(uint32(bz) < 4) != 0 {
		e7 = az
		e8 = bA
		e9 = bz
		goto V
	}
	e5 = az
	e6 = bA
	lf = bz
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	uZ = -2139062144
	if (16843008-lg|lg)&uZ != uZ {
		ce = e5
		cf = e6
		cg = lf
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = lg
	lh = 4
	u0 = e6 + lh
	u1 = e5 + lh
	li = lf - lh
	if 3 < uint32(li) {
		e5 = u1
		e6 = u0
		lf = li
		goto iv
	}
	e7 = u1
	e8 = u0
	e9 = li
V:
	if e9 == 0 {
		fc = e7
		fd = e8
		goto n
	}
	ce = e7
	cf = e8
	cg = e9
c:
	fa = ce
	fb = cf
	u2 = cg
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	*(*uint8)(unsafe.Add(a, uint32(fb))) = uint8(u3)
	if u3 == 0 {
		fc = fa
		fd = fb
		goto n
	}
	lj = 1
	u4 = fb + lj
	u5 = fa + lj
	u6 = u2 - lj
	if u6 != 0 {
		fa = u5
		fb = u4
		u2 = u6
		goto iw
	}
	fc = u5
	fd = u4
n:
	M4 = 0
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(M4)
	u7 = fc
ix:
	m.StepsLeft = b - 1
	M5 = Fn26283(m, u7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	M6 = Fn26283(m, 75653840)
	a = m.M
	b = m.StepsLeft
	M7 = 36
	*(*uint16)(unsafe.Add(a, uint32(M6)+uint32(_consts[61]))) = uint16(M7)
	D = c + 304
	t = c + 152
	dS = c + 176
	u8 = *(*int32)(unsafe.Add(a, uint32(t)))
	u9 = 63
	lk = u8 & u9
	M8 = 128
	*(*uint8)(unsafe.Add(a, uint32(dS+lk))) = uint8(M8)
	va = lk + 1
	fe = lk ^ u9
	if 7 < uint32(fe) {
		goto iy
	}
	if fe != 0 {
		goto iz
	}
iA:
	vb = 64
	m.StepsLeft = b - 1
	M9 = Fn8093(m, t, dS, vb)
	a = m.M
	b = m.StepsLeft
	Na = *(*int32)(unsafe.Add(a, uint32(t)))
	vc = 0
	vd = vb
	ve = Na
iB:
	vf = vd - 8
	if vf != 0 {
		goto iC
	}
iD:
	vg = ve << 3
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = vg
	*(*int32)(unsafe.Add(a, uint32(t))) = vg
	Nb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = Nb
	m.StepsLeft = b - 1
	Nc = Fn8093(m, t, dS, 64)
	a = m.M
	b = m.StepsLeft
	Nd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Nd)
	Ne = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ff = 8
	Nf = int32(uint32(Ne) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(Nf)
	Ng = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(Ng)
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(Nh)
	Ni = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(Ni)
	Nj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Nk = int32(uint32(Nj) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(Nk)
	Nl = int32(*(*uint16)(unsafe.Add(a, uint32(t)+14)))
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(Nl)
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(Nm)
	Nn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(Nn)
	No = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Np = int32(uint32(No) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+9)) = uint8(Np)
	Nq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+18)))
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(Nq)
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+19)))
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(Nr)
	Ns = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(Ns)
	Nt = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Nu = int32(uint32(Nt) >> (uint(ff) % 32))
	*(*uint8)(unsafe.Add(a, uint32(D)+13)) = uint8(Nu)
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	*(*uint8)(unsafe.Add(a, uint32(D)+14)) = uint8(Nv)
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+23)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(Nw)
	m.StepsLeft = b - 1
	Fn26268(m, t, 152)
	a = m.M
	b = m.StepsLeft
	dT = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dT != 1000 {
		goto iF
	}
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(c)+316)))
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+310)))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	lK = n + 75653844
	lL = Og | (Oh<<8 | Oi<<16)
	lM = 4
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lM {
		goto iH
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(c)+317)))
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(c)+305)))
	lN = n + 75653848
	lO = Ok | (Ol<<8 | Om<<16)
	lP = 4
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lP {
		goto iJ
	}
	Oo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+318)))
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(c)+312)))
	Oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	lQ = n + 75653852
	lR = Oo | (Op<<8 | Oq<<16)
	lS = 4
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lS {
		goto iL
	}
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(c)+319)))
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(c)+313)))
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(c)+307)))
	lT = n + 75653856
	lU = Os | (Ot<<8 | Ou<<16)
	lV = 4
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lV {
		goto iN
	}
	Ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+309)))
	Ox = int32(*(*uint8)(unsafe.Add(a, uint32(c)+314)))
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	lW = n + 75653860
	lX = Ow | (Ox<<8 | Oy<<16)
	lY = 4
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < lY {
		goto iP
	}
	OA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+315)))
	lZ = n + 75653864
	l2 = OA
	l3 = 2
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < l3 {
		goto iR
	}
	OC = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[62]))) = uint8(OC)
	*(*int32)(unsafe.Add(a, _consts[63])) = n + 75653866
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	m.StepsLeft = b - 1
	d9 = Fn26283(m, 75653840)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ea = Fn9571(m, d9&-8+24)
	a = m.M
	b = m.StepsLeft
	OD = m.ExcPending
	if OD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ea))) = 94489280513
	vX = ea + 16
	if d9 != 0 {
		goto iS
	}
iT:
	OE = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+vX))) = uint8(OE)
	A = ea
	goto b
hP:
	t6 = 3
	goto hQ
hS:
	n = n + 1
	goto hR
hT:
	ua = c + 176
	ub = ua + kG
	dv = 64 - kG
	if uint32(j) < uint32(dv) {
		goto iU
	}
	if dv != 0 {
		goto iV
	}
iW:
	m.StepsLeft = b - 1
	Mf = Fn8093(m, w, ua, 64)
	a = m.M
	b = m.StepsLeft
	kH = l0 + dv
	dw = j - dv
	goto hU
iU:
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, ub, l0, j)
	goto i
iV:
	base.MemoryCopy(m, ub, l0, dv)
	goto iW
hV:
	uc = kH
	kI = dw
	goto hW
hX:
	ue = c + 176
	uf = ue + kK
	dy = 64 - kK
	if uint32(dx) < uint32(dy) {
		goto iX
	}
	if dy != 0 {
		goto iY
	}
iZ:
	m.StepsLeft = b - 1
	Mi = Fn8093(m, w, ue, 64)
	a = m.M
	b = m.StepsLeft
	kL = eS + dy
	dz = dx - dy
	goto hY
iX:
	base.MemoryCopy(m, uf, eS, dx)
	goto U
iY:
	base.MemoryCopy(m, uf, eS, dy)
	goto iZ
hZ:
	ug = kL
	kM = dz
	goto h0
h1:
	ui = c + 176
	uj = ui + kO
	dA = 64 - kO
	if uint32(n) < uint32(dA) {
		goto i0
	}
	if dA != 0 {
		goto i1
	}
i2:
	m.StepsLeft = b - 1
	Ml = Fn8093(m, w, ui, 64)
	a = m.M
	b = m.StepsLeft
	kP = u + dA
	dB = n - dA
	goto h2
i0:
	if n == 0 {
		goto j
	}
	base.MemoryCopy(m, uj, u, n)
	goto j
i1:
	base.MemoryCopy(m, uj, u, dA)
	goto i2
h3:
	uk = kP
	kQ = dB
	goto h4
h5:
	um = c + 24
	un = um + kS
	dC = 64 - kS
	if uint32(j) < uint32(dC) {
		goto i3
	}
	if dC != 0 {
		goto i4
	}
i5:
	m.StepsLeft = b - 1
	Mo = Fn8093(m, c, um, 64)
	a = m.M
	b = m.StepsLeft
	kT = l0 + dC
	dD = j - dC
	goto h6
i3:
	if j == 0 {
		goto k
	}
	base.MemoryCopy(m, un, l0, j)
	goto k
i4:
	base.MemoryCopy(m, un, l0, dC)
	goto i5
h7:
	uo = kT
	kU = dD
	goto h8
h9:
	uq = c + 24
	ur = uq + kW
	dE = 64 - kW
	if uint32(n) < uint32(dE) {
		goto i6
	}
	if dE != 0 {
		goto i7
	}
i8:
	m.StepsLeft = b - 1
	Mr = Fn8093(m, c, uq, 64)
	a = m.M
	b = m.StepsLeft
	kX = u + dE
	dF = n - dE
	goto ia
i6:
	if n == 0 {
		goto l
	}
	base.MemoryCopy(m, ur, u, n)
	goto l
i7:
	base.MemoryCopy(m, ur, u, dE)
	goto i8
ib:
	us = kX
	kY = dF
	goto ic
id:
	uu = c + 24
	uv = uu + k0
	dG = 64 - k0
	if uint32(j) < uint32(dG) {
		goto i9
	}
	if dG != 0 {
		goto ja
	}
jb:
	m.StepsLeft = b - 1
	Mu = Fn8093(m, c, uu, 64)
	a = m.M
	b = m.StepsLeft
	k1 = l0 + dG
	dH = j - dG
	goto ie
i9:
	if j == 0 {
		goto m
	}
	base.MemoryCopy(m, uv, l0, j)
	goto m
ja:
	base.MemoryCopy(m, uv, l0, dG)
	goto jb
ig:
	uw = k1
	k2 = dH
	goto ih
ii:
	uB = uz
	uC = eT
	uD = ux
	goto il
ij:
	base.MemoryFill(m, uz+dI, int32(0), eT)
	goto ik
im:
	base.MemoryFill(m, uB+dI, int32(0), uE)
	goto in
ip:
	cb = c + 152
	eV = c + 304
	uG = 16
	if uint32(uG) <= uint32(dJ) {
		goto jc
	}
	ay = dJ
jd:
	k4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	uH = (k4 + ay) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cb))) = uH
	MV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = MV + base.B2i32(uint32(uH) < uint32(k4)) + int32(uint32(ay)>>29)
	k5 = k4 & 63
	if k5 != 0 {
		goto je
	}
	k6 = eV
	dL = ay
jf:
	if uint32(dL) < 64 {
		goto jg
	}
	m.StepsLeft = b - 1
	MX = Fn8093(m, cb, k6, dL&-64)
	a = m.M
	b = m.StepsLeft
	uK = MX
	k7 = dL & 63
jh:
	if k7 == 0 {
		goto o
	}
	base.MemoryCopy(m, c+176, uK, k7)
o:
	dJ = dJ - 16
	goto io
jc:
	ay = uG
	goto jd
je:
	uI = c + 176
	uJ = uI + k5
	dK = 64 - k5
	if uint32(ay) < uint32(dK) {
		goto ji
	}
	if dK != 0 {
		goto jj
	}
jk:
	m.StepsLeft = b - 1
	MW = Fn8093(m, cb, uI, 64)
	a = m.M
	b = m.StepsLeft
	k6 = eV + dK
	dL = ay - dK
	goto jf
ji:
	if ay == 0 {
		goto o
	}
	base.MemoryCopy(m, uJ, eV, ay)
	goto o
jj:
	base.MemoryCopy(m, uJ, eV, dK)
	goto jk
jg:
	uK = k6
	k7 = dL
	goto jh
ir:
	cc = c + 152
	if eW&1 != 0 {
		goto jl
	}
	dM = l0
jm:
	dN = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	uL = (k8 + dN) & 536870911
	*(*int32)(unsafe.Add(a, uint32(cc))) = uL
	MY = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = MY + base.B2i32(uint32(uL) < uint32(k8)) + 0
	k9 = k8 & 63
	if k9 != 0 {
		goto jn
	}
	la = dM
	dP = dN
jo:
	if uint32(dP) < 64 {
		goto jp
	}
	m.StepsLeft = b - 1
	M0 = Fn8093(m, cc, la, dP&-64)
	a = m.M
	b = m.StepsLeft
	uO = M0
	lb = dP & 63
jq:
	if lb == 0 {
		goto W
	}
	base.MemoryCopy(m, c+176, uO, lb)
W:
	eW = int32(uint32(eW) >> 1)
	goto iq
jl:
	dM = c + 304
	goto jm
jn:
	uM = c + 176
	uN = uM + k9
	dO = 64 - k9
	if uint32(dN) < uint32(dO) {
		goto jr
	}
	if dO != 0 {
		goto js
	}
jt:
	m.StepsLeft = b - 1
	MZ = Fn8093(m, cc, uM, 64)
	a = m.M
	b = m.StepsLeft
	la = dM + dO
	dP = dN - dO
	goto jo
jr:
	base.MemoryCopy(m, uN, dM, dN)
	goto W
js:
	base.MemoryCopy(m, uN, dM, dO)
	goto jt
jp:
	uO = la
	lb = dP
	goto jq
is:
	u7 = u
	goto ix
it:
	e7 = u
	e8 = eX
	e9 = dQ
	goto V
iu:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(uP)
	if uP == 0 {
		goto ju
	}
	eZ = cd - 2
	lc = 0
	uQ = 75653844
	e0 = u + 1
	if base.B2i32(e0&3 == lc)|base.B2i32(eZ == lc) != 0 {
		az = e0
		bz = eZ
		dR = base.B2i32(eZ != lc)
		bA = uQ
		goto d
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(uR)
	if uR == 0 {
		ce = e0
		cf = uQ
		cg = eZ
		goto c
	}
	uS = 3
	e1 = cd - uS
	ld = 0
	uT = 75653845
	e2 = u + 2
	if base.B2i32(e2&uS == ld)|base.B2i32(e1 == ld) != 0 {
		az = e2
		bz = e1
		dR = base.B2i32(e1 != ld)
		bA = uT
		goto d
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(uU)
	if uU == 0 {
		ce = e2
		cf = uT
		cg = e1
		goto c
	}
	e3 = cd - 4
	le = 0
	uV = 3
	uW = 75653846
	e4 = u + uV
	if base.B2i32(e4&uV == le)|base.B2i32(e3 == le) != 0 {
		az = e4
		bz = e3
		dR = base.B2i32(e3 != le)
		bA = uW
		goto d
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(uX)
	if uX == 0 {
		ce = e4
		cf = uW
		cg = e3
		goto c
	}
	uY = cd - 5
	az = u + 4
	bz = uY
	dR = base.B2i32(uY != 0)
	bA = 75653847
	goto d
ju:
	ce = u
	cf = eX
	cg = dQ
	goto c
iy:
	vc = va
	vd = fe
	ve = u8
	goto iB
iz:
	base.MemoryFill(m, va+dS, int32(0), fe)
	goto iA
iC:
	base.MemoryFill(m, vc+dS, int32(0), vf)
	goto iD
iF:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	vh = dT & 1
	if vh != 0 {
		goto jv
	}
	fg = c + 304
	dW = 16
	lp = *(*int32)(unsafe.Add(a, uint32(c)))
	vm = (lp + dW) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vm
	NA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NA + base.B2i32(uint32(vm) < uint32(lp)) + 0
	lq = lp & 63
	if lq != 0 {
		goto jw
	}
	lr = fg
	dY = dW
jx:
	if uint32(dY) < 64 {
		goto jy
	}
	m.StepsLeft = b - 1
	NC = Fn8093(m, c, lr, dY&-64)
	a = m.M
	b = m.StepsLeft
	vp = NC
	ls = dY & 63
jz:
	if ls == 0 {
		goto p
	}
	base.MemoryCopy(m, c+24, vp, ls)
p:
	vq = dT & 65535
	ND = base.I32_rem_u_s(vq, int32(3))
	if ND != 0 {
		goto jA
	}
jB:
	NH = base.I32_rem_u_s(vq, int32(7))
	if NH != 0 {
		goto jC
	}
jD:
	if vh != 0 {
		goto jE
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	vD = (lF + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vD
	NO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NO + base.B2i32(uint32(vD) < uint32(lF)) + int32(uint32(j)>>29)
	lG = lF & 63
	if lG != 0 {
		goto jF
	}
	lH = l0
	d7 = j
jG:
	if uint32(d7) < 64 {
		goto jH
	}
	m.StepsLeft = b - 1
	NQ = Fn8093(m, c, lH, d7&-64)
	a = m.M
	b = m.StepsLeft
	vG = NQ
	lI = d7 & 63
jI:
	if lI == 0 {
		goto e
	}
	base.MemoryCopy(m, c+24, vG, lI)
e:
	vH = 1
	E = c + 304
	d8 = c + 24
	vI = *(*int32)(unsafe.Add(a, uint32(c)))
	vJ = 63
	lJ = vI & vJ
	NR = 128
	*(*uint8)(unsafe.Add(a, uint32(d8+lJ))) = uint8(NR)
	vK = lJ + vH
	fi = lJ ^ vJ
	if 7 < uint32(fi) {
		goto jJ
	}
	if fi != 0 {
		goto jK
	}
jL:
	vL = 64
	m.StepsLeft = b - 1
	NS = Fn8093(m, c, d8, vL)
	a = m.M
	b = m.StepsLeft
	NT = *(*int32)(unsafe.Add(a, uint32(c)))
	vM = 0
	vN = vL
	vO = NT
jM:
	vP = vN - 8
	if vP != 0 {
		goto jN
	}
jO:
	vQ = vO << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = vQ
	*(*int32)(unsafe.Add(a, uint32(c))) = vQ
	NU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = NU
	m.StepsLeft = b - 1
	NV = Fn8093(m, c, d8, 64)
	a = m.M
	b = m.StepsLeft
	NW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(NW)
	NX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = 8
	NY = int32(uint32(NX) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(NY)
	NZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(NZ)
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(N0)
	N1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(N1)
	N2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N3 = int32(uint32(N2) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+5)) = uint8(N3)
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(E)+6)) = uint8(N4)
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(E)+7)) = uint8(N5)
	N6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(N6)
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N8 = int32(uint32(N7) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+9)) = uint8(N8)
	N9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(N9)
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(Oa)
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(Ob)
	Oc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Od = int32(uint32(Oc) >> (uint(fj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(E)+13)) = uint8(Od)
	Oe = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(E)+14)) = uint8(Oe)
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(Of)
	m.StepsLeft = b - 1
	Fn26268(m, c, 152)
	a = m.M
	b = m.StepsLeft
	dT = dT + vH
	goto iE
jv:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	vi = (ll + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vi
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Nx + base.B2i32(uint32(vi) < uint32(ll)) + int32(uint32(j)>>29)
	lm = ll & 63
	if lm != 0 {
		goto jP
	}
	ln = l0
	dV = j
jQ:
	if uint32(dV) < 64 {
		goto jR
	}
	m.StepsLeft = b - 1
	Nz = Fn8093(m, c, ln, dV&-64)
	a = m.M
	b = m.StepsLeft
	vl = Nz
	lo = dV & 63
jS:
	if lo == 0 {
		goto q
	}
	base.MemoryCopy(m, c+24, vl, lo)
q:
	goto p
jP:
	vj = c + 24
	vk = vj + lm
	dU = 64 - lm
	if uint32(j) < uint32(dU) {
		goto jT
	}
	if dU != 0 {
		goto jU
	}
jV:
	m.StepsLeft = b - 1
	Ny = Fn8093(m, c, vj, 64)
	a = m.M
	b = m.StepsLeft
	ln = l0 + dU
	dV = j - dU
	goto jQ
jT:
	if j == 0 {
		goto q
	}
	base.MemoryCopy(m, vk, l0, j)
	goto q
jU:
	base.MemoryCopy(m, vk, l0, dU)
	goto jV
jR:
	vl = ln
	lo = dV
	goto jS
jw:
	vn = c + 24
	vo = vn + lq
	dX = 64 - lq
	if uint32(dW) < uint32(dX) {
		goto jW
	}
	if dX != 0 {
		goto jX
	}
jY:
	m.StepsLeft = b - 1
	NB = Fn8093(m, c, vn, 64)
	a = m.M
	b = m.StepsLeft
	lr = fg + dX
	dY = dW - dX
	goto jx
jW:
	base.MemoryCopy(m, vo, fg, dW)
	goto p
jX:
	base.MemoryCopy(m, vo, fg, dX)
	goto jY
jy:
	vp = lr
	ls = dY
	goto jz
jA:
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	vr = (lt + n) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vr
	NE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NE + base.B2i32(uint32(vr) < uint32(lt)) + int32(uint32(n)>>29)
	lu = lt & 63
	if lu != 0 {
		goto jZ
	}
	lv = u
	d0 = n
j0:
	if uint32(d0) < 64 {
		goto j1
	}
	m.StepsLeft = b - 1
	NG = Fn8093(m, c, lv, d0&-64)
	a = m.M
	b = m.StepsLeft
	vu = NG
	lw = d0 & 63
j2:
	if lw == 0 {
		goto r
	}
	base.MemoryCopy(m, c+24, vu, lw)
r:
	goto jB
jZ:
	vs = c + 24
	vt = vs + lu
	dZ = 64 - lu
	if uint32(n) < uint32(dZ) {
		goto j3
	}
	if dZ != 0 {
		goto j4
	}
j5:
	m.StepsLeft = b - 1
	NF = Fn8093(m, c, vs, 64)
	a = m.M
	b = m.StepsLeft
	lv = u + dZ
	d0 = n - dZ
	goto j0
j3:
	if n == 0 {
		goto r
	}
	base.MemoryCopy(m, vt, u, n)
	goto r
j4:
	base.MemoryCopy(m, vt, u, dZ)
	goto j5
j1:
	vu = lv
	lw = d0
	goto j2
jC:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	vv = (lx + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vv
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NI + base.B2i32(uint32(vv) < uint32(lx)) + int32(uint32(j)>>29)
	ly = lx & 63
	if ly != 0 {
		goto j6
	}
	lz = l0
	d2 = j
j7:
	if uint32(d2) < 64 {
		goto j8
	}
	m.StepsLeft = b - 1
	NK = Fn8093(m, c, lz, d2&-64)
	a = m.M
	b = m.StepsLeft
	vy = NK
	lA = d2 & 63
j9:
	if lA == 0 {
		goto s
	}
	base.MemoryCopy(m, c+24, vy, lA)
s:
	goto jD
j6:
	vw = c + 24
	vx = vw + ly
	d1 = 64 - ly
	if uint32(j) < uint32(d1) {
		goto ka
	}
	if d1 != 0 {
		goto kb
	}
kc:
	m.StepsLeft = b - 1
	NJ = Fn8093(m, c, vw, 64)
	a = m.M
	b = m.StepsLeft
	lz = l0 + d1
	d2 = j - d1
	goto j7
ka:
	if j == 0 {
		goto s
	}
	base.MemoryCopy(m, vx, l0, j)
	goto s
kb:
	base.MemoryCopy(m, vx, l0, d1)
	goto kc
j8:
	vy = lz
	lA = d2
	goto j9
jE:
	fh = c + 304
	d3 = 16
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	vz = (lB + d3) & 536870911
	*(*int32)(unsafe.Add(a, uint32(c))) = vz
	NL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = NL + base.B2i32(uint32(vz) < uint32(lB)) + 0
	lC = lB & 63
	if lC != 0 {
		goto kd
	}
	lD = fh
	d5 = d3
ke:
	if uint32(d5) < 64 {
		goto kf
	}
	m.StepsLeft = b - 1
	NN = Fn8093(m, c, lD, d5&-64)
	a = m.M
	b = m.StepsLeft
	vC = NN
	lE = d5 & 63
kg:
	if lE == 0 {
		goto X
	}
	base.MemoryCopy(m, c+24, vC, lE)
X:
	goto e
kd:
	vA = c + 24
	vB = vA + lC
	d4 = 64 - lC
	if uint32(d3) < uint32(d4) {
		goto kh
	}
	if d4 != 0 {
		goto ki
	}
kj:
	m.StepsLeft = b - 1
	NM = Fn8093(m, c, vA, 64)
	a = m.M
	b = m.StepsLeft
	lD = fh + d4
	d5 = d3 - d4
	goto ke
kh:
	base.MemoryCopy(m, vB, fh, d3)
	goto X
ki:
	base.MemoryCopy(m, vB, fh, d4)
	goto kj
kf:
	vC = lD
	lE = d5
	goto kg
jF:
	vE = c + 24
	vF = vE + lG
	d6 = 64 - lG
	if uint32(j) < uint32(d6) {
		goto kk
	}
	if d6 != 0 {
		goto kl
	}
km:
	m.StepsLeft = b - 1
	NP = Fn8093(m, c, vE, 64)
	a = m.M
	b = m.StepsLeft
	lH = l0 + d6
	d7 = j - d6
	goto jG
kk:
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, vF, l0, j)
	goto e
kl:
	base.MemoryCopy(m, vF, l0, d6)
	goto km
jH:
	vG = lH
	lI = d7
	goto jI
jJ:
	vM = vK
	vN = fi
	vO = vI
	goto jM
jK:
	base.MemoryFill(m, vK+d8, int32(0), fi)
	goto jL
jN:
	base.MemoryFill(m, vM+d8, int32(0), vP)
	goto jO
iH:
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(lL&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(Oj)
	vR = 1
	lK = lK + vR
	lL = int32(uint32(lL) >> 6)
	lM = lM - vR
	goto iG
iJ:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(lO&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(On)
	vS = 1
	lN = lN + vS
	lO = int32(uint32(lO) >> 6)
	lP = lP - vS
	goto iI
iL:
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(lR&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lQ))) = uint8(Or)
	vT = 1
	lQ = lQ + vT
	lR = int32(uint32(lR) >> 6)
	lS = lS - vT
	goto iK
iN:
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(lU&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(Ov)
	vU = 1
	lT = lT + vU
	lU = int32(uint32(lU) >> 6)
	lV = lV - vU
	goto iM
iP:
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(lX&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(Oz)
	vV = 1
	lW = lW + vV
	lX = int32(uint32(lX) >> 6)
	lY = lY - vV
	goto iO
iR:
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(l2&63)+uint32(_consts[68]))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(OB)
	vW = 1
	lZ = lZ + vW
	l2 = int32(uint32(l2) >> 6)
	l3 = l3 - vW
	goto iQ
a:
	m.StepsLeft = b
	return 0
iS:
	base.MemoryCopy(m, vX, int32(75653840), d9)
	goto iT
kn:
	oZ = 0
	goto S
eR:
	l4 = 36 - vZ
	goto L
eS:
	l4 = 54 - v0
	goto L
eT:
	v1 = 0
	goto eU
eV:
	wa = v2
	wb = 0
	goto eY
eZ:
	l9 = vY
	at = eb
	wh = 0
	goto e2
e0:
	if uint32(wc-1000000000) < 3294968296 {
		goto kn
	}
	wf = wc
	wg = wd + 1
	goto e1
ko:
	kA = 0
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = kA
	*(*int64)(unsafe.Add(a, uint32(aB))) = kA
	mb = 9040245
	mc = ma
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wi = aB + int32(uint32(mc)>>3)&28
	OP = *(*int32)(unsafe.Add(a, uint32(wi)))
	wj = 1
	*(*int32)(unsafe.Add(a, uint32(wi))) = int32(int64(OP) | int64(wj<<(uint(mc)%32)))
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	if wk != 0 {
		mb = mb + wj
		mc = wk
		goto kp
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if wl == 0 {
		fl = at
		goto h
	}
	md = at
	me = wl
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(me)>>3)&28)))
	if int32(uint32(OQ)>>(uint(me)%32))&1 != 0 {
		fl = md
		goto h
	}
	mf = md + 1
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if wm != 0 {
		md = mf
		me = wm
		goto kq
	}
	fl = mf
	goto h
e3:
	ON = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if ON != 0 {
		goto ko
	}
	goto e4
e5:
	wo = h + 8
	wp = base.B2i32(uint32(wo) < 32769)
	if wp == 0 {
		goto kr
	}
	mg = d - (h+23)&-16
	m.G0 = mg
	wq = mg
	mh = mg
ks:
	mi = mh&-8 + 8
	if h != 0 {
		goto kt
	}
ku:
	F = mi
	mj = wq
	mk = mi
	ml = mh
	wr = wp
	goto e6
kr:
	m.StepsLeft = b - 1
	OR = Fn9571(m, wo)
	a = m.M
	b = m.StepsLeft
	OS = m.ExcPending
	if OS != 0 {
		goto a
	}
	wq = d
	mh = OR
	goto ks
kt:
	base.MemoryCopy(m, mi, l0, h)
	goto ku
e7:
	q = wn
	goto e8
e9:
	K = at
	mm = mj
	mn = 0
	mo = p
	goto fc
fa:
	base.MemoryCopy(m, fn, at, q)
	goto fb
fd:
	fo = d + 448
	mp = base.I32_wrap_i64(to)
	wt = 256 - mp
	if uint32(wt) < uint32(h) {
		goto kv
	}
	bB = h
kw:
	if bB != 0 {
		goto kx
	}
ky:
	tp = to + base.I64_extend_i32_u(bB)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tp
	if uint64(tp) < 129 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn8452(m, fo, base.I32_wrap_i64(tp)&-128, x)
	a = m.M
	b = m.StepsLeft
	VU = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Js = VU & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Js
	wu = base.I32_wrap_i64(Js)
	if wu == 0 {
		goto Y
	}
	base.MemoryCopy(m, fo, fo+(bB+mp)&-128, wu)
Y:
	ch = F + bB
	aC = h - bB
	goto fe
kv:
	bB = wt
	goto kw
kx:
	base.MemoryCopy(m, fo+mp, F, bB)
	goto ky
M:
	ms = d + 448
	wz = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fr != 0 {
		goto kz
	}
kA:
	mt = fr + wz
	if uint32(mt) < 128 {
		mu = mt
		goto Z
	}
	wA = 128
	m.StepsLeft = b - 1
	Fn8452(m, ms, wA, x)
	a = m.M
	b = m.StepsLeft
	fs = mt - wA
	if fs == 0 {
		mu = fs
		goto Z
	}
	base.MemoryCopy(m, ms, d+576, fs)
	mu = fs
Z:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mu)
	goto fh
kB:
	wy = fp
	fr = aC - (aC-1)&-128
	goto M
ff:
	if ch&7 == 0 {
		ww = aC & -128
		m.StepsLeft = b - 1
		Fn8452(m, ch, ww, x)
		a = m.M
		b = m.StepsLeft
		wx = ch + ww
		mr = aC & 127
		goto fg
	}
	wv = d + 448
	fp = ch
	mq = aC
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mq) < 129 {
		goto kB
	}
	fq = 128
	base.MemoryCopy(m, wv, fp, fq)
	m.StepsLeft = b - 1
	Fn8452(m, wv, fq, x)
	a = m.M
	b = m.StepsLeft
	fp = fp + fq
	mq = mq - fq
	goto kC
kz:
	base.MemoryCopy(m, ms+wz, wy, fr)
	goto kA
fi:
	ft = d + 448
	mv = base.I32_wrap_i64(tq)
	wB = 256 - mv
	if uint32(wB) < uint32(q) {
		goto kD
	}
	bC = q
kE:
	if bC != 0 {
		goto kF
	}
kG:
	tr = tq + base.I64_extend_i32_u(bC)
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = tr
	if uint64(tr) < 129 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn8452(m, ft, base.I32_wrap_i64(tr)&-128, x)
	a = m.M
	b = m.StepsLeft
	VV = *(*int64)(unsafe.Add(a, uint32(x)+80))
	Jt = VV & 127
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = Jt
	wC = base.I32_wrap_i64(Jt)
	if wC == 0 {
		goto aa
	}
	base.MemoryCopy(m, ft, ft+(bC+mv)&-128, wC)
aa:
	ci = K + bC
	aD = q - bC
	goto fj
kD:
	bC = wB
	goto kE
kF:
	base.MemoryCopy(m, ft+mv, K, bC)
	goto kG
N:
	my = d + 448
	wH = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if fw != 0 {
		goto kH
	}
kI:
	mz = fw + wH
	if uint32(mz) < 128 {
		mA = mz
		goto ab
	}
	wI = 128
	m.StepsLeft = b - 1
	Fn8452(m, my, wI, x)
	a = m.M
	b = m.StepsLeft
	fx = mz - wI
	if fx == 0 {
		mA = fx
		goto ab
	}
	base.MemoryCopy(m, my, d+576, fx)
	mA = fx
ab:
	*(*int64)(unsafe.Add(a, uint32(x)+80)) = base.I64_extend_i32_u(mA)
	goto fm
kJ:
	wG = fu
	fw = aD - (aD-1)&-128
	goto N
fk:
	if ci&7 == 0 {
		wE = aD & -128
		m.StepsLeft = b - 1
		Fn8452(m, ci, wE, x)
		a = m.M
		b = m.StepsLeft
		wF = ci + wE
		mx = aD & 127
		goto fl
	}
	wD = d + 448
	fu = ci
	mw = aD
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mw) < 129 {
		goto kJ
	}
	fv = 128
	base.MemoryCopy(m, wD, fu, fv)
	m.StepsLeft = b - 1
	Fn8452(m, wD, fv, x)
	a = m.M
	b = m.StepsLeft
	fu = fu + fv
	mw = mw - fv
	goto kK
kH:
	base.MemoryCopy(m, my+wH, wG, fw)
	goto kI
fn:
	fy = d + 104
	mB = base.I32_wrap_i64(ts)
	wJ = 256 - mB
	if uint32(wJ) < uint32(h) {
		goto kL
	}
	bD = h
kM:
	if bD != 0 {
		goto kN
	}
kO:
	tt = ts + base.I64_extend_i32_u(bD)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tt
	if uint64(tt) < 129 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn8452(m, fy, base.I32_wrap_i64(tt)&-128, k)
	a = m.M
	b = m.StepsLeft
	VW = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Ju = VW & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Ju
	wK = base.I32_wrap_i64(Ju)
	if wK == 0 {
		goto ac
	}
	base.MemoryCopy(m, fy, fy+(bD+mB)&-128, wK)
ac:
	cj = F + bD
	aE = h - bD
	goto fo
kL:
	bD = wJ
	goto kM
kN:
	base.MemoryCopy(m, fy+mB, F, bD)
	goto kO
O:
	mE = d + 104
	wP = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fB != 0 {
		goto kP
	}
kQ:
	mF = fB + wP
	if uint32(mF) < 128 {
		mG = mF
		goto ad
	}
	wQ = 128
	m.StepsLeft = b - 1
	Fn8452(m, mE, wQ, k)
	a = m.M
	b = m.StepsLeft
	fC = mF - wQ
	if fC == 0 {
		mG = fC
		goto ad
	}
	base.MemoryCopy(m, mE, d+232, fC)
	mG = fC
ad:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mG)
	goto fr
kR:
	wO = fz
	fB = aE - (aE-1)&-128
	goto O
fp:
	if cj&7 == 0 {
		wM = aE & -128
		m.StepsLeft = b - 1
		Fn8452(m, cj, wM, k)
		a = m.M
		b = m.StepsLeft
		wN = cj + wM
		mD = aE & 127
		goto fq
	}
	wL = d + 104
	fz = cj
	mC = aE
kS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mC) < 129 {
		goto kR
	}
	fA = 128
	base.MemoryCopy(m, wL, fz, fA)
	m.StepsLeft = b - 1
	Fn8452(m, wL, fA, k)
	a = m.M
	b = m.StepsLeft
	fz = fz + fA
	mC = mC - fA
	goto kS
kP:
	base.MemoryCopy(m, mE+wP, wO, fB)
	goto kQ
fs:
	fD = d + 104
	mH = base.I32_wrap_i64(tu)
	wR = 256 - mH
	if uint32(wR) < uint32(q) {
		goto kT
	}
	bE = q
kU:
	if bE != 0 {
		goto kV
	}
kW:
	tv = tu + base.I64_extend_i32_u(bE)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tv
	if uint64(tv) < 129 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn8452(m, fD, base.I32_wrap_i64(tv)&-128, k)
	a = m.M
	b = m.StepsLeft
	VX = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jv = VX & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jv
	wS = base.I32_wrap_i64(Jv)
	if wS == 0 {
		goto ae
	}
	base.MemoryCopy(m, fD, fD+(bE+mH)&-128, wS)
ae:
	ck = K + bE
	aF = q - bE
	goto ft
kT:
	bE = wR
	goto kU
kV:
	base.MemoryCopy(m, fD+mH, K, bE)
	goto kW
P:
	mK = d + 104
	wX = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fG != 0 {
		goto kX
	}
kY:
	mL = fG + wX
	if uint32(mL) < 128 {
		mM = mL
		goto af
	}
	wY = 128
	m.StepsLeft = b - 1
	Fn8452(m, mK, wY, k)
	a = m.M
	b = m.StepsLeft
	fH = mL - wY
	if fH == 0 {
		mM = fH
		goto af
	}
	base.MemoryCopy(m, mK, d+232, fH)
	mM = fH
af:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mM)
	goto fw
kZ:
	wW = fE
	fG = aF - (aF-1)&-128
	goto P
fu:
	if ck&7 == 0 {
		wU = aF & -128
		m.StepsLeft = b - 1
		Fn8452(m, ck, wU, k)
		a = m.M
		b = m.StepsLeft
		wV = ck + wU
		mJ = aF & 127
		goto fv
	}
	wT = d + 104
	fE = ck
	mI = aF
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mI) < 129 {
		goto kZ
	}
	fF = 128
	base.MemoryCopy(m, wT, fE, fF)
	m.StepsLeft = b - 1
	Fn8452(m, wT, fF, k)
	a = m.M
	b = m.StepsLeft
	fE = fE + fF
	mI = mI - fF
	goto k0
kX:
	base.MemoryCopy(m, mK+wX, wW, fG)
	goto kY
fx:
	fI = d + 104
	mN = base.I32_wrap_i64(tw)
	wZ = 256 - mN
	if uint32(wZ) < uint32(h) {
		goto k1
	}
	bF = h
k2:
	if bF != 0 {
		goto k3
	}
k4:
	tx = tw + base.I64_extend_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = tx
	if uint64(tx) < 129 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn8452(m, fI, base.I32_wrap_i64(tx)&-128, k)
	a = m.M
	b = m.StepsLeft
	VY = *(*int64)(unsafe.Add(a, uint32(k)+80))
	Jw = VY & 127
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = Jw
	w0 = base.I32_wrap_i64(Jw)
	if w0 == 0 {
		goto ag
	}
	base.MemoryCopy(m, fI, fI+(bF+mN)&-128, w0)
ag:
	cl = F + bF
	aG = h - bF
	goto fy
k1:
	bF = wZ
	goto k2
k3:
	base.MemoryCopy(m, fI+mN, F, bF)
	goto k4
Q:
	mQ = d + 104
	w5 = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if fL != 0 {
		goto k5
	}
k6:
	mR = fL + w5
	if uint32(mR) < 128 {
		mS = mR
		goto ah
	}
	w6 = 128
	m.StepsLeft = b - 1
	Fn8452(m, mQ, w6, k)
	a = m.M
	b = m.StepsLeft
	fM = mR - w6
	if fM == 0 {
		mS = fM
		goto ah
	}
	base.MemoryCopy(m, mQ, d+232, fM)
	mS = fM
ah:
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = base.I64_extend_i32_u(mS)
	goto fB
k7:
	w4 = fJ
	fL = aG - (aG-1)&-128
	goto Q
fz:
	if cl&7 == 0 {
		w2 = aG & -128
		m.StepsLeft = b - 1
		Fn8452(m, cl, w2, k)
		a = m.M
		b = m.StepsLeft
		w3 = cl + w2
		mP = aG & 127
		goto fA
	}
	w1 = d + 104
	fJ = cl
	mO = aG
k8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mO) < 129 {
		goto k7
	}
	fK = 128
	base.MemoryCopy(m, w1, fJ, fK)
	m.StepsLeft = b - 1
	Fn8452(m, w1, fK, k)
	a = m.M
	b = m.StepsLeft
	fJ = fJ + fK
	mO = mO - fK
	goto k8
k5:
	base.MemoryCopy(m, mQ+w5, w4, fL)
	goto k6
fC:
	Jz = Jy + 1
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = Jz
	bn = Jz
	goto fD
fE:
	fN = 240
	goto fF
fG:
	base.MemoryCopy(m, mT+w7, int32(23209344), w8)
	goto fH
fJ:
	bo = *(*int64)(unsafe.Add(a, uint32(k+ec)))
	JO = 56
	JP = 65280
	JQ = 40
	JR = 16711680
	JS = 24
	JT = 4278190080
	JU = 8
	*(*int64)(unsafe.Add(a, uint32(f+ec))) = bo<<(uint(JO)%64) | bo&JP<<(uint(JQ)%64) | (bo&JR<<(uint(JS)%64) | bo&JT<<(uint(JU)%64)) | (int64(uint64(bo)>>(uint(JU)%64))&JT | int64(uint64(bo)>>(uint(JS)%64))&JR | (int64(uint64(bo)>>(uint(JQ)%64))&JP | int64(uint64(bo)>>(uint(JO)%64))))
	ec = ec + 8
	goto fI
fL:
	fO = 64
	V = d + 360
	tz = *(*int64)(unsafe.Add(a, uint32(V)+80))
	if base.B2i32(tz == 0) == 0 {
		goto k9
	}
	co = f
	aH = fO
la:
	if 128 <= uint32(aH) {
		goto lb
	}
	xe = co
	mW = aH
lc:
	if mW != 0 {
		xf = xe
		fS = mW
		goto ai
	}
ld:
	bG = bG + -64
	goto fK
k9:
	fP = d + 448
	mU = base.I32_wrap_i64(tz)
	xa = 256 - mU
	if uint32(xa) < uint32(fO) {
		goto le
	}
	bH = fO
lf:
	if bH != 0 {
		goto lg
	}
lh:
	tA = tz + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = tA
	if uint64(tA) < 129 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn8452(m, fP, base.I32_wrap_i64(tA)&-128, V)
	a = m.M
	b = m.StepsLeft
	VZ = *(*int64)(unsafe.Add(a, uint32(V)+80))
	JV = VZ & 127
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = JV
	xb = base.I32_wrap_i64(JV)
	if xb == 0 {
		goto aj
	}
	base.MemoryCopy(m, fP, fP+(bH+mU)&-128, xb)
aj:
	co = f + bH
	aH = fO - bH
	goto la
le:
	bH = xa
	goto lf
lg:
	base.MemoryCopy(m, fP+mU, f, bH)
	goto lh
ai:
	mX = d + 448
	xg = *(*int32)(unsafe.Add(a, uint32(V)+80))
	if fS != 0 {
		goto li
	}
lj:
	mY = fS + xg
	if uint32(mY) < 128 {
		mZ = mY
		goto ak
	}
	xh = 128
	m.StepsLeft = b - 1
	Fn8452(m, mX, xh, V)
	a = m.M
	b = m.StepsLeft
	fT = mY - xh
	if fT == 0 {
		mZ = fT
		goto ak
	}
	base.MemoryCopy(m, mX, d+576, fT)
	mZ = fT
ak:
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = base.I64_extend_i32_u(mZ)
	goto ld
lk:
	xf = fQ
	fS = aH - (aH-1)&-128
	goto ai
lb:
	if co&7 == 0 {
		xd = aH & -128
		m.StepsLeft = b - 1
		Fn8452(m, co, xd, V)
		a = m.M
		b = m.StepsLeft
		xe = co + xd
		mW = aH & 127
		goto lc
	}
	xc = d + 448
	fQ = co
	mV = aH
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(mV) < 129 {
		goto lk
	}
	fR = 128
	base.MemoryCopy(m, xc, fQ, fR)
	m.StepsLeft = b - 1
	Fn8452(m, xc, fR, V)
	a = m.M
	b = m.StepsLeft
	fQ = fQ + fR
	mV = mV - fR
	goto ll
li:
	base.MemoryCopy(m, mX+xg, xf, fS)
	goto lj
fM:
	fU = d + 448
	m0 = base.I32_wrap_i64(tB)
	xi = 256 - m0
	if uint32(xi) < uint32(bG) {
		goto lm
	}
	bI = bG
ln:
	if bI != 0 {
		goto lo
	}
lp:
	tC = tB + base.I64_extend_i32_u(bI)
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = tC
	if uint64(tC) < 129 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn8452(m, fU, base.I32_wrap_i64(tC)&-128, W)
	a = m.M
	b = m.StepsLeft
	V0 = *(*int64)(unsafe.Add(a, uint32(W)+80))
	JW = V0 & 127
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = JW
	xj = base.I32_wrap_i64(JW)
	if xj == 0 {
		goto al
	}
	base.MemoryCopy(m, fU, fU+(bI+m0)&-128, xj)
al:
	cp = f + bI
	aI = bG - bI
	goto fN
lm:
	bI = xi
	goto ln
lo:
	base.MemoryCopy(m, fU+m0, f, bI)
	goto lp
R:
	m3 = d + 448
	xo = *(*int32)(unsafe.Add(a, uint32(W)+80))
	if fX != 0 {
		goto lq
	}
lr:
	m4 = fX + xo
	if uint32(m4) < 128 {
		m5 = m4
		goto am
	}
	xp = 128
	m.StepsLeft = b - 1
	Fn8452(m, m3, xp, W)
	a = m.M
	b = m.StepsLeft
	fY = m4 - xp
	if fY == 0 {
		m5 = fY
		goto am
	}
	base.MemoryCopy(m, m3, d+576, fY)
	m5 = fY
am:
	*(*int64)(unsafe.Add(a, uint32(W)+80)) = base.I64_extend_i32_u(m5)
	goto fQ
ls:
	xn = fV
	fX = aI - (aI-1)&-128
	goto R
fO:
	if cp&7 == 0 {
		xl = aI & -128
		m.StepsLeft = b - 1
		Fn8452(m, cp, xl, W)
		a = m.M
		b = m.StepsLeft
		xm = cp + xl
		m2 = aI & 127
		goto fP
	}
	xk = d + 448
	fV = cp
	m1 = aI
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m1) < 129 {
		goto ls
	}
	fW = 128
	base.MemoryCopy(m, xk, fV, fW)
	m.StepsLeft = b - 1
	Fn8452(m, xk, fW, W)
	a = m.M
	b = m.StepsLeft
	fV = fV + fW
	m1 = m1 - fW
	goto lt
lq:
	base.MemoryCopy(m, m3+xo, xn, fX)
	goto lr
fS:
	if fZ&1 != 0 {
		goto lu
	}
	Y = d + 360
	tF = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	if base.B2i32(tF == 0) == 0 {
		goto lv
	}
	cr = F
	aK = h
lw:
	if 128 <= uint32(aK) {
		goto lx
	}
	xC = cr
	ne = aK
ly:
	if ne != 0 {
		xD = xC
		f9 = ne
		goto an
	}
ao:
	fZ = int32(uint32(fZ) >> 1)
	goto fR
lu:
	f0 = 64
	X = d + 360
	tD = *(*int64)(unsafe.Add(a, uint32(X)+80))
	if base.B2i32(tD == 0) == 0 {
		goto lz
	}
	cq = f
	aJ = f0
lA:
	if 128 <= uint32(aJ) {
		goto lB
	}
	xu = cq
	m8 = aJ
lC:
	if m8 != 0 {
		xv = xu
		f4 = m8
		goto ap
	}
lD:
	goto ao
lz:
	f1 = d + 448
	m6 = base.I32_wrap_i64(tD)
	xq = 256 - m6
	if uint32(xq) < uint32(f0) {
		goto lE
	}
	bJ = f0
lF:
	if bJ != 0 {
		goto lG
	}
lH:
	tE = tD + base.I64_extend_i32_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = tE
	if uint64(tE) < 129 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn8452(m, f1, base.I32_wrap_i64(tE)&-128, X)
	a = m.M
	b = m.StepsLeft
	V1 = *(*int64)(unsafe.Add(a, uint32(X)+80))
	JX = V1 & 127
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = JX
	xr = base.I32_wrap_i64(JX)
	if xr == 0 {
		goto aq
	}
	base.MemoryCopy(m, f1, f1+(bJ+m6)&-128, xr)
aq:
	cq = f + bJ
	aJ = f0 - bJ
	goto lA
lE:
	bJ = xq
	goto lF
lG:
	base.MemoryCopy(m, f1+m6, f, bJ)
	goto lH
ap:
	m9 = d + 448
	xw = *(*int32)(unsafe.Add(a, uint32(X)+80))
	if f4 != 0 {
		goto lI
	}
lJ:
	na = f4 + xw
	if uint32(na) < 128 {
		nb = na
		goto ar
	}
	xx = 128
	m.StepsLeft = b - 1
	Fn8452(m, m9, xx, X)
	a = m.M
	b = m.StepsLeft
	f5 = na - xx
	if f5 == 0 {
		nb = f5
		goto ar
	}
	base.MemoryCopy(m, m9, d+576, f5)
	nb = f5
ar:
	*(*int64)(unsafe.Add(a, uint32(X)+80)) = base.I64_extend_i32_u(nb)
	goto lD
lK:
	xv = f2
	f4 = aJ - (aJ-1)&-128
	goto ap
lB:
	if cq&7 == 0 {
		xt = aJ & -128
		m.StepsLeft = b - 1
		Fn8452(m, cq, xt, X)
		a = m.M
		b = m.StepsLeft
		xu = cq + xt
		m8 = aJ & 127
		goto lC
	}
	xs = d + 448
	f2 = cq
	m7 = aJ
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(m7) < 129 {
		goto lK
	}
	f3 = 128
	base.MemoryCopy(m, xs, f2, f3)
	m.StepsLeft = b - 1
	Fn8452(m, xs, f3, X)
	a = m.M
	b = m.StepsLeft
	f2 = f2 + f3
	m7 = m7 - f3
	goto lL
lI:
	base.MemoryCopy(m, m9+xw, xv, f4)
	goto lJ
lv:
	f6 = d + 448
	nc = base.I32_wrap_i64(tF)
	xy = 256 - nc
	if uint32(xy) < uint32(h) {
		goto lM
	}
	bK = h
lN:
	if bK != 0 {
		goto lO
	}
lP:
	tG = tF + base.I64_extend_i32_u(bK)
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = tG
	if uint64(tG) < 129 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn8452(m, f6, base.I32_wrap_i64(tG)&-128, Y)
	a = m.M
	b = m.StepsLeft
	V2 = *(*int64)(unsafe.Add(a, uint32(Y)+80))
	JY = V2 & 127
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = JY
	xz = base.I32_wrap_i64(JY)
	if xz == 0 {
		goto as
	}
	base.MemoryCopy(m, f6, f6+(bK+nc)&-128, xz)
as:
	cr = F + bK
	aK = h - bK
	goto lw
lM:
	bK = xy
	goto lN
lO:
	base.MemoryCopy(m, f6+nc, F, bK)
	goto lP
an:
	nf = d + 448
	xE = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	if f9 != 0 {
		goto lQ
	}
lR:
	ng = f9 + xE
	if uint32(ng) < 128 {
		nh = ng
		goto at
	}
	xF = 128
	m.StepsLeft = b - 1
	Fn8452(m, nf, xF, Y)
	a = m.M
	b = m.StepsLeft
	ga = ng - xF
	if ga == 0 {
		nh = ga
		goto at
	}
	base.MemoryCopy(m, nf, d+576, ga)
	nh = ga
at:
	*(*int64)(unsafe.Add(a, uint32(Y)+80)) = base.I64_extend_i32_u(nh)
	goto ao
lS:
	xD = f7
	f9 = aK - (aK-1)&-128
	goto an
lx:
	if cr&7 == 0 {
		xB = aK & -128
		m.StepsLeft = b - 1
		Fn8452(m, cr, xB, Y)
		a = m.M
		b = m.StepsLeft
		xC = cr + xB
		ne = aK & 127
		goto ly
	}
	xA = d + 448
	f7 = cr
	nd = aK
lT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nd) < 129 {
		goto lS
	}
	f8 = 128
	base.MemoryCopy(m, xA, f7, f8)
	m.StepsLeft = b - 1
	Fn8452(m, xA, f8, Y)
	a = m.M
	b = m.StepsLeft
	f7 = f7 + f8
	nd = nd - f8
	goto lT
lQ:
	base.MemoryCopy(m, nf+xE, xD, f9)
	goto lR
fT:
	J1 = J0 + 1
	*(*int64)(unsafe.Add(a, uint32(bL)+72)) = J1
	bp = J1
	goto fU
fV:
	gb = 240
	goto fW
fX:
	base.MemoryCopy(m, ni+xG, int32(23209344), xH)
	goto fY
f0:
	bq = *(*int64)(unsafe.Add(a, uint32(bL+ed)))
	Kg = 56
	Kh = 65280
	Ki = 40
	Kj = 16711680
	Kk = 24
	Kl = 4278190080
	Km = 8
	*(*int64)(unsafe.Add(a, uint32(f+ed))) = bq<<(uint(Kg)%64) | bq&Kh<<(uint(Ki)%64) | (bq&Kj<<(uint(Kk)%64) | bq&Kl<<(uint(Km)%64)) | (int64(uint64(bq)>>(uint(Km)%64))&Kl | int64(uint64(bq)>>(uint(Kk)%64))&Kj | (int64(uint64(bq)>>(uint(Ki)%64))&Kh | int64(uint64(bq)>>(uint(Kg)%64))))
	ed = ed + 8
	goto fZ
f2:
	Z = d + 16
	tJ = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	if base.B2i32(tJ == 0) == 0 {
		goto lU
	}
	cs = F
	aL = h
lV:
	if 128 <= uint32(aL) {
		goto lW
	}
	xN = cs
	nm = aL
lX:
	if nm != 0 {
		xO = xN
		gf = nm
		goto au
	}
lY:
	nj = nj - 1
	goto f1
lU:
	gc = d + 104
	nk = base.I32_wrap_i64(tJ)
	xJ = 256 - nk
	if uint32(xJ) < uint32(h) {
		goto lZ
	}
	bM = h
l0:
	if bM != 0 {
		goto l1
	}
l2:
	tK = tJ + base.I64_extend_i32_u(bM)
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = tK
	if uint64(tK) < 129 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn8452(m, gc, base.I32_wrap_i64(tK)&-128, Z)
	a = m.M
	b = m.StepsLeft
	V3 = *(*int64)(unsafe.Add(a, uint32(Z)+80))
	Kn = V3 & 127
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = Kn
	xK = base.I32_wrap_i64(Kn)
	if xK == 0 {
		goto av
	}
	base.MemoryCopy(m, gc, gc+(bM+nk)&-128, xK)
av:
	cs = F + bM
	aL = h - bM
	goto lV
lZ:
	bM = xJ
	goto l0
l1:
	base.MemoryCopy(m, gc+nk, F, bM)
	goto l2
au:
	nn = d + 104
	xP = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if gf != 0 {
		goto l3
	}
l4:
	no = gf + xP
	if uint32(no) < 128 {
		np = no
		goto aw
	}
	xQ = 128
	m.StepsLeft = b - 1
	Fn8452(m, nn, xQ, Z)
	a = m.M
	b = m.StepsLeft
	gg = no - xQ
	if gg == 0 {
		np = gg
		goto aw
	}
	base.MemoryCopy(m, nn, d+232, gg)
	np = gg
aw:
	*(*int64)(unsafe.Add(a, uint32(Z)+80)) = base.I64_extend_i32_u(np)
	goto lY
l5:
	xO = gd
	gf = aL - (aL-1)&-128
	goto au
lW:
	if cs&7 == 0 {
		xM = aL & -128
		m.StepsLeft = b - 1
		Fn8452(m, cs, xM, Z)
		a = m.M
		b = m.StepsLeft
		xN = cs + xM
		nm = aL & 127
		goto lX
	}
	xL = d + 104
	gd = cs
	nl = aL
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nl) < 129 {
		goto l5
	}
	ge = 128
	base.MemoryCopy(m, xL, gd, ge)
	m.StepsLeft = b - 1
	Fn8452(m, xL, ge, Z)
	a = m.M
	b = m.StepsLeft
	gd = gd + ge
	nl = nl - ge
	goto l6
l3:
	base.MemoryCopy(m, nn+xP, xO, gf)
	goto l4
f3:
	Kq = Kp + 1
	*(*int64)(unsafe.Add(a, uint32(bN)+72)) = Kq
	br = Kq
	goto f4
f5:
	gh = 240
	goto f6
f7:
	base.MemoryCopy(m, nq+xR, int32(23209344), xS)
	goto f8
ga:
	bs = *(*int64)(unsafe.Add(a, uint32(bN+ee)))
	KF = 56
	KG = 65280
	KH = 40
	KI = 16711680
	KJ = 24
	KK = 4278190080
	KL = 8
	*(*int64)(unsafe.Add(a, uint32(ct+ee))) = bs<<(uint(KF)%64) | bs&KG<<(uint(KH)%64) | (bs&KI<<(uint(KJ)%64) | bs&KK<<(uint(KL)%64)) | (int64(uint64(bs)>>(uint(KL)%64))&KK | int64(uint64(bs)>>(uint(KJ)%64))&KI | (int64(uint64(bs)>>(uint(KH)%64))&KG | int64(uint64(bs)>>(uint(KF)%64))))
	ee = ee + 8
	goto f9
gb:
	m.StepsLeft = b - 1
	OU = Fn9571(m, h)
	a = m.M
	b = m.StepsLeft
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	xU = mm
	H = OU
	goto gc
ge:
	base.MemoryCopy(m, gi, ct, int32(64))
	xV = -64
	ef = ef + xV
	gi = gi - xV
	goto gd
gf:
	base.MemoryCopy(m, gi, ct, ef)
	goto gg
gi:
	aa = d + 16
	tN = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	if base.B2i32(tN == 0) == 0 {
		goto l7
	}
	cu = K
	aM = q
l8:
	if 128 <= uint32(aM) {
		goto l9
	}
	x0 = cu
	nv = aM
ma:
	if nv != 0 {
		x1 = x0
		gm = nv
		goto ax
	}
mb:
	ns = ns + 1
	goto gh
l7:
	gj = d + 104
	nt = base.I32_wrap_i64(tN)
	xW = 256 - nt
	if uint32(xW) < uint32(q) {
		goto mc
	}
	bO = q
md:
	if bO != 0 {
		goto me
	}
mf:
	tO = tN + base.I64_extend_i32_u(bO)
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = tO
	if uint64(tO) < 129 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn8452(m, gj, base.I32_wrap_i64(tO)&-128, aa)
	a = m.M
	b = m.StepsLeft
	V4 = *(*int64)(unsafe.Add(a, uint32(aa)+80))
	KM = V4 & 127
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = KM
	xX = base.I32_wrap_i64(KM)
	if xX == 0 {
		goto ay
	}
	base.MemoryCopy(m, gj, gj+(bO+nt)&-128, xX)
ay:
	cu = K + bO
	aM = q - bO
	goto l8
mc:
	bO = xW
	goto md
me:
	base.MemoryCopy(m, gj+nt, K, bO)
	goto mf
ax:
	nw = d + 104
	x2 = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if gm != 0 {
		goto mg
	}
mh:
	nx = gm + x2
	if uint32(nx) < 128 {
		ny = nx
		goto az
	}
	x3 = 128
	m.StepsLeft = b - 1
	Fn8452(m, nw, x3, aa)
	a = m.M
	b = m.StepsLeft
	gn = nx - x3
	if gn == 0 {
		ny = gn
		goto az
	}
	base.MemoryCopy(m, nw, d+232, gn)
	ny = gn
az:
	*(*int64)(unsafe.Add(a, uint32(aa)+80)) = base.I64_extend_i32_u(ny)
	goto mb
mi:
	x1 = gk
	gm = aM - (aM-1)&-128
	goto ax
l9:
	if cu&7 == 0 {
		xZ = aM & -128
		m.StepsLeft = b - 1
		Fn8452(m, cu, xZ, aa)
		a = m.M
		b = m.StepsLeft
		x0 = cu + xZ
		nv = aM & 127
		goto ma
	}
	xY = d + 104
	gk = cu
	nu = aM
mj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nu) < 129 {
		goto mi
	}
	gl = 128
	base.MemoryCopy(m, xY, gk, gl)
	m.StepsLeft = b - 1
	Fn8452(m, xY, gl, aa)
	a = m.M
	b = m.StepsLeft
	gk = gk + gl
	nu = nu - gl
	goto mj
mg:
	base.MemoryCopy(m, nw+x2, x1, gm)
	goto mh
gj:
	KP = KO + 1
	*(*int64)(unsafe.Add(a, uint32(bP)+72)) = KP
	bt = KP
	goto gk
gl:
	gp = 240
	goto gm
gn:
	base.MemoryCopy(m, nz+x4, int32(23209344), x5)
	goto gp
gr:
	bu = *(*int64)(unsafe.Add(a, uint32(bP+eg)))
	K4 = 56
	K5 = 65280
	K6 = 40
	K7 = 16711680
	K8 = 24
	K9 = 4278190080
	La = 8
	*(*int64)(unsafe.Add(a, uint32(ct+eg))) = bu<<(uint(K4)%64) | bu&K5<<(uint(K6)%64) | (bu&K7<<(uint(K8)%64) | bu&K9<<(uint(La)%64)) | (int64(uint64(bu)>>(uint(La)%64))&K9 | int64(uint64(bu)>>(uint(K8)%64))&K7 | (int64(uint64(bu)>>(uint(K6)%64))&K5 | int64(uint64(bu)>>(uint(K4)%64))))
	eg = eg + 8
	goto gq
gs:
	base.MemoryCopy(m, cv, ct, q)
	goto gt
gv:
	OX = base.I32_div_u_s(aN, int32(7))
	x7 = 3
	OY = base.I32_div_u_s(aN, x7)
	tQ = 0
	*(*int64)(unsafe.Add(a, uint32(cn))) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = tQ
	*(*int64)(unsafe.Add(a, uint32(cn)+16)) = tQ
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(d)+392)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(d)+368)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = 7640891576956012808
	x8 = aN & 1
	if x8 != 0 {
		goto mk
	}
	gv = 64
	ac = d + 360
	tT = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	if base.B2i32(tT == 0) == 0 {
		goto ml
	}
	cx = f
	aP = gv
mm:
	if 128 <= uint32(aP) {
		goto mn
	}
	yl = cx
	nI = aP
mo:
	if nI != 0 {
		ym = yl
		gz = nI
		goto aA
	}
aB:
	if aN != OY*x7 {
		goto mp
	}
mq:
	if OX*7 != aN {
		goto mr
	}
ms:
	if x8 != 0 {
		goto mt
	}
	ag = d + 360
	t1 = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	if base.B2i32(t1 == 0) == 0 {
		goto mu
	}
	cB = H
	aT = h
mv:
	if 128 <= uint32(aT) {
		goto mw
	}
	yR = cB
	n6 = aT
mx:
	if n6 != 0 {
		yS = yR
		gU = n6
		goto aC
	}
aD:
	bW = d + 360
	Lh = *(*int64)(unsafe.Add(a, uint32(bW)+64))
	t3 = *(*int64)(unsafe.Add(a, uint32(bW)+80))
	T = Lh + t3
	*(*int64)(unsafe.Add(a, uint32(bW)+64)) = T
	Li = *(*int64)(unsafe.Add(a, uint32(bW)+72))
	if uint64(T) < uint64(Lh) {
		goto my
	}
	bv = Li
mz:
	oa = d + 448
	if 111 < uint64(t3) {
		goto mA
	}
	gW = 112
mB:
	yV = base.I32_wrap_i64(t3)
	yW = gW - yV
	if yW != 0 {
		goto mC
	}
mD:
	yX = oa + gW
	Lk = 37
	Ll = 65280
	Lm = 21
	Ln = 16711680
	Lo = 5
	Lp = 4278190080
	Lq = 11
	Lr = 1095216660480
	Ls = 27
	Lt = 280375465082880
	Lu = 43
	Lv = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(yX+8))) = int64(uint64(T)>>53)&255 | (int64(uint64(T)>>(uint(Lk)%64))&Ll | (int64(uint64(T)>>(uint(Lm)%64))&Ln | (int64(uint64(T)>>(uint(Lo)%64))&Lp | (T<<(uint(Lq)%64)&Lr | (T<<(uint(Ls)%64)&Lt | (T<<(uint(Lu)%64)&Lv | T<<59))))))
	Lw = bv << 3
	Lx = 56
	*(*int64)(unsafe.Add(a, uint32(yX))) = int64(uint64(bv)>>(uint(Lk)%64))&Ll | (int64(uint64(bv)>>(uint(Lm)%64))&Ln | (int64(uint64(bv)>>(uint(Lo)%64))&Lp | (bv<<(uint(Lq)%64)&Lr | (bv<<(uint(Ls)%64)&Lt | (bv<<(uint(Lu)%64)&Lv | (Lw|int64(uint64(T)>>61))<<(uint(Lx)%64)))))) | int64(uint64(Lw)>>(uint(Lx)%64))
	m.StepsLeft = b - 1
	Fn8452(m, oa, gW+16, bW)
	a = m.M
	b = m.StepsLeft
	eh = 0
mE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eh != 64 {
		goto mF
	}
	aN = aN + 1
	goto gu
mk:
	ab = d + 360
	tR = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	if base.B2i32(tR == 0) == 0 {
		goto mG
	}
	cw = H
	aO = h
mH:
	if 128 <= uint32(aO) {
		goto mI
	}
	yd = cw
	nC = aO
mJ:
	if nC != 0 {
		ye = yd
		gt = nC
		goto aE
	}
mK:
	goto aB
mG:
	gq = d + 448
	nA = base.I32_wrap_i64(tR)
	x9 = 256 - nA
	if uint32(x9) < uint32(h) {
		goto mL
	}
	bQ = h
mM:
	if bQ != 0 {
		goto mN
	}
mO:
	tS = tR + base.I64_extend_i32_u(bQ)
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = tS
	if uint64(tS) < 129 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn8452(m, gq, base.I32_wrap_i64(tS)&-128, ab)
	a = m.M
	b = m.StepsLeft
	V5 = *(*int64)(unsafe.Add(a, uint32(ab)+80))
	Lb = V5 & 127
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = Lb
	ya = base.I32_wrap_i64(Lb)
	if ya == 0 {
		goto aF
	}
	base.MemoryCopy(m, gq, gq+(bQ+nA)&-128, ya)
aF:
	cw = H + bQ
	aO = h - bQ
	goto mH
mL:
	bQ = x9
	goto mM
mN:
	base.MemoryCopy(m, gq+nA, H, bQ)
	goto mO
aE:
	nD = d + 448
	yf = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	if gt != 0 {
		goto mP
	}
mQ:
	nE = gt + yf
	if uint32(nE) < 128 {
		nF = nE
		goto aG
	}
	yg = 128
	m.StepsLeft = b - 1
	Fn8452(m, nD, yg, ab)
	a = m.M
	b = m.StepsLeft
	gu = nE - yg
	if gu == 0 {
		nF = gu
		goto aG
	}
	base.MemoryCopy(m, nD, d+576, gu)
	nF = gu
aG:
	*(*int64)(unsafe.Add(a, uint32(ab)+80)) = base.I64_extend_i32_u(nF)
	goto mK
mR:
	ye = gr
	gt = aO - (aO-1)&-128
	goto aE
mI:
	if cw&7 == 0 {
		yc = aO & -128
		m.StepsLeft = b - 1
		Fn8452(m, cw, yc, ab)
		a = m.M
		b = m.StepsLeft
		yd = cw + yc
		nC = aO & 127
		goto mJ
	}
	yb = d + 448
	gr = cw
	nB = aO
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nB) < 129 {
		goto mR
	}
	gs = 128
	base.MemoryCopy(m, yb, gr, gs)
	m.StepsLeft = b - 1
	Fn8452(m, yb, gs, ab)
	a = m.M
	b = m.StepsLeft
	gr = gr + gs
	nB = nB - gs
	goto mS
mP:
	base.MemoryCopy(m, nD+yf, ye, gt)
	goto mQ
ml:
	gw = d + 448
	nG = base.I32_wrap_i64(tT)
	yh = 256 - nG
	if uint32(yh) < uint32(gv) {
		goto mT
	}
	bR = gv
mU:
	if bR != 0 {
		goto mV
	}
mW:
	tU = tT + base.I64_extend_i32_u(bR)
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = tU
	if uint64(tU) < 129 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn8452(m, gw, base.I32_wrap_i64(tU)&-128, ac)
	a = m.M
	b = m.StepsLeft
	V6 = *(*int64)(unsafe.Add(a, uint32(ac)+80))
	Lc = V6 & 127
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = Lc
	yi = base.I32_wrap_i64(Lc)
	if yi == 0 {
		goto aH
	}
	base.MemoryCopy(m, gw, gw+(bR+nG)&-128, yi)
aH:
	cx = f + bR
	aP = gv - bR
	goto mm
mT:
	bR = yh
	goto mU
mV:
	base.MemoryCopy(m, gw+nG, f, bR)
	goto mW
aA:
	nJ = d + 448
	yn = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if gz != 0 {
		goto mX
	}
mY:
	nK = gz + yn
	if uint32(nK) < 128 {
		nL = nK
		goto aI
	}
	yo = 128
	m.StepsLeft = b - 1
	Fn8452(m, nJ, yo, ac)
	a = m.M
	b = m.StepsLeft
	gA = nK - yo
	if gA == 0 {
		nL = gA
		goto aI
	}
	base.MemoryCopy(m, nJ, d+576, gA)
	nL = gA
aI:
	*(*int64)(unsafe.Add(a, uint32(ac)+80)) = base.I64_extend_i32_u(nL)
	goto aB
mZ:
	ym = gx
	gz = aP - (aP-1)&-128
	goto aA
mn:
	if cx&7 == 0 {
		yk = aP & -128
		m.StepsLeft = b - 1
		Fn8452(m, cx, yk, ac)
		a = m.M
		b = m.StepsLeft
		yl = cx + yk
		nI = aP & 127
		goto mo
	}
	yj = d + 448
	gx = cx
	nH = aP
m0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nH) < 129 {
		goto mZ
	}
	gy = 128
	base.MemoryCopy(m, yj, gx, gy)
	m.StepsLeft = b - 1
	Fn8452(m, yj, gy, ac)
	a = m.M
	b = m.StepsLeft
	gx = gx + gy
	nH = nH - gy
	goto m0
mX:
	base.MemoryCopy(m, nJ+yn, ym, gz)
	goto mY
mp:
	ad = d + 360
	tV = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	if base.B2i32(tV == 0) == 0 {
		goto m1
	}
	cy = cv
	aQ = q
m2:
	if 128 <= uint32(aQ) {
		goto m3
	}
	yt = cy
	nO = aQ
m4:
	if nO != 0 {
		yu = yt
		gE = nO
		goto aJ
	}
m5:
	goto mq
m1:
	gB = d + 448
	nM = base.I32_wrap_i64(tV)
	yp = 256 - nM
	if uint32(yp) < uint32(q) {
		goto m6
	}
	bS = q
m7:
	if bS != 0 {
		goto m8
	}
m9:
	tW = tV + base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = tW
	if uint64(tW) < 129 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn8452(m, gB, base.I32_wrap_i64(tW)&-128, ad)
	a = m.M
	b = m.StepsLeft
	V7 = *(*int64)(unsafe.Add(a, uint32(ad)+80))
	Ld = V7 & 127
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = Ld
	yq = base.I32_wrap_i64(Ld)
	if yq == 0 {
		goto aK
	}
	base.MemoryCopy(m, gB, gB+(bS+nM)&-128, yq)
aK:
	cy = cv + bS
	aQ = q - bS
	goto m2
m6:
	bS = yp
	goto m7
m8:
	base.MemoryCopy(m, gB+nM, cv, bS)
	goto m9
aJ:
	nP = d + 448
	yv = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if gE != 0 {
		goto na
	}
nb:
	nQ = gE + yv
	if uint32(nQ) < 128 {
		nR = nQ
		goto aL
	}
	yw = 128
	m.StepsLeft = b - 1
	Fn8452(m, nP, yw, ad)
	a = m.M
	b = m.StepsLeft
	gF = nQ - yw
	if gF == 0 {
		nR = gF
		goto aL
	}
	base.MemoryCopy(m, nP, d+576, gF)
	nR = gF
aL:
	*(*int64)(unsafe.Add(a, uint32(ad)+80)) = base.I64_extend_i32_u(nR)
	goto m5
nc:
	yu = gC
	gE = aQ - (aQ-1)&-128
	goto aJ
m3:
	if cy&7 == 0 {
		ys = aQ & -128
		m.StepsLeft = b - 1
		Fn8452(m, cy, ys, ad)
		a = m.M
		b = m.StepsLeft
		yt = cy + ys
		nO = aQ & 127
		goto m4
	}
	yr = d + 448
	gC = cy
	nN = aQ
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nN) < 129 {
		goto nc
	}
	gD = 128
	base.MemoryCopy(m, yr, gC, gD)
	m.StepsLeft = b - 1
	Fn8452(m, yr, gD, ad)
	a = m.M
	b = m.StepsLeft
	gC = gC + gD
	nN = nN - gD
	goto nd
na:
	base.MemoryCopy(m, nP+yv, yu, gE)
	goto nb
mr:
	ae = d + 360
	tX = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	if base.B2i32(tX == 0) == 0 {
		goto ne
	}
	cz = H
	aR = h
nf:
	if 128 <= uint32(aR) {
		goto ng
	}
	yB = cz
	nU = aR
nh:
	if nU != 0 {
		yC = yB
		gJ = nU
		goto aM
	}
ni:
	goto ms
ne:
	gG = d + 448
	nS = base.I32_wrap_i64(tX)
	yx = 256 - nS
	if uint32(yx) < uint32(h) {
		goto nj
	}
	bT = h
nk:
	if bT != 0 {
		goto nl
	}
nm:
	tY = tX + base.I64_extend_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = tY
	if uint64(tY) < 129 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn8452(m, gG, base.I32_wrap_i64(tY)&-128, ae)
	a = m.M
	b = m.StepsLeft
	V8 = *(*int64)(unsafe.Add(a, uint32(ae)+80))
	Le = V8 & 127
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = Le
	yy = base.I32_wrap_i64(Le)
	if yy == 0 {
		goto aN
	}
	base.MemoryCopy(m, gG, gG+(bT+nS)&-128, yy)
aN:
	cz = H + bT
	aR = h - bT
	goto nf
nj:
	bT = yx
	goto nk
nl:
	base.MemoryCopy(m, gG+nS, H, bT)
	goto nm
aM:
	nV = d + 448
	yD = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	if gJ != 0 {
		goto nn
	}
no:
	nW = gJ + yD
	if uint32(nW) < 128 {
		nX = nW
		goto aO
	}
	yE = 128
	m.StepsLeft = b - 1
	Fn8452(m, nV, yE, ae)
	a = m.M
	b = m.StepsLeft
	gK = nW - yE
	if gK == 0 {
		nX = gK
		goto aO
	}
	base.MemoryCopy(m, nV, d+576, gK)
	nX = gK
aO:
	*(*int64)(unsafe.Add(a, uint32(ae)+80)) = base.I64_extend_i32_u(nX)
	goto ni
np:
	yC = gH
	gJ = aR - (aR-1)&-128
	goto aM
ng:
	if cz&7 == 0 {
		yA = aR & -128
		m.StepsLeft = b - 1
		Fn8452(m, cz, yA, ae)
		a = m.M
		b = m.StepsLeft
		yB = cz + yA
		nU = aR & 127
		goto nh
	}
	yz = d + 448
	gH = cz
	nT = aR
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nT) < 129 {
		goto np
	}
	gI = 128
	base.MemoryCopy(m, yz, gH, gI)
	m.StepsLeft = b - 1
	Fn8452(m, yz, gI, ae)
	a = m.M
	b = m.StepsLeft
	gH = gH + gI
	nT = nT - gI
	goto nq
nn:
	base.MemoryCopy(m, nV+yD, yC, gJ)
	goto no
mt:
	gL = 64
	af = d + 360
	tZ = *(*int64)(unsafe.Add(a, uint32(af)+80))
	if base.B2i32(tZ == 0) == 0 {
		goto nr
	}
	cA = f
	aS = gL
ns:
	if 128 <= uint32(aS) {
		goto nt
	}
	yJ = cA
	n0 = aS
nu:
	if n0 != 0 {
		yK = yJ
		gP = n0
		goto aP
	}
nv:
	goto aD
nr:
	gM = d + 448
	nY = base.I32_wrap_i64(tZ)
	yF = 256 - nY
	if uint32(yF) < uint32(gL) {
		goto nw
	}
	bU = gL
nx:
	if bU != 0 {
		goto ny
	}
nz:
	t0 = tZ + base.I64_extend_i32_u(bU)
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = t0
	if uint64(t0) < 129 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn8452(m, gM, base.I32_wrap_i64(t0)&-128, af)
	a = m.M
	b = m.StepsLeft
	V9 = *(*int64)(unsafe.Add(a, uint32(af)+80))
	Lf = V9 & 127
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = Lf
	yG = base.I32_wrap_i64(Lf)
	if yG == 0 {
		goto aQ
	}
	base.MemoryCopy(m, gM, gM+(bU+nY)&-128, yG)
aQ:
	cA = f + bU
	aS = gL - bU
	goto ns
nw:
	bU = yF
	goto nx
ny:
	base.MemoryCopy(m, gM+nY, f, bU)
	goto nz
aP:
	n1 = d + 448
	yL = *(*int32)(unsafe.Add(a, uint32(af)+80))
	if gP != 0 {
		goto nA
	}
nB:
	n2 = gP + yL
	if uint32(n2) < 128 {
		n3 = n2
		goto aR
	}
	yM = 128
	m.StepsLeft = b - 1
	Fn8452(m, n1, yM, af)
	a = m.M
	b = m.StepsLeft
	gQ = n2 - yM
	if gQ == 0 {
		n3 = gQ
		goto aR
	}
	base.MemoryCopy(m, n1, d+576, gQ)
	n3 = gQ
aR:
	*(*int64)(unsafe.Add(a, uint32(af)+80)) = base.I64_extend_i32_u(n3)
	goto nv
nC:
	yK = gN
	gP = aS - (aS-1)&-128
	goto aP
nt:
	if cA&7 == 0 {
		yI = aS & -128
		m.StepsLeft = b - 1
		Fn8452(m, cA, yI, af)
		a = m.M
		b = m.StepsLeft
		yJ = cA + yI
		n0 = aS & 127
		goto nu
	}
	yH = d + 448
	gN = cA
	nZ = aS
nD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nZ) < 129 {
		goto nC
	}
	gO = 128
	base.MemoryCopy(m, yH, gN, gO)
	m.StepsLeft = b - 1
	Fn8452(m, yH, gO, af)
	a = m.M
	b = m.StepsLeft
	gN = gN + gO
	nZ = nZ - gO
	goto nD
nA:
	base.MemoryCopy(m, n1+yL, yK, gP)
	goto nB
mu:
	gR = d + 448
	n4 = base.I32_wrap_i64(t1)
	yN = 256 - n4
	if uint32(yN) < uint32(h) {
		goto nE
	}
	bV = h
nF:
	if bV != 0 {
		goto nG
	}
nH:
	t2 = t1 + base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = t2
	if uint64(t2) < 129 {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn8452(m, gR, base.I32_wrap_i64(t2)&-128, ag)
	a = m.M
	b = m.StepsLeft
	Wa = *(*int64)(unsafe.Add(a, uint32(ag)+80))
	Lg = Wa & 127
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = Lg
	yO = base.I32_wrap_i64(Lg)
	if yO == 0 {
		goto aS
	}
	base.MemoryCopy(m, gR, gR+(bV+n4)&-128, yO)
aS:
	cB = H + bV
	aT = h - bV
	goto mv
nE:
	bV = yN
	goto nF
nG:
	base.MemoryCopy(m, gR+n4, H, bV)
	goto nH
aC:
	n7 = d + 448
	yT = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	if gU != 0 {
		goto nI
	}
nJ:
	n8 = gU + yT
	if uint32(n8) < 128 {
		n9 = n8
		goto aT
	}
	yU = 128
	m.StepsLeft = b - 1
	Fn8452(m, n7, yU, ag)
	a = m.M
	b = m.StepsLeft
	gV = n8 - yU
	if gV == 0 {
		n9 = gV
		goto aT
	}
	base.MemoryCopy(m, n7, d+576, gV)
	n9 = gV
aT:
	*(*int64)(unsafe.Add(a, uint32(ag)+80)) = base.I64_extend_i32_u(n9)
	goto aD
nK:
	yS = gS
	gU = aT - (aT-1)&-128
	goto aC
mw:
	if cB&7 == 0 {
		yQ = aT & -128
		m.StepsLeft = b - 1
		Fn8452(m, cB, yQ, ag)
		a = m.M
		b = m.StepsLeft
		yR = cB + yQ
		n6 = aT & 127
		goto mx
	}
	yP = d + 448
	gS = cB
	n5 = aT
nL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n5) < 129 {
		goto nK
	}
	gT = 128
	base.MemoryCopy(m, yP, gS, gT)
	m.StepsLeft = b - 1
	Fn8452(m, yP, gT, ag)
	a = m.M
	b = m.StepsLeft
	gS = gS + gT
	n5 = n5 - gT
	goto nL
nI:
	base.MemoryCopy(m, n7+yT, yS, gU)
	goto nJ
my:
	Lj = Li + 1
	*(*int64)(unsafe.Add(a, uint32(bW)+72)) = Lj
	bv = Lj
	goto mz
mA:
	gW = 240
	goto mB
mC:
	base.MemoryCopy(m, oa+yV, int32(23209344), yW)
	goto mD
mF:
	bw = *(*int64)(unsafe.Add(a, uint32(bW+eh)))
	Ly = 56
	Lz = 65280
	LA = 40
	LB = 16711680
	LC = 24
	LD = 4278190080
	LE = 8
	*(*int64)(unsafe.Add(a, uint32(f+eh))) = bw<<(uint(Ly)%64) | bw&Lz<<(uint(LA)%64) | (bw&LB<<(uint(LC)%64) | bw&LD<<(uint(LE)%64)) | (int64(uint64(bw)>>(uint(LE)%64))&LD | int64(uint64(bw)>>(uint(LC)%64))&LB | (int64(uint64(bw)>>(uint(LA)%64))&Lz | int64(uint64(bw)>>(uint(Ly)%64))))
	eh = eh + 8
	goto mE
gw:
	y0 = yZ
	goto gx
gy:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l9
	*(*int32)(unsafe.Add(a, uint32(d))) = 23208628
	y1 = 120
	m.StepsLeft = b - 1
	y2 = Fn9301(m, oc, y1, 9040139, d)
	a = m.M
	b = m.StepsLeft
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	gX = y1 - y2
	y3 = oc + y2
	goto gz
gA:
	od = gX
	goto gB
gC:
	ei = od
	goto gD
gE:
	y6 = y5
	goto gF
gG:
	O2 = 36
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(O2)
	y7 = 1
	y8 = oe + y7
	y9 = of - y7
	goto gH
gJ:
	oj = 1
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(oh&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(O6)
	gY = gY + oj
	og = og - oj
	gZ = gZ - oj
	oh = int32(uint32(oh) >> 6)
	goto gI
gL:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(ok&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(Pa)
	zc = 1
	g0 = g0 + zc
	g1 = g1 - zc
	ok = int32(uint32(ok) >> 6)
	goto gK
gN:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(ol&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Pe)
	zf = 1
	g2 = g2 + zf
	g3 = g3 - zf
	ol = int32(uint32(ol) >> 6)
	goto gM
gP:
	op = 1
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(on&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(Pi)
	g4 = g4 + op
	om = om - op
	g5 = g5 - op
	on = int32(uint32(on) >> 6)
	goto gO
gR:
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(oq&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(Pm)
	zi = 1
	g6 = g6 + zi
	g7 = g7 - zi
	oq = int32(uint32(oq) >> 6)
	goto gQ
gT:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(or&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(Pq)
	zl = 1
	g8 = g8 + zl
	g9 = g9 - zl
	or = int32(uint32(or) >> 6)
	goto gS
gV:
	ov = 1
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ot&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(ha))) = uint8(Pu)
	ha = ha + ov
	os = os - ov
	hb = hb - ov
	ot = int32(uint32(ot) >> 6)
	goto gU
gX:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(ow&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(Py)
	zo = 1
	hc = hc + zo
	hd = hd - zo
	ow = int32(uint32(ow) >> 6)
	goto gW
gZ:
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(ox&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(he))) = uint8(PC)
	zr = 1
	he = he + zr
	hf = hf - zr
	ox = int32(uint32(ox) >> 6)
	goto gY
g1:
	oB = 1
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(oz&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(PG)
	hg = hg + oB
	oy = oy - oB
	hh = hh - oB
	oz = int32(uint32(oz) >> 6)
	goto g0
g3:
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(oC&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(PK)
	zu = 1
	hi = hi + zu
	hj = hj - zu
	oC = int32(uint32(oC) >> 6)
	goto g2
g5:
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(oD&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(PO)
	zx = 1
	hk = hk + zx
	hl = hl - zx
	oD = int32(uint32(oD) >> 6)
	goto g4
g7:
	oH = 1
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(oF&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(PS)
	hm = hm + oH
	oE = oE - oH
	hn = hn - oH
	oF = int32(uint32(oF) >> 6)
	goto g6
g9:
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(oI&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(PW)
	zA = 1
	ho = ho + zA
	hp = hp - zA
	oI = int32(uint32(oI) >> 6)
	goto g8
hb:
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(oJ&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(P0)
	zD = 1
	hq = hq + zD
	hr = hr - zD
	oJ = int32(uint32(oJ) >> 6)
	goto ha
hd:
	oN = 1
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(oL&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(P4)
	hs = hs + oN
	oK = oK - oN
	ht = ht - oN
	oL = int32(uint32(oL) >> 6)
	goto hc
hf:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(P8)
	zG = 1
	hu = hu + zG
	hv = hv - zG
	oO = int32(uint32(oO) >> 6)
	goto he
hh:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(oP&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(Qc)
	zJ = 1
	hw = hw + zJ
	hx = hx - zJ
	oP = int32(uint32(oP) >> 6)
	goto hg
hj:
	oT = 1
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(oR&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Qg)
	hy = hy + oT
	oQ = oQ - oT
	hz = hz - oT
	oR = int32(uint32(oR) >> 6)
	goto hi
hl:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(oU&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Qk)
	zM = 1
	hA = hA + zM
	hB = hB - zM
	oU = int32(uint32(oU) >> 6)
	goto hk
hn:
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(oV&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Qo)
	zP = 1
	hC = hC + zP
	hD = hD - zP
	oV = int32(uint32(oV) >> 6)
	goto hm
hp:
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(oW&63)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qq)
	zS = 1
	hE = hE + zS
	hF = hF - zS
	oW = int32(uint32(oW) >> 6)
	goto ho
hq:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	oX = zT
	goto hr
hs:
	LH = LG + 1
	*(*int64)(unsafe.Add(a, uint32(aU)+72)) = LH
	bx = LH
	goto ht
hu:
	hG = 240
	goto hv
hw:
	base.MemoryCopy(m, oY+zU, int32(23209344), zV)
	goto hx
hz:
	by = *(*int64)(unsafe.Add(a, uint32(aU+ej)))
	LW = 56
	LX = 65280
	LY = 40
	LZ = 16711680
	L0 = 24
	L3 = 4278190080
	L4 = 8
	*(*int64)(unsafe.Add(a, uint32(f+ej))) = by<<(uint(LW)%64) | by&LX<<(uint(LY)%64) | (by&LZ<<(uint(L0)%64) | by&L3<<(uint(L4)%64)) | (int64(uint64(by)>>(uint(L4)%64))&L3 | int64(uint64(by)>>(uint(L0)%64))&LZ | (int64(uint64(by)>>(uint(LY)%64))&LX | int64(uint64(by)>>(uint(LW)%64))))
	ej = ej + 8
	goto hy
hA:
	base.MemoryFill(m, H, int32(0), h)
	goto hB
hC:
	base.MemoryFill(m, cv, int32(0), q)
	goto hD
hE:
	if h != 0 {
		goto nM
	}
nN:
	goto hF
nM:
	base.MemoryFill(m, mk, int32(0), h)
	goto nN
hG:
	if q != 0 {
		goto nO
	}
nP:
	goto hH
nO:
	base.MemoryFill(m, mn, int32(0), q)
	goto nP
hI:
	m.StepsLeft = b - 1
	Fn9523(m, ml)
	a = m.M
	b = m.StepsLeft
	Qs = m.ExcPending
	if Qs != 0 {
		goto a
	}
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn9523(m, mo)
	a = m.M
	b = m.StepsLeft
	Qt = m.ExcPending
	if Qt != 0 {
		goto a
	}
	goto hL
hM:
	base.MemoryFill(m, aA, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn9523(m, aA)
	a = m.M
	b = m.StepsLeft
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	A = p
	goto b
hN:
	base.MemoryCopy(m, zZ, aA, ek)
	goto hO
nQ:
	rP = 0
	goto K
ci:
	o0 = 36 - z1
	goto D
cj:
	o0 = 53 - z2
	goto D
ck:
	z3 = 0
	goto cl
cm:
	Ac = z4
	Ad = 0
	goto cp
cq:
	au = em
	o5 = z0
	Aj = 0
	goto ct
cr:
	if uint32(Ae-1000000000) < 3294968296 {
		goto nQ
	}
	Ah = Af + 1
	Ai = Ae
	goto cs
nR:
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = kD
	*(*int64)(unsafe.Add(a, uint32(aW))) = kD
	o7 = 9040245
	o8 = o6
nS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ak = aW + int32(uint32(o8)>>3)&28
	QJ = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Al = 1
	*(*int32)(unsafe.Add(a, uint32(Ak))) = int32(int64(QJ) | int64(Al<<(uint(o8)%32)))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(o7))))
	if Am != 0 {
		o7 = o7 + Al
		o8 = Am
		goto nS
	}
	An = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if An == 0 {
		hI = au
		goto g
	}
	o9 = au
	pa = An
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QK = *(*int32)(unsafe.Add(a, uint32(aW+int32(uint32(pa)>>3)&28)))
	if int32(uint32(QK)>>(uint(pa)%32))&1 != 0 {
		hI = o9
		goto g
	}
	pb = o9 + 1
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(pb))))
	if Ao != 0 {
		o9 = pb
		pa = Ao
		goto nT
	}
	hI = pb
	goto g
cu:
	QH = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if QH != 0 {
		goto nR
	}
	goto cv
cw:
	Aq = i + 4
	Ar = base.B2i32(uint32(Aq) < 32769)
	if Ar == 0 {
		goto nU
	}
	pc = e - (i+19)&-16
	m.G0 = pc
	As = pc
	pd = pc
nV:
	pe = pd&-4 + 4
	if i != 0 {
		goto nW
	}
nX:
	G = pe
	pf = As
	pg = pe
	ph = pd
	At = Ar
	goto cx
nU:
	m.StepsLeft = b - 1
	QL = Fn9571(m, Aq)
	a = m.M
	b = m.StepsLeft
	QM = m.ExcPending
	if QM != 0 {
		goto a
	}
	As = e
	pd = QL
	goto nV
nW:
	base.MemoryCopy(m, pe, l0, i)
	goto nX
cy:
	r = Ap
	goto cz
cA:
	hJ = pf - (r+20)&-16
	hK = hJ + 4
	m.G0 = hJ
	if r != 0 {
		goto nY
	}
nZ:
	QN = 0
	*(*uint8)(unsafe.Add(a, uint32(hK+r))) = uint8(QN)
	L = hK
	pi = hJ
	pj = hK
	pk = hJ
	goto cB
nY:
	base.MemoryCopy(m, hK, au, r)
	goto nZ
cC:
	hM = e + 224
	Av = 128 - hL
	if uint32(Av) < uint32(i) {
		goto n0
	}
	cC = i
n1:
	if cC != 0 {
		goto n2
	}
n3:
	pl = cC + hL
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pl
	if uint32(pl) < 65 {
		goto aU
	}
	Aw = pl & -64
	m.StepsLeft = b - 1
	Fn8449(m, hM, Aw, y)
	a = m.M
	b = m.StepsLeft
	QO = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pm = QO & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pm
	if pm == 0 {
		goto aU
	}
	base.MemoryCopy(m, hM, hM+Aw, pm)
aU:
	cD = G + cC
	aX = i - cC
	goto cD
n0:
	cC = Av
	goto n1
n2:
	base.MemoryCopy(m, hM+hL, G, cC)
	goto n3
E:
	pp = e + 224
	AD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hO != 0 {
		goto n4
	}
n5:
	pq = hO + AD
	if uint32(pq) < 64 {
		pr = pq
		goto aV
	}
	m.StepsLeft = b - 1
	Fn8449(m, pp, 64, y)
	a = m.M
	b = m.StepsLeft
	hP = pq + -64
	if hP == 0 {
		pr = hP
		goto aV
	}
	base.MemoryCopy(m, pp, e+288, hP)
	pr = hP
aV:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pr
	goto cG
n6:
	AC = hN
	hO = aX - (aX-1)&-64
	goto E
cE:
	if cD&3 == 0 {
		AA = aX & -64
		m.StepsLeft = b - 1
		Fn8449(m, cD, AA, y)
		a = m.M
		b = m.StepsLeft
		AB = cD + AA
		po = aX & 63
		goto cF
	}
	Ax = e + 224
	hN = cD
	pn = aX
n7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pn) < 65 {
		goto n6
	}
	Ay = 64
	base.MemoryCopy(m, Ax, hN, Ay)
	m.StepsLeft = b - 1
	Fn8449(m, Ax, Ay, y)
	a = m.M
	b = m.StepsLeft
	Az = -64
	hN = hN - Az
	pn = pn + Az
	goto n7
n4:
	base.MemoryCopy(m, pp+AD, AC, hO)
	goto n5
cH:
	hR = e + 224
	AE = 128 - hQ
	if uint32(AE) < uint32(r) {
		goto n8
	}
	cE = r
n9:
	if cE != 0 {
		goto oa
	}
ob:
	ps = cE + hQ
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ps
	if uint32(ps) < 65 {
		goto aW
	}
	AF = ps & -64
	m.StepsLeft = b - 1
	Fn8449(m, hR, AF, y)
	a = m.M
	b = m.StepsLeft
	QP = *(*int32)(unsafe.Add(a, uint32(y)+40))
	pt = QP & 63
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = pt
	if pt == 0 {
		goto aW
	}
	base.MemoryCopy(m, hR, hR+AF, pt)
aW:
	cF = L + cE
	aY = r - cE
	goto cI
n8:
	cE = AE
	goto n9
oa:
	base.MemoryCopy(m, hR+hQ, L, cE)
	goto ob
F:
	pw = e + 224
	AM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if hT != 0 {
		goto oc
	}
od:
	px = hT + AM
	if uint32(px) < 64 {
		py = px
		goto aX
	}
	m.StepsLeft = b - 1
	Fn8449(m, pw, 64, y)
	a = m.M
	b = m.StepsLeft
	hU = px + -64
	if hU == 0 {
		py = hU
		goto aX
	}
	base.MemoryCopy(m, pw, e+288, hU)
	py = hU
aX:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = py
	goto cL
oe:
	AL = hS
	hT = aY - (aY-1)&-64
	goto F
cJ:
	if cF&3 == 0 {
		AJ = aY & -64
		m.StepsLeft = b - 1
		Fn8449(m, cF, AJ, y)
		a = m.M
		b = m.StepsLeft
		AK = cF + AJ
		pv = aY & 63
		goto cK
	}
	AG = e + 224
	hS = cF
	pu = aY
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pu) < 65 {
		goto oe
	}
	AH = 64
	base.MemoryCopy(m, AG, hS, AH)
	m.StepsLeft = b - 1
	Fn8449(m, AG, AH, y)
	a = m.M
	b = m.StepsLeft
	AI = -64
	hS = hS - AI
	pu = pu + AI
	goto of
oc:
	base.MemoryCopy(m, pw+AM, AL, hT)
	goto od
cM:
	hW = e + 52
	AN = 128 - hV
	if uint32(AN) < uint32(i) {
		goto og
	}
	cG = i
oh:
	if cG != 0 {
		goto oi
	}
oj:
	pz = cG + hV
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pz
	if uint32(pz) < 65 {
		goto aY
	}
	AO = pz & -64
	m.StepsLeft = b - 1
	Fn8449(m, hW, AO, l)
	a = m.M
	b = m.StepsLeft
	QQ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pA = QQ & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pA
	if pA == 0 {
		goto aY
	}
	base.MemoryCopy(m, hW, hW+AO, pA)
aY:
	cH = G + cG
	aZ = i - cG
	goto cN
og:
	cG = AN
	goto oh
oi:
	base.MemoryCopy(m, hW+hV, G, cG)
	goto oj
G:
	pD = e + 52
	AV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hY != 0 {
		goto ok
	}
ol:
	pE = hY + AV
	if uint32(pE) < 64 {
		pF = pE
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8449(m, pD, 64, l)
	a = m.M
	b = m.StepsLeft
	hZ = pE + -64
	if hZ == 0 {
		pF = hZ
		goto aZ
	}
	base.MemoryCopy(m, pD, e+116, hZ)
	pF = hZ
aZ:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pF
	goto cQ
om:
	AU = hX
	hY = aZ - (aZ-1)&-64
	goto G
cO:
	if cH&3 == 0 {
		AS = aZ & -64
		m.StepsLeft = b - 1
		Fn8449(m, cH, AS, l)
		a = m.M
		b = m.StepsLeft
		AT = cH + AS
		pC = aZ & 63
		goto cP
	}
	AP = e + 52
	hX = cH
	pB = aZ
on:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pB) < 65 {
		goto om
	}
	AQ = 64
	base.MemoryCopy(m, AP, hX, AQ)
	m.StepsLeft = b - 1
	Fn8449(m, AP, AQ, l)
	a = m.M
	b = m.StepsLeft
	AR = -64
	hX = hX - AR
	pB = pB + AR
	goto on
ok:
	base.MemoryCopy(m, pD+AV, AU, hY)
	goto ol
cR:
	h1 = e + 52
	AW = 128 - h0
	if uint32(AW) < uint32(r) {
		goto oo
	}
	cI = r
op:
	if cI != 0 {
		goto oq
	}
or:
	pG = cI + h0
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pG
	if uint32(pG) < 65 {
		goto a0
	}
	AX = pG & -64
	m.StepsLeft = b - 1
	Fn8449(m, h1, AX, l)
	a = m.M
	b = m.StepsLeft
	QR = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pH = QR & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pH
	if pH == 0 {
		goto a0
	}
	base.MemoryCopy(m, h1, h1+AX, pH)
a0:
	cJ = L + cI
	a0 = r - cI
	goto cS
oo:
	cI = AW
	goto op
oq:
	base.MemoryCopy(m, h1+h0, L, cI)
	goto or
H:
	pK = e + 52
	A4 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h3 != 0 {
		goto os
	}
ot:
	pL = h3 + A4
	if uint32(pL) < 64 {
		pM = pL
		goto a1
	}
	m.StepsLeft = b - 1
	Fn8449(m, pK, 64, l)
	a = m.M
	b = m.StepsLeft
	h4 = pL + -64
	if h4 == 0 {
		pM = h4
		goto a1
	}
	base.MemoryCopy(m, pK, e+116, h4)
	pM = h4
a1:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pM
	goto cV
ou:
	A3 = h2
	h3 = a0 - (a0-1)&-64
	goto H
cT:
	if cJ&3 == 0 {
		A1 = a0 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cJ, A1, l)
		a = m.M
		b = m.StepsLeft
		A2 = cJ + A1
		pJ = a0 & 63
		goto cU
	}
	AY = e + 52
	h2 = cJ
	pI = a0
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pI) < 65 {
		goto ou
	}
	AZ = 64
	base.MemoryCopy(m, AY, h2, AZ)
	m.StepsLeft = b - 1
	Fn8449(m, AY, AZ, l)
	a = m.M
	b = m.StepsLeft
	A0 = -64
	h2 = h2 - A0
	pI = pI + A0
	goto ov
os:
	base.MemoryCopy(m, pK+A4, A3, h3)
	goto ot
cW:
	h6 = e + 52
	A5 = 128 - h5
	if uint32(A5) < uint32(i) {
		goto ow
	}
	cK = i
ox:
	if cK != 0 {
		goto oy
	}
oz:
	pN = cK + h5
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pN
	if uint32(pN) < 65 {
		goto a2
	}
	A6 = pN & -64
	m.StepsLeft = b - 1
	Fn8449(m, h6, A6, l)
	a = m.M
	b = m.StepsLeft
	QS = *(*int32)(unsafe.Add(a, uint32(l)+40))
	pO = QS & 63
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pO
	if pO == 0 {
		goto a2
	}
	base.MemoryCopy(m, h6, h6+A6, pO)
a2:
	cL = G + cK
	a1 = i - cK
	goto cX
ow:
	cK = A5
	goto ox
oy:
	base.MemoryCopy(m, h6+h5, G, cK)
	goto oz
I:
	pR = e + 52
	Bd = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if h8 != 0 {
		goto oA
	}
oB:
	pS = h8 + Bd
	if uint32(pS) < 64 {
		pT = pS
		goto a3
	}
	m.StepsLeft = b - 1
	Fn8449(m, pR, 64, l)
	a = m.M
	b = m.StepsLeft
	h9 = pS + -64
	if h9 == 0 {
		pT = h9
		goto a3
	}
	base.MemoryCopy(m, pR, e+116, h9)
	pT = h9
a3:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = pT
	goto c0
oC:
	Bc = h7
	h8 = a1 - (a1-1)&-64
	goto I
cY:
	if cL&3 == 0 {
		Ba = a1 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cL, Ba, l)
		a = m.M
		b = m.StepsLeft
		Bb = cL + Ba
		pQ = a1 & 63
		goto cZ
	}
	A7 = e + 52
	h7 = cL
	pP = a1
oD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pP) < 65 {
		goto oC
	}
	A8 = 64
	base.MemoryCopy(m, A7, h7, A8)
	m.StepsLeft = b - 1
	Fn8449(m, A7, A8, l)
	a = m.M
	b = m.StepsLeft
	A9 = -64
	h7 = h7 - A9
	pP = pP + A9
	goto oD
oA:
	base.MemoryCopy(m, pR+Bd, Bc, h8)
	goto oB
c1:
	Bg = Bf + 1
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Bg
	ib = Bg
	goto c2
c3:
	ic = Bh
	goto c4
c5:
	base.MemoryCopy(m, pU+ia, int32(23208560), Bi)
	goto c6
c8:
	Bq = *(*int32)(unsafe.Add(a, uint32(l+en)))
	Br = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+en))) = base.I32_rotr(Bq&Br, int32(8)) | base.I32_rotr(Bq, int32(24))&Br
	en = en + 4
	goto c7
da:
	id = 32
	ah = e + 180
	ie = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ie != 0 {
		goto oE
	}
	cN = g
	a2 = id
oF:
	if 64 <= uint32(a2) {
		goto oG
	}
	By = cN
	pY = a2
oH:
	if pY != 0 {
		Bz = By
		ii = pY
		goto a4
	}
oI:
	bY = bY - 32
	goto c9
oE:
	ig = e + 224
	Bs = 128 - ie
	if uint32(Bs) < uint32(id) {
		goto oJ
	}
	cM = id
oK:
	if cM != 0 {
		goto oL
	}
oM:
	pV = cM + ie
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pV
	if uint32(pV) < 65 {
		goto a5
	}
	Bt = pV & -64
	m.StepsLeft = b - 1
	Fn8449(m, ig, Bt, ah)
	a = m.M
	b = m.StepsLeft
	QT = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	pW = QT & 63
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = pW
	if pW == 0 {
		goto a5
	}
	base.MemoryCopy(m, ig, ig+Bt, pW)
a5:
	cN = g + cM
	a2 = id - cM
	goto oF
oJ:
	cM = Bs
	goto oK
oL:
	base.MemoryCopy(m, ig+ie, g, cM)
	goto oM
a4:
	pZ = e + 224
	BA = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if ii != 0 {
		goto oN
	}
oO:
	p0 = ii + BA
	if uint32(p0) < 64 {
		p1 = p0
		goto a6
	}
	m.StepsLeft = b - 1
	Fn8449(m, pZ, 64, ah)
	a = m.M
	b = m.StepsLeft
	ij = p0 + -64
	if ij == 0 {
		p1 = ij
		goto a6
	}
	base.MemoryCopy(m, pZ, e+288, ij)
	p1 = ij
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+40)) = p1
	goto oI
oP:
	Bz = ih
	ii = a2 - (a2-1)&-64
	goto a4
oG:
	if cN&3 == 0 {
		Bx = a2 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cN, Bx, ah)
		a = m.M
		b = m.StepsLeft
		By = cN + Bx
		pY = a2 & 63
		goto oH
	}
	Bu = e + 224
	ih = cN
	pX = a2
oQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pX) < 65 {
		goto oP
	}
	Bv = 64
	base.MemoryCopy(m, Bu, ih, Bv)
	m.StepsLeft = b - 1
	Fn8449(m, Bu, Bv, ah)
	a = m.M
	b = m.StepsLeft
	Bw = -64
	ih = ih - Bw
	pX = pX + Bw
	goto oQ
oN:
	base.MemoryCopy(m, pZ+BA, Bz, ii)
	goto oO
db:
	il = e + 224
	BB = 128 - ik
	if uint32(BB) < uint32(bY) {
		goto oR
	}
	cO = bY
oS:
	if cO != 0 {
		goto oT
	}
oU:
	p2 = cO + ik
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p2
	if uint32(p2) < 65 {
		goto a7
	}
	BC = p2 & -64
	m.StepsLeft = b - 1
	Fn8449(m, il, BC, ai)
	a = m.M
	b = m.StepsLeft
	QU = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	p3 = QU & 63
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p3
	if p3 == 0 {
		goto a7
	}
	base.MemoryCopy(m, il, il+BC, p3)
a7:
	cP = g + cO
	a3 = bY - cO
	goto dc
oR:
	cO = BB
	goto oS
oT:
	base.MemoryCopy(m, il+ik, g, cO)
	goto oU
J:
	p6 = e + 224
	BJ = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if in != 0 {
		goto oV
	}
oW:
	p7 = in + BJ
	if uint32(p7) < 64 {
		p8 = p7
		goto a8
	}
	m.StepsLeft = b - 1
	Fn8449(m, p6, 64, ai)
	a = m.M
	b = m.StepsLeft
	io = p7 + -64
	if io == 0 {
		p8 = io
		goto a8
	}
	base.MemoryCopy(m, p6, e+288, io)
	p8 = io
a8:
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = p8
	goto df
oX:
	BI = im
	in = a3 - (a3-1)&-64
	goto J
dd:
	if cP&3 == 0 {
		BG = a3 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cP, BG, ai)
		a = m.M
		b = m.StepsLeft
		BH = cP + BG
		p5 = a3 & 63
		goto de
	}
	BD = e + 224
	im = cP
	p4 = a3
oY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p4) < 65 {
		goto oX
	}
	BE = 64
	base.MemoryCopy(m, BD, im, BE)
	m.StepsLeft = b - 1
	Fn8449(m, BD, BE, ai)
	a = m.M
	b = m.StepsLeft
	BF = -64
	im = im - BF
	p4 = p4 + BF
	goto oY
oV:
	base.MemoryCopy(m, p6+BJ, BI, in)
	goto oW
dh:
	if ip&1 != 0 {
		goto oZ
	}
	ak = e + 180
	iw = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iw != 0 {
		goto o0
	}
	cT = G
	a5 = i
o1:
	if 64 <= uint32(a5) {
		goto o2
	}
	BZ = cT
	qj = a5
o3:
	if qj != 0 {
		B0 = BZ
		iz = qj
		goto a9
	}
ba:
	ip = int32(uint32(ip) >> 1)
	goto dg
oZ:
	iq = 32
	aj = e + 180
	ir = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if ir != 0 {
		goto o4
	}
	cR = g
	a4 = iq
o5:
	if 64 <= uint32(a4) {
		goto o6
	}
	BQ = cR
	qc = a4
o7:
	if qc != 0 {
		BR = BQ
		iu = qc
		goto bb
	}
o8:
	goto ba
o4:
	is = e + 224
	BK = 128 - ir
	if uint32(BK) < uint32(iq) {
		goto o9
	}
	cQ = iq
pa:
	if cQ != 0 {
		goto pb
	}
pc:
	p9 = cQ + ir
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = p9
	if uint32(p9) < 65 {
		goto bc
	}
	BL = p9 & -64
	m.StepsLeft = b - 1
	Fn8449(m, is, BL, aj)
	a = m.M
	b = m.StepsLeft
	QV = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	qa = QV & 63
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qa
	if qa == 0 {
		goto bc
	}
	base.MemoryCopy(m, is, is+BL, qa)
bc:
	cR = g + cQ
	a4 = iq - cQ
	goto o5
o9:
	cQ = BK
	goto pa
pb:
	base.MemoryCopy(m, is+ir, g, cQ)
	goto pc
bb:
	qd = e + 224
	BS = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if iu != 0 {
		goto pd
	}
pe:
	qe = iu + BS
	if uint32(qe) < 64 {
		qf = qe
		goto bd
	}
	m.StepsLeft = b - 1
	Fn8449(m, qd, 64, aj)
	a = m.M
	b = m.StepsLeft
	iv = qe + -64
	if iv == 0 {
		qf = iv
		goto bd
	}
	base.MemoryCopy(m, qd, e+288, iv)
	qf = iv
bd:
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = qf
	goto o8
pf:
	BR = it
	iu = a4 - (a4-1)&-64
	goto bb
o6:
	if cR&3 == 0 {
		BP = a4 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cR, BP, aj)
		a = m.M
		b = m.StepsLeft
		BQ = cR + BP
		qc = a4 & 63
		goto o7
	}
	BM = e + 224
	it = cR
	qb = a4
pg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qb) < 65 {
		goto pf
	}
	BN = 64
	base.MemoryCopy(m, BM, it, BN)
	m.StepsLeft = b - 1
	Fn8449(m, BM, BN, aj)
	a = m.M
	b = m.StepsLeft
	BO = -64
	it = it - BO
	qb = qb + BO
	goto pg
pd:
	base.MemoryCopy(m, qd+BS, BR, iu)
	goto pe
o0:
	ix = e + 224
	BT = 128 - iw
	if uint32(BT) < uint32(i) {
		goto ph
	}
	cS = i
pi:
	if cS != 0 {
		goto pj
	}
pk:
	qg = cS + iw
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qg
	if uint32(qg) < 65 {
		goto be
	}
	BU = qg & -64
	m.StepsLeft = b - 1
	Fn8449(m, ix, BU, ak)
	a = m.M
	b = m.StepsLeft
	QW = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	qh = QW & 63
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qh
	if qh == 0 {
		goto be
	}
	base.MemoryCopy(m, ix, ix+BU, qh)
be:
	cT = G + cS
	a5 = i - cS
	goto o1
ph:
	cS = BT
	goto pi
pj:
	base.MemoryCopy(m, ix+iw, G, cS)
	goto pk
a9:
	qk = e + 224
	B1 = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if iz != 0 {
		goto pl
	}
pm:
	ql = iz + B1
	if uint32(ql) < 64 {
		qm = ql
		goto bf
	}
	m.StepsLeft = b - 1
	Fn8449(m, qk, 64, ak)
	a = m.M
	b = m.StepsLeft
	iA = ql + -64
	if iA == 0 {
		qm = iA
		goto bf
	}
	base.MemoryCopy(m, qk, e+288, iA)
	qm = iA
bf:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = qm
	goto ba
pn:
	B0 = iy
	iz = a5 - (a5-1)&-64
	goto a9
o2:
	if cT&3 == 0 {
		BY = a5 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cT, BY, ak)
		a = m.M
		b = m.StepsLeft
		BZ = cT + BY
		qj = a5 & 63
		goto o3
	}
	BV = e + 224
	iy = cT
	qi = a5
po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qi) < 65 {
		goto pn
	}
	BW = 64
	base.MemoryCopy(m, BV, iy, BW)
	m.StepsLeft = b - 1
	Fn8449(m, BV, BW, ak)
	a = m.M
	b = m.StepsLeft
	BX = -64
	iy = iy - BX
	qi = qi + BX
	goto po
pl:
	base.MemoryCopy(m, qk+B1, B0, iz)
	goto pm
di:
	B4 = B3 + 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+36)) = B4
	iC = B4
	goto dj
dk:
	iD = B5
	goto dl
dm:
	base.MemoryCopy(m, qn+iB, int32(23208560), B6)
	goto dn
dp:
	Ce = *(*int32)(unsafe.Add(a, uint32(bZ+eo)))
	Cf = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eo))) = base.I32_rotr(Ce&Cf, int32(8)) | base.I32_rotr(Ce, int32(24))&Cf
	eo = eo + 4
	goto do
dr:
	al = e + 8
	iE = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iE != 0 {
		goto pp
	}
	cV = G
	a6 = i
pq:
	if 64 <= uint32(a6) {
		goto pr
	}
	Cm = cV
	qs = a6
ps:
	if qs != 0 {
		Cn = Cm
		iH = qs
		goto bg
	}
pt:
	qo = qo - 1
	goto dq
pp:
	iF = e + 52
	Cg = 128 - iE
	if uint32(Cg) < uint32(i) {
		goto pu
	}
	cU = i
pv:
	if cU != 0 {
		goto pw
	}
px:
	qp = cU + iE
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qp
	if uint32(qp) < 65 {
		goto bh
	}
	Ch = qp & -64
	m.StepsLeft = b - 1
	Fn8449(m, iF, Ch, al)
	a = m.M
	b = m.StepsLeft
	QX = *(*int32)(unsafe.Add(a, uint32(al)+40))
	qq = QX & 63
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qq
	if qq == 0 {
		goto bh
	}
	base.MemoryCopy(m, iF, iF+Ch, qq)
bh:
	cV = G + cU
	a6 = i - cU
	goto pq
pu:
	cU = Cg
	goto pv
pw:
	base.MemoryCopy(m, iF+iE, G, cU)
	goto px
bg:
	qt = e + 52
	Co = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if iH != 0 {
		goto py
	}
pz:
	qu = iH + Co
	if uint32(qu) < 64 {
		qv = qu
		goto bi
	}
	m.StepsLeft = b - 1
	Fn8449(m, qt, 64, al)
	a = m.M
	b = m.StepsLeft
	iI = qu + -64
	if iI == 0 {
		qv = iI
		goto bi
	}
	base.MemoryCopy(m, qt, e+116, iI)
	qv = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(al)+40)) = qv
	goto pt
pA:
	Cn = iG
	iH = a6 - (a6-1)&-64
	goto bg
pr:
	if cV&3 == 0 {
		Cl = a6 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cV, Cl, al)
		a = m.M
		b = m.StepsLeft
		Cm = cV + Cl
		qs = a6 & 63
		goto ps
	}
	Ci = e + 52
	iG = cV
	qr = a6
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qr) < 65 {
		goto pA
	}
	Cj = 64
	base.MemoryCopy(m, Ci, iG, Cj)
	m.StepsLeft = b - 1
	Fn8449(m, Ci, Cj, al)
	a = m.M
	b = m.StepsLeft
	Ck = -64
	iG = iG - Ck
	qr = qr + Ck
	goto pB
py:
	base.MemoryCopy(m, qt+Co, Cn, iH)
	goto pz
ds:
	Cr = Cq + 1
	*(*int32)(unsafe.Add(a, uint32(b1)+36)) = Cr
	iK = Cr
	goto dt
du:
	iL = Cs
	goto dv
dw:
	base.MemoryCopy(m, qw+iJ, int32(23208560), Ct)
	goto dx
dz:
	CB = *(*int32)(unsafe.Add(a, uint32(b1+ep)))
	CC = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+ep))) = base.I32_rotr(CB&CC, int32(8)) | base.I32_rotr(CB, int32(24))&CC
	ep = ep + 4
	goto dy
dA:
	m.StepsLeft = b - 1
	QY = Fn9571(m, i)
	a = m.M
	b = m.StepsLeft
	QZ = m.ExcPending
	if QZ != 0 {
		goto a
	}
	CD = pi
	I = QY
	goto dB
dD:
	Wb = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = We
	CE = 32
	b3 = b3 + CE
	eq = eq - CE
	goto dC
dE:
	base.MemoryCopy(m, b3, av, eq)
	goto dF
dH:
	am = e + 8
	iM = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iM != 0 {
		goto pC
	}
	cX = L
	a7 = r
pD:
	if 64 <= uint32(a7) {
		goto pE
	}
	CM = cX
	qC = a7
pF:
	if qC != 0 {
		CN = CM
		iP = qC
		goto bj
	}
pG:
	qy = qy + 1
	goto dG
pC:
	iN = e + 52
	CG = 128 - iM
	if uint32(CG) < uint32(r) {
		goto pH
	}
	cW = r
pI:
	if cW != 0 {
		goto pJ
	}
pK:
	qz = cW + iM
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qz
	if uint32(qz) < 65 {
		goto bk
	}
	CH = qz & -64
	m.StepsLeft = b - 1
	Fn8449(m, iN, CH, am)
	a = m.M
	b = m.StepsLeft
	Q1 = *(*int32)(unsafe.Add(a, uint32(am)+40))
	qA = Q1 & 63
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qA
	if qA == 0 {
		goto bk
	}
	base.MemoryCopy(m, iN, iN+CH, qA)
bk:
	cX = L + cW
	a7 = r - cW
	goto pD
pH:
	cW = CG
	goto pI
pJ:
	base.MemoryCopy(m, iN+iM, L, cW)
	goto pK
bj:
	qD = e + 52
	CO = *(*int32)(unsafe.Add(a, uint32(am)+40))
	if iP != 0 {
		goto pL
	}
pM:
	qE = iP + CO
	if uint32(qE) < 64 {
		qF = qE
		goto bl
	}
	m.StepsLeft = b - 1
	Fn8449(m, qD, 64, am)
	a = m.M
	b = m.StepsLeft
	iQ = qE + -64
	if iQ == 0 {
		qF = iQ
		goto bl
	}
	base.MemoryCopy(m, qD, e+116, iQ)
	qF = iQ
bl:
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = qF
	goto pG
pN:
	CN = iO
	iP = a7 - (a7-1)&-64
	goto bj
pE:
	if cX&3 == 0 {
		CL = a7 & -64
		m.StepsLeft = b - 1
		Fn8449(m, cX, CL, am)
		a = m.M
		b = m.StepsLeft
		CM = cX + CL
		qC = a7 & 63
		goto pF
	}
	CI = e + 52
	iO = cX
	qB = a7
pO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qB) < 65 {
		goto pN
	}
	CJ = 64
	base.MemoryCopy(m, CI, iO, CJ)
	m.StepsLeft = b - 1
	Fn8449(m, CI, CJ, am)
	a = m.M
	b = m.StepsLeft
	CK = -64
	iO = iO - CK
	qB = qB + CK
	goto pO
pL:
	base.MemoryCopy(m, qD+CO, CN, iP)
	goto pM
dI:
	CR = CQ + 1
	*(*int32)(unsafe.Add(a, uint32(b4)+36)) = CR
	iS = CR
	goto dJ
dK:
	iT = CS
	goto dL
dM:
	base.MemoryCopy(m, qG+iR, int32(23208560), CT)
	goto dN
dP:
	C1 = *(*int32)(unsafe.Add(a, uint32(b4+er)))
	C2 = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+er))) = base.I32_rotr(C1&C2, int32(8)) | base.I32_rotr(C1, int32(24))&C2
	er = er + 4
	goto dO
dQ:
	base.MemoryCopy(m, cY, av, r)
	goto dR
dT:
	Q2 = base.I32_div_u_s(a8, int32(7))
	C3 = 3
	Q3 = base.I32_div_u_s(a8, C3)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(e)+196)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(e)+188)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(e)+180)) = -4942790177982912921
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	C4 = a8 & 1
	if C4 != 0 {
		goto pP
	}
	iZ = 32
	ao = e + 180
	i0 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i0 != 0 {
		goto pQ
	}
	c2 = g
	ba = iZ
pR:
	if 64 <= uint32(ba) {
		goto pS
	}
	Dk = c2
	qR = ba
pT:
	if qR != 0 {
		Dl = Dk
		i3 = qR
		goto bm
	}
bn:
	if a8 != Q3*C3 {
		goto pU
	}
pV:
	if Q2*7 != a8 {
		goto pW
	}
pX:
	if C4 != 0 {
		goto pY
	}
	as = e + 180
	jl = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jl != 0 {
		goto pZ
	}
	da = I
	be = i
p0:
	if 64 <= uint32(be) {
		goto p1
	}
	DU = da
	rj = be
p2:
	if rj != 0 {
		DV = DU
		jo = rj
		goto bo
	}
bp:
	b6 = e + 180
	DX = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	jq = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	b7 = DX + jq
	*(*int32)(unsafe.Add(a, uint32(b6)+32)) = b7
	DY = *(*int32)(unsafe.Add(a, uint32(b6)+36))
	if uint32(b7) < uint32(DX) {
		goto p3
	}
	jr = DY
p4:
	rn = e + 224
	D0 = 56
	if uint32(jq) < uint32(D0) {
		goto p5
	}
	js = 120
p6:
	D1 = js - jq
	if D1 != 0 {
		goto p7
	}
p8:
	D2 = rn + js
	D3 = 5
	D4 = 65280
	D5 = 11
	D6 = 16711680
	*(*int32)(unsafe.Add(a, uint32(D2)+4)) = int32(uint32(b7)>>21)&255 | (int32(uint32(b7)>>(uint(D3)%32))&D4 | (b7<<(uint(D5)%32)&D6 | b7<<27))
	D7 = jr << 3
	D8 = 24
	*(*int32)(unsafe.Add(a, uint32(D2))) = int32(uint32(jr)>>(uint(D3)%32))&D4 | (jr<<(uint(D5)%32)&D6 | (D7|int32(uint32(b7)>>29))<<(uint(D8)%32)) | int32(uint32(D7)>>(uint(D8)%32))
	m.StepsLeft = b - 1
	Fn8449(m, rn, js+8, b6)
	a = m.M
	b = m.StepsLeft
	es = 0
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if es != 32 {
		goto qa
	}
	a8 = a8 + 1
	goto dS
pP:
	an = e + 180
	iU = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iU != 0 {
		goto qb
	}
	c0 = I
	a9 = i
qc:
	if 64 <= uint32(a9) {
		goto qd
	}
	Db = c0
	qK = a9
qe:
	if qK != 0 {
		Dc = Db
		iX = qK
		goto bq
	}
qf:
	goto bn
qb:
	iV = e + 224
	C5 = 128 - iU
	if uint32(C5) < uint32(i) {
		goto qg
	}
	cZ = i
qh:
	if cZ != 0 {
		goto qi
	}
qj:
	qH = cZ + iU
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qH
	if uint32(qH) < 65 {
		goto br
	}
	C6 = qH & -64
	m.StepsLeft = b - 1
	Fn8449(m, iV, C6, an)
	a = m.M
	b = m.StepsLeft
	Q4 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	qI = Q4 & 63
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qI
	if qI == 0 {
		goto br
	}
	base.MemoryCopy(m, iV, iV+C6, qI)
br:
	c0 = I + cZ
	a9 = i - cZ
	goto qc
qg:
	cZ = C5
	goto qh
qi:
	base.MemoryCopy(m, iV+iU, I, cZ)
	goto qj
bq:
	qL = e + 224
	Dd = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if iX != 0 {
		goto qk
	}
ql:
	qM = iX + Dd
	if uint32(qM) < 64 {
		qN = qM
		goto bs
	}
	m.StepsLeft = b - 1
	Fn8449(m, qL, 64, an)
	a = m.M
	b = m.StepsLeft
	iY = qM + -64
	if iY == 0 {
		qN = iY
		goto bs
	}
	base.MemoryCopy(m, qL, e+288, iY)
	qN = iY
bs:
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = qN
	goto qf
qm:
	Dc = iW
	iX = a9 - (a9-1)&-64
	goto bq
qd:
	if c0&3 == 0 {
		Da = a9 & -64
		m.StepsLeft = b - 1
		Fn8449(m, c0, Da, an)
		a = m.M
		b = m.StepsLeft
		Db = c0 + Da
		qK = a9 & 63
		goto qe
	}
	C7 = e + 224
	iW = c0
	qJ = a9
qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qJ) < 65 {
		goto qm
	}
	C8 = 64
	base.MemoryCopy(m, C7, iW, C8)
	m.StepsLeft = b - 1
	Fn8449(m, C7, C8, an)
	a = m.M
	b = m.StepsLeft
	C9 = -64
	iW = iW - C9
	qJ = qJ + C9
	goto qn
qk:
	base.MemoryCopy(m, qL+Dd, Dc, iX)
	goto ql
pQ:
	i1 = e + 224
	De = 128 - i0
	if uint32(De) < uint32(iZ) {
		goto qo
	}
	c1 = iZ
qp:
	if c1 != 0 {
		goto qq
	}
qr:
	qO = c1 + i0
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qO
	if uint32(qO) < 65 {
		goto bt
	}
	Df = qO & -64
	m.StepsLeft = b - 1
	Fn8449(m, i1, Df, ao)
	a = m.M
	b = m.StepsLeft
	Q5 = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	qP = Q5 & 63
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qP
	if qP == 0 {
		goto bt
	}
	base.MemoryCopy(m, i1, i1+Df, qP)
bt:
	c2 = g + c1
	ba = iZ - c1
	goto pR
qo:
	c1 = De
	goto qp
qq:
	base.MemoryCopy(m, i1+i0, g, c1)
	goto qr
bm:
	qS = e + 224
	Dm = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if i3 != 0 {
		goto qs
	}
qt:
	qT = i3 + Dm
	if uint32(qT) < 64 {
		qU = qT
		goto bu
	}
	m.StepsLeft = b - 1
	Fn8449(m, qS, 64, ao)
	a = m.M
	b = m.StepsLeft
	i4 = qT + -64
	if i4 == 0 {
		qU = i4
		goto bu
	}
	base.MemoryCopy(m, qS, e+288, i4)
	qU = i4
bu:
	*(*int32)(unsafe.Add(a, uint32(ao)+40)) = qU
	goto bn
qu:
	Dl = i2
	i3 = ba - (ba-1)&-64
	goto bm
pS:
	if c2&3 == 0 {
		Dj = ba & -64
		m.StepsLeft = b - 1
		Fn8449(m, c2, Dj, ao)
		a = m.M
		b = m.StepsLeft
		Dk = c2 + Dj
		qR = ba & 63
		goto pT
	}
	Dg = e + 224
	i2 = c2
	qQ = ba
qv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qQ) < 65 {
		goto qu
	}
	Dh = 64
	base.MemoryCopy(m, Dg, i2, Dh)
	m.StepsLeft = b - 1
	Fn8449(m, Dg, Dh, ao)
	a = m.M
	b = m.StepsLeft
	Di = -64
	i2 = i2 - Di
	qQ = qQ + Di
	goto qv
qs:
	base.MemoryCopy(m, qS+Dm, Dl, i3)
	goto qt
pU:
	ap = e + 180
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i5 != 0 {
		goto qw
	}
	c4 = cY
	bb = r
qx:
	if 64 <= uint32(bb) {
		goto qy
	}
	Dt = c4
	qY = bb
qz:
	if qY != 0 {
		Du = Dt
		i8 = qY
		goto bv
	}
qA:
	goto pV
qw:
	i6 = e + 224
	Dn = 128 - i5
	if uint32(Dn) < uint32(r) {
		goto qB
	}
	c3 = r
qC:
	if c3 != 0 {
		goto qD
	}
qE:
	qV = c3 + i5
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qV
	if uint32(qV) < 65 {
		goto bw
	}
	Do = qV & -64
	m.StepsLeft = b - 1
	Fn8449(m, i6, Do, ap)
	a = m.M
	b = m.StepsLeft
	Q6 = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	qW = Q6 & 63
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = qW
	if qW == 0 {
		goto bw
	}
	base.MemoryCopy(m, i6, i6+Do, qW)
bw:
	c4 = cY + c3
	bb = r - c3
	goto qx
qB:
	c3 = Dn
	goto qC
qD:
	base.MemoryCopy(m, i6+i5, cY, c3)
	goto qE
bv:
	qZ = e + 224
	Dv = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if i8 != 0 {
		goto qF
	}
qG:
	q0 = i8 + Dv
	if uint32(q0) < 64 {
		q1 = q0
		goto bx
	}
	m.StepsLeft = b - 1
	Fn8449(m, qZ, 64, ap)
	a = m.M
	b = m.StepsLeft
	i9 = q0 + -64
	if i9 == 0 {
		q1 = i9
		goto bx
	}
	base.MemoryCopy(m, qZ, e+288, i9)
	q1 = i9
bx:
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = q1
	goto qA
qH:
	Du = i7
	i8 = bb - (bb-1)&-64
	goto bv
qy:
	if c4&3 == 0 {
		Ds = bb & -64
		m.StepsLeft = b - 1
		Fn8449(m, c4, Ds, ap)
		a = m.M
		b = m.StepsLeft
		Dt = c4 + Ds
		qY = bb & 63
		goto qz
	}
	Dp = e + 224
	i7 = c4
	qX = bb
qI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(qX) < 65 {
		goto qH
	}
	Dq = 64
	base.MemoryCopy(m, Dp, i7, Dq)
	m.StepsLeft = b - 1
	Fn8449(m, Dp, Dq, ap)
	a = m.M
	b = m.StepsLeft
	Dr = -64
	i7 = i7 - Dr
	qX = qX + Dr
	goto qI
qF:
	base.MemoryCopy(m, qZ+Dv, Du, i8)
	goto qG
pW:
	aq = e + 180
	ja = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if ja != 0 {
		goto qJ
	}
	c6 = I
	bc = i
qK:
	if 64 <= uint32(bc) {
		goto qL
	}
	DC = c6
	q5 = bc
qM:
	if q5 != 0 {
		DD = DC
		jd = q5
		goto by
	}
qN:
	goto pX
qJ:
	jb = e + 224
	Dw = 128 - ja
	if uint32(Dw) < uint32(i) {
		goto qO
	}
	c5 = i
qP:
	if c5 != 0 {
		goto qQ
	}
qR:
	q2 = c5 + ja
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q2
	if uint32(q2) < 65 {
		goto bz
	}
	Dx = q2 & -64
	m.StepsLeft = b - 1
	Fn8449(m, jb, Dx, aq)
	a = m.M
	b = m.StepsLeft
	Q7 = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	q3 = Q7 & 63
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q3
	if q3 == 0 {
		goto bz
	}
	base.MemoryCopy(m, jb, jb+Dx, q3)
bz:
	c6 = I + c5
	bc = i - c5
	goto qK
qO:
	c5 = Dw
	goto qP
qQ:
	base.MemoryCopy(m, jb+ja, I, c5)
	goto qR
by:
	q6 = e + 224
	DE = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	if jd != 0 {
		goto qS
	}
qT:
	q7 = jd + DE
	if uint32(q7) < 64 {
		q8 = q7
		goto bA
	}
	m.StepsLeft = b - 1
	Fn8449(m, q6, 64, aq)
	a = m.M
	b = m.StepsLeft
	je = q7 + -64
	if je == 0 {
		q8 = je
		goto bA
	}
	base.MemoryCopy(m, q6, e+288, je)
	q8 = je
bA:
	*(*int32)(unsafe.Add(a, uint32(aq)+40)) = q8
	goto qN
qU:
	DD = jc
	jd = bc - (bc-1)&-64
	goto by
qL:
	if c6&3 == 0 {
		DB = bc & -64
		m.StepsLeft = b - 1
		Fn8449(m, c6, DB, aq)
		a = m.M
		b = m.StepsLeft
		DC = c6 + DB
		q5 = bc & 63
		goto qM
	}
	Dy = e + 224
	jc = c6
	q4 = bc
qV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q4) < 65 {
		goto qU
	}
	Dz = 64
	base.MemoryCopy(m, Dy, jc, Dz)
	m.StepsLeft = b - 1
	Fn8449(m, Dy, Dz, aq)
	a = m.M
	b = m.StepsLeft
	DA = -64
	jc = jc - DA
	q4 = q4 + DA
	goto qV
qS:
	base.MemoryCopy(m, q6+DE, DD, jd)
	goto qT
pY:
	jf = 32
	ar = e + 180
	jg = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jg != 0 {
		goto qW
	}
	c8 = g
	bd = jf
qX:
	if 64 <= uint32(bd) {
		goto qY
	}
	DL = c8
	rc = bd
qZ:
	if rc != 0 {
		DM = DL
		jj = rc
		goto bB
	}
q0:
	goto bp
qW:
	jh = e + 224
	DF = 128 - jg
	if uint32(DF) < uint32(jf) {
		goto q1
	}
	c7 = jf
q2:
	if c7 != 0 {
		goto q3
	}
q4:
	q9 = c7 + jg
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = q9
	if uint32(q9) < 65 {
		goto bC
	}
	DG = q9 & -64
	m.StepsLeft = b - 1
	Fn8449(m, jh, DG, ar)
	a = m.M
	b = m.StepsLeft
	Q8 = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	ra = Q8 & 63
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = ra
	if ra == 0 {
		goto bC
	}
	base.MemoryCopy(m, jh, jh+DG, ra)
bC:
	c8 = g + c7
	bd = jf - c7
	goto qX
q1:
	c7 = DF
	goto q2
q3:
	base.MemoryCopy(m, jh+jg, g, c7)
	goto q4
bB:
	rd = e + 224
	DN = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	if jj != 0 {
		goto q5
	}
q6:
	re = jj + DN
	if uint32(re) < 64 {
		rf = re
		goto bD
	}
	m.StepsLeft = b - 1
	Fn8449(m, rd, 64, ar)
	a = m.M
	b = m.StepsLeft
	jk = re + -64
	if jk == 0 {
		rf = jk
		goto bD
	}
	base.MemoryCopy(m, rd, e+288, jk)
	rf = jk
bD:
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = rf
	goto q0
q7:
	DM = ji
	jj = bd - (bd-1)&-64
	goto bB
qY:
	if c8&3 == 0 {
		DK = bd & -64
		m.StepsLeft = b - 1
		Fn8449(m, c8, DK, ar)
		a = m.M
		b = m.StepsLeft
		DL = c8 + DK
		rc = bd & 63
		goto qZ
	}
	DH = e + 224
	ji = c8
	rb = bd
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rb) < 65 {
		goto q7
	}
	DI = 64
	base.MemoryCopy(m, DH, ji, DI)
	m.StepsLeft = b - 1
	Fn8449(m, DH, DI, ar)
	a = m.M
	b = m.StepsLeft
	DJ = -64
	ji = ji - DJ
	rb = rb + DJ
	goto q8
q5:
	base.MemoryCopy(m, rd+DN, DM, jj)
	goto q6
pZ:
	jm = e + 224
	DO = 128 - jl
	if uint32(DO) < uint32(i) {
		goto q9
	}
	c9 = i
ra:
	if c9 != 0 {
		goto rb
	}
rc:
	rg = c9 + jl
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rg
	if uint32(rg) < 65 {
		goto bE
	}
	DP = rg & -64
	m.StepsLeft = b - 1
	Fn8449(m, jm, DP, as)
	a = m.M
	b = m.StepsLeft
	Q9 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	rh = Q9 & 63
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rh
	if rh == 0 {
		goto bE
	}
	base.MemoryCopy(m, jm, jm+DP, rh)
bE:
	da = I + c9
	be = i - c9
	goto p0
q9:
	c9 = DO
	goto ra
rb:
	base.MemoryCopy(m, jm+jl, I, c9)
	goto rc
bo:
	rk = e + 224
	DW = *(*int32)(unsafe.Add(a, uint32(as)+40))
	if jo != 0 {
		goto rd
	}
re:
	rl = jo + DW
	if uint32(rl) < 64 {
		rm = rl
		goto bF
	}
	m.StepsLeft = b - 1
	Fn8449(m, rk, 64, as)
	a = m.M
	b = m.StepsLeft
	jp = rl + -64
	if jp == 0 {
		rm = jp
		goto bF
	}
	base.MemoryCopy(m, rk, e+288, jp)
	rm = jp
bF:
	*(*int32)(unsafe.Add(a, uint32(as)+40)) = rm
	goto bp
rf:
	DV = jn
	jo = be - (be-1)&-64
	goto bo
p1:
	if da&3 == 0 {
		DT = be & -64
		m.StepsLeft = b - 1
		Fn8449(m, da, DT, as)
		a = m.M
		b = m.StepsLeft
		DU = da + DT
		rj = be & 63
		goto p2
	}
	DQ = e + 224
	jn = da
	ri = be
rg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ri) < 65 {
		goto rf
	}
	DR = 64
	base.MemoryCopy(m, DQ, jn, DR)
	m.StepsLeft = b - 1
	Fn8449(m, DQ, DR, as)
	a = m.M
	b = m.StepsLeft
	DS = -64
	jn = jn - DS
	ri = ri + DS
	goto rg
rd:
	base.MemoryCopy(m, rk+DW, DV, jo)
	goto re
p3:
	DZ = DY + 1
	*(*int32)(unsafe.Add(a, uint32(b6)+36)) = DZ
	jr = DZ
	goto p4
p5:
	js = D0
	goto p6
p7:
	base.MemoryCopy(m, rn+jq, int32(23208560), D1)
	goto p8
qa:
	D9 = *(*int32)(unsafe.Add(a, uint32(b6+es)))
	Ea = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+es))) = base.I32_rotr(D9&Ea, int32(8)) | base.I32_rotr(D9, int32(24))&Ea
	es = es + 4
	goto p9
dU:
	Ed = Ec
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o5
	*(*int32)(unsafe.Add(a, uint32(e))) = 23208228
	Ee = 120
	m.StepsLeft = b - 1
	Ef = Fn9301(m, rp, Ee, 9040139, e)
	a = m.M
	b = m.StepsLeft
	Rb = m.ExcPending
	if Rb != 0 {
		goto a
	}
	jt = Ee - Ef
	Eg = rp + Ef
	goto dX
dY:
	rq = jt
	goto dZ
d0:
	et = rq
	goto d1
d2:
	Ej = Ei
	goto d3
d4:
	Rd = 36
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(Rd)
	Ek = 1
	El = rr + Ek
	Em = rs - Ek
	goto d5
d7:
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(rt&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(ju))) = uint8(Rh)
	Ep = 1
	ju = ju + Ep
	rt = int32(uint32(rt) >> 6)
	jv = jv - Ep
	goto d6
d9:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(ru&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(Rl)
	Es = 1
	jw = jw + Es
	jx = jx - Es
	ru = int32(uint32(ru) >> 6)
	goto d8
eb:
	ry = 1
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(rw&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(Rp)
	jy = jy + ry
	rv = rv - ry
	jz = jz - ry
	rw = int32(uint32(rw) >> 6)
	goto ea
ed:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(rz&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(Rt)
	Ev = 1
	jA = jA + Ev
	jB = jB - Ev
	rz = int32(uint32(rz) >> 6)
	goto ec
ef:
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(rA&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(Rx)
	Ey = 1
	jC = jC + Ey
	jD = jD - Ey
	rA = int32(uint32(rA) >> 6)
	goto ee
eh:
	rE = 1
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(rC&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(RB)
	jE = jE + rE
	rB = rB - rE
	jF = jF - rE
	rC = int32(uint32(rC) >> 6)
	goto eg
ej:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(rF&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(RF)
	EB = 1
	jG = jG + EB
	jH = jH - EB
	rF = int32(uint32(rF) >> 6)
	goto ei
el:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(rG&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(RJ)
	EE = 1
	jI = jI + EE
	jJ = jJ - EE
	rG = int32(uint32(rG) >> 6)
	goto ek
en:
	rK = 1
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(rI&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(RN)
	jK = jK + rK
	rH = rH - rK
	jL = jL - rK
	rI = int32(uint32(rI) >> 6)
	goto em
ep:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(rL&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(RR)
	EH = 1
	jM = jM + EH
	jN = jN - EH
	rL = int32(uint32(rL) >> 6)
	goto eo
er:
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(rM&63)+uint32(_consts[71]))))
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RT)
	EK = 1
	jO = jO + EK
	rM = int32(uint32(rM) >> 6)
	jP = jP - EK
	goto eq
es:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	rN = EL
	goto et
eu:
	EO = EN + 1
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = EO
	jR = EO
	goto ev
ew:
	jS = EP
	goto ex
ey:
	base.MemoryCopy(m, rO+jQ, int32(23208560), EQ)
	goto ez
eB:
	EY = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	EZ = 16711935
	*(*int32)(unsafe.Add(a, uint32(g+eu))) = base.I32_rotr(EY&EZ, int32(8)) | base.I32_rotr(EY, int32(24))&EZ
	eu = eu + 4
	goto eA
eC:
	base.MemoryFill(m, I, int32(0), i)
	goto eD
eE:
	base.MemoryFill(m, cY, int32(0), r)
	goto eF
eG:
	if i != 0 {
		goto rh
	}
ri:
	goto eH
rh:
	base.MemoryFill(m, pg, int32(0), i)
	goto ri
eI:
	if r != 0 {
		goto rj
	}
rk:
	goto eJ
rj:
	base.MemoryFill(m, pj, int32(0), r)
	goto rk
eK:
	m.StepsLeft = b - 1
	Fn9523(m, ph)
	a = m.M
	b = m.StepsLeft
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn9523(m, pk)
	a = m.M
	b = m.StepsLeft
	RW = m.ExcPending
	if RW != 0 {
		goto a
	}
	goto eN
eO:
	base.MemoryFill(m, aV, int32(0), int32(123))
	m.StepsLeft = b - 1
	Fn9523(m, aV)
	a = m.M
	b = m.StepsLeft
	RY = m.ExcPending
	if RY != 0 {
		goto a
	}
	A = p
	goto b
eP:
	base.MemoryCopy(m, E2, aV, ev)
	goto eQ
bX:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(z)+322)) = uint8(E5)
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(E5)+uint32(_consts[72]))))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9&1<<2)+uint32(_consts[73])))
	E6 = Sa
	goto bY
b0:
	rU = 1
	Fc = E9 - rU
	if Fc != 0 {
		rS = rS + rU
		rT = rT + rU
		E9 = Fc
		goto bZ
	}
	Fd = 0
	goto b1
b3:
	rX = 1
	Fh = Fe - rX
	if Fh != 0 {
		rV = rV + rX
		rW = rW + rX
		Fe = Fh
		goto b2
	}
	Fi = 0
	goto b4
b6:
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 0
	r1 = 0
	jW = r1
	dc = Fl
	r2 = r1
	r3 = r1
	r4 = r0
rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jW == 4 {
		r5 = jU << 2
		Fu = *(*int32)(unsafe.Add(a, uint32(db+8)))
		*(*int32)(unsafe.Add(a, uint32(Fk+r5))) = Fu
		Sf = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[74])))
		*(*int32)(unsafe.Add(a, uint32(jT+r5))) = Fu ^ Sf
		Fl = dc
		jU = jU + 1
		jV = r2 ^ r3 | jV
		r0 = r4
		goto b5
	}
	Fm = 8
	Fn = r3 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fn
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	Fo = Fn | Sd
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = Fo
	Fp = r2 << (uint(Fm) % 32)
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fp
	Fq = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	Fr = Fp | Fq
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = Fr
	Se = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if Se != 0 {
		goto rm
	}
	Fs = Fj
rn:
	if jW != 0 {
		goto ro
	}
	Ft = 0
rp:
	jW = jW + 1
	dc = Fs
	r2 = Fr
	r3 = Fo
	r4 = Ft | r4
	goto rl
rm:
	Fs = dc + 1
	goto rn
ro:
	Ft = Fq & 128
	goto rp
b8:
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 0
	r9 = 0
	jZ = r9
	de = Fx
	sa = r9
	sb = r9
	sc = r8
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jZ == 4 {
		sd = jX << 2
		FG = *(*int32)(unsafe.Add(a, uint32(dd+8)))
		*(*int32)(unsafe.Add(a, uint32(Fw+sd))) = FG
		Sk = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[74])))
		*(*int32)(unsafe.Add(a, uint32(z+sd))) = FG ^ Sk
		Fx = de
		jX = jX + 1
		jY = sa ^ sb | jY
		r8 = sc
		goto b7
	}
	Fy = 8
	Fz = sb << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = Fz
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	FA = Fz | Si
	*(*int32)(unsafe.Add(a, uint32(dd)+8)) = FA
	FB = sa << (uint(Fy) % 32)
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FB
	FC = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	FD = FB | FC
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = FD
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if Sj != 0 {
		goto rr
	}
	FE = Fv
rs:
	if jZ != 0 {
		goto rt
	}
	FF = 0
ru:
	jZ = jZ + 1
	de = FE
	sa = FD
	sb = FA
	sc = FF | sc
	goto rq
rr:
	FE = de + 1
	goto rs
rt:
	FF = FC & 128
	goto ru
C:
	Sn = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(Sn)
	So = 12330
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(So)
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Sp != 42 {
		goto bG
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if Sq != 48 {
		goto bG
	}
	Sr = 49
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(Sr)
bG:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	FT = 0
	goto cf
f:
	*(*int32)(unsafe.Add(a, _consts[56])) = E7
	goto C
ca:
	sg = 1
	FM = FJ - sg
	if FM != 0 {
		se = se + sg
		sf = sf + sg
		FJ = FM
		goto b9
	}
	FN = 0
	goto cb
cd:
	sj = 1
	FR = FO - sj
	if FR != 0 {
		sh = sh + sj
		si = si + sj
		FO = FR
		goto cc
	}
	FS = 0
	goto ce
cg:
	m.StepsLeft = b - 1
	ex = Fn26283(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ey = Fn9571(m, ex&-8+24)
	a = m.M
	b = m.StepsLeft
	Ss = m.ExcPending
	if Ss != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = 94489280513
	FU = ey + 16
	if ex != 0 {
		goto rv
	}
rw:
	St = 0
	*(*uint8)(unsafe.Add(a, uint32(ex+FU))) = uint8(St)
	FV = ey
	goto ch
rv:
	base.MemoryCopy(m, FU, v, ex)
	goto rw
bN:
	Sv = 1
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(Sv)
	Sw = m.G0
	B = Sw - 800
	m.G0 = B
	sk = B + 32
	j0 = p
rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j0 == 8 {
		goto ry
	}
	FZ = 0
	sl = FZ
	df = FZ
rz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if df != 64 {
		goto rA
	}
	sk = sk - -64
	j0 = j0 + 1
	goto rx
ry:
	sm = B + 96
	sn = 75584192
	j1 = p
rB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j1 == 4 {
		goto rC
	}
	so = sn
	j2 = 0
rD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j2 == 64 {
		goto rE
	}
	Sy = int32(*(*uint8)(unsafe.Add(a, uint32(j2+(B+32+j1<<7)))))
	ez = 0
rF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez != 64 {
		goto rG
	}
	so = so - -64
	j2 = j2 + 1
	goto rD
rA:
	F0 = 16
	F1 = 1
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(j0<<6+23207392+df&32+sl&F0+int32(uint32(df)>>(uint(F1)%32))&15))))
	*(*uint8)(unsafe.Add(a, uint32(sk+df))) = uint8(Sx)
	sl = sl + F0
	df = df + F1
	goto rz
rE:
	sm = sm + 128
	sn = sn + 4096
	j1 = j1 + 1
	goto rB
rC:
	b9 = 0
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 != 64 {
		goto rI
	}
	dg = 0
rJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dg == 56 {
		goto rK
	}
	SO = 255
	*(*uint8)(unsafe.Add(a, uint32(B+672+dg))) = uint8(SO)
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(B+SP+735))) = uint8(dg)
	dg = dg + 1
	goto rJ
rG:
	Sz = int32(*(*uint8)(unsafe.Add(a, uint32(sm+ez))))
	SA = Sy<<4 | Sz
	*(*uint8)(unsafe.Add(a, uint32(so+ez))) = uint8(SA)
	ez = ez + 1
	goto rF
rI:
	F2 = 255
	*(*uint8)(unsafe.Add(a, uint32(B+736+b9))) = uint8(F2)
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[76]))))
	F3 = 1
	F4 = SB - F3
	*(*uint8)(unsafe.Add(a, uint32(B+544+b9))) = uint8(F4)
	*(*uint8)(unsafe.Add(a, uint32(B+608+F4&F2))) = uint8(b9)
	b9 = b9 + F3
	goto rH
rL:
	eJ = 0
rM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 32 {
		goto rN
	}
	sG = B
	kb = 0
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kb != 4 {
		goto rP
	}
	m.G0 = B + 800
	goto bO
rK:
	eA = 0
rQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eA != 48 {
		SN = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[77]))))
		*(*uint8)(unsafe.Add(a, uint32(B+SN+671))) = uint8(eA)
		eA = eA + 1
		goto rQ
	}
	eB = p
	sp = B + 544
	sq = B + 608
	sr = B + 736
	ss = B + 672
rR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 8 {
		goto rL
	}
	j3 = eB << 10
	eC = 0
rS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == 256 {
		goto rT
	}
	aw = 0
	j5 = eC << 2
	F5 = j3 + 75608768 + j5
	*(*int32)(unsafe.Add(a, uint32(F5))) = aw
	F6 = j5 + (j3 + 75600576)
	*(*int32)(unsafe.Add(a, uint32(F6))) = aw
	F7 = j5 + (j3 + 75616960)
	*(*int32)(unsafe.Add(a, uint32(F7))) = aw
	F8 = j5 + (j3 + 75625152)
	*(*int32)(unsafe.Add(a, uint32(F8))) = aw
	j6 = aw
	j7 = aw
	dh = aw
	j8 = aw
	j9 = aw
rU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh != 8 {
		goto rV
	}
	eC = eC + 1
	goto rS
rW:
	di = 0
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di != 128 {
		goto rY
	}
	sF = 8
	eB = eB + 1
	sp = sp + sF
	sq = sq + sF
	sr = sr + sF
	ss = ss + 7
	goto rR
rT:
	j4 = eB << 9
	goto rW
rV:
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[78]))))
	if eC&SC == 0 {
		sv = j6
		sw = j7
		sx = j8
		sy = j9
		goto bH
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sq))))
	Ga = F9 << 2
	if uint32(F9) <= 31 {
		goto rZ
	}
	SE = *(*int32)(unsafe.Add(a, uint32(Ga+23207264-128)))
	Gc = j6 | SE
	*(*int32)(unsafe.Add(a, uint32(F5))) = Gc
	st = Gc
	su = j8
r0:
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(dh+sp))))
	Ge = Gd << 2
	if uint32(Gd) <= 31 {
		goto r1
	}
	SG = *(*int32)(unsafe.Add(a, uint32(Ge+23207264-128)))
	Gg = j9 | SG
	*(*int32)(unsafe.Add(a, uint32(F8))) = Gg
	sv = st
	sw = j7
	sx = su
	sy = Gg
bH:
	j6 = sv
	j7 = sw
	dh = dh + 1
	j8 = sx
	j9 = sy
	goto rU
rZ:
	SD = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[79])))
	Gb = j8 | SD
	*(*int32)(unsafe.Add(a, uint32(F6))) = Gb
	st = j6
	su = Gb
	goto r0
r1:
	SF = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[79])))
	Gf = j7 | SF
	*(*int32)(unsafe.Add(a, uint32(F7))) = Gf
	sv = st
	sw = Gf
	sx = su
	sy = j9
	goto bH
r2:
	di = di + 1
	goto rX
rY:
	eD = 0
	ka = di << 2
	Gh = j4 + 75637440 + ka
	*(*int32)(unsafe.Add(a, uint32(Gh))) = eD
	Gi = ka + (j4 + 75633344)
	*(*int32)(unsafe.Add(a, uint32(Gi))) = eD
	sz = eD
	sA = eD
	eE = eD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE + 1
	if eF != 8 {
		goto r3
	}
	eG = 0
	Go = ka + (j4 + 75645632)
	*(*int32)(unsafe.Add(a, uint32(Go))) = eG
	Gp = ka + (j4 + 75641536)
	*(*int32)(unsafe.Add(a, uint32(Gp))) = eG
	sC = eG
	eH = eG
	sD = eG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = eH + 1
	if eI == 8 {
		goto r2
	}
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[80]))))
	if di&SK == 0 {
		eH = eI
		goto u
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(eI+ss-1))))
	if sE == 255 {
		eH = eI
		goto u
	}
	Gq = sE << 2
	if uint32(sE) <= 23 {
		goto r4
	}
	SM = *(*int32)(unsafe.Add(a, uint32(Gq+23207296-96)))
	Gs = sC | SM
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gs
	Gt = Gs
	Gu = sD
r5:
	sC = Gt
	eH = eI
	sD = Gu
	goto u
r3:
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[80]))))
	if di&SH == 0 {
		eE = eF
		goto t
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(eF+sr-1))))
	if sB == 255 {
		eE = eF
		goto t
	}
	Gj = sB << 2
	if uint32(sB) <= 27 {
		goto r6
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(Gj+23207280-112)))
	Gl = sA | SJ
	*(*int32)(unsafe.Add(a, uint32(Gh))) = Gl
	Gm = sz
	Gn = Gl
r7:
	sz = Gm
	sA = Gn
	eE = eF
	goto t
r6:
	SI = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[81])))
	Gk = sz | SI
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk
	Gm = Gk
	Gn = sA
	goto r7
r4:
	SL = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[82])))
	Gr = sD | SL
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr
	Gt = sC
	Gu = Gr
	goto r5
rN:
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[83]))))
	Gv = 1
	*(*uint8)(unsafe.Add(a, uint32(B+SQ-Gv))) = uint8(eJ)
	eJ = eJ + Gv
	goto rM
rP:
	eK = 0
r8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK == 256 {
		sG = sG + 8
		kb = kb + 1
		goto rO
	}
	sH = 0
	Gw = kb<<10 + 75649728 + eK<<2
	*(*int32)(unsafe.Add(a, uint32(Gw))) = sH
	sI = sH
	eL = sH
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 8 {
		eK = eK + 1
		goto r8
	}
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[78]))))
	if eK&SR != 0 {
		goto sa
	}
	Gy = sI
sb:
	sI = Gy
	eL = eL + 1
	goto r9
sa:
	SS = int32(*(*uint8)(unsafe.Add(a, uint32(sG+eL))))
	ST = *(*int32)(unsafe.Add(a, uint32(SS<<2)+uint32(_consts[79])))
	Gx = sI | ST
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gx
	Gy = Gx
	goto sb
bP:
	*(*int64)(unsafe.Add(a, uint32(s)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 1
	goto bQ
bS:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	GA = 1
	SW = Gz << (uint(GA) % 32)
	*(*uint8)(unsafe.Add(a, uint32(kd+o))) = uint8(SW)
	kc = kc + base.B2i32(Gz != 0)
	kd = kd + GA
	goto bR
sc:
	sL = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(bi == sL)|base.B2i32(bi == 10)|base.B2i32(bi == 58) != 0 {
		dt = sL
		goto v
	}
	if bi == 95 {
		goto sd
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(do == 0)|base.B2i32(do == 10)|base.B2i32(do == 58) != 0 {
		dt = sL
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(s)+276)) = uint8(bi)
	UU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+277)) = uint8(UU)
	if 96 < uint32(do) {
		goto se
	}
	IR = 11
sf:
	if base.I32_extend8_s(do) <= 64 {
		goto sg
	}
	IS = IR
sh:
	if 96 < uint32(bi) {
		goto si
	}
	IT = 11
sj:
	if base.I32_extend8_s(bi) <= 64 {
		goto sk
	}
	IU = IT
sl:
	ky = (IS+do)<<6&4032 | (IU+bi)&63
	dp = 25
	J = v + 410
sm:
	UV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if UV != ky {
		goto sn
	}
so:
	tg = 0
	IX = dp >> 31
	UW = *(*int32)(unsafe.Add(a, _consts[84]))
	UX = *(*int32)(unsafe.Add(a, _consts[85]))
	UY = *(*int32)(unsafe.Add(a, _consts[86]))
	UZ = *(*int32)(unsafe.Add(a, _consts[87]))
	U0 = *(*int32)(unsafe.Add(a, _consts[88]))
	U1 = *(*int32)(unsafe.Add(a, _consts[89]))
	U2 = *(*int32)(unsafe.Add(a, _consts[90]))
	U3 = *(*int32)(unsafe.Add(a, _consts[91]))
	U4 = *(*int32)(unsafe.Add(a, _consts[92]))
	U5 = *(*int32)(unsafe.Add(a, _consts[93]))
	U6 = *(*int32)(unsafe.Add(a, _consts[94]))
	U7 = *(*int32)(unsafe.Add(a, _consts[95]))
	U8 = *(*int32)(unsafe.Add(a, _consts[96]))
	U9 = *(*int32)(unsafe.Add(a, _consts[97]))
	Va = *(*int32)(unsafe.Add(a, _consts[98]))
	Vb = *(*int32)(unsafe.Add(a, _consts[99]))
	Vc = base.B2i32(tg < dp)
	if tg < dp {
		goto sp
	}
	IY = 204
sq:
	if tg < dp {
		goto sr
	}
	IZ = 140
ss:
	Vd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = U4 | (U5 | (U6 | (U7 | (U8 | (U9 | (Va | Vb))))))
	I0 = s
	dr = UW | (UX | (UY | (UZ | (U0 | (U1 | (U2 | U3))))))
	th = dp ^ IX - IX
st:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if th != 0 {
		goto su
	}
	Jc = 2
	bm = 1020
	Jd = dr << (uint(Jc) % 32) & bm
	Vo = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[100])))
	Je = 6
	Jf = int32(uint32(dr)>>(uint(Je)%32)) & bm
	Vp = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[101])))
	Jg = 14
	Jh = int32(uint32(dr)>>(uint(Jg)%32)) & bm
	Vq = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[102])))
	Ji = 22
	Jj = int32(uint32(dr)>>(uint(Ji)%32)) & bm
	Vr = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[103])))
	Jk = dq << (uint(Jc) % 32) & bm
	Vs = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[104])))
	Jl = int32(uint32(dq)>>(uint(Je)%32)) & bm
	Vt = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[105])))
	Jm = int32(uint32(dq)>>(uint(Jg)%32)) & bm
	Vu = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[106])))
	Jn = int32(uint32(dq)>>(uint(Ji)%32)) & bm
	Vv = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Vo | (Vp | (Vq | (Vr | (Vs | (Vt | (Vu | Vv))))))
	Vw = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[108])))
	Vx = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[109])))
	Vy = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[110])))
	Vz = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[111])))
	VA = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[112])))
	VB = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[113])))
	VC = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[114])))
	VD = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Vw | (Vx | (Vy | (Vz | (VA | (VB | (VC | VD))))))
	VE = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(VE)
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>26))+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(VF)
	ax = 63
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>8)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>14)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>20)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(VI)
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Jo = 2
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eP<<(uint(Jo)%32)&60)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(VJ)
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>4)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(VK)
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>10)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(VL)
	Jp = 16
	Jq = ds<<(uint(Jp)%32) | int32(uint32(eP)>>(uint(Jp)%32))
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(Jq&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+7)) = uint8(VM)
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>22)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(VN)
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(Jo)%32))&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(VO)
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jq)>>12)&ax)+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+5)) = uint8(VP)
	dt = v + 408
v:
	m.G0 = o + 16
	if dt == 0 {
		A = p
		goto b
	}
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if VQ == 42 {
		goto sv
	}
sw:
	m.StepsLeft = b - 1
	eQ = Fn26283(m, dt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn9571(m, eQ&-8+24)
	a = m.M
	b = m.StepsLeft
	VS = m.ExcPending
	if VS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 94489280513
	Jr = eR + 16
	if eQ != 0 {
		goto sx
	}
sy:
	VT = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+Jr))) = uint8(VT)
	A = eR
	goto b
z:
	goto sc
w:
	dt = 0
	goto v
sd:
	sN = l1 + 1
	sO = 0
	sP = p
	sM = sN
	kk = sO
	kl = sP
sz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kk != 24 {
		goto sA
	}
	if kl == 0 {
		goto w
	}
	Hk = 0
	sS = l1 + 5
	sT = Hk
	sV = Hk
	sR = sS
	km = sT
	sU = sV
sB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if km != 24 {
		goto sC
	}
	sX = kc
sD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ty = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	if Ty != 0 {
		goto sE
	}
	Uj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+284)) = uint8(Uj)
	Wj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(s)+276)) = Wj
	Uk = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+285)) = uint8(Uk)
	ky = sU
	dp = kl
	J = v + 417
	goto sm
sA:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(sM))))
	if 96 < uint32(sQ) {
		goto sF
	}
	Hg = 11
sG:
	Hh = base.I32_extend8_s(sQ)
	if Hh <= 64 {
		goto sH
	}
	Hi = Hg
sI:
	Hj = (Hi + sQ) & 63
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(Hj)+uint32(_consts[116]))))
	if Tw != Hh {
		goto w
	}
	sN = sM + 1
	sO = kk + 6
	sP = int32(int64(Hj<<(uint(kk)%32)) | int64(kl))
	sM = sN
	kk = sO
	kl = sP
	goto sz
sF:
	Hg = 5
	goto sG
sH:
	Hi = 18
	goto sI
sC:
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(sR))))
	if 96 < uint32(sW) {
		goto sJ
	}
	Hl = 11
sK:
	Hm = base.I32_extend8_s(sW)
	if Hm <= 64 {
		goto sL
	}
	Hn = Hl
sM:
	Ho = (Hn + sW) & 63
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+uint32(_consts[116]))))
	if Tx != Hm {
		goto w
	}
	sS = sR + 1
	sT = km + 6
	sV = int32(int64(Ho<<(uint(km)%32)) | int64(sU))
	sR = sS
	km = sT
	sU = sV
	goto sB
sJ:
	Hl = 5
	goto sK
sL:
	Hn = 18
	goto sM
bI:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	If = 8
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	Ih = 16
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	Ij = 24
	ta = Id | (Ie<<(uint(If)%32) | Ig<<(uint(Ih)%32) | Ii<<(uint(Ij)%32))
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	In = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	tb = Ik | (Il<<(uint(If)%32) | Im<<(uint(Ih)%32) | In<<(uint(Ij)%32))
	if ta|tb == 0 {
		goto bJ
	}
	Ul = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if tb != Ul {
		goto bJ
	}
	Um = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ta == Um {
		goto bK
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(s)+272)) = ta
	*(*int32)(unsafe.Add(a, uint32(s)+268)) = tb
	bk = 1
	bl = 508
	Io = Id << (uint(bk) % 32) & bl
	Un = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[19])))
	Ip = Ie << (uint(bk) % 32) & bl
	Uo = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[20])))
	Iq = Ig << (uint(bk) % 32) & bl
	Up = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[21])))
	Ir = Ii << (uint(bk) % 32) & bl
	Uq = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[22])))
	Is = Ik << (uint(bk) % 32) & bl
	Ur = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[23])))
	It = Il << (uint(bk) % 32) & bl
	Us = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[24])))
	Iu = Im << (uint(bk) % 32) & bl
	Ut = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[25])))
	Iv = In << (uint(bk) % 32) & bl
	Uu = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[26])))
	Iw = Un | (Uo | (Up | (Uq | (Ur | (Us | (Ut | Uu))))))
	Uv = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[27])))
	Uw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[28])))
	Ux = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[29])))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[30])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[31])))
	UA = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[32])))
	UB = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[33])))
	UC = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[34])))
	Ix = Uv | (Uw | (Ux | (Uy | (Uz | (UA | (UB | UC))))))
	ks = -16
	kt = v + 208
	ku = v + 396
	Iy = 0
sN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ks == 0 {
		goto bK
	}
	Iz = -64
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[35]))))
	kv = Iy + UD
	IA = 28 - kv
	kw = int32(int64(int32(uint32(Ix)>>(uint(IA)%32))) | int64(Ix<<(uint(kv)%32)))
	IB = 12
	dn = 508
	IC = int32(uint32(kw)>>(uint(IB)%32)) & dn
	UE = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[36])))
	ID = 19
	IE = int32(uint32(kw)>>(uint(ID)%32)) & dn
	UF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[37])))
	IF = 5
	IG = int32(uint32(kw)>>(uint(IF)%32)) & dn
	UG = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[38])))
	IH = 127
	II = 2
	IJ = kw & IH << (uint(II) % 32)
	UH = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[39])))
	kx = int32(int64(Iw<<(uint(kv)%32)) | int64(int32(uint32(Iw)>>(uint(IA)%32))))
	IK = int32(uint32(kx)>>(uint(ID)%32)) & dn
	UI = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[40])))
	IL = int32(uint32(kx)>>(uint(IB)%32)) & dn
	UJ = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[41])))
	IM = int32(uint32(kx)>>(uint(IF)%32)) & dn
	UK = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[42])))
	IN = kx & IH << (uint(II) % 32)
	UL = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[43])))
	IO = UE | UF | UG | UH | UI | UJ | UK | UL
	*(*int32)(unsafe.Add(a, uint32(kt+Iz))) = IO
	*(*int32)(unsafe.Add(a, uint32(ku+Iz))) = IO
	UM = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[44])))
	UN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[45])))
	UO = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[46])))
	UP = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[47])))
	UQ = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[48])))
	UR = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[49])))
	US = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[50])))
	UT = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[51])))
	IP = UM | (UN | (UO | (UP | (UQ | (UR | (US | UT))))))
	*(*int32)(unsafe.Add(a, uint32(kt))) = IP
	*(*int32)(unsafe.Add(a, uint32(ku))) = IP
	IQ = 4
	ks = ks + 1
	kt = kt + IQ
	ku = ku - IQ
	Iy = kv
	goto sN
sE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ca
	Tz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Tz != ca {
		goto sO
	}
sP:
	Hr = *(*int32)(unsafe.Add(a, uint32(o)))
	kn = 16711935
	s2 = 8
	Hs = 24
	ko = base.I32_rotr(Hr&kn, s2) | base.I32_rotr(Hr, Hs)&kn
	Ht = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kp = base.I32_rotr(Ht&kn, s2) | base.I32_rotr(Ht, Hs)&kn
	Hu = 255
	Hv = 2
	Hw = kp & Hu << (uint(Hv) % 32)
	TA = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[84])))
	Hx = 6
	dk = 1020
	Hy = int32(uint32(kp)>>(uint(Hx)%32)) & dk
	TB = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[85])))
	Hz = 14
	HA = int32(uint32(kp)>>(uint(Hz)%32)) & dk
	TC = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[86])))
	HB = 22
	HC = int32(uint32(kp)>>(uint(HB)%32)) & dk
	TD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[87])))
	HD = ko & Hu << (uint(Hv) % 32)
	TE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[88])))
	HE = int32(uint32(ko)>>(uint(Hx)%32)) & dk
	TF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[89])))
	HF = int32(uint32(ko)>>(uint(Hz)%32)) & dk
	TG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[90])))
	HG = int32(uint32(ko)>>(uint(HB)%32)) & dk
	TH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[91])))
	TI = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[92])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[93])))
	TK = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[94])))
	TL = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[95])))
	TM = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[96])))
	TN = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[97])))
	TO = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[98])))
	TP = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[99])))
	TQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dl = TI | (TJ | (TK | (TL | (TM | (TN | (TO | TP))))))
	HH = s
	dm = TA | (TB | (TC | (TD | (TE | (TF | (TG | TH))))))
	s3 = 1
sQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s3 != 0 {
		goto sR
	}
	HT = 2
	bj = 1020
	HU = dm << (uint(HT) % 32) & bj
	T1 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[100])))
	HV = 6
	HW = int32(uint32(dm)>>(uint(HV)%32)) & bj
	T2 = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[101])))
	HX = 14
	HY = int32(uint32(dm)>>(uint(HX)%32)) & bj
	T3 = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[102])))
	HZ = 22
	H0 = int32(uint32(dm)>>(uint(HZ)%32)) & bj
	T4 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[103])))
	H1 = dl << (uint(HT) % 32) & bj
	T5 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[104])))
	H2 = int32(uint32(dl)>>(uint(HV)%32)) & bj
	T6 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[105])))
	H3 = int32(uint32(dl)>>(uint(HX)%32)) & bj
	T7 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[106])))
	H4 = int32(uint32(dl)>>(uint(HZ)%32)) & bj
	T8 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = T1 | (T2 | (T3 | (T4 | (T5 | (T6 | (T7 | T8))))))
	T9 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[108])))
	Ua = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[109])))
	Ub = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[110])))
	Uc = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[111])))
	Ud = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[112])))
	Ue = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[113])))
	Uf = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[114])))
	Ug = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(o+s2))) = T9 | (Ua | (Ub | (Uc | (Ud | (Ue | (Uf | Ug))))))
	H5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	kr = 16711935
	H6 = 8
	H7 = 24
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_rotr(H5&kr, H6) | base.I32_rotr(H5, H7)&kr
	H8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = base.I32_rotr(H8&kr, H6) | base.I32_rotr(H8, H7)&kr
	eN = ca
sS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H9 = sX + eN
	if 7 < uint32(eN) {
		goto bI
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(H9))))
	if Ia == 0 {
		goto bI
	}
	Ib = eN + o
	Uh = int32(*(*uint8)(unsafe.Add(a, uint32(Ib))))
	Ic = 1
	Ui = Uh ^ Ia<<(uint(Ic)%32)
	*(*uint8)(unsafe.Add(a, uint32(Ib))) = uint8(Ui)
	eN = eN + Ic
	goto sS
sO:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ca
	sY = 8388608
	sZ = 24
	s0 = 1
	s1 = ca
sT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = s1
		goto sP
	}
	if ca&s0 != 0 {
		goto sU
	}
	Hp = 0
sV:
	Hq = 1
	sY = int32(uint32(sY) >> (uint(Hq) % 32))
	sZ = sZ - 1
	s0 = s0 << (uint(Hq) % 32)
	s1 = Hp | s1
	goto sT
sU:
	Hp = sY
	goto sV
sR:
	s5 = dl
	s6 = 0
	s8 = HH
	s9 = dm
	s4 = s5
	eM = s6
	s7 = s8
	N = s9
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM != 64 {
		HI = 4032
		HJ = 16515072
		HK = 258048
		HL = int32(uint32(N)>>15)&63 | (int32(uint32(N)>>13)&HI | (base.I32_rotl(N, int32(23))&HJ | int32(uint32(N)>>11)&HK))
		TR = *(*int32)(unsafe.Add(a, uint32(eM+(v+144))))
		HM = N<<1&62 | (N<<3&HI | (N<<7&HJ | (N<<5&HK | int32(uint32(N)>>31))))
		HN = (HL ^ HM) & TQ
		HO = HL ^ TR ^ HN
		HP = 4095
		TS = int32(*(*uint8)(unsafe.Add(a, uint32(HO&HP)+uint32(_consts[117]))))
		kq = 2
		TT = *(*int32)(unsafe.Add(a, uint32(TS<<(uint(kq)%32))+uint32(_consts[118])))
		HQ = 12
		TU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HO)>>(uint(HQ)%32)))+uint32(_consts[119]))))
		TV = *(*int32)(unsafe.Add(a, uint32(TU<<(uint(kq)%32))+uint32(_consts[120])))
		TW = *(*int32)(unsafe.Add(a, uint32(eM+(v+208))))
		HR = HM ^ TW ^ HN
		TX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HR)>>(uint(HQ)%32)))+uint32(_consts[121]))))
		TY = *(*int32)(unsafe.Add(a, uint32(TX<<(uint(kq)%32))+uint32(_consts[122])))
		TZ = int32(*(*uint8)(unsafe.Add(a, uint32(HR&HP)+uint32(_consts[123]))))
		T0 = *(*int32)(unsafe.Add(a, uint32(TZ<<(uint(kq)%32))+uint32(_consts[124])))
		HS = s4 ^ (TT | TV | TY | T0)
		s5 = N
		s6 = eM + 4
		s8 = HS
		s9 = HS
		s4 = s5
		eM = s6
		s7 = s8
		N = s9
		goto sW
	}
	dl = s7
	HH = s7
	dm = s4
	s3 = s3 - 1
	goto sQ
sX:
	sX = H9
	goto sD
bK:
	goto sX
se:
	IR = 5
	goto sf
sg:
	IS = 18
	goto sh
si:
	IT = 5
	goto sj
sk:
	IU = 18
	goto sl
sn:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ky
	tc = 8388608
	td = 24
	te = 1
	tf = 0
sY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if td == 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+4)) = tf
		goto so
	}
	if ky&te != 0 {
		goto sZ
	}
	IV = 0
s0:
	IW = 1
	tc = int32(uint32(tc) >> (uint(IW) % 32))
	td = td - 1
	te = te << (uint(IW) % 32)
	tf = IV | tf
	goto sY
sZ:
	IV = tc
	goto s0
sp:
	IY = 76
	goto sq
sr:
	IZ = 12
	goto ss
su:
	tj = dq
	tk = 0
	tm = I0
	tn = dr
	ti = tj
	eO = tk
	tl = tm
	O = tn
s1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO != 64 {
		I1 = 4032
		I2 = 16515072
		I3 = 258048
		I4 = int32(uint32(O)>>15)&63 | (int32(uint32(O)>>13)&I1 | (base.I32_rotl(O, int32(23))&I2 | int32(uint32(O)>>11)&I3))
		Ve = *(*int32)(unsafe.Add(a, uint32(eO+(s+IZ))))
		I5 = O<<1&62 | (O<<3&I1 | (O<<7&I2 | (O<<5&I3 | int32(uint32(O)>>31))))
		I6 = (I4 ^ I5) & Vd
		I7 = I4 ^ Ve ^ I6
		I8 = 4095
		Vf = int32(*(*uint8)(unsafe.Add(a, uint32(I7&I8)+uint32(_consts[117]))))
		kz = 2
		Vg = *(*int32)(unsafe.Add(a, uint32(Vf<<(uint(kz)%32))+uint32(_consts[118])))
		I9 = 12
		Vh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I7)>>(uint(I9)%32)))+uint32(_consts[119]))))
		Vi = *(*int32)(unsafe.Add(a, uint32(Vh<<(uint(kz)%32))+uint32(_consts[120])))
		Vj = *(*int32)(unsafe.Add(a, uint32(eO+(s+IY))))
		Ja = I5 ^ Vj ^ I6
		Vk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ja)>>(uint(I9)%32)))+uint32(_consts[121]))))
		Vl = *(*int32)(unsafe.Add(a, uint32(Vk<<(uint(kz)%32))+uint32(_consts[122])))
		Vm = int32(*(*uint8)(unsafe.Add(a, uint32(Ja&I8)+uint32(_consts[123]))))
		Vn = *(*int32)(unsafe.Add(a, uint32(Vm<<(uint(kz)%32))+uint32(_consts[124])))
		Jb = ti ^ (Vg | Vi | Vl | Vn)
		tj = O
		tk = eO + 4
		tm = Jb
		tn = Jb
		ti = tj
		eO = tk
		tl = tm
		O = tn
		goto s1
	}
	dq = tl
	I0 = tl
	dr = ti
	th = th - 1
	goto st
sv:
	VR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if VR == 48 {
		A = p
		goto b
	}
	goto sw
sx:
	base.MemoryCopy(m, Jr, dt, eQ)
	goto sy
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, rf, c, rg, aH, dc, hI, rh, bK, ri, bL, dd, de, hJ, rj, df int32
	var rk, hK, hL, hM, rl, dg, hN, rm, rn, d, ro, dh, hO, hP, hQ, di int32
	var dj, dk, dl, rp, rq, hR, hS, dm, hT, rr, hU, hV, hW, hX, dn, do int32
	var dp, dq, rs, rt, hY, hZ, dr, ru, h0, h1, rv, rw, h2, rx, ry, rz int32
	var bM, rA, ai, rB, rC, rD, rE, h3, rF, rG, rH, h4, rI, h5, rJ, ds int32
	var h6, h7, rK, rL, h8, rM, rN, rO, dt, rP, rQ, aI, h9, rR, ia, ib int32
	var du, dv, dw, dx, rS, rT, ic, id, dy, ie, rU, bN, rV, C, rW, ig int32
	var ih, rX, rY, ii, rZ, r0, r1, bO, r2, N, r3, r4, dz, r5, ij, ik int32
	var il, r6, t, aJ, aK, im, in, r7, io, ip, iq, r8, ir, r9, sa, is int32
	var sb, it, sc, dA, dB, dC, dD, D, bP, bQ, bR, sd, iu, iv, se, sf int32
	var iw, sg, sh, si, aL, ix, iy, iz, iA, iB, sj, sk, sl, iC, sm, iD int32
	var O, iE, bS, j, aj, sn, iF, iG, E, so, sp, sq, iH, sr, bT, ss int32
	var st, iI, su, iJ, sv, iK, sw, sx, sy, iL, iM, iN, sz, sA, iO, sB int32
	var sC, sD, iP, bU, sE, sF, iQ, iR, sG, iS, iT, sH, sI, dE, dF, iU int32
	var dG, sJ, dH, sK, sL, iV, sM, iW, iX, bV, iY, iZ, dI, bW, sN, sO int32
	var sP, i0, sQ, i1, i2, i3, i4, bX, sR, sS, sT, sU, i5, sV, dJ, sW int32
	var i6, dK, i7, bY, i8, i9, sX, ja, jb, bZ, jc, aM, sY, sZ, s0, jd int32
	var s1, je, jf, jg, dL, s2, s3, s4, jh, s5, ji, dM, jj, s6, jk, jl int32
	var s7, s8, jm, s9, ta, tb, aN, tc, dN, td, te, tf, dO, b0, tg, th int32
	var ti, tj, jn, tk, tl, tm, dP, jo, dQ, tn, dR, to, tp, jp, tq, jq int32
	var jr, dS, tr, js, ts, tt, jt, tu, ju, tv, jv, tw, dT, tx, ty, tz int32
	var jw, aO, P, tA, tB, jx, tC, tD, tE, jy, jz, tF, jA, tG, tH, tI int32
	var tJ, jB, tK, tL, tM, jC, tN, f, jD, jE, jF, jG, tO, tP, u, jH int32
	var tQ, tR, aP, tS, jI, jJ, tT, tU, jK, tV, tW, tX, aQ, tY, tZ, t0 int32
	var t1, v, jL, jM, t2, t3, jN, t4, t5, t6, b1, t7, b2, ak, dU, dV int32
	var jO, jP, jQ, dW, jR, jS, t8, dX, jT, dY, t9, dZ, ua, ub, jU, uc int32
	var d0, jV, jW, jX, jY, b3, ud, ue, uf, ug, jZ, uh, X, d1, j0, d2 int32
	var ui, d3, uj, uk, j1, ul, j2, j3, j4, d4, Y, b4, d5, b5, um, un int32
	var uo, j5, up, j6, j7, d6, b6, b7, uq, ur, us, j8, ut, j9, ka, kb int32
	var b8, uu, uv, uw, ux, kc, uy, b9, d7, uz, al, uA, uB, uC, uD, kd int32
	var uE, ke, kf, d8, ca, uF, uG, uH, kg, uI, kh, ki, kj, cb, kk, kl int32
	var km, kn, uJ, uK, ko, uL, uM, uN, aR, aS, kp, d9, uO, ea, uP, uQ int32
	var kq, uR, kr, ks, kt, ku, uS, uT, uU, uV, uW, uX, eb, kv, ec, uY int32
	var ed, uZ, u0, kw, u1, kx, ky, kz, u2, u3, ee, kA, ef, u4, eg, u5 int32
	var u6, kB, u7, eh, kC, kD, ei, kE, u8, kF, kG, u9, va, kH, vb, vc int32
	var vd, aT, kI, ve, ej, vf, vg, vh, cc, ek, Q, vi, kJ, cd, kK, el int32
	var vj, em, vk, vl, kL, vm, ce, kM, kN, kO, kP, en, vn, vo, vp, kQ int32
	var vq, kR, kS, vr, kT, kU, eo, vs, kV, cf, vt, aU, vu, vv, kW, vw int32
	var kX, vx, vy, vz, i, kY, kZ, ep, o, vA, vB, am, aV, vC, k0, vD int32
	var k1, vE, an, aW, vF, k2, vG, eq, q, e, aX, vH, vI, k3, k4, w int32
	var vJ, vK, er, es, k5, aY, et, aZ, k6, vL, ao, vM, cg, eu, vN, vO int32
	var k7, k8, x, vP, vQ, ev, ew, k9, a0, ex, a1, la, vR, ap, vS, ch int32
	var ey, vT, vU, lb, lc, y, vV, vW, ez, eA, ld, a2, eB, a3, le, vX int32
	var aq, vY, ci, eC, vZ, v0, lf, lg, z, v1, v2, eD, eE, lh, a4, eF int32
	var a5, li, v3, ar, v4, cj, eG, v5, v6, lj, lk, A, v7, v8, eH, eI int32
	var ll, a6, eJ, a7, lm, v9, as, wa, ck, eK, wb, wc, wd, we, F, ln int32
	var at, lo, wf, wg, eL, lp, au, lq, wh, wi, lr, eM, ls, av, lt, wj int32
	var wk, lu, eN, lv, aw, lw, wl, wm, lx, eO, ly, ax, lz, wn, wo, lA int32
	var eP, lB, ay, lC, wp, wq, lD, eQ, lE, az, lF, wr, ws, lG, R, aA int32
	var wt, lH, a8, cl, lI, lJ, cm, eR, eS, lK, eT, eU, lL, lM, lN, lO int32
	var wu, wv, lP, eV, eW, lQ, ww, wx, wy, r, G, B, wz, wA, lR, wB int32
	var lS, Z, aa, wC, wD, eX, wE, cn, eY, lT, eZ, wF, e0, wG, wH, lU int32
	var wI, lV, lW, lX, lY, wJ, wK, e1, wL, e2, wM, e3, wN, wO, wP, lZ int32
	var e4, wQ, l8, l9, e5, wR, co, e6, ma, e7, wS, e8, wT, wU, mb, wV int32
	var mc, md, me, mf, wW, wX, mg, e9, wY, fa, s, H, wZ, w0, w1, a9 int32
	var w2, w3, ab, w4, mh, mi, mj, mk, w5, w6, w7, fb, fc, fd, w8, cp int32
	var w9, ba, xa, fe, ml, ff, mm, fg, xb, xc, mn, xd, xe, cq, mo, mp int32
	var cr, fh, fi, bb, xf, xg, mq, xh, mr, ms, mt, mu, fj, xi, xj, xk int32
	var mv, xl, mw, mx, xm, xn, xo, bc, xp, xq, my, xr, S, p, xs, fk int32
	var mz, fl, xt, fm, xu, xv, mA, xw, mB, mC, mD, mE, xx, xy, xz, xA int32
	var xB, fn, mF, fo, xC, fp, xD, xE, mG, xF, mH, mI, mJ, xG, xH, fq int32
	var mK, fr, xI, fs, xJ, xK, mL, xL, cs, mM, mN, mO, xM, xN, mP, mQ int32
	var ft, ct, xO, xP, xQ, mR, xR, mS, mT, mU, bd, cu, cv, xS, xT, xU int32
	var xV, mV, xW, fu, xX, mW, cw, fv, mX, mY, mZ, xY, m0, m1, cx, m2 int32
	var fw, xZ, x0, x1, m3, x2, m4, m5, m6, be, m7, fx, x3, x4, x5, m8 int32
	var x6, m9, na, x7, x8, fy, nb, fz, x9, fA, ya, yb, nc, yc, fB, nd int32
	var ne, fC, yd, nf, ng, ye, yf, nh, yg, yh, yi, cy, yj, ni, fD, yk int32
	var fE, nj, fF, yl, fG, ym, yn, nk, yo, fH, nl, nm, nn, yp, yq, fI int32
	var no, fJ, yr, fK, ys, yt, np, yu, nq, nr, ns, yv, yw, nt, fL, nu int32
	var nv, yx, yy, nw, yz, yA, yB, bf, yC, yD, yE, fM, nx, fN, yF, fO int32
	var yG, yH, ny, yI, nz, nA, bg, nB, nC, yJ, yK, cz, fP, nD, nE, nF int32
	var yL, nG, nH, cA, nI, bh, yM, yN, yO, nJ, yP, nK, nL, nM, fQ, yQ int32
	var yR, yS, nN, yT, nO, nP, yU, nQ, yV, cB, nR, cC, nS, fR, yW, fS int32
	var yX, yY, nT, yZ, cD, nU, nV, nW, fT, y0, y1, y2, nX, y3, nY, nZ int32
	var y4, y5, y6, fU, n0, n1, n2, y7, y8, n3, y9, za, zb, aB, zc, zd int32
	var ze, n4, cE, n5, fV, zf, fW, zg, zh, n6, zi, n7, n8, bi, n9, oa int32
	var zj, zk, cF, fX, ob, oc, od, zl, oe, of, cG, og, bj, zm, zn, zo int32
	var oh, zp, oi, oj, ok, fY, zq, zr, zs, ol, zt, om, on, zu, oo, bk int32
	var op, fZ, zv, f0, zw, zx, oq, zy, or, os, f1, ot, zz, zA, cH, ou int32
	var f2, zB, f3, zC, zD, ov, zE, ow, cI, ox, zF, oy, oz, f4, cJ, zG int32
	var zH, zI, oA, zJ, oB, oC, oD, f5, oE, f6, zK, f7, zL, zM, oF, zN int32
	var oG, oH, oI, zO, cK, oJ, zP, zQ, zR, zS, zT, I, zU, zV, oK, zW int32
	var zX, f8, zY, f9, cL, ga, oL, oM, oN, zZ, oO, oP, oQ, oR, oS, gb int32
	var oT, oU, oV, oW, z0, oX, gc, oY, cM, oZ, o0, z1, z2, o1, z3, z4 int32
	var z5, gd, z6, z7, ge, gf, z8, z9, o2, Aa, Ab, o3, o4, o5, gg, bl int32
	var gh, bm, gi, o6, Ac, Ad, gj, o7, o8, o9, gk, gl, Ae, Af, Ag, Ah int32
	var gm, gn, cN, gp, pa, pb, pc, Ai, pd, pe, pf, pg, ph, gq, pi, pj int32
	var pk, pl, Aj, pm, gr, pn, bn, po, cO, Ak, pp, gs, Al, Am, pq, An int32
	var Ao, pr, Ap, gt, gu, bo, cP, ps, Aq, gv, Ar, pt, gw, As, At, Au int32
	var Av, T, bp, Aw, pu, Ax, Ay, Az, AA, bq, AB, AC, AD, pv, k, AE int32
	var gx, AF, AG, AH, pw, AI, AJ, AK, AL, AM, px, AN, ac, cQ, br, py int32
	var cR, AO, cS, gy, pz, gz, AP, gA, AQ, AR, pA, AS, pB, pC, pD, AT int32
	var J, AU, pE, AV, AW, AX, AY, AZ, pF, pG, A0, cT, A1, A2, A3, pH int32
	var A4, l, pI, pJ, pK, gB, bs, gC, bt, gD, pL, A5, A6, gE, pM, pN int32
	var pO, gF, gG, A7, A8, A9, pP, pQ, gH, bu, gI, bv, gJ, pR, Ba, Bb int32
	var gK, pS, pT, pU, gL, gM, Bc, Bd, Be, pV, pW, gN, bw, gO, bx, gP int32
	var pX, Bf, Bg, gQ, pY, pZ, p0, gR, gS, Bh, Bi, Bj, p1, p2, gT, by int32
	var gU, bz, gV, p3, Bk, Bl, gW, p4, p5, p6, gX, gY, Bm, Bn, Bo, Bp int32
	var p7, bA, Bq, gZ, p8, Br, Bs, Bt, Bu, Bv, Bw, g0, Bx, By, Bz, p9 int32
	var BA, BB, BC, BD, BE, qa, BF, cU, cV, cW, BG, BH, BI, qb, BJ, BK int32
	var BL, BM, BN, g1, U, BO, K, BP, BQ, BR, g2, g3, aC, BS, qc, qd int32
	var qe, g4, g5, g6, g7, BT, BU, qf, qg, g8, g9, ha, aD, BV, qh, qi int32
	var qj, hb, hc, hd, he, BW, BX, qk, ql, hf, qm, hg, qn, qo, qp, L int32
	var BY, bB, qq, qr, hh, bC, hi, bD, hj, qs, BZ, B0, hk, qt, qu, qv int32
	var hl, hm, B1, B2, B3, qw, qx, hn, bE, ho, bF, hp, qy, B4, B5, hq int32
	var qz, qA, qB, hr, hs, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg int32
	var Ch, Ci, qC, ht, qD, Cj, Ck, Cl, Cm, hu, hv, Cn, Co, qE, Cp, Cq int32
	var qF, Cr, V, g, ad, ae, af, bG, Cs, Ct, qG, Cu, bH, Cv, Cw, qH int32
	var Cx, Cy, qI, Cz, CA, hw, CB, qJ, CC, qK, qL, CD, qM, qN, CE, CF int32
	var cX, CG, CH, CI, CJ, bI, hx, qO, qP, qQ, hy, cY, qR, qS, hz, cZ int32
	var qT, qU, qV, hA, c0, qW, W, ag, bJ, ah, CK, c1, c2, hB, hC, qX int32
	var hD, qY, qZ, hE, c3, c4, c5, aE, aF, aG, c6, c7, q0, q1, hF, q2 int32
	var q3, q4, c8, c9, CL, CM, q5, CN, q6, q7, da, CO, CP, hG, q8, CQ int32
	var CR, CS, hH, q9, CT, n int32
	var ra, CU, CV, rb, rc, CW, rd, CX, CY, CZ, C0, C1, C2, C3, C4, C5 int64
	var C6, C7 int64
	var C8, C9, db, Da, Db, re float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sp, sK, sO, sS, sZ, s3, tl, to, ty, tL, ua, ue, uj, un, ur, uv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uB, uG, uP, uZ, u5, vk, vo, wG, wN, wT, xb, xf, xj, xu, xD, xJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xP, xT, x0, x4, ya, ym, ys, yG, yN, yR, yX, y1, zg, zn, zr, zw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zC, zH, zL, zP, Az, AL, AQ, AV, A2, Br, Bt, Bv, BA, BD, BJ, Cp
	_, _ = CH, CM
	h = 0
	ra = 0
	rf = m.G0
	c = rf - 1440
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1416)) = ra
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+1232)) = ra
	if l5 <= h {
		goto bo
	}
	aH = 0
	if l4 == aH {
		bK = aH
		goto t
	}
	m.StepsLeft = b - 1
	dc = Fn9469(m, l4, 8568352, 8484368)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		bK = aH
		goto t
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+8)))
	if hI == 1 {
		bK = aH
		goto t
	}
	if hI != 6 {
		bL = aH
		goto bp
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	bK = rh
t:
	m.StepsLeft = b - 1
	ri = Fn8471(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = ri
bp:
	if bL == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	rn = Fn26283(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn8473(m, bL, l1, rn)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if d == 0 {
		n = h
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	hO = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	if hO == 4 {
		goto br
	}
	hU = dh
	hV = hO
bs:
	if hV == 5 {
		goto bt
	}
bu:
	if l4 == 0 {
		goto u
	}
	ru = *(*int32)(unsafe.Add(a, uint32(l0)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ru)+20))
	h1 = 8390032
	rv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rw = Fn26283(m, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h2 = Fn11430(m, rv, h0, rw)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bv
	}
	rx = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.StepsLeft = b - 1
	ry = Fn26283(m, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rz = Fn11430(m, rx, h1, ry)
	a = m.M
	b = m.StepsLeft
	bM = rz
bw:
	if bM == 0 {
		goto u
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+8)))
	if rA != 6 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bM)))
	rB = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if rB != 0 {
		goto bx
	}
u:
	m.StepsLeft = b - 1
	Fn8474(m, d)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rD = Fn9465(m, l1, l2, 8, 0, l4)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	n = rD
b:
	m.G0 = c + 1440
	m.StepsLeft = b
	return n
bo:
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 65, 8658455, 0)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg == 0 {
		n = h
		goto b
	}
a:
	m.StepsLeft = b
	return 0
bq:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[125]))
	if de == dd {
		dg = dd
		goto S
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if rj == 1 {
		hM = hJ
		goto T
	}
	m.StepsLeft = b - 1
	df = Fn10190(m, de)
	a = m.M
	b = m.StepsLeft
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	switch rk - 1 {
	case 0:
		hM = df
		goto T
	case 1:
		goto by
	default:
		dg = dd
	}
S:
	hN = dg
bz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	m.StepsLeft = b - 1
	Fn12112(m, 8584123, c)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	n = h
	goto b
T:
	rl = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	dg = rl + 16
	goto S
by:
	hK = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if hK != 0 {
		goto bA
	}
	hL = 8607164
bB:
	hN = hL
	goto bz
bA:
	hL = hK + 16
	goto bB
l:
	iL = 0
	if bS&base.B2i32(E != iL)&aj == iL {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if j != 0 {
		goto bD
	}
bE:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+1424)) = bU
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	if sE&64 != 0 {
		goto bF
	}
	sF = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = sF + 1
	iQ = 262
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+1432)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if iR != 0 {
		goto bH
	}
	iS = 0
bI:
	iT = c + 1424
	m.StepsLeft = b - 1
	Fn9470(m, iS, 8628118, 8714531, iT)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, iT)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	dE = 1
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dF == 0 {
		goto bK
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = iU + 8
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dG) < uint32(sJ) {
		iW = dF
		iX = iU
		bV = dG
		goto bL
	}
	dH = dG
bM:
	m.StepsLeft = b - 1
	sK = Fn11962(m, c+1392, dH, 0)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sM = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	iW = iV
	iX = sM
	bV = dH
bL:
	*(*int64)(unsafe.Add(a, uint32(iW+iX)+16)) = 2329560872202948419
	iY = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(iY)+12)) = bV
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	bW = dI + bV
	sN = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sN) <= uint32(bW) {
		goto bN
	}
	i1 = bV
	i2 = iY
bO:
	if dI != 0 {
		goto bP
	}
bQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(i4)+12)) = bW
	bX = bW + 1
	sR = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sR) <= uint32(bX) {
		goto bR
	}
	i5 = i4
bS:
	sV = 58
	*(*uint8)(unsafe.Add(a, uint32(i5+bX+15))) = uint8(sV)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(dJ)+12)) = bX
	sW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(i6)
	dK = c + 208
	i7 = i6
	bY = sW
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = 10
	i9 = base.I32_div_u_s(bY, i8)
	sX = bY - i9*i8 | 48
	*(*uint8)(unsafe.Add(a, uint32(dK+30))) = uint8(sX)
	ja = 1
	jb = dK - ja
	bZ = i7 + ja
	if 9 < uint32(bY) {
		dK = jb
		i7 = bZ
		bY = i9
		goto bT
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	aM = jc + bZ
	sY = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(sY) <= uint32(aM) {
		goto bU
	}
	je = jc
	jf = dJ
bV:
	if bZ != 0 {
		goto bW
	}
bX:
	jg = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(jg)+12)) = aM
	dL = aM + 11
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(s2) <= uint32(dL) {
		goto bY
	}
	ji = aM
	dM = jg
bZ:
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = dL
	jj = ji + dM
	s6 = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(jj)+23)) = s6
	CW = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(jj)+16)) = CW
	if j == 0 {
		goto f
	}
	jk = 8568352
	jl = 8561205
	s7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	s8 = Fn26283(m, jk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jm = Fn11430(m, s7, jk, s8)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto b0
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.StepsLeft = b - 1
	ta = Fn26283(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tb = Fn11430(m, s9, jl, ta)
	a = m.M
	b = m.StepsLeft
	aN = tb
b1:
	if aN == 0 {
		goto f
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	switch tc - 6 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
f:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if dP == 0 {
		goto b4
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = jo + 2
	tn = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	if uint32(dQ) < uint32(tn) {
		jq = dP
		jr = jo
		dS = dQ
		goto b5
	}
	dR = dQ
b6:
	m.StepsLeft = b - 1
	to = Fn11962(m, c+1392, dR, 0)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	jq = jp
	jr = tq
	dS = dR
b5:
	tr = 2573
	*(*uint16)(unsafe.Add(a, uint32(jq+jr)+16)) = uint16(tr)
	js = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	*(*int32)(unsafe.Add(a, uint32(js)+12)) = dS
	m.StepsLeft = b - 1
	ts = Fn9435(m, E, js+16, dS)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	tu = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	if ts == tu {
		goto b7
	}
	if dE != 0 {
		goto b8
	}
b9:
	dT = 0
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 60, 8389993, dT)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ty = Fn9425(m, E, 3)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if jw == 0 {
		f = dT
		goto v
	}
	aO = jw
	P = dT
ca:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if tA&64 != 0 {
		goto U
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aO)))
	jx = tB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn9523(m, aO)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
U:
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = 0
	if P == 0 {
		goto cb
	}
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	tD = Fn9440(m, P, c+208, 1023, 0)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if tD == 0 {
		goto W
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	switch jy - 10 {
	case 0, 3:
		goto W
	case 1, 2:
		goto V
	default:
	}
	if jy != 0 {
		goto V
	}
W:
	jz = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if jz != 0 {
		goto cc
	}
	jA = 0
cd:
	m.StepsLeft = b - 1
	tG = Fn9478(m, P, 57, 0)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if tG < 0 {
		goto X
	}
	m.StepsLeft = b - 1
	tI = Fn9479(m, P, 1)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	if tI < 0 {
		goto X
	}
	jC = P
ce:
	if dE != 0 {
		goto cf
	}
cg:
	f = jC
v:
	jD = 1
	jE = l6 & jD
	rd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1400)) = rd
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1408)) = jF
	*(*int64)(unsafe.Add(a, uint32(c)+1392)) = rd
	*(*uint8)(unsafe.Add(a, uint32(c)+1401)) = uint8(jD)
	if f == jF {
		goto ch
	}
	if l3&32 != 0 {
		goto ci
	}
	u = h
cj:
	jH = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = jH & -13
	m.StepsLeft = b - 1
	Fn9466(m, f, l4)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if j == 0 {
		X = l5
		goto g
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if tR != 0 {
		goto ck
	}
cl:
	if jE == 0 {
		v = l5
		goto w
	}
	jI = 8568352
	jJ = 8480980
	tT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tU = Fn26283(m, jI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jK = Fn11430(m, tT, jI, tU)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto cm
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.StepsLeft = b - 1
	tW = Fn26283(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tX = Fn11430(m, tV, jJ, tW)
	a = m.M
	b = m.StepsLeft
	aQ = tX
cn:
	if aQ == 0 {
		v = l5
		goto w
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if tY == 4 {
		goto co
	}
	m.StepsLeft = b - 1
	t0 = Fn11853(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	v = t0
w:
	jL = 8568352
	jM = 8758034
	t2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	t3 = Fn26283(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn11430(m, t2, jL, t3)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto cp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.StepsLeft = b - 1
	t5 = Fn26283(m, jM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t6 = Fn11430(m, t4, jM, t5)
	a = m.M
	b = m.StepsLeft
	b1 = t6
cq:
	if b1 == 0 {
		X = v
		goto g
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if t7 != 6 {
		X = v
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ak = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if ak == 0 {
		X = v
		goto g
	}
	if l6&6 != 2 {
		goto x
	}
	switch ak - 3 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
		X = v
	}
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if d1 == 0 {
		goto ct
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = j0 + 4
	ui = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d2) < uint32(ui) {
		j2 = d2
		j3 = d1
		j4 = j0
		goto cu
	}
	d3 = d2
cv:
	m.StepsLeft = b - 1
	uj = Fn11962(m, c+1232, d3, 0)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ul = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	j2 = d3
	j3 = j1
	j4 = ul
cu:
	*(*int32)(unsafe.Add(a, uint32(j3+j4)+16)) = 542393671
	d4 = X
	Y = j2
cw:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Y
	if iE != 0 {
		goto cx
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if d6 == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if b6 == 0 {
		goto Y
	}
	b7 = b6 + Y
	uq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uq) <= uint32(b7) {
		goto cy
	}
	j9 = Y
	ka = b4
cz:
	if b6 == 0 {
		b9 = b7
		goto Z
	}
	kb = 16
	base.MemoryCopy(m, j9+ka+kb, d6+kb, b6)
	b9 = b7
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(d7)+12)) = b9
	uz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uz == 0 {
		kl = d7
		goto cA
	}
	al = b9 + 1
	uA = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uA) <= uint32(al) {
		goto cB
	}
	kd = d7
cC:
	uE = 63
	*(*uint8)(unsafe.Add(a, uint32(kd+al+15))) = uint8(uE)
	ke = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ke)+12)) = al
	kf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	ca = d8 + al
	uF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uF) <= uint32(ca) {
		goto cD
	}
	kh = al
	ki = ke
cE:
	if d8 == 0 {
		cb = ca
		goto y
	}
	kj = 16
	base.MemoryCopy(m, kh+ki+kj, kf+kj, d8)
	cb = ca
y:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(kk)+12)) = cb
	kl = kk
cA:
	if j == 0 {
		ee = kl
		goto aa
	}
	km = 8568352
	kn = 8602645
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uK = Fn26283(m, km)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ko = Fn11430(m, uJ, km, uK)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto cF
	}
	uL = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.StepsLeft = b - 1
	uM = Fn26283(m, kn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn11430(m, uL, kn, uM)
	a = m.M
	b = m.StepsLeft
	aR = uN
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if aR != 0 {
		goto cH
	}
	if aS != 0 {
		ee = aS
		goto aa
	}
	eg = 11
cI:
	m.StepsLeft = b - 1
	u5 = Fn11962(m, c+1232, eg, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u7 = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	eh = kB
	kC = eg
	kD = u7
cJ:
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = kC
	ei = 0
	kE = eh + kD
	u8 = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(kE)+23)) = u8
	CX = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = CX
	if j == ei {
		Z = ei
		aa = ei
		goto z
	}
cK:
	kF = 8568352
	kG = 8561205
	u9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	va = Fn26283(m, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kH = Fn11430(m, u9, kF, va)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto cL
	}
	vb = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.StepsLeft = b - 1
	vc = Fn26283(m, kG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vd = Fn11430(m, vb, kG, vc)
	a = m.M
	b = m.StepsLeft
	aT = vd
cM:
	if aT == 0 {
		goto A
	}
	kI = 0
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	switch ve - 6 {
	case 0:
		goto cN
	case 1:
		goto cO
	default:
		Z = kI
		aa = kI
	}
z:
	wC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if wC == 0 {
		S = Z
		p = aa
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	wD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	eX = Fn7908(m, wD)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if eY != 0 {
		goto cP
	}
	e0 = cn
cQ:
	m.StepsLeft = b - 1
	wG = Fn11962(m, c+208, e0, 0)
	a = m.M
	b = m.StepsLeft
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wI = *(*int32)(unsafe.Add(a, uint32(lU)+12))
	lV = e0
	lW = lU
	lX = wI
cR:
	if cn != 0 {
		goto cS
	}
cT:
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wJ)+12)) = lV
	m.StepsLeft = b - 1
	Fn9523(m, eX)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e1 == 0 {
		goto cU
	}
	wL = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	e2 = wL + 1
	wM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e2) < uint32(wM) {
		lZ = e1
		e4 = e2
		goto cV
	}
	e3 = e2
cW:
	m.StepsLeft = b - 1
	wN = Fn11962(m, c+208, e3, 0)
	a = m.M
	b = m.StepsLeft
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	wP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	lZ = wP
	e4 = e3
cV:
	wQ = 58
	*(*uint8)(unsafe.Add(a, uint32(lZ+e4+15))) = uint8(wQ)
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = e4
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l9 != 0 {
		goto cX
	}
	e9 = l8
cY:
	wY = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(e9+wY)+16)) = uint8(fa)
	s = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if s == fa {
		fd = fa
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(wZ) <= uint32(H) {
		goto cZ
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w0&64 != 0 {
		goto ac
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if w1 != 1 {
		goto ac
	}
	m.StepsLeft = b - 1
	a9 = Fn9576(m, s, 1, H, 24)
	a = m.M
	b = m.StepsLeft
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = H
	w3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = w3 & -513
	fb = a9
	fc = H
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = fc
	fd = fb
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	cp = fd
c0:
	w9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	m.StepsLeft = b - 1
	ba = Fn7610(m, cp+16, w9)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fe == 0 {
		goto c1
	}
	ml = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = ml + 21
	mm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ff) < uint32(mm) {
		cq = fe
		mo = ml
		mp = mm
		cr = ff
		goto c2
	}
	fg = ff
c3:
	m.StepsLeft = b - 1
	xb = Fn11962(m, c+1232, fg, 0)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xd = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	xe = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	cq = mn
	mo = xd
	mp = xe
	cr = fg
c2:
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = cr
	fh = cq + mo
	CY = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(fh)+29)) = CY
	CZ = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(fh)+24)) = CZ
	C0 = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(fh)+16)) = C0
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bb = fi + cr
	if uint32(mp) <= uint32(bb) {
		goto c4
	}
	mr = cq
	ms = cr
c5:
	if fi != 0 {
		goto c6
	}
c7:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mu)+12)) = bb
	fj = bb + 2
	xi = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xi) <= uint32(fj) {
		goto c8
	}
	mw = mu
	mx = bb
c9:
	xm = 2573
	*(*uint16)(unsafe.Add(a, uint32(mw+mx)+16)) = uint16(xm)
	xn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xn)+12)) = fj
	if j == 0 {
		goto ae
	}
	xo = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xo == 0 {
		goto ae
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 3, bc, bc, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
ae:
	m.StepsLeft = b - 1
	Fn9523(m, cp)
	a = m.M
	b = m.StepsLeft
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if my&64 != 0 {
		S = Z
		p = aa
		goto m
	}
	if my&128 != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	Fn9523(m, ba)
	a = m.M
	b = m.StepsLeft
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	S = Z
	p = aa
m:
	if p&8 != 0 {
		goto af
	}
	xs = *(*int32)(unsafe.Add(a, _consts[133]))
	if xs == 0 {
		goto af
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fk == 0 {
		goto db
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = mz + 6
	xt = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fl) < uint32(xt) {
		mB = fk
		mC = fl
		mD = mz
		goto dc
	}
	fm = fl
dd:
	m.StepsLeft = b - 1
	xu = Fn11962(m, c+1232, fm, 0)
	a = m.M
	b = m.StepsLeft
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xw = *(*int32)(unsafe.Add(a, uint32(mA)+12))
	mB = mA
	mC = fm
	mD = xw
dc:
	mE = mB + mD
	xx = int32(*(*uint16)(unsafe.Add(a, _consts[134])))
	*(*uint16)(unsafe.Add(a, uint32(mE)+20)) = uint16(xx)
	xy = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(mE)+16)) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xz)+12)) = mC
	xA = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	Fn7909(m, c+1232, xA, 8621636)
	a = m.M
	b = m.StepsLeft
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fn == 0 {
		goto de
	}
	mF = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = mF + 2
	xC = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fo) < uint32(xC) {
		mH = fn
		mI = fo
		mJ = mF
		goto df
	}
	fp = fo
dg:
	m.StepsLeft = b - 1
	xD = Fn11962(m, c+1232, fp, 0)
	a = m.M
	b = m.StepsLeft
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xF = *(*int32)(unsafe.Add(a, uint32(mG)+12))
	mH = mG
	mI = fp
	mJ = xF
df:
	xG = 2573
	*(*uint16)(unsafe.Add(a, uint32(mH+mJ)+16)) = uint16(xG)
	xH = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xH)+12)) = mI
af:
	if p&2 == 0 {
		goto dh
	}
di:
	if p&64 == 0 {
		goto dj
	}
dk:
	if j == 0 {
		goto ag
	}
	nf = 8568352
	ng = 8450885
	ye = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yf = Fn26283(m, nf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nh = Fn11430(m, ye, nf, yf)
	a = m.M
	b = m.StepsLeft
	if nh == 0 {
		goto dl
	}
	yg = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = b - 1
	yh = Fn26283(m, ng)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yi = Fn11430(m, yg, ng, yh)
	a = m.M
	b = m.StepsLeft
	cy = yi
dm:
	if cy == 0 {
		goto ag
	}
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if yj == 6 {
		ni = cy
		goto dn
	}
ag:
	ni = 75583416
dn:
	if p&1 != 0 {
		goto B
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ni)))
	if fD == 0 {
		goto B
	}
	yk = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if yk == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fE == 0 {
		goto do
	}
	nj = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	fF = nj + 12
	yl = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fF) < uint32(yl) {
		fH = fE
		nl = fF
		nm = nj
		goto dp
	}
	fG = fF
dq:
	m.StepsLeft = b - 1
	ym = Fn11962(m, c+1232, fG, 0)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yo = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	fH = nk
	nl = fG
	nm = yo
dp:
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = nl
	nn = fH + nm
	yp = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(nn)+24)) = yp
	C3 = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(nn)+16)) = C3
	m.StepsLeft = b - 1
	Fn7909(m, c+1232, fD, 8450896)
	a = m.M
	b = m.StepsLeft
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fI == 0 {
		goto dr
	}
	no = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = no + 2
	yr = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fJ) < uint32(yr) {
		nq = fI
		nr = fJ
		ns = no
		goto ds
	}
	fK = fJ
dt:
	m.StepsLeft = b - 1
	ys = Fn11962(m, c+1232, fK, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yu = *(*int32)(unsafe.Add(a, uint32(np)+12))
	nq = np
	nr = fK
	ns = yu
ds:
	yv = 2573
	*(*uint16)(unsafe.Add(a, uint32(nq+ns)+16)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(yw)+12)) = nr
B:
	nt = l6 & 5
	if S != 0 {
		goto du
	}
	fU = p
dv:
	n0 = 0
	if base.B2i32(nt == n0)|base.B2i32(j == n0) != 0 {
		goto n
	}
	n1 = 8568352
	n2 = 8443294
	y7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	y8 = Fn26283(m, n1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n3 = Fn11430(m, y7, n1, y8)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto dw
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	za = Fn26283(m, n2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zb = Fn11430(m, y9, n2, za)
	a = m.M
	b = m.StepsLeft
	aB = zb
dx:
	if aB == 0 {
		goto n
	}
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if zc != 6 {
		goto n
	}
	zd = *(*int32)(unsafe.Add(a, uint32(aB)))
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+12))
	if ze == 0 {
		goto n
	}
	n4 = 16
	cE = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fU&n4 == 0 {
		goto dy
	}
	bk = cE
dz:
	if fU&32 == 0 {
		goto dA
	}
	cH = bk
dB:
	if cH == 0 {
		goto dC
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	f2 = ou + 2
	zB = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f2) < uint32(zB) {
		ow = ou
		cI = f2
		ox = cH
		goto dD
	}
	f3 = f2
dE:
	m.StepsLeft = b - 1
	zC = Fn11962(m, c+1232, f3, 0)
	a = m.M
	b = m.StepsLeft
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zE = *(*int32)(unsafe.Add(a, uint32(ov)+12))
	ow = zE
	cI = f3
	ox = ov
dD:
	zF = 2573
	*(*uint16)(unsafe.Add(a, uint32(ow+ox)+16)) = uint16(zF)
	oy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oy)+12)) = cI
	oz = *(*int32)(unsafe.Add(a, uint32(aB)))
	f4 = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	cJ = f4 + cI
	zG = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zG) <= uint32(cJ) {
		goto dF
	}
	oB = cI
	oC = oy
dG:
	if f4 == 0 {
		cK = cJ
		goto ah
	}
	oD = 16
	base.MemoryCopy(m, oB+oC+oD, oz+oD, f4)
	cK = cJ
ah:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oJ)+12)) = cK
	m.StepsLeft = b - 1
	zP = Fn9435(m, f, oJ+16, cK)
	a = m.M
	b = m.StepsLeft
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if zR == 0 {
		goto dH
	}
dI:
	I = jH & 12
	m.StepsLeft = b - 1
	zU = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if zU != 0 {
		goto ai
	}
	oK = c + 1264
	m.StepsLeft = b - 1
	zW = Fn9440(m, f, oK, 127, c+204)
	a = m.M
	b = m.StepsLeft
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	if zW == 0 {
		goto ai
	}
	f8 = 0
	zY = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if 10 <= uint32(zY) {
		goto dJ
	}
	cM = f8
dK:
	if j == 0 {
		ge = f8
		goto aj
	}
	oZ = 8568352
	o0 = 8486720
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	z2 = Fn26283(m, oZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o1 = Fn11430(m, z1, oZ, z2)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto dL
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.StepsLeft = b - 1
	z4 = Fn26283(m, o0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z5 = Fn11430(m, z3, o0, z4)
	a = m.M
	b = m.StepsLeft
	gd = z5
dM:
	if gd == 0 {
		ge = f8
		goto aj
	}
	m.StepsLeft = b - 1
	z6 = Fn11880(m, gd)
	a = m.M
	b = m.StepsLeft
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	ge = z6
aj:
	gf = int32(uint32(l3&512)>>9) | ge
	if base.B2i32(cM == 101)|base.B2i32(99 < uint32(cM-100)) == 0 {
		goto C
	}
	bn = cM
dN:
	po = 200
	if uint32(bn-po) < uint32(po) {
		goto dO
	}
	cO = 403
	if bn == cO {
		goto dP
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(c)+204))
	pp = Ak
	gs = bn
dQ:
	if pp == 0 {
		goto dR
	}
dS:
	if j == 0 {
		goto ak
	}
	Am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Am == 0 {
		goto ak
	}
	pq = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 9, 2, c+1264, gs, pq, pq)
	a = m.M
	b = m.StepsLeft
	An = m.ExcPending
	if An != 0 {
		goto a
	}
ak:
	gt = gs
al:
	gu = gf
	bo = gt
am:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if cP == 0 {
		goto an
	}
	ps = c + 1264 + cP
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(ps-1))))
	if Aq != 10 {
		goto an
	}
	gv = cP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = gv
	if gv == 0 {
		goto dT
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(ps-2))))
	if Ar != 13 {
		T = gv
		goto D
	}
	pt = cP - 2
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = pt
	T = pt
D:
	m.StepsLeft = b - 1
	bp = Fn9571(m, T&-8+24)
	a = m.M
	b = m.StepsLeft
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	pu = bp + 16
	if T != 0 {
		goto dU
	}
dV:
	Ax = 0
	*(*uint8)(unsafe.Add(a, uint32(T+pu))) = uint8(Ax)
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bp
	Ay = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.StepsLeft = b - 1
	Az = Fn11482(m, Ay, c+208)
	a = m.M
	b = m.StepsLeft
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	bq = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	AB = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	if AB != 0 {
		J = bq
		goto o
	}
	if bq != 0 {
		goto dW
	}
dX:
	pv = 0
	m.StepsLeft = b - 1
	k = Fn9440(m, f, pv, pv, c+208)
	a = m.M
	b = m.StepsLeft
	AE = m.ExcPending
	if AE != 0 {
		goto a
	}
	if k == 0 {
		J = k
		goto o
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch gx - 10 {
	case 0:
		goto ap
	default:
	case 3:
		goto dY
	}
	AH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AH == 0 {
		goto dZ
	}
	pw = 0
d0:
	m.StepsLeft = b - 1
	AI = Fn7910(m, l0, f, l4, l3, c+1416, k, c+208, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	if AI != 0 {
		bq = k
		goto ao
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1400)))
	if AK&1 == 0 {
		goto d1
	}
	m.StepsLeft = b - 1
	AL = Fn9425(m, f, 3)
	a = m.M
	b = m.StepsLeft
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	cU = k
	cV = I
	cW = u
E:
	V = cU
	g = 0
	ad = d
	ae = cV
	af = cW
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if bG != 0 {
		goto d2
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+1236)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if bH != 0 {
		goto d4
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+1420)) = 0
	if V != 0 {
		goto d6
	}
d7:
	qI = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if qI != 0 {
		goto d8
	}
d9:
	m.StepsLeft = b - 1
	Fn8474(m, ad)
	a = m.M
	b = m.StepsLeft
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	if g != 0 {
		goto ea
	}
	hH = 0
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q9 == hH {
		n = hH
		goto b
	}
	m.StepsLeft = b - 1
	Fn9342(m, q9)
	a = m.M
	b = m.StepsLeft
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	n = hH
	goto b
eb:
	m.StepsLeft = b - 1
	Fn9523(m, O)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto l
i:
	m.StepsLeft = b - 1
	Fn8474(m, d)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	n = h
	goto b
ec:
	m.StepsLeft = b - 1
	Fn9523(m, D)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	goto i
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+1248)) = rc
	sn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iF = 0
	iG = c + 1240
	m.StepsLeft = b - 1
	E = Fn9477(m, O+16, sn, l3, 2, iF, iG, l4, c+1260, iF)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if E != 0 {
		goto ed
	}
ee:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	if iH != 0 {
		goto ef
	}
eg:
	iJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if iJ&64 != 0 {
		goto l
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	iK = sv - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = iK
	if iK != 0 {
		goto l
	}
	if iJ&128 == 0 {
		goto eb
	}
	m.StepsLeft = b - 1
	Fn26296(m, O)
	a = m.M
	b = m.StepsLeft
	goto l
eh:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if sj == 5 {
		goto ei
	}
	m.StepsLeft = b - 1
	C9 = Fn11865(m, aL)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	db = C9
ej:
	if base.F64_gt(db, float64(1.844674407370955e+13)) != 0 {
		goto ek
	}
	rb = base.I64_trunc_sat_f64_s(db)
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = rb
	O = D
	iE = bP
	bS = bQ
	j = 1
	aj = bR
	rc = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(db, base.F64_convert_i64_s(rb)), float64(1e+06))))
	goto aq
ar:
	CV = int64(*(*int32)(unsafe.Add(a, _consts[138])))
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = CV
	O = ix
	iE = iy
	bS = iz
	j = iB
	aj = iA
	rc = 0
	goto aq
F:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	iu = *(*int32)(unsafe.Add(a, uint32(sd)+20))
	iv = 8426233
	se = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sf = Fn26283(m, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn11430(m, se, iu, sf)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		goto el
	}
	sg = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.StepsLeft = b - 1
	sh = Fn26283(m, iv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	si = Fn11430(m, sg, iv, sh)
	a = m.M
	b = m.StepsLeft
	aL = si
em:
	if aL != 0 {
		goto eh
	}
	ix = D
	iy = bP
	iz = bQ
	iA = bR
	iB = 1
	goto ar
as:
	if l4 != 0 {
		D = dA
		bP = dB
		bQ = dC
		bR = dD
		goto F
	}
	ix = dA
	iy = dB
	iz = dC
	iA = dD
	iB = 0
	goto ar
j:
	im = 10
	m.StepsLeft = b - 1
	in = Fn26275(m, l1, im)
	a = m.M
	b = m.StepsLeft
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if r7 == im {
		goto en
	}
	io = 0
eo:
	if io != 0 {
		goto at
	}
	ip = 13
	m.StepsLeft = b - 1
	iq = Fn26275(m, l1, ip)
	a = m.M
	b = m.StepsLeft
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if r8 == ip {
		goto ep
	}
	ir = 0
eq:
	if ir != 0 {
		goto at
	}
	dA = t
	dB = 1
	dC = aJ
	dD = aK
	goto as
au:
	m.StepsLeft = b - 1
	rH = Fn26278(m, l2, 9004696)
	a = m.M
	b = m.StepsLeft
	h4 = rH + l2
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if rI != 0 {
		goto er
	}
	h5 = 0
es:
	if h5 != 0 {
		goto et
	}
	ds = 0
	if l4 == ds {
		aI = ds
		goto av
	}
	h6 = 8568352
	h7 = 8643439
	rK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rL = Fn26283(m, h6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn11430(m, rK, h6, rL)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto eu
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.StepsLeft = b - 1
	rN = Fn26283(m, h7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rO = Fn11430(m, rM, h7, rN)
	a = m.M
	b = m.StepsLeft
	dt = rO
ev:
	if dt == 0 {
		aI = ds
		goto av
	}
	m.StepsLeft = b - 1
	rP = Fn11880(m, dt)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	aI = rP
av:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	rR = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if rR != 5 {
		bN = h
		goto G
	}
	ia = h9 + 16
	ib = 8492723
	if ia == ib {
		goto ew
	}
	du = ia
	dv = ib
	dw = 5
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw == 0 {
		goto ey
	}
	dx = 1
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[139]))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(rS)+uint32(_consts[139]))))
	if ic == id {
		du = du + dx
		dv = dv + dx
		dw = dw - dx
		goto ex
	}
	dy = ic - id
aw:
	if dy != 0 {
		bN = h
		goto G
	}
	ie = 1
	rU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rU != 0 {
		bN = ie
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 443
	C = ie
ax:
	if l4 == 0 {
		goto p
	}
	rW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(rW)+20))
	ih = 8390032
	rX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rY = Fn26283(m, ig)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ii = Fn11430(m, rX, ig, rY)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto ez
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.StepsLeft = b - 1
	r0 = Fn26283(m, ih)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r1 = Fn11430(m, rZ, ih, r0)
	a = m.M
	b = m.StepsLeft
	bO = r1
eA:
	if bO == 0 {
		goto p
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+8)))
	if r2 != 6 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(bO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if r3 == 0 {
		goto p
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if r4&64 == 0 {
		goto eB
	}
	ij = 1
	if aI == 0 {
		D = N
		bP = h
		bQ = ij
		bR = C
		goto F
	}
	t = N
	aJ = ij
	aK = C
	goto j
br:
	hP = dh + 16
	hQ = 8568352
	if hP == hQ {
		goto eC
	}
	di = hP
	dj = hQ
	dk = 4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk == 0 {
		goto eE
	}
	dl = 1
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[139]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(rp)+uint32(_consts[139]))))
	if hR == hS {
		di = di + dl
		dj = dj + dl
		dk = dk - dl
		goto eD
	}
	dm = hR - hS
ay:
	if dm == 0 {
		goto au
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	rr = *(*int32)(unsafe.Add(a, uint32(hT)+12))
	hU = hT
	hV = rr
	goto bs
eC:
	dm = 0
	goto ay
eE:
	dm = 0
	goto ay
bt:
	hW = hU + 16
	hX = 8492723
	if hW == hX {
		goto eF
	}
	dn = hW
	do = hX
	dp = 5
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dp == 0 {
		goto eH
	}
	dq = 1
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[139]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+uint32(_consts[139]))))
	if hY == hZ {
		dn = dn + dq
		do = do + dq
		dp = dp - dq
		goto eG
	}
	dr = hY - hZ
az:
	if dr == 0 {
		goto au
	}
	goto bu
eF:
	dr = 0
	goto az
eH:
	dr = 0
	goto az
bx:
	h3 = 1
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if rF&64 != 0 {
		t = ai
		aJ = h3
		aK = h
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = rG + 1
	t = ai
	aJ = h3
	aK = h
	goto j
bv:
	bM = 0
	goto bw
er:
	h5 = h4
	goto es
et:
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 36, 8494954, 0)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto i
eu:
	dt = 0
	goto ev
G:
	rV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if rV != 0 {
		C = bN
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 80
	C = bN
	goto ax
ew:
	dy = 0
	goto aw
ey:
	dy = 0
	goto aw
p:
	CU = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = CU
	if C != 0 {
		goto eI
	}
	ik = 8571450
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ik
	m.StepsLeft = b - 1
	il = Fn12085(m, 0, 8814298, c+192)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if aI == 0 {
		dA = il
		dB = h
		dC = h
		dD = C
		goto as
	}
	t = il
	aJ = h
	aK = C
	goto j
ez:
	bO = 0
	goto eA
eB:
	dz = 1
	r5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r5 + dz
	if aI != 0 {
		t = N
		aJ = dz
		aK = C
		goto j
	}
	D = N
	bP = h
	bQ = dz
	bR = C
	goto F
eI:
	ik = 8628118
	goto eJ
at:
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 61, 8489598, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8474(m, d)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if is&64 != 0 {
		n = h
		goto b
	}
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	it = sb - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = it
	if it != 0 {
		n = h
		goto b
	}
	if is&128 != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn9523(m, t)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	n = h
	goto b
en:
	io = in
	goto eo
ep:
	ir = iq
	goto eq
eK:
	m.StepsLeft = b - 1
	Fn26296(m, t)
	a = m.M
	b = m.StepsLeft
	n = h
	goto b
el:
	aL = 0
	goto em
ei:
	C8 = *(*float64)(unsafe.Add(a, uint32(aL)))
	db = C8
	goto ej
ek:
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 64, 8421976, c+176)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if iC&64 != 0 {
		goto i
	}
	sm = *(*int32)(unsafe.Add(a, uint32(D)))
	iD = sm - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = iD
	if iD != 0 {
		goto i
	}
	if iC&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	Fn26296(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
ed:
	m.StepsLeft = b - 1
	sp = Fn9434(m, E, 4, 0, iG)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iH + 16
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 60, 8534156, c+160)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+1260))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if ss&64 != 0 {
		goto aA
	}
	st = *(*int32)(unsafe.Add(a, uint32(bT)))
	iI = st - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn9523(m, bT)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+1260)) = 0
	goto eg
bC:
	f = E
	goto v
bD:
	iM = 8628118
	iN = 8714531
	sz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sA = Fn26283(m, iM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iO = Fn11430(m, sz, iM, sA)
	a = m.M
	b = m.StepsLeft
	if iO == 0 {
		goto eL
	}
	sB = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	sC = Fn26283(m, iN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sD = Fn11430(m, sB, iN, sC)
	a = m.M
	b = m.StepsLeft
	iP = sD
eM:
	if iP != 0 {
		dE = h
		goto bJ
	}
	goto bE
eL:
	iP = 0
	goto eM
bF:
	iQ = 6
	goto bG
bH:
	sG = *(*int32)(unsafe.Add(a, uint32(iR)+16))
	iS = sG
	goto bI
bK:
	dH = 8
	goto bM
bN:
	m.StepsLeft = b - 1
	sO = Fn11962(m, c+1392, bW, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	sQ = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i1 = sQ
	i2 = i0
	goto bO
bP:
	i3 = 16
	base.MemoryCopy(m, i1+i2+i3, iZ+i3, dI)
	goto bQ
bR:
	m.StepsLeft = b - 1
	sS = Fn11962(m, c+1392, bX, 0)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	i5 = sU
	goto bS
bU:
	m.StepsLeft = b - 1
	sZ = Fn11962(m, c+1392, aM, 0)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s1 = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	je = s1
	jf = jd
	goto bV
bW:
	base.MemoryCopy(m, je+jf+16, jb+31, bZ)
	goto bX
bY:
	m.StepsLeft = b - 1
	s3 = Fn11962(m, c+1392, dL, 0)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	s5 = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ji = s5
	dM = jh
	goto bZ
b0:
	aN = 0
	goto b1
b2:
	jn = *(*int32)(unsafe.Add(a, uint32(aN)))
	tk = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	if tk == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	tl = Fn7905(m, jn+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto f
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	td = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	te = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	tf = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	dO = tf
	b0 = te
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO == 0 {
		goto f
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if tg == 6 {
		goto eO
	}
eP:
	dO = dO - 1
	b0 = b0 + (td<<1&8 ^ 24)
	goto eN
eO:
	th = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.StepsLeft = b - 1
	ti = Fn7905(m, th+16, c+1392)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	if ti == 0 {
		goto f
	}
	goto eP
b4:
	dR = 2
	goto b6
b7:
	aO = jt
	P = E
	goto ca
b8:
	ju = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if ju != 0 {
		goto eQ
	}
	jv = 0
eR:
	m.StepsLeft = b - 1
	Fn9471(m, jv)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b9
eQ:
	tv = *(*int32)(unsafe.Add(a, uint32(ju)+16))
	jv = tv
	goto eR
cb:
	f = 0
	goto v
cc:
	tF = *(*int32)(unsafe.Add(a, uint32(jz)+16))
	jA = tF
	goto cd
X:
	jB = 0
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 56, 8389993, jB)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tL = Fn9425(m, P, 3)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	jC = jB
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn9471(m, jA)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto cg
aB:
	m.StepsLeft = b - 1
	Cp = Fn9425(m, f, 3)
	a = m.M
	b = m.StepsLeft
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	qF = 0
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 62, qE, qF)
	a = m.M
	b = m.StepsLeft
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	V = k
	g = qF
	ad = d
	ae = I
	af = u
	goto h
aC:
	U = 0
	m.StepsLeft = b - 1
	BO = Fn26283(m, g1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn8473(m, bL, g1, BO)
	a = m.M
	b = m.StepsLeft
	BP = m.ExcPending
	if BP != 0 {
		goto a
	}
	if K == 0 {
		goto eS
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g2 == 0 {
		L = U
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if g3 == 0 {
		L = U
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	BS = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if aC != BS {
		L = U
		goto c
	}
	qc = 16
	qd = g2 + qc
	qe = g3 + qc
	if qd == qe {
		goto eT
	}
	g4 = qd
	g5 = qe
	g6 = aC
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g6 == 0 {
		goto eV
	}
	g7 = 1
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(BU)+uint32(_consts[139]))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[139]))))
	if qf == qg {
		g4 = g4 + g7
		g5 = g5 + g7
		g6 = g6 - g7
		goto eU
	}
	g8 = qf - qg
aD:
	if g8 != 0 {
		L = U
		goto c
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g9 == 0 {
		L = U
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ha == 0 {
		L = U
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	BV = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	if aD != BV {
		L = U
		goto c
	}
	qh = 16
	qi = g9 + qh
	qj = ha + qh
	if qi == qj {
		goto eW
	}
	hb = qi
	hc = qj
	hd = aD
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hd == 0 {
		goto eY
	}
	he = 1
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+uint32(_consts[139]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(BW)+uint32(_consts[139]))))
	if qk == ql {
		hb = hb + he
		hc = hc + he
		hd = hd - he
		goto eX
	}
	hf = qk - ql
aE:
	if hf != 0 {
		L = U
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto eZ
	}
	hg = 80
e0:
	if qm != 0 {
		goto e1
	}
	qn = hg
e2:
	qo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if qo != 0 {
		goto e3
	}
	qp = hg
e4:
	L = base.B2i32(qn == qp)
c:
	m.StepsLeft = b - 1
	Fn8474(m, d)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qq = 8998613
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qr != 0 {
		goto e5
	}
	qv = qq
e6:
	hl = qv
	hm = 0
aF:
	m.StepsLeft = b - 1
	B1 = Fn26165(m, hm)
	a = m.M
	b = m.StepsLeft
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	m.StepsLeft = b - 1
	B3 = Fn26165(m, B2)
	a = m.M
	b = m.StepsLeft
	if B1-B3 == 0 {
		goto e7
	}
e8:
	B9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Ca = Fn7912(m, B9)
	a = m.M
	b = m.StepsLeft
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	if Ca != 0 {
		goto H
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	Cd = Fn7912(m, Cc)
	a = m.M
	b = m.StepsLeft
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	if Cd != 0 {
		goto H
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	Cg = Fn7912(m, Cf)
	a = m.M
	b = m.StepsLeft
	Ch = m.ExcPending
	if Ch != 0 {
		goto a
	}
	if Cg != 0 {
		goto H
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qC = Ci
e9:
	if L != 0 {
		goto fa
	}
	ht = 10
fb:
	if uint32(bo-307) < 2 {
		goto fc
	}
	qD = ht
fd:
	m.StepsLeft = b - 1
	Cj = Fn7904(m, l0, qC, l2, l3, l4, d4-1, qD, l7)
	a = m.M
	b = m.StepsLeft
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	hu = K
	hv = Cj
aG:
	Cn = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn9523(m, Cn)
	a = m.M
	b = m.StepsLeft
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	V = J
	g = hv
	ad = hu
	ae = I
	af = u
	goto h
aH:
	BL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn9523(m, BL)
	a = m.M
	b = m.StepsLeft
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+208))
	g1 = BN
	goto aC
aI:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	BH = *(*int32)(unsafe.Add(a, uint32(d)))
	BI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = BI
	qb = 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = BH + qb
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = BG + qb
	m.StepsLeft = b - 1
	BJ = Fn12083(m, c+208, 0, 8521436, c - -64)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	goto aH
ch:
	jG = 0
	cU = jG
	cV = jG
	cW = h
	goto E
ci:
	m.StepsLeft = b - 1
	tO = Fn9434(m, f, 5, 1, 0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	u = tO
	goto cj
ck:
	aP = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 2, aP, aP, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	goto cl
cm:
	aQ = 0
	goto cn
co:
	tZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	v = tZ
	goto w
cp:
	b1 = 0
	goto cq
x:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if dX != 0 {
		goto fe
	}
	dZ = ak
ff:
	m.StepsLeft = b - 1
	ua = Fn11962(m, c+1232, dZ, 0)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uc = *(*int32)(unsafe.Add(a, uint32(jU)+12))
	d0 = dZ
	jV = jU
	jW = uc
fg:
	if ak != 0 {
		goto fh
	}
fi:
	jY = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(jY)+12)) = d0
	b3 = d0 + 1
	ud = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ud) <= uint32(b3) {
		goto fj
	}
	jZ = jY
fk:
	uh = 32
	*(*uint8)(unsafe.Add(a, uint32(b3+jZ+15))) = uint8(uh)
	d4 = v
	Y = b3
	goto cw
cs:
	t8 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if t8 != 1145128264 {
		X = v
		goto g
	}
	goto x
cr:
	dU = b2 + 16
	dV = 8853861
	jO = 3
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if jP == jQ {
		goto fm
	}
	jS = jP - jQ
fn:
	if jS == 0 {
		goto x
	}
	X = v
	goto g
fm:
	dW = 1
	jR = jO - dW
	if jR != 0 {
		dU = dU + dW
		dV = dV + dW
		jO = jR
		goto fl
	}
	jS = 0
	goto fn
fe:
	jT = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	dY = jT + ak
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(dY) < uint32(t9) {
		d0 = dY
		jV = dX
		jW = jT
		goto fg
	}
	dZ = dY
	goto ff
fh:
	jX = 16
	base.MemoryCopy(m, jV+jW+jX, b2+jX, ak)
	goto fi
fj:
	m.StepsLeft = b - 1
	ue = Fn11962(m, c+1232, b3, 0)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	jZ = ug
	goto fk
ct:
	d3 = 4
	goto cv
cx:
	m.StepsLeft = b - 1
	d5 = Fn26283(m, l1)
	a = m.M
	b = m.StepsLeft
	b5 = Y + d5
	um = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(um) <= uint32(b5) {
		goto fo
	}
	j6 = Y
	j7 = b4
fp:
	if d5 == 0 {
		cb = b5
		goto y
	}
	base.MemoryCopy(m, j6+j7+16, l1, d5)
	cb = b5
	goto y
fo:
	m.StepsLeft = b - 1
	un = Fn11962(m, c+1232, b5, 0)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	up = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	j6 = up
	j7 = j5
	goto fp
Y:
	b8 = Y + 1
	uu = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(uu) <= uint32(b8) {
		goto fq
	}
	kc = b4
fr:
	uy = 47
	*(*uint8)(unsafe.Add(a, uint32(kc+b8+15))) = uint8(uy)
	b9 = b8
	goto Z
cy:
	m.StepsLeft = b - 1
	ur = Fn11962(m, c+1232, b7, 0)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	ut = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	j9 = ut
	ka = j8
	goto cz
fq:
	m.StepsLeft = b - 1
	uv = Fn11962(m, c+1232, b8, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kc = ux
	goto fr
cB:
	m.StepsLeft = b - 1
	uB = Fn11962(m, c+1232, al, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	kd = uD
	goto cC
cD:
	m.StepsLeft = b - 1
	uG = Fn11962(m, c+1232, ca, 0)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uI = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	kh = uI
	ki = kg
	goto cE
aa:
	kA = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	ef = kA + 11
	u4 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ef) < uint32(u4) {
		eh = ee
		kC = ef
		kD = kA
		goto cJ
	}
	eg = ef
	goto cI
cF:
	aR = 0
	goto cG
cH:
	if aS == 0 {
		goto fs
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	d9 = kp + 6
	uO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(d9) < uint32(uO) {
		kr = aS
		ks = d9
		kt = kp
		goto ft
	}
	ea = d9
fu:
	m.StepsLeft = b - 1
	uP = Fn11962(m, c+1232, ea, 0)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	uR = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	kr = kq
	ks = ea
	kt = uR
ft:
	ku = kr + kt
	uS = int32(*(*uint16)(unsafe.Add(a, _consts[140])))
	*(*uint16)(unsafe.Add(a, uint32(ku)+20)) = uint16(uS)
	uT = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(ku)+16)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(uU)+12)) = ks
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if uV == 5 {
		goto fv
	}
	m.StepsLeft = b - 1
	Db = Fn11865(m, aR)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	re = Db
fw:
	*(*float64)(unsafe.Add(a, uint32(c)+144)) = re
	m.StepsLeft = b - 1
	Fn11965(m, c+1232, 8905205, c+144)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if eb == 0 {
		goto fx
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	ec = kv + 2
	uY = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(ec) < uint32(uY) {
		kx = eb
		ky = ec
		kz = kv
		goto fy
	}
	ed = ec
fz:
	m.StepsLeft = b - 1
	uZ = Fn11962(m, c+1232, ed, 0)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	u1 = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	kx = kw
	ky = ed
	kz = u1
fy:
	u2 = 2573
	*(*uint16)(unsafe.Add(a, uint32(kx+kz)+16)) = uint16(u2)
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(u3)+12)) = ky
	goto cK
fs:
	ea = 6
	goto fu
fv:
	Da = *(*float64)(unsafe.Add(a, uint32(aR)))
	re = Da
	goto fw
fx:
	ed = 2
	goto fz
A:
	lS = 0
	Z = lS
	aa = lS
	goto z
cL:
	aT = 0
	goto cM
e:
	if i == 0 {
		goto A
	}
	kY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if kY == 0 {
		goto fA
	}
	ep = i + 16
	m.StepsLeft = b - 1
	o = Fn9581(m, ep, kY)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if vB&64 != 0 {
		goto fB
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(k1) <= 1 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k1 - 1
	an = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aW = Fn9571(m, an&-8+24)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	k2 = aW + 16
	if an != 0 {
		goto fD
	}
fE:
	vG = 0
	*(*uint8)(unsafe.Add(a, uint32(an+k2))) = uint8(vG)
	eq = an
	q = aW
aJ:
	e = q + 16
	aX = e
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aX) < uint32(e+eq) {
		goto fG
	}
	if l6&5 == 0 {
		goto fH
	}
fI:
	if uint32(l6) < 8 {
		goto aK
	}
	lb = 8591768
	m.StepsLeft = b - 1
	lc = Fn26283(m, lb)
	a = m.M
	b = m.StepsLeft
	y = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if vV != 0 {
		goto fJ
	}
	lf = 8727337
	m.StepsLeft = b - 1
	lg = Fn26283(m, lf)
	a = m.M
	b = m.StepsLeft
	z = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if v1 != 0 {
		goto fK
	}
	if bS != 0 {
		goto aK
	}
	lj = 8591762
	m.StepsLeft = b - 1
	lk = Fn26283(m, lj)
	a = m.M
	b = m.StepsLeft
	A = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if v7 != 0 {
		goto fL
	}
aK:
	wd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if wd == 0 {
		goto fM
	}
	F = o
fN:
	ln = e
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	at = Fn26291(m, ln, 8948217)
	a = m.M
	b = m.StepsLeft
	lo = 0
	if base.B2i32(at == lo)|base.B2i32(e == at) != 0 {
		goto fP
	}
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(at-1))))
	if wf != 10 {
		goto aL
	}
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(at-2))))
	if wg != 13 {
		goto aL
	}
	eL = 1
fQ:
	lp = e
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	au = Fn26291(m, lp, 8948165)
	a = m.M
	b = m.StepsLeft
	lq = 0
	if base.B2i32(au == lq)|base.B2i32(e == au) != 0 {
		goto fS
	}
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(au-1))))
	if wh != 10 {
		goto aM
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(au-2))))
	if wi != 13 {
		goto aM
	}
	lr = 1
fT:
	if lr != 0 {
		goto fU
	}
	eM = eL
fV:
	ls = e
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	av = Fn26291(m, ls, 8948596)
	a = m.M
	b = m.StepsLeft
	lt = 0
	if base.B2i32(av == lt)|base.B2i32(e == av) != 0 {
		goto fX
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if wj != 10 {
		goto aN
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(av-2))))
	if wk != 13 {
		goto aN
	}
	lu = 1
fY:
	if lu != 0 {
		goto fZ
	}
	eN = eM
f0:
	lv = e
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aw = Fn26291(m, lv, 8948550)
	a = m.M
	b = m.StepsLeft
	lw = 0
	if base.B2i32(aw == lw)|base.B2i32(e == aw) != 0 {
		goto f2
	}
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(aw-1))))
	if wl != 10 {
		goto aO
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aw-2))))
	if wm != 13 {
		goto aO
	}
	lx = 1
f3:
	if lx != 0 {
		goto f4
	}
	eO = eN
f5:
	ly = e
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ax = Fn26291(m, ly, 8948668)
	a = m.M
	b = m.StepsLeft
	lz = 0
	if base.B2i32(ax == lz)|base.B2i32(e == ax) != 0 {
		goto f7
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if wn != 10 {
		goto aP
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if wo != 13 {
		goto aP
	}
	lA = 1
f8:
	if lA != 0 {
		goto f9
	}
	eP = eO
ga:
	lB = e
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ay = Fn26291(m, lB, 8948771)
	a = m.M
	b = m.StepsLeft
	lC = 0
	if base.B2i32(ay == lC)|base.B2i32(e == ay) != 0 {
		goto gc
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(ay-1))))
	if wp != 10 {
		goto aQ
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ay-2))))
	if wq != 13 {
		goto aQ
	}
	lD = 1
gd:
	if lD != 0 {
		goto ge
	}
	eQ = eP
gf:
	lE = e
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	az = Fn26291(m, lE, 8948532)
	a = m.M
	b = m.StepsLeft
	lF = 0
	if base.B2i32(az == lF)|base.B2i32(e == az) != 0 {
		goto gh
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	if wr != 10 {
		goto aR
	}
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(az-2))))
	if ws != 13 {
		goto aR
	}
	lG = 1
gi:
	if lG != 0 {
		goto gj
	}
	R = eQ
gk:
	if bS&aj == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn26291(m, e, 8948544)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	if aA != e {
		goto gl
	}
gm:
	lH = aA - q + F
	a8 = aA
	cl = lH - 16
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8) <= uint32(e) {
		goto aS
	}
	lI = a8 - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	if base.B2i32(lJ != 32)&base.B2i32(lJ != 9) != 0 {
		goto aS
	}
	a8 = lI
	cl = cl - 1
	goto gn
cN:
	kX = *(*int32)(unsafe.Add(a, uint32(aT)))
	vx = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if vx == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	vy = Fn8207(m, kX, 3)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	i = vy
	goto e
cO:
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aT)))
	vf = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	vg = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	vh = *(*int32)(unsafe.Add(a, uint32(ej)+20))
	cc = vg
	ek = vh
	Q = 0
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ek != 0 {
		goto gq
	}
	if Q == 0 {
		goto gr
	}
	eo = 0
	vs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q+vs)+16)) = uint8(eo)
	kV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if kV == eo {
		i = eo
		goto e
	}
	m.StepsLeft = b - 1
	cf = Fn8207(m, kV, 3)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if aU == 0 {
		i = cf
		goto e
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if vu&64 != 0 {
		i = cf
		goto e
	}
	vv = *(*int32)(unsafe.Add(a, uint32(aU)))
	kW = vv - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kW
	if kW != 0 {
		i = cf
		goto e
	}
	m.StepsLeft = b - 1
	Fn9523(m, aU)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	i = cf
	goto e
gq:
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(cc+8))))
	if vi == 6 {
		goto gs
	}
	kU = Q
gt:
	cc = cc + (vf<<1&8 ^ 24)
	ek = ek - 1
	Q = kU
	goto gp
gs:
	kJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if Q != 0 {
		goto gu
	}
	em = cd
gv:
	m.StepsLeft = b - 1
	vk = Fn11962(m, c+208, em, 0)
	a = m.M
	b = m.StepsLeft
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vm = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	ce = em
	kM = kL
	kN = vm
gw:
	if cd != 0 {
		goto gx
	}
gy:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = ce
	en = ce + 2
	vn = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(vn) <= uint32(en) {
		goto gz
	}
	kR = kP
	kS = ce
gA:
	vr = 2573
	*(*uint16)(unsafe.Add(a, uint32(kS+kR)+16)) = uint16(vr)
	kT = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(kT)+12)) = en
	kU = kT
	goto gt
gu:
	kK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	el = kK + cd
	vj = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(el) < uint32(vj) {
		ce = el
		kM = Q
		kN = kK
		goto gw
	}
	em = el
	goto gv
gx:
	kO = 16
	base.MemoryCopy(m, kM+kN+kO, kJ+kO, cd)
	goto gy
gz:
	m.StepsLeft = b - 1
	vo = Fn11962(m, c+208, en, 0)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	vq = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	kR = kQ
	kS = vq
	goto gA
gr:
	i = 0
	goto e
d:
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if wz&64 != 0 {
		goto aT
	}
	wA = *(*int32)(unsafe.Add(a, uint32(r)))
	lR = wA - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = lR
	if lR != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn9523(m, r)
	a = m.M
	b = m.StepsLeft
	wB = m.ExcPending
	if wB != 0 {
		goto a
	}
aT:
	if B&4 != 0 {
		S = G
		p = B
		goto m
	}
	Z = G
	aa = B
	goto z
fA:
	kZ = 0
	r = i
	G = kZ
	B = kZ
	goto d
fB:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	aV = Fn9571(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aV))) = 94489280513
	k0 = aV + 16
	if am != 0 {
		goto gB
	}
gC:
	vD = 0
	*(*uint8)(unsafe.Add(a, uint32(am+k0))) = uint8(vD)
	eq = am
	q = aV
	goto aJ
gB:
	base.MemoryCopy(m, k0, ep, am)
	goto gC
fC:
	vE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = vE
	q = i
	goto aJ
fD:
	base.MemoryCopy(m, k2, ep, an)
	goto fE
fG:
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[139]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(vI)
	aX = aX + 1
	goto fF
fH:
	k3 = 8647315
	m.StepsLeft = b - 1
	k4 = Fn26283(m, k3)
	a = m.M
	b = m.StepsLeft
	w = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if vJ != 0 {
		goto gD
	}
	k7 = 8701448
	m.StepsLeft = b - 1
	k8 = Fn26283(m, k7)
	a = m.M
	b = m.StepsLeft
	x = e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if vP != 0 {
		goto gE
	}
	goto fI
aU:
	m.StepsLeft = b - 1
	vO = Fn7913(m, w)
	a = m.M
	b = m.StepsLeft
	w = vO
	goto L
gD:
	m.StepsLeft = b - 1
	vK = Fn26285(m, w, k3, k4)
	a = m.M
	b = m.StepsLeft
	if vK != 0 {
		goto aU
	}
	er = w + k4
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if base.B2i32(es == 9)|base.B2i32(es == 32) != 0 {
		goto gG
	}
	if es != 58 {
		goto aU
	}
	k5 = w
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aY = Fn7913(m, k5)
	a = m.M
	b = m.StepsLeft
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(et == 9)|base.B2i32(et == 32) != 0 {
		k5 = aY
		goto gH
	}
	if et != 0 {
		ao = w
		goto aV
	}
	aZ = w
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aZ) <= uint32(e) {
		ao = aZ
		goto aV
	}
	k6 = aZ - 1
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	switch vL - 10 {
	case 0, 3:
		aZ = k6
		goto gI
	default:
		ao = aZ
	}
aV:
	m.StepsLeft = b - 1
	vM = Fn26283(m, aY)
	a = m.M
	b = m.StepsLeft
	cg = vM + 1
	eu = 0
	vN = base.B2i32(cg == eu)
	if vN == eu {
		goto gJ
	}
gK:
	if cg == eu {
		w = ao
		goto L
	}
	base.MemoryCopy(m, ao, aY, cg)
	w = ao
	goto L
gG:
	er = er + 1
	goto gF
gJ:
	base.MemoryCopy(m, o+(ao-e), o+(aY-e), cg)
	goto gK
aW:
	m.StepsLeft = b - 1
	vU = Fn7913(m, x)
	a = m.M
	b = m.StepsLeft
	x = vU
	goto M
gE:
	m.StepsLeft = b - 1
	vQ = Fn26285(m, x, k7, k8)
	a = m.M
	b = m.StepsLeft
	if vQ != 0 {
		goto aW
	}
	ev = x + k8
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(ew == 9)|base.B2i32(ew == 32) != 0 {
		goto gM
	}
	if ew != 58 {
		goto aW
	}
	k9 = x
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn7913(m, k9)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(ex == 9)|base.B2i32(ex == 32) != 0 {
		k9 = a0
		goto gN
	}
	if ex != 0 {
		ap = x
		goto aX
	}
	a1 = x
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(e) {
		ap = a1
		goto aX
	}
	la = a1 - 1
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	switch vR - 10 {
	case 0, 3:
		a1 = la
		goto gO
	default:
		ap = a1
	}
aX:
	m.StepsLeft = b - 1
	vS = Fn26283(m, a0)
	a = m.M
	b = m.StepsLeft
	ch = vS + 1
	ey = 0
	vT = base.B2i32(ch == ey)
	if vT == ey {
		goto gP
	}
gQ:
	if ch == ey {
		x = ap
		goto M
	}
	base.MemoryCopy(m, ap, a0, ch)
	x = ap
	goto M
gM:
	ev = ev + 1
	goto gL
gP:
	base.MemoryCopy(m, o+(ap-e), o+(a0-e), ch)
	goto gQ
aY:
	m.StepsLeft = b - 1
	v0 = Fn7913(m, y)
	a = m.M
	b = m.StepsLeft
	y = v0
	goto I
fJ:
	m.StepsLeft = b - 1
	vW = Fn26285(m, y, lb, lc)
	a = m.M
	b = m.StepsLeft
	if vW != 0 {
		goto aY
	}
	ez = y + lc
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if base.B2i32(eA == 9)|base.B2i32(eA == 32) != 0 {
		goto gS
	}
	if eA != 58 {
		goto aY
	}
	ld = y
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn7913(m, ld)
	a = m.M
	b = m.StepsLeft
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(eB == 9)|base.B2i32(eB == 32) != 0 {
		ld = a2
		goto gT
	}
	if eB != 0 {
		aq = y
		goto aZ
	}
	a3 = y
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(e) {
		aq = a3
		goto aZ
	}
	le = a3 - 1
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	switch vX - 10 {
	case 0, 3:
		a3 = le
		goto gU
	default:
		aq = a3
	}
aZ:
	m.StepsLeft = b - 1
	vY = Fn26283(m, a2)
	a = m.M
	b = m.StepsLeft
	ci = vY + 1
	eC = 0
	vZ = base.B2i32(ci == eC)
	if vZ == eC {
		goto gV
	}
gW:
	if ci == eC {
		y = aq
		goto I
	}
	base.MemoryCopy(m, aq, a2, ci)
	y = aq
	goto I
gS:
	ez = ez + 1
	goto gR
gV:
	base.MemoryCopy(m, o+(aq-e), o+(a2-e), ci)
	goto gW
a0:
	m.StepsLeft = b - 1
	v6 = Fn7913(m, z)
	a = m.M
	b = m.StepsLeft
	z = v6
	goto J
fK:
	m.StepsLeft = b - 1
	v2 = Fn26285(m, z, lf, lg)
	a = m.M
	b = m.StepsLeft
	if v2 != 0 {
		goto a0
	}
	eD = z + lg
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if base.B2i32(eE == 9)|base.B2i32(eE == 32) != 0 {
		goto gY
	}
	if eE != 58 {
		goto a0
	}
	lh = z
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a4 = Fn7913(m, lh)
	a = m.M
	b = m.StepsLeft
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if base.B2i32(eF == 9)|base.B2i32(eF == 32) != 0 {
		lh = a4
		goto gZ
	}
	if eF != 0 {
		ar = z
		goto a1
	}
	a5 = z
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a5) <= uint32(e) {
		ar = a5
		goto a1
	}
	li = a5 - 1
	v3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	switch v3 - 10 {
	case 0, 3:
		a5 = li
		goto g0
	default:
		ar = a5
	}
a1:
	m.StepsLeft = b - 1
	v4 = Fn26283(m, a4)
	a = m.M
	b = m.StepsLeft
	cj = v4 + 1
	eG = 0
	v5 = base.B2i32(cj == eG)
	if v5 == eG {
		goto g1
	}
g2:
	if cj == eG {
		z = ar
		goto J
	}
	base.MemoryCopy(m, ar, a4, cj)
	z = ar
	goto J
gY:
	eD = eD + 1
	goto gX
g1:
	base.MemoryCopy(m, o+(ar-e), o+(a4-e), cj)
	goto g2
a2:
	m.StepsLeft = b - 1
	wc = Fn7913(m, A)
	a = m.M
	b = m.StepsLeft
	A = wc
	goto K
fL:
	m.StepsLeft = b - 1
	v8 = Fn26285(m, A, lj, lk)
	a = m.M
	b = m.StepsLeft
	if v8 != 0 {
		goto a2
	}
	eH = A + lk
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if base.B2i32(eI == 9)|base.B2i32(eI == 32) != 0 {
		goto g4
	}
	if eI != 58 {
		goto a2
	}
	ll = A
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a6 = Fn7913(m, ll)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(eJ == 9)|base.B2i32(eJ == 32) != 0 {
		ll = a6
		goto g5
	}
	if eJ != 0 {
		as = A
		goto a3
	}
	a7 = A
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a7) <= uint32(e) {
		as = a7
		goto a3
	}
	lm = a7 - 1
	v9 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	switch v9 - 10 {
	case 0, 3:
		a7 = lm
		goto g6
	default:
		as = a7
	}
a3:
	m.StepsLeft = b - 1
	wa = Fn26283(m, a6)
	a = m.M
	b = m.StepsLeft
	ck = wa + 1
	eK = 0
	wb = base.B2i32(ck == eK)
	if wb == eK {
		goto g7
	}
g8:
	if ck == eK {
		A = as
		goto K
	}
	base.MemoryCopy(m, as, a6, ck)
	A = as
	goto K
g4:
	eH = eH + 1
	goto g3
g7:
	base.MemoryCopy(m, o+(as-e), o+(a6-e), ck)
	goto g8
fM:
	m.StepsLeft = b - 1
	Fn9523(m, o)
	a = m.M
	b = m.StepsLeft
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	F = 0
	goto fN
aL:
	ln = at + 1
	goto fO
fP:
	eL = base.B2i32(at != lo)
	goto fQ
aM:
	lp = au + 1
	goto fR
fS:
	lr = base.B2i32(au != lq)
	goto fT
fU:
	eM = eL | 2
	goto fV
aN:
	ls = av + 1
	goto fW
fX:
	lu = base.B2i32(av != lt)
	goto fY
fZ:
	eN = eM | 8
	goto f0
aO:
	lv = aw + 1
	goto f1
f2:
	lx = base.B2i32(aw != lw)
	goto f3
f4:
	eO = eN | 4
	goto f5
aP:
	ly = ax + 1
	goto f6
f7:
	lA = base.B2i32(ax != lz)
	goto f8
f9:
	eP = eO | 16
	goto ga
aQ:
	lB = ay + 1
	goto gb
gc:
	lD = base.B2i32(ay != lC)
	goto gd
ge:
	eQ = eP | 32
	goto gf
aR:
	lE = az + 1
	goto gg
gh:
	lG = base.B2i32(az != lF)
	goto gi
gj:
	R = eQ | 64
	goto gk
gl:
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(aA-1))))
	if wt != 10 {
		r = q
		G = F
		B = R
		goto d
	}
	goto gm
g9:
	cm = aA + 20
	eR = lH + 4
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	switch eS - 10 {
	case 0, 3:
		goto a4
	case 1, 2:
		goto hb
	default:
	}
	if eS == 0 {
		goto a4
	}
hb:
	lK = 1
	cm = cm + lK
	eR = eR + lK
	goto ha
aS:
	goto g9
hc:
	eT = cm
	eU = eR
	lL = eS
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = lL & 255
	switch lM - 10 {
	case 0, 3:
		goto he
	case 1, 2:
		goto hf
	default:
	}
	if lM == 0 {
		goto hg
	}
hf:
	m.StepsLeft = b - 1
	wv = Fn26283(m, eT)
	a = m.M
	b = m.StepsLeft
	lP = wv + 1
	if lP == 0 {
		r = q
		G = F
		B = R
		goto d
	}
	base.MemoryCopy(m, cl, eU, lP)
	r = q
	G = F
	B = R
	goto d
a4:
	goto hc
hg:
	if a8 != e {
		goto hh
	}
	m.StepsLeft = b - 1
	Fn9523(m, F)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	r = q
	G = 0
	B = R
	goto d
he:
	lN = 1
	lO = eT + lN
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	eT = lO
	eU = eU + lN
	lL = wu
	goto hd
hh:
	eV = a8
	eW = cl
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eV) <= uint32(e) {
		goto hj
	}
	lQ = eV - 1
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(lQ))))
	switch ww - 10 {
	case 0, 3:
		goto hk
	default:
	}
hj:
	wx = 0
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(wx)
	r = q
	G = F
	B = R
	goto d
hk:
	eV = lQ
	eW = eW - 1
	goto hi
cP:
	lT = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	eZ = lT + cn
	wF = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(eZ) < uint32(wF) {
		lV = eZ
		lW = eY
		lX = lT
		goto cR
	}
	e0 = eZ
	goto cQ
cS:
	lY = 16
	base.MemoryCopy(m, lW+lX+lY, eX+lY, cn)
	goto cT
cU:
	e3 = 1
	goto cW
hl:
	w8 = *(*int32)(unsafe.Add(a, _consts[142]))
	cp = w8
	goto c0
cX:
	m.StepsLeft = b - 1
	e5 = Fn7908(m, l9)
	a = m.M
	b = m.StepsLeft
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if e6 != 0 {
		goto hm
	}
	e8 = co
hn:
	m.StepsLeft = b - 1
	wT = Fn11962(m, c+208, e8, 0)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+208))
	wV = *(*int32)(unsafe.Add(a, uint32(mb)+12))
	mc = e8
	md = mb
	me = wV
ho:
	if co != 0 {
		goto hp
	}
hq:
	wW = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(wW)+12)) = mc
	m.StepsLeft = b - 1
	Fn9523(m, e5)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if mg == 0 {
		goto hl
	}
	e9 = mg
	goto cY
hm:
	ma = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = ma + co
	wS = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if uint32(e7) < uint32(wS) {
		mc = e7
		md = e6
		me = ma
		goto ho
	}
	e8 = e7
	goto hn
hp:
	mf = 16
	base.MemoryCopy(m, md+me+mf, e5+mf, co)
	goto hq
cZ:
	fd = s
	goto ab
ac:
	m.StepsLeft = b - 1
	ab = Fn9571(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = 94489280513
	mh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(H) < uint32(mh) {
		goto hr
	}
	mi = mh
hs:
	mj = mi + 1
	if mj != 0 {
		goto ht
	}
hu:
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if w5&64 != 0 {
		fb = ab
		fc = H
		goto ad
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w6 - 1
	w7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fb = ab
	fc = w7
	goto ad
hr:
	mi = H
	goto hs
ht:
	mk = 16
	base.MemoryCopy(m, ab+mk, s+mk, mj)
	goto hu
c1:
	fg = 21
	goto c3
c4:
	m.StepsLeft = b - 1
	xf = Fn11962(m, c+1232, bb, 0)
	a = m.M
	b = m.StepsLeft
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xh = *(*int32)(unsafe.Add(a, uint32(mq)+12))
	mr = mq
	ms = xh
	goto c5
c6:
	mt = 16
	base.MemoryCopy(m, mr+ms+mt, ba+mt, fi)
	goto c7
c8:
	m.StepsLeft = b - 1
	xj = Fn11962(m, c+1232, fj, 0)
	a = m.M
	b = m.StepsLeft
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xl = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	mw = mv
	mx = xl
	goto c9
da:
	m.StepsLeft = b - 1
	Fn26296(m, ba)
	a = m.M
	b = m.StepsLeft
	S = Z
	p = aa
	goto m
db:
	fm = 6
	goto dd
de:
	fp = 2
	goto dg
dh:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fq == 0 {
		goto hv
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fr = mK + 6
	xI = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fr) < uint32(xI) {
		cs = fr
		mM = fq
		mN = mK
		goto hw
	}
	fs = fr
hx:
	m.StepsLeft = b - 1
	xJ = Fn11962(m, c+1232, fs, 0)
	a = m.M
	b = m.StepsLeft
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xL = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	cs = fs
	mM = mL
	mN = xL
hw:
	mO = mM + mN
	xM = int32(*(*uint16)(unsafe.Add(a, _consts[143])))
	*(*uint16)(unsafe.Add(a, uint32(mO)+20)) = uint16(xM)
	xN = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(mO)+16)) = xN
	mP = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(mP)+12)) = cs
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	ct = ft + cs
	xO = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xO) <= uint32(ct) {
		goto hy
	}
	mS = cs
	mT = mP
hz:
	if ft != 0 {
		goto hA
	}
hB:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto hC
	}
	if base.B2i32(cu == 0)|base.B2i32(cu == 80) != 0 {
		be = bd
		goto N
	}
hD:
	cv = ct + 1
	xS = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xS) <= uint32(cv) {
		goto hE
	}
	mV = bd
hF:
	xW = 58
	*(*uint8)(unsafe.Add(a, uint32(mV+cv+15))) = uint8(xW)
	fu = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = cv
	xX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(mW)
	cw = xX
	fv = c + 208
	mX = mW
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = 10
	mZ = base.I32_div_u_s(cw, mY)
	xY = cw - mZ*mY | 48
	*(*uint8)(unsafe.Add(a, uint32(fv+30))) = uint8(xY)
	m0 = 1
	m1 = fv - m0
	cx = mX + m0
	if 9 < uint32(cw) {
		cw = mZ
		fv = m1
		mX = cx
		goto hG
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	fw = m2 + cx
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(xZ) <= uint32(fw) {
		goto hH
	}
	m4 = m2
	m5 = fu
hI:
	if cx != 0 {
		goto hJ
	}
hK:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(m6)+12)) = fw
	be = m6
N:
	m7 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	fx = m7 + 2
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(x3) <= uint32(fx) {
		goto hL
	}
	m9 = be
	na = m7
hM:
	x7 = 2573
	*(*uint16)(unsafe.Add(a, uint32(m9+na)+16)) = uint16(x7)
	x8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(x8)+12)) = fx
	goto di
hv:
	fs = 6
	goto hx
hy:
	m.StepsLeft = b - 1
	xP = Fn11962(m, c+1232, ct, 0)
	a = m.M
	b = m.StepsLeft
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	xR = *(*int32)(unsafe.Add(a, uint32(mR)+12))
	mS = xR
	mT = mR
	goto hz
hA:
	mU = 16
	base.MemoryCopy(m, mS+mT+mU, mQ+mU, ft)
	goto hB
hC:
	if cu == 0 {
		be = bd
		goto N
	}
	if cu != 443 {
		goto hD
	}
	be = bd
	goto N
hE:
	m.StepsLeft = b - 1
	xT = Fn11962(m, c+1232, cv, 0)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	xV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	mV = xV
	goto hF
hH:
	m.StepsLeft = b - 1
	x0 = Fn11962(m, c+1232, fw, 0)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x2 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	m4 = x2
	m5 = m3
	goto hI
hJ:
	base.MemoryCopy(m, m4+m5+16, m1+31, cx)
	goto hK
hL:
	m.StepsLeft = b - 1
	x4 = Fn11962(m, c+1232, fx, 0)
	a = m.M
	b = m.StepsLeft
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	x6 = *(*int32)(unsafe.Add(a, uint32(m8)+12))
	m9 = m8
	na = x6
	goto hM
dj:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fy == 0 {
		goto hN
	}
	nb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = nb + 19
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fz) < uint32(x9) {
		fB = fy
		nd = fz
		ne = nb
		goto hO
	}
	fA = fz
hP:
	m.StepsLeft = b - 1
	ya = Fn11962(m, c+1232, fA, 0)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yc = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	fB = nc
	nd = fA
	ne = yc
hO:
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = nd
	fC = fB + ne
	yd = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(fC)+31)) = yd
	C1 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(fC)+24)) = C1
	C2 = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(fC)+16)) = C2
	goto dk
hN:
	fA = 19
	goto hP
dl:
	cy = 0
	goto dm
do:
	fG = 12
	goto dq
dr:
	fK = 2
	goto dt
du:
	fL = 0
	if j&(base.B2i32(p&16 == fL)&base.B2i32(nt != fL)) == fL {
		goto q
	}
	nu = 8568352
	nv = 8443294
	yx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yy = Fn26283(m, nu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn11430(m, yx, nu, yy)
	a = m.M
	b = m.StepsLeft
	if nw == 0 {
		goto hQ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.StepsLeft = b - 1
	yA = Fn26283(m, nv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yB = Fn11430(m, yz, nv, yA)
	a = m.M
	b = m.StepsLeft
	bf = yB
hR:
	if bf == 0 {
		goto q
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if yC != 6 {
		goto q
	}
	yD = *(*int32)(unsafe.Add(a, uint32(bf)))
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+12))
	if yE == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if fM == 0 {
		goto hS
	}
	nx = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fN = nx + 16
	yF = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fN) < uint32(yF) {
		nz = fN
		nA = nx
		bg = fM
		goto hT
	}
	fO = fN
hU:
	m.StepsLeft = b - 1
	yG = Fn11962(m, c+1232, fO, 0)
	a = m.M
	b = m.StepsLeft
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yI = *(*int32)(unsafe.Add(a, uint32(ny)+12))
	nz = fO
	nA = yI
	bg = ny
hT:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = nz
	nB = 0
	nC = nA + bg
	C4 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(nC)+24)) = C4
	C5 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(nC)+16)) = C5
	yJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(nB)
	cz = yK
	fP = c + 208
	nD = nB
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nE = 10
	nF = base.I32_div_u_s(cz, nE)
	yL = cz - nF*nE | 48
	*(*uint8)(unsafe.Add(a, uint32(fP+30))) = uint8(yL)
	nG = 1
	nH = fP - nG
	cA = nD + nG
	if 9 < uint32(cz) {
		cz = nF
		fP = nH
		nD = cA
		goto hV
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = nI + cA
	yM = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yM) <= uint32(bh) {
		goto hW
	}
	nK = nI
	nL = bg
hX:
	if cA != 0 {
		goto hY
	}
hZ:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nM)+12)) = bh
	fQ = bh + 2
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(yQ) <= uint32(fQ) {
		goto h0
	}
	nO = nM
	nP = bh
h1:
	yU = 2573
	*(*uint16)(unsafe.Add(a, uint32(nO+nP)+16)) = uint16(yU)
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nQ)+12)) = fQ
	cB = nQ
	nR = p | 16
h2:
	m.StepsLeft = b - 1
	cC = Fn26283(m, S)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto h3
	}
	fS = cC
h4:
	m.StepsLeft = b - 1
	yX = Fn11962(m, c+1232, fS, 0)
	a = m.M
	b = m.StepsLeft
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yZ = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	cD = fS
	nU = nT
	nV = yZ
h5:
	if cC != 0 {
		goto h6
	}
h7:
	nW = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(nW)+12)) = cD
	fT = cD + 2
	y0 = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(y0) <= uint32(fT) {
		goto h8
	}
	nY = nW
	nZ = cD
h9:
	y4 = 2573
	*(*uint16)(unsafe.Add(a, uint32(nZ+nY)+16)) = uint16(y4)
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(y5)+12)) = fT
	m.StepsLeft = b - 1
	Fn9523(m, S)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	fU = nR
	goto dv
q:
	yV = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cB = yV
	nR = p
	goto h2
hQ:
	bf = 0
	goto hR
hS:
	fO = 16
	goto hU
hW:
	m.StepsLeft = b - 1
	yN = Fn11962(m, c+1232, bh, 0)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yP = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	nK = yP
	nL = nJ
	goto hX
hY:
	base.MemoryCopy(m, nK+nL+16, nH+31, cA)
	goto hZ
h0:
	m.StepsLeft = b - 1
	yR = Fn11962(m, c+1232, fQ, 0)
	a = m.M
	b = m.StepsLeft
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	yT = *(*int32)(unsafe.Add(a, uint32(nN)+12))
	nO = nN
	nP = yT
	goto h1
h3:
	nS = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	fR = nS + cC
	yW = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fR) < uint32(yW) {
		cD = fR
		nU = cB
		nV = nS
		goto h5
	}
	fS = fR
	goto h4
h6:
	base.MemoryCopy(m, nU+nV+16, S, cC)
	goto h7
h8:
	m.StepsLeft = b - 1
	y1 = Fn11962(m, c+1232, fT, 0)
	a = m.M
	b = m.StepsLeft
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	y3 = *(*int32)(unsafe.Add(a, uint32(nX)+12))
	nY = nX
	nZ = y3
	goto h9
n:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	if f5 == 0 {
		goto ia
	}
	oE = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f6 = oE + 2
	zK = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(f6) < uint32(zK) {
		oG = f6
		oH = f5
		oI = oE
		goto ib
	}
	f7 = f6
ic:
	m.StepsLeft = b - 1
	zL = Fn11962(m, c+1232, f7, 0)
	a = m.M
	b = m.StepsLeft
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zN = *(*int32)(unsafe.Add(a, uint32(oF)+12))
	oG = f7
	oH = oF
	oI = zN
ib:
	zO = 2573
	*(*uint16)(unsafe.Add(a, uint32(oH+oI)+16)) = uint16(zO)
	cK = oG
	goto ah
dw:
	aB = 0
	goto dx
dy:
	if cE != 0 {
		goto id
	}
	fW = n4
ie:
	m.StepsLeft = b - 1
	zg = Fn11962(m, c+1232, fW, 0)
	a = m.M
	b = m.StepsLeft
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zi = *(*int32)(unsafe.Add(a, uint32(n6)+12))
	n7 = fW
	n8 = zi
	bi = n6
ig:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = n7
	n9 = 0
	oa = n8 + bi
	C6 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(oa)+24)) = C6
	C7 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(oa)+16)) = C7
	zj = *(*int32)(unsafe.Add(a, uint32(aB)))
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(n9)
	cF = zk
	fX = c + 208
	ob = n9
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = 10
	od = base.I32_div_u_s(cF, oc)
	zl = cF - od*oc | 48
	*(*uint8)(unsafe.Add(a, uint32(fX+30))) = uint8(zl)
	oe = 1
	of = fX - oe
	cG = ob + oe
	if 9 < uint32(cF) {
		cF = od
		fX = of
		ob = cG
		goto ih
	}
	og = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = og + cG
	zm = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zm) <= uint32(bj) {
		goto ii
	}
	oi = og
	oj = bi
ij:
	if cG != 0 {
		goto ik
	}
il:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(ok)+12)) = bj
	fY = bj + 2
	zq = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(zq) <= uint32(fY) {
		goto im
	}
	om = ok
	on = bj
in:
	zu = 2573
	*(*uint16)(unsafe.Add(a, uint32(om+on)+16)) = uint16(zu)
	oo = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = fY
	bk = oo
	goto dz
id:
	n5 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	fV = n5 + 16
	zf = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fV) < uint32(zf) {
		n7 = fV
		n8 = n5
		bi = cE
		goto ig
	}
	fW = fV
	goto ie
ii:
	m.StepsLeft = b - 1
	zn = Fn11962(m, c+1232, bj, 0)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zp = *(*int32)(unsafe.Add(a, uint32(oh)+12))
	oi = zp
	oj = oh
	goto ij
ik:
	base.MemoryCopy(m, oi+oj+16, of+31, cG)
	goto il
im:
	m.StepsLeft = b - 1
	zr = Fn11962(m, c+1232, fY, 0)
	a = m.M
	b = m.StepsLeft
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zt = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	om = ol
	on = zt
	goto in
dA:
	if bk == 0 {
		goto io
	}
	op = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	fZ = op + 49
	zv = *(*int32)(unsafe.Add(a, uint32(c)+1236))
	if uint32(fZ) < uint32(zv) {
		or = fZ
		os = op
		f1 = bk
		goto ip
	}
	f0 = fZ
iq:
	m.StepsLeft = b - 1
	zw = Fn11962(m, c+1232, f0, 0)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zy = *(*int32)(unsafe.Add(a, uint32(oq)+12))
	or = f0
	os = zy
	f1 = oq
ip:
	base.MemoryCopy(m, os+f1+16, int32(9103516), int32(49))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = or
	ot = 0
	m.StepsLeft = b - 1
	Fn9409(m, l0, l4, l3, 8, ot, 63, 8802036, ot)
	a = m.M
	b = m.StepsLeft
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	cH = zA
	goto dB
io:
	f0 = 49
	goto iq
dC:
	f3 = 2
	goto dE
dF:
	m.StepsLeft = b - 1
	zH = Fn11962(m, c+1232, cJ, 0)
	a = m.M
	b = m.StepsLeft
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	zJ = *(*int32)(unsafe.Add(a, uint32(oA)+12))
	oB = zJ
	oC = oA
	goto dG
ia:
	f7 = 2
	goto ic
dH:
	m.StepsLeft = b - 1
	zS = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = zS
	goto dI
ai:
	m.StepsLeft = b - 1
	BD = Fn9425(m, f, 3)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	qa = 0
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 60, 9054055, qa)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	cU = qa
	cV = I
	cW = u
	goto E
dJ:
	f9 = oK | 9
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = f9 + 1
	ga = int32(*(*int8)(unsafe.Add(a, uint32(f9))))
	oL = ga & 255
	if base.B2i32(oL == 32)|base.B2i32(4294967290 < uint32(ga-14)) != 0 {
		f9 = cL
		goto ir
	}
	oM = 1
	switch oL - 43 {
	case 0:
		oN = oM
		goto a5
	default:
	case 2:
		goto is
	}
	oO = cL - 1
	oP = ga
	oQ = oM
it:
	oR = 0
	oS = oP - 48
	if uint32(oS) <= 9 {
		goto iu
	}
	gc = oR
iv:
	if oQ != 0 {
		goto iw
	}
	oY = gc
ix:
	cM = oY
	goto dK
a5:
	zZ = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	oO = cL
	oP = zZ
	oQ = oN
	goto it
is:
	oN = 0
	goto a5
iu:
	gb = oO + 1
	oT = oS
	oU = oR
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = 10
	oW = oU*oV - oT
	z0 = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	oX = z0 - 48
	if uint32(oX) < uint32(oV) {
		gb = gb + 1
		oT = oX
		oU = oW
		goto iy
	}
	gc = oW
	goto iv
iw:
	oY = 0 - gc
	goto ix
dL:
	gd = 0
	goto dM
dP:
	if j == 0 {
		gt = cO
		goto al
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Ao == 0 {
		gu = gf
		bo = cO
		goto am
	}
	pr = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 10, 2, c+1264, 403, pr, pr)
	a = m.M
	b = m.StepsLeft
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	gt = cO
	goto al
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	z8 = Fn9433(m, f)
	a = m.M
	b = m.StepsLeft
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	if z8 != 0 {
		goto a6
	}
	o2 = c + 1264
	m.StepsLeft = b - 1
	Aa = Fn9440(m, f, o2, 127, c+204)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	if Aa == 0 {
		goto a6
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if uint32(o3) < 6 {
		goto C
	}
	o4 = 8990062
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	if o5 != 0 {
		goto iz
	}
	o9 = o4
iA:
	gk = o9
	gl = 0
a7:
	m.StepsLeft = b - 1
	Ae = Fn26165(m, gl)
	a = m.M
	b = m.StepsLeft
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	m.StepsLeft = b - 1
	Ag = Fn26165(m, Af)
	a = m.M
	b = m.StepsLeft
	if Ae-Ag != 0 {
		goto C
	}
	gm = o3
iB:
	if uint32(gm) < 10 {
		pp = gm
		gs = 0
		goto dQ
	}
	gn = c + 1264 | 9
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = gn + 1
	gp = int32(*(*int8)(unsafe.Add(a, uint32(gn))))
	pa = gp & 255
	if base.B2i32(pa == 32)|base.B2i32(4294967290 < uint32(gp-14)) != 0 {
		gn = cN
		goto iC
	}
	pb = 1
	switch pa - 43 {
	case 0:
		pc = pb
		goto a8
	default:
	case 2:
		goto iD
	}
	pd = cN - 1
	pe = gp
	pf = pb
iE:
	pg = 0
	ph = pe - 48
	if uint32(ph) <= 9 {
		goto iF
	}
	gr = pg
iG:
	if pf != 0 {
		goto iH
	}
	pn = gr
iI:
	bn = pn
	goto dN
iJ:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+204))
	gm = Ah
	goto iB
a6:
	goto iJ
iz:
	gg = c + 1265
	bl = o4
	gh = 5
	bm = o5
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	o6 = 0
	if base.B2i32(gi == o6)|base.B2i32(gh == o6) != 0 {
		gk = bl
		gl = bm
		goto a7
	}
	if bm != gi {
		goto iL
	}
iM:
	gj = 1
	o7 = bl + gj
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if o8 != 0 {
		gg = gg + gj
		bl = o7
		gh = gh - gj
		bm = o8
		goto iK
	}
	o9 = o7
	goto iA
iL:
	m.StepsLeft = b - 1
	Ac = Fn26165(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ad = Fn26165(m, gi)
	a = m.M
	b = m.StepsLeft
	if Ac != Ad {
		gk = bl
		gl = bm
		goto a7
	}
	goto iM
a8:
	Ai = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	pd = cN
	pe = Ai
	pf = pc
	goto iE
iD:
	pc = 0
	goto a8
iF:
	gq = pd + 1
	pi = ph
	pj = pg
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = 10
	pl = pj*pk - pi
	Aj = int32(*(*int8)(unsafe.Add(a, uint32(gq))))
	pm = Aj - 48
	if uint32(pm) < uint32(pk) {
		gq = gq + 1
		pi = pm
		pj = pl
		goto iN
	}
	gr = pl
	goto iG
iH:
	pn = 0 - gr
	goto iI
dO:
	gu = 1
	bo = bn
	goto am
dR:
	Al = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1264)) = uint8(Al)
	goto dS
an:
	gw = 0
	m.StepsLeft = b - 1
	As = Fn9440(m, f, gw, gw, gw)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, As)
	a = m.M
	b = m.StepsLeft
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	Av = *(*int32)(unsafe.Add(a, uint32(c)+204))
	T = Av
	goto D
dT:
	T = 0
	goto D
dU:
	base.MemoryCopy(m, pu, c+1264, T)
	goto dV
iO:
	AU = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AU != 0 {
		goto iP
	}
iQ:
	if gu&1 != 0 {
		goto iR
	}
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AZ != 1 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
iS:
	if gf&base.B2i32(d4 < 2) != 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	pF = 0
	pG = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if base.B2i32(j == pF)|base.B2i32(pG == pF) != 0 {
		goto a9
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A0 == 0 {
		goto a9
	}
	cT = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 6, cT, pG, cT, cT, cT)
	a = m.M
	b = m.StepsLeft
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
a9:
	m.StepsLeft = b - 1
	A2 = Fn9425(m, f, 3)
	a = m.M
	b = m.StepsLeft
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if pH != 0 {
		goto iT
	}
iU:
	l = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if l != 0 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 1264
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 60, 8533900, c+16)
	a = m.M
	b = m.StepsLeft
	BC = m.ExcPending
	if BC != 0 {
		goto a
	}
	cU = J
	cV = I
	cW = u
	goto E
o:
	goto iO
dW:
	m.StepsLeft = b - 1
	Fn9523(m, bq)
	a = m.M
	b = m.StepsLeft
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	goto dX
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+208))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if gy != 0 {
		goto iW
	}
	gA = cS
iX:
	m.StepsLeft = b - 1
	AQ = Fn11962(m, c+1416, gA, 0)
	a = m.M
	b = m.StepsLeft
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	AS = *(*int32)(unsafe.Add(a, uint32(pA)+12))
	pB = gA
	pC = pA
	pD = AS
iY:
	if cS != 0 {
		goto iZ
	}
i0:
	AT = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	*(*int32)(unsafe.Add(a, uint32(AT)+12)) = pB
	bq = k
	goto ao
d1:
	if pw != 0 {
		J = k
		goto o
	}
	goto ba
dZ:
	if base.B2i32(gx == 9)|base.B2i32(gx == 32) != 0 {
		qE = 9054342
		goto aB
	}
	px = c + 208
	AN = *(*int32)(unsafe.Add(a, uint32(px)))
	ac = AN + k - 1
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(ac) < uint32(k) {
		goto i2
	}
	switch cQ - 9 {
	case 0:
		goto O
	case 1, 4:
		goto i3
	case 2, 3:
		goto i4
	default:
	}
	if cQ == 32 {
		goto O
	}
i4:
	cR = ac + 1
bb:
	AO = 0
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(AO)
	*(*int32)(unsafe.Add(a, uint32(px))) = cR - k
	goto ba
ap:
	AG = *(*int32)(unsafe.Add(a, uint32(c)+1416))
	if AG == 0 {
		J = k
		goto o
	}
	pw = 1
	goto d0
dY:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if AF == 10 {
		goto ap
	}
	qE = 9054402
	goto aB
O:
	br = ac - 1
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(br) < uint32(k) {
		goto bc
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if base.B2i32(py != 32)&base.B2i32(py != 9) != 0 {
		goto bc
	}
	br = br - 1
	goto i5
i2:
	if base.B2i32(cQ == 9)|base.B2i32(cQ == 32) != 0 {
		goto O
	}
	cR = ac + 1
	goto bb
i3:
	ac = ac - 1
	goto i1
i6:
	cR = br + 1
	goto bb
bc:
	goto i6
iW:
	pz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	gz = pz + cS
	AP = *(*int32)(unsafe.Add(a, uint32(c)+1420))
	if uint32(gz) < uint32(AP) {
		pB = gz
		pC = gy
		pD = pz
		goto iY
	}
	gA = gz
	goto iX
iZ:
	base.MemoryCopy(m, pC+pD+16, k, cS)
	goto i0
iP:
	pE = 0
	m.StepsLeft = b - 1
	AV = Fn7910(m, l0, f, l4, l3, c+1416, pE, pE, bo, l7, c+1392)
	a = m.M
	b = m.StepsLeft
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	goto iQ
iR:
	AX = *(*int32)(unsafe.Add(a, uint32(c)+1404))
	if AX == 0 {
		V = J
		g = f
		ad = d
		ae = I
		af = u
		goto h
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1401)))
	if AY&1 != 0 {
		goto iS
	}
	V = J
	g = f
	ad = d
	ae = I
	af = u
	goto h
iT:
	m.StepsLeft = b - 1
	Fn9342(m, pH)
	a = m.M
	b = m.StepsLeft
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 0
	goto iU
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 0
	pI = *(*int32)(unsafe.Add(a, uint32(c)+1408))
	if 8 <= uint32(pI) {
		goto i7
	}
i8:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 0
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Bp != 47 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
P:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aj != 0 {
		goto ja
	}
	if g0 == 80 {
		goto aI
	}
jb:
	Bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	By = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g0
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Bz
	p9 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = By + p9
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Bx + p9
	m.StepsLeft = b - 1
	BA = Fn12083(m, c+208, 0, 8521679, c+80)
	a = m.M
	b = m.StepsLeft
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	goto aH
r:
	*(*int32)(unsafe.Add(a, uint32(c)+1404)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l
	g1 = l
	goto aC
i7:
	pJ = 8998613
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pK != 0 {
		goto jc
	}
	pO = pJ
jd:
	gF = pO
	gG = 0
bd:
	m.StepsLeft = b - 1
	A7 = Fn26165(m, gG)
	a = m.M
	b = m.StepsLeft
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	m.StepsLeft = b - 1
	A9 = Fn26165(m, A8)
	a = m.M
	b = m.StepsLeft
	if A7-A9 == 0 {
		goto r
	}
	pP = 8998472
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pQ != 0 {
		goto je
	}
	pU = pP
jf:
	gL = pU
	gM = 0
be:
	m.StepsLeft = b - 1
	Bc = Fn26165(m, gM)
	a = m.M
	b = m.StepsLeft
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	m.StepsLeft = b - 1
	Be = Fn26165(m, Bd)
	a = m.M
	b = m.StepsLeft
	if Bc-Be == 0 {
		goto r
	}
	pV = 8998621
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if pW != 0 {
		goto jg
	}
	p0 = pV
jh:
	gR = p0
	gS = 0
bf:
	m.StepsLeft = b - 1
	Bh = Fn26165(m, gS)
	a = m.M
	b = m.StepsLeft
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	m.StepsLeft = b - 1
	Bj = Fn26165(m, Bi)
	a = m.M
	b = m.StepsLeft
	if Bh-Bj == 0 {
		goto r
	}
	p1 = 8998481
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p2 != 0 {
		goto ji
	}
	p6 = p1
jj:
	gX = p6
	gY = 0
bg:
	m.StepsLeft = b - 1
	Bm = Fn26165(m, gY)
	a = m.M
	b = m.StepsLeft
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	m.StepsLeft = b - 1
	Bo = Fn26165(m, Bn)
	a = m.M
	b = m.StepsLeft
	if Bm-Bo == 0 {
		goto r
	}
	goto i8
jc:
	gB = l + 1
	bs = pJ
	gC = 6
	bt = pK
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	pL = 0
	if base.B2i32(gD == pL)|base.B2i32(gC == pL) != 0 {
		gF = bs
		gG = bt
		goto bd
	}
	if bt != gD {
		goto jl
	}
jm:
	gE = 1
	pM = bs + gE
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if pN != 0 {
		gB = gB + gE
		bs = pM
		gC = gC - gE
		bt = pN
		goto jk
	}
	pO = pM
	goto jd
jl:
	m.StepsLeft = b - 1
	A5 = Fn26165(m, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A6 = Fn26165(m, gD)
	a = m.M
	b = m.StepsLeft
	if A5 != A6 {
		gF = bs
		gG = bt
		goto bd
	}
	goto jm
je:
	gH = l + 1
	bu = pP
	gI = 7
	bv = pQ
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	pR = 0
	if base.B2i32(gJ == pR)|base.B2i32(gI == pR) != 0 {
		gL = bu
		gM = bv
		goto be
	}
	if bv != gJ {
		goto jo
	}
jp:
	gK = 1
	pS = bu + gK
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if pT != 0 {
		gH = gH + gK
		bu = pS
		gI = gI - gK
		bv = pT
		goto jn
	}
	pU = pS
	goto jf
jo:
	m.StepsLeft = b - 1
	Ba = Fn26165(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bb = Fn26165(m, gJ)
	a = m.M
	b = m.StepsLeft
	if Ba != Bb {
		gL = bu
		gM = bv
		goto be
	}
	goto jp
jg:
	gN = l + 1
	bw = pV
	gO = 5
	bx = pW
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	pX = 0
	if base.B2i32(gP == pX)|base.B2i32(gO == pX) != 0 {
		gR = bw
		gS = bx
		goto bf
	}
	if bx != gP {
		goto jr
	}
js:
	gQ = 1
	pY = bw + gQ
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if pZ != 0 {
		gN = gN + gQ
		bw = pY
		gO = gO - gQ
		bx = pZ
		goto jq
	}
	p0 = pY
	goto jh
jr:
	m.StepsLeft = b - 1
	Bf = Fn26165(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bg = Fn26165(m, gP)
	a = m.M
	b = m.StepsLeft
	if Bf != Bg {
		gR = bw
		gS = bx
		goto bf
	}
	goto js
ji:
	gT = l + 1
	by = p1
	gU = 6
	bz = p2
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	p3 = 0
	if base.B2i32(gV == p3)|base.B2i32(gU == p3) != 0 {
		gX = by
		gY = bz
		goto bg
	}
	if bz != gV {
		goto ju
	}
jv:
	gW = 1
	p4 = by + gW
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if p5 != 0 {
		gT = gT + gW
		by = p4
		gU = gU - gW
		bz = p5
		goto jt
	}
	p6 = p4
	goto jj
ju:
	m.StepsLeft = b - 1
	Bk = Fn26165(m, bz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bl = Fn26165(m, gV)
	a = m.M
	b = m.StepsLeft
	if Bk != Bl {
		gX = by
		gY = bz
		goto bg
	}
	goto jv
i9:
	if uint32(pI) < 2 {
		goto bh
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p7 == 0 {
		goto bh
	}
	bA = p7 + 16
	m.StepsLeft = b - 1
	Bq = Fn26283(m, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gZ = Fn26271(m, bA, 47, Bq+1)
	a = m.M
	b = m.StepsLeft
	if gZ != bA {
		goto jw
	}
	p8 = 0
jx:
	if p8 == 0 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gZ - bA + 1
	m.StepsLeft = b - 1
	Bt = Fn12083(m, c+204, 0, 8523571, c+128)
	a = m.M
	b = m.StepsLeft
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto P
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l
	m.StepsLeft = b - 1
	Bv = Fn12083(m, c+204, 0, 8523645, c+96)
	a = m.M
	b = m.StepsLeft
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	goto P
jw:
	p8 = gZ
	goto jx
jy:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	m.StepsLeft = b - 1
	Br = Fn12083(m, c+204, 0, 8523645, c+112)
	a = m.M
	b = m.StepsLeft
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	goto P
ja:
	if g0 != 443 {
		goto jb
	}
	goto aI
eS:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = BQ
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 61, 8533924, c+32)
	a = m.M
	b = m.StepsLeft
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	hu = d
	hv = 0
	goto aG
eT:
	g8 = 0
	goto aD
eV:
	g8 = base.B2i32(uint32(aC) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aC))
	goto aD
eW:
	hf = 0
	goto aE
eY:
	hf = base.B2i32(uint32(aD) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aD))
	goto aE
eZ:
	hg = 443
	goto e0
e1:
	qn = qm
	goto e2
e3:
	qp = qo
	goto e4
H:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Cl
	m.StepsLeft = b - 1
	Fn9411(m, l0, l4, l3, 61, 8533924, c+48)
	a = m.M
	b = m.StepsLeft
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	hu = K
	hv = 0
	goto aG
e5:
	hh = bB + 1
	bC = qq
	hi = 6
	bD = qr
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	qs = 0
	if base.B2i32(hj == qs)|base.B2i32(hi == qs) != 0 {
		hl = bC
		hm = bD
		goto aF
	}
	if bD != hj {
		goto jA
	}
jB:
	hk = 1
	qt = bC + hk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if qu != 0 {
		hh = hh + hk
		bC = qt
		hi = hi - hk
		bD = qu
		goto jz
	}
	qv = qt
	goto e6
jA:
	m.StepsLeft = b - 1
	BZ = Fn26165(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B0 = Fn26165(m, hj)
	a = m.M
	b = m.StepsLeft
	if BZ != B0 {
		hl = bC
		hm = bD
		goto aF
	}
	goto jB
e7:
	qw = 8998472
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if qx != 0 {
		goto jC
	}
	qB = qw
jD:
	hr = qB
	hs = 0
bi:
	m.StepsLeft = b - 1
	B6 = Fn26165(m, hs)
	a = m.M
	b = m.StepsLeft
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	m.StepsLeft = b - 1
	B8 = Fn26165(m, B7)
	a = m.M
	b = m.StepsLeft
	if B6-B8 == 0 {
		qC = bB
		goto e9
	}
	goto e8
jC:
	hn = bB + 1
	bE = qw
	ho = 7
	bF = qx
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	qy = 0
	if base.B2i32(hp == qy)|base.B2i32(ho == qy) != 0 {
		hr = bE
		hs = bF
		goto bi
	}
	if bF != hp {
		goto jF
	}
jG:
	hq = 1
	qz = bE + hq
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if qA != 0 {
		hn = hn + hq
		bE = qz
		ho = ho - hq
		bF = qA
		goto jE
	}
	qB = qz
	goto jD
jF:
	m.StepsLeft = b - 1
	B4 = Fn26165(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B5 = Fn26165(m, hp)
	a = m.M
	b = m.StepsLeft
	if B4 != B5 {
		hr = bE
		hs = bF
		goto bi
	}
	goto jG
fa:
	ht = l6&8 | 2
	goto fb
fc:
	qD = ht | 4
	goto fd
d2:
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if Cs&64 != 0 {
		goto bj
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(bG)))
	qG = Ct - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qG
	if qG != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn9523(m, bG)
	a = m.M
	b = m.StepsLeft
	Cu = m.ExcPending
	if Cu != 0 {
		goto a
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = 0
	goto d3
d4:
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if Cv&64 != 0 {
		goto bk
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(bH)))
	qH = Cw - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qH
	if qH != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn9523(m, bH)
	a = m.M
	b = m.StepsLeft
	Cx = m.ExcPending
	if Cx != 0 {
		goto a
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = 0
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn9523(m, V)
	a = m.M
	b = m.StepsLeft
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn9523(m, qI)
	a = m.M
	b = m.StepsLeft
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	goto d9
ea:
	if jE == 0 {
		goto bl
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l7)))
	CB = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = qJ
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = CB
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hw
	if qJ&65280 == 0 {
		goto bl
	}
	CC = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = CC + 1
bl:
	if j == 0 {
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if qK == 0 {
		goto Q
	}
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(qK)+16)) = qL
	CD = *(*int32)(unsafe.Add(a, uint32(l4)))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+1396))
	*(*int32)(unsafe.Add(a, uint32(CD)+20)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(l4)))
	CE = *(*int32)(unsafe.Add(a, uint32(qN)+12))
	*(*int32)(unsafe.Add(a, uint32(qN)+12)) = CE | 1
	CF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if CF == qL {
		goto Q
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn9430(m, l4, 7, cX, cX, cX, cX, qM)
	a = m.M
	b = m.StepsLeft
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
Q:
	if l3&32 != 0 {
		goto jH
	}
jI:
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	CJ = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = CJ | ae
	bI = g + 66
	hx = 15
	if (bI^l2)&3 != 0 {
		goto jJ
	}
	qO = 0
	if base.B2i32(l2&3 == qO)|0 == qO {
		goto jK
	}
	W = l2
	ag = hx
	bJ = 1
	ah = bI
s:
	if bJ == 0 {
		c8 = W
		c9 = ah
		goto R
	}
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(CK == 0)|base.B2i32(uint32(ag) < 4) != 0 {
		c3 = W
		c4 = ah
		c5 = ag
		goto bm
	}
	c1 = W
	c2 = ah
	hB = ag
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c1)))
	qX = -2139062144
	if (16843008-hC|hC)&qX != qX {
		aE = c1
		aF = c2
		aG = hB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hC
	hD = 4
	qY = c2 + hD
	qZ = c1 + hD
	hE = hB - hD
	if 3 < uint32(hE) {
		c1 = qZ
		c2 = qY
		hB = hE
		goto jL
	}
	c3 = qZ
	c4 = qY
	c5 = hE
bm:
	if c5 == 0 {
		c8 = c3
		c9 = c4
		goto R
	}
	aE = c3
	aF = c4
	aG = c5
k:
	c6 = aE
	c7 = aF
	q0 = aG
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(q1)
	if q1 == 0 {
		c8 = c6
		c9 = c7
		goto R
	}
	hF = 1
	q2 = c7 + hF
	q3 = c6 + hF
	q4 = q0 - hF
	if q4 != 0 {
		c6 = q3
		c7 = q2
		q0 = q4
		goto jM
	}
	c8 = q3
	c9 = q2
R:
	CL = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(CL)
	m.StepsLeft = b - 1
	CM = Fn26283(m, c8)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+1392))
	if q5 != 0 {
		goto jN
	}
bn:
	q6 = *(*int32)(unsafe.Add(a, uint32(g)+120))
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if base.B2i32(j == 0)|base.B2i32(q6 <= q7) != 0 {
		n = g
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l4)))
	if da == 0 {
		n = g
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(da)+12)))
	if CO&1 == 0 {
		n = g
		goto b
	}
	CP = *(*int32)(unsafe.Add(a, uint32(da)+16))
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = CP + (q6 - q7)
	hG = 0
	q8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	CQ = *(*int32)(unsafe.Add(a, uint32(q8)+16))
	CR = *(*int32)(unsafe.Add(a, uint32(q8)+20))
	m.StepsLeft = b - 1
	Fn9430(m, l4, 7, hG, hG, hG, CQ, CR)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	n = g
	goto b
jH:
	m.StepsLeft = b - 1
	CH = Fn9434(m, g, 5, af, 0)
	a = m.M
	b = m.StepsLeft
	CI = m.ExcPending
	if CI != 0 {
		goto a
	}
	goto jI
jJ:
	c3 = l2
	c4 = bI
	c5 = hx
	goto bm
jK:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(qP)
	if qP == 0 {
		goto jO
	}
	qQ = 14
	hy = g + 67
	cY = l2 + 1
	if base.B2i32(cY&3 == 0)|0 != 0 {
		W = cY
		ag = qQ
		bJ = 1
		ah = hy
		goto s
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(qR)
	if qR == 0 {
		aE = cY
		aF = hy
		aG = qQ
		goto k
	}
	qS = 13
	hz = g + 68
	cZ = l2 + 2
	if base.B2i32(cZ&3 == 0)|0 != 0 {
		W = cZ
		ag = qS
		bJ = 1
		ah = hz
		goto s
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(qT)
	if qT == 0 {
		aE = cZ
		aF = hz
		aG = qS
		goto k
	}
	qU = 12
	qV = 3
	hA = g + 69
	c0 = l2 + qV
	if base.B2i32(c0&qV == 0)|0 != 0 {
		W = c0
		ag = qU
		bJ = 1
		ah = hA
		goto s
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(qW)
	if qW == 0 {
		aE = c0
		aF = hA
		aG = qU
		goto k
	}
	W = l2 + 4
	ag = 11
	bJ = 1
	ah = g + 70
	goto s
jO:
	aE = l2
	aF = bI
	aG = hx
	goto k
jN:
	m.StepsLeft = b - 1
	Fn9345(m, g+8, q5)
	a = m.M
	b = m.StepsLeft
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto bn
	goto bn
}
func Fn9707(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn9705(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn21416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eC, qu, h, aL, aM, aN, n, qv, ho, hp, bX, hq, qw, hr, hs, ht int32
	var qx, hu, qy, qz, qA, cD, hv, hw, eD, hx, qB, qC, bC, cE, eE, hy int32
	var qD, hz, qE, qF, cF, qG, hA, qH, qI, hB, eF, qJ, qK, bD, hC, hD int32
	var hE, cG, qL, qM, qN, bY, qO, hF, hG, hH, qP, hI, qQ, qR, qS, cH int32
	var hJ, hK, eG, hL, qT, qU, bE, eH, qV, hM, qW, qX, qY, eI, eJ, hN int32
	var hO, qZ, hP, hQ, hR, q0, hS, q1, q2, q3, hT, cI, hU, cJ, hV, q4 int32
	var q5, hW, hX, hY, eK, hZ, q6, q7, h0, h1, h2, h3, q8, h4, q9, ra int32
	var rb, cK, h5, h6, eL, h7, rc, h8, rd, re, rf, rg, y, cL, bZ, cM int32
	var h9, b0, eM, ia, rh, ib, ic, bb, cN, E, cO, b1, ri, b2, id, rj int32
	var rk, W, rl, cP, rm, rn, ro, ie, cQ, ig, rp, ih, cR, cS, eN, cT int32
	var eO, ii, ij, rq, b3, rr, ik, il, cU, rs, cV, rt, ru, rv, im, cW int32
	var in, rw, eP, io, eQ, eR, eS, aO, ip, iq, rx, ir, ry, is, rz, it int32
	var rA, eT, iu, iv, rB, eU, eV, eW, iw, ix, rC, iy, bF, bG, iz, rD int32
	var rE, cX, O, iA, iB, eX, eY, rF, cY, iC, rG, iD, rH, iE, rI, bc int32
	var iF, iG, cZ, iH, iI, iJ, iK, iL, iM, iN, iO, eZ, rJ, iP, iQ, iR int32
	var b4, iS, iT, iU, iV, iW, rK, rL, G, e0, rM, iX, iY, iZ, i0, f int32
	var q, c, z, g, e, j, k, d, i, A, o, r, I, s, P, Q int32
	var X, Y, Z, aa, ab, ac, i1, i2, e1, as, i3, rN, i4, rO, rP, i5 int32
	var rQ, rR, rS, i6, i7, i8, ad, ak, i9, rT, rU, ja, rV, jb, jc, jd int32
	var rW, v, b5, e2, bH, c0, je, rX, rY, rZ, jf, r0, r1, r2, jg, jh int32
	var ji, jj, b6, b7, w, R, e3, bI, c1, jk, r3, r4, r5, jl, r6, r7 int32
	var r8, jm, jn, jo, jp, b8, at, jq, bd, jr, r9, sa, c2, S, js, jt int32
	var e4, e5, sb, c3, ju, sc, jv, sd, jw, se, be, jx, e6, jy, c4, jz int32
	var jA, jB, jC, jD, jE, jF, e7, jG, sf, jH, jI, jJ, b9, jK, jL, jM int32
	var c5, e8, ca, jN, c6, c7, c8, jO, jP, jQ, jR, cb, jS, au, jT, jU int32
	var jV, sg, jW, jX, bf, bJ, F, jY, J, c9, jZ, j0, x, j1, j2, e9 int32
	var fa, j3, j4, fb, j5, j6, j7, j8, j9, da, db, ka, cc, dc, kb, kc int32
	var kd, dd, ke, fc, fd, fe, kf, kg, kh, ff, fg, bK, cd, ce, ki, sh int32
	var kj, fh, si, kk, sj, sk, de, kl, km, kn, fi, ko, fj, fk, kp, fl int32
	var sl, kq, al, ae, sm, cf, bL, cg, B, kr, bM, df, sn, so, sp, sq int32
	var sr, ss, ks, kt, ch, aP, st, fm, bN, ci, C, ku, bO, dg, su, sv int32
	var sw, sx, sy, sz, kv, kw, cj, aQ, sA, K, fn, kx, ky, fo, kz, kA int32
	var fp, kB, kC, fq, kD, kE, kF, kG, sB, dh, kH, kI, fr, kJ, kK, fs int32
	var kL, kM, ft, kN, kO, fu, kP, kQ, di, bP, ck, D, kR, bQ, dj, sC int32
	var sD, sE, sF, sG, sH, kS, kT, cl, aR, kU, cm, kV, sI, p, sJ, kW int32
	var sK, av, cn, kX, sL, sM, dk, fv, kY, kZ, k0, k1, sN, k2, k3, k4 int32
	var k5, sO, sP, sQ, aw, sR, dl, k6, k7, sS, sT, sU, sV, bR, k8, sW int32
	var k9, sX, dm, la, lb, lc, dn, ld, co, sY, do, sZ, fw, le, s0, s1 int32
	var lf, lg, s2, s3, lh, li, s4, s5, fx, lj, lk, dp, ll, fy, s6, s7 int32
	var lm, ln, s8, s9, af, ta, ax, lo, tb, lp, tc, td, am, lq, te, tf int32
	var tg, fz, lr, th, ti, dq, tj, tk, dr, tl, ls, tm, ds, tn, lt, to int32
	var dt, tp, tq, du, tr, ts, dv, tt, lu, tu, lv, tv, lw, tw, tx, fA int32
	var fB, lx, ly, lz, lA, bg, fC, fD, lB, fE, fF, fG, fH, fI, lC, lD int32
	var fJ, lE, ty, lF, lG, lH, lI, lJ, lK, lL, lM, fK, fL, lN, fM, lO int32
	var fN, lP, fO, lQ, lR, lS, dw, dx, dy, lT, dz, dA, dB, dC, dD, fP int32
	var lU, lV, lW, fQ, fR, lX, lY, lZ, l4, l5, tz, l6, dE, fS, fT, l7 int32
	var l8, bh, fU, fV, fW, l9, fX, fY, fZ, ma, mb, f0, mc, tA, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, f1, f2, f3, mm, f4, mn, f5, mo, mp int32
	var mq, dF, dG, dH, mr, dI, dJ, dK, dL, dM, f6, ms, mt, mu, cp, cq int32
	var mv, mw, mx, f7, tB, f8, my, mz, bi, f9, ga, gb, mA, gc, gd, ge int32
	var mB, mC, gf, mD, tC, mE, mF, mG, mH, mI, mJ, mK, mL, mM, gg, gh int32
	var gi, mN, gj, mO, gk, mP, mQ, mR, dN, dO, dP, mS, dQ, dR, dS, dT int32
	var dU, gl, mT, mU, mV, cr, cs, mW, mX, mY, gm, tD, gn, mZ, m0, m1 int32
	var dV, ct, ay, m2, m3, gp, gq, gr, gs, tE, tF, dW, dX, tG, m4, m5 int32
	var m6, m7, tH, tI, bS, ag, tJ, m8, m9, dY, na, dZ, nb, nc, tK, tL int32
	var gt, nd, tM, tN, tO, tP, H, ah, d0, ne, bj, bT, nf, tQ, tR, d1 int32
	var T, ng, nh, gu, gv, tS, d2, ni, tT, nj, tU, nk, tV, bk, nl, gw int32
	var nm, d3, nn, no, np, nq, nr, ns, gx, nt, nu, tW, nv, nw, nx, cu int32
	var ny, nz, nA, nB, d4, cv, l, d5, nC, nD, U, an, nE, gy, d6, gz int32
	var nF, nG, nH, nI, nJ, nK, gA, nL, d7, d8, gB, nM, tX, tY, nN, nO int32
	var cw, gC, tZ, gD, az, ao, nP, gE, nQ, aA, cx, nR, t0, nS, gF, gG int32
	var nT, gH, nU, nV, nW, t1, d9, aS, nX, nY, ea, gI, eb, nZ, n0, t2 int32
	var n1, t3, n2, n3, gJ, t4, n4, t5, t6, t7, n5, ec, n6, n7, n8, n9 int32
	var bU, oa, gK, ob, gL, oc, od, t8, t9, ai, ap, aj, oe, aB, gM, ua int32
	var ub, cy, cz, uc, aC, ud, ue, uf, ug, of, og, oh, oi, gN, oj, ok int32
	var ol, om, gO, ed, uh, on, ui, aT, oo, op, ee, gP, ef, oq, or, uj int32
	var os, uk, ot, gQ, ou, ul, ov, um, un, uo, ow, eg, ox, oy, oz, oA int32
	var bV, oB, gR, oC, gS, oD, oE, up, uq, oF, oG, ur, aD, eh, gT, us int32
	var ut, uu, uv, uw, ux, oH, uy, uz, oI, uA, uB, uC, oJ, oK, uD, uE int32
	var oL, uF, uG, uH, oM, uI, uJ, uK, oN, uL, uM, ei, oO, uN, uO, uP int32
	var oP, oQ, oR, uQ, gU, uR, uS, oS, uT, oT, uU, oU, oV, oW, oX, oY int32
	var gV, oZ, o0, o1, uV, uW, uX, o2, o3, o4, uY, ej, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, uZ, u0, aU, aV, aE, aW, aX, bl, bm, aY, aZ, bn, bo, a0 int32
	var bp, a1, bq, br, bs, bt, bu, bv, bw, bx, o5, aF, L, aq, aG, V int32
	var aH, aI, aJ, u1, u2, t, by, ar, N, a2, bz, bA, o6, u3, o7, o8 int32
	var a3, o9, pa, pb, ek, hi, el, pc, pd, u4, pe, u5, pf, hj, pg, u6 int32
	var ph, u7, u8, u9, em, pi, pj, pk, pl, bW, pm, hk, pn, hl, po, pp int32
	var pq, va, vb, pr, vc, vd, en, ps, pt, ve, cA, cB int32
	var vf, vg, vh, vi, cC, vj, vk, vl, vm, u, hm, pu, pv, pw, eo, ep int64
	var eq, vn, px, py, vo, pz, pA, vp, pB, vq, pC, pD, er, pE, pF, vr int64
	var pG, pH, es, pI, pJ, vs, pK, pL, pM, a4, a5, a6, pN, pO, pP, pQ int64
	var pR, pS, pT, pU, pV, pW, pX, pY, pZ, vt, vu, p0, vv, p1, et, eu int64
	var ev, p2, vw, p3, vx, p4, vy, p5, ew, vz, vA, vB, vC, vD, p6, p7 int64
	var p8, a7, a8, a9, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk int64
	var ql, qm, vE, qn, ex, ey, ez, qo, vF, qp, vG, qq, vH, qr, vI, vJ int64
	var vK, vL, vM, qs, qt, vN, eA, vO, vP, hn, ba, aK, vQ, vR, bB, eB int64
	var vS, vT int64
	_, _, _, _ = qH, rl, rr, rs
	eC = 0
	qu = m.G0
	h = qu - 1440
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+936))
	if aL == eC {
		goto ao
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if aN != 0 {
		y = aN
		goto o
	}
	m.StepsLeft = b - 1
	n = Fn20718(m, aM, 144, h+920)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if ho != 0 {
		cA = ho
		cB = h
		goto x
	}
	hp = 0
	base.MemoryFill(m, n, hp, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l0)+940)) = n
	bX = 6
	hq = h + 928
	if hq == hp {
		bC = bX
		goto p
	}
	if l0 == 0 {
		cE = 35
		goto ap
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qw&1 == 0 {
		bC = bX
		goto p
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+32))
	switch hs + 2 {
	case 0:
		bC = bX
		goto p
	default:
		eD = hs
	case 2:
		goto aq
	}
ar:
	if eD == 0 {
		bC = bX
		goto p
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	if hx == 0 {
		bC = bX
		goto p
	}
	m.StepsLeft = b - 1
	qB = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, l0, hq)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	bC = qB
p:
	cE = bC
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = cE
	if cE != 0 {
		goto W
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)+928))
	if eE == 0 {
		goto W
	}
	hy = *(*int32)(unsafe.Add(a, uint32(eE)))
	if hy != 0 {
		goto as
	}
at:
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hz = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	if hz != 0 {
		goto au
	}
av:
	bD = 1
q:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if hD == hC {
		y = n
		goto o
	}
	hE = 0
	m.StepsLeft = b - 1
	cG = Fn20723(m, aM, 4, hE, hD, hE, h+920)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = cG
	qM = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if qM != 0 {
		y = n
		goto o
	}
	if bD != 0 {
		goto aw
	}
	qV = *(*int32)(unsafe.Add(a, uint32(n)+100))
	hM = qV << 2
	if hM != 0 {
		goto ax
	}
ay:
	qY = *(*int32)(unsafe.Add(a, uint32(h)+920))
	if qY != 0 {
		goto X
	}
	vf = *(*int64)(unsafe.Add(a, uint32(n)+96))
	*(*int64)(unsafe.Add(a, uint32(n)+104)) = vf
	y = n
o:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	vh = *(*int64)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = vi
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 15 < uint32(bZ) {
		goto Y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+108))
	h9 = *(*int32)(unsafe.Add(a, uint32(y)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(cL)+16))
	if bZ == 0 {
		goto az
	}
	eM = y + 4
	ia = bZ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eM)))
	if rh == l2 {
		goto Y
	}
	ib = ia - 1
	if ib != 0 {
		eM = eM + 4
		ia = ib
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(y+bZ<<2)+4)) = l2
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = ic
	bb = *(*int32)(unsafe.Add(a, uint32(aL)+36))
	if bb == ic {
		goto j
	}
	cN = -1
	E = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if E == 0 {
		bF = cN
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if uint32(E) < uint32(cO) {
		bF = cN
		goto r
	}
	b1 = E + 4
	ri = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	b2 = cO + ri
	if uint32(b2) < uint32(b1) {
		bF = cN
		goto r
	}
	id = E + 2
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = rj | rk<<8
	switch W - 1 {
	case 0, 2:
		goto aB
	default:
	}
	switch W - 2 {
	case 0, 2:
		goto aC
	default:
		bF = cN
	}
r:
	bG = bF
aD:
	if bG < 0 {
		goto aE
	}
	iz = bb + 4
	rD = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	rE = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	cX = rD + rE
	if base.B2i32(uint32(cX) < uint32(iz))|base.B2i32(uint32(cX) <= uint32(iz)) != 0 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if 3 < uint32((O-1)&255) {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bb)))
	iB = 16711935
	eX = base.I32_rotr(iA&iB, int32(8)) | base.I32_rotr(iA, int32(24))&iB
	if uint32(eX) <= uint32(bG) {
		goto j
	}
	eY = bb + 5
	rF = base.I32_div_u_s(cX-eY, O)
	if uint32(rF) <= uint32(eX) {
		goto j
	}
	cY = eY + O*bG
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if O == 1 {
		bc = iC
		goto J
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	iD = rG | iC<<8
	if O == 2 {
		bc = iD
		goto J
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+2)))
	iE = rH | iD<<8
	if O == 3 {
		bc = iE
		goto J
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+3)))
	bc = rI | iE<<8
J:
	iF = O & 3
	if 4 <= uint32(O) {
		goto aF
	}
	iL = 0
	iM = eC
aG:
	iN = iL
	iO = iF
	eZ = iM + (bG+1)*O + bb + 5
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	iP = rJ | iN<<8
	iQ = 1
	iR = iO - iQ
	if iR != 0 {
		iN = iP
		iO = iR
		eZ = eZ + iQ
		goto aH
	}
	b4 = iP
aI:
	if uint32(b4) <= uint32(bc-1) {
		goto j
	}
	iS = 1
	iT = eY + (eX+iS)*O
	if uint32(cX-iT) < uint32(b4-iS) {
		goto j
	}
	iU = b4 - bc
	if uint32(iU) < 65536 {
		goto aJ
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = 8
	t = l0
	by = l1
	ar = h
	N = y
	a2 = aM
	bz = aN
	bA = b0
	bB = cC
m:
	o6 = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if by != o6 {
		goto aK
	}
aL:
	o7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if o7 != 0 {
		goto aM
	}
aN:
	if bz == 0 {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int64)(unsafe.Add(a, uint32(en)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(en))) = 65536
	ps = en
	pt = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(ps)+24)) = pt
	ve = *(*int32)(unsafe.Add(a, uint32(ar)+920))
	cA = ve
	cB = ar
x:
	m.G0 = cB + 1440
	m.StepsLeft = b
	return cA
ao:
	cA = 8
	cB = h
	goto x
a:
	m.StepsLeft = b
	return 0
aq:
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qx = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(qx)+32))
	if hu == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	qy = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, ht, 8487482)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cD = qy
	hv = qA
aR:
	if cD != 0 {
		goto aS
	}
	hw = -2
aT:
	*(*int32)(unsafe.Add(a, uint32(hv)+32)) = hw
	eD = cD
	goto ar
aQ:
	cD = 0
	hv = hr
	goto aR
aS:
	hw = cD
	goto aT
W:
	if cE == 0 {
		goto aU
	}
	cF = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qG&cF != 0 {
		bD = cF
		goto q
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if hA == 0 {
		goto aV
	}
	eF = hA
aW:
	qJ = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if qJ != 0 {
		bD = cF
		goto q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = qK
	bD = 0
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = hy
	goto at
au:
	qE = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.StepsLeft = b - 1
	Fn20720(m, qE, eE)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto av
aU:
	bD = 1
	goto q
aV:
	m.StepsLeft = b - 1
	qH = Fn21453(m, l0)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if hB == 0 {
		bD = cF
		goto q
	}
	eF = hB
	goto aW
X:
	rf = *(*int32)(unsafe.Add(a, uint32(n)+96))
	m.StepsLeft = b - 1
	Fn20720(m, aM, rf)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = 0
	y = n
	goto o
aX:
	vg = *(*int64)(unsafe.Add(a, uint32(l0)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = eJ
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	hN = 0
	if eI != 0 {
		goto aY
	}
	hO = eJ
aZ:
	if base.B2i32(l0 == hN)|hO != 0 {
		goto f
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qZ&1 == 0 {
		goto f
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+32))
	switch hQ + 2 {
	case 0:
		goto f
	default:
		cJ = hQ
	case 2:
		goto a0
	}
a1:
	if cJ == 0 {
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if hV == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q4 = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, eJ, eI)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	hW = 2
	hX = q4 + hW
	if uint32(hW) < uint32(hX) {
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch hX {
	case 0:
		goto a2
	case 1:
		goto f
	default:
	}
	eK = hY & -32769
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eK
	hZ = *(*int32)(unsafe.Add(a, uint32(cJ)+44))
	if hZ != 0 {
		goto a4
	}
	h0 = eK
a5:
	if h0&256 == 0 {
		goto y
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+36))
	switch h2 + 2 {
	case 0:
		goto y
	default:
		eL = h2
	case 2:
		goto a6
	}
a7:
	if eL == 0 {
		goto y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	if h7 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
y:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if h8 == 0 {
		goto f
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	m.T0[h8].(func(*base.Module, int32))(m, rd)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = vg
	y = n
	goto o
aw:
	qN = *(*int32)(unsafe.Add(a, uint32(n)+100))
	bY = 6
	if cG == 0 {
		bE = bY
		goto s
	}
	if l0 == 0 {
		eH = 35
		goto a8
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if qO&1 == 0 {
		bE = bY
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+32))
	switch hG + 2 {
	case 0:
		bE = bY
		goto s
	default:
		eG = hG
	case 2:
		goto a9
	}
ba:
	if eG == 0 {
		bE = bY
		goto s
	}
	hL = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hL == 0 {
		bE = bY
		goto s
	}
	m.StepsLeft = b - 1
	qT = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, l0, qN, cG)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	bE = qT
s:
	eH = bE
a8:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = eH
	if eH == 0 {
		goto aX
	}
	goto X
a9:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	qP = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(qP)+32))
	if hI == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	qQ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, hH, 8487482)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cH = qQ
	hJ = qS
bc:
	if cH != 0 {
		goto bd
	}
	hK = -2
be:
	*(*int32)(unsafe.Add(a, uint32(hJ)+32)) = hK
	eG = cH
	goto ba
bb:
	cH = 0
	hJ = hF
	goto bc
bd:
	hK = cH
	goto be
ax:
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+8))
	base.MemoryCopy(m, cG, qX, hM)
	goto ay
aY:
	hO = hN
	goto aZ
a0:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q0 = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(q0)+32))
	if hS == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	q1 = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, hR, 8487482)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hT = q3
	cI = q1
bg:
	if cI != 0 {
		goto bh
	}
	hU = -2
bi:
	*(*int32)(unsafe.Add(a, uint32(hT)+32)) = hU
	cJ = cI
	goto a1
bf:
	hT = hP
	cI = 0
	goto bg
bh:
	hU = cI
	goto bi
a2:
	eK = hY | 32768
	goto a3
a4:
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h0 = q7
	goto a5
a6:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q8 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(q8)+32))
	if h4 == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	q9 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, h3, 8495653)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cK = q9
	h5 = rb
bk:
	if cK != 0 {
		goto bl
	}
	h6 = -2
bm:
	*(*int32)(unsafe.Add(a, uint32(h5)+36)) = h6
	eL = cK
	goto a7
bj:
	cK = 0
	h5 = h1
	goto bk
bl:
	h6 = cK
	goto bm
Y:
	if aN == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+940)) = 0
		cA = 8
		cB = h
		goto x
	}
	cA = 8
	cB = h
	goto x
aJ:
	iV = h + 928
	m.StepsLeft = b - 1
	iW = Fn20746(m, l0, iV)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = iW
	if iW != 0 {
		t = l0
		by = l1
		ar = h
		N = y
		a2 = aM
		bz = aN
		bA = b0
		bB = cC
		goto m
	}
	rL = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	G = *(*int32)(unsafe.Add(a, uint32(rL)))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = e0
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = e0
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = e0
	vj = *(*int64)(unsafe.Add(a, uint32(G)+28))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = vj
	rM = *(*int32)(unsafe.Add(a, uint32(G)+52))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = rM
	vk = *(*int64)(unsafe.Add(a, uint32(G)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(G)+36))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(G)+44))
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = vm
	if b4 == bc {
		aF = l0
		L = l1
		aq = h
		aG = y
		V = G
		aH = aM
		aI = aN
		aJ = b0
		aK = cC
		goto g
	}
	iX = 1
	iY = iT + bc - iX
	iZ = 2
	i0 = 0
	f = l0
	q = l1
	c = h
	z = iY
	g = y
	e = iY + iU
	j = aL
	k = cM
	d = G
	i = aM
	A = h9
	o = y + 68
	r = aN
	I = cM << (uint(iZ) % 32)
	s = b0
	P = h + 112
	Q = base.B2i32(uint32(cM) < 65)
	X = l3 & iX
	Y = l3&-2051 | iZ
	Z = base.B2i32(cM == i0) | base.B2i32(h9 == i0)
	aa = iV | 4
	ab = h + 88
	ac = h + 84
	u = cC
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	i2 = 0
	base.MemoryFill(m, c+56, i2, int32(72))
	e1 = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i2 <= base.I32_extend8_s(as) {
		ad = as
		ak = e1
		goto z
	}
	if uint32(as) <= 191 {
		goto bo
	}
	if uint32(as) <= 223 {
		goto bp
	}
	if uint32(as) <= 239 {
		goto bq
	}
	if base.B2i32(as != 240)|base.B2i32(uint32(e) <= uint32(z+4)) != 0 {
		p = 8
		goto b
	}
	i6 = z + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(z)+1))
	i8 = 16711935
	ad = base.I32_rotr(i7&i8, int32(8)) | base.I32_rotr(i7, int32(24))&i8
	ak = i6
z:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ad
	if ad&4096 != 0 {
		goto br
	}
	ja = ak + 1
	if uint32(e) <= uint32(ja) {
		goto bs
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	jb = 2
	jc = ja
	jd = rV << 8
bt:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	v = ak + jb
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = rW | jd
	if ad&128 == 0 {
		goto bu
	}
	b5 = 8
	if uint32(e) <= uint32(v) {
		p = b5
		goto b
	}
	e2 = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e2
	bH = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	c0 = bH & 255
	if 0 <= bH {
		b6 = c0
		b7 = e2
		goto A
	}
	if uint32(bH) <= 4294967231 {
		goto bv
	}
	if uint32(bH) <= 4294967263 {
		goto bw
	}
	if uint32(bH) <= 4294967279 {
		goto bx
	}
	if base.B2i32(bH != -16)|base.B2i32(uint32(e) <= uint32(v+4)) != 0 {
		p = b5
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(v)+1))
	ji = v + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ji
	jj = 16711935
	b6 = base.I32_rotr(jh, int32(24))&jj | base.I32_rotr(jh&jj, int32(8))
	b7 = ji
A:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	w = b7
by:
	if ad&2 == 0 {
		cf = ad
		goto K
	}
	R = 8
	if uint32(e) <= uint32(w) {
		p = R
		goto b
	}
	e3 = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = e3
	bI = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	c1 = bI & 255
	if 0 <= bI {
		b8 = e3
		at = c1
		goto B
	}
	if uint32(bI) <= 4294967231 {
		goto bz
	}
	if uint32(bI) <= 4294967263 {
		goto bA
	}
	if uint32(bI) <= 4294967279 {
		goto bB
	}
	if base.B2i32(bI != -16)|base.B2i32(uint32(e) <= uint32(w+4)) != 0 {
		p = R
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(w)+1))
	jo = w + 5
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jo
	jp = 16711935
	b8 = jo
	at = base.I32_rotr(jn, int32(24))&jp | base.I32_rotr(jn&jp, int32(8))
B:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = jq
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = at
	bd = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bd == jq {
		p = R
		goto b
	}
	jr = bd + 4
	r9 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	sa = *(*int32)(unsafe.Add(a, uint32(j)+52))
	c2 = r9 + sa
	if base.B2i32(uint32(c2) < uint32(jr))|base.B2i32(uint32(c2) <= uint32(jr)) != 0 {
		p = R
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if 3 < uint32((S-1)&255) {
		p = R
		goto b
	}
	js = *(*int32)(unsafe.Add(a, uint32(bd)))
	jt = 16711935
	e4 = base.I32_rotr(js&jt, int32(8)) | base.I32_rotr(js, int32(24))&jt
	if uint32(e4) <= uint32(at) {
		p = R
		goto b
	}
	e5 = bd + 5
	sb = base.I32_div_u_s(c2-e5, S)
	if uint32(sb) <= uint32(e4) {
		p = R
		goto b
	}
	c3 = e5 + S*at
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if S == 1 {
		be = ju
		goto L
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	jv = sc | ju<<8
	if S == 2 {
		be = jv
		goto L
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	jw = sd | jv<<8
	if S == 3 {
		be = jw
		goto L
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+3)))
	be = se | jw<<8
L:
	jx = S & 3
	e6 = 0
	if 4 <= uint32(S) {
		goto bC
	}
	jD = e6
	jE = e6
bD:
	jF = jx
	e7 = bd + (jD + (at+1)*S) + 5
	jG = jE
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jH = sf | jG<<8
	jI = 1
	jJ = jF - jI
	if jJ != 0 {
		jF = jJ
		e7 = e7 + jI
		jG = jH
		goto bE
	}
	b9 = jH
bF:
	if uint32(b9) <= uint32(be-1) {
		p = R
		goto b
	}
	jK = 1
	jL = e5 + (e4+jK)*S
	if uint32(c2-jL) < uint32(b9-jK) {
		p = R
		goto b
	}
	if b9 != be {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	cf = ad
K:
	if cf&4 != 0 {
		goto bH
	}
	fm = cf
bI:
	if fm&8 != 0 {
		goto bJ
	}
	K = fm
bK:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = hm
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = hm
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 65536
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = hm
	if K&16 != 0 {
		goto bL
	}
bM:
	if K&32 != 0 {
		goto bN
	}
bO:
	if K&64 != 0 {
		goto bP
	}
bQ:
	if K&256 != 0 {
		goto bR
	}
	if K&512 == 0 {
		goto Z
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c)+916))
	dh = sB
bS:
	if uint32(e) <= uint32(dh+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = dh + 2
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kI = 8
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = base.I32_extend16_s(kH<<(uint(kI)%32)|int32(uint32(kH)>>(uint(kI)%32))) << 6
Z:
	if K&8192 != 0 {
		goto bT
	}
bU:
	if K&16384 != 0 {
		goto bV
	}
bW:
	if K&1024 != 0 {
		goto bX
	}
bY:
	if K&2048 != 0 {
		goto bZ
	}
b0:
	di = K & -32768
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 0 {
		goto b2
	}
	bP = c + 916
	ck = 8
	D = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(e) <= uint32(D) {
		aR = ck
		goto t
	}
	kR = D + 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kR
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	dj = bQ & 255
	if 0 <= bQ {
		cl = dj
		goto C
	}
	if uint32(bQ) <= 4294967231 {
		goto b3
	}
	if uint32(bQ) <= 4294967263 {
		goto b4
	}
	if uint32(bQ) <= 4294967279 {
		goto b5
	}
	if base.B2i32(bQ != -16)|base.B2i32(uint32(e) <= uint32(D+4)) != 0 {
		aR = ck
		goto t
	}
	kS = *(*int32)(unsafe.Add(a, uint32(D)+1))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 5
	kT = 16711935
	cl = base.I32_rotr(kS, int32(24))&kT | base.I32_rotr(kS&kT, int32(8))
C:
	*(*int32)(unsafe.Add(a, uint32(c+924))) = cl
	aR = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aR
	if aR == 0 {
		di = (di - 1) & di
		goto b1
	}
	cm = aR
M:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if kV == 0 {
		p = cm
		goto b
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if sI != 0 {
		goto b6
	}
	p = cm
b:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = p
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
g:
	u1 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+22)))
	if u1 != 0 {
		goto b7
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(aq)+920)) = 0
	t = aF
	by = L
	ar = aq
	N = aG
	a2 = aH
	bz = aI
	bA = aJ
	bB = aK
	goto m
b9:
	eW = aO + cV<<1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+1)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if W == 2 {
		goto ca
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+2)))
	iy = rC | (iw<<8 | ix<<16)
cb:
	bF = iy + (l2 - eT)
	goto r
h:
	bG = -1
	goto aD
aB:
	rl = base.B2i32(W == 1)
	if W == 1 {
		goto cc
	}
	cP = 3
cd:
	if uint32(b2) < uint32(id+cP) {
		goto h
	}
	if W == 1 {
		goto ce
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ie = b1
	cQ = E + 5
	ig = rn<<8 | ro<<16
cf:
	if uint32(cQ) < uint32(cO) {
		goto h
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ih = ig | rp
	if uint32(b2) < uint32(cQ+ih*cP) {
		goto h
	}
	cR = ih
	cS = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cR) <= uint32(cS) {
		goto h
	}
	eN = 1
	cT = int32(uint32(cR+cS) >> (uint(eN) % 32))
	eO = cQ + cT*cP
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+1)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if W == eN {
		goto ch
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+2)))
	b3 = rq | (ii<<8 | ij<<16)
ci:
	rr = base.B2i32(uint32(b3) < uint32(l2))
	if uint32(b3) < uint32(l2) {
		goto cj
	}
	ik = cS
ck:
	if uint32(b3) < uint32(l2) {
		goto cl
	}
	il = cT
cm:
	if l2 != b3 {
		cR = il
		cS = ik
		goto cg
	}
	bF = cT
	goto r
cc:
	cP = 2
	goto cd
ce:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	ie = E + 3
	cQ = b1
	ig = rm << 8
	goto cf
ch:
	b3 = ij<<8 | ii
	goto ci
cj:
	ik = cT + eN
	goto ck
cl:
	il = cR
	goto cm
aC:
	cU = 2
	rs = base.B2i32(W == cU)
	if W == cU {
		goto cn
	}
	cV = 3
co:
	if uint32(b2) < uint32(id+cV) {
		goto h
	}
	if W == cU {
		goto cp
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	im = b1
	cW = E + 5
	in = ru<<8 | rv<<16
cq:
	if uint32(cW) < uint32(cO) {
		goto h
	}
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	eP = in | rw
	io = cV * 3
	if base.B2i32(uint32(b2) < uint32(cW+eP*io))|base.B2i32(eP == 0) != 0 {
		goto h
	}
	eQ = 0
	eR = eP
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(uint32(eQ+eR) >> 1)
	aO = cW + eS*io
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(W != 2) == 0 {
		goto cs
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	is = 8
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	it = 16
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	eT = rA | (ip<<(uint(is)%32) | iq<<(uint(it)%32))
	iu = ry<<(uint(is)%32) | rz<<(uint(it)%32)
	iv = 5
ct:
	if uint32(l2) < uint32(eT) {
		goto cu
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+iv))))
	if uint32(l2) <= uint32(iu|rB) {
		goto b9
	}
	eU = eS + 1
	eV = eR
cv:
	if uint32(eU) < uint32(eV) {
		eQ = eU
		eR = eV
		goto cr
	}
	goto h
cn:
	cV = cU
	goto co
cp:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	im = E + 3
	cW = b1
	in = rt << 8
	goto cq
cs:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	ir = 8
	eT = iq<<(uint(ir)%32) | ip
	iu = rx << (uint(ir) % 32)
	iv = 3
	goto ct
cu:
	eU = eQ
	eV = eS
	goto cv
ca:
	iy = ix<<8 | iw
	goto cb
aE:
	*(*int32)(unsafe.Add(a, uint32(h)+920)) = 16
	t = l0
	by = l1
	ar = h
	N = y
	a2 = aM
	bz = aN
	bA = b0
	bB = cC
	goto m
aF:
	iG = eC
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = iG + 4
	if O&4 != cZ {
		iG = cZ
		goto cw
	}
	iH = 1
	iI = *(*int32)(unsafe.Add(a, uint32(bb+(bG+iH)*O+cZ+iH)))
	iJ = 16711935
	iK = base.I32_rotr(iI&iJ, int32(8)) | base.I32_rotr(iI, int32(24))&iJ
	if iF == 0 {
		b4 = iK
		goto aI
	}
	iL = iK
	iM = cZ
	goto aG
cx:
	aF = aU
	L = aV
	aq = aE
	aG = aW
	V = aY
	aH = aZ
	aI = a0
	aJ = a1
	aK = ba
	goto g
aa:
	if av&128 == 0 {
		aw = av
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if cn == 0 {
		aw = av
		goto k
	}
	kX = cn + 4
	sL = *(*int32)(unsafe.Add(a, uint32(j)+48))
	sM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	dk = sL + sM
	if uint32(dk) < uint32(kX) {
		aw = av
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kY = *(*int32)(unsafe.Add(a, uint32(cn)))
	kZ = 16711935
	if uint32(base.I32_rotr(kY&kZ, int32(8))|base.I32_rotr(kY, int32(24))&kZ) <= uint32(fv) {
		aw = av
		goto k
	}
	k0 = dk - cn
	k1 = 4
	sN = base.I32_div_s(k0-k1, k1)
	if uint32(sN) < uint32(fv) {
		aw = av
		goto k
	}
	k2 = kX + fv<<2
	if uint32(dk) < uint32(k2+4) {
		aw = av
		goto k
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = 16711935
	k5 = base.I32_rotr(k3&k4, int32(8)) | base.I32_rotr(k3, int32(24))&k4
	if uint32(k0) <= uint32(k5) {
		aw = av
		goto k
	}
	m.StepsLeft = b - 1
	sO = Fn21470(m, f, j, cn+k5, dk, A, k, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	if sO == 0 {
		goto cy
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aw = sQ
k:
	if aw&4 != 0 {
		goto cz
	}
	af = aw
cA:
	if af&8 == 0 {
		goto u
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if ta == 0 {
		goto u
	}
	ax = 1
	lo = int32(uint32(af)>>4)&ax + int32(uint32(af)>>5)&ax + int32(uint32(af)>>6)&ax + int32(uint32(af)>>8)&ax + int32(uint32(af)>>9)&ax + int32(uint32(af)>>13)&ax + int32(uint32(af)>>14)&ax + int32(uint32(af)>>10)&ax + int32(uint32(af)>>11)&ax
	if lo == 0 {
		goto u
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lp = c + 928
	m.StepsLeft = b - 1
	tc = Fn21471(m, f, j, tb, lo, lp, 4, A, k, 0)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if tc != 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if am&16 != 0 {
		goto cB
	}
	fz = 0
	lr = lp
cC:
	if am&32 != 0 {
		goto cD
	}
	dq = fz
cE:
	if am&64 != 0 {
		goto cF
	}
	dr = dq
cG:
	if am&256 != 0 {
		goto cH
	}
	ds = dr
cI:
	if am&512 != 0 {
		goto cJ
	}
	dt = ds
cK:
	if am&8192 != 0 {
		goto cL
	}
	du = dt
cM:
	if am&16384 != 0 {
		goto cN
	}
	dv = du
cO:
	if am&1024 != 0 {
		goto cP
	}
	lv = dv
cQ:
	if am&2048 != 0 {
		goto cR
	}
cS:
	if am&768 != 256 {
		goto u
	}
	tx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tx
u:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+104))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if lz == 0 {
		goto cT
	}
	pu = base.I64_extend_i32_s(lz) * 11796480
	bg = base.I32_wrap_i64(int64(uint64(pu>>63+pu+32768) >> 16))
	fC = 0
	fD = c + 928
	if fD != 0 {
		goto cU
	}
cV:
	tz = *(*int32)(unsafe.Add(a, uint32(c)+928))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+932))
	dE = tz
	fS = l6
	fT = 0 - l6
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dE
	l7 = 65536
	if base.B2i32(ly == l7)&base.B2i32(lx == l7) == 0 {
		goto cX
	}
cY:
	if fA|fB != 0 {
		goto cZ
	}
c0:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+120))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if gp|gq != 0 {
		goto c1
	}
	gr = m3
	gs = m2
c2:
	tE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if tE != 0 {
		goto c3
	}
c4:
	dW = 1
	dX = 0
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tG&dW == dX {
		goto c5
	}
	if k != 0 {
		goto c6
	}
	ai = dW
	ap = dX
	aj = 0
d:
	vz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(g)+84))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	if oe != 0 {
		goto c7
	}
	cy = gr
	cz = gs
c8:
	vI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o))) = vJ
	uc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(uc)
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = cz
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = cy
	if ai == 0 {
		goto c9
	}
da:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+128))
	vK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(aC))) = vL
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 0
	ud = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ue = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ud|ue != 0 {
		goto ab
	}
	uf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uf != 65536 {
		goto ab
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ug == 65536 {
		of = 2
		goto db
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 1
	of = 3
db:
	if X != 0 {
		goto dc
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if gN != 0 {
		goto dd
	}
	ok = 32
	ol = 6
	om = (cy + ok) >> (uint(ol) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = om
	gO = om
	ed = (cz + ok) >> (uint(ol) % 32)
ac:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = ed
	if gO|ed != 0 {
		goto de
	}
df:
	uh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	on = Fn20717(m, f, uh, Y)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = on
	if ai == 0 {
		goto dg
	}
	oF = on
dh:
	vO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = vP
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(oe)
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = vD
	if oF != 0 {
		goto di
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+84))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	if eh != 0 {
		goto dj
	}
dk:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if o4 == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if uY == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ej = f
	gW = q
	gX = o4
	gY = c
	gZ = g
	g0 = e
	g1 = j
	g2 = k
	g3 = d
	g4 = i
	g5 = A
	g6 = o
	g7 = r
	g8 = I
	g9 = s
	ha = P
	hb = Q
	hc = X
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hn = u
ad:
	uZ = *(*int32)(unsafe.Add(a, uint32(ej)+100))
	m.StepsLeft = b - 1
	Fn20720(m, uZ, gX)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	aU = ej
	aV = gW
	aE = gY
	aW = gZ
	aX = g0
	bl = g1
	bm = g2
	aY = g3
	aZ = g4
	bn = g5
	bo = g6
	a0 = g7
	bp = g8
	a1 = g9
	bq = ha
	br = hb
	bs = hc
	bt = hd
	bu = he
	bv = hf
	bw = hg
	bx = hh
	ba = hn
n:
	o5 = *(*int32)(unsafe.Add(a, uint32(aE)+916))
	if uint32(o5) < uint32(aX) {
		f = aU
		q = aV
		c = aE
		z = o5
		g = aW
		e = aX
		j = bl
		k = bm
		d = aY
		i = aZ
		A = bn
		o = bo
		r = a0
		I = bp
		s = a1
		P = bq
		Q = br
		X = bs
		Y = bt
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		u = ba
		goto bn
	}
	goto cx
b6:
	m.StepsLeft = b - 1
	Fn20720(m, i1, kV)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(c)+928))
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = kW
	if kW != 0 {
		aF = f
		L = q
		aq = c
		aG = g
		V = d
		aH = i
		aI = r
		aJ = s
		aK = u
		goto g
	}
	sK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = sK
	goto aa
bo:
	if !(uint32(e) <= uint32(e1)) {
		i3 = z + 2
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i3
		rN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		ad = rN | as<<8 - 32768
		ak = i3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bp:
	if !(uint32(e) <= uint32(z+2)) {
		i4 = z + 3
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i4
		rO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
		rP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		ad = rO | (as<<16 | rP<<8) - 12582912
		ak = i4
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bq:
	if !(uint32(e) <= uint32(z+3)) {
		i5 = z + 4
		*(*int32)(unsafe.Add(a, uint32(c)+916)) = i5
		rQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3)))
		rR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
		rS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
		ad = rQ | (as<<24 | rR<<16 | rS<<8) + 536870912
		ak = i5
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
br:
	i9 = ak + 2
	if !(uint32(e) <= uint32(i9)) {
		rT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
		rU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
		jb = 3
		jc = i9
		jd = rT<<8 | rU<<16
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 8
	aF = f
	L = q
	aq = c
	aG = g
	V = d
	aH = i
	aI = r
	aJ = s
	aK = u
	goto g
bu:
	w = v
	goto by
bv:
	if uint32(e) <= uint32(e2) {
		p = b5
		goto b
	}
	je = v + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = je
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	b6 = rX | c0<<8 - 32768
	b7 = je
	goto A
bw:
	if uint32(e) <= uint32(v+2) {
		p = b5
		goto b
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	jf = v + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jf
	b6 = rY | (c0<<16 | rZ<<8) - 12582912
	b7 = jf
	goto A
bx:
	if uint32(e) <= uint32(v+3) {
		p = b5
		goto b
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	jg = v + 4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jg
	b6 = r0 | (c0<<24 | r2<<16 | r1<<8) + 536870912
	b7 = jg
	goto A
c:
	kU = 8
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = kU
	cm = kU
	goto M
bz:
	if uint32(e) <= uint32(e3) {
		p = R
		goto b
	}
	jk = w + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jk
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	b8 = jk
	at = r3 | c1<<8 - 32768
	goto B
bA:
	if uint32(e) <= uint32(w+2) {
		p = R
		goto b
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	jl = w + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jl
	b8 = jl
	at = r4 | (c1<<16 | r5<<8) - 12582912
	goto B
bB:
	if uint32(e) <= uint32(w+3) {
		p = R
		goto b
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	jm = w + 4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = jm
	b8 = jm
	at = r6 | (c1<<24 | r8<<16 | r7<<8) + 536870912
	goto B
bC:
	jy = e6
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = jy + 4
	if S&4 != c4 {
		jy = c4
		goto dl
	}
	jz = 1
	jA = *(*int32)(unsafe.Add(a, uint32(bd+(at+jz)*S+c4+jz)))
	jB = 16711935
	jC = base.I32_rotr(jA&jB, int32(8)) | base.I32_rotr(jA, int32(24))&jB
	if jx == 0 {
		b9 = jC
		goto bF
	}
	jD = c4
	jE = jC
	goto bD
bG:
	jM = jL + be - 1
	c5 = jM + (b9 - be)
	e8 = jM
	ca = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = 1
	c6 = e8 + jN
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	c8 = c7&63 + jN
	jO = 192
	if c7&jO == jO {
		goto dn
	}
	if base.I32_extend8_s(c7) < 0 {
		goto do
	}
	if 64 <= uint32(c7) {
		goto dp
	}
	jR = c6 + c8
	if uint32(c5) < uint32(jR) {
		au = ca
		goto N
	}
	cb = jR
O:
	jS = c8 + ca
	if uint32(cb) < uint32(c5) {
		e8 = cb
		ca = jS
		goto dm
	}
	au = jS
N:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = au
	if au == 0 {
		cf = ad
		goto K
	}
	if uint32(au) <= 64 {
		goto dq
	}
	jU = 0
	m.StepsLeft = b - 1
	jV = Fn20723(m, i1, 4, jU, au, jU, c+928)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(c)+928))
	if jW != 0 {
		p = jW
		goto b
	}
	jX = 1
	bf = jV
dr:
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(jX)
	bJ = b8
	F = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(bJ) {
		goto c
	}
	jY = 1
	J = bJ + jY
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = J
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	jZ = c9 & 63
	j0 = au - F
	if uint32(jZ) < uint32(j0) {
		goto dt
	}
	x = j0
du:
	j1 = 192
	if c9&j1 == j1 {
		goto dv
	}
	if base.I32_extend8_s(c9) < 0 {
		goto dw
	}
	if 64 <= uint32(c9) {
		goto dx
	}
	if uint32(e) < uint32(x+J) {
		goto c
	}
	if x == 0 {
		goto dy
	}
	ff = x & 3
	if uint32(x) < 4 {
		goto dz
	}
	fg = 0
	bK = bf + F<<2
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = fg + bJ
	ce = 2
	ki = cd + ce
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ki
	sh = int32(*(*int8)(unsafe.Add(a, uint32(cd+1))))
	*(*int32)(unsafe.Add(a, uint32(bK))) = sh << (uint(ce) % 32)
	kj = cd + 3
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kj
	fh = 4
	si = int32(*(*int8)(unsafe.Add(a, uint32(ki))))
	*(*int32)(unsafe.Add(a, uint32(bK+fh))) = si << (uint(ce) % 32)
	kk = cd + fh
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kk
	sj = int32(*(*int8)(unsafe.Add(a, uint32(kj))))
	*(*int32)(unsafe.Add(a, uint32(bK+8))) = sj << (uint(ce) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = cd + 5
	sk = int32(*(*int8)(unsafe.Add(a, uint32(kk))))
	*(*int32)(unsafe.Add(a, uint32(bK+12))) = sk << (uint(ce) % 32)
	de = fg + fh
	if x&-4 != de {
		fg = de
		bK = bK + 16
		goto dA
	}
	kl = de + F
	km = de + bJ + 1
	if ff == 0 {
		al = km
		ae = kl
		goto e
	}
	kn = km
	fi = kl
dB:
	ko = ff
	fj = bf + fi<<2
	fk = kn
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = 1
	fl = fk + kp
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fl
	sl = int32(*(*int8)(unsafe.Add(a, uint32(fk))))
	*(*int32)(unsafe.Add(a, uint32(fj))) = sl << 2
	kq = ko - kp
	if kq != 0 {
		ko = kq
		fj = fj + 4
		fk = fl
		goto dC
	}
	al = fl
	ae = ff + fi
e:
	if uint32(ae) < uint32(au) {
		bJ = al
		F = ae
		goto ds
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cf = sm
	goto K
dn:
	jP = c6 + c8<<2
	if uint32(jP) <= uint32(c5) {
		cb = jP
		goto O
	}
	au = ca
	goto N
do:
	cb = c6
	goto O
dp:
	jQ = c6 + c8<<1
	if uint32(jQ) <= uint32(c5) {
		cb = jQ
		goto O
	}
	au = ca
	goto N
dq:
	jT = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jT
	jX = 0
	bf = jT
	goto dr
dt:
	x = jZ + jY
	goto du
dv:
	if uint32(e) < uint32(J+x<<2) {
		goto c
	}
	if x == 0 {
		goto dD
	}
	j2 = x
	e9 = J
	fa = bf + F<<2
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = (base.I32_rotr(j3&16711743, int32(8)) | base.I32_rotr(j3, int32(24))&16711935) << 2
	j4 = 4
	fb = e9 + j4
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fb
	j5 = j2 - 1
	if j5 != 0 {
		j2 = j5
		e9 = fb
		fa = fa + j4
		goto dE
	}
	al = fb
	ae = x + F
	goto e
dD:
	al = J
	ae = F
	goto e
dw:
	if x == 0 {
		goto dF
	}
	j6 = x << 2
	if j6 != 0 {
		goto dG
	}
dH:
	al = J
	ae = x + F
	goto e
dF:
	al = J
	ae = F
	goto e
dG:
	base.MemoryFill(m, bf+F<<2, int32(0), j6)
	goto dH
dx:
	if uint32(e) < uint32(J+x<<1) {
		goto c
	}
	if x == 0 {
		goto dI
	}
	if x == 1 {
		goto dJ
	}
	j7 = x & -2
	j8 = F + j7
	j9 = j7
	da = J
	db = bf + F<<2
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	cc = 8
	dc = 2
	*(*int32)(unsafe.Add(a, uint32(db))) = base.I32_extend16_s(ka<<(uint(cc)%32)|int32(uint32(ka)>>(uint(cc)%32))) << (uint(dc) % 32)
	kb = da + dc
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kb
	kc = 4
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(kb))))
	*(*int32)(unsafe.Add(a, uint32(db+kc))) = base.I32_extend16_s(kd<<(uint(cc)%32)|int32(uint32(kd)>>(uint(cc)%32))) << (uint(dc) % 32)
	dd = da + kc
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = dd
	ke = j9 - dc
	if ke != 0 {
		j9 = ke
		da = dd
		db = db + cc
		goto dK
	}
	if x&1 == 0 {
		al = dd
		ae = j8
		goto e
	}
	fc = j8
	fd = dd
dL:
	fe = 2
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	kg = 8
	*(*int32)(unsafe.Add(a, uint32(bf+fc<<(uint(fe)%32)))) = base.I32_extend16_s(kf<<(uint(kg)%32)|int32(uint32(kf)>>(uint(kg)%32))) << (uint(fe) % 32)
	kh = fd + fe
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kh
	al = kh
	ae = fc + 1
	goto e
dI:
	al = J
	ae = F
	goto e
dJ:
	fc = F
	fd = J
	goto dL
dy:
	al = J
	ae = F
	goto e
dz:
	kn = J
	fi = F
	goto dB
bH:
	bL = c + 916
	cg = 8
	B = *(*int32)(unsafe.Add(a, uint32(bL)))
	if uint32(e) <= uint32(B) {
		aP = cg
		goto v
	}
	kr = B + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kr
	bM = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	df = bM & 255
	if 0 <= bM {
		ch = df
		goto D
	}
	if uint32(bM) <= 4294967231 {
		goto dM
	}
	if uint32(bM) <= 4294967263 {
		goto dN
	}
	if uint32(bM) <= 4294967279 {
		goto dO
	}
	if base.B2i32(bM != -16)|base.B2i32(uint32(e) <= uint32(B+4)) != 0 {
		aP = cg
		goto v
	}
	ks = *(*int32)(unsafe.Add(a, uint32(B)+1))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 5
	kt = 16711935
	ch = base.I32_rotr(ks, int32(24))&kt | base.I32_rotr(ks&kt, int32(8))
D:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	aP = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aP
	if aP != 0 {
		cm = aP
		goto M
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fm = st
	goto bI
dM:
	if uint32(e) <= uint32(kr) {
		aP = cg
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 2
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ch = sn | df<<8 - 32768
	goto D
dN:
	if uint32(e) <= uint32(B+2) {
		aP = cg
		goto v
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 3
	ch = so | (df<<16 | sp<<8) - 12582912
	goto D
dO:
	if uint32(e) <= uint32(B+3) {
		aP = cg
		goto v
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = B + 4
	ch = sq | (df<<24 | ss<<16 | sr<<8) + 536870912
	goto D
bJ:
	bN = c + 916
	ci = 8
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(e) <= uint32(C) {
		aQ = ci
		goto w
	}
	ku = C + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ku
	bO = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	dg = bO & 255
	if 0 <= bO {
		cj = dg
		goto E
	}
	if uint32(bO) <= 4294967231 {
		goto dP
	}
	if uint32(bO) <= 4294967263 {
		goto dQ
	}
	if uint32(bO) <= 4294967279 {
		goto dR
	}
	if base.B2i32(bO != -16)|base.B2i32(uint32(e) <= uint32(C+4)) != 0 {
		aQ = ci
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(C)+1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 5
	kw = 16711935
	cj = base.I32_rotr(kv, int32(24))&kw | base.I32_rotr(kv&kw, int32(8))
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	aQ = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = aQ
	if aQ != 0 {
		cm = aQ
		goto M
	}
	sA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	K = sA
	goto bK
dP:
	if uint32(e) <= uint32(ku) {
		aQ = ci
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 2
	su = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	cj = su | dg<<8 - 32768
	goto E
dQ:
	if uint32(e) <= uint32(C+2) {
		aQ = ci
		goto w
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 3
	cj = sv | (dg<<16 | sw<<8) - 12582912
	goto E
dR:
	if uint32(e) <= uint32(C+3) {
		aQ = ci
		goto w
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = C + 4
	cj = sx | (dg<<24 | sz<<16 | sy<<8) + 536870912
	goto E
bL:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fn+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fn + 2
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	ky = 8
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = base.I32_extend16_s(kx<<(uint(ky)%32)|int32(uint32(kx)>>(uint(ky)%32))) << 6
	goto bM
bN:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fo+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fo + 2
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kA = 8
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = base.I32_extend16_s(kz<<(uint(kA)%32)|int32(uint32(kz)>>(uint(kA)%32))) << 6
	goto bO
bP:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fp+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fp + 2
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(fp))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kC = 8
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = base.I32_extend16_s(kB<<(uint(kC)%32)|int32(uint32(kB)>>(uint(kC)%32))) << 4
	goto bQ
bR:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fq+1) {
		goto c
	}
	kD = fq + 2
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = kD
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kF = 8
	kG = base.I32_extend16_s(kE<<(uint(kF)%32)|int32(uint32(kE)>>(uint(kF)%32))) << 6
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kG
	if K&512 != 0 {
		dh = kD
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kG
	goto Z
bT:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fr+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fr + 2
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kK = 8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = base.I32_extend16_s(kJ<<(uint(kK)%32)|int32(uint32(kJ)>>(uint(kK)%32))) << 4
	goto bU
bV:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fs+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fs + 2
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(fs))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kM = 8
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = base.I32_extend16_s(kL<<(uint(kM)%32)|int32(uint32(kL)>>(uint(kM)%32))) << 4
	goto bW
bX:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(ft+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = ft + 2
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(ft))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kO = 8
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = base.I32_extend16_s(kN<<(uint(kO)%32)|int32(uint32(kN)>>(uint(kO)%32))) << 6
	goto bY
bZ:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+916))
	if uint32(e) <= uint32(fu+1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+916)) = fu + 2
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = 0
	kQ = 8
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = base.I32_extend16_s(kP<<(uint(kQ)%32)|int32(uint32(kP)>>(uint(kQ)%32))) << 6
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 0
	av = K
	goto aa
b3:
	if uint32(e) <= uint32(kR) {
		aR = ck
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 2
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	cl = sC | dj<<8 - 32768
	goto C
b4:
	if uint32(e) <= uint32(D+2) {
		aR = ck
		goto t
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 3
	cl = sD | (dj<<16 | sE<<8) - 12582912
	goto C
b5:
	if uint32(e) <= uint32(D+3) {
		aR = ck
		goto t
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = D + 4
	cl = sF | (dj<<24 | sH<<16 | sG<<8) + 536870912
	goto C
cB:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	tg = *(*int32)(unsafe.Add(a, uint32(c)+928))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = tf + tg<<2
	fz = 1
	lr = aa
	goto cC
cy:
	lq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lq == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if te == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ej = f
	gW = q
	gX = lq
	gY = c
	gZ = g
	g0 = e
	g1 = j
	g2 = k
	g3 = d
	g4 = i
	g5 = A
	g6 = o
	g7 = r
	g8 = I
	g9 = s
	ha = P
	hb = Q
	hc = X
	hd = Y
	he = Z
	hf = aa
	hg = ab
	hh = ac
	hn = u
	goto ad
cz:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if sR == 0 {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dl == 0 {
		goto F
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if 129 <= uint32(dl) {
		goto dS
	}
	bR = c + 928
	k8 = dl
dT:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	k9 = Fn21471(m, f, j, sW, k8, bR, 2, A, k, 0)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+924)) = k9
	if k9 != 0 {
		goto P
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dm == 0 {
		goto P
	}
	la = dm & 3
	lb = 0
	lc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 4 <= uint32(dm) {
		goto dU
	}
	lj = lb
dV:
	lk = lj << 2
	dp = lk + lc
	ll = la
	fy = bR + lk
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	s7 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = s6 + s7
	lm = 4
	ln = ll - 1
	if ln != 0 {
		dp = dp + lm
		ll = ln
		fy = fy + lm
		goto dW
	}
P:
	if bR == c+928 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn20720(m, k6, bR)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto a
	}
F:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	af = s9
	goto cA
dS:
	k7 = 0
	m.StepsLeft = b - 1
	sS = Fn20723(m, k6, 4, k7, dl, k7, c+924)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(c)+924))
	if sU != 0 {
		goto F
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = sS
	k8 = sV
	goto dT
dU:
	dn = 0
	ld = lb
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = dn + lc
	sY = *(*int32)(unsafe.Add(a, uint32(co)))
	do = bR + dn
	sZ = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(co))) = sY + sZ
	fw = 4
	le = co + fw
	s0 = *(*int32)(unsafe.Add(a, uint32(le)))
	s1 = *(*int32)(unsafe.Add(a, uint32(do+fw)))
	*(*int32)(unsafe.Add(a, uint32(le))) = s0 + s1
	lf = 8
	lg = co + lf
	s2 = *(*int32)(unsafe.Add(a, uint32(lg)))
	s3 = *(*int32)(unsafe.Add(a, uint32(do+lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = s2 + s3
	lh = 12
	li = co + lh
	s4 = *(*int32)(unsafe.Add(a, uint32(li)))
	s5 = *(*int32)(unsafe.Add(a, uint32(do+lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = s4 + s5
	fx = ld + fw
	if dm&-4 != fx {
		dn = dn + 16
		ld = fx
		goto dX
	}
	if la == 0 {
		goto P
	}
	lj = fx
	goto dV
cD:
	th = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ti = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th + ti<<2
	dq = fz + 1
	goto cE
cF:
	tj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	tk = *(*int32)(unsafe.Add(a, uint32(c+928|dq<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = tj + tk
	dr = dq + 1
	goto cG
cH:
	tl = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ls = 2
	tm = *(*int32)(unsafe.Add(a, uint32(c+928+dr<<(uint(ls)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = tl + tm<<(uint(ls)%32)
	ds = dr + 1
	goto cI
cJ:
	tn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	lt = 2
	to = *(*int32)(unsafe.Add(a, uint32(c+928+ds<<(uint(lt)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tn + to<<(uint(lt)%32)
	dt = ds + 1
	goto cK
cL:
	tp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	tq = *(*int32)(unsafe.Add(a, uint32(c+928+dt<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = tp + tq
	du = dt + 1
	goto cM
cN:
	tr = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ts = *(*int32)(unsafe.Add(a, uint32(c+928+du<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = tr + ts
	dv = du + 1
	goto cO
cP:
	tt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lu = 2
	tu = *(*int32)(unsafe.Add(a, uint32(c+928+dv<<(uint(lu)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = tt + tu<<(uint(lu)%32)
	lv = dv + 1
	goto cQ
cR:
	tv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	lw = 2
	tw = *(*int32)(unsafe.Add(a, uint32(c+928+lv<<(uint(lw)%32))))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = tv + tw<<(uint(lw)%32)
	goto cS
cT:
	lA = 0
	dE = 65536
	fS = lA
	fT = lA
	goto cW
cU:
	if bg <= -2949121 {
		goto dY
	}
	fJ = 14408027
	if bg < 2949121 {
		dw = fJ
		dx = fC
		dy = bg
		goto Q
	}
	lE = bg - 2949121
	ty = base.I32_div_u_s(lE, int32(5898240))
	lF = ty + 1
	lG = lF & 7
	if 41287680 <= uint32(lE) {
		goto dZ
	}
	lM = bg
d0:
	fL = fJ
	fM = lM
	fN = 0
	fO = lG
	fK = fL
	lN = fM
	lO = fN
	lP = fO
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = lN - 5898240
	lR = 0 - lO
	lS = lP - 1
	if lS != 0 {
		fL = lR
		fM = lQ
		fN = fK
		fO = lS
		fK = fL
		lN = fM
		lO = fN
		lP = fO
		goto d1
	}
	dw = lR
	dx = fK
	dy = lQ
Q:
	lT = 1
	dz = dw
	dA = dx
	dB = dy
	dC = lT
	dD = lT
	fP = 25204992
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = (dz + dD) >> (uint(dC) % 32)
	lV = (dA + dD) >> (uint(dC) % 32)
	lW = *(*int32)(unsafe.Add(a, uint32(fP)))
	if dB < 0 {
		goto d3
	}
	fQ = dz - lV
	fR = dA + lU
	lX = dB - lW
d4:
	lY = 1
	lZ = dC + lY
	if lZ != 23 {
		dz = fQ
		dA = fR
		dB = lX
		dC = lZ
		dD = dD << (uint(lY) % 32)
		fP = fP + 4
		goto d2
	}
	l4 = 128
	l5 = 8
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = (fR + l4) >> (uint(l5) % 32)
	*(*int32)(unsafe.Add(a, uint32(fD))) = (fQ + l4) >> (uint(l5) % 32)
	goto cV
dY:
	fE = 14408027
	fG = fC
	fI = bg
	lB = fE
	fF = fG
	fH = fI
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = fH + 5898240
	lD = 0 - lB
	if uint32(fH) < 4286119936 {
		fE = fF
		fG = lD
		fI = lC
		lB = fE
		fF = fG
		fH = fI
		goto d5
	}
	dw = fF
	dx = lD
	dy = lC
	goto Q
dZ:
	lH = lF & 2040
	lI = 47185920
	lJ = bg - int32(uint32(lH-8)>>3)*lI - lI
	lK = lH
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = lK - 8
	if lL != 0 {
		lK = lL
		goto d6
	}
	if lG == 0 {
		dw = fJ
		dx = fC
		dy = lJ
		goto Q
	}
	lM = lJ
	goto d0
d3:
	fQ = dz + lV
	fR = dA - lU
	lX = dB + lW
	goto d4
cX:
	pv = base.I64_extend_i32_s(ly)
	pw = pv * base.I64_extend_i32_s(fS)
	eo = 63
	ep = 32768
	eq = 16
	vn = int64(uint64(pw+pw>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(vn)
	px = base.I64_extend_i32_s(dE)
	py = pv * px
	vo = int64(uint64(py+py>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(vo)
	pz = base.I64_extend_i32_s(lx)
	pA = px * pz
	vp = int64(uint64(pA+pA>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(vp)
	pB = base.I64_extend_i32_s(fT) * pz
	vq = int64(uint64(pB+pB>>(uint(eo)%64)+ep) >> (uint(eq) % 64))
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(vq)
	goto cY
cZ:
	l8 = 0
	if fB != 0 {
		goto d7
	}
	mz = l8
d8:
	if fA != 0 {
		goto d9
	}
	m0 = l8
ea:
	m1 = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = m1
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = m0
	*(*int32)(unsafe.Add(a, uint32(c)+928)) = m1
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+932)) = dV - mz
	ct = c + 40
	ay = c + 928
	if base.B2i32(ct == dV)|base.B2i32(ay == dV) == dV {
		goto eb
	}
ec:
	vt = *(*int64)(unsafe.Add(a, uint32(c)+936))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(c)+928))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = vu
	goto c0
d7:
	pC = base.I64_extend_i32_s(fB) * 11796480
	bh = base.I32_wrap_i64(int64(uint64(pC>>63+pC+32768) >> 16))
	fU = 0
	if bh <= -2949121 {
		goto ed
	}
	f0 = 16777216
	if bh < 2949121 {
		dF = bh
		dG = f0
		dH = fU
		goto R
	}
	mc = bh - 2949121
	tA = base.I32_div_u_s(mc, int32(5898240))
	md = tA + 1
	me = md & 7
	if 41287680 <= uint32(mc) {
		goto ee
	}
	mk = bh
ef:
	f1 = mk
	f3 = f0
	f4 = 0
	f5 = me
	ml = f1
	f2 = f3
	mm = f4
	mn = f5
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = ml - 5898240
	mp = 0 - mm
	mq = mn - 1
	if mq != 0 {
		f1 = mo
		f3 = mp
		f4 = f2
		f5 = mq
		ml = f1
		f2 = f3
		mm = f4
		mn = f5
		goto eg
	}
	dF = mo
	dG = mp
	dH = f2
R:
	mr = 1
	dI = dF
	dJ = dG
	dK = mr
	dL = dH
	dM = mr
	f6 = 25204992
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = (dJ + dM) >> (uint(dK) % 32)
	mt = (dL + dM) >> (uint(dK) % 32)
	mu = *(*int32)(unsafe.Add(a, uint32(f6)))
	if dI < 0 {
		goto ei
	}
	cp = dJ - mt
	cq = dL + ms
	mv = dI - mu
ej:
	mw = 1
	mx = dK + mw
	if mx != 23 {
		dI = mv
		dJ = cp
		dK = mx
		dL = cq
		dM = dM << (uint(mw) % 32)
		f6 = f6 + 4
		goto eh
	}
	f7 = 0
	pD = base.I64_extend_i32_s(cp)
	tB = base.B2i32(cp < f7)
	if cp < f7 {
		goto ek
	}
	er = pD
el:
	if er == 0 {
		goto em
	}
	pE = base.I64_extend_i32_s(cq)
	if cq < 0 {
		goto en
	}
	pF = pE
eo:
	vr = base.I64_div_u_s(pF<<16+int64(uint64(er)>>1), er)
	f8 = base.I32_wrap_i64(vr)
ep:
	if tB^base.B2i32(cq < 0) != 0 {
		goto eq
	}
	my = f8
er:
	mz = my
	goto d8
ed:
	fW = bh
	fX = 16777216
	fZ = fU
	fV = fW
	l9 = fX
	fY = fZ
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = fV + 5898240
	mb = 0 - l9
	if uint32(fV) < 4286119936 {
		fW = ma
		fX = fY
		fZ = mb
		fV = fW
		l9 = fX
		fY = fZ
		goto es
	}
	dF = ma
	dG = fY
	dH = mb
	goto R
ee:
	mf = md & 2040
	mg = 47185920
	mh = bh - int32(uint32(mf-8)>>3)*mg - mg
	mi = mf
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = mi - 8
	if mj != 0 {
		mi = mj
		goto et
	}
	if me == 0 {
		dF = mh
		dG = f0
		dH = fU
		goto R
	}
	mk = mh
	goto ef
ei:
	cp = dJ + mt
	cq = dL - ms
	mv = dI + mu
	goto ej
ek:
	er = 0 - pD
	goto el
em:
	f8 = 2147483647
	goto ep
en:
	pF = 0 - pE
	goto eo
eq:
	my = f7 - f8
	goto er
d9:
	pG = base.I64_extend_i32_s(fA) * 11796480
	bi = base.I32_wrap_i64(int64(uint64(pG>>63+pG+32768) >> 16))
	f9 = 0
	if bi <= -2949121 {
		goto eu
	}
	gf = 16777216
	if bi < 2949121 {
		dN = bi
		dO = gf
		dP = f9
		goto S
	}
	mD = bi - 2949121
	tC = base.I32_div_u_s(mD, int32(5898240))
	mE = tC + 1
	mF = mE & 7
	if 41287680 <= uint32(mD) {
		goto ev
	}
	mL = bi
ew:
	gg = mL
	gi = gf
	gj = 0
	gk = mF
	mM = gg
	gh = gi
	mN = gj
	mO = gk
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = mM - 5898240
	mQ = 0 - mN
	mR = mO - 1
	if mR != 0 {
		gg = mP
		gi = mQ
		gj = gh
		gk = mR
		mM = gg
		gh = gi
		mN = gj
		mO = gk
		goto ex
	}
	dN = mP
	dO = mQ
	dP = gh
S:
	mS = 1
	dQ = dN
	dR = dO
	dS = mS
	dT = dP
	dU = mS
	gl = 25204992
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = (dR + dU) >> (uint(dS) % 32)
	mU = (dT + dU) >> (uint(dS) % 32)
	mV = *(*int32)(unsafe.Add(a, uint32(gl)))
	if dQ < 0 {
		goto ez
	}
	cr = dR - mU
	cs = dT + mT
	mW = dQ - mV
eA:
	mX = 1
	mY = dS + mX
	if mY != 23 {
		dQ = mW
		dR = cr
		dS = mY
		dT = cs
		dU = dU << (uint(mX) % 32)
		gl = gl + 4
		goto ey
	}
	gm = 0
	pH = base.I64_extend_i32_s(cr)
	tD = base.B2i32(cr < gm)
	if cr < gm {
		goto eB
	}
	es = pH
eC:
	if es == 0 {
		goto eD
	}
	pI = base.I64_extend_i32_s(cs)
	if cs < 0 {
		goto eE
	}
	pJ = pI
eF:
	vs = base.I64_div_u_s(pJ<<16+int64(uint64(es)>>1), es)
	gn = base.I32_wrap_i64(vs)
eG:
	if tD^base.B2i32(cs < 0) != 0 {
		goto eH
	}
	mZ = gn
eI:
	m0 = mZ
	goto ea
eu:
	gb = bi
	gc = 16777216
	ge = f9
	ga = gb
	mA = gc
	gd = ge
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = ga + 5898240
	mC = 0 - mA
	if uint32(ga) < 4286119936 {
		gb = mB
		gc = gd
		ge = mC
		ga = gb
		mA = gc
		gd = ge
		goto eJ
	}
	dN = mB
	dO = gd
	dP = mC
	goto S
ev:
	mG = mE & 2040
	mH = 47185920
	mI = bi - int32(uint32(mG-8)>>3)*mH - mH
	mJ = mG
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = mJ - 8
	if mK != 0 {
		mJ = mK
		goto eK
	}
	if mF == 0 {
		dN = mI
		dO = gf
		dP = f9
		goto S
	}
	mL = mI
	goto ew
ez:
	cr = dR + mU
	cs = dT - mT
	mW = dQ + mV
	goto eA
eB:
	es = 0 - pH
	goto eC
eD:
	gn = 2147483647
	goto eG
eE:
	pJ = 0 - pI
	goto eF
eH:
	mZ = gm - gn
	goto eI
eb:
	pK = int64(*(*int32)(unsafe.Add(a, uint32(ct)+12)))
	pL = int64(*(*int32)(unsafe.Add(a, uint32(ay)+12)))
	pM = pK * pL
	a4 = 63
	a5 = 32768
	a6 = 16
	pN = int64(*(*int32)(unsafe.Add(a, uint32(ct)+8)))
	pO = int64(*(*int32)(unsafe.Add(a, uint32(ay)+4)))
	pP = pN * pO
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = base.I32_wrap_i64(int64(uint64(pM+pM>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pP+pP>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pQ = int64(*(*int32)(unsafe.Add(a, uint32(ay)+8)))
	pR = pK * pQ
	pS = int64(*(*int32)(unsafe.Add(a, uint32(ay))))
	pT = pN * pS
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = base.I32_wrap_i64(int64(uint64(pR+pR>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pT+pT>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pU = int64(*(*int32)(unsafe.Add(a, uint32(ct)+4)))
	pV = pL * pU
	pW = int64(*(*int32)(unsafe.Add(a, uint32(ct))))
	pX = pO * pW
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = base.I32_wrap_i64(int64(uint64(pV+pV>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pX+pX>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	pY = pU * pQ
	pZ = pS * pW
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.I32_wrap_i64(int64(uint64(pY+pY>>(uint(a4)%64)+a5)>>(uint(a6)%64))) + base.I32_wrap_i64(int64(uint64(pZ+pZ>>(uint(a4)%64)+a5)>>(uint(a6)%64)))
	goto ec
c1:
	p0 = base.I64_extend_i32_s(gp)
	vv = int64(*(*int32)(unsafe.Add(a, uint32(c)+48)))
	p1 = p0 * vv
	et = 63
	eu = 32768
	ev = 16
	p2 = base.I64_extend_i32_s(gq)
	vw = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	p3 = p2 * vw
	vx = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	p4 = vx * p0
	vy = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	p5 = vy * p2
	gr = m3 + gp - (base.I32_wrap_i64(int64(uint64(p4+p4>>(uint(et)%64)+eu)>>(uint(ev)%64))) + base.I32_wrap_i64(int64(uint64(p5+p5>>(uint(et)%64)+eu)>>(uint(ev)%64))))
	gs = gq + m2 - (base.I32_wrap_i64(int64(uint64(p1+p1>>(uint(et)%64)+eu)>>(uint(ev)%64))) + base.I32_wrap_i64(int64(uint64(p3+p3>>(uint(et)%64)+eu)>>(uint(ev)%64))))
	goto c2
ae:
	if Q != 0 {
		goto eL
	}
	m6 = 0
	m.StepsLeft = b - 1
	m7 = Fn20723(m, i, 4, m6, k, m6, c+920)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if tI == 0 {
		bS = 1
		ag = m7
		goto af
	}
	ai = 1
	ap = 0
	aj = m7
	goto d
c6:
	m5 = 0
	if A == m5 {
		ai = dW
		ap = dX
		aj = m5
		goto d
	}
	goto ae
eM:
	if Z == 0 {
		goto ae
	}
	m4 = 0
	ai = 1
	ap = m4
	aj = m4
	goto d
c3:
	tF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if tF != 0 {
		goto eM
	}
	goto c4
c5:
	ai = dW
	ap = dX
	aj = 0
	goto d
af:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tJ&1 != 0 {
		goto eN
	}
	if I == 0 {
		goto G
	}
	base.MemoryCopy(m, ag, A, I)
G:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if tK&2 == 0 {
		goto T
	}
	tL = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if tL == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 65 <= uint32(gt) {
		goto eO
	}
	H = gt
	ah = c + 400
eP:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ne = 6
	if ah == 0 {
		aA = ne
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bj == 0 {
		aA = ne
		goto i
	}
	bT = 8
	nf = bj + 4
	tQ = *(*int32)(unsafe.Add(a, uint32(j)+48))
	tR = *(*int32)(unsafe.Add(a, uint32(j)+52))
	d1 = tQ + tR
	if base.B2i32(uint32(d1) < uint32(nf))|base.B2i32(uint32(d1) <= uint32(nf)) != 0 {
		aA = bT
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if 3 < uint32((T-1)&255) {
		aA = bT
		goto i
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bj)))
	nh = 16711935
	gu = base.I32_rotr(ng&nh, int32(8)) | base.I32_rotr(ng, int32(24))&nh
	if uint32(gu) <= uint32(d0) {
		aA = bT
		goto i
	}
	gv = bj + 5
	tS = base.I32_div_u_s(d1-gv, T)
	if uint32(tS) <= uint32(gu) {
		aA = bT
		goto i
	}
	d2 = gv + T*d0
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	if T == 1 {
		bk = ni
		goto U
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	nj = tT | ni<<8
	if T == 2 {
		bk = nj
		goto U
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+2)))
	nk = tU | nj<<8
	if T == 3 {
		bk = nk
		goto U
	}
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+3)))
	bk = tV | nk<<8
U:
	nl = T & 3
	gw = 0
	if 4 <= uint32(T) {
		goto eQ
	}
	nr = gw
	ns = gw
eR:
	gx = nr + (d0+1)*T + bj + 5
	nt = ns
	nu = nl
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	nv = tW | nt<<8
	nw = 1
	nx = nu - nw
	if nx != 0 {
		gx = gx + nw
		nt = nv
		nu = nx
		goto eS
	}
	cu = nv
eT:
	if uint32(cu) <= uint32(bk-1) {
		aA = bT
		goto i
	}
	ny = 1
	nz = gv + (gu+ny)*T
	if uint32(d1-nz) < uint32(cu-ny) {
		aA = bT
		goto i
	}
	nA = 0
	if base.B2i32(H == nA)|base.B2i32(cu == bk) != 0 {
		gE = base.B2i32(H != nA)
		goto ag
	}
	nB = nz + bk - 1
	d4 = nB + (cu - bk)
	cv = nB
	l = 0
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	nC = d5 & 63
	nD = H - l
	if uint32(nC) < uint32(nD) {
		goto eV
	}
	U = nD
eW:
	an = cv + 1
	nE = 192
	if d5&nE == nE {
		goto eX
	}
	if base.I32_extend8_s(d5) < 0 {
		goto eY
	}
	if 64 <= uint32(d5) {
		goto eZ
	}
	if uint32(d4) < uint32(an+U) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	cw = 1
	gC = ah + l<<2
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+cv))))
	*(*int32)(unsafe.Add(a, uint32(gC))) = tZ
	gD = cw + 1
	if uint32(U) <= uint32(cw) {
		goto e1
	}
	if uint32(cw+l) < uint32(H) {
		cw = gD
		gC = gC + 4
		goto e0
	}
e1:
	az = cv + gD
	ao = gD + l - 1
l:
	nP = base.B2i32(uint32(ao) < uint32(H))
	if uint32(H) <= uint32(ao) {
		gE = nP
		goto ag
	}
	if uint32(az) < uint32(d4) {
		cv = az
		l = ao
		goto eU
	}
	gE = nP
ag:
	if gE != 0 {
		goto e2
	}
	nQ = 0
e3:
	aA = nQ
i:
	cx = aA
V:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = cx
	if cx != 0 {
		goto e4
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if nR != 0 {
		goto e5
	}
e6:
	if ah == c+400 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn20720(m, i, ah)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
T:
	d9 = 0
	aS = *(*int32)(unsafe.Add(a, uint32(f)+784))
	if aS == d9 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if nX == 0 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(k) < uint32(nY) {
		goto e7
	}
	ea = nY
e8:
	gI = ea << 2
	if gI != 0 {
		goto e9
	}
fa:
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(ea) < uint32(eb) {
		goto fb
	}
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(n1)
	if eb == n1 {
		goto ah
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	n2 = t3
fc:
	n3 = eb
	gJ = n2
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if t4 == 0 {
		goto fe
	}
	t5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(t5)
	t6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n5 = t6 | 32768
ff:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n5
	ec = *(*int32)(unsafe.Add(a, uint32(aS)+60))
	if ec == 0 {
		ai = d9
		ap = bS
		aj = ag
		goto d
	}
	n6 = ec & 7
	n7 = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	n8 = 0
	if 8 <= uint32(ec) {
		goto fg
	}
	ob = n8
fh:
	gL = n7 + ob<<2
	oc = n6
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = -131072
	od = oc - 1
	if od != 0 {
		gL = gL + 4
		oc = od
		goto fi
	}
fj:
	ai = 0
	ap = bS
	aj = ag
	goto d
eL:
	bS = 0
	ag = c + 656
	goto af
eN:
	m8 = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if m8 == 0 {
		goto fk
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(m9) < uint32(k) {
		goto fl
	}
	dY = k
fm:
	na = dY << 2
	if na == 0 {
		dZ = dY
		goto ai
	}
	base.MemoryCopy(m, ag, m8, na)
	dZ = dY
ai:
	if uint32(k) <= uint32(dZ) {
		goto G
	}
	nb = dZ << 2
	nc = I - nb
	if nc == 0 {
		goto G
	}
	base.MemoryFill(m, nb+ag, int32(0), nc)
	goto G
fk:
	dZ = 0
	goto ai
fl:
	dY = m9
	goto fm
aj:
	if Q == 0 {
		goto fn
	}
fo:
	ai = 1
	ap = bS
	aj = 0
	goto d
e4:
	if c+400 != ah {
		goto fp
	}
fq:
	goto aj
eO:
	nd = 0
	m.StepsLeft = b - 1
	tM = Fn20723(m, i, 4, nd, gt, nd, c+920)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(c)+920))
	if tO != 0 {
		goto aj
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = tP
	ah = tM
	goto eP
eQ:
	nm = gw
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = nm + 4
	if T&4 != d3 {
		nm = d3
		goto fr
	}
	nn = 1
	no = *(*int32)(unsafe.Add(a, uint32(bj+(d0+nn)*T+d3+nn)))
	np = 16711935
	nq = base.I32_rotr(no&np, int32(8)) | base.I32_rotr(no, int32(24))&np
	if nl == 0 {
		cu = nq
		goto eT
	}
	nr = d3
	ns = nq
	goto eR
eV:
	U = nC + 1
	goto eW
eX:
	if uint32(d4) < uint32(an+U<<2) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	gy = an
	d6 = 1
	gz = ah + l<<2
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(gy)))
	nG = 16711935
	*(*int32)(unsafe.Add(a, uint32(gz))) = base.I32_rotr(nF&nG, int32(8)) | base.I32_rotr(nF, int32(24))&nG
	nH = gy + 4
	nI = d6 + 1
	if uint32(U) <= uint32(d6) {
		goto ft
	}
	if uint32(d6+l) < uint32(H) {
		gy = nH
		d6 = nI
		gz = gz + 4
		goto fs
	}
ft:
	az = nH
	ao = nI + l - 1
	goto l
eY:
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	nJ = H + (l ^ -1)
	nK = U - 1
	if uint32(nJ) < uint32(nK) {
		goto fu
	}
	gA = nK
fv:
	nL = gA<<2 + 4
	if nL != 0 {
		goto fw
	}
fx:
	az = an
	ao = gA + l + 1
	goto l
fu:
	gA = nJ
	goto fv
fw:
	base.MemoryFill(m, ah+l<<2, int32(0), nL)
	goto fx
eZ:
	if uint32(d4) < uint32(an+U<<1) {
		cx = 8
		goto V
	}
	if base.B2i32(U == 0)|base.B2i32(uint32(H) <= uint32(l)) != 0 {
		az = an
		ao = l
		goto l
	}
	d7 = an
	d8 = 1
	gB = ah + l<<2
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = 1
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(d7+nM))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	*(*int32)(unsafe.Add(a, uint32(gB))) = tX | tY<<8
	nN = d7 + 2
	nO = d8 + nM
	if uint32(U) <= uint32(d8) {
		goto fz
	}
	if uint32(d8+l) < uint32(H) {
		d7 = nN
		d8 = nO
		gB = gB + 4
		goto fy
	}
fz:
	az = nN
	ao = nO + l - 1
	goto l
e2:
	nQ = 8
	goto e3
e5:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	nS = nR
	gF = ah
	gG = t0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if uint32(nT) < uint32(k) {
		goto fB
	}
fC:
	nV = 4
	nW = nS - 1
	if nW != 0 {
		nS = nW
		gF = gF + nV
		gG = gG + nV
		goto fA
	}
	goto e6
fB:
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 0 <= gH {
		goto fD
	}
	nU = 0 - (2-gH)&-4
fE:
	*(*int32)(unsafe.Add(a, uint32(ag+nT<<2))) = nU
	goto fC
fD:
	nU = (gH + 2) & 2147483644
	goto fE
e7:
	ea = k
	goto e8
e9:
	base.MemoryCopy(m, nX, ag, gI)
	goto fa
ah:
	t7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n5 = t7 & -32769
	goto ff
fb:
	nZ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	n0 = (eb - ea) << 2
	if n0 != 0 {
		goto fF
	}
fG:
	t2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(t2)
	n2 = nZ
	goto fc
fF:
	base.MemoryFill(m, nZ+gI, int32(0), n0)
	goto fG
fe:
	n4 = n3 - 1
	if n4 != 0 {
		n3 = n4
		gJ = gJ + 4
		goto fd
	}
	goto ah
fg:
	n9 = n8
	bU = n7
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bU))) = ew
	*(*int64)(unsafe.Add(a, uint32(bU+24))) = ew
	*(*int64)(unsafe.Add(a, uint32(bU+16))) = ew
	oa = 8
	*(*int64)(unsafe.Add(a, uint32(bU+oa))) = ew
	gK = n9 + oa
	if ec&-8 != gK {
		n9 = gK
		bU = bU + 32
		goto fH
	}
	if n6 == 0 {
		goto fj
	}
	ob = gK
	goto fh
fp:
	m.StepsLeft = b - 1
	Fn20720(m, i, ah)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	goto fq
fn:
	m.StepsLeft = b - 1
	Fn20720(m, i, ag)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto fo
c7:
	aB = c + 24
	gM = 0
	if base.B2i32(o == gM)|base.B2i32(aB == gM) == gM {
		goto fI
	}
fJ:
	qm = base.I64_extend_i32_s(gs)
	vE = int64(*(*int32)(unsafe.Add(a, uint32(g)+80)))
	qn = qm * vE
	ex = 63
	ey = 32768
	ez = 16
	ua = *(*int32)(unsafe.Add(a, uint32(g)+88))
	qo = base.I64_extend_i32_s(gr)
	vF = int64(*(*int32)(unsafe.Add(a, uint32(g)+76)))
	qp = qo * vF
	vG = int64(*(*int32)(unsafe.Add(a, uint32(g)+72)))
	qq = qm * vG
	ub = *(*int32)(unsafe.Add(a, uint32(g)+84))
	vH = int64(*(*int32)(unsafe.Add(a, uint32(g)+68)))
	qr = vH * qo
	cy = base.I32_wrap_i64(int64(uint64(qq+qq>>(uint(ex)%64)+ey)>>(uint(ez)%64))) + (ub + base.I32_wrap_i64(int64(uint64(qr+qr>>(uint(ex)%64)+ey)>>(uint(ez)%64))))
	cz = base.I32_wrap_i64(int64(uint64(qn+qn>>(uint(ex)%64)+ey)>>(uint(ez)%64))) + (ua + base.I32_wrap_i64(int64(uint64(qp+qp>>(uint(ex)%64)+ey)>>(uint(ez)%64))))
	goto c8
fI:
	p6 = int64(*(*int32)(unsafe.Add(a, uint32(o)+12)))
	p7 = int64(*(*int32)(unsafe.Add(a, uint32(aB)+12)))
	p8 = p6 * p7
	a7 = 63
	a8 = 32768
	a9 = 16
	p9 = int64(*(*int32)(unsafe.Add(a, uint32(o)+8)))
	qa = int64(*(*int32)(unsafe.Add(a, uint32(aB)+4)))
	qb = p9 * qa
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = base.I32_wrap_i64(int64(uint64(p8+p8>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qb+qb>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qc = int64(*(*int32)(unsafe.Add(a, uint32(aB)+8)))
	qd = p6 * qc
	qe = int64(*(*int32)(unsafe.Add(a, uint32(aB))))
	qf = p9 * qe
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = base.I32_wrap_i64(int64(uint64(qd+qd>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qf+qf>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qg = int64(*(*int32)(unsafe.Add(a, uint32(o)+4)))
	qh = p7 * qg
	qi = int64(*(*int32)(unsafe.Add(a, uint32(o))))
	qj = qa * qi
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = base.I32_wrap_i64(int64(uint64(qh+qh>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(qj+qj>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	qk = qg * qc
	ql = qe * qi
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.I32_wrap_i64(int64(uint64(qk+qk>>(uint(a7)%64)+a8)>>(uint(a9)%64))) + base.I32_wrap_i64(int64(uint64(ql+ql>>(uint(a7)%64)+a8)>>(uint(a9)%64)))
	goto fJ
c9:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = aj
	goto da
dc:
	og = 32
	oh = 6
	oi = (cy + og) >> (uint(oh) % 32)
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oi
	gO = oi
	ed = (cz + og) >> (uint(oh) % 32)
	goto ac
dd:
	vM = int64(*(*int32)(unsafe.Add(a, uint32(gN)+16)))
	qs = 2097152
	qt = 22
	oj = base.I32_wrap_i64(int64(uint64(vM*base.I64_extend_i32_s(cy)+qs) >> (uint(qt) % 64)))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oj
	vN = int64(*(*int32)(unsafe.Add(a, uint32(gN)+20)))
	gO = oj
	ed = base.I32_wrap_i64(int64(uint64(vN*base.I64_extend_i32_s(cz)+qs) >> (uint(qt) % 64)))
	goto ac
de:
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = of
	goto df
dg:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+784))
	if aT == 0 {
		goto H
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if oo == 0 {
		goto H
	}
	op = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(k) < uint32(op) {
		goto fK
	}
	ee = op
fL:
	gP = ee << 2
	if gP != 0 {
		goto fM
	}
fN:
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(ee) < uint32(ef) {
		goto fO
	}
	os = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(os)
	if ef == os {
		goto ak
	}
	uk = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ot = uk
fP:
	gQ = ot
	ou = ef
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if ul == 0 {
		goto fR
	}
	um = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(um)
	un = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ow = un | 32768
fS:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ow
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	if eg == 0 {
		goto H
	}
	ox = eg & 7
	oy = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	oz = 0
	if 8 <= uint32(eg) {
		goto fT
	}
	oC = oz
fU:
	gS = oy + oC<<2
	oD = ox
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = -131072
	oE = oD - 1
	if oE != 0 {
		gS = gS + 4
		oD = oE
		goto fV
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = A
	if ap != 0 {
		goto fW
	}
fX:
	uq = *(*int32)(unsafe.Add(a, uint32(c)+920))
	oF = uq
	goto dh
fK:
	ee = k
	goto fL
fM:
	base.MemoryCopy(m, oo, A, gP)
	goto fN
ak:
	uo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ow = uo & -32769
	goto fS
fO:
	oq = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	or = (ef - ee) << 2
	if or != 0 {
		goto fY
	}
fZ:
	uj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+781)) = uint8(uj)
	ot = oq
	goto fP
fY:
	base.MemoryFill(m, oq+gP, int32(0), or)
	goto fZ
fR:
	ov = ou - 1
	if ov != 0 {
		gQ = gQ + 4
		ou = ov
		goto fQ
	}
	goto ak
fT:
	oA = oz
	bV = oy
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bV))) = eA
	*(*int64)(unsafe.Add(a, uint32(bV+24))) = eA
	*(*int64)(unsafe.Add(a, uint32(bV+16))) = eA
	oB = 8
	*(*int64)(unsafe.Add(a, uint32(bV+oB))) = eA
	gR = oA + oB
	if eg&-8 != gR {
		oA = gR
		bV = bV + 32
		goto f0
	}
	if ox == 0 {
		goto H
	}
	oC = gR
	goto fU
fW:
	m.StepsLeft = b - 1
	Fn20720(m, i, aj)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	goto fX
di:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if oG == 0 {
		aU = f
		aV = q
		aE = c
		aW = g
		aX = e
		bl = j
		bm = k
		aY = d
		aZ = i
		bn = A
		bo = o
		a0 = r
		bp = I
		a1 = s
		bq = P
		br = Q
		bs = X
		bt = Y
		bu = Z
		bv = aa
		bw = ab
		bx = ac
		ba = u
		goto n
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ur != 0 {
		ej = f
		gW = q
		gX = oG
		gY = c
		gZ = g
		g0 = e
		g1 = j
		g2 = k
		g3 = d
		g4 = i
		g5 = A
		g6 = o
		g7 = r
		g8 = I
		g9 = s
		ha = P
		hb = Q
		hc = X
		hd = Y
		he = Z
		hf = aa
		hg = ab
		hh = ac
		hn = u
		goto ad
	}
	aU = f
	aV = q
	aE = c
	aW = g
	aX = e
	bl = j
	bm = k
	aY = d
	aZ = i
	bn = A
	bo = o
	a0 = r
	bp = I
	a1 = s
	bq = P
	br = Q
	bs = X
	bt = Y
	bu = Z
	bv = aa
	bw = ab
	bx = ac
	ba = u
	goto n
dj:
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+108)))
	us = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(us) < uint32(ut+(uu+eh)) {
		goto al
	}
	if gT != 0 {
		goto f1
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 0
	oJ = eh
f3:
	oK = oJ << 3
	if oK != 0 {
		goto f4
	}
f5:
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	if oL != 0 {
		goto f6
	}
f7:
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+108)))
	oM = uH << 1
	if oM != 0 {
		goto f8
	}
f9:
	uK = *(*int32)(unsafe.Add(a, uint32(aD)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = uK
	oN = 0
	if d != 0 {
		goto ga
	}
gb:
	goto dk
al:
	m.StepsLeft = b - 1
	oH = Fn20724(m, d, eh, gT)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = oH
	if oH == 0 {
		goto gc
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if oI == 0 {
		t = f
		by = q
		ar = c
		N = g
		a2 = i
		bz = r
		bA = s
		bB = u
		goto m
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if uA == 0 {
		t = f
		by = q
		ar = c
		N = g
		a2 = i
		bz = r
		bA = s
		bB = u
		goto m
	}
	uB = *(*int32)(unsafe.Add(a, uint32(f)+100))
	m.StepsLeft = b - 1
	Fn20720(m, uB, oI)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	t = f
	by = q
	ar = c
	N = g
	a2 = i
	bz = r
	bA = s
	bB = u
	goto m
f1:
	uv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if uint32(uv) < uint32(uw+(ux+gT)) {
		goto al
	}
	goto f2
gc:
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+110)))
	oJ = uz
	goto f3
f4:
	uD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	uE = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	base.MemoryCopy(m, uD, uE, oK)
	goto f5
f6:
	uF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	uG = *(*int32)(unsafe.Add(a, uint32(aD)+116))
	base.MemoryCopy(m, uF, uG, oL)
	goto f7
f8:
	uI = *(*int32)(unsafe.Add(a, uint32(d)+68))
	uJ = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	base.MemoryCopy(m, uI, uJ, oM)
	goto f9
ga:
	uL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if uL != 0 {
		goto gd
	}
	oR = oN
ge:
	uQ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gU
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gU
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	oS = uR + uS
	*(*uint16)(unsafe.Add(a, uint32(d)+22)) = uint16(oS)
	uT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	oT = uT + oR
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(oT)
	uU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	oU = uQ + uU
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	oW = oS & 65535
	if oV != 0 {
		goto gf
	}
	oX = gU
gg:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gV = oW << 3
	if oY != 0 {
		goto gh
	}
	oZ = 0
gi:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o0 != 0 {
		goto gj
	}
	o1 = 0
gk:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = o1
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if uV != 0 {
		goto gl
	}
gm:
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if o2 != 0 {
		goto gn
	}
	o3 = 0
gp:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = o3
	goto gb
gd:
	uM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ei = uM
	oO = oN
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	uP = uN + uO
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(uP)
	oP = oO + 1
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	if uint32(oP) < uint32(oQ) {
		ei = ei + 2
		oO = oP
		goto gq
	}
	oR = oQ
	goto ge
gf:
	oX = oV + oW
	goto gg
gh:
	oZ = oY + gV
	goto gi
gj:
	o1 = o0 + oT&65535<<1
	goto gk
gl:
	uW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = uW + gV
	uX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = uX + gV
	goto gm
gn:
	o3 = o2 + oU<<5
	goto gp
b7:
	u2 = *(*int32)(unsafe.Add(a, uint32(V)+36))
	*(*int32)(unsafe.Add(a, uint32(L)+124)) = u2
	vQ = *(*int64)(unsafe.Add(a, uint32(V)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+116)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(V)+20))
	*(*int64)(unsafe.Add(a, uint32(L)+108)) = vR
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = 1869968492
	goto b8
aK:
	m.StepsLeft = b - 1
	Fn20748(m, o6)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(N))) = o7 - 1
	goto aN
aO:
	o8 = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if o8 == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+784))
	if a3 == 0 {
		goto I
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if o9 == 0 {
		goto I
	}
	pa = *(*int32)(unsafe.Add(a, uint32(N)+100))
	pb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(pa) < uint32(pb) {
		goto gr
	}
	ek = pb
gs:
	hi = ek << 2
	if hi != 0 {
		goto gt
	}
gu:
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(ek) < uint32(el) {
		goto gv
	}
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(pe)
	if el == pe {
		goto an
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pf = u5
gw:
	hj = pf
	pg = el
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if u6 == 0 {
		goto gy
	}
	u7 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(u7)
	u8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u8 | 32768
gz:
	em = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	if em == 0 {
		goto I
	}
	pi = em & 7
	pj = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	pk = 0
	if 8 <= uint32(em) {
		goto gA
	}
	pn = pk
gB:
	hl = pj + pn<<2
	po = pi
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = -131072
	pp = po - 1
	if pp != 0 {
		hl = hl + 4
		po = pp
		goto gC
	}
I:
	pq = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if pq == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn20720(m, a2, pq)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = 0
am:
	m.StepsLeft = b - 1
	Fn20720(m, a2, N)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+940)) = 0
	pr = *(*int32)(unsafe.Add(a, uint32(t)+128))
	vS = *(*int64)(unsafe.Add(a, uint32(ar)+136))
	*(*int64)(unsafe.Add(a, uint32(pr)+8)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(ar)+128))
	*(*int64)(unsafe.Add(a, uint32(pr))) = vT
	vc = *(*int32)(unsafe.Add(a, uint32(t)+128))
	*(*int64)(unsafe.Add(a, uint32(vc)+16)) = bB
	vd = *(*int32)(unsafe.Add(a, uint32(t)+128))
	ps = vd
	pt = bA
	goto aP
gr:
	ek = pa
	goto gs
gt:
	base.MemoryCopy(m, o9, o8, hi)
	goto gu
an:
	u9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u9 & -32769
	goto gz
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	pd = (el - ek) << 2
	if pd != 0 {
		goto gD
	}
gE:
	u4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+781)) = uint8(u4)
	pf = pc
	goto gw
gD:
	base.MemoryFill(m, hi+pc, int32(0), pd)
	goto gE
gy:
	ph = pg - 1
	if ph != 0 {
		hj = hj + 4
		pg = ph
		goto gx
	}
	goto an
gA:
	pl = pk
	bW = pj
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = -562945658585088
	*(*int64)(unsafe.Add(a, uint32(bW))) = eB
	*(*int64)(unsafe.Add(a, uint32(bW+24))) = eB
	*(*int64)(unsafe.Add(a, uint32(bW+16))) = eB
	pm = 8
	*(*int64)(unsafe.Add(a, uint32(bW+pm))) = eB
	hk = pl + pm
	if em&-8 != hk {
		pl = hk
		bW = bW + 32
		goto gF
	}
	if pi == 0 {
		goto I
	}
	pn = hk
	goto gB
}
func Fn24822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var in, c, e, f, i, a1, d, qC, ax, io, qD, ds, ip, a2, fo, qE int32
	var iq, ir, fp, is, it, qF, qG, qH, qI, dt, qJ, ay, iu, qK, du, iv int32
	var a3, fq, qL, iw, ix, fr, iy, iz, qM, qN, qO, qP, dv, qQ, ce, fs int32
	var iA, qR, qS, dw, iB, a4, dx, qT, iC, ft, iD, iE, qU, qV, qW, qX int32
	var qY, iF, iG, iH, iI, iJ, iK, iL, qZ, cf, iM, iN, iO, q0, q1, dy int32
	var iP, a5, dz, q2, iQ, fu, iR, iS, q3, q4, q5, q6, q7, q8, iT, fv int32
	var iU, fw, fx, iV, fy, cg, iW, fz, iX, q9, ch, iY, iZ, i0, ra, rb int32
	var dA, i1, a6, dB, rc, i2, fA, i3, i4, rd, re, rf, rg, rh, ri, fB int32
	var i5, fC, i6, fD, i7, i8, fE, i9, ja, rj, rk, jb, rl, rm, rn, jc int32
	var a7, ro, rp, rq, rr, jd, rs, rt, ru, je, rv, rw, ci, rx, ry, rz int32
	var rA, fF, rB, rC, V, I, jf, jg, rD, rE, az, rF, jh, fG, ji, rG int32
	var rH, rI, rJ, cj, rK, jj, jk, fH, rL, fI, fJ, rM, fK, jl, J, jm int32
	var jn, jo, aA, fL, jp, rN, rO, rP, ck, rQ, dC, jq, rR, rS, jr, rT int32
	var a8, G, fM, rU, fN, rV, js, rW, rX, rY, rZ, k, r0, dD, a9, fO int32
	var r1, r2, r3, jt, r4, r5, fP, ju, r6, dE, fQ, r7, r8, jv, r9, sa int32
	var jw, jx, sb, jy, sc, sd, se, jz, fR, sf, sg, jA, jB, sh, jC, si int32
	var sj, sk, jD, sl, sm, cl, cm, sn, cn, so, sp, sq, jE, jF, dF, dG int32
	var sr, ss, jG, jH, jI, st, su, sv, sw, sx, l, sy, dH, ba, fS, sz int32
	var sA, sB, jJ, sC, sD, fT, jK, sE, dI, fU, sF, sG, jL, sH, sI, jM int32
	var jN, sJ, jO, sK, sL, sM, jP, fV, sN, sO, jQ, jR, sP, jS, sQ, sR int32
	var sS, jT, sT, sU, co, cp, sV, cq, sW, sX, sY, jU, sZ, s0, s1, s2 int32
	var s3, dJ, fW, jV, fX, dK, s4, jW, cr, A, s5, aB, jX, jY, D, jZ int32
	var s6, j0, s7, j1, s8, j2, s9, j3, ta, j4, tb, B, aC, j5, tc, dL int32
	var j6, bb, fY, td, j7, j8, fZ, j9, ka, te, tf, tg, th, dM, ti, kb int32
	var kc, aD, kd, tj, dN, ke, bc, f0, tk, kf, kg, f1, kh, ki, tl, tm int32
	var tn, to, dO, kj, tp, f2, tq, kk, kl, tr, aE, km, ts, dP, kn, bd int32
	var f3, tt, ko, kp, f4, kq, kr, tu, tv, tw, tx, dQ, ty, tz, ks, be int32
	var tA, kt, tB, ku, tC, kv, f5, kw, kx, dR, f6, ky, f7, kz, aF, kA int32
	var kB, tD, dS, kC, bf, f8, tE, kD, kE, f9, kF, kG, tF, tG, tH, tI int32
	var dT, tJ, cs, ct, kH, tK, tL, kI, kJ, kK, kL, kM, aG, kN, tM, dU int32
	var kO, bg, ga, tN, kP, kQ, gb, kR, kS, tO, tP, tQ, tR, dV, tS, tT int32
	var kT, kU, tU, tV, tW, tX, tY, tZ, t0, aH, kV, t1, dW, kW, bh, gc int32
	var t2, kX, kY, gd, kZ, k0, t3, t4, t5, t6, dX, t7, t8, t9, ge, k1 int32
	var k2, cu, k3, k4, bi, cv, k5, k6, k7, ua, dY, k8, bj, gf, ub, k9 int32
	var gg, la, lb, uc, ud, ue, uf, ug, uh, dZ, lc, ld, cw, le, cx, lf int32
	var lg, cy, lh, li, ui, uj, uk, ul, um, un, uo, d0, up, K, lj, d1 int32
	var uq, ur, us, lk, ll, ut, uu, lm, ln, lo, d2, uv, uw, ux, lp, lq int32
	var uy, uz, lr, uA, uB, gh, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, aI, lE, uC, d3, lF, bk, gi, uD, lG, lH, gj, lI, lJ, uE int32
	var uF, uG, uH, gk, uI, uJ, uK, uL, gl, lK, lL, uM, uN, uO, aJ, lM int32
	var uP, d4, lN, bl, gm, uQ, lO, lP, gn, lQ, lR, uR, uS, uT, uU, gp int32
	var uV, uW, uX, uY, uZ, u0, u1, u2, d5, aK, lS, gq, lT, u3, lU, aL int32
	var lV, cz, u4, lW, lX, lY, lZ, gr, u5, l6, l7, gs, gt, l8, gu, u6 int32
	var gv, gw, cA, l9, d6, u7, u8, ma, bm, gx, mb, mc, d7, u9, va, vb int32
	var md, H, vc, r, cB, me, cC, vd, y, d8, gy, W, ve, gz, d9, vf int32
	var ea, gA, mf, X, gB, eb, mg, mh, vg, gC, gD, vh, mi, mj, mk, ml int32
	var vi, gE, gF, vj, mm, mn, mo, ec, mp, cD, q, ed, mq, aM, ee, aN int32
	var ef, gG, eg, vk, vl, vm, vn, vo, vp, E, Y, cE, vq, mr, ms, gH int32
	var vr, gI, gJ, vs, gK, mt, L, mu, mv, mw, aO, gL, mx, vt, vu, vv int32
	var vw, cF, vx, cG, my, vy, vz, mz, Z, cH, vA, mA, mB, gM, vB, gN int32
	var gO, vC, gP, mC, N, mD, mE, mF, aP, gQ, mG, vD, vE, vF, vG, cI int32
	var vH, eh, mH, vI, vJ, mI, ei, mJ, mK, aa, mL, bn, cJ, vK, mM, cK int32
	var ej, mN, ek, vL, mO, mP, bo, gR, mQ, el, vM, bp, ab, mR, vN, mS int32
	var mT, cL, vO, mU, em, mV, mW, mX, gS, cM, mY, en, vP, vQ, mZ, bq int32
	var br, m0, eo, vR, m1, m2, bs, gT, m3, ep, vS, bt, ac, m4, vT, m5 int32
	var m6, cN, vU, m7, eq, m8, m9, na, gU, cO, nb, er, vV, vW, nc, bu int32
	var bv, gV, gW, es, vX, vY, vZ, nd, ne, nf, ng, ad, cP, v0, nh, ni int32
	var gX, v1, gY, gZ, v2, g0, nj, O, nk, nl, nm, aQ, g1, nn, v3, v4 int32
	var v5, cQ, v6, et, no, v7, v8, np, cR, eu, cS, h, s, v9, wa, nq int32
	var nr, bw, wb, wc, wd, we, wf, wg, wh, ev, cT, wi, g2, wj, bx, wk int32
	var wl, ns, by, wm, wn, bz, wo, wp, wq, wr, ws, wt, ew, wu, ae, nt int32
	var wv, ww, wx, wy, nu, nv, nw, nx, ny, wz, cU, g3, g, g4, wA, t int32
	var wB, wC, nz, nA, bA, wD, wE, wF, wG, wH, wI, wJ, ex, cV, wK, g5 int32
	var wL, bB, wM, wN, nB, bC, wO, wP, bD, wQ, wR, wS, wT, wU, wV, ey int32
	var wW, af, nC, wX, wY, wZ, w0, nD, nE, nF, nG, nH, w1, cW, g6, g7 int32
	var P, cX, w2, nI, nJ, g8, w3, g9, ha, w4, hb, nK, Q, nL, nM, nN int32
	var aR, hc, nO, w5, w6, w7, w8, cY, w9, ez, nP, xa, xb, nQ, eA, xc int32
	var ag, nR, nS, nT, cZ, xd, nU, nV, nW, u, v, xe, xf, nX, nY, bE int32
	var xg, xh, xi, xj, xk, xl, xm, eB, c0, xn, hd, xo, bF, xp, xq, nZ int32
	var bG, xr, xs, bH, xt, xu, xv, xw, xx, xy, eC, xz, ah, n0, xA, xB int32
	var xC, xD, n1, n2, n3, n4, n5, xE, c1, eD, n6, ai, n7, n8, bI, c2 int32
	var xF, n9, c3, oa, ob, he, xG, oc, od, hf, hg, oe, hh, xH, hi, hj int32
	var c4, of, eE, xI, xJ, og, bJ, hk, oh, oi, xK, oj, ok, hl, hm, ol int32
	var hn, xL, ho, hp, c5, om, eF, xM, xN, on, bK, hq, xO, oo, op, hr int32
	var hs, oq, ht, xP, hu, hv, c6, or, eG, xQ, xR, os, bL, hw, hx, hy int32
	var aj, xS, ot, xT, R, xU, ou, ov, ow, ox, hz, xV, xW, xX, xY, xZ int32
	var bM, x0, eH, hA, ak, x1, hB, eI, x2, eJ, hC, oy, al, hD, eK, oz int32
	var oA, x3, hE, hF, x4, oB, oC, oD, x5, hG, hH, x6, oE, x7, oF, x8 int32
	var x9, eL, ya, yb, oG, yc, oH, yd, ye, yf, yg, yh, yi, yj, oI, c7 int32
	var oJ, oK, aS, hI, yk, yl, oL, ym, oM, oN, yn, oO, hJ, oP, hK, bN int32
	var yo, oQ, yp, hL, am, eM, hM, eN, yq, yr, ys, yt, yu, yv, aT, hN int32
	var aU, yw, oR, oS, yx, yy, yz, yA, yB, hO, oT, yC, eO, oU, aV, an int32
	var c8, yD, oV, oW, hP, yE, hQ, hR, yF, hS, oX, S, oY, oZ, o0, aW int32
	var hT, o1, yG, yH, yI, yJ, c9, yK, eP, o2, yL, yM, o3, eQ, w, eR int32
	var x, yN, yO, o4, o5, bO, yP, yQ, yR, yS, yT, yU, yV, eS, da, yW int32
	var hU, yX, bP, yY, yZ, o6, bQ, y0, y1, bR, y2, y3, y4, y5, y6, y7 int32
	var eT, y8, ao, o7, y9, za, zb, zc, o8, o9, pa, pb, pc, zd, db, eU int32
	var C, ap, aq, pd, bS, dc, ze, pe, dd, eV, eW, zf, pf, pg, bT, hV int32
	var ph, eX, zg, bU, ar, pi, zh, pj, pk, de, zi, pl, eY, pm, pn, po int32
	var hW, df, pp, eZ, zj, zk, pq, bV, bW, pr, e0, zl, ps, pt, bX, hX int32
	var pu, e1, zm, bY, as, pv, zn, pw, px, dg, zo, py, e2, pz, pA, pB int32
	var hY, dh, pC, e3, zp, zq, pD, bZ, b0, hZ, h0, e4, zr, zs, zt, pE int32
	var b1, zu, pF, zv, zw, zx, zy, zz, zA, h1, h2, h3, zB, T, di, zC int32
	var e5, pG, h4, zD, h5, h6, zE, h7, pH, U, pI, pJ, pK, aX, p, pL int32
	var zF, zG, zH, pM, zI, pN, pO, b2, zJ, zK, zL, zM, pP, zN, zO, zP int32
	var pQ, zQ, zR, dj, zS, pR, pS, pT, aY, zT, zU, zV, pU, b3, F, at int32
	var pV, b4, dk, zW, pW, dl, e6, e7, zX, pX, pY, b5, h8, pZ, e8, zY int32
	var b6, au, p0, zZ, p1, p2, dm, z0, p3, e9, p4, p5, p6, h9, dn, p7 int32
	var fa, z1, z2, p8, b7, b8, p9, fb, z3, qa, qb, b9, ia, qc, fc, z4 int32
	var ca, av, qd, z5, qe, qf, do, z6, qg, fd, qh, qi, qj, ib, dp, qk int32
	var fe, z7, z8, ql, cb, cc, ic, id, ff, z9, Aa, Ab, qm, fg, Ac, dq int32
	var fh, ie, Ad, Ae, fi, aw, fj, qn, Af, qo, Ag, qp, aZ, Ah, Ai, n int32
	var o, j, qq, z, dr, fk, a0, qr, Aj, fl, qs, cd, ig, Ak, qt, qu int32
	var ih, qv, qw, Al, Am, An, Ao, fm, Ap, ii, qx, Aq int32
	var qy, ij, Ar, qz, ik, qA, il, qB, im, fn, As, At, Au int64
	_, _, _, _, _, _, _, _, _, _, _, _ = rW, r1, st, sz, sZ, x1, x2, x5, yc, yA, zx, Ah
	in = 192
	if l3&in != in {
		z = l0
		dr = l3
		fk = l5
		goto V
	}
	c = l0
	e = l1
	f = l2
	i = l3
	a1 = l4
	d = l5
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i&15 - 1 {
	case 0:
		goto bX
	case 1:
		goto bY
	default:
	case 3:
		goto bZ
	case 4:
		goto b0
	case 5:
		goto b1
	case 6:
		goto b2
	case 7:
		goto b3
	case 8:
		goto b4
	case 9:
		goto b5
	case 10:
		goto b6
	case 11:
		goto b7
	case 12:
		goto b8
	case 13:
		goto b9
	case 14:
		goto ca
	}
	qC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < qC {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	m.StepsLeft = b
	return
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ii + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(Aq+ii<<3))) = base.I64_extend_i32_u(qx)<<32 | 83887360
	m.StepsLeft = b
	return
ao:
	*(*int32)(unsafe.Add(a, uint32(fk))) = 7
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a0 < 40 {
		fm = a0
		goto ap
	}
	qr = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if a0 < qr {
		fm = a0
		goto ap
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 0 < Aj {
		goto d
	}
	fl = qr
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fl < 1000 {
		goto cc
	}
	qs = 1
cd:
	cd = fl << (uint(qs) % 32)
	if cd <= a0 {
		fl = cd
		goto cb
	}
	if fl <= 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	ig = Fn21879(m, cd<<3)
	a = m.M
	b = m.StepsLeft
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	if ig == 0 {
		goto ao
	}
	qt = *(*int32)(unsafe.Add(a, uint32(z)+24))
	qu = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if a0 < qu {
		goto ce
	}
	ih = qu
cf:
	if ih < cd {
		goto cg
	}
	qv = cd
ch:
	qw = qv << 3
	if qw != 0 {
		goto ci
	}
cj:
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	if Al != 0 {
		goto ck
	}
aq:
	An = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(An)
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = cd
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ig
	Ao = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fm = Ao
ap:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fm + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(Ap+fm<<3))) = base.I64_extend_i32_u(dr<<8&65280) | (base.I64_extend_i32_u(dr<<16&-16777216) | base.I64_extend_i32_u(dr&-65536)<<32)
	goto d
cl:
	z = c
	dr = j
	fk = d
	goto V
b:
	qq = 192
	if j&qq == qq {
		e = n
		f = o
		i = j
		goto bW
	}
	goto cl
H:
	vc = m.G0
	r = vc - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = -1
	cB = fF + 4
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cB
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cB
	me = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = me
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if cC == me {
		goto ar
	}
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+8)))
	if uint32(vd) < 32 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+148)) = -1
	*(*int32)(unsafe.Add(a, uint32(cC)+144)) = cB
	*(*int32)(unsafe.Add(a, uint32(cC)+140)) = cB
ar:
	y = r + 16
	if H <= 65535 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1
	ea = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gA = ea + 2
	mf = int32(uint32(H)>>10) + 55232
	X = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if uint32(X) < 48 {
		goto cn
	}
	if uint32(X) < 64 {
		goto co
	}
	if base.I32_extend16_s(X) < 0 {
		goto I
	}
	gB = X & 63
	if uint32(X) < 16448 {
		eb = gA
		goto as
	}
	if 32704 <= uint32(X) {
		goto cp
	}
	eb = ea + 4
as:
	if 47 < uint32(gB) {
		gC = gB
		gD = eb
		goto at
	}
	mg = gB
	mh = eb
cq:
	m.StepsLeft = b - 1
	vg = Fn22464(m, y, mh, mg, mf&65535)
	a = m.M
	b = m.StepsLeft
	mk = vg
cr:
	ml = 0
	if mk&1 == ml {
		ec = ml
		goto W
	}
au:
	m.StepsLeft = b - 1
	vi = Fn22465(m, y, H&1023|56320)
	a = m.M
	b = m.StepsLeft
	ec = vi
W:
	cD = ec
J:
	q = 1
	ed = cD
	mq = H
	aM = V
	ee = 2
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= ed {
		goto ct
	}
	if ed == 0 {
		goto av
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if Z == 0 {
		goto aw
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	vA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	mA = int32(*(*int16)(unsafe.Add(a, uint32(Z)+8)))
	if mA < 0 {
		goto cu
	}
	mB = mA >> 5
cv:
	if mB <= cH {
		goto aw
	}
	gM = Z + 4
	vB = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	gN = int32(*(*int16)(unsafe.Add(a, uint32(gM)+4)))
	if gN < 0 {
		goto cw
	}
	gO = gN >> 5
cx:
	if uint32(gO) <= uint32(cH) {
		aP = 65535
		goto g
	}
	vC = *(*int32)(unsafe.Add(a, uint32(gM)+16))
	if gN&2 != 0 {
		goto cy
	}
	gP = vC
cz:
	mC = gP + cH<<1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(mC))))
	if N&63488 != 55296 {
		aP = N
		goto g
	}
	if N&1024 == 0 {
		goto cA
	}
	if cH <= 0 {
		aP = N
		goto g
	}
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(mC-2))))
	if mF&64512 != 55296 {
		aP = N
		goto g
	}
	aP = N + mF<<10 - 56613888
g:
	gQ = aP
cB:
	if uint32(gQ) < 65536 {
		goto cC
	}
	mG = 2
cD:
	vD = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	*(*int32)(unsafe.Add(a, uint32(Z)+132)) = mG + vD
	ei = gQ
ax:
	if 0 <= ei {
		mN = ei
		goto ay
	}
av:
	if i&1024 == 0 {
		F = q
		goto q
	}
	mJ = ee - 1
	if mJ <= q {
		goto cE
	}
	mK = 0
cF:
	if mK != 0 {
		F = q
		goto q
	}
	if q < 2 {
		eu = q
		cS = mJ
		h = mq
		goto cG
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if aa == 0 {
		es = q
		goto az
	}
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+8)))
	if uint32(mL) < 32 {
		es = q
		goto az
	}
	bn = aa + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	vK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	mM = base.I32_extend16_s(mL)
	if mM < 0 {
		goto cH
	}
	cK = mM >> 5
cI:
	ej = cJ - cK
	if ej <= 0 {
		goto cJ
	}
	if uint32(ej) < uint32(q) {
		goto cK
	}
	gV = q
	gW = cJ - q
aA:
	*(*int32)(unsafe.Add(a, uint32(aa)+132)) = gW
	es = gV
az:
	vX = *(*int32)(unsafe.Add(a, uint32(c)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+52))
	m.StepsLeft = b - 1
	m.T0[vY].(func(*base.Module, int32, int32, int32))(m, c, es, d)
	a = m.M
	b = m.StepsLeft
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	nd = 0
	ne = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if nd <= ne {
		goto cL
	}
	ng = nd
cM:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if ad == 0 {
		goto aB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	v0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	nh = int32(*(*int16)(unsafe.Add(a, uint32(ad)+8)))
	if nh < 0 {
		goto cN
	}
	ni = nh >> 5
cO:
	if ni <= cP {
		goto aB
	}
	gX = ad + 4
	v1 = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	gY = int32(*(*int16)(unsafe.Add(a, uint32(gX)+4)))
	if gY < 0 {
		goto cP
	}
	gZ = gY >> 5
cQ:
	if uint32(gZ) <= uint32(cP) {
		aQ = 65535
		goto h
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(gX)+16))
	if gY&2 != 0 {
		goto cR
	}
	g0 = v2
cS:
	nj = g0 + cP<<1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	if O&63488 != 55296 {
		aQ = O
		goto h
	}
	if O&1024 == 0 {
		goto cT
	}
	if cP <= 0 {
		aQ = O
		goto h
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(nj-2))))
	if nm&64512 != 55296 {
		aQ = O
		goto h
	}
	aQ = O + nm<<10 - 56613888
h:
	g1 = aQ
cU:
	if uint32(g1) < 65536 {
		goto cV
	}
	nn = 2
cW:
	v3 = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	*(*int32)(unsafe.Add(a, uint32(ad)+132)) = nn + v3
	cR = g1
K:
	eu = 1
	cS = ee - q
	h = cR
cG:
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v9 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if h < v9 {
		F = eu
		goto q
	}
	if uint32(h) <= 65535 {
		goto cX
	}
cY:
	if h&-1024 != 55296 {
		goto cZ
	}
	g2 = 1
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	if uint32(g2) < uint32(wj) {
		ae = g2
		goto L
	}
	bx = g2
c0:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(s)+30)))
	if uint32(wk) <= uint32(bx) {
		cU = 0
		goto r
	}
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(s)+26)))
	if uint32(wl) <= uint32(bx) {
		ae = bx
		goto L
	}
	ns = bx & 6
	if 3 <= uint32(ns) {
		goto c1
	}
	g3 = int32(uint32(ns) >> 1)
aC:
	if uint32(g3) < 256 {
		F = eu
		goto q
	}
	g = r + 16
	g4 = 0
	wA = *(*int32)(unsafe.Add(a, uint32(d)))
	if wA <= g4 {
		goto c2
	}
	pS = 0
c3:
	b3 = pS
s:
	aZ = b3
t:
	m.StepsLeft = b - 1
	Ah = Fn21966(m, r+16)
	a = m.M
	b = m.StepsLeft
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	m.G0 = r + 32
	if aZ == 1 {
		goto d
	}
	n = e
	o = f
	j = aZ
	goto b
aD:
	if i&512 == 0 {
		H = aK
		goto H
	}
	if uint32(aK) < 768 {
		goto aE
	}
	lS = 65535
	if uint32(lS) < uint32(aK) {
		goto c4
	}
	gq = aK
c5:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gq)>>5))+uint32(_consts[150]))))
	if lT == 0 {
		goto aE
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(lT<<2)+uint32(_consts[151])))
	if int32(uint32(u3)>>(uint(gq)%32))&1 != 0 {
		H = aK
		goto H
	}
aE:
	lU = 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if aL == 0 {
		d7 = lU
		goto aF
	}
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+8)))
	if uint32(lV) < 32 {
		d7 = lU
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+132))
	u4 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	lW = base.I32_extend16_s(lV)
	if lW < 0 {
		goto c6
	}
	lX = lW >> 5
c7:
	if lX < cz {
		goto c8
	}
	lZ = 0
	gr = aL + 4
	u5 = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	l6 = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+4)))
	l7 = base.I32_extend16_s(l6)
	if l7 < lZ {
		goto c9
	}
	gs = l7 >> 5
da:
	if cz < gs {
		goto db
	}
	gt = gs
dc:
	l8 = 0
	if l8 <= cz {
		goto dd
	}
	gu = l8
de:
	u6 = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if l6&2 != 0 {
		goto df
	}
	gv = u6
dg:
	if 0|base.B2i32(gu <= 0) != 0 {
		gx = gu
		goto aG
	}
	gw = 1
	cA = gt
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l9 = 1
	d6 = cA - l9
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(gv+d6<<(uint(l9)%32)))))
	if u7&64512 != 56320 {
		goto di
	}
	if uint32(cA) < 2 {
		bm = d6
		goto aH
	}
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(gv+cA<<1-4))))
	if u8&64512 == 55296 {
		goto dj
	}
	ma = d6
dk:
	bm = ma
aH:
	if gw < 2 {
		gx = bm
		goto aG
	}
	if 0 < bm {
		gw = gw - 1
		cA = bm
		goto dh
	}
	gx = bm
aG:
	mb = lZ
	mc = gx
dl:
	*(*int32)(unsafe.Add(a, uint32(aL)+132)) = mc
	d7 = mb
aF:
	u9 = *(*int32)(unsafe.Add(a, uint32(c)))
	va = *(*int32)(unsafe.Add(a, uint32(u9)+52))
	m.StepsLeft = b - 1
	m.T0[va].(func(*base.Module, int32, int32, int32))(m, c, d7, d)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if md < 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d7 + md
	n = e
	o = f
	j = V
	goto b
X:
	if 0 <= d5 {
		aK = d5
		goto aD
	}
	n = e
	o = f
	j = V
	goto b
dn:
	uV = *(*int32)(unsafe.Add(a, uint32(c)))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+52))
	m.StepsLeft = b - 1
	m.T0[uW].(func(*base.Module, int32, int32, int32))(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uY = Fn24826(m, c, e, i, d)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+48))
	m.StepsLeft = b - 1
	m.T0[u1].(func(*base.Module, int32, int32, int32))(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	n = e
	o = f
	j = uY
	goto b
ca:
	if f&-2048 == 55296 {
		goto do
	}
dp:
	gl = f + 1
	lK = 18
	lL = base.I32_div_s(gl, lK)
	uM = base.I32_rem_s(lL, int32(254))
	uN = base.I32_div_s(gl, int32(4572))
	uO = base.I32_rem_s(uN, int32(251))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aJ < 40 {
		gp = aJ
		goto aI
	}
	lM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aJ < lM {
		gp = aJ
		goto aI
	}
	uP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < uP {
		goto d
	}
	d4 = lM
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d4 < 1000 {
		goto dr
	}
	lN = 1
ds:
	bl = d4 << (uint(lN) % 32)
	if bl <= aJ {
		d4 = bl
		goto dq
	}
	if d4 <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gm = Fn21879(m, bl<<3)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	if gm == 0 {
		goto c
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aJ < lP {
		goto dt
	}
	gn = lP
du:
	if gn < bl {
		goto dv
	}
	lQ = bl
dw:
	lR = lQ << 3
	if lR != 0 {
		goto dx
	}
dy:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if uR != 0 {
		goto dz
	}
dA:
	uT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(uT)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gm
	uU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gp = uU
aI:
	ii = gp
	qx = (gl-lL*lK)*14 + 2 | (uM<<8 + 512) | (uO<<16 + 262144) | -33554432
	goto an
b9:
	uB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fn = *(*int64)(unsafe.Add(a, uint32(uB+int32(uint32(i)>>10)&4194296)))
	gh = base.I32_wrap_i64(fn)
	ls = 255
	lt = (f-gh>>8)*(gh&127) + base.I32_wrap_i64(int64(uint64(fn)>>40))&ls - 2
	lu = base.I32_div_s(lt, int32(254))
	lv = lu + base.I32_wrap_i64(int64(uint64(fn)>>48))&ls
	if gh&128 != 0 {
		goto dB
	}
	lz = lv - 2
	lA = 254
	lB = base.I32_div_s(lz, lA)
	lC = lB
	lD = (lz-lB*lA)<<16 + 131072
dC:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aI < 40 {
		gk = aI
		goto aJ
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aI < lE {
		gk = aI
		goto aJ
	}
	uC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < uC {
		goto d
	}
	d3 = lE
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d3 < 1000 {
		goto dE
	}
	lF = 1
dF:
	bk = d3 << (uint(lF) % 32)
	if bk <= aI {
		d3 = bk
		goto dD
	}
	if d3 <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gi = Fn21879(m, bk<<3)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	if gi == 0 {
		goto c
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aI < lH {
		goto dG
	}
	gj = lH
dH:
	if gj < bk {
		goto dI
	}
	lI = bk
dJ:
	lJ = lI << 3
	if lJ != 0 {
		goto dK
	}
dL:
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if uE != 0 {
		goto dM
	}
dN:
	uG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(uG)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gi
	uH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gk = uH
aJ:
	ii = gk
	qx = base.I32_wrap_i64(int64(uint64(fn)>>32))&-16777216 + lC<<24 | (lD | ((lt-lu*254)<<8 + 512))
	goto an
b8:
	un = *(*int32)(unsafe.Add(a, uint32(c)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)+36))
	m.StepsLeft = b - 1
	d0 = m.T0[uo].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	if d0&64512 != 56320 {
		goto dO
	}
	K = f<<10 + d0 - 56613888
	lj = i & 768
	if lj == 0 {
		goto dP
	}
	if lj != 256 {
		goto dQ
	}
dR:
	lo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(lo)))
	uv = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(d2)+32))
	if uw <= K {
		goto dS
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d2)))
	lq = 1
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(lp+K>>11<<(uint(lq)%32))+uint32(_consts[152]))))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(lp+int32(uint32(K)>>4)&126+uy<<(uint(lq)%32)))))
	lr = d0&31 + uz<<2
dT:
	uA = *(*int32)(unsafe.Add(a, uint32(uv+lr<<2)))
	n = lo
	o = K
	j = uA
	goto b
b7:
	ge = f - 44032
	k1 = 28
	k2 = base.I32_div_s(ge, k1)
	cu = ge - k2*k1
	k3 = base.I32_div_s(ge, int32(588))
	k4 = base.I32_rem_s(k2, int32(21))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i&256 != 0 {
		goto dU
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bi+k3<<2)))
	m.StepsLeft = b - 1
	Fn24822(m, c, e, -1, ui, a1, d)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bi+k4<<2+76)))
	m.StepsLeft = b - 1
	Fn24822(m, c, e, -1, uk, a1, d)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if cu == 0 {
		goto d
	}
	um = *(*int32)(unsafe.Add(a, uint32(bi+cu<<2+156)))
	n = e
	o = -1
	j = um
	goto b
b6:
	if a1 == 0 {
		goto aK
	}
	tX = *(*int32)(unsafe.Add(a, uint32(c)))
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+40))
	m.StepsLeft = b - 1
	tZ = m.T0[tY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	if tZ == 0 {
		goto aK
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aH < 40 {
		dX = aH
		goto aL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH < kV {
		dX = aH
		goto aL
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < t1 {
		goto d
	}
	dW = kV
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dW < 1000 {
		goto dW
	}
	kW = 1
dX:
	bh = dW << (uint(kW) % 32)
	if bh <= aH {
		dW = bh
		goto dV
	}
	if dW <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gc = Fn21879(m, bh<<3)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	if gc == 0 {
		goto c
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aH < kY {
		goto dY
	}
	gd = kY
dZ:
	if gd < bh {
		goto d0
	}
	kZ = bh
d1:
	k0 = kZ << 3
	if k0 != 0 {
		goto d2
	}
d3:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if t3 != 0 {
		goto d4
	}
d5:
	t5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t5)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gc
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = t6
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dX + 1
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t7+dX<<3))) = 4311744768
	m.StepsLeft = b
	return
b5:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+372)))
	if rT != 0 {
		goto d6
	}
	tV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(tV+int32(uint32(i)>>11)&2097148)))
	n = e
	o = f
	j = tW
	goto b
b4:
	rA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fF = rA + int32(uint32(i)>>12)&1048574
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	rC = int32(*(*uint16)(unsafe.Add(a, uint32(fF)+2)))
	V = rB<<16 | rC
	if a1 == 0 {
		goto d7
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+364))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	jg = 0
	if I|base.B2i32(jg <= jf) == jg {
		goto d8
	}
	if I == 0 {
		goto aM
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+132))
	rK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jj = int32(*(*int16)(unsafe.Add(a, uint32(I)+8)))
	if jj < 0 {
		goto d9
	}
	jk = jj >> 5
ea:
	if jk <= cj {
		goto aM
	}
	fH = I + 4
	rL = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	fI = int32(*(*int16)(unsafe.Add(a, uint32(fH)+4)))
	if fI < 0 {
		goto eb
	}
	fJ = fI >> 5
ec:
	if uint32(fJ) <= uint32(cj) {
		aA = 65535
		goto i
	}
	rM = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	if fI&2 != 0 {
		goto ed
	}
	fK = rM
ee:
	jl = fK + cj<<1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(jl))))
	if J&63488 != 55296 {
		aA = J
		goto i
	}
	if J&1024 == 0 {
		goto ef
	}
	if cj <= 0 {
		aA = J
		goto i
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(jl-2))))
	if jo&64512 != 55296 {
		aA = J
		goto i
	}
	aA = J + jo<<10 - 56613888
i:
	fL = aA
eg:
	if uint32(fL) < 65536 {
		goto eh
	}
	jp = 2
ei:
	rN = *(*int32)(unsafe.Add(a, uint32(I)+132))
	*(*int32)(unsafe.Add(a, uint32(I)+132)) = jp + rN
	d5 = fL
	goto X
b3:
	if a1 != 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	ry = Fn24826(m, c, e, i, d)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	n = e
	o = f
	j = ry
	goto b
b2:
	rj = *(*int32)(unsafe.Add(a, uint32(c)))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+60))
	m.StepsLeft = b - 1
	jb = m.T0[rk].(func(*base.Module, int32, int32, int32) int32)(m, c, i, d)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < rm {
		goto d
	}
	if jb != 192 {
		n = e
		o = f
		j = jb
		goto b
	}
	rn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(rn)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(jc)))
	ro = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(f) <= 55295 {
		goto ej
	}
	if uint32(f) <= 65535 {
		goto ek
	}
	if 1114111 < uint32(f) {
		ci = 128
		goto M
	}
	rt = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if rt <= f {
		goto el
	}
	je = *(*int32)(unsafe.Add(a, uint32(a7)))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(je+int32(uint32(f)>>10)&4194302)+uint32(_consts[152]))))
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(je+int32(uint32(f)>>4)&126+rv<<1))))
	ci = f&31 + rw<<2
M:
	rx = *(*int32)(unsafe.Add(a, uint32(ro+ci<<2)))
	n = jc
	o = f
	j = rx
	goto b
b1:
	q9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iY = int32(uint32(i)>>8) & 31
	iZ = ch + iY
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iZ <= i0 {
		goto em
	}
	rb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < rb {
		goto d
	}
	dA = i0
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dA < 1000 {
		goto eo
	}
	i1 = 1
ep:
	a6 = dA << (uint(i1) % 32)
	if a6 < iZ {
		dA = a6
		goto en
	}
	if dA <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dB = Fn21879(m, a6<<3)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if dB == 0 {
		goto c
	}
	if ch <= 0 {
		goto aN
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ch < i2 {
		goto eq
	}
	fA = i2
er:
	if fA < a6 {
		goto es
	}
	i3 = a6
et:
	i4 = i3 << 3
	if i4 == 0 {
		goto aN
	}
	rd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, dB, rd, i4)
aN:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if re != 0 {
		goto eu
	}
ev:
	rh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(rh)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dB
	ri = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fB = ri
	i5 = dB
ew:
	fC = i5 + fB<<3
	i6 = fB
	fD = q9 + int32(uint32(i)>>10)&4194296
	i7 = iY + 1
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ar = *(*int64)(unsafe.Add(a, uint32(fD)))
	*(*int64)(unsafe.Add(a, uint32(fC))) = Ar
	i8 = 8
	fE = 1
	i9 = i6 + fE
	ja = i7 - fE
	if uint32(fE) < uint32(ja) {
		fC = fC + i8
		i6 = i9
		fD = fD + i8
		i7 = ja
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i9
	m.StepsLeft = b
	return
b0:
	qZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iM = int32(uint32(i)>>8) & 31
	iN = cf + iM
	iO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iN <= iO {
		goto ey
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < q1 {
		goto d
	}
	dy = iO
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy < 1000 {
		goto eA
	}
	iP = 1
eB:
	a5 = dy << (uint(iP) % 32)
	if a5 < iN {
		dy = a5
		goto ez
	}
	if dy <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn21879(m, a5<<3)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	if dz == 0 {
		goto c
	}
	if cf <= 0 {
		goto aO
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cf < iQ {
		goto eC
	}
	fu = iQ
eD:
	if fu < a5 {
		goto eE
	}
	iR = a5
eF:
	iS = iR << 3
	if iS == 0 {
		goto aO
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, dz, q3, iS)
aO:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if q4 != 0 {
		goto eG
	}
eH:
	q7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(q7)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dz
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iT = dz
	fv = q8
eI:
	iU = 1
	fw = fv + iU
	fx = qZ + int32(uint32(i)>>11)&2097148
	iV = iM + iU
	fy = iT + fv<<3
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(fx)))
	iW = cg & 255
	if uint32(iW) <= 191 {
		goto eK
	}
	qy = base.I64_extend_i32_u(cg & -256)
	if cg&15 != 1 {
		ij = qy
		goto aP
	}
	ij = qy<<32 | 83887360
aP:
	*(*int64)(unsafe.Add(a, uint32(fy))) = ij
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fw
	fz = 1
	iX = iV - fz
	if fz < iX {
		fw = fw + fz
		fx = fx + 4
		iV = iX
		fy = fy + 8
		goto eJ
	}
	goto d
bZ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fs = ce + 2
	iA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fs <= iA {
		goto eL
	}
	qS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < qS {
		goto d
	}
	dw = iA
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw < 1000 {
		goto eN
	}
	iB = 1
eO:
	a4 = dw << (uint(iB) % 32)
	if a4 < fs {
		dw = a4
		goto eM
	}
	if dw <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dx = Fn21879(m, a4<<3)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	if dx == 0 {
		goto c
	}
	if ce <= 0 {
		goto aQ
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ce < iC {
		goto eP
	}
	ft = iC
eQ:
	if ft < a4 {
		goto eR
	}
	iD = a4
eS:
	iE = iD << 3
	if iE == 0 {
		goto aQ
	}
	qU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, dx, qU, iE)
aQ:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if qV != 0 {
		goto eT
	}
eU:
	qY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(qY)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dx
	iF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iG = dx
	iH = iF + 2
	iI = iF
eV:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iH
	iJ = iG + iI<<3
	iK = 8
	iL = -16777216
	*(*int64)(unsafe.Add(a, uint32(iJ+iK))) = base.I64_extend_i32_u(i<<16&iL | 1280)
	*(*int64)(unsafe.Add(a, uint32(iJ))) = base.I64_extend_i32_u(int32(uint32(i)>>(uint(iK)%32))&65280) | base.I64_extend_i32_u(i&iL)<<32 | 83886080
	m.StepsLeft = b
	return
bY:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ay < 40 {
		dv = ay
		goto aR
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay < iu {
		dv = ay
		goto aR
	}
	qK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < qK {
		goto d
	}
	du = iu
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du < 1000 {
		goto eX
	}
	iv = 1
eY:
	a3 = du << (uint(iv) % 32)
	if a3 <= ay {
		du = a3
		goto eW
	}
	if du <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fq = Fn21879(m, a3<<3)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	if fq == 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay < ix {
		goto eZ
	}
	fr = ix
e0:
	if fr < a3 {
		goto e1
	}
	iy = a3
e2:
	iz = iy << 3
	if iz != 0 {
		goto e3
	}
e4:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if qM != 0 {
		goto e5
	}
e6:
	qO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(qO)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fq
	qP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = qP
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv + 1
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(qQ+dv<<3))) = base.I64_extend_i32_u(i & -256)
	m.StepsLeft = b
	return
bX:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax < 40 {
		dt = ax
		goto aS
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ax < io {
		dt = ax
		goto aS
	}
	qD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < qD {
		goto d
	}
	ds = io
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ds < 1000 {
		goto e8
	}
	ip = 1
e9:
	a2 = ds << (uint(ip) % 32)
	if a2 <= ax {
		ds = a2
		goto e7
	}
	if ds <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fo = Fn21879(m, a2<<3)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	if fo == 0 {
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ax < ir {
		goto fa
	}
	fp = ir
fb:
	if fp < a2 {
		goto fc
	}
	is = a2
fd:
	it = is << 3
	if it != 0 {
		goto fe
	}
ff:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if qF != 0 {
		goto fg
	}
fh:
	qH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(qH)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fo
	qI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dt = qI
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dt + 1
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(qJ+dt<<3))) = base.I64_extend_i32_u(i&-256)<<32 | 83887360
	m.StepsLeft = b
	return
e8:
	ip = 2
	goto e9
a:
	m.StepsLeft = b
	return
fa:
	fp = ax
	goto fb
fc:
	is = fp
	goto fd
fe:
	base.MemoryCopy(m, fo, iq, it)
	goto ff
fg:
	m.StepsLeft = b - 1
	Fn21881(m, iq)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto fh
eX:
	iv = 2
	goto eY
eZ:
	fr = ay
	goto e0
e1:
	iy = fr
	goto e2
e3:
	base.MemoryCopy(m, fq, iw, iz)
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn21881(m, iw)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto e6
eL:
	qR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iG = qR
	iH = fs
	iI = ce
	goto eV
eN:
	iB = 2
	goto eO
eP:
	ft = ce
	goto eQ
eR:
	iD = ft
	goto eS
eT:
	qW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn21881(m, qW)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	goto eU
ey:
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iT = q0
	fv = cf
	goto eI
eA:
	iP = 2
	goto eB
eC:
	fu = cf
	goto eD
eE:
	iR = fu
	goto eF
eG:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn21881(m, q5)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	goto eH
eK:
	ij = base.I64_extend_i32_u(iW<<8) | (base.I64_extend_i32_u(cg<<16&-16777216) | base.I64_extend_i32_u(cg&-65536)<<32)
	goto aP
em:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fB = ch
	i5 = ra
	goto ew
eo:
	i1 = 2
	goto ep
eq:
	fA = ch
	goto er
es:
	i3 = fA
	goto et
eu:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn21881(m, rf)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto ev
ej:
	rp = *(*int32)(unsafe.Add(a, uint32(a7)))
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(rp+int32(uint32(f)>>4)&268435454))))
	ci = f&31 + rq<<2
	goto M
ek:
	rr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(f) < 56320 {
		goto fi
	}
	jd = 0
fj:
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(rr+jd+int32(uint32(f)>>4)&268435454))))
	ci = f&31 + rs<<2
	goto M
fi:
	jd = 640
	goto fj
el:
	ru = *(*int32)(unsafe.Add(a, uint32(a7)+36))
	ci = ru
	goto M
d7:
	n = e
	o = f
	j = V
	goto b
d8:
	rD = *(*int32)(unsafe.Add(a, uint32(c)))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+24))
	m.StepsLeft = b - 1
	az = m.T0[rE].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if az < 0 {
		goto fk
	}
	if i&512 == 0 {
		H = az
		goto H
	}
	if uint32(az) < 768 {
		goto aT
	}
	jh = 65535
	if uint32(jh) < uint32(az) {
		goto fl
	}
	fG = az
fm:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fG)>>5))+uint32(_consts[150]))))
	if ji == 0 {
		goto aT
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ji<<2)+uint32(_consts[151])))
	if int32(uint32(rG)>>(uint(fG)%32))&1 != 0 {
		H = az
		goto H
	}
aT:
	rH = *(*int32)(unsafe.Add(a, uint32(c)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+52))
	m.StepsLeft = b - 1
	m.T0[rI].(func(*base.Module, int32, int32, int32))(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	n = e
	o = f
	j = V
	goto b
fk:
	n = e
	o = f
	j = V
	goto b
fl:
	fG = (int32(uint32(az)>>10) + 55232) & jh
	goto fm
aM:
	if jf == 0 {
		goto fn
	}
	rO = *(*int32)(unsafe.Add(a, uint32(c)))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+24))
	m.StepsLeft = b - 1
	ck = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+364))
	jq = 0
	if base.B2i32(dC == jq)|base.B2i32(ck < jq) != 0 {
		goto aU
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(dC)+8)))
	if uint32(rR) < 32 {
		goto aU
	}
	rS = *(*int32)(unsafe.Add(a, uint32(dC)+132))
	*(*int32)(unsafe.Add(a, uint32(dC)+132)) = rS + 1
aU:
	if ck < 0 {
		d5 = ck
		goto X
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if jr <= 0 {
		d5 = ck
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = jr - 1
	aK = ck
	goto aD
d9:
	jk = rK
	goto ea
eb:
	fJ = rL
	goto ec
ed:
	fK = I + 10
	goto ee
ef:
	jm = cj + 1
	if jm == fJ {
		aA = J
		goto i
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(fK+jm<<1))))
	if jn&64512 != 56320 {
		aA = J
		goto i
	}
	fL = J<<10 + jn - 56613888
	goto eg
eh:
	jp = 1
	goto ei
fn:
	n = e
	o = f
	j = V
	goto b
d6:
	a8 = m.G0
	G = a8 + -64
	m.G0 = G
	fM = a8 + -56
	rU = 0
	*(*uint8)(unsafe.Add(a, uint32(fM)+8)) = uint8(rU)
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(fM))) = a8 + -47
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = fN
	rV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*uint8)(unsafe.Add(a, uint32(rV))) = uint8(fN)
	if a1 == fN {
		goto fo
	}
	m.StepsLeft = b - 1
	st = Fn21874(m, a8+-56, int32(uint32(i)>>8)&15, d)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if sv == 0 {
		goto u
	}
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sw = *(*int32)(unsafe.Add(a, uint32(c)))
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+24))
	m.StepsLeft = b - 1
	l = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	if l < 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(dH)))
	fS = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if 55296 <= uint32(l) {
		goto fq
	}
	jL = int32(uint32(l)>>5) << 1
	sH = *(*int32)(unsafe.Add(a, uint32(ba)))
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(jL+sH))))
	jM = l & 31
	jN = *(*int32)(unsafe.Add(a, uint32(fS+sI<<4+jM<<2)))
	if jN != 192 {
		cq = jN
		goto Y
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sK = *(*int32)(unsafe.Add(a, uint32(jO)))
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(jL+sK))))
	sM = *(*int32)(unsafe.Add(a, uint32(jO)+8))
	co = jM + sL<<2
	cp = sM
N:
	sV = *(*int32)(unsafe.Add(a, uint32(cp+co<<2)))
	cq = sV
Y:
	if cq&207 != 202 {
		goto fr
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 < jU {
		goto fs
	}
ft:
	m.StepsLeft = b - 1
	sZ = Fn21874(m, a8+-56, int32(uint32(cq)>>8)&15, d)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if s1 != 0 {
		goto fp
	}
u:
	s2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < s2 {
		goto aV
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(G)+60))
	dJ = 0
	fW = s3
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fX = fW - 1
	if fX <= dJ {
		cr = dJ
		goto aW
	}
	dK = dJ
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(dK+jV))))
	if s4 != 0 {
		cr = dK
		goto aW
	}
	jW = dK + 1
	if fX != jW {
		dK = jW
		goto fv
	}
	cr = fX
aW:
	A = cr + jV
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(s5)+28))
	jX = 254
	jY = fW - cr
	if jX <= jY {
		goto fw
	}
	D = jY
fx:
	if 7 < D {
		goto aX
	}
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if D <= 1 {
		B = jZ
		goto j
	}
	s6 = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	j0 = s6 + jZ*10
	if D == 2 {
		B = j0
		goto j
	}
	s7 = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	j1 = s7 + j0*10
	if D == 3 {
		B = j1
		goto j
	}
	s8 = int32(*(*int8)(unsafe.Add(a, uint32(A)+3)))
	j2 = s8 + j1*10
	if D == 4 {
		B = j2
		goto j
	}
	s9 = int32(*(*int8)(unsafe.Add(a, uint32(A)+4)))
	j3 = s9 + j2*10
	if D == 5 {
		B = j3
		goto j
	}
	ta = int32(*(*int8)(unsafe.Add(a, uint32(A)+5)))
	j4 = ta + j3*10
	if D == 6 {
		B = j4
		goto j
	}
	tb = int32(*(*int8)(unsafe.Add(a, uint32(A)+6)))
	B = tb + j4*10
j:
	if B < 74 {
		goto fy
	}
	if uint32(B) <= 10233 {
		goto fz
	}
	if 1042489 < uint32(B) {
		goto aX
	}
	f2 = B - 10234
	tq = base.I32_div_u_s(f2, int32(64516))
	kk = 254
	kl = base.I32_div_u_s(f2, kk)
	tr = base.I32_rem_u_s(kl&65535, kk)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE < 40 {
		dQ = aE
		goto aY
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aE < km {
		dQ = aE
		goto aY
	}
	ts = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ts {
		goto e
	}
	dP = km
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP < 1000 {
		goto fB
	}
	kn = 1
fC:
	bd = dP << (uint(kn) % 32)
	if bd <= aE {
		dP = bd
		goto fA
	}
	if dP <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	f3 = Fn21879(m, bd<<3)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	if f3 == 0 {
		goto k
	}
	ko = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aE < kp {
		goto fD
	}
	f4 = kp
fE:
	if f4 < bd {
		goto fF
	}
	kq = bd
fG:
	kr = kq << 3
	if kr != 0 {
		goto fH
	}
fI:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if tu != 0 {
		goto fJ
	}
fK:
	tw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(tw)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f3
	tx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dQ = tx
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dQ + 1
	ty = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ty+dQ<<3))) = base.I64_extend_i32_u(f2-kl*254+tq<<16+7602178|(tr<<8+512)|aB)<<32 | 83887360
e:
	tT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < tT {
		goto aV
	}
	kT = cr + D
	kU = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if kT < kU {
		dJ = kT
		fW = kU
		goto fu
	}
aV:
	m.StepsLeft = b - 1
	Fn21831(m, G+8)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	m.G0 = G - -64
	m.StepsLeft = b
	return
fo:
	js = i
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rW = Fn21874(m, a8+-56, int32(uint32(js)>>8)&15, d)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+28))
	m.StepsLeft = b - 1
	k = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	if k < 0 {
		goto fM
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	fO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if 55296 <= uint32(k) {
		goto fN
	}
	jv = int32(uint32(k)>>5) << 1
	r9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(jv+r9))))
	jw = k & 31
	jx = *(*int32)(unsafe.Add(a, uint32(fO+sa<<4+jw<<2)))
	if jx != 192 {
		cn = jx
		goto Z
	}
	sb = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(sb)))
	sc = *(*int32)(unsafe.Add(a, uint32(jy)))
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(jv+sc))))
	se = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	cl = jw + sd<<2
	cm = se
O:
	sn = *(*int32)(unsafe.Add(a, uint32(cm+cl<<2)))
	cn = sn
Z:
	if cn&207 == 202 {
		js = cn
		goto fL
	}
	so = *(*int32)(unsafe.Add(a, uint32(c)))
	sp = *(*int32)(unsafe.Add(a, uint32(so)+48))
	m.StepsLeft = b - 1
	m.T0[sp].(func(*base.Module, int32, int32, int32))(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
fM:
	jE = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if jE < 2 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dF = jF
	dG = jE + jF - 1
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(ss)
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(sr)
	jG = 1
	jH = dF + jG
	jI = dG - jG
	if uint32(jH) < uint32(jI) {
		dF = jH
		dG = jI
		goto fO
	}
	goto u
fP:
	jD = *(*int32)(unsafe.Add(a, uint32(dE)))
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(jD+int32(uint32(k)>>10)&4194302)+uint32(_consts[152]))))
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(jD+int32(uint32(k)>>4)&126+sl<<1))))
	cl = k&31 + sm<<2
	cm = fQ
	goto O
fQ:
	jz = int32(uint32(k)>>4) & 268435454
	if uint32(k) < 56320 {
		goto fR
	}
	fR = 0
fS:
	sf = *(*int32)(unsafe.Add(a, uint32(a9)))
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(jz+(fR+sf)))))
	jA = k & 31
	jB = *(*int32)(unsafe.Add(a, uint32(fO+sg<<4+jA<<2)))
	if jB != 192 {
		cn = jB
		goto Z
	}
	sh = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(sh)))
	si = *(*int32)(unsafe.Add(a, uint32(jC)))
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(fR+si+jz))))
	sk = *(*int32)(unsafe.Add(a, uint32(jC)+8))
	cl = jA + sj<<2
	cm = sk
	goto O
fN:
	if uint32(k) < 65536 {
		goto fQ
	}
	r1 = base.B2i32(1114111 < uint32(k))
	if 1114111 < uint32(k) {
		fP = 128
		goto aZ
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	if r2 <= k {
		goto fT
	}
	jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(jt+int32(uint32(k)>>10)&4194302)+uint32(_consts[152]))))
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(jt+int32(uint32(k)>>4)&126+r4<<1))))
	fP = k&31 + r5<<2
aZ:
	ju = *(*int32)(unsafe.Add(a, uint32(fO+fP<<2)))
	if ju != 192 {
		cn = ju
		goto Z
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(r6)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if 1114111 < uint32(k) {
		cl = 128
		cm = fQ
		goto O
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(dE)+32))
	if k < r7 {
		goto fP
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(dE)+36))
	cl = r8
	cm = fQ
	goto O
fT:
	r3 = *(*int32)(unsafe.Add(a, uint32(a9)+36))
	fP = r3
	goto aZ
fR:
	fR = 640
	goto fS
fU:
	jT = *(*int32)(unsafe.Add(a, uint32(dI)))
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(jT+int32(uint32(l)>>10)&4194302)+uint32(_consts[152]))))
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(jT+int32(uint32(l)>>4)&126+sT<<1))))
	co = l&31 + sU<<2
	cp = fU
	goto N
fV:
	jP = int32(uint32(l)>>4) & 268435454
	if uint32(l) < 56320 {
		goto fW
	}
	fV = 0
fX:
	sN = *(*int32)(unsafe.Add(a, uint32(ba)))
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(jP+(fV+sN)))))
	jQ = l & 31
	jR = *(*int32)(unsafe.Add(a, uint32(fS+sO<<4+jQ<<2)))
	if jR != 192 {
		cq = jR
		goto Y
	}
	sP = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(sP)))
	sQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(fV+sQ+jP))))
	sS = *(*int32)(unsafe.Add(a, uint32(jS)+8))
	co = jQ + sR<<2
	cp = sS
	goto N
fq:
	if uint32(l) < 65536 {
		goto fV
	}
	sz = base.B2i32(1114111 < uint32(l))
	if 1114111 < uint32(l) {
		fT = 128
		goto a0
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	if sA <= l {
		goto fY
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(jJ+int32(uint32(l)>>10)&4194302)+uint32(_consts[152]))))
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(jJ+int32(uint32(l)>>4)&126+sC<<1))))
	fT = l&31 + sD<<2
a0:
	jK = *(*int32)(unsafe.Add(a, uint32(fS+fT<<2)))
	if jK != 192 {
		cq = jK
		goto Y
	}
	sE = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(sE)))
	fU = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	if 1114111 < uint32(l) {
		co = 128
		cp = fU
		goto N
	}
	sF = *(*int32)(unsafe.Add(a, uint32(dI)+32))
	if l < sF {
		goto fU
	}
	sG = *(*int32)(unsafe.Add(a, uint32(dI)+36))
	co = sG
	cp = fU
	goto N
fY:
	sB = *(*int32)(unsafe.Add(a, uint32(ba)+36))
	fT = sB
	goto a0
fW:
	fV = 640
	goto fX
fr:
	sW = *(*int32)(unsafe.Add(a, uint32(c)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+52))
	m.StepsLeft = b - 1
	m.T0[sX].(func(*base.Module, int32, int32, int32))(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	goto u
fs:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = jU - 1
	goto ft
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto e
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto e
aX:
	tz = base.I32_div_s(D+1, int32(2))
	ks = aB | (tz<<16 + 8388608)
	be = D
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(A+be-1))))
	if tA == 0 {
		goto f0
	}
f1:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if be&1 != 0 {
		goto f2
	}
	tC = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	kv = tC + ku*10
	f5 = 2
f3:
	kw = kv << 1
	kx = 8
	if f5 < be {
		goto f4
	}
	kK = kx
	kL = ks
	kM = kw
f5:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG < 40 {
		dV = aG
		goto a2
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aG < kN {
		dV = aG
		goto a2
	}
	tM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < tM {
		goto e
	}
	dU = kN
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU < 1000 {
		goto f7
	}
	kO = 1
f8:
	bg = dU << (uint(kO) % 32)
	if bg <= aG {
		dU = bg
		goto f6
	}
	if dU <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ga = Fn21879(m, bg<<3)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if ga == 0 {
		goto k
	}
	kP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aG < kQ {
		goto f9
	}
	gb = kQ
ga:
	if gb < bg {
		goto gb
	}
	kR = bg
gc:
	kS = kR << 3
	if kS != 0 {
		goto gd
	}
ge:
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if tO != 0 {
		goto gf
	}
gg:
	tQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(tQ)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ga
	tR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = tR
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV + 1
	tS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(tS+dV<<3))) = base.I64_extend_i32_u(int32(int64((kM+10)<<(uint(kK)%32))|int64(kL)))<<32 | 83887360
	goto e
fw:
	D = jX
	goto fx
fy:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aC < 40 {
		dM = aC
		goto a3
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC < j5 {
		dM = aC
		goto a3
	}
	tc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < tc {
		goto e
	}
	dL = j5
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL < 1000 {
		goto gi
	}
	j6 = 1
gj:
	bb = dL << (uint(j6) % 32)
	if bb <= aC {
		dL = bb
		goto gh
	}
	if dL <= 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	fY = Fn21879(m, bb<<3)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	if fY == 0 {
		goto a1
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC < j8 {
		goto gk
	}
	fZ = j8
gl:
	if fZ < bb {
		goto gm
	}
	j9 = bb
gn:
	ka = j9 << 3
	if ka != 0 {
		goto gp
	}
gq:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if te != 0 {
		goto gr
	}
gs:
	tg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(tg)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fY
	th = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = th
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dM + 1
	ti = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ti+dM<<3))) = base.I64_extend_i32_u(B<<16+131072|aB)<<32 | 83887360
	goto e
gi:
	j6 = 2
	goto gj
gk:
	fZ = aC
	goto gl
gm:
	j9 = fZ
	goto gn
gp:
	base.MemoryCopy(m, fY, j7, ka)
	goto gq
gr:
	m.StepsLeft = b - 1
	Fn21881(m, j7)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto gs
fz:
	kb = B - 74
	kc = base.I32_div_u_s(kb&65535, int32(254))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD < 40 {
		dO = aD
		goto a4
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD < kd {
		dO = aD
		goto a4
	}
	tj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < tj {
		goto e
	}
	dN = kd
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dN < 1000 {
		goto gu
	}
	ke = 1
gv:
	bc = dN << (uint(ke) % 32)
	if bc <= aD {
		dN = bc
		goto gt
	}
	if dN <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	f0 = Fn21879(m, bc<<3)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	if f0 == 0 {
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD < kg {
		goto gw
	}
	f1 = kg
gx:
	if f1 < bc {
		goto gy
	}
	kh = bc
gz:
	ki = kh << 3
	if ki != 0 {
		goto gA
	}
gB:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if tl != 0 {
		goto gC
	}
gD:
	tn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(tn)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f0
	to = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dO = to
a4:
	kj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dO + kj
	tp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(tp+dO<<3))) = base.I64_extend_i32_u((kb+kc<<(uint(kj)%32))<<8&65280+512|(kc<<16+4980736)|aB)<<32 | 83887360
	goto e
gu:
	ke = 2
	goto gv
gw:
	f1 = aD
	goto gx
gy:
	kh = f1
	goto gz
gA:
	base.MemoryCopy(m, f0, kf, ki)
	goto gB
gC:
	m.StepsLeft = b - 1
	Fn21881(m, kf)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	goto gD
fB:
	kn = 2
	goto fC
fD:
	f4 = aE
	goto fE
fF:
	kq = f4
	goto fG
fH:
	base.MemoryCopy(m, f3, ko, kr)
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn21881(m, ko)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	goto fK
f0:
	kt = be - 2
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(kt+A))))
	if tB == 0 {
		be = kt
		goto fZ
	}
	goto f1
f2:
	kv = ku
	f5 = 1
	goto f3
f4:
	dR = kx
	f6 = ks
	ky = kw
	f7 = f5
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = ky + 11
	if dR == 0 {
		goto gF
	}
	cs = dR - 8
	ct = int32(int64(kz<<(uint(dR)%32)) | int64(f6))
aa:
	kH = f7 + A
	tK = int32(*(*int8)(unsafe.Add(a, uint32(kH))))
	tL = int32(*(*int8)(unsafe.Add(a, uint32(kH)+1)))
	kI = (tK*10 + tL) << 1
	kJ = f7 + 2
	if kJ < be {
		dR = cs
		f6 = ct
		ky = kI
		f7 = kJ
		goto gE
	}
	kK = cs
	kL = ct
	kM = kI
	goto f5
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	cs = kB
	ct = aB
	goto aa
gF:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aF < 40 {
		dT = aF
		goto a6
	}
	kA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF < kA {
		dT = aF
		goto a6
	}
	kB = 16
	tD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < tD {
		goto gG
	}
	dS = kA
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dS < 1000 {
		goto gI
	}
	kC = 1
gJ:
	bf = dS << (uint(kC) % 32)
	if bf <= aF {
		dS = bf
		goto gH
	}
	if dS <= 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	f8 = Fn21879(m, bf<<3)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	if f8 == 0 {
		goto a5
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aF < kE {
		goto gK
	}
	f9 = kE
gL:
	if f9 < bf {
		goto gM
	}
	kF = bf
gN:
	kG = kF << 3
	if kG != 0 {
		goto gO
	}
gP:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if tF != 0 {
		goto gQ
	}
gR:
	tH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(tH)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f8
	tI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dT = tI
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dT + 1
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(tJ+dT<<3))) = base.I64_extend_i32_u(f6|kz)<<32 | 83887360
	cs = 16
	ct = aB
	goto aa
gG:
	cs = kB
	ct = aB
	goto aa
gI:
	kC = 2
	goto gJ
gK:
	f9 = aF
	goto gL
gM:
	kF = f9
	goto gN
gO:
	base.MemoryCopy(m, f8, kD, kG)
	goto gP
gQ:
	m.StepsLeft = b - 1
	Fn21881(m, kD)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	goto gR
f7:
	kO = 2
	goto f8
f9:
	gb = aG
	goto ga
gb:
	kR = gb
	goto gc
gd:
	base.MemoryCopy(m, ga, kP, kS)
	goto ge
gf:
	m.StepsLeft = b - 1
	Fn21881(m, kP)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	goto gg
aK:
	t8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	n = e
	o = f
	j = t9
	goto b
dW:
	kW = 2
	goto dX
dY:
	gd = aH
	goto dZ
d0:
	kZ = gd
	goto d1
d2:
	base.MemoryCopy(m, gc, kX, k0)
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn21881(m, kX)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	goto d5
dU:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cu != 0 {
		goto gS
	}
	k5 = 2
gT:
	k6 = cv + k5
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k7 < k6 {
		goto gU
	}
	dZ = cv
gV:
	lc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ld = lc + dZ<<3
	cw = *(*int32)(unsafe.Add(a, uint32(bi+k3<<2)))
	le = cw & 255
	if uint32(le) <= 191 {
		goto gW
	}
	qz = base.I64_extend_i32_u(cw & -256)
	if cw&15 != 1 {
		ik = qz
		goto a7
	}
	ik = qz<<32 | 83887360
a7:
	*(*int64)(unsafe.Add(a, uint32(ld))) = ik
	cx = *(*int32)(unsafe.Add(a, uint32(bi+k4<<2+76)))
	lf = cx & 255
	if uint32(lf) <= 191 {
		goto gX
	}
	qA = base.I64_extend_i32_u(cx & -256)
	if cx&15 != 1 {
		il = qA
		goto a8
	}
	il = qA<<32 | 83887360
a8:
	lg = dZ + 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lg
	*(*int64)(unsafe.Add(a, uint32(ld+8))) = il
	if cu == 0 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bi+cu<<2+156)))
	lh = cy & 255
	if uint32(lh) <= 191 {
		goto gY
	}
	qB = base.I64_extend_i32_u(cy & -256)
	if cy&15 != 1 {
		im = qB
		goto a9
	}
	im = qB<<32 | 83887360
a9:
	li = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ + li
	*(*int64)(unsafe.Add(a, uint32(lc+lg<<(uint(li)%32)))) = im
	m.StepsLeft = b
	return
gS:
	k5 = 3
	goto gT
gU:
	ua = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ua {
		goto d
	}
	dY = k7
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dY < 1000 {
		goto g0
	}
	k8 = 1
g1:
	bj = dY << (uint(k8) % 32)
	if bj < k6 {
		dY = bj
		goto gZ
	}
	if dY <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	gf = Fn21879(m, bj<<3)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if gf == 0 {
		goto c
	}
	if cv <= 0 {
		goto ba
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cv < k9 {
		goto g2
	}
	gg = k9
g3:
	if gg < bj {
		goto g4
	}
	la = bj
g5:
	lb = la << 3
	if lb == 0 {
		goto ba
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, gf, uc, lb)
ba:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ud != 0 {
		goto g6
	}
g7:
	ug = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ug)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gf
	uh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = uh
	goto gV
g0:
	k8 = 2
	goto g1
g2:
	gg = cv
	goto g3
g4:
	la = gg
	goto g5
g6:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn21881(m, ue)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	goto g7
gW:
	ik = base.I64_extend_i32_u(le<<8) | (base.I64_extend_i32_u(cw<<16&-16777216) | base.I64_extend_i32_u(cw&-65536)<<32)
	goto a7
gX:
	il = base.I64_extend_i32_u(lf<<8) | (base.I64_extend_i32_u(cx<<16&-16777216) | base.I64_extend_i32_u(cx&-65536)<<32)
	goto a8
gY:
	im = base.I64_extend_i32_u(lh<<8) | (base.I64_extend_i32_u(cy<<16&-16777216) | base.I64_extend_i32_u(cy&-65536)<<32)
	goto a9
dO:
	n = e
	o = f
	j = -1
	goto b
dP:
	n = e
	o = K
	j = -1
	goto b
dQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	uq = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(d1)+32))
	if ur <= K {
		goto g8
	}
	lk = *(*int32)(unsafe.Add(a, uint32(d1)))
	ll = 1
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(lk+K>>11<<(uint(ll)%32))+uint32(_consts[152]))))
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(lk+int32(uint32(K)>>4)&126+ut<<(uint(ll)%32)))))
	lm = d0&31 + uu<<2
g9:
	ln = *(*int32)(unsafe.Add(a, uint32(uq+lm<<2)))
	if ln != 192 {
		n = e
		o = K
		j = ln
		goto b
	}
	goto dR
g8:
	us = *(*int32)(unsafe.Add(a, uint32(d1)+36))
	lm = us
	goto g9
dS:
	ux = *(*int32)(unsafe.Add(a, uint32(d2)+36))
	lr = ux
	goto dT
dB:
	lw = lv - 4
	lx = 251
	ly = base.I32_div_s(lw, lx)
	lC = ly
	lD = (lw-ly*lx)<<16 + 262144
	goto dC
dE:
	lF = 2
	goto dF
dG:
	gj = aI
	goto dH
dI:
	lI = gj
	goto dJ
dK:
	base.MemoryCopy(m, gi, lG, lJ)
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn21881(m, lG)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto dN
do:
	uI = *(*int32)(unsafe.Add(a, uint32(c)))
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+44))
	m.StepsLeft = b - 1
	uK = m.T0[uJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	if uK != 0 {
		z = c
		dr = -195323
		fk = d
		goto V
	}
	goto dp
dr:
	lN = 2
	goto ds
dt:
	gn = aJ
	goto du
dv:
	lQ = gn
	goto dw
dx:
	base.MemoryCopy(m, gm, lO, lR)
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn21881(m, lO)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	goto dA
c4:
	gq = (int32(uint32(aK)>>10) + 55232) & lS
	goto c5
c6:
	lX = u4
	goto c7
c8:
	lY = 1
	mb = lY
	mc = cz - lY
	goto dl
c9:
	gs = u5
	goto da
db:
	gt = cz
	goto dc
dd:
	gu = gt
	goto de
df:
	gv = aL + 10
	goto dg
di:
	bm = d6
	goto aH
dj:
	ma = cA - 2
	goto dk
dm:
	n = e
	o = f
	j = V
	goto b
I:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mp
	cD = mp
	goto J
bb:
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(gF))))
	if H != vj {
		goto I
	}
	mm = gF + 2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mm
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gE - 49
	mn = 1
	if gE != 48 {
		ec = mn
		goto W
	}
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(mm))))
	if uint32(mo) < 64 {
		ec = mn
		goto W
	}
	cD = int32(uint32(mo)>>15) ^ 3
	goto J
cm:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = -1
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gy = d8 + 2
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	if uint32(W) < 48 {
		goto ha
	}
	if uint32(W) < 64 {
		goto hb
	}
	if base.I32_extend16_s(W) < 0 {
		goto I
	}
	gz = W & 63
	if uint32(W) < 16448 {
		d9 = gy
		goto bc
	}
	if 32704 <= uint32(W) {
		goto hc
	}
	d9 = d8 + 4
bc:
	if 47 < uint32(gz) {
		gE = gz
		gF = d9
		goto bb
	}
	m.StepsLeft = b - 1
	vf = Fn22464(m, y, d9, gz, H)
	a = m.M
	b = m.StepsLeft
	cD = vf
	goto J
ha:
	m.StepsLeft = b - 1
	ve = Fn22464(m, y, gy, W, H)
	a = m.M
	b = m.StepsLeft
	cD = ve
	goto J
hb:
	gE = W
	gF = gy
	goto bb
hc:
	d9 = d8 + 6
	goto bc
at:
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	if vh != mf&65535 {
		goto I
	}
	mi = gD + 2
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = mi
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gC - 49
	if gC != 48 {
		goto au
	}
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(mi))))
	if uint32(mj) < 64 {
		goto au
	}
	mk = int32(uint32(mj)>>15) ^ 3
	goto cr
cn:
	mg = X
	mh = gA
	goto cq
co:
	gC = X
	gD = gA
	goto at
cp:
	eb = ea + 6
	goto as
P:
	qn = r + 16
	if 65536 <= aw {
		goto hd
	}
	qo = aw
he:
	m.StepsLeft = b - 1
	Ag = Fn22465(m, qn, qo)
	a = m.M
	b = m.StepsLeft
	qp = Ag
hf:
	q = fi
	ed = qp
	mq = aw
	aM = fj
	ee = ee + 1
	goto cs
bd:
	ie = 1
	if dq == 0 {
		fi = ie
		aw = fh
		fj = E
		goto P
	}
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(dq)+8)))
	if uint32(Ad) < 32 {
		fi = ie
		aw = fh
		fj = E
		goto P
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(dq)+140)) = Ae
	Au = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(dq)+144)) = Au
	fi = ie
	aw = fh
	fj = E
	goto P
ab:
	if fg < 0 {
		aZ = E
		goto t
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+364))
	dq = Ac
	fh = fg
	goto bd
ct:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ef = int32(*(*int16)(unsafe.Add(a, uint32(aN))))
	gG = ef & 65535
	if ef < 0 {
		goto hg
	}
	if uint32(ef) <= 16447 {
		goto hh
	}
	if uint32(ef) <= 32703 {
		goto hi
	}
	vo = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	E = vo | vp<<16
v:
	if ed&1 == 0 {
		aZ = E
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if Y == 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+132))
	vq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	mr = int32(*(*int16)(unsafe.Add(a, uint32(Y)+8)))
	if mr < 0 {
		goto hj
	}
	ms = mr >> 5
hk:
	if ms <= cE {
		goto be
	}
	gH = Y + 4
	vr = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	gI = int32(*(*int16)(unsafe.Add(a, uint32(gH)+4)))
	if gI < 0 {
		goto hl
	}
	gJ = gI >> 5
hm:
	if uint32(gJ) <= uint32(cE) {
		aO = 65535
		goto l
	}
	vs = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	if gI&2 != 0 {
		goto hn
	}
	gK = vs
ho:
	mt = gK + cE<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(mt))))
	if L&63488 != 55296 {
		aO = L
		goto l
	}
	if L&1024 == 0 {
		goto hp
	}
	if cE <= 0 {
		aO = L
		goto l
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(mt-2))))
	if mw&64512 != 55296 {
		aO = L
		goto l
	}
	aO = L + mw<<10 - 56613888
l:
	gL = aO
hq:
	if uint32(gL) < 65536 {
		goto hr
	}
	mx = 2
hs:
	vt = *(*int32)(unsafe.Add(a, uint32(Y)+132))
	*(*int32)(unsafe.Add(a, uint32(Y)+132)) = mx + vt
	fg = gL
	goto ab
hg:
	eg = gG & 32767
	if uint32(eg) < 16384 {
		E = eg
		goto v
	}
	if eg == 32767 {
		vl = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
		vm = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
		E = vl | vm<<16
		goto v
	}
	vk = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	E = vk | eg<<16 - 1073741824
	goto v
hh:
	E = int32(uint32(gG)>>6) - 1
	goto v
hi:
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	E = vn | gG<<10&33488896 - 16842752
	goto v
be:
	vu = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if vu == 0 {
		aZ = E
		goto t
	}
	vv = *(*int32)(unsafe.Add(a, uint32(c)))
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+24))
	m.StepsLeft = b - 1
	cF = m.T0[vw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+364))
	my = 0
	if base.B2i32(cG == my)|base.B2i32(cF < my) != 0 {
		goto bf
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+8)))
	if uint32(vy) < 32 {
		goto bf
	}
	vz = *(*int32)(unsafe.Add(a, uint32(cG)+132))
	*(*int32)(unsafe.Add(a, uint32(cG)+132)) = vz + 1
bf:
	if cF < 0 {
		fg = cF
		goto ab
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if mz <= 0 {
		fg = cF
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = mz - 1
	dq = cG
	fh = cF
	goto bd
hj:
	ms = vq
	goto hk
hl:
	gJ = vr
	goto hm
hn:
	gK = Y + 10
	goto ho
hp:
	mu = cE + 1
	if mu == gJ {
		aO = L
		goto l
	}
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(gK+mu<<1))))
	if mv&64512 != 56320 {
		aO = L
		goto l
	}
	gL = L<<10 + mv - 56613888
	goto hq
hr:
	mx = 1
	goto hs
q:
	at = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if at == 0 {
		ff = F
		goto bg
	}
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(at)+8)))
	if uint32(pV) < 32 {
		ff = F
		goto bg
	}
	b4 = at + 4
	dk = *(*int32)(unsafe.Add(a, uint32(at)+132))
	zW = *(*int32)(unsafe.Add(a, uint32(at)+12))
	pW = base.I32_extend16_s(pV)
	if pW < 0 {
		goto ht
	}
	dl = pW >> 5
hu:
	e6 = dk - dl
	if 0 < e6 {
		goto hv
	}
	p9 = 0
	fb = p9 - F
	z3 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+4)))
	qb = base.I32_extend16_s(qa)
	if qb < p9 {
		goto hw
	}
	b9 = qb >> 5
hx:
	if dk < b9 {
		goto hy
	}
	ia = b9
hz:
	qc = 0
	if qc <= dk {
		goto hA
	}
	fc = qc
hB:
	z4 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if qa&2 != 0 {
		goto hC
	}
	ca = z4
hD:
	if 0 < fb {
		goto hE
	}
	qj = 0
	if base.B2i32(fb == qj)|base.B2i32(fc <= qj) != 0 {
		cc = fc
		goto w
	}
	ib = 0 - fb
	dp = ia
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = 1
	fe = dp - qk
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+fe<<(uint(qk)%32)))))
	if z7&64512 != 56320 {
		goto hG
	}
	if uint32(dp) < 2 {
		cb = fe
		goto bh
	}
	z8 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+dp<<1-4))))
	if z8&64512 == 55296 {
		goto hH
	}
	ql = fe
hI:
	cb = ql
bh:
	if ib < 2 {
		cc = cb
		goto w
	}
	if 0 < cb {
		ib = ib - 1
		dp = cb
		goto hF
	}
	cc = cb
w:
	ic = 0
	id = cc
bi:
	*(*int32)(unsafe.Add(a, uint32(at)+132)) = id
	ff = ic
bg:
	z9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+52))
	m.StepsLeft = b - 1
	m.T0[Aa].(func(*base.Module, int32, int32, int32))(m, c, ff, d)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if qm < 0 {
		aZ = aM
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = ff + qm
	aZ = aM
	goto t
cJ:
	m0 = 0
	eo = m0 - q
	vR = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+4)))
	m2 = base.I32_extend16_s(m1)
	if m2 < m0 {
		goto hJ
	}
	bs = m2 >> 5
hK:
	if cJ < bs {
		goto hL
	}
	gT = bs
hM:
	m3 = 0
	if m3 <= cJ {
		goto hN
	}
	ep = m3
hO:
	vS = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if m1&2 != 0 {
		goto hP
	}
	bt = vS
hQ:
	if 0 < eo {
		goto hR
	}
	na = 0
	if base.B2i32(eo == na)|base.B2i32(ep <= na) != 0 {
		bv = ep
		goto x
	}
	gU = 0 - eo
	cO = gT
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = 1
	er = cO - nb
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(bt+er<<(uint(nb)%32)))))
	if vV&64512 != 56320 {
		goto hT
	}
	if uint32(cO) < 2 {
		bu = er
		goto bj
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(bt+cO<<1-4))))
	if vW&64512 == 55296 {
		goto hU
	}
	nc = er
hV:
	bu = nc
bj:
	if gU < 2 {
		bv = bu
		goto x
	}
	if 0 < bu {
		gU = gU - 1
		cO = bu
		goto hS
	}
	bv = bu
x:
	gV = 0
	gW = bv
	goto aA
cK:
	ek = ej - q
	vL = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+4)))
	mP = base.I32_extend16_s(mO)
	if mP < 0 {
		goto hW
	}
	bo = mP >> 5
hX:
	if cK < bo {
		goto hY
	}
	gR = bo
hZ:
	mQ = 0
	if mQ <= cK {
		goto h0
	}
	el = mQ
h1:
	vM = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if mO&2 != 0 {
		goto h2
	}
	bp = vM
h3:
	if 0 < ek {
		goto h4
	}
	mX = 0
	if base.B2i32(ek == mX)|base.B2i32(el <= mX) != 0 {
		br = el
		goto y
	}
	gS = 0 - ek
	cM = gR
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mY = 1
	en = cM - mY
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(bp+en<<(uint(mY)%32)))))
	if vP&64512 != 56320 {
		goto h6
	}
	if uint32(cM) < 2 {
		bq = en
		goto bk
	}
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(bp+cM<<1-4))))
	if vQ&64512 == 55296 {
		goto h7
	}
	mZ = en
h8:
	bq = mZ
bk:
	if gS < 2 {
		br = bq
		goto y
	}
	if 0 < bq {
		gS = gS - 1
		cM = bq
		goto h5
	}
	br = bq
y:
	gV = ej
	gW = br
	goto aA
ay:
	fi = q + 1
	aw = mN
	fj = aM
	goto P
aw:
	vE = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if vE == 0 {
		goto av
	}
	vF = *(*int32)(unsafe.Add(a, uint32(c)))
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+24))
	m.StepsLeft = b - 1
	cI = m.T0[vG].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+364))
	mH = 0
	if base.B2i32(eh == mH)|base.B2i32(cI < mH) != 0 {
		goto bl
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+8)))
	if uint32(vI) < 32 {
		goto bl
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(eh)+132))
	*(*int32)(unsafe.Add(a, uint32(eh)+132)) = vJ + 1
bl:
	if cI < 0 {
		ei = cI
		goto ax
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if mI <= 0 {
		ei = cI
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = mI - 1
	mN = cI
	goto ay
cu:
	mB = vA
	goto cv
cw:
	gO = vB
	goto cx
cy:
	gP = Z + 10
	goto cz
cA:
	mD = cH + 1
	if mD == gO {
		aP = N
		goto g
	}
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(gP+mD<<1))))
	if mE&64512 != 56320 {
		aP = N
		goto g
	}
	gQ = N<<10 + mE - 56613888
	goto cB
cC:
	mG = 1
	goto cD
cE:
	mK = i & 256
	goto cF
cH:
	cK = vK
	goto cI
hW:
	bo = vL
	goto hX
hY:
	gR = cK
	goto hZ
h0:
	el = gR
	goto h1
h2:
	bp = aa + 10
	goto h3
h4:
	ab = el
	mR = ek + 1
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab < bo {
		goto ia
	}
	if 0 <= bo {
		br = ab
		goto y
	}
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(bp+ab<<1))))
	if mS == 0 {
		br = ab
		goto y
	}
	mT = mS
ib:
	cL = ab + 1
	if mT&64512 != 55296 {
		em = cL
		goto bm
	}
	if cL == bo {
		em = cL
		goto bm
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(bp+cL<<1))))
	if vO&64512 == 56320 {
		goto ic
	}
	mU = cL
id:
	em = mU
bm:
	mV = 1
	mW = mR - mV
	if mV < mW {
		ab = em
		mR = mW
		goto h9
	}
	br = em
	goto y
ia:
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(bp+ab<<1))))
	mT = vN
	goto ib
ic:
	mU = ab + 2
	goto id
h6:
	bq = en
	goto bk
h7:
	mZ = cM - 2
	goto h8
hJ:
	bs = vR
	goto hK
hL:
	gT = cJ
	goto hM
hN:
	ep = gT
	goto hO
hP:
	bt = aa + 10
	goto hQ
hR:
	ac = ep
	m4 = eo + 1
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac < bs {
		goto ig
	}
	if 0 <= bs {
		bv = ac
		goto x
	}
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+ac<<1))))
	if m5 == 0 {
		bv = ac
		goto x
	}
	m6 = m5
ih:
	cN = ac + 1
	if m6&64512 != 55296 {
		eq = cN
		goto bn
	}
	if cN == bs {
		eq = cN
		goto bn
	}
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(bt+cN<<1))))
	if vU&64512 == 56320 {
		goto ii
	}
	m7 = cN
ij:
	eq = m7
bn:
	m8 = 1
	m9 = m4 - m8
	if m8 < m9 {
		ac = eq
		m4 = m9
		goto ie
	}
	bv = eq
	goto x
ig:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(bt+ac<<1))))
	m6 = vT
	goto ih
ii:
	m7 = ac + 2
	goto ij
hT:
	bu = er
	goto bj
hU:
	nc = cO - 2
	goto hV
cL:
	nf = es + ne
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = nf
	ng = base.B2i32(nf == 0)
	goto cM
aB:
	if ng != 0 {
		cR = -1
		goto K
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(c)))
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+24))
	m.StepsLeft = b - 1
	cQ = m.T0[v5].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+364))
	no = 0
	if base.B2i32(et == no)|base.B2i32(cQ < no) != 0 {
		goto bo
	}
	v7 = int32(*(*uint16)(unsafe.Add(a, uint32(et)+8)))
	if uint32(v7) < 32 {
		goto bo
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(et)+132))
	*(*int32)(unsafe.Add(a, uint32(et)+132)) = v8 + 1
bo:
	if cQ < 0 {
		cR = cQ
		goto K
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if np <= 0 {
		cR = cQ
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = np - 1
	cR = cQ
	goto K
cN:
	ni = v0
	goto cO
cP:
	gZ = v1
	goto cQ
cR:
	g0 = ad + 10
	goto cS
cT:
	nk = cP + 1
	if nk == gZ {
		aQ = O
		goto h
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(g0+nk<<1))))
	if nl&64512 != 56320 {
		aQ = O
		goto h
	}
	g1 = O<<10 + nl - 56613888
	goto cU
cV:
	nn = 1
	goto cW
cX:
	wa = *(*int32)(unsafe.Add(a, uint32(s)+40))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(wa+int32(uint32(h)>>8)))))
	nr = 0
	if base.B2i32(nq == nr)|base.B2i32(int32(1)<<(uint(int32(uint32(h)>>5)&7)%32)&nq == nr) != 0 {
		F = eu
		goto q
	}
	goto cY
r:
	g3 = cU
	goto aC
L:
	nt = 0
	wv = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	if uint32(ae) <= uint32(wv) {
		cU = nt
		goto r
	}
	ww = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	if ae == ww|1 {
		cU = nt
		goto r
	}
	wx = *(*int32)(unsafe.Add(a, uint32(s)+36))
	wy = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(s)+26)))
	if uint32(ae) < uint32(nu) {
		goto ik
	}
	nv = wy + (ae - nu)
il:
	nw = wx + nv&65534
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(nw))))
	ny = int32(uint32(nx) >> 8)
	if nx&128 == 0 {
		cU = ny
		goto r
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(nw-1))))
	cU = wz<<8 | ny
	goto r
cZ:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+32))
	wb = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if uint32(h) <= 65535 {
		goto im
	}
	if uint32(h) <= 1114111 {
		goto in
	}
	wh = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ev = wh - 1
ac:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(wb+ev<<1))))
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(s)+22)))
	if uint32(cT) < uint32(wi) {
		ae = cT
		goto L
	}
	if uint32(cT) < 64512 {
		bx = cT
		goto c0
	}
	g3 = int32(uint32(cT)>>1) & 255 * 257
	goto aC
im:
	wc = *(*int32)(unsafe.Add(a, uint32(bw)))
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(wc+int32(uint32(h)>>5)&134217726))))
	ev = wd + h&63
	goto ac
in:
	we = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if !(we <= h) {
		m.StepsLeft = b - 1
		wg = Fn22737(m, bw, h)
		a = m.M
		b = m.StepsLeft
		ev = wg
		goto ac
	}
	wf = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ev = wf - 2
	goto ac
c1:
	by = *(*int32)(unsafe.Add(a, uint32(s)+32))
	wm = *(*int32)(unsafe.Add(a, uint32(by)+4))
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(s)+24)))
	bz = h + int32(uint32(bx)>>3) - wn
	if uint32(bz) <= 65535 {
		goto io
	}
	if uint32(bz) <= 1114111 {
		goto ip
	}
	wt = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ew = wt - 1
ad:
	wu = int32(*(*uint16)(unsafe.Add(a, uint32(wm+ew<<1))))
	ae = wu
	goto L
io:
	wo = *(*int32)(unsafe.Add(a, uint32(by)))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo+int32(uint32(bz)>>5)&134217726))))
	ew = wp + bz&63
	goto ad
ip:
	wq = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if !(wq <= bz) {
		m.StepsLeft = b - 1
		ws = Fn22737(m, by, bz)
		a = m.M
		b = m.StepsLeft
		ew = ws
		goto ad
	}
	wr = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ew = wr - 2
	goto ad
ik:
	nv = ae
	goto il
m:
	zT = *(*int32)(unsafe.Add(a, uint32(c)))
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+52))
	m.StepsLeft = b - 1
	m.T0[zU].(func(*base.Module, int32, int32, int32))(m, c, aY, d)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if pU < 0 {
		b3 = aM
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = pU + aY
	b3 = aM
	goto s
iq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = pT
	b3 = pT
	goto s
c2:
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if h < wB {
		g7 = g4
		goto bp
	}
	if uint32(h) <= 65535 {
		goto ir
	}
is:
	if h&-1024 != 55296 {
		goto it
	}
	g5 = 1
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	if uint32(g5) < uint32(wL) {
		af = g5
		goto Q
	}
	bB = g5
iu:
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(t)+30)))
	if uint32(wM) <= uint32(bB) {
		cW = 0
		goto z
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(t)+26)))
	if uint32(wN) <= uint32(bB) {
		af = bB
		goto Q
	}
	nB = bB & 6
	if 3 <= uint32(nB) {
		goto iv
	}
	g6 = int32(uint32(nB) >> 1)
bq:
	g7 = g6
bp:
	P = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if P == 0 {
		goto br
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)+132))
	w2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	nI = int32(*(*int16)(unsafe.Add(a, uint32(P)+8)))
	if nI < 0 {
		goto iw
	}
	nJ = nI >> 5
ix:
	if nJ <= cX {
		goto br
	}
	g8 = P + 4
	w3 = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	g9 = int32(*(*int16)(unsafe.Add(a, uint32(g8)+4)))
	if g9 < 0 {
		goto iy
	}
	ha = g9 >> 5
iz:
	if uint32(ha) <= uint32(cX) {
		aR = 65535
		goto n
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(g8)+16))
	if g9&2 != 0 {
		goto iA
	}
	hb = w4
iB:
	nK = hb + cX<<1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	if Q&63488 != 55296 {
		aR = Q
		goto n
	}
	if Q&1024 == 0 {
		goto iC
	}
	if cX <= 0 {
		aR = Q
		goto n
	}
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(nK-2))))
	if nN&64512 != 55296 {
		aR = Q
		goto n
	}
	aR = Q + nN<<10 - 56613888
n:
	hc = aR
iD:
	if uint32(hc) < 65536 {
		goto iE
	}
	nO = 2
iF:
	w5 = *(*int32)(unsafe.Add(a, uint32(P)+132))
	*(*int32)(unsafe.Add(a, uint32(P)+132)) = nO + w5
	eA = hc
bs:
	if 0 <= eA {
		u = eA
		goto bt
	}
	xc = *(*int32)(unsafe.Add(a, uint32(c)+364))
	ag = xc
iG:
	nR = 1
	if ag == 0 {
		aY = nR
		goto m
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	if uint32(nS) < 32 {
		aY = nR
		goto m
	}
	nT = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)+132))
	xd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	nU = base.I32_extend16_s(nS)
	if nU < nT {
		goto iH
	}
	nV = nU >> 5
iI:
	if cZ <= nV {
		goto iJ
	}
	nW = 1
	oh = nW
	oi = cZ - nW
iK:
	*(*int32)(unsafe.Add(a, uint32(ag)+132)) = oi
	aY = oh
	goto m
ir:
	wC = *(*int32)(unsafe.Add(a, uint32(t)+40))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(wC+int32(uint32(h)>>8)))))
	nA = 0
	if base.B2i32(nz == nA)|base.B2i32(int32(1)<<(uint(int32(uint32(h)>>5)&7)%32)&nz == nA) != 0 {
		g7 = g4
		goto bp
	}
	goto is
z:
	g6 = cW
	goto bq
Q:
	nC = 0
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	if uint32(af) <= uint32(wX) {
		cW = nC
		goto z
	}
	wY = int32(*(*uint16)(unsafe.Add(a, uint32(t)+12)))
	if af == wY|1 {
		cW = nC
		goto z
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(t)+36))
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(t)+26)))
	if uint32(af) < uint32(nD) {
		goto iL
	}
	nE = w0 + (af - nD)
iM:
	nF = wZ + nE&65534
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(nF))))
	nH = int32(uint32(nG) >> 8)
	if nG&128 == 0 {
		cW = nH
		goto z
	}
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(nF-1))))
	cW = w1<<8 | nH
	goto z
it:
	bA = *(*int32)(unsafe.Add(a, uint32(t)+32))
	wD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if uint32(h) <= 65535 {
		goto iN
	}
	if uint32(h) <= 1114111 {
		goto iO
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ex = wJ - 1
ae:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(wD+ex<<1))))
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(t)+22)))
	if uint32(cV) < uint32(wK) {
		af = cV
		goto Q
	}
	if uint32(cV) < 64512 {
		bB = cV
		goto iu
	}
	g6 = int32(uint32(cV)>>1) & 255 * 257
	goto bq
iN:
	wE = *(*int32)(unsafe.Add(a, uint32(bA)))
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(wE+int32(uint32(h)>>5)&134217726))))
	ex = wF + h&63
	goto ae
iO:
	wG = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if !(wG <= h) {
		m.StepsLeft = b - 1
		wI = Fn22737(m, bA, h)
		a = m.M
		b = m.StepsLeft
		ex = wI
		goto ae
	}
	wH = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ex = wH - 2
	goto ae
iv:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	wO = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(t)+24)))
	bD = h + int32(uint32(bB)>>3) - wP
	if uint32(bD) <= 65535 {
		goto iP
	}
	if uint32(bD) <= 1114111 {
		goto iQ
	}
	wV = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ey = wV - 1
af:
	wW = int32(*(*uint16)(unsafe.Add(a, uint32(wO+ey<<1))))
	af = wW
	goto Q
iP:
	wQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(wQ+int32(uint32(bD)>>5)&134217726))))
	ey = wR + bD&63
	goto af
iQ:
	wS = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if !(wS <= bD) {
		m.StepsLeft = b - 1
		wU = Fn22737(m, bC, bD)
		a = m.M
		b = m.StepsLeft
		ey = wU
		goto af
	}
	wT = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ey = wT - 2
	goto af
iL:
	nE = af
	goto iM
iR:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if aj != 0 {
		goto iS
	}
	m.StepsLeft = b - 1
	R = Fn21879(m, 152)
	a = m.M
	b = m.StepsLeft
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	if R == 0 {
		goto iq
	}
	ou = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+72)) = uint16(ou)
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(ou)
	*(*int32)(unsafe.Add(a, uint32(R)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+132)) = 0
	ov = 25677624
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = ov
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ov
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = R
	ow = R
iT:
	ox = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ox
	hz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hz
	if 2 <= cS {
		goto iU
	}
	oI = hz
	c7 = ow
	oJ = hz
	oK = ox
iV:
	*(*int32)(unsafe.Add(a, uint32(c7)+148)) = oK
	*(*int32)(unsafe.Add(a, uint32(c7)+144)) = oI
	*(*int32)(unsafe.Add(a, uint32(c7)+140)) = oJ
	aS = c7
ag:
	*(*int32)(unsafe.Add(a, uint32(aS)+136)) = 0
	hI = aS + 68
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+4)))
	if yk&1 != 0 {
		goto iW
	}
iX:
	oL = 0
	ym = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	oM = int32(*(*int16)(unsafe.Add(a, uint32(aS)+72)))
	if oM < oL {
		goto iY
	}
	oN = oM >> 5
iZ:
	m.StepsLeft = b - 1
	Fn23053(m, hI, oL, oN, h)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	oO = 2
	hJ = g7
	oP = aM
	hK = eD
	bN = u
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(int32(uint32(hK&65280)>>8)) <= uint32(hJ&255) {
		goto bu
	}
	if 65536 <= bN {
		goto i1
	}
	oQ = bN
i2:
	m.StepsLeft = b - 1
	yp = Fn22465(m, g, oQ)
	a = m.M
	b = m.StepsLeft
	hL = yp
i3:
	if hL < 2 {
		goto bu
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(am))))
	hM = eM & 65535
	if eM < 0 {
		goto i4
	}
	if uint32(eM) <= 16447 {
		goto i5
	}
	if uint32(eM) <= 32703 {
		goto i6
	}
	yu = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	yv = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	aT = yu | yv<<16
A:
	hN = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+364))
	yw = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	oR = int32(*(*int16)(unsafe.Add(a, uint32(aU)+72)))
	if oR < hN {
		goto i7
	}
	oS = oR >> 5
i8:
	*(*int32)(unsafe.Add(a, uint32(aU)+136)) = oS
	if hL&1 == 0 {
		C = hN
		ap = aT
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+144)) = am
	yx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(aU)+140)) = yx
	yy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+148)) = yy
	eO = hN
	oU = hJ
	aV = aT
	an = aU
i9:
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+132))
	yD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	oV = int32(*(*int16)(unsafe.Add(a, uint32(an)+8)))
	if oV < 0 {
		goto ja
	}
	oW = oV >> 5
jb:
	if c8 < oW {
		goto jc
	}
	yH = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if yH == 0 {
		C = eO
		ap = aV
		goto B
	}
	yI = *(*int32)(unsafe.Add(a, uint32(c)))
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)+24))
	m.StepsLeft = b - 1
	c9 = m.T0[yJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+364))
	o2 = 0
	if base.B2i32(eP == o2)|base.B2i32(c9 < o2) != 0 {
		goto bv
	}
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(eP)+8)))
	if uint32(yL) < 32 {
		goto bv
	}
	yM = *(*int32)(unsafe.Add(a, uint32(eP)+132))
	*(*int32)(unsafe.Add(a, uint32(eP)+132)) = yM + 1
bv:
	if c9 < 0 {
		eQ = c9
		goto ah
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if o3 <= 0 {
		eQ = c9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = o3 - 1
	w = c9
jd:
	eR = eO + 1
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	yN = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if uint32(w) < uint32(yN) {
		C = eR
		ap = aV
		goto B
	}
	if uint32(w) <= 65535 {
		goto je
	}
jf:
	if w&-1024 != 55296 {
		goto jg
	}
	hU = 1
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(x)+22)))
	if uint32(hU) < uint32(yX) {
		ao = hU
		goto R
	}
	bP = hU
jh:
	yY = int32(*(*uint16)(unsafe.Add(a, uint32(x)+30)))
	if uint32(yY) <= uint32(bP) {
		db = 0
		goto C
	}
	yZ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+26)))
	if uint32(yZ) <= uint32(bP) {
		ao = bP
		goto R
	}
	o6 = bP & 6
	if 3 <= uint32(o6) {
		goto ji
	}
	eU = int32(uint32(o6) >> 1)
bw:
	if 255 < uint32(eU) {
		oO = eR
		hJ = oU
		oP = aV
		hK = eU
		bN = w
		goto i0
	}
	C = eR
	ap = aV
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if aq == 0 {
		e4 = C
		goto bx
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+8)))
	if uint32(pd) < 32 {
		e4 = C
		goto bx
	}
	bS = aq + 4
	dc = *(*int32)(unsafe.Add(a, uint32(aq)+132))
	ze = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	pe = base.I32_extend16_s(pd)
	if pe < 0 {
		goto jj
	}
	dd = pe >> 5
jk:
	eV = dc - dd
	if 0 < eV {
		goto jl
	}
	pr = 0
	e0 = pr - C
	zl = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	pt = base.I32_extend16_s(ps)
	if pt < pr {
		goto jm
	}
	bX = pt >> 5
jn:
	if dc < bX {
		goto jo
	}
	hX = bX
jp:
	pu = 0
	if pu <= dc {
		goto jq
	}
	e1 = pu
jr:
	zm = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if ps&2 != 0 {
		goto js
	}
	bY = zm
jt:
	if 0 < e0 {
		goto ju
	}
	pB = 0
	if base.B2i32(e0 == pB)|base.B2i32(e1 <= pB) != 0 {
		b0 = e1
		goto D
	}
	hY = 0 - e0
	dh = hX
jv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = 1
	e3 = dh - pC
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(bY+e3<<(uint(pC)%32)))))
	if zp&64512 != 56320 {
		goto jw
	}
	if uint32(dh) < 2 {
		bZ = e3
		goto by
	}
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(bY+dh<<1-4))))
	if zq&64512 == 55296 {
		goto jx
	}
	pD = e3
jy:
	bZ = pD
by:
	if hY < 2 {
		b0 = bZ
		goto D
	}
	if 0 < bZ {
		hY = hY - 1
		dh = bZ
		goto jv
	}
	b0 = bZ
D:
	hZ = 0
	h0 = b0
bz:
	*(*int32)(unsafe.Add(a, uint32(aq)+132)) = h0
	e4 = hZ
bx:
	zr = *(*int32)(unsafe.Add(a, uint32(c)))
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+52))
	m.StepsLeft = b - 1
	m.T0[zs].(func(*base.Module, int32, int32, int32))(m, c, e4, d)
	a = m.M
	b = m.StepsLeft
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if 0 <= pE {
		goto jz
	}
jA:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	zu = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+8)))
	pF = 0
	zv = *(*int32)(unsafe.Add(a, uint32(b1)+132))
	zw = *(*int32)(unsafe.Add(a, uint32(b1)+136))
	m.StepsLeft = b - 1
	zx = Fn23054(m, b1+4, pF, zv, b1+68, pF, zw)
	a = m.M
	b = m.StepsLeft
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+132)) = 0
	if 31 < uint32(zu) {
		b3 = ap
		goto s
	}
	zz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(zz)+8)))
	if uint32(zA) < 32 {
		b3 = ap
		goto s
	}
	h1 = ap
	h2 = e
	h3 = -1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn24822(m, c, h2, h3, h1, 1, d)
	a = m.M
	b = m.StepsLeft
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+364))
	di = *(*int32)(unsafe.Add(a, uint32(T)+132))
	zC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(T)+8)))
	if e5 < 0 {
		goto jB
	}
	pG = e5 >> 5
jC:
	if pG <= di {
		goto jD
	}
	h4 = T + 4
	zD = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	h5 = int32(*(*int16)(unsafe.Add(a, uint32(h4)+4)))
	if h5 < 0 {
		goto jE
	}
	h6 = h5 >> 5
jF:
	if uint32(h6) <= uint32(di) {
		aX = 65535
		goto o
	}
	zE = *(*int32)(unsafe.Add(a, uint32(h4)+16))
	if h5&2 != 0 {
		goto jG
	}
	h7 = zE
jH:
	pH = h7 + di<<1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(pH))))
	if U&63488 != 55296 {
		aX = U
		goto o
	}
	if U&1024 == 0 {
		goto jI
	}
	if di <= 0 {
		aX = U
		goto o
	}
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(pH-2))))
	if pK&64512 != 55296 {
		aX = U
		goto o
	}
	aX = U + pK<<10 - 56613888
o:
	p = aX
jJ:
	if uint32(p) < 65536 {
		goto jK
	}
	pL = 2
jL:
	zF = *(*int32)(unsafe.Add(a, uint32(T)+132))
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = pL + zF
	zG = *(*int32)(unsafe.Add(a, uint32(c)))
	zH = *(*int32)(unsafe.Add(a, uint32(zG)+56))
	m.StepsLeft = b - 1
	pM = m.T0[zH].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	b = m.StepsLeft
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pM != 192 {
		h1 = pM
		h2 = pN
		h3 = p
		goto bA
	}
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(pO)))
	zJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uint32(p) <= 55295 {
		goto jM
	}
	if uint32(p) <= 65535 {
		goto jN
	}
	if 1114111 < uint32(p) {
		dj = 128
		goto S
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if zO <= p {
		goto jO
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(pQ+int32(uint32(p)>>10)&4194302)+uint32(_consts[152]))))
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(pQ+int32(uint32(p)>>4)&126+zQ<<1))))
	dj = p&31 + zR<<2
S:
	zS = *(*int32)(unsafe.Add(a, uint32(zJ+dj<<2)))
	h1 = zS
	h2 = pO
	h3 = p
	goto bA
ai:
	*(*int32)(unsafe.Add(a, uint32(ai)+132)) = hy
	aY = hx
	goto m
jP:
	xO = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+4)))
	op = base.I32_extend16_s(oo)
	if op < 0 {
		goto jQ
	}
	hr = op >> 5
jR:
	if c2 < hr {
		goto jS
	}
	hs = hr
jT:
	oq = 0
	if oq <= c2 {
		goto jU
	}
	ht = oq
jV:
	xP = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if oo&2 != 0 {
		goto jW
	}
	hu = xP
jX:
	if 0|base.B2i32(ht <= 0) != 0 {
		hw = ht
		goto bB
	}
	hv = 2
	c6 = hs
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = 1
	eG = c6 - or
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(hu+eG<<(uint(or)%32)))))
	if xQ&64512 != 56320 {
		goto jZ
	}
	if uint32(c6) < 2 {
		bL = eG
		goto bC
	}
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(hu+c6<<1-4))))
	if xR&64512 == 55296 {
		goto j0
	}
	os = eG
j1:
	bL = os
bC:
	if hv < 2 {
		hw = bL
		goto bB
	}
	if 0 < bL {
		hv = hv - 1
		c6 = bL
		goto jY
	}
	hw = bL
bB:
	hx = n8
	hy = hw
	goto ai
j2:
	xK = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+4)))
	ok = base.I32_extend16_s(oj)
	if ok < 0 {
		goto j3
	}
	hl = ok >> 5
j4:
	if c3 < hl {
		goto j5
	}
	hm = hl
j6:
	ol = 0
	if ol <= c3 {
		goto j7
	}
	hn = ol
j8:
	xL = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if oj&2 != 0 {
		goto j9
	}
	ho = xL
ka:
	if 0|base.B2i32(hn <= 0) != 0 {
		hq = hn
		goto bD
	}
	hp = 1
	c5 = hm
kb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	om = 1
	eF = c5 - om
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(ho+eF<<(uint(om)%32)))))
	if xM&64512 != 56320 {
		goto kc
	}
	if uint32(c5) < 2 {
		bK = eF
		goto bE
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(ho+c5<<1-4))))
	if xN&64512 == 55296 {
		goto kd
	}
	on = eF
ke:
	bK = on
bE:
	if hp < 2 {
		hq = bK
		goto bD
	}
	if 0 < bK {
		hp = hp - 1
		c5 = bK
		goto kb
	}
	hq = bK
bD:
	hx = 1
	hy = hq
	goto ai
iJ:
	he = ag + 4
	xG = *(*int32)(unsafe.Add(a, uint32(he)+8))
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(he)+4)))
	od = base.I32_extend16_s(oc)
	if od < 0 {
		goto kf
	}
	hf = od >> 5
kg:
	if cZ < hf {
		goto kh
	}
	hg = hf
ki:
	oe = 0
	if oe <= cZ {
		goto kj
	}
	hh = oe
kk:
	xH = *(*int32)(unsafe.Add(a, uint32(he)+16))
	if oc&2 != 0 {
		goto kl
	}
	hi = xH
km:
	if 0|base.B2i32(hh <= 0) != 0 {
		hk = hh
		goto bF
	}
	hj = 1
	c4 = hg
kn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = 1
	eE = c4 - of
	xI = int32(*(*uint16)(unsafe.Add(a, uint32(hi+eE<<(uint(of)%32)))))
	if xI&64512 != 56320 {
		goto ko
	}
	if uint32(c4) < 2 {
		bJ = eE
		goto bG
	}
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(hi+c4<<1-4))))
	if xJ&64512 == 55296 {
		goto kp
	}
	og = eE
kq:
	bJ = og
bG:
	if hj < 2 {
		hk = bJ
		goto bF
	}
	if 0 < bJ {
		hj = hj - 1
		c4 = bJ
		goto kn
	}
	hk = bJ
bF:
	oh = nT
	oi = hk
	goto iK
bt:
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if uint32(u) < uint32(xe) {
		goto bH
	}
	if uint32(u) <= 65535 {
		goto kr
	}
ks:
	if u&-1024 != 55296 {
		goto kt
	}
	hd = 1
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(v)+22)))
	if uint32(hd) < uint32(xo) {
		ah = hd
		goto T
	}
	bF = hd
ku:
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(v)+30)))
	if uint32(xp) <= uint32(bF) {
		c1 = 0
		goto E
	}
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(v)+26)))
	if uint32(xq) <= uint32(bF) {
		ah = bF
		goto T
	}
	nZ = bF & 6
	if 3 <= uint32(nZ) {
		goto kv
	}
	eD = int32(uint32(nZ) >> 1)
bI:
	if 255 < uint32(eD) {
		goto iR
	}
bH:
	n6 = 2
	ai = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if ai == 0 {
		aY = n6
		goto m
	}
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+8)))
	if uint32(n7) < 32 {
		aY = n6
		goto m
	}
	n8 = 0
	bI = ai + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)+132))
	xF = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	n9 = base.I32_extend16_s(n7)
	if n9 < n8 {
		goto kw
	}
	c3 = n9 >> 5
kx:
	oa = c2 - c3
	if oa <= 0 {
		goto jP
	}
	if oa == 1 {
		goto j2
	}
	ob = 2
	hx = ob
	hy = c2 - ob
	goto ai
br:
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if w6 == 0 {
		ag = P
		goto iG
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(c)))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+24))
	m.StepsLeft = b - 1
	cY = m.T0[w8].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+364))
	nP = 0
	if base.B2i32(ez == nP)|base.B2i32(cY < nP) != 0 {
		goto bJ
	}
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(ez)+8)))
	if uint32(xa) < 32 {
		goto bJ
	}
	xb = *(*int32)(unsafe.Add(a, uint32(ez)+132))
	*(*int32)(unsafe.Add(a, uint32(ez)+132)) = xb + 1
bJ:
	if cY < 0 {
		eA = cY
		goto bs
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if nQ <= 0 {
		eA = cY
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = nQ - 1
	u = cY
	goto bt
iw:
	nJ = w2
	goto ix
iy:
	ha = w3
	goto iz
iA:
	hb = P + 10
	goto iB
iC:
	nL = cX + 1
	if nL == ha {
		aR = Q
		goto n
	}
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(hb+nL<<1))))
	if nM&64512 != 56320 {
		aR = Q
		goto n
	}
	hc = Q<<10 + nM - 56613888
	goto iD
iE:
	nO = 1
	goto iF
iH:
	nV = xd
	goto iI
kr:
	xf = *(*int32)(unsafe.Add(a, uint32(v)+40))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(xf+int32(uint32(u)>>8)))))
	nY = 0
	if base.B2i32(nX == nY)|base.B2i32(int32(1)<<(uint(int32(uint32(u)>>5)&7)%32)&nX == nY) != 0 {
		goto bH
	}
	goto ks
E:
	eD = c1
	goto bI
T:
	n0 = 0
	xA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	if uint32(ah) <= uint32(xA) {
		c1 = n0
		goto E
	}
	xB = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	if ah == xB|1 {
		c1 = n0
		goto E
	}
	xC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+22)))
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+26)))
	if uint32(ah) < uint32(n1) {
		goto ky
	}
	n2 = xD + (ah - n1)
kz:
	n3 = xC + n2&65534
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(n3))))
	n5 = int32(uint32(n4) >> 8)
	if n4&128 == 0 {
		c1 = n5
		goto E
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(n3-1))))
	c1 = xE<<8 | n5
	goto E
kt:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+32))
	xg = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if uint32(u) <= 65535 {
		goto kA
	}
	if uint32(u) <= 1114111 {
		goto kB
	}
	xm = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eB = xm - 1
aj:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(xg+eB<<1))))
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+22)))
	if uint32(c0) < uint32(xn) {
		ah = c0
		goto T
	}
	if uint32(c0) < 64512 {
		bF = c0
		goto ku
	}
	eD = int32(uint32(c0)>>1) & 255 * 257
	goto bI
kA:
	xh = *(*int32)(unsafe.Add(a, uint32(bE)))
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(xh+int32(uint32(u)>>5)&134217726))))
	eB = xi + u&63
	goto aj
kB:
	xj = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if !(xj <= u) {
		m.StepsLeft = b - 1
		xl = Fn22737(m, bE, u)
		a = m.M
		b = m.StepsLeft
		eB = xl
		goto aj
	}
	xk = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eB = xk - 2
	goto aj
kv:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+32))
	xr = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(v)+24)))
	bH = u + int32(uint32(bF)>>3) - xs
	if uint32(bH) <= 65535 {
		goto kC
	}
	if uint32(bH) <= 1114111 {
		goto kD
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	eC = xy - 1
ak:
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(xr+eC<<1))))
	ah = xz
	goto T
kC:
	xt = *(*int32)(unsafe.Add(a, uint32(bG)))
	xu = int32(*(*uint16)(unsafe.Add(a, uint32(xt+int32(uint32(bH)>>5)&134217726))))
	eC = xu + bH&63
	goto ak
kD:
	xv = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if !(xv <= bH) {
		m.StepsLeft = b - 1
		xx = Fn22737(m, bG, bH)
		a = m.M
		b = m.StepsLeft
		eC = xx
		goto ak
	}
	xw = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	eC = xw - 2
	goto ak
ky:
	n2 = ah
	goto kz
kw:
	c3 = xF
	goto kx
kf:
	hf = xG
	goto kg
kh:
	hg = cZ
	goto ki
kj:
	hh = hg
	goto kk
kl:
	hi = ag + 10
	goto km
ko:
	bJ = eE
	goto bG
kp:
	og = c4 - 2
	goto kq
j3:
	hl = xK
	goto j4
j5:
	hm = c3
	goto j6
j7:
	hn = hm
	goto j8
j9:
	ho = ai + 10
	goto ka
kc:
	bK = eF
	goto bE
kd:
	on = c5 - 2
	goto ke
jQ:
	hr = xO
	goto jR
jS:
	hs = c2
	goto jT
jU:
	ht = hs
	goto jV
jW:
	hu = ai + 10
	goto jX
jZ:
	bL = eG
	goto bC
j0:
	os = c6 - 2
	goto j1
iS:
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+8)))
	if uint32(xS) <= 31 {
		ow = aj
		goto iT
	}
	ot = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ot == 0 {
		aS = aj
		goto ag
	}
	xT = *(*int32)(unsafe.Add(a, uint32(aj)+140))
	if ot != xT {
		aS = aj
		goto ag
	}
	As = *(*int64)(unsafe.Add(a, uint32(aj)+144))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = As
	aS = aj
	goto ag
iU:
	xV = *(*int32)(unsafe.Add(a, uint32(c)))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+52))
	m.StepsLeft = b - 1
	m.T0[xW].(func(*base.Module, int32, int32, int32))(m, c, cS+1, d)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	xY = *(*int32)(unsafe.Add(a, uint32(c)))
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+24))
	m.StepsLeft = b - 1
	bM = m.T0[xZ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	if bM <= 65535 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hC = eJ + 2
	oy = int32(uint32(bM)>>10) + 55232
	al = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	if uint32(al) < 48 {
		goto kF
	}
	if uint32(al) < 64 {
		goto kG
	}
	if base.I32_extend16_s(al) < 0 {
		goto U
	}
	hD = al & 63
	if uint32(al) < 16448 {
		eK = hC
		goto bK
	}
	if 32704 <= uint32(al) {
		goto kH
	}
	eK = eJ + 4
bK:
	if 47 < uint32(hD) {
		hE = hD
		hF = eK
		goto bL
	}
	oz = hD
	oA = eK
kI:
	m.StepsLeft = b - 1
	x3 = Fn22464(m, g, oA, oz, oy&65535)
	a = m.M
	b = m.StepsLeft
	oD = x3
kJ:
	if oD&1 == 0 {
		goto f
	}
bM:
	m.StepsLeft = b - 1
	x5 = Fn22465(m, g, bM&1023|56320)
	a = m.M
	b = m.StepsLeft
f:
	if cS != 2 {
		goto kK
	}
kL:
	yd = *(*int32)(unsafe.Add(a, uint32(c)))
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+48))
	m.StepsLeft = b - 1
	m.T0[ye].(func(*base.Module, int32, int32, int32))(m, c, 2, d)
	a = m.M
	b = m.StepsLeft
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	yg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	yh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	yi = *(*int32)(unsafe.Add(a, uint32(c)+364))
	yj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	oI = yj
	c7 = yi
	oJ = yh
	oK = yg
	goto iV
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto f
bN:
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	if bM != x6 {
		goto U
	}
	oE = hH + 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hG - 49
	if hG != 48 {
		goto f
	}
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(oE))))
	if uint32(x7) < 64 {
		goto f
	}
	goto f
kE:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hA = eH + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	if uint32(ak) < 48 {
		goto kM
	}
	if uint32(ak) < 64 {
		goto kN
	}
	if base.I32_extend16_s(ak) < 0 {
		goto U
	}
	hB = ak & 63
	if uint32(ak) < 16448 {
		eI = hA
		goto bO
	}
	if 32704 <= uint32(ak) {
		goto kO
	}
	eI = eH + 4
bO:
	if 47 < uint32(hB) {
		hG = hB
		hH = eI
		goto bN
	}
	m.StepsLeft = b - 1
	x2 = Fn22464(m, g, eI, hB, bM)
	a = m.M
	b = m.StepsLeft
	goto f
kM:
	m.StepsLeft = b - 1
	x1 = Fn22464(m, g, hA, ak, bM)
	a = m.M
	b = m.StepsLeft
	goto f
kN:
	hG = ak
	hH = hA
	goto bN
kO:
	eI = eH + 6
	goto bO
bL:
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(hF))))
	if x4 != oy&65535 {
		goto U
	}
	oB = hF + 2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = hE - 49
	if hE != 48 {
		goto bM
	}
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(oB))))
	if uint32(oC) < 64 {
		goto bM
	}
	oD = int32(uint32(oC)>>15) ^ 3
	goto kJ
kF:
	oz = al
	oA = hC
	goto kI
kG:
	hE = al
	hF = hC
	goto bL
kH:
	eK = eJ + 6
	goto bK
kK:
	oF = cS - 2
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(c)))
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+24))
	m.StepsLeft = b - 1
	eL = m.T0[x9].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	if 65536 <= eL {
		goto kQ
	}
	oG = eL
kR:
	m.StepsLeft = b - 1
	yc = Fn22465(m, g, oG)
	a = m.M
	b = m.StepsLeft
kS:
	oH = oF - 1
	if oH != 0 {
		oF = oH
		goto kP
	}
	goto kL
kQ:
	m.StepsLeft = b - 1
	yb = Fn22465(m, g, (int32(uint32(eL)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if yb&1 == 0 {
		goto kS
	}
	oG = eL&1023 | 56320
	goto kR
iW:
	yl = 2
	*(*uint16)(unsafe.Add(a, uint32(hI)+4)) = uint16(yl)
	goto iX
iY:
	oN = ym
	goto iZ
bu:
	yz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	m.StepsLeft = b - 1
	yA = Fn23029(m, yz+68, bN)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+364))
	oT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if oT == 0 {
		goto bP
	}
	yC = *(*int32)(unsafe.Add(a, uint32(hO)+140))
	if oT != yC {
		goto bP
	}
	At = *(*int64)(unsafe.Add(a, uint32(hO)+144))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = At
bP:
	eO = oO
	oU = hK
	aV = oP
	an = hO
	goto i9
i1:
	m.StepsLeft = b - 1
	yo = Fn22465(m, g, (int32(uint32(bN)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if yo&1 == 0 {
		hL = 0
		goto i3
	}
	oQ = bN&1023 | 56320
	goto i2
i4:
	eN = hM & 32767
	if uint32(eN) < 16384 {
		aT = eN
		goto A
	}
	if eN == 32767 {
		yr = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
		ys = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
		aT = yr | ys<<16
		goto A
	}
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	aT = yq | eN<<16 - 1073741824
	goto A
i5:
	aT = int32(uint32(hM)>>6) - 1
	goto A
i6:
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(am)+2)))
	aT = yt | hM<<10&33488896 - 16842752
	goto A
i7:
	oS = yw
	goto i8
ah:
	if eQ < 0 {
		C = eO
		ap = aV
		goto B
	}
	w = eQ
	goto jd
ja:
	oW = yD
	goto jb
jc:
	hP = an + 4
	yE = *(*int32)(unsafe.Add(a, uint32(hP)+8))
	hQ = int32(*(*int16)(unsafe.Add(a, uint32(hP)+4)))
	if hQ < 0 {
		goto kT
	}
	hR = hQ >> 5
kU:
	if uint32(hR) <= uint32(c8) {
		aW = 65535
		goto p
	}
	yF = *(*int32)(unsafe.Add(a, uint32(hP)+16))
	if hQ&2 != 0 {
		goto kV
	}
	hS = yF
kW:
	oX = hS + c8<<1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(oX))))
	if S&63488 != 55296 {
		aW = S
		goto p
	}
	if S&1024 == 0 {
		goto kX
	}
	if c8 <= 0 {
		aW = S
		goto p
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(oX-2))))
	if o0&64512 != 55296 {
		aW = S
		goto p
	}
	aW = S + o0<<10 - 56613888
p:
	hT = aW
kY:
	if uint32(hT) < 65536 {
		goto kZ
	}
	o1 = 2
k0:
	yG = *(*int32)(unsafe.Add(a, uint32(an)+132))
	*(*int32)(unsafe.Add(a, uint32(an)+132)) = o1 + yG
	eQ = hT
	goto ah
kT:
	hR = yE
	goto kU
kV:
	hS = an + 10
	goto kW
kX:
	oY = c8 + 1
	if oY == hR {
		aW = S
		goto p
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(hS+oY<<1))))
	if oZ&64512 != 56320 {
		aW = S
		goto p
	}
	hT = S<<10 + oZ - 56613888
	goto kY
kZ:
	o1 = 1
	goto k0
je:
	yO = *(*int32)(unsafe.Add(a, uint32(x)+40))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(yO+int32(uint32(w)>>8)))))
	o5 = 0
	if base.B2i32(o4 == o5)|base.B2i32(int32(1)<<(uint(int32(uint32(w)>>5)&7)%32)&o4 == o5) != 0 {
		C = eR
		ap = aV
		goto B
	}
	goto jf
C:
	eU = db
	goto bw
R:
	o7 = 0
	y9 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	if uint32(ao) <= uint32(y9) {
		db = o7
		goto C
	}
	za = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	if ao == za|1 {
		db = o7
		goto C
	}
	zb = *(*int32)(unsafe.Add(a, uint32(x)+36))
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(x)+22)))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+26)))
	if uint32(ao) < uint32(o8) {
		goto k1
	}
	o9 = zc + (ao - o8)
k2:
	pa = zb + o9&65534
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(pa))))
	pc = int32(uint32(pb) >> 8)
	if pb&128 == 0 {
		db = pc
		goto C
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(pa-1))))
	db = zd<<8 | pc
	goto C
jg:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+32))
	yP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if uint32(w) <= 65535 {
		goto k3
	}
	if uint32(w) <= 1114111 {
		goto k4
	}
	yV = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	eS = yV - 1
al:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(yP+eS<<1))))
	yW = int32(*(*uint16)(unsafe.Add(a, uint32(x)+22)))
	if uint32(da) < uint32(yW) {
		ao = da
		goto R
	}
	if uint32(da) < 64512 {
		bP = da
		goto jh
	}
	eU = int32(uint32(da)>>1) & 255 * 257
	goto bw
k3:
	yQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(yQ+int32(uint32(w)>>5)&134217726))))
	eS = yR + w&63
	goto al
k4:
	yS = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if !(yS <= w) {
		m.StepsLeft = b - 1
		yU = Fn22737(m, bO, w)
		a = m.M
		b = m.StepsLeft
		eS = yU
		goto al
	}
	yT = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	eS = yT - 2
	goto al
ji:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	y0 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	bR = w + int32(uint32(bP)>>3) - y1
	if uint32(bR) <= 65535 {
		goto k5
	}
	if uint32(bR) <= 1114111 {
		goto k6
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	eT = y7 - 1
am:
	y8 = int32(*(*uint16)(unsafe.Add(a, uint32(y0+eT<<1))))
	ao = y8
	goto R
k5:
	y2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(y2+int32(uint32(bR)>>5)&134217726))))
	eT = y3 + bR&63
	goto am
k6:
	y4 = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if !(y4 <= bR) {
		m.StepsLeft = b - 1
		y6 = Fn22737(m, bQ, bR)
		a = m.M
		b = m.StepsLeft
		eT = y6
		goto am
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	eT = y5 - 2
	goto am
k1:
	o9 = ao
	goto k2
jj:
	dd = ze
	goto jk
jl:
	if C <= eV {
		goto k7
	}
	eW = eV - C
	zf = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	pg = base.I32_extend16_s(pf)
	if pg < 0 {
		goto k8
	}
	bT = pg >> 5
k9:
	if dd < bT {
		goto la
	}
	hV = bT
lb:
	ph = 0
	if ph <= dd {
		goto lc
	}
	eX = ph
ld:
	zg = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if pf&2 != 0 {
		goto le
	}
	bU = zg
lf:
	if 0 < eW {
		goto lg
	}
	po = 0
	if base.B2i32(eW == po)|base.B2i32(eX <= po) != 0 {
		bW = eX
		goto F
	}
	hW = 0 - eW
	df = hV
lh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = 1
	eZ = df - pp
	zj = int32(*(*uint16)(unsafe.Add(a, uint32(bU+eZ<<(uint(pp)%32)))))
	if zj&64512 != 56320 {
		goto li
	}
	if uint32(df) < 2 {
		bV = eZ
		goto bQ
	}
	zk = int32(*(*uint16)(unsafe.Add(a, uint32(bU+df<<1-4))))
	if zk&64512 == 55296 {
		goto lj
	}
	pq = eZ
lk:
	bV = pq
bQ:
	if hW < 2 {
		bW = bV
		goto F
	}
	if 0 < bV {
		hW = hW - 1
		df = bV
		goto lh
	}
	bW = bV
F:
	hZ = eV
	h0 = bW
	goto bz
k7:
	hZ = C
	h0 = dc - C
	goto bz
k8:
	bT = zf
	goto k9
la:
	hV = dd
	goto lb
lc:
	eX = hV
	goto ld
le:
	bU = aq + 10
	goto lf
lg:
	ar = eX
	pi = eW + 1
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar < bT {
		goto lm
	}
	if 0 <= bT {
		bW = ar
		goto F
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(bU+ar<<1))))
	if pj == 0 {
		bW = ar
		goto F
	}
	pk = pj
ln:
	de = ar + 1
	if pk&64512 != 55296 {
		eY = de
		goto bR
	}
	if de == bT {
		eY = de
		goto bR
	}
	zi = int32(*(*uint16)(unsafe.Add(a, uint32(bU+de<<1))))
	if zi&64512 == 56320 {
		goto lo
	}
	pl = de
lp:
	eY = pl
bR:
	pm = 1
	pn = pi - pm
	if pm < pn {
		ar = eY
		pi = pn
		goto ll
	}
	bW = eY
	goto F
lm:
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(bU+ar<<1))))
	pk = zh
	goto ln
lo:
	pl = ar + 2
	goto lp
li:
	bV = eZ
	goto bQ
lj:
	pq = df - 2
	goto lk
jm:
	bX = zl
	goto jn
jo:
	hX = dc
	goto jp
jq:
	e1 = hX
	goto jr
js:
	bY = aq + 10
	goto jt
ju:
	as = e1
	pv = e0 + 1
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as < bX {
		goto lr
	}
	if 0 <= bX {
		b0 = as
		goto D
	}
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(bY+as<<1))))
	if pw == 0 {
		b0 = as
		goto D
	}
	px = pw
ls:
	dg = as + 1
	if px&64512 != 55296 {
		e2 = dg
		goto bS
	}
	if dg == bX {
		e2 = dg
		goto bS
	}
	zo = int32(*(*uint16)(unsafe.Add(a, uint32(bY+dg<<1))))
	if zo&64512 == 56320 {
		goto lt
	}
	py = dg
lu:
	e2 = py
bS:
	pz = 1
	pA = pv - pz
	if pz < pA {
		as = e2
		pv = pA
		goto lq
	}
	b0 = e2
	goto D
lr:
	zn = int32(*(*uint16)(unsafe.Add(a, uint32(bY+as<<1))))
	px = zn
	goto ls
lt:
	py = as + 2
	goto lu
jw:
	bZ = e3
	goto by
jx:
	pD = dh - 2
	goto jy
jz:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e4 + pE
	goto jA
jD:
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = 0
	if e5&1 != 0 {
		goto lv
	}
	pR = e5 & 30
lw:
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(pR)
	pS = 1
	goto c3
jB:
	pG = zC
	goto jC
jE:
	h6 = zD
	goto jF
jG:
	h7 = T + 10
	goto jH
jI:
	pI = di + 1
	if pI == h6 {
		aX = U
		goto o
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(h7+pI<<1))))
	if pJ&64512 != 56320 {
		aX = U
		goto o
	}
	p = U<<10 + pJ - 56613888
	goto jJ
jK:
	pL = 1
	goto jL
jM:
	zK = *(*int32)(unsafe.Add(a, uint32(b2)))
	zL = int32(*(*uint16)(unsafe.Add(a, uint32(zK+int32(uint32(p)>>4)&268435454))))
	dj = p&31 + zL<<2
	goto S
jN:
	zM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(p) < 56320 {
		goto lx
	}
	pP = 0
ly:
	zN = int32(*(*uint16)(unsafe.Add(a, uint32(zM+pP+int32(uint32(p)>>4)&268435454))))
	dj = p&31 + zN<<2
	goto S
lx:
	pP = 640
	goto ly
jO:
	zP = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	dj = zP
	goto S
lv:
	pR = 2
	goto lw
ht:
	dl = zW
	goto hu
hv:
	if F <= e6 {
		goto lz
	}
	e7 = e6 - F
	zX = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+4)))
	pY = base.I32_extend16_s(pX)
	if pY < 0 {
		goto lA
	}
	b5 = pY >> 5
lB:
	if dl < b5 {
		goto lC
	}
	h8 = b5
lD:
	pZ = 0
	if pZ <= dl {
		goto lE
	}
	e8 = pZ
lF:
	zY = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if pX&2 != 0 {
		goto lG
	}
	b6 = zY
lH:
	if 0 < e7 {
		goto lI
	}
	p6 = 0
	if base.B2i32(e7 == p6)|base.B2i32(e8 <= p6) != 0 {
		b8 = e8
		goto G
	}
	h9 = 0 - e7
	dn = h8
lJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = 1
	fa = dn - p7
	z1 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+fa<<(uint(p7)%32)))))
	if z1&64512 != 56320 {
		goto lK
	}
	if uint32(dn) < 2 {
		b7 = fa
		goto bT
	}
	z2 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+dn<<1-4))))
	if z2&64512 == 55296 {
		goto lL
	}
	p8 = fa
lM:
	b7 = p8
bT:
	if h9 < 2 {
		b8 = b7
		goto G
	}
	if 0 < b7 {
		h9 = h9 - 1
		dn = b7
		goto lJ
	}
	b8 = b7
G:
	ic = e6
	id = b8
	goto bi
lz:
	ic = F
	id = dk - F
	goto bi
lA:
	b5 = zX
	goto lB
lC:
	h8 = dl
	goto lD
lE:
	e8 = h8
	goto lF
lG:
	b6 = at + 10
	goto lH
lI:
	au = e8
	p0 = e7 + 1
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au < b5 {
		goto lO
	}
	if 0 <= b5 {
		b8 = au
		goto G
	}
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+au<<1))))
	if p1 == 0 {
		b8 = au
		goto G
	}
	p2 = p1
lP:
	dm = au + 1
	if p2&64512 != 55296 {
		e9 = dm
		goto bU
	}
	if dm == b5 {
		e9 = dm
		goto bU
	}
	z0 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+dm<<1))))
	if z0&64512 == 56320 {
		goto lQ
	}
	p3 = dm
lR:
	e9 = p3
bU:
	p4 = 1
	p5 = p0 - p4
	if p4 < p5 {
		au = e9
		p0 = p5
		goto lN
	}
	b8 = e9
	goto G
lO:
	zZ = int32(*(*uint16)(unsafe.Add(a, uint32(b6+au<<1))))
	p2 = zZ
	goto lP
lQ:
	p3 = au + 2
	goto lR
lK:
	b7 = fa
	goto bT
lL:
	p8 = dn - 2
	goto lM
hw:
	b9 = z3
	goto hx
hy:
	ia = dk
	goto hz
hA:
	fc = ia
	goto hB
hC:
	ca = at + 10
	goto hD
hE:
	av = fc
	qd = fb + 1
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av < b9 {
		goto lT
	}
	if 0 <= b9 {
		cc = av
		goto w
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(ca+av<<1))))
	if qe == 0 {
		cc = av
		goto w
	}
	qf = qe
lU:
	do = av + 1
	if qf&64512 != 55296 {
		fd = do
		goto bV
	}
	if do == b9 {
		fd = do
		goto bV
	}
	z6 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+do<<1))))
	if z6&64512 == 56320 {
		goto lV
	}
	qg = do
lW:
	fd = qg
bV:
	qh = 1
	qi = qd - qh
	if qh < qi {
		av = fd
		qd = qi
		goto lS
	}
	cc = fd
	goto w
lT:
	z5 = int32(*(*uint16)(unsafe.Add(a, uint32(ca+av<<1))))
	qf = z5
	goto lU
lV:
	qg = av + 2
	goto lW
hG:
	cb = fe
	goto bh
hH:
	ql = dp - 2
	goto hI
hd:
	m.StepsLeft = b - 1
	Af = Fn22465(m, qn, (int32(uint32(aw)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if Af&1 == 0 {
		qp = 0
		goto hf
	}
	qo = aw&1023 | 56320
	goto he
cc:
	qs = 2
	goto cd
ce:
	ih = a0
	goto cf
cg:
	qv = ih
	goto ch
ci:
	base.MemoryCopy(m, ig, qt, qw)
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn21881(m, qt)
	a = m.M
	b = m.StepsLeft
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn26064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, nG, c, fX, fY, fZ, B, O, du, nH, nI, nJ, nK, aO, dv, dw int32
	var nL, nM, nN, nO, ax, e, f0, dx, nP, nQ, nR, nS, f1, dy, nT, nU int32
	var nV, nW, f2, dz, nX, nY, nZ, n0, f3, f4, dA, n1, n2, n3, n4, f5 int32
	var dB, n5, n6, n7, n8, f6, dC, n9, oa, ob, oc, f7, dD, od, oe, of int32
	var og, f8, cb, cc, oh, oi, oj, ok, ol, om, ay, dE, aP, f9, ga, gb int32
	var dF, cd, ce, dG, on, oo, op, oq, gc, dH, or, os, ot, ou, gd, dI int32
	var ov, ow, ox, oy, ge, gf, oz, dJ, ab, dK, oA, oB, oC, oD, az, gg int32
	var gh, gi, oE, gj, oF, dL, gk, gl, gm, oG, oH, gn, oI, dM, oJ, oK int32
	var oL, oM, gp, gq, gr, oN, d, dN, oO, oP, oQ, oR, dO, dP, oS, oT int32
	var oU, oV, gs, aQ, dQ, oW, oX, oY, oZ, gt, dR, o0, o1, o2, o3, dS int32
	var dT, o4, o5, o6, o7, dU, gu, cf, cg, ch, F, ci, C, aA, ac, gv int32
	var o8, gw, gx, ad, gy, o9, aR, gz, gA, gB, cj, ck, dV, dW, dX, dY int32
	var dZ, pa, pb, pc, pd, d0, pe, d1, gC, gD, gE, pf, aS, gF, gG, gH int32
	var gI, aB, pg, ph, d2, gJ, gK, pi, gL, pj, aT, gM, gN, pk, aU, gO int32
	var gP, gQ, gR, d3, gS, gT, cl, aV, pl, gU, gV, d4, gW, gX, gY, cm int32
	var gZ, pm, aW, g0, g1, g2, g3, w, g4, g5, g6, g7, aX, pn, aY, g8 int32
	var g9, po, aZ, ha, hb, hc, hd, he, hf, hg, hh, hi, a0, d5, d6, pp int32
	var a1, hj, hk, pq, hl, a2, hm, hn, ho, hp, a3, hq, x, pr, j, hr int32
	var hs, ht, hu, a4, hv, ps, a5, hw, hx, hy, hz, hA, cn, d7, pt, pu int32
	var d8, hB, pv, pw, hC, hD, a6, d9, px, py, pz, pA, hE, ea, eb, ec int32
	var pB, pC, pD, pE, ed, ee, pF, pG, pH, pI, ef, hF, ae, a7, a8, co int32
	var a9, hG, hH, cp, af, hI, hJ, ba, P, bb, bc, hK, hL, pJ, hM, hN int32
	var eg, pK, hO, pL, bd, be, bf, bg, bh, eh, pM, pN, pO, pP, bi, hP int32
	var hQ, ei, cq, cr, cs, hR, ej, hS, pQ, pR, hT, hU, ek, el, em, en int32
	var pS, eo, ep, eq, er, ag, es, ct, bj, hV, pT, bk, hW, hX, hY, pU int32
	var bl, hZ, h0, h1, h2, pV, bm, h3, h4, pW, bn, h5, h6, h7, h8, pX int32
	var bo, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, et, in int32
	var io, ip, iq, ir, is, eu, Q, it, pY, bp, iu, iv, iw, ix, ev, pZ int32
	var bq, iy, iz, p0, br, iA, iB, iC, iD, ew, p1, bs, iE, iF, cu, p2 int32
	var bt, iG, iH, iI, iJ, cv, iK, iL, p3, bu, iM, iN, iO, iP, p4, bv int32
	var iQ, iR, cw, p5, bw, iS, iT, iU, ex, iV, aC, iW, p6, iX, ey, ez int32
	var iY, cx, eA, p7, cy, eB, cz, eC, iZ, i0, i1, i2, i3, cA, cB, eD int32
	var i4, eE, eF, eG, i5, i6, i7, i8, aD, bx, i9, cC, eH, p8, G, ja int32
	var jb, aE, jc, cD, jd, je, eI, jf, jg, eJ, jh, ji, jj, p9, qa, jk int32
	var g, jl, jm, jn, by, bz, aF, jo, jp, eK, t, H, ah, jq, cE, eL int32
	var jr, js, jt, ju, jv, qb, ai, eM, jw, cF, jx, cG, eN, jy, jz, jA int32
	var jB, aG, bA, eO, jC, jD, qc, cH, eP, jE, jF, qd, jG, jH, jI, jJ int32
	var jK, qe, aH, bB, u, aI, jL, qf, bC, jM, jN, jO, jP, eQ, jQ, eR int32
	var qg, bD, jR, jS, jT, eS, jU, eT, qh, bE, jV, jW, jX, cI, jY, eU int32
	var qi, bF, jZ, j0, qj, bG, j1, j2, j3, j4, bH, j5, j6, qk, R, j7 int32
	var y, j8, j9, ka, kb, bI, ql, bJ, kc, kd, z, ke, kf, kg, kh, bK int32
	var qm, bL, ki, kj, qn, kk, bM, kl, eV, km, qo, bN, kn, ko, qp, bO int32
	var kp, kq, qq, bP, kr, ks, qr, bQ, kt, ku, kv, kw, kx, aJ, qs, ky int32
	var qt, kz, bR, kA, kB, kC, kD, bS, eW, kE, kF, cJ, aK, qu, eX, eY int32
	var p, kG, qv, k, kH, kI, kJ, kK, bT, qw, eZ, kL, kM int32
	var f, bU, cK, kN, kO, e0, e1, qx, qy, cL, bV, kP, kQ, qz, cM, e2 int64
	var qA, kR, kS, cN, q, S, cO, I, J, T, kT, qB, kU, qC, kV, kW int64
	var qD, qE, kX, kY, qF, qG, qH, qI, qJ, qK, qL, qM, cP, cQ, cR, cS int64
	var e3, e4, e5, e6, e7, e8, qN, e9, kZ, fa, aj, fb, k0, qO, qP, cT int64
	var cU, cV, qQ, qR, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, qS int64
	var cW, lc, qT, fc, ld, fd, ak, fe, le, qU, qV, cX, cY, cZ, qW, qX int64
	var lf, c0, lg, qY, lh, qZ, li, lj, q0, q1, lk, ll, q2, q3, q4, q5 int64
	var lm, K, v, ln, al, ff, lo, q6, lp, q7, lq, lr, ls, lt, fg, U int64
	var D, lu, lv, q8, lw, q9, lx, ly, ra, rb, lz, fh, am, fi, lA, rc int64
	var rd, c1, c2, c3, lB, re, lC, rf, lD, lE, rg, lF, rh, ri, fj, fk int64
	var fl, fm, r, fn, lG, rj, rk, lH, lI, rl, rm, rn, ro, lJ, lK, rp int64
	var rq, rr, rs, rt, ru, rv, rw, L, A, s, fo, lL, lM, lN, rx, ry int64
	var lO, lP, rz, rA, bW, bX, rB, rC, rD, rE, lQ, rF, lR, rG, lS, lT int64
	var rH, rI, lU, lV, rJ, rK, rL, rM, aL, aM, rN, rO, rP, lW, lX, bY int64
	var bZ, b0, c4, b1, b2, lY, b3, c5, lZ, fp, rQ, fq, fr, fs, rR, ft int64
	var fu, N, fv, l4, fw, an, fx, l5, rS, rT, c6, c7, c8, rU, rV, l6 int64
	var rW, l7, rX, l8, l9, rY, rZ, ma, mb, r0, r1, r2, r3, r4, r5, mc int64
	var r6, md, r7, me, mf, r8, r9, mg, mh, sa, sb, sc, sd, mi, se, mj int64
	var sf, mk, ml, sg, sh, mm, mn, si, sj, sk, sl, mo, sm, mp, sn, mq int64
	var mr, so, sp, ms, mt, sq, sr, ss, st, su, sv, mu, sw, mv, sx, mw int64
	var mx, sy, sz, my, mz, sA, sB, sC, sD, mA, sE, mB, sF, mC, mD, sG int64
	var sH, sI, sJ, sK, sL, mE, sM, mF, sN, mG, mH, sO, sP, mI, mJ, sQ int64
	var sR, sS, sT, mK, sU, mL, sV, mM, mN, sW, sX, sY, sZ, s0, s1, s2 int64
	var c9, mO, mP, fy, s3, s4, mQ, mR, s5, s6, s7, s8, mS, mT, s9, ta int64
	var tb, tc, td, te, tf, tg, mU, mV, th, ti, tj, tk, tl, tm, tn, to int64
	var mW, mX, fz, tp, tq, tr, ts, mY, tt, mZ, tu, m0, m1, tv, tw, tx int64
	var ty, da, fA, m2, fB, ao, fC, m3, tz, tA, db, dc, dd, m4, fD, ap int64
	var fE, m5, tB, tC, de, df, dg, tD, tE, m6, m7, tF, tG, m8, tH, m9 int64
	var tI, tJ, tK, tL, aq, ar, na, nb, nc, nd, ne, fF, as, fG, nf, tM int64
	var tN, dh, di, dj, tO, tP, tQ, tR, ng, fH, at, fI, nh, tS, tT, dk int64
	var dl, dm, tU, tV, tW, tX, ni, fJ, au, fK, nj, tY, tZ, dn, do, dp int64
	var t0, t1, t2, t3, nk, fL, av, fM, nl, t4, t5, dq, dr, ds, t6, t7 int64
	var t8, t9, V, W, l, nm, ua, aN, X, fN, nn, no, np, ub, nq, nr int64
	var Y, E, uc, ud, ue, uf, dt, Z, o, fO, ns, nt, aa, aw, fP, nu int64
	var ug, fQ, uh, fR, b4, b5, nv, nw, ui, uj, nx, ny, uk, ul, b6, b7 int64
	var um, un, uo, up, fS, fT, h, i int64
	var fU, nz, nA, b8, fV, nB, nC, b9, fW, nD, nE, ca, nF float64
	_ = qs
	n = 0
	f = 0
	nG = m.G0
	c = nG - 9088
	m.G0 = c
	switch l2 {
	case 0:
		fZ = n
		B = 24
		O = -149
		goto i
	case 1:
		goto an
	case 2:
		goto ao
	default:
		h = f
		i = f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	m.G0 = c + 9088
	m.StepsLeft = b
	return
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if du != nH {
		goto ap
	}
	m.StepsLeft = b - 1
	nJ = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aO = nJ
aq:
	if uint32(aO-9) < 5 {
		goto i
	}
	switch aO - 32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto ar
	}
	ax = aO
	e = 1
P:
	f0 = ax & -33
	if f0 == 73 {
		goto as
	}
	if f0 != 78 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	on = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dG != on {
		goto au
	}
	m.StepsLeft = b - 1
	op = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	gc = op
av:
	if gc&-33 != 65 {
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dH != or {
		goto aw
	}
	m.StepsLeft = b - 1
	ot = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	gd = ot
ax:
	if gd&-33 != 78 {
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI != ov {
		goto ay
	}
	m.StepsLeft = b - 1
	ox = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ge = ox
az:
	if ge == 40 {
		goto aA
	}
	kQ = 9223231299366420480
	qz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qz < 0 {
		h = f
		i = kQ
		goto b
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oz - 1
	h = f
	i = kQ
	goto b
Q:
	fZ = 1
	B = fX
	O = fY
	goto i
ao:
	fX = 113
	fY = -16494
	goto Q
an:
	fX = 53
	fY = -1074
	goto Q
ar:
	if aO == 45 {
		goto aB
	}
	dv = 1
aC:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dw != nL {
		goto aD
	}
	m.StepsLeft = b - 1
	nN = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	ax = nN
	e = dv
	goto P
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = du + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	aO = nI
	goto aq
a:
	m.StepsLeft = b
	return
aB:
	dv = -1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dw + 1
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ax = nM
	e = dv
	goto P
v:
	fT = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = fT
	qw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(qw - eZ)
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(kL-eZ) <= fT) != 0 {
		goto aE
	}
	kM = eZ + base.I32_wrap_i64(fT)
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = kM
	h = fS
	i = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 0
	hG = base.B2i32(ae == 46)
	hH = ae - 48
	if hG|base.B2i32(uint32(hH) <= 9) != 0 {
		goto aG
	}
	ei = ae
	cq = n
	cr = n
	cs = n
	hR = a7
	ej = a8
	lY = bY
	b3 = f
aH:
	if hR != 0 {
		goto aI
	}
	c5 = b3
aJ:
	hS = 0
	if base.B2i32(ej == hS)|base.B2i32(ei&-33 != 69) == hS {
		goto aK
	}
	hT = 0
	hU = base.B2i32(ej == hT)
	if ei < hT {
		eo = cq
		ep = hU
		eq = cr
		er = cs
		ft = c5
		fu = b3
		goto R
	}
	ek = cq
	el = hU
	em = cr
	en = cs
	fr = c5
	fs = b3
aL:
	rR = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rR < 0 {
		eo = ek
		ep = el
		eq = em
		er = en
		ft = fr
		fu = fs
		goto R
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pS - 1
	eo = ek
	ep = el
	eq = em
	er = en
	ft = fr
	fu = fs
R:
	if ep == 0 {
		ag = eo
		es = eq
		ct = er
		N = ft
		fv = fu
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
aM:
	fS = 0
	goto v
T:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec != pB {
		goto aN
	}
	m.StepsLeft = b - 1
	pD = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	ed = pD
aO:
	if ed != 48 {
		goto aP
	}
	lW = f
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ee != pF {
		goto aR
	}
	m.StepsLeft = b - 1
	pH = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	ef = pH
aS:
	lX = lW - 1
	if ef == 48 {
		lW = lX
		goto aQ
	}
	hF = 1
	ae = ef
	a7 = hF
	a8 = hF
	co = ea
	a9 = eb
	bY = lX
	goto j
aT:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	fS = f
	goto v
at:
	if ax == 48 {
		goto aU
	}
	d8 = 0 - O
	hB = d8 - B
	if ax == 46 {
		hE = n
		ea = d8
		eb = hB
		goto T
	}
	ae = ax
	a7 = n
	a8 = n
	co = d8
	a9 = hB
	bY = f
	goto j
d:
	qA = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qA {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	fS = f
	goto v
as:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dx != nP {
		goto aX
	}
	m.StepsLeft = b - 1
	nR = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	f1 = nR
aY:
	if f1&-33 != 78 {
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy != nT {
		goto aZ
	}
	m.StepsLeft = b - 1
	nV = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	f2 = nV
a0:
	if f2&-33 != 70 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dz != nX {
		goto a1
	}
	m.StepsLeft = b - 1
	nZ = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	f3 = nZ
a2:
	f4 = f3 & -33
	if f4 == 73 {
		goto a3
	}
	cc = 3
a4:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= bU {
		goto a5
	}
a6:
	if base.B2i32(l3 == 0)|base.B2i32(f4 != 73) != 0 {
		goto e
	}
	if 0 <= bU {
		goto a7
	}
a8:
	if 4294967291 < uint32(cc-5) {
		goto e
	}
	if 0 <= bU {
		goto a9
	}
ba:
	if 4294967291 < uint32(cc-6) {
		goto e
	}
	if 0 <= bU {
		goto bb
	}
bc:
	if base.B2i32(4294967291 < uint32(cc-7))|base.B2i32(bU < 0) != 0 {
		goto e
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ol - 1
e:
	om = m.G0
	ay = om - 16
	m.G0 = ay
	dE = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(e), math.Float32frombits(uint32(0x7f800000))))
	aP = dE & 8388607
	f9 = int32(uint32(dE) >> 23)
	ga = f9 & 255
	if ga != 0 {
		goto bd
	}
	gb = 0
	if aP == gb {
		cL = 0
		bV = f
		ce = gb
		goto w
	}
	cK = base.I64_extend_i32_u(aP)
	kN = 0
	dF = base.I32_clz(aP)
	cd = dF + 81
	if cd&64 != 0 {
		goto be
	}
	if cd == 0 {
		e0 = cK
		e1 = kN
		goto U
	}
	kO = base.I64_extend_i32_u(cd)
	e0 = cK << (uint(kO) % 64)
	e1 = kN<<(uint(kO)%64) | int64(uint64(cK)>>(uint(base.I64_extend_i32_u(64-cd))%64))
U:
	*(*int64)(unsafe.Add(a, uint32(ay))) = e0
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = e1
	qx = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(ay)))
	cL = qx ^ 281474976710656
	bV = qy
	ce = 16265 - dF
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	kP = base.I64_extend_i32_u(ce)<<48 | base.I64_extend_i32_u(int32(uint32(dE)>>31))<<63 | cL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kP
	m.G0 = ay + 16
	h = bV
	i = kP
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dx + 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	f1 = nQ
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	f2 = nU
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dz + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	f3 = nY
	goto a2
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dA != n1 {
		goto bf
	}
	m.StepsLeft = b - 1
	n3 = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	f5 = n3
bg:
	if f5&-33 != 78 {
		cb = 4
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dB != n5 {
		goto bh
	}
	m.StepsLeft = b - 1
	n7 = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	f6 = n7
bi:
	if f6&-33 != 73 {
		cb = 5
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dC != n9 {
		goto bj
	}
	m.StepsLeft = b - 1
	ob = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	f7 = ob
bk:
	if f7&-33 != 84 {
		cb = 6
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD != od {
		goto bl
	}
	m.StepsLeft = b - 1
	of = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	f8 = of
bm:
	if f8&-33 == 89 {
		goto e
	}
	cb = 7
x:
	if l3 == 0 {
		goto d
	}
	cc = cb
	goto a4
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dA + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	f5 = n2
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dB + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	f6 = n6
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dC + 1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	f7 = oa
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	f8 = oe
	goto bm
a5:
	oh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oh - 1
	goto a6
a7:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oi - 1
	goto a8
a9:
	oj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oj - 1
	goto ba
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ok - 1
	goto bc
bd:
	if ga == 255 {
		cL = base.I64_extend_i32_u(aP) << 25
		bV = f
		ce = 32767
		goto w
	}
	cL = base.I64_extend_i32_u(aP) << 25
	bV = f
	ce = f9&255 + 16256
	goto w
be:
	e0 = 0
	e1 = cK << (uint(base.I64_extend_i32_u(dF+17)) % 64)
	goto U
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dG + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	gc = oo
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dH + 1
	os = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	gd = os
	goto ax
bn:
	dJ = gf
	ab = gf
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dK != oA {
		goto bp
	}
	m.StepsLeft = b - 1
	oC = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	az = oC
bq:
	gg = 26
	gh = 0
	if base.B2i32(base.B2i32(uint32(az-48) < 10)|base.B2i32(uint32(az-65) < uint32(gg))|base.B2i32(az == 95) == gh)&base.B2i32(uint32(gg) <= uint32(az-97)) == gh {
		goto br
	}
	cM = 9223231299366420480
	if az == 41 {
		h = f
		i = cM
		goto b
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= e2 {
		goto bs
	}
bt:
	if l3 == 0 {
		goto aT
	}
	if ab == 0 {
		h = f
		i = cM
		goto b
	}
	if ab&3 != 0 {
		goto bu
	}
	gk = ab
bv:
	if uint32(ab) < 4 {
		h = f
		i = cM
		goto b
	}
	gl = gk
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = base.B2i32(e2 < 0)
	if gm == 0 {
		goto bx
	}
by:
	if gm == 0 {
		goto bz
	}
bA:
	gn = gl - 4
	if gn != 0 {
		gl = gn
		goto bw
	}
	h = f
	i = cM
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	ge = ow
	goto az
aA:
	gf = 1
	goto bn
bp:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dK + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	az = oB
	goto bq
br:
	gi = 1
	dJ = dJ + gi
	ab = ab + gi
	goto bo
bs:
	oE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oE - 1
	goto bt
bu:
	gj = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= e2 {
		goto bC
	}
bD:
	dL = gj + 1
	if dJ&3 != dL {
		gj = dL
		goto bB
	}
	gk = ab - dL
	goto bv
bC:
	oF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oF - 1
	goto bD
bx:
	oG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oG - 3
	goto by
bz:
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oH - 1
	goto bA
aV:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = oI - 1
	goto aW
V:
	hD = d7 - B
	a6 = hC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 != 48 {
		goto bE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	px = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d9 != px {
		goto bF
	}
	m.StepsLeft = b - 1
	pz = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	a6 = pz
	goto W
bG:
	m.StepsLeft = b - 1
	pv = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	hC = pv
	goto V
aU:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dM != oJ {
		goto bH
	}
	m.StepsLeft = b - 1
	oL = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	gp = oL
bI:
	if gp&-33 == 88 {
		goto bJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rP = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= rP {
		goto bK
	}
	cn = hz
bL:
	d7 = 0 - O
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cn == pt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cn + 1
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	hC = pu
	goto V
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dM + 1
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	gp = oK
	goto bI
bJ:
	gq = c + 16
	gr = 0
	oN = m.G0
	d = oN - 416
	m.G0 = d
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN != oO {
		goto bM
	}
	m.StepsLeft = b - 1
	oQ = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	dO = oQ
bN:
	switch dO - 46 {
	case 0:
		gt = 0
		goto X
	default:
		cf = dO
		cg = gr
		ch = n
		cN = f
	case 2:
		goto bO
	}
y:
	F = cf
	ci = cg
	C = gr
	aA = ch
	ac = n
	q = f
	S = 4611404543450677248
	cO = cN
	I = f
	J = f
	T = f
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = F - 48
	if uint32(gv) < 10 {
		gx = F
		goto Z
	}
	o8 = base.B2i32(F != 46)
	gw = F | 32
	if o8&base.B2i32(5 < uint32(gw-97)) != 0 {
		goto aa
	}
	if F != 46 {
		gx = gw
		goto Z
	}
	if aA != 0 {
		goto aa
	}
	dV = ci
	dW = C
	dX = 1
	dY = ac
	e3 = q
	e4 = S
	e5 = q
	e6 = I
	e7 = J
	e8 = T
bP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dZ != pa {
		goto bQ
	}
	m.StepsLeft = b - 1
	pc = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	F = pc
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
bM:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = oP
	goto bN
X:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dR != o0 {
		goto bR
	}
	m.StepsLeft = b - 1
	o2 = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	dS = o2
bS:
	if dS != 48 {
		goto bT
	}
	kR = f
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dT != o4 {
		goto bV
	}
	m.StepsLeft = b - 1
	o6 = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	dU = o6
bW:
	kS = kR - 1
	if dU == 48 {
		kR = kS
		goto bU
	}
	gu = 1
	cf = dU
	cg = gu
	ch = gu
	cN = kS
	goto y
bO:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dP != oS {
		goto bX
	}
	m.StepsLeft = b - 1
	oU = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	gs = oU
bY:
	aQ = gs
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 48 {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dQ != oW {
		goto b0
	}
	m.StepsLeft = b - 1
	oY = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	aQ = oY
	goto ab
bX:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dP + 1
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	gs = oT
	goto bY
b1:
	cf = aQ
	cg = 1
	ch = n
	cN = f
	goto y
bZ:
	if aQ != 46 {
		goto b1
	}
	gt = 1
	goto X
b0:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dQ + 1
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	aQ = oX
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dR + 1
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	dS = o1
	goto bS
bT:
	cf = dS
	cg = gt
	ch = 1
	cN = f
	goto y
bV:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dT + 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	dU = o5
	goto bW
b2:
	if ci == 0 {
		goto b3
	}
	if 7 < q {
		aB = C
		goto ac
	}
	k1 = 0
	k2 = (k1 - q) & 7
	if k2 == k1 {
		goto b4
	}
	gG = C
	k3 = q
	k4 = k2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = 1
	k6 = k3 + k5
	gH = gG << 4
	k7 = k4 - k5
	if k7 != 0 {
		gG = gH
		k3 = k6
		k4 = k7
		goto b5
	}
	gI = gH
	k8 = k6
b6:
	if uint64(q-1) < 7 {
		aB = gI
		goto ac
	}
	k9 = k8 - 8
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = k9 + 8
	if la != 0 {
		k9 = la
		goto b7
	}
	aB = 0
ac:
	if F&-33 == 80 {
		goto b8
	}
	lc = 0
	qT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if qT < lc {
		fc = lc
		goto ad
	}
b9:
	pi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pi - 1
ca:
	fc = 0
ad:
	if aB == 0 {
		goto cb
	}
	if aA != 0 {
		goto cc
	}
	lf = q
cd:
	c0 = lf<<2 + fc - 32
	if base.I64_extend_i32_u(0-O) < c0 {
		goto ce
	}
	if base.I64_extend_i32_s(O-226) <= c0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	hv = d + 208
	ps = m.G0
	a5 = ps - 16
	m.G0 = a5
	if e != 0 {
		goto cg
	}
	lS = 0
	lT = 0
ch:
	*(*int64)(unsafe.Add(a, uint32(hv))) = lT
	*(*int64)(unsafe.Add(a, uint32(hv)+8)) = lS
	m.G0 = a5 + 16
	rH = *(*int64)(unsafe.Add(a, uint32(d)+208))
	rI = *(*int64)(unsafe.Add(a, uint32(d)+216))
	lU = 0
	lV = 281474976710656
	m.StepsLeft = b - 1
	Fn26309(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn26309(m, d+176, rJ, rK, lU, lV)
	a = m.M
	b = m.StepsLeft
	rL = *(*int64)(unsafe.Add(a, uint32(d)+176))
	rM = *(*int64)(unsafe.Add(a, uint32(d)+184))
	aL = rL
	aM = rM
f:
	*(*int64)(unsafe.Add(a, uint32(gq))) = aL
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = aM
	m.G0 = d + 416
	rN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	rO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = rO
	i = rN
	goto b
aa:
	goto b2
Z:
	if 57 < F {
		goto ci
	}
	ad = gv
cj:
	if q <= 7 {
		goto ck
	}
	if uint64(q) <= 28 {
		goto cl
	}
	if base.B2i32(ad == 0)|ac != 0 {
		cj = C
		ck = ac
		cP = S
		cQ = I
		cR = J
		cS = T
		goto z
	}
	m.StepsLeft = b - 1
	Fn26309(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn26301(m, d - -64, qJ, qK, I, J)
	a = m.M
	b = m.StepsLeft
	qL = *(*int64)(unsafe.Add(a, uint32(d)+72))
	qM = *(*int64)(unsafe.Add(a, uint32(d)+64))
	cj = C
	ck = 1
	cP = S
	cQ = qM
	cR = qL
	cS = T
z:
	dV = 1
	dW = cj
	dX = aA
	dY = ck
	e3 = q + 1
	e4 = cP
	e5 = cO
	e6 = cQ
	e7 = cR
	e8 = cS
	goto bP
ci:
	ad = gx - 87
	goto cj
ck:
	cj = ad + C<<4
	ck = ac
	cP = S
	cQ = I
	cR = J
	cS = T
	goto z
cl:
	gy = d + 48
	o9 = m.G0
	aR = o9 - 16
	m.G0 = aR
	if ad != 0 {
		goto cm
	}
	kV = 0
	kW = 0
cn:
	*(*int64)(unsafe.Add(a, uint32(gy))) = kW
	*(*int64)(unsafe.Add(a, uint32(gy)+8)) = kV
	m.G0 = aR + 16
	m.StepsLeft = b - 1
	Fn26309(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn26309(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn26301(m, d, qF, qG, I, J)
	a = m.M
	b = m.StepsLeft
	qH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	qI = *(*int64)(unsafe.Add(a, uint32(d)))
	cj = C
	ck = ac
	cP = kY
	cQ = qI
	cR = qH
	cS = kX
	goto z
cm:
	gz = ad >> 31
	gA = ad ^ gz - gz
	kT = 0
	gB = base.I32_clz(gA)
	m.StepsLeft = b - 1
	Fn26312(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
	a = m.M
	b = m.StepsLeft
	qB = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	if ad < 0 {
		goto co
	}
	kU = kT
cp:
	qC = *(*int64)(unsafe.Add(a, uint32(aR)))
	kV = qB ^ 281474976710656 + base.I64_extend_i32_u(16414-gB)<<48 | kU
	kW = qC
	goto cn
co:
	kU = int64(-9223372036854775807 - 1)
	goto cp
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dZ + 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	F = pb
	ci = dV
	C = dW
	aA = dX
	ac = dY
	q = e3
	S = e4
	cO = e5
	I = e6
	J = e7
	T = e8
	goto Y
b3:
	qN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qN {
		goto cq
	}
	if l3 != 0 {
		goto A
	}
cr:
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = e9
	pe = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(pe - d1)
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gC-d1) <= e9) != 0 {
		goto cs
	}
	gD = d1 + base.I32_wrap_i64(e9)
ct:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gD
A:
	gE = d + 96
	kZ = 0
	pf = m.G0
	aS = pf - 16
	m.G0 = aS
	fa = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	aj = fa & 4503599627370495
	fb = int64(uint64(fa)>>52) & 2047
	if base.B2i32(fb == kZ) == 0 {
		goto cu
	}
	if aj == 0 {
		goto cv
	}
	gF = base.I32_wrap_i64(base.I64_clz(aj))
	m.StepsLeft = b - 1
	Fn26312(m, aS, aj, 0, gF+49)
	a = m.M
	b = m.StepsLeft
	qO = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(aS)))
	cT = base.I64_extend_i32_u(15372 - gF)
	cU = qO ^ 281474976710656
	cV = qP
B:
	*(*int64)(unsafe.Add(a, uint32(gE))) = cV
	*(*int64)(unsafe.Add(a, uint32(gE)+8)) = fa&int64(-9223372036854775807-1) | cT<<48 | cU
	m.G0 = aS + 16
	qQ = *(*int64)(unsafe.Add(a, uint32(d)+96))
	qR = *(*int64)(unsafe.Add(a, uint32(d)+104))
	aL = qQ
	aM = qR
	goto f
cq:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 1
	if l3 == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 2
	if aA == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d0 - 3
	goto A
cs:
	gD = gC
	goto ct
cu:
	if fb == 2047 {
		cT = 32767
		cU = int64(uint64(aj) >> 4)
		cV = aj << 60
		goto B
	}
	cT = fb + 15360
	cU = int64(uint64(aj) >> 4)
	cV = aj << 60
	goto B
cv:
	k0 = 0
	cT = k0
	cU = kZ
	cV = k0
	goto B
b4:
	gI = C
	k8 = q
	goto b6
b8:
	m.StepsLeft = b - 1
	lb = Fn26065(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if lb != int64(-9223372036854775807-1) {
		fc = lb
		goto ad
	}
	if l3 != 0 {
		goto cw
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = cW
	ph = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(ph - d2)
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(gJ-d2) <= cW) != 0 {
		goto cx
	}
	gK = d2 + base.I32_wrap_i64(cW)
cy:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = gK
	aL = cW
	aM = 0
	goto f
cw:
	qS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if 0 <= qS {
		goto b9
	}
	goto ca
cx:
	gK = gJ
	goto cy
cb:
	gL = d + 112
	ld = 0
	pj = m.G0
	aT = pj - 16
	m.G0 = aT
	fd = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	ak = fd & 4503599627370495
	fe = int64(uint64(fd)>>52) & 2047
	if base.B2i32(fe == ld) == 0 {
		goto cz
	}
	if ak == 0 {
		goto cA
	}
	gM = base.I32_wrap_i64(base.I64_clz(ak))
	m.StepsLeft = b - 1
	Fn26312(m, aT, ak, 0, gM+49)
	a = m.M
	b = m.StepsLeft
	qU = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(aT)))
	cX = base.I64_extend_i32_u(15372 - gM)
	cY = qU ^ 281474976710656
	cZ = qV
C:
	*(*int64)(unsafe.Add(a, uint32(gL))) = cZ
	*(*int64)(unsafe.Add(a, uint32(gL)+8)) = fd&int64(-9223372036854775807-1) | cX<<48 | cY
	m.G0 = aT + 16
	qW = *(*int64)(unsafe.Add(a, uint32(d)+112))
	qX = *(*int64)(unsafe.Add(a, uint32(d)+120))
	aL = qW
	aM = qX
	goto f
cz:
	if fe == 2047 {
		cX = 32767
		cY = int64(uint64(ak) >> 4)
		cZ = ak << 60
		goto C
	}
	cX = fe + 15360
	cY = int64(uint64(ak) >> 4)
	cZ = ak << 60
	goto C
cA:
	le = 0
	cX = le
	cY = ld
	cZ = le
	goto C
cc:
	lf = cO
	goto cd
ce:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	gN = d + 160
	pk = m.G0
	aU = pk - 16
	m.G0 = aU
	if e != 0 {
		goto cB
	}
	li = 0
	lj = 0
cC:
	*(*int64)(unsafe.Add(a, uint32(gN))) = lj
	*(*int64)(unsafe.Add(a, uint32(gN)+8)) = li
	m.G0 = aU + 16
	q0 = *(*int64)(unsafe.Add(a, uint32(d)+160))
	q1 = *(*int64)(unsafe.Add(a, uint32(d)+168))
	lk = -1
	ll = 9223090561878065151
	m.StepsLeft = b - 1
	Fn26309(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn26309(m, d+128, q2, q3, lk, ll)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int64)(unsafe.Add(a, uint32(d)+128))
	q5 = *(*int64)(unsafe.Add(a, uint32(d)+136))
	aL = q4
	aM = q5
	goto f
cB:
	gO = e >> 31
	gP = e ^ gO - gO
	lg = 0
	gQ = base.I32_clz(gP)
	m.StepsLeft = b - 1
	Fn26312(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
	a = m.M
	b = m.StepsLeft
	qY = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if e < 0 {
		goto cD
	}
	lh = lg
cE:
	qZ = *(*int64)(unsafe.Add(a, uint32(aU)))
	li = qY ^ 281474976710656 + base.I64_extend_i32_u(16414-gQ)<<48 | lh
	lj = qZ
	goto cC
cD:
	lh = int64(-9223372036854775807 - 1)
	goto cE
cf:
	if 0 <= aB {
		goto cF
	}
	d4 = aB
	fg = c0
	U = I
	D = J
cG:
	lu = fg + base.I64_extend_i32_u(32-O)
	gW = base.I32_wrap_i64(lu)
	gX = 0
	if gX < gW {
		goto cH
	}
	gY = gX
cI:
	if lu < base.I64_extend_i32_u(B) {
		goto cJ
	}
	cm = B
cK:
	if 113 <= uint32(cm) {
		goto cL
	}
	g3 = d + 352
	fU = float64(1)
	w = 144 - cm
	if 1024 <= w {
		goto cM
	}
	if -1023 < w {
		b8 = fU
		aX = w
		goto k
	}
	nA = base.F64_mul(fU, float64(2.004168360008973e-292))
	if 4294965304 < uint32(w) {
		goto cN
	}
	g6 = -2960
	if uint32(w) <= uint32(g6) {
		goto cO
	}
	g7 = w
cP:
	b8 = base.F64_mul(nA, float64(2.004168360008973e-292))
	aX = g7 + 1938
k:
	lz = 0
	pn = m.G0
	aY = pn - 16
	m.G0 = aY
	fh = base.I64_reinterpret_f64(base.F64_mul(b8, base.F64_reinterpret_i64(base.I64_extend_i32_u(aX+1023)<<52)))
	am = fh & 4503599627370495
	fi = int64(uint64(fh)>>52) & 2047
	if base.B2i32(fi == lz) == 0 {
		goto cQ
	}
	if am == 0 {
		goto cR
	}
	g8 = base.I32_wrap_i64(base.I64_clz(am))
	m.StepsLeft = b - 1
	Fn26312(m, aY, am, 0, g8+49)
	a = m.M
	b = m.StepsLeft
	rc = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	rd = *(*int64)(unsafe.Add(a, uint32(aY)))
	c1 = base.I64_extend_i32_u(15372 - g8)
	c2 = rc ^ 281474976710656
	c3 = rd
D:
	*(*int64)(unsafe.Add(a, uint32(g3))) = c3
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = fh&int64(-9223372036854775807-1) | c1<<48 | c2
	m.G0 = aY + 16
	g9 = d + 336
	po = m.G0
	aZ = po - 16
	m.G0 = aZ
	if e != 0 {
		goto cS
	}
	lD = 0
	lE = 0
cT:
	*(*int64)(unsafe.Add(a, uint32(g9))) = lE
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = lD
	m.G0 = aZ + 16
	rg = *(*int64)(unsafe.Add(a, uint32(d)+360))
	lF = *(*int64)(unsafe.Add(a, uint32(d)+344))
	rh = *(*int64)(unsafe.Add(a, uint32(d)+336))
	ri = *(*int64)(unsafe.Add(a, uint32(d)+352))
	fj = lF
	fk = rh
	fl = rg&9223372036854775807 | lF&int64(-9223372036854775807-1)
	fm = ri
cU:
	hd = d + 320
	he = 1
	r = 0
	fn = D & 9223372036854775807
	lG = 9223090561878065152
	if fn == lG {
		goto cV
	}
	hf = base.B2i32(uint64(lG) < uint64(fn))
cW:
	if hf != 0 {
		hi = he
		goto cX
	}
	if U|r|(fn|0) == 0 {
		goto cY
	}
	if 0 <= D&r {
		goto cZ
	}
	if D == r {
		goto c0
	}
	hh = base.B2i32(r < D)
c1:
	if hh != 0 {
		goto c2
	}
	hi = base.B2i32(U^r|(D^r) != 0)
cX:
	a0 = hi
l:
	d5 = base.B2i32(d4&he == 0) & (base.B2i32(a0 != 0) & base.B2i32(uint32(cm) < 32))
	d6 = d4 | d5
	pp = m.G0
	a1 = pp - 16
	m.G0 = a1
	if d6 != 0 {
		goto c3
	}
	lH = 0
	lI = 0
c4:
	*(*int64)(unsafe.Add(a, uint32(hd))) = lI
	*(*int64)(unsafe.Add(a, uint32(hd)+8)) = lH
	m.G0 = a1 + 16
	rl = *(*int64)(unsafe.Add(a, uint32(d)+320))
	rm = *(*int64)(unsafe.Add(a, uint32(d)+328))
	m.StepsLeft = b - 1
	Fn26309(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn26301(m, d+272, rn, ro, fm, fl)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto c5
	}
	lJ = U
c6:
	if d5 != 0 {
		goto c7
	}
	lK = D
c8:
	m.StepsLeft = b - 1
	Fn26309(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn26301(m, d+256, rp, rq, rr, rs)
	a = m.M
	b = m.StepsLeft
	hk = d + 240
	rt = *(*int64)(unsafe.Add(a, uint32(d)+256))
	ru = *(*int64)(unsafe.Add(a, uint32(d)+264))
	pq = m.G0
	hl = 16
	a2 = pq - hl
	m.G0 = a2
	m.StepsLeft = b - 1
	Fn26301(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	rv = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	rw = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(hk))) = rw
	*(*int64)(unsafe.Add(a, uint32(hk)+8)) = rv
	m.G0 = a2 + hl
	L = *(*int64)(unsafe.Add(a, uint32(d)+240))
	A = *(*int64)(unsafe.Add(a, uint32(d)+248))
	s = 0
	fo = A & 9223372036854775807
	lL = 9223090561878065152
	if fo == lL {
		goto c9
	}
	hm = base.B2i32(uint64(lL) < uint64(fo))
da:
	if hm != 0 {
		hp = 1
		goto db
	}
	if L|s|(fo|0) == 0 {
		goto dc
	}
	if 0 <= A&s {
		goto dd
	}
	if A == s {
		goto de
	}
	ho = base.B2i32(s < A)
df:
	if ho != 0 {
		goto dg
	}
	hp = base.B2i32(L^s|(A^s) != 0)
db:
	a3 = hp
m:
	if a3 == 0 {
		goto dh
	}
di:
	hq = d + 224
	x = base.I32_wrap_i64(fg)
	pr = m.G0
	j = pr - 80
	m.G0 = j
	if 16384 <= x {
		goto dj
	}
	if -16383 < x {
		bW = L
		bX = A
		a4 = x
		goto n
	}
	m.StepsLeft = b - 1
	Fn26309(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn26309(m, j+48, lP, lO, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	ht = -48920
	if uint32(x) <= uint32(ht) {
		goto dl
	}
	hu = x
dm:
	rz = *(*int64)(unsafe.Add(a, uint32(j)+56))
	rA = *(*int64)(unsafe.Add(a, uint32(j)+48))
	bW = rA
	bX = rz
	a4 = hu + 32538
n:
	m.StepsLeft = b - 1
	Fn26309(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
	a = m.M
	b = m.StepsLeft
	rB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(hq))) = rC
	m.G0 = j + 80
	rD = *(*int64)(unsafe.Add(a, uint32(d)+224))
	rE = *(*int64)(unsafe.Add(a, uint32(d)+232))
	aL = rD
	aM = rE
	goto f
cF:
	gR = aB
	lm = c0
	K = I
	v = J
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = 0
	m.StepsLeft = b - 1
	Fn26301(m, d+400, K, v, ln, -4611967493404098560)
	a = m.M
	b = m.StepsLeft
	al = 4611123068473966592
	d3 = -1
	ff = v & 9223372036854775807
	lo = 9223090561878065152
	if ff == lo {
		goto do
	}
	gS = base.B2i32(uint64(lo) < uint64(ff))
dp:
	if gS != 0 {
		cl = d3
		goto E
	}
	if K|(ff|4611123068473966592) == 0 {
		goto dq
	}
	if 0 <= v&al {
		goto dr
	}
	if v == al {
		goto ds
	}
	gT = base.B2i32(al < v)
dt:
	if gT != 0 {
		cl = d3
		goto E
	}
	cl = base.B2i32(K|(v^al) != 0)
E:
	aV = cl
ae:
	q6 = *(*int64)(unsafe.Add(a, uint32(d)+400))
	pl = base.B2i32(0 <= aV)
	if 0 <= aV {
		goto du
	}
	lp = K
dv:
	q7 = *(*int64)(unsafe.Add(a, uint32(d)+408))
	if 0 <= aV {
		goto dw
	}
	lq = v
dx:
	m.StepsLeft = b - 1
	Fn26301(m, d+384, K, v, lp, lq)
	a = m.M
	b = m.StepsLeft
	gU = gR << 1
	gV = pl | gU
	lr = lm - 1
	ls = *(*int64)(unsafe.Add(a, uint32(d)+392))
	lt = *(*int64)(unsafe.Add(a, uint32(d)+384))
	if 0 <= gU {
		gR = gV
		lm = lr
		K = lt
		v = ls
		goto dn
	}
	d4 = gV
	fg = lr
	U = lt
	D = ls
	goto cG
do:
	gS = base.B2i32(K != ln)
	goto dp
dq:
	aV = 0
	goto ae
dr:
	if base.B2i32(v != al)&base.B2i32(v < al) != 0 {
		cl = d3
		goto E
	}
	aV = base.B2i32(K|(v^al) != 0)
	goto ae
ds:
	gT = base.B2i32(K != 0)
	goto dt
du:
	lp = q6
	goto dv
dw:
	lq = q7
	goto dx
cH:
	gY = gW
	goto cI
cJ:
	cm = gY
	goto cK
cL:
	gZ = d + 368
	pm = m.G0
	aW = pm - 16
	m.G0 = aW
	if e != 0 {
		goto dy
	}
	lx = 0
	ly = 0
dz:
	*(*int64)(unsafe.Add(a, uint32(gZ))) = ly
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = lx
	m.G0 = aW + 16
	ra = *(*int64)(unsafe.Add(a, uint32(d)+376))
	rb = *(*int64)(unsafe.Add(a, uint32(d)+368))
	fj = ra
	fk = rb
	fl = f
	fm = 0
	goto cU
dy:
	g0 = e >> 31
	g1 = e ^ g0 - g0
	lv = 0
	g2 = base.I32_clz(g1)
	m.StepsLeft = b - 1
	Fn26312(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
	a = m.M
	b = m.StepsLeft
	q8 = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if e < 0 {
		goto dA
	}
	lw = lv
dB:
	q9 = *(*int64)(unsafe.Add(a, uint32(aW)))
	lx = q8 ^ 281474976710656 + base.I64_extend_i32_u(16414-g2)<<48 | lw
	ly = q9
	goto dz
dA:
	lw = int64(-9223372036854775807 - 1)
	goto dB
cM:
	nz = base.F64_mul(fU, float64(8.98846567431158e+307))
	if uint32(w) < 2047 {
		goto dC
	}
	g4 = 3069
	if uint32(g4) <= uint32(w) {
		goto dD
	}
	g5 = w
dE:
	b8 = base.F64_mul(nz, float64(8.98846567431158e+307))
	aX = g5 - 2046
	goto k
dC:
	b8 = nz
	aX = w - 1023
	goto k
dD:
	g5 = g4
	goto dE
cN:
	b8 = nA
	aX = w + 969
	goto k
cO:
	g7 = g6
	goto cP
cQ:
	if fi == 2047 {
		c1 = 32767
		c2 = int64(uint64(am) >> 4)
		c3 = am << 60
		goto D
	}
	c1 = fi + 15360
	c2 = int64(uint64(am) >> 4)
	c3 = am << 60
	goto D
cR:
	lA = 0
	c1 = lA
	c2 = lz
	c3 = lA
	goto D
cS:
	ha = e >> 31
	hb = e ^ ha - ha
	lB = 0
	hc = base.I32_clz(hb)
	m.StepsLeft = b - 1
	Fn26312(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
	a = m.M
	b = m.StepsLeft
	re = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	if e < 0 {
		goto dF
	}
	lC = lB
dG:
	rf = *(*int64)(unsafe.Add(a, uint32(aZ)))
	lD = re ^ 281474976710656 + base.I64_extend_i32_u(16414-hc)<<48 | lC
	lE = rf
	goto cT
dF:
	lC = int64(-9223372036854775807 - 1)
	goto dG
cV:
	hf = base.B2i32(U != r)
	goto cW
cY:
	a0 = 0
	goto l
cZ:
	if D == r {
		goto dH
	}
	hg = base.B2i32(D < r)
dI:
	if hg != 0 {
		goto dJ
	}
	a0 = base.B2i32(U^r|(D^r) != 0)
	goto l
dH:
	hg = base.B2i32(uint64(U) < uint64(r))
	goto dI
dJ:
	a0 = -1
	goto l
c0:
	hh = base.B2i32(uint64(r) < uint64(U))
	goto c1
c2:
	a0 = -1
	goto l
c3:
	hj = base.I32_clz(d6)
	m.StepsLeft = b - 1
	Fn26312(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
	a = m.M
	b = m.StepsLeft
	rj = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	rk = *(*int64)(unsafe.Add(a, uint32(a1)))
	lH = rj ^ 281474976710656 + base.I64_extend_i32_u(16414-hj)<<48
	lI = rk
	goto c4
c5:
	lJ = 0
	goto c6
c7:
	lK = 0
	goto c8
c9:
	hm = base.B2i32(L != s)
	goto da
dc:
	a3 = 0
	goto m
dd:
	if A == s {
		goto dK
	}
	hn = base.B2i32(A < s)
dL:
	if hn != 0 {
		goto dM
	}
	a3 = base.B2i32(L^s|(A^s) != 0)
	goto m
dK:
	hn = base.B2i32(uint64(L) < uint64(s))
	goto dL
dM:
	a3 = -1
	goto m
de:
	ho = base.B2i32(uint64(s) < uint64(L))
	goto df
dg:
	a3 = -1
	goto m
dh:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	goto di
dj:
	m.StepsLeft = b - 1
	Fn26309(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn26309(m, j+16, lN, lM, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	hr = 49149
	if uint32(hr) <= uint32(x) {
		goto dO
	}
	hs = x
dP:
	rx = *(*int64)(unsafe.Add(a, uint32(j)+24))
	ry = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bW = ry
	bX = rx
	a4 = hs - 32766
	goto n
dN:
	bW = lN
	bX = lM
	a4 = x - 16383
	goto n
dO:
	hs = hr
	goto dP
dk:
	bW = lP
	bX = lO
	a4 = x + 16269
	goto n
dl:
	hu = ht
	goto dm
cg:
	hw = e >> 31
	hx = e ^ hw - hw
	lQ = 0
	hy = base.I32_clz(hx)
	m.StepsLeft = b - 1
	Fn26312(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
	a = m.M
	b = m.StepsLeft
	rF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	if e < 0 {
		goto dQ
	}
	lR = lQ
dR:
	rG = *(*int64)(unsafe.Add(a, uint32(a5)))
	lS = rF ^ 281474976710656 + base.I64_extend_i32_u(16414-hy)<<48 | lR
	lT = rG
	goto ch
dQ:
	lR = int64(-9223372036854775807 - 1)
	goto dR
bK:
	hA = hz - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hA
	cn = hA
	goto bL
dS:
	ae = a6
	a7 = n
	a8 = 1
	co = d7
	a9 = hD
	bY = f
	goto j
bE:
	if a6 != 46 {
		goto dS
	}
	hE = 1
	ea = d7
	eb = hD
	goto T
bF:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d9 + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	a6 = py
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	ed = pC
	goto aO
aP:
	ae = ed
	a7 = 1
	a8 = hE
	co = ea
	a9 = eb
	bY = f
	goto j
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ee + 1
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	ef = pG
	goto aS
S:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if bj == 0 {
		goto dT
	}
	hX = 0
	if base.B2i32(N != fv)|base.B2i32(9 < fv)|base.B2i32(fZ|base.B2i32(int32(uint32(bj)>>(uint(B)%32)) == hX) != 1) == hX {
		goto dU
	}
	if base.I64_extend_i32_u(int32(uint32(co)>>1)) < N {
		goto dV
	}
	if N < base.I64_extend_i32_s(O-226) {
		goto dW
	}
	if ag != 0 {
		goto dX
	}
	eu = ct
dY:
	Q = base.I32_wrap_i64(N)
	if base.B2i32(9 <= es)|base.B2i32(17 < N)|base.B2i32(Q < es) != 0 {
		goto af
	}
	if N == 9 {
		goto dZ
	}
	if N <= 8 {
		goto d0
	}
	iJ = B + Q*-3 + 27
	cv = *(*int32)(unsafe.Add(a, uint32(c)+896))
	if int32(uint32(cv)>>(uint(iJ)%32)) != 0 {
		goto d1
	}
	iK = 0
d2:
	if iK != 0 {
		goto af
	}
	iL = c + 384
	p3 = m.G0
	bu = p3 - 16
	m.G0 = bu
	if e != 0 {
		goto d3
	}
	mG = 0
	mH = 0
d4:
	*(*int64)(unsafe.Add(a, uint32(iL))) = mH
	*(*int64)(unsafe.Add(a, uint32(iL)+8)) = mG
	m.G0 = bu + 16
	iP = c + 368
	p4 = m.G0
	bv = p4 - 16
	m.G0 = bv
	if cv != 0 {
		goto d5
	}
	mI = 0
	mJ = 0
d6:
	*(*int64)(unsafe.Add(a, uint32(iP))) = mJ
	*(*int64)(unsafe.Add(a, uint32(iP)+8)) = mI
	m.G0 = bv + 16
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+384))
	sR = *(*int64)(unsafe.Add(a, uint32(c)+392))
	sS = *(*int64)(unsafe.Add(a, uint32(c)+368))
	sT = *(*int64)(unsafe.Add(a, uint32(c)+376))
	m.StepsLeft = b - 1
	Fn26309(m, c+352, sQ, sR, sS, sT)
	a = m.M
	b = m.StepsLeft
	iR = c + 336
	cw = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[153])))
	p5 = m.G0
	bw = p5 - 16
	m.G0 = bw
	if cw != 0 {
		goto d7
	}
	mM = 0
	mN = 0
d8:
	*(*int64)(unsafe.Add(a, uint32(iR))) = mN
	*(*int64)(unsafe.Add(a, uint32(iR)+8)) = mM
	m.G0 = bw + 16
	sW = *(*int64)(unsafe.Add(a, uint32(c)+352))
	sX = *(*int64)(unsafe.Add(a, uint32(c)+360))
	sY = *(*int64)(unsafe.Add(a, uint32(c)+336))
	sZ = *(*int64)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn26309(m, c+320, sW, sX, sY, sZ)
	a = m.M
	b = m.StepsLeft
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	s1 = *(*int64)(unsafe.Add(a, uint32(c)+320))
	h = s1
	i = s0
	goto b
aG:
	cp = ae
	af = n
	hI = hH
	hJ = hG
	ba = n
	P = n
	bb = a7
	bc = a8
	bZ = bY
	b0 = f
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ&1 != 0 {
		goto ea
	}
	c4 = b0 + 1
	if P <= 2044 {
		goto eb
	}
	if cp == 48 {
		bd = af
		be = ba
		bf = P
		bg = bb
		bh = bc
		b1 = bZ
		b2 = c4
		goto F
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = pL | 1
	bd = af
	be = 18396
	bf = P
	bg = bb
	bh = bc
	b1 = bZ
	b2 = c4
F:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eh != pM {
		goto ec
	}
	m.StepsLeft = b - 1
	pO = Fn26135(m, l1)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	bi = pO
ed:
	hP = base.B2i32(bi == 46)
	hQ = bi - 48
	if hP|base.B2i32(uint32(hQ) < 10) != 0 {
		cp = bi
		af = bd
		hI = hQ
		hJ = hP
		ba = be
		P = bf
		bb = bg
		bc = bh
		bZ = b1
		b0 = b2
		goto d9
	}
	ei = bi
	cq = bd
	cr = be
	cs = bf
	hR = bg
	ej = bh
	lY = b1
	b3 = b2
	goto aH
ea:
	if bb != 0 {
		ek = af
		el = base.B2i32(bc == 0)
		em = ba
		en = P
		fr = bZ
		fs = b0
		goto aL
	}
	bd = af
	be = ba
	bf = P
	bg = 1
	bh = bc
	b1 = b0
	b2 = b0
	goto F
eb:
	if cp == 48 {
		goto ee
	}
	hK = base.I32_wrap_i64(c4)
ef:
	hL = c + 896 + P<<2
	if af != 0 {
		goto eg
	}
	hM = hI
eh:
	*(*int32)(unsafe.Add(a, uint32(hL))) = hM
	hN = 1
	eg = af + hN
	pK = base.B2i32(eg == 9)
	if eg == 9 {
		goto ei
	}
	hO = eg
ej:
	bd = hO
	be = hK
	bf = pK + P
	bg = bb
	bh = hN
	b1 = bZ
	b2 = c4
	goto F
ee:
	hK = ba
	goto ef
eg:
	pJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = cp + pJ*10 - 48
	goto eh
ei:
	hO = 0
	goto ej
ec:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eh + 1
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	bi = pN
	goto ed
aI:
	c5 = lY
	goto aJ
aK:
	m.StepsLeft = b - 1
	lZ = Fn26065(m, l1, l3)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if lZ != int64(-9223372036854775807-1) {
		fq = lZ
		goto ag
	}
	if l3 == 0 {
		goto aM
	}
	fp = 0
	rQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if rQ < fp {
		fq = fp
		goto ag
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = pR - 1
	fq = fp
ag:
	ag = cq
	es = cr
	ct = cs
	N = c5 + fq
	fv = b3
	goto S
dT:
	hV = c + 32
	l4 = 0
	pT = m.G0
	bk = pT - 16
	m.G0 = bk
	fw = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(e)))
	an = fw & 4503599627370495
	fx = int64(uint64(fw)>>52) & 2047
	if base.B2i32(fx == l4) == 0 {
		goto ek
	}
	if an == 0 {
		goto el
	}
	hW = base.I32_wrap_i64(base.I64_clz(an))
	m.StepsLeft = b - 1
	Fn26312(m, bk, an, 0, hW+49)
	a = m.M
	b = m.StepsLeft
	rS = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	rT = *(*int64)(unsafe.Add(a, uint32(bk)))
	c6 = base.I64_extend_i32_u(15372 - hW)
	c7 = rS ^ 281474976710656
	c8 = rT
G:
	*(*int64)(unsafe.Add(a, uint32(hV))) = c8
	*(*int64)(unsafe.Add(a, uint32(hV)+8)) = fw&int64(-9223372036854775807-1) | c6<<48 | c7
	m.G0 = bk + 16
	rU = *(*int64)(unsafe.Add(a, uint32(c)+40))
	rV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	h = rV
	i = rU
	goto b
ek:
	if fx == 2047 {
		c6 = 32767
		c7 = int64(uint64(an) >> 4)
		c8 = an << 60
		goto G
	}
	c6 = fx + 15360
	c7 = int64(uint64(an) >> 4)
	c8 = an << 60
	goto G
el:
	l5 = 0
	c6 = l5
	c7 = l4
	c8 = l5
	goto G
dU:
	hY = c + 80
	pU = m.G0
	bl = pU - 16
	m.G0 = bl
	if e != 0 {
		goto em
	}
	l8 = 0
	l9 = 0
en:
	*(*int64)(unsafe.Add(a, uint32(hY))) = l9
	*(*int64)(unsafe.Add(a, uint32(hY)+8)) = l8
	m.G0 = bl + 16
	h2 = c - -64
	pV = m.G0
	bm = pV - 16
	m.G0 = bm
	if bj != 0 {
		goto eo
	}
	ma = 0
	mb = 0
ep:
	*(*int64)(unsafe.Add(a, uint32(h2))) = mb
	*(*int64)(unsafe.Add(a, uint32(h2)+8)) = ma
	m.G0 = bm + 16
	r0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	r3 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn26309(m, c+48, r0, r1, r2, r3)
	a = m.M
	b = m.StepsLeft
	r4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	r5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	h = r5
	i = r4
	goto b
em:
	hZ = e >> 31
	h0 = e ^ hZ - hZ
	l6 = 0
	h1 = base.I32_clz(h0)
	m.StepsLeft = b - 1
	Fn26312(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
	a = m.M
	b = m.StepsLeft
	rW = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if e < 0 {
		goto eq
	}
	l7 = l6
er:
	rX = *(*int64)(unsafe.Add(a, uint32(bl)))
	l8 = rW ^ 281474976710656 + base.I64_extend_i32_u(16414-h1)<<48 | l7
	l9 = rX
	goto en
eq:
	l7 = int64(-9223372036854775807 - 1)
	goto er
eo:
	h3 = base.I32_clz(bj)
	m.StepsLeft = b - 1
	Fn26312(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
	a = m.M
	b = m.StepsLeft
	rY = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(bm)))
	ma = rY ^ 281474976710656 + base.I64_extend_i32_u(16414-h3)<<48
	mb = rZ
	goto ep
dV:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	h4 = c + 128
	pW = m.G0
	bn = pW - 16
	m.G0 = bn
	if e != 0 {
		goto es
	}
	me = 0
	mf = 0
et:
	*(*int64)(unsafe.Add(a, uint32(h4))) = mf
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = me
	m.G0 = bn + 16
	r8 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	r9 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	mg = -1
	mh = 9223090561878065151
	m.StepsLeft = b - 1
	Fn26309(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn26309(m, c+96, sa, sb, mg, mh)
	a = m.M
	b = m.StepsLeft
	sc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	sd = *(*int64)(unsafe.Add(a, uint32(c)+96))
	h = sd
	i = sc
	goto b
es:
	h5 = e >> 31
	h6 = e ^ h5 - h5
	mc = 0
	h7 = base.I32_clz(h6)
	m.StepsLeft = b - 1
	Fn26312(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
	a = m.M
	b = m.StepsLeft
	r6 = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	if e < 0 {
		goto eu
	}
	md = mc
ev:
	r7 = *(*int64)(unsafe.Add(a, uint32(bn)))
	me = r6 ^ 281474976710656 + base.I64_extend_i32_u(16414-h7)<<48 | md
	mf = r7
	goto et
eu:
	md = int64(-9223372036854775807 - 1)
	goto ev
dW:
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	h8 = c + 176
	pX = m.G0
	bo = pX - 16
	m.G0 = bo
	if e != 0 {
		goto ew
	}
	mk = 0
	ml = 0
ex:
	*(*int64)(unsafe.Add(a, uint32(h8))) = ml
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = mk
	m.G0 = bo + 16
	sg = *(*int64)(unsafe.Add(a, uint32(c)+176))
	sh = *(*int64)(unsafe.Add(a, uint32(c)+184))
	mm = 0
	mn = 281474976710656
	m.StepsLeft = b - 1
	Fn26309(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn26309(m, c+144, si, sj, mm, mn)
	a = m.M
	b = m.StepsLeft
	sk = *(*int64)(unsafe.Add(a, uint32(c)+152))
	sl = *(*int64)(unsafe.Add(a, uint32(c)+144))
	h = sl
	i = sk
	goto b
ew:
	h9 = e >> 31
	ia = e ^ h9 - h9
	mi = 0
	ib = base.I32_clz(ia)
	m.StepsLeft = b - 1
	Fn26312(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
	a = m.M
	b = m.StepsLeft
	se = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if e < 0 {
		goto ey
	}
	mj = mi
ez:
	sf = *(*int64)(unsafe.Add(a, uint32(bo)))
	mk = se ^ 281474976710656 + base.I64_extend_i32_u(16414-ib)<<48 | mj
	ml = sf
	goto ex
ey:
	mj = int64(-9223372036854775807 - 1)
	goto ez
dX:
	if ag <= 8 {
		goto eA
	}
eB:
	eu = ct + 1
	goto dY
eA:
	ic = c + 896 + ct<<2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = (1 - ag) & 7
	if ie == 0 {
		goto eC
	}
	ig = id
	ih = ag
	ii = ie
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 1
	ik = ih + ij
	il = ig * 10
	im = ii - ij
	if im != 0 {
		ig = il
		ih = ik
		ii = im
		goto eD
	}
	et = il
	in = ik
eE:
	if 7 <= uint32(ag-2) {
		goto eF
	}
	is = et
eG:
	*(*int32)(unsafe.Add(a, uint32(ic))) = is
	goto eB
eC:
	et = id
	in = ag
	goto eE
eF:
	io = et
	ip = in - 9
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = io * 100000000
	ir = ip + 8
	if ir != 0 {
		io = iq
		ip = ir
		goto eH
	}
	is = iq
	goto eG
af:
	ex = eu<<2 + c + 900
	iV = eu + 1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = iV - 1
	iW = ex - 4
	p6 = *(*int32)(unsafe.Add(a, uint32(ex-8)))
	if p6 == 0 {
		ex = iW
		iV = aC
		goto eI
	}
	iX = 0
	ey = base.I32_rem_s(Q, int32(9))
	if ey == iX {
		goto eJ
	}
	if N < 0 {
		goto eK
	}
	ez = ey
eL:
	if aC == 0 {
		goto eM
	}
	cx = 0
	eA = *(*int32)(unsafe.Add(a, uint32((cx-ez)<<2)+uint32(_consts[155])))
	p7 = base.I32_div_s(int32(1000000000), eA)
	cy = c + 896
	eB = cx
	cz = cx
	eC = Q
	iZ = cx
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	i1 = base.I32_div_u_s(i0, eA)
	i2 = iZ + i1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2
	i3 = base.B2i32(i2 == 0) & base.B2i32(eB == cz)
	if i3 != 0 {
		goto eO
	}
	cA = cz
eP:
	if i3 != 0 {
		goto eQ
	}
	cB = eC
eR:
	eD = (i0 - eA*i1) * p7
	i4 = eB + 1
	if aC != i4 {
		cy = cy + 4
		eB = i4
		cz = cA
		eC = cB
		iZ = eD
		goto eN
	}
	if eD == 0 {
		eE = aC
		eF = cA
		eG = cB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = eD
	eE = aC + 1
	eF = cA
	eG = cB
ah:
	i5 = eE
	i6 = eF
	i7 = eG - ez + 9
eS:
	i8 = i5
	aD = i6
	bx = i7
	i9 = iX
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = i8
	eH = i9
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(bx < 36) == 0 {
		goto eV
	}
eW:
	G = cC
	ja = 0
	jb = cC + 2047
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = jb & 2047
	jc = c + 896 + aE<<2
	s2 = int64(*(*uint32)(unsafe.Add(a, uint32(jc))))
	c9 = base.I64_extend_i32_u(ja) + s2<<29
	if uint64(c9) < 1000000001 {
		goto eY
	}
	mO = 1000000000
	mP = base.I64_div_u_s(c9, mO)
	fy = c9 - mP*mO
	cD = base.I32_wrap_i64(mP)
eZ:
	*(*uint32)(unsafe.Add(a, uint32(jc))) = uint32(fy)
	if fy == 0 {
		goto e0
	}
	jd = G
e1:
	if aE == aD {
		goto e2
	}
	je = jd
e3:
	eI = (G - 1) & 2047
	if aE != eI {
		goto e4
	}
	jf = je
e5:
	if aE != aD {
		G = jf
		ja = cD
		jb = aE - 1
		goto eX
	}
	jg = eH - 29
	if cD == 0 {
		cC = G
		eH = jg
		goto eU
	}
	eJ = (aD - 1) & 2047
	if eJ == G {
		goto e6
	}
	jk = G
e7:
	*(*int32)(unsafe.Add(a, uint32(c+896+eJ<<2))) = cD
	i8 = jk
	aD = eJ
	bx = bx + 9
	i9 = jg
	goto eT
dZ:
	it = c + 224
	pY = m.G0
	bp = pY - 16
	m.G0 = bp
	if e != 0 {
		goto e8
	}
	mq = 0
	mr = 0
e9:
	*(*int64)(unsafe.Add(a, uint32(it))) = mr
	*(*int64)(unsafe.Add(a, uint32(it)+8)) = mq
	m.G0 = bp + 16
	ix = c + 208
	ev = *(*int32)(unsafe.Add(a, uint32(c)+896))
	pZ = m.G0
	bq = pZ - 16
	m.G0 = bq
	if ev != 0 {
		goto fa
	}
	ms = 0
	mt = 0
fb:
	*(*int64)(unsafe.Add(a, uint32(ix))) = mt
	*(*int64)(unsafe.Add(a, uint32(ix)+8)) = ms
	m.G0 = bq + 16
	sq = *(*int64)(unsafe.Add(a, uint32(c)+224))
	sr = *(*int64)(unsafe.Add(a, uint32(c)+232))
	ss = *(*int64)(unsafe.Add(a, uint32(c)+208))
	st = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn26309(m, c+192, sq, sr, ss, st)
	a = m.M
	b = m.StepsLeft
	su = *(*int64)(unsafe.Add(a, uint32(c)+200))
	sv = *(*int64)(unsafe.Add(a, uint32(c)+192))
	h = sv
	i = su
	goto b
e8:
	iu = e >> 31
	iv = e ^ iu - iu
	mo = 0
	iw = base.I32_clz(iv)
	m.StepsLeft = b - 1
	Fn26312(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
	a = m.M
	b = m.StepsLeft
	sm = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if e < 0 {
		goto fc
	}
	mp = mo
fd:
	sn = *(*int64)(unsafe.Add(a, uint32(bp)))
	mq = sm ^ 281474976710656 + base.I64_extend_i32_u(16414-iw)<<48 | mp
	mr = sn
	goto e9
fc:
	mp = int64(-9223372036854775807 - 1)
	goto fd
fa:
	iy = base.I32_clz(ev)
	m.StepsLeft = b - 1
	Fn26312(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
	a = m.M
	b = m.StepsLeft
	so = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	sp = *(*int64)(unsafe.Add(a, uint32(bq)))
	ms = so ^ 281474976710656 + base.I64_extend_i32_u(16414-iy)<<48
	mt = sp
	goto fb
d0:
	iz = c + 304
	p0 = m.G0
	br = p0 - 16
	m.G0 = br
	if e != 0 {
		goto fe
	}
	mw = 0
	mx = 0
ff:
	*(*int64)(unsafe.Add(a, uint32(iz))) = mx
	*(*int64)(unsafe.Add(a, uint32(iz)+8)) = mw
	m.G0 = br + 16
	iD = c + 288
	ew = *(*int32)(unsafe.Add(a, uint32(c)+896))
	p1 = m.G0
	bs = p1 - 16
	m.G0 = bs
	if ew != 0 {
		goto fg
	}
	my = 0
	mz = 0
fh:
	*(*int64)(unsafe.Add(a, uint32(iD))) = mz
	*(*int64)(unsafe.Add(a, uint32(iD)+8)) = my
	m.G0 = bs + 16
	sA = *(*int64)(unsafe.Add(a, uint32(c)+304))
	sB = *(*int64)(unsafe.Add(a, uint32(c)+312))
	sC = *(*int64)(unsafe.Add(a, uint32(c)+288))
	sD = *(*int64)(unsafe.Add(a, uint32(c)+296))
	m.StepsLeft = b - 1
	Fn26309(m, c+272, sA, sB, sC, sD)
	a = m.M
	b = m.StepsLeft
	iF = c + 256
	cu = *(*int32)(unsafe.Add(a, uint32((8-Q)<<2)+uint32(_consts[156])))
	p2 = m.G0
	bt = p2 - 16
	m.G0 = bt
	if cu != 0 {
		goto fi
	}
	mC = 0
	mD = 0
fj:
	*(*int64)(unsafe.Add(a, uint32(iF))) = mD
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = mC
	m.G0 = bt + 16
	sG = *(*int64)(unsafe.Add(a, uint32(c)+272))
	sH = *(*int64)(unsafe.Add(a, uint32(c)+280))
	sI = *(*int64)(unsafe.Add(a, uint32(c)+256))
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+264))
	m.StepsLeft = b - 1
	Fn26305(m, c+240, sG, sH, sI, sJ)
	a = m.M
	b = m.StepsLeft
	sK = *(*int64)(unsafe.Add(a, uint32(c)+248))
	sL = *(*int64)(unsafe.Add(a, uint32(c)+240))
	h = sL
	i = sK
	goto b
fe:
	iA = e >> 31
	iB = e ^ iA - iA
	mu = 0
	iC = base.I32_clz(iB)
	m.StepsLeft = b - 1
	Fn26312(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
	a = m.M
	b = m.StepsLeft
	sw = *(*int64)(unsafe.Add(a, uint32(br)+8))
	if e < 0 {
		goto fk
	}
	mv = mu
fl:
	sx = *(*int64)(unsafe.Add(a, uint32(br)))
	mw = sw ^ 281474976710656 + base.I64_extend_i32_u(16414-iC)<<48 | mv
	mx = sx
	goto ff
fk:
	mv = int64(-9223372036854775807 - 1)
	goto fl
fg:
	iE = base.I32_clz(ew)
	m.StepsLeft = b - 1
	Fn26312(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
	a = m.M
	b = m.StepsLeft
	sy = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	sz = *(*int64)(unsafe.Add(a, uint32(bs)))
	my = sy ^ 281474976710656 + base.I64_extend_i32_u(16414-iE)<<48
	mz = sz
	goto fh
fi:
	iG = cu >> 31
	iH = cu ^ iG - iG
	mA = 0
	iI = base.I32_clz(iH)
	m.StepsLeft = b - 1
	Fn26312(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
	a = m.M
	b = m.StepsLeft
	sE = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	if cu < 0 {
		goto fm
	}
	mB = mA
fn:
	sF = *(*int64)(unsafe.Add(a, uint32(bt)))
	mC = sE ^ 281474976710656 + base.I64_extend_i32_u(16414-iI)<<48 | mB
	mD = sF
	goto fj
fm:
	mB = int64(-9223372036854775807 - 1)
	goto fn
d1:
	iK = base.B2i32(iJ <= 30)
	goto d2
d3:
	iM = e >> 31
	iN = e ^ iM - iM
	mE = 0
	iO = base.I32_clz(iN)
	m.StepsLeft = b - 1
	Fn26312(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
	a = m.M
	b = m.StepsLeft
	sM = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	if e < 0 {
		goto fo
	}
	mF = mE
fp:
	sN = *(*int64)(unsafe.Add(a, uint32(bu)))
	mG = sM ^ 281474976710656 + base.I64_extend_i32_u(16414-iO)<<48 | mF
	mH = sN
	goto d4
fo:
	mF = int64(-9223372036854775807 - 1)
	goto fp
d5:
	iQ = base.I32_clz(cv)
	m.StepsLeft = b - 1
	Fn26312(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
	a = m.M
	b = m.StepsLeft
	sO = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	sP = *(*int64)(unsafe.Add(a, uint32(bv)))
	mI = sO ^ 281474976710656 + base.I64_extend_i32_u(16414-iQ)<<48
	mJ = sP
	goto d6
d7:
	iS = cw >> 31
	iT = cw ^ iS - iS
	mK = 0
	iU = base.I32_clz(iT)
	m.StepsLeft = b - 1
	Fn26312(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
	a = m.M
	b = m.StepsLeft
	sU = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	if cw < 0 {
		goto fq
	}
	mL = mK
fr:
	sV = *(*int64)(unsafe.Add(a, uint32(bw)))
	mM = sU ^ 281474976710656 + base.I64_extend_i32_u(16414-iU)<<48 | mL
	mN = sV
	goto d8
fq:
	mL = int64(-9223372036854775807 - 1)
	goto fr
eJ:
	i5 = aC
	i6 = 0
	i7 = Q
	goto eS
eK:
	ez = ey + 9
	goto eL
eM:
	iY = 0
	eE = iY
	eF = iY
	eG = Q
	goto ah
eO:
	cA = (cz + 1) & 2047
	goto eP
eQ:
	cB = eC - 9
	goto eR
fs:
	g = cC
	jl = aD
	jm = bx
	jn = eH
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c + 896
	bz = 2047
	aF = 2
	jo = 1
	jp = (g-jo)&bz<<(uint(aF)%32) + by
	eK = (g + jo) & bz
	t = jl
	H = jm
	ah = jn
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = t & 2047
	if g != jq {
		goto fu
	}
	if H == 36 {
		jH = t
		jI = ah
		goto aj
	}
g:
	if 45 < H {
		goto fv
	}
	ai = 1
fw:
	if g != t {
		goto fx
	}
	jD = base.B2i32(H == 36)
	cH = ai + ah
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(g) < 2048) == 0 {
		goto fz
	}
	if H == 36 {
		goto fA
	}
h:
	cH = ai + cH
	goto fy
ak:
	goto fs
eV:
	if bx != 36 {
		goto ak
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c+896+aD<<2)))
	if 10384592 < uint32(p8) {
		goto ak
	}
	goto eW
eY:
	fy = c9
	cD = 0
	goto eZ
e0:
	jd = aE
	goto e1
e2:
	je = G
	goto e3
e4:
	jf = G
	goto e5
e6:
	jh = c + 896
	ji = 2
	jj = jh + (G+2046)&2047<<(uint(ji)%32)
	p9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	qa = *(*int32)(unsafe.Add(a, uint32(eI<<(uint(ji)%32)+jh)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = p9 | qa
	jk = eI
	goto e7
o:
	jL = c + 880
	qf = m.G0
	bC = qf - 16
	m.G0 = bC
	if aH != 0 {
		goto fB
	}
	mQ = 0
	mR = 0
fC:
	*(*int64)(unsafe.Add(a, uint32(jL))) = mR
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = mQ
	m.G0 = bC + 16
	s5 = *(*int64)(unsafe.Add(a, uint32(c)+888))
	s6 = *(*int64)(unsafe.Add(a, uint32(c)+880))
	jN = (u + 1) & 2047
	if bB == jN {
		goto fD
	}
	eQ = bB
fE:
	jQ = c + 864
	eR = *(*int32)(unsafe.Add(a, uint32(c+896+jN<<2)))
	qg = m.G0
	bD = qg - 16
	m.G0 = bD
	if eR != 0 {
		goto fF
	}
	mS = 0
	mT = 0
fG:
	*(*int64)(unsafe.Add(a, uint32(jQ))) = mT
	*(*int64)(unsafe.Add(a, uint32(jQ)+8)) = mS
	m.G0 = bD + 16
	m.StepsLeft = b - 1
	Fn26309(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn26301(m, c+832, s9, ta, tb, tc)
	a = m.M
	b = m.StepsLeft
	td = *(*int64)(unsafe.Add(a, uint32(c)+840))
	te = *(*int64)(unsafe.Add(a, uint32(c)+832))
	jS = (u + 2) & 2047
	if eQ == jS {
		goto fH
	}
	eS = eQ
fI:
	jU = c + 816
	eT = *(*int32)(unsafe.Add(a, uint32(c+896+jS<<2)))
	qh = m.G0
	bE = qh - 16
	m.G0 = bE
	if eT != 0 {
		goto fJ
	}
	mU = 0
	mV = 0
fK:
	*(*int64)(unsafe.Add(a, uint32(jU))) = mV
	*(*int64)(unsafe.Add(a, uint32(jU)+8)) = mU
	m.G0 = bE + 16
	m.StepsLeft = b - 1
	Fn26309(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn26301(m, c+784, th, ti, tj, tk)
	a = m.M
	b = m.StepsLeft
	tl = *(*int64)(unsafe.Add(a, uint32(c)+792))
	tm = *(*int64)(unsafe.Add(a, uint32(c)+784))
	jW = (u + 3) & 2047
	if eS == jW {
		goto fL
	}
	cI = eS
fM:
	jY = c + 768
	eU = *(*int32)(unsafe.Add(a, uint32(c+896+jW<<2)))
	qi = m.G0
	bF = qi - 16
	m.G0 = bF
	if eU != 0 {
		goto fN
	}
	mW = 0
	mX = 0
fO:
	*(*int64)(unsafe.Add(a, uint32(jY))) = mX
	*(*int64)(unsafe.Add(a, uint32(jY)+8)) = mW
	m.G0 = bF + 16
	fz = 0
	m.StepsLeft = b - 1
	Fn26309(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn26301(m, c+736, tp, tq, tr, ts)
	a = m.M
	b = m.StepsLeft
	j0 = c + 720
	qj = m.G0
	bG = qj - 16
	m.G0 = bG
	if e != 0 {
		goto fP
	}
	m0 = fz
	m1 = 0
fQ:
	*(*int64)(unsafe.Add(a, uint32(j0))) = m1
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = m0
	m.G0 = bG + 16
	tv = *(*int64)(unsafe.Add(a, uint32(c)+736))
	tw = *(*int64)(unsafe.Add(a, uint32(c)+744))
	tx = *(*int64)(unsafe.Add(a, uint32(c)+720))
	ty = *(*int64)(unsafe.Add(a, uint32(c)+728))
	m.StepsLeft = b - 1
	Fn26309(m, c+704, tv, tw, tx, ty)
	a = m.M
	b = m.StepsLeft
	da = *(*int64)(unsafe.Add(a, uint32(c)+712))
	fA = *(*int64)(unsafe.Add(a, uint32(c)+704))
	j4 = aI + 113
	bH = j4 - O
	j5 = 0
	if j5 < bH {
		goto fR
	}
	j6 = j5
fS:
	qk = base.B2i32(bH < B)
	if bH < B {
		goto fT
	}
	R = B
fU:
	if 112 < uint32(R) {
		goto fV
	}
	j7 = c + 688
	fV = float64(1)
	y = 225 - R
	if 1024 <= y {
		goto fW
	}
	if -1023 < y {
		b9 = fV
		bI = y
		goto p
	}
	nC = base.F64_mul(fV, float64(2.004168360008973e-292))
	if 4294965304 < uint32(y) {
		goto fX
	}
	ka = -2960
	if uint32(y) <= uint32(ka) {
		goto fY
	}
	kb = y
fZ:
	b9 = base.F64_mul(nC, float64(2.004168360008973e-292))
	bI = kb + 1938
p:
	m2 = 0
	ql = m.G0
	bJ = ql - 16
	m.G0 = bJ
	fB = base.I64_reinterpret_f64(base.F64_mul(b9, base.F64_reinterpret_i64(base.I64_extend_i32_u(bI+1023)<<52)))
	ao = fB & 4503599627370495
	fC = int64(uint64(fB)>>52) & 2047
	if base.B2i32(fC == m2) == 0 {
		goto f0
	}
	if ao == 0 {
		goto f1
	}
	kc = base.I32_wrap_i64(base.I64_clz(ao))
	m.StepsLeft = b - 1
	Fn26312(m, bJ, ao, 0, kc+49)
	a = m.M
	b = m.StepsLeft
	tz = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	tA = *(*int64)(unsafe.Add(a, uint32(bJ)))
	db = base.I64_extend_i32_u(15372 - kc)
	dc = tz ^ 281474976710656
	dd = tA
H:
	*(*int64)(unsafe.Add(a, uint32(j7))) = dd
	*(*int64)(unsafe.Add(a, uint32(j7)+8)) = fB&int64(-9223372036854775807-1) | db<<48 | dc
	m.G0 = bJ + 16
	kd = c + 672
	fW = float64(1)
	z = 113 - R
	if 1024 <= z {
		goto f2
	}
	if -1023 < z {
		ca = fW
		bK = z
		goto q
	}
	nE = base.F64_mul(fW, float64(2.004168360008973e-292))
	if 4294965304 < uint32(z) {
		goto f3
	}
	kg = -2960
	if uint32(z) <= uint32(kg) {
		goto f4
	}
	kh = z
f5:
	ca = base.F64_mul(nE, float64(2.004168360008973e-292))
	bK = kh + 1938
q:
	m4 = 0
	qm = m.G0
	bL = qm - 16
	m.G0 = bL
	fD = base.I64_reinterpret_f64(base.F64_mul(ca, base.F64_reinterpret_i64(base.I64_extend_i32_u(bK+1023)<<52)))
	ap = fD & 4503599627370495
	fE = int64(uint64(fD)>>52) & 2047
	if base.B2i32(fE == m4) == 0 {
		goto f6
	}
	if ap == 0 {
		goto f7
	}
	ki = base.I32_wrap_i64(base.I64_clz(ap))
	m.StepsLeft = b - 1
	Fn26312(m, bL, ap, 0, ki+49)
	a = m.M
	b = m.StepsLeft
	tB = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	tC = *(*int64)(unsafe.Add(a, uint32(bL)))
	de = base.I64_extend_i32_u(15372 - ki)
	df = tB ^ 281474976710656
	dg = tC
I:
	*(*int64)(unsafe.Add(a, uint32(kd))) = dg
	*(*int64)(unsafe.Add(a, uint32(kd)+8)) = fD&int64(-9223372036854775807-1) | de<<48 | df
	m.G0 = bL + 16
	tD = *(*int64)(unsafe.Add(a, uint32(c)+672))
	tE = *(*int64)(unsafe.Add(a, uint32(c)+680))
	m.StepsLeft = b - 1
	Fn26191(m, c+656, fA, da, tD, tE)
	a = m.M
	b = m.StepsLeft
	kj = c + 640
	m6 = *(*int64)(unsafe.Add(a, uint32(c)+656))
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+664))
	qn = m.G0
	kk = 16
	bM = qn - kk
	m.G0 = bM
	m.StepsLeft = b - 1
	Fn26301(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	tF = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	tG = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(kj))) = tG
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = tF
	m.G0 = bM + kk
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+688))
	tH = *(*int64)(unsafe.Add(a, uint32(c)+696))
	m9 = tH&9223372036854775807 | da&int64(-9223372036854775807-1)
	tI = *(*int64)(unsafe.Add(a, uint32(c)+640))
	tJ = *(*int64)(unsafe.Add(a, uint32(c)+648))
	m.StepsLeft = b - 1
	Fn26301(m, c+624, m8, m9, tI, tJ)
	a = m.M
	b = m.StepsLeft
	tK = *(*int64)(unsafe.Add(a, uint32(c)+632))
	tL = *(*int64)(unsafe.Add(a, uint32(c)+624))
	aq = m6
	ar = m7
	na = tK
	nb = tL
	nc = m9
	nd = m8
f8:
	kl = (u + 4) & 2047
	if cI != kl {
		goto f9
	}
	Y = aq
	E = ar
ga:
	m.StepsLeft = b - 1
	Fn26301(m, c+448, nb, na, Y, E)
	a = m.M
	b = m.StepsLeft
	ky = c + 432
	uc = *(*int64)(unsafe.Add(a, uint32(c)+448))
	ud = *(*int64)(unsafe.Add(a, uint32(c)+456))
	qt = m.G0
	kz = 16
	bR = qt - kz
	m.G0 = bR
	m.StepsLeft = b - 1
	Fn26301(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	ue = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	uf = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(ky))) = uf
	*(*int64)(unsafe.Add(a, uint32(ky)+8)) = ue
	m.G0 = bR + kz
	dt = *(*int64)(unsafe.Add(a, uint32(c)+440))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+432))
	if j4&2147483647 <= a9-2 {
		p = aI
		b4 = dt
		b5 = Z
		goto al
	}
	o = 0
	m.StepsLeft = b - 1
	Fn26309(m, c+416, Z, dt, o, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	fO = E & 9223372036854775807
	ns = 9223090561878065152
	if fO == ns {
		goto gb
	}
	kA = base.B2i32(uint64(ns) < uint64(fO))
gc:
	if kA != 0 {
		kD = 1
		goto gd
	}
	if Y|o|(fO|0) == 0 {
		goto ge
	}
	if 0 <= E&o {
		goto gf
	}
	if E == o {
		goto gg
	}
	kC = base.B2i32(o < E)
gh:
	if kC != 0 {
		goto gi
	}
	kD = base.B2i32(Y^o|(E^o) != 0)
gd:
	bS = kD
r:
	nt = 9223372036854775807
	aa = dt & nt
	aw = 4643211215818981376
	eW = -1
	fP = aa & nt
	nu = 9223090561878065152
	if fP == nu {
		goto gj
	}
	kE = base.B2i32(uint64(nu) < uint64(fP))
gk:
	if kE != 0 {
		cJ = eW
		goto J
	}
	if Z|(fP|4643211215818981376) == 0 {
		goto gl
	}
	if 0 <= aa&aw {
		goto gm
	}
	if aa == aw {
		goto gn
	}
	kF = base.B2i32(aw < aa)
gp:
	if kF != 0 {
		cJ = eW
		goto J
	}
	cJ = base.B2i32(Z|(aa^aw) != 0)
J:
	aK = cJ
am:
	ug = *(*int64)(unsafe.Add(a, uint32(c)+424))
	qu = base.B2i32(0 <= aK)
	if 0 <= aK {
		goto gq
	}
	fQ = dt
gr:
	uh = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if 0 <= aK {
		goto gs
	}
	fR = Z
gt:
	eX = 0
	eY = qu + aI
	if base.B2i32(qk&(base.B2i32(R != bH)|base.B2i32(aK < eX))&base.B2i32(bS != eX) == eX)&base.B2i32(eY+110 <= a9) != 0 {
		p = eY
		b4 = fQ
		b5 = fR
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 68
	p = eY
	b4 = fQ
	b5 = fR
al:
	kG = c + 400
	qv = m.G0
	k = qv - 80
	m.G0 = k
	if 16384 <= p {
		goto gu
	}
	if -16383 < p {
		b6 = b5
		b7 = b4
		bT = p
		goto s
	}
	m.StepsLeft = b - 1
	Fn26309(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn26309(m, k+48, ny, nx, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	kJ = -48920
	if uint32(p) <= uint32(kJ) {
		goto gw
	}
	kK = p
gx:
	uk = *(*int64)(unsafe.Add(a, uint32(k)+56))
	ul = *(*int64)(unsafe.Add(a, uint32(k)+48))
	b6 = ul
	b7 = uk
	bT = kK + 32538
s:
	m.StepsLeft = b - 1
	Fn26309(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
	a = m.M
	b = m.StepsLeft
	um = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = um
	un = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = un
	m.G0 = k + 80
	uo = *(*int64)(unsafe.Add(a, uint32(c)+408))
	up = *(*int64)(unsafe.Add(a, uint32(c)+400))
	h = up
	i = uo
	goto b
aj:
	jJ = (g + 1) & 2047
	jK = 2
	*(*int32)(unsafe.Add(a, uint32(jJ<<(uint(jK)%32)+c+892))) = 0
	qe = *(*int32)(unsafe.Add(a, uint32(c+896+g<<(uint(jK)%32))))
	aH = qe
	bB = jJ
	u = jH
	aI = jI
	goto o
fu:
	cE = c + 896
	eL = *(*int32)(unsafe.Add(a, uint32(cE+jq<<2)))
	if uint32(eL) < 10384593 {
		goto c
	}
	if eL != 10384593 {
		goto g
	}
	jr = (t + 1) & 2047
	if jr == g {
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(jr<<2+cE)))
	if uint32(js) < 717069655 {
		goto c
	}
	if js != 717069655 {
		goto g
	}
	jt = (t + 2) & 2047
	if jt == g {
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(jt<<2+cE)))
	if uint32(ju) < 257060992 {
		goto c
	}
	if ju != 257060992 {
		goto g
	}
	jv = (t + 3) & 2047
	if jv == g {
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(jv<<2+cE)))
	if base.B2i32(H != 36)|base.B2i32(658440191 < uint32(qb)) != 0 {
		goto g
	}
	aH = 10384593
	bB = g
	u = t
	aI = ah
	goto o
c:
	if H != 36 {
		goto g
	}
	aH = eL
	bB = g
	u = t
	aI = ah
	goto o
fv:
	ai = 9
	goto fw
gy:
	if eK != aG {
		goto gz
	}
	qc = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = qc | 1
	t = aG
	H = bA
	ah = eM
	goto ai
fx:
	eM = ai + ah
	jw = -1
	cF = t
	jx = 0
	cG = t
	eN = H
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = c + 896 + cF<<2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = jx + int32(uint32(jz)>>(uint(ai)%32))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA
	jB = base.B2i32(jA == 0) & base.B2i32(cF == cG)
	if jB != 0 {
		goto gB
	}
	aG = cG
gC:
	if jB != 0 {
		goto gD
	}
	bA = eN
gE:
	eO = jz & int32(int64(jw<<(uint(ai)%32))^int64(jw)) * int32(base.Ui32(int32(1000000000))>>(uint(ai)%32))
	jC = (cF + 1) & 2047
	if jC != g {
		cF = jC
		jx = eO
		cG = aG
		eN = bA
		goto gA
	}
	if eO != 0 {
		goto gy
	}
	t = aG
	H = bA
	ah = eM
	goto ai
gB:
	aG = (cG + 1) & 2047
	goto gC
gD:
	bA = eN - 9
	goto gE
gz:
	*(*int32)(unsafe.Add(a, uint32(c+896+g<<2))) = eO
	g = eK
	jl = aG
	jm = bA
	jn = eM
	goto ft
fA:
	jH = g
	jI = cH
	goto aj
fz:
	eP = *(*int32)(unsafe.Add(a, uint32(by+g&bz<<(uint(aF)%32))))
	if uint32(eP) < 10384593 {
		goto K
	}
	if eP != 10384593 {
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(eK<<(uint(aF)%32)+by)))
	if uint32(jE) < 717069655 {
		goto K
	}
	if jE != 717069655 {
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32((g+aF)&bz<<(uint(aF)%32)+by)))
	if uint32(jF) < 257060992 {
		goto K
	}
	if jF != 257060992 {
		goto h
	}
	qd = *(*int32)(unsafe.Add(a, uint32((g+3)&bz<<(uint(aF)%32)+by)))
	if base.B2i32(jD == 0)|base.B2i32(658440191 < uint32(qd)) != 0 {
		goto h
	}
	jG = 10384593
gF:
	aH = jG
	bB = g
	u = g
	aI = cH
	goto o
K:
	if jD == 0 {
		goto h
	}
	jG = eP
	goto gF
fB:
	jM = base.I32_clz(aH)
	m.StepsLeft = b - 1
	Fn26312(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
	a = m.M
	b = m.StepsLeft
	s3 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	s4 = *(*int64)(unsafe.Add(a, uint32(bC)))
	mQ = s3 ^ 281474976710656 + base.I64_extend_i32_u(16414-jM)<<48
	mR = s4
	goto fC
fD:
	jO = 2
	jP = (u + jO) & 2047
	*(*int32)(unsafe.Add(a, uint32(jP<<(uint(jO)%32)+c+892))) = 0
	eQ = jP
	goto fE
fF:
	jR = base.I32_clz(eR)
	m.StepsLeft = b - 1
	Fn26312(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
	a = m.M
	b = m.StepsLeft
	s7 = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	s8 = *(*int64)(unsafe.Add(a, uint32(bD)))
	mS = s7 ^ 281474976710656 + base.I64_extend_i32_u(16414-jR)<<48
	mT = s8
	goto fG
fH:
	jT = (u + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(jT<<2+c+892))) = 0
	eS = jT
	goto fI
fJ:
	jV = base.I32_clz(eT)
	m.StepsLeft = b - 1
	Fn26312(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
	a = m.M
	b = m.StepsLeft
	tf = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	tg = *(*int64)(unsafe.Add(a, uint32(bE)))
	mU = tf ^ 281474976710656 + base.I64_extend_i32_u(16414-jV)<<48
	mV = tg
	goto fK
fL:
	jX = (u + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(jX<<2+c+892))) = 0
	cI = jX
	goto fM
fN:
	jZ = base.I32_clz(eU)
	m.StepsLeft = b - 1
	Fn26312(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
	a = m.M
	b = m.StepsLeft
	tn = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	to = *(*int64)(unsafe.Add(a, uint32(bF)))
	mW = tn ^ 281474976710656 + base.I64_extend_i32_u(16414-jZ)<<48
	mX = to
	goto fO
fP:
	j1 = e >> 31
	j2 = e ^ j1 - j1
	mY = 0
	j3 = base.I32_clz(j2)
	m.StepsLeft = b - 1
	Fn26312(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
	a = m.M
	b = m.StepsLeft
	tt = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	if e < 0 {
		goto gG
	}
	mZ = mY
gH:
	tu = *(*int64)(unsafe.Add(a, uint32(bG)))
	m0 = tt ^ 281474976710656 + base.I64_extend_i32_u(16414-j3)<<48 | mZ
	m1 = tu
	goto fQ
gG:
	mZ = int64(-9223372036854775807 - 1)
	goto gH
fR:
	j6 = bH
	goto fS
fT:
	R = j6
	goto fU
fV:
	aq = fz
	ar = 0
	na = da
	nb = fA
	nc = f
	nd = f
	goto f8
fW:
	nB = base.F64_mul(fV, float64(8.98846567431158e+307))
	if uint32(y) < 2047 {
		goto gI
	}
	j8 = 3069
	if uint32(j8) <= uint32(y) {
		goto gJ
	}
	j9 = y
gK:
	b9 = base.F64_mul(nB, float64(8.98846567431158e+307))
	bI = j9 - 2046
	goto p
gI:
	b9 = nB
	bI = y - 1023
	goto p
gJ:
	j9 = j8
	goto gK
fX:
	b9 = nC
	bI = y + 969
	goto p
fY:
	kb = ka
	goto fZ
f0:
	if fC == 2047 {
		db = 32767
		dc = int64(uint64(ao) >> 4)
		dd = ao << 60
		goto H
	}
	db = fC + 15360
	dc = int64(uint64(ao) >> 4)
	dd = ao << 60
	goto H
f1:
	m3 = 0
	db = m3
	dc = m2
	dd = m3
	goto H
f2:
	nD = base.F64_mul(fW, float64(8.98846567431158e+307))
	if uint32(z) < 2047 {
		goto gL
	}
	ke = 3069
	if uint32(ke) <= uint32(z) {
		goto gM
	}
	kf = z
gN:
	ca = base.F64_mul(nD, float64(8.98846567431158e+307))
	bK = kf - 2046
	goto q
gL:
	ca = nD
	bK = z - 1023
	goto q
gM:
	kf = ke
	goto gN
f3:
	ca = nE
	bK = z + 969
	goto q
f4:
	kh = kg
	goto f5
f6:
	if fE == 2047 {
		de = 32767
		df = int64(uint64(ap) >> 4)
		dg = ap << 60
		goto I
	}
	de = fE + 15360
	df = int64(uint64(ap) >> 4)
	dg = ap << 60
	goto I
f7:
	m5 = 0
	de = m5
	df = m4
	dg = m5
	goto I
f9:
	eV = *(*int32)(unsafe.Add(a, uint32(c+896+kl<<2)))
	if uint32(eV) <= 499999999 {
		goto gO
	}
	if eV != 500000000 {
		goto gP
	}
	nF = base.F64_convert_i32_s(e)
	if cI == (u+5)&2047 {
		goto gQ
	}
	ks = c + 576
	nk = 0
	qr = m.G0
	bQ = qr - 16
	m.G0 = bQ
	fL = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.75)))
	av = fL & 4503599627370495
	fM = int64(uint64(fL)>>52) & 2047
	if base.B2i32(fM == nk) == 0 {
		goto gR
	}
	if av == 0 {
		goto gS
	}
	kt = base.I32_wrap_i64(base.I64_clz(av))
	m.StepsLeft = b - 1
	Fn26312(m, bQ, av, 0, kt+49)
	a = m.M
	b = m.StepsLeft
	t4 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	t5 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	dq = base.I64_extend_i32_u(15372 - kt)
	dr = t4 ^ 281474976710656
	ds = t5
L:
	*(*int64)(unsafe.Add(a, uint32(ks))) = ds
	*(*int64)(unsafe.Add(a, uint32(ks)+8)) = fL&int64(-9223372036854775807-1) | dq<<48 | dr
	m.G0 = bQ + 16
	t6 = *(*int64)(unsafe.Add(a, uint32(c)+576))
	t7 = *(*int64)(unsafe.Add(a, uint32(c)+584))
	m.StepsLeft = b - 1
	Fn26301(m, c+560, aq, ar, t6, t7)
	a = m.M
	b = m.StepsLeft
	t8 = *(*int64)(unsafe.Add(a, uint32(c)+568))
	t9 = *(*int64)(unsafe.Add(a, uint32(c)+560))
	V = t9
	W = t8
t:
	l = 0
	nm = 4611404543450677248
	m.StepsLeft = b - 1
	Fn26191(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26301(m, c+464, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	ua = *(*int64)(unsafe.Add(a, uint32(c)+472))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+480))
	X = *(*int64)(unsafe.Add(a, uint32(c)+488))
	fN = X & 9223372036854775807
	nn = 9223090561878065152
	if fN == nn {
		goto gT
	}
	ku = base.B2i32(uint64(nn) < uint64(fN))
gU:
	if ku != 0 {
		kx = 1
		goto gV
	}
	if aN|l|(fN|0) == 0 {
		goto gW
	}
	if 0 <= X&l {
		goto gX
	}
	if X == l {
		goto gY
	}
	kw = base.B2i32(l < X)
gZ:
	if kw != 0 {
		goto g0
	}
	kx = base.B2i32(aN^l|(X^l) != 0)
gV:
	aJ = kx
u:
	if aJ != 0 {
		goto g1
	}
	no = ua
g2:
	qs = base.B2i32(111 < uint32(R))
	if 111 < uint32(R) {
		goto g3
	}
	np = no
g4:
	ub = *(*int64)(unsafe.Add(a, uint32(c)+464))
	if aJ != 0 {
		goto g5
	}
	nq = ub
g6:
	if 111 < uint32(R) {
		goto g7
	}
	nr = nq
g8:
	Y = nr
	E = np
	goto ga
gO:
	if base.B2i32(eV == 0)&base.B2i32((u+5)&2047 == cI) != 0 {
		V = aq
		W = ar
		goto t
	}
	km = c + 512
	ne = 0
	qo = m.G0
	bN = qo - 16
	m.G0 = bN
	fF = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.25)))
	as = fF & 4503599627370495
	fG = int64(uint64(fF)>>52) & 2047
	if base.B2i32(fG == ne) == 0 {
		goto g9
	}
	if as == 0 {
		goto ha
	}
	kn = base.I32_wrap_i64(base.I64_clz(as))
	m.StepsLeft = b - 1
	Fn26312(m, bN, as, 0, kn+49)
	a = m.M
	b = m.StepsLeft
	tM = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	tN = *(*int64)(unsafe.Add(a, uint32(bN)))
	dh = base.I64_extend_i32_u(15372 - kn)
	di = tM ^ 281474976710656
	dj = tN
M:
	*(*int64)(unsafe.Add(a, uint32(km))) = dj
	*(*int64)(unsafe.Add(a, uint32(km)+8)) = fF&int64(-9223372036854775807-1) | dh<<48 | di
	m.G0 = bN + 16
	tO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	tP = *(*int64)(unsafe.Add(a, uint32(c)+520))
	m.StepsLeft = b - 1
	Fn26301(m, c+496, aq, ar, tO, tP)
	a = m.M
	b = m.StepsLeft
	tQ = *(*int64)(unsafe.Add(a, uint32(c)+504))
	tR = *(*int64)(unsafe.Add(a, uint32(c)+496))
	V = tR
	W = tQ
	goto t
g9:
	if fG == 2047 {
		dh = 32767
		di = int64(uint64(as) >> 4)
		dj = as << 60
		goto M
	}
	dh = fG + 15360
	di = int64(uint64(as) >> 4)
	dj = as << 60
	goto M
ha:
	nf = 0
	dh = nf
	di = ne
	dj = nf
	goto M
gP:
	ko = c + 608
	ng = 0
	qp = m.G0
	bO = qp - 16
	m.G0 = bO
	fH = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(e), float64(0.75)))
	at = fH & 4503599627370495
	fI = int64(uint64(fH)>>52) & 2047
	if base.B2i32(fI == ng) == 0 {
		goto hb
	}
	if at == 0 {
		goto hc
	}
	kp = base.I32_wrap_i64(base.I64_clz(at))
	m.StepsLeft = b - 1
	Fn26312(m, bO, at, 0, kp+49)
	a = m.M
	b = m.StepsLeft
	tS = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	tT = *(*int64)(unsafe.Add(a, uint32(bO)))
	dk = base.I64_extend_i32_u(15372 - kp)
	dl = tS ^ 281474976710656
	dm = tT
N:
	*(*int64)(unsafe.Add(a, uint32(ko))) = dm
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = fH&int64(-9223372036854775807-1) | dk<<48 | dl
	m.G0 = bO + 16
	tU = *(*int64)(unsafe.Add(a, uint32(c)+608))
	tV = *(*int64)(unsafe.Add(a, uint32(c)+616))
	m.StepsLeft = b - 1
	Fn26301(m, c+592, aq, ar, tU, tV)
	a = m.M
	b = m.StepsLeft
	tW = *(*int64)(unsafe.Add(a, uint32(c)+600))
	tX = *(*int64)(unsafe.Add(a, uint32(c)+592))
	V = tX
	W = tW
	goto t
hb:
	if fI == 2047 {
		dk = 32767
		dl = int64(uint64(at) >> 4)
		dm = at << 60
		goto N
	}
	dk = fI + 15360
	dl = int64(uint64(at) >> 4)
	dm = at << 60
	goto N
hc:
	nh = 0
	dk = nh
	dl = ng
	dm = nh
	goto N
gQ:
	kq = c + 544
	ni = 0
	qq = m.G0
	bP = qq - 16
	m.G0 = bP
	fJ = base.I64_reinterpret_f64(base.F64_mul(nF, float64(0.5)))
	au = fJ & 4503599627370495
	fK = int64(uint64(fJ)>>52) & 2047
	if base.B2i32(fK == ni) == 0 {
		goto hd
	}
	if au == 0 {
		goto he
	}
	kr = base.I32_wrap_i64(base.I64_clz(au))
	m.StepsLeft = b - 1
	Fn26312(m, bP, au, 0, kr+49)
	a = m.M
	b = m.StepsLeft
	tY = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	tZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	dn = base.I64_extend_i32_u(15372 - kr)
	do = tY ^ 281474976710656
	dp = tZ
O:
	*(*int64)(unsafe.Add(a, uint32(kq))) = dp
	*(*int64)(unsafe.Add(a, uint32(kq)+8)) = fJ&int64(-9223372036854775807-1) | dn<<48 | do
	m.G0 = bP + 16
	t0 = *(*int64)(unsafe.Add(a, uint32(c)+544))
	t1 = *(*int64)(unsafe.Add(a, uint32(c)+552))
	m.StepsLeft = b - 1
	Fn26301(m, c+528, aq, ar, t0, t1)
	a = m.M
	b = m.StepsLeft
	t2 = *(*int64)(unsafe.Add(a, uint32(c)+536))
	t3 = *(*int64)(unsafe.Add(a, uint32(c)+528))
	V = t3
	W = t2
	goto t
hd:
	if fK == 2047 {
		dn = 32767
		do = int64(uint64(au) >> 4)
		dp = au << 60
		goto O
	}
	dn = fK + 15360
	do = int64(uint64(au) >> 4)
	dp = au << 60
	goto O
he:
	nj = 0
	dn = nj
	do = ni
	dp = nj
	goto O
gR:
	if fM == 2047 {
		dq = 32767
		dr = int64(uint64(av) >> 4)
		ds = av << 60
		goto L
	}
	dq = fM + 15360
	dr = int64(uint64(av) >> 4)
	ds = av << 60
	goto L
gS:
	nl = 0
	dq = nl
	dr = nk
	ds = nl
	goto L
gT:
	ku = base.B2i32(aN != l)
	goto gU
gW:
	aJ = 0
	goto u
gX:
	if X == l {
		goto hf
	}
	kv = base.B2i32(X < l)
hg:
	if kv != 0 {
		goto hh
	}
	aJ = base.B2i32(aN^l|(X^l) != 0)
	goto u
hf:
	kv = base.B2i32(uint64(aN) < uint64(l))
	goto hg
hh:
	aJ = -1
	goto u
gY:
	kw = base.B2i32(uint64(l) < uint64(aN))
	goto gZ
g0:
	aJ = -1
	goto u
g1:
	no = W
	goto g2
g3:
	np = W
	goto g4
g5:
	nq = V
	goto g6
g7:
	nr = V
	goto g8
gb:
	kA = base.B2i32(Y != o)
	goto gc
ge:
	bS = 0
	goto r
gf:
	if E == o {
		goto hi
	}
	kB = base.B2i32(E < o)
hj:
	if kB != 0 {
		goto hk
	}
	bS = base.B2i32(Y^o|(E^o) != 0)
	goto r
hi:
	kB = base.B2i32(uint64(Y) < uint64(o))
	goto hj
hk:
	bS = -1
	goto r
gg:
	kC = base.B2i32(uint64(o) < uint64(Y))
	goto gh
gi:
	bS = -1
	goto r
gj:
	kE = base.B2i32(Z != 0)
	goto gk
gl:
	aK = 0
	goto am
gm:
	if base.B2i32(aa != aw)&base.B2i32(aa < aw) != 0 {
		cJ = eW
		goto J
	}
	aK = base.B2i32(Z|(aa^aw) != 0)
	goto am
gn:
	kF = base.B2i32(Z != 0)
	goto gp
gq:
	fQ = ug
	goto gr
gs:
	fR = uh
	goto gt
gu:
	m.StepsLeft = b - 1
	Fn26309(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn26309(m, k+16, nw, nv, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	kH = 49149
	if uint32(kH) <= uint32(p) {
		goto hm
	}
	kI = p
hn:
	ui = *(*int64)(unsafe.Add(a, uint32(k)+24))
	uj = *(*int64)(unsafe.Add(a, uint32(k)+16))
	b6 = uj
	b7 = ui
	bT = kI - 32766
	goto s
hl:
	b6 = nw
	b7 = nv
	bT = p - 16383
	goto s
hm:
	kI = kH
	goto hn
gv:
	b6 = ny
	b7 = nx
	bT = p + 16269
	goto s
gw:
	kK = kJ
	goto gx
aE:
	kM = kL
	goto aF
}
