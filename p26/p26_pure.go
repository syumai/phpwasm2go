//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p20"
	"math"
	"unsafe"
)

func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	nJ = Fn24409(m, l1)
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
	op = Fn24409(m, l1)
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
	ot = Fn24409(m, l1)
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
	ox = Fn24409(m, l1)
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
	nN = Fn24409(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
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
	pD = Fn24409(m, l1)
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
	pH = Fn24409(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 28
	fS = f
	goto v
as:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dx != nP {
		goto aX
	}
	m.StepsLeft = b - 1
	nR = Fn24409(m, l1)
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
	nV = Fn24409(m, l1)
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
	nZ = Fn24409(m, l1)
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
	n3 = Fn24409(m, l1)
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
	n7 = Fn24409(m, l1)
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
	ob = Fn24409(m, l1)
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
	of = Fn24409(m, l1)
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
	oC = Fn24409(m, l1)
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
	pz = Fn24409(m, l1)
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
	pv = Fn24409(m, l1)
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
	oL = Fn24409(m, l1)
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
	oQ = Fn24409(m, l1)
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
	pc = Fn24409(m, l1)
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
	o2 = Fn24409(m, l1)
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
	o6 = Fn24409(m, l1)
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
	oU = Fn24409(m, l1)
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
	oY = Fn24409(m, l1)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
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
	Fn24579(m, d+192, rH, rI, lU, lV)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int64)(unsafe.Add(a, uint32(d)+192))
	rK = *(*int64)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	Fn24579(m, d+176, rJ, rK, lU, lV)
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
	Fn24579(m, d+80, T, S, 0, 4611123068473966592)
	a = m.M
	b = m.StepsLeft
	qJ = *(*int64)(unsafe.Add(a, uint32(d)+80))
	qK = *(*int64)(unsafe.Add(a, uint32(d)+88))
	m.StepsLeft = b - 1
	Fn24571(m, d - -64, qJ, qK, I, J)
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
	Fn24579(m, d+32, T, S, 0, 4610278643543834624)
	a = m.M
	b = m.StepsLeft
	qD = *(*int64)(unsafe.Add(a, uint32(d)+48))
	qE = *(*int64)(unsafe.Add(a, uint32(d)+56))
	kX = *(*int64)(unsafe.Add(a, uint32(d)+32))
	kY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	Fn24579(m, d+16, qD, qE, kX, kY)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	qG = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn24571(m, d, qF, qG, I, J)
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
	Fn24582(m, aR, base.I64_extend_i32_u(gA), kT, gB+81)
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
	Fn24582(m, aS, aj, 0, gF+49)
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
	lb = Fn45(m, l1, l3)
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
	Fn24582(m, aT, ak, 0, gM+49)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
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
	Fn24579(m, d+144, q0, q1, lk, ll)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int64)(unsafe.Add(a, uint32(d)+144))
	q3 = *(*int64)(unsafe.Add(a, uint32(d)+152))
	m.StepsLeft = b - 1
	Fn24579(m, d+128, q2, q3, lk, ll)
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
	Fn24582(m, aU, base.I64_extend_i32_u(gP), lg, gQ+81)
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
	Fn24582(m, aY, am, 0, g8+49)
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
	Fn24579(m, d+304, fk, fj, rl, rm)
	a = m.M
	b = m.StepsLeft
	rn = *(*int64)(unsafe.Add(a, uint32(d)+304))
	ro = *(*int64)(unsafe.Add(a, uint32(d)+312))
	m.StepsLeft = b - 1
	Fn24571(m, d+272, rn, ro, fm, fl)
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
	Fn24579(m, d+288, fk, fj, lJ, lK)
	a = m.M
	b = m.StepsLeft
	rp = *(*int64)(unsafe.Add(a, uint32(d)+288))
	rq = *(*int64)(unsafe.Add(a, uint32(d)+296))
	rr = *(*int64)(unsafe.Add(a, uint32(d)+272))
	rs = *(*int64)(unsafe.Add(a, uint32(d)+280))
	m.StepsLeft = b - 1
	Fn24571(m, d+256, rp, rq, rr, rs)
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
	Fn24571(m, a2, rt, ru, fm, fl^int64(-9223372036854775807-1))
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
	Fn24579(m, j - -64, L, A, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	lO = *(*int64)(unsafe.Add(a, uint32(j)+72))
	lP = *(*int64)(unsafe.Add(a, uint32(j)+64))
	if 4294934644 < uint32(x) {
		goto dk
	}
	m.StepsLeft = b - 1
	Fn24579(m, j+48, lP, lO, 0, 32088147345014784)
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
	Fn24579(m, j, bW, bX, 0, base.I64_extend_i32_u(a4+16383)<<48)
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
	Fn24571(m, d+400, K, v, ln, -4611967493404098560)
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
	Fn24571(m, d+384, K, v, lp, lq)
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
	Fn24582(m, aW, base.I64_extend_i32_u(g1), lv, g2+81)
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
	Fn24582(m, aZ, base.I64_extend_i32_u(hb), lB, hc+81)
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
	Fn24582(m, a1, base.I64_extend_i32_u(d6), 0, 112-(hj^31))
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
	goto di
dj:
	m.StepsLeft = b - 1
	Fn24579(m, j+32, L, A, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	lM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	lN = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint32(x) < 32767 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn24579(m, j+16, lN, lM, 0, 9222809086901354496)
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
	Fn24582(m, a5, base.I64_extend_i32_u(hx), lQ, hy+81)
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
	Fn24579(m, c+352, sQ, sR, sS, sT)
	a = m.M
	b = m.StepsLeft
	iR = c + 336
	cw = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[1])))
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
	Fn24579(m, c+320, sW, sX, sY, sZ)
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
	pL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = pL | 1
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
	pO = Fn24409(m, l1)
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
	lZ = Fn45(m, l1, l3)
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
	Fn24582(m, bk, an, 0, hW+49)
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
	Fn24579(m, c+48, r0, r1, r2, r3)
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
	Fn24582(m, bl, base.I64_extend_i32_u(h0), l6, h1+81)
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
	Fn24582(m, bm, base.I64_extend_i32_u(bj), 0, 112-(h3^31))
	a = m.M
	b = m.StepsLeft
	rY = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	rZ = *(*int64)(unsafe.Add(a, uint32(bm)))
	ma = rY ^ 281474976710656 + base.I64_extend_i32_u(16414-h3)<<48
	mb = rZ
	goto ep
dV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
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
	Fn24579(m, c+112, r8, r9, mg, mh)
	a = m.M
	b = m.StepsLeft
	sa = *(*int64)(unsafe.Add(a, uint32(c)+112))
	sb = *(*int64)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn24579(m, c+96, sa, sb, mg, mh)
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
	Fn24582(m, bn, base.I64_extend_i32_u(h6), mc, h7+81)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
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
	Fn24579(m, c+160, sg, sh, mm, mn)
	a = m.M
	b = m.StepsLeft
	si = *(*int64)(unsafe.Add(a, uint32(c)+160))
	sj = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn24579(m, c+144, si, sj, mm, mn)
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
	Fn24582(m, bo, base.I64_extend_i32_u(ia), mi, ib+81)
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
	eA = *(*int32)(unsafe.Add(a, uint32((cx-ez)<<2)+uint32(_consts[3])))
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
	Fn24579(m, c+192, sq, sr, ss, st)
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
	Fn24582(m, bp, base.I64_extend_i32_u(iv), mo, iw+81)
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
	Fn24582(m, bq, base.I64_extend_i32_u(ev), 0, 112-(iy^31))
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
	Fn24579(m, c+272, sA, sB, sC, sD)
	a = m.M
	b = m.StepsLeft
	iF = c + 256
	cu = *(*int32)(unsafe.Add(a, uint32((8-Q)<<2)+uint32(_consts[4])))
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
	Fn24575(m, c+240, sG, sH, sI, sJ)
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
	Fn24582(m, br, base.I64_extend_i32_u(iB), mu, iC+81)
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
	Fn24582(m, bs, base.I64_extend_i32_u(ew), 0, 112-(iE^31))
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
	Fn24582(m, bt, base.I64_extend_i32_u(iH), mA, iI+81)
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
	Fn24582(m, bu, base.I64_extend_i32_u(iN), mE, iO+81)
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
	Fn24582(m, bv, base.I64_extend_i32_u(cv), 0, 112-(iQ^31))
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
	Fn24582(m, bw, base.I64_extend_i32_u(iT), mK, iU+81)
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
	Fn24579(m, c+848, s6, s5, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int64)(unsafe.Add(a, uint32(c)+848))
	ta = *(*int64)(unsafe.Add(a, uint32(c)+856))
	tb = *(*int64)(unsafe.Add(a, uint32(c)+864))
	tc = *(*int64)(unsafe.Add(a, uint32(c)+872))
	m.StepsLeft = b - 1
	Fn24571(m, c+832, s9, ta, tb, tc)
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
	Fn24579(m, c+800, te, td, 0, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	th = *(*int64)(unsafe.Add(a, uint32(c)+800))
	ti = *(*int64)(unsafe.Add(a, uint32(c)+808))
	tj = *(*int64)(unsafe.Add(a, uint32(c)+816))
	tk = *(*int64)(unsafe.Add(a, uint32(c)+824))
	m.StepsLeft = b - 1
	Fn24571(m, c+784, th, ti, tj, tk)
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
	Fn24579(m, c+752, tm, tl, fz, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	tp = *(*int64)(unsafe.Add(a, uint32(c)+752))
	tq = *(*int64)(unsafe.Add(a, uint32(c)+760))
	tr = *(*int64)(unsafe.Add(a, uint32(c)+768))
	ts = *(*int64)(unsafe.Add(a, uint32(c)+776))
	m.StepsLeft = b - 1
	Fn24571(m, c+736, tp, tq, tr, ts)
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
	Fn24579(m, c+704, tv, tw, tx, ty)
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
	Fn24582(m, bJ, ao, 0, kc+49)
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
	Fn24582(m, bL, ap, 0, ki+49)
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
	Fn24465(m, c+656, fA, da, tD, tE)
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
	Fn24571(m, bM, fA, da, m6, m7^int64(-9223372036854775807-1))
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
	Fn24571(m, c+624, m8, m9, tI, tJ)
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
	Fn24571(m, c+448, nb, na, Y, E)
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
	Fn24571(m, bR, uc, ud, nd, nc^int64(-9223372036854775807-1))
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
	Fn24579(m, c+416, Z, dt, o, 4611123068473966592)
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 68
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
	Fn24579(m, k - -64, b5, b4, 0, 32088147345014784)
	a = m.M
	b = m.StepsLeft
	nx = *(*int64)(unsafe.Add(a, uint32(k)+72))
	ny = *(*int64)(unsafe.Add(a, uint32(k)+64))
	if 4294934644 < uint32(p) {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn24579(m, k+48, ny, nx, 0, 32088147345014784)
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
	Fn24579(m, k, b6, b7, 0, base.I64_extend_i32_u(bT+16383)<<48)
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
	Fn24582(m, bC, base.I64_extend_i32_u(aH), 0, 112-(jM^31))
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
	Fn24582(m, bD, base.I64_extend_i32_u(eR), 0, 112-(jR^31))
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
	Fn24582(m, bE, base.I64_extend_i32_u(eT), 0, 112-(jV^31))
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
	Fn24582(m, bF, base.I64_extend_i32_u(eU), 0, 112-(jZ^31))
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
	Fn24582(m, bG, base.I64_extend_i32_u(j2), mY, j3+81)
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
	Fn24582(m, bQ, av, 0, kt+49)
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
	Fn24571(m, c+560, aq, ar, t6, t7)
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
	Fn24465(m, c+480, V, W, l, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24571(m, c+464, V, W, l, nm)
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
	Fn24582(m, bN, as, 0, kn+49)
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
	Fn24571(m, c+496, aq, ar, tO, tP)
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
	Fn24582(m, bO, at, 0, kp+49)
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
	Fn24571(m, c+592, aq, ar, tU, tV)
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
	Fn24582(m, bP, au, 0, kr+49)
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
	Fn24571(m, c+528, aq, ar, t0, t1)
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
	Fn24579(m, k+32, b5, b4, 0, 9222809086901354496)
	a = m.M
	b = m.StepsLeft
	nv = *(*int64)(unsafe.Add(a, uint32(k)+40))
	nw = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint32(p) < 32767 {
		goto hl
	}
	m.StepsLeft = b - 1
	Fn24579(m, k+16, nw, nv, 0, 9222809086901354496)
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
func Fn2887(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bx, f0, D, cZ, c0, f1, b2, f2, f3, c1, c2, f4, by, b3, f5, c3 int32
	var c4, f6, f7, c5, c6, c7, c8, c9, da, db, f8, f9, J, ga, dc, dd int32
	var de, df, gb, gc, dg, dh, gd, ge, di, n, b4, dj, j, dk, t, bz int32
	var ax, dl, bA, gf, gg, b5, dm, b6, b7, dn, do, bB, gh, gi, bC, dp int32
	var dq, gj, dr, bD, gk, gl, bE, ds, b8, gm, b9, dt, du, bF, gn, gp int32
	var bG, dv, dw, gq, ca, bH, dx, dy, bI, gr, gs, bJ, dz, dA, gt, dB int32
	var gu, dC, bK, gv, gw, bL, dD, dE, gx, dF, bM, gy, gz, bN, dG, dH int32
	var gA, dI, bO, gB, gC, bP, dJ, dK, dL, dM, dN, z, A, B, C, E int32
	var b, d, e, o, ay, dO, K, cb, dP, F, dQ, k, cc, L, gD, gE int32
	var dR, az, gF, gG, aA, gH, dS, gI, dT, dU, gJ, gK, bQ, bR, dV, gL int32
	var cd, dW, ce, N, gM, gN, dX, aB, gO, gP, aC, gQ, dY, gR, dZ, d0 int32
	var gS, gT, cf, O, gU, gV, d1, aD, gW, gX, aE, gY, d2, gZ, d3, d4 int32
	var g0, g1, cg, P, g2, g3, d5, aF, g4, g5, aG, g6, d6, g7, d7, d8 int32
	var g8, g9, ch, Q, ha, hb, d9, aH, hc, hd, aI, he, ea, hf, eb, ec int32
	var hg, hh, bS, ed, ci, cj, hi, ck, R, hj, hk, ee, aJ, hl, hm, aK int32
	var hn, ef, ho, eg, eh, hp, hq, cl, S, hr, hs, ei, aL, ht, hu, aM int32
	var hv, ej, hw, ek, el, hx, hy, bT, bU, em, cm, cn, hz, co, en, cp int32
	var T, hA, hB, eo, aN, hC, hD, aO, hE, ep, hF, eq, er, hG, hH, cq int32
	var cr, bV, bW, es, cs, U, hI, hJ, et, aP, hK, hL, aQ, hM, eu, hN int32
	var ev, ew, hO, hP, ex, hQ, ct, V, hR, hS, ey, aR, hT, hU, aS, hV int32
	var ez, hW, eA, eB, hX, hY, cu, W, hZ, h0, eC, aT, h1, h2, aU, h3 int32
	var eD, h4, eE, eF, h5, h6, cv, cw, h7, h8, cx, X, h9, ia, eG, aV int32
	var ib, ic, aW, id, eH, ie, eI, eJ, ig, ih, cy, Y, ii, ij, eK, aX int32
	var ik, il, aY, im, eL, in, eM, eN, io, ip, cz, eO, cA, Z, iq, ir int32
	var eP, aZ, is, it, a0, iu, eQ, iv, eR, eS, iw, ix, cB, aa, iy, iz int32
	var eT, a1, iA, iB, a2, iC, eU, iD, eV, eW, iE, iF, cC, ab, iG, iH int32
	var eX, a3, iI, iJ, a4, iK, eY, iL, eZ, e0, iM, iN, bX, e1, cD, e2 int32
	var e3, cE, ac, iO, iP, e4, a5, iQ, iR, a6, iS, e5, iT, e6, e7, iU int32
	var iV, cF, ad, iW, iX, e8, a7, iY, iZ, a8, i0, e9, i1, fa, fb, i2 int32
	var i3, cG, ae, i4, i5, fc, a9, i6, i7, ba, i8, fd, i9, fe, ff, ja int32
	var jb, bb, fg, cH, fh, fi, cI, af, jc, jd, fj, bc, je, jf, bd, jg int32
	var fk, jh, fl, fm, ji, jj, cJ, ag, jk, jl, fn, be, jm, jn, bf, jo int32
	var fo, jp, fp, fq, jq, jr, cK, fr, cL, ah, js, jt, fs, bg, ju, jv int32
	var bh, jw, ft, jx, fu, fv, jy, jz, cM, ai, jA, jB, fw, bi, jC, jD int32
	var bj, jE, fx, jF, fy, fz, jG, jH, cN, cO, jI, cP, aj, jJ, jK, fA int32
	var bk, jL, jM, bl, jN, fB, jO, fC, fD, jP, jQ, H, jR, jS, bm, jT int32
	var jU, ak, jV, jW, fE, fF, jX, jY, al, u, am, fG, jZ, bY, bZ, I int32
	var j0, j1, bn, j2, j3, an, j4, j5, fH, j6, j7, cQ, cR, j8, cS, ao int32
	var j9, ka, fI, bo, kb, kc, bp, kd, fJ, ke, fK, fL, kf, kg, cT, ap int32
	var kh, ki, fM, bq, kj, kk, br, kl, fN, km, fO, fP, kn, ko, aq, kp int32
	var kq, fQ, bs, kr, ks, bt, kt, fR, ku, fS, fT, kv, kw, b0, kx, ky int32
	var bu, kz, kA, ar, kB, kC, fU, fV, kD, kE, bv, kF, bw, v, w, x int32
	var y, l, f, g, h, i, G, as, at, au, av, aw, fW, p, q, r int32
	var s, cU, cV, cW, cX, b1, fX, fY, kG, fZ, cY int32
	bx = 0
	f0 = m.G0
	D = f0 - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bx
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cZ-3) <= 4294967293 {
		goto aC
	}
	b2 = l0 + 48
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f2 == 6 {
		goto aD
	}
	c1 = 1
	m.StepsLeft = c - 1
	c2 = Fn708(m, b2, c1)
	a = m.M
	c = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if c2 != 0 {
		by = c2
		goto n
	}
	c5 = c1
	c6 = b2
	c7 = 4
aE:
	c8 = 9
	c9 = c5
	da = c6
	db = c7
aF:
	m.StepsLeft = c - 1
	Fn691(m, c8, c9, 0, db, da)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cY = D
o:
	m.G0 = cY + 16
	m.StepsLeft = c
	return
p:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = di
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	t = dk
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = t + b4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if uint32(ax|32-123) <= 4294967269 {
		goto aH
	}
	if uint32(ax-97) < 26 {
		goto aI
	}
	b6 = ax
aJ:
	switch base.I32_extend8_s(b6) - 65 {
	case 0:
		goto aK
	default:
	case 4, 8, 14, 20:
		goto aL
	case 6, 10, 15:
		goto aM
	case 22:
		goto aN
	case 23:
		goto aO
	}
	z = t
	A = j
	B = n
	C = 0
f:
	E = z
	b = A
	d = B
	e = C
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = E + b4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	dO = 0
	if base.B2i32(ay == dO)|base.B2i32(uint32(dj) < uint32(e)) == dO {
		goto aQ
	}
	if d != e {
		goto aR
	}
	b0 = d + 1
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kx&64 != 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)))
	if ky != 1 {
		goto q
	}
	m.StepsLeft = c - 1
	bu = Fn5037(m, b, 1, b0, 24)
	a = m.M
	c = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = b0
	kA = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kA & -513
	bv = bu
j:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+e)+16)) = uint8(kF)
	b1 = bv
	fX = e
	fY = D
aS:
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(l1))) = b1
	kG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if kG&64 != 0 {
		goto aT
	}
	fZ = 262
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fZ
	cY = fY
	goto o
aV:
	dg = 1
	dh = J + dg
	m.StepsLeft = c - 1
	gd = Fn5032(m, dh&-8+24)
	a = m.M
	c = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	di = dh
	n = J
	b4 = dc
	dj = J - dg
	j = gd
	goto p
r:
	de = *(*int32)(unsafe.Add(a, uint32(by)+12))
	df = de + 1
	m.StepsLeft = c - 1
	gb = Fn5032(m, df&-8+24)
	a = m.M
	c = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	di = df
	n = de
	b4 = dd
	dj = -1
	j = gb
	goto p
s:
	if J < 0 {
		goto aW
	}
	dc = by + 16
	if J != 0 {
		goto aV
	}
	dd = dc
	goto r
aX:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	J = f9
	goto s
aC:
	c0 = 1
	m.StepsLeft = c - 1
	Fn690(m, c0, 2)
	a = m.M
	c = m.StepsLeft
	f1 = m.ExcPending
	if f1 == 0 {
		c8 = c0
		c9 = bx
		da = bx
		db = bx
		goto aF
	}
a:
	m.StepsLeft = c
	return
n:
	if cZ == 1 {
		goto aY
	}
	b3 = l0 - -64
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f5 == 4 {
		goto aZ
	}
	c4 = 2
	m.StepsLeft = c - 1
	f6 = Fn715(m, b3, D+12, c4)
	a = m.M
	c = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		goto aX
	}
	c5 = c4
	c6 = b3
	c7 = 0
	goto aE
aD:
	f3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	by = f3
	goto n
aY:
	dd = by + 16
	goto r
aZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c3
	J = c3
	goto s
aW:
	m.StepsLeft = c - 1
	Fn698(m, 2, 8972748, 0)
	a = m.M
	c = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cY = D
	goto o
aH:
	if ax != 0 {
		goto a0
	}
	if n != 0 {
		goto a1
	}
	dl = 1
	m.StepsLeft = c - 1
	bA = Fn5037(m, j, dl, dl, 24)
	a = m.M
	c = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4294967296
	gg = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gg & -513
	b5 = bA
a2:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(b5)+16)) = uint8(dm)
	b1 = b5
	fX = dm
	fY = D
	goto aS
a0:
	t = t + 1
	goto aG
a1:
	b5 = j
	goto a2
t:
	z = t + 1
	A = dL
	B = dM
	C = dN
	goto f
aL:
	if n == 0 {
		goto a3
	}
	bP = j
	dJ = n
a4:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = dK
	*(*uint8)(unsafe.Add(a, uint32(bP)+16)) = uint8(b6)
	dL = bP
	dM = dJ
	dN = dK
	goto t
aO:
	if n == 0 {
		goto a5
	}
	bN = j
	dG = n
a6:
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dH
	gA = 83
	*(*uint8)(unsafe.Add(a, uint32(bN)+16)) = uint8(gA)
	dL = bN
	dM = dG
	dN = dH
	goto t
aN:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(ca-97) < 26 {
		goto a7
	}
	bH = ca
a8:
	dx = bH & 255
	if dx != 72 {
		goto a9
	}
ba:
	if n == 0 {
		goto bb
	}
	bL = j
	dD = n
bc:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = dE
	gx = 87
	*(*uint8)(unsafe.Add(a, uint32(bL)+16)) = uint8(gx)
	z = t + 2
	A = bL
	B = dD
	C = dE
	goto f
aM:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b9-97) < 26 {
		goto bd
	}
	dt = b9
be:
	if dt != 78 {
		z = t
		A = j
		B = n
		C = 0
		goto f
	}
	if n == 0 {
		goto bf
	}
	bG = j
	dv = n
bg:
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dw
	gq = 78
	*(*uint8)(unsafe.Add(a, uint32(bG)+16)) = uint8(gq)
	z = t + 2
	A = bG
	B = dv
	C = dw
	goto f
aK:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if uint32(b7-97) < 26 {
		goto bh
	}
	dn = b7
bi:
	if dn == 69 {
		goto bj
	}
	if n == 0 {
		goto bk
	}
	bE = j
	ds = n
bl:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = b8
	gm = 65
	*(*uint8)(unsafe.Add(a, uint32(bE)+16)) = uint8(gm)
	z = t + b8
	A = bE
	B = ds
	C = b8
	goto f
aI:
	b6 = ax & 95
	goto aJ
bh:
	dn = b7 & 95
	goto bi
bj:
	if n == 0 {
		goto bm
	}
	bC = j
	dp = n
bn:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dq
	gj = 69
	*(*uint8)(unsafe.Add(a, uint32(bC)+16)) = uint8(gj)
	z = t + 2
	A = bC
	B = dp
	C = dq
	goto f
bm:
	do = 2
	m.StepsLeft = c - 1
	bB = Fn5037(m, j, 1, do, 24)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 8589934592
	gi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = gi & -513
	bC = bB
	dp = do
	goto bn
bk:
	dr = 2
	m.StepsLeft = c - 1
	bD = Fn5037(m, j, 1, dr, 24)
	a = m.M
	c = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 8589934592
	gl = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = gl & -513
	bE = bD
	ds = dr
	goto bl
bd:
	dt = b9 & 95
	goto be
bf:
	du = 2
	m.StepsLeft = c - 1
	bF = Fn5037(m, j, 1, du, 24)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 8589934592
	gp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = gp & -513
	bG = bF
	dv = du
	goto bg
a7:
	bH = ca & 95
	goto a8
a9:
	if dx == 82 {
		goto bo
	}
	dB = 0
	if 25 < uint32((bH|32-97)&255) {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bH&127)+uint32(_consts[5]))))
	if gu&1 == 0 {
		z = t
		A = j
		B = n
		C = dB
		goto f
	}
	goto ba
bo:
	if n == 0 {
		goto bp
	}
	bJ = j
	dz = n
bq:
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = dA
	gt = 82
	*(*uint8)(unsafe.Add(a, uint32(bJ)+16)) = uint8(gt)
	z = t + 2
	A = bJ
	B = dz
	C = dA
	goto f
bp:
	dy = 2
	m.StepsLeft = c - 1
	bI = Fn5037(m, j, 1, dy, 24)
	a = m.M
	c = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 8589934592
	gs = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = gs & -513
	bJ = bI
	dz = dy
	goto bq
bb:
	dC = 2
	m.StepsLeft = c - 1
	bK = Fn5037(m, j, 1, dC, 24)
	a = m.M
	c = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = 8589934592
	gw = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = gw & -513
	bL = bK
	dD = dC
	goto bc
a5:
	dF = 2
	m.StepsLeft = c - 1
	bM = Fn5037(m, j, 1, dF, 24)
	a = m.M
	c = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 8589934592
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gz & -513
	bN = bM
	dG = dF
	goto a6
a3:
	dI = 2
	m.StepsLeft = c - 1
	bO = Fn5037(m, j, 1, dI, 24)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 8589934592
	gC = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = gC & -513
	bP = bO
	dJ = dI
	goto a4
k:
	E = cU + 1
	b = cV
	d = cW
	e = cX
	goto aP
d:
	cU = E + s
	cV = p
	cW = q
	cX = r
	goto k
g:
	fW = au + e
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fW
	*(*uint8)(unsafe.Add(a, uint32(G+at)+16)) = uint8(av)
	p = G
	q = as
	r = fW
	s = aw
	goto d
b:
	G = f
	as = g
	at = e
	au = h
	av = i
	aw = k
	goto g
c:
	f = b
	g = d
	h = 1
	i = l
	goto b
u:
	f = aA
	g = L
	h = dS
	i = cc
	goto b
v:
	f = aC
	g = N
	h = dY
	i = ce
	goto b
w:
	f = aE
	g = O
	h = d2
	i = cf
	goto b
e:
	G = v
	as = w
	at = e
	au = x
	av = y
	aw = 1
	goto g
h:
	v = b
	w = d
	x = 1
	y = bw
	goto e
x:
	v = aG
	w = P
	x = d6
	y = cg
	goto e
y:
	f = aI
	g = Q
	h = ea
	i = ch
	goto b
z:
	v = aK
	w = R
	x = ef
	y = ck
	goto e
A:
	f = aM
	g = S
	h = ej
	i = cl
	goto b
B:
	v = aO
	w = T
	x = ep
	y = cp
	goto e
C:
	f = aQ
	g = U
	h = eu
	i = cs
	goto b
D:
	f = aS
	g = V
	h = ez
	i = ct
	goto b
E:
	f = aU
	g = W
	h = eD
	i = cu
	goto b
F:
	f = aW
	g = X
	h = eH
	i = cx
	goto b
G:
	f = aY
	g = Y
	h = eL
	i = cy
	goto b
H:
	f = a0
	g = Z
	h = eQ
	i = cA
	goto b
I:
	f = a2
	g = aa
	h = eU
	i = cB
	goto b
J:
	f = a4
	g = ab
	h = eY
	i = cC
	goto b
K:
	f = a6
	g = ac
	h = e5
	i = cE
	goto b
L:
	v = a8
	w = ad
	x = e9
	y = cF
	goto e
M:
	f = ba
	g = ae
	h = fd
	i = cG
	goto b
N:
	f = bd
	g = af
	h = fk
	i = cI
	goto b
O:
	v = bf
	w = ag
	x = fo
	y = cJ
	goto e
P:
	f = bh
	g = ah
	h = ft
	i = cL
	goto b
Q:
	f = bj
	g = ai
	h = fx
	i = cM
	goto b
R:
	f = bl
	g = aj
	h = fB
	i = cP
	goto b
S:
	f = bp
	g = ao
	h = fJ
	i = cS
	goto b
T:
	f = br
	g = ap
	h = fN
	i = cT
	goto b
aQ:
	if 25 < uint32(ay|32-97) {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	if uint32(ay-97) < 26 {
		goto br
	}
	K = ay
bs:
	if E != 0 {
		goto bt
	}
	F = 0
bu:
	dQ = base.I32_extend8_s(K)
	if base.B2i32(K<<24 != 1124073472)&base.B2i32(base.I32_extend8_s(F) == dQ) != 0 {
		cU = E
		cV = b
		cW = d
		cX = e
		goto k
	}
	k = 0
	switch dQ - 66 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		p = b
		q = d
		r = e
		s = k
		goto d
	case 4, 8, 10, 11, 12, 16:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 9:
		goto bB
	case 14:
		goto bC
	case 15:
		goto bD
	case 17:
		goto bE
	case 18:
		goto bF
	case 20:
		goto bG
	case 21:
		goto bH
	case 22:
		goto bI
	case 23:
		goto bJ
	case 24:
		goto bK
	}
br:
	K = ay & 95
	goto bs
bt:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if uint32(cb-97) < 26 {
		goto bL
	}
	dP = cb
bM:
	F = dP
	goto bu
bL:
	dP = cb & 95
	goto bM
by:
	if uint32(e) < uint32(d) {
		l = K
		goto c
	}
	aq = d + 2
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kp&64 != 0 {
		goto U
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)))
	if kq != 1 {
		goto U
	}
	fQ = 1
	m.StepsLeft = c - 1
	bs = Fn5037(m, b, fQ, aq, 24)
	a = m.M
	c = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aq
	ks = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = ks & -513
	f = bs
	g = aq
	h = fQ
	i = K
	goto b
bK:
	cT = 83
	if uint32(e) < uint32(d) {
		l = cT
		goto c
	}
	ap = d + 2
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kh&64 != 0 {
		goto V
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)))
	if ki != 1 {
		goto V
	}
	fM = 1
	m.StepsLeft = c - 1
	bq = Fn5037(m, b, fM, ap, 24)
	a = m.M
	c = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ap
	kk = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kk & -513
	f = bq
	g = ap
	h = fM
	i = cT
	goto b
bJ:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cQ-97) < 26 {
		goto bN
	}
	cR = cQ
bO:
	if 25 < uint32((cR|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR&127)+uint32(_consts[5]))))
	if j8&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cS = 89
	if uint32(e) < uint32(d) {
		l = cS
		goto c
	}
	ao = d + 2
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j9&64 != 0 {
		goto W
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)))
	if ka != 1 {
		goto W
	}
	fI = 1
	m.StepsLeft = c - 1
	bo = Fn5037(m, b, fI, ao, 24)
	a = m.M
	c = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ao
	kc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = kc & -513
	f = bo
	g = ao
	h = fI
	i = cS
	goto b
bI:
	if uint32(e) < uint32(d) {
		goto bP
	}
	H = d + 2
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jR&64 != 0 {
		goto X
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)))
	if jS != 1 {
		goto X
	}
	m.StepsLeft = c - 1
	bm = Fn5037(m, b, 1, H, 24)
	a = m.M
	c = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = H
	jU = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = jU & -513
	al = H
	u = bm
l:
	am = e + 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = am
	fG = u + 16
	jZ = 75
	*(*uint8)(unsafe.Add(a, uint32(fG+e))) = uint8(jZ)
	bY = 83
	bZ = 2
	if uint32(am) < uint32(al) {
		goto bQ
	}
	I = al + 2
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j0&64 != 0 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j1 != 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	bn = Fn5037(m, u, 1, I, 24)
	a = m.M
	c = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = I
	j3 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = j3 & -513
	G = bn
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
bH:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cN-97) < 26 {
		goto bR
	}
	cO = cN
bS:
	if 25 < uint32((cO|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cO&127)+uint32(_consts[5]))))
	if jI&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cP = 87
	if uint32(e) < uint32(d) {
		l = cP
		goto c
	}
	aj = d + 2
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jJ&64 != 0 {
		goto Z
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	if jK != 1 {
		goto Z
	}
	fA = 1
	m.StepsLeft = c - 1
	bk = Fn5037(m, b, fA, aj, 24)
	a = m.M
	c = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aj
	jM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = jM & -513
	f = bk
	g = aj
	h = fA
	i = cP
	goto b
bG:
	cM = 70
	if uint32(e) < uint32(d) {
		l = cM
		goto c
	}
	ai = d + 2
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jA&64 != 0 {
		goto aa
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	if jB != 1 {
		goto aa
	}
	fw = 1
	m.StepsLeft = c - 1
	bi = Fn5037(m, b, fw, ai, 24)
	a = m.M
	c = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ai
	jD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = jD & -513
	f = bi
	g = ai
	h = fw
	i = cM
	goto b
bF:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bb-97) < 26 {
		goto bT
	}
	fg = bb
bU:
	switch fg&255 - 67 {
	case 0:
		goto bV
	default:
	case 5:
		goto bW
	case 6:
		goto bX
	}
i:
	cL = 84
	if uint32(e) < uint32(d) {
		l = cL
		goto c
	}
	ah = d + 2
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if js&64 != 0 {
		goto ab
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)))
	if jt != 1 {
		goto ab
	}
	fs = 1
	m.StepsLeft = c - 1
	bg = Fn5037(m, b, fs, ah, 24)
	a = m.M
	c = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = ah
	jv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = jv & -513
	f = bg
	g = ah
	h = fs
	i = cL
	goto b
bE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bX-97) < 26 {
		goto bY
	}
	e1 = bX
bZ:
	switch e1&255 - 72 {
	case 0:
		goto b0
	case 1:
		goto b1
	default:
	}
ac:
	cG = 83
	if uint32(e) < uint32(d) {
		l = cG
		goto c
	}
	ae = d + 2
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i4&64 != 0 {
		goto ad
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if i5 != 1 {
		goto ad
	}
	fc = 1
	m.StepsLeft = c - 1
	a9 = Fn5037(m, b, fc, ae, 24)
	a = m.M
	c = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ae
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = i7 & -513
	f = a9
	g = ae
	h = fc
	i = cG
	goto b
bD:
	cC = 75
	if uint32(e) < uint32(d) {
		l = cC
		goto c
	}
	ab = d + 2
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iG&64 != 0 {
		goto ae
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)))
	if iH != 1 {
		goto ae
	}
	eX = 1
	m.StepsLeft = c - 1
	a3 = Fn5037(m, b, eX, ab, 24)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ab
	iJ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = iJ & -513
	f = a3
	g = ab
	h = eX
	i = cC
	goto b
bC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cz-97) < 26 {
		goto b2
	}
	eO = cz
b3:
	if eO == 72 {
		goto b4
	}
	cB = 80
	if uint32(e) < uint32(d) {
		l = cB
		goto c
	}
	aa = d + 2
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iy&64 != 0 {
		goto af
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if iz != 1 {
		goto af
	}
	eT = 1
	m.StepsLeft = c - 1
	a1 = Fn5037(m, b, eT, aa, 24)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aa
	iB = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = iB & -513
	f = a1
	g = aa
	h = eT
	i = cB
	goto b
bB:
	if F&255 == 67 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cy = 75
	if uint32(e) < uint32(d) {
		l = cy
		goto c
	}
	Y = d + 2
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ii&64 != 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)))
	if ij != 1 {
		goto ag
	}
	eK = 1
	m.StepsLeft = c - 1
	aX = Fn5037(m, b, eK, Y, 24)
	a = m.M
	c = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = Y
	il = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = il & -513
	f = aX
	g = Y
	h = eK
	i = cy
	goto b
bA:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(cv-97) < 26 {
		goto b5
	}
	cw = cv
b6:
	if 25 < uint32((cw|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&127)+uint32(_consts[5]))))
	if h7&1 == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if uint32((F|32-97)&255) <= 25 {
		goto b7
	}
b8:
	cx = 72
	if uint32(e) < uint32(d) {
		l = cx
		goto c
	}
	X = d + 2
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h9&64 != 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	if ia != 1 {
		goto ah
	}
	eG = 1
	m.StepsLeft = c - 1
	aV = Fn5037(m, b, eG, X, 24)
	a = m.M
	c = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = X
	ic = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ic & -513
	f = aV
	g = X
	h = eG
	i = cx
	goto b
bz:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bT-97) < 26 {
		goto b9
	}
	bU = bT
ca:
	em = bU & 255
	if em != 78 {
		goto cb
	}
	if bT == 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cq-97) < 26 {
		goto cc
	}
	cr = cq
cd:
	if 25 < uint32((cr|32-97)&255) {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	if cr&255 == 69 {
		goto ce
	}
cf:
	cs = 75
	if uint32(e) < uint32(d) {
		l = cs
		goto c
	}
	U = d + 2
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hI&64 != 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hJ != 1 {
		goto ai
	}
	et = 1
	m.StepsLeft = c - 1
	aP = Fn5037(m, b, et, U, 24)
	a = m.M
	c = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = U
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = hL & -513
	f = aP
	g = U
	h = et
	i = cs
	goto b
bx:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bS-97) < 26 {
		goto cg
	}
	ed = bS
ch:
	if base.B2i32(bS == 0)|base.B2i32(ed != 71) != 0 {
		goto m
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(ci-97) < 26 {
		goto ci
	}
	cj = ci
cj:
	if 25 < uint32((cj|32-97)&255) {
		goto m
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cj&127)+uint32(_consts[5]))))
	if hi&8 == 0 {
		goto m
	}
	ck = 74
	if uint32(e) < uint32(d) {
		bw = ck
		goto h
	}
	R = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hj&64 != 0 {
		goto aj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	if hk != 1 {
		goto aj
	}
	ee = 1
	m.StepsLeft = c - 1
	aJ = Fn5037(m, b, ee, R, 24)
	a = m.M
	c = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = R
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = hm & -513
	v = aJ
	w = R
	x = ee
	y = ck
	goto e
bw:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if uint32(bQ-97) < 26 {
		goto ck
	}
	bR = bQ
cl:
	if 25 < uint32((bR|32-97)&255) {
		goto ak
	}
	dV = bR & 127
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[5]))))
	if gL&8 == 0 {
		goto ak
	}
	if base.B2i32(bQ == 0)|base.B2i32(dV != 73) != 0 {
		goto al
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cd-97) < 26 {
		goto cm
	}
	dW = cd
cn:
	if dW != 65 {
		goto al
	}
	ce = 88
	if uint32(e) < uint32(d) {
		l = ce
		goto c
	}
	N = d + 2
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gM&64 != 0 {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	if gN != 1 {
		goto am
	}
	dX = 1
	m.StepsLeft = c - 1
	aB = Fn5037(m, b, dX, N, 24)
	a = m.M
	c = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = N
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gP & -513
	f = aB
	g = N
	h = dX
	i = ce
	goto b
bv:
	if F&255 == 77 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cc = 66
	if uint32(e) < uint32(d) {
		l = cc
		goto c
	}
	L = d + 2
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gD&64 != 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)))
	if gE != 1 {
		goto an
	}
	dR = 1
	m.StepsLeft = c - 1
	az = Fn5037(m, b, dR, L, 24)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = L
	gG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = gG & -513
	f = az
	g = L
	h = dR
	i = cc
	goto b
an:
	m.StepsLeft = c - 1
	aA = Fn5032(m, L&-8+24)
	a = m.M
	c = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	dS = 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = gI + dS
	if dT != 0 {
		goto co
	}
cp:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gJ&64 != 0 {
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gK - 1
	goto u
co:
	dU = 16
	base.MemoryCopy(m, aA+dU, b+dU, dT)
	goto cp
ak:
	if bR&255 == 72 {
		goto cq
	}
	ch = 75
	if uint32(e) < uint32(d) {
		l = ch
		goto c
	}
	Q = d + 2
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ha&64 != 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)))
	if hb != 1 {
		goto ao
	}
	d9 = 1
	m.StepsLeft = c - 1
	aH = Fn5037(m, b, d9, Q, 24)
	a = m.M
	c = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Q
	hd = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = hd & -513
	f = aH
	g = Q
	h = d9
	i = ch
	goto b
ck:
	bR = bQ & 95
	goto cl
al:
	if F&255 == 83 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	cf = 83
	if uint32(e) < uint32(d) {
		l = cf
		goto c
	}
	O = d + 2
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gU&64 != 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	if gV != 1 {
		goto ap
	}
	d1 = 1
	m.StepsLeft = c - 1
	aD = Fn5037(m, b, d1, O, 24)
	a = m.M
	c = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	gX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = gX & -513
	f = aD
	g = O
	h = d1
	i = cf
	goto b
cm:
	dW = cd & 95
	goto cn
am:
	m.StepsLeft = c - 1
	aC = Fn5032(m, N&-8+24)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 94489280513
	dY = 1
	gR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dZ = gR + dY
	if dZ != 0 {
		goto cr
	}
cs:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if gS&64 != 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT - 1
	goto v
cr:
	d0 = 16
	base.MemoryCopy(m, aC+d0, b+d0, dZ)
	goto cs
ap:
	m.StepsLeft = c - 1
	aE = Fn5032(m, O&-8+24)
	a = m.M
	c = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aE))) = 94489280513
	d2 = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = gZ + d2
	if d3 != 0 {
		goto ct
	}
cu:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g0&64 != 0 {
		goto w
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1 - 1
	goto w
ct:
	d4 = 16
	base.MemoryCopy(m, aE+d4, b+d4, d3)
	goto cu
cq:
	cg = 88
	if uint32(e) < uint32(d) {
		bw = cg
		goto h
	}
	P = d + 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g2&64 != 0 {
		goto aq
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g3 != 1 {
		goto aq
	}
	d5 = 1
	m.StepsLeft = c - 1
	aF = Fn5037(m, b, d5, P, 24)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = P
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g5 & -513
	v = aF
	w = P
	x = d5
	y = cg
	goto e
aq:
	m.StepsLeft = c - 1
	aG = Fn5032(m, P&-8+24)
	a = m.M
	c = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	d6 = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d7 = g7 + d6
	if d7 != 0 {
		goto cv
	}
cw:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g8&64 != 0 {
		goto x
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g9 - 1
	goto x
cv:
	d8 = 16
	base.MemoryCopy(m, aG+d8, b+d8, d7)
	goto cw
ao:
	m.StepsLeft = c - 1
	aI = Fn5032(m, Q&-8+24)
	a = m.M
	c = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aI))) = 94489280513
	ea = 1
	hf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eb = hf + ea
	if eb != 0 {
		goto cx
	}
cy:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hg&64 != 0 {
		goto y
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hh - 1
	goto y
cx:
	ec = 16
	base.MemoryCopy(m, aI+ec, b+ec, eb)
	goto cy
cg:
	ed = bS & 95
	goto ch
m:
	cl = 84
	if uint32(e) < uint32(d) {
		l = cl
		goto c
	}
	S = d + 2
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hr&64 != 0 {
		goto ar
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	if hs != 1 {
		goto ar
	}
	ei = 1
	m.StepsLeft = c - 1
	aL = Fn5037(m, b, ei, S, 24)
	a = m.M
	c = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = S
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = hu & -513
	f = aL
	g = S
	h = ei
	i = cl
	goto b
ci:
	cj = ci & 95
	goto cj
aj:
	m.StepsLeft = c - 1
	aK = Fn5032(m, R&-8+24)
	a = m.M
	c = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aK))) = 94489280513
	ef = 1
	ho = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eg = ho + ef
	if eg != 0 {
		goto cz
	}
cA:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hp&64 != 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hq - 1
	goto z
cz:
	eh = 16
	base.MemoryCopy(m, aK+eh, b+eh, eg)
	goto cA
ar:
	m.StepsLeft = c - 1
	aM = Fn5032(m, S&-8+24)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = 94489280513
	ej = 1
	hw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ek = hw + ej
	if ek != 0 {
		goto cB
	}
cC:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hx&64 != 0 {
		goto A
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy - 1
	goto A
cB:
	el = 16
	base.MemoryCopy(m, aM+el, b+el, ek)
	goto cC
cD:
	ex = 255
	if base.B2i32(F&ex == 71)|base.B2i32(25 < uint32((bU|32-97)&ex)) != 0 {
		goto as
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU&127)+uint32(_consts[5]))))
	if hQ&8 == 0 {
		goto as
	}
	ct = 74
	if uint32(e) < uint32(d) {
		l = ct
		goto c
	}
	V = d + 2
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hR&64 != 0 {
		goto at
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	if hS != 1 {
		goto at
	}
	ey = 1
	m.StepsLeft = c - 1
	aR = Fn5037(m, b, ey, V, 24)
	a = m.M
	c = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = V
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = hU & -513
	f = aR
	g = V
	h = ey
	i = ct
	goto b
b9:
	bU = bT & 95
	goto ca
cb:
	if em != 72 {
		goto cD
	}
	if uint32(E) < 3 {
		goto au
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if uint32(cm-97) < 26 {
		goto cE
	}
	cn = cm
cF:
	if uint32((cn|32-97)&255) <= 25 {
		goto cG
	}
cH:
	if E == 3 {
		goto au
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if uint32(co-97) < 26 {
		goto cI
	}
	en = co
cJ:
	if en == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
au:
	cp = 70
	if uint32(e) < uint32(d) {
		bw = cp
		goto h
	}
	T = d + 2
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hA&64 != 0 {
		goto av
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)))
	if hB != 1 {
		goto av
	}
	eo = 1
	m.StepsLeft = c - 1
	aN = Fn5037(m, b, eo, T, 24)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = T
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hD & -513
	v = aN
	w = T
	x = eo
	y = cp
	goto e
cE:
	cn = cm & 95
	goto cF
cG:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(cn&127)+uint32(_consts[5]))))
	if hz&16 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cH
cI:
	en = co & 95
	goto cJ
av:
	m.StepsLeft = c - 1
	aO = Fn5032(m, T&-8+24)
	a = m.M
	c = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ep = 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = hF + ep
	if eq != 0 {
		goto cK
	}
cL:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hG&64 != 0 {
		goto B
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hH - 1
	goto B
cK:
	er = 16
	base.MemoryCopy(m, aO+er, b+er, eq)
	goto cL
cc:
	cr = cq & 95
	goto cd
ce:
	bV = 0
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(o+bV))))
	if bW != 0 {
		goto cN
	}
cO:
	if uint32(bW-97) < 26 {
		goto cP
	}
	es = bW
cQ:
	if es == 68 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto cf
cN:
	if uint32(bV) < 3 {
		bV = bV + 1
		goto cM
	}
	goto cO
cP:
	es = bW & 95
	goto cQ
ai:
	m.StepsLeft = c - 1
	aQ = Fn5032(m, U&-8+24)
	a = m.M
	c = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 94489280513
	eu = 1
	hN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ev = hN + eu
	if ev != 0 {
		goto cR
	}
cS:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hO&64 != 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hP - 1
	goto C
cR:
	ew = 16
	base.MemoryCopy(m, aQ+ew, b+ew, ev)
	goto cS
as:
	cu = 75
	if uint32(e) < uint32(d) {
		l = cu
		goto c
	}
	W = d + 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hZ&64 != 0 {
		goto aw
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if h0 != 1 {
		goto aw
	}
	eC = 1
	m.StepsLeft = c - 1
	aT = Fn5037(m, b, eC, W, 24)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = W
	h2 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = h2 & -513
	f = aT
	g = W
	h = eC
	i = cu
	goto b
at:
	m.StepsLeft = c - 1
	aS = Fn5032(m, V&-8+24)
	a = m.M
	c = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	ez = 1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eA = hW + ez
	if eA != 0 {
		goto cT
	}
cU:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if hX&64 != 0 {
		goto D
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hY - 1
	goto D
cT:
	eB = 16
	base.MemoryCopy(m, aS+eB, b+eB, eA)
	goto cU
aw:
	m.StepsLeft = c - 1
	aU = Fn5032(m, W&-8+24)
	a = m.M
	c = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	eD = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eE = h4 + eD
	if eE != 0 {
		goto cV
	}
cW:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if h5&64 != 0 {
		goto E
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 - 1
	goto E
cV:
	eF = 16
	base.MemoryCopy(m, aU+eF, b+eF, eE)
	goto cW
b5:
	cw = cv & 95
	goto b6
b7:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(F&255)+uint32(_consts[5]))))
	if h8&4 != 0 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto b8
ah:
	m.StepsLeft = c - 1
	aW = Fn5032(m, X&-8+24)
	a = m.M
	c = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 94489280513
	eH = 1
	ie = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eI = ie + eH
	if eI != 0 {
		goto cX
	}
cY:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ig&64 != 0 {
		goto F
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ih - 1
	goto F
cX:
	eJ = 16
	base.MemoryCopy(m, aW+eJ, b+eJ, eI)
	goto cY
ag:
	m.StepsLeft = c - 1
	aY = Fn5032(m, Y&-8+24)
	a = m.M
	c = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	eL = 1
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eM = in + eL
	if eM != 0 {
		goto cZ
	}
c0:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if io&64 != 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip - 1
	goto G
cZ:
	eN = 16
	base.MemoryCopy(m, aY+eN, b+eN, eM)
	goto c0
b2:
	eO = cz & 95
	goto b3
b4:
	cA = 70
	if uint32(e) < uint32(d) {
		l = cA
		goto c
	}
	Z = d + 2
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iq&64 != 0 {
		goto ax
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	if ir != 1 {
		goto ax
	}
	eP = 1
	m.StepsLeft = c - 1
	aZ = Fn5037(m, b, eP, Z, 24)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = Z
	it = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = it & -513
	f = aZ
	g = Z
	h = eP
	i = cA
	goto b
ax:
	m.StepsLeft = c - 1
	a0 = Fn5032(m, Z&-8+24)
	a = m.M
	c = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	eQ = 1
	iv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eR = iv + eQ
	if eR != 0 {
		goto c1
	}
c2:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iw&64 != 0 {
		goto H
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix - 1
	goto H
c1:
	eS = 16
	base.MemoryCopy(m, a0+eS, b+eS, eR)
	goto c2
af:
	m.StepsLeft = c - 1
	a2 = Fn5032(m, aa&-8+24)
	a = m.M
	c = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a2))) = 94489280513
	eU = 1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eV = iD + eU
	if eV != 0 {
		goto c3
	}
c4:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iE&64 != 0 {
		goto I
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iF - 1
	goto I
c3:
	eW = 16
	base.MemoryCopy(m, a2+eW, b+eW, eV)
	goto c4
ae:
	m.StepsLeft = c - 1
	a4 = Fn5032(m, ab&-8+24)
	a = m.M
	c = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 94489280513
	eY = 1
	iL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eZ = iL + eY
	if eZ != 0 {
		goto c5
	}
c6:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iM&64 != 0 {
		goto J
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN - 1
	goto J
c5:
	e0 = 16
	base.MemoryCopy(m, a4+e0, b+e0, eZ)
	goto c6
b0:
	cF = 88
	if uint32(e) < uint32(d) {
		bw = cF
		goto h
	}
	ad = d + 2
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iW&64 != 0 {
		goto ay
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)))
	if iX != 1 {
		goto ay
	}
	e8 = 1
	m.StepsLeft = c - 1
	a7 = Fn5037(m, b, e8, ad, 24)
	a = m.M
	c = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ad
	iZ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = iZ & -513
	v = a7
	w = ad
	x = e8
	y = cF
	goto e
b1:
	if bX == 0 {
		goto ac
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cD-97) < 26 {
		goto c7
	}
	e2 = cD
c8:
	e3 = e2 & 255
	if base.B2i32(e3 != 79)&base.B2i32(e3 != 65) != 0 {
		goto ac
	}
	cE = 88
	if uint32(e) < uint32(d) {
		l = cE
		goto c
	}
	ac = d + 2
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iO&64 != 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	if iP != 1 {
		goto az
	}
	e4 = 1
	m.StepsLeft = c - 1
	a5 = Fn5037(m, b, e4, ac, 24)
	a = m.M
	c = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ac
	iR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = iR & -513
	f = a5
	g = ac
	h = e4
	i = cE
	goto b
bY:
	e1 = bX & 95
	goto bZ
c7:
	e2 = cD & 95
	goto c8
az:
	m.StepsLeft = c - 1
	a6 = Fn5032(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 94489280513
	e5 = 1
	iT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = iT + e5
	if e6 != 0 {
		goto c9
	}
da:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if iU&64 != 0 {
		goto K
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = iV - 1
	goto K
c9:
	e7 = 16
	base.MemoryCopy(m, a6+e7, b+e7, e6)
	goto da
ay:
	m.StepsLeft = c - 1
	a8 = Fn5032(m, ad&-8+24)
	a = m.M
	c = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a8))) = 94489280513
	e9 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = i1 + e9
	if fa != 0 {
		goto db
	}
dc:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i2&64 != 0 {
		goto L
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3 - 1
	goto L
db:
	fb = 16
	base.MemoryCopy(m, a8+fb, b+fb, fa)
	goto dc
ad:
	m.StepsLeft = c - 1
	ba = Fn5032(m, ae&-8+24)
	a = m.M
	c = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 94489280513
	fd = 1
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = i9 + fd
	if fe != 0 {
		goto dd
	}
de:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ja&64 != 0 {
		goto M
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jb - 1
	goto M
dd:
	ff = 16
	base.MemoryCopy(m, ba+ff, b+ff, fe)
	goto de
bV:
	if bb == 0 {
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cK-97) < 26 {
		goto df
	}
	fr = cK
dg:
	if fr == 72 {
		p = b
		q = d
		r = e
		s = k
		goto d
	}
	goto i
bW:
	cJ = 48
	if uint32(e) < uint32(d) {
		bw = cJ
		goto h
	}
	ag = d + 2
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jk&64 != 0 {
		goto aA
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	if jl != 1 {
		goto aA
	}
	fn = 1
	m.StepsLeft = c - 1
	be = Fn5037(m, b, fn, ag, 24)
	a = m.M
	c = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = ag
	jn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = jn & -513
	v = be
	w = ag
	x = fn
	y = cJ
	goto e
bX:
	if bb == 0 {
		goto i
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if uint32(cH-97) < 26 {
		goto dh
	}
	fh = cH
di:
	fi = fh & 255
	if base.B2i32(fi != 79)&base.B2i32(fi != 65) != 0 {
		goto i
	}
	cI = 88
	if uint32(e) < uint32(d) {
		l = cI
		goto c
	}
	af = d + 2
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jc&64 != 0 {
		goto aB
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)))
	if jd != 1 {
		goto aB
	}
	fj = 1
	m.StepsLeft = c - 1
	bc = Fn5037(m, b, fj, af, 24)
	a = m.M
	c = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = af
	jf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = jf & -513
	f = bc
	g = af
	h = fj
	i = cI
	goto b
bT:
	fg = bb & 95
	goto bU
dh:
	fh = cH & 95
	goto di
aB:
	m.StepsLeft = c - 1
	bd = Fn5032(m, af&-8+24)
	a = m.M
	c = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = 94489280513
	fk = 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fl = jh + fk
	if fl != 0 {
		goto dj
	}
dk:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ji&64 != 0 {
		goto N
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj - 1
	goto N
dj:
	fm = 16
	base.MemoryCopy(m, bd+fm, b+fm, fl)
	goto dk
aA:
	m.StepsLeft = c - 1
	bf = Fn5032(m, ag&-8+24)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = 94489280513
	fo = 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fp = jp + fo
	if fp != 0 {
		goto dl
	}
dm:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jq&64 != 0 {
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jr - 1
	goto O
dl:
	fq = 16
	base.MemoryCopy(m, bf+fq, b+fq, fp)
	goto dm
df:
	fr = cK & 95
	goto dg
ab:
	m.StepsLeft = c - 1
	bh = Fn5032(m, ah&-8+24)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 94489280513
	ft = 1
	jx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fu = jx + ft
	if fu != 0 {
		goto dn
	}
do:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jy&64 != 0 {
		goto P
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jz - 1
	goto P
dn:
	fv = 16
	base.MemoryCopy(m, bh+fv, b+fv, fu)
	goto do
aa:
	m.StepsLeft = c - 1
	bj = Fn5032(m, ai&-8+24)
	a = m.M
	c = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bj))) = 94489280513
	fx = 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = jF + fx
	if fy != 0 {
		goto dp
	}
dq:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jG&64 != 0 {
		goto Q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH - 1
	goto Q
dp:
	fz = 16
	base.MemoryCopy(m, bj+fz, b+fz, fy)
	goto dq
bR:
	cO = cN & 95
	goto bS
Z:
	m.StepsLeft = c - 1
	bl = Fn5032(m, aj&-8+24)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bl))) = 94489280513
	fB = 1
	jO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fC = jO + fB
	if fC != 0 {
		goto dr
	}
ds:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jP&64 != 0 {
		goto R
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jQ - 1
	goto R
dr:
	fD = 16
	base.MemoryCopy(m, bl+fD, b+fD, fC)
	goto ds
bP:
	al = d
	u = b
	goto l
X:
	m.StepsLeft = c - 1
	ak = Fn5032(m, H&-8+24)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 94489280513
	jW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = jW + 1
	if fE != 0 {
		goto dt
	}
du:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if jX&64 != 0 {
		al = H
		u = ak
		goto l
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = jY - 1
	al = H
	u = ak
	goto l
dt:
	fF = 16
	base.MemoryCopy(m, ak+fF, b+fF, fE)
	goto du
bQ:
	G = u
	as = al
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
Y:
	m.StepsLeft = c - 1
	an = Fn5032(m, I&-8+24)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	j5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fH = j5 + 1
	if fH != 0 {
		goto dv
	}
dw:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if j6&64 != 0 {
		G = an
		as = I
		at = am
		au = bZ
		av = bY
		aw = k
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j7 - 1
	G = an
	as = I
	at = am
	au = bZ
	av = bY
	aw = k
	goto g
dv:
	base.MemoryCopy(m, an+16, fG, fH)
	goto dw
bN:
	cR = cQ & 95
	goto bO
W:
	m.StepsLeft = c - 1
	bp = Fn5032(m, ao&-8+24)
	a = m.M
	c = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = 94489280513
	fJ = 1
	ke = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fK = ke + fJ
	if fK != 0 {
		goto dx
	}
dy:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kf&64 != 0 {
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kg - 1
	goto S
dx:
	fL = 16
	base.MemoryCopy(m, bp+fL, b+fL, fK)
	goto dy
V:
	m.StepsLeft = c - 1
	br = Fn5032(m, ap&-8+24)
	a = m.M
	c = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = 94489280513
	fN = 1
	km = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = km + fN
	if fO != 0 {
		goto dz
	}
dA:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kn&64 != 0 {
		goto T
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ko - 1
	goto T
dz:
	fP = 16
	base.MemoryCopy(m, br+fP, b+fP, fO)
	goto dA
U:
	m.StepsLeft = c - 1
	bt = Fn5032(m, aq&-8+24)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bt))) = 94489280513
	fR = 1
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fS = ku + fR
	if fS != 0 {
		goto dB
	}
dC:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kv&64 == 0 {
		goto dD
	}
dE:
	f = bt
	g = aq
	h = fR
	i = K
	goto b
dB:
	fT = 16
	base.MemoryCopy(m, bt+fT, b+fT, fS)
	goto dC
dD:
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kw - 1
	goto dE
aR:
	bv = b
	goto j
q:
	m.StepsLeft = c - 1
	ar = Fn5032(m, b0&-8+24)
	a = m.M
	c = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = kC + 1
	if fU != 0 {
		goto dF
	}
dG:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if kD&64 != 0 {
		bv = ar
		goto j
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = kE - 1
	bv = ar
	goto j
dF:
	fV = 16
	base.MemoryCopy(m, ar+fV, b+fV, fU)
	goto dG
aT:
	fZ = 6
	goto aU
}
func Fn4868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, hc, hd, c, he, cj, hf, hg, hh, v, aS, hi, ck, hj, hk, cl int32
	var hl, hm, cm, hn, ho, hp, aT, hq, hr, hs, cn, w, ht, hu, co, cp int32
	var cq, hv, cr, cs, hw, hx, hy, j, ct, hz, hA, aU, aV, hB, cu, aW int32
	var cv, ag, ah, hC, cw, hD, hE, cx, aX, cy, aY, aZ, a0, hF, hG, cz int32
	var hH, hI, cA, cB, cC, x, cD, hJ, cE, cF, cG, a1, a2, a3, a4, hK int32
	var hL, cH, cI, a5, hM, a6, a7, hN, cJ, hO, hP, a8, cK, cL, ai, hQ int32
	var hR, H, aj, cM, cN, ak, hS, hT, cO, cP, hU, hV, al, hW, g, cQ int32
	var hX, hY, hZ, h0, am, an, k, h1, h2, h3, h4, cR, h5, h6, cS, h7 int32
	var h8, cT, h9, ia, ib, ic, id, ie, ig, ih, cU, ii, ao, ij, ik, cV int32
	var il, im, in, io, ip, iq, cW, ir, a9, is, cX, it, iu, iv, iw, ix int32
	var iy, cY, iz, ap, iA, iB, cZ, iC, iD, iE, l, iF, iG, iH, iI, iJ int32
	var iK, c0, c1, iL, iM, iN, iO, iP, iQ, iR, iS, iT, c2, c3, iU, iV int32
	var iW, iX, c4, c5, iY, iZ, c6, i0, i1, i2, i3, i4, c7, i5, i6, i7 int32
	var c8, i8, c9, i9, da, I, ja, jb, jc, jd, je, jf, jg, jh, ji, db int32
	var ba, bb, jj, jk, jl, jm, jn, jo, jp, jq, dc, jr, js, dd, jt, ju int32
	var jv, de, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, df, jG, jH, jI int32
	var jJ, jK, dg, dh, jL, jM, di, jN, jO, jP, dj, jQ, jR, jS, dk, jT int32
	var jU, jV, jW, jX, dl, jY, jZ, j0, dm, j1, j2, dn, j3, j4, j5, j6 int32
	var j7, j8, j9, do, aq, ka, kb, dp, kc, kd, dq, ke, dr, ds, kf, dt int32
	var du, kg, kh, ki, dv, dw, kj, dx, kk, dy, kl, J, km, kn, dz, dA int32
	var ko, kp, dB, bc, dC, kq, kr, dD, bd, ks, kt, ku, dE, kv, kw, K int32
	var kx, ky, dF, kz, kA, kB, dG, kC, dH, dI, kD, kE, kF, dJ, kG, be int32
	var kH, kI, kJ, dK, kK, kL, kM, kN, dL, kO, kP, kQ, kR, kS, ar, as int32
	var kT, kU, kV, kW, dM, kX, kY, dN, kZ, k0, k1, k2, k3, k4, dO, k5 int32
	var dP, dQ, k6, dR, dS, k7, k8, k9, dT, dU, la, dV, lb, dW, lc, ld int32
	var dX, le, lf, lg, lh, li, lj, lk, dY, ll, dZ, d0, lm, d1, d2, ln int32
	var lo, lp, d3, d4, lq, lr, d5, ls, i, lt, at, lu, bf, lv, lw, bg int32
	var lx, bh, d6, ly, d7, lz, L, d8, d9, lA, ea, lB, eb, lC, lD, lE int32
	var ec, lF, lG, lH, lI, lJ, lK, lL, ed, lM, lN, lO, lP, lQ, ee, y int32
	var lR, lS, lT, ef, lU, lV, lW, eg, lX, lY, lZ, eh, l2, l3, l4, ei int32
	var ej, l5, ek, el, l6, l7, l8, em, bi, l9, ma, mb, bj, au, mc, md int32
	var me, mf, mg, en, mh, eo, mi, ep, mj, bk, mk, ml, mm, bl, av, mn int32
	var eq, mo, er, mp, mq, es, mr, ms, et, mt, mu, bm, eu, r, mv, mw int32
	var mx, ev, my, bn, ew, mz, mA, ex, mB, ey, mC, mD, mE, mF, mG, bo int32
	var mH, mI, mJ, mK, mL, mM, ez, mN, mO, mP, mQ, eA, mR, mS, mT, mU int32
	var mV, mW, N, mX, eB, mY, mZ, m0, m1, eC, eD, m2, m3, m4, eE, m5 int32
	var m6, m7, m8, m9, f, eF, eG, na, nb, nc, nd, aw, ne, bp, nf, ng int32
	var eH, nh, ni, O, nj, nk, eI, nl, nm, nn, eJ, eK, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, ax, nA, bq, nB, nC, br, nD, bs int32
	var eL, nE, eM, nF, P, eN, eO, nG, nH, eP, nI, eQ, nJ, nK, nL, nM int32
	var eR, nN, nO, eS, nP, nQ, eT, nR, nS, eU, eV, nT, nU, o, eW, nV int32
	var nW, bt, eX, nX, nY, nZ, eY, n0, n1, n2, eZ, n3, n4, n5, n6, z int32
	var n7, n8, n9, e0, oa, ob, oc, od, oe, of, og, oh, Q, oi, oj, ok int32
	var ol, R, bu, e1, S, s, T, om, ay, on, oo, op, oq, e2, or, os int32
	var bv, e3, bw, ot, e4, ou, ov, ow, e5, bx, p, ox, oy, oz, az, by int32
	var bz, oA, aA, e6, U, oB, bA, bB, e7, e8, A, aB, oC, oD, e9, B int32
	var oE, oF, n, oG, fa, oH, oI, oJ, oK, oL, fb, oM, oN, V, oO, fc int32
	var oP, oQ, oR, aC, W, oS, fd, oT, oU, X, Y, oV, oW, oX, fe, oY int32
	var oZ, aD, o0, o1, o2, o3, o4, aE, o5, o6, o7, o8, ff, o9, pa, C int32
	var fg, fh, fi, bC, fj, pb, pc, pd, Z, bD, fk, pe, fl, pf, pg, ph int32
	var aF, fm, fn, pi, fo, pj, fp, aG, fq, pk, pl, pm, pn, po, fr, bE int32
	var pp, fs, bF, h, ft, D, bG, t, bH, bI, bJ, bK, fu, pq, pr, ps int32
	var pt, pu, fv, pv, pw, px, py, pz, pA, pB, fw, pC, pD, fx, fy, pE int32
	var pF, fz, fA, pG, pH, pI, pJ, bL, aH, pK, pL, fB, pM, pN, pO, pP int32
	var pQ, fC, fD, pR, pS, pT, pU, pV, pW, aI, d, pX, pY, u, fE, pZ int32
	var p0, p1, p2, p3, fF, fG, p4, p5, p6, p7, fH, fI, p8, p9, qa, qb int32
	var qc, fJ, aa, fK, bM, E, fL, qd, fM, qe, fN, qf, qg, fO, qh, qi int32
	var qj, qk, bN, bO, bP, bQ, ql, bR, fP, fQ, qm, fR, bS, qn, qo, qp int32
	var qq, fS, aJ, qr, qs, qt, qu, qv, qw, q, qx, qy, fT, fU, qz, fV int32
	var ab, bT, F, bU, qA, fW, qB, fX, ac, ad, qC, qD, bV, bW, aK, qE int32
	var qF, fY, qG, qH, qI, fZ, qJ, f0, bX, bY, bZ, aL, b0, qK, f1, qL int32
	var qM, b1, qN, b2, qO, qP, qQ, f2, qR, f3, qS, qT, b3, qU, qV, f4 int32
	var qW, f5, f6, qX, f7, aM, aN, qY, qZ, b4, aO, b5, b6, q0, f8, q1 int32
	var q2, q3, f9, aP, q4, ga, q5, q6, q7, gb, q8, q9, ra, rb, gc, rc int32
	var gd, rd, re, rf, ge, gf, gg, rg, rh, b7, G, ae, b8, ri, b9, rj int32
	var gh, rk, gi, rl, gj, rm, gk, rn, ro, gl, ca, rp, rq, rr, rs, rt int32
	var gm, ru, gn, rv, gp, gq, aQ, gr, af, gs, gt, gu, gv, rw, cb, cc int32
	var aR, cd, rx, ce, ry, gw, rz, gx, rA, gy, rB, rC, rD, gz, rE, rF int32
	var rG, rH, rI, rJ, rK, gA, gB, rL, gC, rM, gD, rN, gE, rO, rP, cf int32
	var gF, rQ, rR, rS, gG, cg, rT, gH, rU, rV, rW, gI, rX, rY, ch, ci int32
	var rZ, r0, gJ, r1, gK, r2, gL, r3, gM, gN, r4, r5, r6, gO, r7, gP int32
	var r8, r9, sa, sb, sc, sd, gQ, se, sf, gR, sg, sh, gS, si, sj, sk int32
	var sl, sm, gT, sn, so, gU, gV, sp, gW, sq, gX, sr, ss, st, su, sv int32
	var gY, sw, sx, sy, gZ, sz, sA, sB, sC, sD, g0, sE, g1, sF, g2, sG int32
	var g3, sH, g4, g5, sI, g6, g7, sJ, sK, sL, g8, g9, sM, ha, sN, hb int32
	var sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hl, hz, hY, h7, ia, ig, ip, iu, ix, ja, jk, jm, jr, jA, jL, j4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kv, kK, k3, lf, lj, lC, lF, lK, lS, lV, lY, l3, mp, mC, mH, mO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nX, n0, n3, or, oH, pm, px, pH, p0, qc, qv, rG, rJ, rR, si, sA
	e = 0
	hc = *(*int32)(unsafe.Add(a, _consts[6]))
	hd = m.G0
	c = hd - 128
	m.G0 = c
	he = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if he&65534 == 64 {
		goto aj
	}
	cj = 4
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(l1+cj)))
	*(*int32)(unsafe.Add(a, _consts[7])) = hf
	hg = *(*int32)(unsafe.Add(a, _consts[8]))
	if hg != 0 {
		goto al
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch v - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto n
	case 5:
		goto am
	case 6:
		goto an
	case 7:
		goto ao
	case 8:
		goto ap
	case 9:
		goto aq
	case 10, 11:
		goto ar
	case 12, 13:
		goto as
	case 14, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto o
	case 15:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	case 18:
		goto aw
	case 19:
		goto ax
	case 35:
		goto ay
	default:
	}
	switch v - 256 {
	case 0:
		goto n
	case 1:
		goto az
	case 2, 6, 20, 21, 22, 23, 24, 25, 26:
		goto o
	case 3, 4:
		goto aA
	case 5:
		goto aB
	case 7, 8:
		goto aC
	case 9:
		goto aD
	case 10:
		goto aE
	case 11:
		goto aF
	case 12:
		goto aG
	case 13:
		goto aH
	case 14, 15:
		goto aI
	case 16, 17:
		goto aJ
	case 18:
		goto aK
	case 19:
		goto aL
	case 27:
		goto aM
	default:
	}
	switch v + -64 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 4, 6, 7:
		goto o
	case 3:
		goto aP
	case 5, 8:
		goto aQ
	default:
	}
	switch v - 768 {
	case 0, 1, 2:
		goto n
	case 3:
		goto aR
	default:
	}
	switch v - 129 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
	m.StepsLeft = b - 1
	sk = Fn4845(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk != 0 {
		goto aU
	}
	gT = 0
	m.StepsLeft = b - 1
	sn = Fn4885(m, l0, 157, gT, gT)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(sn)+4)) = 1
b:
	m.G0 = c + 128
	m.StepsLeft = b - 1
	Fn4936(m, hc, l0, l1)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	m.StepsLeft = b
	return
aj:
	cj = 20
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4956(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	gY = c + 56
	m.StepsLeft = b - 1
	Fn4868(m, gY, as)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sx = Fn4894(m, 43, gY, 0)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	gZ = c + 32
	m.StepsLeft = b - 1
	Fn4868(m, gZ, ar)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sA = Fn4885(m, l0, 31, gZ, 0)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sC = Fn4892(m, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[9]))
	sE = *(*int32)(unsafe.Add(a, uint32(g0)+68))
	g1 = sE + sx*28
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+24)))
	if sF == 42 {
		goto aV
	}
	g2 = 8
aW:
	sG = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	*(*int32)(unsafe.Add(a, uint32(g1+g2))) = sG
	g3 = c + 8
	m.StepsLeft = b - 1
	Fn4868(m, g3, kS)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	g4 = 0
	m.StepsLeft = b - 1
	g5 = Fn4885(m, g4, 31, g3, g4)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(g5)+27)) = uint8(g6)
	g7 = l0 + 8
	if g6 == 1 {
		goto aX
	}
	sL = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = sL
aY:
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = g8
	g9 = *(*int32)(unsafe.Add(a, _consts[9]))
	sM = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	ha = sM + sC*28
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+24)))
	if sN == 42 {
		goto aZ
	}
	hb = 8
a0:
	sO = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	*(*int32)(unsafe.Add(a, uint32(ha+hb))) = sO
	goto b
C:
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	sp = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	gW = sp + gU*28
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+24)))
	if sq == 42 {
		goto a1
	}
	gX = 8
a2:
	sr = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	*(*int32)(unsafe.Add(a, uint32(gW+gX))) = sr
	ss = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4616(m, ss)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	su = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn5029(m, su)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = ls
	goto b
aQ:
	m.StepsLeft = b - 1
	si = Fn4854(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto b
aM:
	gQ = c + 104
	se = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, gQ, se)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	gR = 0
	m.StepsLeft = b - 1
	sg = Fn4830(m, gR, 108, gQ, gR)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	gS = 1
	*(*int32)(unsafe.Add(a, uint32(sg)+16)) = gS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gS)
	goto b
ay:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, qx)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, _consts[9]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
	*(*int32)(unsafe.Add(a, uint32(fT)+44)) = fU + 1
	qz = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(qz)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = q + 12
	bT = fV
	F = e
	bU = ab
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != 0 {
		goto a4
	}
	ac = fV
	ad = e
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = base.B2i32(uint32(ac) <= uint32(ad))
	if uint32(ac) <= uint32(ad) {
		f0 = ac
		goto D
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	if bV != 0 {
		goto a6
	}
	fZ = ac
a7:
	ac = fZ
	ad = ad + 1
	goto a5
o:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	s2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s4
	goto b
a8:
	m.StepsLeft = b - 1
	qv = Fn4885(m, l0, 52, c+104, 0)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto b
a9:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8497043, 0)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8533676, 0)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8656806, 0)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bR = c + 112
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if fP == 10 {
		goto bd
	}
	fR = bR
	bS = fP
be:
	switch bS {
	case 0:
		fS = 8620802
		goto E
	default:
	case 2:
		goto bf
	case 3:
		goto bg
	case 8:
		goto bh
	}
	m.StepsLeft = b - 1
	qq = Fn686(m, bS)
	a = m.M
	b = m.StepsLeft
	aJ = qq
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8520183, c)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	po = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(po)
	fr = c + 88
	bE = c + 112
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fs = -1
	bF = e
	h = e
	ft = pp
	D = fs
	bG = l1 + 12
	t = fs
	bH = e
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bF) < uint32(ft) {
		goto bj
	}
	if h == 0 {
		goto bk
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pS != 1 {
		goto bl
	}
	pT = *(*int32)(unsafe.Add(a, _consts[9]))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+68))
	m.StepsLeft = b - 1
	pV = Fn4978(m, pU+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	aI = h + 1
	d = pV
bm:
	pX = *(*int32)(unsafe.Add(a, _consts[9]))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+68))
	u = pY + D*28
	switch aI - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aI
	qb = 56
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qb)
	m.StepsLeft = b - 1
	Fn4903(m, l0, d)
	a = m.M
	b = m.StepsLeft
	qc = 57623092
	fJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	*(*int32)(unsafe.Add(a, uint32(fJ)+44)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	fK = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = int32(uint32(aI<<2+15) >> 4)
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bM) <= 1 {
		goto bq
	}
	qg = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(fK)+44)) = qg + fO
	bM = bM - fO
	goto bp
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	o5 = Fn4850(m, l0+8, aE)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	if o5 != 0 {
		goto br
	}
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if o8 == 64 {
		goto bs
	}
	fq = c + 104
	m.StepsLeft = b - 1
	Fn4868(m, fq, aE)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if pl == 1 {
		goto bc
	}
	m.StepsLeft = b - 1
	pm = Fn4885(m, l0, 157, fq, 0)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	Fn4951(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto b
aO:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if o0&64 == 0 {
		goto bt
	}
bu:
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	m.StepsLeft = b - 1
	Fn4954(m, l0, aD, int32(uint32(o2&2048)>>11), 0)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn4950(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto b
aS:
	Q = l0 + 8
	m.StepsLeft = b - 1
	oi = Fn4844(m, Q, l1)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi != 0 {
		goto bv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = e
	bu = l1 + 12
	e1 = ol
	S = -1
	s = 1
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) < uint32(e1) {
		goto bx
	}
	if s&1 != 0 {
		goto b
	}
	oW = *(*int32)(unsafe.Add(a, _consts[9]))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+68))
	fe = oX + S*28
	oY = *(*int32)(unsafe.Add(a, uint32(fe)+16))
	*(*int32)(unsafe.Add(a, uint32(fe)+16)) = oY | 2
	goto b
aE:
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8795806, 0)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+26)) = uint8(n8)
	sZ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = sZ
	n9 = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = z
	e0 = c + 104
	m.StepsLeft = b - 1
	oa = Fn597(m, e0)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn610(m, 128, n5)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oe = Fn602(m, 516, oa, oc)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4868(m, l0, oe)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, e0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eX = 0
	m.StepsLeft = b - 1
	nX = Fn4885(m, c+104, 57, eX, eX)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if nZ == 256 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn4868(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
bz:
	eZ = 0
	m.StepsLeft = b - 1
	n3 = Fn4830(m, eZ, 58, c+104, eZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto b
aC:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32(eF-512) < 4)|base.B2i32(eF == 256) == 0 {
		goto bA
	}
	aw = 0
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ne != 256 {
		O = aw
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if nf != 64 {
		O = aw
		goto h
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+16)))
	if ng != 6 {
		O = aw
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	if nh != 7 {
		O = aw
		goto h
	}
	m.StepsLeft = b - 1
	ni = Fn24540(m, eH+16, 8847971, 7)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(ni == 0)
h:
	if O != 0 {
		goto bB
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nl == 512 {
		goto bC
	}
	eJ = 0
bD:
	if eJ != 0 {
		goto bE
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	nw = Fn4948(m, nv)
	a = m.M
	b = m.StepsLeft
	if nw != 0 {
		goto bF
	}
bG:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch nz - 512 {
	case 0:
		goto bH
	case 1, 2:
		goto bI
	case 3:
		goto bJ
	default:
	}
	ax = 0
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if nA != 256 {
		P = ax
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if nB != 64 {
		P = ax
		goto i
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if nC != 6 {
		P = ax
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	nD = *(*int32)(unsafe.Add(a, _consts[13]))
	bs = *(*int32)(unsafe.Add(a, uint32(nD)+88))
	if br == bs {
		goto bK
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if eL != nE {
		P = ax
		goto i
	}
	eM = 16
	m.StepsLeft = b - 1
	nF = Fn24540(m, br+eM, bs+eM, eL)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(nF == 0)
i:
	eN = P
bL:
	if eN != 0 {
		goto bM
	}
	eQ = c + 104
	m.StepsLeft = b - 1
	nJ = Fn4870(m, eQ, f, 3)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	if nJ == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	eR = Fn4877(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = 114
	*(*uint8)(unsafe.Add(a, uint32(eR)+24)) = uint8(nO)
	o = eR
f:
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eW)
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nV == 264 {
		goto b
	}
	nW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = nW | 1
	goto b
aG:
	m3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4972(m)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	eE = c + 104
	m.StepsLeft = b - 1
	Fn4868(m, eE, m3)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn4885(m, l0, 73, eE, 0)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(m6)+16)) = m8
	m.StepsLeft = b - 1
	Fn4973(m)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto b
au:
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eA = c + 104
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, eA, mR)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if mT == 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn4946(m, c+80, mQ, 896)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4885(m, l0, 138, c+104, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if eB == 1 {
		goto bP
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(eB)
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m2
	goto b
aK:
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4923(m)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, _consts[9]))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL)+5)))
	if mM&16 != 0 {
		goto ba
	}
	ez = c + 104
	m.StepsLeft = b - 1
	Fn4868(m, ez, mJ)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mO = Fn4885(m, l0, 166, ez, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
av:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mv = *(*int32)(unsafe.Add(a, _consts[9]))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	m.StepsLeft = b - 1
	Fn4923(m)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if eu != 0 {
		goto bQ
	}
	bn = 0
bR:
	if r != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	mH = Fn4885(m, l0, 160, 0, bn)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
aF:
	es = c + 104
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, es, mr)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	et = 0
	m.StepsLeft = b - 1
	mt = Fn4830(m, et, 136, es, et)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(mt)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bm)
	goto b
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ls = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4875(m, i)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = 0
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lu != 256 {
		L = at
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if lv != 64 {
		L = at
		goto j
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+16)))
	if lw != 6 {
		L = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	lx = *(*int32)(unsafe.Add(a, _consts[13]))
	bh = *(*int32)(unsafe.Add(a, uint32(lx)+88))
	if bg == bh {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if d6 != ly {
		L = at
		goto j
	}
	d7 = 16
	m.StepsLeft = b - 1
	lz = Fn24540(m, bg+d7, bh+d7, d6)
	a = m.M
	b = m.StepsLeft
	L = base.B2i32(lz == 0)
j:
	d8 = L
bU:
	if d8 != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	d9 = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = d9
	ea = 0
	m.StepsLeft = b - 1
	Fn4557(m, d9, ea, 2820, ea)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	eb = c + 104
	m.StepsLeft = b - 1
	lC = Fn4883(m, eb, i, 3, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, _consts[9]))
	ec = *(*int32)(unsafe.Add(a, uint32(lE)+64))
	m.StepsLeft = b - 1
	lF = Fn4885(m, l0, 169, eb, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lH == 512 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn4868(m, c+56, d5)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[8])) = 2
	m.StepsLeft = b - 1
	lK = Fn4883(m, c+80, i, 1, 0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[9]))
	lM = *(*int32)(unsafe.Add(a, uint32(ed)+64))
	lN = *(*int32)(unsafe.Add(a, uint32(ed)+68))
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if lO == 512 {
		goto bX
	}
	ee = 0
bY:
	if ee != 0 {
		goto bZ
	}
	y = lN + lM*28
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch lR - 512 {
	case 0:
		goto b0
	case 1, 2:
		goto b1
	case 3:
		goto b2
	default:
	}
bZ:
	m.StepsLeft = b - 1
	lS = Fn4885(m, c+32, 22, c+80, c+56)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
q:
	ei = 0
	m.StepsLeft = b - 1
	ej = Fn4885(m, ei, 31, c+32, ei)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ej)+27)) = uint8(ek)
	el = l0 + 8
	if ek == 1 {
		goto b3
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = l8
b4:
	*(*int32)(unsafe.Add(a, uint32(ej)+12)) = em
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	l9 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bj = mb
	au = ma
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bj == 0 {
		gU = ec
		goto C
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if mc == 0 {
		goto b6
	}
	md = *(*int32)(unsafe.Add(a, uint32(au)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	switch me - 2 {
	case 0, 2:
		goto b7
	default:
	}
b6:
	bj = bj - 1
	au = au + (l9<<1&8 ^ 24)
	goto b5
aw:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dX = c + 104
	le = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	lf = Fn4883(m, dX, le, 3, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, _consts[9]))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+64))
	m.StepsLeft = b - 1
	lj = Fn4885(m, l0, 169, dX, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	dY = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, dY, ld)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	dZ = 0
	m.StepsLeft = b - 1
	d0 = Fn4885(m, dZ, 31, dY, dZ)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d0)+27)) = uint8(d1)
	d2 = l0 + 8
	if d1 == 1 {
		goto b8
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = lp
b9:
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[9]))
	lq = *(*int32)(unsafe.Add(a, uint32(d4)+68))
	lr = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	*(*int32)(unsafe.Add(a, uint32(lq+li*28)+8)) = lr
	goto b
aR:
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if kT != 771 {
		goto F
	}
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(as)+2)))
	if kU == 1 {
		goto F
	}
	kV = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if kV != 0 {
		goto ca
	}
	if ar == 0 {
		goto r
	}
	dM = 8819878
cb:
	m.StepsLeft = b - 1
	Fn4517(m, 64, dM, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto B
aB:
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, kM)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if dL == 18 {
		goto a8
	}
	if dL == 1 {
		goto cc
	}
	m.StepsLeft = b - 1
	kP = Fn4885(m, l0, 51, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*int32)(unsafe.Add(a, uint32(kP)+16)) = kR
	goto b
aI:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4875(m, K)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch ky - 513 {
	case 0, 1:
		goto cd
	case 2:
		goto ce
	default:
	}
	m.StepsLeft = b - 1
	be = Fn4883(m, c+104, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if be == 0 {
		goto G
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(be)+24)))
	if kI != 87 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = 4
G:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kJ == 270 {
		goto cf
	}
	dK = 35
cg:
	m.StepsLeft = b - 1
	kK = Fn4885(m, l0, dK, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto b
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4875(m, J)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	switch kn - 513 {
	case 0, 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	m.StepsLeft = b - 1
	bd = Fn4883(m, c+104, J, 2, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if bd == 0 {
		goto H
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+24)))
	if kt != 87 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = 4
H:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ku == 272 {
		goto cj
	}
	dE = 37
ck:
	m.StepsLeft = b - 1
	kv = Fn4885(m, l0, dE, c+104, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto b
as:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, jN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jP == 1 {
		goto cl
	}
	j7 = *(*int32)(unsafe.Add(a, _consts[9]))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+64))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if j9 == 524 {
		goto cm
	}
	do = 47
cn:
	m.StepsLeft = b - 1
	aq = Fn4830(m, 0, do, c+104, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if kb == 2 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn24859(m, l0, aq, 2)
	a = m.M
	b = m.StepsLeft
cp:
	dq = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, dq, di)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = b - 1
	ds = Fn4830(m, dr, 52, dq, dr)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(ds)+27)) = uint8(dt)
	du = l0 + 8
	if dt == 1 {
		goto cq
	}
	ki = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = ki
cr:
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = dv
	dw = *(*int32)(unsafe.Add(a, _consts[9]))
	kj = *(*int32)(unsafe.Add(a, uint32(dw)+68))
	dx = kj + j8*28
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+24)))
	if kk == 42 {
		goto cs
	}
	dy = 8
ct:
	kl = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	*(*int32)(unsafe.Add(a, uint32(dx+dy))) = kl
	goto b
aA:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, jC)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jE != 1 {
		goto I
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	df = c + 112
	m.StepsLeft = b - 1
	jG = Fn4843(m, l0+8, jF, df)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		goto I
	}
	jI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jI)
	m.StepsLeft = b - 1
	Fn4700(m, df)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto b
aH:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, jt)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jv != 1 {
		goto J
	}
	de = c + 112
	m.StepsLeft = b - 1
	jw = Fn4842(m, l0+8, dd, de)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if jw == 0 {
		goto J
	}
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jy)
	m.StepsLeft = b - 1
	Fn4700(m, de)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto b
ar:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, jd)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4868(m, c+80, jc)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if jg != 1 {
		goto K
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jh != 1 {
		goto K
	}
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ji)
	db = l0 + 8
	ba = c + 88
	bb = c + 112
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jj == 522 {
		goto cu
	}
	m.StepsLeft = b - 1
	jm = Fn4769(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
cv:
	m.StepsLeft = b - 1
	Fn4700(m, bb)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, ba)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	goto b
aq:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, c+104, iG)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4868(m, c+80, iF)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iJ != 1 {
		goto s
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iK != 1 {
		goto s
	}
	c0 = c + 112
	c1 = c + 88
	m.StepsLeft = b - 1
	iL = Fn4841(m, l0+8, l, c0, c1)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto s
	}
	iN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iN)
	m.StepsLeft = b - 1
	Fn4700(m, c0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c1)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto b
ap:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4875(m, k)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if h2 == 512 {
		goto cw
	}
	cR = 0
cx:
	if cR != 0 {
		goto cy
	}
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	switch h5 - 512 {
	case 0:
		goto cz
	case 1, 2:
		goto cA
	case 3:
		goto cB
	default:
	}
cy:
	h6 = *(*int32)(unsafe.Add(a, _consts[14]))
	cS = c + 104
	m.StepsLeft = b - 1
	h7 = Fn4937(m, cS, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cT = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, cT, an)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ia = Fn4938(m, h6)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ic = Fn4885(m, l0, 26, cS, cT)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ic)+16)) = am
	goto b
at:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if hq == 71 {
		goto cC
	}
	m.StepsLeft = b - 1
	Fn4946(m, c+104, aT, 512)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
cD:
	cn = 0
	m.StepsLeft = b - 1
	w = Fn4885(m, l0, 68, cn, cn)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4955(m, w, c+104)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	if co == 1 {
		goto cE
	}
	cr = co
cF:
	switch cr & 255 {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
		g = e
	}
c:
	cQ = c + 80
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hY = Fn4962(m, cQ, hp, g, hX, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4897(m, cQ)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto b
ao:
	m.StepsLeft = b - 1
	Fn4904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
an:
	cm = 0
	m.StepsLeft = b - 1
	Fn4905(m, l0, l1, cm, cm)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto b
n:
	cl = 0
	m.StepsLeft = b - 1
	hl = Fn4883(m, l0, l1, cl, cl)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto b
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aS
	if ck&65280 != 0 {
		goto cI
	}
cJ:
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hk)
	goto b
cI:
	hj = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = hj + 1
	goto cJ
cC:
	m.StepsLeft = b - 1
	Fn4856(m, c+104, aT, 0)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto cD
L:
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+240))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+64))
	if hR != 2746 {
		g = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	if H == 0 {
		g = e
		goto c
	}
	aj = 1
	cM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cM&aj != 0 {
		al = aj
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	if cN == ak {
		al = aj
		goto t
	}
	if cM&4 != 0 {
		goto u
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	if hS&8 == 0 {
		goto u
	}
	if ak != 0 {
		goto cK
	}
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cO != 0 {
		goto cM
	}
	cP = H
cN:
	hU = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.StepsLeft = b - 1
	hV = Fn4473(m, hU, ak)
	a = m.M
	b = m.StepsLeft
	if hV != 0 {
		al = aj
		goto t
	}
u:
	al = 0
t:
	if al == 0 {
		g = e
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ai)+188))
	g = hW
	goto c
M:
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	if cL == 0 {
		g = e
		goto c
	}
	ai = cL
	goto L
cG:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hM&15 != 1 {
		g = e
		goto c
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a7 == a6 {
		a8 = a6
		goto N
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+6)))
	if hN&64 != 0 {
		a8 = a6
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if cJ == 0 {
		goto cO
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+16)))
	a8 = base.B2i32(hP&2 == 0)
N:
	cK = a8
cP:
	if cK == 0 {
		g = e
		goto c
	}
	goto M
cH:
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	hw = *(*int32)(unsafe.Add(a, _consts[9]))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+124))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = *(*int32)(unsafe.Add(a, uint32(hx+hy<<4)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ct == 0 {
		goto cQ
	}
	aU = ct
cR:
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aV+(hB|aU)<<2)))
	if cu == -1 {
		goto O
	}
	aW = cu + aV
	cv = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if cv == j {
		aY = aW
		goto P
	}
	ag = aW
	ah = cv
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.B2i32(ah == 0)|base.B2i32(hC != aU) != 0 {
		goto Q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cw != hD {
		goto Q
	}
	m.StepsLeft = b - 1
	hE = Fn24540(m, ah+16, j+16, cw)
	a = m.M
	b = m.StepsLeft
	if hE == 0 {
		aY = ag
		goto P
	}
Q:
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cx == -1 {
		goto O
	}
	aX = cx + aV
	cy = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if cy != j {
		ag = aX
		ah = cy
		goto cS
	}
	aY = aX
P:
	aZ = aY
cT:
	if aZ != 0 {
		goto cU
	}
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	if cC == 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if x != hJ {
		g = e
		goto c
	}
	cE = 16
	cF = cD + cE
	cG = j + cE
	if cF == cG {
		goto cV
	}
	a1 = cF
	a2 = cG
	a3 = x
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 0 {
		goto cX
	}
	a4 = 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[17]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[17]))))
	if cH == cI {
		a1 = a1 + a4
		a2 = a2 + a4
		a3 = a3 - a4
		goto cW
	}
	a5 = cH - cI
R:
	if a5 == 0 {
		goto M
	}
	g = e
	goto c
cE:
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+56))
	*(*int32)(unsafe.Add(a, uint32(cp)+56)) = cq + 4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cq
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	cr = hv
	goto cF
cQ:
	m.StepsLeft = b - 1
	hz = Fn4538(m, j)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = hA
	goto cR
O:
	aZ = 0
	goto cT
cU:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hF = *(*int32)(unsafe.Add(a, _consts[9]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+104))
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if hH == 1 {
		goto cY
	}
	if cz&8192 != 0 {
		goto cZ
	}
	cA = 0
c0:
	cB = cA
c1:
	if cB == 0 {
		ai = a0
		goto L
	}
	g = e
	goto c
cY:
	cB = int32(uint32(cz&16) >> 4)
	goto c1
cZ:
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+320))
	cA = base.B2i32(hI != hG)
	goto c0
cV:
	a5 = 0
	goto R
cX:
	a5 = base.B2i32(uint32(x) < uint32(x)) - base.B2i32(uint32(x) < uint32(x))
	goto R
cO:
	hO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	cK = base.B2i32(hO != 0)
	goto cP
cK:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if hT&8 == 0 {
		goto u
	}
	goto cL
cM:
	cP = cO
	goto cN
cA:
	iw = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ix = Fn4941(m, l0, k, 2)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	cY = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, cY, an)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn4938(m, iw)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = 28
	*(*uint8)(unsafe.Add(a, uint32(ap)+24)) = uint8(iB)
	cZ = 2
	*(*uint8)(unsafe.Add(a, uint32(ap)+27)) = uint8(cZ)
	iC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cZ)
	m.StepsLeft = b - 1
	iD = Fn4908(m, cY)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+16)) = iC
	goto b
cz:
	io = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ip = Fn4939(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	cW = c + 80
	m.StepsLeft = b - 1
	Fn4940(m, cW, an, k)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn4938(m, io)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(a9)+27)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = am
	it = 27
	*(*uint8)(unsafe.Add(a, uint32(a9)+24)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cX)
	m.StepsLeft = b - 1
	iu = Fn4908(m, cW)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
cB:
	ie = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ig = Fn4937(m, l0, k, 2, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	cU = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, cU, an)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn4938(m, ie)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = 29
	*(*uint8)(unsafe.Add(a, uint32(ao)+24)) = uint8(ik)
	cV = 2
	*(*uint8)(unsafe.Add(a, uint32(ao)+27)) = uint8(cV)
	il = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cV)
	m.StepsLeft = b - 1
	im = Fn4908(m, cU)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(im)+16)) = il
	goto b
cw:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	h4 = Fn4942(m, h3)
	a = m.M
	b = m.StepsLeft
	cR = h4
	goto cx
s:
	if l&65534 == 16 {
		goto c2
	}
	if l != 8 {
		I = l
		goto k
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iY != 1 {
		goto v
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	switch iZ - 6 {
	case 0:
		goto v
	case 1:
		goto c3
	default:
	}
	m.StepsLeft = b - 1
	Fn4718(m, c+112)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
v:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i3 != 1 {
		goto w
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch i4 - 6 {
	case 0:
		goto w
	case 1:
		goto c4
	default:
	}
	m.StepsLeft = b - 1
	Fn4718(m, c+88)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
w:
	c8 = 8
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if i8 == 1 {
		goto c5
	}
	c9 = c8
c6:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if i9 != 1 {
		goto c7
	}
	da = c9
c8:
	I = da
k:
	m.StepsLeft = b - 1
	ja = Fn4885(m, l0, I&255, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto b
c2:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if iQ == 1 {
		goto c9
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if iU != 1 {
		I = l
		goto k
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uint32((iV-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iW = Fn4885(m, l0, 123, c+104, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if l == 16 {
		goto da
	}
	c5 = int32(int64(int32(-1)<<(uint(c4)%32)) + int64(int32(1022)))
db:
	*(*int32)(unsafe.Add(a, uint32(iW)+16)) = c5
	goto b
c9:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if uint32((iR-4)&255) < 253 {
		I = l
		goto k
	}
	m.StepsLeft = b - 1
	iS = Fn4885(m, l0, 123, c+80, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if l == 16 {
		goto dc
	}
	c3 = int32(int64(int32(-1)<<(uint(c2)%32)) + int64(int32(1022)))
dd:
	*(*int32)(unsafe.Add(a, uint32(iS)+16)) = c3
	goto b
dc:
	c3 = int32(1) << (uint(c2) % 32)
	goto dd
da:
	c5 = int32(1) << (uint(c4) % 32)
	goto db
c3:
	c6 = c + 104
	m.StepsLeft = b - 1
	i0 = Fn4885(m, c6, 51, c6, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = 6
	goto v
c4:
	c7 = c + 80
	m.StepsLeft = b - 1
	i5 = Fn4885(m, c7, 51, c7, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5)+16)) = 6
	goto w
c5:
	c9 = 53
	goto c6
c7:
	da = c8
	goto c8
K:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if jq == 522 {
		goto de
	}
	dc = 21
df:
	m.StepsLeft = b - 1
	jr = Fn4885(m, l0, dc, c+80, c+104)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto b
cu:
	m.StepsLeft = b - 1
	jk = Fn4768(m, db, ba, bb)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto cv
de:
	dc = 20
	goto df
J:
	m.StepsLeft = b - 1
	jA = Fn4885(m, l0, dd&255, c+104, 0)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dg)
	if jK == 259 {
		goto dg
	}
	dh = -1
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dh
	m.StepsLeft = b - 1
	jL = Fn4885(m, l0, 3, c+104, c+80)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
dg:
	dh = dg
	goto dh
cl:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if dj == 524 {
		goto di
	}
	dk = dj
dj:
	if dk&65535 != 525 {
		goto S
	}
	m.StepsLeft = b - 1
	jT = Fn4739(m, c+112)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT == 0 {
		goto S
	}
dk:
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jV)
	m.StepsLeft = b - 1
	jW = Fn4739(m, c+112)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto dl
	}
	dl = 2
dm:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dl
T:
	m.StepsLeft = b - 1
	Fn4700(m, c+112)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	Fn4868(m, c+80, di)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if jZ == 1 {
		goto dn
	}
	m.StepsLeft = b - 1
	j4 = Fn4885(m, l0, 52, c+80, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto T
di:
	m.StepsLeft = b - 1
	jQ = Fn4739(m, c+112)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ == 0 {
		goto dk
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	dk = jS
	goto dj
dl:
	dl = 3
	goto dm
dn:
	j0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j0)
	dm = c + 88
	m.StepsLeft = b - 1
	j1 = Fn4739(m, dm)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto do
	}
	dn = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dn
	m.StepsLeft = b - 1
	Fn4700(m, dm)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto T
do:
	dn = 3
	goto dp
cm:
	do = 46
	goto cn
co:
	dp = 2
	*(*uint8)(unsafe.Add(a, uint32(aq)+27)) = uint8(dp)
	kc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = kc
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dp)
	kd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kd
	goto cp
cq:
	m.StepsLeft = b - 1
	kg = Fn4832(m, du)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	dv = kg
	goto cr
cs:
	dy = 4
	goto ct
ci:
	bc = 0
	m.StepsLeft = b - 1
	dC = Fn4880(m, bc, J, 2, bc, bc)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kr == 272 {
		goto dq
	}
	dD = 41
dr:
	*(*uint8)(unsafe.Add(a, uint32(dC)+24)) = uint8(dD)
	m.StepsLeft = b - 1
	Fn24859(m, l0, dC, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ch:
	dz = 0
	m.StepsLeft = b - 1
	dA = Fn4879(m, dz, J, 2, dz)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if kp == 272 {
		goto ds
	}
	dB = -121
dt:
	*(*uint8)(unsafe.Add(a, uint32(dA)+24)) = uint8(dB)
	m.StepsLeft = b - 1
	Fn24859(m, l0, dA, 2)
	a = m.M
	b = m.StepsLeft
	goto b
ds:
	dB = -122
	goto dt
dq:
	dD = 40
	goto dr
cj:
	dE = 36
	goto ck
ce:
	dH = 0
	m.StepsLeft = b - 1
	dI = Fn4880(m, l0, K, 2, dH, dH)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kF = 2
	*(*uint8)(unsafe.Add(a, uint32(dI)+27)) = uint8(kF)
	if kE == 270 {
		goto du
	}
	dJ = 39
dv:
	*(*uint8)(unsafe.Add(a, uint32(dI)+24)) = uint8(dJ)
	kG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kG)
	goto b
cd:
	m.StepsLeft = b - 1
	dF = Fn4879(m, l0, K, 2, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	kB = 2
	*(*uint8)(unsafe.Add(a, uint32(dF)+27)) = uint8(kB)
	if kA == 270 {
		goto dw
	}
	dG = -123
dx:
	*(*uint8)(unsafe.Add(a, uint32(dF)+24)) = uint8(dG)
	kC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kC)
	goto b
dw:
	dG = -124
	goto dx
du:
	dJ = 38
	goto dv
cf:
	dK = 34
	goto cg
cc:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8761236, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
r:
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = c + 104
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4868(m, dN, kZ)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[9]))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+64))
	m.StepsLeft = b - 1
	k3 = Fn4885(m, l0, 152, dN, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dO = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, dO, kY)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = b - 1
	dQ = Fn4885(m, dP, 31, dO, dP)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+27)) = uint8(dR)
	dS = l0 + 8
	if dR == 1 {
		goto dy
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = k9
dz:
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = dT
	dU = *(*int32)(unsafe.Add(a, _consts[9]))
	la = *(*int32)(unsafe.Add(a, uint32(dU)+68))
	dV = la + k2*28
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+24)))
	if lb == 42 {
		goto dA
	}
	dW = 8
dB:
	lc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	*(*int32)(unsafe.Add(a, uint32(dV+dW))) = lc
	goto b
F:
	if ar != 0 {
		goto B
	}
	goto r
ca:
	if ar != 0 {
		dM = 8819663
		goto cb
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8819775, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto r
dy:
	m.StepsLeft = b - 1
	k7 = Fn4832(m, dS)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	dT = k7
	goto dz
dA:
	dW = 4
	goto dB
b8:
	m.StepsLeft = b - 1
	ln = Fn4832(m, d2)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d3 = ln
	goto b9
bT:
	d8 = 1
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4940(m, c+56, d5, i)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto bW
b1:
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eh)
	l2 = 24
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(l2)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eh)
	m.StepsLeft = b - 1
	l3 = Fn4908(m, c+56)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	sW = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sY
	goto q
b0:
	eg = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(eg)
	lX = 23
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lX)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(eg)
	m.StepsLeft = b - 1
	lY = Fn4908(m, c+56)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	sT = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sV
	goto q
b2:
	ef = 2
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(ef)
	lU = 25
	*(*uint8)(unsafe.Add(a, uint32(y-4))) = uint8(lU)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(ef)
	m.StepsLeft = b - 1
	lV = Fn4908(m, c+56)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = sS
	goto q
bX:
	lP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	lQ = Fn4942(m, lP)
	a = m.M
	b = m.StepsLeft
	ee = lQ
	goto bY
b3:
	m.StepsLeft = b - 1
	l6 = Fn4832(m, el)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	em = l6
	goto b4
b7:
	m.StepsLeft = b - 1
	mf = Fn4892(m, 0)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[9]))
	mh = *(*int32)(unsafe.Add(a, uint32(en)+68))
	eo = mh + ec*28
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+24)))
	if mi == 42 {
		goto dC
	}
	ep = 8
dD:
	mj = *(*int32)(unsafe.Add(a, uint32(en)+64))
	*(*int32)(unsafe.Add(a, uint32(eo+ep))) = mj
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	mk = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ml = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bl = mm
	av = ml
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl == 0 {
		goto dF
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(av+8))))
	if mn == 0 {
		goto U
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	switch mo - 2 {
	case 0, 2:
		goto dG
	default:
	}
U:
	bl = bl - 1
	av = av + (mk<<1&8 ^ 24)
	goto dE
dC:
	ep = 4
	goto dD
dF:
	gU = mf
	goto C
dG:
	er = 0
	m.StepsLeft = b - 1
	mp = Fn4830(m, er, 70, eq, er)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto U
bQ:
	ev = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, ev, eu)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	bn = ev
	goto bR
bS:
	ew = mw & 4096
	if ew == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	mz = Fn4888(m, r)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	mA = Fn4887(m, r)
	a = m.M
	b = m.StepsLeft
	ex = mA
dI:
	if ex == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn4882(m, r)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	ey = 1
	m.StepsLeft = b - 1
	mC = Fn4883(m, c+104, r, ey, ey)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
dJ:
	m.StepsLeft = b - 1
	mF = Fn4885(m, l0, 160, c+104, bn)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if ew == 0 {
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if base.B2i32(uint32(bo-768) < 3)|base.B2i32(bo == 516)|base.B2i32(bo == 550) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(mF)+16)) = 1
	goto b
V:
	m.StepsLeft = b - 1
	Fn4868(m, c+104, r)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto dJ
dH:
	ex = 1
	goto dI
bO:
	m.StepsLeft = b - 1
	Fn4897(m, eA)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	mV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(mV)
	goto b
bP:
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+26)) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	m0 = Fn4916(m, mZ)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = m0
	eC = *(*int32)(unsafe.Add(a, _consts[9]))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	*(*int32)(unsafe.Add(a, uint32(eC)+56)) = eD + 4
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = eD
	goto b
bA:
	if v == 263 {
		goto dK
	}
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8990378, 0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	eG = Fn601(m, 269, f)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	nb = 14
	*(*uint16)(unsafe.Add(a, uint32(eG)+2)) = uint16(nb)
	m.StepsLeft = b - 1
	Fn4868(m, l0, eG)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
bB:
	nj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nj)
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if nk == 264 {
		goto dL
	}
	eI = 2
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI
	goto b
dL:
	eI = 3
	goto dM
bC:
	nm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	nn = Fn4942(m, nm)
	a = m.M
	b = m.StepsLeft
	eJ = nn
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eK == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn4868(m, c+104, eK)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if np != 1 {
		goto W
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if nq == 6 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn4718(m, c+112)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
W:
	m.StepsLeft = b - 1
	ns = Fn4885(m, l0, 114, c+104, 0)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(ns)+16)) = base.B2i32(nu == 263) | 2
	goto b
bF:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	ny = nx | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ny)
	goto bG
bJ:
	eU = 0
	m.StepsLeft = b - 1
	eV = Fn4880(m, l0, f, 3, eU, eU)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = 180
	*(*uint8)(unsafe.Add(a, uint32(eV)+24)) = uint8(nU)
	o = eV
	goto f
bI:
	m.StepsLeft = b - 1
	eT = Fn4879(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = 148
	*(*uint8)(unsafe.Add(a, uint32(eT)+24)) = uint8(nS)
	o = eT
	goto f
bH:
	m.StepsLeft = b - 1
	eS = Fn4878(m, l0, f, 3, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = 115
	*(*uint8)(unsafe.Add(a, uint32(eS)+24)) = uint8(nQ)
	o = eS
	goto f
bK:
	eN = 1
	goto bL
bM:
	eO = 0
	m.StepsLeft = b - 1
	nG = Fn4830(m, l0, 186, eO, eO)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, _consts[9]))
	nI = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = nI | 131072
	o = nG
	goto f
bN:
	m.StepsLeft = b - 1
	nL = Fn4830(m, l0, 154, eQ, 0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	o = nL
	goto f
by:
	eY = 0
	m.StepsLeft = b - 1
	n0 = Fn4877(m, l0, bt, eY, eY)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	goto bz
bv:
	ok = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ok)
	goto b
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bu)))
	if T == 0 {
		goto dN
	}
dO:
	ay = *(*int32)(unsafe.Add(a, uint32(T)+8))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if on == 258 {
		goto dP
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bx == 0 {
		goto dQ
	}
	p = c + 80
	m.StepsLeft = b - 1
	Fn4868(m, p, bx)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oy != 1 {
		n = p
		goto d
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if oz != 6 {
		n = p
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	by = int32(*(*int8)(unsafe.Add(a, uint32(az)+16)))
	if 57 < by {
		n = p
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if by <= 47 {
		goto dR
	}
dS:
	aA = az + 16
	e6 = c + 104
	U = 0
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bA = base.B2i32(oB == 45)
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aA+bA))))
	if base.B2i32(bB == 48)&base.B2i32(2 <= uint32(bz)) != 0 {
		B = U
		goto e
	}
	e7 = bz - bA
	e8 = 10
	if base.B2i32(e8 < e7)|base.B2i32(e7 == e8)&base.B2i32(51 <= bB) != 0 {
		B = U
		goto e
	}
	A = bB - 48
	aB = bA + 1
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = A
	if bz == aB {
		goto dU
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aB))))
	e9 = (oD - 48) & 255
	if 9 < uint32(e9) {
		B = U
		goto e
	}
	A = A*10 + e9
	aB = aB + 1
	goto dT
dN:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8467180, 0)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto dO
g:
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = R + 1
	bu = bu + 4
	e1 = oV
	S = X
	s = Y
	goto bw
dP:
	m.StepsLeft = b - 1
	Fn4868(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if R == 0 {
		goto dV
	}
	bv = S
dW:
	e3 = 0
	m.StepsLeft = b - 1
	bw = Fn4830(m, e3, 147, c+104, e3)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+27)) = uint8(e4)
	if e4 == 1 {
		goto dX
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ow
	X = bv
	Y = s
	goto g
dV:
	op = *(*int32)(unsafe.Add(a, _consts[9]))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+64))
	e2 = 0
	m.StepsLeft = b - 1
	or = Fn4885(m, l0, 71, e2, e2)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	bv = oq
	goto dW
dX:
	m.StepsLeft = b - 1
	ou = Fn4832(m, Q)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ou
	X = bv
	Y = s
	goto g
d:
	if e5 != 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	Fn4868(m, c+104, ay)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
dZ:
	if R == 0 {
		goto d0
	}
	m.StepsLeft = b - 1
	V = Fn4830(m, 0, 72, c+104, n)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(V)+27)) = uint8(fc)
	if fc == 1 {
		goto d1
	}
	oR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oR
	aC = V
	W = S
X:
	oS = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = oS | base.B2i32(e5 != fd)
	if bx == fd {
		X = W
		Y = s
		goto g
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if oT != 1 {
		X = W
		Y = s
		goto g
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	X = W
	Y = base.B2i32(oU != 6) & s
	goto g
dQ:
	n = 0
	goto d
dR:
	if by != 45 {
		n = p
		goto d
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if uint32((oA-58)&255) < 246 {
		n = p
		goto d
	}
	goto dS
d2:
	if B == 0 {
		n = p
		goto d
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+88)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	oF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oF
	n = p
	goto d
e:
	goto d2
dU:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if oC == 45 {
		goto d3
	}
	if A < 0 {
		B = U
		goto e
	}
d4:
	B = 1
	goto e
d3:
	if A-1 < 0 {
		B = U
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0 - A
	goto d4
dY:
	m.StepsLeft = b - 1
	Fn4875(m, ay)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	fa = 1
	m.StepsLeft = b - 1
	oH = Fn4883(m, c+104, ay, fa, fa)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto dZ
d0:
	oK = *(*int32)(unsafe.Add(a, _consts[9]))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+64))
	m.StepsLeft = b - 1
	fb = Fn4885(m, l0, 71, c+104, n)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(fb)+16)) = oN << 2
	aC = fb
	W = oL
	goto X
d1:
	m.StepsLeft = b - 1
	oP = Fn4832(m, Q)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = oP
	aC = V
	W = S
	goto X
bt:
	o1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = o1 + 1
	goto bu
br:
	o7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o7)
	goto b
bs:
	ff = 0
	m.StepsLeft = b - 1
	o9 = Fn4885(m, l0, 157, ff, ff)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fh = *(*int32)(unsafe.Add(a, _consts[13]))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+260))
	bC = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if fg == bC {
		goto d5
	}
	Z = fg
	bD = fh
d6:
	fk = *(*int32)(unsafe.Add(a, uint32(bD)+264))
	pe = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if pe == Z {
		goto d7
	}
	aF = Z
	fm = bD
d8:
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	pi = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if pi != aF {
		goto d9
	}
	fo = 16
	m.StepsLeft = b - 1
	pj = Fn4749(m, C+fo, aF, fn+fo, aF)
	a = m.M
	b = m.StepsLeft
	if pj != 0 {
		goto ea
	}
	fp = 3
eb:
	aG = fp
x:
	*(*int32)(unsafe.Add(a, uint32(o9)+4)) = aG
	goto b
d5:
	fj = 16
	m.StepsLeft = b - 1
	pb = Fn4749(m, C+fj, bC, fi+fj, bC)
	a = m.M
	b = m.StepsLeft
	if pb != 0 {
		pc = *(*int32)(unsafe.Add(a, _consts[13]))
		pd = *(*int32)(unsafe.Add(a, uint32(C)+12))
		Z = pd
		bD = pc
		goto d6
	}
	aG = 1
	goto x
d7:
	fl = 16
	m.StepsLeft = b - 1
	pf = Fn4749(m, C+fl, Z, fk+fl, Z)
	a = m.M
	b = m.StepsLeft
	if pf != 0 {
		pg = *(*int32)(unsafe.Add(a, _consts[13]))
		ph = *(*int32)(unsafe.Add(a, uint32(C)+12))
		aF = ph
		fm = pg
		goto d8
	}
	aG = 2
	goto x
d9:
	aG = 0
	goto x
ea:
	fp = 0
	goto eb
y:
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = bF + 1
	h = bN
	ft = ql
	D = bO
	bG = bG + 4
	t = bP
	bH = bQ
	goto bi
Y:
	m.StepsLeft = b - 1
	Fn4700(m, bE)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	bN = h
	bO = D
	bP = t
	bQ = bH
	goto y
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI)+2)))
	if bJ&3 == 0 {
		goto z
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if base.B2i32(bK != 512)&base.B2i32(bK != 256) != 0 {
		goto z
	}
	if bJ&1 != 0 {
		goto ec
	}
	if base.B2i32(bJ&2 == 0)|base.B2i32(bK != 256) != 0 {
		goto z
	}
	fu = 8788694
ed:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, fu, 0)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	Fn4868(m, c+104, bI)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ps == 1 {
		goto ee
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if h == 0 {
		goto ef
	}
	if fx != 1 {
		bL = D
		aH = h
		goto Z
	}
	pF = *(*int32)(unsafe.Add(a, _consts[9]))
	fz = D
	fA = pF
eg:
	pG = *(*int32)(unsafe.Add(a, uint32(fA)+68))
	m.StepsLeft = b - 1
	pH = Fn4978(m, pG+t*28, l0, h, c+80)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	pJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pJ)
	bL = fz
	aH = h + 1
Z:
	m.StepsLeft = b - 1
	pK = Fn4975(m, l0, aH, c+104)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	bN = aH + 1
	bO = bL
	bP = t
	bQ = pK
	goto y
ec:
	fu = 8788777
	goto ed
ee:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if pt != 6 {
		goto eh
	}
ei:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+112))
	pv = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	if pv == 0 {
		goto Y
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pw == 1 {
		goto ej
	}
	pz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(pz)
	s0 = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = s0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fv
	pA = *(*int32)(unsafe.Add(a, _consts[9]))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+64))
	m.StepsLeft = b - 1
	fw = Fn4831(m)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 0
	*(*uint8)(unsafe.Add(a, uint32(fw)+24)) = uint8(pD)
	bN = h
	bO = D
	bP = pB
	bQ = fw
	goto y
eh:
	m.StepsLeft = b - 1
	Fn4718(m, bE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto ei
ej:
	m.StepsLeft = b - 1
	px = Fn4748(m, fr, fr, bE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto Y
ef:
	fy = *(*int32)(unsafe.Add(a, _consts[9]))
	if fx != 1 {
		pE = *(*int32)(unsafe.Add(a, uint32(fy)+64))
		bL = pE
		aH = 0
		goto Z
	}
	fz = t
	fA = fy
	goto eg
bk:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fB)
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if pM == fB {
		goto ek
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[19]))
	fC = pQ
	fD = 6
el:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fC
	pR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(pR)+64)) = t - 1
	goto b
ek:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fC = pO
	fD = pP
	goto el
bl:
	aI = h
	d = bH
	goto bm
A:
	goto b
aa:
	goto A
em:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	qh = 51
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(qh)
	qi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qj
	m.StepsLeft = b - 1
	Fn4903(m, l0, d)
	a = m.M
	b = m.StepsLeft
	goto aa
bo:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fI
	p8 = 53
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(p8)
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+26)))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p9)
	qa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = qa
	m.StepsLeft = b - 1
	Fn4903(m, l0, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fI
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -1
	goto A
bn:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if fE != 1 {
		goto em
	}
	pZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(pZ)
	p0 = 57623092
	p1 = *(*int32)(unsafe.Add(a, _consts[9]))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+124))
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = 4
	fG = p2 + p3<<(uint(fF)%32)
	s1 = *(*int64)(unsafe.Add(a, uint32(fG)))
	p4 = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s1
	p5 = *(*int32)(unsafe.Add(a, _consts[9]))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+124))
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(p6+p7<<(uint(fF)%32))+8)) = fH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -1
	goto A
bq:
	E = d - 24
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = E + 24
	if fL == u {
		goto aa
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(fL-4))))
	switch qd - 54 {
	case 0:
		goto eo
	case 1:
		goto ep
	default:
	}
l:
	E = E - 28
	goto en
eo:
	fN = E + 8
	qf = *(*int32)(unsafe.Add(a, uint32(fN)))
	if qf != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = aa
	goto l
ep:
	fM = E + 8
	qe = *(*int32)(unsafe.Add(a, uint32(fM)))
	if qe != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	*(*int32)(unsafe.Add(a, uint32(fM))) = aa
	goto l
bd:
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	fR = fQ + 8
	bS = qm
	goto be
E:
	aJ = fS
	goto p
bg:
	fS = 8667596
	goto E
bf:
	aJ = 8681743
	goto p
bh:
	qn = *(*int32)(unsafe.Add(a, uint32(fR)))
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	aJ = qp + 16
	goto p
a4:
	qA = *(*int32)(unsafe.Add(a, uint32(bU)))
	fW = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	if fW != 0 {
		goto eq
	}
	fX = F
er:
	bT = bT - 1
	F = fX
	bU = bU + 4
	goto a3
eq:
	qB = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	fX = qB + F
	goto er
D:
	bX = qC & base.B2i32(1 < uint32(F))
	bY = ab
	bZ = f0
	aL = e
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bZ == 0 {
		goto et
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	qW = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	f5 = base.B2i32(qW == 0)
	if aL&f5 != 0 {
		goto eu
	}
	bY = bY + 4
	bZ = bZ - 1
	aL = f5 | aL
	goto es
ev:
	qJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f0 = qJ
	goto D
ab:
	goto ev
a6:
	bW = 0
	aK = bV + 12
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if !(uint32(bW) < uint32(qE)) {
		qI = *(*int32)(unsafe.Add(a, uint32(q)+8))
		fZ = qI
		goto a7
	}
	m.StepsLeft = b - 1
	Fn4839(m, aK)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	if qG != 64 {
		goto ab
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+16)))
	switch qH - 4 {
	case 0, 2:
	default:
		goto ab
	}
	bW = bW + 1
	aK = aK + 4
	goto ew
eu:
	sc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	*(*int32)(unsafe.Add(a, _consts[7])) = sc
	m.StepsLeft = b - 1
	Fn4519(m, 64, 8611381, 0)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ri = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	b9 = Fn5035(m, 4, ri, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	if aL&1 == 0 {
		goto ex
	}
ey:
	gp = l0 + 8
	gq = 0
	aQ = gq
	gr = 1
	af = gq
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(gs) <= uint32(aQ) {
		goto eA
	}
	gu = aQ << 2
	gv = *(*int32)(unsafe.Add(a, uint32(ab+gu)))
	rw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	if cb != 0 {
		goto eB
	}
	if bX == 0 {
		goto eC
	}
eD:
	if G == 0 {
		cf = af
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, _consts[9]))
	rO = *(*int32)(unsafe.Add(a, uint32(gE)+68))
	rP = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	*(*int32)(unsafe.Add(a, uint32(rO+b7*28)+16)) = rP
	cf = af
ad:
	gF = c + 56
	m.StepsLeft = b - 1
	Fn4868(m, gF, rw)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if gr&1 != 0 {
		goto eE
	}
	gG = 0
	m.StepsLeft = b - 1
	cg = Fn4830(m, gG, 31, c+56, gG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(cg)+27)) = uint8(gH)
	if gH == 1 {
		goto eF
	}
	rW = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rW
ae:
	gI = 0
	m.StepsLeft = b - 1
	rX = Fn4892(m, gI)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b9+gu))) = rX
	aQ = aQ + 1
	gr = gI
	af = cf
	goto ez
eG:
	m.StepsLeft = b - 1
	f6 = Fn5035(m, 4, F, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	f7 = 0
	aM = f7
	aN = f7
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aM) < uint32(qY) {
		goto eI
	}
	gg = 0
	m.StepsLeft = b - 1
	rg = Fn4892(m, gg)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	b7 = -1
	G = gg
	ae = f6
	b8 = rg
	goto ac
et:
	if bX == 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	b0 = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	f1 = 0
	m.StepsLeft = b - 1
	Fn4557(m, b0, F, f1, f1)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b0
	qM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(qM)
	m.StepsLeft = b - 1
	b1 = Fn4830(m, 0, 195, c+104, c+56)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+25)))
	if qO != 1 {
		b3 = b2
		goto af
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b2)+124))
	qQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f2 = qP + qQ<<4
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+9)))
	if qR == 0 {
		b3 = b2
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	qS = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = qS + 1
	qT = *(*int32)(unsafe.Add(a, _consts[9]))
	b3 = qT
af:
	qU = *(*int32)(unsafe.Add(a, uint32(b3)+68))
	qV = base.I32_div_s(b1-qU, int32(28))
	b7 = qV
	G = b0
	ae = e
	b8 = 0
	goto ac
eI:
	qZ = *(*int32)(unsafe.Add(a, uint32(ab+aM<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if b4 != 0 {
		goto eJ
	}
	gf = aN
eK:
	aM = aM + 1
	aN = gf
	goto eH
eJ:
	aO = 0
	b5 = f6 + aN<<2
	b6 = b4 + 12
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if !(uint32(aO) < uint32(q0)) {
		gf = aO + aN
		goto eK
	}
	f8 = c + 56
	q1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	Fn4868(m, f8, q1)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if q3&6 != 0 {
		goto eM
	}
	f9 = 16
eN:
	m.StepsLeft = b - 1
	aP = Fn4830(m, 0, f9, c+104, f8)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*uint8)(unsafe.Add(a, uint32(aP)+27)) = uint8(ga)
	if ga == 1 {
		goto eO
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gb = q7
eP:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gb
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+25)))
	if q8 != 1 {
		goto ag
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[9]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+124))
	rb = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gc = ra + rb<<4
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+9)))
	if rc == 0 {
		goto ag
	}
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	rd = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = rd + 1
ag:
	m.StepsLeft = b - 1
	re = Fn4894(m, 44, c+80, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = re
	ge = 4
	aO = aO + 1
	b5 = b5 + ge
	b6 = b6 + ge
	goto eL
eM:
	f9 = 196
	goto eN
eO:
	m.StepsLeft = b - 1
	q5 = Fn4832(m, c+88)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	gb = q5
	goto eP
ex:
	if bX == 0 {
		goto eQ
	}
eR:
	if G != 0 {
		goto eS
	}
eT:
	gl = 0
	m.StepsLeft = b - 1
	ca = Fn4830(m, gl, 197, c+104, gl)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+25)))
	if rq != 1 {
		goto ah
	}
	rr = *(*int32)(unsafe.Add(a, _consts[9]))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+124))
	rt = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	gm = rs + rt<<4
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+9)))
	if ru == 0 {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	rv = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = rv + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = 1
	goto ey
eQ:
	gh = *(*int32)(unsafe.Add(a, _consts[9]))
	rk = *(*int32)(unsafe.Add(a, uint32(gh)+68))
	gi = rk + b8*28
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+24)))
	if rl == 42 {
		goto eU
	}
	gj = 8
eV:
	rm = *(*int32)(unsafe.Add(a, uint32(gh)+64))
	*(*int32)(unsafe.Add(a, uint32(gi+gj))) = rm
	goto eR
eU:
	gj = 4
	goto eV
eS:
	gk = *(*int32)(unsafe.Add(a, _consts[9]))
	rn = *(*int32)(unsafe.Add(a, uint32(gk)+68))
	ro = *(*int32)(unsafe.Add(a, uint32(gk)+64))
	*(*int32)(unsafe.Add(a, uint32(rn+b7*28)+16)) = ro
	goto eT
eW:
	ch = b9
	ci = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(ci) < uint32(rZ) {
		goto eY
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if gM&6 != 0 {
		goto eZ
	}
	if gM != 1 {
		goto m
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if r6 == 0 {
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r7 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto m
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4699(m, r8)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
m:
	if ae != 0 {
		goto e0
	}
e1:
	m.StepsLeft = b - 1
	Fn4984(m, b9)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	goto b
eA:
	if gs == 0 {
		goto e2
	}
e3:
	goto eW
e2:
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gt
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gt)
	goto e3
e4:
	cf = aR + af
	goto ad
eB:
	cc = cb + 12
	aR = 0
	cd = ae + af<<2
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if uint32(rx) <= uint32(aR) {
		goto e4
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ae != 0 {
		goto e6
	}
e7:
	if G == 0 {
		goto ai
	}
	rC = *(*int32)(unsafe.Add(a, _consts[9]))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = rD
	gz = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gz
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	if rE == gz {
		goto e8
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rJ = Fn4589(m, G, rI, c+56)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
ai:
	gA = 4
	cc = cc + gA
	aR = aR + 1
	cd = cd + gA
	goto e5
e6:
	ry = *(*int32)(unsafe.Add(a, uint32(cd)))
	gw = *(*int32)(unsafe.Add(a, _consts[9]))
	rz = *(*int32)(unsafe.Add(a, uint32(gw)+68))
	gx = rz + ry*28
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+24)))
	if rA == 42 {
		goto e9
	}
	gy = 8
fa:
	rB = *(*int32)(unsafe.Add(a, uint32(gw)+64))
	*(*int32)(unsafe.Add(a, uint32(gx+gy))) = rB
	goto e7
e9:
	gy = 4
	goto fa
e8:
	rF = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	m.StepsLeft = b - 1
	rG = Fn4601(m, G, rF, c+56)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	goto ai
eC:
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	rL = *(*int32)(unsafe.Add(a, uint32(gB)+68))
	gC = rL + b8*28
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+24)))
	if rM == 42 {
		goto fb
	}
	gD = 8
fc:
	rN = *(*int32)(unsafe.Add(a, uint32(gB)+64))
	*(*int32)(unsafe.Add(a, uint32(gC+gD))) = rN
	goto eD
fb:
	gD = 4
	goto fc
eE:
	m.StepsLeft = b - 1
	rR = Fn4885(m, l0, 31, gF, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto ae
eF:
	m.StepsLeft = b - 1
	rU = Fn4832(m, gp)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = rU
	goto ae
eY:
	r0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	r1 = *(*int32)(unsafe.Add(a, uint32(gJ)+68))
	gK = r1 + r0*28
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+24)))
	if r2 == 42 {
		goto fd
	}
	gL = 8
fe:
	r3 = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	*(*int32)(unsafe.Add(a, uint32(gK+gL))) = r3
	ch = ch + 4
	ci = ci + 1
	goto eX
fd:
	gL = 4
	goto fe
eZ:
	gN = 0
	m.StepsLeft = b - 1
	r4 = Fn4830(m, gN, 70, c+104, gN)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r4)+16)) = 2
	goto m
e0:
	m.StepsLeft = b - 1
	Fn4984(m, ae)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto e1
aU:
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(sm)
	goto b
a1:
	gX = 4
	goto a2
aV:
	g2 = 4
	goto aW
aX:
	m.StepsLeft = b - 1
	sJ = Fn4832(m, g7)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	g8 = sJ
	goto aY
aZ:
	hb = 4
	goto a0
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(c)+4))
		m.StepsLeft = a - 1
		m.T0[d].(func(*base.Module, int32, int32, int32))(m, c, l1, l2)
		b = m.M
		a = m.StepsLeft
		e = m.ExcPending
		if e != 0 {
			m.StepsLeft = a
			return
		}
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	Fn24566(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, j, u, v, w, k, x, i, g, h, c, f, y, aF, z, aG int32
	var aH, A, aI, B, aJ, C, D, aK, l, aL, aM, aN, E, aO, aP, aQ int32
	var aR, F, aS, aT, G, aU, aV, H, aW, aX, I, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, J, be, bf, K, bg int32
	var bh, L, bi, bj, N, bk, bl, O, bm, bn, P, bo, bp, bq, Q, br int32
	var R, bs, S, bt, bu, bv, bw, bx, by, T, bz, bA, U, bB, bC, bD int32
	var V, bE, W, X, bF, Y, bG, bH, Z, bI, bJ, aa, bK, bL, bM, bN int32
	var bO, bP, ab, bQ, bR, ac, bS, bT, bU, bV, bW, bX, bY, ad, bZ, b0 int32
	var ae, b1, b2, af, b3, b4, b5, b6, b7, b8, ag, b9, ah, ai, ca, cb int32
	var cc, aj, cd, ce, ak, cf, cg, ch, ci, al, cj, ck, am, cl, cm, cn int32
	var co, an, cp, cq, ao, cr, ap, cs, aq, ct, cu, ar, cv, n, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, d, as, o, at, au, av, aw, p int32
	var q, r, ax, ay, az, aA, s, aB, aC, aD, aE, e int32
	_, _, _ = bw, cg, cm
	if l1 == 0 {
		goto f
	}
	t = 1
	j = 2
	u = 64
	v = 32
	w = l2 & t
	k = 4
	x = 8
	i = l2 & k
	g = l2 & 16
	h = l2 & x
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cE = Fn5748(m, l0, cD, l2, y)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = cE
b:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l3 - j {
	case 0:
		goto u
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	s = -1
	if base.B2i32(f == s)|base.B2i32(d == s) != 0 {
		e = s
		goto c
	}
	if f == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	aB = -1
	aC = 2
	if d == aC {
		goto A
	}
	aD = aB
B:
	if f != 2 {
		goto C
	}
	aE = aD
D:
	e = aE
c:
	if as != 0 {
		c = as
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cB = Fn5748(m, l0, cz, l2, cA)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	d = cB
	goto b
h:
	if h != 0 {
		goto E
	}
F:
	if g == 0 {
		goto G
	}
	n = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5737(m, l0, cw, 1090, 9037034, n, n)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = n
	goto b
j:
	if i != 0 {
		goto H
	}
I:
	if h != 0 {
		goto J
	}
K:
	ap = 2
	if g == 0 {
		d = ap
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, cs, 1095, 9039136, aq, aq)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = ap
	goto b
m:
	if g != 0 {
		goto L
	}
	am = 7
M:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cm = Fn5748(m, l0, cl, l2, am)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	d = 1
	goto b
l:
	if g != 0 {
		goto N
	}
	ak = 5
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	cg = Fn5748(m, l0, cf, l2, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = 1
	goto b
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto P
	}
	ai = l2
Q:
	m.StepsLeft = b - 1
	ca = Fn5748(m, l0, b8, ai, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d = ca
	goto b
t:
	if i != 0 {
		goto R
	}
S:
	if h != 0 {
		goto T
	}
U:
	if g != 0 {
		goto V
	}
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	b6 = Fn5748(m, l0, b4, l2<<5&u|l2, b5)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = b6
	goto b
s:
	if h != 0 {
		goto X
	}
Y:
	if g != 0 {
		goto Z
	}
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bV = Fn5748(m, l0, bT, l2<<(uint(k)%32)&v|l2, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = bV
	goto b
n:
	if i != 0 {
		goto ab
	}
ac:
	if h != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bN = Fn5748(m, l0, bL, l2|k, bM)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = bN
	goto b
q:
	if h != 0 {
		goto ah
	}
ai:
	if g != 0 {
		goto aj
	}
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	V = Fn5748(m, l0, bC, l2|j, bD)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if V != 0 {
		goto al
	}
	W = 0
am:
	if V == 2 {
		goto an
	}
	X = W
ao:
	d = X
	goto b
o:
	if w != 0 {
		goto ap
	}
aq:
	if i != 0 {
		goto ar
	}
as:
	if l2&v != 0 {
		goto at
	}
au:
	if l2&u != 0 {
		goto av
	}
aw:
	if h != 0 {
		goto ax
	}
ay:
	if g != 0 {
		goto az
	}
aA:
	if l2&j != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bq != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto aB
	}
	S = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, Q, 1056, 9048660, S, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bw = Fn5748(m, l0, bu, l2|t, bv)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if h != 0 {
		goto aC
	}
aD:
	if i != 0 {
		goto aE
	}
aF:
	if w != 0 {
		goto aG
	}
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a1 = Fn5750(m, l0, aZ, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto aI
	}
aJ:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a8 = Fn5750(m, l0, a6, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != -1 {
		goto aK
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ba, 1016, 9048872, bb, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = -1
	goto b
p:
	if h != 0 {
		goto aL
	}
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aH != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 13 {
		goto aN
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto aO
	}
	D = 8620802
aP:
	m.StepsLeft = b - 1
	Fn5737(m, l0, A, 1101, 9046179, D, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= l {
		goto aQ
	}
	if l == -4 {
		goto aR
	}
	d = base.I32_extend16_s(l + 15)
	goto b
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aF, 1076, 9051815, z, z)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		goto aM
	}
a:
	m.StepsLeft = b
	return 0
aN:
	B = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, A, 1101, 9042745, B, B)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto e
aO:
	D = C
	goto aP
aQ:
	aL = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn5748(m, l0, aM, l2, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = E - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aP)
	d = E
	goto b
aR:
	d = 2
	goto b
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aR, 1070, 9071715, F, F)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aD
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aT, 1079, 9071671, G, G)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto aF
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aV, 1068, 9071766, H, H)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aX, 1068, 9071766, I, I)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto aH
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, a3, 1015, 9048909, a4, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto aJ
aK:
	d = 2
	goto b
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bd, 1067, 9052782, J, J)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto aq
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bf, 1078, 9052540, K, K)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto as
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bh, 1086, 9052671, L, L)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto au
av:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bj, 1087, 9052724, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aw
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bl, 1069, 9052623, O, O)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ay
az:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bn, 1088, 9052581, P, P)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aA
aB:
	R = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, Q, 1000, 9048608, R, R)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
ah:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, by, 1075, 9053456, T, T)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bA, 1094, 9053414, U, U)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ak
al:
	W = -1
	goto am
an:
	X = 2
	goto ao
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bF, 1081, 9039392, Y, Y)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ac
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bH, 1074, 9039465, Z, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bJ, 1093, 9039428, aa, aa)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ag
X:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bP, 1072, 9049362, ab, ab)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto Y
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bR, 1091, 9049324, ac, ac)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
R:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, bY, 1080, 9051936, ad, ad)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto S
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, b0, 1073, 9052021, ae, ae)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, b2, 1073, 9051978, af, af)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto W
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b9 == 5 {
		goto aS
	}
	ah = l2
aT:
	ai = ah
	goto Q
aS:
	ah = l2 | x
	goto aT
N:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, cc, 1089, 9058243, aj, aj)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = ce
	goto O
L:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, ci, 1096, 9052211, al, al)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	am = ck
	goto M
H:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, co, 1083, 9039100, an, an)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto I
J:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, cq, 1077, 9039173, ao, ao)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto K
E:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, cu, 1071, 9037072, ar, ar)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto F
G:
	d = 0
	goto b
u:
	az = -1
	if d == az {
		goto aU
	}
	aA = 1
aV:
	e = aA
	goto c
v:
	p = -1
	if base.B2i32(f == p)|base.B2i32(d == p) != 0 {
		e = p
		goto c
	}
	q = 1
	if base.B2i32(f == q)|base.B2i32(d == q) != 0 {
		e = q
		goto c
	}
	r = 2
	if d == r {
		goto aW
	}
	ax = 0
aX:
	if f == 2 {
		goto aY
	}
	ay = ax
aZ:
	e = ay
	goto c
x:
	e = f
	goto c
w:
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto a0
	}
	if d == 0 {
		goto a1
	}
	at = -1
	au = 2
	if d == au {
		goto a2
	}
	av = at
a3:
	if f != 2 {
		goto a4
	}
	aw = av
a5:
	e = aw
	goto c
a0:
	e = d
	goto c
a1:
	e = f
	goto c
a2:
	av = au
	goto a3
a4:
	aw = at
	goto a5
aW:
	ax = r
	goto aX
aY:
	ay = r
	goto aZ
aU:
	aA = az
	goto aV
y:
	e = d
	goto c
z:
	e = f
	goto c
A:
	aD = aC
	goto B
C:
	aE = aB
	goto D
}
func Fn5750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, Q, p, q, R, r, s, S, h, T, U, V, t int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, u, ap, v, aq, w, ar, as, at, au, av, aw, x, ax int32
	var y, z, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, A, aJ, B int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var d, C, i, D, E, F, G, j, k, l, H, I, J, K, n, L int32
	var N, O, P, e int32
	_, _, _ = au, aN, aQ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aY = Fn5750(m, l0, aX, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	L = -1
	N = 2
	if d == N {
		goto z
	}
	O = L
A:
	if f != 2 {
		goto B
	}
	P = O
C:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aV = Fn5750(m, l0, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = aV
	goto b
h:
	d = 0
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aQ = Fn5750(m, l0, aP, 7)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5750(m, l0, aM, 5)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto D
	}
E:
	B = 0
F:
	m.StepsLeft = b - 1
	aK = Fn5748(m, l0, aI, B, 2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aG = Fn5750(m, l0, aF, 19)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto b
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aC = Fn5750(m, l0, aB, 18)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aC
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	az = Fn5800(m, l0, ay, 8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
	goto b
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5799(m, l0, aw, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if x != 0 {
		goto G
	}
	y = 0
H:
	if x == 2 {
		goto I
	}
	z = y
J:
	d = z
	goto b
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ao != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto K
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, u, 1056, 9048660, w, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	au = Fn5798(m, l0, as, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ab = Fn5750(m, l0, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5750(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		d = o
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ak, 1016, 9048872, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = -1
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8620802
P:
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9046179, s, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9042745, q, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5750(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = t
	goto b
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ad, 1015, 9048909, ae, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
K:
	v = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, u, 1000, 9048608, v, v)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
G:
	y = -1
	goto H
I:
	z = 2
	goto J
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 5 {
		B = 8
		goto F
	}
	goto E
t:
	J = -1
	if d == J {
		goto R
	}
	K = 1
S:
	e = K
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	H = 0
U:
	if f == 2 {
		goto V
	}
	I = H
W:
	e = I
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	D = -1
	E = 2
	if d == E {
		goto Z
	}
	F = D
aa:
	if f != 2 {
		goto ab
	}
	G = F
ac:
	e = G
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	F = E
	goto aa
ab:
	G = D
	goto ac
T:
	H = l
	goto U
V:
	I = l
	goto W
R:
	K = J
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	O = N
	goto A
B:
	P = L
	goto C
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, T, p, q, U, r, s, V, h, W, X, Y, t int32
	var Z, aa, ab, ac, u, ad, ae, v, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, w, av, aw, ax, x, ay, y, az int32
	var z, aA, aB, aC, aD, aE, aF, A, aG, B, C, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, D, aS, E, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, d, F, i, G, H, I, J int32
	var j, k, l, K, L, N, O, n, P, Q, R, S, e int32
	_, _, _ = aD, aW, aZ
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		d = o
		goto b
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a7 = Fn5798(m, l0, a6, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = a7
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	P = -1
	Q = 2
	if d == Q {
		goto z
	}
	R = P
A:
	if f != 2 {
		goto B
	}
	S = R
C:
	e = S
c:
	if F != 0 {
		c = F
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a4 = Fn5798(m, l0, a2, a3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = a4
	goto b
h:
	d = 0
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5798(m, l0, aY, 7)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aW = Fn5798(m, l0, aV, 5)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = 1
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 1
F:
	m.StepsLeft = b - 1
	aT = Fn5748(m, l0, aR, E, 2)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto b
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5798(m, l0, aO, 19)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
	goto b
r:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5798(m, l0, aK, 18)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aL
	goto b
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5748(m, l0, aH, 5, 8)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto b
p:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	A = Fn5801(m, l0, aF, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if A != 0 {
		goto G
	}
	B = 0
H:
	if A == 2 {
		goto I
	}
	C = B
J:
	d = C
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, au, 1067, 9052782, w, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto K
	}
	z = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, x, 1056, 9048660, z, z)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aD = Fn5798(m, l0, aB, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, ac, 1068, 9071766, u, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, ae, 1068, 9071766, v, v)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ai = Fn5750(m, l0, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5750(m, l0, an, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		d = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ar, 1016, 9048872, as, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if T != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto O
	}
	s = 8620802
P:
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9046179, s, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto Q
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
N:
	q = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9042745, q, q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
O:
	s = r
	goto P
Q:
	W = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5798(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aa)
	d = t
	goto b
L:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ak, 1015, 9048909, al, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto M
K:
	y = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, x, 1000, 9048608, y, y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
G:
	B = -1
	goto H
I:
	C = 2
	goto J
D:
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 5 {
		E = 9
		goto F
	}
	goto E
t:
	N = -1
	if d == N {
		goto R
	}
	O = 1
S:
	e = O
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto T
	}
	K = 0
U:
	if f == 2 {
		goto V
	}
	L = K
W:
	e = L
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto X
	}
	if d == 0 {
		goto Y
	}
	G = -1
	H = 2
	if d == H {
		goto Z
	}
	I = G
aa:
	if f != 2 {
		goto ab
	}
	J = I
ac:
	e = J
	goto c
X:
	e = d
	goto c
Y:
	e = f
	goto c
Z:
	I = H
	goto aa
ab:
	J = G
	goto ac
T:
	K = l
	goto U
V:
	L = l
	goto W
R:
	O = N
	goto S
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	R = Q
	goto A
B:
	S = P
	goto C
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, o, g, N, p, q, O, r, s, P, h, Q, R, S, t int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, u, ao, v, w, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, x, aA, y, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, d, z, i, A, B, C, D, j, k int32
	var l, E, F, G, H, n, I, J, K, L, e int32
	_, _, _ = al, aE, aH
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = o
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aP = Fn5799(m, l0, aO, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	I = -1
	J = 2
	if d == J {
		goto y
	}
	K = I
z:
	if f != 2 {
		goto A
	}
	L = K
B:
	e = L
c:
	if z != 0 {
		c = z
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aM = Fn5799(m, l0, aK, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
g:
	d = 0
	goto b
k:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5799(m, l0, aG, 7)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aE = Fn5799(m, l0, aD, 5)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = 1
	goto b
h:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x != 0 {
		goto C
	}
D:
	y = 2
E:
	m.StepsLeft = b - 1
	aB = Fn5748(m, l0, az, y, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5803(m, l0, aw, 19)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn5802(m, l0, as, 18)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = at
	goto b
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aq = Fn5748(m, l0, ap, 6, 8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto b
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn5799(m, l0, an, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if u != 0 {
		goto F
	}
	v = 0
G:
	if u == 2 {
		goto H
	}
	w = v
I:
	d = w
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	al = Fn5801(m, l0, ak, 9)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 0
	goto b
i:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Y = Fn5750(m, l0, W, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5750(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		d = o
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ah, 1016, 9048872, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = -1
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto M
	}
	s = 8620802
N:
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9046179, s, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	q = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, p, 1101, 9042745, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	s = r
	goto N
O:
	Q = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn5799(m, l0, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = t - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(U)
	d = t
	goto b
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, aa, 1015, 9048909, ab, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto K
F:
	v = -1
	goto G
H:
	w = 2
	goto I
C:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if aA == 5 {
		y = 10
		goto E
	}
	goto D
s:
	G = -1
	if d == G {
		goto P
	}
	H = 1
Q:
	e = H
	goto c
t:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto R
	}
	E = 0
S:
	if f == 2 {
		goto T
	}
	F = E
U:
	e = F
	goto c
v:
	e = f
	goto c
u:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	A = -1
	B = 2
	if d == B {
		goto X
	}
	C = A
Y:
	if f != 2 {
		goto Z
	}
	D = C
aa:
	e = D
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	C = B
	goto Y
Z:
	D = A
	goto aa
R:
	E = l
	goto S
T:
	F = l
	goto U
P:
	H = G
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	K = J
	goto z
A:
	L = I
	goto B
}
func Fn5800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, U, o, p, V, q, r, W, h, X, Y, Z, s, aa int32
	var ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, u, au, av, aw, v, ax, w, ay, x, az, aA, aB int32
	var aC, aD, aE, y, aF, z, A, aG, B, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, C, aR, aS, aT, aU, aV, aW, D, aX, E, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, F, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var d, G, i, H, I, J, K, j, k, l, L, N, O, P, n, Q int32
	var R, S, T, e int32
	_, _, _ = aC, a1, a4
	if l1 == 0 {
		goto f
	}
	c = l1
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		d = g
		goto b
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	be = Fn5800(m, l0, bd, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = be
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if base.B2i32(f == n)|base.B2i32(d == n) != 0 {
		e = n
		goto c
	}
	if f == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	Q = -1
	R = 2
	if d == R {
		goto z
	}
	S = Q
A:
	if f != 2 {
		goto B
	}
	T = S
C:
	e = T
c:
	if G != 0 {
		c = G
		f = e
		goto g
	}
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bb = Fn5800(m, l0, a9, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto b
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, a6, 1083, 9039100, F, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = 2
	goto b
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a4 = Fn5800(m, l0, a3, 7)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = 1
	goto b
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	a1 = Fn5800(m, l0, a0, 5)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D != 0 {
		goto D
	}
E:
	E = 4
F:
	m.StepsLeft = b - 1
	aY = Fn5748(m, l0, aW, E, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = aY
	goto b
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aQ, 1080, 9051936, C, C)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aU = Fn5800(m, l0, aS, aT)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = aU
	goto b
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aN = Fn5800(m, l0, aM, 18)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aN
	goto b
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, aG, 1081, 9039392, B, B)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aK = Fn5800(m, l0, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = aK
	goto b
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	y = Fn5748(m, l0, aE, 6, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if y != 0 {
		goto G
	}
	z = 0
H:
	if y == 2 {
		goto I
	}
	A = z
J:
	d = A
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, at, 1078, 9052540, u, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax == 0 {
		goto K
	}
	x = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, v, 1056, 9048660, x, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aC = Fn5748(m, l0, aA, 5, aB)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = 0
	goto b
j:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, ad, 1079, 9071671, t, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ah = Fn5750(m, l0, af, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto L
	}
M:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ao = Fn5750(m, l0, am, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		goto N
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, aq, 1016, 9048872, ar, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = -1
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto O
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto P
	}
	r = 8620802
Q:
	m.StepsLeft = b - 1
	Fn5737(m, l0, o, 1101, 9046179, r, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto R
	}
	if h == -4 {
		goto S
	}
	d = base.I32_extend16_s(h + 15)
	goto b
O:
	p = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, o, 1101, 9042745, p, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
P:
	r = q
	goto Q
R:
	X = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	s = Fn5800(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = s - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ab)
	d = s
	goto b
S:
	d = 2
	goto b
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, aj, 1015, 9048909, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto M
N:
	d = 2
	goto b
K:
	w = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, v, 1000, 9048608, w, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
G:
	z = -1
	goto H
I:
	A = 2
	goto J
D:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if aX == 5 {
		E = 12
		goto F
	}
	goto E
t:
	O = -1
	if d == O {
		goto T
	}
	P = 1
U:
	e = P
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	k = 1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 2
	if d == l {
		goto V
	}
	L = 0
W:
	if f == 2 {
		goto X
	}
	N = L
Y:
	e = N
	goto c
w:
	e = f
	goto c
v:
	i = -1
	if base.B2i32(f == i)|base.B2i32(d == i) != 0 {
		e = i
		goto c
	}
	if f == 0 {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	H = -1
	I = 2
	if d == I {
		goto ab
	}
	J = H
ac:
	if f != 2 {
		goto ad
	}
	K = J
ae:
	e = K
	goto c
Z:
	e = d
	goto c
aa:
	e = f
	goto c
ab:
	J = I
	goto ac
ad:
	K = H
	goto ae
V:
	L = l
	goto W
X:
	N = l
	goto Y
T:
	P = O
	goto U
x:
	e = d
	goto c
y:
	e = f
	goto c
z:
	S = R
	goto A
B:
	T = Q
	goto C
}
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, Q, q, r, R, s, t, S, h, T, U, V, u int32
	var W, X, Y, Z, v, aa, ab, w, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, i, ar, as, at, au, av, aw, ax, x int32
	var ay, y, z, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, aK int32
	var B, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, d, C, j, D, E, F, G, k, l, n, H, I, J, K, o int32
	var L, N, O, P, e int32
	_, _, _ = av, aO, aR
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aZ = Fn5801(m, l0, aY, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = aZ
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	L = -1
	N = 2
	if d == N {
		goto y
	}
	O = L
z:
	if f != 2 {
		goto A
	}
	P = O
B:
	e = P
c:
	if C != 0 {
		c = C
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aW = Fn5801(m, l0, aU, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = aW
	goto b
g:
	d = 0
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aR = Fn5801(m, l0, aQ, 7)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aO = Fn5801(m, l0, aN, 5)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A != 0 {
		goto C
	}
D:
	B = 3
E:
	m.StepsLeft = b - 1
	aL = Fn5748(m, l0, aJ, B, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aH = Fn5748(m, l0, aG, 67, 19)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	goto b
q:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aD = Fn5748(m, l0, aC, 35, 18)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aD
	goto b
l:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aA = Fn5748(m, l0, az, 7, 8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	x = Fn5801(m, l0, ax, g)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x != 0 {
		goto F
	}
	y = 0
G:
	if x == 2 {
		goto H
	}
	z = y
I:
	d = z
	goto b
m:
	i = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ar, 1067, 9052782, i, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	av = Fn5801(m, l0, at, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, Z, 1068, 9071766, v, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, ab, 1068, 9071766, w, w)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	af = Fn5750(m, l0, ad, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	am = Fn5750(m, l0, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != -1 {
		d = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ao, 1016, 9048872, ap, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8620802
N:
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9046179, t, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9042745, r, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5801(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(X)
	d = u
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ah, 1015, 9048909, ai, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto K
F:
	y = -1
	goto G
H:
	z = 2
	goto I
C:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 5 {
		B = 11
		goto E
	}
	goto D
s:
	J = -1
	if d == J {
		goto P
	}
	K = 1
Q:
	e = K
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	H = 0
S:
	if f == 2 {
		goto T
	}
	I = H
U:
	e = I
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	D = -1
	E = 2
	if d == E {
		goto X
	}
	F = D
Y:
	if f != 2 {
		goto Z
	}
	G = F
aa:
	e = G
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	F = E
	goto Y
Z:
	G = D
	goto aa
R:
	H = n
	goto S
T:
	I = n
	goto U
P:
	K = J
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	O = N
	goto z
A:
	P = L
	goto B
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5802(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5802(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5802(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5802(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 34
E:
	m.StepsLeft = b - 1
	aF = Fn5748(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5748(m, l0, aA, 98, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5802(m, l0, aw, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5748(m, l0, at, 38, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5802(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5737(m, l0, al, 1086, 9052671, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5748(m, l0, an, 35, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5750(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5750(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ai, 1016, 9048872, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8620802
N:
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9046179, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9042745, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5802(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ab, 1015, 9048909, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 42
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, p, g, O, q, r, P, s, t, Q, h, R, S, T, u int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, aq, ar, v, as, w, x, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, y, aE, z, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, d, A, j, B, C int32
	var D, E, k, l, n, F, G, H, I, o, J, K, L, N, e int32
	_, _, _ = ap, aI, aL
	if l1 == 0 {
		goto e
	}
	c = l1
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 3:
		d = p
		goto b
	case 4:
		goto i
	case 5:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 11, 13:
		goto n
	case 15, 16:
		goto o
	case 17:
		goto p
	case 18:
		goto q
	case 19:
		goto r
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aT = Fn5803(m, l0, aS, g)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	switch l2 - 2 {
	case 0:
		goto s
	default:
	case 6:
		e = 1
		goto c
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	}
	o = -1
	if base.B2i32(f == o)|base.B2i32(d == o) != 0 {
		e = o
		goto c
	}
	if f == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	J = -1
	K = 2
	if d == K {
		goto y
	}
	L = J
z:
	if f != 2 {
		goto A
	}
	N = L
B:
	e = N
c:
	if A != 0 {
		c = A
		f = e
		goto f
	}
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5751(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aQ = Fn5803(m, l0, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
	goto b
g:
	d = 0
	goto b
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aL = Fn5803(m, l0, aK, 7)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = 1
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aI = Fn5803(m, l0, aH, 5)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 1
	goto b
h:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y != 0 {
		goto C
	}
D:
	z = 66
E:
	m.StepsLeft = b - 1
	aF = Fn5748(m, l0, aD, z, 2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
r:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aB = Fn5803(m, l0, aA, 19)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ax = Fn5748(m, l0, aw, 98, 18)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ax
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	au = Fn5748(m, l0, at, 70, 8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = au
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	v = Fn5803(m, l0, ar, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 0 {
		goto F
	}
	w = 0
G:
	if v == 2 {
		goto H
	}
	x = w
I:
	d = x
	goto b
m:
	i = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn5737(m, l0, al, 1087, 9052724, i, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ap = Fn5748(m, l0, an, 67, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = i
	goto b
i:
	m.StepsLeft = b - 1
	Fn5749(m, l0, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Z = Fn5750(m, l0, X, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto J
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ag = Fn5750(m, l0, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		d = p
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ai, 1016, 9048872, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -1
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 13 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto M
	}
	t = 8620802
N:
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9046179, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	if -3 <= h {
		goto O
	}
	if h == -4 {
		d = 2
		goto b
	}
	d = base.I32_extend16_s(h + 15)
	goto b
L:
	r = 0
	m.StepsLeft = b - 1
	Fn5737(m, l0, q, 1101, 9042745, r, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
M:
	t = s
	goto N
O:
	R = 65532
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	u = Fn5803(m, l0, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = u - 15
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(V)
	d = u
	goto b
J:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5737(m, l0, ab, 1015, 9048909, ac, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto K
F:
	w = -1
	goto G
H:
	x = 2
	goto I
C:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 5 {
		z = 74
		goto E
	}
	goto D
s:
	H = -1
	if d == H {
		goto P
	}
	I = 1
Q:
	e = I
	goto c
t:
	k = -1
	if base.B2i32(f == k)|base.B2i32(d == k) != 0 {
		e = k
		goto c
	}
	l = 1
	if base.B2i32(f == l)|base.B2i32(d == l) != 0 {
		e = l
		goto c
	}
	n = 2
	if d == n {
		goto R
	}
	F = 0
S:
	if f == 2 {
		goto T
	}
	G = F
U:
	e = G
	goto c
v:
	e = f
	goto c
u:
	j = -1
	if base.B2i32(f == j)|base.B2i32(d == j) != 0 {
		e = j
		goto c
	}
	if f == 0 {
		goto V
	}
	if d == 0 {
		goto W
	}
	B = -1
	C = 2
	if d == C {
		goto X
	}
	D = B
Y:
	if f != 2 {
		goto Z
	}
	E = D
aa:
	e = E
	goto c
V:
	e = d
	goto c
W:
	e = f
	goto c
X:
	D = C
	goto Y
Z:
	E = B
	goto aa
R:
	F = n
	goto S
T:
	G = n
	goto U
P:
	I = H
	goto Q
w:
	e = d
	goto c
x:
	e = f
	goto c
y:
	L = K
	goto z
A:
	N = J
	goto B
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hO = *(*int32)(unsafe.Add(a, _consts[20]))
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
	hX = Fn5881(m, f+44, ei, l2)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ej = 8704108
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ek
	m.StepsLeft = b - 1
	Fn5889(m, l0, l2, 3036, 2, ek, ej, 0, 9069578, f+16)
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
	h0 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	hv = 8584422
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
	hy = 8817691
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
	l5 = Fn5895(m, Z, U, 1)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5978(m, aK, l5)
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
	l8 = Fn5881(m, o+44, hC, aa)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hD = 8994381
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	m.StepsLeft = b - 1
	Fn5889(m, Z, bI, 3033, 2, hE, hD, 0, 9068934, o)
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
	mb = *(*int32)(unsafe.Add(a, _consts[21]))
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
	d9 = 8817691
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
	Fn5896(m, l0, am)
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
	d3 = 8754355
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
	d6 = 8638502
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
	Fn5534(m, hR, hS, hT, 16, 0)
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
	em = Fn5491(m, h)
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
	en = Fn5556(m, h5, bY, -1)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ab = Fn5514(m, ig)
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
	iw = *(*int32)(unsafe.Add(a, _consts[20]))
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
	iD = *(*int32)(unsafe.Add(a, _consts[20]))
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
	jq = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn5705(m, e)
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
	la = *(*int32)(unsafe.Add(a, _consts[21]))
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
	lE = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn5898(m, al, 3037, dO, a6, 8777440, lJ, dO, dO)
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
	ee = 8638502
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
	h3 = Fn5076(m, 9076928)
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
	Fn5534(m, ia, ib, ic, 16, 0)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	m.StepsLeft = b - 1
	Fn5898(m, l0, 3037, aL, h, 8753073, aL, aL, aL)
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
	Fn5534(m, lM, lN, lO, 16, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn5889(m, l0, h, 3069, 2, dP, dP, dP, 9069156, f+32)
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
	ik = *(*int32)(unsafe.Add(a, _consts[20]))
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
	is = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aN = Fn5075(m, ac, ar)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if aN == 0 {
		goto bK
	}
	iA = *(*int32)(unsafe.Add(a, _consts[20]))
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
	lf = *(*int32)(unsafe.Add(a, _consts[21]))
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
	j7 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	kf = *(*int32)(unsafe.Add(a, _consts[20]))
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
	kh = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn5705(m, e)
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
	iL = *(*int32)(unsafe.Add(a, _consts[22]))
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
	iQ = Fn5703(m, e, d, 6, eV, eV)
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
	i8 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	iX = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn5704(m, e)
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
	Fn5705(m, e)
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
	jK = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn5705(m, e)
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
	jC = *(*int32)(unsafe.Add(a, _consts[22]))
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
	jZ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn5705(m, e)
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
	kk = *(*int32)(unsafe.Add(a, _consts[20]))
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
	km = *(*int32)(unsafe.Add(a, _consts[20]))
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
	k1 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kW = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kP = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kD = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kw = *(*int32)(unsafe.Add(a, _consts[22]))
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
	kJ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	lc = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn5551(m, gU)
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
	lm = *(*int32)(unsafe.Add(a, _consts[22]))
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
	lw = *(*int32)(unsafe.Add(a, _consts[21]))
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
	lB = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ly = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn5551(m, hm)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto dX
bm:
	m.StepsLeft = b - 1
	Fn5699(m, H)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bn
bo:
	lG = *(*int32)(unsafe.Add(a, _consts[21]))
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
	lV = Fn5891(m, Z, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto H
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hr = 8754355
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
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, k8, c, bl, cV, k9, la, lb, fr, lc, ld, le, lf, fs, ft, lg int32
	var lh, d, aG, li, i, fu, s, fv, bm, bn, cW, bo, fw, lj, lk, ll int32
	var lm, ln, lo, al, lp, lq, lr, ls, lt, q, aH, f, t, g, h, z int32
	var cX, cY, bp, fx, lu, lv, lw, lx, ly, lz, lA, bq, lB, e, fy, J int32
	var am, fz, fA, fB, cZ, c0, fC, fD, fE, fF, c1, c2, fG, fH, fI, fJ int32
	var fK, c3, c4, fL, fM, fN, fO, c5, c6, fP, fQ, fR, fS, br, c7, fT int32
	var fU, fV, fW, c8, c9, fX, fY, fZ, f0, f1, bs, bt, f2, f3, f4, f5 int32
	var da, db, f6, f7, dc, dd, f8, f9, de, lC, df, dg, ga, gb, dh, gc int32
	var gd, ge, gf, an, di, aI, bu, dj, dk, gg, lD, dl, gh, lE, gi, aJ int32
	var dm, gj, lF, gk, gl, lG, bv, gm, lH, gn, aK, ao, aL, bw, dn, do int32
	var gp, lI, dp, gq, lJ, gr, aM, dq, gs, lK, gt, gu, lL, bx, gv, lM int32
	var gw, aN, ap, lN, gx, lO, gy, lP, dr, ds, gz, gA, dt, gB, u, gC int32
	var by, bz, du, bA, gD, lQ, lR, lS, lT, lU, lV, bB, lW, lX, bC, lY int32
	var lZ, gE, F, gF, bD, bE, dv, bF, gG, l4, l5, l6, l7, l8, aO, gH int32
	var aP, l9, gI, ma, gJ, mb, dw, mc, gK, md, me, gL, dx, dy, gM, mf int32
	var gN, bG, mg, o, mh, gO, gP, gQ, mi, mj, mk, ml, dz, gR, dA, aQ int32
	var bH, dB, aR, bI, dC, gS, dD, gT, U, aq, gU, gV, mm, dE, gW, aS int32
	var bJ, gX, aT, dF, mn, dG, gY, bK, dH, ar, mo, mp, mq, bL, aU, dI int32
	var gZ, g0, aV, as, bM, bN, g1, mr, aW, g2, dJ, dK, g3, ms, g4, bO int32
	var mt, A, mu, g5, dL, dM, g6, mv, g7, bP, mw, g8, dN, dO, g9, mx int32
	var ha, bQ, my, bR, hb, mz, bS, mA, mB, mC, bT, mD, mE, mF, hc, dP int32
	var hd, dQ, mG, mH, mI, r, G, dR, he, hf, hg, hh, dS, aX, hi, mJ int32
	var mK, mL, H, mM, mN, mO, mP, dT, bU, mQ, mR, dU, mS, mT, hj, mU int32
	var mV, mW, at, mX, hk, dV, dW, hl, mY, hm, bV, au, mZ, hn, m0, m1 int32
	var m2, m3, m4, C, ho, m5, av, m6, aw, m7, m8, ax, m9, hp, dX, dY int32
	var hq, na, hr, bW, ay, nb, nc, bX, nd, ne, nf, ng, bY, bZ, nh, ni int32
	var nj, dZ, nk, nl, d0, nm, nn, no, hs, ht, np, hu, hv, b0, hw, hx int32
	var hy, hz, b1, nq, nr, hA, ns, nt, nu, d1, nv, nw, hB, nx, hC, aY int32
	var hD, hE, aZ, ny, hF, nz, hG, nA, nB, nC, hH, nD, nE, nF, k, l int32
	var n, nG, nH, K, L, N, O, P, Q, a0, nI, nJ, nK, nL, nM, nN int32
	var b2, d2, hI, hJ, nO, v, hK, hL, d3, d4, a1, d5, d6, d7, hM, nP int32
	var nQ, nR, nS, nT, nU, b3, nV, az, nW, nX, nY, nZ, n0, n1, hN, d8 int32
	var hO, d9, hP, n2, n3, hQ, hR, n4, n5, hS, ea, hT, eb, n6, n7, n8 int32
	var w, p, j, D, V, W, a2, a3, b4, n9, b5, oa, hU, hV, hW, hX int32
	var hY, hZ, h0, ec, ed, h1, h2, h3, h4, b6, ee, h5, h6, h7, h8, ef int32
	var eg, h9, ia, eh, ei, ej, ib, ic, ek, el, em, id, ob, oc, od, ab int32
	var oe, ie, ig, R, aA, a4, ih, ii, of, og, b7, b8, oh, oi, ij, en int32
	var ik, il, im, eo, in, a5, io, oj, ip, ok, ol, iq, ep, ir, is, b9 int32
	var om, on, oo, op, ca, cb, oq, or, it, eq, iu, iv, iw, er, ix, a6 int32
	var iy, os, iz, ot, ou, iA, es, iB, iC, cc, ov, ow, ox, cd, ce, iD int32
	var oy, oz, a7, X, iE, et, eu, cf, aB, oA, iF, cg, ev, a8, iG, iH int32
	var iI, ch, iJ, ci, oB, oC, cj, oD, iK, iL, oE, iM, oF, iN, ew, ck int32
	var iO, iP, iQ, ex, x, iR, oG, oH, oI, iS, oJ, ey, oK, iT, ez, iU int32
	var eA, ac, cl, ad, eB, oL, iV, oM, eC, a9, ae, eD, oN, oO, oP, oQ int32
	var oR, oS, ba, af, iW, iX, iY, eE, iZ, oT, eF, i0, i1, i2, i3, oU int32
	var i4, oV, oW, oX, oY, eG, oZ, i5, o0, cm, o1, cn, o2, i6, co, i7 int32
	var i8, ag, ah, i9, E, eH, bb, cp, o3, cq, o4, ja, jb, jc, jd, je int32
	var jf, jg, eI, eJ, jh, ji, jj, jk, cr, eK, jl, jm, jn, jo, eL, eM int32
	var jp, jq, eN, eO, eP, jr, js, eQ, eR, eS, jt, o5, o6, o7, ai, o8 int32
	var aC, eT, aD, bc, cs, Y, S, ju, T, jv, jw, o9, pa, ct, bd, jx int32
	var jy, jz, jA, cu, jB, be, pb, jC, pc, cv, pd, jD, jE, pe, eU, pf int32
	var pg, ph, pi, cw, aE, Z, pj, jF, jG, eV, jH, pk, eW, jI, jJ, jK int32
	var jL, pl, jM, pm, pn, po, pp, cx, pq, cy, pr, jN, cz, jO, jP, ps int32
	var cA, cB, pt, pu, jQ, eX, jR, jS, jT, eY, jU, bf, jV, pv, jW, pw int32
	var px, jX, eZ, jY, jZ, cC, py, j0, j1, j2, j3, cD, j4, j5, j6, j7 int32
	var cE, pz, pA, j8, pB, pC, pD, j9, pE, pF, ka, pG, e0, kb, bg, pH int32
	var pI, pJ, pK, pL, e1, pM, cF, cG, e2, cH, kc, pN, aj, B, bh, kd int32
	var pO, ke, cI, e3, kf, bi, e4, pP, pQ, pR, kg, e5, e6, cJ, kh, ki int32
	var cK, e7, kj, kk, bj, e8, e9, fa, kl, fb, km, kn, fc, ko, pS, fd int32
	var kp, kq, kr, pT, pU, cL, pV, ks, cM, kt, ku, kv, pW, kw, kx, pX int32
	var ky, aF, fe, ff, kz, kA, pY, pZ, p0, fg, p1, p2, kB, kC, p3, p4 int32
	var p5, p6, kD, fh, p7, p8, cN, cO, bk, kE, kF, kG, kH, kI, kJ, fi int32
	var kK, fj, p9, qa, cP, qb, kL, fk, kM, kN, fl, qc, qd, kO, qe, kP int32
	var I, kQ, cQ, qf, kR, fm, qg, kS, qh, qi, qj, qk, kT, ql, qm, qn int32
	var qo, qp, ak, aa, kU, fn, kV, kW, kX, kY, cR, cS, qq, qr, qs, qt int32
	var qu, qv, qw, qx, qy, qz, fo, kZ, k0, qA, qB, qC, qD, qE, qF, k1 int32
	var fp, k2, fq, qG, qH, qI, cT int32
	var cU, k3, k4, k5, k6, k7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, lm, ls, ly, lT, l7, mH, nL, nS, nZ, n2, n7, oD, o2, pd, pr
	_, _, _ = pV, qb, qH
	y = 0
	k8 = m.G0
	c = k8 - 528
	m.G0 = c
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if k9 != 60 {
		cT = y
		goto n
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = cV + fr
	lc = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = lc + fr
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if ld == 0 {
		goto aG
	}
aH:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	if ft == -1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(fs)+16)) = ft + 1
	m.StepsLeft = b - 1
	Fn6181(m, c+520, l0, c+512)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if d == 0 {
		goto aJ
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+516))
	fu = y
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bm = fv
	bn = fu
	cW = fv
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bo == 32 {
		goto x
	}
	if 2 <= uint32((bo-9)&255) {
		goto aM
	}
	if bo != 10 {
		goto x
	}
	fw = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = fw
	lj = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = lj + fw
aN:
	k1 = bn + 1
	if k1 < bn {
		goto aO
	}
	fp = k1
aP:
	k2 = 1
	fq = bm + k2
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if qG != 0 {
		bm = fq
		bn = fp
		cW = cW + k2
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = fq
	m.StepsLeft = b - 1
	qH = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	fu = fp
	goto aK
n:
	m.G0 = c + 528
	m.StepsLeft = b
	return cT
aG:
	m.StepsLeft = b - 1
	le = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf == 0 {
		goto aH
	}
a:
	m.StepsLeft = b
	return 0
aI:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	cT = y
	goto n
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 9054033
	aG = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 68, 3, aG, aG, aG, aG, 8527702, c)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	cT = aG
	goto n
x:
	qF = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = qF + 1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bm
	if bn < 5 {
		al = s
		goto y
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+52)))
	if lk&64 != 0 {
		al = s
		goto y
	}
	ll = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if 249 < ll-cW {
		al = s
		goto y
	}
	m.StepsLeft = b - 1
	lm = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	al = lo
y:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(al)+52)))
	if lp&64 != 0 {
		goto al
	}
	lq = *(*int32)(unsafe.Add(a, uint32(al)+20))
	lr = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if 249 < lq-lr {
		goto al
	}
	m.StepsLeft = b - 1
	ls = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
al:
	q = 0
	aH = y
	f = lb
	t = y
	g = y
	h = la
	z = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	fx = bp - 47
	if fx != 0 {
		goto aR
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+1)))
	if lu != 62 {
		goto A
	}
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
d:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if a3 == a2 {
		a7 = a2
		X = D
		goto o
	}
	b4 = 0
	n9 = m.G0
	b5 = n9 - 16
	m.G0 = b5
	if base.B2i32(a3 == b4)|base.B2i32(d == b4) != 0 {
		ab = b4
		goto B
	}
	oa = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if oa == 0 {
		ab = b4
		goto B
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	hV = base.I32_rotl(hU, int32(15))
	hW = hU ^ 15104
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hX != 0 {
		goto aS
	}
	h3 = hV
	h4 = hW
aT:
	b6 = h4 * 9
	ee = base.I32_rotl(h3+b6, int32(7)) * 5
	if i == 0 {
		eh = ee
		ei = b6
		goto am
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if h5 == 0 {
		eh = ee
		ei = b6
		goto am
	}
	h6 = h5
	h7 = ee
	h8 = b6
	ef = i + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = (h8 + h6&255) * 9
	h9 = base.I32_rotl(eg+h7, int32(7)) * 5
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if ia != 0 {
		h6 = ia
		h7 = h9
		h8 = eg
		ef = ef + 1
		goto aU
	}
	eh = h9
	ei = eg
am:
	ej = 0
	ib = ei * 9
	ic = 5
	ek = base.I32_rotl(eh+ib, int32(7)) * ic
	el = ek ^ ib + base.I32_rotl(ek, int32(14))
	em = el ^ ek + base.I32_rotl(el, int32(26))
	id = em ^ el + base.I32_rotl(em, ic)
	m.StepsLeft = b - 1
	ob = Fn5157(m, a3, d, i, ej, id^em+base.I32_rotl(id, int32(24)), b5+12)
	a = m.M
	b = m.StepsLeft
	oc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if oc == ej {
		ab = ej
		goto B
	}
	od = *(*int32)(unsafe.Add(a, uint32(ob)+16))
	ab = od
B:
	m.G0 = b5 + 16
	if ab == 0 {
		a7 = a2
		X = D
		goto o
	}
	oe = *(*int32)(unsafe.Add(a, uint32(ab)))
	if oe <= 0 {
		a7 = a2
		X = D
		goto o
	}
	ie = l0 + 468
	ig = 0
	R = ab + 40
	aA = a2
	a4 = D
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = *(*int32)(unsafe.Add(a, uint32(R-28)))
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	of = *(*int32)(unsafe.Add(a, uint32(R-20)))
	if ih|base.B2i32(ii != of) == 0 {
		goto aW
	}
	if ii == ih {
		goto aX
	}
	if 99999999 < aA+j {
		goto aY
	}
	cd = aA + 1
	ce = a4
an:
	iD = ig + 1
	oy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if iD < oy {
		ig = iD
		R = R + 36
		aA = cd
		a4 = ce
		goto aV
	}
	a7 = cd
	X = ce
o:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+496))
	if 0 < w {
		goto aZ
	}
	iP = iE
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = iP
	iQ = 0
	ex = a7 + j
	if ex < 2 {
		E = iQ
		eH = iQ
		goto ao
	}
	x = 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = 1
	if uint32(int32(uint32(x)>>(uint(iR)%32))) < uint32(ex) {
		x = x << (uint(iR) % 32)
		goto a1
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if uint32(x) <= uint32(oG) {
		goto a2
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iS = x << 2
	oJ = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ey = m.T0[oJ].(func(*base.Module, int32, int32) int32)(m, oI, iS)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if ey == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = ey
	iT = ey
	ez = iS
a4:
	if ez != 0 {
		goto a5
	}
a6:
	iU = 0
	if j <= iU {
		E = x
		eH = iU
		goto ao
	}
	eA = 0
	ac = eA
	cl = eA
	ad = eA
	eB = y
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	iV = 2
	oM = *(*int32)(unsafe.Add(a, uint32(oL+eB<<(uint(iV)%32))))
	eC = p + cl<<(uint(iV)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	switch eD - 2147483646 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP+eD*20)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oS = *(*int32)(unsafe.Add(a, uint32(oR+eD<<3+4)))
	ba = oQ
	af = oS
ap:
	iW = -2147483648
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iY = (oM | iW ^ ba + ba<<5 + int32(uint32(ba)>>26)&31 | iW) & (x - 1)
	eE = iX + iY<<2
	iZ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 0 <= iZ {
		goto ba
	}
	i8 = eE
bb:
	*(*int32)(unsafe.Add(a, uint32(i8))) = cl
	ag = ac
	ah = ad
h:
	i9 = eB + 1
	if i9 != j {
		ac = ag
		cl = cl + 5
		ad = ah
		eB = i9
		goto a7
	}
	E = x
	eH = base.B2i32(ag == 0) & base.B2i32(1 < ah)
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if bb == 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	cp = 0
	o3 = m.G0
	cq = o3 - 16
	m.G0 = cq
	if base.B2i32(bb == cp)|base.B2i32(d == cp) != 0 {
		ai = cp
		goto C
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if o4 == 0 {
		ai = cp
		goto C
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	jb = base.I32_rotl(ja, int32(15))
	jc = ja ^ 15104
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if jd != 0 {
		goto bc
	}
	jj = jb
	jk = jc
bd:
	cr = jk * 9
	eK = base.I32_rotl(jj+cr, int32(7)) * 5
	if i == 0 {
		eN = eK
		eO = cr
		goto aq
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if jl == 0 {
		eN = eK
		eO = cr
		goto aq
	}
	jm = jl
	jn = eK
	jo = cr
	eL = i + 1
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = (jo + jm&255) * 9
	jp = base.I32_rotl(eM+jn, int32(7)) * 5
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jq != 0 {
		jm = jq
		jn = jp
		jo = eM
		eL = eL + 1
		goto be
	}
	eN = jp
	eO = eM
aq:
	eP = 0
	jr = eO * 9
	js = 5
	eQ = base.I32_rotl(eN+jr, int32(7)) * js
	eR = eQ ^ jr + base.I32_rotl(eQ, int32(14))
	eS = eR ^ eQ + base.I32_rotl(eR, int32(26))
	jt = eS ^ eR + base.I32_rotl(eS, js)
	m.StepsLeft = b - 1
	o5 = Fn5157(m, bb, d, i, eP, jt^eS+base.I32_rotl(jt, int32(24)), cq+12)
	a = m.M
	b = m.StepsLeft
	o6 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if o6 == eP {
		ai = eP
		goto C
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(o5)+16))
	ai = o7
C:
	m.G0 = cq + 16
	if ai == 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if o8 <= 0 {
		aj = w
		B = p
		bh = y
		goto p
	}
	aC = w
	eT = 0
	aD = p
	bc = V
	cs = y
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = ai + 8 + eT*36
	S = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	T = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.B2i32(S == ju)&base.B2i32(T == 0)|base.B2i32(ju == T) != 0 {
		cF = aC
		cG = aD
		e2 = bc
		cH = cs
		goto D
	}
	jv = -649879474
	jw = 2147483647
	if T == 0 {
		goto bg
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if o9 == T {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if bd == 0 {
		goto E
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(Y)))
	jz = jy & (bd - 1)
	jA = jz
	cu = jx + jz<<3
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cu)))
	if jB == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if base.B2i32(be == 2147483647)|base.B2i32(jB != jy) == 0 {
		goto bj
	}
bk:
	cv = jA + 1
	pd = base.B2i32(cv == bd)
	if cv == bd {
		goto bl
	}
	jD = cv
bm:
	if cv == bd {
		goto bn
	}
	jE = cu + 8
bo:
	jA = jD
	cu = jE
	goto bi
aM:
	if bo != 13 {
		goto aQ
	}
	goto x
A:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < lv {
		w = q
		p = f
		j = t
		D = g
		V = h
		W = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = -1
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+52)))
	if lw&64 != 0 {
		goto ar
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	if 249 < lx-cY {
		goto ar
	}
	m.StepsLeft = b - 1
	ly = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
ar:
	m.StepsLeft = b - 1
	Fn6181(m, c+520, l0, c+496)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(c)+520))
	k3 = int64(uint64(cU) >> 32)
	if k3 == 0 {
		goto bp
	}
	e = base.I32_wrap_i64(k3)
	fy = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+500))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if am != 0 {
		goto bq
	}
	dt = fy
br:
	gB = fy
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = gC
	bz = gB
	du = gC
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bA == 32 {
		goto F
	}
	if 2 <= uint32((bA-9)&255) {
		goto bu
	}
	if bA != 10 {
		goto F
	}
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = gD
	lQ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = lQ + gD
bv:
	hS = bz + 1
	if hS < bz {
		goto bw
	}
	ea = hS
bx:
	hT = 1
	eb = by + hT
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if n6 != 0 {
		by = eb
		bz = ea
		du = du + hT
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = eb
	m.StepsLeft = b - 1
	n7 = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	gB = ea
	goto bs
by:
	if base.B2i32(bp == 13)|base.B2i32(uint32((bp-9)&255) < 2) != 0 {
		goto A
	}
	if uint32(bp) < 32 {
		w = q
		p = f
		j = t
		D = g
		V = h
		W = z
		goto d
	}
	goto A
aR:
	if fx != 15 {
		goto by
	}
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
	goto d
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 9054293
	bq = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 68, 3, bq, bq, bq, bq, 8527702, c+208)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = cU
	w = q
	p = f
	j = t
	D = g
	V = h
	W = z
	goto d
bq:
	fz = 0
	if base.B2i32(am == fz)|base.B2i32(d == fz) != 0 {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if fA == 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)+16))
	cZ = base.I32_rotl(fB, int32(15))
	c0 = fB ^ 15104
	if i != 0 {
		goto bz
	}
	c3 = c0
	c4 = cZ
bA:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fL != 0 {
		goto bB
	}
	fR = c3
	fS = c4
bC:
	br = fR * 9
	c7 = base.I32_rotl(fS+br, int32(7)) * 5
	if J != 0 {
		goto bD
	}
	bs = br
	bt = c7
bE:
	if e == 0 {
		dc = bs
		dd = bt
		goto as
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f2 == 0 {
		dc = bs
		dd = bt
		goto as
	}
	f3 = bs
	f4 = bt
	f5 = f2
	da = e + 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = (f3 + f5&255) * 9
	f6 = base.I32_rotl(db+f4, int32(7)) * 5
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if f7 != 0 {
		f3 = db
		f4 = f6
		f5 = f7
		da = da + 1
		goto bF
	}
	dc = db
	dd = f6
as:
	f8 = dc * 9
	f9 = 5
	de = base.I32_rotl(dd+f8, int32(7)) * f9
	lC = *(*int32)(unsafe.Add(a, uint32(am)))
	df = f8 ^ de + base.I32_rotl(de, int32(14))
	dg = de ^ df + base.I32_rotl(df, int32(26))
	ga = dg ^ df + base.I32_rotl(dg, f9)
	gb = ga ^ dg + base.I32_rotl(ga, int32(24))
	dh = fA - 1
	gc = gb & dh
	gd = lC + gc*20
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge == 0 {
		goto i
	}
	gf = ge
	an = gd
	di = 0
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf != gb|-2147483648 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bu = 0
	if i == bu {
		goto bH
	}
	gh = 0
	if base.B2i32(d == gh)|base.B2i32(aI == gh) != 0 {
		aK = bu
		goto r
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	gi = lE
	aJ = aI
	dm = i + 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = gi & 255
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gj != lF {
		aK = bu
		goto r
	}
	if gj != 0 {
		goto bJ
	}
bK:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+1))))
	if lG != 58 {
		aK = bu
		goto r
	}
	bv = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d+bv))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aJ+2))))
	if gm != lH {
		goto bM
	}
	gn = 1
	if gm != 0 {
		bv = bv + gn
		goto bL
	}
	aK = gn
r:
	ao = aK
j:
	if ao == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bw = 0
	if J == bw {
		goto bN
	}
	gq = 0
	if base.B2i32(e == gq)|base.B2i32(aL == gq) != 0 {
		aN = bw
		goto s
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	gr = lJ
	aM = aL
	dq = J + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = gr & 255
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gs != lK {
		aN = bw
		goto s
	}
	if gs != 0 {
		goto bP
	}
bQ:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if lL != 58 {
		aN = bw
		goto s
	}
	bx = 0
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(e+bx))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aM+2))))
	if gv != lM {
		goto bS
	}
	gw = 1
	if gv != 0 {
		bx = bx + gw
		goto bR
	}
	aN = gw
s:
	ap = aN
k:
	if ap == 0 {
		goto q
	}
	lN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 0 == lN {
		goto bT
	}
	gx = 0
bU:
	if gx == 0 {
		goto q
	}
	lO = *(*int32)(unsafe.Add(a, uint32(an)+16))
	gA = lO
bV:
	dt = gA
	goto br
i:
	gA = 0
	goto bV
bz:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fC != 0 {
		goto bW
	}
	fI = c0
	fJ = cZ
bX:
	fK = fI*9 + 522
	c3 = fK
	c4 = base.I32_rotl(fK+fJ, int32(7)) * 5
	goto bA
bW:
	fD = c0
	fE = cZ
	fF = fC
	c1 = i + 1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = (fD + fF&255) * 9
	fG = base.I32_rotl(c2+fE, int32(7)) * 5
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if fH != 0 {
		fD = c2
		fE = fG
		fF = fH
		c1 = c1 + 1
		goto bY
	}
	fI = c2
	fJ = fG
	goto bX
bB:
	fM = c3
	fN = c4
	fO = fL
	c5 = d + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = (fM + fO&255) * 9
	fP = base.I32_rotl(c6+fN, int32(7)) * 5
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if fQ != 0 {
		fM = c6
		fN = fP
		fO = fQ
		c5 = c5 + 1
		goto bZ
	}
	fR = c6
	fS = fP
	goto bC
bD:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fT != 0 {
		goto b0
	}
	fZ = br
	f0 = c7
b1:
	f1 = fZ*9 + 522
	bs = f1
	bt = base.I32_rotl(f1+f0, int32(7)) * 5
	goto bE
b0:
	fU = br
	fV = c7
	fW = fT
	c8 = J + 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = (fU + fW&255) * 9
	fX = base.I32_rotl(c9+fV, int32(7)) * 5
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if fY != 0 {
		fU = c9
		fV = fX
		fW = fY
		c8 = c8 + 1
		goto b2
	}
	fZ = c9
	f0 = fX
	goto b1
q:
	gy = gc + 1 + di
	if gy&dh != 0 {
		goto b3
	}
	lP = *(*int32)(unsafe.Add(a, uint32(am)))
	dr = lP
b4:
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ds == 0 {
		goto i
	}
	gz = di + 1
	if uint32(gz) <= uint32((gy-ds)&dh) {
		gf = ds
		an = dr
		di = gz
		goto bG
	}
	goto i
bH:
	if d == aI {
		goto b5
	}
	if d == 0 {
		goto b6
	}
	if aI == 0 {
		goto b7
	}
	dj = d
	dk = aI
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if gg == lD {
		goto b9
	}
	ao = 0
	goto j
b5:
	ao = 1
	goto j
b6:
	ao = 0
	goto j
b7:
	ao = 0
	goto j
b9:
	dl = 1
	if gg != 0 {
		dj = dj + dl
		dk = dk + dl
		goto b8
	}
	aK = dl
	goto r
bJ:
	gk = 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if gl != 0 {
		gi = gl
		aJ = aJ + gk
		dm = dm + gk
		goto bI
	}
	goto bK
bM:
	ao = 0
	goto j
bN:
	if e == aL {
		goto ca
	}
	if e == 0 {
		goto cb
	}
	if aL == 0 {
		goto cc
	}
	dn = e
	do = aL
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if gp == lI {
		goto ce
	}
	ap = 0
	goto k
ca:
	ap = 1
	goto k
cb:
	ap = 0
	goto k
cc:
	ap = 0
	goto k
ce:
	dp = 1
	if gp != 0 {
		dn = dn + dp
		do = do + dp
		goto cd
	}
	aN = dp
	goto s
bP:
	gt = 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if gu != 0 {
		gr = gu
		aM = aM + gt
		dq = dq + gt
		goto bO
	}
	goto bQ
bS:
	ap = 0
	goto k
bT:
	gx = 1
	goto bU
b3:
	dr = an + 20
	goto b4
F:
	n5 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = n5 + 1
	goto bv
cf:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = by
	if bz < 5 {
		bB = u
		goto G
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if lR&64 != 0 {
		bB = u
		goto G
	}
	lS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if 249 < lS-du {
		bB = u
		goto G
	}
	m.StepsLeft = b - 1
	lT = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bB = lV
G:
	lW = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	if lX != 61 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn6073(m, l0)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gE = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gF = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bD = gF
	bE = gE
	dv = gF
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if bF == 32 {
		goto H
	}
	if 2 <= uint32((bF-9)&255) {
		goto cj
	}
	if bF != 10 {
		goto H
	}
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = gG
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = l4 + gG
ck:
	hc = bE + 1
	if hc < bE {
		goto cl
	}
	dP = hc
cm:
	hd = 1
	dQ = bD + hd
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if mG != 0 {
		bD = dQ
		bE = dP
		dv = dv + hd
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dQ
	m.StepsLeft = b - 1
	mH = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gE = dP
	goto ch
bu:
	if bA != 13 {
		goto cf
	}
	goto F
l:
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = cU
	if r == 0 {
		K = q
		L = f
		N = t
		O = g
		P = h
		Q = z
		goto I
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+500))
	he = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if he < 0 {
		goto cn
	}
	aX = he
co:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if base.B2i32(hi != e)|dR == 0 {
		goto cp
	}
	if hi == dR {
		goto cq
	}
	hs = 0
	ht = q + 5
	if base.B2i32(f == hs)|base.B2i32(h < ht) == hs {
		goto cr
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	hv = 5
	b0 = base.I32_div_s(hu, hv)
	if hv <= hu {
		goto cs
	}
	b1 = 10
ct:
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	nr = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	hA = m.T0[nr].(func(*base.Module, int32, int32) int32)(m, nq, b1*20)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	if hA != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
cw:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	k = nE
	l = g
	n = nF
b:
	if G == 0 {
		K = q
		L = k
		N = t
		O = l
		P = n
		Q = z
		goto I
	}
	nG = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[nG].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	K = q
	L = k
	N = t
	O = l
	P = n
	Q = z
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+52)))
	if nI&64 != 0 {
		b2 = a0
		goto at
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if 249 < nJ-nK {
		b2 = a0
		goto at
	}
	m.StepsLeft = b - 1
	nL = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b2 = nN
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	hJ = hI - 47
	if hJ != 0 {
		goto cx
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+1)))
	if nO == 62 {
		w = K
		p = L
		j = N
		D = O
		V = P
		W = Q
		goto d
	}
cy:
	v = b2
	hK = 0
	hL = hI
	d3 = d2
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3
	a1 = hK
	d5 = hL
	d6 = d3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = d5 & 255
	if d7 == 32 {
		goto J
	}
	if 2 <= uint32((d5-9)&255) {
		goto cB
	}
	if d7 != 10 {
		goto J
	}
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = hM
	nP = *(*int32)(unsafe.Add(a, uint32(v)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = nP + hM
cC:
	hN = a1 + 1
	if hN < a1 {
		goto cD
	}
	d8 = hN
cE:
	hO = 1
	d9 = d6 + hO
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hP != 0 {
		d4 = d4 + hO
		a1 = d8
		d5 = hP
		d6 = d9
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d9
	m.StepsLeft = b - 1
	n2 = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	v = hQ
	hK = d8
	hL = n4
	d3 = hR
	goto cz
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = e
	bC = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 41, 3, e, bC, bC, bC, 9046436, c+464)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	r = bC
	G = aH
	goto l
H:
	mF = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = mF + 1
	goto ck
cF:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bD
	if bE < 5 {
		goto K
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+52)))
	if l5&64 != 0 {
		goto K
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if 249 < l6-dv {
		goto K
	}
	m.StepsLeft = b - 1
	l7 = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
K:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = aO
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	aP = Fn6127(m, l0, c+492, c+480, dt, base.B2i32(J == aO)&base.B2i32(gH == e)|base.B2i32(gH == J))
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if aP == 0 {
		r = aO
		G = aH
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+480))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ma == 0 {
		goto au
	}
	gJ = 0
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(gI&2 == gJ)|(base.B2i32(dt&1048576 == gJ)|base.B2i32(mb != 1)) != 0 {
		goto au
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = e
	m.StepsLeft = b - 1
	Fn6065(m, l0, 4, 530, 2, e, d, dw, dw, 9049994, c+448)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
au:
	gK = gI & 1
	md = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if J != md {
		goto av
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if me == 0 {
		aW = aO
		goto L
	}
	gL = 8657103
	if e == gL {
		goto cG
	}
	if e == 0 {
		goto cH
	}
	dx = e
	dy = gL
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gM != mf {
		goto cJ
	}
	gN = 1
	if gM != 0 {
		dx = dx + gN
		dy = dy + gN
		goto cI
	}
	bG = 1
M:
	if bG == 0 {
		aW = aO
		goto L
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	o = Fn5075(m, aP, mg)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if o == 0 {
		goto aw
	}
	gO = 0
	if o == gO {
		goto c
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch gP - 73 {
	case 0:
		goto cK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto m
	case 15:
		goto cL
	default:
	}
	gQ = gP - 105
	if gQ == 0 {
		goto cM
	}
	if gQ == 15 {
		goto cN
	}
m:
	dA = gO
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = dA + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o+dA))))
	if uint32((bH&223-65)&255) < 26 {
		dA = aQ
		goto cO
	}
	dB = aQ - 1
	if 4 <= dB {
		goto cP
	}
	if dB < 2 {
		goto c
	}
	aR = 1
	if bH == 0 {
		as = aR
		goto f
	}
	if bH != 45 {
		goto c
	}
	bI = o + aQ
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((dC-48)&255) < 10 {
		goto cQ
	}
	if uint32((dC&223-65)&255) <= 25 {
		goto cR
	}
	U = bI
	aq = dC
cS:
	gU = U - o
	gV = gU - aQ
	switch gV - 2 {
	case 0:
		bL = U
		aU = aq
		goto N
	default:
	case 2:
		aT = U
		dF = aq
		goto cT
	}
	if uint32(gV-5) < 4 {
		aV = aq
		goto O
	}
	if gU-3 != aQ {
		goto c
	}
	if aq == 0 {
		as = aR
		goto f
	}
	if aq != 45 {
		goto c
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if uint32((mm-48)&255) < 10 {
		goto cU
	}
	dE = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = 1
	aS = dE + gW
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+U+gW))))
	if uint32((bJ&223-65)&255) < 26 {
		dE = aS
		goto cV
	}
	gX = aS + U
	if aS == 3 {
		bL = gX
		aU = bJ
		goto N
	}
	if uint32(aS-6) < 4 {
		aV = bJ
		goto O
	}
	if aS != 5 {
		goto c
	}
	aT = gX
	dF = bJ
cT:
	if dF == 0 {
		as = aR
		goto f
	}
	if dF != 45 {
		goto c
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if uint32((mn-48)&255) < 10 {
		goto cW
	}
	dG = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = 1
	bK = dG + gY
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG+aT+gY))))
	if uint32((dH&223-65)&255) < 26 {
		dG = bK
		goto cX
	}
	if uint32(bK-6) < 4 {
		aV = dH
		goto O
	}
	if bK != 3 {
		goto c
	}
	bL = bK + aT
	aU = dH
N:
	if aU == 0 {
		as = aR
		goto f
	}
	if aU != 45 {
		goto c
	}
	dI = aR
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = dI + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bL+dI))))
	if uint32((g0&223-65)&255) < 26 {
		dI = gZ
		goto cY
	}
	if uint32(gZ-11) < 4294967292 {
		as = 0
		goto f
	}
	aV = g0
O:
	bM = base.B2i32(aV == 0) | base.B2i32(aV == 45)
P:
	if bM != 0 {
		aW = o
		goto L
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = o
	g1 = 1
	m.StepsLeft = b - 1
	Fn6065(m, l0, g1, 98, g1, o, bN, bN, bN, 9048400, c+432)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	aW = o
L:
	g2 = 8739968
	if e == g2 {
		goto cZ
	}
	if e == 0 {
		goto c0
	}
	dJ = e
	dK = g2
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if g3 != ms {
		goto c2
	}
	g4 = 1
	if g3 != 0 {
		dJ = dJ + g4
		dK = dK + g4
		goto c1
	}
	bO = 1
Q:
	if bO != 0 {
		goto c3
	}
	if aW == 0 {
		goto av
	}
	bS = aW
R:
	mA = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[mA].(func(*base.Module, int32))(m, bS)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
av:
	r = aP
	G = gK
	goto l
cj:
	if bF != 13 {
		goto cF
	}
	goto H
aw:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	bT = 0
	if gK == bT {
		r = bT
		G = bT
		goto l
	}
	mD = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[mD].(func(*base.Module, int32))(m, aP)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	r = bT
	G = 1
	goto l
cG:
	bG = 1
	goto M
cH:
	bG = 0
	goto M
cJ:
	bG = 0
	goto M
f:
	bM = as
	goto P
c:
	as = 0
	goto f
t:
	dz = o + 2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if uint32((gR&223-65)&255) < 26 {
		dz = dz + 1
		goto c4
	}
	bM = base.B2i32(gR == 0)
	goto P
cM:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if ml != 45 {
		goto m
	}
	goto t
cL:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mk == 45 {
		goto t
	}
	goto m
cN:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mj != 45 {
		goto m
	}
	goto t
cK:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if mi != 45 {
		goto m
	}
	goto t
cP:
	bM = base.B2i32(bH == 0) & base.B2i32(uint32(dB) < 9)
	goto P
S:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if 9 < uint32((mo-48)&255) {
		goto c
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	if 9 < uint32((mp-48)&255) {
		goto c
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	bL = ar + 3
	aU = mq
	goto N
cQ:
	ar = bI
	goto S
cR:
	gS = bI
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = gS + 1
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if uint32((gT&223-65)&255) < 26 {
		gS = dD
		goto c5
	}
	U = dD
	aq = gT
	goto cS
cU:
	ar = U + 1
	goto S
cW:
	ar = aT + 1
	goto S
c6:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = A
	hb = 1
	m.StepsLeft = b - 1
	Fn6065(m, l0, hb, 102, hb, A, bR, bR, bR, 9056438, c+416)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	bS = A
	goto R
cZ:
	bO = 1
	goto Q
c0:
	bO = 0
	goto Q
c2:
	bO = 0
	goto Q
c3:
	mt = *(*int32)(unsafe.Add(a, uint32(c)+492))
	m.StepsLeft = b - 1
	A = Fn5075(m, aP, mt)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if A == 0 {
		goto aw
	}
	g5 = 8449433
	if A == g5 {
		goto c7
	}
	if A == 0 {
		goto c8
	}
	dL = A
	dM = g5
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if g6 != mv {
		goto da
	}
	g7 = 1
	if g6 != 0 {
		dL = dL + g7
		dM = dM + g7
		goto c9
	}
	bP = 1
T:
	if bP != 0 {
		goto db
	}
	g8 = 8663925
	if A == g8 {
		goto dc
	}
	if A == 0 {
		goto dd
	}
	dN = A
	dO = g8
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if g9 != mx {
		goto df
	}
	ha = 1
	if g9 != 0 {
		dN = dN + ha
		dO = dO + ha
		goto de
	}
	bQ = 1
U:
	if bQ == 0 {
		goto c6
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(my))) = 1
	bS = A
	goto R
c7:
	bP = 1
	goto T
c8:
	bP = 0
	goto T
da:
	bP = 0
	goto T
db:
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(mw))) = 0
	bS = A
	goto R
dc:
	bQ = 1
	goto U
dd:
	bQ = 0
	goto U
df:
	bQ = 0
	goto U
cl:
	dP = 2147483647
	goto cm
cn:
	if r == 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	hf = Fn24553(m, r)
	a = m.M
	b = m.StepsLeft
	hg = 0
	if hg < hf {
		goto dh
	}
	hh = hg
di:
	dS = hh
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = dS
	aX = dS
	goto co
dg:
	dS = 0
	goto dj
dh:
	hh = hf
	goto di
cp:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	Fn5558(m, c+480, mJ, r, aX)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = k4
	k5 = int64(uint64(k4) >> 32)
	if k5 == 0 {
		goto dk
	}
	H = base.I32_wrap_i64(k5)
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if mM == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	mN = Fn5200(m, H, c+480)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN < 0 {
		goto dl
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if dT == 0 {
		goto dm
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dT)))
	if mR != 0 {
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = H
	dU = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 100, 1, H, dU, dU, dU, 9052475, c+288)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+480))
	hj = mT
do:
	m.StepsLeft = b - 1
	Fn5202(m, hj)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
dp:
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if H == mV {
		goto dq
	}
	if aX != 29 {
		goto V
	}
	hk = 8973756
	if H == hk {
		goto dr
	}
	if H == 0 {
		goto ds
	}
	dV = H
	dW = hk
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if hl != mY {
		goto du
	}
	hm = 1
	if hl != 0 {
		dV = dV + hm
		dW = dW + hm
		goto dt
	}
	bV = 1
W:
	if bV == 0 {
		goto V
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, au, au, au, au, 9050765, c+256)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dk:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
V:
	hn = 0
	m.StepsLeft = b - 1
	m0 = Fn6174(m, l0, hn, c+520, hn)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	k = f
	l = g + base.B2i32(0 < m0)
	n = h
	goto b
dl:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dm:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = H
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 99, 2, H, bU, bU, bU, 9059375, c+272)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto dp
dn:
	hj = dT
	goto do
dq:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if mW == e {
		k = f
		l = g
		n = h
		goto b
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, at, at, at, at, 9055180, c+240)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dr:
	bV = 1
	goto W
ds:
	bV = 0
	goto W
du:
	bV = 0
	goto W
cq:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	Fn5558(m, c+480, m2, r, aX)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = k6
	k7 = int64(uint64(k6) >> 32)
	if k7 == 0 {
		goto dv
	}
	C = base.I32_wrap_i64(k7)
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if e == m5 {
		goto dw
	}
	if ho == C {
		goto dx
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if e == m8 {
		goto dy
	}
	if aX != 29 {
		goto ax
	}
	hp = 8973756
	if C == hp {
		goto dz
	}
	if C == 0 {
		goto dA
	}
	dX = C
	dY = hp
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hq != na {
		goto dC
	}
	hr = 1
	if hq != 0 {
		dX = dX + hr
		dY = dY + hr
		goto dB
	}
	bW = 1
X:
	if bW == 0 {
		goto ax
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, ay, ay, ay, ay, 9050765, c+400)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dv:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dw:
	if ho == C {
		k = f
		l = g
		n = h
		goto b
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, av, av, av, av, 9059333, c+304)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dx:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, aw, aw, aw, aw, 9038489, c+320)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dy:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, ax, ax, ax, ax, 9050718, c+336)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
ax:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if nc == 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	ne = Fn5200(m, C, c+480)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ne < 0 {
		goto dE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if bY == 0 {
		goto dF
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if ni == 0 {
		d0 = bY
		goto ay
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if nj != 0 {
		d0 = bY
		goto ay
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = e
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 100, 1, e, C, dZ, dZ, 9052506, c+384)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+480))
	d0 = nl
ay:
	m.StepsLeft = b - 1
	Fn5202(m, d0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
dG:
	m.StepsLeft = b - 1
	nn = Fn6174(m, l0, c+504, c+520, 0)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	k = f
	l = g + base.B2i32(0 < nn)
	n = h
	goto b
dz:
	bW = 1
	goto X
dA:
	bW = 0
	goto X
dC:
	bW = 0
	goto X
dD:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bX
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = e
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 200, 2, e, bX, bX, bX, 9055931, c+352)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dE:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	k = f
	l = g
	n = h
	goto b
dF:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 99, 2, e, C, bZ, bZ, 9059407, c+368)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 114, 8787095)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto cw
az:
	hE = 2
	aZ = aY + q<<(uint(hE)%32)
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(hC+t<<(uint(hE)%32)))) = base.I32_wrap_i64(cU)&2147483647 | G<<31
	*(*int32)(unsafe.Add(a, uint32(aZ+4))) = dR
	ny = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = ny
	hF = q + 3
	if G != 0 {
		goto dI
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	nA = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	*(*int32)(unsafe.Add(a, uint32(aY+hF<<2))) = r - nA
	nB = *(*int32)(unsafe.Add(a, uint32(c)+492))
	nC = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ+16))) = r + nB - nC
	hH = z
dJ:
	K = ht
	L = aY
	N = t + 1
	O = g
	P = hD
	Q = hH
	goto I
cr:
	np = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	hC = np
	aY = f
	hD = h
	goto az
cs:
	if 89478485 < uint32(b0) {
		goto dH
	}
	hw = 100000000
	hx = 1
	hy = int32(uint32(b0+hx) >> (uint(hx) % 32))
	if uint32(hw-hy) < uint32(b0) {
		goto dK
	}
	hz = hy + b0
dL:
	b1 = hz
	goto ct
dK:
	hz = hw
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = d1
	hB = b1 * 5
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = hB
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	hC = d1
	aY = nx
	hD = hB
	goto az
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = hA
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	nu = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	d1 = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, nt, b1<<2)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if d1 != 0 {
		goto dM
	}
	goto cv
dI:
	nz = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(aZ+16))) = r + nz
	*(*int32)(unsafe.Add(a, uint32(aY+hF<<2))) = r
	hH = 1
	goto dJ
cx:
	if hJ != 15 {
		goto cy
	}
	w = K
	p = L
	j = N
	D = O
	V = P
	W = Q
	goto d
J:
	n1 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = n1 + 1
	goto cC
dN:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d6
	if 5 <= a1 {
		goto dO
	}
	if a1 != 0 {
		az = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 9048711
	b3 = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 65, 3, b3, b3, b3, b3, 8527702, c+224)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	w = K
	p = L
	j = N
	D = O
	V = P
	W = Q
	goto d
cB:
	if d7 != 13 {
		goto dN
	}
	goto J
u:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+52)))
	if nW&64 != 0 {
		q = K
		aH = G
		f = L
		t = N
		g = O
		h = P
		z = Q
		goto z
	}
	nX = *(*int32)(unsafe.Add(a, uint32(az)+20))
	nY = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if 249 < nX-nY {
		q = K
		aH = G
		f = L
		t = N
		g = O
		h = P
		z = Q
		goto z
	}
	m.StepsLeft = b - 1
	nZ = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	q = K
	aH = G
	f = L
	t = N
	g = O
	h = P
	z = Q
	goto z
dO:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if nQ&64 != 0 {
		az = v
		goto u
	}
	nR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if 249 < nR-d4 {
		az = v
		goto u
	}
	m.StepsLeft = b - 1
	nS = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	az = nU
	goto u
cD:
	d8 = 2147483647
	goto cE
bw:
	ea = 2147483647
	goto bx
aS:
	hY = hX
	hZ = hV
	h0 = hW
	ec = d + 1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = (h0 + hY&255) * 9
	h1 = base.I32_rotl(ed+hZ, int32(7)) * 5
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h2 != 0 {
		hY = h2
		hZ = h1
		h0 = ed
		ec = ec + 1
		goto dP
	}
	h3 = h1
	h4 = ed
	goto aT
aY:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 114, 8787095)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	a7 = aA
	X = a4
	goto o
aW:
	og = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+64))
	if b8 != 0 {
		goto dQ
	}
dR:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ij = *(*int32)(unsafe.Add(a, uint32(b7)+36))
	if b8 != 0 {
		goto dS
	}
	en = ie
dT:
	ik = -1
	il = *(*int32)(unsafe.Add(a, uint32(en)))
	im = og + il
	if uint32(im) < uint32(il) {
		goto dU
	}
	eo = im
dV:
	in = eo + 20
	if uint32(in) < uint32(eo) {
		goto dW
	}
	a5 = in
dX:
	*(*int32)(unsafe.Add(a, uint32(en))) = a5
	io = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(io == 0)|base.B2i32(uint32(a5) < 1000001) != 0 {
		goto Y
	}
	if a5 != -1 {
		goto dY
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 9069371
	b9 = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, b9, b9, b9, b9, 8527702, c+176)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
Y:
	m.StepsLeft = b - 1
	on = Fn6174(m, l0, 0, R-16, 1)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	cd = aA
	ce = a4 + base.B2i32(0 < on)
	goto an
dQ:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+72)))
	if oh&2 != 0 {
		goto Y
	}
	goto dR
dS:
	en = b8 + 76
	goto dT
dU:
	eo = ik
	goto dV
dW:
	a5 = ik
	goto dX
dY:
	oj = base.I32_div_u_s(a5, io)
	ip = -1
	ok = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	ol = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	iq = ij + (ok - ol)
	if uint32(iq) < uint32(ij) {
		goto d0
	}
	ep = iq
d1:
	ir = ep + oi
	if uint32(ir) < uint32(ep) {
		goto d2
	}
	is = ir
d3:
	if uint32(oj) <= uint32(is) {
		goto Y
	}
	goto dZ
d0:
	ep = ip
	goto d1
d2:
	is = ip
	goto d3
aX:
	op = *(*int32)(unsafe.Add(a, uint32(R)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+64))
	if cb != 0 {
		goto d4
	}
d5:
	or = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	it = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	if cb != 0 {
		goto d6
	}
	eq = ie
d7:
	iu = -1
	iv = *(*int32)(unsafe.Add(a, uint32(eq)))
	iw = op + iv
	if uint32(iw) < uint32(iv) {
		goto d8
	}
	er = iw
d9:
	ix = er + 20
	if uint32(ix) < uint32(er) {
		goto ea
	}
	a6 = ix
eb:
	*(*int32)(unsafe.Add(a, uint32(eq))) = a6
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(iy == 0)|base.B2i32(uint32(a6) < 1000001) != 0 {
		goto Z
	}
	if a6 != -1 {
		goto ec
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 9069371
	cc = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, cc, cc, cc, cc, 8527702, c+192)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
Z:
	m.StepsLeft = b - 1
	ow = Fn6174(m, l0, R-24, R-16, 1)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	cd = aA
	ce = a4 + base.B2i32(0 < ow)
	goto an
d4:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+72)))
	if oq&2 != 0 {
		goto Z
	}
	goto d5
d6:
	eq = cb + 76
	goto d7
d8:
	er = iu
	goto d9
ea:
	a6 = iu
	goto eb
ec:
	os = base.I32_div_u_s(a6, iy)
	iz = -1
	ot = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	ou = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	iA = it + (ot - ou)
	if uint32(iA) < uint32(it) {
		goto ee
	}
	es = iA
ef:
	iB = es + or
	if uint32(iB) < uint32(es) {
		goto eg
	}
	iC = iB
eh:
	if uint32(os) <= uint32(iC) {
		goto Z
	}
	goto ed
ee:
	es = iz
	goto ef
eg:
	iC = iz
	goto eh
aZ:
	et = 0
	eu = iE
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = p + et<<2
	aB = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if aB != 0 {
		goto ej
	}
	iN = eu
ek:
	ew = 2147483647
	ck = iN
aA:
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ew
	iO = et + 5
	if iO < w {
		et = iO
		eu = ck
		goto ei
	}
	iP = ck
	goto a0
ej:
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if oA == aB {
		goto el
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = aB
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	a8 = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if a8 == 0 {
		goto aa
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	iH = (a8 - 1) & cg
	iI = iH
	ch = iG + iH<<3
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if iJ == 0 {
		goto aa
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if base.B2i32(ci == 2147483647)|base.B2i32(iJ != cg) == 0 {
		goto en
	}
eo:
	cj = iI + 1
	oD = base.B2i32(cj == a8)
	if cj == a8 {
		goto ep
	}
	iK = cj
eq:
	if cj == a8 {
		goto er
	}
	iL = ch + 8
es:
	iI = iK
	ch = iL
	goto em
el:
	ew = 2147483646
	ck = eu
	goto aA
aa:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = iM
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = iF
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aB
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 201, 2, aB, iF, d, iM, 9057064, c+160)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	iN = cg
	goto ek
et:
	oE = *(*int32)(unsafe.Add(a, uint32(ev)+24))
	if oE <= ci {
		ew = ci
		ck = cg
		goto aA
	}
	goto aa
en:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oC = *(*int32)(unsafe.Add(a, uint32(oB+ci<<3)))
	if oC == aB {
		goto et
	}
	goto eo
ep:
	iK = 0
	goto eq
er:
	iL = iG
	goto es
e:
	kU = 0
	if base.B2i32(W == kU)|base.B2i32(j <= kU) != 0 {
		goto ab
	}
	fn = 0
	if j != 1 {
		goto eu
	}
	kZ = fn
	k0 = fn
ev:
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+kZ<<2)))
	if 0 <= qB {
		goto ab
	}
	qC = *(*int32)(unsafe.Add(a, uint32(aa+k0<<2)+12))
	qD = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[qD].(func(*base.Module, int32))(m, qC)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	cT = ak
	goto n
aB:
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	ak = 0
	aa = qp
	goto e
ew:
	m.StepsLeft = b - 1
	Fn6068(m, l0, 114, 8787095)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	goto aB
a3:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	ak = d
	aa = p
	goto e
a2:
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	iT = oH
	ez = x << 2
	goto a4
a5:
	base.MemoryFill(m, iT, int32(255), ez)
	goto a6
a8:
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ba = -263905534
	af = oN
	goto ap
a9:
	if a9 != 0 {
		ag = ac
		ah = ad
		goto h
	}
	ba = -649879474
	af = 0
	goto ap
ba:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eF = iZ
	i0 = eE
	i1 = iY
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = eF << 2
	i3 = oT + i2
	oU = *(*int32)(unsafe.Add(a, uint32(i3)))
	if ae != oU {
		goto ac
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	switch i4 - 2147483646 {
	case 0:
		goto ey
	case 1:
		goto ez
	default:
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	oX = *(*int32)(unsafe.Add(a, uint32(oW+i4<<3+4)))
	if af == oX {
		goto ad
	}
ac:
	cn = i1 + 1
	o2 = base.B2i32(uint32(cn) < uint32(x))
	if uint32(cn) < uint32(x) {
		goto eA
	}
	i6 = 0
eB:
	if uint32(cn) < uint32(x) {
		goto eC
	}
	co = iX
eD:
	i7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 0 <= i7 {
		eF = i7
		i0 = co
		i1 = i6
		goto ex
	}
	i8 = co
	goto bb
ad:
	if eF == 2147483647 {
		ag = ac
		ah = ad
		goto h
	}
	oY = *(*int32)(unsafe.Add(a, uint32(i2+p)+4))
	if oY == a9 {
		goto eE
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ae
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 203, 2, ae, af, cm, cm, 9056835, c+144)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	ag = ac
	ah = ad + 1
	goto h
ez:
	if af != 0 {
		goto ac
	}
	goto ad
ey:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if af != oV {
		goto ac
	}
	goto ad
eE:
	if a9 == 0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = a9
	i5 = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 42, 3, a9, ae, i5, i5, 9056737, c+128)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ag = ac + 1
	ah = ad
	goto h
eF:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ae
	eG = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 42, 3, ae, eG, eG, eG, 9056794, c+112)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	ag = ac + 1
	ah = ad
	goto h
eA:
	i6 = cn
	goto eB
eC:
	co = i0 + 4
	goto eD
p:
	if eH == 0 {
		goto ae
	}
	kd = E << 2
	if kd != 0 {
		goto eG
	}
eH:
	if j <= 0 {
		goto ae
	}
	ke = 0
	cI = ke
	e3 = ke
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = B + cI<<2
	bi = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	if bi == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(kf)))
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP+e3<<2)))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	kg = *(*int32)(unsafe.Add(a, uint32(pR)+24))
	e5 = base.I32_rotl(kg, int32(15))
	e6 = kg ^ 15104
	cJ = 0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = bi + cJ
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh))))
	if ki == 0 {
		bj = e5
		e8 = e6
		goto af
	}
	cK = (e6 + ki) * 9
	e7 = base.I32_rotl(cK+e5, int32(7)) * 5
	if cJ == -2 {
		bj = e7
		e8 = cK
		goto af
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(kh+1))))
	if kj == 0 {
		bj = e7
		e8 = cK
		goto af
	}
	kk = (cK + kj) * 9
	e5 = base.I32_rotl(kk+e7, int32(7)) * 5
	e6 = kk
	cJ = cJ + 2
	goto eJ
bc:
	je = jd
	jf = jb
	jg = jc
	eI = d + 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = (jg + je&255) * 9
	jh = base.I32_rotl(eJ+jf, int32(7)) * 5
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if ji != 0 {
		je = ji
		jf = jh
		jg = eJ
		eI = eI + 1
		goto eK
	}
	jj = jh
	jk = eJ
	goto bd
eL:
	aj = cF
	B = cG
	bh = cH
	goto p
D:
	kc = eT + 1
	pN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kc < pN {
		aC = cF
		eT = kc
		aD = cG
		bc = e2
		cs = cH
		goto bf
	}
	goto eL
w:
	if ex < 2 {
		goto ag
	}
	pj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	jG = (pj ^ aE + aE<<5 + int32(uint32(aE)>>26)&31 | -2147483648) & (E - 1)
	eV = jF + jG<<2
	jH = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 0 <= jH {
		goto eM
	}
	jP = eV
eN:
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
ag:
	ps = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if cB != 0 {
		goto eO
	}
eP:
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	jQ = *(*int32)(unsafe.Add(a, uint32(cA)+36))
	if cB != 0 {
		goto eQ
	}
	eX = l0 + 468
eR:
	jR = -1
	jS = *(*int32)(unsafe.Add(a, uint32(eX)))
	jT = ps + jS
	if uint32(jT) < uint32(jS) {
		goto eS
	}
	eY = jT
eT:
	jU = eY + 20
	if uint32(jU) < uint32(eY) {
		goto eU
	}
	bf = jU
eV:
	*(*int32)(unsafe.Add(a, uint32(eX))) = bf
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(jV == 0)|base.B2i32(uint32(bf) < 1000001) != 0 {
		goto ah
	}
	if bf != -1 {
		goto eW
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 9069371
	cC = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 114, 3, cC, cC, cC, cC, 8527702, c - -64)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
ah:
	j0 = aC + 5
	if j0 <= bc {
		goto eY
	}
	j1 = 0
eZ:
	if j1 == 0 {
		goto e0
	}
	e0 = aD
	kb = bc
e1:
	bg = e0 + aC<<2
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = cw
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = T
	pH = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if pJ == 0 {
		goto ai
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if pK != 1 {
		goto ai
	}
	pL = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if pL == 0 {
		goto ai
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	m.StepsLeft = b - 1
	Fn6065(m, l0, 4, 538, 2, S, d, e1, e1, 9040770, c+48)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
ai:
	cF = j0
	cG = e0
	e2 = kb
	cH = cs + 1
	goto D
bg:
	cw = jw
	aE = jv
	Z = 0
	goto w
bh:
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = 2147483646
	aE = -263905534
	Z = pa
	goto w
e2:
	pg = *(*int32)(unsafe.Add(a, uint32(jC+4)))
	ph = *(*int32)(unsafe.Add(a, uint32(ct)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph+be*20)+8))
	cw = be
	aE = pi
	Z = pg
	goto w
E:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = T
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 201, 2, T, S, d, eU, 9057064, c+96)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	cw = jw
	aE = jv
	Z = eU
	goto w
e3:
	pe = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	if pe <= be {
		goto e2
	}
	goto E
bj:
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	jC = pb + be<<3
	pc = *(*int32)(unsafe.Add(a, uint32(jC)))
	if pc == T {
		goto e3
	}
	goto bk
bl:
	jD = 0
	goto bm
bn:
	jE = jx
	goto bo
eM:
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	eW = jH
	jI = eV
	jJ = jG
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = eW << 2
	jL = pk + jK
	pl = *(*int32)(unsafe.Add(a, uint32(jL)))
	if S != pl {
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+8))
	switch jM - 2147483646 {
	case 0:
		goto e5
	case 1:
		goto e6
	default:
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	po = *(*int32)(unsafe.Add(a, uint32(pn+jM<<3+4)))
	if Z == po {
		goto ak
	}
aj:
	cy = jJ + 1
	pr = base.B2i32(uint32(cy) < uint32(E))
	if uint32(cy) < uint32(E) {
		goto e7
	}
	jN = 0
e8:
	if uint32(cy) < uint32(E) {
		goto e9
	}
	cz = jF
fa:
	jO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 0 <= jO {
		eW = jO
		jI = cz
		jJ = jN
		goto e4
	}
	jP = cz
	goto eN
ak:
	if eW == 2147483647 {
		goto ag
	}
	pp = *(*int32)(unsafe.Add(a, uint32(jK+aD)+4))
	if pp == T {
		goto fb
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 203, 2, S, Z, cx, cx, 9056835, c+80)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	goto ag
e6:
	if Z != 0 {
		goto aj
	}
	goto ak
e5:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if Z != pm {
		goto aj
	}
	goto ak
fb:
	cF = aC
	cG = aD
	e2 = bc
	cH = cs
	goto D
e7:
	jN = cy
	goto e8
e9:
	cz = jI + 4
	goto fa
eO:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+72)))
	if pt&2 != 0 {
		goto ah
	}
	goto eP
eQ:
	eX = cB + 76
	goto eR
eS:
	eY = jR
	goto eT
eU:
	bf = jR
	goto eV
eW:
	pv = base.I32_div_u_s(bf, jV)
	jW = -1
	pw = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	px = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	jX = jQ + (pw - px)
	if uint32(jX) < uint32(jQ) {
		goto fc
	}
	eZ = jX
fd:
	jY = eZ + pu
	if uint32(jY) < uint32(eZ) {
		goto fe
	}
	jZ = jY
ff:
	if uint32(pv) <= uint32(jZ) {
		goto ah
	}
	goto eX
fc:
	eZ = jW
	goto fd
fe:
	jZ = jW
	goto ff
eY:
	j1 = aD
	goto eZ
e0:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	j3 = 5
	cD = base.I32_div_s(j2, j3)
	if j3 <= j2 {
		goto fg
	}
	cE = 10
fh:
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	pA = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	j8 = m.T0[pA].(func(*base.Module, int32, int32) int32)(m, pz, cE*20)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	if j8 != 0 {
		goto fi
	}
fj:
	m.StepsLeft = b - 1
	Fn6063(m, l0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto aB
fg:
	if 89478485 < uint32(cD) {
		goto ew
	}
	j4 = 100000000
	j5 = 1
	j6 = int32(uint32(cD+j5) >> (uint(j5) % 32))
	if uint32(j4-j6) < uint32(cD) {
		goto fk
	}
	j7 = j6 + cD
fl:
	cE = j7
	goto fh
fk:
	j7 = j4
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = j9
	ka = cE * 5
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = ka
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	e0 = pG
	kb = ka
	goto e1
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = j8
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	pD = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	j9 = m.T0[pD].(func(*base.Module, int32, int32) int32)(m, pC, cE<<2)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if j9 != 0 {
		goto fm
	}
	goto fj
ae:
	if 0 < aj {
		goto fn
	}
fo:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+516))
	p7 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if fh == p7 {
		goto fp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if fh != 0 {
		goto fq
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if kN != 2147483647 {
		fl = kN
		goto aC
	}
	I = 0
g:
	kQ = 0
	if base.B2i32(i == kQ)|I == kQ {
		goto fr
	}
fs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if kR == 0 {
		ak = d
		aa = B
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(kR)+116))
	if fm == 0 {
		ak = d
		aa = B
		goto e
	}
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if qg != 0 {
		ak = d
		aa = B
		goto e
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < X {
		goto ft
	}
	kT = 0
	ql = base.I32_div_s(aj, int32(5))
	m.StepsLeft = b - 1
	m.T0[fm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, kS, d, i, I, kT, kT, ql, bh, B)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	ak = d
	aa = B
	goto e
eG:
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	base.MemoryFill(m, pO, int32(255), kd)
	goto eH
v:
	kw = e3 + 1
	if kw != j {
		cI = cI + 5
		e3 = kw
		goto eI
	}
	goto ae
fu:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	kn = (pQ | -2147483648 ^ fb + fb<<5 + int32(uint32(fb)>>26)&31 | -2147483648) & (E - 1)
	fc = km + kn<<2
	ko = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 0 <= ko {
		goto fv
	}
	ku = fc
fw:
	*(*int32)(unsafe.Add(a, uint32(ku))) = cI
	goto v
fx:
	e9 = bj ^ e8 + base.I32_rotl(bj, int32(14))
	fa = bj ^ e9 + base.I32_rotl(e9, int32(26))
	kl = fa ^ e9 + base.I32_rotl(fa, int32(5))
	fb = kl ^ fa + base.I32_rotl(kl, int32(24)) | -2147483648
	goto fu
af:
	goto fx
fy:
	if fd == 2147483647 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bi
	kv = 0
	m.StepsLeft = b - 1
	Fn6065(m, l0, 1, 42, 3, bi, e4, kv, kv, 9056737, c+32)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	goto v
fv:
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	fd = ko
	kp = fc
	kq = kn
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kr = pS + fd<<2
	pT = *(*int32)(unsafe.Add(a, uint32(kr)))
	if pT == e4 {
		goto fA
	}
fB:
	cL = kq + 1
	pV = base.B2i32(uint32(cL) < uint32(E))
	if uint32(cL) < uint32(E) {
		goto fC
	}
	ks = 0
fD:
	if uint32(cL) < uint32(E) {
		goto fE
	}
	cM = km
fF:
	kt = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 0 <= kt {
		fd = kt
		kp = cM
		kq = ks
		goto fz
	}
	ku = cM
	goto fw
fA:
	pU = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	if bi == pU {
		goto fy
	}
	goto fB
fC:
	ks = cL
	goto fD
fE:
	cM = kp + 4
	goto fF
fn:
	kx = 1
	pX = base.I32_div_u_s(aj-kx, int32(5))
	ky = 0
	aF = B + 16
	fe = ky
	ff = ky
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = aF - 8
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	switch kA - 2147483646 {
	case 0:
		goto fH
	case 1:
		fg = 0
		goto aD
	default:
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ+kA<<3+4)))
	fg = p0
aD:
	*(*int32)(unsafe.Add(a, uint32(kz))) = fg
	if j <= fe {
		goto aE
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	p2 = *(*int32)(unsafe.Add(a, uint32(p1+ff)))
	if p2 < 0 {
		goto aE
	}
	kB = aF - 4
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p3 = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	p4 = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = p3 + p4
	p5 = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	p6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = p5 + p6
aE:
	kD = fe + 1
	if pX+kx != kD {
		aF = aF + 20
		fe = kD
		ff = ff + 4
		goto fG
	}
	goto fo
fH:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	fg = pY
	goto aD
fp:
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	I = p8
	goto g
aC:
	qc = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	if fl < qc {
		goto fI
	}
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	kO = *(*int32)(unsafe.Add(a, uint32(qd+fl<<3+4)))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	if qe != 0 {
		goto fJ
	}
	kP = 0
fK:
	I = kP
	goto g
fq:
	cO = 0
	bk = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if bk == cO {
		I = cO
		goto g
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+512))
	kG = kF & (bk - 1)
	kH = kE + kG<<3
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	if kI == 0 {
		I = cO
		goto g
	}
	kJ = kG
	fi = kH
	kK = kI
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kF != kK {
		goto aF
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fj == 2147483647 {
		goto aF
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	qa = *(*int32)(unsafe.Add(a, uint32(p9+fj<<3)))
	if qa == fh {
		fl = fj
		goto aC
	}
aF:
	cP = kJ + 1
	qb = base.B2i32(cP == bk)
	if cP == bk {
		goto fM
	}
	kL = cP
fN:
	if cP == bk {
		goto fO
	}
	fk = fi + 8
fP:
	kM = *(*int32)(unsafe.Add(a, uint32(fk)))
	if kM != 0 {
		kJ = kL
		fi = fk
		kK = kM
		goto fL
	}
	I = cO
	goto g
fM:
	kL = 0
	goto fN
fO:
	fk = kE
	goto fP
fI:
	I = 0
	goto g
fJ:
	kP = kO
	goto fK
fr:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn6065(m, l0, 3, 201, 2, i, d, cQ, cQ, 9057022, c+16)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto fs
ft:
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	qj = base.I32_div_s(aj, int32(5))
	m.StepsLeft = b - 1
	m.T0[fm].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, kS, d, i, I, X, qh+(qi-X)<<3, qj, bh, B)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ak = d
	aa = B
	goto e
eu:
	kV = 1
	kW = j & -2
	kX = 10
	kY = fn
	cR = 4
	cS = aa + 32
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qr = *(*int32)(unsafe.Add(a, uint32(qq+cR-4)))
	if qr < 0 {
		goto fR
	}
fS:
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	qw = *(*int32)(unsafe.Add(a, uint32(qv+cR)))
	if qw < 0 {
		goto fT
	}
fU:
	fo = kY + 2
	if kW != fo {
		kY = fo
		cR = cR + 8
		cS = cS + 40
		goto fQ
	}
	if j&kV == 0 {
		goto ab
	}
	kZ = fo
	k0 = int32(uint32(kW-2)>>(uint(kV)%32))*kX + kX
	goto ev
fR:
	qs = *(*int32)(unsafe.Add(a, uint32(cS-20)))
	qt = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[qt].(func(*base.Module, int32))(m, qs)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	goto fS
fT:
	qx = *(*int32)(unsafe.Add(a, uint32(cS)))
	qy = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, qx)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	goto fU
aO:
	fp = 2147483647
	goto aP
}
func Fn13253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, en, cq, k4, cr, k5, R, eo, ep, eq, cs, k6, ct, er, cu, k7 int64
	var cv, es, et, S, eu, ev, T, ew, ex, k8, k9, cw, ey, U, ez, la int64
	var lb, V, eA, eB, lc, W, X, eC, eD, ld, Y, eE, eF, le, eG, eH int64
	var cx, eI, Z, eJ, eK, eL, aa, eM, lf, lg, eN, ab, eO, lh, li, ac int64
	var eP, eQ, lj, eR, ad, eS, eT, eU, ae, eV, lk, ll, af, eW, eX, eY int64
	var lm, a6, cy, eZ, e0, ag, e1, e2, e3, e4, e5, aE, cz, ah, ai, e6 int64
	var e7, ln, e8, aF, e9, aj, fa, ak, fb, fc, lo int64
	var lp, c, cA, lq, lr, fd, a7, ls, lt, aG, lu, fe, lv, lw, lx, ly int32
	var lz, ff, lA, cB, lB, lC, x, al, lD, fg, lE, lF, a8, fh, lG, fi int32
	var lH, lI, fj, lJ, lK, s, fk, lL, fl, lM, aH, a9, am, an, lN, lO int32
	var lP, fm, fn, fo, cC, cD, fp, fq, fr, fs, cE, aI, ft, lQ, lR, fu int32
	var fv, lS, fw, ba, lT, fx, fy, bb, fz, lU, lV, y, ao, lW, fA, fB int32
	var fC, lX, lY, aJ, fD, lZ, fE, l4, l5, l6, l7, ap, z, l8, cF, l9 int32
	var ma, aK, fF, mb, mc, md, bc, cG, me, mf, fG, mg, mh, A, bd, be int32
	var fH, mi, mj, mk, fI, fJ, ml, fK, fL, mm, fM, mn, mo, mp, mq, mr int32
	var fN, fO, ms, mt, bf, cH, fP, mu, mv, fQ, bg, mw, mx, aL, my, fR int32
	var mz, mA, mB, mC, mD, mE, mF, fS, mG, fT, mH, mI, fU, mJ, bh, cI int32
	var fV, mK, mL, bi, cJ, fW, mM, mN, mO, mP, mQ, mR, fX, bj, mS, mT int32
	var aM, mU, fY, mV, mW, mX, mY, mZ, fZ, m0, f0, m1, m2, f1, m3, m4 int32
	var f2, m5, aN, aO, aq, f3, ar, f4, f5, m6, m7, m8, m9, na, aP, e int32
	var cK, nb, nc, nd, f, k, ne, t, w, B, bk, f6, cL, f7, f8, nf int32
	var f9, ga, ng, nh, ni, nj, nk, bl, gb, cM, gc, nl, nm, bm, cN, nn int32
	var no, gd, np, nq, C, bn, bo, ge, nr, ns, nt, gf, gg, nu, gh, gi int32
	var nv, gj, nw, nx, ny, nz, nA, gk, gl, nB, nC, nD, nE, cO, bp, gm int32
	var cP, gn, nF, nG, bq, cQ, nH, nI, gp, nJ, nK, D, br, bs, gq, nL int32
	var nM, nN, gr, gs, nO, gt, gu, nP, gv, nQ, nR, nS, nT, nU, gw, gx int32
	var nV, cR, nW, nX, nY, bt, gy, cS, gz, nZ, gA, n0, n1, n2, n3, bu int32
	var gB, cT, gC, n4, n5, gD, n6, n7, n8, gE, gF, n9, oa, ob, oc, gG int32
	var bv, gH, cU, gI, gJ, od, oe, of, gK, gL, og, oh, cV, cW, gM, aQ int32
	var oi, r, u, gN, bw, oj, ok, aR, bx, as, at, ol, om, on, gO, gP int32
	var gQ, cX, cY, gR, gS, gT, gU, cZ, aS, gV, oo, op, gW, gX, oq, gY int32
	var by, or, aT, bz, au, av, os, ot, ou, gZ, g0, g1, c0, c1, g2, g3 int32
	var g4, g5, c2, aU, g6, ov, ow, g7, g8, ox, g9, bA, o, oy, ha, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, hb, oS, aV, bB, aw, ax, oT, oU, oV, hc, hd, he, c3, c4 int32
	var hf, hg, hh, hi, c5, aW, hj, oW, oX, hk, hl, oY, hm, bC, oZ, aX int32
	var bD, ay, az, o0, o1, o2, hn, ho, hp, c6, c7, hq, hr, hs, ht, c8 int32
	var aY, hu, o3, o4, hv, hw, o5, hx, bE, bF, c9, da, o6, o7, o8, hy int32
	var o9, hz, hA, pa, hB, db, hC, hD, hE, hF, hG, pb, pc, pd, pe, pf int32
	var dc, pg, hH, hI, ph, pi, hJ, hK, hL, hM, hN, hO, aZ, pj, hP, pk int32
	var dd, bG, de, hQ, pl, pm, a0, hR, pn, po, bH, df, pp, pq, hS, pr int32
	var ps, E, bI, bJ, hT, pt, pu, pv, hU, hV, pw, hW, hX, px, hY, py int32
	var pz, pA, pB, pC, hZ, h0, pD, h1, h2, dg, pE, h3, pF, a1, bK, aA int32
	var aB, pG, pH, pI, h4, h5, h6, dh, di, h7, h8, h9, ia, dj, a2, ib int32
	var pJ, pK, ic, id, pL, ie, bL, dk, dl, a3, pM, pN, g, pO, pP, pQ int32
	var pR, bM, dm, pS, pT, ig, pU, pV, F, bN, bO, ih, pW, pX, pY, ii int32
	var ij, pZ, ik, il, p0, im, p1, p2, p3, p4, p5, in, io, p6, p7, p8 int32
	var bP, dn, p9, qa, ip, qb, qc, G, bQ, bR, iq, qd, qe, qf, ir, is int32
	var qg, it, iu, qh, iv, qi, qj, qk, ql, qm, iw, ix, qn, do, qo, iy int32
	var iz, a4, qp, qq, qr, dp, qs, qt, qu, bS, dq, qv, qw, iA, qx, qy int32
	var H, bT, bU, iB, qz, qA, qB, iC, iD, qC, iE, iF, qD, iG, qE, qF int32
	var qG, qH, qI, iH, iI, qJ, iJ, iK, dr, bV, ds, qK, bW, iL, iM, iN int32
	var qL, iO, iP, qM, qN, iQ, iR, iS, qO, qP, qQ, iT, qR, iU, iV, qS int32
	var iW, dt, iX, iY, iZ, i0, i1, qT, qU, qV, qW, qX, du, qY, i2, i3 int32
	var qZ, i4, q0, bX, q1, i5, q2, dv, q3, q4, q5, q6, i6, q7, i7, i8 int32
	var q8, i9, dw, ja, jb, jc, jd, je, q9, ra, rb, rc, rd, dx, re, jf int32
	var jg, rf, jh, rg, ji, jj, jk, dy, rh, ri, a5, jl, rj, rk, rl, bY int32
	var dz, rm, rn, jm, ro, rp, I, bZ, b0, jn, rq, rr, rs, jo, jp, rt int32
	var jq, jr, ru, js, rv, rw, rx, ry, rz, jt, ju, rA, jv, jw, jx, dA int32
	var rB, dB, rC, dC, rD, dD, rE, dE, rF, dF, rG, dG, rH, dH, rI, i int32
	var j, rJ, rK, jy, b1, jz, dI, jA, rL, rM, b2, jB, dJ, jC, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, rV, dK, rW, rX, jD, rY, jE, jF, rZ, jG int32
	var dL, jH, jI, jJ, jK, jL, jM, r0, aC, r1, dM, r2, r3, b3, dN, jN int32
	var r4, r5, b4, dO, jO, r6, r7, b5, dP, jP, r8, r9, sa, sb, sc, dQ int32
	var sd, dR, se, dS, sf, dT, sg, dU, sh, dV, si, l, n, sj, sk, jQ int32
	var sl, dW, sm, sn, so, jR, sp, jS, jT, sq, jU, dX, jV, jW, jX, jY int32
	var jZ, sr, ss, st, su, sv, dY, sw, j0, j1, sx, j2, sy, sz, b6, dZ int32
	var sA, sB, j3, sC, sD, J, b7, b8, j4, sE, sF, sG, j5, j6, sH, j7 int32
	var j8, sI, j9, sJ, sK, sL, sM, sN, ka, kb, sO, kc, kd, ke, sP, kf int32
	var d0, b9, kg, d1, kh, sQ, sR, ki, sS, sT, ca, d2, sU, sV, kj, sW int32
	var sX, K, cb, cc, kk, sY, sZ, s0, kl, km, s1, kn, ko, s2, kp, s3 int32
	var s4, s5, s6, s7, kq, kr, s8, d3, ks, s9, ta, tb, tc, h, td, te int32
	var cd, d4, tf, tg, kt, th, ti, L, ce, cf, ku, tj, tk, tl, kv, kw int32
	var tm, kx, ky, tn, kz, to, tp, tq, tr, ts, kA, kB, tt, tu, tv, tw int32
	var tx, ty, v, tz, d5, tA, d6, tB, d7, tC, d8, tD, d9, tE, p, q int32
	var tF, tG, tH, tI, tJ, ea, tK, tL, kC, tM, kD, kE, tN, kF, eb, kG int32
	var kH, kI, kJ, kK, kL, tO, aD, tP, ec, tQ, tR, cg, ed, kM, tS, tT int32
	var ch, ee, kN, tU, tV, ci, ef, kO, tW, tX, tY, kP, eg, tZ, t0, cj int32
	var t1, t2, kQ, t3, t4, ck, eh, t5, t6, kR, t7, t8, N, cl, cm, kS int32
	var t9, ua, ub, kT, kU, uc, kV, kW, ud, kX, ue, uf, ug, uh, ui, kY int32
	var kZ, uj, k0, uk, cn, ul, um, un, d int32
	var uo, ei, up, uq, O, ur, us, ej, ut, ek, co, el, uu, uv, uw, em float64
	var ux, uy, uz, uA, P, k1, k2, uB, cp, uC, uD, uE, uF float64
	var k3, uG float32
	_, _, _ = nc, oL, oN
	Q = 0
	lp = m.G0
	c = lp - 176
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	if l1 == 0 {
		goto aN
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(al&63)+uint32(_consts[23]))))
	fg = 1
	if uint32((lD-fg)&255) <= uint32(fg) {
		goto aO
	}
	fi = 514
	if al&fi != fi {
		goto ac
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if lH != 1 {
		goto ac
	}
	lI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	s = lI
aP:
	if s == 0 {
		goto aQ
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c + 120
	lL = base.B2i32(fk == 45)
	fl = s + lL
	lM = m.G0
	aH = lM - 16
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c + 80
	a9 = fl
	am = 8797039
	an = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	lO = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO<<1)+uint32(_consts[24]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fn == 48 {
		goto aS
	}
	fo = fn - 49
	cC = a9
	cD = fo
	fp = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((fq-58)&255) < 246 {
		ba = an
		goto j
	}
	fr = 1
	fs = fp*10 + fq - 48
	if cD&255 != 0 {
		cC = cC + fr
		cD = cD - fr
		fp = fs
		goto aT
	}
	cE = a9 + fo&255 + 1
	aI = fs
aU:
	if base.B2i32(aI < base.I32_extend8_s(lN-48))|base.B2i32(lP < aI) != 0 {
		ba = an
		goto j
	}
	if fm == 0 {
		goto aV
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fm != lR {
		ba = an
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fv = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fu + fv
	lS = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = aI
	fw = 1
	a9 = cE + fw
	am = am + fv
	an = an + fw
	goto aR
a:
	m.G0 = c + 176
	m.StepsLeft = b
	return d
g:
	if 2 <= l1 {
		goto aW
	}
aX:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if t3 != 0 {
		goto k
	}
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if t4 == 0 {
		goto aY
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(kR-10000) < 4294952583 {
		goto aZ
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	t8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	N = t7
	cl = kR
	cm = t8
D:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if kS&1 == 0 {
		goto a0
	}
aZ:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l3))) = ak
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(t9)
a1:
	k0 = 1
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if uk&2 != 0 {
		d = k0
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060799999 < uint64(lo) {
		d = k0
		goto a
	}
	cn = 0
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if ul == cn {
		d = cn
		goto a
	}
	um = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if um < 29 {
		d = cn
		goto a
	}
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(un)
	d = cn
	goto a
a2:
	co = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = co
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	m4 = m3 | 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(m4)
	f2 = 0
	if base.B2i32(base.F64_ge(co, float64(0)) == f2)|base.B2i32(base.F64_lt(co, float64(5.3734845e+06)) == f2) != 0 {
		goto g
	}
	m5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(m5)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(co, float64(8.64e+07)), float64(0.5)))
	goto g
i:
	d = 1
	goto a
ad:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(f1))) = et
	*(*int64)(unsafe.Add(a, uint32(l3))) = et
	goto i
a3:
	es = 0
	*(*int64)(unsafe.Add(a, uint32(a7))) = es
	*(*int64)(unsafe.Add(a, uint32(l3))) = es
	d = cA
	goto a
aN:
	cA = 1
	m.StepsLeft = b - 1
	lq = Fn13265(m, l0)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	if lq == 0 {
		d = cA
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	en = *(*int64)(unsafe.Add(a, uint32(fd)+56))
	if en == 0 {
		goto a4
	}
	cr = en
a5:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cr
	if cr <= 0 {
		d = cA
		goto a
	}
	lA = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(lA)
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cB
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	lC = lB&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(lC)
	d = cB
	goto a
b:
	m.StepsLeft = b
	return 0
a4:
	a7 = fd + 56
	ls = *(*int32)(unsafe.Add(a, uint32(l0)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if lu < 2 {
		goto ae
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if fe == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	lv = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, aG, a7)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto b
	}
	ff = lv
a6:
	if ff != 0 {
		goto a3
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(a7)))
	cr = k4
	goto a5
ae:
	lx = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	m.StepsLeft = b - 1
	ly = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, aG, c+120)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
	uo = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ei = base.F64_mul(uo, float64(8.64e+07))
	if base.F64_lt(ei, float64(-9.223372036854775e+18)) != 0 {
		cq = int64(-9223372036854775807 - 1)
		goto af
	}
	if base.F64_gt(ei, float64(9.223372036854775e+18)) != 0 {
		cq = 9223372036854775807
		goto af
	}
	cq = base.I64_trunc_sat_f64_s(ei)
af:
	*(*int64)(unsafe.Add(a, uint32(a7))) = cq
	ff = ly
	goto a6
aO:
	if al&8 != 0 {
		goto a7
	}
	if al&36 != 0 {
		goto a8
	}
	if al&18 == 0 {
		O = float64(0)
		a8 = 1
		goto E
	}
	m.StepsLeft = b - 1
	uq = Fn12241(m, x)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	O = uq
	a8 = lF | 1
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = O
	fh = 0
	if base.B2i32(base.F64_ge(O, float64(0)) == fh)|base.B2i32(base.F64_lt(O, float64(5.3734845e+06)) == fh) != 0 {
		goto g
	}
	lG = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(lG)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(O, float64(8.64e+07)), float64(0.5)))
	goto g
a7:
	up = *(*float64)(unsafe.Add(a, uint32(x)))
	O = up
	a8 = 1
	goto E
a8:
	k5 = *(*int64)(unsafe.Add(a, uint32(x)))
	O = base.F64_convert_i64_s(k5)
	a8 = 1
	goto E
ac:
	fj = 1
	if al&fj != 0 {
		d = fj
		goto a
	}
	m.StepsLeft = b - 1
	lJ = Fn12242(m, x, 1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto b
	}
	s = lJ
	goto aP
aQ:
	d = 1
	goto a
ag:
	m.StepsLeft = b - 1
	mt = Fn13267(m, s, l3, 1)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto g
	}
	bf = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+s))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[25]))))
	if cH == fP {
		goto ba
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[26]))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[26]))))
	if mB != mC {
		goto ah
	}
bb:
	bf = bf + 1
	goto a9
bc:
	if ba != 3 {
		goto ag
	}
	if fk == 45 {
		goto bd
	}
be:
	fx = fl + 9
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 1
	bb = fx + fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[27]))))
	if lU&fy|base.B2i32(fz == 84) != 0 {
		fx = bb
		goto bf
	}
	m.StepsLeft = b - 1
	lV = Fn13267(m, bb, l3, 1)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		goto bg
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if l4 != 0 {
		goto ag
	}
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ap = l6
	z = l7
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	l8 = 256
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(l8)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = cF
	if int32(1)<<(uint(ap)%32)&5546 != 0 {
		aK = 31
		goto G
	}
	if ap != 2 {
		aK = 30
		goto G
	}
	if z&3 == 0 {
		goto bh
	}
bi:
	aK = 28
G:
	if aK < cF {
		goto bj
	}
	fF = 0
bk:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(fF)
	mb = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if mb == 0 {
		goto g
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if mc != 0 {
		goto l
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if md == 0 {
		goto bl
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(fG-10000) < 4294952583 {
		goto bm
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	A = mg
	bd = fG
	be = mh
H:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if fH&1 == 0 {
		goto bn
	}
bm:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	mi = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mi)
bo:
	goto g
j:
	goto bc
aS:
	cE = a9
	aI = 0
	goto aU
aV:
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ft + 4
	lQ = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = aI
	ba = an + 1
	goto j
bd:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0 - lT
	goto be
bg:
	y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+120))
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if lW != 24 {
		ap = y
		z = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fB = 1
	fC = fA + fB
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fC
	if fB<<(uint(y)%32)&5546 != 0 {
		aJ = 31
		goto I
	}
	if y != 2 {
		aJ = 30
		goto I
	}
	if ao&3 == 0 {
		goto bp
	}
bq:
	aJ = 28
I:
	if fA < aJ {
		ap = y
		z = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fC - aJ
	fD = 1
	lZ = base.B2i32(11 < y)
	if 11 < y {
		goto br
	}
	fE = y + fD
bs:
	ap = fE
	z = ao + lZ
	goto F
bp:
	lX = base.I32_rem_s(ao, int32(400))
	lY = base.I32_rem_s(ao, int32(100))
	if base.B2i32(lX == 0)|lY != 0 {
		aJ = 29
		goto I
	}
	goto bq
br:
	fE = fD
	goto bs
bh:
	l9 = base.I32_rem_s(z, int32(400))
	ma = base.I32_rem_s(z, int32(100))
	if base.B2i32(l9 == 0)|ma != 0 {
		aK = 29
		goto G
	}
	goto bi
bj:
	fF = cF - aK
	goto bk
l:
	goto bo
bn:
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(mj)
	mk = base.B2i32(A < 3)
	if A < 3 {
		goto bt
	}
	fI = A
bu:
	fJ = 306001
	ml = base.I32_div_s(fI*fJ+fJ, int32(10000))
	fK = bd - mk
	fL = 100
	mm = base.I32_div_u_s(fK*36525+172251900, fL)
	fM = (fK + 4800) & 65535
	mn = base.I32_div_u_s(fM, fL)
	mo = base.I32_div_u_s(fM, int32(400))
	eo = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(be+ml+mm-mn+mo+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eo
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if mp == 0 {
		goto l
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ur = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ep = base.I64_extend_i32_s(mq*60000+mr*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ur, float64(1000)), float64(0.5))) + eo)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ep
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if fN == 0 {
		goto l
	}
	fO = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fO
	ms = fH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(ms)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ep - base.I64_extend_i32_s(fN*60000)
	goto l
bl:
	bc = 1
	cG = 2000
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if me == 0 {
		A = bc
		bd = cG
		be = bc
		goto H
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if mf != 24 {
		A = bc
		bd = cG
		be = 1
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	A = bc
	bd = cG
	be = 2
	goto H
bt:
	fI = A + 12
	goto bu
ah:
	fU = 0
	m.StepsLeft = b - 1
	mJ = Fn12486(m, s, c+168)
	a = m.M
	b = m.StepsLeft
	if fU < mJ {
		goto a2
	}
	bh = fU
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh+s))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[28]))))
	if cI == fV {
		goto bw
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[26]))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[26]))))
	if mK == mL {
		goto ai
	}
	bi = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bi+s))))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[29]))))
	if cJ == fW {
		goto by
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26]))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[26]))))
	if mM != mN {
		goto i
	}
bz:
	bi = bi + 1
	goto bx
aj:
	*(*int64)(unsafe.Add(a, uint32(l3))) = ct
	if ct <= 0 {
		goto i
	}
	mG = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(mG)
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = fT
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	mI = mH&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mI)
	goto g
ak:
	if fS != 0 {
		f1 = bg
		goto ad
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(bg)))
	ct = k6
	goto aj
bA:
	mD = *(*int32)(unsafe.Add(a, uint32(aL)+64))
	m.StepsLeft = b - 1
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aL, c+120)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto b
	}
	us = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ej = base.F64_mul(us, float64(8.64e+07))
	if base.F64_lt(ej, float64(-9.223372036854775e+18)) != 0 {
		cs = int64(-9223372036854775807 - 1)
		goto al
	}
	if base.F64_gt(ej, float64(9.223372036854775e+18)) != 0 {
		cs = 9223372036854775807
		goto al
	}
	cs = base.I64_trunc_sat_f64_s(ej)
al:
	*(*int64)(unsafe.Add(a, uint32(bg))) = cs
	fS = mE
	goto ak
am:
	goto bA
ba:
	if cH != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	mu = Fn13265(m, l0)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto b
	}
	if mu == 0 {
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eq = *(*int64)(unsafe.Add(a, uint32(fQ)+56))
	if eq != 0 {
		ct = eq
		goto aj
	}
	bg = fQ + 56
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = *(*int32)(unsafe.Add(a, uint32(aL)))
	if my < 2 {
		goto am
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if fR == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	mz = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, aL, bg)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto b
	}
	fS = mz
	goto ak
ai:
	bh = bh + 1
	goto bv
an:
	m.StepsLeft = b - 1
	mO = Fn13265(m, l0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto b
	}
	if mO == 0 {
		goto i
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	mR = mQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(mR)
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	er = *(*int64)(unsafe.Add(a, uint32(fX)+56))
	if er == 0 {
		goto bB
	}
	cv = er
bC:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cv
	if cv <= 0 {
		goto i
	}
	m0 = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(m0)
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(f0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = f0
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	m2 = m1&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(m2)
	goto g
bw:
	if cI == 0 {
		goto an
	}
	goto ai
by:
	if cJ != 0 {
		goto bz
	}
	goto an
bD:
	f1 = bj
	goto ad
bB:
	bj = fX + 56
	mS = *(*int32)(unsafe.Add(a, uint32(l0)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(mT)))
	mU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mU < 2 {
		goto ao
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if fY == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	mV = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, aM, bj)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto b
	}
	fZ = mV
bE:
	if fZ != 0 {
		goto bD
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(bj)))
	cv = k7
	goto bC
ao:
	mX = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	m.StepsLeft = b - 1
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, aM, c+120)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto b
	}
	ut = *(*float64)(unsafe.Add(a, uint32(c)+120))
	ek = base.F64_mul(ut, float64(8.64e+07))
	if base.F64_lt(ek, float64(-9.223372036854775e+18)) != 0 {
		cu = int64(-9223372036854775807 - 1)
		goto ap
	}
	if base.F64_gt(ek, float64(9.223372036854775e+18)) != 0 {
		cu = 9223372036854775807
		goto ap
	}
	cu = base.I64_trunc_sat_f64_s(ek)
ap:
	*(*int64)(unsafe.Add(a, uint32(bj))) = cu
	fZ = mY
	goto bE
aW:
	aN = l3 + 8
	aO = c + 128
	aq = 1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = l2 + aq<<2
	ar = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	f5 = 514
	if f4&f5 != f5 {
		goto aq
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	if m6 != 1 {
		goto aq
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aP = ar
	e = m7
ar:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+16)))
	if cK&2 != 0 {
		goto bG
	}
	if cK&17 != 0 {
		goto J
	}
bH:
	m.StepsLeft = b - 1
	nc = Fn12354(m, aP, 1)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto b
	}
J:
	f = 1
	if e == 0 {
		d = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))))
	switch ne - 43 {
	case 0, 2, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bI
	default:
		d = f
		goto a
	case 54:
		goto bJ
	case 56:
		goto bK
	case 58:
		goto bL
	case 59:
		goto bM
	case 63:
		goto bN
	case 65:
		goto bO
	case 72:
		goto bP
	case 74:
		goto bQ
	case 76:
		goto bR
	}
bS:
	goto aX
aq:
	if f4&1 != 0 {
		aP = ar
		e = 0
		goto ar
	}
	m.StepsLeft = b - 1
	m8 = Fn12242(m, ar, 1)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto b
	}
	na = *(*int32)(unsafe.Add(a, uint32(f3)))
	aP = na
	e = m8
	goto ar
bG:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+18)))
	if nb == 1 {
		goto J
	}
	if cK&17 == 0 {
		goto bH
	}
	goto J
c:
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if t2&2 != 0 {
		d = f
		goto a
	}
	kQ = aq + 1
	if kQ != l1 {
		aq = kQ
		goto bF
	}
	goto bS
as:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if tH == 0 {
		goto bT
	}
	ea = e + 7
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if tK != 0 {
		aD = ea
		goto K
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(e9) {
		goto bU
	}
	fa = base.I64_div_u_s(e9+43200000, int64(86400000))
	kC = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(fa), float64(32044.75)), float64(36524.25)))
	tM = base.I32_div_s(kC+48, int32(-4))
	kD = base.I32_wrap_i64(fa) + kC + tM + 1498
	kE = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(kD), float64(-122.1)), float64(365.25)))
	tN = base.I32_div_u_s(kE&32767*36525, int32(100))
	kF = kD - tN
	eb = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(kF), float64(30.6001)))
	if eb < 14 {
		goto bV
	}
	kG = -13
bW:
	kH = kG + eb
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = kH
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = kF - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(eb), float64(30.6001)))
	if 2 < kH {
		goto bX
	}
	kI = -4715
bY:
	kJ = kI + kE
	kK = ea
	kL = 8
bZ:
	tO = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(tO)
	*(*int32)(unsafe.Add(a, uint32(l3+kL))) = kJ
	aD = kK
K:
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = 4633640925873330717
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = 253403070487
	tP = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(tP)
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ec
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	tR = tQ & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tR)
	cg = ec
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cg+aD))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[30]))))
	if ed == kM {
		goto b1
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[26]))))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[26]))))
	if tS == tT {
		goto at
	}
	ch = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ch+aD))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[31]))))
	if ee == kN {
		goto b3
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[26]))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[26]))))
	if tU == tV {
		goto au
	}
	ci = 0
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ci+aD))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[32]))))
	if ef == kO {
		goto b5
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[26]))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[26]))))
	if tW != tX {
		d = f
		goto a
	}
b6:
	ci = ci + 1
	goto b4
f:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+uint32(_consts[26]))))
	if tG != p {
		d = f
		goto a
	}
	goto as
b7:
	if cO&223 != 78 {
		goto b8
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if d5 == 0 {
		p = B
		q = 9030058
		goto f
	}
	if d5&223 != 68 {
		goto b9
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if d6 == 0 {
		p = B
		q = 9030059
		goto f
	}
	if d6 != 32 {
		goto ca
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7 == 0 {
		p = B
		q = 9030060
		goto f
	}
	if d7&223 != 79 {
		goto cb
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if d8 == 0 {
		p = B
		q = 9030061
		goto f
	}
	if d8&223 != 70 {
		goto cc
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if d9 == 0 {
		p = B
		q = 9030062
		goto f
	}
	if d9 == 32 {
		goto as
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[26]))))
	p = tE
	q = 9030062
	goto f
h:
	if v == 0 {
		goto c
	}
	d = f
	goto a
av:
	b9 = 0
	kg = k
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = kg & 255
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[33]))))
	if d1 == kh {
		goto ce
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[26]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+uint32(_consts[26]))))
	if tw != tx {
		d = f
		goto a
	}
cf:
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(b9+gG))))
	b9 = b9 + 1
	kg = ty
	goto cd
m:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = d0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(d0)
	goto c
aw:
	jQ = e + 8
	m.StepsLeft = b - 1
	sl = Fn12486(m, jQ, c+168)
	a = m.M
	b = m.StepsLeft
	if sl <= 0 {
		d = f
		goto a
	}
	cp = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_le(base.F64_abs(cp), float64(6)) == 0 {
		d = f
		goto a
	}
	dW = base.I32_trunc_sat_f64_s(cp)
	if base.B2i32(base.I64_reinterpret_f64(cp) != base.I64_reinterpret_f64(base.F64_convert_i32_s(dW)))&base.F64_ne(cp, float64(0)) != 0 {
		d = f
		goto a
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sm != 0 {
		goto ax
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sn == 0 {
		goto cg
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eU) {
		goto ch
	}
	eV = base.I64_div_u_s(eU+43200000, int64(86400000))
	jR = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eV), float64(32044.75)), float64(36524.25)))
	sp = base.I32_div_s(jR+48, int32(-4))
	jS = base.I32_wrap_i64(eV) + jR + sp + 1498
	jT = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(jS), float64(-122.1)), float64(365.25)))
	sq = base.I32_div_u_s(jT&32767*36525, int32(100))
	jU = jS - sq
	dX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(jU), float64(30.6001)))
	if dX < 14 {
		goto ci
	}
	jV = -13
cj:
	jW = jV + dX
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = jU - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dX), float64(30.6001)))
	if 2 < jW {
		goto ck
	}
	jX = -4715
cl:
	jY = jX + jT
	jZ = 8
cm:
	sr = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(sr)
	*(*int32)(unsafe.Add(a, uint32(l3+jZ))) = jY
ax:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ss == 0 {
		goto cn
	}
co:
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(j2)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = j2
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sy != 0 {
		goto n
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sz == 0 {
		goto cp
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(j3-10000) < 4294952583 {
		goto cq
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	sD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	J = sC
	b7 = j3
	b8 = sD
L:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if j4&1 == 0 {
		goto cr
	}
cq:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l3))) = af
	sE = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sE)
cs:
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	lm = base.I64_div_s(eY+129600000, int64(86400000))
	a6 = base.I64_rem_s(lm, int64(7))
	kc = dW >> 31
	cy = base.I64_extend_i32_u(dW ^ kc - kc)
	if a6 == cy {
		goto m
	}
	if cy < a6 {
		goto ct
	}
	eZ = a6
cu:
	e0 = (cy-eZ)*86400000 + eY
	*(*int64)(unsafe.Add(a, uint32(l3))) = e0
	kd = 45
	m.StepsLeft = b - 1
	ke = Fn24545(m, jQ, kd)
	a = m.M
	b = m.StepsLeft
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	if sP == kd {
		goto cv
	}
	kf = 0
cw:
	if kf == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = e0 - 604800000
	goto m
e:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+uint32(_consts[26]))))
	if sk != l {
		d = f
		goto a
	}
	goto aw
cx:
	if cV&223 != 69 {
		goto cy
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dQ == 0 {
		l = w
		n = 9027964
		goto e
	}
	if dQ&223 != 69 {
		goto cz
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dR == 0 {
		l = w
		n = 9027965
		goto e
	}
	if dR&223 != 75 {
		goto cA
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dS == 0 {
		l = w
		n = 9027966
		goto e
	}
	if dS&223 != 68 {
		goto cB
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dT == 0 {
		l = w
		n = 9027967
		goto e
	}
	if dT&223 != 65 {
		goto cC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dU == 0 {
		l = w
		n = 9027968
		goto e
	}
	if dU&223 != 89 {
		goto cD
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dV == 0 {
		l = w
		n = 9027969
		goto e
	}
	if dV == 32 {
		goto aw
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[26]))))
	l = si
	n = 9027969
	goto e
ay:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rT == 0 {
		goto cE
	}
	dK = e + 9
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rW != 0 {
		aC = dK
		goto M
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eR) {
		goto cF
	}
	eS = base.I64_div_u_s(eR+43200000, int64(86400000))
	jD = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eS), float64(32044.75)), float64(36524.25)))
	rY = base.I32_div_s(jD+48, int32(-4))
	jE = base.I32_wrap_i64(eS) + jD + rY + 1498
	jF = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(jE), float64(-122.1)), float64(365.25)))
	rZ = base.I32_div_u_s(jF&32767*36525, int32(100))
	jG = jE - rZ
	dL = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(jG), float64(30.6001)))
	if dL < 14 {
		goto cG
	}
	jH = -13
cH:
	jI = jH + dL
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jI
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = jG - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dL), float64(30.6001)))
	if 2 < jI {
		goto cI
	}
	jJ = -4715
cJ:
	jK = jJ + jF
	jL = dK
	jM = 8
cK:
	r0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(r0)
	*(*int32)(unsafe.Add(a, uint32(l3+jM))) = jK
	aC = jL
M:
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(r1)
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = eT
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = eT
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = dM
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	r3 = r2 & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(r3)
	b3 = dM
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aC))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[30]))))
	if dN == jN {
		goto cM
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[26]))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[26]))))
	if r4 == r5 {
		goto az
	}
	b4 = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b4+aC))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[31]))))
	if dO == jO {
		goto cO
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[26]))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+uint32(_consts[26]))))
	if r6 == r7 {
		goto aA
	}
	b5 = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b5+aC))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[32]))))
	if dP == jP {
		goto cQ
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[26]))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[26]))))
	if r8 != r9 {
		d = f
		goto a
	}
cR:
	b5 = b5 + 1
	goto cP
d:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+uint32(_consts[26]))))
	if rK == i {
		goto ay
	}
	jy = e + 1
	b1 = 0
	jz = k
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = jz & 255
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[28]))))
	if dI == jA {
		goto cT
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[26]))))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[26]))))
	if rL == rM {
		goto aB
	}
	b2 = 0
	jB = k
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = jB & 255
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[29]))))
	if dJ == jC {
		goto cV
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[26]))))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[26]))))
	if rN != rO {
		d = f
		goto a
	}
cW:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(b2+jy))))
	b2 = b2 + 1
	jB = rP
	goto cU
cX:
	if cW&223 != 84 {
		goto cY
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dB == 0 {
		i = t
		j = 9029945
		goto d
	}
	if dB&223 != 65 {
		goto cZ
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dC == 0 {
		i = t
		j = 9029946
		goto d
	}
	if dC&223 != 82 {
		goto c0
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dD == 0 {
		i = t
		j = 9029947
		goto d
	}
	if dD&223 != 84 {
		goto c1
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dE == 0 {
		i = t
		j = 9029948
		goto d
	}
	if dE != 32 {
		goto c2
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dF == 0 {
		i = t
		j = 9029949
		goto d
	}
	if dF&223 != 79 {
		goto c3
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dG == 0 {
		i = t
		j = 9029950
		goto d
	}
	if dG&223 != 70 {
		goto c4
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dH == 0 {
		i = t
		j = 9029951
		goto d
	}
	if dH == 32 {
		goto ay
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[26]))))
	i = rI
	j = 9029951
	goto d
bI:
	gM = 1
	aQ = e + gM
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(oi)+20))
	u = gM
	cw = 2
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = e + u
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if base.B2i32(bw == 0)|base.B2i32(bw == 58) != 0 {
		goto o
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[27]))))
	if oj&1 != 0 {
		goto o
	}
	if bw != 45 {
		goto N
	}
	switch u - 5 {
	case 0:
		goto c6
	case 1:
		goto c7
	default:
	}
N:
	u = u + 1
	cw = cw + 1
	goto c5
c8:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cW != 0 {
		goto cX
	}
	i = t
	j = 9029944
	goto d
c9:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV != 0 {
		goto cx
	}
	l = w
	n = 9027963
	goto e
bQ:
	gG = e + 1
	bv = 0
	gH = k
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = gH & 255
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[34]))))
	if cU == gI {
		goto db
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[26]))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[26]))))
	if od != oe {
		goto av
	}
dc:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bv+gG))))
	bv = bv + 1
	gH = of
	goto da
bO:
	bu = 0
	gB = k
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = gB & 255
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[35]))))
	if cT == gC {
		goto de
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[26]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[26]))))
	if oa != ob {
		d = f
		goto a
	}
df:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bu+(e+1)))))
	bu = bu + 1
	gB = oc
	goto dd
bN:
	bt = 0
	gy = k
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = gy & 255
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[36]))))
	if cS == gz {
		goto dh
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[26]))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[26]))))
	if n1 != n2 {
		d = f
		goto a
	}
di:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+(e+1)))))
	bt = bt + 1
	gy = n3
	goto dg
bM:
	bp = 0
	gm = k
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = gm & 255
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[37]))))
	if cP == gn {
		goto dk
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[26]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[26]))))
	if nW != nX {
		d = f
		goto a
	}
dl:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(bp+(e+1)))))
	bp = bp + 1
	gm = nY
	goto dj
dm:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cO != 0 {
		goto b7
	}
	p = B
	q = 9030057
	goto f
bK:
	bl = 0
	gb = k
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = gb & 255
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[38]))))
	if cM == gc {
		goto do
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[26]))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[26]))))
	if nC != nD {
		d = f
		goto a
	}
dp:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(bl+(e+1)))))
	bl = bl + 1
	gb = nE
	goto dn
bJ:
	bk = 0
	f6 = k
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = f6 & 255
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[39]))))
	if cL == f7 {
		goto dr
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[26]))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[26]))))
	if ni != nj {
		d = f
		goto a
	}
ds:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(e+1)))))
	bk = bk + 1
	f6 = nk
	goto dq
bL:
	B = 0
	if k != 0 {
		goto dm
	}
	p = B
	q = 9030056
	goto f
bR:
	w = 0
	if k != 0 {
		goto c9
	}
	l = w
	n = 9027962
	goto e
bP:
	t = 0
	if k != 0 {
		goto c8
	}
	i = t
	j = 9029943
	goto d
dr:
	if cL != 0 {
		goto ds
	}
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if f8&1 == 0 {
		goto aC
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nf != 0 {
		goto aC
	}
	el = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	f9 = 0
	if base.B2i32(base.F64_ge(el, float64(-2.1086676e+11)) == f9)|base.B2i32(base.F64_le(el, float64(2.53402300799e+11)) == f9) != 0 {
		goto c
	}
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(ga)
	ng = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(ng)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ga
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(el, float64(1000)), float64(2.1086676e+14)), float64(0.5)))
aC:
	nh = f8 & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nh)
	goto c
do:
	if cM != 0 {
		goto dp
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nl != 0 {
		goto p
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nm == 0 {
		goto dt
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(gd-10000) < 4294952583 {
		goto du
	}
	np = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	C = np
	bn = gd
	bo = nq
O:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ge&1 == 0 {
		goto dv
	}
du:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l3))) = S
	nr = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nr)
dw:
	goto m
p:
	goto dw
dv:
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ns)
	nt = base.B2i32(C < 3)
	if C < 3 {
		goto dx
	}
	gf = C
dy:
	gg = 306001
	nu = base.I32_div_s(gf*gg+gg, int32(10000))
	gh = bn - nt
	gi = 100
	nv = base.I32_div_u_s(gh*36525+172251900, gi)
	gj = (gh + 4800) & 65535
	nw = base.I32_div_u_s(gj, gi)
	nx = base.I32_div_u_s(gj, int32(400))
	eu = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bo+nu+nv-nw+nx+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eu
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ny == 0 {
		goto p
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uu = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ev = base.I64_extend_i32_s(nz*60000+nA*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uu, float64(1000)), float64(0.5))) + eu)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ev
	gk = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if gk == 0 {
		goto p
	}
	gl = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gl
	nB = ge&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nB)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ev - base.I64_extend_i32_s(gk*60000)
	goto p
dt:
	bm = 1
	cN = 2000
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nn == 0 {
		C = bm
		bn = cN
		bo = bm
		goto O
	}
	no = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if no != 24 {
		C = bm
		bn = cN
		bo = 1
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	C = bm
	bn = cN
	bo = 2
	goto O
dx:
	gf = C + 12
	goto dy
dk:
	if cP != 0 {
		goto dl
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nF != 0 {
		goto q
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if nG == 0 {
		goto dz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(gp-10000) < 4294952583 {
		goto dA
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	D = nJ
	br = gp
	bs = nK
P:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gq&1 == 0 {
		goto dB
	}
dA:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l3))) = T
	nL = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nL)
dC:
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = cR
	k8 = int64(*(*int8)(unsafe.Add(a, uint32(l3)+43)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(cR)
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = k9 - k8*371085174374400000>>32
	goto c
q:
	goto dC
dB:
	nM = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(nM)
	nN = base.B2i32(D < 3)
	if D < 3 {
		goto dD
	}
	gr = D
dE:
	gs = 306001
	nO = base.I32_div_s(gr*gs+gs, int32(10000))
	gt = br - nN
	gu = 100
	nP = base.I32_div_u_s(gt*36525+172251900, gu)
	gv = (gt + 4800) & 65535
	nQ = base.I32_div_u_s(gv, gu)
	nR = base.I32_div_u_s(gv, int32(400))
	ew = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bs+nO+nP-nQ+nR+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ew
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nS == 0 {
		goto q
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uv = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	ex = base.I64_extend_i32_s(nT*60000+nU*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uv, float64(1000)), float64(0.5))) + ew)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ex
	gw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if gw == 0 {
		goto q
	}
	gx = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(gx)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gx
	nV = gq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(nV)
	*(*int64)(unsafe.Add(a, uint32(l3))) = ex - base.I64_extend_i32_s(gw*60000)
	goto q
dz:
	bq = 1
	cQ = 2000
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if nH == 0 {
		D = bq
		br = cQ
		bs = bq
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if nI != 24 {
		D = bq
		br = cQ
		bs = 1
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	D = bq
	br = cQ
	bs = 2
	goto P
dD:
	gr = D + 12
	goto dE
dh:
	if cS != 0 {
		goto di
	}
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if nZ == 0 {
		d = f
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gA&1 == 0 {
		d = f
		goto a
	}
	n0 = gA & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(n0)
	goto c
de:
	if cT != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	n4 = Fn13265(m, l0)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto b
	}
	if n4 == 0 {
		d = f
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gD&16 != 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	n6 = Fn13268(m, l3, l0)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto b
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	gE = n6
	gF = n8
dG:
	n9 = gF&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(n9)
	v = gE
	goto h
dF:
	gE = 0
	gF = gD
	goto dG
dH:
	if 1 < uint32(aq) {
		d = f
		goto a
	}
	uw = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	em = base.F64_add(base.F64_mul(uw, float64(1000)), float64(2.1086676e+14))
	gK = 0
	if base.B2i32(base.F64_ge(em, float64(0)) == gK)|base.B2i32(base.F64_lt(em, float64(4.642690608e+14)) == gK) != 0 {
		d = f
		goto a
	}
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(gL)
	og = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+40)) = uint16(og)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gL
	oh = gJ & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(oh)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_trunc_sat_f64_s(base.F64_add(em, float64(0.5)))
	goto c
db:
	if cU != 0 {
		goto dc
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if gJ&1 != 0 {
		goto dH
	}
	goto av
o:
	m.StepsLeft = b - 1
	o = Fn12249(m, r, cw)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto b
	}
	if o == 0 {
		d = f
		goto a
	}
	if u != 0 {
		goto dI
	}
dJ:
	ha = 0
	*(*uint8)(unsafe.Add(a, uint32(o+u))) = uint8(ha)
	m.StepsLeft = b - 1
	oz = Fn12486(m, o, c+168)
	a = m.M
	b = m.StepsLeft
	if r == ha {
		goto aD
	}
	oA = *(*int32)(unsafe.Add(a, uint32(r)+364))
	if uint32(oA) <= uint32(o) {
		goto aE
	}
	oB = *(*int32)(unsafe.Add(a, uint32(r)+356))
	if uint32(oB) <= uint32(o) {
		goto dK
	}
	oD = *(*int32)(unsafe.Add(a, uint32(r)+360))
	if uint32(o) < uint32(oD) {
		goto aE
	}
	oE = *(*int32)(unsafe.Add(a, uint32(r)+344))
	*(*int32)(unsafe.Add(a, uint32(o))) = oE
	*(*int32)(unsafe.Add(a, uint32(r)+344)) = o
Q:
	if oz <= 0 {
		d = f
		goto a
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	if oR != 45 {
		goto dL
	}
	switch k - 43 {
	case 0, 2:
		goto dM
	default:
		v = 1
		goto h
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 116
	or = m.G0
	aT = or - 16
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = c + 48
	bz = aQ
	au = 8661903
	av = 0
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*int8)(unsafe.Add(a, uint32(au)+1)))
	ot = int32(*(*int8)(unsafe.Add(a, uint32(au)+2)))
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(ot<<1)+uint32(_consts[24]))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if g0 == 48 {
		goto dO
	}
	g1 = g0 - 49
	c0 = bz
	c1 = g1
	g2 = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if uint32((g3-58)&255) < 246 {
		bA = av
		goto r
	}
	g4 = 1
	g5 = g2*10 + g3 - 48
	if c1&255 != 0 {
		c0 = c0 + g4
		c1 = c1 - g4
		g2 = g5
		goto dP
	}
	c2 = bz + g1&255 + 1
	aU = g5
dQ:
	if base.B2i32(aU < base.I32_extend8_s(os-48))|base.B2i32(ou < aU) != 0 {
		bA = av
		goto r
	}
	if gZ == 0 {
		goto dR
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gZ != ow {
		bA = av
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g8 = 4
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = g7 + g8
	ox = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = aU
	g9 = 1
	bz = c2 + g9
	au = au + g8
	av = av + g9
	goto dN
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 116
	ok = m.G0
	aR = ok - 16
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = c - -64
	bx = aQ
	as = 8661899
	at = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	om = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(om<<1)+uint32(_consts[24]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if gP == 48 {
		goto dT
	}
	gQ = gP - 49
	cX = bx
	cY = gQ
	gR = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if uint32((gS-58)&255) < 246 {
		by = at
		goto s
	}
	gT = 1
	gU = gR*10 + gS - 48
	if cY&255 != 0 {
		cX = cX + gT
		cY = cY - gT
		gR = gU
		goto dU
	}
	cZ = bx + gQ&255 + 1
	aS = gU
dV:
	if base.B2i32(aS < base.I32_extend8_s(ol-48))|base.B2i32(on < aS) != 0 {
		by = at
		goto s
	}
	if gO == 0 {
		goto dW
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if gO != op {
		by = at
		goto s
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	gX = 4
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gW + gX
	oq = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = aS
	gY = 1
	bx = cZ + gY
	as = as + gX
	at = at + gY
	goto dS
dX:
	if by == 1 {
		goto o
	}
	goto N
s:
	goto dX
dT:
	cZ = bx
	aS = 0
	goto dV
dW:
	gV = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gV + 4
	oo = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = aS
	by = at + 1
	goto s
dY:
	if bA != 1 {
		goto N
	}
	goto o
r:
	goto dY
dO:
	c2 = bz
	aU = 0
	goto dQ
dR:
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = g6 + 4
	ov = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = aU
	bA = av + 1
	goto r
dI:
	base.MemoryCopy(m, o, e, u)
	goto dJ
aD:
	oH = *(*int32)(unsafe.Add(a, _consts[40]))
	if oH != 0 {
		goto dZ
	}
d0:
	oP = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	m.T0[oP].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto b
	}
	goto Q
aE:
	oF = *(*int32)(unsafe.Add(a, uint32(r)+536))
	if oF == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn12229(m, r, o)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	goto Q
dK:
	oC = *(*int32)(unsafe.Add(a, uint32(r)+352))
	*(*int32)(unsafe.Add(a, uint32(o))) = oC
	*(*int32)(unsafe.Add(a, uint32(r)+352)) = o
	goto Q
dZ:
	oI = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	oJ = m.T0[oI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto b
	}
	oL = 57636660
	oM = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = oM - oJ
	oN = 57636696
	oO = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = oO - 1
	goto d0
aF:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(dl+a3))))
	if pM == 58 {
		goto d1
	}
	iy = dk + dl - 1
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = 1
	a4 = iy + iz
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[27]))))
	if qq&iz != 0 {
		iy = a4
		goto d2
	}
	m.StepsLeft = b - 1
	qr = Fn24553(m, a4)
	a = m.M
	b = m.StepsLeft
	dp = qr & 1073741823
	if uint32(dp-11) < 4294967288 {
		v = 1
		goto h
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(a4+dp-1))))
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qt != 0 {
		goto t
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qu == 0 {
		goto d3
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(iA-10000) < 4294952583 {
		goto d4
	}
	qx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	qy = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	H = qx
	bT = iA
	bU = qy
R:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if iB&1 == 0 {
		goto d5
	}
d4:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l3))) = Z
	qz = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qz)
d6:
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(iJ)
	P = *(*float64)(unsafe.Add(a, uint32(c)+168))
	if base.F64_lt(P, float64(0)) != 0 {
		goto d7
	}
	k1 = float64(0.5)
d8:
	iK = dp - base.B2i32(qs&223 == 83)
	dr = 11136417
	bV = iJ
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = bV << 4
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[45]))))
	if iK != qK {
		goto S
	}
	bW = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = bW + a4
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bW+dr))))
	if iM == 0 {
		goto eb
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[26]))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(qL)+uint32(_consts[26]))))
	if iN != iO {
		iQ = iN
		iR = iO
		goto aG
	}
	iP = bW + 1
	if iK != iP {
		bW = iP
		goto ea
	}
ec:
	k3 = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[46])))
	iS = 0
	if base.B2i32(base.F64_gt(P, base.F64_promote_f32(base.F32_neg(k3))) == iS)|base.B2i32(base.F64_lt(P, base.F64_promote_f32(k3)) == iS) != 0 {
		goto S
	}
	switch bV - 4 {
	case 0:
		goto ed
	case 1:
		goto ee
	default:
		k2 = P
	}
ef:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if rk != 0 {
		goto u
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rl == 0 {
		goto eg
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(jm-10000) < 4294952583 {
		goto eh
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	rp = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	I = ro
	bZ = jm
	b0 = rp
T:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if jn&1 == 0 {
		goto ei
	}
eh:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
	rq = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rq)
ej:
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	uG = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lj + base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_mul(k2, float64(1000)), base.F64_promote_f32(uG)), k1))
	jx = 0
ek:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = dA
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(dA)
	if jx == dA {
		goto c
	}
	d = f
	goto a
dL:
	dk = e
	dl = u
	a3 = e
	goto aF
dM:
	if u == 5 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 116
	oZ = m.G0
	aX = oZ - 16
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = c + 32
	bD = aQ
	ay = 8797051
	az = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1<<1)+uint32(_consts[24]))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ho == 48 {
		goto en
	}
	hp = ho - 49
	c6 = bD
	c7 = hp
	hq = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if uint32((hr-58)&255) < 246 {
		bE = az
		goto v
	}
	hs = 1
	ht = hq*10 + hr - 48
	if c7&255 != 0 {
		c6 = c6 + hs
		c7 = c7 - hs
		hq = ht
		goto eo
	}
	c8 = bD + hp&255 + 1
	aY = ht
ep:
	if base.B2i32(aY < base.I32_extend8_s(o0-48))|base.B2i32(o2 < aY) != 0 {
		bE = az
		goto v
	}
	if hn == 0 {
		goto eq
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if hn != o4 {
		bE = az
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hw = 4
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hv + hw
	o5 = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = aY
	hx = 1
	bD = c8 + hx
	ay = ay + hw
	az = az + hx
	goto em
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if 11 < c9 {
		d = f
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 30 < da {
		d = f
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if o6 != 0 {
		goto aI
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if o7 == 0 {
		goto er
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(ey) {
		goto es
	}
	ez = base.I64_div_u_s(ey+43200000, int64(86400000))
	hy = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ez), float64(32044.75)), float64(36524.25)))
	o9 = base.I32_div_s(hy+48, int32(-4))
	hz = base.I32_wrap_i64(ez) + hy + o9 + 1498
	hA = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(hz), float64(-122.1)), float64(365.25)))
	pa = base.I32_div_u_s(hA&32767*36525, int32(100))
	hB = hz - pa
	db = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(hB), float64(30.6001)))
	if db < 14 {
		goto et
	}
	hC = -13
eu:
	hD = hC + db
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hB - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(db), float64(30.6001)))
	if 2 < hD {
		goto ev
	}
	hE = -4715
ew:
	hF = hE + hA
	hG = 8
ex:
	pb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(pb)
	*(*int32)(unsafe.Add(a, uint32(l3+hG))) = hF
aI:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pc == 0 {
		goto ey
	}
ez:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pi)
	hJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if k == 45 {
		goto eA
	}
	hN = da
	hO = hK + hL
	aZ = hJ + c9
eB:
	if 0 < aZ {
		goto eC
	}
	hP = 12
	pk = base.I32_div_u_s(hP-aZ, hP)
	dd = 0 - pk
eD:
	bG = dd + hO
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bG
	de = dd*-12 + aZ
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = de
	hQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if int32(1)<<(uint(de)%32)&5546 != 0 {
		a0 = 31
		goto U
	}
	if de != 2 {
		a0 = 30
		goto U
	}
	if bG&3 == 0 {
		goto eE
	}
eF:
	a0 = 28
U:
	if a0 < hQ {
		goto eG
	}
	hR = 0
eH:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(hR)
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if pn != 0 {
		goto w
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if po == 0 {
		goto eI
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(hS-10000) < 4294952583 {
		goto eJ
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = pr
	bI = hS
	bJ = ps
V:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if hT&1 == 0 {
		goto eK
	}
eJ:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l3))) = V
	pt = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pt)
eL:
	h1 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(h1)
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = lc + base.I64_extend_i32_s(hN)*86400000
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+11)))
	if h2 == h1 {
		v = 0
		goto h
	}
	dg = 1
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[27]))))
	if pE&dg == 0 {
		v = dg
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 104
	h3 = bF + 12
	pF = m.G0
	a1 = pF - 16
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = c
	bK = h3
	aA = 8740959
	aB = 0
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	pH = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pH<<1)+uint32(_consts[24]))))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+3)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if h5 == 48 {
		goto eN
	}
	h6 = h5 - 49
	dh = bK
	di = h6
	h7 = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if uint32((h8-58)&255) < 246 {
		bL = aB
		goto x
	}
	h9 = 1
	ia = h7*10 + h8 - 48
	if di&255 != 0 {
		dh = dh + h9
		di = di - h9
		h7 = ia
		goto eO
	}
	dj = bK + h6&255 + 1
	a2 = ia
eP:
	if base.B2i32(a2 < base.I32_extend8_s(pG-48))|base.B2i32(pI < a2) != 0 {
		bL = aB
		goto x
	}
	if h4 == 0 {
		goto eQ
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if h4 != pK {
		bL = aB
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	id = 4
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ic + id
	pL = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = a2
	ie = 1
	bK = dj + ie
	aA = aA + id
	aB = aB + ie
	goto eM
el:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 116
	hb = 16
	oS = m.G0
	aV = oS - hb
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = c + hb
	bB = aQ
	aw = 8797063
	ax = 0
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	oU = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(oU<<1)+uint32(_consts[24]))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hd == 48 {
		goto eS
	}
	he = hd - 49
	c3 = bB
	c4 = he
	hf = 0
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32((hg-58)&255) < 246 {
		bC = ax
		goto y
	}
	hh = 1
	hi = hf*10 + hg - 48
	if c4&255 != 0 {
		c3 = c3 + hh
		c4 = c4 - hh
		hf = hi
		goto eT
	}
	c5 = bB + he&255 + 1
	aW = hi
eU:
	if base.B2i32(aW < base.I32_extend8_s(oT-48))|base.B2i32(oV < aW) != 0 {
		bC = ax
		goto y
	}
	if hc == 0 {
		goto eV
	}
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if hc != oX {
		bC = ax
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = hk + hl
	oY = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = aW
	hm = 1
	bB = c5 + hm
	aw = aw + hl
	ax = ax + hm
	goto eR
eW:
	if bC == 3 {
		bF = e
		goto aH
	}
	d = f
	goto a
y:
	goto eW
eS:
	c5 = bB
	aW = 0
	goto eU
eV:
	hj = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = hj + 4
	oW = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = aW
	bC = ax + 1
	goto y
eX:
	if bE == 3 {
		bF = aQ
		goto aH
	}
	d = f
	goto a
v:
	goto eX
en:
	c8 = bD
	aY = 0
	goto ep
eq:
	hu = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = hu + 4
	o3 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = aY
	bE = az + 1
	goto v
er:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	hF = 1
	hG = 16
	goto ex
es:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	o8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(o8)
	goto aI
et:
	hC = -1
	goto eu
ev:
	hE = -4716
	goto ew
ey:
	m.StepsLeft = b - 1
	Fn13254(m, l3)
	a = m.M
	b = m.StepsLeft
	pd = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(pd)
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	pf = pe & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pf)
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	lb = base.I64_rem_s(la+43200000, int64(86400000))
	dc = base.I32_wrap_i64(lb)
	pg = base.I32_div_s(dc, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = pg
	hH = 60000
	hI = base.I32_div_s(dc, hH)
	ph = base.I32_rem_s(base.I32_extend16_s(hI), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ph
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dc-hI*hH), float64(1000))
	goto ez
eA:
	hM = 0 - da
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = hM
	hN = hM
	hO = hK - hL
	aZ = hJ - c9
	goto eB
eC:
	pj = base.I32_div_u_s(aZ-1, int32(12))
	dd = pj
	goto eD
eE:
	pl = base.I32_rem_s(bG, int32(400))
	pm = base.I32_rem_s(bG, int32(100))
	if base.B2i32(pl == 0)|pm != 0 {
		a0 = 29
		goto U
	}
	goto eF
eG:
	hR = hQ - a0
	goto eH
w:
	goto eL
eK:
	pu = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(pu)
	pv = base.B2i32(E < 3)
	if E < 3 {
		goto eY
	}
	hU = E
eZ:
	hV = 306001
	pw = base.I32_div_s(hU*hV+hV, int32(10000))
	hW = bI - pv
	hX = 100
	px = base.I32_div_u_s(hW*36525+172251900, hX)
	hY = (hW + 4800) & 65535
	py = base.I32_div_u_s(hY, hX)
	pz = base.I32_div_u_s(hY, int32(400))
	eA = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bJ+pw+px-py+pz+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eA
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pA == 0 {
		goto w
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ux = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eB = base.I64_extend_i32_s(pB*60000+pC*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ux, float64(1000)), float64(0.5))) + eA)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eB
	hZ = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if hZ == 0 {
		goto w
	}
	h0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(h0)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = h0
	pD = hT&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(pD)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eB - base.I64_extend_i32_s(hZ*60000)
	goto w
eI:
	bH = 1
	df = 2000
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if pp == 0 {
		E = bH
		bI = df
		bJ = bH
		goto V
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if pq != 24 {
		E = bH
		bI = df
		bJ = 1
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	E = bH
	bI = df
	bJ = 2
	goto V
eY:
	hU = E + 12
	goto eZ
e0:
	if bL != 2 {
		v = dg
		goto h
	}
	dk = bF
	dl = 2
	a3 = h3
	goto aF
x:
	goto e0
eN:
	dj = bK
	a2 = 0
	goto eP
eQ:
	ib = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ib + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = a2
	bL = aB + 1
	goto x
d1:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = W
	g = c + 120
	m.StepsLeft = b - 1
	pO = Fn13267(m, a3+base.B2i32(uint32((pN-58)&255) < 246), g, 0)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		v = 1
		goto h
	}
	pP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if pQ != 0 {
		goto z
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if pR == 0 {
		goto e1
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ig-10000) < 4294952583 {
		goto e2
	}
	pU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = pU
	bN = ig
	bO = pV
W:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if ih&1 == 0 {
		goto e3
	}
e2:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	pW = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(pW)
e4:
	ld = *(*int64)(unsafe.Add(a, uint32(c)+120))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if p7 != 0 {
		goto A
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if p8 == 0 {
		goto e5
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ip-10000) < 4294952583 {
		goto e6
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	qc = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	G = qb
	bQ = ip
	bR = qc
X:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if iq&1 == 0 {
		goto e7
	}
e6:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l3))) = Y
	qd = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qd)
e8:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = do
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(do)
	le = *(*int64)(unsafe.Add(a, uint32(l3)))
	eG = 86400000
	eH = base.I64_rem_s(ld-43200000, eG)
	if pP == 24 {
		goto e9
	}
	cx = eH
fa:
	if k == 45 {
		goto fb
	}
	eI = cx
fc:
	*(*int64)(unsafe.Add(a, uint32(l3))) = le + eI
	if dk != a3 {
		v = do
		goto h
	}
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(qo)
	goto c
z:
	goto e4
e3:
	pX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(pX)
	pY = base.B2i32(F < 3)
	if F < 3 {
		goto fd
	}
	ii = F
fe:
	ij = 306001
	pZ = base.I32_div_s(ii*ij+ij, int32(10000))
	ik = bN - pY
	il = 100
	p0 = base.I32_div_u_s(ik*36525+172251900, il)
	im = (ik + 4800) & 65535
	p1 = base.I32_div_u_s(im, il)
	p2 = base.I32_div_u_s(im, int32(400))
	eC = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bO+pZ+p0-p1+p2+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = eC
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if p3 == 0 {
		goto z
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	p5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	uy = *(*float64)(unsafe.Add(a, uint32(g)+32))
	eD = base.I64_extend_i32_s(p4*60000+p5*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uy, float64(1000)), float64(0.5))) + eC)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD
	in = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if in == 0 {
		goto z
	}
	io = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(io)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = io
	p6 = ih&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(p6)
	*(*int64)(unsafe.Add(a, uint32(g))) = eD - base.I64_extend_i32_s(in*60000)
	goto z
e1:
	bM = 1
	dm = 2000
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if pS == 0 {
		F = bM
		bN = dm
		bO = bM
		goto W
	}
	pT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if pT != 24 {
		F = bM
		bN = dm
		bO = 1
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	F = bM
	bN = dm
	bO = 2
	goto W
fd:
	ii = F + 12
	goto fe
A:
	goto e8
e7:
	qe = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(qe)
	qf = base.B2i32(G < 3)
	if G < 3 {
		goto ff
	}
	ir = G
fg:
	is = 306001
	qg = base.I32_div_s(ir*is+is, int32(10000))
	it = bQ - qf
	iu = 100
	qh = base.I32_div_u_s(it*36525+172251900, iu)
	iv = (it + 4800) & 65535
	qi = base.I32_div_u_s(iv, iu)
	qj = base.I32_div_u_s(iv, int32(400))
	eE = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bR+qg+qh-qi+qj+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eE
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qk == 0 {
		goto A
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	qm = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uz = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eF = base.I64_extend_i32_s(ql*60000+qm*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uz, float64(1000)), float64(0.5))) + eE)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eF
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if iw == 0 {
		goto A
	}
	ix = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(ix)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ix
	qn = iq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qn)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eF - base.I64_extend_i32_s(iw*60000)
	goto A
e5:
	bP = 1
	dn = 2000
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if p9 == 0 {
		G = bP
		bQ = dn
		bR = bP
		goto X
	}
	qa = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if qa != 24 {
		G = bP
		bQ = dn
		bR = 1
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	G = bP
	bQ = dn
	bR = 2
	goto X
ff:
	ir = G + 12
	goto fg
e9:
	cx = eH + eG
	goto fa
fb:
	eI = 0 - cx
	goto fc
t:
	goto d6
d5:
	qA = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(qA)
	qB = base.B2i32(H < 3)
	if H < 3 {
		goto fh
	}
	iC = H
fi:
	iD = 306001
	qC = base.I32_div_s(iC*iD+iD, int32(10000))
	iE = bT - qB
	iF = 100
	qD = base.I32_div_u_s(iE*36525+172251900, iF)
	iG = (iE + 4800) & 65535
	qE = base.I32_div_u_s(iG, iF)
	qF = base.I32_div_u_s(iG, int32(400))
	eJ = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bU+qC+qD-qE+qF+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eJ
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qG == 0 {
		goto t
	}
	qH = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	qI = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uA = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eK = base.I64_extend_i32_s(qH*60000+qI*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uA, float64(1000)), float64(0.5))) + eJ)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eK
	iH = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if iH == 0 {
		goto t
	}
	iI = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(iI)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = iI
	qJ = iB&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qJ)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eK - base.I64_extend_i32_s(iH*60000)
	goto t
d3:
	bS = 1
	dq = 2000
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qv == 0 {
		H = bS
		bT = dq
		bU = bS
		goto R
	}
	qw = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if qw != 24 {
		H = bS
		bT = dq
		bU = 1
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	H = bS
	bT = dq
	bU = 2
	goto R
fh:
	iC = H + 12
	goto fi
d7:
	k1 = float64(-0.5)
	goto d8
S:
	jv = 1
	jw = bV + jv
	if jw != 6 {
		dr = dr + 16
		bV = jw
		goto d9
	}
	jx = jv
	goto ek
aG:
	if iQ != iR&255 {
		goto S
	}
	goto ec
eb:
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[26]))))
	iQ = 0
	iR = qN
	goto aG
aJ:
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if int32(1)<<(uint(jk)%32)&5546 != 0 {
		a5 = 31
		goto Y
	}
	if jk != 2 {
		a5 = 30
		goto Y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dy&3 == 0 {
		goto fj
	}
fk:
	a5 = 28
Y:
	if a5 < jj {
		goto fl
	}
	jl = 0
fm:
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(jl)
	rj = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rj)
	k2 = base.F64_sub(P, base.F64_convert_i32_s(ji))
	goto ef
ee:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if q4 != 0 {
		goto aK
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if q5 == 0 {
		goto fn
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eN) {
		goto fo
	}
	eO = base.I64_div_u_s(eN+43200000, int64(86400000))
	i6 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eO), float64(32044.75)), float64(36524.25)))
	q7 = base.I32_div_s(i6+48, int32(-4))
	i7 = base.I32_wrap_i64(eO) + i6 + q7 + 1498
	i8 = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(i7), float64(-122.1)), float64(365.25)))
	q8 = base.I32_div_u_s(i8&32767*36525, int32(100))
	i9 = i7 - q8
	dw = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(i9), float64(30.6001)))
	if dw < 14 {
		goto fp
	}
	ja = -13
fq:
	jb = ja + dw
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = i9 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dw), float64(30.6001)))
	if 2 < jb {
		goto fr
	}
	jc = -4715
fs:
	jd = jc + i8
	je = 8
ft:
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(q9)
	*(*int32)(unsafe.Add(a, uint32(l3+je))) = jd
aK:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ra == 0 {
		goto fu
	}
fv:
	jh = base.I32_trunc_sat_f64_s(P)
	rg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = jh + rg
	ji = jh
	goto aJ
ed:
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if qO != 0 {
		goto aL
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if qP == 0 {
		goto fw
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 464269060800000 <= uint64(eL) {
		goto fx
	}
	eM = base.I64_div_u_s(eL+43200000, int64(86400000))
	iT = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(eM), float64(32044.75)), float64(36524.25)))
	qR = base.I32_div_s(iT+48, int32(-4))
	iU = base.I32_wrap_i64(eM) + iT + qR + 1498
	iV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(iU), float64(-122.1)), float64(365.25)))
	qS = base.I32_div_u_s(iV&32767*36525, int32(100))
	iW = iU - qS
	dt = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(iW), float64(30.6001)))
	if dt < 14 {
		goto fy
	}
	iX = -13
fz:
	iY = iX + dt
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = iY
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = iW - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(dt), float64(30.6001)))
	if 2 < iY {
		goto fA
	}
	iZ = -4715
fB:
	i0 = iZ + iV
	i1 = 8
fC:
	qT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+41)) = uint8(qT)
	*(*int32)(unsafe.Add(a, uint32(l3+i1))) = i0
aL:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if qU == 0 {
		goto fD
	}
fE:
	i4 = base.I32_trunc_sat_f64_s(P)
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bX = i4 + q0
	if 0 < bX {
		goto fF
	}
	i5 = 12
	q2 = base.I32_div_u_s(i5-bX, i5)
	dv = 0 - q2
fG:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = dv*-12 + bX
	q3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q3 + dv
	ji = i4
	goto aJ
fw:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	i0 = 1
	i1 = 16
	goto fC
fx:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l3))) = aa
	qQ = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qQ)
	goto aL
fy:
	iX = -1
	goto fz
fA:
	iZ = -4716
	goto fB
fD:
	m.StepsLeft = b - 1
	Fn13254(m, l3)
	a = m.M
	b = m.StepsLeft
	qV = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(qV)
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	qX = qW & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(qX)
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	lg = base.I64_rem_s(lf+43200000, int64(86400000))
	du = base.I32_wrap_i64(lg)
	qY = base.I32_div_s(du, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = qY
	i2 = 60000
	i3 = base.I32_div_s(du, i2)
	qZ = base.I32_rem_s(base.I32_extend16_s(i3), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = qZ
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(du-i3*i2), float64(1000))
	goto fE
fF:
	q1 = base.I32_div_u_s(bX-1, int32(12))
	dv = q1
	goto fG
fn:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jd = 1
	je = 16
	goto ft
fo:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l3))) = ab
	q6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(q6)
	goto aK
fp:
	ja = -1
	goto fq
fr:
	jc = -4716
	goto fs
fu:
	m.StepsLeft = b - 1
	Fn13254(m, l3)
	a = m.M
	b = m.StepsLeft
	rb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(rb)
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	rd = rc & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rd)
	lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	li = base.I64_rem_s(lh+43200000, int64(86400000))
	dx = base.I32_wrap_i64(li)
	re = base.I32_div_s(dx, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = re
	jf = 60000
	jg = base.I32_div_s(dx, jf)
	rf = base.I32_rem_s(base.I32_extend16_s(jg), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = rf
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dx-jg*jf), float64(1000))
	goto fv
fj:
	rh = base.I32_rem_s(dy, int32(400))
	ri = base.I32_rem_s(dy, int32(100))
	if base.B2i32(rh == 0)|ri != 0 {
		a5 = 29
		goto Y
	}
	goto fk
fl:
	jl = jj - a5
	goto fm
u:
	goto ej
ei:
	rr = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(rr)
	rs = base.B2i32(I < 3)
	if I < 3 {
		goto fH
	}
	jo = I
fI:
	jp = 306001
	rt = base.I32_div_s(jo*jp+jp, int32(10000))
	jq = bZ - rs
	jr = 100
	ru = base.I32_div_u_s(jq*36525+172251900, jr)
	js = (jq + 4800) & 65535
	rv = base.I32_div_u_s(js, jr)
	rw = base.I32_div_u_s(js, int32(400))
	eP = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(b0+rt+ru-rv+rw+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eP
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rx == 0 {
		goto u
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uB = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eQ = base.I64_extend_i32_s(ry*60000+rz*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uB, float64(1000)), float64(0.5))) + eP)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eQ
	jt = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if jt == 0 {
		goto u
	}
	ju = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ju
	rA = jn&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rA)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eQ - base.I64_extend_i32_s(jt*60000)
	goto u
eg:
	bY = 1
	dz = 2000
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rm == 0 {
		I = bY
		bZ = dz
		b0 = bY
		goto T
	}
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if rn != 24 {
		I = bY
		bZ = dz
		b0 = 1
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	I = bY
	bZ = dz
	b0 = 2
	goto T
fH:
	jo = I + 12
	goto fI
cY:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[26]))))
	i = rB
	j = 9029944
	goto d
cZ:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[26]))))
	i = rC
	j = 9029945
	goto d
c0:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[26]))))
	i = rD
	j = 9029946
	goto d
c1:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[26]))))
	i = rE
	j = 9029947
	goto d
c2:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[26]))))
	i = rF
	j = 9029948
	goto d
c3:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[26]))))
	i = rG
	j = 9029949
	goto d
c4:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[26]))))
	i = rH
	j = 9029950
	goto d
aB:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b1+jy))))
	b1 = b1 + 1
	jz = rS
	goto cS
aM:
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	rR = rQ | 4
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rR)
	goto c
cT:
	if dI == 0 {
		goto aM
	}
	goto aB
cV:
	if dJ != 0 {
		goto cW
	}
	goto aM
cE:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if rU != 0 {
		aC = e + 9
		goto M
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if rV == 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jK = 1
	jL = e + 9
	jM = 16
	goto cK
cF:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	rX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(rX)
	aC = dK
	goto M
cG:
	jH = -1
	goto cH
cI:
	jJ = -4716
	goto cJ
az:
	b3 = b3 + 1
	goto cL
fJ:
	sb = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 1
	goto c
cM:
	if dN == 0 {
		goto fJ
	}
	goto az
aA:
	b4 = b4 + 1
	goto cN
fK:
	sa = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(sa)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 4294967297
	goto c
cO:
	if dO == 0 {
		goto fK
	}
	goto aA
cQ:
	if dP != 0 {
		goto cR
	}
	goto c
cy:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[26]))))
	l = sc
	n = 9027963
	goto e
cz:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[26]))))
	l = sd
	n = 9027964
	goto e
cA:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[26]))))
	l = se
	n = 9027965
	goto e
cB:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[26]))))
	l = sf
	n = 9027966
	goto e
cC:
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[26]))))
	l = sg
	n = 9027967
	goto e
cD:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[26]))))
	l = sh
	n = 9027968
	goto e
cg:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	jY = 1
	jZ = 16
	goto cm
ch:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	so = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(so)
	goto ax
ci:
	jV = -1
	goto cj
ck:
	jX = -4716
	goto cl
cn:
	m.StepsLeft = b - 1
	Fn13254(m, l3)
	a = m.M
	b = m.StepsLeft
	st = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+42)) = uint8(st)
	su = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	sv = su & 254
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sv)
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	ll = base.I64_rem_s(lk+43200000, int64(86400000))
	dY = base.I32_wrap_i64(ll)
	sw = base.I32_div_s(dY, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = sw
	j0 = 60000
	j1 = base.I32_div_s(dY, j0)
	sx = base.I32_rem_s(base.I32_extend16_s(j1), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = sx
	*(*float64)(unsafe.Add(a, uint32(l3)+32)) = base.F64_div(base.F64_convert_i32_s(dY-j1*j0), float64(1000))
	goto co
n:
	goto cs
cr:
	sF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(sF)
	sG = base.B2i32(J < 3)
	if J < 3 {
		goto fL
	}
	j5 = J
fM:
	j6 = 306001
	sH = base.I32_div_s(j5*j6+j6, int32(10000))
	j7 = b7 - sG
	j8 = 100
	sI = base.I32_div_u_s(j7*36525+172251900, j8)
	j9 = (j7 + 4800) & 65535
	sJ = base.I32_div_u_s(j9, j8)
	sK = base.I32_div_u_s(j9, int32(400))
	eW = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(b8+sH+sI-sJ+sK+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = eW
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sL == 0 {
		goto n
	}
	sM = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	sN = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uC = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	eX = base.I64_extend_i32_s(sM*60000+sN*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uC, float64(1000)), float64(0.5))) + eW)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eX
	ka = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if ka == 0 {
		goto n
	}
	kb = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kb)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kb
	sO = j4&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sO)
	*(*int64)(unsafe.Add(a, uint32(l3))) = eX - base.I64_extend_i32_s(ka*60000)
	goto n
cp:
	b6 = 1
	dZ = 2000
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sA == 0 {
		J = b6
		b7 = dZ
		b8 = b6
		goto L
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if sB != 24 {
		J = b6
		b7 = dZ
		b8 = 1
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	J = b6
	b7 = dZ
	b8 = 2
	goto L
fL:
	j5 = J + 12
	goto fM
ct:
	eZ = a6 - 7
	goto cu
cv:
	kf = ke
	goto cw
ce:
	if d1 != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	sQ = Fn13265(m, l0)
	a = m.M
	b = m.StepsLeft
	sR = m.ExcPending
	if sR != 0 {
		goto b
	}
	if sQ == 0 {
		d = f
		goto a
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if ki&8 != 0 {
		goto c
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	if sS != 0 {
		goto B
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if sT == 0 {
		goto fN
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(kj-10000) < 4294952583 {
		goto fO
	}
	sW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	sX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = sW
	cb = kj
	cc = sX
Z:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if kk&1 == 0 {
		goto fP
	}
fO:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l3))) = ag
	sY = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(sY)
fQ:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d3 = 0
	e4 = e3
	e5 = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(aO))) = aE
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(ks)
	cz = e4 - e5
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cz
	m.StepsLeft = b - 1
	s9 = Fn13268(m, c+120, l0)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto b
	}
	if s9 != 0 {
		v = ks
		goto h
	}
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if tb&2 != 0 {
		goto fS
	}
	h = c + 120
	td = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if td != 0 {
		goto C
	}
	te = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if te == 0 {
		goto fT
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(kt-10000) < 4294952583 {
		goto fU
	}
	th = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = th
	ce = kt
	cf = ti
aa:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if ku&1 == 0 {
		goto fV
	}
fU:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(h))) = ai
	tj = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(tj)
fW:
	ln = *(*int64)(unsafe.Add(a, uint32(c)+120))
	e8 = ln - e3
	if base.B2i32(e8 == 0) == 0 {
		goto fX
	}
fY:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(aN))) = aF
	*(*int64)(unsafe.Add(a, uint32(l3))) = cz
	tu = ki&4 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tu)
	tv = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(tv)
	goto c
B:
	goto fQ
fP:
	sZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(sZ)
	s0 = base.B2i32(K < 3)
	if K < 3 {
		goto fZ
	}
	kl = K
f0:
	km = 306001
	s1 = base.I32_div_s(kl*km+km, int32(10000))
	kn = cb - s0
	ko = 100
	s2 = base.I32_div_u_s(kn*36525+172251900, ko)
	kp = (kn + 4800) & 65535
	s3 = base.I32_div_u_s(kp, ko)
	s4 = base.I32_div_u_s(kp, int32(400))
	e1 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cc+s1+s2-s3+s4+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = e1
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if s5 == 0 {
		goto B
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	s7 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uD = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	e2 = base.I64_extend_i32_s(s6*60000+s7*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uD, float64(1000)), float64(0.5))) + e1)
	*(*int64)(unsafe.Add(a, uint32(l3))) = e2
	kq = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if kq == 0 {
		goto B
	}
	kr = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kr)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kr
	s8 = kk&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(s8)
	*(*int64)(unsafe.Add(a, uint32(l3))) = e2 - base.I64_extend_i32_s(kq*60000)
	goto B
fN:
	ca = 1
	d2 = 2000
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if sU == 0 {
		K = ca
		cb = d2
		cc = ca
		goto Z
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if sV != 24 {
		K = ca
		cb = d2
		cc = 1
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	K = ca
	cb = d2
	cc = 2
	goto Z
fZ:
	kl = K + 12
	goto f0
fS:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l3))) = ah
	tc = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tc)
	goto c
C:
	goto fW
fV:
	tk = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(tk)
	tl = base.B2i32(L < 3)
	if L < 3 {
		goto f1
	}
	kv = L
f2:
	kw = 306001
	tm = base.I32_div_s(kv*kw+kw, int32(10000))
	kx = ce - tl
	ky = 100
	tn = base.I32_div_u_s(kx*36525+172251900, ky)
	kz = (kx + 4800) & 65535
	to = base.I32_div_u_s(kz, ky)
	tp = base.I32_div_u_s(kz, int32(400))
	e6 = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cf+tm+tn-to+tp+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = e6
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if tq == 0 {
		goto C
	}
	tr = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ts = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uE = *(*float64)(unsafe.Add(a, uint32(h)+32))
	e7 = base.I64_extend_i32_s(tr*60000+ts*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uE, float64(1000)), float64(0.5))) + e6)
	*(*int64)(unsafe.Add(a, uint32(h))) = e7
	kA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if kA == 0 {
		goto C
	}
	kB = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = kB
	tt = ku&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(tt)
	*(*int64)(unsafe.Add(a, uint32(h))) = e7 - base.I64_extend_i32_s(kA*60000)
	goto C
fT:
	cd = 1
	d4 = 2000
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if tf == 0 {
		L = cd
		ce = d4
		cf = cd
		goto aa
	}
	tg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if tg != 24 {
		L = cd
		ce = d4
		cf = 1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	L = cd
	ce = d4
	cf = 2
	goto aa
f1:
	kv = L + 12
	goto f2
fX:
	if uint32(d3) < 3 {
		d3 = d3 + 1
		e4 = cz
		e5 = e8
		goto fR
	}
	goto fY
b8:
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[26]))))
	p = tz
	q = 9030057
	goto f
b9:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[26]))))
	p = tA
	q = 9030058
	goto f
ca:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[26]))))
	p = tB
	q = 9030059
	goto f
cb:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[26]))))
	p = tC
	q = 9030060
	goto f
cc:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[26]))))
	p = tD
	q = 9030061
	goto f
bT:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+41)))
	if tI != 0 {
		aD = e + 7
		goto K
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if tJ == 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 4294969296
	kJ = 1
	kK = e + 7
	kL = 16
	goto bZ
bU:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l3))) = aj
	tL = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(tL)
	aD = ea
	goto K
bV:
	kG = -1
	goto bW
bX:
	kI = -4716
	goto bY
at:
	cg = cg + 1
	goto b0
f3:
	kP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if int32(1)<<(uint(kP)%32)&5546 != 0 {
		cj = 31
		goto ab
	}
	if kP != 2 {
		cj = 30
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg&3 == 0 {
		goto f4
	}
f5:
	cj = 28
ab:
	t1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(t1)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = cj
	goto c
b1:
	if ed == 0 {
		goto f3
	}
	goto at
au:
	ch = ch + 1
	goto b2
f6:
	tY = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+43)) = uint8(tY)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 133143986188
	goto c
b3:
	if ee == 0 {
		goto f6
	}
	goto au
b5:
	if ef != 0 {
		goto b6
	}
	goto c
f4:
	tZ = base.I32_rem_s(eg, int32(400))
	t0 = base.I32_rem_s(eg, int32(100))
	if base.B2i32(tZ == 0)|t0 != 0 {
		cj = 29
		goto ab
	}
	goto f5
k:
	goto a1
a0:
	ua = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+40)) = uint8(ua)
	ub = base.B2i32(N < 3)
	if N < 3 {
		goto f7
	}
	kT = N
f8:
	kU = 306001
	uc = base.I32_div_s(kT*kU+kU, int32(10000))
	kV = cl - ub
	kW = 100
	ud = base.I32_div_u_s(kV*36525+172251900, kW)
	kX = (kV + 4800) & 65535
	ue = base.I32_div_u_s(kX, kW)
	uf = base.I32_div_u_s(kX, int32(400))
	fb = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(cm+uc+ud-ue+uf+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fb
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if ug == 0 {
		goto k
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	ui = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	uF = *(*float64)(unsafe.Add(a, uint32(l3)+32))
	fc = base.I64_extend_i32_s(uh*60000+ui*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(uF, float64(1000)), float64(0.5))) + fb)
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if kY == 0 {
		goto k
	}
	kZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l3)+41)) = uint16(kZ)
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = kZ
	uj = kS&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l3)+44)) = uint8(uj)
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc - base.I64_extend_i32_s(kY*60000)
	goto k
aY:
	ck = 1
	eh = 2000
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+42)))
	if t5 == 0 {
		N = ck
		cl = eh
		cm = ck
		goto D
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if t6 != 24 {
		N = ck
		cl = eh
		cm = 1
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 0
	N = ck
	cl = eh
	cm = 2
	goto D
f7:
	kT = N + 12
	goto f8
}
func Fn13952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, N, O, u, P, Q, R, S, v, T, U, V, w, W, X, Y int32
	var x, Z, aa, ab, y, ac, z, ad, ae, g, h, i, af, ag, A, ah int32
	var ai, j, aj, ak, k, f, l, n, B, al, am, o, an, ao, C, p int32
	var D, E, ap, aq, ar, F, G, as, d, q, r, at, H, s, au, av int32
	var I, e, t, J, aw, ax, ay, K, az, aA, aB, aC, L, aD, aE, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = S, V, Y, ab, ar, aC
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto l
	}
	switch c - 173 {
	case 0, 8, 15:
		goto d
	case 1, 2, 3, 4, 5, 9, 10, 14:
		goto g
	case 6, 11, 13:
		goto i
	case 7, 12:
		goto m
	case 16:
		goto n
	default:
	}
	switch c - 1 {
	case 0:
		goto o
	case 1, 3, 4:
		goto p
	case 2:
		goto g
	default:
	}
	switch c - 35 {
	case 0, 6:
		goto i
	case 1, 2, 3, 4:
		goto g
	case 5:
		goto q
	default:
	}
	u = c - 115
	if uint32(u) <= 23 {
		goto r
	}
s:
	if base.B2i32(c == 27)|base.B2i32(uint32(c-23) < 2)|base.B2i32(c == 161) != 0 {
		goto d
	}
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aC = Fn2417(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn13954(m, l0, 8655)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = L
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
e:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	aH = Fn13955(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.StepsLeft = b
	return aH
l:
	if c == 181 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aE == 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+144)) = 3
	m.StepsLeft = b
	return 1
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	g = 0
	h = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != ad {
		goto w
	}
	A = 0
x:
	if A == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 28)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	k = j
	f = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto z
	}
A:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	C = o
	p = an
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto C
	}
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ar = Fn2417(m, aq)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	q = G<<2 + as - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ab = Fn2417(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	y = Fn13954(m, l0, 8660)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	goto e
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Y = Fn2417(m, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn13954(m, l0, 8661)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	V = Fn2417(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn13954(m, l0, 8665)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto e
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	S = Fn2417(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn13954(m, l0, 8659)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	goto e
r:
	if int32(1)<<(uint(u)%32)&8389121 != 0 {
		goto d
	}
	goto s
p:
	m.StepsLeft = b - 1
	P = Fn13963(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
w:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if af == 181 {
		goto G
	}
H:
	g = g + 1
	h = h + 4
	goto v
G:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 2 {
		A = i
		goto x
	}
	goto H
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = b
	return 1
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ak+n<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 181 {
		k = l
		f = n
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if am != 2 {
		k = l
		f = n
		goto j
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p - 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+E<<2)))
	if ap != 57637900 {
		C = D
		p = E
		goto B
	}
	goto D
k:
	d = d - 1
	q = q - 4
	goto E
F:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	at = base.B2i32(d != 1)
	if at == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av != 2 {
		goto k
	}
	I = r
J:
	e = *(*int32)(unsafe.Add(a, uint32(I)+4))
	switch e - 178 {
	case 0:
		goto K
	case 1, 6, 8:
		goto L
	case 2, 7:
		goto M
	case 3:
		goto N
	case 4, 5, 9, 10:
		goto f
	case 11:
		goto O
	default:
	}
	switch e - 31 {
	case 0:
		goto P
	case 1, 2, 3:
		goto f
	case 4:
		goto Q
	default:
	}
	switch e - 97 {
	case 0:
		goto R
	case 1, 2, 3:
		goto f
	case 4:
		goto S
	default:
	}
	if e == 41 {
		goto T
	}
	if e != 89 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto U
	}
	s = r
V:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if au == 2 {
		I = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto a
U:
	s = H
	goto V
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto a
f:
	if d != 1 {
		goto k
	}
	goto h
S:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if aA == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto a
R:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	goto a
N:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if J != 0 {
		goto X
	}
	K = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	goto a
M:
	if d == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8662
	goto a
X:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+ax*(J-1))))
	K = ay
	goto Y
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8677
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
}
func Fn13955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, e, f, az, aA, aB, aC, aD, aE, aF, G, aG, H, aH, aI, aJ int32
	var aK, aL, aM, I, aN, aO, aP, J, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, K, ba, bb, bc int32
	var g, L, N, O, bd, be, k, bf, bg, bh, P, Q, p, bi, bj, bk int32
	var R, bl, bm, bn, bo, bp, S, T, bq, br, bs, l, h, bt, bu, bv int32
	var c, d, bw, bx, U, by, bz, bA, bB, V, W, bC, bD, X, bE, bF int32
	var bG, bH, bI, r, bJ, bK, Y, bL, bM, bN, bO, bP, Z, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aa, ab, bZ, s, t, u, b0, b1, ac, b2 int32
	var ad, ae, b3, af, i, ag, ah, ai, aj, b4, b5, b6, ak, al, b7, b8 int32
	var v, b9, ca, cb, w, cc, cd, x, q, y, z, am, ce, cf, A, cg int32
	var ch, an, B, ao, ap, ci, aq, ar, as, at, cj, j, C, D, ck, au int32
	var E, cl, cm, av, n, F, aw, cn, co, cp, ax, cq, cr, o int32
	_, _, _, _, _, _, _, _ = aB, aG, a2, bz, bM, bR, bY, b6
	ay = m.G0
	e = ay - 48
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if az&1 != 0 {
		goto x
	}
	switch f - 2 {
	case 0:
		goto y
	case 1:
		goto e
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	if uint32(f) <= 27 {
		goto B
	}
C:
	switch f - 97 {
	case 0:
		goto D
	case 1, 2, 3:
		goto e
	case 4:
		goto E
	default:
	}
	switch f - 138 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
	if f == 115 {
		goto o
	}
	if f == 124 {
		goto G
	}
	if f == 161 {
		goto H
	}
	if f == 173 {
		goto n
	}
	if f == 181 {
		goto I
	}
	if f != 188 {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if J != 0 {
		goto J
	}
K:
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bU == 0 {
		goto L
	}
M:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = 3
	o = 1
f:
	m.G0 = e + 48
	m.StepsLeft = b
	return o
c:
	o = 1
	goto f
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	s = 1 - ab
	t = bZ + ab<<2 - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 181 == b0 {
		goto Q
	}
R:
	s = s + 1
	t = t - 4
	goto O
e:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bY = Fn2391(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	o = 0
	goto f
x:
	if uint32(f-31) < 2 {
		goto e
	}
	switch f - 97 {
	case 0:
		goto S
	case 1, 2, 3:
		goto T
	case 4:
		goto e
	default:
	}
	if f == 181 {
		goto N
	}
T:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 13)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
S:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aB = Fn2391(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	goto c
a:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 12)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
I:
	m.StepsLeft = b - 1
	r = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Y = Fn2390(m, bK, 57637900)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Y
	if Y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8669
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Z = Fn2416(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Z != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	m.StepsLeft = b - 1
	bR = Fn13784(m, r)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto d
H:
	bc = m.G0
	g = bc - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O == L {
		k = L
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+O<<2-4)))
	k = be
X:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bf != 1 {
		l = k
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bg != 2 {
		h = k
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = bh - 178
	if base.B2i32(11 < uint32(P))|base.B2i32(int32(1)<<(uint(P)%32)&2371 == 0) != 0 {
		h = k
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn13927(m, l0, 181, g+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn13927(m, l0, 178, g+8)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto Y
	}
	if p != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bl == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	l = bn
g:
	if l != 0 {
		h = l
		goto l
	}
	c = 0
h:
	m.G0 = g + 16
	if c == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	d = Fn13982(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if d == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	U = Fn2390(m, bx, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = U
	if U != 0 {
		goto ab
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB == 1 {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(bF)+60)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 8654
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8668
	goto c
n:
	m.StepsLeft = b - 1
	ba = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+122)))
	if a5 == 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	a8 = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8667
	K = a8
ah:
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a2 = Fn2391(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	aZ = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
o:
	m.StepsLeft = b - 1
	aX = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
y:
	G = 48
	base.MemoryFill(m, e, int32(0), G)
	base.MemoryCopy(m, e, l1, G)
	m.StepsLeft = b - 1
	aG = Fn13811(m, l1)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if H == aH {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aI == H {
		goto ai
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aL != aM {
		goto aj
	}
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aO == aP {
		goto c
	}
	goto e
B:
	if int32(1)<<(uint(f)%32)&159383552 == 0 {
		goto C
	}
	goto o
A:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
z:
	m.StepsLeft = b - 1
	aD = Fn13989(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ai:
	base.MemoryFill(m, e, int32(0), int32(48))
	goto s
aj:
	m.StepsLeft = b - 1
	I = Fn13987(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I != 0 {
		goto d
	}
	goto ak
E:
	m.StepsLeft = b - 1
	aV = Fn13963(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto f
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(aR)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 8652
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8668
	goto K
ag:
	m.StepsLeft = b - 1
	a6 = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = a6
	goto ah
l:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bt != 181 {
		c = h
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bu != 2 {
		c = h
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+92))
	c = bv
	goto h
q:
	l = 0
	goto g
p:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if bo != 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = bp - 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(bq) <= uint32(S) {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+S<<2)))
	l = bs
	goto g
Y:
	if p != 0 {
		goto am
	}
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	c = bk
	goto h
am:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bi) <= uint32(bj) {
		goto p
	}
	goto an
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	l = p
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
ab:
	m.StepsLeft = b - 1
	bz = Fn13763(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
ac:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != 0 {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = d
t:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	goto af
ao:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = d
	goto t
ad:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = d
	goto ae
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto d
V:
	m.StepsLeft = b - 1
	bM = Fn13784(m, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 8669
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto M
ap:
	if ac == 0 {
		goto aq
	}
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(b3+ae<<2-4)))
	i = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = i - 142
	if int32(1)<<(uint(ag)%32)&61451 != 0 {
		goto as
	}
	ah = 0
at:
	if ah != 0 {
		goto j
	}
	ai = i - 179
	if int32(1)<<(uint(ai)%32)&1251 != 0 {
		goto au
	}
	aj = 0
av:
	if aj != 0 {
		goto j
	}
	switch i - 41 {
	case 0, 3:
		goto j
	case 1, 2:
		goto i
	default:
	}
	if base.B2i32(i == 35)|base.B2i32(i == 113) != 0 {
		goto j
	}
	if i != 53 {
		goto i
	}
j:
	if i == 0 {
		goto aw
	}
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	b6 = Fn2391(m, b5)
	a = m.M
	b = m.StepsLeft
	goto ar
u:
	goto ap
ay:
	ac = u
	goto u
P:
	ac = 0
	goto u
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if b1 == 2 {
		goto ay
	}
	goto R
aq:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 14)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
az:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto aA
	}
	v = 0
aB:
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b9 == 181 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 15)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
aE:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	q = cc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto aF
	}
aG:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	an = A
	B = cg
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto aI
	}
aJ:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ar - 1
aK:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	j = at
	C = at<<2 + cj - 4
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto aM
	}
b:
	o = 1
	goto f
i:
	goto az
as:
	ah = base.B2i32(uint32(ag) <= 15)
	goto at
au:
	aj = base.B2i32(uint32(ai) <= 10)
	goto av
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if b4 == 0 {
		goto i
	}
	goto ax
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+al<<2-4)))
	v = b8
	goto aB
aC:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ca == 2 {
		goto aE
	}
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q - 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	am = *(*int32)(unsafe.Add(a, uint32(cd+z<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ce != 181 {
		x = y
		q = z
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cf != 2 {
		x = y
		q = z
		goto v
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = B - 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+ap<<2)))
	if ci != 57637900 {
		an = ao
		B = ap
		goto aH
	}
	goto aJ
w:
	j = j - 1
	C = C - 4
	goto aL
aM:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ck = base.B2i32(j != 1)
	if ck == 0 {
		goto aN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cm != 2 {
		goto w
	}
	av = D
aO:
	n = *(*int32)(unsafe.Add(a, uint32(av)+4))
	switch n - 178 {
	case 0:
		goto aP
	case 1, 6, 8:
		goto aQ
	case 2, 7:
		goto aR
	case 3:
		goto aS
	case 4, 5, 9, 10:
		goto k
	case 11:
		goto aT
	default:
	}
	switch n - 31 {
	case 0:
		goto aU
	case 1, 2, 3:
		goto k
	case 4:
		goto aV
	default:
	}
	switch n - 97 {
	case 0:
		goto aW
	case 1, 2, 3:
		goto k
	case 4:
		goto aX
	default:
	}
	if n == 41 {
		goto aY
	}
	if n != 89 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	goto b
aN:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto aZ
	}
	E = D
a0:
	cl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cl == 2 {
		av = E
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto b
aZ:
	E = au
	goto a0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto b
k:
	if j != 1 {
		goto w
	}
	goto m
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if cr == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto b
aW:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	goto b
aS:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aw != 0 {
		goto a2
	}
	ax = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	goto b
aR:
	if j == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8662
	goto b
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(cn+co*(aw-1))))
	ax = cp
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8677
	goto b
}
func Fn13963(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, mN, d, h, d5, aH, d6, d7, d8, mO, aI, d9, ea, eb, aJ, ec int32
	var ed, ee, mP, aK, mQ, ef, eg, eh, Y, aL, mR, mS, v, ei, ej, ek int32
	var el, em, en, mT, eo, ep, mU, aM, eq, er, es, aN, et, eu, ev, mV int32
	var aO, mW, ew, ex, ey, Z, aP, mX, mY, w, ez, eA, eB, eC, eD, eE int32
	var mZ, eF, eG, m0, aQ, aR, aS, m1, m2, eH, eI, eJ, eK, eL, m3, aT int32
	var eM, eN, aa, m4, m5, m6, ab, eO, eP, eQ, m7, eR, x, eS, eT, m8 int32
	var eU, eV, m9, na, nb, eW, aU, eX, aV, eY, eZ, e0, aW, nc, e1, e2 int32
	var e3, nd, e4, e5, ne, aX, e6, e7, e8, aY, e9, fa, fb, nf, aZ, fc int32
	var fd, fe, ng, ff, y, fg, fh, nh, fi, fj, ni, nj, a0, nk, nl, nm int32
	var a1, nn, no, a2, ac, a3, a4, fk, np, nq, fl, fm, nr, a5, fn, fo int32
	var fp, a6, fq, fr, fs, ns, a7, nt, nu, nv, nw, ft, fu, nx, a8, fv int32
	var fw, fx, a9, fy, fz, fA, ny, ba, fB, fC, nz, fD, z, fE, fF, nA int32
	var fG, fH, nB, nC, bb, nD, nE, nF, bc, nG, nH, bd, ad, be, bf, fI int32
	var nI, nJ, fJ, fK, nK, bg, fL, fM, fN, bh, fO, fP, fQ, nL, bi, nM int32
	var fR, fS, nN, fT, A, fU, fV, nO, fW, fX, fY, nP, nQ, bj, nR, nS int32
	var nT, nU, fZ, bk, nV, nW, bl, ae, bm, bn, f0, nX, nY, f1, f2, nZ int32
	var bo, f3, f4, f5, bp, bq, n0, br, n1, f6, bs, bt, f7, f8, n2, f9 int32
	var B, ga, gb, n3, gc, gd, n4, n5, bu, n6, n7, n8, n9, bv, oa, ob int32
	var bw, af, bx, by, ge, oc, od, gf, gg, oe, bz, gh, gi, gj, bA, gk int32
	var gl, gm, of, bB, gn, gp, gq, og, gr, C, gs, gt, oh, gu, gv, oi int32
	var oj, bC, gw, ok, ol, om, on, gx, bD, oo, op, bE, ag, bF, bG, gy int32
	var oq, or, bH, os, ot, gz, bI, gA, gB, ou, gC, gD, ov, ah, bJ, ai int32
	var ow, ox, aj, gE, gF, gG, n, oy, bK, gH, gI, oz, D, bL, oA, gJ int32
	var gK, bM, gL, ak, oB, bN, i, oC, oD, oE, E, gM, al, oF, oG, j int32
	var gN, oH, oI, am, gO, an, gP, oJ, oK, e, ao, ap, oL, gQ, o, aq int32
	var oM, bO, oN, oO, ar, r, oP, bP, oQ, oR, gR, bQ, F, gS, oS, oT int32
	var k, G, gT, oU, f, oV, as, oW, oX, l, p, s, gU, oY, gV, oZ int32
	var gW, at, gX, bR, gY, gZ, bS, H, g0, g1, g2, g3, bT, o0, g, au int32
	var o1, bU, o2, g4, av, o3, o4, o5, g5, aw, o6, o7, o8, o9, pa, pb int32
	var pc, pd, pe, pf, bV, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, g6 int32
	var pq, g7, g8, pr, ps, bW, bX, bY, pt, pu, g9, ha, pv, pw, px, bZ int32
	var py, hb, pz, pA, I, hc, pB, pC, ax, pD, hd, he, pE, b0, b1, b2 int32
	var pF, pG, hf, pH, pI, hg, pJ, pK, J, hh, pL, pM, b3, pN, pO, pP int32
	var hi, pQ, pR, pS, hj, b4, pT, pU, hk, b5, b6, b7, pV, pW, pX, pY int32
	var pZ, p0, p1, hl, hm, hn, ay, b8, p2, p3, K, ho, hp, hq, hr, hs int32
	var ht, p4, p5, hu, hv, p6, b9, hw, hx, hy, ca, hz, hA, hB, p7, cb int32
	var p8, p9, qa, hC, hD, qb, cc, hE, hF, hG, cd, hH, hI, hJ, qc, ce int32
	var qd, hK, qe, qf, qg, qh, qi, qj, qk, ql, qm, hL, hM, qn, cf, hN int32
	var hO, hP, cg, hQ, hR, hS, qo, ch, qp, qq, qr, qs, qt, hT, hU, qu int32
	var ci, cj, ck, qv, qw, cl, qx, hV, qy, hW, hX, qz, cm, hY, hZ, h0 int32
	var cn, h1, h2, h3, qA, co, qB, h4, qC, h5, h6, qD, h7, qE, cp, cq int32
	var t, cr, cs, h8, h9, qF, ia, L, ib, ic, qG, id, ie, qH, qI, ct int32
	var qJ, qK, qL, cu, qM, qN, cv, az, cw, cx, ig, qO, qP, qQ, ih, cy int32
	var qR, qS, qT, ii, ij, qU, cz, ik, il, im, cA, in, io, ip, qV, cB int32
	var qW, qX, qY, qZ, iq, q0, q1, q2, ir, is, q3, it, q4, q5, q6, iu int32
	var iv, q7, iw, q8, q9, ra, ix, iy, rb, cC, iz, iA, iB, cD, iC, iD int32
	var iE, rc, cE, iF, iG, rd, iH, N, iI, iJ, re, rf, rg, rh, iK, iL int32
	var ri, cF, iM, iN, iO, cG, iP, iQ, iR, rj, cH, iS, iT, iU, rk, iV int32
	var O, iW, iX, rl, iY, iZ, rm, rn, cI, ro, rp, rq, rr, rs, i0, i1 int32
	var rt, cJ, i2, i3, i4, cK, i5, i6, i7, ru, cL, i8, i9, ja, rv, jb int32
	var P, jc, jd, rw, je, jf, rx, cM, jg, jh, ji, cN, jj, ry, jk, rz int32
	var cO, rA, jl, jm, rB, rC, cP, rD, rE, rF, rG, jn, rH, rI, rJ, jo int32
	var jp, rK, cQ, jq, jr, js, cR, jt, ju, jv, rL, cS, jw, jx, rM, jy int32
	var Q, jz, jA, rN, jB, jC, rO, cT, jD, jE, jF, cU, jG, jH, jI, rP int32
	var cV, rQ, jJ, jK, rR, rS, cW, rT, rU, rV, rW, jL, rX, rY, rZ, cX int32
	var r0, r1, r2, jM, jN, r3, cY, jO, jP, jQ, cZ, jR, jS, jT, r4, aA int32
	var r5, c0, r6, r7, jU, c1, jV, jW, r8, jX, r9, sa, sb, sc, sd, se int32
	var sf, sg, jY, sh, si, sj, sk, sl, sm, jZ, sn, so, sp, sq, sr, j0 int32
	var j1, ss, c2, j2, j3, j4, c3, j5, j6, j7, st, c4, su, j8, sv, sw int32
	var sx, sy, sz, sA, sB, sC, sD, sE, sF, j9, ka, sG, c5, kb, kc, kd int32
	var c6, ke, kf, kg, sH, c7, sI, kh, ki, sJ, c8, kj, kk, kl, c9, km int32
	var kn, ko, sK, da, kp, kq, kr, sL, ks, R, kt, ku, sM, kv, kw, sN int32
	var db, kx, ky, kz, dc, kA, sO, kB, sP, dd, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, de, s2, s3, s4, kC, kD, s5, df, kE, kF int32
	var kG, dg, kH, kI, kJ, s6, aB, s7, dh, s8, s9, kK, di, kL, kM, ta int32
	var kN, tb, kO, tc, td, te, tf, kP, tg, dj, th, ti, dk, dl, dm, kQ int32
	var kR, kS, tj, tk, kT, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, kU int32
	var tv, tw, kV, kW, tx, dn, kX, kY, kZ, do, k0, k1, k2, ty, dp, tz int32
	var tA, tB, tC, k3, tD, tE, tF, tG, k4, tH, tI, k5, tJ, k6, k7, tK int32
	var dq, k8, k9, la, dr, lb, lc, ld, tL, ds, tM, tN, tO, le, tP, lf int32
	var tQ, tR, lg, tS, lh, tT, tU, li, lj, tV, dt, du, lk, aC, tW, tX int32
	var S, tY, tZ, t0, ll, dv, lm, dw, ln, lo, lp, dx, t1, lq, lr, ls int32
	var t2, lt, dy, lu, dz, lv, lw, lx, dA, t3, ly, lz, lA, t4, lB, t5 int32
	var lC, t6, t7, lD, lE, t8, dB, lF, lG, lH, dC, lI, lJ, lK, t9, dD int32
	var ua, lL, lM, lN, ub, lO, T, lP, lQ, uc, dE, ud, ue, dF, aD, dG int32
	var dH, lR, uf, ug, lS, uh, ui, uj, uk, lT, lU, ul, dI, lV, lW, lX int32
	var dJ, lY, lZ, l2, um, dK, un, uo, up, uq, l3, ur, l4, us, dL, dM int32
	var u, aE, U, l5, l6, ut, l7, V, l8, l9, uu, ma, mb, uv, uw, dN int32
	var ux, uy, mc, md, uz, me, W, mf, mg, uA, mh, mi, uB, uC, dO, uD int32
	var uE, uF, uG, mj, dP, uH, uI, uJ, dQ, uK, uL, dR, aF, dS, dT, mk int32
	var uM, uN, ml, mm, uO, dU, mn, mo, mp, dV, mq, mr, ms, uP, dW, uQ int32
	var uR, uS, uT, uU, mt, mu, uV, dX, mv, mw, mx, dY, my, mz, mA, uW int32
	var dZ, mB, uX, mC, mD, mE, uY, mF, X, mG, mH, uZ, mI, mJ, u0, u1 int32
	var d0, mK, u2, u3, u4, u5, mL, d1, u6, u7, d2, aG, d3, d4, mM, u8 int32
	var u9, va, vb, vc, vd, ve, vf, c int32
	_, _, _, _, _, _, _, _, _ = pk, qk, q9, rG, rW, sU, s0, te, tp
	q = 0
	mN = m.G0
	d = mN - 48
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d5&1 != 0 {
		goto bb
	}
	switch h - 1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	case 3:
		goto be
	case 4:
		goto bf
	case 5:
		goto bg
	case 8, 18, 19, 29, 35, 46, 48, 49, 50, 51, 80, 81, 82, 84, 97, 98, 116, 122, 133, 140, 144, 161, 162, 174, 192:
		goto bh
	case 16, 120, 139:
		goto bi
	case 17, 31, 54, 104, 109, 195:
		goto S
	case 21, 27, 38, 53, 83, 101, 158, 166, 170, 171, 190, 191:
		goto bj
	case 22, 23, 26, 114, 123, 137, 160, 172, 180, 187:
		goto T
	case 30:
		goto bk
	case 32:
		goto bl
	case 34, 39, 40, 87, 96, 178, 179, 183, 184, 185, 188:
		goto bm
	case 43, 52:
		goto bn
	case 86:
		goto bo
	case 88:
		goto bp
	case 90, 91, 92, 93, 94, 95:
		goto bq
	case 99:
		goto br
	case 100:
		goto bs
	case 102:
		goto bt
	case 103:
		goto bu
	case 105:
		goto bv
	case 112:
		goto bw
	case 115, 149:
		goto bx
	case 121:
		goto by
	case 135:
		goto bz
	case 136:
		goto bA
	case 138:
		goto bB
	case 141:
		goto bC
	case 142:
		goto bD
	case 145, 167, 189:
		goto bE
	case 148:
		goto bF
	case 153, 156:
		goto bG
	case 154, 155:
		goto bH
	case 163:
		goto bI
	case 176:
		goto bJ
	case 177:
		goto bK
	case 181:
		goto bL
	case 196:
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	jY = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jY
	if jY == 0 {
		goto bO
	}
bP:
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sk == 0 {
		goto bQ
	}
bR:
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(sl)+8)) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(sm)+144)) = 3
	jZ = 1
bS:
	c = jZ
d:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
c:
	c = 1
	goto d
b:
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vd == 0 {
		goto bT
	}
bU:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ve)+8)) = 0
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(vf)+144)) = 3
	c = 1
	goto d
q:
	m.StepsLeft = b - 1
	Fn13964(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn13998(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if vb != 0 {
		goto b
	}
	goto c
bV:
	mC = 0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+8))
	if mE == 0 {
		goto r
	}
	uY = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(uY+mE<<2-4)))
	X = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	mG = X - 142
	if int32(1)<<(uint(mG)%32)&61451 != 0 {
		goto bX
	}
	mH = 0
bY:
	if base.B2i32(mH|(base.B2i32(X == 44)|base.B2i32(X == 113)) == 0)&base.B2i32(X != 53) != 0 {
		goto r
	}
	if mC == X {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bW
e:
	mB = 1
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, mB)
	a = m.M
	b = m.StepsLeft
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	c = mB
	goto d
k:
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(mt)))
	dX = uV + mu<<2 - 4
	mv = mu + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = 0
	mx = mv - 1
	if mx == mw {
		dZ = mw
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	my = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if base.B2i32(h == mz)&base.B2i32(my == 2) != 0 {
		dZ = dY
		goto U
	}
	mA = 0
	m.StepsLeft = b - 1
	uW = Fn13960(m, mz, my, 8)
	a = m.M
	b = m.StepsLeft
	if uW == mA {
		dX = dX - 4
		mv = mx
		goto b1
	}
	dZ = mA
U:
	if dZ != 0 {
		goto bV
	}
	goto e
V:
	switch h - 191 {
	case 0, 1:
		goto j
	case 2:
		goto k
	default:
		goto q
	}
T:
	m.StepsLeft = b - 1
	uT = Fn13955(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	c = uT
	goto d
bn:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ur = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(us)
	dL = ur + l4<<2 - 4
	dM = l4
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(dL)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if U != 53 {
		goto b3
	}
	if aE != 2 {
		goto W
	}
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+8))
	if md == 0 {
		goto s
	}
	uz = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = *(*int32)(unsafe.Add(a, uint32(uz+md<<2-4)))
	W = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mf = W - 142
	if int32(1)<<(uint(mf)%32)&61451 != 0 {
		goto b5
	}
	mg = 0
b6:
	if base.B2i32(mg|(base.B2i32(W == 44)|base.B2i32(W == 113)) == 0)&base.B2i32(W != 53) != 0 {
		goto s
	}
	if 53 == W {
		goto b7
	}
b8:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b4
bF:
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(lT)))
	dI = ul + lU<<2 - 4
	lV = lU + 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = 0
	lX = lV - 1
	if lX == lW {
		dK = lW
		goto X
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	lY = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if base.B2i32(145 == lZ)&base.B2i32(lY == 2) != 0 {
		dK = dJ
		goto X
	}
	l2 = 0
	m.StepsLeft = b - 1
	um = Fn13960(m, lZ, lY, 32)
	a = m.M
	b = m.StepsLeft
	if um == l2 {
		dI = dI - 4
		lV = lX
		goto b9
	}
	dK = l2
X:
	if dK != 0 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	uo = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	if uo == 0 {
		goto cc
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = 8651
	goto c
bl:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(lD)))
	dB = t8 + lE<<2 - 4
	lF = lE + 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = 0
	lH = lF - 1
	if lH == lG {
		dD = lG
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	lI = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if base.B2i32(33 == lJ)&base.B2i32(lI == 2) != 0 {
		dD = dC
		goto Y
	}
	lK = 0
	m.StepsLeft = b - 1
	t9 = Fn13960(m, lJ, lI, 8)
	a = m.M
	b = m.StepsLeft
	if t9 == lK {
		dB = dB - 4
		lF = lH
		goto cd
	}
	dD = lK
Y:
	if dD != 0 {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	lS = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lS
	if lS != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ui = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	if ui == 0 {
		goto cg
	}
	uk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(uk)
	goto c
bg:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+8))
	tV = *(*int32)(unsafe.Add(a, uint32(li)))
	dt = 1 - lj
	du = tV + lj<<2 - 4
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 0
	if dt == 1 {
		S = lk
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	if aC == 57637900 {
		S = lk
		goto t
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if tW == 6 {
		goto ci
	}
cj:
	dt = dt + 1
	du = du - 4
	goto ch
bj:
	m.StepsLeft = b - 1
	lg = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lg
	if lg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lh = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	if lh == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn13932(m, l0, lh)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto c
bz:
	m.StepsLeft = b - 1
	k5 = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k5
	if k5 != 0 {
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	tK = *(*int32)(unsafe.Add(a, uint32(k6)))
	dq = tK + k7<<2 - 4
	k8 = k7 + 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = 0
	la = k8 - 1
	if la == k9 {
		ds = k9
		goto Z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	lb = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if base.B2i32(136 == lc)&base.B2i32(lb == 2) != 0 {
		ds = dr
		goto Z
	}
	ld = 0
	m.StepsLeft = b - 1
	tL = Fn13960(m, lc, lb, 8)
	a = m.M
	b = m.StepsLeft
	if tL == ld {
		dq = dq - 4
		k8 = la
		goto cl
	}
	ds = ld
Z:
	if ds != 0 {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	lf = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	if lf == 0 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn13932(m, l0, lf)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	goto c
bi:
	m.StepsLeft = b - 1
	k3 = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k3
	if k3 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	tE = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	if tE == 0 {
		goto cp
	}
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	k4 = Fn2390(m, tG, 57637900)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k4
	if k4 != 0 {
		goto b
	}
	tI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tI)
	goto c
bK:
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+52))
	if tw == 1 {
		goto aa
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+8))
	tx = *(*int32)(unsafe.Add(a, uint32(kV)))
	dn = tx + kW<<2 - 4
	kX = kW + 1
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = 0
	kZ = kX - 1
	if kZ == kY {
		dp = kY
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k0 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	k1 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if base.B2i32(145 == k1)&base.B2i32(k0 == 2) != 0 {
		dp = do
		goto ab
	}
	k2 = 0
	m.StepsLeft = b - 1
	ty = Fn13960(m, k1, k0, 32)
	a = m.M
	b = m.StepsLeft
	if ty == k2 {
		dn = dn - 4
		kX = kZ
		goto cq
	}
	dp = k2
ab:
	if dp == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
aa:
	m.StepsLeft = b - 1
	tA = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	if tA == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	tC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tC)
	goto c
S:
	m.StepsLeft = b - 1
	kT = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kT
	if kT != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	tm = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	if tm == 0 {
		goto cs
	}
	to = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	tp = Fn2391(m, to)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tr)
	kU = 1
ct:
	c = kU
	goto d
cu:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d5 & -2
	goto S
bb:
	switch h - 81 {
	case 0, 1, 2, 4, 17, 18, 35, 36, 42, 53, 60, 69:
		goto k
	case 3, 21, 55:
		goto j
	case 5, 7, 8, 9, 16, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 37, 38, 39, 41, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 56, 57, 58, 61, 63, 65, 66, 67, 68:
		goto q
	case 6:
		goto cv
	case 10, 11, 12, 13, 14, 15:
		goto cw
	case 20:
		goto cx
	case 32:
		goto cy
	case 40, 59:
		goto ad
	case 62:
		goto cz
	case 64:
		goto cA
	default:
	}
	switch h - 6 {
	case 0, 16, 22, 33, 48:
		goto j
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 12, 15, 17, 18, 19, 20, 21, 23, 28, 29, 31, 32, 34, 35, 36, 37, 39, 40, 42:
		goto q
	case 3, 13, 14, 24, 27, 30, 41, 43, 44, 45, 46:
		goto k
	case 11:
		goto ad
	case 25:
		goto cB
	case 26:
		goto cu
	case 38, 47:
		goto cC
	default:
	}
	aH = h - 159
	if 22 < uint32(aH) {
		goto V
	}
	d6 = int32(1) << (uint(aH) % 32)
	if d6&12545 != 0 {
		goto j
	}
	if d6&65592 != 0 {
		goto k
	}
	if aH != 22 {
		goto V
	}
	goto T
cz:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(gC)))
	ah = 1 - gD
	bJ = ov + gD<<2 - 4
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 1 {
		goto cE
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ow = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if 143 == ow {
		goto cF
	}
cG:
	ah = ah + 1
	bJ = bJ - 4
	goto cD
ad:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(gf)))
	bz = oe + gg<<2 - 4
	gh = gg + 1
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 0
	gj = gh - 1
	if gj == gi {
		bB = gi
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	gk = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if base.B2i32(h == gl)&base.B2i32(gk == 2) != 0 {
		bB = bA
		goto ae
	}
	gm = 0
	m.StepsLeft = b - 1
	of = Fn13960(m, gl, gk, 8)
	a = m.M
	b = m.StepsLeft
	if of == gm {
		bz = bz - 4
		gh = gj
		goto cH
	}
	bB = gm
ae:
	if bB == 0 {
		goto e
	}
	gn = 0
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+8))
	if gq == 0 {
		goto u
	}
	og = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(og+gq<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = C - 142
	if int32(1)<<(uint(gs)%32)&61451 != 0 {
		goto cJ
	}
	gt = 0
cK:
	if base.B2i32(gt|(base.B2i32(C == 44)|base.B2i32(C == 113)) == 0)&base.B2i32(C != 53) != 0 {
		goto u
	}
	if gn == C {
		goto cL
	}
cM:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cI
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	bo = nZ + f2<<2 - 4
	f3 = q
	f4 = f2 + 1
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = f4 - 1
	if f5 == 0 {
		bs = f3
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if uint32(bq-91) <= 5 {
		goto cO
	}
cP:
	br = 0
	if base.B2i32(197 < uint32(bq))|0 == br {
		goto cQ
	}
	f6 = 0
cR:
	if base.B2i32(f6 != 0) == 0 {
		bo = bo - 4
		f3 = br
		f4 = f5
		goto cN
	}
	bs = br
af:
	if bs == 0 {
		goto e
	}
	bt = 0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	if f8 == 0 {
		goto v
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(n2+f8<<2-4)))
	B = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ga = B - 142
	if int32(1)<<(uint(ga)%32)&61451 != 0 {
		goto cT
	}
	gb = 0
cU:
	if base.B2i32(gb|(base.B2i32(B == 44)|base.B2i32(B == 113)) == 0)&base.B2i32(B != 53) != 0 {
		goto v
	}
	if bt == B {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cS
cC:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bg = nK + fK<<2 - 4
	fL = fK + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = 0
	fN = fL - 1
	if fN == fM {
		bi = fM
		goto ag
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if base.B2i32(h == fP)&base.B2i32(fO == 2) != 0 {
		bi = bh
		goto ag
	}
	fQ = 0
	m.StepsLeft = b - 1
	nL = Fn13960(m, fP, fO, 8)
	a = m.M
	b = m.StepsLeft
	if nL == fQ {
		bg = bg - 4
		fL = fN
		goto cX
	}
	bi = fQ
ag:
	if bi == 0 {
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	if fS == 0 {
		goto w
	}
	nN = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(nN+fS<<2-4)))
	A = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = A - 142
	if int32(1)<<(uint(fU)%32)&61451 != 0 {
		goto cZ
	}
	fV = 0
c0:
	if base.B2i32(fV|(base.B2i32(A == 44)|base.B2i32(A == 113)) == 0)&base.B2i32(A != 53) != 0 {
		goto w
	}
	if nM == A {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cY
cy:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(ft)))
	a8 = nx + fu<<2 - 4
	fv = fu + 1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 0
	fx = fv - 1
	if fx == fw {
		ba = fw
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	fy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if base.B2i32(113 == fz)&base.B2i32(fy == 2) != 0 {
		ba = a9
		goto ah
	}
	fA = 0
	m.StepsLeft = b - 1
	ny = Fn13960(m, fz, fy, 16)
	a = m.M
	b = m.StepsLeft
	if ny == fA {
		a8 = a8 - 4
		fv = fx
		goto c3
	}
	ba = fA
ah:
	if ba == 0 {
		goto e
	}
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if fC == 0 {
		goto x
	}
	nz = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(nz+fC<<2-4)))
	z = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	fE = z - 142
	if int32(1)<<(uint(fE)%32)&61451 != 0 {
		goto c5
	}
	fF = 0
c6:
	if base.B2i32(fF|(base.B2i32(z == 44)|base.B2i32(z == 113)) == 0)&base.B2i32(z != 53) != 0 {
		goto x
	}
	if 113 == z {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c4
cA:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(fl)))
	a5 = nr + fm<<2 - 4
	fn = fm + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 0
	fp = fn - 1
	if fp == fo {
		a7 = fo
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	fq = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if base.B2i32(145 == fr)&base.B2i32(fq == 2) != 0 {
		a7 = a6
		goto ai
	}
	fs = 0
	m.StepsLeft = b - 1
	ns = Fn13960(m, fr, fq, 32)
	a = m.M
	b = m.StepsLeft
	if ns == fs {
		a5 = a5 - 4
		fn = fp
		goto c9
	}
	a7 = fs
ai:
	if a7 != 0 {
		goto aj
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 145
	m.StepsLeft = b - 1
	nu = Fn13937(m, l0, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if nu != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cv:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	aQ = 1 - eG
	aR = m0 + eG<<2 - 4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 1 {
		goto db
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if 181 == m1 {
		goto dc
	}
dd:
	aQ = aQ + 1
	aR = aR - 4
	goto da
cx:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(eo)))
	aM = mU + ep<<2 - 4
	eq = ep + 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 0
	es = eq - 1
	if es == er {
		aO = er
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	et = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if base.B2i32(31 == eu)&base.B2i32(et == 2) != 0 {
		aO = aN
		goto ak
	}
	ev = 0
	m.StepsLeft = b - 1
	mV = Fn13960(m, eu, et, 8)
	a = m.M
	b = m.StepsLeft
	if mV == ev {
		aM = aM - 4
		eq = es
		goto de
	}
	aO = ev
ak:
	if aO == 0 {
		goto df
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	Z = ew
	aP = ew
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == ey {
		goto l
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ex)))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+aP)))
	w = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	ez = w - 142
	if int32(1)<<(uint(ez)%32)&61451 != 0 {
		goto dh
	}
	eA = 0
di:
	if eA != 0 {
		goto l
	}
	eB = w - 179
	if int32(1)<<(uint(eB)%32)&1251 != 0 {
		goto dj
	}
	eC = 0
dk:
	if eC != 0 {
		goto l
	}
	eD = w - 31
	if int32(1)<<(uint(eD)%32)&4202497 != 0 {
		goto dl
	}
	eE = 0
dm:
	if base.B2i32(w == 101)|base.B2i32(w == 113)|eE != 0 {
		goto l
	}
	Z = Z + 1
	aP = aP + 4
	goto dg
cB:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d7)))
	aI = mO + d8<<2 - 4
	d9 = d8 + 1
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 0
	eb = d9 - 1
	if eb == ea {
		aK = ea
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if base.B2i32(31 == ed)&base.B2i32(ec == 2) != 0 {
		aK = aJ
		goto al
	}
	ee = 0
	m.StepsLeft = b - 1
	mP = Fn13960(m, ed, ec, 8)
	a = m.M
	b = m.StepsLeft
	if mP == ee {
		aI = aI - 4
		d9 = eb
		goto dn
	}
	aK = ee
al:
	if aK == 0 {
		goto do
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	Y = ef
	aL = ef
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == eh {
		goto m
	}
	mR = *(*int32)(unsafe.Add(a, uint32(eg)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR+aL)))
	v = *(*int32)(unsafe.Add(a, uint32(mS)+4))
	ei = v - 142
	if int32(1)<<(uint(ei)%32)&61451 != 0 {
		goto dq
	}
	ej = 0
dr:
	if ej != 0 {
		goto m
	}
	ek = v - 179
	if int32(1)<<(uint(ek)%32)&1251 != 0 {
		goto ds
	}
	el = 0
dt:
	if el != 0 {
		goto m
	}
	em = v - 31
	if int32(1)<<(uint(em)%32)&4202497 != 0 {
		goto du
	}
	en = 0
dv:
	if base.B2i32(v == 101)|base.B2i32(v == 113)|en != 0 {
		goto m
	}
	Y = Y + 1
	aL = aL + 4
	goto dp
do:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
dw:
	if base.B2i32(uint32(Y) < uint32(eh)) == 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8672
	goto c
m:
	goto dw
dq:
	ej = base.B2i32(uint32(ei) <= 15)
	goto dr
ds:
	el = base.B2i32(uint32(ek) <= 10)
	goto dt
du:
	en = base.B2i32(uint32(em) <= 22)
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto dy
df:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 24)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	goto c
dz:
	if base.B2i32(uint32(Z) < uint32(ey)) == 0 {
		goto dA
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8672
	c = q
	goto d
l:
	goto dz
dh:
	eA = base.B2i32(uint32(ez) <= 15)
	goto di
dj:
	eC = base.B2i32(uint32(eB) <= 10)
	goto dk
dl:
	eE = base.B2i32(uint32(eD) <= 22)
	goto dm
dA:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 21)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dB
dC:
	if eH == 0 {
		goto dD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(e4)))
	aX = ne + e5<<2 - 4
	e6 = e5 + 1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 0
	e8 = e6 - 1
	if e8 == e7 {
		aZ = e7
		goto am
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if base.B2i32(87 == fa)&base.B2i32(e9 == 2) != 0 {
		aZ = aY
		goto am
	}
	fb = 0
	m.StepsLeft = b - 1
	nf = Fn13960(m, fa, e9, 8)
	a = m.M
	b = m.StepsLeft
	if nf == fb {
		aX = aX - 4
		e6 = e8
		goto dE
	}
	aZ = fb
am:
	if aZ == 0 {
		goto e
	}
	fc = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if fe == 0 {
		goto y
	}
	ng = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(ng+fe<<2-4)))
	y = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fg = y - 142
	if int32(1)<<(uint(fg)%32)&61451 != 0 {
		goto dG
	}
	fh = 0
dH:
	if base.B2i32(fh|(base.B2i32(y == 44)|base.B2i32(y == 113)) == 0)&base.B2i32(y != 53) != 0 {
		goto y
	}
	if fc == y {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dF
an:
	goto dC
dK:
	eH = aS
	goto an
db:
	eH = 0
	goto an
dc:
	m2 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if m2 == 2 {
		goto dK
	}
	goto dd
dD:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eJ
	if eI == eJ {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	aT = m3 + eL<<2 - 4
	eM = eL + 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = eM - 1
	if eN != 0 {
		goto dM
	}
dN:
	ab = 0
dO:
	if ab == 0 {
		goto e
	}
	eO = 0
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	if eQ == 0 {
		goto z
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(m7+eQ<<2-4)))
	x = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = x - 142
	if int32(1)<<(uint(eS)%32)&61451 != 0 {
		goto dQ
	}
	eT = 0
dR:
	if base.B2i32(eT|(base.B2i32(x == 44)|base.B2i32(x == 113)) == 0)&base.B2i32(x != 53) != 0 {
		goto z
	}
	if eO == x {
		goto dS
	}
dT:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto dP
dM:
	aa = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eI == aa {
		goto dU
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.StepsLeft = b - 1
	m6 = Fn13960(m, m4, m5, 8)
	a = m.M
	b = m.StepsLeft
	if m6 == 0 {
		aT = aT - 4
		eM = eN
		goto dL
	}
	goto dN
dU:
	ab = aa
	goto dO
dV:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if eV != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
dY:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aV = 0
	eY = aU + 1
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = eY - 1
	if eZ == 0 {
		goto d0
	}
	e0 = 4
	aW = aV - e0
	nc = *(*int32)(unsafe.Add(a, uint32(aV+(eX+aU<<2)-e0)))
	if nc != ab {
		aV = aW
		eY = eZ
		goto dZ
	}
	e1 = -4 - aW
	if e1 != 0 {
		goto d1
	}
d2:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nd = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	*(*int32)(unsafe.Add(a, uint32(e3)+8)) = nd - 1
d0:
	goto c
z:
	goto dV
dQ:
	eT = base.B2i32(uint32(eS) <= 15)
	goto dR
dS:
	m8 = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if m8 == eO {
		goto z
	}
	goto dT
dW:
	m9 = *(*int32)(unsafe.Add(a, uint32(eU)))
	na = *(*int32)(unsafe.Add(a, uint32(m9+eV<<2-4)))
	if na == ab {
		goto dY
	}
	goto dX
d1:
	e2 = eX + aU<<2 + aW
	base.MemoryCopy(m, e2, e2+4, e1)
	goto d2
d3:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if fj != 0 {
		goto d4
	}
	a0 = q
d5:
	nk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if nk == 87 {
		goto d6
	}
d7:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
d8:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nn = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	no = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = a1
	ac = nn
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac != 0 {
		goto d9
	}
ea:
	c = 1
	goto d
y:
	goto d3
dG:
	fh = base.B2i32(uint32(fg) <= 15)
	goto dH
dI:
	nh = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if nh == fc {
		goto y
	}
	goto dJ
d4:
	ni = *(*int32)(unsafe.Add(a, uint32(fi)))
	nj = *(*int32)(unsafe.Add(a, uint32(ni+fj<<2-4)))
	a0 = nj
	goto d5
d6:
	nl = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if nl == 2 {
		goto d8
	}
	goto d7
d9:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ac - 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(no+a4<<2)))
	np = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if np != 87 {
		a2 = a3
		ac = a4
		goto ao
	}
	nq = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if nq != 2 {
		a2 = a3
		ac = a4
		goto ao
	}
	goto ea
aj:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto c
eb:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	if fH != 0 {
		goto ec
	}
	bb = 0
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if nD == 113 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
eg:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = bc
	ad = nG
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto eh
	}
ei:
	c = 1
	goto d
x:
	goto eb
c5:
	fF = base.B2i32(uint32(fE) <= 15)
	goto c6
c7:
	nA = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if nA == 2 {
		goto x
	}
	goto c8
ec:
	nB = *(*int32)(unsafe.Add(a, uint32(fG)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB+fH<<2-4)))
	bb = nC
	goto ed
ee:
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if nE == 2 {
		goto eg
	}
	goto ef
eh:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ad - 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(nH+bf<<2)))
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if nI != 113 {
		bd = be
		ad = bf
		goto ap
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if nJ != 2 {
		bd = be
		ad = bf
		goto ap
	}
	goto ei
ej:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if fY != 0 {
		goto ek
	}
	bj = 0
el:
	nR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if fW == nR {
		goto em
	}
en:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fZ = nU
eo:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = bk
	ae = nV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae != 0 {
		goto ep
	}
eq:
	c = 1
	goto d
w:
	goto ej
cZ:
	fV = base.B2i32(uint32(fU) <= 15)
	goto c0
c1:
	nO = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if nO == 2 {
		goto w
	}
	goto c2
ek:
	nP = *(*int32)(unsafe.Add(a, uint32(fX)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+fY<<2-4)))
	bj = nQ
	goto el
em:
	nS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if nS == 2 {
		fZ = fW
		goto eo
	}
	goto en
ep:
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = ae - 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(nW+bn<<2)))
	nX = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	if nX != fZ {
		bl = bm
		ae = bn
		goto aq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	if nY != 2 {
		bl = bm
		ae = bn
		goto aq
	}
	goto eq
cO:
	n0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if n0 == 2 {
		bs = bp
		goto af
	}
	goto cP
cQ:
	n1 = *(*int32)(unsafe.Add(a, uint32(bq<<5)+uint32(_consts[48])))
	f6 = n1 & 8
	goto cR
er:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	if gd != 0 {
		goto es
	}
	bu = bt
et:
	n6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n6 == n7 {
		goto eu
	}
ev:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
ew:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	af = oa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto ex
	}
ey:
	goto c
v:
	goto er
cT:
	gb = base.B2i32(uint32(ga) <= 15)
	goto cU
cV:
	n3 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	if n3 == bt {
		goto v
	}
	goto cW
es:
	n4 = *(*int32)(unsafe.Add(a, uint32(gc)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4+gd<<2-4)))
	bu = n5
	goto et
eu:
	n8 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if n8 == 2 {
		goto ew
	}
	goto ev
ex:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = af - 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ob+by<<2)))
	oc = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	if 5 < uint32(oc-91) {
		bw = bx
		af = by
		goto ar
	}
	od = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	if od != 2 {
		bw = bx
		af = by
		goto ar
	}
	goto ey
ez:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if gv != 0 {
		goto eA
	}
	bC = q
eB:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ok = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if gw == ok {
		goto eC
	}
eD:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gx = on
eE:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oo = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	op = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = bD
	ag = oo
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != 0 {
		goto eF
	}
eG:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	os = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(bH)))
	gz = bH
	bI = os
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto eI
	}
eJ:
	c = 1
	goto d
u:
	goto ez
cJ:
	gt = base.B2i32(uint32(gs) <= 15)
	goto cK
cL:
	oh = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if oh == gn {
		goto u
	}
	goto cM
eA:
	oi = *(*int32)(unsafe.Add(a, uint32(gu)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi+gv<<2-4)))
	bC = oj
	goto eB
eC:
	ol = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if ol == 2 {
		gx = gw
		goto eE
	}
	goto eD
eF:
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = ag - 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(op+bG<<2)))
	oq = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if oq != gx {
		bE = bF
		ag = bG
		goto as
	}
	or = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if or != 2 {
		bE = bF
		ag = bG
		goto as
	}
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = bI - 1
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(ot+gB<<2)))
	if ou != 57637900 {
		gz = gA
		bI = gB
		goto eH
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn13964(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	bK = 1
	if n == 0 {
		c = bK
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gH)))
	D = 0
	bL = oz
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != gI {
		goto eM
	}
	gJ = 0
	if d == gJ {
		goto at
	}
	gK = gJ
eN:
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
at:
	if uint32(D) < uint32(gI) {
		c = bK
		goto d
	}
	bM = -1
	gL = n - -64
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(gL)))
	if ak == 0 {
		goto au
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if oB == 28 {
		goto au
	}
	gL = ak + 68
	goto eO
av:
	goto eK
aw:
	n = gG
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = gE
	gG = gF
	goto aw
cE:
	aj = 0
	if d == aj {
		n = aj
		goto av
	}
	gE = aj
	gF = aj
	goto ax
eP:
	if d == 0 {
		gG = ai
		goto aw
	}
	gE = 0 - ah
	gF = ai
	goto ax
cF:
	ox = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ox == 2 {
		goto eP
	}
	goto cG
eM:
	oA = *(*int32)(unsafe.Add(a, uint32(bL)))
	if n != oA {
		D = D + 1
		bL = bL + 4
		goto eL
	}
	if d != 0 {
		gK = D
		goto eN
	}
	goto at
n:
	if aw == -1 {
		c = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	goto b
eQ:
	if ak == 0 {
		aw = bM
		goto n
	}
	bN = n
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	if i == 0 {
		aw = bM
		goto n
	}
	oC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if oC != 164 {
		bN = i
		goto ay
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if oD != 2 {
		bN = i
		goto ay
	}
	oE = m.G0
	E = oE - 16
	m.G0 = E
	gM = i - -64
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(gM)))
	if al == 0 {
		goto az
	}
	oF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if oF == 21 {
		goto az
	}
	gM = al + 68
	goto eR
au:
	goto eQ
eS:
	if al == 0 {
		goto eT
	}
	e = 0
eU:
	m.G0 = E + 16
	if e == 0 {
		aw = bM
		goto n
	}
	ao = m.G0
	ap = ao + -64
	m.G0 = ap
	base.MemoryFill(m, ao+-56, int32(0), int32(56))
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = 11
	oL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = oL
	gQ = n + 32
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if o != 0 {
		goto eW
	}
	f = ao + -56
	oV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = oV
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		goto eY
	}
	l = 3
	if e == 0 {
		g = l
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	switch p - 9 {
	case 0, 2:
		goto eZ
	case 1:
		g = l
		goto f
	default:
	}
	if p != 1 {
		g = l
		goto f
	}
eZ:
	s = e
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = 0
	if base.B2i32(s == gU)|base.B2i32(s == f) == gU {
		goto e1
	}
	gW = 0
	if base.B2i32(int32(1)<<(uint(p)%32)&3594 == gW)|(base.B2i32(f == gW)|base.B2i32(11 < uint32(p)))|s != 0 {
		g = l
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if at != 10 {
		goto e2
	}
	if p != 9 {
		g = l
		goto f
	}
	gX = e + 32
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(gX)))
	if bR == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	if gY == 10 {
		g = l
		goto f
	}
	if gY != 1 {
		gX = bR + 20
		goto e3
	}
	g = l
f:
	au = g
aA:
	if au == -1 {
		goto e4
	}
e5:
	g5 = au
e6:
	m.G0 = ap - -64
	aw = g5
	goto n
az:
	goto eS
eT:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	j = oG
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto A
	}
	gN = 0
	oH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if oH != 165 {
		am = gN
		goto aC
	}
	oI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if oI != 2 {
		am = gN
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(E+12))) = j
	am = 1
aC:
	if am == 1 {
		goto A
	}
	if am != 2 {
		goto e7
	}
e8:
	an = j
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == an {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if gP != 0 {
		j = gP
		goto aB
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(an)+28))
	an = oJ
	goto e9
fa:
	oK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = oK
	goto eU
A:
	goto fa
e7:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if gO != 0 {
		j = gO
		goto aB
	}
	goto e8
eW:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bO = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, aq, o)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if bO == 0 {
		goto aD
	}
	oO = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ar = bO
	r = oO
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto aD
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	m.StepsLeft = b - 1
	bP = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, aq, r)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if bP == 0 {
		k = 0
		goto fb
	}
	m.StepsLeft = b - 1
	Fn13778(m, ar, bP)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if gR != 0 {
		ar = bP
		r = gR
		goto aE
	}
	bQ = ar
	F = r
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if gS|base.B2i32(F == o) == 0 {
		goto fd
	}
	if F != o {
		ar = bQ
		r = gS
		goto aE
	}
aD:
	k = bO
fb:
	if k == 0 {
		g5 = 0
		goto e6
	}
	G = ao + -56
	gT = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if gT != 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = k
ff:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	oU = *(*int32)(unsafe.Add(a, uint32(G)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = oU
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = k
	gQ = o + 20
	goto eV
fd:
	oS = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(F)+28))
	bQ = oS
	F = oT
	goto fc
fe:
	*(*int32)(unsafe.Add(a, uint32(gT)+20)) = k
	goto ff
eY:
	oW = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	Fn13781(m, as)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	as = oW
	goto eX
aF:
	au = 3
	goto aA
g:
	au = -1
	goto aA
e1:
	oY = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if oY == 14 {
		goto fg
	}
	gV = 28
fh:
	oZ = *(*int32)(unsafe.Add(a, uint32(s+gV)))
	s = oZ
	goto e0
fg:
	gV = 60
	goto fh
fi:
	if p != 9 {
		goto g
	}
	if at == 1 {
		goto B
	}
	if at != 11 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if gZ == 0 {
		goto g
	}
	bS = 1
	H = gZ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+44))
	switch g0 - 1 {
	case 0:
		goto fj
	default:
	case 2:
		g = g0
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g1 != 0 {
		H = g1
		goto aG
	}
	if bS == 0 {
		goto B
	}
	goto g
e2:
	if at != 3 {
		goto fi
	}
	if p != 9 {
		goto g
	}
	g = l
	goto f
B:
	g3 = e + 32
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bT != 0 {
		goto fl
	}
	goto g
fm:
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if g2 != 0 {
		bS = 0
		H = g2
		goto aG
	}
	goto B
fj:
	if bS != 0 {
		goto fm
	}
	goto aF
fl:
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+44))
	if o0 != 1 {
		g3 = bT + 20
		goto fk
	}
	goto aF
e4:
	if f != 0 {
		goto fn
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bU = o1
fo:
	o2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if o2 == 11 {
		goto fp
	}
	m.StepsLeft = b - 1
	Fn13780(m, e, f, bU)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
aH:
	goto e5
fn:
	bU = 0
	goto fo
fp:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g4 == 0 {
		goto aH
	}
	av = g4
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 0 {
		goto aH
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	Fn13780(m, e, av, bU)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	av = o3
	goto fq
bv:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if de == 0 {
		goto C
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if s2 != 164 {
		goto C
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if s3 != 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 37)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto c
bE:
	m.StepsLeft = b - 1
	sX = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	if sX == 0 {
		goto fr
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s0 = Fn2391(m, sZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	goto c
br:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	sG = *(*int32)(unsafe.Add(a, uint32(j9)))
	c5 = sG + ka<<2 - 4
	kb = ka + 1
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 0
	kd = kb - 1
	if kd == kc {
		c7 = kc
		goto aI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ke = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if base.B2i32(145 == kf)&base.B2i32(ke == 2) != 0 {
		c7 = c6
		goto aI
	}
	kg = 0
	m.StepsLeft = b - 1
	sH = Fn13960(m, kf, ke, 32)
	a = m.M
	b = m.StepsLeft
	if sH == kg {
		c5 = c5 - 4
		kb = kd
		goto fs
	}
	c7 = kg
aI:
	if c7 != 0 {
		goto ft
	}
fu:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	c8 = sJ + ki<<2 - 4
	kj = ki + 1
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = 0
	kl = kj - 1
	if kl == kk {
		da = kk
		goto aJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	km = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if base.B2i32(164 == kn)&base.B2i32(km == 2) != 0 {
		da = c9
		goto aJ
	}
	ko = 0
	m.StepsLeft = b - 1
	sK = Fn13960(m, kn, km, 8)
	a = m.M
	b = m.StepsLeft
	if sK == ko {
		c8 = c8 - 4
		kj = kl
		goto fv
	}
	da = ko
aJ:
	if da == 0 {
		goto D
	}
	kp = 0
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	if kr == 0 {
		goto E
	}
	sL = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(sL+kr<<2-4)))
	R = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = R - 142
	if int32(1)<<(uint(kt)%32)&61451 != 0 {
		goto fx
	}
	ku = 0
fy:
	if base.B2i32(ku|(base.B2i32(R == 44)|base.B2i32(R == 113)) == 0)&base.B2i32(R != 53) != 0 {
		goto E
	}
	if kp == R {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto fw
bu:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 105
	c = q
	goto d
bL:
	m.StepsLeft = b - 1
	sz = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	if sz == 0 {
		goto fB
	}
	sB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sB)+60)) = 182
	sC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = 8652
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sD)
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8676
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = sE
	goto c
bM:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	ss = *(*int32)(unsafe.Add(a, uint32(j0)))
	c2 = ss + j1<<2 - 4
	j2 = j1 + 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = 0
	j4 = j2 - 1
	if j4 == j3 {
		c4 = j3
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if base.B2i32(145 == j6)&base.B2i32(j5 == 2) != 0 {
		c4 = c3
		goto aK
	}
	j7 = 0
	m.StepsLeft = b - 1
	st = Fn13960(m, j6, j5, 32)
	a = m.M
	b = m.StepsLeft
	if st == j7 {
		c2 = c2 - 4
		j2 = j4
		goto fC
	}
	c4 = j7
aK:
	if c4 != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	j8 = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j8
	if j8 != 0 {
		goto b
	}
	sw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sw)
	m.StepsLeft = b - 1
	sx = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	if sx != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bt:
	sp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sp)
	m.StepsLeft = b - 1
	sq = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if sq != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bA:
	m.StepsLeft = b - 1
	sn = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	if sn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bB:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(sd)+122)))
	if se == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	sf = Fn13990(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	if sf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cX == 0 {
		goto F
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if r0 != 164 {
		goto F
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if r1 != 2 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 38)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto c
bD:
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	rK = *(*int32)(unsafe.Add(a, uint32(jo)))
	cQ = rK + jp<<2 - 4
	jq = jp + 1
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = 0
	js = jq - 1
	if js == jr {
		cS = jr
		goto aL
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	jt = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if base.B2i32(164 == ju)&base.B2i32(jt == 2) != 0 {
		cS = cR
		goto aL
	}
	jv = 0
	m.StepsLeft = b - 1
	rL = Fn13960(m, ju, jt, 8)
	a = m.M
	b = m.StepsLeft
	if rL == jv {
		cQ = cQ - 4
		jq = js
		goto fF
	}
	cS = jv
aL:
	if cS != 0 {
		goto aM
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+8))
	if jK != 0 {
		goto fG
	}
	cW = 0
fH:
	rT = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if rT != 143 {
		goto G
	}
	rU = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	if rU == 2 {
		rV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rW = Fn2391(m, rV)
		a = m.M
		b = m.StepsLeft
	}
G:
	m.StepsLeft = b - 1
	jL = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jL
	if jL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rY = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	if rY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bC:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(i0)))
	cJ = rt + i1<<2 - 4
	i2 = i1 + 1
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 0
	i4 = i2 - 1
	if i4 == i3 {
		cL = i3
		goto aN
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	i5 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if base.B2i32(164 == i6)&base.B2i32(i5 == 2) != 0 {
		cL = cK
		goto aN
	}
	i7 = 0
	m.StepsLeft = b - 1
	ru = Fn13960(m, i6, i5, 8)
	a = m.M
	b = m.StepsLeft
	if ru == i7 {
		cJ = cJ - 4
		i2 = i4
		goto fI
	}
	cL = i7
aN:
	if cL != 0 {
		goto fJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	if jm != 0 {
		goto fK
	}
	cP = 0
fL:
	rD = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if rD != 143 {
		goto H
	}
	rE = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if rE == 2 {
		rF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.StepsLeft = b - 1
		rG = Fn2391(m, rF)
		a = m.M
		b = m.StepsLeft
	}
H:
	m.StepsLeft = b - 1
	jn = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jn
	if jn != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	rI = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	if rI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bG:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	ri = *(*int32)(unsafe.Add(a, uint32(iK)))
	cF = ri + iL<<2 - 4
	iM = iL + 1
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = 0
	iO = iM - 1
	if iO == iN {
		cH = iN
		goto aO
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	iP = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if base.B2i32(158 == iQ)&base.B2i32(iP == 2) != 0 {
		cH = cG
		goto aO
	}
	iR = 0
	m.StepsLeft = b - 1
	rj = Fn13960(m, iQ, iP, 8)
	a = m.M
	b = m.StepsLeft
	if rj == iR {
		cF = cF - 4
		iM = iO
		goto fM
	}
	cH = iR
aO:
	if cH != 0 {
		goto fN
	}
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	if iZ != 0 {
		goto fP
	}
	cI = 0
fQ:
	ro = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if ro == 158 {
		goto fR
	}
fS:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
fT:
	m.StepsLeft = b - 1
	rr = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	if rr != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bH:
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	rb = *(*int32)(unsafe.Add(a, uint32(ix)))
	cC = rb + iy<<2 - 4
	iz = iy + 1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 0
	iB = iz - 1
	if iB == iA {
		cE = iA
		goto aP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	iC = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if base.B2i32(158 == iD)&base.B2i32(iC == 2) != 0 {
		cE = cD
		goto aP
	}
	iE = 0
	m.StepsLeft = b - 1
	rc = Fn13960(m, iD, iC, 8)
	a = m.M
	b = m.StepsLeft
	if rc == iE {
		cC = cC - 4
		iz = iB
		goto fU
	}
	cE = iE
aP:
	if cE != 0 {
		goto aQ
	}
fV:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rg = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if rg != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aR:
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	q9 = Fn2391(m, q8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	c = iw
	goto d
by:
	m.StepsLeft = b - 1
	it = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = it
	if it != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8675
	m.StepsLeft = b - 1
	q5 = Fn13981(m, l0, l1, 3)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = iu
	if q5 == iu {
		goto fW
	}
	iv = 1
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q7&2 == 0 {
		c = iv
		goto d
	}
	iw = iv
	goto aR
bJ:
	m.StepsLeft = b - 1
	iq = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = iq
	if iq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8674
	m.StepsLeft = b - 1
	q1 = Fn13981(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ir
	if q1 == ir {
		goto fX
	}
	is = 1
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q3&2 != 0 {
		iw = is
		goto aR
	}
	c = is
	goto d
bm:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	goto c
bw:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qE)
	cp = qD + h7<<2 - 4
	cq = h7
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(cs != 113)|base.B2i32(cr != 2) == 0 {
		goto aS
	}
	if base.B2i32(197 < uint32(cs))|base.B2i32(7 < uint32(cr)) == 0 {
		goto fZ
	}
	ih = 0
f0:
	if base.B2i32(ih != 0) == 0 {
		goto I
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cy != 145 {
		goto f1
	}
	qS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qS != 2 {
		goto i
	}
I:
	cp = cp - 4
	cq = cq - 1
	goto fY
bo:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(hT)))
	ci = 1 - hU
	cj = qu + hU<<2 - 4
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci == 1 {
		goto f3
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	qv = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if 181 == qv {
		goto f4
	}
f5:
	ci = ci + 1
	cj = cj - 4
	goto f2
bx:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	qn = *(*int32)(unsafe.Add(a, uint32(hL)))
	cf = qn + hM<<2 - 4
	hN = hM + 1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = 0
	hP = hN - 1
	if hP == hO {
		ch = hO
		goto aT
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if base.B2i32(145 == hR)&base.B2i32(hQ == 2) != 0 {
		ch = cg
		goto aT
	}
	hS = 0
	m.StepsLeft = b - 1
	qo = Fn13960(m, hR, hQ, 32)
	a = m.M
	b = m.StepsLeft
	if qo == hS {
		cf = cf - 4
		hN = hP
		goto f6
	}
	ch = hS
aT:
	if ch != 0 {
		goto f7
	}
f8:
	m.StepsLeft = b - 1
	qq = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if qq == 0 {
		goto f9
	}
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = qt
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8673
	goto c
bq:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+8))
	qb = *(*int32)(unsafe.Add(a, uint32(hC)))
	cc = qb + hD<<2 - 4
	hE = hD + 1
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	hG = hE - 1
	if hG == hF {
		ce = hF
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	hH = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if base.B2i32(145 == hI)&base.B2i32(hH == 2) != 0 {
		ce = cd
		goto aU
	}
	hJ = 0
	m.StepsLeft = b - 1
	qc = Fn13960(m, hI, hH, 32)
	a = m.M
	b = m.StepsLeft
	if qc == hJ {
		cc = cc - 4
		hE = hG
		goto ga
	}
	ce = hJ
aU:
	if ce != 0 {
		goto gb
	}
gc:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(hK)))
	qf = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	qg = *(*int32)(unsafe.Add(a, uint32(qe+qf<<2-4)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	if uint32(qh-91) <= 5 {
		goto gd
	}
ge:
	m.StepsLeft = b - 1
	ql = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bh:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(hu)))
	b9 = p6 + hv<<2 - 4
	hw = hv + 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = 0
	hy = hw - 1
	if hy == hx {
		cb = hx
		goto aV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	hz = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if base.B2i32(145 == hA)&base.B2i32(hz == 2) != 0 {
		cb = ca
		goto aV
	}
	hB = 0
	m.StepsLeft = b - 1
	p7 = Fn13960(m, hA, hz, 32)
	a = m.M
	b = m.StepsLeft
	if p7 == hB {
		b9 = b9 - 4
		hw = hy
		goto gf
	}
	cb = hB
aV:
	if cb != 0 {
		goto gg
	}
gh:
	m.StepsLeft = b - 1
	p9 = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if p9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bc:
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+8))
	if pZ != 0 {
		goto gi
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	ay = hl
	b8 = hl
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == hn {
		goto o
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(hm)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2+b8)))
	K = *(*int32)(unsafe.Add(a, uint32(p3)+4))
	ho = K - 142
	if int32(1)<<(uint(ho)%32)&61451 != 0 {
		goto gk
	}
	hp = 0
gl:
	if hp != 0 {
		goto o
	}
	hq = K - 179
	if int32(1)<<(uint(hq)%32)&1251 != 0 {
		goto gm
	}
	hr = 0
gn:
	if hr != 0 {
		goto o
	}
	hs = K - 31
	if int32(1)<<(uint(hs)%32)&4202497 != 0 {
		goto gp
	}
	ht = 0
gq:
	if base.B2i32(K == 101)|base.B2i32(K == 113)|ht != 0 {
		goto o
	}
	ay = ay + 1
	b8 = b8 + 4
	goto gj
bp:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	J = 1
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if uint32(pL) < 2 {
		c = J
		goto d
	}
	pM = *(*int32)(unsafe.Add(a, uint32(hh)))
	b3 = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	if b3 == 0 {
		c = J
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if pN != 31 {
		c = J
		goto d
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if pO == 0 {
		c = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn13775(m, b3)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	if pQ != 0 {
		goto gr
	}
	hj = 0
gs:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pU = *(*int32)(unsafe.Add(a, uint32(b4)))
	hk = b4
	b5 = pT
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(hk)+8)) = b5 - 1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(pU+b7<<2)))
	if pV != hj {
		hk = b6
		b5 = b7
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b7 + 1
gu:
	m.StepsLeft = b - 1
	pW = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 0 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	c = J
	goto d
bk:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	I = 1
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pB = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	if uint32(pB) < 2 {
		c = I
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(hc)))
	ax = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	if ax == 0 {
		c = I
		goto d
	}
	pD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if pD != 31 {
		c = I
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(hd)))
	b0 = 1 - he
	b1 = pE + he<<2 - 4
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 1 {
		goto gx
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	pF = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if 181 == pF {
		goto gy
	}
gz:
	b0 = b0 + 1
	b1 = b1 - 4
	goto gw
bs:
	g6 = 0
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, g6)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	g7 = 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pr = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(g8)))
	bW = 0
	bX = ps
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW != pr {
		goto gB
	}
	g9 = 0
gC:
	if g9 != 0 {
		c = g7
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pv = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	if pv != 0 {
		goto gD
	}
	bZ = g6
gE:
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	m.StepsLeft = b - 1
	hb = Fn13985(m, l0, bZ, l1, py)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hb
	if hb != 0 {
		goto b
	}
	c = g7
	goto d
bf:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 19)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto c
be:
	m.StepsLeft = b - 1
	pn = Fn13989(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if pn != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bd:
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o6 != 0 {
		goto gF
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+88))
	m.StepsLeft = b - 1
	pe = Fn13809(m, l1, d, pd)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	bV = pe
gG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bV
	if bV != 0 {
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if pg == 0 {
		goto gH
	}
	m.StepsLeft = b - 1
	pk = Fn13962(m, l0, d)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if pm == 0 {
		goto c
	}
	goto b
gF:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 2)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+88))
	m.StepsLeft = b - 1
	pa = Fn13810(m, l1, d, o9)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	bV = pa
	goto gG
gH:
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+88))
	m.StepsLeft = b - 1
	Fn2622(m, d, pi)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto c
gB:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	pt = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if pt == 181 {
		goto gI
	}
gJ:
	bW = bW + 1
	bX = bX + 4
	goto gA
gI:
	pu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if pu == 2 {
		g9 = bY
		goto gC
	}
	goto gJ
gD:
	pw = *(*int32)(unsafe.Add(a, uint32(ha)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	bZ = px
	goto gE
gK:
	if hf != 0 {
		c = I
		goto d
	}
	pH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(pH)
	pI = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.StepsLeft = b - 1
	hg = Fn13985(m, l0, ax, l1, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hg
	if hg != 0 {
		goto b
	}
	c = I
	goto d
aW:
	goto gK
gL:
	hf = b2
	goto aW
gx:
	hf = 0
	goto aW
gy:
	pG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if pG == 2 {
		goto gL
	}
	goto gz
gr:
	pR = *(*int32)(unsafe.Add(a, uint32(hi)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	hj = pS
	goto gs
gv:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gi:
	m.StepsLeft = b - 1
	p0 = Fn13952(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	c = p0
	goto d
gM:
	if base.B2i32(uint32(ay) < uint32(hn)) == 0 {
		goto gN
	}
gO:
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p5)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
o:
	goto gM
gk:
	hp = base.B2i32(uint32(ho) <= 15)
	goto gl
gm:
	hr = base.B2i32(uint32(hq) <= 10)
	goto gn
gp:
	ht = base.B2i32(uint32(hs) <= 22)
	goto gq
gN:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 20)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto gO
gg:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto gh
gb:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto gc
gd:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qk = Fn2391(m, qj)
	a = m.M
	b = m.StepsLeft
	goto ge
f7:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto f8
f9:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
gP:
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hV = 0
	if cl|base.B2i32(qx == hV) == hV {
		goto gQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	qz = *(*int32)(unsafe.Add(a, uint32(hW)))
	cm = qz + hX<<2 - 4
	hY = hX + 1
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = 0
	h0 = hY - 1
	if h0 == hZ {
		co = hZ
		goto aX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	h1 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if base.B2i32(145 == h2)&base.B2i32(h1 == 2) != 0 {
		co = cn
		goto aX
	}
	h3 = 0
	m.StepsLeft = b - 1
	qA = Fn13960(m, h2, h1, 32)
	a = m.M
	b = m.StepsLeft
	if qA == h3 {
		cm = cm - 4
		hY = h0
		goto gR
	}
	co = h3
aX:
	if co != 0 {
		goto gS
	}
gT:
	m.StepsLeft = b - 1
	h4 = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if h4 == 0 {
		goto gU
	}
	h5 = 1
	if cl != 0 {
		c = h5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h4
	c = h5
	goto d
aY:
	goto gP
gV:
	cl = ck
	goto aY
f3:
	cl = 0
	goto aY
f4:
	qw = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	if qw == 2 {
		goto gV
	}
	goto f5
gQ:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto c
gS:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
i:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(ii)))
	cz = qU + ij<<2 - 4
	ik = ij + 1
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 0
	im = ik - 1
	if im == il {
		cB = il
		goto aZ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	in = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	io = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if base.B2i32(145 == io)&base.B2i32(in == 2) != 0 {
		cB = cA
		goto aZ
	}
	ip = 0
	m.StepsLeft = b - 1
	qV = Fn13960(m, io, in, 32)
	a = m.M
	b = m.StepsLeft
	if qV == ip {
		cz = cz - 4
		ik = im
		goto gW
	}
	cB = ip
aZ:
	if cB != 0 {
		goto gX
	}
gY:
	m.StepsLeft = b - 1
	qX = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if qX != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	if h9 == 0 {
		goto J
	}
	qF = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(qF+h9<<2-4)))
	L = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	ib = L - 142
	if int32(1)<<(uint(ib)%32)&61451 != 0 {
		goto gZ
	}
	ic = 0
g0:
	if base.B2i32(ic|(base.B2i32(L == 44)|base.B2i32(L == 113)) == 0)&base.B2i32(L != 53) != 0 {
		goto J
	}
	if 113 == L {
		goto g1
	}
g2:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aS
g3:
	id = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+8))
	if ie != 0 {
		goto g4
	}
	ct = 0
g5:
	qJ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if qJ == 113 {
		goto g6
	}
g7:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
g8:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qM = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = cu
	az = qM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		goto g9
	}
ha:
	goto i
J:
	goto g3
gZ:
	ic = base.B2i32(uint32(ib) <= 15)
	goto g0
g1:
	qG = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if qG == 2 {
		goto J
	}
	goto g2
g4:
	qH = *(*int32)(unsafe.Add(a, uint32(id)))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+ie<<2-4)))
	ct = qI
	goto g5
g6:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	if qK == 2 {
		goto g8
	}
	goto g7
g9:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = az - 1
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(qN+cx<<2)))
	qO = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	if qO != 113 {
		cv = cw
		az = cx
		goto a0
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if qP != 2 {
		cv = cw
		az = cx
		goto a0
	}
	goto ha
fZ:
	qQ = *(*int32)(unsafe.Add(a, uint32(cs<<5+57391904+cr<<2)))
	ih = qQ & 2
	goto f0
hb:
	qT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qT == 2 {
		goto I
	}
	goto i
f1:
	if cy == 51 {
		goto hb
	}
	if cy != 9 {
		goto i
	}
	qR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if qR == 2 {
		goto I
	}
	goto i
gX:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	goto gY
fX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fW:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	if iG == 0 {
		goto K
	}
	rd = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(rd+iG<<2-4)))
	N = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	iI = N - 142
	if int32(1)<<(uint(iI)%32)&61451 != 0 {
		goto hc
	}
	iJ = 0
hd:
	if base.B2i32(iJ|(base.B2i32(N == 44)|base.B2i32(N == 113)) == 0)&base.B2i32(N != 53) != 0 {
		goto K
	}
	if 157 == N {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aQ
K:
	goto fV
hc:
	iJ = base.B2i32(uint32(iI) <= 15)
	goto hd
he:
	re = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if re == 2 {
		goto K
	}
	goto hf
fN:
	iS = 0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+8))
	if iU == 0 {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(rk+iU<<2-4)))
	O = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	iW = O - 142
	if int32(1)<<(uint(iW)%32)&61451 != 0 {
		goto hh
	}
	iX = 0
hi:
	if base.B2i32(iX|(base.B2i32(O == 44)|base.B2i32(O == 113)) == 0)&base.B2i32(O != 53) != 0 {
		goto L
	}
	if iS == O {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hg
L:
	goto fO
hh:
	iX = base.B2i32(uint32(iW) <= 15)
	goto hi
hj:
	rl = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	if rl == iS {
		goto L
	}
	goto hk
fP:
	rm = *(*int32)(unsafe.Add(a, uint32(iY)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm+iZ<<2-4)))
	cI = rn
	goto fQ
fR:
	rp = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if rp == 2 {
		goto fT
	}
	goto fS
fJ:
	i8 = 0
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+8))
	if ja == 0 {
		goto M
	}
	rv = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(rv+ja<<2-4)))
	P = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	jc = P - 142
	if int32(1)<<(uint(jc)%32)&61451 != 0 {
		goto hm
	}
	jd = 0
hn:
	if base.B2i32(jd|(base.B2i32(P == 44)|base.B2i32(P == 113)) == 0)&base.B2i32(P != 53) != 0 {
		goto M
	}
	if i8 == P {
		goto ho
	}
hp:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto hl
hq:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(je)))
	cM = rx + jf<<2 - 4
	jg = jf + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = 0
	ji = jg - 1
	if ji == jh {
		cO = jh
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	jj = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if jj&-2 == 142 {
		goto hs
	}
ht:
	jk = 0
	m.StepsLeft = b - 1
	rz = Fn13960(m, jj, 2, 8)
	a = m.M
	b = m.StepsLeft
	if rz == jk {
		cM = cM - 4
		jg = ji
		goto hr
	}
	cO = jk
a1:
	if cO == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 41)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto H
M:
	goto hq
hm:
	jd = base.B2i32(uint32(jc) <= 15)
	goto hn
ho:
	rw = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	if rw == i8 {
		goto M
	}
	goto hp
hs:
	ry = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if ry == 2 {
		cO = cN
		goto a1
	}
	goto ht
fK:
	rB = *(*int32)(unsafe.Add(a, uint32(jl)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB+jm<<2-4)))
	cP = rC
	goto fL
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	if jx == 0 {
		goto N
	}
	rM = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(rM+jx<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	jz = Q - 142
	if int32(1)<<(uint(jz)%32)&61451 != 0 {
		goto hu
	}
	jA = 0
hv:
	if base.B2i32(jA|(base.B2i32(Q == 44)|base.B2i32(Q == 113)) == 0)&base.B2i32(Q != 53) != 0 {
		goto N
	}
	if 142 == Q {
		goto hw
	}
hx:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto aM
hy:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(jB)))
	cT = rO + jC<<2 - 4
	jD = jC + 1
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = 0
	jF = jD - 1
	if jF == jE {
		cV = jE
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	jG = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if base.B2i32(143 == jH)&base.B2i32(jG == 2) != 0 {
		cV = cU
		goto a2
	}
	jI = 0
	m.StepsLeft = b - 1
	rP = Fn13960(m, jH, jG, 8)
	a = m.M
	b = m.StepsLeft
	if rP == jI {
		cT = cT - 4
		jD = jF
		goto hz
	}
	cV = jI
a2:
	if cV == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 40)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto G
N:
	goto hy
hu:
	jA = base.B2i32(uint32(jz) <= 15)
	goto hv
hw:
	rN = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	if rN == 2 {
		goto N
	}
	goto hx
fG:
	rR = *(*int32)(unsafe.Add(a, uint32(jJ)))
	rS = *(*int32)(unsafe.Add(a, uint32(rR+jK<<2-4)))
	cW = rS
	goto fH
F:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(jM)))
	cY = r3 + jN<<2 - 4
	jO = jN + 1
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = 0
	jQ = jO - 1
	if jQ == jP {
		aA = jP
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	jR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if base.B2i32(164 == jS)&base.B2i32(jR == 2) != 0 {
		aA = cZ
		goto a3
	}
	jT = 0
	m.StepsLeft = b - 1
	r4 = Fn13960(m, jS, jR, 8)
	a = m.M
	b = m.StepsLeft
	if r4 == jT {
		cY = cY - 4
		jO = jQ
		goto hA
	}
	aA = jT
a3:
	if aA != 0 {
		goto hB
	}
	m.StepsLeft = b - 1
	jX = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = jX
	if jX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	sa = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if sa == 0 {
		goto hC
	}
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sc)
	goto c
hB:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r6 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	jU = c0
	c1 = r6
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c1 == 0 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = c1 - 1
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7+jW<<2)))
	if r8 != aA {
		jU = jV
		c1 = jW
		goto hD
	}
hE:
	c = 1
	goto d
hC:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
bO:
	m.StepsLeft = b - 1
	si = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	if si != 0 {
		jZ = 1
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bR
fD:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto fE
fB:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ft:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	goto fu
D:
	m.StepsLeft = b - 1
	sR = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR == 0 {
		goto hF
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	sU = Fn2391(m, sT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(sW)
	goto c
hG:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	sN = *(*int32)(unsafe.Add(a, uint32(kv)))
	db = sN + kw<<2 - 4
	kx = kw + 1
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = 0
	kz = kx - 1
	if kz == ky {
		dd = ky
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	kA = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if kA&-2 == 142 {
		goto hI
	}
hJ:
	kB = 0
	m.StepsLeft = b - 1
	sP = Fn13960(m, kA, 2, 8)
	a = m.M
	b = m.StepsLeft
	if sP == kB {
		db = db - 4
		kx = kz
		goto hH
	}
	dd = kB
a4:
	if dd == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 39)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto D
E:
	goto hG
fx:
	ku = base.B2i32(uint32(kt) <= 15)
	goto fy
fz:
	sM = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if sM == kp {
		goto E
	}
	goto fA
hI:
	sO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if sO == 2 {
		dd = dc
		goto a4
	}
	goto hJ
hF:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
fr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
C:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+8))
	s5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	df = s5 + kD<<2 - 4
	kE = kD + 1
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = 0
	kG = kE - 1
	if kG == kF {
		aB = kF
		goto a5
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	kH = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if base.B2i32(164 == kI)&base.B2i32(kH == 2) != 0 {
		aB = dg
		goto a5
	}
	kJ = 0
	m.StepsLeft = b - 1
	s6 = Fn13960(m, kI, kH, 8)
	a = m.M
	b = m.StepsLeft
	if s6 == kJ {
		df = df - 4
		kE = kG
		goto hK
	}
	aB = kJ
a5:
	if aB != 0 {
		goto hL
	}
hM:
	m.StepsLeft = b - 1
	kN = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = kN
	if kN != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kO = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	if kO == 0 {
		goto hN
	}
	td = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	te = Fn2391(m, td)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13956(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kP = Fn13748(m, kO, 8694019, 4)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	if kP != 0 {
		goto hO
	}
	tk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tk)
	goto c
hL:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 36)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	s9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	kK = dh
	di = s8
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di == 0 {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(kK)+8)) = di - 1
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	ta = *(*int32)(unsafe.Add(a, uint32(s9+kM<<2)))
	if ta != aB {
		kK = kL
		di = kM
		goto hP
	}
hQ:
	goto hM
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
hO:
	dj = *(*int32)(unsafe.Add(a, uint32(kP)+60))
	if dj == 0 {
		goto a6
	}
	th = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if th != 6 {
		goto a6
	}
	ti = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = ti
	dl = 8606950
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	kQ = 0
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if base.B2i32(dm == kQ)|base.B2i32(dm != kR) == kQ {
		goto hS
	}
	if dm == kR {
		goto c
	}
a6:
	tj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(tj)
	goto c
hS:
	kS = 1
	dk = dk + kS
	dl = dl + kS
	goto hR
ac:
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ts == 0 {
		goto hT
	}
hU:
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(tt)+8)) = 0
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(tu)+144)) = 3
	kU = 1
	goto ct
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto ac
hT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto hU
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
cm:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 26)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13998(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if tO != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	le = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = le
	if le != 0 {
		goto b
	}
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
t:
	if S != 0 {
		goto hV
	}
hW:
	m.StepsLeft = b - 1
	lB = Fn13931(m, l0)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = lB
	if lB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	lC = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if lC == 0 {
		goto hX
	}
	m.StepsLeft = b - 1
	Fn13932(m, l0, lC)
	a = m.M
	b = m.StepsLeft
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	goto c
hY:
	S = aC
	goto t
ci:
	tX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if tX == 2 {
		goto hY
	}
	goto cj
hV:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 27)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13998(m, l0, l1, l0+60)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t0 != 0 {
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(ll)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dw = 0
	ln = dv + 1
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = ln - 1
	if lo == 0 {
		goto h0
	}
	lp = 4
	dx = dw - lp
	t1 = *(*int32)(unsafe.Add(a, uint32(dw+(lm+dv<<2)-lp)))
	if t1 != S {
		dw = dx
		ln = lo
		goto hZ
	}
	lq = -4 - dx
	if lq != 0 {
		goto h1
	}
h2:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	*(*int32)(unsafe.Add(a, uint32(ls)+8)) = t2 - 1
h0:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	dz = 0
	lv = dy + 1
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = lv - 1
	if lw == 0 {
		goto h4
	}
	lx = 4
	dA = dz - lx
	t3 = *(*int32)(unsafe.Add(a, uint32(dz+(lu+dy<<2)-lx)))
	if t3 != S {
		dz = dA
		lv = lw
		goto h3
	}
	ly = -4 - dA
	if ly != 0 {
		goto h5
	}
h6:
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	*(*int32)(unsafe.Add(a, uint32(lA)+8)) = t4 - 1
h4:
	goto hW
h1:
	lr = lm + dv<<2 + dx
	base.MemoryCopy(m, lr, lr+4, lq)
	goto h2
h5:
	lz = lu + dy<<2 + dA
	base.MemoryCopy(m, lz, lz+4, ly)
	goto h6
hX:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ce:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	lL = 0
h7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	if lN == 0 {
		goto O
	}
	ub = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(ub+lN<<2-4)))
	T = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	lP = T - 142
	if int32(1)<<(uint(lP)%32)&61451 != 0 {
		goto h8
	}
	lQ = 0
h9:
	if base.B2i32(lQ|(base.B2i32(T == 44)|base.B2i32(T == 113)) == 0)&base.B2i32(T != 53) != 0 {
		goto O
	}
	if lL == T {
		goto ia
	}
ib:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto h7
ic:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	ue = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = dE
	aD = ud
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		goto id
	}
ie:
	goto cf
O:
	goto ic
h8:
	lQ = base.B2i32(uint32(lP) <= 15)
	goto h9
ia:
	uc = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	if uc == lL {
		goto O
	}
	goto ib
id:
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = aD - 1
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(ue+dH<<2)))
	uf = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if uf != 33 {
		dF = dG
		aD = dH
		goto a7
	}
	ug = *(*int32)(unsafe.Add(a, uint32(lR)+12))
	if ug != 2 {
		dF = dG
		aD = dH
		goto a7
	}
	goto ie
cg:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ca:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
h:
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(ml)))
	dU = uO + mm<<2 - 4
	mn = mm + 1
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mo = 0
	mp = mn - 1
	if mp == mo {
		dW = mo
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	mq = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if base.B2i32(145 == mr)&base.B2i32(mq == 2) != 0 {
		dW = dV
		goto a8
	}
	ms = 0
	m.StepsLeft = b - 1
	uP = Fn13960(m, mr, mq, 32)
	a = m.M
	b = m.StepsLeft
	if uP == ms {
		dU = dU - 4
		mn = mp
		goto ig
	}
	dW = ms
a8:
	if dW != 0 {
		goto ih
	}
ii:
	m.StepsLeft = b - 1
	uR = Fn13937(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	if uR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto b
ij:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	uK = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	uL = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = dQ
	aF = uK
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != 0 {
		goto ik
	}
il:
	goto h
P:
	goto ij
W:
	if base.B2i32(197 < uint32(U))|base.B2i32(7 < uint32(aE)) == 0 {
		goto im
	}
	mj = 0
in:
	if base.B2i32(mj != 0) == 0 {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dP != 145 {
		goto io
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uJ != 2 {
		goto h
	}
Q:
	dL = dL - 4
	dM = dM - 1
	goto b2
p:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	goto P
b3:
	if base.B2i32(U != 44)|base.B2i32(aE != 2) != 0 {
		goto W
	}
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if l6 == 0 {
		goto R
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ut+l6<<2-4)))
	V = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	l8 = V - 142
	if int32(1)<<(uint(l8)%32)&61451 != 0 {
		goto iq
	}
	l9 = 0
ir:
	if base.B2i32(l9|(base.B2i32(V == 44)|base.B2i32(V == 113)) == 0)&base.B2i32(V != 53) != 0 {
		goto R
	}
	if 44 == V {
		goto is
	}
it:
	m.StepsLeft = b - 1
	Fn13939(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ip
iu:
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+8))
	if mb != 0 {
		goto iv
	}
	dN = 0
iw:
	ux = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if ux != 44 {
		goto p
	}
	uy = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	if uy != 2 {
		goto p
	}
	goto P
R:
	goto iu
iq:
	l9 = base.B2i32(uint32(l8) <= 15)
	goto ir
is:
	uu = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uu == 2 {
		goto R
	}
	goto it
iv:
	uv = *(*int32)(unsafe.Add(a, uint32(ma)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+mb<<2-4)))
	dN = uw
	goto iw
ix:
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	if mi != 0 {
		goto iy
	}
	dO = 0
iz:
	uD = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if uD != 53 {
		goto p
	}
	uE = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if uE == 2 {
		goto P
	}
	goto p
s:
	goto ix
b5:
	mg = base.B2i32(uint32(mf) <= 15)
	goto b6
b7:
	uA = *(*int32)(unsafe.Add(a, uint32(me)+12))
	if uA == 2 {
		goto s
	}
	goto b8
iy:
	uB = *(*int32)(unsafe.Add(a, uint32(mh)))
	uC = *(*int32)(unsafe.Add(a, uint32(uB+mi<<2-4)))
	dO = uC
	goto iz
im:
	uG = *(*int32)(unsafe.Add(a, uint32(U<<5+57391904+aE<<2)))
	mj = uG & 2
	goto in
io:
	if dP != 51 {
		goto iA
	}
	uI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uI != 2 {
		goto h
	}
	goto Q
iA:
	if dP != 9 {
		goto h
	}
	uH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uH != 2 {
		goto h
	}
	goto Q
ik:
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aF - 1
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(uL+dT<<2)))
	uM = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if uM != U {
		dR = dS
		aF = dT
		goto a9
	}
	uN = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	if uN != 2 {
		dR = dS
		aF = dT
		goto a9
	}
	goto il
ih:
	m.StepsLeft = b - 1
	Fn13997(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto ii
iB:
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	if mJ != 0 {
		goto iC
	}
	d0 = q
iD:
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	u2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if mK == u2 {
		goto iE
	}
iF:
	m.StepsLeft = b - 1
	Fn13978(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	mL = u5
iG:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u6 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	u7 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = d1
	aG = u6
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 0 {
		goto iH
	}
iI:
	c = 1
	goto d
r:
	goto iB
bX:
	mH = base.B2i32(uint32(mG) <= 15)
	goto bY
bZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if uZ == mC {
		goto r
	}
	goto b0
iC:
	u0 = *(*int32)(unsafe.Add(a, uint32(mI)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0+mJ<<2-4)))
	d0 = u1
	goto iD
iE:
	u3 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	if u3 == 2 {
		mL = mK
		goto iG
	}
	goto iF
iH:
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = aG - 1
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(u7+d4<<2)))
	u8 = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	if u8 != mL {
		d2 = d3
		aG = d4
		goto ba
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	if u9 != 2 {
		d2 = d3
		aG = d4
		goto ba
	}
	goto iI
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bU
}
