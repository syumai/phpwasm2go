//go:build !arm64 && !amd64

package p26

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p20"
	"unsafe"
)

func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mR, p, mS, mT, mU, aM, mV, do, mW, mX, f7, aN, mY, dp, mZ, m0 int32
	var m1, m2, m3, dq, f8, m4, f9, ga, aO, m5, dr, m6, m7, m8, m9, na int32
	var gb, d, gc, nb, bC, gd, nc, ge, nd, gf, gg, ne, nf, ng, gh, nh int32
	var ds, gi, dt, du, dv, ni, gj, gk, dw, gl, gm, nj, nk, gn, gp, nl int32
	var nm, nn, dx, gq, no, aj, I, bD, gr, bE, np, gs, nq, nr, gt, dy int32
	var gu, dz, gv, dA, gw, dB, gx, dC, gy, dD, gz, ns, gA, nt, gB, nu int32
	var gC, dE, nv, bF, gD, nw, gE, nx, gF, gG, ny, nz, nA, nB, nC, gH int32
	var nD, gI, nE, gJ, dF, nF, bG, gK, nG, gL, nH, gM, gN, nI, nJ, nK int32
	var nL, nM, nN, aP, nO, nP, nQ, nR, nS, nT, aQ, gO, nU, dG, nV, nW int32
	var nX, nY, nZ, n0, J, c, K, Q, w, n1, n2, n3, dH, n4, L, ak int32
	var gP, gQ, dI, gR, n5, n6, n7, dJ, gS, dK, dL, gT, n8, gU, bH, n9 int32
	var oa, gV, ob, gW, oc, od, gX, gY, gZ, oe, g0, dM, of, bI, g1, og int32
	var g2, oh, g3, g4, oi, oj, ok, ol, om, on, e, oo, aR, g5, dN, g6 int32
	var ae, ad, aq, g7, g8, g9, op, oq, ha, or, os, ot, ou, ov, ow, hb int32
	var ox, oy, oz, aS, hc, dO, hd, dP, bJ, dQ, oA, dR, bK, dS, he, hf int32
	var hg, hh, hi, hj, oB, hk, hl, hm, hn, dT, ho, oC, oD, hp, hq, oE int32
	var oF, oG, hr, dU, dV, hs, oH, ht, bL, hu, dW, dX, hv, oI, hw, bM int32
	var hx, dY, dZ, hy, oJ, hz, bN, oK, hA, d0, hB, hC, oL, d1, d2, d3 int32
	var hD, oM, hE, aT, oN, aU, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, hF, pa, R, hG int32
	var bO, hH, hI, pb, d4, d5, d6, hJ, pc, hK, aV, d7, d8, d9, hL, pd int32
	var hM, aW, hN, hO, pe, pf, hP, hQ, pg, hR, ph, bP, bQ, pi, pj, pk int32
	var pl, pm, bR, hS, pn, hT, hU, hV, po, pp, pq, bS, hW, hX, hY, pr int32
	var hZ, ea, eb, ec, h0, ps, h1, aX, pt, S, pu, pv, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, h2 int32
	var pP, T, bT, ed, ee, h3, pQ, h4, aY, h5, h6, pR, bU, ef, eg, h7 int32
	var pS, h8, aZ, h9, pT, bV, bW, pU, pV, pW, pX, pY, bX, ia, pZ, ib int32
	var ic, id, p0, p1, bY, ie, ig, ih, p2, ii, bZ, p3, ij, p4, ik, p5 int32
	var il, eh, p6, b0, im, p7, in, p8, io, ip, p9, qa, qb, qc, qd, a0 int32
	var qe, g, U, qf, qg, qh, iq, qi, qj, ir, is, it, iu, iv, qk, ql int32
	var qm, qn, qo, qp, qq, qr, o, qs, qt, qu, qv, iw, ei, ej, ix, qw int32
	var iy, b1, b2, qx, qy, iz, ek, qz, iA, iB, el, em, iC, qA, iD, b3 int32
	var b4, qB, iE, qC, a1, iF, en, eo, iG, qD, iH, b5, qE, ep, iI, iJ int32
	var qF, eq, iK, er, es, iL, qG, iM, b6, b7, qH, qI, iN, et, iO, qJ int32
	var b8, qK, b9, iP, iQ, N, ca, s, iR, iS, a2, V, qL, iT, qM, qN int32
	var qO, qP, qQ, iU, qR, qS, iV, iW, iX, iY, cb, qT, cc, qU, qV, qW int32
	var eu, qX, ev, qY, ew, iZ, qZ, q0, i0, ex, i1, i2, cd, i3, q1, q2 int32
	var q3, q4, i4, q5, a3, a4, ce, q6, cf, i5, i6, W, i7, q7, q8, q9 int32
	var i8, ra, ey, rb, ez, i9, eA, a5, eB, eC, ja, rc, eD, rd, jb, eE int32
	var jc, cg, jd, eF, ch, re, je, jf, rf, rg, rh, ri, rj, jg, jh, rk int32
	var eG, ji, af, rl, rm, eH, jj, eI, eJ, eK, ci, jk, eL, eM, jl, jm int32
	var cj, a6, aa, ck, ar, jn, eN, eO, rn, ro, jo, rp, jp, jq, jr, js int32
	var jt, eP, eQ, rq, rr, ju, rs, jv, jw, jx, jy, jz, eR, eS, rt, ru int32
	var jA, rv, jB, jC, jD, jE, jF, rw, rx, jG, eT, eU, ry, rz, jH, rA int32
	var jI, jJ, jK, jL, jM, cl, cm, jN, cn, jO, jP, rB, jQ, rC, jR, rD int32
	var rE, al, rF, rG, rH, jS, rI, rJ, jT, jU, rK, rL, rM, rN, rO, rP int32
	var co, rQ, rR, rS, rT, rU, cp, jV, jW, jX, rV, jY, rW, jZ, eV, j0 int32
	var rX, rY, rZ, am, an, eW, j1, j2, r0, r1, j3, cq, r2, j4, a7, r3 int32
	var j5, eX, r4, r5, eY, r6, r7, r8, j6, j7, j8, cr, j9, r9, sa, ab int32
	var cs, sb, ka, sc, kb, kc, sd, kd, se, ct, sf, sg, sh, si, cu, ke int32
	var sj, kf, sk, kg, kh, sl, sm, cv, ki, kj, kk, sn, kl, km, so, eZ int32
	var sp, sq, kn, sr, cw, cx, ss, st, su, sv, sw, cy, ko, sx, kp, sy int32
	var kq, kr, sz, sA, cz, ks, kt, ku, sB, kv, sC, sD, sE, e0, kw, e1 int32
	var e2, kx, sF, ky, cA, sG, sH, kz, sI, kA, sJ, sK, cB, sL, kB, sM int32
	var sN, cC, kC, sO, cD, sP, sQ, sR, a8, x, e3, e4, t, y, a9, e5 int32
	var e6, e7, ba, kD, bb, sS, e8, sT, e9, bc, bd, cE, be, f, k, l int32
	var bf, q, cF, j, sU, sV, fa, kE, sW, kF, fb, fc, fd, fe, as, bg int32
	var O, P, h, i, cG, bh, sX, ff, kG, kH, kI, r, kJ, fg, kK, kL int32
	var kM, kN, kO, kP, kQ, kR, sY, sZ, kS, fh, ao, s0, cH, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, k1, fi, k2, s1, s2, fj, s3, s4, s5, s6, s7 int32
	var s8, s9, ta, k3, tb, k4, k5, fk, k6, fl, cI, bi, k7, k8, k9, la int32
	var lb, cJ, fm, bj, bk, bl, lc, cK, cL, fn, ld, at, le, tc, td, lf int32
	var lg, lh, li, te, cM, lj, cN, lk, fo, fp, ll, lm, ln, lo, lp, lq int32
	var lr, fq, cO, ls, tf, lt, tg, cP, cQ, fr, cR, cS, au, cT, th, cU int32
	var fs, ti, lu, ft, bm, cV, lv, tj, tk, lw, tl, fu, tm, fv, fw, bn int32
	var lx, ly, lz, ac, lA, lB, z, A, v, B, C, D, E, F, G, H int32
	var cW, fx, fy, cX, cY, cZ, c0, c1, c2, c3, tn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var c4, c5, ag, c6, fz, fA, by, aG, ah, X, ai, aH, c7, c8, fB, fC int32
	var c9, da, to, aI, bz, tp, lC, lD, fD, lE, bA, tq, fE, fF, lF, tr int32
	var lG, ts, lH, fG, fH, tt, lI, lJ, lK, fI, lL, lM, lN, lO, tu, tv int32
	var tw, lP, lQ, lR, tx, db, ty, lS, tz, tA, aJ, fJ, tB, tC, dc, tD int32
	var fK, lT, lU, lV, lW, tE, fL, dd, fM, fN, fO, fP, fQ, fR, lX, fS int32
	var lY, tF, lZ, l3, l4, l5, l6, fT, l7, l8, l9, ma, mb, mc, md, me int32
	var mf, de, mg, fU, mh, fV, mi, fW, mj, fX, mk, fY, ml, fZ, mm, tG int32
	var tH, mn, tI, tJ, mo, tK, mp, tL, mq, f0, tM, df, mr, tN, ms, tO int32
	var mt, mu, tP, tQ, tR, tS, tT, Y, u, Z, ap, dg, mv, tU, tV, aK int32
	var f1, tW, tX, dh, tY, f2, mw, mx, my, mz, tZ, mA, t0, bB, di, t1 int32
	var t2, t3, t4, t5, f3, n, f4, mB, t6, t7, t8, mC, mD, mE, t9, dj int32
	var dk, ua, ub, uc, ud, ue, dl, mF, uf, mG, mH, mI, ug, uh, ui, dm int32
	var mJ, mK, mL, uj, mM, mN, mO, uk, mP, mQ, ul, um, f5, dn, f6, un int32
	var uo, up, aL int32
	var uq, ur, us int64
	_, _, _, _, _, _, _, _, _ = nR, nY, ou, qp, qO, re, sU, tp, t3
	mR = m.G0
	p = mR - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 28
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 24
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 20
	m.StepsLeft = b - 1
	mT = Fn9651(m, mS, 8627635, p)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT == -1 {
		aL = p
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aM == 0 {
		goto a6
	}
	if l2 != 0 {
		goto a7
	}
	if aM < 0 {
		goto a8
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ga = 0
	if base.B2i32(f9 == ga)|base.B2i32(aM <= ga) != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	aO = Fn12685(m)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if aO == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	dr = Fn12344(m, aO, f9, aM, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if dr != 0 {
		goto a9
	}
ba:
	m.StepsLeft = b - 1
	Fn12351(m, aO)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
af:
	gb = 0
bb:
	d = gb
bc:
	if d == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 1794
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1795
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	if gc != 0 {
		goto be
	}
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bC != 0 {
		goto bg
	}
bh:
	if d == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	nd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nd == 0 {
		f5 = l1
		dn = d
		f6 = p
		goto ag
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if gf == 0 {
		goto ah
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
	if gg == 0 {
		goto ah
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32, int32))(m, ne, 24099000)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
ah:
	m.StepsLeft = b - 1
	Fn12337(m, d)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+52)))
	if nh&1 != 0 {
		goto ai
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gh)+16))
	gi = 8618184
	if base.B2i32(ds == gi)|0 != 0 {
		goto aj
	}
	if ds == 0 {
		goto bi
	}
	dt = ds
	du = gi
	dv = 3
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	gk = ni - gj
	if gk != 0 {
		gl = gk
		goto bk
	}
	if dv == 0 {
		goto aj
	}
	dw = 1
	if gj != 0 {
		dt = dt + dw
		du = du + dw
		dv = dv - dw
		goto bj
	}
aj:
	gl = 0
bk:
	gm = gl
bl:
	if gm != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn12333(m, d, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
ai:
	m.StepsLeft = b - 1
	Fn12678(m, d)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if gn == 0 {
		goto A
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if gp == 0 {
		goto A
	}
	nl = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nl != 0 {
		goto A
	}
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gp].(func(*base.Module, int32))(m, nm)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if no != 60 {
		goto ak
	}
	aj = dx
	I = gq
	bD = dx + 16
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if gr != 63 {
		goto bn
	}
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gH
	nD = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nD + gH
	gI = 0
	nE = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nE&524288 != 0 {
		goto bo
	}
	gJ = 10000000
bp:
	m.StepsLeft = b - 1
	dF = Fn12681(m, d, 24136724, gI, gI, gJ)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if nG == 62 {
		goto bq
	}
br:
	if dF == 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if gM == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+80))
	if gN == 0 {
		goto B
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if nI != 0 {
		goto B
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gN].(func(*base.Module, int32, int32))(m, nJ, dF)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
B:
	nL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, dF)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn12678(m, d)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+52)))
	if nO&64 != 0 {
		aQ = aP
		goto al
	}
	nP = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if 249 < nP-nQ {
		aQ = aP
		goto al
	}
	m.StepsLeft = b - 1
	nR = Fn12327(m, d)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aQ = nT
al:
	gO = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	if nU == 60 {
		aj = aQ
		I = gO
		bD = aQ + 16
		goto bm
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 7
	dG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+52)))
	if nV&64 != 0 {
		goto am
	}
	nW = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if 249 < nW-nX {
		goto am
	}
	m.StepsLeft = b - 1
	nY = Fn12327(m, d)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
am:
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if 1 < n0 {
		f3 = l1
		n = d
		f4 = p
		goto an
	}
	J = l1
	c = d
	K = p
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	n1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if uint32(n1) <= uint32(w) {
		f3 = J
		n = c
		f4 = K
		goto an
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if n2 != 0 {
		goto ao
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if n3 != 60 {
		goto ao
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	switch dH - 47 {
	case 0:
		goto bt
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto bu
	case 16:
		goto bv
	default:
	}
	if dH == 33 {
		goto bw
	}
bu:
	if uint32((dH|32-97)&255) <= 25 {
		goto bx
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if sD&67117056 != 0 {
		goto ap
	}
	sE = *(*int32)(unsafe.Add(a, _consts[1]))
	if sE == 0 {
		goto ap
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	kw = 8813045
	if e0 == kw {
		goto by
	}
	if e0 == 0 {
		goto bz
	}
	e1 = e0
	e2 = kw
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if kx != sF {
		goto bB
	}
	ky = 1
	if kx != 0 {
		e1 = e1 + ky
		e2 = e2 + ky
		goto bA
	}
	cA = 1
C:
	if cA != 0 {
		goto bC
	}
bD:
	m.StepsLeft = b - 1
	Fn12677(m, c, 8572650)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
ap:
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if kz == 0 {
		goto D
	}
	sI = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sI != 0 {
		goto D
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	if kA == 0 {
		goto D
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kA].(func(*base.Module, int32, int32, int32))(m, sJ, 8947905, 1)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
D:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sL = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = sL + kB
	sM = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	*(*int32)(unsafe.Add(a, uint32(cB)+32)) = sM + kB
	Y = J
	u = c
	Z = K
f:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if dg&64 != 0 {
		bB = ap
		di = dg
		goto E
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if mv-tU < 501 {
		bB = ap
		di = dg
		goto E
	}
	tV = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if 499 < tV-mv {
		bB = ap
		di = dg
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if f1 == 0 {
		goto aq
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	tX = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dh = tW - tX
	if uint32(dh) < 81 {
		goto aq
	}
	tY = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	f2 = Fn12136(m, tY, dh-80)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		goto bE
	}
	mz = dh
bF:
	tZ = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	m.StepsLeft = b - 1
	Fn12148(m, tZ, aK, mz)
	a = m.M
	b = m.StepsLeft
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	t0 = *(*int32)(unsafe.Add(a, uint32(mA)+52))
	bB = mA
	di = t0
E:
	if di&64 != 0 {
		goto ar
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if 249 < t1-t2 {
		goto ar
	}
	m.StepsLeft = b - 1
	t3 = Fn12327(m, u)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
ar:
	t5 = *(*int32)(unsafe.Add(a, uint32(u)+212))
	if t5 < 2 {
		J = Y
		c = u
		K = Z
		goto bs
	}
	f3 = Y
	n = u
	f4 = Z
an:
	mB = *(*int32)(unsafe.Add(a, uint32(n)+36))
	t6 = *(*int32)(unsafe.Add(a, uint32(mB)+16))
	t7 = *(*int32)(unsafe.Add(a, uint32(mB)+20))
	if uint32(t7) <= uint32(t6) {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn12328(m, n, 1)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(n)))
	if mP == 0 {
		goto as
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+52))
	if mQ == 0 {
		goto as
	}
	ul = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	m.T0[mQ].(func(*base.Module, int32))(m, ul)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
as:
	f5 = f3
	dn = n
	f6 = f4
ag:
	un = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	m.StepsLeft = b - 1
	Fn12351(m, dn)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2820(m, l0+16, f5, un)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	aL = f6
l:
	m.G0 = aL + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
a6:
	m.StepsLeft = b - 1
	Fn9626(m, 1)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	aL = p
	goto l
a7:
	do = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	mW = Fn26286(m, do)
	a = m.M
	b = m.StepsLeft
	if mW != aM {
		goto bI
	}
	f7 = 0
	if do == f7 {
		dq = f7
		goto at
	}
	m.StepsLeft = b - 1
	aN = Fn12685(m)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if aN != 0 {
		goto bJ
	}
bK:
	dq = 0
at:
	d = dq
	goto bc
bI:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8506893, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	aL = p
	goto l
bJ:
	m.StepsLeft = b - 1
	dp = Fn12340(m, aN, do)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if dp != 0 {
		goto bL
	}
bM:
	m.StepsLeft = b - 1
	Fn12351(m, aN)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	m0 = Fn12241(m, aN, dp)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if 0 <= m0 {
		dq = aN
		goto at
	}
	m.StepsLeft = b - 1
	Fn12339(m, dp)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto bM
a8:
	f8 = 0
	m.StepsLeft = b - 1
	Fn9113(m, f8, 2, 8656679, f8)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
a9:
	m.StepsLeft = b - 1
	m7 = Fn12241(m, aO, dr)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if 0 <= m7 {
		gb = aO
		goto bb
	}
	m.StepsLeft = b - 1
	Fn12339(m, dr)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto ba
bd:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aL = p
	goto l
be:
	*(*int32)(unsafe.Add(a, uint32(gc)+88)) = 1795
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nb)+84)) = 1794
	goto bf
bg:
	if d == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = bC & 74000869
	gd = bC & 256
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = base.B2i32(int32(uint32(gd)>>8) == 0)
	if gd != 0 {
		goto bO
	}
bP:
	if bC&524288 == 0 {
		goto au
	}
	ge = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if ge == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn12155(m, ge, 0)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 0
bN:
	goto bh
bO:
	nc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(nc)+72)) = 8100
	goto bP
bi:
	gm = -1
	goto bl
bn:
	if gr != 33 {
		goto ak
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bE != 45 {
		goto av
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if np != 45 {
		goto av
	}
	gs = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gs
	nq = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nq + gs
	m.StepsLeft = b - 1
	Fn12683(m, d)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto m
av:
	if uint32(bE-97) < 26 {
		goto bQ
	}
	gt = bE
bR:
	if gt != 68 {
		goto j
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if uint32(dy-97) < 26 {
		goto bS
	}
	gu = dy
bT:
	if gu != 79 {
		goto j
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32(dz-97) < 26 {
		goto bU
	}
	gv = dz
bV:
	if gv != 67 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32(dA-97) < 26 {
		goto bW
	}
	gw = dA
bX:
	if gw != 84 {
		goto j
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	if uint32(dB-97) < 26 {
		goto bY
	}
	gx = dB
bZ:
	if gx != 89 {
		goto j
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+7)))
	if uint32(dC-97) < 26 {
		goto b0
	}
	gy = dC
b1:
	if gy != 80 {
		goto j
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if uint32(dD-97) < 26 {
		goto b2
	}
	gz = dD
b3:
	if gz != 69 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn12682(m, d)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 4
	goto m
j:
	gA = 2
	*(*int32)(unsafe.Add(a, uint32(bD))) = I + gA
	nt = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = nt + gA
	gB = 0
	nu = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if nu&524288 != 0 {
		goto b4
	}
	gC = 10000000
b5:
	m.StepsLeft = b - 1
	dE = Fn12681(m, d, 24136724, gB, gB, gC)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gD = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	if nw == 62 {
		goto b6
	}
b7:
	if dE == 0 {
		goto m
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if gF == 0 {
		goto F
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+80))
	if gG == 0 {
		goto F
	}
	ny = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if ny != 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[gG].(func(*base.Module, int32, int32))(m, nz, dE)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
F:
	nB = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[nB].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto m
bQ:
	gt = bE & 95
	goto bR
bS:
	gu = dy & 95
	goto bT
bU:
	gv = dz & 95
	goto bV
bW:
	gw = dA & 95
	goto bX
bY:
	gx = dB & 95
	goto bZ
b0:
	gy = dC & 95
	goto b1
b2:
	gz = dD & 95
	goto b3
b4:
	gC = 1000000000
	goto b5
b6:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gD + gE
	nx = *(*int32)(unsafe.Add(a, uint32(bF)+32))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = nx + gE
	goto b7
bo:
	gJ = 1000000000
	goto bp
bq:
	gL = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = gK + gL
	nH = *(*int32)(unsafe.Add(a, uint32(bG)+32))
	*(*int32)(unsafe.Add(a, uint32(bG)+32)) = nH + gL
	goto br
bw:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32(de-97) < 26 {
		goto b8
	}
	mg = de
b9:
	if mg != 68 {
		goto k
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if uint32(fU-97) < 26 {
		goto ca
	}
	mh = fU
cb:
	if mh != 79 {
		goto k
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if uint32(fV-97) < 26 {
		goto cc
	}
	mi = fV
cd:
	if mi != 67 {
		goto k
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if uint32(fW-97) < 26 {
		goto ce
	}
	mj = fW
cf:
	if mj != 84 {
		goto k
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if uint32(fX-97) < 26 {
		goto cg
	}
	mk = fX
ch:
	if mk != 89 {
		goto k
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if uint32(fY-97) < 26 {
		goto ci
	}
	ml = fY
cj:
	if ml != 80 {
		goto k
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if uint32(fZ-97) < 26 {
		goto ck
	}
	mm = fZ
cl:
	if mm != 69 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn12682(m, c)
	a = m.M
	b = m.StepsLeft
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
ao:
	sN = m.G0
	cC = sN - 16
	m.G0 = cC
	kC = *(*int32)(unsafe.Add(a, uint32(c)+472))
	sO = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if sO <= 1 {
		goto cm
	}
	mb = J
	mc = c
	md = cC
	me = K
	mf = kC
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = mf
	m.G0 = md + 16
	Y = mb
	u = mc
	Z = me
	goto f
bv:
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + ij
	p4 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = p4 + ij
	ik = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if p5&524288 != 0 {
		goto co
	}
	il = 10000000
cp:
	m.StepsLeft = b - 1
	eh = Fn12681(m, c, 24136724, ik, ik, il)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	im = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if p7 == 62 {
		goto cq
	}
cr:
	if eh == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if io == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)+80))
	if ip == 0 {
		goto G
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if p9 != 0 {
		goto G
	}
	qa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ip].(func(*base.Module, int32, int32))(m, qa, eh)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
G:
	qc = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[qc].(func(*base.Module, int32))(m, eh)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
bt:
	n4 = m.G0
	L = n4 - 48
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gP = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gQ = 2
	dI = gP + gQ
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = dI
	gR = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gQ
	n5 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if uint32(n5) <= uint32(dI) {
		goto cs
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if gX == 62 {
		goto ct
	}
	if 26 <= uint32((gX|32-97)&255) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn12675(m, L+40, c, 0)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12678(m, c)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g5 = aR + 16
	dN = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if uint32(g6) <= uint32(dN) {
		dP = aR
		bJ = dN
		dQ = g5
		goto aw
	}
	ae = aR
	ad = dN
	aq = g5
	g7 = g6
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	g9 = g8 - 47
	if g9 != 0 {
		goto cw
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if op == 62 {
		hk = ae
		hl = ad
		hm = aq
		goto ax
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if oq == -1 {
		dP = ae
		bJ = ad
		dQ = aq
		goto aw
	}
	ha = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ad + ha
	or = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = or + ha
ay:
	m.StepsLeft = b - 1
	Fn12678(m, c)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hc = aS + 16
	dO = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if uint32(dO) < uint32(hd) {
		ae = aS
		ad = dO
		aq = hc
		g7 = hd
		goto cv
	}
	dP = aS
	bJ = dO
	dQ = hc
aw:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	dR = dP
	bK = bJ
	dS = dQ
	he = oA
cx:
	hf = he - 47
	if hf == 0 {
		goto cy
	}
	if hf != 15 {
		goto b
	}
	hg = dR
	hh = bK
	hi = dS
cz:
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hh + hj
	dT = hg
	ho = hj
cA:
	oC = *(*int32)(unsafe.Add(a, uint32(dT)+32))
	*(*int32)(unsafe.Add(a, uint32(dT)+32)) = oC + ho
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oD&4 != 0 {
		goto cB
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if oG <= 0 {
		goto az
	}
	hr = 8630182
	if e == hr {
		goto cC
	}
	if e == 0 {
		goto cD
	}
	dU = e
	dV = hr
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hs != oH {
		goto cF
	}
	ht = 1
	if hs != 0 {
		dU = dU + ht
		dV = dV + ht
		goto cE
	}
	bL = 1
H:
	if bL != 0 {
		goto aA
	}
	hu = 8407709
	if e == hu {
		goto cG
	}
	if e == 0 {
		goto cH
	}
	dW = e
	dX = hu
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if hv != oI {
		goto cJ
	}
	hw = 1
	if hv != 0 {
		dW = dW + hw
		dX = dX + hw
		goto cI
	}
	bM = 1
I:
	if bM != 0 {
		goto aA
	}
	hx = 8813045
	if e == hx {
		goto cK
	}
	if e == 0 {
		goto cL
	}
	dY = e
	dZ = hx
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if hy != oJ {
		goto cN
	}
	hz = 1
	if hy != 0 {
		dY = dY + hz
		dZ = dZ + hz
		goto cM
	}
	bN = 1
J:
	if bN == 0 {
		goto az
	}
aA:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = oK - 1
b:
	m.G0 = L + 48
	Y = J
	u = c
	Z = K
	goto f
cs:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if n6&67117056 != 0 {
		goto aB
	}
	n7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if n7 == 0 {
		goto aB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+184))
	gS = 8813045
	if dJ == gS {
		goto cO
	}
	if dJ == 0 {
		goto cP
	}
	dK = dJ
	dL = gS
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if gT != n8 {
		goto cR
	}
	gU = 1
	if gT != 0 {
		dK = dK + gU
		dL = dL + gU
		goto cQ
	}
	bH = 1
K:
	if bH != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	Fn12677(m, c, 8572650)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
aB:
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if gV == 0 {
		goto b
	}
	ob = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if ob != 0 {
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+68))
	if gW == 0 {
		goto b
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[gW].(func(*base.Module, int32, int32, int32))(m, oc, 8997367, 2)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	goto b
cO:
	bH = 1
	goto K
cP:
	bH = 0
	goto K
cR:
	bH = 0
	goto K
cS:
	m.StepsLeft = b - 1
	Fn12676(m, c, 8572650)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto cT
ct:
	gY = 3
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = gR + gY
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = gP + gY
	goto b
cu:
	gZ = 0
	oe = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if oe&524288 != 0 {
		goto cU
	}
	g0 = 10000000
cV:
	m.StepsLeft = b - 1
	dM = Fn12681(m, c, 24136724, gZ, gZ, g0)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if og == 62 {
		goto cW
	}
cX:
	if dM == 0 {
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g3 == 0 {
		goto L
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+80))
	if g4 == 0 {
		goto L
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if oi != 0 {
		goto L
	}
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32, int32))(m, oj, dM)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
L:
	ol = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ol].(func(*base.Module, int32))(m, dM)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto b
cU:
	g0 = 1000000000
	goto cV
cW:
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = g1 + g2
	oh = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	*(*int32)(unsafe.Add(a, uint32(bI)+32)) = oh + g2
	goto cX
ax:
	hn = 2
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl + hn
	dT = hk
	ho = hn
	goto cA
cy:
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	if oB != 62 {
		goto b
	}
	hk = dR
	hl = bK
	hm = dS
	goto ax
cY:
	os = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if os == -1 {
		dR = ae
		bK = ad
		dS = aq
		he = g8
		goto cx
	}
	if 249 < g7-ad {
		goto aC
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	if ot&64 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	ou = Fn12327(m, c)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
aC:
	m.StepsLeft = b - 1
	Fn12679(m, L+40, c, L+36)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if hb == 0 {
		goto ay
	}
	ox = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ox].(func(*base.Module, int32))(m, hb)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto ay
cw:
	if g9 != 15 {
		goto cY
	}
	hg = ae
	hh = ad
	hi = aq
	goto cz
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if hp == 0 {
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+60))
	if hq == 0 {
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[hq].(func(*base.Module, int32, int32))(m, oE, e)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
az:
	hA = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d0 = hA<<2 - 4
	hB = hA + 1
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = hB - 1
	if hC <= 0 {
		goto c0
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d1 = *(*int32)(unsafe.Add(a, uint32(oL+d0)))
	if e == d1 {
		goto c1
	}
	if e == 0 {
		goto c2
	}
	if d1 == 0 {
		goto c3
	}
	d2 = e
	d3 = d1
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if hD != oM {
		goto c5
	}
	hE = 1
	if hD != 0 {
		d2 = d2 + hE
		d3 = d3 + hE
		goto c4
	}
	aT = 1
r:
	if aT == 0 {
		d0 = d0 - 4
		hB = hC
		goto cZ
	}
	oN = m.G0
	aU = oN - 16
	m.G0 = aU
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if oO&4 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	oP = Fn12622(m, 8419408, e)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	oR = Fn12622(m, 8755610, e)
	a = m.M
	b = m.StepsLeft
	if oR != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	oT = Fn12622(m, 8650307, e)
	a = m.M
	b = m.StepsLeft
	if oT != 0 {
		goto c8
	}
	m.StepsLeft = b - 1
	oV = Fn12622(m, 8535324, e)
	a = m.M
	b = m.StepsLeft
	if oV != 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	oX = Fn12622(m, 8813044, e)
	a = m.M
	b = m.StepsLeft
	if oX != 0 {
		goto da
	}
	m.StepsLeft = b - 1
	oZ = Fn12622(m, 8407357, e)
	a = m.M
	b = m.StepsLeft
	if oZ != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	o1 = Fn12622(m, 8438891, e)
	a = m.M
	b = m.StepsLeft
	if o1 != 0 {
		goto dc
	}
	m.StepsLeft = b - 1
	o3 = Fn12622(m, 8723671, e)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	o5 = Fn12622(m, 8813045, e)
	a = m.M
	b = m.StepsLeft
	if o5 != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	o7 = Fn12622(m, 8407709, e)
	a = m.M
	b = m.StepsLeft
	if o7 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	o9 = Fn12622(m, 8630182, e)
	a = m.M
	b = m.StepsLeft
	if o9 != 0 {
		goto dg
	}
	hF = 24136472
dh:
	pa = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	R = pa
d:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+188))
	bO = hG<<2 - 4
	hH = hG + 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = hH - 1
	if hI <= 0 {
		goto s
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d4 = *(*int32)(unsafe.Add(a, uint32(pb+bO)))
	if e == d4 {
		goto dj
	}
	if e == 0 {
		goto dk
	}
	if d4 == 0 {
		goto dl
	}
	d5 = e
	d6 = d4
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if hJ != pc {
		goto dn
	}
	hK = 1
	if hJ != 0 {
		d5 = d5 + hK
		d6 = d6 + hK
		goto dm
	}
	aV = 1
t:
	if aV != 0 {
		goto do
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	S = *(*int32)(unsafe.Add(a, uint32(pt+bO)))
	m.StepsLeft = b - 1
	pu = Fn12622(m, 8419408, S)
	a = m.M
	b = m.StepsLeft
	if pu != 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	pw = Fn12622(m, 8755610, S)
	a = m.M
	b = m.StepsLeft
	if pw != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	py = Fn12622(m, 8650307, S)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	pA = Fn12622(m, 8535324, S)
	a = m.M
	b = m.StepsLeft
	if pA != 0 {
		goto ds
	}
	m.StepsLeft = b - 1
	pC = Fn12622(m, 8813044, S)
	a = m.M
	b = m.StepsLeft
	if pC != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	pE = Fn12622(m, 8407357, S)
	a = m.M
	b = m.StepsLeft
	if pE != 0 {
		goto du
	}
	m.StepsLeft = b - 1
	pG = Fn12622(m, 8438891, S)
	a = m.M
	b = m.StepsLeft
	if pG != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	pI = Fn12622(m, 8723671, S)
	a = m.M
	b = m.StepsLeft
	if pI != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	pK = Fn12622(m, 8813045, S)
	a = m.M
	b = m.StepsLeft
	if pK != 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	pM = Fn12622(m, 8407709, S)
	a = m.M
	b = m.StepsLeft
	if pM != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	pO = Fn12622(m, 8630182, S)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		goto dz
	}
	h2 = 24136472
dA:
	pP = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	T = pP
e:
	if T <= R {
		bO = bO - 4
		hH = hI
		goto di
	}
s:
	m.G0 = aU + 16
	bT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bT == 0 {
		goto b
	}
	if bT == e {
		goto dB
	}
	if bT == 0 {
		goto dC
	}
	if e == 0 {
		goto dD
	}
	ed = bT
	ee = e
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if h3 != pQ {
		goto dF
	}
	h4 = 1
	if h3 != 0 {
		ed = ed + h4
		ee = ee + h4
		goto dE
	}
	aY = 1
u:
	if aY == 0 {
		goto dG
	}
dH:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if bU == 0 {
		goto b
	}
	if bU == e {
		goto dI
	}
	if bU == 0 {
		goto dJ
	}
	if e == 0 {
		goto dK
	}
	ef = bU
	eg = e
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if h7 != pS {
		goto dM
	}
	h8 = 1
	if h7 != 0 {
		ef = ef + h8
		eg = eg + h8
		goto dL
	}
	aZ = 1
v:
	if aZ == 0 {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h9 == 0 {
		goto M
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if pT == 0 {
		goto M
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bV))) = h9
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pU = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(bW)+36))
	pW = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	pX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = pV + pW - pX
	m.StepsLeft = b - 1
	Fn12355(m, c, bV)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bX <= 0 {
		goto M
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bX - ia
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bX != ia {
		goto dN
	}
	ib = 0
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = ib
M:
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic == 0 {
		goto aD
	}
	id = *(*int32)(unsafe.Add(a, uint32(ic)+60))
	if id == 0 {
		goto aD
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[id].(func(*base.Module, int32, int32))(m, p0, e)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bY <= 0 {
		goto b
	}
	ie = 1
	ig = bY - ie
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bY != ie {
		goto dP
	}
	ii = 0
dQ:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ii
	*(*int32)(unsafe.Add(a, uint32(ih+ig<<2))) = 0
	goto b
cC:
	bL = 1
	goto H
cD:
	bL = 0
	goto H
cF:
	bL = 0
	goto H
cG:
	bM = 1
	goto I
cH:
	bM = 0
	goto I
cJ:
	bM = 0
	goto I
cK:
	bN = 1
	goto J
cL:
	bN = 0
	goto J
cN:
	bN = 0
	goto J
c0:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = e
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 76, 2, e, bZ, bZ, bZ, 9075425, L+16)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto b
c1:
	aT = 1
	goto r
c2:
	aT = 0
	goto r
c3:
	aT = 0
	goto r
c5:
	aT = 0
	goto r
c6:
	oQ = *(*int32)(unsafe.Add(a, _consts[2]))
	R = oQ
	goto d
c7:
	oS = *(*int32)(unsafe.Add(a, _consts[3]))
	R = oS
	goto d
c8:
	oU = *(*int32)(unsafe.Add(a, _consts[4]))
	R = oU
	goto d
c9:
	oW = *(*int32)(unsafe.Add(a, _consts[5]))
	R = oW
	goto d
da:
	oY = *(*int32)(unsafe.Add(a, _consts[6]))
	R = oY
	goto d
db:
	o0 = *(*int32)(unsafe.Add(a, _consts[7]))
	R = o0
	goto d
dc:
	o2 = *(*int32)(unsafe.Add(a, _consts[8]))
	R = o2
	goto d
dd:
	o4 = *(*int32)(unsafe.Add(a, _consts[9]))
	R = o4
	goto d
de:
	o6 = *(*int32)(unsafe.Add(a, _consts[10]))
	R = o6
	goto d
df:
	o8 = *(*int32)(unsafe.Add(a, _consts[11]))
	R = o8
	goto d
dg:
	hF = 24136464
	goto dh
dj:
	aV = 1
	goto t
dk:
	aV = 0
	goto t
dl:
	aV = 0
	goto t
dn:
	aV = 0
	goto t
do:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == d7 {
		goto dR
	}
	if e == 0 {
		goto dS
	}
	if d7 == 0 {
		goto dT
	}
	d8 = e
	d9 = d7
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if hL != pd {
		goto dV
	}
	hM = 1
	if hL != 0 {
		d8 = d8 + hM
		d9 = d9 + hM
		goto dU
	}
	aW = 1
w:
	if aW != 0 {
		goto s
	}
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if hN == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hO = Fn26262(m, hN, 24105264, 100, 40, 8138)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if hO == 0 {
		goto N
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hO)+5)))
	if pf != 3 {
		goto N
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(aU))) = e
	hQ = 0
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 76, 2, e, hP, hQ, hQ, 9073899, aU)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
N:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if hR == 0 {
		goto O
	}
	ph = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ph == 0 {
		goto O
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(bP))) = hR
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pi = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bQ)+36))
	pk = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = pj + pk - pl
	m.StepsLeft = b - 1
	Fn12355(m, c, bP)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if bR <= 0 {
		goto O
	}
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = bR - hS
	pn = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if bR != hS {
		goto dX
	}
	hT = 0
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = hT
O:
	hU = *(*int32)(unsafe.Add(a, uint32(c)))
	if hU == 0 {
		goto aE
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+60))
	if hV == 0 {
		goto aE
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	m.T0[hV].(func(*base.Module, int32, int32))(m, po, pp)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < bS {
		goto dZ
	}
d0:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if e == ea {
		goto d1
	}
	if e == 0 {
		goto d2
	}
	if ea == 0 {
		goto d3
	}
	eb = e
	ec = ea
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if h0 != ps {
		goto d5
	}
	h1 = 1
	if h0 != 0 {
		eb = eb + h1
		ec = ec + h1
		goto d4
	}
	aX = 1
x:
	if aX == 0 {
		goto dW
	}
	goto s
dR:
	aW = 1
	goto w
dS:
	aW = 0
	goto w
dT:
	aW = 0
	goto w
dV:
	aW = 0
	goto w
dX:
	hT = pn + bR*20 - 40
	goto dY
dZ:
	hW = 1
	hX = bS - hW
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bS != hW {
		goto d6
	}
	hZ = 0
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = hZ
	*(*int32)(unsafe.Add(a, uint32(hY+hX<<2))) = 0
	goto d0
d6:
	pr = *(*int32)(unsafe.Add(a, uint32(hY+bS<<2-8)))
	hZ = pr
	goto d7
d1:
	aX = 1
	goto x
d2:
	aX = 0
	goto x
d3:
	aX = 0
	goto x
d5:
	aX = 0
	goto x
dp:
	pv = *(*int32)(unsafe.Add(a, _consts[2]))
	T = pv
	goto e
dq:
	px = *(*int32)(unsafe.Add(a, _consts[3]))
	T = px
	goto e
dr:
	pz = *(*int32)(unsafe.Add(a, _consts[4]))
	T = pz
	goto e
ds:
	pB = *(*int32)(unsafe.Add(a, _consts[5]))
	T = pB
	goto e
dt:
	pD = *(*int32)(unsafe.Add(a, _consts[6]))
	T = pD
	goto e
du:
	pF = *(*int32)(unsafe.Add(a, _consts[7]))
	T = pF
	goto e
dv:
	pH = *(*int32)(unsafe.Add(a, _consts[8]))
	T = pH
	goto e
dw:
	pJ = *(*int32)(unsafe.Add(a, _consts[9]))
	T = pJ
	goto e
dx:
	pL = *(*int32)(unsafe.Add(a, _consts[10]))
	T = pL
	goto e
dy:
	pN = *(*int32)(unsafe.Add(a, _consts[11]))
	T = pN
	goto e
dz:
	h2 = 24136464
	goto dA
dB:
	aY = 1
	goto u
dC:
	aY = 0
	goto u
dD:
	aY = 0
	goto u
dF:
	aY = 0
	goto u
dG:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	h6 = 0
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 76, 2, e, h5, h6, h6, 9073899, L)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	goto dH
dI:
	aZ = 1
	goto v
dJ:
	aZ = 0
	goto v
dK:
	aZ = 0
	goto v
dM:
	aZ = 0
	goto v
dN:
	ib = pZ + bX*20 - 40
	goto dO
dP:
	p2 = *(*int32)(unsafe.Add(a, uint32(ih+bY<<2-8)))
	ii = p2
	goto dQ
co:
	il = 1000000000
	goto cp
cq:
	in = 1
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = im + in
	p8 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	*(*int32)(unsafe.Add(a, uint32(b0)+32)) = p8 + in
	goto cr
bx:
	a0 = 0
	qe = m.G0
	g = qe - 112
	m.G0 = g
	if c == a0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U == 0 {
		goto g
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if qf == 0 {
		goto d8
	}
	qh = *(*int32)(unsafe.Add(a, uint32(U)+28))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+16))
	qi = *(*int32)(unsafe.Add(a, uint32(U)+36))
	qj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ir = iq
	is = qh
	it = iq + qi - qj
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 0
	iu = 1
	iv = ir + iu
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = iv
	qk = *(*int32)(unsafe.Add(a, uint32(U)+32))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = qk + iu
	ql = *(*int32)(unsafe.Add(a, uint32(c)+304))
	qm = *(*int32)(unsafe.Add(a, uint32(c)+300))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+52)))
	if qn&64 != 0 {
		goto aF
	}
	qo = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if 249 < qo-iv {
		goto aF
	}
	m.StepsLeft = b - 1
	qp = Fn12327(m, c)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
aF:
	m.StepsLeft = b - 1
	Fn12675(m, g+72, c, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if o == 0 {
		goto y
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if qs&4 != 0 {
		b8 = a0
		goto P
	}
	m.StepsLeft = b - 1
	Fn12676(m, c, o)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12677(m, c, o)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 0 < qv {
		goto ea
	}
	iA = a0
eb:
	iB = 8813045
	if o == iB {
		goto ec
	}
	if o == 0 {
		goto ed
	}
	el = o
	em = iB
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if iC != qA {
		goto ef
	}
	iD = 1
	if iC != 0 {
		el = el + iD
		em = em + iD
		goto ee
	}
	b3 = 1
Q:
	if b3 == 0 {
		a1 = iA
		goto aG
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = o
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 800, 2, o, b4, b4, b4, 9078702, g+32)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	iE = 1
	qC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qC + iE
	a1 = iE
aG:
	iF = 8407709
	if o == iF {
		goto eg
	}
	if o == 0 {
		goto eh
	}
	en = o
	eo = iF
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if iG != qD {
		goto ej
	}
	iH = 1
	if iG != 0 {
		en = en + iH
		eo = eo + iH
		goto ei
	}
	b5 = 1
R:
	if b5 == 0 {
		b8 = a1
		goto P
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qE <= 0 {
		b8 = a1
		goto P
	}
	ep = a0
	iI = 0
	iJ = a1
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(qF+ep)))
	iK = 8407709
	if eq == iK {
		goto el
	}
	if eq == 0 {
		goto em
	}
	er = eq
	es = iK
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if iL != qG {
		goto eo
	}
	iM = 1
	if iL != 0 {
		er = er + iM
		es = es + iM
		goto en
	}
	b6 = 1
S:
	if b6 != 0 {
		goto ep
	}
	et = iJ
eq:
	iO = iI + 1
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if iO < qJ {
		ep = ep + 4
		iI = iO
		iJ = et
		goto ek
	}
	b8 = et
P:
	m.StepsLeft = b - 1
	Fn12678(m, c)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if uint32(iQ) <= uint32(iP) {
		goto y
	}
	N = 0
	ca = b9
	s = qm
	iR = b9 + 16
	iS = iQ
	a2 = iP
	V = ql
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	iT = qL - 47
	if iT != 0 {
		goto es
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	if q3 == 62 {
		goto z
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 1 < q4 {
		goto z
	}
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = a2 + i4
	q5 = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	*(*int32)(unsafe.Add(a, uint32(ca)+32)) = q5 + i4
	a3 = N
	a4 = s
	ce = V
T:
	m.StepsLeft = b - 1
	Fn12678(m, c)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if uint32(i5) < uint32(i6) {
		N = a3
		ca = cf
		s = a4
		iR = cf + 16
		iS = i6
		a2 = i5
		V = ce
		goto er
	}
	am = a3
	an = a4
n:
	if base.B2i32(an == 0)|base.B2i32(am < 2) != 0 {
		goto y
	}
	eW = an + 4
	j1 = 1
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if j2 != 0 {
		goto eu
	}
ev:
	j3 = j1 + 2
	if j3 < am {
		eW = eW + 8
		j1 = j3
		goto et
	}
y:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if cq == 0 {
		goto g
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if r2 == 0 {
		goto U
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if j4 < a7 {
		goto ew
	}
	if a7 <= 0 {
		goto ex
	}
	if 107374182 < uint32(a7) {
		goto ey
	}
	j5 = 1
	eX = int32(uint32(a7+j5)>>(uint(j5)%32)) + a7
ez:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	r5 = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	eY = m.T0[r5].(func(*base.Module, int32, int32) int32)(m, r4, eX*20)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if eY == 0 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = eY
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	j6 = eY
	j7 = r8
eB:
	j8 = 20
	cr = j6 + j7*j8
	*(*int64)(unsafe.Add(a, uint32(cr)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = it
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = j9 + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = r9 + j9*j8
U:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	ka = sb - 47
	if ka != 0 {
		goto eC
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	if sc != 62 {
		goto g
	}
	kb = 2
	kc = cs + kb
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = kc
	sd = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = sd + kb
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kd == 0 {
		goto V
	}
	se = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if se == 0 {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+448))
	sf = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = sf
	*(*int32)(unsafe.Add(a, uint32(ct))) = kd
	sg = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	sh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = sg + kc - sh
	m.StepsLeft = b - 1
	Fn12355(m, c, ct)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cu <= 0 {
		goto V
	}
	ke = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cu - ke
	sj = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cu != ke {
		goto eD
	}
	kf = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kf
V:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sk&4 != 0 {
		goto W
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if kg == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+60))
	if kh == 0 {
		goto W
	}
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kh].(func(*base.Module, int32, int32))(m, sl, cq)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
W:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cv <= 0 {
		goto g
	}
	ki = 1
	kj = cv - ki
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cv != ki {
		goto eF
	}
	kl = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kl
	*(*int32)(unsafe.Add(a, uint32(kk+kj<<2))) = 0
g:
	m.G0 = g + 112
	Y = J
	u = c
	Z = K
	goto f
d8:
	qg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ir = qg
	is = a0
	it = 0
	goto d9
ea:
	iw = 8630182
	if o == iw {
		goto eH
	}
	if o == 0 {
		goto eI
	}
	ei = o
	ej = iw
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if ix != qw {
		goto eK
	}
	iy = 1
	if ix != 0 {
		ei = ei + iy
		ej = ej + iy
		goto eJ
	}
	b1 = 1
X:
	if b1 != 0 {
		goto eL
	}
	ek = 0
eM:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if qz == 1 {
		a1 = ek
		goto aG
	}
	iA = ek
	goto eb
eH:
	b1 = 1
	goto X
eI:
	b1 = 0
	goto X
eK:
	b1 = 0
	goto X
eL:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = o
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 800, 2, o, b2, b2, b2, 9078661, g+48)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iz = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qy + iz
	ek = iz
	goto eM
ec:
	b3 = 1
	goto Q
ed:
	b3 = 0
	goto Q
ef:
	b3 = 0
	goto Q
eg:
	b5 = 1
	goto R
eh:
	b5 = 0
	goto R
ej:
	b5 = 0
	goto R
el:
	b6 = 1
	goto S
em:
	b6 = 0
	goto S
eo:
	b6 = 0
	goto S
ep:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 800, 2, o, b7, b7, b7, 9078620, g+16)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c)+248))
	iN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = qI + iN
	et = iN
	goto eq
eN:
	if N < 3 {
		goto eO
	}
	W = 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = 1
	if uint32(int32(uint32(W)>>(uint(i7)%32))) < uint32(int32(uint32(N)>>1)) {
		W = W << (uint(i7) % 32)
		goto eP
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if uint32(W) <= uint32(q7) {
		goto eQ
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	i8 = W << 2
	ra = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	ey = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, q9, i8)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ey == 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = ey
	ez = i8
	i9 = ey
eS:
	if ez != 0 {
		goto eT
	}
eU:
	eA = 0
	a5 = eA
	eB = eA
	eC = eA
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+492))
	rc = *(*int32)(unsafe.Add(a, uint32(c)+340))
	eD = 2
	rd = *(*int32)(unsafe.Add(a, uint32(rc+eB<<(uint(eD)%32))))
	jb = (rd | -2147483648) & (W - 1)
	eE = s + eC<<(uint(eD)%32)
	jc = *(*int32)(unsafe.Add(a, uint32(eE)))
	cg = ja + jb<<(uint(eD)%32)
	jd = jb
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eF < 0 {
		goto eX
	}
	ch = jd + 1
	re = base.B2i32(uint32(ch) < uint32(W))
	if uint32(ch) < uint32(W) {
		goto eY
	}
	je = 0
eZ:
	if uint32(ch) < uint32(W) {
		goto e0
	}
	jf = ja
e1:
	rf = *(*int32)(unsafe.Add(a, uint32(c)+300))
	rg = *(*int32)(unsafe.Add(a, uint32(rf+eF<<2)))
	if jc != rg {
		cg = jf
		jd = je
		goto eW
	}
	if eF == 2147483647 {
		goto aH
	}
	rh = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	ri = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ri].(func(*base.Module, int32))(m, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eG = a5
e2:
	ji = eC + 2
	if ji < N {
		a5 = eG
		eB = eB + 1
		eC = ji
		goto eV
	}
	af = eG
e3:
	if af <= 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(s+af<<2))) = 0
	rl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(rl)+52)))
	if rm&1 != 0 {
		goto i
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(eH == 0)|base.B2i32(eH != jj) != 0 {
		eL = eH
		eM = jj
		goto aI
	}
	eI = o + 1
	eJ = 8828526
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if ci == 0 {
		eL = ci
		eM = eK
		goto aI
	}
	jk = 1
	if ci == eK {
		eI = eI + jk
		eJ = eJ + jk
		goto e4
	}
	eL = ci
	eM = eK
aI:
	if eL-eM != 0 {
		goto i
	}
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	if jl == 0 {
		goto i
	}
	jm = 0
	cj = s + 8
	a6 = jm
	aa = jl
	ck = jm
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cj-4)))
	if ar == 0 {
		cl = a6
		cm = ck
		goto aJ
	}
	jn = 8419213
	if aa != jn {
		goto e6
	}
e7:
	jr = 0
e8:
	js = jr
e9:
	if js != 0 {
		goto aK
	}
	jt = 8707931
	if ar != jt {
		goto fa
	}
fb:
	jx = 0
fc:
	jy = jx
fd:
	if jy != 0 {
		goto aK
	}
	cl = a6
	cm = 1
aJ:
	jN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jN != 0 {
		cj = cj + 8
		a6 = cl
		aa = jN
		ck = cm
		goto e5
	}
	cn = cl
	jO = cm
fe:
	jP = 0
	if base.B2i32(jO == jP)|base.B2i32(cn == jP) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	rB = Fn12693(m, cn, g+72)
	a = m.M
	b = m.StepsLeft
	if rB == 0 {
		goto i
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	rC = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	jR = Fn12618(m, cn+jQ, rC-jQ)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	if jR != 0 {
		al = jR
		goto aL
	}
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
i:
	if b8 != 0 {
		goto ff
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if rU&4 == 0 {
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cp <= 0 {
		goto aM
	}
	jV = 1
	jW = cp - jV
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cp != jV {
		goto fg
	}
	jY = 0
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = jY
	*(*int32)(unsafe.Add(a, uint32(jX+jW<<2))) = 0
aM:
	m.StepsLeft = b - 1
	Fn12680(m, c, o)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if jZ == 0 {
		goto fi
	}
	eV = *(*int32)(unsafe.Add(a, uint32(jZ)+56))
	if eV == 0 {
		goto fj
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 0 {
		goto fk
	}
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, 0)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	goto y
z:
	goto eN
es:
	if iT == 15 {
		goto z
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if 2 <= qM {
		goto z
	}
	if 249 < iS-a2 {
		goto aN
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	if qN&64 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	qO = Fn12327(m, c)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
aN:
	m.StepsLeft = b - 1
	Fn12679(m, g+72, c, g+68)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if iU != 0 {
		goto fl
	}
	ew = s
fm:
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if iZ == 0 {
		a3 = N
		a4 = ew
		ce = V
		goto T
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[qZ].(func(*base.Module, int32))(m, iZ)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	a3 = N
	a4 = ew
	ce = V
	goto T
aO:
	cd = 2
	i3 = ex + N<<(uint(cd)%32)
	*(*int32)(unsafe.Add(a, uint32(i3))) = iU
	q1 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(i3+4))) = q1
	q2 = base.I32_div_s(N, cd)
	*(*int32)(unsafe.Add(a, uint32(i1+q2<<(uint(cd)%32)))) = qR
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 0
	a3 = N + cd
	a4 = ex
	ce = i2
	goto T
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = eu
	i0 = cb << 1
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = i0
	ex = cc
	i1 = eu
	i2 = i0
	goto aO
fl:
	qR = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if N+4 <= V {
		goto fo
	}
	if V <= 0 {
		goto fp
	}
	if 99999999 < uint32(V) {
		ev = s
		goto aP
	}
	iV = 100000000
	iW = 1
	iX = int32(uint32(V+iW) >> (uint(iW) % 32))
	if uint32(iV-iX) < uint32(V) {
		goto fq
	}
	iY = iX + V
fr:
	cb = iY
fs:
	qT = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	cc = m.T0[qT].(func(*base.Module, int32, int32) int32)(m, s, cb<<3)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if cc == 0 {
		ev = s
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = cc
	qV = *(*int32)(unsafe.Add(a, uint32(c)+340))
	qW = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	eu = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, qV, cb<<2)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if eu != 0 {
		goto fn
	}
	ev = cc
aP:
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	ew = ev
	goto fm
fo:
	qS = *(*int32)(unsafe.Add(a, uint32(c)+340))
	ex = s
	i1 = qS
	i2 = V
	goto aO
fp:
	cb = 11
	goto fs
fq:
	iY = iV
	goto fr
eR:
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	am = N
	an = s
	goto n
eO:
	af = N
	goto e3
eQ:
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	ez = W << 2
	i9 = q8
	goto eS
eT:
	base.MemoryFill(m, i9, int32(255), ez)
	goto eU
aH:
	jg = 2
	jh = s + a5<<(uint(jg)%32)
	*(*int32)(unsafe.Add(a, uint32(jh))) = jc
	rk = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	*(*int32)(unsafe.Add(a, uint32(jh+4))) = rk
	eG = a5 + jg
	goto e2
eX:
	*(*int32)(unsafe.Add(a, uint32(cg))) = a5
	goto aH
eY:
	je = ch
	goto eZ
e0:
	jf = cg + 4
	goto e1
aL:
	rF = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(g)+80)) = uint8(rF)
	uq = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = uq
	rG = *(*int32)(unsafe.Add(a, uint32(c)+512))
	rH = *(*int32)(unsafe.Add(a, uint32(c)+516))
	m.StepsLeft = b - 1
	jS = Fn12175(m, al, 5, rG, rH, g+108)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	if jS != 0 {
		goto ft
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if jT == 0 {
		goto aQ
	}
	jU = 8
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = jU
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = jU
	m.StepsLeft = b - 1
	rK = Fn12178(m, jT, g+99, g+88, g+72, g+92, 1)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m.StepsLeft = b - 1
	Fn12181(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	if rK != 0 {
		goto Y
	}
	rO = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if rO != 8 {
		goto Y
	}
	rP = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if rP != 8 {
		goto Y
	}
	ur = *(*int64)(unsafe.Add(a, uint32(g)+72))
	us = *(*int64)(unsafe.Add(a, uint32(g)+99))
	if ur == us {
		goto aQ
	}
Y:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	m.StepsLeft = b - 1
	Fn12322(m, c, 5, 32, 2, al, co, co, co, 8722587, g)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
fu:
	rR = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[rR].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	goto i
aK:
	jz = 8458538
	if aa != jz {
		goto fv
	}
fw:
	jD = 0
fx:
	jE = jD
fy:
	if jE == 0 {
		goto fz
	}
	jG = 8443294
	if aa != jG {
		goto fA
	}
fB:
	jK = 0
fC:
	jL = jK
fD:
	if jL != 0 {
		goto fE
	}
	jM = ar
fF:
	cl = jM
	cm = ck
	goto aJ
e6:
	if aa == 0 {
		goto fG
	}
	eN = aa
	eO = jn
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[16]))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+uint32(_consts[16]))))
	jp = ro - rp
	if jp != 0 {
		jr = jp
		goto e8
	}
	jq = 1
	if jo != 0 {
		eN = eN + jq
		eO = eO + jq
		goto fH
	}
	goto e7
fG:
	js = -1
	goto e9
fa:
	if ar == 0 {
		goto fI
	}
	eP = ar
	eQ = jt
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[16]))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+uint32(_consts[16]))))
	jv = rr - rs
	if jv != 0 {
		jx = jv
		goto fc
	}
	jw = 1
	if ju != 0 {
		eP = eP + jw
		eQ = eQ + jw
		goto fJ
	}
	goto fb
fI:
	jy = -1
	goto fd
fv:
	if aa == 0 {
		goto fK
	}
	eR = aa
	eS = jz
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[16]))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[16]))))
	jB = ru - rv
	if jB != 0 {
		jD = jB
		goto fx
	}
	jC = 1
	if jA != 0 {
		eR = eR + jC
		eS = eS + jC
		goto fL
	}
	goto fw
fK:
	jE = -1
	goto fy
fz:
	m.StepsLeft = b - 1
	jF = Fn12619(m, ar)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	if jF != 0 {
		al = jF
		goto aL
	}
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	cn = a6
	jO = ck
	goto fe
fA:
	if aa == 0 {
		goto fM
	}
	eT = aa
	eU = jG
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[16]))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[16]))))
	jI = rz - rA
	if jI != 0 {
		jK = jI
		goto fC
	}
	jJ = 1
	if jH != 0 {
		eT = eT + jJ
		eU = eU + jJ
		goto fN
	}
	goto fB
fM:
	jL = -1
	goto fD
fE:
	jM = a6
	goto fF
aQ:
	m.StepsLeft = b - 1
	Fn12338(m, c, al)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto i
ft:
	m.StepsLeft = b - 1
	Fn12325(m, c, jS, al)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto fu
ff:
	am = af
	an = s
	goto n
fg:
	rV = *(*int32)(unsafe.Add(a, uint32(jX+cp<<2-8)))
	jY = rV
	goto fh
fi:
	am = af
	an = s
	goto n
fj:
	am = af
	an = s
	goto n
fk:
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32, int32))(m, j0, o, s)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	am = af
	an = s
	goto n
eu:
	r0 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[r0].(func(*base.Module, int32))(m, j2)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto ev
ey:
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto U
ew:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+460))
	j6 = r3
	j7 = j4
	goto eB
ex:
	eX = 5
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn12320(m, c)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto U
fO:
	km = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cs + km
	so = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = so + km
	m.StepsLeft = b - 1
	eZ = Fn26262(m, cq, 24105264, 100, 40, 8138)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	if eZ != 0 {
		goto fP
	}
fQ:
	goto g
eC:
	if ka == 15 {
		goto fO
	}
	goto g
eD:
	kf = sj + cu*20 - 40
	goto eE
eF:
	sn = *(*int32)(unsafe.Add(a, uint32(kk+cv<<2-8)))
	kl = sn
	goto eG
fP:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+7)))
	if sq == 0 {
		sC = *(*int32)(unsafe.Add(a, uint32(eZ)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+472)) = sC
		goto fQ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if kn == 0 {
		goto Z
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if sr == 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(cw))) = kn
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ss = *(*int32)(unsafe.Add(a, uint32(cx)+28))
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	su = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	sv = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = st + su - sv
	m.StepsLeft = b - 1
	Fn12355(m, c, cw)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if cy <= 0 {
		goto Z
	}
	ko = 1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = cy - ko
	sx = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if cy != ko {
		goto fR
	}
	kp = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = kp
Z:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+363)))
	if sy&4 != 0 {
		goto aa
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	if kq == 0 {
		goto aa
	}
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+60))
	if kr == 0 {
		goto aa
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[kr].(func(*base.Module, int32, int32))(m, sz, cq)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cz <= 0 {
		goto g
	}
	ks = 1
	kt = cz - ks
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if cz != ks {
		goto fT
	}
	kv = 0
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = kv
	*(*int32)(unsafe.Add(a, uint32(ku+kt<<2))) = 0
	goto g
fR:
	kp = sx + cy*20 - 40
	goto fS
fT:
	sB = *(*int32)(unsafe.Add(a, uint32(ku+cz<<2-8)))
	kv = sB
	goto fU
by:
	cA = 1
	goto C
bz:
	cA = 0
	goto C
bB:
	cA = 0
	goto C
bC:
	m.StepsLeft = b - 1
	Fn12676(m, c, 8572650)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto bD
cm:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sP = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	sQ = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	sR = *(*int32)(unsafe.Add(a, uint32(cD)+32))
	a8 = J
	x = c
	e3 = 0
	e4 = kC
	t = cC
	y = cD
	a9 = K
	e5 = sR
	e6 = sP & 64
	e7 = sQ
	ba = cC + 13
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kD
	bb = *(*int32)(unsafe.Add(a, uint32(y)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if 1 < sS {
		goto fW
	}
	sT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	e9 = 0
	bc = bb
	bd = sT - bb
	cE = bb
	be = e9
	f = e4
	k = e9
	l = e9
	bf = e5
	q = 9104394
	cF = e6
	j = e7
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 64 < uint32(bd) {
		goto fY
	}
	if cF != 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bc
	m.StepsLeft = b - 1
	sU = Fn12327(m, x)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kE = cE - bc + fa
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = kE
	sW = *(*int32)(unsafe.Add(a, uint32(y)+20))
	kF = sW - fa
	fb = fa
	fc = kF
	fd = kE
	fe = base.B2i32(bd == kF)
f0:
	if fc != 0 {
		goto f1
	}
	av = fb
	aw = 0
	ax = 1
	ay = fd
	az = f
	aA = k
	aB = l
	aC = bf
	aD = q
	aE = fe
	aF = j
o:
	c4 = a8
	c5 = av
	ag = x
	c6 = e3
	fz = aw
	fA = ax
	by = ay
	aG = az
	ah = aA
	X = t
	ai = y
	aH = aB
	c7 = a9
	c8 = aC
	fB = aD
	fC = aE
	c9 = aF
	da = ba
aR:
	if aH <= 0 {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aH
	if ah&-32 == 128 {
		goto f3
	}
	if base.B2i32(ah <= 0)|base.B2i32(1114111 < uint32(ah))|base.B2i32(ah&2147481600 == 55296) != 0 {
		bz = 65533
		goto f4
	}
	aI = ah
f5:
	if aI < 128 {
		goto f6
	}
	if uint32(aI) < 2048 {
		goto f7
	}
	bz = aI
f4:
	tp = base.B2i32(uint32(bz) < 65536)
	if uint32(bz) < 65536 {
		goto f8
	}
	lC = 240
f9:
	if uint32(bz) < 65536 {
		goto ga
	}
	lD = 18
gb:
	fD = bz
	lE = lC
	bA = lD
gc:
	tq = int32(uint32(fD)>>(uint(bA)%32)) | lE
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(tq)
	fE = 6
	fF = 1
	lF = 255
	tr = base.I32_div_u_s((bA-fF)&lF, fE)
	lG = 2
	ts = base.I32_div_u_s((bA-lG)&lF+fF, fE)
	lH = ts + fF
	fG = bA - fE
	fH = da
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = int32(uint32(fD)>>(uint(fG)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(tt)
	lI = 1
	lJ = lH - lI
	if lJ != 0 {
		lH = lJ
		fG = fG - 6
		fH = fH + lI
		goto gd
	}
	lK = tr + lG
ge:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = lK
	fI = c5 - aH
	lL = aH
	lM = X + 12
gf:
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if uint32(by) < uint32(fI) {
		goto gg
	}
	lP = lL
	lQ = lN
gh:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lQ + lP
	lR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 0 < lR {
		goto gi
	}
gj:
	db = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(db)+52)))
	if ty&64 != 0 {
		goto p
	}
	lS = *(*int32)(unsafe.Add(a, uint32(db)+16))
	tz = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if lS-tz < 501 {
		goto p
	}
	tA = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if 499 < tA-lS {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fJ == 0 {
		goto p
	}
	tB = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	tC = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	dc = tB - tC
	if uint32(dc) < 81 {
		goto p
	}
	tD = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	fK = Fn12136(m, tD, dc-80)
	a = m.M
	b = m.StepsLeft
	if fK != 0 {
		goto gk
	}
	lW = dc
gl:
	tE = *(*int32)(unsafe.Add(a, uint32(fJ)+16))
	m.StepsLeft = b - 1
	Fn12148(m, tE, aJ, lW)
	a = m.M
	b = m.StepsLeft
p:
	if fA != 0 {
		goto gm
	}
	fL = c4
	dd = ag
	fM = c6
	fN = aG
	fO = X
	fP = ai
	fQ = c7
	fR = c8
	lX = fC
	fS = c9
	lY = da
gn:
	tF = *(*int32)(unsafe.Add(a, uint32(dd)+212))
	if tF < 2 {
		a8 = fL
		x = dd
		e3 = fM
		e4 = fN
		t = fO
		y = fP
		a9 = fQ
		e5 = fR
		e6 = lX
		e7 = fS
		ba = lY
		goto fV
	}
	lZ = fL
	l3 = dd
	l4 = fM
	l5 = fN
	l6 = fO
	fT = fP
	l7 = fQ
	l8 = fR
	l9 = fS
gp:
	*(*int32)(unsafe.Add(a, uint32(fT)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(fT)+28)) = l9
	if l4 != 0 {
		goto gq
	}
	ma = l5
gr:
	mb = lZ
	mc = l3
	md = l6
	me = l7
	mf = ma
	goto cn
gm:
	lZ = c4
	l3 = ag
	l4 = c6
	l5 = aG
	l6 = X
	fT = ai
	l7 = c7
	l8 = c8
	l9 = c9
	goto gp
q:
	av = bo
	aw = bp
	ax = 0
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	aE = bw
	aF = bx
	goto o
fW:
	e8 = 0
	bo = bb
	bp = e8
	bq = bb
	br = e4
	bs = e8
	bt = e8
	bu = e5
	bv = 9104394
	bw = e6
	bx = e7
	goto q
gs:
	bo = cW
	bp = 0
	bq = O
	br = cX
	bs = cY
	bt = cZ
	bu = c0
	bv = c1
	bw = c2
	bx = c3
	goto q
aS:
	if be == 0 {
		goto gt
	}
	kJ = bf + 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	kK = fg - 48
	if 10 <= uint32(kK&255) {
		goto gu
	}
	kM = kK
gv:
	kN = kM + be*k
	if 1114112 <= kN {
		goto gw
	}
	kO = kN
gx:
	kP = 1
	z = as
	A = bg
	v = kP
	B = be
	C = f
	D = kO
	E = l + kP
	F = kJ
	G = q
	H = j
c:
	cW = z + v
	fx = A - v
	fy = B
	cX = C
	cY = D
	cZ = E
	c0 = F
	c1 = G
	c2 = P
	c3 = H
aT:
	tn = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if tn < 2 {
		bc = cW
		bd = fx
		cE = O
		be = fy
		f = cX
		k = cY
		l = cZ
		bf = c0
		q = c1
		cF = c2
		j = c3
		goto fX
	}
	goto gs
fY:
	as = bc
	bg = bd
	O = cE
	P = cF
	goto aS
fZ:
	fb = bc
	fc = bd
	fd = cE
	fe = cF
	goto f0
f1:
	as = fb
	bg = fc
	O = fd
	P = fe
	goto aS
aU:
	z = h
	A = i
	v = lA
	B = 0
	C = lB
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
gy:
	bm = 1
	switch f {
	case 0:
		c4 = a8
		c5 = h
		ag = x
		c6 = bm
		fz = f
		fA = bm
		by = O
		aG = f
		ah = k
		X = t
		ai = y
		aH = l
		c7 = a9
		c8 = r
		fB = q
		fC = P
		c9 = j
		da = ba
		goto aR
	default:
	case 3:
		z = h
		A = i
		v = bm
		B = 0
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	if i == 1 {
		ac = f
		goto h
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(f != 4)|base.B2i32(cV != 33) == 0 {
		goto gz
	}
	tl = base.B2i32(cV == 47)
	if cV == 47 {
		goto gA
	}
	fu = 1
gB:
	if base.B2i32(tl|base.B2i32(f == 5) == 0)|base.B2i32(uint32(i) <= uint32(fu)) != 0 {
		ac = f
		goto h
	}
	tm = *(*int32)(unsafe.Add(a, uint32(x)+184))
	fv = fu
	fw = tm
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(fv+h))))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if lx == 0 {
		goto gD
	}
	if lx != bn|32 {
		ac = f
		goto h
	}
	ly = 1
	lz = fv + ly
	if uint32(lz) < uint32(i) {
		fv = lz
		fw = fw + ly
		goto gC
	}
	ac = f
h:
	lA = bm
	lB = ac
	goto aU
aV:
	z = h
	A = i
	v = 1
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
aW:
	k6 = 1
	fl = h + k6
	cI = i - k6
	bi = 0
	if uint32(cI) < 2 {
		cU = bi
		goto ab
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if 25 < uint32(k7|32-97) {
		cU = bi
		goto ab
	}
	k8 = k7 & 63 * 3
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8)+uint32(_consts[17]))))
	if k9 == 0 {
		cU = bi
		goto ab
	}
	la = 1
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(k8)+uint32(_consts[18]))))
	cJ = lb
	fm = lb + k9
	bj = la
	bk = bi
	bl = bi
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = 1
	cK = int32(uint32(fm-cJ)>>(uint(lc)%32)) + cJ
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<(uint(lc)%32))+uint32(_consts[19]))))
	fn = cL + 24111472
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[20]))))
	at = ld & 63
	le = fl + bj
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	td = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[21]))))
	lf = tc - td
	if lf != 0 {
		cM = lf
		goto aX
	}
	lg = cL + 24111474
	lh = le + 1
	if uint32(cI) < uint32(at) {
		goto gF
	}
	m.StepsLeft = b - 1
	te = Fn26288(m, lh, lg, at-1)
	a = m.M
	b = m.StepsLeft
	cM = te
aX:
	if cM < 0 {
		goto gG
	}
	if cM != 0 {
		goto gH
	}
	lj = 0
	cN = at + bj
	lk = base.B2i32(uint32(cI) <= uint32(cN))
	if lk == lj {
		goto gI
	}
	fp = lj
gJ:
	ll = fp
	lm = base.B2i32(uint32(fp-58) < 4294967286)
gK:
	ln = base.I32_extend8_s(ld)
	lo = base.B2i32(ll == 59)
	if lo == 0 {
		goto gL
	}
gM:
	lp = at + fn + 1
	lq = lp
	lr = 2
	fq = lp
	cO = lo + cN
gN:
	if ln&64 == 0 {
		au = fq
		cT = cO
		goto ac
	}
	ls = lr + fq
	if lm|lk != 0 {
		au = ls
		cT = cO
		goto ac
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(lq))))
	lt = cK + tf
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(at+fn)+2)))
	cP = lt
	cQ = lt + tg
	fr = cN
	cR = ls
	cS = cO
aY:
	if uint32(cP) < uint32(cQ) {
		cJ = cP
		fm = cQ
		bj = fr
		bk = cR
		bl = cS
		goto gE
	}
	au = cR
	cT = cS
ac:
	if au == 0 {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = cT
	th = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = th
	cU = au + 1
ab:
	fs = cU
gP:
	if fs != 0 {
		goto gQ
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ft
	z = h
	A = i
	v = ao
	B = ft
	C = f
	D = k
	E = l
	F = r
	G = ft
	H = j
	goto c
gR:
	fk = 1
	z = h
	A = i
	v = fk
	B = 0
	C = f
	D = k
	E = l
	F = fk
	G = q
	H = j + fk
	goto c
aZ:
	if 0 <= base.I32_extend8_s(bh) {
		goto aV
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+52)))
	if s2&1 == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	k3 = Fn12688(m, x, h, i)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	k4 = 0
	if k4 < k3 {
		z = h
		A = i
		v = k3
		B = k4
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	k5 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k5
	av = h
	aw = k5
	ax = 0
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 8388638
	aE = P
	aF = j
	goto o
gT:
	if bh == 60 {
		goto gy
	}
	goto aZ
gU:
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = fi
	k2 = 0
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s1 == 10 {
		av = h
		aw = fi
		ax = k2
		ay = O
		az = f
		aA = k
		aB = l
		aC = r
		aD = q
		aE = P
		aF = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	av = h
	aw = fi
	ax = k2
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = 9104343
	aE = P
	aF = j
	goto o
gV:
	kY = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = kY
	kZ = 0
	if f != 0 {
		goto gW
	}
	k0 = kZ
gX:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k0
	if f != 0 {
		goto gY
	}
	k1 = 9104394
gZ:
	av = h
	aw = kY
	ax = kZ
	ay = O
	az = f
	aA = k
	aB = l
	aC = r
	aD = k1
	aE = P
	aF = j
	goto o
g0:
	ao = 1
	if uint32(ao) < uint32(f) {
		goto g1
	}
	if i != 1 {
		goto g2
	}
	goto aW
g3:
	if uint32(f-7) < 4294967294 {
		goto aV
	}
	kR = 1
	if i == kR {
		fh = f
		goto a0
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if base.B2i32(i == 2)|base.B2i32(sY != 45) != 0 {
		fh = f
		goto a0
	}
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if sZ == 62 {
		goto g4
	}
	kS = f
g5:
	fh = kS
a0:
	lA = kR
	lB = fh
	goto aU
gt:
	h = as
	i = bg
	cG = bf
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	sX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>3)&28)+uint32(_consts[22])))
	if int32(uint32(sX)>>(uint(bh)%32))&1 != 0 {
		goto g7
	}
	ff = 1
	kG = i - ff
	if kG != 0 {
		h = h + ff
		i = kG
		cG = cG + ff
		goto g6
	}
	kH = 0
	cW = as + bg
	fx = kH
	fy = kH
	cX = f
	cY = k
	cZ = l
	c0 = bg + bf
	c1 = q
	c2 = P
	c3 = j
	goto aT
g7:
	if P|base.B2i32(65 <= uint32(i)) == 0 {
		goto g8
	}
	r = cG + 1
	switch bh {
	case 0:
		goto gV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44:
		goto aZ
	case 10:
		goto gR
	case 13:
		goto gU
	case 38:
		goto g0
	case 45:
		goto g3
	default:
		goto gT
	}
g8:
	kI = 0
	cW = h
	fx = i
	fy = kI
	cX = f
	cY = k
	cZ = l
	c0 = cG
	c1 = q
	c2 = kI
	c3 = j
	goto aT
a1:
	kQ = base.B2i32(fg == 59)
	bo = kQ + as
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l + kQ
	bu = kJ
	bv = q
	bw = P
	bx = j
	goto q
gu:
	if be != 16 {
		goto a1
	}
	kL = fg | 32
	if 5 < uint32(kL-97) {
		goto a1
	}
	kM = kL - 87
	goto gv
gw:
	kO = 1114112
	goto gx
g4:
	kS = 4
	goto g5
g1:
	z = h
	A = i
	v = ao
	B = 0
	C = f
	D = k
	E = l
	F = r
	G = q
	H = j
	goto c
g2:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if s0 != 35 {
		goto aW
	}
	cH = 0
	if i == 2 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if kT&223 == 88 {
		goto g9
	}
	if 9 < uint32((kT-48)&255) {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kX = 2
	z = h
	A = i
	v = kX
	B = 10
	C = f
	D = 0
	E = kX
	F = r
	G = q
	H = j
	goto c
g9:
	if uint32(i) < 4 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	kV = 255
	if base.B2i32(10 <= uint32((kU-48)&kV))&base.B2i32(5 < uint32((kU|32-97)&kV)) != 0 {
		z = h
		A = i
		v = ao
		B = cH
		C = f
		D = k
		E = l
		F = r
		G = q
		H = j
		goto c
	}
	kW = 3
	z = h
	A = i
	v = kW
	B = 16
	C = f
	D = 0
	E = kW
	F = r
	G = q
	H = j
	goto c
gW:
	k0 = 3
	goto gX
gY:
	k1 = 8388638
	goto gZ
gS:
	if uint32(O) < uint32(h) {
		goto ha
	}
	m.StepsLeft = b - 1
	fj = Fn12690(m, x)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	if fj == 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn12336(m, x, fj)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	s6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[s6].(func(*base.Module, int32))(m, fj)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
hc:
	s8 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = s8 | 1
	s9 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+52))
	fL = a8
	dd = x
	fM = e3
	fN = f
	fO = t
	fP = y
	fQ = a9
	fR = r
	lX = ta & 64
	fS = j
	lY = ba
	goto gn
ha:
	bo = h
	bp = 0
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = q
	bw = P
	bx = j
	goto q
hb:
	m.StepsLeft = b - 1
	Fn12333(m, x, 31)
	a = m.M
	b = m.StepsLeft
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto hc
gF:
	m.StepsLeft = b - 1
	li = Fn26288(m, lh, lg, cI-la)
	a = m.M
	b = m.StepsLeft
	if li != 0 {
		cM = li
		goto aX
	}
	au = bk
	cT = bl
	goto ac
gG:
	cP = cJ
	cQ = cK
	fr = bj
	cR = bk
	cS = bl
	goto aY
gH:
	cP = cK + 1
	cQ = fm
	fr = bj
	cR = bk
	cS = bl
	goto aY
gI:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fl+cN))))
	if uint32(fo|32-97) < 26 {
		ll = fo
		lm = 0
		goto gK
	}
	fp = fo
	goto gJ
hd:
	lq = at + fn + 1
	lr = 0
	fq = bk
	cO = bl
	goto gN
gL:
	if 0 <= ln {
		goto hd
	}
	goto gM
gO:
	fs = 0
	goto gP
gQ:
	ti = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lu = ti + 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = lu
	bo = h
	bp = lu
	bq = O
	br = f
	bs = k
	bt = l
	bu = r
	bv = fs
	bw = P
	bx = j
	goto q
gz:
	lv = 4
	if i == 2 {
		ac = lv
		goto h
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if base.B2i32(tj != 45)|base.B2i32(uint32(i) < 4) != 0 {
		ac = lv
		goto h
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if tk == 45 {
		goto he
	}
	lw = 4
hf:
	ac = lw
	goto h
he:
	lw = 5
	goto hf
gA:
	fu = 2
	goto gB
gD:
	switch bn - 47 {
	case 0, 15:
		goto a2
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto hg
	default:
	}
	if bn == 32 {
		goto a2
	}
hg:
	if base.B2i32(bn == 11)|base.B2i32(4 < uint32((bn-9)&255)) != 0 {
		ac = f
		goto h
	}
a2:
	if base.B2i32(cV == 47)|base.B2i32(f != 5) == 0 {
		goto hh
	}
	if f != 6 {
		goto hi
	}
	ac = 5
	goto h
hh:
	ac = 6
	goto h
hi:
	c4 = a8
	c5 = h
	ag = x
	c6 = 1
	fz = 0
	fA = bm
	by = O
	aG = f
	ah = k
	X = t
	ai = y
	aH = l
	c7 = a9
	c8 = r
	fB = q
	fC = P
	c9 = j
	da = ba
	goto aR
f2:
	fI = c5
	lL = fz
	lM = fB
	goto gf
f7:
	fD = aI
	lE = 192
	bA = 6
	goto gc
f6:
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(aI)
	lK = 1
	goto ge
f3:
	to = int32(*(*int16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[23]))))
	aI = to
	goto f5
f8:
	lC = 224
	goto f9
ga:
	lD = 12
	goto gb
gg:
	lO = fI - by
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = lN + lO
	m.StepsLeft = b - 1
	Fn12691(m, ag, by, lO, aG)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	tv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tw = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	lP = tv
	lQ = tw
	goto gh
gi:
	m.StepsLeft = b - 1
	Fn12691(m, ag, lM, lR, aG)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	goto gj
gk:
	lT = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	lU = lT + fK
	if uint32(lU) < uint32(lT) {
		goto hj
	}
	lV = lU
hk:
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = lV
	lW = dc - fK
	goto gl
hj:
	lV = -1
	goto hk
gq:
	ma = 0
	goto gr
k:
	if de != 45 {
		goto a3
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	if tH != 45 {
		goto a3
	}
	mn = 4
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mn
	tI = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tI + mn
	m.StepsLeft = b - 1
	Fn12683(m, c)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
b8:
	mg = de & 95
	goto b9
ca:
	mh = fU & 95
	goto cb
cc:
	mi = fV & 95
	goto cd
ce:
	mj = fW & 95
	goto cf
cg:
	mk = fX & 95
	goto ch
ci:
	ml = fY & 95
	goto cj
ck:
	mm = fZ & 95
	goto cl
a3:
	mo = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = w + mo
	tK = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = tK + mo
	mp = 0
	tL = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if tL&524288 != 0 {
		goto hl
	}
	mq = 10000000
hm:
	m.StepsLeft = b - 1
	f0 = Fn12681(m, c, 24136724, mp, mp, mq)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mr = *(*int32)(unsafe.Add(a, uint32(df)+16))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if tN == 62 {
		goto hn
	}
ho:
	if f0 == 0 {
		Y = J
		u = c
		Z = K
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	if mt == 0 {
		goto ad
	}
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+80))
	if mu == 0 {
		goto ad
	}
	tP = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if tP != 0 {
		goto ad
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[mu].(func(*base.Module, int32, int32))(m, tQ, f0)
	a = m.M
	b = m.StepsLeft
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
ad:
	tS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[tS].(func(*base.Module, int32))(m, f0)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	Y = J
	u = c
	Z = K
	goto f
hl:
	mq = 1000000000
	goto hm
hn:
	ms = 1
	*(*int32)(unsafe.Add(a, uint32(df)+16)) = mr + ms
	tO = *(*int32)(unsafe.Add(a, uint32(df)+32))
	*(*int32)(unsafe.Add(a, uint32(df)+32)) = tO + ms
	goto ho
bE:
	mw = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	mx = mw + f2
	if uint32(mx) < uint32(mw) {
		goto hp
	}
	my = mx
hq:
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = my
	mz = dh - f2
	goto bF
hp:
	my = -1
	goto hq
bG:
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+363)))
	if t8&4 != 0 {
		goto a4
	}
	mC = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if mC <= 0 {
		goto a4
	}
	mD = mC + 1
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mE = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if mE == 0 {
		goto ae
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if t9 == 0 {
		goto ae
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)+448))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mE
	dk = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ua = *(*int32)(unsafe.Add(a, uint32(dk)+28))
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(dk)+36))
	uc = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	ud = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(dj)+12)) = ub + uc - ud
	m.StepsLeft = b - 1
	Fn12355(m, n, dj)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)+452))
	if dl <= 0 {
		goto ae
	}
	mF = 1
	*(*int32)(unsafe.Add(a, uint32(n)+452)) = dl - mF
	uf = *(*int32)(unsafe.Add(a, uint32(n)+460))
	if dl != mF {
		goto hs
	}
	mG = 0
ht:
	*(*int32)(unsafe.Add(a, uint32(n)+448)) = mG
ae:
	mH = *(*int32)(unsafe.Add(a, uint32(n)))
	if mH == 0 {
		goto a5
	}
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+60))
	if mI == 0 {
		goto a5
	}
	ug = *(*int32)(unsafe.Add(a, uint32(n)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(n)+184))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32, int32))(m, ug, uh)
	a = m.M
	b = m.StepsLeft
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if 0 < dm {
		goto hu
	}
hv:
	mN = 1
	mO = mD - mN
	if uint32(mN) < uint32(mO) {
		mD = mO
		goto hr
	}
a4:
	goto bH
hs:
	mG = uf + dl*20 - 40
	goto ht
hu:
	mJ = 1
	mK = dm - mJ
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if dm != mJ {
		goto hw
	}
	mM = 0
hx:
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = mM
	*(*int32)(unsafe.Add(a, uint32(mL+mK<<2))) = 0
	goto hv
hw:
	uj = *(*int32)(unsafe.Add(a, uint32(mL+dm<<2-8)))
	mM = uj
	goto hx
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 float64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, nw, aJ, nx, a8, dB, ny, nz, a9, dC, nA, hp, nB, aK, hq, nC int32
	var bQ, nD, nE, nF, w, nG, aq, nH, dD, hr, dE, h, nI, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1 int32
	var dF, n2, p, bR, bS, hs, dG, n3, dH, ht, dI, dJ, n4, hu, n5, hv int32
	var ba, dK, B, dL, dM, C, hw, bT, bb, dN, hx, dO, dP, hy, n6, hz int32
	var hA, hB, bc, Q, n7, n8, bd, R, bU, dQ, bV, hC, dR, hD, dS, hE int32
	var dT, hF, dU, hG, hH, hI, hJ, be, bf, ae, n9, oa, S, bg, bW, dV int32
	var bX, hK, dW, hL, dX, hM, dY, hN, dZ, hO, hP, hQ, hR, bh, ar, bi int32
	var ob, hS, hT, hU, d0, d1, hV, hW, bY, oc, od, hX, d2, hY, d3, d4 int32
	var d5, bZ, hZ, d6, d7, d8, bj, h0, oe, h1, h2, of, h3, og, oh, oi int32
	var oj, d9, h4, h5, ok, h6, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var b0, ek, b1, el, em, en, eo, ep, eq, er, es, ol, l, x, D, h7 int32
	var h8, h9, d, i, ia, c, et, y, ib, ic, id, ie, ig, ih, ii, b2 int32
	var om, ij, on, b3, oo, op, oq, or, f, T, ik, il, b4, os, ot, eu int32
	var ev, ou, ew, ov, b5, b6, ow, ox, oy, oz, b7, b8, bk, im, in, io int32
	var E, F, ip, b9, ca, iq, cb, ir, cc, is, cd, it, ex, ce, cf, cg int32
	var ch, ci, iu, iv, iw, ix, iy, oA, oB, ey, oC, oD, iz, oE, oF, oG int32
	var ez, eA, oH, iA, iB, oI, oJ, oK, oL, eB, eC, oM, oN, oO, eD, iC int32
	var iD, cj, eE, iE, ck, G, oP, s, cl, iF, iG, oQ, oR, bl, iH, iI int32
	var iJ, oS, cm, aL, eF, iK, cn, oT, iL, iM, oU, iN, iO, oV, oW, oX int32
	var oY, oZ, o0, iP, o1, n, o2, o3, o, o4, o5, eG, iQ, iR, co, t int32
	var bm, j, iS, as, z, bn, bo, eH, iT, eI, iU, iV, iW, iX, iY, bp int32
	var iZ, cp, at, i0, bq, U, i1, V, eJ, cq, eK, i2, eL, cr, o6, cs int32
	var aM, eM, eN, eO, eP, ct, cu, i3, eQ, o7, eR, i4, eS, eT, o8, i5 int32
	var o9, i6, br, eU, cv, cw, i7, eV, pa, eW, i8, eX, eY, pb, i9, pc int32
	var ja, bs, eZ, cx, cy, jb, e0, pd, e1, jc, e2, e3, pe, jd, pf, je int32
	var bt, e4, af, jf, e5, jg, e6, e7, e8, cz, jh, e9, fa, fb, ji, fc int32
	var fd, fe, cA, jj, ff, fg, fh, jk, fi, fj, fk, cB, jl, fl, fm, jm int32
	var bu, jn, jo, jp, pg, ph, pi, pj, jq, cC, fn, jr, js, jt, ju, fo int32
	var jv, jw, jx, jy, fp, jz, jA, jB, jC, jD, fq, jE, ag, au, ah, bv int32
	var pk, fr, cD, cE, fs, jF, ft, jG, jH, fu, cF, fv, cG, jI, jJ, jK int32
	var fw, fx, cH, jL, fy, jM, jN, fz, ai, av, jO, jP, jQ, cI, jR, jS int32
	var jT, fA, jU, jV, fB, cJ, jW, jX, fC, fD, fE, jY, jZ, j0, j1, cK int32
	var bw, pl, cL, pm, pn, po, fF, pp, j2, pq, fG, j3, pr, fH, j4, j5 int32
	var ps, fI, j6, aw, aN, cM, j7, j8, j9, fJ, ka, kb, fK, cN, kc, fL int32
	var cO, cP, fM, kd, ke, kf, kg, pt, pu, pv, kh, cQ, pw, aj, H, px int32
	var ki, kj, kk, fN, kl, km, kn, fO, ko, fP, kp, fQ, kq, kr, ax, aO int32
	var cR, ks, kt, ku, fR, kv, kw, fS, cS, kx, fT, cT, cU, fU, ky, kz int32
	var kA, kB, kC, ak, W, fV, kD, fW, bx, fX, py, kE, fY, pz, kF, kG int32
	var cV, kH, kI, kJ, fZ, kK, kL, f0, cW, kM, kN, f1, f2, f3, kO, kP int32
	var kQ, kR, pA, cX, cY, cZ, kS, I, kT, kU, kV, by, f4, kW, pB, kX int32
	var pC, kY, pD, kZ, k0, pE, pF, pG, k1, k2, k3, f5, k4, k5, k6, f6 int32
	var k7, f7, k8, f8, k9, la, ay, aP, c0, lb, lc, ld, f9, le, lf, ga int32
	var c1, lg, gb, c2, c3, gc, lh, li, lj, lk, c4, pH, c5, ll, lm, ln int32
	var gd, lo, lp, ge, c6, lq, gf, c7, c8, gg, lr, ls, lt, lu, lv, lw int32
	var aQ, aR, aS, lx, aT, aU, az, gh, J, pI, al, pJ, k, aA, u, pK int32
	var gi, ly, c9, bz, da, aV, lz, lA, gj, lB, pL, lC, pM, pN, pO, lD int32
	var lE, lF, lG, lH, pP, lI, lJ, lK, gk, lL, gl, gm, pQ, db, pR, gn int32
	var dc, dd, gp, gq, pS, bA, pT, pU, lM, gr, gs, X, pV, pW, lN, pX int32
	var pY, de, bB, bC, df, pZ, lO, lP, lQ, dg, p0, lR, lS, lT, lU, lV int32
	var p1, p2, p3, aW, lW, lX, p4, p5, p6, lY, p7, lZ, p8, p9, qa, aB int32
	var ma, mb, qb, aX, mc, aC, aY, bD, am, aD, aZ, Y, Z, aE, aF, gt int32
	var gu, qc, md, a0, qd, qe, me, mf, qf, mg, gv, qg, mh, mi, gw, qh int32
	var gx, dh, gy, qi, qj, gz, gA, qk, ql, mj, gB, qm, gC, qn, di, qo int32
	var gD, mk, ml, mm, mn, gE, gF, gG, gH, qp, gI, gJ, qq, qr, qs, qt int32
	var dj, mo, a1, bE, dk, mp, gK, mq, qu, mr, gL, aa, qv, qw, A, qx int32
	var qy, qz, ms, mt, mu, qA, qB, qC, qD, gM, qE, qF, mv, qG, qH, mw int32
	var qI, qJ, g, bF, aG, bG, a2, qK, mx, qL, qM, q, qN, my, mz, qO int32
	var mA, qP, qQ, qR, qS, gN, qT, qU, qV, qW, qX, qY, qZ, mB, q0, q1 int32
	var ab, mC, q2, q3, q4, q5, q6, ac, gO, gP, dl, gQ, mD, mE, q7, q8 int32
	var q9, ra, mF, dm, rb, mG, gR, bH, gS, rc, rd, gT, aH, re, rf, mH int32
	var dn, rg, rh, do, mI, ri, rj, rk, rl, mJ, mK, rm, aI, a3, mL, bI int32
	var mM, gU, dp, dq, gV, a4, dr, gW, gX, rn, ro, gY, rp, rq, gZ, mN int32
	var ds, g0, bJ, g1, rr, rs, g2, mO, an, rt, mP, ru, g3, mQ, mR, rv int32
	var rw, rx, ry, g4, rz, mS, rA, rB, rC, rD, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, rE, rF, rG, mT, rH, rI, rJ, rK, rL, rM, rN, rO, rP int32
	var rQ, rR, rS, rT, rU, rV, rW, mU, bK, K, mV, mW, mX, mY, dt, bL int32
	var bM, he, mZ, m0, m1, hf, hg, hh, r, v, rX, m2, a5, a6, ad, rY int32
	var L, N int32
	var rZ, du, dv, r0, r1, r2, r3, O, r4, dw, dx, r5, r6, r7, r8, P float64
	var m3, r9, a7, hi, hj, hk, hl, hm, m4, ao, ap, m5, m6, bN, bO, dy float64
	var m7, m8, m9, na, dz, nb, nc, nd, ne, dA, nf, ng, nh, ni, nj, nk float64
	var nl, nm float64
	var sa, sb, sc, sd, nn, no, np, nq, hn, se, sf, nr, ho, ns, nt, sg int64
	var nu, nv, sh, bP, si, sj, sk, sl, sm int64
	_, _, _, _, _, _ = oh, oF, oK, pZ, p0, rH
	e = 0
	nw = m.G0
	aJ = nw - 96
	m.G0 = aJ
	nx = m.G0
	a8 = nx - 16
	m.G0 = a8
	dB = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dB) <= 1072243195 {
		goto a7
	}
	if 2146435072 <= uint32(dB) {
		O = base.F64_sub(l5, l5)
		goto h
	}
	m.StepsLeft = b - 1
	ny = Fn26182(m, l5, a8)
	a = m.M
	b = m.StepsLeft
	du = *(*float64)(unsafe.Add(a, uint32(a8)+8))
	dv = *(*float64)(unsafe.Add(a, uint32(a8)))
	switch ny&3 - 1 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2:
		goto ba
	default:
	}
	m.StepsLeft = b - 1
	r0 = Fn26181(m, dv, du)
	a = m.M
	b = m.StepsLeft
	O = r0
h:
	m.G0 = a8 + 16
	nz = m.G0
	a9 = nz - 16
	m.G0 = a9
	dC = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l5))>>32)) & 2147483647
	if uint32(dC) <= 1072243195 {
		goto bb
	}
	if 2146435072 <= uint32(dC) {
		goto bc
	}
	m.StepsLeft = b - 1
	nA = Fn26182(m, l5, a9)
	a = m.M
	b = m.StepsLeft
	dw = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(a9)))
	switch nA&3 - 1 {
	case 0:
		goto bd
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	m.StepsLeft = b - 1
	r5 = Fn26183(m, dx, dw, 1)
	a = m.M
	b = m.StepsLeft
	P = r5
i:
	m.G0 = a9 + 16
	hp = 0
	if l0 == hp {
		aK = hp
		goto ad
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if nB != 0 {
		aK = 1
		goto ad
	}
	aK = base.B2i32(uint32(l2+255) < 511)
ad:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+40)) = hq
	m3 = float64(1.05)
	if l9 == hq {
		a7 = m3
		goto ae
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	if nC&1 == 0 {
		a7 = m3
		goto ae
	}
	r9 = *(*float64)(unsafe.Add(a, uint32(l9)+8))
	a7 = r9
ae:
	m.StepsLeft = b - 1
	bQ = Fn3911(m, 32, 2433, 2434, 2435)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = *(*int32)(unsafe.Add(a, _consts[25]))
	if nE != 0 {
		l = l0
		x = l1
		D = l2
		h7 = l3
		hm = l4
		m4 = a7
		h8 = l6
		h9 = l7
		d = l8
		i = l9
		ia = e
		c = aJ
		et = e
		y = bQ
		ib = e
		ic = e
		id = e
		ie = e
		ig = e
		ih = e
		ii = e
		b2 = aK
		ao = O
		ap = P
		goto af
	}
	nF = *(*int32)(unsafe.Add(a, _consts[25]))
	if nF != 0 {
		ea = l0
		eb = l1
		ec = l2
		ed = l3
		hi = l4
		hj = a7
		ee = l6
		ef = l7
		eg = l8
		eh = l9
		ei = e
		ej = e
		b0 = aJ
		ek = e
		b1 = bQ
		el = e
		em = e
		en = e
		eo = e
		ep = e
		eq = e
		er = e
		es = aK
		hk = O
		hl = P
		goto ag
	}
	m.StepsLeft = b - 1
	w = Fn26299(m, 16)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto bg
	}
bh:
	if w != 0 {
		goto bi
	}
	h4 = 7
bj:
	if h4 != 0 {
		ea = l0
		eb = l1
		ec = l2
		ed = l3
		hi = l4
		hj = a7
		ee = l6
		ef = l7
		eg = l8
		eh = l9
		ei = e
		ej = -1
		b0 = aJ
		ek = e
		b1 = bQ
		el = e
		em = e
		en = e
		eo = e
		ep = e
		eq = e
		er = e
		es = aK
		hk = O
		hl = P
		goto ag
	}
	m.StepsLeft = b - 1
	h5 = Fn3911(m, 6, 2437, 2438, 2439)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = h5
	if h5 != 0 {
		goto bk
	}
	h6 = -2
bl:
	ea = l0
	eb = l1
	ec = l2
	ed = l3
	hi = l4
	hj = a7
	ee = l6
	ef = l7
	eg = l8
	eh = l9
	ei = e
	ej = h6
	b0 = aJ
	ek = e
	b1 = bQ
	el = e
	em = e
	en = e
	eo = e
	ep = e
	eq = e
	er = e
	es = aK
	hk = O
	hl = P
ag:
	if ej == 0 {
		l = ea
		x = eb
		D = ec
		h7 = ed
		hm = hi
		m4 = hj
		h8 = ee
		h9 = ef
		d = eg
		i = eh
		ia = ei
		c = b0
		et = ek
		y = b1
		ib = el
		ic = em
		id = en
		ie = eo
		ig = ep
		ih = eq
		ii = er
		b2 = es
		ao = hk
		ap = hl
		goto af
	}
	m.StepsLeft = b - 1
	Fn3912(m, b1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	L = b0
	N = 8398022
d:
	m.G0 = L + 96
	m.StepsLeft = b
	return N
a7:
	if uint32(dB) < 1044816030 {
		O = float64(1)
		goto h
	}
	m.StepsLeft = b - 1
	rZ = Fn26181(m, l5, float64(0))
	a = m.M
	b = m.StepsLeft
	O = rZ
	goto h
ba:
	m.StepsLeft = b - 1
	r3 = Fn26183(m, dv, du, 1)
	a = m.M
	b = m.StepsLeft
	O = r3
	goto h
a9:
	m.StepsLeft = b - 1
	r2 = Fn26181(m, dv, du)
	a = m.M
	b = m.StepsLeft
	O = base.F64_neg(r2)
	goto h
a8:
	m.StepsLeft = b - 1
	r1 = Fn26183(m, dv, du, 1)
	a = m.M
	b = m.StepsLeft
	O = base.F64_neg(r1)
	goto h
bb:
	if uint32(dC) < 1045430272 {
		P = l5
		goto i
	}
	m.StepsLeft = b - 1
	r4 = Fn26183(m, l5, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	P = r4
	goto i
bc:
	P = base.F64_sub(l5, l5)
	goto i
bf:
	m.StepsLeft = b - 1
	r8 = Fn26181(m, dx, dw)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(r8)
	goto i
be:
	m.StepsLeft = b - 1
	r7 = Fn26183(m, dx, dw, 1)
	a = m.M
	b = m.StepsLeft
	P = base.F64_neg(r7)
	goto i
bd:
	m.StepsLeft = b - 1
	r6 = Fn26181(m, dx, dw)
	a = m.M
	b = m.StepsLeft
	P = r6
	goto i
a:
	m.StepsLeft = b
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h7
	if i != 0 {
		goto bm
	}
	ij = ia
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 75563612
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ij
	on = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	b3 = Fn3913(m, on, c+44)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if b3 == 0 {
		goto bo
	}
	f = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if i == 0 {
		goto bp
	}
	il = 96
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b4&4 != 0 {
		goto bq
	}
	eu = il
	ev = il
br:
	if b4&16 != 0 {
		goto bs
	}
bt:
	if b4&2 != 0 {
		goto bu
	}
	ew = et
bv:
	if b4&128 == 0 {
		b7 = eu
		b8 = ev
		bk = ew
		goto ah
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = b - 1
	b5 = Fn26286(m, ov)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b6 = Fn9586(m, b5+1)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b6
	if b6 == 0 {
		goto bw
	}
	if b5 != 0 {
		goto bx
	}
by:
	oz = 0
	*(*uint8)(unsafe.Add(a, uint32(b6+b5))) = uint8(oz)
	b7 = eu
	b8 = ev
	bk = ew
ah:
	m5 = float64(65536)
	im = base.I32_trunc_sat_f64_s(base.F64_mul(ao, m5))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = im
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = im
	in = base.I32_trunc_sat_f64_s(base.F64_mul(ap, m5))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = in
	io = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = io - in
	E = c + 56
	if f == io {
		goto ai
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = ip
	if E == ip {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ca = 31
	iq = b9 >> (uint(ca) % 32)
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ir = cb >> (uint(ca) % 32)
	cc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	is = cc >> (uint(ca) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	it = cd >> (uint(ca) % 32)
	ex = b9 ^ iq - iq | (cb ^ ir - ir | (cc ^ is - is | (cd ^ it - it)))
	if ex <= 0 {
		goto aj
	}
	if 32768 <= uint32(ex) {
		goto bz
	}
	cf = cd
	cg = cc
	ch = cb
	ci = b9
bA:
	iu = 0
	iv = cg * ch
	iw = cf * ci
	ix = iw - iv
	if ix < iu {
		goto bB
	}
	iy = ix
bC:
	if uint32(int32(uint32(ch*ch+ci*ci+cg*cg+cf*cf)>>5)) < uint32(iy) {
		goto bD
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(F))) = 65536
	ey = F
bE:
	oC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if oC != 65536 {
		goto ak
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if oD == 65536 {
		iz = 2
		goto bF
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	iz = 3
bF:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 0
	oE = *(*int32)(unsafe.Add(a, uint32(F+16)+4))
	if oE == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = iz
ai:
	m.StepsLeft = b - 1
	oF = Fn20764(m, f, c+36)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ez == 0 {
		goto L
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA == 0 {
		goto L
	}
	oH = *(*int32)(unsafe.Add(a, uint32(eA)+96))
	if oH == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(eA)+88)) = ez
L:
	iA = base.I32_trunc_sat_f64_s(base.F64_mul(hm, float64(64)))
	iB = 300
	m.StepsLeft = b - 1
	oI = Fn20777(m, f, iA, iB, iB)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if oI != 0 {
		goto al
	}
	if b2 != 0 {
		goto bG
	}
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	iC = 0
	if iC < eD {
		goto bI
	}
	iD = iC
bJ:
	cj = 0
	eE = cj
	iE = cj
	ck = cj
	G = cj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck == iD {
		bl = iE
		goto q
	}
	oP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = *(*int32)(unsafe.Add(a, uint32(oP+eE)))
	switch bk {
	case 0:
		goto bL
	case 1:
		goto bM
	case 2:
		goto bN
	case 3:
		goto bO
	default:
		ad = G
	}
e:
	eE = eE + 4
	iE = s
	ck = ck + 1
	G = ad
	goto bK
bg:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 13544
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 13545
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 13546
	goto bh
bi:
	if w != 0 {
		goto bP
	}
	dE = 6
bQ:
	if dE != 0 {
		goto bR
	}
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn20783(m, h, 25219568)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25304792)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25307000)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25233136)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25205272)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25237824)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25238580)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25309184)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25207592)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25237952)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25231400)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25239308)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25302048)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25239944)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25302704)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25304612)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25302232)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25302316)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25302400)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20783(m, h, 25304700)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
bS:
	dF = *(*int32)(unsafe.Add(a, _consts[26]))
	n2 = m.G0
	p = n2 - 432
	m.G0 = p
	bR = 8868957
	bS = 0
	m.StepsLeft = b - 1
	Fn26107(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hs = Fn26278(m, bR, 61)
	a = m.M
	b = m.StepsLeft
	if bR == hs {
		goto bT
	}
	dG = hs - bR
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[27]))))
	if n3 != 0 {
		ba = bS
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, _consts[28]))
	if dH == 0 {
		ba = bS
		goto v
	}
	ht = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ht == 0 {
		ba = bS
		goto v
	}
	dI = ht
	dJ = dH + 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	n4 = Fn26288(m, bR, dI, dG)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		goto bV
	}
bW:
	hv = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hv != 0 {
		dI = hv
		dJ = dJ + 4
		goto bU
	}
	ba = bS
v:
	dK = ba
bX:
	if dK == 0 {
		goto f
	}
	B = dK
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch dL {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto bZ
	case 9:
		d9 = B
		goto am
	default:
	}
	if dL == 32 {
		d9 = B
		goto am
	}
bZ:
	dM = dL
	C = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = dM & 255
	if base.B2i32(hw == 0)|base.B2i32(hw == 58) != 0 {
		goto b1
	}
	bT = p + 288 + C
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(dM)
	bb = B + C
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bb+1))))
	hx = 0
	if base.B2i32(dN == hx)|base.B2i32(dN == 58) == hx {
		goto b2
	}
	hz = C + 1
	bc = hz
	Q = hz + B
w:
	n7 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+288+bc))) = uint8(n7)
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(B == Q)|base.B2i32(n8 != 58) != 0 {
		goto f
	}
	bd = 1
	R = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = R + Q
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if base.B2i32(dQ == 0)|base.B2i32(dQ == 61) != 0 {
		goto b4
	}
	bV = p + 144 + R
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dQ)
	hC = bU + 2
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if base.B2i32(dR == 0)|base.B2i32(dR == 61) != 0 {
		goto b5
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+1))) = uint8(dR)
	hD = bU + 3
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if base.B2i32(dS == 0)|base.B2i32(dS == 61) != 0 {
		goto b6
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+2))) = uint8(dS)
	hE = bU + 4
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	if base.B2i32(dT == 0)|base.B2i32(dT == 61) != 0 {
		goto b7
	}
	*(*uint8)(unsafe.Add(a, uint32(bV+3))) = uint8(dT)
	hF = 4
	dU = R + hF
	if dU != 128 {
		bd = bd + hF
		R = dU
		goto b3
	}
	be = 129
	bf = 128
	ae = dU + Q + 1
x:
	n9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+144+bf))) = uint8(n9)
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(be == 1)|base.B2i32(oa != 61) != 0 {
		goto f
	}
	S = 0
	bg = 1
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = S + ae
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bW+1))))
	switch dV {
	case 0, 9:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto b9
	default:
	}
	if dV == 32 {
		goto an
	}
b9:
	bX = S + p
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(dV)
	hK = bW + 2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	switch dW {
	case 0, 9:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ca
	default:
	}
	if dW == 32 {
		goto ao
	}
ca:
	*(*uint8)(unsafe.Add(a, uint32(bX+1))) = uint8(dW)
	hL = bW + 3
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	switch dX {
	case 0, 9:
		goto ap
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto cb
	default:
	}
	if dX == 32 {
		goto ap
	}
cb:
	*(*uint8)(unsafe.Add(a, uint32(bX+2))) = uint8(dX)
	hM = bW + 4
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	switch dY {
	case 0, 9:
		goto aq
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto cc
	default:
	}
	if dY == 32 {
		goto aq
	}
cc:
	*(*uint8)(unsafe.Add(a, uint32(bX+3))) = uint8(dY)
	hN = 4
	dZ = S + hN
	if dZ != 128 {
		S = dZ
		bg = bg + hN
		goto b8
	}
	bh = 128
	ar = dZ + ae + 1
	bi = 129
y:
	ob = 0
	*(*uint8)(unsafe.Add(a, uint32(bh+p))) = uint8(ob)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch hS {
	case 0, 9:
		goto cd
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto f
	default:
	}
	if hS != 32 {
		goto f
	}
cd:
	if bi == 1 {
		goto f
	}
	hT = p + 288
	hU = p + 144
	if dF == 0 {
		goto j
	}
	d0 = 0
	if base.B2i32(p == d0)|(base.B2i32(hT == d0)|base.B2i32(hU == d0)) != 0 {
		goto j
	}
	d1 = dF + 20
	hV = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	hW = d1 + hV<<2
	if hV == 0 {
		bj = d1
		goto ar
	}
	bY = d1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bY)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	hX = *(*int32)(unsafe.Add(a, uint32(od)+8))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if base.B2i32(d2 == 0)|base.B2i32(d2 != hY) != 0 {
		d6 = d2
		d7 = hY
		goto as
	}
	d3 = hX + 1
	d4 = p + 289
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if bZ == 0 {
		d6 = bZ
		d7 = d5
		goto as
	}
	hZ = 1
	if bZ == d5 {
		d3 = d3 + hZ
		d4 = d4 + hZ
		goto cf
	}
	d6 = bZ
	d7 = d5
as:
	if d6-d7 == 0 {
		bj = bY
		goto ar
	}
	d8 = bY + 4
	if uint32(d8) < uint32(hW) {
		bY = d8
		goto ce
	}
	bj = d8
ar:
	if bj == hW {
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	oe = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(oe)+32))
	if h1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	h2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, h0, 8514638)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if h2 == 0 {
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if h3 == 0 {
		goto j
	}
	og = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	oh = m.T0[h3].(func(*base.Module, int32, int32, int32, int32) int32)(m, og, hU, p, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
j:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if oj == 0 {
		goto f
	}
	d9 = ar
am:
	B = d9 + 1
	goto bY
bP:
	nG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	aq = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, w, 208)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if aq != 0 {
		goto cg
	}
	hr = 64
ch:
	dE = hr
	goto bQ
cg:
	dD = 0
	base.MemoryFill(m, aq+16, dD, int32(188))
	*(*int32)(unsafe.Add(a, uint32(aq)+204)) = 1
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dD
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = 64424509442
	*(*int32)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, _consts[26])) = aq
	hr = dD
	goto ch
bR:
	m.StepsLeft = b - 1
	Fn26300(m, w)
	a = m.M
	b = m.StepsLeft
	goto bS
f:
	m.G0 = p + 432
	h4 = dE
	goto bj
bT:
	dK = 0
	goto bX
ci:
	ba = hu + 1
	goto v
bV:
	hu = dI + dG
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if n5 == 61 {
		goto ci
	}
	goto bW
b1:
	bc = C
	Q = B + C
	goto w
cj:
	bc = 128
	Q = bb + 4
	goto w
ck:
	hB = C + 2
	bc = hB
	Q = hB + B
	goto w
cl:
	hA = C + 3
	bc = hA
	Q = hA + B
	goto w
b2:
	*(*uint8)(unsafe.Add(a, uint32(bT+1))) = uint8(dN)
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	if base.B2i32(dO == 0)|base.B2i32(dO == 58) != 0 {
		goto ck
	}
	*(*uint8)(unsafe.Add(a, uint32(bT+2))) = uint8(dO)
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bb+3))))
	if base.B2i32(dP == 0)|base.B2i32(dP == 58) != 0 {
		goto cl
	}
	*(*uint8)(unsafe.Add(a, uint32(bT+3))) = uint8(dP)
	if C == 124 {
		goto cj
	}
	hy = 4
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(bb+hy))))
	dM = n6
	C = C + hy
	goto b0
b4:
	hJ = R + 1
	be = hJ
	bf = R
	ae = hJ + Q
	goto x
b7:
	hI = 3
	be = bd + hI
	bf = R | hI
	ae = hE
	goto x
b6:
	hH = 2
	be = bd + hH
	bf = R | hH
	ae = hD
	goto x
b5:
	hG = 1
	be = bd + hG
	bf = R | hG
	ae = hC
	goto x
an:
	hR = S + 1
	bh = S
	ar = ae + hR
	bi = hR
	goto y
aq:
	hQ = 3
	bh = S | hQ
	ar = hM
	bi = bg + hQ
	goto y
ap:
	hP = 2
	bh = S | hP
	ar = hL
	bi = bg + hP
	goto y
ao:
	hO = 1
	bh = S | hO
	ar = hK
	bi = bg + hO
	goto y
bk:
	h6 = 0
	goto bl
bm:
	om = *(*int32)(unsafe.Add(a, uint32(i)))
	ij = om & 96
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, _consts[25]))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+8))
	L = c
	N = or
	goto d
bp:
	ik = 96
	b7 = ik
	b8 = ik
	bk = et
	goto ah
bq:
	os = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ot = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eu = ot
	ev = os
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bt
bu:
	ou = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ew = ou
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	L = c
	N = 8475234
	goto d
bx:
	oy = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	base.MemoryCopy(m, b6, oy, b5)
	goto by
bD:
	sa = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = sb
	oA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if oA|oB != 0 {
		goto ak
	}
	ey = E
	goto bE
bz:
	ce = 17 - base.I32_clz(ex)
	cf = cd >> (uint(ce) % 32)
	cg = cc >> (uint(ce) % 32)
	ch = cb >> (uint(ce) % 32)
	ci = b9 >> (uint(ce) % 32)
	goto bA
bB:
	iy = iu - (iv + iw)
	goto bC
al:
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	L = c
	N = 8674555
	goto d
bG:
	m.StepsLeft = b - 1
	oK = Fn20764(m, f, c+40)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eB == 0 {
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	if eC == 0 {
		goto M
	}
	oM = *(*int32)(unsafe.Add(a, uint32(eC)+96))
	if oM == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(eC)+88)) = eB
M:
	m.StepsLeft = b - 1
	oN = Fn20777(m, f, iA, b7, b8)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if oN != 0 {
		goto al
	}
	goto bH
bI:
	iD = eD
	goto bJ
q:
	iH = base.B2i32(eD <= ck)
	iI = 0
	iJ = iH & base.B2i32(G != iI)
	if iH^iJ == iI {
		goto cm
	}
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	L = c
	N = 8759014
	goto d
bN:
	oR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if oR != 1651074869 {
		ad = G
		goto e
	}
	bl = s
	goto q
bM:
	oQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if oQ == 1936353651 {
		bl = s
		goto q
	}
	ad = G
	goto e
bO:
	iF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if iF == 1094992451 {
		bl = s
		goto q
	}
	if G != 0 {
		ad = G
		goto e
	}
	if iF == 1634889070 {
		goto cn
	}
	iG = 0
co:
	ad = iG
	goto e
bL:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cl == 1970170211 {
		bl = s
		goto q
	}
	if G != 0 {
		ad = G
		goto e
	}
	if base.B2i32(cl == 1094992451)|base.B2i32(cl == 1937337698) != 0 {
		ad = s
		goto e
	}
	if cl != 1094995778 {
		ad = 0
		goto e
	}
	ad = s
	goto e
cn:
	iG = s
	goto co
at:
	m.StepsLeft = b - 1
	pI = Fn26286(m, gh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn3482(m, 4, pI)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	k = gh
	aA = ic
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		goto cq
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gl == 0 {
		goto N
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if gm == 0 {
		goto N
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(gm)+96))
	if pQ == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(gm)+88)) = gl
N:
	if aA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	db = Fn9586(m, aA*24)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if db == 0 {
		goto au
	}
	gn = 0
	dc = gn
	dd = al
	gp = gn
	gq = gn
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == aA {
		aB = db
		ma = aA
		goto av
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.StepsLeft = b - 1
	bA = Fn20758(m, f, pS)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	if i != 0 {
		goto ct
	}
cu:
	lM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gr = 0
	if lM&4|base.B2i32(lM&64 == gr)|(base.B2i32(gp == gr)|base.B2i32(bA == gr)) != 0 {
		goto aw
	}
	gs = 0
	X = c + 80
	if base.B2i32(f == gs)|base.B2i32(X == gs) == gs {
		goto cv
	}
ax:
	m.StepsLeft = b - 1
	p1 = Fn20720(m, f, bA, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if p1 != 0 {
		goto cw
	}
	aW = gq + db
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA
	*(*int64)(unsafe.Add(a, uint32(aW+12))) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if lW != 0 {
		goto cx
	}
cy:
	p5 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+40))
	*(*int32)(unsafe.Add(a, uint32(aW+20))) = dc
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = lY
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	switch p7 - 10 {
	case 0, 3:
		lZ = lY
		goto cz
	default:
	}
	lZ = bA
cz:
	dc = dc + 1
	dd = dd + 4
	gp = lZ
	gq = gq + 24
	goto cs
ay:
	gh = d
	J = 0
	goto at
cA:
	m.StepsLeft = b - 1
	n = Fn9586(m, 1024)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if n == 0 {
		goto ay
	}
	o3 = m.G0
	o = o3 - 48
	m.G0 = o
	m.StepsLeft = b - 1
	o4 = Fn26286(m, d)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(o4) {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 75564640
	eG = *(*int32)(unsafe.Add(a, _consts[29]))
	if 4294967293 < uint32(eG-9) {
		goto cC
	}
	iQ = 8
	*(*int32)(unsafe.Add(a, _consts[29])) = iQ
	iR = iQ
	co = eG
cD:
	t = 1
	bm = iR
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = 0
	if base.B2i32(t == iS)|base.B2i32(1 < uint32(bm-7)) == iS {
		goto cE
	}
	if base.B2i32(co == 8)|base.B2i32(bm != 7) == 0 {
		goto cF
	}
	eP = bm
cG:
	if eP == 7 {
		goto cH
	}
	jn = eP
cI:
	jo = 8955191
	switch jn - 2 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	default:
		cK = 9004025
		bw = jo
	}
O:
	m.StepsLeft = b - 1
	Fn3861(m, 7, cK, 0)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cL = Fn13617(m, 8879715, bw)
	a = m.M
	b = m.StepsLeft
	if cL == -1 {
		goto cQ
	}
	m.StepsLeft = b - 1
	pt = Fn26286(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 1024
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = pt + 1
	m.StepsLeft = b - 1
	pu = Fn13630(m, cL, o+36, o+44, o+32, o+40)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if pu == -1 {
		goto cR
	}
	m.StepsLeft = b - 1
	Fn26300(m, cL)
	a = m.M
	b = m.StepsLeft
P:
	kC = 0
	ak = kC
	W = kC
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[30]))))
	kD = 0
	if base.B2i32(fV == kD)|base.B2i32(1023 < W) == kD {
		goto cT
	}
	if 1024 <= W {
		goto cU
	}
	pA = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[31]))) = uint8(pA)
az:
	m.StepsLeft = b - 1
	pE = Fn26286(m, 75563616)
	a = m.M
	b = m.StepsLeft
	if 1024 <= uint32(pE) {
		goto cV
	}
	c4 = 75563616
	if (c4^n)&3 != 0 {
		goto cW
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[31]))
	ll = -2139062144
	if (16843008-c5|c5)&ll != ll {
		gf = c4
		c7 = c5
		c8 = n
		goto aA
	}
	lm = c4
	ln = c5
	gd = n
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = ln
	lo = 4
	lp = gd + lo
	ge = lm + lo
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	lq = -2139062144
	if (16843008-c6|c6)&lq == lq {
		lm = ge
		ln = c6
		gd = lp
		goto cX
	}
	gf = ge
	c7 = c6
	c8 = lp
aA:
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c7)
	if c7&255 == 0 {
		goto Q
	}
	gg = gf + 1
	lr = c8
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = 1
	lt = lr + ls
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	*(*uint8)(unsafe.Add(a, uint32(lt))) = uint8(lu)
	if lu != 0 {
		gg = gg + ls
		lr = lt
		goto cY
	}
Q:
	m.G0 = o + 48
	gh = n
	J = n
	goto at
cm:
	oS = m.G0
	cm = oS - 16
	m.G0 = cm
	if iJ != 0 {
		goto cZ
	}
	aL = bl
c0:
	if base.B2i32(f == 0)|base.B2i32(aL == 0) != 0 {
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if eF == 0 {
		goto z
	}
	iK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if iK <= 0 {
		goto z
	}
	cn = eF
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if oT != aL {
		goto aB
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if iL == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+96))
	oU = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+32))
	if iN == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, iM, 8492859)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if iO == 0 {
		goto A
	}
	oW = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, aL, cm+8)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if oX != 0 {
		goto A
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if oZ&-2 == 14 {
		goto aB
	}
A:
	o0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = o0
z:
	m.G0 = cm + 16
	if bk == 1 {
		goto cA
	}
	goto ay
cZ:
	aL = G
	goto c0
aB:
	iP = cn + 4
	if uint32(iP) < uint32(eF+iK<<2) {
		cn = iP
		goto c1
	}
	goto z
cB:
	m.StepsLeft = b - 1
	Fn3860(m, 8728459, 0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto Q
cC:
	iR = eG
	co = 8
	goto cD
k:
	*(*int32)(unsafe.Add(a, _consts[29])) = az
	t = aT
	bm = az
	j = aU
	goto c
aC:
	aT = z
	aU = as
	az = lx
	goto k
l:
	aT = aQ
	aU = aR
	az = aS
	goto k
aD:
	aQ = lv
	aR = lw
	aS = 5
	goto l
cE:
	as = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
	if z == 0 {
		t = z
		j = as
		goto c
	}
	if z == 27 {
		goto c2
	}
	bp = 6
	iZ = 255
	if base.B2i32(uint32((z+127)&iZ) < 13)|base.B2i32(uint32((z+113)&iZ) < 17) != 0 {
		lx = bp
		goto aC
	}
	if z == 142 {
		goto c3
	}
	if uint32((z+95)&255) <= 62 {
		goto c4
	}
	if uint32((z+16)&255) < 15 {
		goto c5
	}
	if z&240 != 224 {
		t = z
		j = as
		goto c
	}
	cs = j + 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	eM = base.I32_extend8_s(aM)
	if base.B2i32(eM < -95)|base.B2i32(uint32((aM+-64)&255) < 63) != 0 {
		aQ = aM
		aR = cs
		aS = bp
		goto l
	}
	if uint32((eM+3)&255) < 2 {
		lv = aM
		lw = cs
		goto aD
	}
	if -4 < eM {
		t = aM
		j = cs
		goto c
	}
	eN = aM
	eO = cs
aE:
	aQ = eN
	aR = eO
	aS = 7
	goto l
c2:
	bn = j + 2
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	switch bo - 36 {
	case 0:
		goto c6
	case 1, 2, 3:
		t = bo
		j = bn
		goto c
	case 4:
		goto c7
	default:
	}
	if bo != 75 {
		t = bo
		j = bn
		goto c
	}
	aQ = bo
	aR = bn
	aS = 4
	goto l
c7:
	iV = 3
	iW = 73
	iX = j + iV
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d))))
	if iY != iW {
		t = iY
		j = iX
		goto c
	}
	aT = iW
	aU = iX
	az = iV
	goto k
c6:
	eH = j + 3
	iT = 66
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+d))))
	if eI == iT {
		goto c8
	}
	iU = 64
	if eI != iU {
		t = eI
		j = eH
		goto c
	}
	aT = iU
	aU = eH
	az = 2
	goto k
c8:
	aT = iT
	aU = eH
	az = 1
	goto k
c3:
	cp = j + 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	if uint32((at+32)&255) < 29 {
		aQ = at
		aR = cp
		aS = bp
		goto l
	}
	i0 = base.I32_extend8_s(at)
	if base.B2i32(i0 < -95)|base.B2i32(uint32((at+-64)&255) < 63) != 0 {
		aQ = at
		aR = cp
		aS = bp
		goto l
	}
	if -32 <= i0 {
		t = at
		j = cp
		goto c
	}
	eN = at
	eO = cp
	goto aE
c4:
	bq = j + 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(as+d))))
	if uint32((U+16)&255) < 15 {
		lv = U
		lw = bq
		goto aD
	}
	if uint32((U+95)&255) < 63 {
		eN = U
		eO = bq
		goto aE
	}
	if U&240 == 224 {
		goto c9
	}
	if 160 <= uint32(U) {
		t = U
		j = bq
		goto c
	}
	aT = U
	aU = bq
	az = bp
	goto k
c9:
	i1 = 7
	*(*int32)(unsafe.Add(a, _consts[29])) = i1
	V = U
	eJ = i1
	cq = bq
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(eJ != 7)|base.B2i32(uint32(V) < 64) != 0 {
		t = V
		bm = eJ
		j = cq
		goto c
	}
	eK = 7
	if uint32(V) < 129 {
		cr = eK
		goto R
	}
	i2 = 142
	if base.B2i32(V != i2)&base.B2i32(uint32(V) < 160)|base.B2i32(uint32(V) < uint32(i2)) == 0 {
		goto db
	}
	eL = 6
dc:
	*(*int32)(unsafe.Add(a, _consts[29])) = eL
	cr = eL
R:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+d))))
	V = o6
	eJ = cr
	cq = cq + 1
	goto da
db:
	if uint32(V) < 253 {
		cr = eK
		goto R
	}
	if V == 255 {
		cr = eK
		goto R
	}
	eL = 5
	goto dc
c5:
	lx = 5
	goto aC
cF:
	*(*int32)(unsafe.Add(a, _consts[29])) = co
	eP = co
	goto cG
cH:
	ct = 8892061
	cu = 0
	m.StepsLeft = b - 1
	Fn26107(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i3 = Fn26278(m, ct, 61)
	a = m.M
	b = m.StepsLeft
	if ct == i3 {
		goto dd
	}
	eQ = i3 - ct
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[32]))))
	if o7 != 0 {
		br = cu
		goto B
	}
	eR = *(*int32)(unsafe.Add(a, _consts[28]))
	if eR == 0 {
		br = cu
		goto B
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if i4 == 0 {
		br = cu
		goto B
	}
	eS = i4
	eT = eR + 4
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	o8 = Fn26288(m, ct, eS, eQ)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto df
	}
dg:
	i6 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if i6 != 0 {
		eS = i6
		eT = eT + 4
		goto de
	}
	br = cu
B:
	eU = br
dh:
	if eU != 0 {
		af = eU
		goto S
	}
	cv = 8909944
	cw = 0
	m.StepsLeft = b - 1
	Fn26107(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i7 = Fn26278(m, cv, 61)
	a = m.M
	b = m.StepsLeft
	if cv == i7 {
		goto di
	}
	eV = i7 - cv
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[33]))))
	if pa != 0 {
		bs = cw
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, _consts[28]))
	if eW == 0 {
		bs = cw
		goto C
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if i8 == 0 {
		bs = cw
		goto C
	}
	eX = i8
	eY = eW + 4
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pb = Fn26288(m, cv, eX, eV)
	a = m.M
	b = m.StepsLeft
	if pb == 0 {
		goto dk
	}
dl:
	ja = *(*int32)(unsafe.Add(a, uint32(eY)))
	if ja != 0 {
		eX = ja
		eY = eY + 4
		goto dj
	}
	bs = cw
C:
	eZ = bs
dm:
	if eZ != 0 {
		af = eZ
		goto S
	}
	cx = 8903382
	cy = 0
	m.StepsLeft = b - 1
	Fn26107(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jb = Fn26278(m, cx, 61)
	a = m.M
	b = m.StepsLeft
	if cx == jb {
		goto dn
	}
	e0 = jb - cx
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[34]))))
	if pd != 0 {
		bt = cy
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if e1 == 0 {
		bt = cy
		goto D
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e1)))
	if jc == 0 {
		bt = cy
		goto D
	}
	e2 = jc
	e3 = e1 + 4
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pe = Fn26288(m, cx, e2, e0)
	a = m.M
	b = m.StepsLeft
	if pe == 0 {
		goto dp
	}
dq:
	je = *(*int32)(unsafe.Add(a, uint32(e3)))
	if je != 0 {
		e2 = je
		e3 = e3 + 4
		goto do
	}
	bt = cy
D:
	e4 = bt
dr:
	if e4 != 0 {
		af = e4
		goto S
	}
	bu = 5
T:
	*(*int32)(unsafe.Add(a, _consts[29])) = bu
	jn = bu
	goto cI
S:
	jf = 6
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jg = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if base.B2i32(e5 == 0)|base.B2i32(e5 != jg) != 0 {
		e9 = e5
		fa = jg
		goto aF
	}
	e6 = af + 1
	e7 = 8867510
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if cz == 0 {
		e9 = cz
		fa = e8
		goto aF
	}
	jh = 1
	if cz == e8 {
		e6 = e6 + jh
		e7 = e7 + jh
		goto ds
	}
	e9 = cz
	fa = e8
aF:
	if e9-fa == 0 {
		bu = jf
		goto T
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if base.B2i32(fb == 0)|base.B2i32(fb != ji) != 0 {
		ff = fb
		fg = ji
		goto aG
	}
	fc = af + 1
	fd = 8735920
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if cA == 0 {
		ff = cA
		fg = fe
		goto aG
	}
	jj = 1
	if cA == fe {
		fc = fc + jj
		fd = fd + jj
		goto dt
	}
	ff = cA
	fg = fe
aG:
	if ff-fg == 0 {
		bu = jf
		goto T
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if base.B2i32(fh == 0)|base.B2i32(fh != jk) != 0 {
		fl = fh
		fm = jk
		goto aH
	}
	fi = af + 1
	fj = 8895039
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if cB == 0 {
		fl = cB
		fm = fk
		goto aH
	}
	jl = 1
	if cB == fk {
		fi = fi + jl
		fj = fj + jl
		goto du
	}
	fl = cB
	fm = fk
aH:
	if fl-fm != 0 {
		goto dv
	}
	jm = 6
dw:
	bu = jm
	goto T
dd:
	eU = 0
	goto dh
dx:
	br = i5 + 1
	goto B
df:
	i5 = eS + eQ
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if o9 == 61 {
		goto dx
	}
	goto dg
di:
	eZ = 0
	goto dm
dy:
	bs = i9 + 1
	goto C
dk:
	i9 = eX + eV
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if pc == 61 {
		goto dy
	}
	goto dl
dn:
	e4 = 0
	goto dr
dz:
	bt = jd + 1
	goto D
dp:
	jd = e2 + e0
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if pf == 61 {
		goto dz
	}
	goto dq
dv:
	jm = 5
	goto dw
cJ:
	cK = 9004048
	bw = 8502366
	goto O
aI:
	cC = 75564640
	fn = 1024
	if (cC^d)&3 != 0 {
		goto dA
	}
	if d&3 == 0 {
		goto dB
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(jr)
	if jr == 0 {
		goto dC
	}
	js = 75564641
	jt = 1023
	ju = 0
	fo = d + 1
	if base.B2i32(fo&3 == ju)|0 == ju {
		goto dD
	}
	ag = jt
	au = fo
	ah = js
	bv = 1
E:
	if bv == 0 {
		fz = ah
		goto aJ
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if pk == 0 {
		goto dE
	}
	if uint32(ag) < 4 {
		cF = ag
		fv = au
		cG = ah
		goto aK
	}
	fr = ag
	cD = au
	cE = ah
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cD)))
	jF = -2139062144
	if (16843008-fs|fs)&jF != jF {
		jI = fr
		jJ = cD
		jK = cE
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fs
	ft = 4
	jG = cE + ft
	jH = cD + ft
	fu = fr - ft
	if 3 < uint32(fu) {
		fr = fu
		cD = jH
		cE = jG
		goto dF
	}
	cF = fu
	fv = jH
	cG = jG
aK:
	if cF == 0 {
		fz = cG
		goto aJ
	}
	jI = cF
	jJ = fv
	jK = cG
dG:
	fw = jI
	fx = jJ
	cH = jK
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(jL)
	if jL == 0 {
		goto dI
	}
	fy = 1
	jM = cH + fy
	jN = fw - fy
	if jN != 0 {
		fw = jN
		fx = fx + fy
		cH = jM
		goto dH
	}
	fz = jM
aJ:
	ai = 0
	av = fz
m:
	if ai != 0 {
		goto dJ
	}
dK:
	jO = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(jO)
	if jq == jO {
		goto P
	}
	jP = 75563616
	jQ = 75564640
	cI = *(*int32)(unsafe.Add(a, _consts[30]))
	jR = -2139062144
	if (16843008-cI|cI)&jR != jR {
		jX = jQ
		fC = cI
		fD = jP
		goto dL
	}
	jS = jQ
	jT = cI
	fA = jP
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jT
	jU = 4
	jV = fA + jU
	fB = jS + jU
	cJ = *(*int32)(unsafe.Add(a, uint32(fB)))
	jW = -2139062144
	if (16843008-cJ|cJ)&jW == jW {
		jS = fB
		jT = cJ
		fA = jV
		goto dM
	}
	jX = fB
	fC = cJ
	fD = jV
dL:
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(fC)
	if fC&255 == 0 {
		goto dN
	}
	fE = jX + 1
	jY = fD
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = 1
	j0 = jY + jZ
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(j1)
	if j1 != 0 {
		fE = fE + jZ
		jY = j0
		goto dO
	}
dN:
	goto az
aL:
	jq = 1
	goto aI
cL:
	m.StepsLeft = b - 1
	Fn3861(m, 7, 9001873, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3860(m, 9001847, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	goto aL
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	m.StepsLeft = b - 1
	Fn3861(m, 7, 9002162, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto aL
cN:
	cK = 9004005
	bw = 8867515
	goto O
cM:
	jp = 0
	m.StepsLeft = b - 1
	Fn3861(m, 7, 9004154, jp)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	jq = jp
	goto aI
cK:
	cK = 9004078
	bw = jo
	goto O
dA:
	cF = fn
	fv = d
	cG = cC
	goto aK
dB:
	ag = fn
	au = d
	ah = cC
	bv = 1
	goto E
dC:
	ai = fn
	av = cC
	goto m
dD:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(jv)
	if jv == 0 {
		ai = jt
		av = js
		goto m
	}
	jw = 75564642
	jx = 1022
	jy = 0
	fp = d + 2
	if base.B2i32(fp&3 == jy)|0 != jy {
		ag = jx
		au = fp
		ah = jw
		bv = 1
		goto E
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(jz)
	if jz == 0 {
		ai = jx
		av = jw
		goto m
	}
	jA = 3
	jB = 75564643
	jC = 1021
	jD = 0
	fq = d + jA
	if base.B2i32(fq&jA == jD)|0 != jD {
		ag = jC
		au = fq
		ah = jB
		bv = 1
		goto E
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(jE)
	if jE == 0 {
		ai = jC
		av = jB
		goto m
	}
	ag = 1020
	au = d + 4
	ah = 75564644
	bv = 1
	goto E
dE:
	ai = ag
	av = ah
	goto m
dI:
	ai = fw
	av = cH
	goto m
dJ:
	base.MemoryFill(m, av, int32(0), ai)
	goto dK
cQ:
	m.StepsLeft = b - 1
	Fn3860(m, 8545428, 0)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, _consts[42]))
	if pn == 28 {
		goto dP
	}
dQ:
	fF = 75564640
	if (d^fF)&3 != 0 {
		goto dR
	}
	if d&3 == 0 {
		aw = d
		aN = fF
		goto F
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(j2)
	if j2 == 0 {
		goto r
	}
	pq = 75564641
	fG = d + 1
	if fG&3 == 0 {
		goto dS
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(j3)
	if j3 == 0 {
		goto r
	}
	pr = 75564642
	fH = d + 2
	if fH&3 == 0 {
		goto dT
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(j4)
	if j4 == 0 {
		goto r
	}
	j5 = 3
	ps = 75564643
	fI = d + j5
	if fI&j5 == 0 {
		goto dU
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(j6)
	if j6 == 0 {
		goto r
	}
	aw = d + 4
	aN = 75564644
F:
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	j7 = -2139062144
	if (16843008-cM|cM)&j7 != j7 {
		fL = aw
		cO = cM
		cP = aN
		goto aM
	}
	j8 = aw
	j9 = cM
	fJ = aN
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = j9
	ka = 4
	kb = fJ + ka
	fK = j8 + ka
	cN = *(*int32)(unsafe.Add(a, uint32(fK)))
	kc = -2139062144
	if (16843008-cN|cN)&kc == kc {
		j8 = fK
		j9 = cN
		fJ = kb
		goto dV
	}
	fL = fK
	cO = cN
	cP = kb
aM:
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(cO)
	if cO&255 == 0 {
		goto r
	}
	fM = fL + 1
	kd = cP
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = 1
	kf = kd + ke
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(kg)
	if kg != 0 {
		fM = fM + ke
		kd = kf
		goto dW
	}
r:
	goto P
dP:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8879715
	m.StepsLeft = b - 1
	Fn3860(m, 9041746, o+16)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto dQ
dR:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fL = d
	cO = pp
	cP = fF
	goto aM
dS:
	aw = fG
	aN = pq
	goto F
dT:
	aw = fH
	aN = pr
	goto F
dU:
	aw = fI
	aN = ps
	goto F
G:
	m.StepsLeft = b - 1
	Fn3860(m, cQ, 0)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	H = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if (H^aj)&3 != 0 {
		goto dX
	}
	if H&3 == 0 {
		ax = H
		aO = aj
		goto H
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ki)
	if ki == 0 {
		goto s
	}
	kj = 1
	kk = aj + kj
	fN = H + kj
	if fN&3 == 0 {
		goto dY
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(kk))) = uint8(kl)
	if kl == 0 {
		goto s
	}
	km = 2
	kn = aj + km
	fO = H + km
	if fO&3 == 0 {
		goto dZ
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(ko)
	if ko == 0 {
		goto s
	}
	fP = 3
	kp = aj + fP
	fQ = H + fP
	if fQ&fP == 0 {
		goto d0
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	*(*uint8)(unsafe.Add(a, uint32(kp))) = uint8(kq)
	if kq == 0 {
		goto s
	}
	kr = 4
	ax = H + kr
	aO = aj + kr
H:
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	ks = -2139062144
	if (16843008-cR|cR)&ks != ks {
		fT = ax
		cT = cR
		cU = aO
		goto aN
	}
	kt = ax
	ku = cR
	fR = aO
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = ku
	kv = 4
	kw = fR + kv
	fS = kt + kv
	cS = *(*int32)(unsafe.Add(a, uint32(fS)))
	kx = -2139062144
	if (16843008-cS|cS)&kx == kx {
		kt = fS
		ku = cS
		fR = kw
		goto d1
	}
	fT = fS
	cT = cS
	cU = kw
aN:
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cT)
	if cT&255 == 0 {
		goto s
	}
	fU = fT + 1
	ky = cU
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = 1
	kA = ky + kz
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(kB)
	if kB != 0 {
		fU = fU + kz
		ky = kA
		goto d2
	}
s:
	m.StepsLeft = b - 1
	Fn26300(m, cL)
	a = m.M
	b = m.StepsLeft
	goto P
d3:
	cQ = 9023356
	goto G
cR:
	kh = *(*int32)(unsafe.Add(a, _consts[42]))
	switch kh - 25 {
	case 0:
		goto d4
	case 1, 2:
		goto d5
	case 3:
		cQ = 8661115
		goto G
	default:
	}
	if kh == 1 {
		goto d3
	}
d5:
	cQ = 8614792
	goto G
d4:
	cQ = 8661086
	goto G
dX:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	fT = H
	cT = px
	cU = aj
	goto aN
dY:
	ax = fN
	aO = kk
	goto H
dZ:
	ax = fO
	aO = kn
	goto H
d0:
	ax = fQ
	aO = kp
	goto H
aO:
	ak = kZ + 1
	W = k0
	goto cS
I:
	kS = bx << 3
	I = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[43])))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+uint32(_consts[44]))))
	if cY == 0 {
		goto d6
	}
	if uint32(I-110) < 13 {
		goto d7
	}
	kU = I
d8:
	if cZ != 0 {
		goto d9
	}
	kV = I
ea:
	by = kV
U:
	f4 = by & 255
	if 127 < uint32(f4) {
		goto eb
	}
	kW = 225
ec:
	pB = base.B2i32(uint32(f4) < 159)
	if uint32(f4) < 159 {
		goto ed
	}
	kX = 130
ee:
	pC = by + kX ^ 128
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[45]))) = uint8(pC)
	if uint32(kT) < 160 {
		goto ef
	}
	kY = -176
eg:
	pD = (kY+kT)<<1 - pB ^ 128
	*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[31]))) = uint8(pD)
	kZ = cX
	k0 = W + 2
	goto aO
aP:
	cX = ak + fW
	cY = fW
	cZ = fX
	goto I
cT:
	if fV != 142 {
		*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[31]))) = uint8(fV)
		kZ = ak
		k0 = W + 1
		goto aO
	}
	fW = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[39]))))
	fX = 0
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[40]))))
	if py != 142 {
		goto aP
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[41]))))
	if kE&254 != 222 {
		goto aP
	}
	fY = ak + 3
	if kE != 222 {
		cX = fY
		cY = fW
		cZ = base.B2i32(uint32((bx+54)&255) < 5)
		goto I
	}
	if !(uint32((bx+74)&255) < 15) {
		cX = fY
		cY = base.B2i32(bx != 179) & base.B2i32(uint32((bx+49)&255) < 251)
		cZ = fX
		goto I
	}
	cX = fY
	cY = 0
	cZ = fX
	goto I
cU:
	m.StepsLeft = b - 1
	Fn3860(m, 8421294, 0)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	kF = 75563616
	kG = 75564640
	cV = *(*int32)(unsafe.Add(a, _consts[30]))
	kH = -2139062144
	if (16843008-cV|cV)&kH != kH {
		kN = kG
		f1 = cV
		f2 = kF
		goto eh
	}
	kI = kG
	kJ = cV
	fZ = kF
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = kJ
	kK = 4
	kL = fZ + kK
	f0 = kI + kK
	cW = *(*int32)(unsafe.Add(a, uint32(f0)))
	kM = -2139062144
	if (16843008-cW|cW)&kM == kM {
		kI = f0
		kJ = cW
		fZ = kL
		goto ei
	}
	kN = f0
	f1 = cW
	f2 = kL
eh:
	*(*uint8)(unsafe.Add(a, uint32(f2))) = uint8(f1)
	if f1&255 == 0 {
		goto ej
	}
	f3 = kN + 1
	kO = f2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = 1
	kQ = kO + kP
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(kR)
	if kR != 0 {
		f3 = f3 + kP
		kO = kQ
		goto ek
	}
ej:
	goto az
d6:
	if base.B2i32(12 < uint32(I-110))&base.B2i32(30 <= uint32(I-74)) == 0 {
		goto el
	}
	if base.B2i32(I != 69)&base.B2i32(I != 131) != 0 {
		by = I
		goto U
	}
	by = 148
	goto U
el:
	by = I + 1
	goto U
d7:
	kU = I + 2
	goto d8
d9:
	kV = kU
	goto ea
eb:
	kW = 224
	goto ec
ed:
	kX = kW
	goto ee
ef:
	kY = -112
	goto eg
cV:
	m.StepsLeft = b - 1
	Fn3860(m, 8417381, 0)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	if (d^n)&3 != 0 {
		goto em
	}
	if d&3 == 0 {
		ay = d
		aP = n
		goto J
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k1)
	if k1 == 0 {
		goto t
	}
	k2 = 1
	k3 = n + k2
	f5 = d + k2
	if f5&3 == 0 {
		goto en
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(k4)
	if k4 == 0 {
		goto t
	}
	k5 = 2
	k6 = n + k5
	f6 = d + k5
	if f6&3 == 0 {
		goto eo
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(k7)
	if k7 == 0 {
		goto t
	}
	f7 = 3
	k8 = n + f7
	f8 = d + f7
	if f8&f7 == 0 {
		goto ep
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	*(*uint8)(unsafe.Add(a, uint32(k8))) = uint8(k9)
	if k9 == 0 {
		goto t
	}
	la = 4
	ay = d + la
	aP = n + la
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lb = -2139062144
	if (16843008-c0|c0)&lb != lb {
		gb = ay
		c2 = c0
		c3 = aP
		goto aQ
	}
	lc = ay
	ld = c0
	f9 = aP
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = ld
	le = 4
	lf = f9 + le
	ga = lc + le
	c1 = *(*int32)(unsafe.Add(a, uint32(ga)))
	lg = -2139062144
	if (16843008-c1|c1)&lg == lg {
		lc = ga
		ld = c1
		f9 = lf
		goto eq
	}
	gb = ga
	c2 = c1
	c3 = lf
aQ:
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(c2)
	if c2&255 == 0 {
		goto t
	}
	gc = gb + 1
	lh = c3
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = 1
	lj = lh + li
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(lk)
	if lk != 0 {
		gc = gc + li
		lh = lj
		goto er
	}
t:
	goto Q
em:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gb = d
	c2 = pG
	c3 = n
	goto aQ
en:
	ay = f5
	aP = k3
	goto J
eo:
	ay = f6
	aP = k6
	goto J
ep:
	ay = f8
	aP = k8
	goto J
cW:
	pH = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	gf = c4
	c7 = pH
	c8 = n
	goto aA
n:
	*(*int32)(unsafe.Add(a, uint32(al+aA<<2))) = a6
	k = a5
	aA = aA + 1
	goto cp
b:
	rX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if rX == 1937337698 {
		goto es
	}
	m2 = r
et:
	a5 = k + v
	a6 = m2
	goto n
V:
	if hf != 59 {
		goto eu
	}
	r = hg
	v = hh + 1
	goto b
aR:
	hf = m0
	hg = m1
	hh = 8
	goto V
ev:
	mY = gi
	dt = 0
	bL = 3
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 8 {
		m0 = mY
		m1 = dt
		goto aR
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(k+bL))))
	if uint32((bM-65)&255) < 6 {
		goto ex
	}
	if uint32((bM-97)&255) < 6 {
		goto ey
	}
	if 9 < uint32((bM-48)&255) {
		hf = bM
		hg = dt
		hh = bL
		goto V
	}
	he = -48
aS:
	mZ = bM + he
	mY = mZ
	dt = mZ + dt<<4
	bL = bL + 1
	goto ew
aT:
	bK = 1
	K = mU & 255
	if uint32(K) < 192 {
		r = K
		v = bK
		goto b
	}
	if uint32(K) <= 223 {
		goto ez
	}
	if 239 < uint32(K) {
		r = K
		v = bK
		goto b
	}
	mW = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if mW&192 != 128 {
		r = K
		v = bK
		goto b
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if mX&192 != 128 {
		r = K
		v = bK
		goto b
	}
	r = mX&63 | (mW<<6&4032 | K<<12&61440)
	v = 3
	goto b
cq:
	switch bk {
	case 0:
		goto eA
	case 1:
		goto eB
	case 2:
		goto eC
	default:
	}
	a5 = k + 1
	a6 = u
	goto n
eC:
	gk = k + 1
	if uint32(u) < 161 {
		a5 = gk
		a6 = u
		goto n
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if lL == 0 {
		a5 = gk
		a6 = u
		goto n
	}
	a5 = k + 2
	a6 = u<<8 | lL
	goto n
eB:
	if 93 < uint32((u+95)&255) {
		goto eD
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if u&1 != 0 {
		goto eE
	}
	lE = 125
eF:
	lF = lD&127 + lE
	lG = u & 127
	if 94 < uint32(lG) {
		goto eG
	}
	lH = 129
eH:
	pP = base.I32_div_s(base.I32_extend8_s(lG-33), int32(2))
	lI = k + 1
	lJ = lF | (lH+base.I32_extend8_s(pP))<<8 + base.B2i32(126 < uint32(lF))
	lK = base.B2i32(lD != 0)
eI:
	a5 = lI + lK
	a6 = lJ
	goto n
eA:
	if u != 38 {
		mU = u
		goto aT
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if pK == 35 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 80
	aV = 0
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = 38
	if aV == 9 {
		goto eL
	}
	lA = 1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV+lA))))
	if gj == 0 {
		r = lz
		v = lA
		goto b
	}
	lB = c + 80 + aV
	if gj == 59 {
		goto eM
	}
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(gj)
	aV = aV + 1
	goto eK
eJ:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gi&223 == 88 {
		goto ev
	}
	ly = gi
	c9 = 0
	bz = 2
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 8 {
		m0 = ly
		m1 = c9
		goto aR
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k+bz))))
	if 9 < uint32((da-48)&255) {
		hf = da
		hg = c9
		hh = bz
		goto V
	}
	ly = da
	c9 = c9*10 + da - 48
	bz = bz + 1
	goto eN
eL:
	r = lz
	v = 1
	goto b
eM:
	pL = 0
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(pL)
	m.StepsLeft = b - 1
	lC = Fn26262(m, c+72, 57763808, 252, 8, 2436)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	if lC != 0 {
		pO = *(*int32)(unsafe.Add(a, uint32(lC)+4))
		r = pO
		v = aV + 2
		goto b
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	mU = pN
	goto aT
eD:
	lI = k
	lJ = u
	lK = 1
	goto eI
eE:
	lE = 31
	goto eF
eG:
	lH = 193
	goto eH
av:
	mb = D >> 31
	qb = D ^ mb - mb
	aX = 0
	mc = D & 16777215
	m6 = base.F64_convert_i32_s(b8)
	bN = base.F64_convert_i32_s(h9)
	bO = base.F64_convert_i32_s(h8)
	dy = base.F64_convert_i32_s(b7)
	aC = aX
	aY = aX
	bD = aX
	am = aX
	aD = aX
	aZ = id
	Y = ie
	Z = ig
	aE = ih
	aF = ii
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != ma {
		goto eP
	}
	m.StepsLeft = b - 1
	Fn9526(m, al)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if aB != 0 {
		goto eQ
	}
eR:
	if i == 0 {
		goto W
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if rG&16 == 0 {
		goto W
	}
	mT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if mT == 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_mul(dy, base.F64_convert_i32_s(am-bD)), float64(19200))
	m.StepsLeft = b - 1
	rH = Fn26252(m, mT+Y, 8670631, c)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
W:
	if x != 0 {
		goto eS
	}
eT:
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn20769(m, rJ)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	if b2 != 0 {
		goto eU
	}
eV:
	if J != 0 {
		goto eW
	}
eX:
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	L = c
	N = 0
	goto d
cr:
	aB = ib
	ma = 0
	goto av
au:
	m.StepsLeft = b - 1
	Fn9526(m, al)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, J)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	L = c
	N = 8425846
	goto d
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	goto ax
ct:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pU&8 != 0 {
		goto aw
	}
	goto cu
cv:
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(f)+96))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(pW)+76))
	if lN != 0 {
		goto eY
	}
eZ:
	goto ax
eY:
	m.StepsLeft = b - 1
	pX = m.T0[lN].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, gp, bA, X)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	if pX == 0 {
		goto e0
	}
e1:
	goto eZ
e0:
	de = *(*int32)(unsafe.Add(a, uint32(f)+88))
	sc = int64(*(*int32)(unsafe.Add(a, uint32(de)+16)))
	sd = int64(*(*int32)(unsafe.Add(a, uint32(X))))
	nn = sc * sd
	no = 63
	np = 32768
	nq = 16
	hn = int64(uint64(nn+nn>>(uint(no)%64)+np) >> (uint(nq) % 64))
	bB = base.I32_wrap_i64(hn)
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	se = int64(*(*int32)(unsafe.Add(a, uint32(de)+20)))
	sf = int64(*(*int32)(unsafe.Add(a, uint32(X)+4)))
	nr = se * sf
	ho = int64(uint64(nr+nr>>(uint(no)%64)+np) >> (uint(nq) % 64))
	bC = base.I32_wrap_i64(ho)
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bC
	ns = int64(*(*uint16)(unsafe.Add(a, uint32(de)+12)))
	if uint64(ns) <= 24 {
		goto e2
	}
	lQ = bB
e3:
	nu = int64(*(*uint16)(unsafe.Add(a, uint32(de)+14)))
	if uint64(nu) <= 24 {
		goto e4
	}
	lT = bC
e5:
	lU = 32
	lV = -64
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = (lT + lU) & lV
	*(*int32)(unsafe.Add(a, uint32(X))) = (lQ + lU) & lV
	goto e1
e2:
	df = 0
	pZ = base.B2i32(bB < df)
	if bB < df {
		goto e6
	}
	nt = hn & 4294967295
e7:
	sg = base.I64_div_u_s(nt*ns+12, int64(25))
	lO = base.I32_wrap_i64(sg)
	if bB < df {
		goto e8
	}
	lP = lO
e9:
	lQ = lP
	goto e3
e6:
	nt = 0 - base.I64_extend32_s(hn)
	goto e7
e8:
	lP = df - lO
	goto e9
e4:
	dg = 0
	p0 = base.B2i32(bC < dg)
	if bC < dg {
		goto fa
	}
	nv = ho & 4294967295
fb:
	sh = base.I64_div_u_s(nv*nu+12, int64(25))
	lR = base.I32_wrap_i64(sh)
	if bC < dg {
		goto fc
	}
	lS = lR
fd:
	lT = lS
	goto e5
fa:
	nv = 0 - base.I64_extend32_s(ho)
	goto fb
fc:
	lS = dg - lR
	goto fd
cw:
	m.StepsLeft = b - 1
	Fn9526(m, db)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	goto au
cx:
	lX = aW - 20
	p4 = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = p4 + lW
	goto cy
aU:
	if J != 0 {
		goto fe
	}
ff:
	m.StepsLeft = b - 1
	Fn9526(m, al)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, aB)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	L = c
	N = 8395801
	goto d
aV:
	if J != 0 {
		goto fg
	}
fh:
	m.StepsLeft = b - 1
	Fn9526(m, al)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, aB)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	L = c
	N = 8651397
	goto d
eP:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gt == 0 {
		goto X
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu == 0 {
		goto X
	}
	qc = *(*int32)(unsafe.Add(a, uint32(gu)+96))
	if qc == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+88)) = gt
X:
	md = 0
	a0 = aB + aY*24
	qd = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	qe = *(*int32)(unsafe.Add(a, uint32(al+qd<<2)))
	switch qe - 10 {
	case 0:
		goto fi
	default:
	case 3:
		g5 = aC
		g6 = bD
		g7 = md
		g8 = aD
		g9 = aZ
		ha = Y
		hb = Z
		hc = aE
		hd = aF
		goto aW
	}
	me = *(*int32)(unsafe.Add(a, uint32(a0)))
	mf = 0
	if base.B2i32(i == mf)|base.B2i32(aY == mf) != 0 {
		gz = Y
		gA = Z
		goto aX
	}
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if qf&16 == 0 {
		gz = Y
		gA = Z
		goto aX
	}
	if Z == 0 {
		goto fj
	}
	mh = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if Y+20 <= Z {
		gx = mh
		dh = Y
		gy = Z
		goto aY
	}
	mi = Z + 100
	m.StepsLeft = b - 1
	gw = Fn3921(m, mh, mi)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gw
	if gw == 0 {
		goto aU
	}
	gx = gw
	dh = Y
	gy = mi
aY:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_div(base.F64_mul(dy, base.F64_convert_i32_s(am-bD)), float64(19200))
	m.StepsLeft = b - 1
	qi = Fn26252(m, gx+dh, 9056888, c+16)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	gz = qi + dh
	gA = gy
aX:
	m.StepsLeft = b - 1
	qk = Fn20720(m, f, me, 0)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if qk != 0 {
		goto aV
	}
	mj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if x == 0 {
		gE = aC
		gF = aD
		gG = aE
		gH = aF
		goto aZ
	}
	gB = am + mj
	qm = *(*int32)(unsafe.Add(a, uint32(T)+32))
	gC = qm + am
	qn = *(*int32)(unsafe.Add(a, uint32(T)+36))
	di = aZ - qn
	qo = *(*int32)(unsafe.Add(a, uint32(T)+28))
	gD = di + qo
	if aY == 0 {
		goto fk
	}
	if aC < gD {
		goto fl
	}
	mk = aC
fm:
	if aD < gB {
		goto fn
	}
	ml = aD
fo:
	if di < aE {
		goto fp
	}
	mm = aE
fq:
	if gC < aF {
		goto fr
	}
	mn = aF
fs:
	gE = mk
	gF = ml
	gG = mm
	gH = mn
aZ:
	qp = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if b2 != 0 {
		goto ft
	}
fu:
	g5 = gE
	g6 = am
	g7 = am + mj
	g8 = gF
	g9 = aZ + qp
	ha = gz
	hb = gA
	hc = gG
	hd = gH
aW:
	aC = g5
	aY = aY + 1
	bD = g6
	am = g7
	aD = g8
	aZ = g9
	Y = ha
	Z = hb
	aE = hc
	aF = hd
	goto eO
fi:
	g5 = aC
	g6 = bD
	g7 = md
	g8 = aD
	g9 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_div(base.F64_mul(base.F64_mul(base.F64_mul(hm, m4), float64(64)), float64(300)), float64(72)), base.F64_convert_i32_s(aZ))) & -64
	ha = Y
	hb = Z
	hc = aE
	hd = aF
	goto aW
fj:
	mg = 100
	m.StepsLeft = b - 1
	gv = Fn9586(m, mg)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gv
	if gv != 0 {
		gx = gv
		dh = 0
		gy = mg
		goto aY
	}
	goto aU
fk:
	gE = gD
	gF = gB
	gG = di
	gH = gC
	goto aZ
fl:
	mk = gD
	goto fm
fn:
	ml = gB
	goto fo
fp:
	mm = di
	goto fq
fr:
	mn = gC
	goto fs
ft:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if gI == 0 {
		goto Y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ == 0 {
		goto Y
	}
	qq = *(*int32)(unsafe.Add(a, uint32(gJ)+96))
	if qq == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+88)) = gI
Y:
	m.StepsLeft = b - 1
	qr = Fn20720(m, f, me, int32(uint32(D)>>19)&4096)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto aV
	}
	qt = m.G0
	dj = qt - 16
	m.G0 = dj
	mo = 0
	a1 = c + 72
	if base.B2i32(T == mo)|base.B2i32(a1 == mo) != 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if bE == 0 {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if dk != 1398163232 {
		goto fv
	}
	aa = 25310224
Z:
	qv = *(*int32)(unsafe.Add(a, uint32(bE)))
	qw = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	A = Fn20721(m, qv, qw, dj+12)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if qy != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	qz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = qz
	ms = *(*int32)(unsafe.Add(a, uint32(T)+64))
	if uint32(ms-2097152) < 4290772993 {
		gM = aa
		goto a0
	}
	mt = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if uint32(mt-2097152) < 4290772993 {
		gM = aa
		goto a0
	}
	mu = 10
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = mt << (uint(mu) % 32)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ms << (uint(mu) % 32)
	qA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	qB = m.T0[qA].(func(*base.Module, int32, int32) int32)(m, A, T)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	if qB == 0 {
		goto fw
	}
	qD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gM = qD
a0:
	qE = *(*int32)(unsafe.Add(a, uint32(A)))
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	mv = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	if mv != 0 {
		goto fx
	}
fy:
	m.StepsLeft = b - 1
	Fn20723(m, qF, A)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
u:
	m.G0 = dj + 16
	mw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	qI = *(*int32)(unsafe.Add(a, uint32(mw)+8))
	if qI == 1651078259 {
		ac = mw
		goto a1
	}
	qJ = m.G0
	g = qJ - 224
	m.G0 = g
	bF = 6
	if a1 == 0 {
		ab = bF
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if aG == 0 {
		ab = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bG == 0 {
		ab = bF
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if a2 == 0 {
		ab = bF
		goto g
	}
	if a2 == 25310160 {
		goto fz
	}
	qK = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	if qK == 0 {
		ab = bF
		goto g
	}
	mx = 0
	base.MemoryFill(m, g+68, mx, int32(152))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = mx
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bP
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bP
	qL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+136)) = qL
	*(*int32)(unsafe.Add(a, uint32(g)+220)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = bG
	qM = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	q = Fn20721(m, qM, 52, g+8)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if my != 0 {
		ab = my
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1651078259
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25310160
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	mz = g - -64
	qO = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	m.StepsLeft = b - 1
	mA = m.T0[qO].(func(*base.Module, int32, int32) int32)(m, aG, mz)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if mA == 0 {
		goto fA
	}
	gN = mA
fB:
	if a2 == 25310224 {
		goto fC
	}
fD:
	if gN == 0 {
		goto fE
	}
	qX = *(*int32)(unsafe.Add(a, uint32(q)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(qZ)+12))
	if mB != 0 {
		goto fF
	}
fG:
	m.StepsLeft = b - 1
	Fn20723(m, qY, q)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	ab = gN
g:
	m.G0 = g + 224
	mC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ab == 0 {
		ac = mC
		goto a1
	}
	m.StepsLeft = b - 1
	Fn21579(m, mC)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	if J != 0 {
		goto fH
	}
fI:
	m.StepsLeft = b - 1
	Fn9526(m, al)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3912(m, y)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, aB)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	L = c
	N = 8651373
	goto d
fv:
	if dk == 1651078259 {
		aa = 25310160
		goto Z
	}
	if dk == 1869968492 {
		aa = 25310192
		goto Z
	}
	if bE == 0 {
		goto a2
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)+148))
	if mp == 0 {
		goto a2
	}
	gK = mp
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	qu = *(*int32)(unsafe.Add(a, uint32(mq)+16))
	if dk == qu {
		gL = mq
		goto fK
	}
	mr = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if mr != 0 {
		gK = mr
		goto fJ
	}
a2:
	gL = 0
fK:
	if gL != 0 {
		aa = gL + 20
		goto Z
	}
	goto u
fw:
	*(*int32)(unsafe.Add(a, uint32(a1))) = A
	goto u
fx:
	m.StepsLeft = b - 1
	m.T0[mv].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	goto fy
a1:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+46)))
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+44)))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	mD = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	mE = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	q7 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	q8 = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	q9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ra = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	m7 = base.F64_convert_i32_s(am + q9)
	m8 = base.F64_convert_i32_s(aZ - ra)
	m9 = float64(19200)
	mF = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_sub(bN, base.F64_div(base.F64_mul(base.F64_sub(base.F64_mul(ap, m7), base.F64_mul(ao, m8)), m6), m9)), base.F64_convert_i32_s(q8)))
	dm = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(ao, m7), base.F64_mul(ap, m8)), dy), m9), bO), base.F64_convert_i32_s(q7)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l
	rb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	if rb != 0 {
		goto fL
	}
	g0 = 1
	bJ = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bJ == mE {
		goto K
	}
	g1 = bJ + mF
	rr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	if rr < g1 {
		goto aa
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if g1 < rs {
		goto aa
	}
	g2 = bJ * gQ
	if gO == 1 {
		goto fN
	}
	mO = g2
fO:
	an = 0
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == mD {
		goto aa
	}
	switch gO - g0 {
	case 0:
		goto fQ
	case 1:
		goto fR
	default:
	}
K:
	rC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn21579(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	goto fu
fz:
	ab = 0
	goto g
fA:
	qQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	qR = Fn20754(m, qQ, mz, 0)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	gN = qR
	goto fB
fC:
	qT = *(*int32)(unsafe.Add(a, uint32(bG)))
	qU = *(*int32)(unsafe.Add(a, uint32(g)+216))
	m.StepsLeft = b - 1
	Fn20723(m, qT, qU)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+216)) = 0
	goto fD
fE:
	si = *(*int64)(unsafe.Add(a, uint32(g)+164))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(g)+156))
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(g)+148))
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(g)+140))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = sm
	m.StepsLeft = b - 1
	Fn21579(m, aG)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = q
	ab = 0
	goto g
fF:
	m.StepsLeft = b - 1
	m.T0[mB].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn9526(m, J)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	goto fI
fL:
	mG = 1
	gR = dl
	bH = 0
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == mE {
		goto K
	}
	gS = mF + bH
	rc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	if rc < gS {
		goto ab
	}
	rd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if gS < rd {
		goto ab
	}
	gT = dm << 2
	aH = 0
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH == mD {
		goto ab
	}
	switch gO - mG {
	case 0:
		goto fU
	case 1:
		goto fV
	default:
		goto K
	}
ab:
	gR = gR + gQ
	bH = bH + 1
	goto fS
o:
	gT = gT + 4
	aH = aH + 1
	goto fT
a3:
	if D < 0 {
		do = dn
		goto a4
	}
	rg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	if rg == 0 {
		do = dn
		goto a4
	}
	rh = base.I32_div_s(dn*(127-int32(uint32(D)>>24)), int32(127))
	do = rh
a4:
	mI = aH + dm
	ri = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if ri < mI {
		goto o
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if mI < rj {
		goto o
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	rl = *(*int32)(unsafe.Add(a, uint32(rk+gS<<2)))
	mJ = rl + gT
	if D < 0 {
		goto fW
	}
	mK = 127 - do
	rm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	if rm != 0 {
		goto fX
	}
	ds = mK<<24 | mc
ac:
	*(*int32)(unsafe.Add(a, uint32(mJ))) = ds
	goto o
fV:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(aH+gR))))
	mH = base.I32_div_s(rf*127, gP-mG)
	if mH == 0 {
		goto o
	}
	dn = mH
	goto a3
fU:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(dl+bH*gQ+int32(uint32(aH)>>3)))))
	if int32(uint32(re)>>(uint((aH^-1)&7)%32))&1 != 0 {
		dn = 127
		goto a3
	}
	goto o
fW:
	if 64 < do {
		ds = aX - D
		goto ac
	}
	goto o
fX:
	aI = mK<<24 | mc
	a3 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = 2130706432
	if a3&mL == mL {
		ds = aI
		goto ac
	}
	bI = int32(uint32(aI)>>24) & 127
	if bI == 0 {
		gZ = aI
		goto a5
	}
	if bI == 127 {
		goto fY
	}
	mM = 127
	gU = int32(uint32(a3)>>24) & mM
	if gU == mM {
		gZ = aI
		goto a5
	}
	dp = 127
	dq = base.I32_div_u_s((gU^dp)*bI, dp)
	gV = 16
	a4 = 255
	dr = bI ^ dp
	gW = 65535
	gX = dq + dr
	rn = base.I32_div_u_s((dq*(int32(uint32(a3)>>(uint(gV)%32))&a4)+dr*(int32(uint32(aI)>>(uint(gV)%32))&a4))&gW, gX)
	ro = base.I32_div_u_s(bI*gU, dp)
	gY = 8
	rp = base.I32_div_u_s((int32(uint32(a3)>>(uint(gY)%32))&a4*dq+dr*(int32(uint32(aI)>>(uint(gY)%32))&a4))&gW, gX)
	rq = base.I32_div_u_s((a3&a4*dq+dr*(aI&a4))&gW, gX)
	gZ = rn<<(uint(gV)%32) + ro<<24 + rp<<(uint(gY)%32) + rq
a5:
	mN = gZ
fZ:
	ds = mN
	goto ac
fY:
	mN = a3
	goto fZ
aa:
	bJ = bJ + 1
	goto fM
fN:
	mO = g2 << 3
	goto fO
p:
	an = an + 1
	goto fP
a6:
	mR = an + dm
	rv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if rv < mR {
		goto p
	}
	rw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	if mR < rw {
		goto p
	}
	rx = *(*int32)(unsafe.Add(a, uint32(l)))
	ry = *(*int32)(unsafe.Add(a, uint32(rx+g1<<2)))
	g4 = ry + dm + an
	if mQ == 8 {
		goto f0
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rz
	m.StepsLeft = b - 1
	mS = Fn3913(m, y, c+80)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if mS == 0 {
		goto K
	}
	rB = *(*int32)(unsafe.Add(a, uint32(mS)+16))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(rB)
	goto p
fR:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(an+(dl+mO)))))
	g3 = base.I32_div_s(ru<<3+int32(uint32(gP)>>(uint(g0)%32)), gP-g0)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g3
	if g3 == 0 {
		goto p
	}
	mQ = g3
	goto a6
fQ:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(g2+dl+int32(uint32(an)>>3)))))
	if int32(uint32(rt)>>(uint((an^-1)&7)%32))&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
		goto p
	}
	mP = 8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mP
	mQ = mP
	goto a6
f0:
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(qb)
	goto p
eQ:
	m.StepsLeft = b - 1
	Fn9526(m, aB)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	goto eR
eS:
	na = float64(19200)
	dz = base.F64_div(m6, na)
	nb = base.F64_convert_i32_s(aF)
	nc = base.F64_mul(ap, nb)
	nd = base.F64_convert_i32_s(aE)
	ne = base.F64_mul(ao, nd)
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(nc, ne))))
	dA = base.F64_div(dy, na)
	nf = base.F64_mul(ap, nd)
	ng = base.F64_mul(ao, nb)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nf, ng)), bO))
	nh = base.F64_convert_i32_s(aD)
	ni = base.F64_mul(ap, nh)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(ni, ne))))
	nj = base.F64_mul(ao, nh)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nj, nf)), bO))
	nk = base.F64_convert_i32_s(aC)
	nl = base.F64_mul(ao, nk)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(ni, nl))))
	nm = base.F64_mul(ap, nk)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nm, nj)), bO))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = base.I32_trunc_sat_f64_s(base.F64_sub(bN, base.F64_mul(dz, base.F64_sub(nc, nl))))
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dA, base.F64_add(nm, ng)), bO))
	goto eT
eU:
	rL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn20769(m, rL)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn9526(m, J)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	goto eX
fg:
	m.StepsLeft = b - 1
	Fn9526(m, J)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	goto fh
fe:
	m.StepsLeft = b - 1
	Fn9526(m, J)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto ff
ez:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if mV&192 != 128 {
		r = K
		v = bK
		goto b
	}
	r = mV&63 | K<<6&1984
	v = 2
	goto b
ex:
	he = -55
	goto aS
ey:
	he = -87
	goto aS
eu:
	r = 38
	v = 1
	goto b
es:
	m2 = r | 61440
	goto et
}
func Fn6689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, cK, c, cL, cM, i, cN, cO, cP, aD, cQ, cR, cS, cT, cU, aE int32
	var cV, cW, cX, cY, cZ, c0, am, c1, c2, c3, c4, c5, n, c6, c7, aF int32
	var c8, c9, aG, da, db, dc, dd, de, y, df, dg, z, dh, di, dj, dk int32
	var dl, aH, dm, aI, dn, do, aJ, dp, aK, o, dq, aL, aM, dr, aN, ds int32
	var A, dt, aO, du, dv, aj, dw, dx, dy, an, dz, dA, dB, dC, dD, p int32
	var dE, dF, aP, dG, dH, dI, dJ, ao, dK, aQ, dL, dM, aR, dN, aS, q int32
	var dO, aT, aU, dP, aV, dQ, e, dR, ap, dS, dT, dU, dV, aW, dW, dX int32
	var aX, dY, r, dZ, aq, aY, d0, aZ, d1, d2, d3, a0, d4, d5, a1, d6 int32
	var d7, a2, d8, a3, s, d9, ar, a4, ea, a5, eb, ec, ed, a6, ee, ef int32
	var j, eg, eh, ei, B, ej, ek, el, em, en, as, eo, ep, eq, er, es int32
	var at, et, eu, ev, ew, ex, au, ey, ez, eA, eB, eC, g, eD, eE, C int32
	var eF, eG, eH, eI, eJ, a7, a8, eK, D, eL, eM, eN, eO, eP, a9, eQ int32
	var E, eR, eS, eT, eU, eV, ba, bb, eW, F, eX, eY, eZ, e0, e1, bc int32
	var e2, G, e3, e4, e5, e6, e7, bd, e8, H, e9, fa, fb, fc, fd, be int32
	var bf, fe, ff, fg, fh, fi, bg, fj, fk, bh, fl, bi, t, fm, bj, bk int32
	var fn, bl, fo, I, fp, bm, fq, fr, fs, bn, ft, fu, fv, f, fw, fx int32
	var fy, J, fz, fA, fB, fC, fD, bo, fE, K, fF, fG, fH, fI, fJ, bp int32
	var fK, L, fL, fM, fN, fO, fP, bq, fQ, N, fR, fS, fT, fU, fV, br int32
	var fW, O, fX, fY, fZ, f0, f1, bs, f2, P, f3, f4, f5, f6, f7, bt int32
	var bu, f8, f9, ga, gb, ak, gc, gd, ge, av, gf, gg, gh, gi, gj, d int32
	var gk, gl, gm, Q, gn, gp, gq, gr, gs, bv, gt, R, gu, gv, gw, gx int32
	var gy, bw, bx, gz, S, gA, gB, gC, gD, gE, by, gF, T, gG, gH, gI int32
	var gJ, gK, bz, bA, gL, U, gM, gN, gO, gP, gQ, bB, gR, V, gS, gT int32
	var gU, gV, gW, bC, gX, W, gY, gZ, g0, g1, g2, bD, g3, X, g4, g5 int32
	var g6, g7, g8, bE, g9, Y, ha, hb, hc, hd, he, bF, hf, Z, hg, hh int32
	var hi, hj, hk, bG, bH, hl, hm, hn, ho, bI, hp, hq, hr, hs, ht, bJ int32
	var hu, hv, bK, hw, bL, u, hx, bM, bN, hy, bO, hz, aa, hA, bP, hB int32
	var hC, hD, bQ, hE, hF, hG, k, hH, hI, bR, hJ, ab, hK, hL, hM, hN int32
	var hO, bS, hP, ac, hQ, hR, hS, hT, hU, bT, bU, hV, ad, hW, hX, hY int32
	var hZ, h0, bV, h1, ae, h2, h3, h4, h5, h6, bW, bX, h7, h8, h9, ia int32
	var bY, ib, ic, id, ie, ig, l, ih, ii, ij, af, ik, il, bZ, im, in int32
	var aw, io, ip, iq, ir, is, it, ag, iu, iv, b0, iw, ix, iy, iz, iA int32
	var iB, iC, ax, iD, iE, iF, iG, iH, v, iI, iJ, iK, ah, iL, iM, iN int32
	var iO, iP, b1, b2, iQ, iR, iS, iT, iU, h, iV, iW, iX, ay, iY, iZ int32
	var i0, i1, i2, al, i3, i4, i5, i6, az, i7, i8, i9, ja, aA, jb, jc int32
	var jd, je, jf, ai, jg, jh, b3, ji, jj, b4, jk, jl, aB, jm, w, jn int32
	var jo, jp, jq, jr, x, js, jt, ju, jv, jw, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = da, di, dI, dS, eG, eM, eS, eY, e4, fa, fg, fA, fG, fM, fS, fY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f4, ga, gp, gv, gB, gH, gN, gT, gZ, g5, hb, hh, hn, hr, hL, hR
	_, _, _, _, _, _, _, _, _ = hX, h3, h9, id, io, iy, iM, iS, jk
	aC = 0
	cK = m.G0
	c = cK - 1088
	m.G0 = c
	cL = 75572092
	base.MemoryCopy(m, cL, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[52])) = 4409
	*(*int32)(unsafe.Add(a, _consts[53])) = 4410
	*(*int32)(unsafe.Add(a, _consts[54])) = 4411
	*(*int32)(unsafe.Add(a, _consts[55])) = 32
	*(*int32)(unsafe.Add(a, _consts[56])) = aC
	cM = *(*int32)(unsafe.Add(a, _consts[57]))
	i = c + 736
	base.MemoryFill(m, i, aC, int32(332))
	cN = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	cO = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8585080, 19, 1)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cO
	m.StepsLeft = b - 1
	cQ = Fn9707(m, i, cM, aD)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = cQ
	base.MemoryFill(m, i, int32(0), int32(332))
	cS = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, 8590848, 10, 1)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22966144
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cT
	aE = 0
	m.StepsLeft = b - 1
	cV = Fn9707(m, i, aE, aE)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = cV
	cX = *(*int32)(unsafe.Add(a, _consts[61]))
	base.MemoryFill(m, i, int32(0), int32(332))
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 8537780, 9, 1)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = cZ
	m.StepsLeft = b - 1
	am = Fn9711(m, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = cX
	m.StepsLeft = b - 1
	Fn9709(m, am, 1, c+448)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = am
	base.MemoryFill(m, i, int32(0), int32(332))
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, 8468315, 26, 1)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22966240
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = c4
	m.StepsLeft = b - 1
	n = Fn9707(m, i, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = am
	m.StepsLeft = b - 1
	Fn9709(m, n, 1, c+432)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b6 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b6
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = aF
	c8 = *(*int32)(unsafe.Add(a, _consts[63]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = b6
	aG = c + 1072
	m.StepsLeft = b - 1
	da = Fn9719(m, n, c9, aG, 1, aF, c+424)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(n)+240)) = 75572092
	base.MemoryFill(m, i, int32(0), int32(332))
	dc = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, 8589820, 18, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22967568
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dd
	m.StepsLeft = b - 1
	y = Fn9707(m, i, n, 0)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 2048
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	z = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, 8919392, 13, 1)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	b7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b7
	m.StepsLeft = b - 1
	di = Fn9732(m, y, z, aG, 1, 0, c+416)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dk&64 != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = dl - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26300(m, z)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	dm = Fn11433(m, y+44, 8797683, 10)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, _consts[63]))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+336))
	aJ = 2
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = 0
	m.StepsLeft = b - 1
	o = Fn9819(m, aI+32, do, aJ, base.B2i32(dp != aJ), aK, aK)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[63]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+356))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = aM
	dr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if dr&64 != 0 {
		goto D
	}
	aN = 262
E:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = aN
	ds = *(*int32)(unsafe.Add(a, uint32(aL)+340))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ds
	m.StepsLeft = b - 1
	A = Fn9524(m, 96)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 313532612608
	*(*int64)(unsafe.Add(a, uint32(A))) = 644245094401
	base.MemoryCopy(m, A+16, int32(8494653), int32(73))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+89)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = A
	du = *(*int32)(unsafe.Add(a, _consts[63]))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = dv
	*(*int32)(unsafe.Add(a, _consts[65])) = y
	*(*int32)(unsafe.Add(a, uint32(y)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(y)+240)) = 75572092
	aj = c + 736
	base.MemoryFill(m, aj, aO, int32(332))
	dw = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, 8540702, 19, 1)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22967952
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dx
	m.StepsLeft = b - 1
	an = Fn9707(m, aj, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = an
	*(*int32)(unsafe.Add(a, uint32(an)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(an)+240)) = 75572092
	dA = *(*int32)(unsafe.Add(a, _consts[62]))
	base.MemoryFill(m, aj, int32(0), int32(332))
	dB = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	dC = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, 8552275, 19, 1)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22968368
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = dC
	m.StepsLeft = b - 1
	p = Fn9707(m, aj, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = dA
	m.StepsLeft = b - 1
	Fn9709(m, p, 1, c+400)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b8 = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = b8
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = aP
	dG = *(*int32)(unsafe.Add(a, _consts[63]))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = b8
	m.StepsLeft = b - 1
	dI = Fn9719(m, p, dH, c+1072, 1, aP, c+392)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ao = p + 44
	m.StepsLeft = b - 1
	dK = Fn11433(m, ao, 8484135, 8)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, _consts[63]))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+336))
	aR = 2
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aS = 0
	m.StepsLeft = b - 1
	q = Fn9819(m, aQ+32, dM, aR, base.B2i32(dN != aR), aS, aS)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+356))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aU
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if dP&64 != 0 {
		goto F
	}
	aV = 262
G:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = aV
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)+340))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = dQ
	m.StepsLeft = b - 1
	e = Fn9524(m, 64)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 180388626432
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	base.MemoryCopy(m, e+16, int32(8811674), int32(42))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = e
	dS = 75663128
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dU
	m.StepsLeft = b - 1
	dV = Fn11433(m, ao, 8408913, 7)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, _consts[63]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+336))
	aX = 2
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	m.StepsLeft = b - 1
	r = Fn9819(m, aW+32, dX, aX, base.B2i32(dY != aX), ap, ap)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[63]))
	aY = *(*int32)(unsafe.Add(a, uint32(aq)+356))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = aY
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if d0&64 != 0 {
		goto H
	}
	aZ = 262
I:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aZ
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+340))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = d1
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = e
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d2&64 != 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d3 + 1
	a0 = 262
K:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = a0
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d4
	m.StepsLeft = b - 1
	d5 = Fn11433(m, ao, 8724199, 10)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, _consts[63]))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+336))
	a2 = 2
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = 0
	m.StepsLeft = b - 1
	s = Fn9819(m, a1+32, d7, a2, base.B2i32(d8 != a2), a3, a3)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)+356))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = a4
	ea = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if ea&64 != 0 {
		goto L
	}
	a5 = 262
M:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = a5
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+340))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = eb
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = e
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ec&64 != 0 {
		goto N
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ed + 1
	a6 = 262
O:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = a6
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ee
	*(*int32)(unsafe.Add(a, _consts[67])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(p)+240)) = 75572092
	ef = *(*int32)(unsafe.Add(a, _consts[61]))
	j = c + 736
	base.MemoryFill(m, j, int32(0), int32(332))
	eg = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, 8707380, 14, 1)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22969280
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = eh
	m.StepsLeft = b - 1
	B = Fn9707(m, j, 0, 536870976)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ef
	m.StepsLeft = b - 1
	Fn9709(m, B, 1, c+384)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = B
	*(*int32)(unsafe.Add(a, uint32(B)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(B)+240)) = 75572092
	base.MemoryFill(m, j, int32(0), int32(332))
	el = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 8707892, 19, 1)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22969408
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = em
	m.StepsLeft = b - 1
	as = Fn9707(m, j, B, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = as
	*(*int32)(unsafe.Add(a, uint32(as)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(as)+240)) = 75572092
	ep = *(*int32)(unsafe.Add(a, _consts[68]))
	base.MemoryFill(m, j, int32(0), int32(332))
	eq = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	er = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, 8707414, 19, 1)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22969504
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = er
	m.StepsLeft = b - 1
	at = Fn9707(m, j, ep, 0)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = at
	*(*int32)(unsafe.Add(a, uint32(at)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(at)+240)) = 75572092
	eu = *(*int32)(unsafe.Add(a, _consts[68]))
	base.MemoryFill(m, j, int32(0), int32(332))
	ev = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, 8707353, 26, 1)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22969568
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = ew
	m.StepsLeft = b - 1
	au = Fn9707(m, j, eu, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = au
	*(*int32)(unsafe.Add(a, uint32(au)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(au)+240)) = 75572092
	ez = *(*int32)(unsafe.Add(a, _consts[64]))
	base.MemoryFill(m, j, int32(0), int32(332))
	eA = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, 8758194, 16, 1)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22969632
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = eB
	m.StepsLeft = b - 1
	g = Fn9707(m, j, ez, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	eE = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	C = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, 8922432, 9, 1)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	b9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = b9
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = b9
	m.StepsLeft = b - 1
	eG = Fn9732(m, g, C, c+1072, 1, 0, c+376)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if eI&64 != 0 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn26300(m, C)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = a8
	eK = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	D = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, 8922803, 9, a8)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ca = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = ca
	m.StepsLeft = b - 1
	eM = Fn9732(m, g, D, c+720, 1, 0, c+368)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if eO&64 != 0 {
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	a9 = eP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn26300(m, D)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 2
	eQ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	E = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, 8919167, 12, 1)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = cb
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cb
	m.StepsLeft = b - 1
	eS = Fn9732(m, g, E, c+704, 1, 0, c+360)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eU&64 != 0 {
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = eV - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn26300(m, E)
	a = m.M
	b = m.StepsLeft
e:
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = bb
	eW = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	F = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, 8907593, 10, 1)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cc
	m.StepsLeft = b - 1
	eY = Fn9732(m, g, F, c+688, 1, 0, c+352)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if e0&64 != 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn26300(m, F)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 64
	e2 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	G = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, 8854508, 11, 1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = cd
	m.StepsLeft = b - 1
	e4 = Fn9732(m, g, G, c+672, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if e6&64 != 0 {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	bd = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn26300(m, G)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 32
	e8 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	H = m.T0[e8].(func(*base.Module, int32, int32, int32) int32)(m, 8893407, 8, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ce = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = ce
	m.StepsLeft = b - 1
	fa = Fn9732(m, g, H, c+656, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if fc&64 != 0 {
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	be = fd - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn26300(m, H)
	a = m.M
	b = m.StepsLeft
h:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = bf
	cf = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = cf
	fe = *(*int32)(unsafe.Add(a, _consts[63]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = cf
	m.StepsLeft = b - 1
	fg = Fn9719(m, g, ff, c+592, 1, bf, c+328)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fi = Fn11433(m, g+44, 8722874, 13)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, _consts[63]))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+336))
	bh = 2
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bi = 0
	m.StepsLeft = b - 1
	t = Fn9819(m, bg+32, fk, bh, base.B2i32(fl != bh), bi, bi)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+376))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = bk
	fn = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if fn&64 != 0 {
		goto P
	}
	bl = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bl
	fo = *(*int32)(unsafe.Add(a, uint32(bj)+340))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = fo
	m.StepsLeft = b - 1
	I = Fn9524(m, 56)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(I))) = 644245094401
	base.MemoryCopy(m, I+16, int32(8990293), int32(33))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+49)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = I
	fq = *(*int32)(unsafe.Add(a, _consts[63]))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = fr
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 4412
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = 75572092
	fs = *(*int32)(unsafe.Add(a, _consts[62]))
	bn = c + 736
	base.MemoryFill(m, bn, bm, int32(332))
	ft = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	fu = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, 8485756, 15, 1)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22970512
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = fu
	m.StepsLeft = b - 1
	f = Fn9707(m, bn, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = fs
	m.StepsLeft = b - 1
	Fn9709(m, f, 1, c+320)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	fy = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	J = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, 8854487, 20, 1)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = cg
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = cg
	m.StepsLeft = b - 1
	fA = Fn9732(m, f, J, c+1072, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if fC&64 != 0 {
		goto i
	}
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = fD - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn26300(m, J)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 64
	fE = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	K = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, 8854466, 20, 1)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ch = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = ch
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = ch
	m.StepsLeft = b - 1
	fG = Fn9732(m, f, K, c+720, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if fI&64 != 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = fJ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn26300(m, K)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 32
	fK = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	L = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, 8893407, 8, 1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ci = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = ci
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = ci
	m.StepsLeft = b - 1
	fM = Fn9732(m, f, L, c+704, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if fO&64 != 0 {
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = fP - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn26300(m, L)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 65536
	fQ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	N = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, 8840554, 11, 1)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = cj
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cj
	m.StepsLeft = b - 1
	fS = Fn9732(m, f, N, c+688, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fU&64 != 0 {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(N)))
	br = fV - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn26300(m, N)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = 8
	fW = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	O = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, 8905854, 32, 1)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ck = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = ck
	m.StepsLeft = b - 1
	fY = Fn9732(m, f, O, c+672, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if f0&64 != 0 {
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn26300(m, O)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 16
	f2 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	P = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, 8872059, 15, 1)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cl
	m.StepsLeft = b - 1
	f4 = Fn9732(m, f, P, c+656, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if f6&64 != 0 {
		goto n
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn26300(m, P)
	a = m.M
	b = m.StepsLeft
n:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = bu
	cm = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = cm
	f8 = *(*int32)(unsafe.Add(a, _consts[63]))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = cm
	m.StepsLeft = b - 1
	ga = Fn9719(m, f, f9, c+592, 1, bu, c+264)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = 75572092
	ak = c + 736
	base.MemoryFill(m, ak, int32(0), int32(332))
	gc = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	gd = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, 8467179, 16, 1)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22973440
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = gd
	m.StepsLeft = b - 1
	av = Fn9707(m, ak, f, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = av
	*(*int32)(unsafe.Add(a, uint32(av)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(av)+240)) = 75572092
	gg = *(*int32)(unsafe.Add(a, _consts[62]))
	base.MemoryFill(m, ak, int32(0), int32(332))
	gh = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8390625, 18, 1)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22973536
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = gi
	m.StepsLeft = b - 1
	d = Fn9707(m, ak, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = gg
	m.StepsLeft = b - 1
	Fn9709(m, d, 1, c+256)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 16
	gm = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Q = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, 8922432, 9, 1)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = cn
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = cn
	m.StepsLeft = b - 1
	gp = Fn9732(m, d, Q, c+1072, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if gr&64 != 0 {
		goto o
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = gs - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn26300(m, Q)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 128
	gt = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	R = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, 8840554, 11, 1)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	co = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = co
	m.StepsLeft = b - 1
	gv = Fn9732(m, d, R, c+720, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if gx&64 != 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = gy - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
	if bw != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn26300(m, R)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = 4
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = bx
	gz = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	S = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, 8922803, 9, bx)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = cp
	m.StepsLeft = b - 1
	gB = Fn9732(m, d, S, c+704, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if gD&64 != 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	by = gE - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn26300(m, S)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 2
	gF = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	T = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, 8919167, 12, 1)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = cq
	m.StepsLeft = b - 1
	gH = Fn9732(m, d, T, c+688, 1, 0, c+224)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if gJ&64 != 0 {
		goto r
	}
	gK = *(*int32)(unsafe.Add(a, uint32(T)))
	bz = gK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn26300(m, T)
	a = m.M
	b = m.StepsLeft
r:
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = bA
	gL = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	U = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, 8907593, 10, 1)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = cr
	m.StepsLeft = b - 1
	gN = Fn9732(m, d, U, c+672, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if gP&64 != 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(U)))
	bB = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn26300(m, U)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 64
	gR = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	V = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, 8854508, 11, 1)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	cs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = cs
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = cs
	m.StepsLeft = b - 1
	gT = Fn9732(m, d, V, c+656, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if gV&64 != 0 {
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = gW - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn26300(m, V)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2048
	gX = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	W = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, 8853339, 16, 1)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ct = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = ct
	m.StepsLeft = b - 1
	gZ = Fn9732(m, d, W, c+592, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if g1&64 != 0 {
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn26300(m, W)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4096
	g3 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	X = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 8853308, 14, 1)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = cu
	m.StepsLeft = b - 1
	g5 = Fn9732(m, d, X, c+568, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if g7&64 != 0 {
		goto v
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bE
	if bE != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn26300(m, X)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 512
	g9 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Y = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, 8892647, 10, 1)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = cv
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = cv
	m.StepsLeft = b - 1
	hb = Fn9732(m, d, Y, c+544, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if hd&64 != 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	bF = he - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn26300(m, Y)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 32
	hf = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Z = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, 8893407, 8, 1)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	cw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = cw
	m.StepsLeft = b - 1
	hh = Fn9732(m, d, Z, c+520, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hj&64 != 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	bG = hk - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG
	if bG != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn26300(m, Z)
	a = m.M
	b = m.StepsLeft
x:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = bH
	cx = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = cx
	hl = *(*int32)(unsafe.Add(a, _consts[63]))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = cx
	m.StepsLeft = b - 1
	hn = Fn9719(m, d, hm, c+496, 1, bH, c+168)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	cy = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = cy
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = bI
	hp = *(*int32)(unsafe.Add(a, _consts[63]))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = cy
	m.StepsLeft = b - 1
	hr = Fn9719(m, d, hq, c+472, 1, bI, c+160)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ht = Fn11433(m, d+44, 8722874, 13)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, _consts[63]))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+336))
	bK = 2
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bL = 0
	m.StepsLeft = b - 1
	u = Fn9819(m, bJ+32, hv, bK, base.B2i32(hw != bK), bL, bL)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[63]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+376))
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = bN
	hy = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if hy&64 != 0 {
		goto R
	}
	bO = 262
S:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bO
	hz = *(*int32)(unsafe.Add(a, uint32(bM)+340))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = hz
	m.StepsLeft = b - 1
	aa = Fn9524(m, 56)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 141733920768
	*(*int64)(unsafe.Add(a, uint32(aa))) = 644245094401
	base.MemoryCopy(m, aa+16, int32(8990293), int32(33))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+49)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = aa
	hB = *(*int32)(unsafe.Add(a, _consts[63]))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+112))
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 4412
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 75572092
	hD = *(*int32)(unsafe.Add(a, _consts[62]))
	bQ = c + 736
	base.MemoryFill(m, bQ, bP, int32(332))
	hE = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	hF = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, 8451545, 23, 1)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22975296
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = hF
	m.StepsLeft = b - 1
	k = Fn9707(m, bQ, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hD
	m.StepsLeft = b - 1
	Fn9709(m, k, 1, c+144)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = bR
	hJ = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ab = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, 8922803, 9, bR)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	cz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = cz
	m.StepsLeft = b - 1
	hL = Fn9732(m, k, ab, c+1072, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if hN&64 != 0 {
		goto y
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = hO - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bS
	if bS != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn26300(m, ab)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 2
	hP = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ac = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, 8919167, 12, 1)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	cA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cA
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = cA
	m.StepsLeft = b - 1
	hR = Fn9732(m, k, ac, c+720, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if hT&64 != 0 {
		goto z
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ac)))
	bT = hU - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn26300(m, ac)
	a = m.M
	b = m.StepsLeft
z:
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = bU
	hV = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ad = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, 8907593, 10, 1)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	cB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cB
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = cB
	m.StepsLeft = b - 1
	hX = Fn9732(m, k, ad, c+704, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if hZ&64 != 0 {
		goto A
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	bV = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn26300(m, ad)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = 32
	h1 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ae = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, 8893407, 8, 1)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	cC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cC
	m.StepsLeft = b - 1
	h3 = Fn9732(m, k, ae, c+688, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if h5&64 != 0 {
		goto B
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = h6 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bW
	if bW != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn26300(m, ae)
	a = m.M
	b = m.StepsLeft
B:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = bX
	cD = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cD
	h7 = *(*int32)(unsafe.Add(a, _consts[63]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = cD
	m.StepsLeft = b - 1
	h9 = Fn9719(m, k, h8, c+672, 1, bX, c+104)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	cE = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = cE
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+664)) = bY
	ib = *(*int32)(unsafe.Add(a, _consts[63]))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cE
	m.StepsLeft = b - 1
	id = Fn9719(m, k, ic, c+656, 1, bY, c+96)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = 75572092
	ig = *(*int32)(unsafe.Add(a, _consts[62]))
	l = c + 736
	base.MemoryFill(m, l, int32(0), int32(332))
	ih = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, 8604887, 19, 1)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22975920
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = ii
	m.StepsLeft = b - 1
	af = Fn9707(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ig
	m.StepsLeft = b - 1
	Fn9709(m, af, 1, c+80)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cF = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cF
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = bZ
	im = *(*int32)(unsafe.Add(a, _consts[63]))
	in = *(*int32)(unsafe.Add(a, uint32(im)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cF
	aw = c + 1072
	m.StepsLeft = b - 1
	io = Fn9719(m, af, in, aw, 1, bZ, c+72)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = af
	*(*int32)(unsafe.Add(a, uint32(af)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(af)+240)) = 75572092
	iq = *(*int32)(unsafe.Add(a, _consts[62]))
	base.MemoryFill(m, l, int32(0), int32(332))
	ir = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	is = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, 8604907, 23, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22976448
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = is
	m.StepsLeft = b - 1
	ag = Fn9707(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iq
	m.StepsLeft = b - 1
	Fn9709(m, ag, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	cG = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cG
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = b0
	iw = *(*int32)(unsafe.Add(a, _consts[63]))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cG
	m.StepsLeft = b - 1
	iy = Fn9719(m, ag, ix, aw, 1, b0, c+56)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(ag)+240)) = 75572092
	base.MemoryFill(m, l, int32(0), int32(332))
	iA = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	iB = m.T0[iA].(func(*base.Module, int32, int32, int32) int32)(m, 8751250, 19, 1)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22976736
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iB
	m.StepsLeft = b - 1
	ax = Fn9707(m, l, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(ax)+240)) = 75572092
	iE = *(*int32)(unsafe.Add(a, _consts[62]))
	base.MemoryFill(m, l, int32(0), int32(332))
	iF = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	iG = m.T0[iF].(func(*base.Module, int32, int32, int32) int32)(m, 8685245, 19, 1)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22976960
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iG
	m.StepsLeft = b - 1
	v = Fn9707(m, l, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iE
	m.StepsLeft = b - 1
	Fn9709(m, v, 1, c+48)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = 2
	iK = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	ah = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, 8904040, 13, 1)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	cH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = cH
	m.StepsLeft = b - 1
	iM = Fn9732(m, v, ah, aw, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iO&64 != 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)))
	b1 = iP - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn26300(m, ah)
	a = m.M
	b = m.StepsLeft
C:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = b2
	cI = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = cI
	iQ = *(*int32)(unsafe.Add(a, _consts[63]))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cI
	m.StepsLeft = b - 1
	iS = Fn9719(m, v, iR, c+720, 1, b2, c+32)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(v)+240)) = 75572092
	iU = *(*int32)(unsafe.Add(a, _consts[73]))
	h = c + 736
	base.MemoryFill(m, h, int32(0), int32(332))
	iV = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	iW = m.T0[iV].(func(*base.Module, int32, int32, int32) int32)(m, 8620401, 14, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22977360
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = iW
	m.StepsLeft = b - 1
	ay = Fn9707(m, h, iU, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(ay)+240)) = 75572092
	iZ = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryFill(m, h, int32(0), int32(332))
	i0 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	i1 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, 8695775, 22, 1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22977664
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i1
	m.StepsLeft = b - 1
	al = Fn9707(m, h, iZ, 0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = al
	*(*int32)(unsafe.Add(a, uint32(al)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(al)+240)) = 75572092
	base.MemoryFill(m, h, int32(0), int32(332))
	i4 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	i5 = m.T0[i4].(func(*base.Module, int32, int32, int32) int32)(m, 8695834, 24, 1)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22977824
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i5
	m.StepsLeft = b - 1
	az = Fn9707(m, h, al, 0)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = az
	*(*int32)(unsafe.Add(a, uint32(az)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(az)+240)) = 75572092
	base.MemoryFill(m, h, int32(0), int32(332))
	i8 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	i9 = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, 8563273, 15, 1)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22977936
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = i9
	m.StepsLeft = b - 1
	aA = Fn9707(m, h, 0, 536870944)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(aA)+240)) = 75572092
	jc = *(*int32)(unsafe.Add(a, _consts[62]))
	base.MemoryFill(m, h, int32(0), int32(332))
	jd = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	je = m.T0[jd].(func(*base.Module, int32, int32, int32) int32)(m, 8451601, 18, 1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 22978256
	*(*int32)(unsafe.Add(a, uint32(c)+976)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+740)) = je
	m.StepsLeft = b - 1
	ai = Fn9707(m, h, 0, 536879104)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jc
	m.StepsLeft = b - 1
	Fn9709(m, ai, 1, c+16)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	cJ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = cJ
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = b3
	ji = *(*int32)(unsafe.Add(a, _consts[63]))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+196))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	b4 = c + 1072
	m.StepsLeft = b - 1
	jk = Fn9719(m, ai, jj, b4, 1, b3, c+8)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+252)) = 4412
	*(*int32)(unsafe.Add(a, uint32(ai)+240)) = 75572092
	m.StepsLeft = b - 1
	aB = Fn10142(m, 8707515, 6, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn9524(m, 24)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(w))) = 644245094401
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(jo)
	jp = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(jq)
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = w
	m.StepsLeft = b - 1
	Fn10144(m, aB, 8463194, h)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn9524(m, 24)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(x))) = 644245094401
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(jt)
	ju = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(ju)
	jv = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(jv)
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = x
	m.StepsLeft = b - 1
	Fn10144(m, aB, 8463166, b4)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw == 0 {
		*(*int32)(unsafe.Add(a, _consts[90])) = aB
		b5 = 0
		*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(b5)
		m.G0 = c + 1088
		m.StepsLeft = b
		return b5
	}
a:
	m.StepsLeft = b
	return 0
D:
	aN = 6
	goto E
F:
	aV = 6
	goto G
H:
	aZ = 6
	goto I
J:
	a0 = 6
	goto K
L:
	a5 = 6
	goto M
N:
	a6 = 6
	goto O
P:
	bl = 6
	goto Q
R:
	bO = 6
	goto S
}
func Fn7520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, mu, c, cL, ge, mv, gf, cM, mw, mx, W, my, cN, mz, mA, gg int32
	var mB, mC, cO, mD, mE, gh, gi, mF, bz, bA, bB, bC, mG, k, mH, gj int32
	var a5, mI, mJ, mK, mL, mM, bD, mN, gk, mO, mP, cP, gl, mQ, cQ, gm int32
	var gn, mR, gp, gq, mS, mT, aC, mU, mV, mW, gr, mX, gs, mY, d, mZ int32
	var h, m0, m1, gt, m2, I, Q, m3, R, cR, gu, m4, gv, cS, gw, bE int32
	var bF, m5, gx, m6, m7, gy, cT, gz, cU, a6, m8, gA, m9, bG, aD, gB int32
	var na, gC, cV, gD, nb, gE, cW, cX, gF, gG, gH, cY, gI, gJ, nc, cZ int32
	var nd, c0, c1, c2, gK, gL, gM, c3, gN, c4, ne, gO, nf, a7, ng, nh int32
	var ni, nj, ai, nk, gP, nl, l, aj, nm, E, aL, gQ, nn, c5, gR, gS int32
	var no, gT, gU, np, c6, gV, nq, c7, c8, c9, gW, gX, gY, da, gZ, db int32
	var dc, g0, nr, g1, dd, g2, bH, bI, ns, g3, nt, nu, g4, de, g5, df int32
	var a8, nv, nw, aM, nx, dg, dh, g6, g7, g8, di, g9, ha, ny, hb, nz int32
	var a9, nA, nB, nC, nD, nE, nF, nG, nH, hc, nI, ba, nJ, nK, nL, nM int32
	var aE, hd, nN, nO, he, nP, j, X, nQ, aF, dj, hf, nR, hg, dk, hh int32
	var bJ, bK, nS, hi, nT, nU, hj, dl, hk, dm, bL, nV, dn, nW, nX, hl int32
	var nY, nZ, aN, n0, n1, hm, v, n2, do, hn, n3, dp, ho, hp, n4, hq int32
	var hr, n5, hs, n6, bb, n7, n8, ht, n9, oa, dq, dr, ob, hu, ds, hv int32
	var bM, bN, oc, hw, od, oe, hx, dt, hy, du, bc, of, og, bO, oh, oi int32
	var oj, ok, aO, ol, om, hz, on, aG, oo, hA, op, e, F, oq, y, or int32
	var dv, hB, os, hC, dw, hD, bP, bQ, ot, hE, ou, ov, hF, dx, hG, dy int32
	var bR, ow, dz, ox, oy, hH, oz, oA, aP, oB, oC, hI, aQ, hJ, oD, dA int32
	var hK, hL, oE, hM, hN, oF, dB, oG, hO, dC, dD, dE, hP, hQ, hR, dF int32
	var hS, dG, oH, hT, oI, bd, oJ, oK, oL, oM, w, oN, dH, hU, oO, dI int32
	var hV, hW, oP, hX, hY, oQ, hZ, oR, be, oS, oT, h0, oU, oV, dJ, dK int32
	var oW, h1, dL, h2, bS, bT, oX, h3, oY, oZ, h4, dM, h5, dN, bf, o0 int32
	var o1, bU, o2, o3, o4, o5, aR, o6, o7, h6, o8, Y, o9, f, pa, h7 int32
	var pb, pc, pd, h8, pe, ax, S, pf, T, dO, h9, pg, ia, dP, ib, bV int32
	var bW, ph, ic, pi, pj, id, dQ, ie, dR, bg, ig, ih, ii, ij, bX, aH int32
	var ik, pk, il, dS, im, pl, in, dT, dU, io, ip, iq, dV, ir, is, pm int32
	var dW, pn, dX, dY, dZ, it, iu, iv, d0, iw, d1, ix, po, pp, pq, aS int32
	var pr, iy, ps, pt, iz, d2, pu, bY, pv, pw, px, py, ak, pz, iA, pA int32
	var J, K, pB, L, aT, iB, pC, d3, iC, iD, pD, iE, iF, pE, d4, pF int32
	var iG, d5, d6, d7, iH, iI, iJ, d8, iK, d9, ea, iL, pG, iM, eb, iN int32
	var bZ, b0, pH, iO, pI, pJ, iP, ec, iQ, ed, b1, pK, ee, pL, iR, iS int32
	var iT, pM, ef, iU, pN, b2, pO, pP, pQ, b3, pR, iV, pS, pT, pU, Z int32
	var pV, pW, iW, al, aa, b4, iX, eg, pX, pY, pZ, iY, iZ, z, i0, p0 int32
	var aU, i1, p1, eh, i2, i3, p2, i4, i5, p3, ei, p4, i6, ej, ek, el int32
	var i7, i8, i9, em, ja, en, am, p5, eo, jb, p6, ep, jc, p7, jd, p8 int32
	var p9, je, qa, qb, bh, qc, an, qd, qe, qf, jf, qg, eq, jg, qh, er int32
	var jh, qi, ji, qj, qk, jj, i, ql, qm, ao, jk, qn, qo, es, et, qp int32
	var jl, eu, jm, b5, b6, qq, jn, qr, qs, jo, ev, jp, ew, bi, qt, qu int32
	var b7, qv, jq, qw, qx, ex, qy, b8, qz, qA, qB, jr, qC, qD, qE, qF int32
	var qG, qH, js, qI, jt, qJ, ey, qK, qL, ju, ez, eA, qM, ay, qN, qO int32
	var jv, ap, az, b9, eB, jw, qP, qQ, qR, jx, jy, bj, jz, qS, qT, qU int32
	var qV, bk, qW, eC, qX, qY, qZ, jA, q0, g, eD, jB, q1, eE, jC, jD int32
	var q2, jE, jF, q3, q4, aq, jG, q5, q6, eF, eG, q7, jH, eH, jI, ca int32
	var cb, q8, jJ, q9, ra, jK, eI, jL, eJ, bl, rb, rc, cc, rd, jM, re int32
	var rf, eK, rg, cd, rh, ri, rj, jN, rk, rl, rm, rn, ro, rp, jO, rq int32
	var jP, rr, aV, rs, rt, jQ, ru, bm, rv, jR, rw, x, G, rx, A, ry int32
	var eL, jS, rz, jT, eM, jU, ce, cf, rA, jV, rB, rC, jW, eN, jX, eO int32
	var cg, rD, eP, rE, jY, jZ, j0, rF, eQ, j1, rG, ch, rH, aW, j2, rI int32
	var eR, j3, j4, rJ, j5, j6, rK, eS, rL, j7, eT, eU, eV, j8, j9, ka int32
	var eW, kb, eX, rM, rN, ci, rO, kc, rP, rQ, rR, n, rS, eY, kd, rT int32
	var eZ, ke, kf, rU, kg, kh, rV, rW, ar, ki, rX, rY, e0, e1, rZ, kj int32
	var e2, kk, cj, ck, r0, kl, r1, r2, km, e3, kn, e4, bn, r3, r4, cl int32
	var r5, ko, r6, r7, e5, r8, cm, r9, sa, sb, kp, sc, sd, se, sf, sg int32
	var sh, kq, si, kr, sj, aX, sk, sl, ks, sm, ab, sn, kt, so, N, ac int32
	var sp, aI, e6, ku, sq, kv, e7, kw, cn, co, sr, kx, ss, st, ky, e8 int32
	var kz, e9, cp, su, fa, sv, kA, kB, kC, sw, fb, kD, sx, cq, sy, o int32
	var sz, fc, kE, sA, fd, kF, kG, sB, kH, kI, sC, sD, as, kJ, sE, sF int32
	var fe, ff, sG, kK, fg, kL, cr, cs, sH, kM, sI, sJ, kN, fh, kO, fi int32
	var bo, sK, sL, ct, sM, kP, sN, sO, fj, sP, cu, sQ, sR, sS, kQ, sT int32
	var sU, sV, sW, sX, sY, kR, sZ, kS, s0, aY, s1, s2, kT, s3, aJ, s4 int32
	var kU, s5, U, at, s6, H, aZ, kV, s7, fk, kW, kX, s8, kY, kZ, s9 int32
	var fl, k0, ta, fm, fn, fo, k1, k2, k3, fp, k4, fq, k5, tb, fr, k6 int32
	var tc, k7, fs, k8, cv, cw, td, k9, te, tf, la, ft, lb, fu, bp, tg int32
	var th, cx, ti, fv, fw, lc, ld, le, fx, lf, lg, tj, tk, a0, tl, lh int32
	var tm, tn, fy, to, cy, tp, tq, tr, ts, cz, tt, li, tu, tv, tw, tx int32
	var ty, aK, s, t, q, tz, tA, lj, tB, p, O, tC, P, a1, lk, tD int32
	var fz, ll, lm, tE, ln, lo, tF, fA, tG, lp, fB, fC, fD, lq, lr, ls int32
	var fE, lt, fF, fG, lu, tH, lv, fH, lw, cA, cB, tI, lx, tJ, tK, ly int32
	var fI, lz, fJ, cC, tL, fK, tM, tN, lA, tO, tP, a2, tQ, tR, lB, tS int32
	var lC, tT, bq, tU, tV, tW, tX, ad, tY, tZ, lD, B, ae, cD, lE, fL int32
	var t0, t1, t2, lF, lG, C, lH, t3, a3, lI, t4, fM, lJ, lK, t5, lL int32
	var lM, t6, fN, t7, lN, fO, fP, fQ, lO, lP, lQ, fR, lR, fS, au, t8 int32
	var fT, lS, t9, fU, lT, ua, lU, ub, uc, lV, ud, ue, br, uf, av, ug int32
	var uh, ui, lW, uj, fV, lX, uk, fW, lY, ul, lZ, um, un, l2, u, uo int32
	var l3, up, bs, uq, ur, l4, us, ut, fX, fY, uu, l5, fZ, l6, cE, cF int32
	var uv, l7, uw, ux, l8, f0, l9, f1, bt, uy, uz, cG, uA, uB, uC, uD int32
	var f2, uE, uF, ma, f3, f4, uG, aA, uH, uI, mb, D, aB, cH, f5, mc int32
	var uJ, uK, uL, md, me, bu, mf, uM, uN, uO, uP, bv, uQ, f6, uR, uS int32
	var uT, mg, uU, r, f7, mh, uV, f8, mi, mj, uW, mk, ml, uX, mm, uY int32
	var bw, uZ, u0, mn, u1, u2, f9, ga, u3, mo, gb, mp, cI, cJ, u4, mq int32
	var u5, u6, mr, gc, ms, gd, bx, u7, u8, cK, u9, va, vb, vc, a4, vd int32
	var ve, mt, vf, by, V, af, ag, aw int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv int64
	var vw, vx, vy, vz, vA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nL, n9, oj, oL, oU, o4, pT, qn, qD, q5, rl, rQ, rX, sd, sE, sU
	_, _, _, _, _, _ = tv, tW, us, uC, u1, vb
	ah = 0
	mu = m.G0
	c = mu - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(cL-4) <= 4294967292 {
		goto bt
	}
	gf = l0 + 48
	cM = 9
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if mw == 10 {
		goto bu
	}
	W = gf
bv:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if my != 7 {
		goto bw
	}
	if cL == 1 {
		k = ah
		goto v
	}
	cN = l0 - -64
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if mz == 4 {
		goto bx
	}
	gg = 2
	m.StepsLeft = b - 1
	mB = Fn9638(m, cN, c+12, gg)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if mB != 0 {
		goto R
	}
	bz = cM
	bA = gg
	bB = cN
	bC = 0
C:
	m.StepsLeft = b - 1
	Fn9614(m, bz, bA, 0, bC, bB)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	aw = c
i:
	m.G0 = aw + 32
	m.StepsLeft = b
	return
v:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gj = mH & 256
	if gj == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	mI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(mI) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	mJ = Fn11465(m, a5)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(W))) = mJ
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if mL&64 != 0 {
		goto D
	}
	mM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = mM - 1
D:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	if 7 <= uint32(bD) {
		goto by
	}
	if int32(1)<<(uint(bD)%32)&67 != 0 {
		goto bz
	}
	gk = 0
bA:
	if gk != 0 {
		goto S
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 < uint32(mO) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8703426, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	aw = c
	goto i
bt:
	ge = 1
	m.StepsLeft = b - 1
	Fn9613(m, ge, 3)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv == 0 {
		bz = ge
		bA = ah
		bB = ah
		bC = 0
		goto C
	}
a:
	m.StepsLeft = b
	return
bu:
	mx = *(*int32)(unsafe.Add(a, uint32(gf)))
	W = mx + 8
	goto bv
bw:
	bz = cM
	bA = 1
	bB = W
	bC = 6
	goto C
R:
	if cL != 3 {
		k = ah
		goto v
	}
	cO = l0 + 80
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if mD == 6 {
		goto bB
	}
	gh = 3
	m.StepsLeft = b - 1
	gi = Fn9631(m, cO, gh)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if gi != 0 {
		k = gi
		goto v
	}
	bz = cM
	bA = gh
	bB = cO
	bC = 4
	goto C
bx:
	mA = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mA
	goto R
bB:
	mE = *(*int32)(unsafe.Add(a, uint32(cO)))
	k = mE
	goto v
by:
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8703467, 0)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	aw = c
	goto i
S:
	if k == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cP == 0 {
		goto E
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	mQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gl)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(mQ)>>(uint(gl)%32))&1 == 0 {
		goto T
	}
	if cP == 1 {
		goto E
	}
	cQ = k + 17
	gm = cP - 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	mR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(mR)>>(uint(gn)%32))&1 == 0 {
		goto T
	}
	gp = 1
	gq = gm - gp
	if gq != 0 {
		cQ = cQ + gp
		gm = gq
		goto bC
	}
E:
	mS = *(*int32)(unsafe.Add(a, _consts[94]))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+27)))
	if mT&2 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	d = Fn10225(m)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if gj == 0 {
		goto bE
	}
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch m0 {
	case 0:
		goto bF
	default:
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if tA&4 != 0 {
		goto r
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	p = lj
	O = 0
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == lj+tB*24 {
		V = l1
		af = O
		ag = c
		goto c
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tC == 0 {
		ad = O
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if P == 0 {
		ad = O
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if a1 == 0 {
		ad = O
		goto d
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	tD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lk)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(tD)>>(uint(lk)%32))&1 == 0 {
		ad = O
		goto d
	}
	if a1 != 1 {
		goto bM
	}
bN:
	tF = *(*int32)(unsafe.Add(a, _consts[63]))
	fA = *(*int32)(unsafe.Add(a, uint32(tF)+88))
	if P == fA {
		ad = O
		goto d
	}
	tG = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	if tG == a1 {
		goto bO
	}
bP:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	tH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lv = *(*int32)(unsafe.Add(a, uint32(fG+(lu|tH)<<2)))
	if lv == -1 {
		goto U
	}
	fH = lv + fG
	lw = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	if lw == P {
		fJ = fH
		goto V
	}
	cA = fH
	cB = lw
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if base.B2i32(cB == 0)|base.B2i32(tI != lu) != 0 {
		goto W
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	tJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if lx != tJ {
		goto W
	}
	m.StepsLeft = b - 1
	tK = Fn26273(m, cB+16, P+16, lx)
	a = m.M
	b = m.StepsLeft
	if tK == 0 {
		fJ = cA
		goto V
	}
W:
	ly = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if ly == -1 {
		goto U
	}
	fI = ly + fG
	lz = *(*int32)(unsafe.Add(a, uint32(fI)+20))
	if lz != P {
		cA = fI
		cB = lz
		goto bQ
	}
	fJ = fI
V:
	cC = fJ
bR:
	if cC != 0 {
		goto bS
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tS == 10 {
		goto bT
	}
	m.StepsLeft = b - 1
	bq = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = 111669149698
	vy = *(*int64)(unsafe.Add(a, uint32(p)))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = tV
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = vy
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
bU:
	m.StepsLeft = b - 1
	tW = Fn11471(m, d, P, p)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
bV:
	ad = O + 1
d:
	p = p + 24
	O = ad
	goto bL
bz:
	gk = base.B2i32(uint32(bD) <= 6)
	goto bA
c:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(V))) = af
	aw = ag
	goto i
r:
	V = l1
	af = 0
	ag = c
	goto c
bH:
	uH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	uI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	mb = 0
	D = uI
	aB = mb
	cH = mb
	f5 = uH
	mc = ah
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f5 == 0 {
		V = l1
		af = aB
		ag = c
		goto c
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uJ&4 != 0 {
		goto bX
	}
	uK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	md = uL
	me = cH
	bu = uK
	mf = D + 24
bY:
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if uM == 0 {
		by = aB
		goto w
	}
	if bu != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	bv = Fn11862(m, md)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn7521(m, k, bv)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if uS&64 != 0 {
		r = f6
		goto F
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bv)))
	mg = uT - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mg
	if mg != 0 {
		r = f6
		goto F
	}
	m.StepsLeft = b - 1
	Fn9526(m, bv)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	r = f6
F:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if f7 == 0 {
		a4 = aB
		goto G
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(uV)>>(uint(mh)%32))&1 == 0 {
		a4 = aB
		goto G
	}
	if f7 != 1 {
		goto b0
	}
b1:
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if uX == 10 {
		goto b2
	}
	m.StepsLeft = b - 1
	bw = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bw))) = 111669149698
	vA = *(*int64)(unsafe.Add(a, uint32(D)))
	u0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = u0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = vA
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
b3:
	mn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mn == 0 {
		goto b4
	}
	f9 = mn
b5:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	mo = *(*int32)(unsafe.Add(a, uint32(ga+(u3|f9)<<2)))
	if mo == -1 {
		goto X
	}
	gb = mo + ga
	mp = *(*int32)(unsafe.Add(a, uint32(gb)+20))
	if mp == r {
		gd = gb
		goto Y
	}
	cI = gb
	cJ = mp
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	if base.B2i32(cJ == 0)|base.B2i32(u4 != f9) != 0 {
		goto Z
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	u5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if mq != u5 {
		goto Z
	}
	m.StepsLeft = b - 1
	u6 = Fn26273(m, cJ+16, r+16, mq)
	a = m.M
	b = m.StepsLeft
	if u6 == 0 {
		gd = cI
		goto Y
	}
Z:
	mr = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if mr == -1 {
		goto X
	}
	gc = mr + ga
	ms = *(*int32)(unsafe.Add(a, uint32(gc)+20))
	if ms != r {
		cI = gc
		cJ = ms
		goto b6
	}
	gd = gc
Y:
	bx = gd
b7:
	if bx != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	vb = Fn11471(m, d, r, D)
	a = m.M
	b = m.StepsLeft
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
b9:
	a4 = aB + 1
G:
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if vd&64 != 0 {
		by = a4
		goto w
	}
	ve = *(*int32)(unsafe.Add(a, uint32(r)))
	mt = ve - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = mt
	if mt != 0 {
		by = a4
		goto w
	}
	m.StepsLeft = b - 1
	Fn9526(m, r)
	a = m.M
	b = m.StepsLeft
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	by = a4
w:
	D = mf
	aB = by
	cH = me
	f5 = f5 - 1
	mc = bu
	goto bW
bI:
	tY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	tZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lD = 0
	B = tZ
	ae = lD
	cD = lD
	lE = ah
	fL = tY
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fL == 0 {
		V = l1
		af = ae
		ag = c
		goto c
	}
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t0&4 != 0 {
		goto cb
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	t2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	lF = t2
	lG = cD
	C = t1
	lH = B + 24
cc:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if t3 == 0 {
		aA = ae
		goto l
	}
	if C != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	br = Fn11862(m, lF)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn7521(m, k, br)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if uh&64 != 0 {
		goto aa
	}
	ui = *(*int32)(unsafe.Add(a, uint32(br)))
	lW = ui - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = lW
	if lW != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn9526(m, br)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
aa:
	fV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fV == 0 {
		goto H
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	uk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lX)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(uk)>>(uint(lX)%32))&1 == 0 {
		goto H
	}
	if fV == 1 {
		u = av
		goto s
	}
	fW = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(fW+av+17))))
	ul = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lY)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(ul)>>(uint(lY)%32))&1 == 0 {
		goto H
	}
	lZ = fW + 1
	if lZ != fV-1 {
		fW = lZ
		goto ce
	}
	u = av
s:
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if uo == 10 {
		goto cf
	}
	m.StepsLeft = b - 1
	bs = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bs))) = 111669149698
	vz = *(*int64)(unsafe.Add(a, uint32(B)))
	ur = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = ur
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = vz
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
cg:
	l4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if l4 == 0 {
		goto ch
	}
	fX = l4
ci:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	uu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(fY+(uu|fX)<<2)))
	if l5 == -1 {
		goto ab
	}
	fZ = l5 + fY
	l6 = *(*int32)(unsafe.Add(a, uint32(fZ)+20))
	if l6 == u {
		f1 = fZ
		goto ac
	}
	cE = fZ
	cF = l6
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uv = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	if base.B2i32(cF == 0)|base.B2i32(uv != fX) != 0 {
		goto ad
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	uw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l7 != uw {
		goto ad
	}
	m.StepsLeft = b - 1
	ux = Fn26273(m, cF+16, u+16, l7)
	a = m.M
	b = m.StepsLeft
	if ux == 0 {
		f1 = cE
		goto ac
	}
ad:
	l8 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if l8 == -1 {
		goto ab
	}
	f0 = l8 + fY
	l9 = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	if l9 != u {
		cE = f0
		cF = l9
		goto cj
	}
	f1 = f0
ac:
	bt = f1
ck:
	if bt != 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	uC = Fn11471(m, d, u, B)
	a = m.M
	b = m.StepsLeft
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
cm:
	f2 = ae + 1
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if uE&64 != 0 {
		aA = f2
		goto l
	}
	uF = *(*int32)(unsafe.Add(a, uint32(u)))
	ma = uF - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ma
	if ma != 0 {
		aA = f2
		goto l
	}
	f3 = u
	f4 = f2
ae:
	m.StepsLeft = b - 1
	Fn9526(m, f3)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	aA = f4
l:
	B = lH
	ae = aA
	cD = lG
	lE = C
	fL = fL - 1
	goto ca
bE:
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	pa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h7
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = pa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if h7&65280 != 0 {
		goto cn
	}
co:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch pc {
	case 0:
		goto cp
	default:
	case 2:
		goto cq
	case 3:
		goto cr
	case 4:
		goto cs
	case 5:
		goto ct
	case 6:
		goto cu
	}
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pz&4 != 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = iA
	K = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == iA+pA*24 {
		s = l1
		t = K
		q = c
		goto b
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pB == 0 {
		Z = K
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if L == 0 {
		Z = K
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aT == 0 {
		Z = K
		goto e
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	pC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iB)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(pC)>>(uint(iB)%32))&1 == 0 {
		Z = K
		goto e
	}
	if aT != 1 {
		goto cw
	}
cx:
	pE = *(*int32)(unsafe.Add(a, _consts[63]))
	d4 = *(*int32)(unsafe.Add(a, uint32(pE)+88))
	if L == d4 {
		Z = K
		goto e
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if pF == aT {
		goto cy
	}
cz:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(ea+(iL|pG)<<2)))
	if iM == -1 {
		goto af
	}
	eb = iM + ea
	iN = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if iN == L {
		ed = eb
		goto ag
	}
	bZ = eb
	b0 = iN
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if base.B2i32(b0 == 0)|base.B2i32(pH != iL) != 0 {
		goto ah
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	pI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if iO != pI {
		goto ah
	}
	m.StepsLeft = b - 1
	pJ = Fn26273(m, b0+16, L+16, iO)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		ed = bZ
		goto ag
	}
ah:
	iP = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if iP == -1 {
		goto af
	}
	ec = iP + ea
	iQ = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if iQ != L {
		bZ = ec
		b0 = iQ
		goto cA
	}
	ed = ec
ag:
	b1 = ed
cB:
	if b1 != 0 {
		goto cC
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pP == 10 {
		goto cD
	}
	b3 = J
cE:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+9)))
	if pR != 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	pT = Fn11471(m, d, L, b3)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
cH:
	Z = K + 1
e:
	J = J + 24
	K = Z
	goto cv
T:
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8555770, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	aw = c
	goto i
bD:
	m.StepsLeft = b - 1
	aC = Fn10196(m)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = mV
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8401178, c)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if gr&64 != 0 {
		aw = c
		goto i
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aC)))
	gs = mX - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gs
	if gs != 0 {
		aw = c
		goto i
	}
	if gr&128 != 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	Fn9526(m, aC)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	aw = c
	goto i
cI:
	m.StepsLeft = b - 1
	Fn26300(m, aC)
	a = m.M
	b = m.StepsLeft
	aw = c
	goto i
bG:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if oo&4 != 0 {
		goto r
	}
	hA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	op = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = hA
	F = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == hA+op*24 {
		V = l1
		af = F
		ag = c
		goto c
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oq == 0 {
		Y = F
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		Y = F
		goto f
	}
	or = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if or == 0 {
		Y = F
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	os = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(dv+(hB|os)<<2)))
	if hC == -1 {
		goto ai
	}
	dw = hC + dv
	hD = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if hD == y {
		dy = dw
		goto aj
	}
	bP = dw
	bQ = hD
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if base.B2i32(bQ == 0)|base.B2i32(ot != hB) != 0 {
		goto ak
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if hE != ou {
		goto ak
	}
	m.StepsLeft = b - 1
	ov = Fn26273(m, bQ+16, y+16, hE)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		dy = bP
		goto aj
	}
ak:
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if hF == -1 {
		goto ai
	}
	dx = hF + dv
	hG = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	if hG != y {
		bP = dx
		bQ = hG
		goto cK
	}
	dy = dx
aj:
	bR = dy
cL:
	if bR != 0 {
		goto cM
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aQ == 0 {
		Y = F
		goto f
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	oD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hJ)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(oD)>>(uint(hJ)%32))&1 == 0 {
		Y = F
		goto f
	}
	if aQ != 1 {
		goto cN
	}
cO:
	oF = *(*int32)(unsafe.Add(a, _consts[63]))
	dB = *(*int32)(unsafe.Add(a, uint32(oF)+88))
	if y == dB {
		goto x
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if oG == aQ {
		goto cP
	}
cQ:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oH == 10 {
		goto cR
	}
	m.StepsLeft = b - 1
	bd = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bd))) = 111669149698
	vm = *(*int64)(unsafe.Add(a, uint32(e)))
	oK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = oK
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = vm
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
cS:
	m.StepsLeft = b - 1
	oL = Fn11471(m, d, y, e)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
cT:
	Y = F + 1
f:
	e = e + 24
	F = Y
	goto cJ
bJ:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if nO&4 != 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = he
	X = 0
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == he+nP*24 {
		V = l1
		af = X
		ag = c
		goto c
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if nQ == 0 {
		aG = X
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aF == 0 {
		aG = X
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(dj+(hf|nR)<<2)))
	if hg == -1 {
		goto al
	}
	dk = hg + dj
	hh = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if hh == aF {
		dm = dk
		goto am
	}
	bJ = dk
	bK = hh
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if base.B2i32(bK == 0)|base.B2i32(nS != hf) != 0 {
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if hi != nT {
		goto an
	}
	m.StepsLeft = b - 1
	nU = Fn26273(m, bK+16, aF+16, hi)
	a = m.M
	b = m.StepsLeft
	if nU == 0 {
		dm = bJ
		goto am
	}
an:
	hj = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hj == -1 {
		goto al
	}
	dl = hj + dj
	hk = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if hk != aF {
		bJ = dl
		bK = hk
		goto cV
	}
	dm = dl
am:
	bL = dm
cW:
	if bL == 0 {
		aG = X
		goto o
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+8)))
	if nV != 12 {
		goto ao
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bL)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+8)))
	if nW != 0 {
		goto ao
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if nX == 10 {
		goto cX
	}
	m.StepsLeft = b - 1
	aN = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aN))) = 111669149698
	vj = *(*int64)(unsafe.Add(a, uint32(j)))
	n1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = n1
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = vj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	hm = aN
cY:
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dn))) = hm
	aG = X + 1
o:
	j = j + 24
	X = aG
	goto cU
ap:
	hd = 0
	m.StepsLeft = b - 1
	Fn12111(m, hd, 8502389, hd)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	V = l1
	af = -1
	ag = c
	goto c
bF:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if nk&4 != 0 {
		goto r
	}
	gP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = gP
	aj = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == gP+nl*24 {
		V = l1
		af = aj
		ag = c
		goto c
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nm == 0 {
		aE = aj
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if E == 0 {
		aE = aj
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aL == 0 {
		aE = aj
		goto p
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	nn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gQ)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(nn)>>(uint(gQ)%32))&1 == 0 {
		aE = aj
		goto p
	}
	if aL != 1 {
		goto c0
	}
c1:
	np = *(*int32)(unsafe.Add(a, _consts[63]))
	c6 = *(*int32)(unsafe.Add(a, uint32(np)+88))
	if E == c6 {
		goto aq
	}
	gV = E + 16
	nq = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if nq == aL {
		goto c2
	}
c3:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dc+(g0|nr)<<2)))
	if g1 == -1 {
		goto ar
	}
	dd = g1 + dc
	g2 = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if g2 == E {
		df = dd
		goto as
	}
	bH = dd
	bI = g2
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	if base.B2i32(bI == 0)|base.B2i32(ns != g0) != 0 {
		goto at
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	nt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if g3 != nt {
		goto at
	}
	m.StepsLeft = b - 1
	nu = Fn26273(m, bI+16, E+16, g3)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		df = bH
		goto as
	}
at:
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if g4 == -1 {
		goto ar
	}
	de = g4 + dc
	g5 = *(*int32)(unsafe.Add(a, uint32(de)+20))
	if g5 != E {
		bH = de
		bI = g5
		goto c4
	}
	df = de
as:
	a8 = df
c5:
	if a8 != 0 {
		goto c6
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if nH == 10 {
		goto c7
	}
	m.StepsLeft = b - 1
	ba = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ba))) = 111669149698
	vi = *(*int64)(unsafe.Add(a, uint32(l)))
	nK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nK
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = vi
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
c8:
	m.StepsLeft = b - 1
	nL = Fn11471(m, d, E, l)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
c9:
	aE = aj + 1
p:
	l = l + 24
	aj = aE
	goto cZ
bK:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if m1&4 != 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = gt
	Q = 0
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == gt+m2*24 {
		V = l1
		af = Q
		ag = c
		goto c
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if m3 == 0 {
		ai = Q
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if R == 0 {
		ai = Q
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(cR+(gu|m4)<<2)))
	if gv == -1 {
		goto au
	}
	cS = gv + cR
	gw = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gw == R {
		cU = cS
		goto av
	}
	bE = cS
	bF = gw
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if base.B2i32(bF == 0)|base.B2i32(m5 != gu) != 0 {
		goto aw
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if gx != m6 {
		goto aw
	}
	m.StepsLeft = b - 1
	m7 = Fn26273(m, bF+16, R+16, gx)
	a = m.M
	b = m.StepsLeft
	if m7 == 0 {
		cU = bE
		goto av
	}
aw:
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if gy == -1 {
		goto au
	}
	cT = gy + cR
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if gz != R {
		bE = cT
		bF = gz
		goto db
	}
	cU = cT
av:
	a6 = cU
dc:
	if a6 == 0 {
		ai = Q
		goto j
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if m8 == 12 {
		goto dd
	}
	bG = a6
de:
	aD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aD == 0 {
		ai = Q
		goto j
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	na = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gB)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(na)>>(uint(gB)%32))&1 == 0 {
		ai = Q
		goto j
	}
	gC = R + 16
	if aD == 1 {
		goto ax
	}
	cV = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cV+(R+17)))))
	nb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(nb)>>(uint(gD)%32))&1 == 0 {
		ai = Q
		goto j
	}
	gE = cV + 1
	if aD-1 != gE {
		cV = gE
		goto df
	}
	if aD != 7 {
		goto ax
	}
	cW = gC
	cX = 8867264
	gF = 7
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if gG == gH {
		goto dh
	}
	gJ = gG - gH
di:
	if gJ == 0 {
		ai = Q
		goto j
	}
ax:
	nc = *(*int32)(unsafe.Add(a, _consts[63]))
	cZ = *(*int32)(unsafe.Add(a, uint32(nc)+88))
	if R == cZ {
		goto ay
	}
	nd = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if nd == aD {
		goto dj
	}
dk:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ne == 10 {
		goto dl
	}
	m.StepsLeft = b - 1
	a7 = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a7))) = 111669149698
	vg = *(*int64)(unsafe.Add(a, uint32(I)))
	nh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = nh
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = vg
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
dm:
	m.StepsLeft = b - 1
	Fn12036(m, bG)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bG))) = nj
	ai = Q + 1
j:
	I = I + 24
	Q = ai
	goto da
ay:
	goto ap
au:
	a6 = 0
	goto dc
dd:
	gA = *(*int32)(unsafe.Add(a, uint32(a6)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+8)))
	if m9 == 0 {
		ai = Q
		goto j
	}
	bG = gA
	goto de
dh:
	cY = 1
	gI = gF - cY
	if gI != 0 {
		cW = cW + cY
		cX = cX + cY
		gF = gI
		goto dg
	}
	gJ = 0
	goto di
dj:
	c0 = 0
	if aD == c0 {
		c4 = c0
		goto az
	}
	c1 = gC
	c2 = cZ + 16
	gK = aD
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gL == gM {
		goto do
	}
	c4 = gL - gM
az:
	if c4 == 0 {
		goto ay
	}
	goto dk
do:
	c3 = 1
	gN = gK - c3
	if gN != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		gK = gN
		goto dn
	}
	c4 = c0
	goto az
dl:
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	nf = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = nf + 1
	goto dm
aq:
	goto ap
c0:
	c5 = E + 17
	gR = aL - 1
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	no = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gS)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(no)>>(uint(gS)%32))&1 == 0 {
		aE = aj
		goto p
	}
	gT = 1
	gU = gR - gT
	if gU != 0 {
		c5 = c5 + gT
		gR = gU
		goto dp
	}
	goto c1
c2:
	c7 = 0
	if aL == c7 {
		db = c7
		goto aA
	}
	c8 = gV
	c9 = c6 + 16
	gW = aL
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if gX == gY {
		goto dr
	}
	db = gX - gY
aA:
	if db == 0 {
		goto aq
	}
	goto c3
dr:
	da = 1
	gZ = gW - da
	if gZ != 0 {
		c8 = c8 + da
		c9 = c9 + da
		gW = gZ
		goto dq
	}
	db = c7
	goto aA
ar:
	a8 = 0
	goto c5
c6:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	if nv == 12 {
		goto ds
	}
	aM = a8
dt:
	nx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if nx == 7 {
		goto du
	}
dv:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ny == 10 {
		goto dw
	}
	m.StepsLeft = b - 1
	a9 = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a9))) = 111669149698
	vh = *(*int64)(unsafe.Add(a, uint32(l)))
	nB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = nB
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = vh
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
dx:
	nC = *(*int32)(unsafe.Add(a, uint32(aM)))
	nD = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nD
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = nC
	nF = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(aM))) = nF
	m.StepsLeft = b - 1
	Fn12036(m, c+16)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto c9
ds:
	nw = *(*int32)(unsafe.Add(a, uint32(a8)))
	aM = nw
	goto dt
du:
	dg = gV
	dh = 8867264
	g6 = 7
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if g7 == g8 {
		goto dz
	}
	ha = g7 - g8
dA:
	if ha == 0 {
		aE = aj
		goto p
	}
	goto dv
dz:
	di = 1
	g9 = g6 - di
	if g9 != 0 {
		dg = dg + di
		dh = dh + di
		g6 = g9
		goto dy
	}
	ha = 0
	goto dA
dw:
	hb = *(*int32)(unsafe.Add(a, uint32(l)))
	nz = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = nz + 1
	goto dx
c7:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	nI = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = nI + 1
	goto c8
al:
	bL = 0
	goto cW
ao:
	m.StepsLeft = b - 1
	v = Fn7521(m, k, aF)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if do == 0 {
		aO = X
		goto I
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	n3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hn)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(n3)>>(uint(hn)%32))&1 == 0 {
		aO = X
		goto I
	}
	if do != 1 {
		goto dB
	}
dC:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if n5 == 10 {
		goto dD
	}
	m.StepsLeft = b - 1
	bb = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(bb))) = 111669149698
	vk = *(*int64)(unsafe.Add(a, uint32(j)))
	n8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = n8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = vk
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
dE:
	ht = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ht == 0 {
		goto dF
	}
	dq = ht
dG:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ob = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(dr+(ob|dq)<<2)))
	if hu == -1 {
		goto aB
	}
	ds = hu + dr
	hv = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if hv == v {
		du = ds
		goto aC
	}
	bM = ds
	bN = hv
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if base.B2i32(bN == 0)|base.B2i32(oc != dq) != 0 {
		goto aD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	od = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if hw != od {
		goto aD
	}
	m.StepsLeft = b - 1
	oe = Fn26273(m, bN+16, v+16, hw)
	a = m.M
	b = m.StepsLeft
	if oe == 0 {
		du = bM
		goto aC
	}
aD:
	hx = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if hx == -1 {
		goto aB
	}
	dt = hx + dr
	hy = *(*int32)(unsafe.Add(a, uint32(dt)+20))
	if hy != v {
		bM = dt
		bN = hy
		goto dH
	}
	du = dt
aC:
	bc = du
dI:
	if bc != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	oj = Fn11471(m, d, v, j)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
dK:
	aO = X + 1
I:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ol&64 != 0 {
		aG = aO
		goto o
	}
	om = *(*int32)(unsafe.Add(a, uint32(v)))
	hz = om - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hz
	if hz != 0 {
		aG = aO
		goto o
	}
	m.StepsLeft = b - 1
	Fn9526(m, v)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	aG = aO
	goto o
cX:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	nY = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = nY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(j)))
	hm = nZ
	goto cY
dB:
	dp = v + 17
	ho = do - 1
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	n4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(n4)>>(uint(hp)%32))&1 == 0 {
		aO = X
		goto I
	}
	hq = 1
	hr = ho - hq
	if hr != 0 {
		dp = dp + hq
		ho = hr
		goto dL
	}
	goto dC
dD:
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	n6 = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = n6 + 1
	goto dE
dF:
	m.StepsLeft = b - 1
	n9 = Fn11996(m, v)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = oa
	goto dG
aB:
	bc = 0
	goto dI
dJ:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	if of == 12 {
		goto dM
	}
	bO = bc
dN:
	m.StepsLeft = b - 1
	Fn12036(m, bO)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bO))) = oi
	goto dK
dM:
	og = *(*int32)(unsafe.Add(a, uint32(bc)))
	bO = og
	goto dN
x:
	m.StepsLeft = b - 1
	w = Fn7521(m, k, y)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dH == 0 {
		aR = F
		goto J
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	oO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hU)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(oO)>>(uint(hU)%32))&1 == 0 {
		aR = F
		goto J
	}
	if dH != 1 {
		goto dO
	}
dP:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oQ == 10 {
		goto dQ
	}
	m.StepsLeft = b - 1
	be = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(be))) = 111669149698
	vn = *(*int64)(unsafe.Add(a, uint32(e)))
	oT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = oT
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = vn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = be
dR:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if h0 == 0 {
		goto dS
	}
	dJ = h0
dT:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dK+(oW|dJ)<<2)))
	if h1 == -1 {
		goto aE
	}
	dL = h1 + dK
	h2 = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if h2 == w {
		dN = dL
		goto aF
	}
	bS = dL
	bT = h2
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	if base.B2i32(bT == 0)|base.B2i32(oX != dJ) != 0 {
		goto aG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h3 != oY {
		goto aG
	}
	m.StepsLeft = b - 1
	oZ = Fn26273(m, bT+16, w+16, h3)
	a = m.M
	b = m.StepsLeft
	if oZ == 0 {
		dN = bS
		goto aF
	}
aG:
	h4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if h4 == -1 {
		goto aE
	}
	dM = h4 + dK
	h5 = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if h5 != w {
		bS = dM
		bT = h5
		goto dU
	}
	dN = dM
aF:
	bf = dN
dV:
	if bf != 0 {
		goto dW
	}
	m.StepsLeft = b - 1
	o4 = Fn11471(m, d, w, e)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
dX:
	aR = F + 1
J:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if o6&64 != 0 {
		Y = aR
		goto f
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(w)))
	h6 = o7 - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h6
	if h6 != 0 {
		Y = aR
		goto f
	}
	m.StepsLeft = b - 1
	Fn9526(m, w)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	Y = aR
	goto f
ai:
	bR = 0
	goto cL
cM:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if ow != 12 {
		goto x
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bR)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	if ox != 0 {
		goto x
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if oy == 10 {
		goto dY
	}
	m.StepsLeft = b - 1
	aP = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 111669149698
	vl = *(*int64)(unsafe.Add(a, uint32(e)))
	oC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = oC
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = vl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	hI = aP
dZ:
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(dz))) = hI
	goto cT
dY:
	hH = *(*int32)(unsafe.Add(a, uint32(e)))
	oz = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = oz + 1
	oA = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = oA
	goto dZ
cN:
	dA = y + 17
	hK = aQ - 1
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hL)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(oE)>>(uint(hL)%32))&1 == 0 {
		Y = F
		goto f
	}
	hM = 1
	hN = hK - hM
	if hN != 0 {
		dA = dA + hM
		hK = hN
		goto d0
	}
	goto cO
cP:
	hO = 16
	dC = 0
	if aQ == dC {
		dG = dC
		goto aH
	}
	dD = y + hO
	dE = dB + hO
	hP = aQ
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hQ == hR {
		goto d2
	}
	dG = hQ - hR
aH:
	if dG == 0 {
		goto x
	}
	goto cQ
d2:
	dF = 1
	hS = hP - dF
	if hS != 0 {
		dD = dD + dF
		dE = dE + dF
		hP = hS
		goto d1
	}
	dG = dC
	goto aH
cR:
	hT = *(*int32)(unsafe.Add(a, uint32(e)))
	oI = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = oI + 1
	goto cS
dO:
	dI = w + 17
	hV = dH - 1
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	oP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hW)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(oP)>>(uint(hW)%32))&1 == 0 {
		aR = F
		goto J
	}
	hX = 1
	hY = hV - hX
	if hY != 0 {
		dI = dI + hX
		hV = hY
		goto d3
	}
	goto dP
dQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)))
	oR = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = oR + 1
	goto dR
dS:
	m.StepsLeft = b - 1
	oU = Fn11996(m, w)
	a = m.M
	b = m.StepsLeft
	oV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dJ = oV
	goto dT
aE:
	bf = 0
	goto dV
dW:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	if o0 == 12 {
		goto d4
	}
	bU = bf
d5:
	m.StepsLeft = b - 1
	Fn12036(m, bU)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(bU))) = o3
	goto dX
d4:
	o1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bU = o1
	goto d5
cn:
	pb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pb + 1
	goto co
b:
	m.StepsLeft = b - 1
	Fn12036(m, q+16)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	V = s
	af = t
	ag = q
	goto c
t:
	s = l1
	t = 0
	q = c
	goto b
k:
	s = l1
	t = -1
	q = c
	goto b
cp:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s4&4 != 0 {
		goto t
	}
	kU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = kU
	at = 0
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == kU+s5*24 {
		s = l1
		t = at
		q = c
		goto b
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if s6 == 0 {
		aK = at
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if H == 0 {
		aK = at
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aZ == 0 {
		aK = at
		goto m
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	s7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kV)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(s7)>>(uint(kV)%32))&1 == 0 {
		aK = at
		goto m
	}
	if aZ != 1 {
		goto d7
	}
d8:
	s9 = *(*int32)(unsafe.Add(a, _consts[63]))
	fl = *(*int32)(unsafe.Add(a, uint32(s9)+88))
	if fl != H {
		goto d9
	}
ea:
	k5 = 0
	m.StepsLeft = b - 1
	Fn12111(m, k5, 8502389, k5)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto k
ct:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if sn&4 != 0 {
		goto t
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	so = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = kt
	ac = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == kt+so*24 {
		s = l1
		t = ac
		q = c
		goto b
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if sp == 0 {
		aJ = ac
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aI == 0 {
		aJ = ac
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	sq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(e6+(ku|sq)<<2)))
	if kv == -1 {
		goto aI
	}
	e7 = kv + e6
	kw = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if kw == aI {
		e9 = e7
		goto aJ
	}
	cn = e7
	co = kw
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if base.B2i32(co == 0)|base.B2i32(sr != ku) != 0 {
		goto aK
	}
	kx = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if kx != ss {
		goto aK
	}
	m.StepsLeft = b - 1
	st = Fn26273(m, co+16, aI+16, kx)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		e9 = cn
		goto aJ
	}
aK:
	ky = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if ky == -1 {
		goto aI
	}
	e8 = ky + e6
	kz = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	if kz != aI {
		cn = e8
		co = kz
		goto ec
	}
	e9 = e8
aJ:
	cp = e9
ed:
	if cp == 0 {
		aJ = ac
		goto q
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+8)))
	if su != 12 {
		goto aL
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cp)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+8)))
	if sv != 0 {
		goto aL
	}
	kA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if kA&65280 == 0 {
		cq = N
		goto aM
	}
	if kA&255 == 10 {
		goto ee
	}
	fb = N
ef:
	kD = *(*int32)(unsafe.Add(a, uint32(fb)))
	sx = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = sx + 1
	cq = fb
aM:
	vu = *(*int64)(unsafe.Add(a, uint32(cq)))
	sy = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = sy
	*(*int64)(unsafe.Add(a, uint32(fa))) = vu
	aJ = ac + 1
q:
	N = N + 24
	ac = aJ
	goto eb
cq:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if rv&4 != 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = jR
	G = 0
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == jR+rw*24 {
		s = l1
		t = G
		q = c
		goto b
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rx == 0 {
		ab = G
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if A == 0 {
		ab = G
		goto g
	}
	ry = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ry == 0 {
		ab = G
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(eL+(jS|rz)<<2)))
	if jT == -1 {
		goto aN
	}
	eM = jT + eL
	jU = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	if jU == A {
		eO = eM
		goto aO
	}
	ce = eM
	cf = jU
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if base.B2i32(cf == 0)|base.B2i32(rA != jS) != 0 {
		goto aP
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	rB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if jV != rB {
		goto aP
	}
	m.StepsLeft = b - 1
	rC = Fn26273(m, cf+16, A+16, jV)
	a = m.M
	b = m.StepsLeft
	if rC == 0 {
		eO = ce
		goto aO
	}
aP:
	jW = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if jW == -1 {
		goto aN
	}
	eN = jW + eL
	jX = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if jX != A {
		ce = eN
		cf = jX
		goto eh
	}
	eO = eN
aO:
	cg = eO
ei:
	if cg != 0 {
		goto ej
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aW == 0 {
		ab = G
		goto g
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	rI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(rI)>>(uint(j2)%32))&1 == 0 {
		ab = G
		goto g
	}
	if aW != 1 {
		goto ek
	}
el:
	rK = *(*int32)(unsafe.Add(a, _consts[63]))
	eS = *(*int32)(unsafe.Add(a, uint32(rK)+88))
	if A == eS {
		goto y
	}
	rL = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if rL == aW {
		goto em
	}
en:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rM == 10 {
		goto eo
	}
	ci = x
ep:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+9)))
	if rO != 0 {
		goto eq
	}
er:
	m.StepsLeft = b - 1
	rQ = Fn11471(m, d, A, ci)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
es:
	ab = G + 1
g:
	x = x + 24
	G = ab
	goto eg
cr:
	qN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jv = 0
	ap = qO
	az = jv
	b9 = jv
	eB = qN
	jw = ah
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		s = l1
		t = az
		q = c
		goto b
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if qP&4 != 0 {
		goto eu
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	qR = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	jx = qR
	jy = b9
	bj = qQ
	jz = ap + 24
ev:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if qS == 0 {
		bm = az
		goto z
	}
	if bj != 0 {
		goto ew
	}
	m.StepsLeft = b - 1
	bk = Fn11862(m, jx)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn7521(m, k, bk)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if qY&64 != 0 {
		g = eC
		goto K
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	jA = qZ - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jA
	if jA != 0 {
		g = eC
		goto K
	}
	m.StepsLeft = b - 1
	Fn9526(m, bk)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	g = eC
K:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eD == 0 {
		aV = az
		goto L
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	q1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jB)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(q1)>>(uint(jB)%32))&1 == 0 {
		aV = az
		goto L
	}
	if eD != 1 {
		goto ex
	}
ey:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if q3 == 10 {
		goto ez
	}
	aq = ap
eA:
	jG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jG == 0 {
		goto eB
	}
	eF = jG
eC:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(eG+(q7|eF)<<2)))
	if jH == -1 {
		goto aQ
	}
	eH = jH + eG
	jI = *(*int32)(unsafe.Add(a, uint32(eH)+20))
	if jI == g {
		eJ = eH
		goto aR
	}
	ca = eH
	cb = jI
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if base.B2i32(cb == 0)|base.B2i32(q8 != eF) != 0 {
		goto aS
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	q9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if jJ != q9 {
		goto aS
	}
	m.StepsLeft = b - 1
	ra = Fn26273(m, cb+16, g+16, jJ)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		eJ = ca
		goto aR
	}
aS:
	jK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if jK == -1 {
		goto aQ
	}
	eI = jK + eG
	jL = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if jL != g {
		ca = eI
		cb = jL
		goto eD
	}
	eJ = eI
aR:
	bl = eJ
eE:
	if bl != 0 {
		goto eF
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if rj != 0 {
		goto eG
	}
eH:
	m.StepsLeft = b - 1
	rl = Fn11471(m, d, g, aq)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
eI:
	aV = az + 1
L:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if rs&64 != 0 {
		bm = aV
		goto z
	}
	rt = *(*int32)(unsafe.Add(a, uint32(g)))
	jQ = rt - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = jQ
	if jQ != 0 {
		bm = aV
		goto z
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	bm = aV
z:
	ap = jz
	az = bm
	b9 = jy
	eB = eB - 1
	jw = bj
	goto et
cs:
	pV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iW = 0
	al = pW
	aa = iW
	b4 = iW
	iX = ah
	eg = pV
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg == 0 {
		s = l1
		t = aa
		q = c
		goto b
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pX&4 != 0 {
		goto eK
	}
	pY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	iY = pZ
	iZ = b4
	z = pY
	i0 = al + 24
eL:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if p0 == 0 {
		ay = aa
		goto n
	}
	if z != 0 {
		goto eM
	}
	m.StepsLeft = b - 1
	bh = Fn11862(m, iY)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn7521(m, k, bh)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if qe&64 != 0 {
		goto aT
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bh)))
	jf = qf - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jf
	if jf != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn9526(m, bh)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
aT:
	eq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if eq == 0 {
		goto M
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	qh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jg)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(qh)>>(uint(jg)%32))&1 == 0 {
		goto M
	}
	if eq == 1 {
		i = an
		goto u
	}
	er = 0
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(er+an+17))))
	qi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jh)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(qi)>>(uint(jh)%32))&1 == 0 {
		goto M
	}
	ji = er + 1
	if ji != eq-1 {
		er = ji
		goto eN
	}
	i = an
u:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if ql == 10 {
		goto eO
	}
	ao = al
eP:
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk == 0 {
		goto eQ
	}
	es = jk
eR:
	et = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(et+(qp|es)<<2)))
	if jl == -1 {
		goto aU
	}
	eu = jl + et
	jm = *(*int32)(unsafe.Add(a, uint32(eu)+20))
	if jm == i {
		ew = eu
		goto aV
	}
	b5 = eu
	b6 = jm
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if base.B2i32(b6 == 0)|base.B2i32(qq != es) != 0 {
		goto aW
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if jn != qr {
		goto aW
	}
	m.StepsLeft = b - 1
	qs = Fn26273(m, b6+16, i+16, jn)
	a = m.M
	b = m.StepsLeft
	if qs == 0 {
		ew = b5
		goto aV
	}
aW:
	jo = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if jo == -1 {
		goto aU
	}
	ev = jo + et
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	if jp != i {
		b5 = ev
		b6 = jp
		goto eS
	}
	ew = ev
aV:
	bi = ew
eT:
	if bi != 0 {
		goto eU
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if qB != 0 {
		goto eV
	}
eW:
	m.StepsLeft = b - 1
	qD = Fn11471(m, d, i, ao)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
eX:
	ey = aa + 1
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qK&64 != 0 {
		ay = ey
		goto n
	}
	qL = *(*int32)(unsafe.Add(a, uint32(i)))
	ju = qL - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ju
	if ju != 0 {
		ay = ey
		goto n
	}
	ez = i
	eA = ey
aX:
	m.StepsLeft = b - 1
	Fn9526(m, ez)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	ay = eA
n:
	al = i0
	aa = ay
	b4 = iZ
	iX = z
	eg = eg - 1
	goto eJ
cu:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if pd&4 != 0 {
		goto t
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = h8
	S = 0
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == h8+pe*24 {
		s = l1
		t = S
		q = c
		goto b
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if pf == 0 {
		ak = S
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if T == 0 {
		ak = S
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(dO+(h9|pg)<<2)))
	if ia == -1 {
		goto aY
	}
	dP = ia + dO
	ib = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if ib == T {
		dR = dP
		goto aZ
	}
	bV = dP
	bW = ib
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if base.B2i32(bW == 0)|base.B2i32(ph != h9) != 0 {
		goto a0
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if ic != pi {
		goto a0
	}
	m.StepsLeft = b - 1
	pj = Fn26273(m, bW+16, T+16, ic)
	a = m.M
	b = m.StepsLeft
	if pj == 0 {
		dR = bV
		goto aZ
	}
a0:
	id = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	if id == -1 {
		goto aY
	}
	dQ = id + dO
	ie = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	if ie != T {
		bV = dQ
		bW = ie
		goto eZ
	}
	dR = dQ
aZ:
	bg = dR
e0:
	if bg == 0 {
		ak = S
		goto h
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if ig == 12 {
		goto e1
	}
	ij = ig
	bX = bg
e2:
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if aH == 0 {
		ak = S
		goto h
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	pk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ik)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(pk)>>(uint(ik)%32))&1 == 0 {
		ak = S
		goto h
	}
	il = T + 16
	if aH == 1 {
		goto a1
	}
	dS = 0
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(dS+(T+17)))))
	pl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(im)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(pl)>>(uint(im)%32))&1 == 0 {
		ak = S
		goto h
	}
	in = dS + 1
	if aH-1 != in {
		dS = in
		goto e3
	}
	if aH != 7 {
		goto a1
	}
	dT = il
	dU = 8867264
	io = 7
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if ip == iq {
		goto e5
	}
	is = ip - iq
e6:
	if is == 0 {
		ak = S
		goto h
	}
a1:
	pm = *(*int32)(unsafe.Add(a, _consts[63]))
	dW = *(*int32)(unsafe.Add(a, uint32(pm)+88))
	if dW != T {
		goto e7
	}
e8:
	ix = 0
	m.StepsLeft = b - 1
	Fn12111(m, ix, 8502389, ix)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto k
h:
	ax = ax + 24
	S = ak
	goto eY
aY:
	bg = 0
	goto e0
e1:
	ih = *(*int32)(unsafe.Add(a, uint32(bg)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+8)))
	if ii == 0 {
		ak = S
		goto h
	}
	ij = ii
	bX = ih
	goto e2
e5:
	dV = 1
	ir = io - dV
	if ir != 0 {
		dT = dT + dV
		dU = dU + dV
		io = ir
		goto e4
	}
	is = 0
	goto e6
a2:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if pp == 10 {
		goto e9
	}
	aS = ax
fa:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+9)))
	if pr != 0 {
		goto fb
	}
	iz = ij
fc:
	if iz&255 == 10 {
		goto fd
	}
	bY = bX
fe:
	m.StepsLeft = b - 1
	Fn12037(m, bY)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	vo = *(*int64)(unsafe.Add(a, uint32(aS)))
	pw = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = pw
	*(*int64)(unsafe.Add(a, uint32(bY))) = vo
ff:
	py = *(*int32)(unsafe.Add(a, _consts[95]))
	if py != 0 {
		goto k
	}
	ak = S + 1
	goto h
e7:
	pn = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if aH != pn {
		goto a2
	}
	dX = 0
	if aH == dX {
		d1 = dX
		goto a3
	}
	dY = il
	dZ = dW + 16
	it = aH
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if iu == iv {
		goto fh
	}
	d1 = iu - iv
a3:
	if d1 != 0 {
		goto a2
	}
	goto e8
fh:
	d0 = 1
	iw = it - d0
	if iw != 0 {
		dY = dY + d0
		dZ = dZ + d0
		it = iw
		goto fg
	}
	d1 = dX
	goto a3
e9:
	pq = *(*int32)(unsafe.Add(a, uint32(ax)))
	aS = pq + 8
	goto fa
fi:
	m.StepsLeft = b - 1
	Fn9731(m, d2, aS)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto ff
fb:
	iy = *(*int32)(unsafe.Add(a, uint32(aS)))
	ps = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = ps + 1
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+8)))
	iz = pt
	goto fc
fd:
	d2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	pu = *(*int32)(unsafe.Add(a, uint32(d2)+24))
	if pu != 0 {
		goto fi
	}
	bY = d2 + 8
	goto fe
cw:
	d3 = L + 17
	iC = aT - 1
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	pD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iD)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(pD)>>(uint(iD)%32))&1 == 0 {
		Z = K
		goto e
	}
	iE = 1
	iF = iC - iE
	if iF != 0 {
		d3 = d3 + iE
		iC = iF
		goto fj
	}
	goto cx
cy:
	iG = 16
	d5 = 0
	if aT == d5 {
		d9 = d5
		goto a4
	}
	d6 = L + iG
	d7 = d4 + iG
	iH = aT
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iI == iJ {
		goto fl
	}
	d9 = iI - iJ
a4:
	if d9 == 0 {
		Z = K
		goto e
	}
	goto cz
fl:
	d8 = 1
	iK = iH - d8
	if iK != 0 {
		d6 = d6 + d8
		d7 = d7 + d8
		iH = iK
		goto fk
	}
	d9 = d5
	goto a4
af:
	b1 = 0
	goto cB
cC:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if pK != 12 {
		Z = K
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b1)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+8)))
	if pL != 0 {
		Z = K
		goto e
	}
	iR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if iR&65280 == 0 {
		b2 = J
		goto a5
	}
	if iR&255 == 10 {
		goto fm
	}
	ef = J
fn:
	iU = *(*int32)(unsafe.Add(a, uint32(ef)))
	pN = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = pN + 1
	b2 = ef
a5:
	vp = *(*int64)(unsafe.Add(a, uint32(b2)))
	pO = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = pO
	*(*int64)(unsafe.Add(a, uint32(ee))) = vp
	goto cH
fm:
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	iT = iS + 8
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+17)))
	if pM == 0 {
		b2 = iT
		goto a5
	}
	ef = iT
	goto fn
cD:
	pQ = *(*int32)(unsafe.Add(a, uint32(J)))
	b3 = pQ + 8
	goto cE
cF:
	iV = *(*int32)(unsafe.Add(a, uint32(b3)))
	pS = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = pS + 1
	goto cG
eK:
	iY = b4
	iZ = b4 + 1
	z = iX
	i0 = al + 16
	goto eL
eM:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aU == 0 {
		goto A
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	p1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i1)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(p1)>>(uint(i1)%32))&1 == 0 {
		goto A
	}
	if aU != 1 {
		goto fo
	}
fp:
	p3 = *(*int32)(unsafe.Add(a, _consts[63]))
	ei = *(*int32)(unsafe.Add(a, uint32(p3)+88))
	if z == ei {
		goto A
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if aU != p4 {
		goto a6
	}
	i6 = 16
	ej = 0
	if aU == ej {
		en = ej
		goto a7
	}
	ek = z + i6
	el = ei + i6
	i7 = aU
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if i8 == i9 {
		goto fr
	}
	en = i8 - i9
a7:
	if en != 0 {
		goto a6
	}
A:
	m.StepsLeft = b - 1
	am = Fn7521(m, k, z)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if eo == 0 {
		goto N
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	p6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jb)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(p6)>>(uint(jb)%32))&1 == 0 {
		goto N
	}
	if eo == 1 {
		i = am
		goto u
	}
	ep = 0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(ep+am+17))))
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jc)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(p7)>>(uint(jc)%32))&1 == 0 {
		goto N
	}
	jd = ep + 1
	if eo-1 != jd {
		ep = jd
		goto fs
	}
	i = am
	goto u
a6:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if qa&64 != 0 {
		i = z
		goto u
	}
	qb = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = qb + 1
	i = z
	goto u
fo:
	eh = z + 17
	i2 = aU - 1
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	p2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i3)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(p2)>>(uint(i3)%32))&1 == 0 {
		goto A
	}
	i4 = 1
	i5 = i2 - i4
	if i5 != 0 {
		eh = eh + i4
		i2 = i5
		goto ft
	}
	goto fp
fr:
	em = 1
	ja = i7 - em
	if ja != 0 {
		ek = ek + em
		el = el + em
		i7 = ja
		goto fq
	}
	en = ej
	goto a7
N:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if p8&64 != 0 {
		ay = aa
		goto n
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(am)))
	je = p9 - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = je
	if je == 0 {
		ez = am
		eA = aa
		goto aX
	}
	ay = aa
	goto n
M:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if qj&64 != 0 {
		ay = aa
		goto n
	}
	qk = *(*int32)(unsafe.Add(a, uint32(an)))
	jj = qk - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = jj
	if jj == 0 {
		ez = an
		eA = aa
		goto aX
	}
	ay = aa
	goto n
eO:
	qm = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = qm + 8
	goto eP
a8:
	qG = *(*int32)(unsafe.Add(a, _consts[95]))
	if qG == 0 {
		goto eX
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if qH&64 != 0 {
		goto k
	}
	js = -1
	qI = *(*int32)(unsafe.Add(a, uint32(i)))
	jt = qI - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = jt
	if jt != 0 {
		s = l1
		t = js
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, i)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	s = l1
	t = js
	q = c
	goto b
fu:
	m.StepsLeft = b - 1
	Fn9731(m, ex, ao)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto a8
eQ:
	m.StepsLeft = b - 1
	qn = Fn11996(m, i)
	a = m.M
	b = m.StepsLeft
	qo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	es = qo
	goto eR
aU:
	bi = 0
	goto eT
eU:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if qt == 12 {
		goto fv
	}
	b7 = bi
fw:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if qv != 0 {
		goto fx
	}
fy:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+8)))
	if qx == 10 {
		goto fz
	}
	b8 = b7
fA:
	m.StepsLeft = b - 1
	Fn12037(m, b8)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(a, uint32(ao)))
	qA = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = qA
	*(*int64)(unsafe.Add(a, uint32(b8))) = vq
	goto a8
fv:
	qu = *(*int32)(unsafe.Add(a, uint32(bi)))
	b7 = qu
	goto fw
fx:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	qw = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = qw + 1
	goto fy
fz:
	ex = *(*int32)(unsafe.Add(a, uint32(b7)))
	qy = *(*int32)(unsafe.Add(a, uint32(ex)+24))
	if qy != 0 {
		goto fu
	}
	b8 = ex + 8
	goto fA
eV:
	jr = *(*int32)(unsafe.Add(a, uint32(ao)))
	qC = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = qC + 1
	goto eW
eu:
	jx = b9
	jy = b9 + 1
	bj = jw
	jz = ap + 16
	goto ev
ew:
	qT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if qT == 0 {
		bm = az
		goto z
	}
	m.StepsLeft = b - 1
	qU = Fn7521(m, k, bj)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	g = qU
	goto K
ex:
	eE = g + 17
	jC = eD - 1
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	q2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(q2)>>(uint(jD)%32))&1 == 0 {
		aV = az
		goto L
	}
	jE = 1
	jF = jC - jE
	if jF != 0 {
		eE = eE + jE
		jC = jF
		goto fB
	}
	goto ey
ez:
	q4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = q4 + 8
	goto eA
a9:
	ro = *(*int32)(unsafe.Add(a, _consts[95]))
	if ro == 0 {
		goto eI
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if rp&64 != 0 {
		goto k
	}
	jO = -1
	rq = *(*int32)(unsafe.Add(a, uint32(g)))
	jP = rq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		s = l1
		t = jO
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	s = l1
	t = jO
	q = c
	goto b
fC:
	m.StepsLeft = b - 1
	Fn9731(m, eK, aq)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto a9
eB:
	m.StepsLeft = b - 1
	q5 = Fn11996(m, g)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eF = q6
	goto eC
aQ:
	bl = 0
	goto eE
eF:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if rb == 12 {
		goto fD
	}
	cc = bl
fE:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if rd != 0 {
		goto fF
	}
fG:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+8)))
	if rf == 10 {
		goto fH
	}
	cd = cc
fI:
	m.StepsLeft = b - 1
	Fn12037(m, cd)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(aq)))
	ri = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ri
	*(*int64)(unsafe.Add(a, uint32(cd))) = vr
	goto a9
fD:
	rc = *(*int32)(unsafe.Add(a, uint32(bl)))
	cc = rc
	goto fE
fF:
	jM = *(*int32)(unsafe.Add(a, uint32(aq)))
	re = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = re + 1
	goto fG
fH:
	eK = *(*int32)(unsafe.Add(a, uint32(cc)))
	rg = *(*int32)(unsafe.Add(a, uint32(eK)+24))
	if rg != 0 {
		goto fC
	}
	cd = eK + 8
	goto fI
eG:
	jN = *(*int32)(unsafe.Add(a, uint32(aq)))
	rk = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = rk + 1
	goto eH
y:
	m.StepsLeft = b - 1
	n = Fn7521(m, k, A)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eY == 0 {
		aX = G
		goto O
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	rT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kd)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(rT)>>(uint(kd)%32))&1 == 0 {
		aX = G
		goto O
	}
	if eY != 1 {
		goto fJ
	}
fK:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if rV == 10 {
		goto fL
	}
	ar = x
fM:
	ki = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ki == 0 {
		goto fN
	}
	e0 = ki
fO:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	rZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(e1+(rZ|e0)<<2)))
	if kj == -1 {
		goto ba
	}
	e2 = kj + e1
	kk = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if kk == n {
		e4 = e2
		goto bb
	}
	cj = e2
	ck = kk
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if base.B2i32(ck == 0)|base.B2i32(r0 != e0) != 0 {
		goto bc
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	r1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if kl != r1 {
		goto bc
	}
	m.StepsLeft = b - 1
	r2 = Fn26273(m, ck+16, n+16, kl)
	a = m.M
	b = m.StepsLeft
	if r2 == 0 {
		e4 = cj
		goto bb
	}
bc:
	km = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if km == -1 {
		goto ba
	}
	e3 = km + e1
	kn = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if kn != n {
		cj = e3
		ck = kn
		goto fP
	}
	e4 = e3
bb:
	bn = e4
fQ:
	if bn != 0 {
		goto fR
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if sb != 0 {
		goto fS
	}
fT:
	m.StepsLeft = b - 1
	sd = Fn11471(m, d, n, ar)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
fU:
	aX = G + 1
O:
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if sk&64 != 0 {
		ab = aX
		goto g
	}
	sl = *(*int32)(unsafe.Add(a, uint32(n)))
	ks = sl - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ks
	if ks != 0 {
		ab = aX
		goto g
	}
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	ab = aX
	goto g
aN:
	cg = 0
	goto ei
ej:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if rD != 12 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cg)))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+8)))
	if rE != 0 {
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jY&65280 == 0 {
		ch = x
		goto bd
	}
	if jY&255 == 10 {
		goto fV
	}
	eQ = x
fW:
	j1 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	rG = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = rG + 1
	ch = eQ
bd:
	vs = *(*int64)(unsafe.Add(a, uint32(ch)))
	rH = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(eP)+8)) = rH
	*(*int64)(unsafe.Add(a, uint32(eP))) = vs
	goto es
fV:
	jZ = *(*int32)(unsafe.Add(a, uint32(x)))
	j0 = jZ + 8
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+17)))
	if rF == 0 {
		ch = j0
		goto bd
	}
	eQ = j0
	goto fW
ek:
	eR = A + 17
	j3 = aW - 1
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	rJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(rJ)>>(uint(j4)%32))&1 == 0 {
		ab = G
		goto g
	}
	j5 = 1
	j6 = j3 - j5
	if j6 != 0 {
		eR = eR + j5
		j3 = j6
		goto fX
	}
	goto el
em:
	j7 = 16
	eT = 0
	if aW == eT {
		eX = eT
		goto be
	}
	eU = A + j7
	eV = eS + j7
	j8 = aW
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if j9 == ka {
		goto fZ
	}
	eX = j9 - ka
be:
	if eX == 0 {
		goto y
	}
	goto en
fZ:
	eW = 1
	kb = j8 - eW
	if kb != 0 {
		eU = eU + eW
		eV = eV + eW
		j8 = kb
		goto fY
	}
	eX = eT
	goto be
eo:
	rN = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = rN + 8
	goto ep
eq:
	kc = *(*int32)(unsafe.Add(a, uint32(ci)))
	rP = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = rP + 1
	goto er
fJ:
	eZ = n + 17
	ke = eY - 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	rU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kf)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(rU)>>(uint(kf)%32))&1 == 0 {
		aX = G
		goto O
	}
	kg = 1
	kh = ke - kg
	if kh != 0 {
		eZ = eZ + kg
		ke = kh
		goto f0
	}
	goto fK
fL:
	rW = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = rW + 8
	goto fM
bf:
	sg = *(*int32)(unsafe.Add(a, _consts[95]))
	if sg == 0 {
		goto fU
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if sh&64 != 0 {
		goto k
	}
	kq = -1
	si = *(*int32)(unsafe.Add(a, uint32(n)))
	kr = si - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = kr
	if kr != 0 {
		s = l1
		t = kq
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, n)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	s = l1
	t = kq
	q = c
	goto b
f1:
	m.StepsLeft = b - 1
	Fn9731(m, e5, ar)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto bf
fN:
	m.StepsLeft = b - 1
	rX = Fn11996(m, n)
	a = m.M
	b = m.StepsLeft
	rY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e0 = rY
	goto fO
ba:
	bn = 0
	goto fQ
fR:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if r3 == 12 {
		goto f2
	}
	cl = bn
f3:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	if r5 != 0 {
		goto f4
	}
f5:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if r7 == 10 {
		goto f6
	}
	cm = cl
f7:
	m.StepsLeft = b - 1
	Fn12037(m, cm)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	vt = *(*int64)(unsafe.Add(a, uint32(ar)))
	sa = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = sa
	*(*int64)(unsafe.Add(a, uint32(cm))) = vt
	goto bf
f2:
	r4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cl = r4
	goto f3
f4:
	ko = *(*int32)(unsafe.Add(a, uint32(ar)))
	r6 = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = r6 + 1
	goto f5
f6:
	e5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	r8 = *(*int32)(unsafe.Add(a, uint32(e5)+24))
	if r8 != 0 {
		goto f1
	}
	cm = e5 + 8
	goto f7
fS:
	kp = *(*int32)(unsafe.Add(a, uint32(ar)))
	sc = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = sc + 1
	goto fT
aI:
	cp = 0
	goto ed
aL:
	m.StepsLeft = b - 1
	o = Fn7521(m, k, aI)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if fc == 0 {
		aY = ac
		goto P
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	sA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kE)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(sA)>>(uint(kE)%32))&1 == 0 {
		aY = ac
		goto P
	}
	if fc != 1 {
		goto f8
	}
f9:
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if sC == 10 {
		goto ga
	}
	as = N
gb:
	kJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kJ == 0 {
		goto gc
	}
	fe = kJ
gd:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(ff+(sG|fe)<<2)))
	if kK == -1 {
		goto bg
	}
	fg = kK + ff
	kL = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	if kL == o {
		fi = fg
		goto bh
	}
	cr = fg
	cs = kL
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if base.B2i32(cs == 0)|base.B2i32(sH != fe) != 0 {
		goto bi
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	sI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kM != sI {
		goto bi
	}
	m.StepsLeft = b - 1
	sJ = Fn26273(m, cs+16, o+16, kM)
	a = m.M
	b = m.StepsLeft
	if sJ == 0 {
		fi = cr
		goto bh
	}
bi:
	kN = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if kN == -1 {
		goto bg
	}
	fh = kN + ff
	kO = *(*int32)(unsafe.Add(a, uint32(fh)+20))
	if kO != o {
		cr = fh
		cs = kO
		goto ge
	}
	fi = fh
bh:
	bo = fi
gf:
	if bo != 0 {
		goto gg
	}
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if sS != 0 {
		goto gh
	}
gi:
	m.StepsLeft = b - 1
	sU = Fn11471(m, d, o, as)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
gj:
	aY = ac + 1
P:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if s1&64 != 0 {
		aJ = aY
		goto q
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(o)))
	kT = s2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kT
	if kT != 0 {
		aJ = aY
		goto q
	}
	m.StepsLeft = b - 1
	Fn9526(m, o)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	aJ = aY
	goto q
ee:
	kB = *(*int32)(unsafe.Add(a, uint32(N)))
	kC = kB + 8
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(kB)+17)))
	if sw == 0 {
		cq = kC
		goto aM
	}
	fb = kC
	goto ef
f8:
	fd = o + 17
	kF = fc - 1
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	sB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kG)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(sB)>>(uint(kG)%32))&1 == 0 {
		aY = ac
		goto P
	}
	kH = 1
	kI = kF - kH
	if kI != 0 {
		fd = fd + kH
		kF = kI
		goto gk
	}
	goto f9
ga:
	sD = *(*int32)(unsafe.Add(a, uint32(N)))
	as = sD + 8
	goto gb
bj:
	sX = *(*int32)(unsafe.Add(a, _consts[95]))
	if sX == 0 {
		goto gj
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if sY&64 != 0 {
		goto k
	}
	kR = -1
	sZ = *(*int32)(unsafe.Add(a, uint32(o)))
	kS = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kS
	if kS != 0 {
		s = l1
		t = kR
		q = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, o)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	s = l1
	t = kR
	q = c
	goto b
gl:
	m.StepsLeft = b - 1
	Fn9731(m, fj, as)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto bj
gc:
	m.StepsLeft = b - 1
	sE = Fn11996(m, o)
	a = m.M
	b = m.StepsLeft
	sF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fe = sF
	goto gd
bg:
	bo = 0
	goto gf
gg:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if sK == 12 {
		goto gm
	}
	ct = bo
gn:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if sM != 0 {
		goto gp
	}
gq:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+8)))
	if sO == 10 {
		goto gr
	}
	cu = ct
gs:
	m.StepsLeft = b - 1
	Fn12037(m, cu)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(as)))
	sR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = sR
	*(*int64)(unsafe.Add(a, uint32(cu))) = vv
	goto bj
gm:
	sL = *(*int32)(unsafe.Add(a, uint32(bo)))
	ct = sL
	goto gn
gp:
	kP = *(*int32)(unsafe.Add(a, uint32(as)))
	sN = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = sN + 1
	goto gq
gr:
	fj = *(*int32)(unsafe.Add(a, uint32(ct)))
	sP = *(*int32)(unsafe.Add(a, uint32(fj)+24))
	if sP != 0 {
		goto gl
	}
	cu = fj + 8
	goto gs
gh:
	kQ = *(*int32)(unsafe.Add(a, uint32(as)))
	sT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = sT + 1
	goto gi
m:
	U = U + 24
	at = aK
	goto d6
d7:
	fk = H + 17
	kW = aZ - 1
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	s8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kX)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(s8)>>(uint(kX)%32))&1 == 0 {
		aK = at
		goto m
	}
	kY = 1
	kZ = kW - kY
	if kZ != 0 {
		fk = fk + kY
		kW = kZ
		goto gt
	}
	goto d8
bk:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(fr+(k6|tc)<<2)))
	if k7 == -1 {
		goto bl
	}
	fs = k7 + fr
	k8 = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	if k8 == H {
		fu = fs
		goto bm
	}
	cv = fs
	cw = k8
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if base.B2i32(cw == 0)|base.B2i32(td != k6) != 0 {
		goto bn
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	te = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if k9 != te {
		goto bn
	}
	m.StepsLeft = b - 1
	tf = Fn26273(m, cw+16, H+16, k9)
	a = m.M
	b = m.StepsLeft
	if tf == 0 {
		fu = cv
		goto bm
	}
bn:
	la = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if la == -1 {
		goto bl
	}
	ft = la + fr
	lb = *(*int32)(unsafe.Add(a, uint32(ft)+20))
	if lb != H {
		cv = ft
		cw = lb
		goto gu
	}
	fu = ft
bm:
	bp = fu
gv:
	if bp != 0 {
		goto gw
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tr == 10 {
		goto gx
	}
	cz = U
gy:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+9)))
	if tt != 0 {
		goto gz
	}
gA:
	m.StepsLeft = b - 1
	tv = Fn11471(m, d, H, cz)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
gB:
	aK = at + 1
	goto m
d9:
	k0 = H + 16
	ta = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	if aZ != ta {
		goto bk
	}
	fm = 0
	if aZ == fm {
		fq = fm
		goto bo
	}
	fn = k0
	fo = fl + 16
	k1 = aZ
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if k2 == k3 {
		goto gD
	}
	fq = k2 - k3
bo:
	if fq != 0 {
		goto bk
	}
	goto ea
gD:
	fp = 1
	k4 = k1 - fp
	if k4 != 0 {
		fn = fn + fp
		fo = fo + fp
		k1 = k4
		goto gC
	}
	fq = fm
	goto bo
bp:
	ty = *(*int32)(unsafe.Add(a, _consts[95]))
	if ty != 0 {
		goto k
	}
	goto gB
gE:
	m.StepsLeft = b - 1
	Fn9731(m, fy, a0)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	goto bp
bl:
	bp = 0
	goto gv
gw:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if tg == 12 {
		goto gF
	}
	cx = bp
gG:
	ti = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ti == 7 {
		goto gH
	}
gI:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tj == 10 {
		goto gJ
	}
	a0 = U
gK:
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+9)))
	if tl != 0 {
		goto gL
	}
gM:
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+8)))
	if tn == 10 {
		goto gN
	}
	cy = cx
gO:
	m.StepsLeft = b - 1
	Fn12037(m, cy)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	vw = *(*int64)(unsafe.Add(a, uint32(a0)))
	tq = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = tq
	*(*int64)(unsafe.Add(a, uint32(cy))) = vw
	goto bp
gF:
	th = *(*int32)(unsafe.Add(a, uint32(bp)))
	cx = th
	goto gG
gH:
	fv = k0
	fw = 8867264
	lc = 7
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if ld == le {
		goto gQ
	}
	lg = ld - le
gR:
	if lg == 0 {
		aK = at
		goto m
	}
	goto gI
gQ:
	fx = 1
	lf = lc - fx
	if lf != 0 {
		fv = fv + fx
		fw = fw + fx
		lc = lf
		goto gP
	}
	lg = 0
	goto gR
gJ:
	tk = *(*int32)(unsafe.Add(a, uint32(U)))
	a0 = tk + 8
	goto gK
gL:
	lh = *(*int32)(unsafe.Add(a, uint32(a0)))
	tm = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = tm + 1
	goto gM
gN:
	fy = *(*int32)(unsafe.Add(a, uint32(cx)))
	to = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	if to != 0 {
		goto gE
	}
	cy = fy + 8
	goto gO
gx:
	ts = *(*int32)(unsafe.Add(a, uint32(U)))
	cz = ts + 8
	goto gy
gz:
	li = *(*int32)(unsafe.Add(a, uint32(cz)))
	tu = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(li))) = tu + 1
	goto gA
bM:
	fz = P + 17
	ll = a1 - 1
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	tE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lm)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(tE)>>(uint(lm)%32))&1 == 0 {
		ad = O
		goto d
	}
	ln = 1
	lo = ll - ln
	if lo != 0 {
		fz = fz + ln
		ll = lo
		goto gS
	}
	goto bN
bO:
	lp = 16
	fB = 0
	if a1 == fB {
		fF = fB
		goto bq
	}
	fC = P + lp
	fD = fA + lp
	lq = a1
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if lr == ls {
		goto gU
	}
	fF = lr - ls
bq:
	if fF == 0 {
		ad = O
		goto d
	}
	goto bP
gU:
	fE = 1
	lt = lq - fE
	if lt != 0 {
		fC = fC + fE
		fD = fD + fE
		lq = lt
		goto gT
	}
	fF = fB
	goto bq
U:
	cC = 0
	goto bR
bS:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+8)))
	if tL != 12 {
		ad = O
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cC)))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+8)))
	if tM != 0 {
		ad = O
		goto d
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if tN == 10 {
		goto gV
	}
	m.StepsLeft = b - 1
	a2 = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = 111669149698
	vx = *(*int64)(unsafe.Add(a, uint32(p)))
	tR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = tR
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = vx
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	lB = a2
gW:
	*(*int32)(unsafe.Add(a, uint32(fK)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(fK))) = lB
	goto bV
gV:
	lA = *(*int32)(unsafe.Add(a, uint32(p)))
	tO = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = tO + 1
	tP = *(*int32)(unsafe.Add(a, uint32(p)))
	lB = tP
	goto gW
bT:
	lC = *(*int32)(unsafe.Add(a, uint32(p)))
	tT = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = tT + 1
	goto bU
cb:
	lF = cD
	lG = cD + 1
	C = lE
	lH = B + 16
	goto cc
cd:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a3 == 0 {
		goto B
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	t4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lI)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(t4)>>(uint(lI)%32))&1 == 0 {
		goto B
	}
	if a3 != 1 {
		goto gX
	}
gY:
	t6 = *(*int32)(unsafe.Add(a, _consts[63]))
	fN = *(*int32)(unsafe.Add(a, uint32(t6)+88))
	if C == fN {
		goto B
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	if a3 != t7 {
		goto br
	}
	lN = 16
	fO = 0
	if a3 == fO {
		fS = fO
		goto bs
	}
	fP = C + lN
	fQ = fN + lN
	lO = a3
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if lP == lQ {
		goto g0
	}
	fS = lP - lQ
bs:
	if fS != 0 {
		goto br
	}
B:
	m.StepsLeft = b - 1
	au = Fn7521(m, k, C)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if fT == 0 {
		goto Q
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	t9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[92])))
	if int32(uint32(t9)>>(uint(lS)%32))&1 == 0 {
		goto Q
	}
	if fT == 1 {
		u = au
		goto s
	}
	fU = 0
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fU+au+17))))
	ua = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lT)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(ua)>>(uint(lT)%32))&1 == 0 {
		goto Q
	}
	lU = fU + 1
	if fT-1 != lU {
		fU = lU
		goto g1
	}
	u = au
	goto s
br:
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ud&64 != 0 {
		u = C
		goto s
	}
	ue = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ue + 1
	u = C
	goto s
gX:
	fM = C + 17
	lJ = a3 - 1
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	t5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(t5)>>(uint(lK)%32))&1 == 0 {
		goto B
	}
	lL = 1
	lM = lJ - lL
	if lM != 0 {
		fM = fM + lL
		lJ = lM
		goto g2
	}
	goto gY
g0:
	fR = 1
	lR = lO - fR
	if lR != 0 {
		fP = fP + fR
		fQ = fQ + fR
		lO = lR
		goto gZ
	}
	fS = fO
	goto bs
Q:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if ub&64 != 0 {
		aA = ae
		goto l
	}
	uc = *(*int32)(unsafe.Add(a, uint32(au)))
	lV = uc - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = lV
	if lV == 0 {
		f3 = au
		f4 = ae
		goto ae
	}
	aA = ae
	goto l
H:
	um = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if um&64 != 0 {
		aA = ae
		goto l
	}
	un = *(*int32)(unsafe.Add(a, uint32(av)))
	l2 = un - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = l2
	if l2 == 0 {
		f3 = av
		f4 = ae
		goto ae
	}
	aA = ae
	goto l
cf:
	l3 = *(*int32)(unsafe.Add(a, uint32(B)))
	up = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = up + 1
	goto cg
ch:
	m.StepsLeft = b - 1
	us = Fn11996(m, u)
	a = m.M
	b = m.StepsLeft
	ut = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fX = ut
	goto ci
ab:
	bt = 0
	goto ck
cl:
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if uy == 12 {
		goto g3
	}
	cG = bt
g4:
	m.StepsLeft = b - 1
	Fn12036(m, cG)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cG))) = uB
	goto cm
g3:
	uz = *(*int32)(unsafe.Add(a, uint32(bt)))
	cG = uz
	goto g4
bX:
	md = cH
	me = cH + 1
	bu = mc
	mf = D + 16
	goto bY
bZ:
	uN = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if uN == 0 {
		by = aB
		goto w
	}
	m.StepsLeft = b - 1
	uO = Fn7521(m, k, bu)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	r = uO
	goto F
b0:
	f8 = r + 17
	mi = f7 - 1
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mj)>>3)&28)+uint32(_consts[93])))
	if int32(uint32(uW)>>(uint(mj)%32))&1 == 0 {
		a4 = aB
		goto G
	}
	mk = 1
	ml = mi - mk
	if ml != 0 {
		f8 = f8 + mk
		mi = ml
		goto g5
	}
	goto b1
b2:
	mm = *(*int32)(unsafe.Add(a, uint32(D)))
	uY = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = uY + 1
	goto b3
b4:
	m.StepsLeft = b - 1
	u1 = Fn11996(m, r)
	a = m.M
	b = m.StepsLeft
	u2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = u2
	goto b5
X:
	bx = 0
	goto b7
b8:
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if u7 == 12 {
		goto g6
	}
	cK = bx
g7:
	m.StepsLeft = b - 1
	Fn12036(m, cK)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(cK))) = va
	goto b9
g6:
	u8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	cK = u8
	goto g7
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j0, c, j1, r, j2, aL, d1, aM, j3, aN, j4, j5, d2, j6, d3, d4 int32
	var d5, j7, j8, j9, aO, d6, aP, ka, aQ, kb, kc, d7, kd, d8, d9, ea int32
	var ke, kf, eb, ec, aR, K, ed, ee, kg, aS, kh, ki, ef, L, aT, eg int32
	var eh, kj, aU, N, aV, ei, aW, kk, aX, kl, km, ej, kn, ek, el, em int32
	var ko, aY, kp, aZ, kq, a0, kr, ks, kt, a1, en, ku, kv, a2, eo, a3 int32
	var kw, a4, kx, ky, ep, kz, eq, er, es, kA, kB, et, eu, a5, O, ev int32
	var ew, kC, a6, kD, kE, ex, P, a7, ey, ez, kF, a8, Q, a9, eA, ba int32
	var kG, bb, kH, kI, eB, kJ, eC, eD, eE, kK, bc, kL, bd, kM, be, kN int32
	var kO, kP, bf, eF, kQ, kR, e, kS, kT, bg, eG, bh, kU, bi, kV, kW int32
	var eH, kX, eI, eJ, eK, kY, bj, eL, bk, kZ, bl, k0, k1, eM, k2, eN int32
	var eO, eP, k3, k4, f, k5, eQ, k6, k7, eR, bm, k8, k9, la, eS, bn int32
	var lb, eT, lc, eU, ld, le, eV, s, lf, lg, bo, R, lh, li, S, eW int32
	var bp, lj, y, lk, ll, g, bq, eX, br, lm, bs, ln, lo, eY, lp, eZ int32
	var e0, e1, lq, lr, ls, e2, T, bt, e3, e4, lt, U, e5, bu, bv, e6 int32
	var bw, lu, bx, lv, lw, e7, lx, e8, e9, fa, ly, by, fb, bz, lz, bA int32
	var lA, lB, fc, lC, fd, fe, ff, lD, lE, V, bB, fg, bC, lF, bD, lG int32
	var lH, fh, lI, fi, fj, fk, fl, lJ, bE, fm, bF, lK, bG, lL, lM, fn int32
	var lN, fo, fp, fq, lO, lP, lQ, lR, fr, W, bH, fs, ft, lS, X, fu int32
	var bI, bJ, fv, bK, lT, bL, lU, lV, fw, lW, fx, fy, fz, lX, bM, fA int32
	var bN, lY, bO, lZ, l5, fB, l6, fC, fD, fE, l7, l8, fF, Y, bP, fG int32
	var bQ, l9, bR, ma, mb, fH, mc, fI, fJ, fK, fL, md, bS, me, bT, mf int32
	var bU, mg, mh, mi, bV, fM, mj, mk, ml, mm, fN, Z, mn, mo, aa, fO int32
	var bW, mp, z, mq, mr, h, bX, fP, bY, ms, bZ, mt, mu, fQ, mv, fR int32
	var fS, fT, mw, mx, my, mz, mA, fU, ab, b0, fV, fW, mB, ac, fX, b1 int32
	var b2, fY, b3, mC, b4, mD, mE, fZ, mF, f0, f1, f2, mG, b5, f3, b6 int32
	var mH, b7, mI, mJ, f4, mK, f5, f6, f7, mL, mM, ad, b8, f8, b9, mN int32
	var ca, mO, mP, f9, mQ, ga, gb, gc, gd, mR, cb, mS, cc, mT, cd, mU int32
	var mV, mW, ce, ge, mX, mY, gf, ae, cf, gg, cg, mZ, ch, m0, m1, gh int32
	var m2, gi, gj, gk, gl, m3, ci, gm, cj, m4, ck, m5, m6, gn, m7, gp int32
	var gq, gr, m8, m9, na, nb, gs, gt, nc, gu, nd, gv, ne, nf, af, gw int32
	var ng, ag, gx, cl, nh, A, ni, nj, v, t, nk, nl, B, nm, nn, l int32
	var cm, gy, cn, no, co, np, nq, gz, nr, gA, gB, gC, ns, nt, nu, nv int32
	var nw, gD, ah, cp, gE, gF, nx, ai, gG, cq, cr, gH, cs, ny, ct, nz int32
	var nA, gI, nB, gJ, gK, gL, nC, cu, gM, cv, nD, cw, nE, nF, gN, nG int32
	var gO, gP, gQ, nH, nI, aj, cx, gR, cy, nJ, cz, nK, nL, gS, nM, gT int32
	var gU, gV, gW, nN, cA, nO, cB, nP, cC, nQ, nR, nS, cD, gX, nT, nU int32
	var gY, ak, cE, gZ, cF, nV, cG, nW, nX, g0, nY, g1, g2, g3, g4, nZ int32
	var cH, g5, cI, n0, cJ, n1, n2, g6, n3, g7, g8, g9, n4, n5, n6, n7 int32
	var ha, n8, n9, C, oa, hb, ob, oc, hc, od, hd, al, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on, oo, he, op, cK, hf, cL, oq, cM, or, os int32
	var hg, ot, hh, hi, hj, ou, ov, ow, ox, oy, oz, hk, am, cN, hl, hm int32
	var oA, an, hn, cO, cP, ho, cQ, oB, cR, oC, oD, hp, oE, hq, hr, hs int32
	var oF, cS, ht, cT, oG, cU, oH, oI, hu, oJ, hv, hw, hx, oK, oL, cV int32
	var oM, oN, hy, n, ao, hz, cW, oO, oP, oQ, hA, D, hB, hC, oR, oS int32
	var oT, oU, oV, hD, oW, hE, hF, oX, oY, oZ, cX, o0, cY, o1, cZ, o2 int32
	var o3, o4, c0, hG, o5, o6, o7, c1, o8, hH, o9, pa, hI, pb, pc, pd int32
	var ap, hJ, c2, aq, hK, hL, pe, c3, pf, pg, hM, ar, c4, hN, hO, ph int32
	var c5, as, hP, at, hQ, c6, au, hR, hS, pi, c7, pj, pk, hT, av, c8 int32
	var hU, hV, pl, c9, aw, hW, da, hX, db, pm, dc, pn, po, hY, pp, hZ int32
	var dd, h0, h1, pq, h2, h3, pr, h4, ps, pt, h5, de, h6, pu, h7, h8 int32
	var pv, h9, ia, pw, px, py, ax, pz, pA, pB, ib, pC, ic, pD, id, ie int32
	var ay, pE, pF, E, df, ig, dg, pG, dh, pH, pI, ih, pJ, ii, ij, ik int32
	var pK, pL, il, pM, pN, im, pO, F, di, in, pP, io, dj, ip, az, aA int32
	var pQ, iq, pR, pS, ir, dk, is, dl, dm, w, pT, it, pU, pV, pW, pX int32
	var aB, pY, pZ, p0, iu, p1, p2, p3, p4, p5, p6, p7, o, p8, aC, q int32
	var p9, qa, qb, qc, qd, aD, u, qe, iv, qf, qg, G, dn, do, iw, qh int32
	var aE, ix, qi, qj, qk, ql, iy, qm, d, p, qn, qo, qp, qq, iz, qr int32
	var qs, qt, iA, iB, iC, qu, iD, qv, qw, j, qx, qy, qz, qA, qB, iE int32
	var qC, iF, qD, iG, qE, iH, qF, iI, qG, qH, qI, qJ, iJ, iK, qK, qL int32
	var k, qM, qN, qO, qP, qQ, iL, qR, iM, qS, iN, qT, iO, qU, iP, qV int32
	var qW, qX, qY, iQ, qZ, q0, q1, iR, q2, iS, q3, x, q4, iT, q5, q6 int32
	var q7, aF, dp, iU, iV, aG, dq, dr, q8, iW, q9, ra, iX, iY, iZ, aH int32
	var ds, i0, i1, rb, aI, i2, dt, du, i3, dv, rc, dw, rd, re, i4, rf int32
	var i5, i6, i7, rg, dx, i8, dy, rh, dz, ri, rj, i9, rk, ja, jb, jc int32
	var rl, rm, jd, dA, dB, rn, ro, dC, rp, H, rq, je, rr, rs, rt, jf int32
	var ru, jg, jh, ji, rv, dD, rw, dE, rx, dF, ry, rz, rA, dG, jj, rB int32
	var rC, dH, jk, dI, rD, dJ, rE, rF, jl, rG, jm, jn, jo, rH, i, rI int32
	var jp, dK, rJ, rK, rL, jq, aJ, rM, rN, rO, rP, jr, rQ, rR, rS, rT int32
	var js, rU, jt, rV, rW, rX, rY, rZ, r0, r1, r2, ju, r3, I, r4, jv int32
	var r5, r6, r7, dL, jw, dM, r8, dN, r9, sa, jx, sb, jy, jz, jA, sc int32
	var sd, J, se, jB, sf, sg, sh, jC, si, sj, sk, jD, sl, sm, aK, jE int32
	var dO, jF, dP, sn, dQ, so, sp, jG, sq, dR, jH, jI, jJ, sr, jK, ss int32
	var st, su, dS, jL, dT, sv, dU, sw, sx, jM, sy, jN, jO, jP, sz, sA int32
	var dV, jQ, dW, sB, dX, sC, sD, jR, sE, jS, jT, jU, sF, dY, jV, dZ int32
	var sG, d0, sH, sI, jW, sJ, jX, jY, jZ, sK int32
	var sL, sM, sN int64
	var sO float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j4, kb, kl, kr, kx, kH, kN, kV, k0, ln, lv, lA, lG, lL, lU, lZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ma, mg, mt, mD, mI, mO, mU, m0, m5, ne, np, nz, nE, nK, nQ, nW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n1, ob, of, or, ow, oC, oH, o2, pn, pH, pV, pZ, rd, ri, ry, rE
	_, _, _, _, _, _, _ = rV, r9, sl, so, sw, sC, sH
	j0 = m.G0
	c = j0 - 1232
	m.G0 = c
	j1 = *(*int32)(unsafe.Add(a, _consts[95]))
	if j1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	r = Fn8424(m, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		goto G
	case 1:
		goto s
	default:
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch j9 - 8 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
s:
	e = l1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch kS - 1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	default:
	case 9:
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bg == 0 {
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = eG + 4
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bh) < uint32(kU) {
		eI = bg
		eJ = eG
		eK = bh
		goto U
	}
	bi = bh
V:
	m.StepsLeft = b - 1
	kV = Fn11965(m, l0, bi, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	kX = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eI = eH
	eJ = kX
	eK = bi
U:
	*(*int32)(unsafe.Add(a, uint32(eI+eJ)+16)) = 993016425
	kY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kY)+12)) = eK
b:
	m.G0 = c + 1232
	m.StepsLeft = b
	return
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		goto W
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = d1 + 2
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aM) < uint32(j3) {
		d3 = aL
		d4 = d1
		d5 = aM
		goto X
	}
	aN = aM
Y:
	m.StepsLeft = b - 1
	j4 = Fn11965(m, l0, aN, 0)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	j6 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = j6
	d5 = aN
X:
	j7 = 15182
	*(*uint16)(unsafe.Add(a, uint32(d3+d4)+16)) = uint16(j7)
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j8)+12)) = d5
	goto b
a:
	m.StepsLeft = b
	return
W:
	aN = 2
	goto Y
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a2 == 0 {
		goto Z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = eo + 2
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a3) < uint32(kw) {
		eq = a2
		er = a3
		es = eo
		goto aa
	}
	a4 = a3
ab:
	m.StepsLeft = b - 1
	kx = Fn11965(m, l0, a4, 0)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	kz = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = ep
	er = a4
	es = kz
aa:
	kA = 14962
	*(*uint16)(unsafe.Add(a, uint32(eq+es)+16)) = uint16(kA)
	kB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kB)+12)) = er
	et = c + 175
	if r < 0 {
		goto ac
	}
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(kE)
	ex = et
	P = r
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ex - 1
	ey = 10
	ez = base.I32_div_u_s(P, ey)
	kF = P - ez*ey | 48
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(kF)
	if 9 < uint32(P) {
		ex = a7
		P = ez
		goto ad
	}
	a8 = a7
ae:
	Q = et - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != 0 {
		goto af
	}
	bb = Q
ag:
	m.StepsLeft = b - 1
	kH = Fn11965(m, l0, bb, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	eC = bb
	eD = eB
	eE = kJ
ah:
	if Q != 0 {
		goto ai
	}
aj:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kK)+12)) = eC
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bc == 0 {
		goto ak
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = kL + 1
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bd) < uint32(kM) {
		bf = bd
		eF = bc
		goto al
	}
	be = bd
am:
	m.StepsLeft = b - 1
	kN = Fn11965(m, l0, be, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = be
	eF = kP
al:
	kQ = 59
	*(*uint8)(unsafe.Add(a, uint32(bf+eF+15))) = uint8(kQ)
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kR)+12)) = bf
	goto b
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		goto an
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = d6 + 2
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(ka) {
		d8 = aO
		d9 = aP
		ea = d6
		goto ao
	}
	aQ = aP
ap:
	m.StepsLeft = b - 1
	kb = Fn11965(m, l0, aQ, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	kd = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = d7
	d9 = aQ
	ea = kd
ao:
	ke = 14930
	*(*uint16)(unsafe.Add(a, uint32(d8+ea)+16)) = uint16(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kf)+12)) = d9
	eb = c + 175
	if r < 0 {
		goto aq
	}
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(ki)
	ef = eb
	L = r
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = ef - 1
	eg = 10
	eh = base.I32_div_u_s(L, eg)
	kj = L - eh*eg | 48
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(kj)
	if 9 < uint32(L) {
		ef = aT
		L = eh
		goto ar
	}
	aU = aT
as:
	N = eb - aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV != 0 {
		goto at
	}
	aX = N
au:
	m.StepsLeft = b - 1
	kl = Fn11965(m, l0, aX, 0)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)))
	kn = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = aX
	el = ej
	em = kn
av:
	if N != 0 {
		goto aw
	}
ax:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = ek
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		goto ay
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aZ = kp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aZ) < uint32(kq) {
		a1 = aZ
		en = aY
		goto az
	}
	a0 = aZ
aA:
	m.StepsLeft = b - 1
	kr = Fn11965(m, l0, a0, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = a0
	en = kt
az:
	ku = 59
	*(*uint8)(unsafe.Add(a, uint32(a1+en+15))) = uint8(ku)
	kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kv)+12)) = a1
	goto b
an:
	aQ = 2
	goto ap
aq:
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(ec)
	aR = c + 174
	K = ec - r
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 10
	ee = base.I32_div_u_s(K, ed)
	kg = K - ee*ed | 48
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(kg)
	aS = aR - 1
	if 9 < uint32(K) {
		aR = aS
		K = ee
		goto aB
	}
	kh = 45
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(kh)
	aU = aS
	goto as
at:
	ei = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = ei + N
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(kk) {
		ek = aW
		el = aV
		em = ei
		goto av
	}
	aX = aW
	goto au
aw:
	base.MemoryCopy(m, el+em+16, aU, N)
	goto ax
ay:
	a0 = 1
	goto aA
Z:
	a4 = 2
	goto ab
ac:
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(eu)
	a5 = c + 174
	O = eu - r
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 10
	ew = base.I32_div_u_s(O, ev)
	kC = O - ew*ev | 48
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(kC)
	a6 = a5 - 1
	if 9 < uint32(O) {
		a5 = a6
		O = ew
		goto aC
	}
	kD = 45
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(kD)
	a8 = a6
	goto ae
af:
	eA = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = eA + Q
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ba) < uint32(kG) {
		eC = ba
		eD = a9
		eE = eA
		goto ah
	}
	bb = ba
	goto ag
ai:
	base.MemoryCopy(m, eD+eE+16, a8, Q)
	goto aj
ak:
	be = 1
	goto am
L:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dY == 0 {
		goto aD
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	dZ = jV + 4
	sG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dZ) < uint32(sG) {
		jX = dY
		jY = jV
		jZ = dZ
		goto aE
	}
	d0 = dZ
aF:
	m.StepsLeft = b - 1
	sH = Fn11965(m, l0, d0, 0)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	sJ = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	jX = jW
	jY = sJ
	jZ = d0
aE:
	*(*int32)(unsafe.Add(a, uint32(jX+jY)+16)) = 993016418
	sK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sK)+12)) = jZ
	goto b
M:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dV == 0 {
		goto aG
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = jQ + 4
	sB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dW) < uint32(sB) {
		jS = dV
		jT = jQ
		jU = dW
		goto aH
	}
	dX = dW
aI:
	m.StepsLeft = b - 1
	sC = Fn11965(m, l0, dX, 0)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)))
	sE = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	jS = jR
	jT = sE
	jU = dX
aH:
	*(*int32)(unsafe.Add(a, uint32(jS+jT)+16)) = 993081954
	sF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sF)+12)) = jU
	goto b
K:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dS == 0 {
		goto aJ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	dT = jL + 2
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dT) < uint32(sv) {
		jN = dS
		jO = jL
		jP = dT
		goto aK
	}
	dU = dT
aL:
	m.StepsLeft = b - 1
	sw = Fn11965(m, l0, dU, 0)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	sy = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jN = jM
	jO = sy
	jP = dU
aK:
	sz = 15182
	*(*uint16)(unsafe.Add(a, uint32(jN+jO)+16)) = uint16(sz)
	sA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sA)+12)) = jP
	goto b
N:
	st = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn8427(m, l0, st)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto b
O:
	sO = *(*float64)(unsafe.Add(a, uint32(e)))
	sk = *(*int32)(unsafe.Add(a, _consts[96]))
	jD = c + 144
	m.StepsLeft = b - 1
	sl = Fn12033(m, sO, sk, 46, 69, jD)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn26286(m, jD)
	a = m.M
	b = m.StepsLeft
	jE = aK + 3
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dO != 0 {
		goto aM
	}
	dQ = jE
aN:
	m.StepsLeft = b - 1
	so = Fn11965(m, l0, dQ, 0)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)))
	sq = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	dR = jG
	jH = sq
	jI = dQ
aO:
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = jI
	jJ = dR + jH
	sr = 14948
	*(*uint16)(unsafe.Add(a, uint32(jJ)+16)) = uint16(sr)
	jK = jJ + 18
	if aK != 0 {
		goto aP
	}
aQ:
	ss = 59
	*(*uint8)(unsafe.Add(a, uint32(jK+aK))) = uint8(ss)
	goto b
P:
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	si = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	m.StepsLeft = b - 1
	Fn8428(m, l0, jC+16, si)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto b
R:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(eV)+16))
	lf = *(*int32)(unsafe.Add(a, _consts[97]))
	if s != lf {
		goto e
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if lg != 1 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(eV)+24))
	if bo == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn11433(m, bo, 8770447, 33)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto t
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if lh != 6 {
		goto t
	}
	li = *(*int32)(unsafe.Add(a, uint32(e)))
	S = 0
	eW = *(*int32)(unsafe.Add(a, uint32(li)+24))
	if eW == S {
		g = S
		goto f
	}
	m.StepsLeft = b - 1
	bp = Fn11433(m, eW, 8718298, 27)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		g = S
		goto f
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if lj != 6 {
		g = S
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(bp)))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if lk&64 != 0 {
		g = y
		goto f
	}
	ll = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ll + 1
	g = y
f:
	if g == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq == 0 {
		goto aR
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	br = eX + 2
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(br) < uint32(lm) {
		eZ = bq
		e0 = eX
		e1 = br
		goto aS
	}
	bs = br
aT:
	m.StepsLeft = b - 1
	ln = Fn11965(m, l0, bs, 0)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	lp = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	eZ = eY
	e0 = lp
	e1 = bs
aS:
	lq = 14915
	*(*uint16)(unsafe.Add(a, uint32(eZ+e0)+16)) = uint16(lq)
	lr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lr)+12)) = e1
	ls = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(e2)
	T = ls
	bt = e2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 10
	e4 = base.I32_div_u_s(T, e3)
	lt = T - e4*e3 | 48
	*(*uint8)(unsafe.Add(a, uint32(bt+c+174))) = uint8(lt)
	U = bt - 1
	if 9 < uint32(T) {
		T = e4
		bt = U
		goto aU
	}
	e5 = 0
	bu = e5 - U
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == e5 {
		goto aV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = e6 - U
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) < uint32(lu) {
		e8 = bv
		e9 = bw
		fa = e6
		goto aW
	}
	bx = bw
aX:
	m.StepsLeft = b - 1
	lv = Fn11965(m, l0, bx, 0)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lx = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	e8 = e7
	e9 = bx
	fa = lx
aW:
	if bu != 0 {
		goto aY
	}
aZ:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ly)+12)) = e9
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	if by == 0 {
		goto a0
	}
	fb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = fb + 2
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bz) < uint32(lz) {
		fd = by
		fe = fb
		ff = bz
		goto a1
	}
	bA = bz
a2:
	m.StepsLeft = b - 1
	lA = Fn11965(m, l0, bA, 0)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	lC = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = fc
	fe = lC
	ff = bA
a1:
	lD = 8762
	*(*uint16)(unsafe.Add(a, uint32(fd+fe)+16)) = uint16(lD)
	lE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lE)+12)) = ff
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bB != 0 {
		goto a3
	}
	bD = V
a4:
	m.StepsLeft = b - 1
	lG = Fn11965(m, l0, bD, 0)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	lI = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	fi = fh
	fj = lI
	fk = bD
a5:
	if V != 0 {
		goto a6
	}
a7:
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lJ)+12)) = fk
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bE == 0 {
		goto a8
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = fm + 2
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bF) < uint32(lK) {
		fo = bE
		fp = fm
		fq = bF
		goto a9
	}
	bG = bF
ba:
	m.StepsLeft = b - 1
	lL = Fn11965(m, l0, bG, 0)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	lN = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = fn
	fp = lN
	fq = bG
a9:
	lO = 14882
	*(*uint16)(unsafe.Add(a, uint32(fo+fp)+16)) = uint16(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lP)+12)) = fq
	lQ = *(*int32)(unsafe.Add(a, uint32(R)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(fr)
	W = lR
	bH = fr
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 10
	ft = base.I32_div_u_s(W, fs)
	lS = W - ft*fs | 48
	*(*uint8)(unsafe.Add(a, uint32(bH+c+174))) = uint8(lS)
	X = bH - 1
	if 9 < uint32(W) {
		W = ft
		bH = X
		goto bb
	}
	fu = 0
	bI = fu - X
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bJ == fu {
		goto bc
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = fv - X
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bK) < uint32(lT) {
		fx = bJ
		fy = bK
		fz = fv
		goto bd
	}
	bL = bK
be:
	m.StepsLeft = b - 1
	lU = Fn11965(m, l0, bL, 0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = fw
	fy = bL
	fz = lW
bd:
	if bI != 0 {
		goto bf
	}
bg:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lX)+12)) = fy
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bM == 0 {
		goto bh
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bN = fA + 2
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bN) < uint32(lY) {
		fC = bM
		fD = fA
		fE = bN
		goto bi
	}
	bO = bN
bj:
	m.StepsLeft = b - 1
	lZ = Fn11965(m, l0, bO, 0)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	l6 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	fC = fB
	fD = l6
	fE = bO
bi:
	l7 = 31546
	*(*uint16)(unsafe.Add(a, uint32(fC+fD)+16)) = uint16(l7)
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l8)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	Y = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bP != 0 {
		goto bk
	}
	bR = Y
bl:
	m.StepsLeft = b - 1
	ma = Fn11965(m, l0, bR, 0)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	mc = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	fI = fH
	fJ = mc
	fK = bR
bm:
	if Y != 0 {
		goto bn
	}
bo:
	md = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(md)+12)) = fK
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bS == 0 {
		goto bp
	}
	me = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = me + 1
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bT) < uint32(mf) {
		bV = bT
		fM = bS
		goto bq
	}
	bU = bT
br:
	m.StepsLeft = b - 1
	mg = Fn11965(m, l0, bU, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = bU
	fM = mi
bq:
	mj = 125
	*(*uint8)(unsafe.Add(a, uint32(bV+fM+15))) = uint8(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = bV
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ml&64 != 0 {
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(g)))
	fN = mm - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN == 0 {
		gt = g
		goto u
	}
	goto b
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bj == 0 {
		goto bs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bk = eL + 2
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bk) < uint32(kZ) {
		eN = bj
		eO = bk
		eP = eL
		goto bt
	}
	bl = bk
bu:
	m.StepsLeft = b - 1
	k0 = Fn11965(m, l0, bl, 0)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = eM
	eO = bl
	eP = k2
bt:
	k3 = 14945
	*(*uint16)(unsafe.Add(a, uint32(eN+eP)+16)) = uint16(k3)
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k4)+12)) = eO
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3|l4 == 0 {
		goto bv
	}
	eQ = l4 ^ 1
bw:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k6&64 == 0 {
		goto bx
	}
by:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR&32 != 0 {
		goto bz
	}
	if f == 75658144 {
		goto bA
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eS = la
bB:
	bn = eS
v:
	m.StepsLeft = b - 1
	Fn8425(m, l0, e, f, bn, 0, l2, eQ)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eT&64 != 0 {
		goto b
	}
	lc = *(*int32)(unsafe.Add(a, uint32(f)))
	eU = lc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU == 0 {
		goto bC
	}
	if eT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, f)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b
S:
	kT = *(*int32)(unsafe.Add(a, uint32(e)))
	e = kT + 8
	goto J
T:
	bi = 4
	goto V
bs:
	bl = 2
	goto bu
bv:
	k5 = *(*int32)(unsafe.Add(a, uint32(f)))
	eQ = base.B2i32(1 < uint32(k5))
	goto bw
bx:
	k7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k7 + 1
	goto by
bz:
	m.StepsLeft = b - 1
	bm = Fn11459(m, f)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bm != k8 {
		eS = bm
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eR & -33
	bn = bm
	goto v
bA:
	m.StepsLeft = b - 1
	k9 = Fn11459(m, 75658144)
	a = m.M
	b = m.StepsLeft
	bn = k9
	goto v
bC:
	m.StepsLeft = b - 1
	Fn12035(m, f)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b
e:
	gu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if gu&536870912 != 0 {
		goto bD
	}
	if gu&268435456 != 0 {
		goto bE
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(s)+232))
	if n9 != 0 {
		goto bF
	}
	hH = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if hH != 0 {
		goto bG
	}
	pN = *(*int32)(unsafe.Add(a, _consts[97]))
	if s == pN {
		goto w
	}
	im = s + 44
	pO = *(*int32)(unsafe.Add(a, _consts[63]))
	F = *(*int32)(unsafe.Add(a, uint32(pO)+268))
	di = *(*int32)(unsafe.Add(a, uint32(im)+16))
	in = *(*int32)(unsafe.Add(a, uint32(F)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(im)+12))
	io = *(*int32)(unsafe.Add(a, uint32(di+(in|pP)<<2)))
	if io == -1 {
		goto x
	}
	dj = io + di
	ip = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if ip == F {
		dl = dj
		goto y
	}
	az = dj
	aA = ip
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if base.B2i32(aA == 0)|base.B2i32(pQ != in) != 0 {
		goto z
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iq != pR {
		goto z
	}
	m.StepsLeft = b - 1
	pS = Fn26273(m, aA+16, F+16, iq)
	a = m.M
	b = m.StepsLeft
	if pS == 0 {
		dl = az
		goto y
	}
z:
	ir = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if ir == -1 {
		goto x
	}
	dk = ir + di
	is = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if is != F {
		az = dk
		aA = is
		goto bH
	}
	dl = dk
y:
	dm = dl
bI:
	if dm == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	pT = *(*int32)(unsafe.Add(a, uint32(w)))
	it = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pT + it
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	pU = *(*int32)(unsafe.Add(a, uint32(dm)))
	pV = 75574940
	pW = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = pW + it
	pX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aB = 0
	m.StepsLeft = b - 1
	Fn10209(m, pU, w, pX, c+144, aB, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	pZ = 75574940
	p0 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = p0 - 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if iu != 0 {
		goto bJ
	}
bK:
	m.StepsLeft = b - 1
	Fn12036(m, c+144)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
bL:
	p7 = *(*int32)(unsafe.Add(a, _consts[95]))
	if p7 != 0 {
		goto bM
	}
bN:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dL == 0 {
		goto bO
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	dM = jw + 2
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dM) < uint32(r8) {
		jy = dL
		jz = jw
		jA = dM
		goto bP
	}
	dN = dM
bQ:
	m.StepsLeft = b - 1
	r9 = Fn11965(m, l0, dN, 0)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	sb = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	jy = jx
	jz = sb
	jA = dN
bP:
	sc = 15182
	*(*uint16)(unsafe.Add(a, uint32(jy+jz)+16)) = uint16(sc)
	sd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(sd)+12)) = jA
bM:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	se = *(*int32)(unsafe.Add(a, uint32(J)))
	jB = se - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB == 0 {
		goto bR
	}
	sg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if sg&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, J)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn9526(m, gt)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Z = Fn11433(m, bo, 8695859, 26)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto e
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if mn != 6 {
		goto e
	}
	mo = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = 0
	fO = *(*int32)(unsafe.Add(a, uint32(mo)+24))
	if fO == aa {
		h = aa
		goto g
	}
	m.StepsLeft = b - 1
	bW = Fn11433(m, fO, 8718298, 27)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		h = aa
		goto g
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if mp != 6 {
		h = aa
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(bW)))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if mq&64 != 0 {
		h = z
		goto g
	}
	mr = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = mr + 1
	h = z
g:
	if h == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX == 0 {
		goto bS
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = fP + 2
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bY) < uint32(ms) {
		fR = bX
		fS = fP
		fT = bY
		goto bT
	}
	bZ = bY
bU:
	m.StepsLeft = b - 1
	mt = Fn11965(m, l0, bZ, 0)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mv = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = mv
	fT = bZ
bT:
	mw = 14917
	*(*uint16)(unsafe.Add(a, uint32(fR+fS)+16)) = uint16(mw)
	mx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mx)+12)) = fT
	my = *(*int32)(unsafe.Add(a, uint32(h)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(Z)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+12))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(fU)
	ab = my + mA + 1
	b0 = fU
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 10
	fW = base.I32_div_u_s(ab, fV)
	mB = ab - fW*fV | 48
	*(*uint8)(unsafe.Add(a, uint32(b0+c+174))) = uint8(mB)
	ac = b0 - 1
	if 9 < uint32(ab) {
		ab = fW
		b0 = ac
		goto bV
	}
	fX = 0
	b1 = fX - ac
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 == fX {
		goto bW
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = fY - ac
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b3) < uint32(mC) {
		f0 = b2
		f1 = b3
		f2 = fY
		goto bX
	}
	b4 = b3
bY:
	m.StepsLeft = b - 1
	mD = Fn11965(m, l0, b4, 0)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	mF = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f0 = fZ
	f1 = b4
	f2 = mF
bX:
	if b1 != 0 {
		goto bZ
	}
b0:
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mG)+12)) = f1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 == 0 {
		goto b1
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = f3 + 2
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) < uint32(mH) {
		f5 = b5
		f6 = f3
		f7 = b6
		goto b2
	}
	b7 = b6
b3:
	m.StepsLeft = b - 1
	mI = Fn11965(m, l0, b7, 0)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mK = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	f5 = f4
	f6 = mK
	f7 = b7
b2:
	mL = 8762
	*(*uint16)(unsafe.Add(a, uint32(f5+f6)+16)) = uint16(mL)
	mM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mM)+12)) = f7
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b8 != 0 {
		goto b4
	}
	ca = ad
b5:
	m.StepsLeft = b - 1
	mO = Fn11965(m, l0, ca, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mQ = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	ga = f9
	gb = mQ
	gc = ca
b6:
	if ad != 0 {
		goto b7
	}
b8:
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mR)+12)) = gc
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb == 0 {
		goto b9
	}
	mS = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = mS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cc) < uint32(mT) {
		ce = cc
		ge = cb
		goto ca
	}
	cd = cc
cb:
	m.StepsLeft = b - 1
	mU = Fn11965(m, l0, cd, 0)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = cd
	ge = mW
ca:
	mX = 58
	*(*uint8)(unsafe.Add(a, uint32(ce+ge+15))) = uint8(mX)
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mY)+12)) = ce
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	ae = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf != 0 {
		goto cc
	}
	ch = ae
cd:
	m.StepsLeft = b - 1
	m0 = Fn11965(m, l0, ch, 0)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	gi = gh
	gj = m2
	gk = ch
ce:
	if ae != 0 {
		goto cf
	}
cg:
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m3)+12)) = gk
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ci == 0 {
		goto ch
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = gm + 2
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cj) < uint32(m4) {
		gp = ci
		gq = gm
		gr = cj
		goto ci
	}
	ck = cj
cj:
	m.StepsLeft = b - 1
	m5 = Fn11965(m, l0, ck, 0)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m7 = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	gp = gn
	gq = m7
	gr = ck
ci:
	m8 = 15138
	*(*uint16)(unsafe.Add(a, uint32(gp+gq)+16)) = uint16(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m9)+12)) = gr
	na = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if na&64 != 0 {
		goto b
	}
	nb = *(*int32)(unsafe.Add(a, uint32(h)))
	gs = nb - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto b
	}
	gt = h
	goto u
aR:
	bs = 2
	goto aT
aV:
	bx = bu
	goto aX
aY:
	base.MemoryCopy(m, e8+fa+16, U+c+175, bu)
	goto aZ
a0:
	bA = 2
	goto a2
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = fg + V
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bC) < uint32(lF) {
		fi = bB
		fj = fg
		fk = bC
		goto a5
	}
	bD = bC
	goto a4
a6:
	fl = 16
	base.MemoryCopy(m, fi+fj+fl, g+fl, V)
	goto a7
a8:
	bG = 2
	goto ba
bc:
	bL = bI
	goto be
bf:
	base.MemoryCopy(m, fx+fz+16, X+c+175, bI)
	goto bg
bh:
	bO = 2
	goto bj
bk:
	fG = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = fG + Y
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bQ) < uint32(l9) {
		fI = bP
		fJ = fG
		fK = bQ
		goto bm
	}
	bR = bQ
	goto bl
bn:
	fL = 16
	base.MemoryCopy(m, fI+fJ+fL, fF+fL, Y)
	goto bo
bp:
	bU = 1
	goto br
bS:
	bZ = 2
	goto bU
bW:
	b4 = b1
	goto bY
bZ:
	base.MemoryCopy(m, f0+f2+16, ac+c+175, b1)
	goto b0
b1:
	b7 = 2
	goto b3
b4:
	f8 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = f8 + ad
	mN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b9) < uint32(mN) {
		ga = b8
		gb = f8
		gc = b9
		goto b6
	}
	ca = b9
	goto b5
b7:
	gd = 16
	base.MemoryCopy(m, ga+gb+gd, h+gd, ad)
	goto b8
b9:
	cd = 1
	goto cb
cc:
	gg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = gg + ae
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cg) < uint32(mZ) {
		gi = cf
		gj = gg
		gk = cg
		goto ce
	}
	ch = cg
	goto cd
cf:
	gl = 16
	base.MemoryCopy(m, gi+gj+gl, gf+gl, ae)
	goto cg
ch:
	ck = 2
	goto cj
bD:
	nd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nd
	gv = 0
	m.StepsLeft = b - 1
	ne = Fn10179(m, gv, gv, 8771328, c - -64)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto b
bE:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ng = *(*int32)(unsafe.Add(a, _consts[97]))
	if gw == ng {
		goto ck
	}
	B = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if nm&64 != 0 {
		l = B
		goto j
	}
	nn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = nn + 1
	l = B
j:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cm == 0 {
		goto cl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = gy + 2
	no = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cn) < uint32(no) {
		gA = cm
		gB = gy
		gC = cn
		goto cm
	}
	co = cn
cn:
	m.StepsLeft = b - 1
	np = Fn11965(m, l0, co, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	nr = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	gA = gz
	gB = nr
	gC = co
cm:
	ns = 14917
	*(*uint16)(unsafe.Add(a, uint32(gA+gB)+16)) = uint16(ns)
	nt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nt)+12)) = gC
	nu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nv = *(*int32)(unsafe.Add(a, uint32(af)+32))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+12))
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gD)
	ah = nu + nw + 1
	cp = gD
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = 10
	gF = base.I32_div_u_s(ah, gE)
	nx = ah - gF*gE | 48
	*(*uint8)(unsafe.Add(a, uint32(cp+c+174))) = uint8(nx)
	ai = cp - 1
	if 9 < uint32(ah) {
		ah = gF
		cp = ai
		goto co
	}
	gG = 0
	cq = gG - ai
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cr == gG {
		goto cp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = gH - ai
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cs) < uint32(ny) {
		gJ = cr
		gK = cs
		gL = gH
		goto cq
	}
	ct = cs
cr:
	m.StepsLeft = b - 1
	nz = Fn11965(m, l0, ct, 0)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	nB = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = gI
	gK = ct
	gL = nB
cq:
	if cq != 0 {
		goto cs
	}
ct:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nC)+12)) = gK
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cu == 0 {
		goto cu
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cv = gM + 2
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cv) < uint32(nD) {
		gO = cu
		gP = gM
		gQ = cv
		goto cv
	}
	cw = cv
cw:
	m.StepsLeft = b - 1
	nE = Fn11965(m, l0, cw, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	nG = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	gO = gN
	gP = nG
	gQ = cw
cv:
	nH = 8762
	*(*uint16)(unsafe.Add(a, uint32(gO+gP)+16)) = uint16(nH)
	nI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nI)+12)) = gQ
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx != 0 {
		goto cx
	}
	cz = aj
cy:
	m.StepsLeft = b - 1
	nK = Fn11965(m, l0, cz, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	nM = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	gT = gS
	gU = nM
	gV = cz
cz:
	if aj != 0 {
		goto cA
	}
cB:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nN)+12)) = gV
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA == 0 {
		goto cC
	}
	nO = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cB = nO + 1
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cB) < uint32(nP) {
		cD = cB
		gX = cA
		goto cD
	}
	cC = cB
cE:
	m.StepsLeft = b - 1
	nQ = Fn11965(m, l0, cC, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = cC
	gX = nS
cD:
	nT = 58
	*(*uint8)(unsafe.Add(a, uint32(cD+gX+15))) = uint8(nT)
	nU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nU)+12)) = cD
	gY = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cE != 0 {
		goto cF
	}
	cG = ak
cG:
	m.StepsLeft = b - 1
	nW = Fn11965(m, l0, cG, 0)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nY = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	g1 = g0
	g2 = nY
	g3 = cG
cH:
	if ak != 0 {
		goto cI
	}
cJ:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nZ)+12)) = g3
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cH == 0 {
		goto cK
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	cI = g5 + 2
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cI) < uint32(n0) {
		g7 = cH
		g8 = g5
		g9 = cI
		goto cL
	}
	cJ = cI
cM:
	m.StepsLeft = b - 1
	n1 = Fn11965(m, l0, cJ, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n3 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	g7 = g6
	g8 = n3
	g9 = cJ
cL:
	n4 = 15138
	*(*uint16)(unsafe.Add(a, uint32(g7+g8)+16)) = uint16(n4)
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n5)+12)) = g9
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if n6&64 != 0 {
		goto b
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ha = n7 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ha
	if ha != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	goto b
ck:
	ag = 0
	gx = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if gx == ag {
		v = ag
		goto h
	}
	m.StepsLeft = b - 1
	cl = Fn11433(m, gx, 8718298, 27)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		v = ag
		goto h
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+8)))
	if nh != 6 {
		v = ag
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(cl)))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ni&64 != 0 {
		v = A
		goto h
	}
	nj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = nj + 1
	v = A
h:
	if v != 0 {
		l = v
		goto j
	}
	m.StepsLeft = b - 1
	t = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	nl = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+38)) = uint8(nl)
	sL = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(t)+30)) = sN
	l = t
	goto j
cl:
	co = 2
	goto cn
cp:
	ct = cq
	goto cr
cs:
	base.MemoryCopy(m, gJ+gL+16, ai+c+175, cq)
	goto ct
cu:
	cw = 2
	goto cw
cx:
	gR = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = gR + aj
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cy) < uint32(nJ) {
		gT = cx
		gU = gR
		gV = cy
		goto cz
	}
	cz = cy
	goto cy
cA:
	gW = 16
	base.MemoryCopy(m, gT+gU+gW, l+gW, aj)
	goto cB
cC:
	cC = 1
	goto cE
cF:
	gZ = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = gZ + ak
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cF) < uint32(nV) {
		g1 = cE
		g2 = gZ
		g3 = cF
		goto cH
	}
	cG = cF
	goto cG
cI:
	g4 = 16
	base.MemoryCopy(m, g1+g2+g4, gY+g4, ak)
	goto cJ
cK:
	cJ = 2
	goto cM
bF:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	oa = *(*int32)(unsafe.Add(a, uint32(C)))
	hb = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = oa + hb
	ob = 75574940
	oc = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = oc + hb
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = C
	hc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	od = *(*int32)(unsafe.Add(a, uint32(hc)+232))
	hd = c + 80
	al = 0
	m.StepsLeft = b - 1
	Fn10209(m, od, C, hc, hd, al, al, al, al)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = 75574940
	og = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = og - 1
	oh = *(*int32)(unsafe.Add(a, _consts[95]))
	if oh != 0 {
		goto cN
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if oj == 7 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn12036(m, c+80)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(c)+128))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+16))
	on = *(*int32)(unsafe.Add(a, uint32(om)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = on
	m.StepsLeft = b - 1
	Fn12113(m, 8410039, c+48)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
cP:
	he = c + 128
	op = *(*int32)(unsafe.Add(a, _consts[95]))
	if op != 0 {
		c1 = he
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cK == 0 {
		goto cQ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = hf + 2
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cL) < uint32(oq) {
		hh = cL
		hi = hf
		hj = cK
		goto cR
	}
	cM = cL
cS:
	m.StepsLeft = b - 1
	or = Fn11965(m, l0, cM, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ot = *(*int32)(unsafe.Add(a, uint32(hg)+12))
	hh = cM
	hi = ot
	hj = hg
cR:
	ou = 15182
	*(*uint16)(unsafe.Add(a, uint32(hi+hj)+16)) = uint16(ou)
	ov = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ov)+12)) = hh
	c1 = he
A:
	m.StepsLeft = b - 1
	Fn12036(m, c1)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto b
cO:
	m.StepsLeft = b - 1
	ow = Fn8426(m, l0, c+128)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+24))
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hk)
	am = oz
	cN = hk
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = 10
	hm = base.I32_div_u_s(am, hl)
	oA = am - hm*hl | 48
	*(*uint8)(unsafe.Add(a, uint32(cN+c+174))) = uint8(oA)
	an = cN - 1
	if 9 < uint32(am) {
		am = hm
		cN = an
		goto cT
	}
	hn = 0
	cO = hn - an
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP == hn {
		goto cU
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = ho - an
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) < uint32(oB) {
		hq = cP
		hr = cQ
		hs = ho
		goto cV
	}
	cR = cQ
cW:
	m.StepsLeft = b - 1
	oC = Fn11965(m, l0, cR, 0)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	oE = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	hq = hp
	hr = cR
	hs = oE
cV:
	if cO != 0 {
		goto cX
	}
cY:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oF)+12)) = hr
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS == 0 {
		goto cZ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = ht + 2
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cT) < uint32(oG) {
		hv = cS
		hw = ht
		hx = cT
		goto c0
	}
	cU = cT
c1:
	m.StepsLeft = b - 1
	oH = Fn11965(m, l0, cU, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	oJ = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	hv = hu
	hw = oJ
	hx = cU
c0:
	oK = 31546
	*(*uint16)(unsafe.Add(a, uint32(hv+hw)+16)) = uint16(oK)
	oL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oL)+12)) = hx
	cV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	hy = 0
	n = oN
	ao = hy
	hz = hy
	cW = oM
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cW != 0 {
		goto c3
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cX == 0 {
		goto c4
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cY = o0 + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cY) < uint32(o1) {
		c0 = cY
		hG = cX
		goto c5
	}
	cZ = cY
c6:
	m.StepsLeft = b - 1
	o2 = Fn11965(m, l0, cZ, 0)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = cZ
	hG = o4
c5:
	o5 = 125
	*(*uint8)(unsafe.Add(a, uint32(c0+hG+15))) = uint8(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o6)+12)) = c0
	m.StepsLeft = b - 1
	Fn12036(m, c+128)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	c1 = c + 80
	goto A
cN:
	m.StepsLeft = b - 1
	Fn12036(m, hd)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	goto cP
cQ:
	cM = 2
	goto cS
cU:
	cR = cO
	goto cW
cX:
	base.MemoryCopy(m, hq+hs+16, an+c+175, cO)
	goto cY
cZ:
	cU = 2
	goto c1
c3:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if oO&4 != 0 {
		goto c7
	}
	oP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	hA = oQ
	D = oP
	hB = ao
	hC = n + 24
c8:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if oR != 0 {
		goto c9
	}
da:
	n = hC
	ao = hB
	hz = D
	cW = cW - 1
	goto c2
c7:
	hA = ao
	D = hz
	hB = ao + 1
	hC = n + 16
	goto c8
c9:
	if D == 0 {
		goto db
	}
	oT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	Fn8428(m, l0, D+16, oT)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
dc:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if oV == 10 {
		goto dd
	}
	hF = n
de:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	m.StepsLeft = b - 1
	Fn8423(m, l0, hF, l2, base.B2i32(1 < uint32(oY)), 0)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn8427(m, l0, hA)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	goto dc
dd:
	hD = *(*int32)(unsafe.Add(a, uint32(n)))
	oW = *(*int32)(unsafe.Add(a, uint32(hD)))
	if oW == 1 {
		goto df
	}
	hE = n
dg:
	hF = hE
	goto de
df:
	hE = hD + 8
	goto dg
c4:
	cZ = 1
	goto c6
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	o9 = m.T0[hH].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+128, c+124, l2)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == 0 {
		goto dh
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if pz&4 != 0 {
		goto di
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	id = ic + (pD|ax)<<2
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == -1 {
		goto k
	}
	ay = ie + ic
	pE = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ax == pE {
		goto dk
	}
dl:
	id = ay + 12
	goto dj
B:
	il = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if il == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, il)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto b
dh:
	hI = c + 175
	pb = *(*int32)(unsafe.Add(a, uint32(e)))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+16))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(pd)+12))
	if ap < 0 {
		goto dm
	}
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(pg)
	hM = hI
	ar = ap
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = hM - 1
	hN = 10
	hO = base.I32_div_u_s(ar, hN)
	ph = ar - hO*hN | 48
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(ph)
	if 9 < uint32(ar) {
		hM = c4
		ar = hO
		goto dn
	}
	c5 = c4
do:
	as = hI - c5
	hP = c + 111
	at = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if at < 0 {
		goto dp
	}
	pk = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(pk)
	hT = hP
	av = at
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = hT - 1
	hU = 10
	hV = base.I32_div_u_s(av, hU)
	pl = av - hV*hU | 48
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(pl)
	if 9 < uint32(av) {
		hT = c8
		av = hV
		goto dq
	}
	c9 = c8
dr:
	aw = hP - c9
	hW = aw + (at + as) + ap + 9
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if da != 0 {
		goto ds
	}
	dc = hW
dt:
	m.StepsLeft = b - 1
	pn = Fn11965(m, l0, dc, 0)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)))
	pp = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	hZ = dc
	dd = hY
	h0 = pp
du:
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = hZ
	h1 = dd + h0
	pq = 14915
	*(*uint16)(unsafe.Add(a, uint32(h1)+16)) = uint16(pq)
	h2 = h1 + 18
	if as != 0 {
		goto dv
	}
dw:
	h3 = h2 + as
	pr = 8762
	*(*uint16)(unsafe.Add(a, uint32(h3))) = uint16(pr)
	h4 = h3 + 2
	ps = *(*int32)(unsafe.Add(a, uint32(e)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if de != 0 {
		goto dx
	}
dy:
	h6 = h4 + de
	pu = 14882
	*(*uint16)(unsafe.Add(a, uint32(h6))) = uint16(pu)
	h7 = h6 + 2
	if aw != 0 {
		goto dz
	}
dA:
	h8 = h7 + aw
	pv = 31546
	*(*uint16)(unsafe.Add(a, uint32(h8))) = uint16(pv)
	h9 = h8 + 2
	ia = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ia != 0 {
		goto dB
	}
dC:
	px = *(*int32)(unsafe.Add(a, uint32(c)+124))
	py = 125
	*(*uint8)(unsafe.Add(a, uint32(h9+px))) = uint8(py)
	goto B
dm:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hJ)
	c2 = c + 174
	aq = hJ - ap
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = 10
	hL = base.I32_div_u_s(aq, hK)
	pe = aq - hL*hK | 48
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(pe)
	c3 = c2 - 1
	if 9 < uint32(aq) {
		c2 = c3
		aq = hL
		goto dD
	}
	pf = 45
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(pf)
	c5 = c3
	goto do
dp:
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(hQ)
	c6 = c + 110
	au = hQ - at
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = 10
	hS = base.I32_div_u_s(au, hR)
	pi = au - hS*hR | 48
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(pi)
	c7 = c6 - 1
	if 9 < uint32(au) {
		c6 = c7
		au = hS
		goto dE
	}
	pj = 45
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(pj)
	c9 = c7
	goto dr
ds:
	hX = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = hX + hW
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(db) < uint32(pm) {
		hZ = db
		dd = da
		h0 = hX
		goto du
	}
	dc = db
	goto dt
dv:
	base.MemoryCopy(m, h2, c5, as)
	goto dw
dx:
	base.MemoryCopy(m, h4, h5+16, de)
	goto dy
dz:
	base.MemoryCopy(m, h7, c9, aw)
	goto dA
dB:
	pw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, h9, pw, ia)
	goto dC
dF:
	if E != 0 {
		goto dG
	}
dH:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	if df == 0 {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = ig + 2
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dg) < uint32(pG) {
		ii = df
		ij = ig
		ik = dg
		goto dJ
	}
	dh = dg
dK:
	m.StepsLeft = b - 1
	pH = Fn11965(m, l0, dh, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	pJ = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	ii = ih
	ij = pJ
	ik = dh
dJ:
	pK = 15182
	*(*uint16)(unsafe.Add(a, uint32(ii+ij)+16)) = uint16(pK)
	pL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pL)+12)) = ik
	goto B
l:
	goto dF
k:
	E = 0
	goto l
di:
	pA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(pA) <= uint32(ax) {
		goto k
	}
	pB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ib = pB + ax<<4
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+8)))
	if pC != 0 {
		E = ib
		goto l
	}
	goto k
dk:
	pF = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if pF == 0 {
		E = ay
		goto l
	}
	goto dl
dG:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	goto dH
dI:
	dh = 2
	goto dK
d:
	if q == 0 {
		goto m
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if rS&64 != 0 {
		goto m
	}
	rT = *(*int32)(unsafe.Add(a, uint32(q)))
	js = rT - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = js
	if js != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11499(m, q)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
m:
	if aD == 0 {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	Fn11497(m, c+144)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if r1&64 != 0 {
		goto C
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(o)))
	ju = r2 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ju
	if ju != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn11499(m, o)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
C:
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	r4 = *(*int32)(unsafe.Add(a, uint32(I)))
	jv = r4 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = jv
	if jv == 0 {
		goto dN
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if r6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, I)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
w:
	m.StepsLeft = b - 1
	iS = Fn8426(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	q4 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if q4 != 0 {
		goto i
	}
	iT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	q5 = *(*int32)(unsafe.Add(a, uint32(iT)+100))
	if q5 != 0 {
		goto i
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(iT)+56))
	if q6 != 3203 {
		goto i
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if 1073741823 < uint32(q7) {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	iU = 0
	if iU < dp {
		goto dO
	}
	iV = iU
dP:
	aG = dp
	dq = 0
	dr = iV
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr != 0 {
		goto dR
	}
	if aG != 0 {
		goto dS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dH == 0 {
		goto dT
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dI = jk + 4
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dI) < uint32(rD) {
		jm = dH
		jn = jk
		jo = dI
		goto dU
	}
	dJ = dI
dV:
	m.StepsLeft = b - 1
	rE = Fn11965(m, l0, dJ, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)))
	rG = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	jm = jl
	jn = rG
	jo = dJ
dU:
	*(*int32)(unsafe.Add(a, uint32(jm+jn)+16)) = 2105227824
	rH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rH)+12)) = jo
	goto b
x:
	dm = 0
	goto bI
dW:
	o = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if o == 0 {
		goto bN
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(p8)+16))
	m.StepsLeft = b - 1
	q = Fn11805(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	qa = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	Fn11436(m, c+144, qa, 280, 0)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	qc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	qd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aD = qc
	u = qd
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 0 {
		goto d
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if qe&4 != 0 {
		goto dY
	}
	iv = u + 24
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if qf != 12 {
		G = u
		dn = iv
		goto D
	}
	qg = *(*int32)(unsafe.Add(a, uint32(u)))
	G = qg
	dn = iv
D:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if do == 0 {
		goto c
	}
	if do == 10 {
		goto dZ
	}
	aE = G
	ix = do
d0:
	if ix&255 != 6 {
		goto d1
	}
d2:
	ql = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = 0
	p = ql
d3:
	m.StepsLeft = b - 1
	qn = Fn8429(m, c+144, q, p, p, c+80)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if qn == 0 {
		goto d4
	}
	qr = *(*int32)(unsafe.Add(a, _consts[95]))
	if qr != 0 {
		goto d5
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iC = 16
	qu = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	iD = p + iC
	qv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	j = Fn9958(m, iB+iC, qu, iD, qv, base.B2i32(qw == 1))
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qy = Fn8429(m, c+144, q, j, p, c+80)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy == 0 {
		goto d6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iH&64 != 0 {
		goto o
	}
	qF = *(*int32)(unsafe.Add(a, uint32(j)))
	iI = qF - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iI
	if iI != 0 {
		goto o
	}
	if iH&128 != 0 {
		goto d7
	}
	m.StepsLeft = b - 1
	Fn9526(m, j)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
o:
	qH = *(*int32)(unsafe.Add(a, _consts[95]))
	if qH != 0 {
		goto d8
	}
	iK = 1
	qK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	m.StepsLeft = b - 1
	k = Fn9958(m, 9005166, iK, iD, qK, base.B2i32(qL == iK))
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qN = Fn8429(m, c+144, q, k, p, c+80)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	if qN == 0 {
		goto d9
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iO&64 != 0 {
		goto p
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k)))
	iP = qU - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = iP
	if iP != 0 {
		goto p
	}
	if iO&128 != 0 {
		goto ea
	}
	m.StepsLeft = b - 1
	Fn9526(m, k)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
p:
	qW = *(*int32)(unsafe.Add(a, _consts[95]))
	if qW != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8427782, c)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q0&64 != 0 {
		goto c
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(d)))
	iR = q1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iR
	if iR != 0 {
		goto c
	}
ec:
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
c:
	aD = aD - 1
	u = dn
	goto dX
ed:
	if iu == 7 {
		goto dW
	}
	m.StepsLeft = b - 1
	Fn12036(m, c+144)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p5
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8675196, c+32)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bL
bJ:
	p1 = *(*int32)(unsafe.Add(a, _consts[95]))
	if p1 == 0 {
		goto ed
	}
	goto bK
dY:
	G = u
	dn = u + 16
	goto D
ee:
	m.StepsLeft = b - 1
	iy = Fn11869(m, aE)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	d = iy
	p = iy
	goto d3
dZ:
	iw = *(*int32)(unsafe.Add(a, uint32(G)))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+16)))
	aE = iw + 8
	ix = qh
	goto d0
d1:
	qi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qi
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8675196, c+16)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if qk != 6 {
		goto ee
	}
	goto d2
d4:
	if d == 0 {
		goto c
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qp&64 != 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint32(d)))
	iz = qq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iz
	if iz == 0 {
		goto ec
	}
	goto c
d5:
	if d == 0 {
		goto d
	}
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qs&64 != 0 {
		goto d
	}
	qt = *(*int32)(unsafe.Add(a, uint32(d)))
	iA = qt - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iA
	if iA != 0 {
		goto d
	}
	goto n
d6:
	if d == 0 {
		goto q
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qA&64 != 0 {
		goto q
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)))
	iE = qB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iE
	if iE != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
q:
	iF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iF&64 != 0 {
		goto c
	}
	qD = *(*int32)(unsafe.Add(a, uint32(j)))
	iG = qD - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iG
	if iG != 0 {
		goto c
	}
	if iF&128 != 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	Fn9526(m, j)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	goto c
ef:
	m.StepsLeft = b - 1
	Fn26300(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
d7:
	m.StepsLeft = b - 1
	Fn26300(m, j)
	a = m.M
	b = m.StepsLeft
	goto o
d8:
	if d == 0 {
		goto d
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qI&64 != 0 {
		goto d
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(d)))
	iJ = qJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ == 0 {
		goto n
	}
	goto d
d9:
	if d == 0 {
		goto r
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qP&64 != 0 {
		goto r
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(d)))
	iL = qQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iL
	if iL != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
r:
	iM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iM&64 != 0 {
		goto c
	}
	qS = *(*int32)(unsafe.Add(a, uint32(k)))
	iN = qS - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = iN
	if iN != 0 {
		goto c
	}
	if iM&128 != 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	Fn9526(m, k)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	goto c
eg:
	m.StepsLeft = b - 1
	Fn26300(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
ea:
	m.StepsLeft = b - 1
	Fn26300(m, k)
	a = m.M
	b = m.StepsLeft
	goto p
eb:
	if d == 0 {
		goto d
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if qX&64 != 0 {
		goto d
	}
	qY = *(*int32)(unsafe.Add(a, uint32(d)))
	iQ = qY - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = iQ
	if iQ == 0 {
		goto n
	}
	goto d
i:
	m.StepsLeft = b - 1
	i = Fn11805(m, e, 2)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jp&32 != 0 {
		goto eh
	}
	if i == 75658144 {
		goto ei
	}
	rL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	jq = rL
ej:
	aJ = jq
E:
	rM = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn8425(m, l0, e, i, aJ-iS&base.B2i32(aJ != 0), iS, l2, base.B2i32(1 < uint32(rM)))
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if rO&64 != 0 {
		goto b
	}
	rP = *(*int32)(unsafe.Add(a, uint32(i)))
	jr = rP - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = jr
	if jr != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11499(m, i)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	goto b
dO:
	iV = dp
	goto dP
dR:
	q8 = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	iW = *(*int32)(unsafe.Add(a, uint32(q8+dq)))
	if iW != 0 {
		goto ek
	}
	iY = -1
el:
	aG = aG + iY
	dq = dq + 4
	dr = dr - 1
	goto dQ
ek:
	q9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(x+q9)+8)))
	if ra != 0 {
		goto em
	}
	iX = -1
en:
	iY = iX
	goto el
em:
	iX = 0
	goto en
dS:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(iZ)
	aH = aG
	ds = iZ
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = 10
	i1 = base.I32_div_u_s(aH, i0)
	rb = aH - i1*i0 | 48
	*(*uint8)(unsafe.Add(a, uint32(ds+c+174))) = uint8(rb)
	aI = ds - 1
	if 9 < uint32(aH) {
		aH = i1
		ds = aI
		goto eo
	}
	i2 = 0
	dt = i2 - aI
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	if du == i2 {
		goto ep
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = i3 - aI
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dv) < uint32(rc) {
		i5 = du
		i6 = i3
		i7 = dv
		goto eq
	}
	dw = dv
er:
	m.StepsLeft = b - 1
	rd = Fn11965(m, l0, dw, 0)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rf = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	i5 = i4
	i6 = rf
	i7 = dw
eq:
	if dt != 0 {
		goto es
	}
et:
	rg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rg)+12)) = i7
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 0 {
		goto eu
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = i8 + 2
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dy) < uint32(rh) {
		ja = dx
		jb = i8
		jc = dy
		goto ev
	}
	dz = dy
ew:
	m.StepsLeft = b - 1
	ri = Fn11965(m, l0, dz, 0)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rk = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	ja = i9
	jb = rk
	jc = dz
ev:
	rl = 31546
	*(*uint16)(unsafe.Add(a, uint32(ja+jb)+16)) = uint16(rl)
	rm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rm)+12)) = jc
	jd = 0
	dA = jd
	dB = jd
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if dA < rn {
		goto ey
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dD == 0 {
		goto ez
	}
	rw = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = rw + 1
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dE) < uint32(rx) {
		dG = dE
		jj = dD
		goto eA
	}
	dF = dE
eB:
	m.StepsLeft = b - 1
	ry = Fn11965(m, l0, dF, 0)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = dF
	jj = rA
eA:
	rB = 125
	*(*uint8)(unsafe.Add(a, uint32(dG+jj+15))) = uint8(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(rC)+12)) = dG
	goto b
ep:
	dw = dt
	goto er
es:
	base.MemoryCopy(m, i5+i6+16, aI+c+175, dt)
	goto et
eu:
	dz = 2
	goto ew
ey:
	ro = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	dC = *(*int32)(unsafe.Add(a, uint32(ro+dB)))
	if dC == 0 {
		goto F
	}
	rp = *(*int32)(unsafe.Add(a, uint32(dC)))
	H = x + rp
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if rq == 0 {
		goto F
	}
	je = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(je)+12))
	m.StepsLeft = b - 1
	Fn8428(m, l0, je+16, rr)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if rt == 10 {
		goto eC
	}
	jh = H
eD:
	ji = 0
	m.StepsLeft = b - 1
	Fn8423(m, l0, jh, l2, ji, ji)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
F:
	dA = dA + 1
	dB = dB + 4
	goto ex
eC:
	jf = *(*int32)(unsafe.Add(a, uint32(H)))
	ru = *(*int32)(unsafe.Add(a, uint32(jf)))
	if ru == 1 {
		goto eE
	}
	jg = H
eF:
	jh = jg
	goto eD
eE:
	jg = jf + 8
	goto eF
ez:
	dF = 1
	goto eB
dT:
	dJ = 4
	goto dV
eh:
	m.StepsLeft = b - 1
	dK = Fn11459(m, i)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dK != rJ {
		jq = dK
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = jp & -33
	aJ = dK
	goto E
ei:
	m.StepsLeft = b - 1
	rK = Fn11459(m, 75658144)
	a = m.M
	b = m.StepsLeft
	aJ = rK
	goto E
dL:
	jt = c + 80
	m.StepsLeft = b - 1
	rV = Fn8426(m, l0, jt)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(c)+168))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn8425(m, l0, jt, c+144, rX, 0, l2, base.B2i32(1 < uint32(rY)))
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn11808(m, I)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	goto b
bO:
	dN = 2
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn11808(m, J)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto b
aM:
	jF = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = jF + jE
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dP) < uint32(sn) {
		dR = dO
		jH = jF
		jI = dP
		goto aO
	}
	dQ = dP
	goto aN
aP:
	base.MemoryCopy(m, jK, c+144, aK)
	goto aQ
aJ:
	dU = 2
	goto aL
aG:
	dX = 4
	goto aI
aD:
	d0 = 4
	goto aF
}
func Fn8425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, av, f, i, l, N, O, aw, j, P, n, o, Q, p, ax, q int32
	var ay, az, R, aA, S, T, U, aB, r, V, s, aC, t, aD, aE, W int32
	var aF, X, Y, Z, aG, aH, aI, aJ, aa, c, g, u, ab, h, aK, ac int32
	var ad, ae, aL, aM, v, e, w, d, x, aN, af, ag, y, z, ah, ai int32
	var aj, A, ak, al, aO, B, aP, aQ, am, an, aR, C, aS, D, ao, aT int32
	var aU, aV, aW, aX, E, ap, F, aY, G, aZ, a0, aq, a1, ar, as, at int32
	var a2, a3, a4, k, H, a5, I, a6, J, a7, a8, a9, K, au, ba, bb int32
	_, _, _, _, _ = ay, aD, aW, aZ, a7
	L = 0
	av = m.G0
	f = av - 32
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(L)
	i = l3
	l = L
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 10
	O = base.I32_div_u_s(i, N)
	aw = i - O*N | 48
	*(*uint8)(unsafe.Add(a, uint32(l+f+30))) = uint8(aw)
	j = l - 1
	if 9 < uint32(i) {
		i = O
		l = j
		goto g
	}
	P = 0
	n = P - j
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Q - j
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ax) {
		S = p
		T = o
		U = Q
		goto i
	}
	q = p
j:
	m.StepsLeft = b - 1
	ay = Fn11965(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = q
	T = R
	U = aA
i:
	if n != 0 {
		goto k
	}
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = S
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = V + 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aC) {
		X = r
		Y = s
		Z = V
		goto n
	}
	t = s
o:
	m.StepsLeft = b - 1
	aD = Fn11965(m, l0, t, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W
	Y = t
	Z = aF
n:
	aG = 31546
	*(*uint16)(unsafe.Add(a, uint32(X+Z)+16)) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Y
	if l3 == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aa = 0
	c = aJ
	g = l4
	u = aI
	ab = aa
	h = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aK&4 != 0 {
		goto q
	}
	ac = c + 24
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aL != 12 {
		v = ac
		e = c
		w = ae
		d = ad
		x = h
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ac
	e = aM
	w = ae
	d = ad
	x = h
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aN == 0 {
		k = g
		goto b
	}
	if g&1 != 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aO
f:
	m.StepsLeft = b - 1
	Fn8428(m, l0, d+16, B)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if am == 10 {
		goto u
	}
	D = e
	ao = am
v:
	if ao&255 != 7 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT != 7 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aU != aV {
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn8424(m, l5, l1, l6)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ap + 2
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(aY) {
		ar = E
		as = F
		at = ap
		goto x
	}
	G = F
y:
	m.StepsLeft = b - 1
	aZ = Fn11965(m, l0, G, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = G
	at = a1
x:
	a2 = 15182
	*(*uint16)(unsafe.Add(a, uint32(ar+at)+16)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = as
	k = g
b:
	c = v
	g = k
	u = u - 1
	ab = d
	h = x
	goto p
h:
	q = n
	goto j
a:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, T+U+16, j+f+31, n)
	goto l
m:
	t = 2
	goto o
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(a6) {
		K = I
		au = H
		goto A
	}
	J = I
B:
	m.StepsLeft = b - 1
	a7 = Fn11965(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	au = a9
A:
	ba = 125
	*(*uint8)(unsafe.Add(a, uint32(K+au+15))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = K
	m.G0 = f + 32
	m.StepsLeft = b
	return
q:
	v = c + 16
	e = c
	w = h
	d = ab
	x = h + 1
	goto e
s:
	m.StepsLeft = b - 1
	Fn8427(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto t
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != 27 {
		B = af
		goto f
	}
	ag = 27
	y = d + 16
	z = 8718298
	ah = ag
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ai == aj {
		goto D
	}
	al = ai - aj
E:
	if al != 0 {
		B = ag
		goto f
	}
	k = 0
	goto b
D:
	A = 1
	ak = ah - A
	if ak != 0 {
		y = y + A
		z = z + A
		ah = ak
		goto C
	}
	al = 0
	goto E
c:
	m.StepsLeft = b - 1
	Fn8423(m, l0, D, l5, l6, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = g
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if aR == 1 {
		goto F
	}
	C = e
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	D = C
	ao = aS
	goto v
F:
	C = an + 8
	goto G
w:
	G = 2
	goto y
z:
	J = 1
	goto B
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jn, d, jo, cX, jp, jq, K, af, ex, ey, t, ez, ag, jr, eA, eB int32
	var js, jt, eC, ju, jv, cY, jw, jx, bF, bd, aK, jy, eD, eE, jz, bG int32
	var eF, eG, eH, eI, aL, z, eJ, eK, ah, jA, jB, eL, jC, jD, cZ, jE int32
	var jF, eM, bH, ai, aM, eN, jG, jH, eO, eP, c, V, aN, c0, bI, c1 int32
	var bJ, c2, eQ, eR, c3, eS, be, aO, eT, eU, eV, eW, jI, jJ, bf, jK int32
	var bg, c4, bK, c5, eX, jL, bL, aj, eY, S, c6, bM, bN, bO, c7, eZ int32
	var e0, e1, e2, e3, c8, c9, da, e4, db, e5, bP, L, G, e, e6, e7 int32
	var e8, e9, g, fa, F, bQ, bR, jM, dc, jN, jO, dd, bh, bi, fb, bS int32
	var fc, jP, aP, jQ, jR, aQ, jS, jT, jU, jV, R, jW, fd, fe, bj, jX int32
	var jY, jZ, j0, bk, j1, j2, j3, j4, j5, j6, j7, de, aR, j8, j9, ka int32
	var ff, kb, kc, fg, kd, fh, ke, fi, df, kf, kg, kh, dg, dh, di, fj int32
	var fk, fl, dj, fm, dk, ki, kj, fn, fo, aS, fp, u, fq, ak, kk, fr int32
	var fs, kl, km, ft, kn, ko, dl, kp, kq, bT, bl, k, A, fu, kr, fv int32
	var fw, ks, bm, kt, ku, kv, kw, fx, kx, ky, kz, kA, kB, kC, kD, al int32
	var dm, aT, r, kE, fy, v, fz, am, kF, fA, fB, kG, kH, fC, kI, kJ int32
	var dn, kK, kL, bU, bn, l, B, fD, kM, fE, fF, kN, bo, kO, kP, kQ int32
	var kR, fG, kS, kT, Z, kU, bV, kV, j, fH, fI, kW, kX, kY, bW, fJ int32
	var bX, kZ, k0, fK, fL, fM, k1, fN, k2, fO, fP, w, fQ, an, k3, fR int32
	var fS, k4, k5, fT, k6, k7, do, k8, k9, bY, bp, ao, la, lb, lc, dp int32
	var bq, br, fU, ap, dq, ld, dr, le, lf, ds, dt, du, lg, fV, fW, lh int32
	var li, lj, lk, ll, lm, ln, fX, lo, dv, fY, fZ, lp, f0, dw, lq, lr int32
	var ls, dx, aU, lt, bZ, lu, lv, lw, f1, f2, lx, ly, lz, lA, lB, lC int32
	var dy, lD, T, f3, lE, b0, aa, f4, f5, lF, f6, lG, lH, lI, dz, f7 int32
	var f8, lJ, f9, lK, ga, lL, lM, lN, lO, lP, gb, lQ, lR, gc, gd, x int32
	var ge, aq, lS, gf, gg, lT, lU, gh, lV, lW, dA, lX, lY, b1, bs, n int32
	var C, gi, lZ, gj, gk, l6, bt, l7, l8, l9, ma, gl, mb, mc, b2, md int32
	var U, D, ar, me, gm, gn, mf, gp, mg, mh, gq, mi, mj, mk, ml, gr int32
	var mm, mn, gs, gt, mo, gu, mp, gv, bu, b3, dB, H, b4, aV, mq, mr int32
	var ms, gw, gx, dC, gy, mt, mu, dD, mv, gz, mw, mx, dE, b5, my, b6 int32
	var b7, mz, mA, gA, dF, gB, mB, b8, as, mC, at, mD, gC, gD, mE, mF int32
	var dG, dH, mG, mH, gE, dI, mI, f, dJ, b9, gF, dK, mJ, mK, ca, dL int32
	var gG, mL, mM, gH, gI, dM, mN, gJ, mO, mP, h, I, q, ab, cb, gK int32
	var y, gL, au, mQ, gM, gN, mR, mS, gO, mT, mU, dN, mV, mW, cc, bv int32
	var o, E, gP, mX, gQ, gR, mY, mZ, dO, m0, m1, cd, dP, ce, m2, gS int32
	var m3, m4, m5, gT, m6, cf, gU, cg, dQ, ch, m7, gV, m8, m9, na, nb int32
	var nc, nd, gW, ne, ci, gX, cj, dR, ck, nf, gY, ng, nh, ni, nj, dS int32
	var nk, cl, dT, cm, nl, gZ, nm, nn, no, g0, np, av, nq, nr, ns, dU int32
	var nt, dV, nu, cn, dW, co, nv, g1, g2, nw, nx, ny, g3, nz, g4, nA int32
	var nB, nC, nD, nE, ac, nF, nG, g5, nH, nI, nJ, g6, dX, nK, cp, dY int32
	var cq, nL, g7, nM, nN, nO, dZ, cr, g8, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, aW, g9, nY, d0, nZ, cs, d1, ct, n0, ha, n1, n2, n3, aX int32
	var hb, aY, aw, hc, hd, bw, he, n4, hf, n5, n6, n7, n8, n9, oa, ob int32
	var aZ, hg, hh, hi, bx, cu, hj, hk, oc, od, oe, of, d2, hl, og, oh int32
	var a0, hm, hn, ho, by, cv, hp, hq, oi, oj, ok, ol, W, X, om, ax int32
	var ad, ay, a1, hr, hs, ht, hu, cw, a2, hv, on, oo, hw, hx, hy, op int32
	var oq, or, os, cx, az, hz, hA, aA, hB, ot, a3, ou, d3, hC, ov, ow int32
	var hD, ox, hE, oy, oz, oA, Y, P, s, a4, hF, hG, hH, oB, oC, d4 int32
	var oD, hI, hJ, cy, cz, hK, hL, oE, hM, d5, hN, oF, hO, oG, hP, oH int32
	var oI, hQ, oJ, oK, d6, d7, hR, hS, hT, d8, hU, hV, oL, oM, cA, hW int32
	var hX, oN, oO, hY, ae, oP, oQ, hZ, oR, cB, d9, h0, oS, h1, oT, h2 int32
	var a5, oU, oV, cC, oW, oX, ea, h3, a6, h4, oY, h5, eb, h6, oZ, o0 int32
	var ec, h7, o1, o2, o3, h8, o4, o5, o6, cD, ed, h9, o7, o8, ia, ee int32
	var a7, cE, o9, pa, ib, pb, ic, pc, pd, id, pe, ef, pf, pg, ph, pi int32
	var pj, pk, bz, eg, ie, pl, ig, pm, ih, a8, pn, eh, po, ii, pp, pq int32
	var ei, cF, pr, cG, cH, ps, pt, ij, ik, pu, pv, il, cI, aB, pw, im int32
	var in, cJ, px, a9, cK, py, pz, io, ip, pA, iq, ir, is, pB, it, iu int32
	var iv, iw, pC, cL, aC, J, p, cM, ix, aD, iy, pD, iz, pE, pF, pG int32
	var pH, ej, pI, iA, iB, aE, aF, cN, cO, cP, iC, pJ, pK, pL, pM, iD int32
	var pN, iE, pO, iF, iG, N, O, Q, ba, cQ, iH, pP, ek, cR, el, pQ int32
	var iI, pR, pS, bA, iJ, pT, iK, pU, em, iL, pV, aG, aH, aI, aJ, iM int32
	var iN, iO, pW, iP, en, iQ, iR, pX, pY, bB, pZ, p0, iS, p1, bC, eo int32
	var p2, iT, p3, p4, iU, p5, iV, p6, p7, iW, p8, p9, iX, qa, iY, qb int32
	var qc, qd, qe, iZ, qf, cS, i0, qg, i1, i2, qh, qi, i3, qj, qk, i4 int32
	var ql, qm, i5, qn, qo, qp, qq, i6, qr, qs, i7, qt, cT, i8, qu, qv int32
	var qw, qx, qy, qz, qA, ep, qB, i9, qC, qD, eq, cU, qE, cV, cW, qF int32
	var qG, ja, jb, er, qH, bD, qI, qJ, jc, qK, qL, qM, bE, qN, qO, jd int32
	var qP, je, qQ, qR, jf, qS, qT, qU, jg, es, jh, qV, i, bb int32
	var et, bc, eu, qW, ji, jj, ev, qX, jk, ew, jl, jm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jr, kk, kF, k3, lS, mQ, m4, m9, nh, nn, nx, nN, nV, n2, og, oD
	_ = pI
	jn = m.G0
	d = jn - 32
	m.G0 = d
	if l0 == 0 {
		goto br
	}
	c = l0
	V = l2
	aN = l3
bs:
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	c0 = V + aN
	bI = V
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = bI + 4
	if uint32(c0) < uint32(c1) {
		c3 = bI
		goto bu
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	c2 = 16843009
	eQ = (bJ ^ 151587081 - c2 | (bJ ^ 168430090 - c2 | (bJ ^ 218959117 - c2))) & (bJ ^ -1) & -2139062144
	if eQ == 0 {
		bI = c1
		goto bt
	}
	eR = 16843009
	c3 = c1 + int32(uint32((eQ-1)&eR*eR)>>24) - 5
bu:
	eS = 1
	be = c3 - V
	aO = c3
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c0) <= uint32(aO) {
		goto bw
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if int32(1)<<(uint(eT)%32)&9728 != 0 {
		goto bx
	}
	eU = 0
by:
	if eU == 0 {
		goto bz
	}
	eW = 0
	m.StepsLeft = b - 1
	jI = Fn8645(m, aO, 19)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 0 {
		bL = aN
		aj = eW
		goto aw
	}
	m.StepsLeft = b - 1
	bf = Fn5524(m, aN+1)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if bf == 0 {
		bL = aN
		aj = eW
		goto aw
	}
	if be != 0 {
		goto bA
	}
bB:
	bg = be + bf
	c4 = aO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = c4 + 1
	if uint32(bK) < uint32(c0) {
		goto bC
	}
	jL = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(jL)
	bL = bg - bf
	aj = bf
aw:
	if V == aj {
		S = V
		c6 = bL
		bM = aj
		bN = eS
		goto ay
	}
	eY = 0
	if aj == eY {
		goto az
	}
	S = aj
	c6 = bL
	bM = aj
	bN = eY
ay:
	if uint32(l5) <= 30 {
		goto bD
	}
bE:
	bO = l5
bF:
	if uint32(bO) <= 42 {
		goto bG
	}
	c7 = 0
bH:
	if c7 == 0 {
		goto bI
	}
	if l4 != 0 {
		goto bJ
	}
	eZ = 1
bK:
	e0 = 40
	e1 = l1 + e0
	e2 = 32
	e3 = l1 + e2
	c8 = c + e0
	c9 = c + e2
	da = c + 76
	e4 = 68
	db = l1 + e4
	e5 = 12
	bP = l1 + e5
	L = c + e5
	G = c + e4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	e = S + c6
	e6 = eZ
	e7 = 23967712
	e8 = c7
	e9 = bO
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = e6
	fa = 0
	F = e7
	bQ = e8
	bR = e9
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch g - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	case 4:
		goto bQ
	case 5:
		goto bR
	case 6:
		goto bS
	case 7:
		goto bT
	case 8:
		goto bU
	case 9:
		goto bV
	case 10, 11:
		goto bW
	case 12:
		goto bX
	case 13:
		goto bY
	case 14:
		goto bZ
	case 15:
		goto b0
	case 16:
		goto b1
	case 17:
		goto b2
	case 18:
		goto b3
	case 19:
		goto b4
	case 20:
		goto b5
	default:
	}
aA:
	i = 1
c:
	if bN != 0 {
		bb = i
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bM
	bb = i
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return bb
az:
	bb = 2
	goto q
br:
	jo = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	cX = Fn4906(m, jo, 88)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if cX == 0 {
		goto az
	}
	jq = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(cX)+84)) = jq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	K = l2 + l3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	af = l2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) <= uint32(af) {
		goto K
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if 32 < ex {
		goto K
	}
	if ex < 0 {
		goto b6
	}
	eD = af + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eD
	af = eD
	goto aB
a:
	m.StepsLeft = b
	return 0
K:
	if l2 != af {
		goto b7
	}
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bG) <= uint32(eF) {
		goto b8
	}
	eG = d + 28
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = 1
	aL = eI
	z = eH - eI
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = z + 1
	if uint32(eJ) <= uint32(eF) {
		goto ca
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ah = eK & 255
	if 0 <= eK {
		ai = ah
		aM = z
		goto r
	}
	if ah&224 == 192 {
		goto cb
	}
	if ah&240 == 224 {
		goto cc
	}
	if ah&248 == 240 {
		goto cd
	}
	eM = 1
	if base.B2i32(3 < aL) == 0 {
		aL = aL + eM
		z = z - eM
		goto b9
	}
	ai = 2097151
	aM = eH - 4
r:
	*(*int32)(unsafe.Add(a, uint32(eG))) = aM
	if base.B2i32(ai == 2097151)|base.B2i32(uint32(ai) < 33) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bG
b8:
	if bG != K {
		goto ce
	}
	eO = K
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = cX
	V = eP
	aN = eO - eP
	goto bs
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	goto K
b6:
	ey = d + 12
	t = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	ag = ez & 255
	if 0 <= ez {
		goto ch
	}
	if ag&224 == 192 {
		goto ci
	}
	if ag&240 == 224 {
		goto cj
	}
	if ag&248 == 240 {
		goto ck
	}
	bF = t + 1
L:
	bd = bF
	aK = 2097151
z:
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd
	if base.B2i32(32 <= uint32(aK))&base.B2i32(aK != 2097151) != 0 {
		goto cg
	}
	jy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = jy
	goto aB
ch:
	jr = base.B2i32(K-t <= 0)
	if K-t <= 0 {
		goto cl
	}
	eA = t + 1
cm:
	if K-t <= 0 {
		goto cn
	}
	eB = ag
co:
	bd = eA
	aK = eB
	goto z
cl:
	eA = K
	goto cm
cn:
	eB = 2097151
	goto co
ci:
	if K-t < 2 {
		bF = K
		goto L
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bd = t + 2
	aK = ag<<6&1984 | js&127
	goto z
cj:
	if K-t < 3 {
		bF = K
		goto L
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eC = 127
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	bd = t + 3
	aK = jt&eC | (ag<<12&61440 | ju&eC<<6)
	goto z
ck:
	if K-t < 4 {
		bF = K
		goto L
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	cY = 127
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bd = t + 4
	aK = jv&cY | (ag<<18&1835008 | jw&cY<<12 | jx&cY<<6)
	goto z
b7:
	m.StepsLeft = b - 1
	eE = Fn8645(m, l2, 19)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if eE != 0 {
		bb = eE
		goto q
	}
	goto aC
A:
	ai = 2097151
	aM = bH
	goto r
ca:
	bH = z + 1
	goto A
cb:
	if aL < 2 {
		bH = z
		goto A
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	ai = ah<<6&1984 | jA&127
	aM = z
	goto r
cc:
	if aL < 3 {
		bH = z
		goto A
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	eL = 127
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	ai = jB&eL | (ah<<12&61440 | jC&eL<<6)
	aM = z
	goto r
cd:
	if aL < 4 {
		bH = z
		goto A
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	cZ = 127
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	ai = jD&cZ | (ah<<18&1835008 | jE&cZ<<12 | jF&cZ<<6)
	aM = z
	goto r
ce:
	m.StepsLeft = b - 1
	eN = Fn8645(m, bG, 19)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if eN != 0 {
		bb = eN
		goto q
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eO = jH
	goto cf
bw:
	S = V
	c6 = aN
	bM = V
	bN = eS
	goto ay
bx:
	eU = base.B2i32(uint32(eT) <= 13)
	goto by
bz:
	eV = 1
	be = be + eV
	aO = aO + eV
	goto bv
bA:
	base.MemoryCopy(m, bf, V, be)
	goto bB
bC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if int32(1)<<(uint(c5)%32)&9728 != 0 {
		goto cp
	}
	eX = 0
cq:
	if eX != 0 {
		c4 = bK
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(c5)
	bg = bg + 1
	c4 = bK
	goto ax
cp:
	eX = base.B2i32(uint32(c5) <= 13)
	goto cq
bI:
	i = 9
	goto c
bD:
	if int32(1)<<(uint(l5)%32)&1174405127 != 0 {
		bO = 27
		goto bF
	}
	goto bE
bG:
	c7 = bO*24 + 21821392
	goto bH
bJ:
	eZ = l4
	goto bK
cr:
	i = 12
	goto c
i:
	goto cr
aD:
	if l4 == 0 {
		g = 3
		goto b
	}
	goto i
h:
	i = 2
	goto c
d:
	i = 0
	goto c
bO:
	if l1 == 0 {
		goto cs
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if qM == 1 {
		goto ct
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if qU == 7 {
		goto cu
	}
	jg = 6
cv:
	g = jg
	goto b
bP:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bD < 2 {
		goto M
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if qI != 47 {
		goto M
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if qJ != 47 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD + 2
	g = 9
	goto b
bQ:
	jb = 18
	er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(er) {
		g = jb
		goto b
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if qH != 47 {
		g = jb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = er + 1
	g = 10
	goto b
bR:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iZ = Fn8660(m, l1, c, qe)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if iZ != 0 {
		i = iZ
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-cS <= 0 {
		goto N
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if i0 == 47 {
		goto cw
	}
	if i0 != 92 {
		goto N
	}
	qg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qg == 1 {
		goto N
	}
	i1 = cS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i1
	m.StepsLeft = b - 1
	i2 = Fn8645(m, i1, 22)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if i2 == 0 {
		g = 7
		goto b
	}
	i = i2
	goto c
bS:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bC <= 0 {
		goto O
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p2 != 1 {
		goto cx
	}
	if eo != 47 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	g = 10
	goto b
bT:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e-bB < 2 {
		goto P
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if pZ != 47 {
		goto P
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+1)))
	if p0 != 47 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB + 2
	g = 9
	goto b
bU:
	iP = 10
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(en) {
		g = iP
		goto b
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if base.B2i32(iQ != 92)&base.B2i32(iQ != 47) != 0 {
		g = iP
		goto b
	}
	m.StepsLeft = b - 1
	iR = Fn8645(m, en, 20)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if iR != 0 {
		i = iR
		goto c
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pY + 1
	g = 9
	goto b
bV:
	iF = 0
	iG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = iG
	O = iF
	Q = iG
	ba = iF
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(Q) {
		goto s
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cQ != 92 {
		goto cz
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pV != 1 {
		goto s
	}
	aG = N
	aH = O
	aI = Q
	aJ = ba
n:
	iM = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM
	N = aG
	O = aH
	Q = iM
	ba = aJ
	goto cy
Q:
	m.StepsLeft = b - 1
	iE = Fn8645(m, aC, 24)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if iE != 0 {
		i = iE
		goto c
	}
	goto i
bW:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l4 != 0 {
		goto cA
	}
cB:
	J = base.B2i32(cL == 1)
	p = aC
	cM = fa
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(p) {
		goto R
	}
	ix = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aD - 88 {
	case 0:
		goto aE
	case 1, 2:
		goto aF
	case 3:
		cN = J
		cO = p
		cP = ix
		goto S
	case 4:
		goto cD
	case 5:
		goto cE
	default:
	}
	switch aD - 35 {
	case 0:
		goto R
	case 1:
		goto aF
	case 2:
		goto cF
	default:
	}
	if aD == 58 {
		goto cG
	}
	if aD == 120 {
		goto aE
	}
	if base.B2i32(aD == 47)|base.B2i32(aD == 63) != 0 {
		goto R
	}
aF:
	if base.I32_extend8_s(aD) < 0 {
		goto cH
	}
	iy = J
cI:
	aE = iy
	aF = p
o:
	cN = aE
	cO = aF
	cP = cM
S:
	iC = cO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iC
	J = cN
	p = iC
	cM = cP
	goto cC
p:
	if l4 == 0 {
		g = 17
		goto b
	}
	goto d
bX:
	il = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cI = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cI + il
	pw = base.B2i32(uint32(e) <= uint32(aB))
	if uint32(e) <= uint32(aB) {
		goto cK
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 9 < uint32((im-48)&255) {
		cJ = im
		goto aG
	}
	in = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB + in
	cI = cI + in
	goto cJ
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	h8 = Fn8657(m, 23967824, c, o3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if h8 != 0 {
		i = h8
		goto c
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn8639(m, L, o5)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(cD) {
		ee = 0
		goto aH
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ed != 47 {
		goto cL
	}
	ia = cD
cM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ia + 1
	g = 15
	F = 23967824
	goto b
bZ:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(cA) {
		goto aI
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if hW != 47 {
		goto cN
	}
	hY = cA
cO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hY + 1
	g = 16
	goto b
b0:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = base.B2i32(oA == 1)
	s = Y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(s) {
		goto B
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch a4 - 35 {
	case 0:
		goto B
	case 1:
		goto aJ
	case 2:
		goto cP
	default:
	}
	switch a4 - 88 {
	case 0:
		goto aK
	case 1, 2, 3:
		goto aJ
	case 4:
		goto B
	default:
	}
	if a4 == 120 {
		goto aK
	}
	if base.B2i32(a4 == 47)|base.B2i32(a4 == 63) != 0 {
		goto B
	}
aJ:
	hF = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hF
	if base.I32_extend8_s(a4) < 0 {
		goto cQ
	}
	hG = P
cR:
	P = hG
	s = hF
	goto T
b1:
	hA = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hB = base.B2i32(uint32(e) <= uint32(aA))
	if hB == hA {
		goto cS
	}
	a3 = hA
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ou != 1 {
		goto cU
	}
	if l4 != 0 {
		goto aL
	}
	if a3 != 35 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = 21
	goto b
b2:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b2
	md = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = md
	D = b2
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(D) {
		goto aM
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[105]))))
	if me == 0 {
		at = U
		goto j
	}
	if ar != 37 {
		goto cX
	}
	if e-D < 3 {
		goto t
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[106]))))
	if mf == 255 {
		goto t
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[106]))))
	if mg == 255 {
		goto t
	}
	if base.B2i32(gn != 50)|base.B2i32(gp|32 != 101) != 0 {
		goto U
	}
	mh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == mh {
		goto V
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if gq == 47 {
		goto V
	}
	if gq != 92 {
		goto U
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mi == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	gv = d + 24
	bu = 0
	b3 = d + 28
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	H = dB
	b4 = 3
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(H) {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aV != 92 {
		goto cZ
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mq != 1 {
		goto C
	}
c0:
	if base.B2i32(l4 == bu)&(base.B2i32(aV == 63)|base.B2i32(aV == 35)) != 0 {
		goto C
	}
	if aV != 46 {
		goto c1
	}
	gw = H
c2:
	gx = 1
	H = gw + gx
	b4 = b4 - gx
	goto cY
b3:
	lE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(lE)
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = b0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(aa) {
		goto c3
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if base.B2i32(dz != 63)&base.B2i32(dz != 35) == 0 {
		goto c4
	}
	gd = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aq = ge & 255
	if 0 <= ge {
		goto c5
	}
	if aq&224 == 192 {
		goto c6
	}
	if aq&240 == 224 {
		goto c7
	}
	if aq&248 == 240 {
		goto c8
	}
	b1 = x + 1
X:
	bs = b1
	n = 2097151
D:
	*(*int32)(unsafe.Add(a, uint32(gd))) = bs
	if uint32(n-160) <= 2096991 {
		goto c9
	}
	gi = 255
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&gi)+uint32(_consts[107]))))
	gj = base.B2i32(lZ != gi)
da:
	gk = gj
db:
	l6 = base.B2i32(n != 37)
	if l6&base.B2i32(gk == 0) != 0 {
		goto Y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 37 {
		aa = bt
		goto W
	}
	if e-bt < 2 {
		goto Y
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+uint32(_consts[106]))))
	if l8 == 255 {
		goto Y
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+uint32(_consts[106]))))
	if ma != 255 {
		aa = bt
		goto W
	}
Y:
	m.StepsLeft = b - 1
	gl = Fn8645(m, aa, 19)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if gl != 0 {
		i = gl
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = mc
	goto W
b4:
	if bR == 27 {
		goto dc
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kC != 1 {
		goto dd
	}
de:
	al = 21822040
	dm = 27
aN:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = aT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(r) {
		goto aO
	}
	if l4 == 0 {
		goto df
	}
dg:
	fy = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	am = fz & 255
	if 0 <= fz {
		goto dh
	}
	if am&224 == 192 {
		goto di
	}
	if am&240 == 224 {
		goto dj
	}
	if am&248 == 240 {
		goto dk
	}
	bU = v + 1
aa:
	bn = bU
	l = 2097151
E:
	*(*int32)(unsafe.Add(a, uint32(fy))) = bn
	if uint32(l-160) <= 2096991 {
		goto dl
	}
	fD = 255
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l&fD)+uint32(_consts[107]))))
	fE = base.B2i32(kM != fD)
dm:
	fF = fE
dn:
	kN = base.B2i32(l != 37)
	if kN&base.B2i32(fF == 0) != 0 {
		goto ab
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 37 {
		r = bo
		goto Z
	}
	if e-bo < 2 {
		goto ab
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[106]))))
	if kP == 255 {
		goto ab
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[106]))))
	if kR != 255 {
		r = bo
		goto Z
	}
ab:
	m.StepsLeft = b - 1
	fG = Fn8645(m, r, 19)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fG != 0 {
		i = fG
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = kT
	goto Z
b5:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = fo
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) < uint32(e) {
		goto do
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	kA = Fn8648(m, fo, aS, da, kz, 23967296, 2, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	i = kA
	goto c
aP:
	bh = dd + 1
	bi = dd + (1 - S)
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	fb = base.B2i32(uint32(e) <= uint32(bh))
	if fb == 0 {
		goto dq
	}
dr:
	if l4 == 0 {
		goto ds
	}
	if base.B2i32(fb == 0)|base.B2i32(l4 != 1) != 0 {
		goto i
	}
dt:
	aP = 0
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 96 {
		goto dv
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[108])))
	if bi == jQ {
		goto dw
	}
dx:
	aP = aP + 16
	goto du
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(dc) {
		goto aD
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	jO = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[109])))
	if jO == 255 {
		goto aD
	}
	dd = dc
	goto aP
bN:
	jM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dd = jM
	goto aP
dy:
	fn = 1
	bh = bh + fn
	bi = bi + fn
	goto dp
dq:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	fc = 2
	jP = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(fc)%32))+uint32(_consts[110])))
	if base.B2i32(jP != 255)|base.B2i32(uint32(bS-45) < uint32(fc))|base.B2i32(bS == 43) != 0 {
		goto dy
	}
	if bS == 58 {
		goto dt
	}
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	g = 3
	goto b
dz:
	if l4 == 0 {
		goto dA
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = 1
	bj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if base.B2i32(fd != fe) != base.B2i32(bj != fe) {
		goto d
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if jX != 0 {
		goto aQ
	}
	jY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if jY != 0 {
		goto aQ
	}
	if bj != 7 {
		goto aR
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if jZ != 0 {
		goto d
	}
aR:
	if fd != 7 {
		bk = bj
		goto aS
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if j0 == 5 {
		goto d
	}
	bk = bj
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	j3 = Fn8646(m, c, j1, j2-S)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if j3 != 0 {
		goto h
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn4915(m, c, j5, S, j6-S)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = de + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	if l4 != 0 {
		goto dB
	}
	if bk != 1 {
		goto dC
	}
	if uint32(e) <= uint32(aR) {
		goto aT
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ki != 47 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de + 2
	g = 5
	F = R
	goto b
aU:
	goto dz
dv:
	R = 23967728
	goto aU
dw:
	jR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	aQ = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != bi {
		goto dE
	}
dF:
	if uint32(bi) <= uint32(aQ) {
		R = aP + 23967744
		goto aU
	}
	goto dx
dE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR+aQ))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[112]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S+aQ))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[112]))))
	if jT == jV {
		aQ = aQ + 1
		goto dD
	}
	goto dF
dA:
	jW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bk = jW
	goto aS
aQ:
	if bj == 7 {
		goto d
	}
	goto aR
dB:
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if j8 != 1 {
		goto d
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if j9 != ka {
		goto d
	}
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(ff)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ff)
	goto d
dC:
	if bk == 7 {
		goto dG
	}
	if l1 == 0 {
		goto ad
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fh != ke {
		goto ad
	}
	fi = 4
	if fh != 1 {
		g = fi
		F = R
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if df != kf {
		goto ad
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	kh = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = 0
	if df == dg {
		dk = dg
		goto aV
	}
	dh = kg
	di = kh
	fj = df
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if fk == fl {
		goto dI
	}
	dk = fk - fl
aV:
	if dk == 0 {
		g = fi
		F = R
		goto b
	}
ad:
	g = 8
	F = R
	goto b
dG:
	if e-aR < 2 {
		goto aW
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if kb != 47 {
		goto aW
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
	if kc == 47 {
		g = 14
		F = R
		goto b
	}
aW:
	m.StepsLeft = b - 1
	fg = Fn8645(m, aR, 20)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if fg == 0 {
		g = 14
		F = R
		goto b
	}
	i = fg
	goto c
dI:
	dj = 1
	fm = fj - dj
	if fm != 0 {
		dh = dh + dj
		di = di + dj
		fj = fm
		goto dH
	}
	dk = dg
	goto aV
aT:
	m.StepsLeft = b - 1
	Fn8638(m, c)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	g = 19
	F = R
	goto b
do:
	fp = d + 8
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	ak = fq & 255
	if 0 <= fq {
		goto dJ
	}
	if ak&224 == 192 {
		goto dK
	}
	if ak&240 == 224 {
		goto dL
	}
	if ak&248 == 240 {
		goto dM
	}
	bT = u + 1
ae:
	bl = bT
	k = 2097151
F:
	*(*int32)(unsafe.Add(a, uint32(fp))) = bl
	if uint32(k-160) <= 2096991 {
		goto dN
	}
	fu = 255
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(k&fu)+uint32(_consts[107]))))
	fv = base.B2i32(kr != fu)
dO:
	fw = fv
dP:
	ks = base.B2i32(k != 37)
	if ks&base.B2i32(fw == 0) != 0 {
		goto af
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 37 {
		aS = bm
		goto ac
	}
	if e-bm < 2 {
		goto af
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+uint32(_consts[106]))))
	if ku == 255 {
		goto af
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[106]))))
	if kw != 255 {
		aS = bm
		goto ac
	}
af:
	m.StepsLeft = b - 1
	fx = Fn8645(m, aS, 19)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if fx != 0 {
		i = fx
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = ky
	goto ac
dJ:
	kk = base.B2i32(e-u <= 0)
	if e-u <= 0 {
		goto dQ
	}
	fr = u + 1
dR:
	if e-u <= 0 {
		goto dS
	}
	fs = ak
dT:
	bl = fr
	k = fs
	goto F
dQ:
	fr = e
	goto dR
dS:
	fs = 2097151
	goto dT
dK:
	if e-u < 2 {
		bT = e
		goto ae
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = u + 2
	k = ak<<6&1984 | kl&127
	goto F
dL:
	if e-u < 3 {
		bT = e
		goto ae
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ft = 127
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bl = u + 3
	k = km&ft | (ak<<12&61440 | kn&ft<<6)
	goto F
dM:
	if e-u < 4 {
		bT = e
		goto ae
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	dl = 127
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	bl = u + 4
	k = ko&dl | (ak<<18&1835008 | kp&dl<<12 | kq&dl<<6)
	goto F
dN:
	A = 2
	if base.B2i32(k&2095104 == 55296)|base.B2i32(1114111 < uint32(k))|(base.B2i32(uint32(k-64976) < 32)|base.B2i32(uint32(k-65534) < uint32(A)))|(base.B2i32(uint32(k-131070) < uint32(A))|base.B2i32(uint32(k-196606) < uint32(A))|(base.B2i32(uint32(k-262142) < uint32(A))|base.B2i32(uint32(k-327678) < uint32(A))))|(base.B2i32(uint32(k-393214) < uint32(A))|base.B2i32(uint32(k-458750) < uint32(A))|(base.B2i32(uint32(k-524286) < uint32(A))|base.B2i32(uint32(k-589822) < uint32(A)))|(base.B2i32(uint32(k-655358) < uint32(A))|base.B2i32(uint32(k-720894) < uint32(A))|(base.B2i32(uint32(k-786430) < uint32(A))|base.B2i32(uint32(k-851966) < uint32(A)))))|(base.B2i32(uint32(k-917502) < uint32(A))|base.B2i32(uint32(k-983038) < uint32(A))|(base.B2i32(uint32(k-1048574) < uint32(A))|base.B2i32(uint32(k-1114110) < uint32(A)))) != 0 {
		fv = 0
		goto dO
	}
	fw = 1
	goto dP
dc:
	al = bQ
	dm = 27
	goto aN
dd:
	kD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if kD&-2 != 4 {
		al = bQ
		dm = bR
		goto aN
	}
	goto de
dU:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kU == 1 {
		goto dV
	}
	bV = 8
dW:
	kV = m.G0
	j = kV - 176
	m.G0 = j
	fH = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 16
	fI = 0
	if base.B2i32(int32(1)<<(uint(fH)%32)&1308622855 == fI)|base.B2i32(30 < uint32(fH)) == fI {
		goto dX
	}
	et = 0
	*(*int64)(unsafe.Add(a, uint32(j)+164)) = et
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = et
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = et
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = al
	kY = *(*int32)(unsafe.Add(a, uint32(j)+172))
	bW = aT
	fJ = kY
	bX = r - aT
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bW) < uint32(r) {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = fJ
	m.StepsLeft = b - 1
	fM = Fn8646(m, G, Z, bX+1)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if fM != 0 {
		T = fM
		goto f
	}
	fN = j + 144
	k2 = 37
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(k2)
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = aT
	fO = aT
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fO) < uint32(r) {
		goto d1
	}
	fX = 0
	lo = *(*int32)(unsafe.Add(a, uint32(al)))
	if lo != 8 {
		T = fX
		goto f
	}
	dv = j + 8
	fY = 0
	fZ = j + 144
	lp = *(*int32)(unsafe.Add(a, uint32(fZ)+24))
	if lp == fY {
		dx = fY
		goto aX
	}
	f0 = 3
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(fN) < uint32(dw+f0) {
		goto d2
	}
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	*(*uint8)(unsafe.Add(a, uint32(dw)+2)) = uint8(lq)
	lr = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(lr)
	ls = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ls + 3
	*(*int32)(unsafe.Add(a, uint32(fZ)+24)) = 0
	dx = f0
aX:
	if dx&255 == 0 {
		T = fX
		goto f
	}
d3:
	aU = j + 16
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aU) < uint32(lt) {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 16
aY:
	lD = *(*int32)(unsafe.Add(a, uint32(j)+172))
	fO = lD
	goto d0
aO:
	goto dU
df:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if kE == 35 {
		goto aO
	}
	goto dg
dh:
	kF = base.B2i32(e-v <= 0)
	if e-v <= 0 {
		goto d6
	}
	fA = v + 1
d7:
	if e-v <= 0 {
		goto d8
	}
	fB = am
d9:
	bn = fA
	l = fB
	goto E
d6:
	fA = e
	goto d7
d8:
	fB = 2097151
	goto d9
di:
	if e-v < 2 {
		bU = e
		goto aa
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 2
	l = am<<6&1984 | kG&127
	goto E
dj:
	if e-v < 3 {
		bU = e
		goto aa
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	fC = 127
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bn = v + 3
	l = kH&fC | (am<<12&61440 | kI&fC<<6)
	goto E
dk:
	if e-v < 4 {
		bU = e
		goto aa
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	dn = 127
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bn = v + 4
	l = kJ&dn | (am<<18&1835008 | kK&dn<<12 | kL&dn<<6)
	goto E
dl:
	B = 2
	if base.B2i32(l&2095104 == 55296)|base.B2i32(1114111 < uint32(l))|(base.B2i32(uint32(l-64976) < 32)|base.B2i32(uint32(l-65534) < uint32(B)))|(base.B2i32(uint32(l-131070) < uint32(B))|base.B2i32(uint32(l-196606) < uint32(B))|(base.B2i32(uint32(l-262142) < uint32(B))|base.B2i32(uint32(l-327678) < uint32(B))))|(base.B2i32(uint32(l-393214) < uint32(B))|base.B2i32(uint32(l-458750) < uint32(B))|(base.B2i32(uint32(l-524286) < uint32(B))|base.B2i32(uint32(l-589822) < uint32(B)))|(base.B2i32(uint32(l-655358) < uint32(B))|base.B2i32(uint32(l-720894) < uint32(B))|(base.B2i32(uint32(l-786430) < uint32(B))|base.B2i32(uint32(l-851966) < uint32(B)))))|(base.B2i32(uint32(l-917502) < uint32(B))|base.B2i32(uint32(l-983038) < uint32(B))|(base.B2i32(uint32(l-1048574) < uint32(B))|base.B2i32(uint32(l-1114110) < uint32(B)))) != 0 {
		fE = 0
		goto dm
	}
	fF = 1
	goto dn
dV:
	bV = 4
	goto dW
f:
	m.G0 = j + 176
	if T != 0 {
		i = T
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(f3) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f3 + 1
	g = 21
	bQ = al
	bR = dm
	goto b
dX:
	m.StepsLeft = b - 1
	kW = Fn8648(m, aT, r, G, Z, 23967296, bV, 0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	T = kW
	goto f
dZ:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+uint32(_consts[115]))))
	if bV&k0 != 0 {
		goto ea
	}
	fK = bX
eb:
	fL = bW + 1
	bW = fL
	fJ = fL
	bX = fK
	goto dY
ea:
	fK = bX + 2
	goto eb
d1:
	fP = j + 172
	w = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	an = fQ & 255
	if 0 <= fQ {
		goto ec
	}
	if an&224 == 192 {
		goto ed
	}
	if an&240 == 224 {
		goto ee
	}
	if an&248 == 240 {
		goto ef
	}
	bY = w + 1
ag:
	bp = bY
	ao = 2097151
G:
	*(*int32)(unsafe.Add(a, uint32(fP))) = bp
	if 1114111 < uint32(ao) {
		goto aY
	}
	la = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	lb = m.T0[la].(func(*base.Module, int32, int32, int32, int32) int32)(m, j+144, j+8, fN, ao)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if 0 <= lb {
		goto d3
	}
	dp = 2
	bc = base.I64_extend_i32_u(ao)
	bq = j + 16
	br = 128
	if base.B2i32(bc == 0) == 0 {
		goto eg
	}
	ld = 48
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(ld)
	fW = 1
eh:
	m.StepsLeft = b - 1
	lh = Fn4913(m, G, Z, 8974880, 6)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		T = dp
		goto f
	}
	m.StepsLeft = b - 1
	lj = Fn4913(m, G, Z, bq, fW)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == 0 {
		T = dp
		goto f
	}
	ll = 16947
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(ll)
	m.StepsLeft = b - 1
	lm = Fn4913(m, G, Z, j+13, 3)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm != 0 {
		goto aY
	}
	T = dp
	goto f
ec:
	k3 = base.B2i32(r-w <= 0)
	if r-w <= 0 {
		goto ei
	}
	fR = w + 1
ej:
	if r-w <= 0 {
		goto ek
	}
	fS = an
el:
	bp = fR
	ao = fS
	goto G
ei:
	fR = r
	goto ej
ek:
	fS = 2097151
	goto el
ed:
	if r-w < 2 {
		bY = r
		goto ag
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bp = w + 2
	ao = an<<6&1984 | k4&127
	goto G
ee:
	if r-w < 3 {
		bY = r
		goto ag
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fT = 127
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bp = w + 3
	ao = k5&fT | (an<<12&61440 | k6&fT<<6)
	goto G
ef:
	if r-w < 4 {
		bY = r
		goto ag
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	do = 127
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	bp = w + 4
	ao = k7&do | (an<<18&1835008 | k8&do<<12 | k9&do<<6)
	goto G
aZ:
	if bc < 0 {
		goto em
	}
en:
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+dr))) = uint8(lf)
	if uint32(br) < uint32(ap) {
		goto eo
	}
	ds = ap
ep:
	ew = jk
	dt = fU - ds
	du = bq + ds - 1
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == 0 {
		fW = dr
		goto eh
	}
	jl = 10
	jm = base.I64_div_u_s(ew, jl)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ew-jm*jl))+uint32(_consts[116]))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(lg)
	fV = 1
	ew = jm
	dt = dt + fV
	du = du - fV
	goto eq
er:
	ji = bc >> 63
	jj = bc ^ ji - ji
	if uint32(ap) <= uint32(br) {
		goto es
	}
	ev = jj
	dq = br
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == dq {
		goto eu
	}
	qX = base.I64_div_u_s(ev, int64(10))
	ev = qX
	dq = dq + 1
	goto et
eg:
	fU = base.I32_wrap_i64(int64(uint64(bc) >> 63))
	eu = bc
	ap = fU
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu == 0 {
		goto er
	}
	qW = base.I64_div_s(eu, int64(10))
	eu = qW
	ap = ap + 1
	goto ev
es:
	jk = jj
	dr = ap
	goto aZ
eu:
	jk = ev
	dr = br
	goto aZ
em:
	le = 45
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(le)
	goto en
eo:
	ds = br
	goto ep
d2:
	dx = 254
	goto aX
ah:
	aU = dy + 1
	goto d4
d5:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(bZ != 32)|1 == 0 {
		goto ew
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[115]))))
	if bV&lw != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	lB = Fn4914(m, G, Z, bZ)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB != 0 {
		dy = aU
		goto ah
	}
ey:
	T = 2
	goto f
ew:
	m.StepsLeft = b - 1
	lu = Fn4914(m, G, Z, 43)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu == 0 {
		goto ey
	}
	dy = aU + 1
	goto ah
ex:
	f1 = 2
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ<<(uint(f1)%32))+uint32(_consts[117])))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ly)
	m.StepsLeft = b - 1
	lz = Fn4913(m, G, Z, j+13, 3)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz == 0 {
		T = f1
		goto f
	}
	dy = aU
	goto ah
c3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f4
	f5 = d + 12
	lF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f6 = Fn8648(m, b0, aa, f5, lF, 23967296, 1, f4)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if f6 != 0 {
		i = f6
		goto c
	}
	m.StepsLeft = b - 1
	lH = Fn8649(m, c, f5)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	i = lH
	goto c
c4:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f7
	f8 = d + 12
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	f9 = Fn8648(m, b0, aa, f8, lJ, 23967296, 1, f7)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if f9 != 0 {
		i = f9
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ga) <= uint32(b0) {
		goto a0
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ga-1))))
	if lL != 32 {
		goto a0
	}
	lM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lM - 1
	lN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	lO = Fn4913(m, f8, lN, 8993437, 3)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		goto h
	}
a0:
	m.StepsLeft = b - 1
	gb = Fn8649(m, c, d+12)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if gb != 0 {
		i = gb
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lR + 1
	if dz == 35 {
		goto ez
	}
	gc = 20
eA:
	g = gc
	goto b
ez:
	gc = 21
	goto eA
c5:
	lS = base.B2i32(e-x <= 0)
	if e-x <= 0 {
		goto eB
	}
	gf = x + 1
eC:
	if e-x <= 0 {
		goto eD
	}
	gg = aq
eE:
	bs = gf
	n = gg
	goto D
eB:
	gf = e
	goto eC
eD:
	gg = 2097151
	goto eE
c6:
	if e-x < 2 {
		b1 = e
		goto X
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bs = x + 2
	n = aq<<6&1984 | lT&127
	goto D
c7:
	if e-x < 3 {
		b1 = e
		goto X
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	gh = 127
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bs = x + 3
	n = lU&gh | (aq<<12&61440 | lV&gh<<6)
	goto D
c8:
	if e-x < 4 {
		b1 = e
		goto X
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	dA = 127
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	bs = x + 4
	n = lW&dA | (aq<<18&1835008 | lX&dA<<12 | lY&dA<<6)
	goto D
c9:
	C = 2
	if base.B2i32(n&2095104 == 55296)|base.B2i32(1114111 < uint32(n))|(base.B2i32(uint32(n-64976) < 32)|base.B2i32(uint32(n-65534) < uint32(C)))|(base.B2i32(uint32(n-131070) < uint32(C))|base.B2i32(uint32(n-196606) < uint32(C))|(base.B2i32(uint32(n-262142) < uint32(C))|base.B2i32(uint32(n-327678) < uint32(C))))|(base.B2i32(uint32(n-393214) < uint32(C))|base.B2i32(uint32(n-458750) < uint32(C))|(base.B2i32(uint32(n-524286) < uint32(C))|base.B2i32(uint32(n-589822) < uint32(C)))|(base.B2i32(uint32(n-655358) < uint32(C))|base.B2i32(uint32(n-720894) < uint32(C))|(base.B2i32(uint32(n-786430) < uint32(C))|base.B2i32(uint32(n-851966) < uint32(C)))))|(base.B2i32(uint32(n-917502) < uint32(C))|base.B2i32(uint32(n-983038) < uint32(C))|(base.B2i32(uint32(n-1048574) < uint32(C))|base.B2i32(uint32(n-1114110) < uint32(C)))) != 0 {
		gj = 0
		goto da
	}
	gk = 1
	goto db
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	if az == 0 {
		goto h
	}
	if uint32(e) <= uint32(az) {
		goto d
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if hz != 35 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	g = 21
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	dG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(dH) < uint32(dG) {
		goto eG
	}
eH:
	gE = 0
	dI = base.B2i32(l4 == gE)
	mI = m.G0
	f = mI - 1040
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+1024)) = dG
	dJ = f + 1024
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if b9 == gE {
		goto eI
	}
	if uint32(dJ) < uint32(f+b9+2) {
		goto eJ
	}
	ca = f
	dL = b9
	gG = dJ
eK:
	if dL != 0 {
		goto eL
	}
eM:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	gH = ca
	gI = gG
	dM = ca + mM
eN:
	mN = 47
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(mN)
	gJ = dM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = gJ
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = gJ
	mO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	h = gH
	I = mP
	q = gI
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(I) {
		goto a3
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cb = base.I32_extend8_s(ab)
	if cb < 0 {
		goto eO
	}
	if ab != 92 {
		goto eP
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nb == 1 {
		goto a4
	}
	m.StepsLeft = b - 1
	nc = Fn8645(m, I, 22)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc != 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	ne = 47
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(ne)
	ci = gW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = ci
	gX = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if uint32(ci) < uint32(q) {
		hi = h
		bx = ci
		cu = gX
		hj = q
		goto a5
	}
	cj = ci - h
	dR = cj << 1
	if h == f {
		goto eQ
	}
	m.StepsLeft = b - 1
	gY = Fn5525(m, h, dR)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if gY != 0 {
		aZ = gY
		goto ai
	}
	m.StepsLeft = b - 1
	nh = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
e:
	cx = 0
aj:
	m.G0 = f + 1040
	az = cx
	goto a1
eR:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	mE = Fn8650(m, c, gD, D-gD)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U + 1
	az = D
	goto a1
aM:
	goto eR
j:
	mD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gC = mD + 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gC
	U = at
	D = gC
	goto cW
eS:
	if base.B2i32(l4 == 0)&(base.B2i32(ar == 63)|base.B2i32(ar == 35)) != 0 {
		goto aM
	}
	if ar != 46 {
		goto eT
	}
	mo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == mo {
		goto a6
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	if gu == 47 {
		goto a6
	}
	if gu != 92 {
		at = U
		goto j
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mp == 1 {
		at = U
		goto j
	}
a6:
	goto V
cX:
	if ar != 47 {
		goto eS
	}
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D + gm
	at = U + gm
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D + 2
	at = U
	goto j
eT:
	if ar != 92 {
		goto t
	}
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mj == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	mk = Fn8645(m, D, 22)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if mk != 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	mm = Fn8650(m, c, gr, D-gr)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	if mm != 0 {
		goto h
	}
	gs = 1
	gt = D + gs
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gt
	at = U + gs
	goto j
l:
	if as != 0 {
		goto h
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	at = mC
	goto j
eU:
	if uint32(0-b4) < 4294967294 {
		as = bu
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(gv)))
	if uint32(dC) < uint32(dB) {
		goto eV
	}
eW:
	if b4 == 1 {
		goto eX
	}
eY:
	if uint32(e) <= uint32(H) {
		goto eZ
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dF != 35 {
		goto e0
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(b3))) = H - 1
	b8 = H
a7:
	*(*int32)(unsafe.Add(a, uint32(gv))) = b8
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b8
	as = 0
	goto l
C:
	goto eU
cZ:
	if aV != 47 {
		goto c0
	}
	goto C
c1:
	if base.B2i32(aV != 37)|base.B2i32(uint32(e) < uint32(H+3)) != 0 {
		as = bu
		goto l
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if mr != 50 {
		as = bu
		goto l
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if ms|32 != 101 {
		as = bu
		goto l
	}
	gw = H + 2
	goto c2
eV:
	m.StepsLeft = b - 1
	gy = Fn8650(m, c, dC, dC^-1+dB)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if gy != 0 {
		as = gy
		goto l
	}
	goto eW
eX:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(mu != 7)|base.B2i32(dD != 1) == 0 {
		goto e2
	}
	if dD == 0 {
		goto ak
	}
	dE = dD
a8:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b5 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dE - 1
	my = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b6 = b5 + my
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b6) <= uint32(b5) {
		gA = b6
		goto e4
	}
	b7 = b6 - 1
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mz != 47 {
		b6 = b7
		goto e3
	}
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(mA)
	gA = b7
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gA - b5
ak:
	goto eY
a9:
	dE = 1
	goto a8
e2:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(mv) < 3 {
		goto a9
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+1)))
	if 25 < uint32((mw&223-65)&255) {
		goto a9
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+2)))
	if mx != 58 {
		dE = 1
		goto a8
	}
	goto ak
eZ:
	*(*int32)(unsafe.Add(a, uint32(b3))) = e - 1
	b8 = e
	goto a7
ba:
	*(*int32)(unsafe.Add(a, uint32(b3))) = H
	b8 = H + 1
	goto a7
e5:
	m.StepsLeft = b - 1
	gB = Fn8645(m, H, 22)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if gB != 0 {
		as = gB
		goto l
	}
	goto ba
e0:
	if dF == 92 {
		goto e5
	}
	if dF != 63 {
		goto ba
	}
	goto e1
eG:
	m.StepsLeft = b - 1
	mG = Fn8650(m, c, dH, dH^-1+dG)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG != 0 {
		goto h
	}
	goto eH
eI:
	gH = f
	gI = dJ
	dM = f
	goto eN
eJ:
	gF = b9 + 1024
	m.StepsLeft = b - 1
	dK = Fn5524(m, gF)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if dK == 0 {
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ca = dK
	dL = mK
	gG = dK + gF
	goto eK
eL:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ca, mL, dL)
	goto eM
bb:
	cw = I
	a2 = ht
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if uint32(cw) < uint32(hv) {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = a2
	h = hs
	I = hv
	q = hu
	goto a2
al:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = a1 + (m1 - h)
	hr = a1 + cd
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hr
	hs = a1
	ht = hr
	hu = a1 + dP
	goto bb
m:
	*(*int32)(unsafe.Add(a, uint32(f)+1024)) = ad
	h = ax
	I = ad
	q = ay
	goto a2
g:
	om = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	ax = W
	ad = om + 1
	ay = X
	goto m
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if hq != 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oi != 7 {
		goto u
	}
	switch by - cv - 2 {
	case 0:
		goto bd
	case 1:
		goto e8
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = by
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = hq + 1
	W = ho
	X = hp
	goto g
am:
	hm = a0 + (gU - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = hm
	hn = cg + a0
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hn
	ho = a0
	by = hn
	cv = hm
	hp = a0 + dQ
	goto bc
be:
	hl = 0
	if d2 == f {
		cx = hl
		goto aj
	}
	m.StepsLeft = b - 1
	og = Fn5527(m, d2)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	cx = hl
	goto aj
k:
	d2 = h
	goto be
a5:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if hk != 0 {
		goto v
	}
	oc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oc != 7 {
		goto v
	}
	switch bx - cu - 2 {
	case 0:
		goto bf
	case 1:
		goto e9
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+1036)) = hk + 1
	W = hi
	X = hj
	goto g
ai:
	hg = aZ + (gX - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = hg
	hh = cj + aZ
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = hh
	hi = aZ
	bx = hh
	cu = hg
	hj = aZ + dR
	goto a5
bg:
	n4 = 37
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(n4)
	hf = ab << 2
	n5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[117])))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+1)) = uint8(n6)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = bw + 3
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[117])))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2)) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	m.StepsLeft = b - 1
	oa = Fn8645(m, n9, 19)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if oa == 0 {
		W = hc
		X = he
		goto g
	}
	d2 = hd
	goto be
an:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aw + (nk - h)
	hc = aw
	hd = aw
	bw = aw + cl
	he = aw + dT
	goto bg
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aY + (nu - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aY + cn
	W = aY
	X = aY + dW
	goto g
bh:
	ax = h
	ad = hb + 1
	ay = q
	goto m
H:
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	nY = 37
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(nY)
	d0 = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = d0
	if uint32(d0) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cs = d0 - h
	d1 = cs << 1
	if h == f {
		goto fa
	}
	m.StepsLeft = b - 1
	ha = Fn5525(m, h, d1)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if ha != 0 {
		aX = ha
		goto ap
	}
	m.StepsLeft = b - 1
	n2 = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto e
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aW + (nK - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aW + cp
	W = aW
	X = aW + dY
	goto g
a3:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+1036))
	if g8 != 0 {
		goto w
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nP != 7 {
		goto w
	}
	switch cr - dZ - 2 {
	case 0:
		goto bi
	case 1:
		goto fb
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g8 + 1
	m.StepsLeft = b - 1
	nT = Fn8656(m, c, h, cr-h)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	if nT != 0 {
		goto k
	}
	if h != f {
		goto fc
	}
fd:
	nX = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	cx = nX
	goto aj
eO:
	gK = f + 1024
	y = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	au = gL & 255
	if 0 <= gL {
		goto fe
	}
	if au&224 == 192 {
		goto ff
	}
	if au&240 == 224 {
		goto fg
	}
	if au&248 == 240 {
		goto fh
	}
	cc = y + 1
ar:
	bv = cc
	o = 2097151
I:
	*(*int32)(unsafe.Add(a, uint32(gK))) = bv
	if uint32(o-160) <= 2096991 {
		goto fi
	}
	gP = 255
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(o&gP)+uint32(_consts[107]))))
	gQ = base.B2i32(mX != gP)
fj:
	gR = gQ
fk:
	if gR == 0 {
		goto fl
	}
fm:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	m0 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if uint32(dO+(m0-I)*3+1) < uint32(q) {
		goto fn
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cd = dO - h
	dP = cd << 1
	if h == f {
		goto fo
	}
	m.StepsLeft = b - 1
	gS = Fn5525(m, h, dP)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if gS != 0 {
		a1 = gS
		goto al
	}
	m.StepsLeft = b - 1
	m4 = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto e
fe:
	mQ = base.B2i32(e-y <= 0)
	if e-y <= 0 {
		goto fp
	}
	gM = y + 1
fq:
	if e-y <= 0 {
		goto fr
	}
	gN = au
fs:
	bv = gM
	o = gN
	goto I
fp:
	gM = e
	goto fq
fr:
	gN = 2097151
	goto fs
ff:
	if e-y < 2 {
		cc = e
		goto ar
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bv = y + 2
	o = au<<6&1984 | mR&127
	goto I
fg:
	if e-y < 3 {
		cc = e
		goto ar
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	gO = 127
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	bv = y + 3
	o = mS&gO | (au<<12&61440 | mT&gO<<6)
	goto I
fh:
	if e-y < 4 {
		cc = e
		goto ar
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	dN = 127
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	bv = y + 4
	o = mU&dN | (au<<18&1835008 | mV&dN<<12 | mW&dN<<6)
	goto I
fi:
	E = 2
	if base.B2i32(o&2095104 == 55296)|base.B2i32(1114111 < uint32(o))|(base.B2i32(uint32(o-64976) < 32)|base.B2i32(uint32(o-65534) < uint32(E)))|(base.B2i32(uint32(o-131070) < uint32(E))|base.B2i32(uint32(o-196606) < uint32(E))|(base.B2i32(uint32(o-262142) < uint32(E))|base.B2i32(uint32(o-327678) < uint32(E))))|(base.B2i32(uint32(o-393214) < uint32(E))|base.B2i32(uint32(o-458750) < uint32(E))|(base.B2i32(uint32(o-524286) < uint32(E))|base.B2i32(uint32(o-589822) < uint32(E)))|(base.B2i32(uint32(o-655358) < uint32(E))|base.B2i32(uint32(o-720894) < uint32(E))|(base.B2i32(uint32(o-786430) < uint32(E))|base.B2i32(uint32(o-851966) < uint32(E)))))|(base.B2i32(uint32(o-917502) < uint32(E))|base.B2i32(uint32(o-983038) < uint32(E))|(base.B2i32(uint32(o-1048574) < uint32(E))|base.B2i32(uint32(o-1114110) < uint32(E)))) != 0 {
		gQ = 0
		goto fj
	}
	gR = 1
	goto fk
fl:
	m.StepsLeft = b - 1
	mY = Fn8645(m, I, 19)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 0 {
		goto k
	}
	goto fm
fn:
	hs = h
	ht = dO
	hu = q
	goto bb
fo:
	m.StepsLeft = b - 1
	ce = Fn5524(m, dP)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if ce == 0 {
		goto e
	}
	if cd == 0 {
		a1 = ce
		goto al
	}
	base.MemoryCopy(m, ce, h, cd)
	a1 = ce
	goto al
a4:
	if dI&(base.B2i32(cb == 63)|base.B2i32(cb == 35)) != 0 {
		goto a3
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[115]))))
	if nj&16 != 0 {
		goto ft
	}
	if ab != 37 {
		goto fu
	}
	if e-I < 3 {
		goto bj
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[106]))))
	if nz == 255 {
		goto bj
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[106]))))
	if nA != 255 {
		goto fv
	}
bj:
	m.StepsLeft = b - 1
	nB = Fn8645(m, I, 19)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto k
	}
	goto H
eP:
	if ab != 47 {
		goto a4
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	m6 = 47
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(m6)
	cf = gT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = cf
	gU = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if uint32(cf) < uint32(q) {
		ho = h
		by = cf
		cv = gU
		hp = q
		goto bc
	}
	cg = cf - h
	dQ = cg << 1
	if h == f {
		goto fw
	}
	m.StepsLeft = b - 1
	gV = Fn5525(m, h, dQ)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if gV != 0 {
		a0 = gV
		goto am
	}
	m.StepsLeft = b - 1
	m9 = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto e
fw:
	m.StepsLeft = b - 1
	ch = Fn5524(m, dQ)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if ch == 0 {
		goto e
	}
	if cg == 0 {
		a0 = ch
		goto am
	}
	base.MemoryCopy(m, ch, h, cg)
	a0 = ch
	goto am
eQ:
	m.StepsLeft = b - 1
	ck = Fn5524(m, dR)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if ck == 0 {
		goto e
	}
	if cj == 0 {
		aZ = ck
		goto ai
	}
	base.MemoryCopy(m, ck, h, cj)
	aZ = ck
	goto ai
ft:
	dS = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	if uint32(dS+4) < uint32(q) {
		goto fx
	}
	nk = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cl = dS - h
	dT = cl << 1
	if h == f {
		goto fy
	}
	m.StepsLeft = b - 1
	gZ = Fn5525(m, h, dT)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if gZ != 0 {
		aw = gZ
		goto an
	}
	m.StepsLeft = b - 1
	nn = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto e
fx:
	hc = h
	hd = h
	bw = dS
	he = q
	goto bg
fy:
	m.StepsLeft = b - 1
	cm = Fn5524(m, dT)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if cm == 0 {
		goto e
	}
	if cl == 0 {
		aw = cm
		goto an
	}
	base.MemoryCopy(m, cm, h, cl)
	aw = cm
	goto an
fz:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[107]))))
	if nH == 255 {
		goto fA
	}
fB:
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(cb)
	dX = g6 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = dX
	if uint32(dX) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nK = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cp = dX - h
	dY = cp << 1
	if h == f {
		goto fC
	}
	m.StepsLeft = b - 1
	g7 = Fn5525(m, h, dY)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if g7 != 0 {
		aW = g7
		goto aq
	}
	m.StepsLeft = b - 1
	nN = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto e
fu:
	if ab != 46 {
		goto fz
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	np = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	if g0 == np {
		goto fD
	}
	dU = g0
fE:
	nt = 46
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(nt)
	dV = dU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = dV
	if uint32(dV) < uint32(q) {
		W = h
		X = q
		goto g
	}
	nu = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	cn = dV - h
	dW = cn << 1
	if h != f {
		goto fF
	}
	m.StepsLeft = b - 1
	co = Fn5524(m, dW)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if co == 0 {
		goto e
	}
	if cn == 0 {
		aY = co
		goto ao
	}
	base.MemoryCopy(m, co, h, cn)
	aY = co
	goto ao
fF:
	m.StepsLeft = b - 1
	g2 = Fn5525(m, h, dW)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	if g2 != 0 {
		aY = g2
		goto ao
	}
	m.StepsLeft = b - 1
	nx = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto e
fG:
	if uint32(e) <= uint32(av) {
		ax = h
		ad = av
		ay = q
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(g1 == 35)|base.B2i32(g1 == 63) != 0 {
		ax = h
		ad = av
		ay = q
		goto m
	}
	hb = av
	goto bh
fD:
	m.StepsLeft = b - 1
	av = Fn8661(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if av == 0 {
		goto k
	}
	nr = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if av != nr {
		goto fG
	}
	ns = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	dU = ns
	goto fE
fv:
	if base.B2i32(g3 != 50)|base.B2i32(g4|32 != 101) != 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(f)+1032))
	nE = *(*int32)(unsafe.Add(a, uint32(f)+1028))
	if nD != nE {
		goto H
	}
	m.StepsLeft = b - 1
	ac = Fn8661(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	nG = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	if ac == nG {
		goto H
	}
	if uint32(e) <= uint32(ac) {
		ax = h
		ad = ac
		ay = q
		goto m
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if g5 == 35 {
		ax = h
		ad = ac
		ay = q
		goto m
	}
	if g5 != 63 {
		hb = ac
		goto bh
	}
	ax = h
	ad = ac
	ay = q
	goto m
fA:
	m.StepsLeft = b - 1
	nI = Fn8645(m, I, 19)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI != 0 {
		goto k
	}
	goto fB
fC:
	m.StepsLeft = b - 1
	cq = Fn5524(m, dY)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if cq == 0 {
		goto e
	}
	if cp == 0 {
		aW = cq
		goto aq
	}
	base.MemoryCopy(m, cq, h, cp)
	aW = cq
	goto aq
bi:
	m.StepsLeft = b - 1
	nR = Fn8651(m, dZ, cr)
	a = m.M
	b = m.StepsLeft
	if nR == 0 {
		goto w
	}
	nS = 58
	*(*uint8)(unsafe.Add(a, uint32(dZ)+1)) = uint8(nS)
	goto w
fb:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(cr-1))))
	if nQ != 47 {
		goto w
	}
	goto bi
fc:
	m.StepsLeft = b - 1
	nV = Fn5527(m, h)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto fd
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+1032)) = aX + (nZ - h)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = aX + cs
	W = aX
	X = aX + d1
	goto g
fa:
	m.StepsLeft = b - 1
	ct = Fn5524(m, d1)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if ct == 0 {
		goto e
	}
	if cs == 0 {
		aX = ct
		goto ap
	}
	base.MemoryCopy(m, ct, h, cs)
	aX = ct
	goto ap
bf:
	m.StepsLeft = b - 1
	oe = Fn8651(m, cu, bx)
	a = m.M
	b = m.StepsLeft
	if oe == 0 {
		goto v
	}
	of = 58
	*(*uint8)(unsafe.Add(a, uint32(cu)+1)) = uint8(of)
	goto v
e9:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(bx-1))))
	if od != 47 {
		goto v
	}
	goto bf
bd:
	m.StepsLeft = b - 1
	ok = Fn8651(m, cv, by)
	a = m.M
	b = m.StepsLeft
	if ok == 0 {
		goto u
	}
	ol = 58
	*(*uint8)(unsafe.Add(a, uint32(cv)+1)) = uint8(ol)
	goto u
e8:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(by-1))))
	if oj != 47 {
		goto u
	}
	goto bd
e7:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	oo = 37
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oo)
	hw = 1
	hx = 2
	hy = on << (uint(hx) % 32)
	op = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[117])))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(a2+hw))) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[117])))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or)+1)))
	*(*uint8)(unsafe.Add(a, uint32(a2+hx))) = uint8(os)
	cw = cw + hw
	a2 = a2 + 3
	goto e6
eF:
	if hz != 63 {
		g = 18
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az + 1
	g = 20
	goto b
cS:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	a3 = ot
	goto cT
cU:
	d3 = 18
	if a3 == 47 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
		g = d3
		goto b
	}
	if a3 != 92 {
		g = d3
		goto b
	}
	m.StepsLeft = b - 1
	hC = Fn8645(m, aA, 22)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if hC != 0 {
		i = hC
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ow + 1
	g = d3
	goto b
aL:
	if hB == 0 {
		goto fH
	}
	if l4 == 0 {
		goto d
	}
	ox = *(*int32)(unsafe.Add(a, uint32(L)))
	if ox != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	hE = Fn8650(m, c, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	if hE != 0 {
		i = hE
		goto c
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oz + 1
	if bN == 0 {
		goto fI
	}
fJ:
	bb = 0
	goto q
cV:
	if a3 != 63 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = 20
	goto b
fH:
	hD = 18
	if a3 != 47 {
		g = hD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	g = hD
	goto b
fI:
	*(*int32)(unsafe.Add(a, _consts[103])) = bM
	goto fJ
fK:
	if l4|base.B2i32(s-Y != 2) != 0 {
		goto bk
	}
	hL = 0
	if uint32(s-Y) < 2 {
		d5 = hL
		goto bl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if 25 < uint32((oE&223-65)&255) {
		d5 = hL
		goto bl
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	d5 = base.B2i32(hM == 58) | base.B2i32(hM == 124)
bl:
	if d5 == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	hN = Fn8645(m, Y, 28)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	if hN != 0 {
		i = hN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	g = 18
	goto b
B:
	goto fK
aK:
	if uint32(e) < uint32(s+4) {
		cy = P
		cz = s
		goto as
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oB|32 != 110 {
		cy = P
		cz = s
		goto as
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if oC != 45 {
		cy = P
		cz = s
		goto as
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	oD = base.B2i32(d4 == 45)
	if d4 == 45 {
		goto fL
	}
	hI = P
fM:
	if d4 == 45 {
		goto fN
	}
	hJ = s
fO:
	cy = hI
	cz = hJ
as:
	hK = cz + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hK
	P = cy
	s = hK
	goto T
cP:
	hH = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hH
	P = P | 2
	s = hH
	goto T
cQ:
	hG = P | 4
	goto cR
fL:
	hI = P | 4
	goto fM
fN:
	hJ = s + 3
	goto fO
bk:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if Y == s {
		goto fP
	}
	m.StepsLeft = b - 1
	hP = Fn8652(m, Y, s, L, hO, P)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if hP != 0 {
		i = hP
		goto c
	}
	oI = *(*int32)(unsafe.Add(a, uint32(L)))
	hQ = 1
	if uint32(hQ) < uint32(oI-hQ) {
		goto p
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if oJ != 9 {
		goto p
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d6 = 8426866
	d7 = oK
	hR = 9
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if hS == hT {
		goto fR
	}
	hV = hS - hT
fS:
	if hV != 0 {
		goto p
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn8639(m, L, oL)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto p
fP:
	m.StepsLeft = b - 1
	Fn8639(m, L, hO)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto p
fR:
	d8 = 1
	hU = hR - d8
	if hU != 0 {
		d6 = d6 + d8
		d7 = d7 + d8
		hR = hU
		goto fQ
	}
	hV = 0
	goto fS
aI:
	ae = 18
	if l1 == 0 {
		g = ae
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if oP != 7 {
		g = ae
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	hZ = Fn8653(m, bP, L, oQ)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	if hZ != 0 {
		i = hZ
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = 0
	h0 = e - cB
	if uint32(h0) < 2 {
		a5 = d9
		goto x
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if 25 < uint32((oS&223-65)&255) {
		a5 = d9
		goto x
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+1)))
	if base.B2i32(h1 != 124)&base.B2i32(h1 != 58) != 0 {
		a5 = d9
		goto x
	}
	if h0 == 2 {
		a5 = 1
		goto x
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	h2 = oT - 35
	if 57 < uint32(h2&255) {
		a5 = 0
		goto x
	}
	a5 = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(h2)) % 64)))
x:
	if a5&1 != 0 {
		g = ae
		goto b
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if oU != 0 {
		g = ae
		goto b
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if oV == 0 {
		g = ae
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	oX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ea = 0
	h3 = base.B2i32(oW != 47)
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ea
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 == oX {
		g = ae
		goto b
	}
	h4 = cC + a6
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	if oY != 47 {
		goto fV
	}
	if h3 == 0 {
		goto fW
	}
	eb = ea + cC
	h6 = 0
	if uint32(h4-eb) < 2 {
		ec = h6
		goto bm
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if 25 < uint32((oZ&223-65)&255) {
		ec = h6
		goto bm
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+1)))
	ec = base.B2i32(o0 == 58)
bm:
	if ec == 0 {
		g = ae
		goto b
	}
	m.StepsLeft = b - 1
	h7 = Fn8656(m, c, cC, a6)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if h7 != 0 {
		i = h7
		goto c
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o2 + 1
	g = ae
	goto b
cN:
	if hW != 92 {
		goto aI
	}
	m.StepsLeft = b - 1
	hX = Fn8645(m, cA, 22)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if hX != 0 {
		i = hX
		goto c
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hY = oO
	goto cO
fV:
	a6 = a6 + 1
	goto fU
fW:
	h5 = 1
	ea = a6 + h5
	h3 = h5
	goto fT
aH:
	a7 = 23967824
	cE = 18
	if l1 == 0 {
		g = cE
		F = a7
		goto b
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o9 != 7 {
		g = cE
		F = a7
		goto b
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	ib = Fn8653(m, bP, L, pa)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if ib != 0 {
		i = ib
		goto c
	}
	m.StepsLeft = b - 1
	ic = Fn8658(m, l1, c)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	if ic != 0 {
		i = ic
		goto c
	}
	pd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	id = Fn8657(m, db, G, pd)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if id != 0 {
		i = id
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ee != 35 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ef + 1
	ph = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, da, ph)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	g = 21
	F = a7
	goto b
cL:
	if ed != 92 {
		ee = ed
		goto aH
	}
	m.StepsLeft = b - 1
	h9 = Fn8645(m, cD, 22)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if h9 != 0 {
		i = h9
		goto c
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ia = o8
	goto cM
fY:
	if uint32(e) <= uint32(ef) {
		goto d
	}
	pj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, G, pj)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eg = 0
	ie = e - bz
	if uint32(ie) < 2 {
		a8 = eg
		goto y
	}
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if 25 < uint32((pl&223-65)&255) {
		a8 = eg
		goto y
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if base.B2i32(ig != 124)&base.B2i32(ig != 58) != 0 {
		a8 = eg
		goto y
	}
	if ie == 2 {
		a8 = 1
		goto y
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+2)))
	ih = pm - 35
	if 57 < uint32(ih&255) {
		a8 = 0
		goto y
	}
	a8 = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(ih)) % 64)))
y:
	if a8&1 == 0 {
		goto fZ
	}
	m.StepsLeft = b - 1
	ik = Fn8645(m, bz, 27)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if ik != 0 {
		i = ik
		goto c
	}
	m.StepsLeft = b - 1
	Fn8638(m, c)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	g = cE
	F = a7
	goto b
fX:
	if ee != 63 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ef + 1
	pf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, G, pf)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	g = 20
	F = a7
	goto b
fZ:
	pn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(pn != 7)|base.B2i32(eh != 1) == 0 {
		goto f0
	}
	if eh == 0 {
		goto at
	}
	ei = eh
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cF == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ei - 1
	pr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = cF + pr
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cG) <= uint32(cF) {
		ij = cG
		goto f2
	}
	cH = cG - 1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if ps != 47 {
		cG = cH
		goto f1
	}
	pt = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(pt)
	ij = cH
f2:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ij - cF
at:
	g = cE
	F = a7
	goto b
bo:
	ei = 1
	goto bn
f0:
	po = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(po) < 3 {
		goto bo
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+52))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+1)))
	if 25 < uint32((pp&223-65)&255) {
		goto bo
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+2)))
	if pq != 58 {
		ei = 1
		goto bn
	}
	goto at
f3:
	if base.B2i32(cJ == 35)|pw|(base.B2i32(cJ&239 == 47)|l4) == 0 {
		goto f4
	}
f5:
	if cI != 0 {
		goto f6
	}
	if l4 == 0 {
		g = 17
		goto b
	}
	goto aA
aG:
	goto f3
cK:
	cJ = 0
	goto aG
f7:
	m.StepsLeft = b - 1
	iw = Fn8645(m, aB, 26)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if iw != 0 {
		i = iw
		goto c
	}
	goto i
f4:
	px = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(cJ == 92)&base.B2i32(px != 1) == 0 {
		goto f7
	}
	goto f5
f8:
	iq = 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ir != iq {
		goto f9
	}
	iu = a9
	iv = iq
ga:
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(iv)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(iu)
	goto p
f6:
	a9 = 0
	cK = il
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aB) <= uint32(cK) {
		goto f8
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[118]))))
	io = pz + a9*10
	if uint32(io) < 65536 {
		a9 = io
		cK = cK + 1
		goto gb
	}
	m.StepsLeft = b - 1
	ip = Fn8645(m, aB, 25)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if ip != 0 {
		i = ip
		goto c
	}
	goto i
f9:
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<4)+uint32(_consts[119]))))
	pB = base.B2i32(is != a9&65535)
	if is != a9&65535 {
		goto gc
	}
	it = 0
gd:
	iu = it
	iv = pB
	goto ga
gc:
	it = a9
	goto gd
cA:
	if cL == 7 {
		g = 16
		goto b
	}
	goto cB
J:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iD = Fn8652(m, aC, p, L, pM, J)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if iD != 0 {
		i = iD
		goto c
	}
	if l4 == 0 {
		g = 17
		fa = cM
		goto b
	}
	goto d
ge:
	if p != aC {
		goto J
	}
	if cL != 1 {
		goto Q
	}
	if l4 == 0 {
		goto J
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if pJ != 0 {
		goto d
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if pK != 0 {
		goto d
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if pL == 1 {
		goto d
	}
	goto J
R:
	goto ge
aE:
	if uint32(e) < uint32(p+4) {
		aE = J
		aF = p
		goto o
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pG|32 != 110 {
		aE = J
		aF = p
		goto o
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if pH != 45 {
		aE = J
		aF = p
		goto o
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	pI = base.B2i32(ej == 45)
	if ej == 45 {
		goto gf
	}
	iA = J
gg:
	if ej == 45 {
		goto gh
	}
	iB = p
gi:
	aE = iA
	aF = iB
	goto o
cF:
	aE = J | 2
	aF = p
	goto o
cE:
	cN = J
	cO = p
	cP = 0
	goto S
cG:
	if cM&1 != 0 {
		cN = J
		cO = p
		cP = ix
		goto S
	}
	if p == aC {
		goto Q
	}
	if l4 == 12 {
		goto aA
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iz = Fn8652(m, aC, p, L, pD, J)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if iz != 0 {
		i = iz
		goto c
	}
	pF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = pF + 1
	e6 = 13
	e7 = F
	e8 = bQ
	e9 = bR
	goto bL
cD:
	if cL == 1 {
		aE = J
		aF = p
		goto o
	}
	if p != aC {
		goto J
	}
	goto Q
cH:
	iy = J | 4
	goto cI
gf:
	iA = J | 4
	goto gg
gh:
	iB = p + 3
	goto gi
gj:
	if ba != 0 {
		goto gk
	}
	iN = N
gl:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iN
	g = 11
	goto b
s:
	goto gj
cz:
	switch cQ - 58 {
	case 0:
		goto gm
	case 1, 2, 3, 4:
		aG = N
		aH = O
		aI = Q
		aJ = ba
		goto n
	case 5:
		goto s
	case 6:
		goto gn
	default:
	}
	if cQ == 35 {
		goto s
	}
	if cQ != 47 {
		aG = N
		aH = O
		aI = Q
		aJ = ba
		goto n
	}
	goto s
gm:
	if O != 0 {
		goto gp
	}
	iL = Q + 1
gq:
	aG = N
	aH = iL
	aI = Q
	aJ = ba
	goto n
gn:
	m.StepsLeft = b - 1
	iH = Fn8645(m, Q, 23)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if iH != 0 {
		i = iH
		goto c
	}
	ek = 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cR == N {
		aG = N
		aH = O
		aI = cR
		aJ = ek
		goto n
	}
	if O != 0 {
		goto gr
	}
	el = cR
gs:
	if uint32(N) < uint32(el) {
		goto gt
	}
	bA = cR
gu:
	if O == 0 {
		goto gv
	}
	if uint32(O) < uint32(bA) {
		goto gw
	}
	iJ = O
gx:
	aG = bA
	aH = iJ
	aI = bA
	aJ = ek
	goto n
gr:
	el = O - 1
	goto gs
gt:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iI = Fn8648(m, N, el, c9, pQ, 23967296, 32, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	if iI != 0 {
		i = iI
		goto c
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = pS
	goto gu
gw:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iK = Fn8648(m, O, bA, c8, pT, 23967296, 32, 0)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if iK != 0 {
		i = iK
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = em
	aH = em
	aI = em
	aJ = ek
	goto n
gv:
	iJ = 0
	goto gx
gp:
	iL = O
	goto gq
gy:
	m.StepsLeft = b - 1
	iO = Fn8645(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if iO != 0 {
		i = iO
		goto c
	}
	goto i
gk:
	if base.B2i32(N == Q)|base.B2i32(Q-1 == N) != 0 {
		goto gy
	}
	iN = N + 1
	goto gl
P:
	m.StepsLeft = b - 1
	iS = Fn8645(m, bB, 20)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if iS == 0 {
		g = 9
		goto b
	}
	i = iS
	goto c
O:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iV = Fn8657(m, e3, c9, p5)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if iV != 0 {
		i = iV
		goto c
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iW = Fn8657(m, e1, c8, p7)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	if iW != 0 {
		i = iW
		goto c
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	iX = Fn8653(m, bP, L, p9)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	if iX != 0 {
		i = iX
		goto c
	}
	iY = 18
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if qb != 1 {
		g = iY
		goto b
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	qd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(qd)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qc)
	g = iY
	goto b
cx:
	if eo != 47 {
		goto gz
	}
	iU = bC
gA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iU + 1
	g = 9
	goto b
gz:
	if eo != 92 {
		goto O
	}
	m.StepsLeft = b - 1
	iT = Fn8645(m, bC, 22)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	if iT != 0 {
		i = iT
		goto c
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iU = p4
	goto gA
N:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i3 = Fn8657(m, e3, c9, qi)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	if i3 != 0 {
		i = i3
		goto c
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i4 = Fn8657(m, e1, c8, qk)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if i4 != 0 {
		i = i4
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i5 = Fn8653(m, bP, L, qm)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	if i5 != 0 {
		i = i5
		goto c
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if qo == 1 {
		goto gB
	}
gC:
	m.StepsLeft = b - 1
	i6 = Fn8658(m, l1, c)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if i6 != 0 {
		i = i6
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	i7 = Fn8657(m, db, G, qs)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if i7 != 0 {
		i = i7
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == cT {
		goto d
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if i8 != 35 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT + 1
	qw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, da, qw)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	g = 21
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cS + 1
	g = 7
	goto b
gB:
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	qq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(qq)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(qp)
	goto gC
gE:
	qy = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, G, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if base.B2i32(qA != 7)|base.B2i32(ep != 1) == 0 {
		goto gF
	}
	if ep == 0 {
		goto au
	}
	eq = ep
bp:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cU == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eq - 1
	qE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cV = cU + qE
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cV) <= uint32(cU) {
		ja = cV
		goto gH
	}
	cW = cV - 1
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if qF != 47 {
		cV = cW
		goto gG
	}
	qG = 0
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qG)
	ja = cW
gH:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ja - cU
au:
	g = 18
	goto b
gD:
	if i8 != 63 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cT + 1
	qu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	Fn4911(m, G, qu)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	g = 20
	goto b
bq:
	eq = 1
	goto bp
gF:
	qB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(qB) < 3 {
		goto bq
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+1)))
	if 25 < uint32((qC&223-65)&255) {
		goto bq
	}
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+2)))
	if qD != 58 {
		eq = 1
		goto bp
	}
	goto au
M:
	m.StepsLeft = b - 1
	jc = Fn8645(m, bD, 20)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if jc == 0 {
		g = 6
		goto b
	}
	i = jc
	goto c
av:
	m.StepsLeft = b - 1
	jh = Fn8645(m, es, 21)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	if jh != 0 {
		i = jh
		goto c
	}
	goto i
cs:
	qL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	es = qL
	goto av
ct:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(e) <= uint32(bE) {
		es = bE
		goto av
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if qN != 35 {
		es = bE
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE + 1
	qO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jd = Fn8660(m, l1, c, qO)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	if jd != 0 {
		i = jd
		goto c
	}
	m.StepsLeft = b - 1
	je = Fn8658(m, l1, c)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if je != 0 {
		i = je
		goto c
	}
	qR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	jf = Fn8657(m, db, G, qR)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	if jf != 0 {
		i = jf
		goto c
	}
	m.StepsLeft = b - 1
	Fn8641(m, c)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	g = 21
	goto b
cu:
	jg = 14
	goto cv
}
func Fn10023(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, h, i, c, d, e, f, o, p, j, k, g, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if n == 11 {
		goto b
	}
	l = 1
c:
	m.StepsLeft = a
	return base.B2i32(l == 0)
b:
	h = l0 + 16
	i = 8463372
	if h == i {
		goto d
	}
	c = h
	d = i
	e = 11
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	f = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[120]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[120]))))
	if j == k {
		c = c + f
		d = d + f
		e = e - f
		goto e
	}
	g = j - k
a:
	l = g
	goto c
d:
	g = 0
	goto a
f:
	g = 0
	goto a
}
func Fn24994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mv, BW, mw, BX, gb, gc, c, gd, e, ge, mx, my, BY, mz, BZ, V int32
	var gf, B0, gg, mA, B1, mB, B2, K, B3, mC, gh, cu, B4, gi, gj, cv int32
	var gk, mD, gl, mE, B5, mF, B6, ap, gm, B7, gn, mG, aK, gp, B8, gq int32
	var gr, q, aq, ar, mH, B9, gs, cw, mI, mJ, gt, mK, aL, Ca, mL, Cb int32
	var gu, gv, mM, mN, gw, mO, gx, mP, mQ, mR, mS, mT, aM, as, at, gy int32
	var Cc, gz, gA, Cd, mU, Ce, au, gB, Cf, gC, mV, aN, gD, mW, cx, mX int32
	var gE, gF, cy, mY, mZ, gG, Cg, m0, Ch, av, gH, Ci, gI, m1, ad, m2 int32
	var Cj, gJ, m3, cz, m4, gK, ae, gL, aw, cA, gM, gN, cB, Ck, gO, m5 int32
	var Cl, cC, gP, Cm, gQ, gR, cD, gS, m6, gT, m7, Cn, m8, Co, m9, Cp int32
	var gU, gV, Cq, gW, gX, gY, Cr, F, I, W, na, nb, nc, Cs, Ct, Cu int32
	var cE, cF, aO, aP, cG, Cv, gZ, nd, Cw, ne, Cx, nf, cH, ng, nh, ni int32
	var nj, nk, aQ, Cy, g0, g1, g2, nl, nm, Cz, nn, CA, no, cI, np, nq int32
	var CB, CC, CD, g3, nr, CE, ns, CF, g4, CG, i, CH, CI, cJ, CJ, cK int32
	var CK, g5, nt, CL, nu, CM, CN, g6, g7, g8, CO, g9, CP, nv, CQ, CR int32
	var CS, nw, CT, nx, ha, CU, hb, ny, CV, CW, nz, CX, nA, CY, CZ, nB int32
	var C0, C1, C2, nC, hc, l, C3, hd, C4, cL, nD, nE, nF, nG, C5, nH int32
	var C6, nI, he, C7, nJ, nK, C8, C9, nL, Da, hf, nM, Db, Dc, Dd, De int32
	var Df, Dg, Dh, Di, hg, n, nN, hh, Dj, cM, nO, nP, nQ, nR, Dk, nS int32
	var Dl, nT, hi, Dm, nU, nV, Dn, Do, nW, Dp, hj, nX, Dq, Dr, Ds, Dt int32
	var Du, Dv, Dw, Dx, Dy, Dz, DA, cN, cO, aR, aS, cP, DB, hk, nY, DC int32
	var nZ, DD, n0, cQ, n1, n2, n3, n4, n5, aT, DE, hl, hm, hn, n6, n7 int32
	var DF, n8, DG, n9, cR, oa, ob, DH, DI, DJ, DK, DL, DM, DN, cS, DO int32
	var DP, oc, DQ, DR, od, oe, DS, DT, DU, DV, DW, cT, cU, aU, aV, cV int32
	var DX, ho, of, DY, og, DZ, oh, cW, oi, oj, ok, ol, om, aW, D0, hp int32
	var hq, hr, on, oo, D1, op, D2, oq, cX, or, os, D3, D4, D5, D6, af int32
	var D7, D8, aX, aY, cY, cZ, D9, hs, ag, Ea, ot, ou, Eb, ht, c0, hu int32
	var c1, ov, ow, ox, aZ, Ec, Ed, Ee, a0, Ef, j, hv, hw, hx, ax, Eg int32
	var Eh, c2, Ei, hy, hz, Ej, oy, oz, Ek, El, a1, Em, En, c3, Eo, hA int32
	var hB, Ep, oA, Eq, hC, oB, Er, Es, c4, Et, hD, oC, Eu, hE, hF, Ev int32
	var hG, ah, oD, a2, oE, c5, oF, Ew, hH, hI, Ex, hJ, ai, oG, a3, oH int32
	var oI, Ey, Ez, EA, EB, oJ, EC, ED, EE, EF, EG, EH, EI, c6, c7, a4 int32
	var a5, c8, EJ, hK, oK, EK, oL, EL, oM, c9, oN, oO, oP, oQ, oR, a6 int32
	var EM, hL, hM, hN, oS, oT, EN, oU, EO, oV, da, oW, oX, EP, EQ, oY int32
	var ER, ES, ET, EU, EV, db, dc, a7, a8, dd, EW, hO, oZ, EX, o0, EY int32
	var o1, de, o2, o3, o4, o5, o6, a9, EZ, hP, hQ, hR, o7, o8, E0, o9 int32
	var E1, pa, df, pb, pc, E2, E3, E4, E5, E6, E7, E8, E9, Fa, h, pd int32
	var pe, hS, Fb, hT, hU, hV, pf, dg, hW, pg, Fc, ph, Fd, ay, hX, Fe int32
	var hY, pi, hZ, h0, Ff, h1, h2, h3, Fg, Fh, Fi, pj, pk, N, h4, pl int32
	var Fj, pm, pn, az, dh, Fk, h5, h6, Fl, h7, po, O, pp, pq, pr, aj int32
	var P, ps, Fm, Fn, Fo, Fp, Fq, Fr, Fs, di, dj, ba, bb, dk, Ft, h8 int32
	var pt, Fu, pu, Fv, pv, dl, pw, px, py, pz, pA, bc, Fw, h9, ia, ib int32
	var pB, pC, Fx, pD, Fy, pE, dm, pF, pG, Fz, FA, pH, pI, FB, FC, pJ int32
	var pK, pL, FD, FE, FF, FG, FH, FI, FJ, dn, do, bd, be, dp, FK, ic int32
	var pM, FL, pN, FM, pO, dq, pP, pQ, pR, pS, pT, bf, FN, id, ie, ig int32
	var pU, pV, FO, pW, FP, pX, dr, pY, pZ, FQ, FR, p0, p1, FS, p2, p3 int32
	var ds, dt, FT, ih, ii, FU, p4, FV, FW, FX, FY, du, dv, bg, bh, dw int32
	var FZ, ij, p5, F0, p6, F1, p7, dx, p8, p9, qa, qb, qc, bi, F2, ik int32
	var il, im, qd, qe, F3, qf, F4, qg, dy, qh, qi, F5, F6, F7, F8, F9 int32
	var Ga, Gb, Gc, dz, dA, bj, bk, dB, Gd, in, qj, Ge, qk, Gf, ql, dC int32
	var qm, qn, qo, qp, qq, bl, Gg, io, ip, iq, qr, qs, Gh, qt, Gi, qu int32
	var dD, qv, qw, Gj, Gk, dE, qx, Gl, ir, is, Gm, it, ak, qy, bm, dF int32
	var Gn, Go, Gp, dG, dH, bn, bo, dI, Gq, iu, qz, Gr, qA, Gs, qB, dJ int32
	var qC, qD, qE, qF, qG, bp, Gt, iv, iw, ix, qH, qI, Gu, qJ, Gv, qK int32
	var dK, qL, qM, Gw, Gx, Gy, iy, qN, iz, Gz, GA, GB, GC, GD, GE, GF int32
	var GG, qO, GH, GI, GJ, GK, qP, GL, qQ, qR, qS, GM, qT, qU, GN, GO int32
	var GP, GQ, GR, dL, dM, bq, br, dN, GS, iA, qV, GT, qW, GU, qX, dO int32
	var qY, qZ, q0, q1, q2, bs, GV, iB, iC, iD, q3, q4, GW, q5, GX, q6 int32
	var dP, q7, q8, GY, GZ, G1, G2, q9, G3, G4, G5, iE, G6, iF, iG, dQ int32
	var iH, ra, iI, rb, G7, rc, G8, rd, G9, iJ, iK, Ha, iL, iM, iN, Hb int32
	var Hc, dR, dS, bt, bu, dT, Hd, iO, re, He, rf, Hf, rg, dU, rh, ri int32
	var rj, rk, rl, bv, Hg, iP, iQ, iR, rm, rn, Hh, ro, Hi, rp, dV, rq int32
	var rr, Hj, Hk, Hl, Hm, Hn, Ho, rs, Hp, iS, Hq, Hr, Hs, Ht, dW, dX int32
	var bw, bx, dY, Hu, iT, rt, Hv, ru, Hw, rv, dZ, rw, rx, ry, rz, rA int32
	var by, Hx, iU, iV, iW, rB, rC, Hy, rD, Hz, rE, d0, rF, rG, HA, HB int32
	var rH, iX, d1, HC, iY, bz, rI, iZ, d2, HD, rJ, d3, rK, rL, rM, HE int32
	var HF, HG, d4, d5, bA, bB, d6, HH, i0, rN, HI, rO, HJ, rP, d7, rQ int32
	var rR, rS, rT, rU, bC, HK, i1, i2, i3, rV, rW, HL, rX, HM, rY, d8 int32
	var rZ, r0, HN, HO, HP, aA, r1, r2, HQ, HR, HS, r3, HT, HU, d, HV int32
	var HW, HX, r4, G, HY, HZ, H0, H1, H2, H3, d9, ea, bD, bE, eb, H4 int32
	var i4, r5, H5, r6, H6, r7, ec, r8, r9, sa, sb, sc, bF, H7, i5, i6 int32
	var i7, sd, se, H8, sf, H9, sg, ed, sh, si, Ia, Ib, ee, Ic, i8, sj int32
	var Id, sk, Ie, o, If, i9, Ig, ef, sl, sm, ja, J, Ih, sn, so, jb int32
	var jc, Ii, jd, X, Ij, je, sp, jf, sq, Ik, jg, eg, jh, sr, ss, st int32
	var bG, Il, su, ji, Im, sv, sw, sx, sy, In, jj, eh, Io, jk, jl, Ip int32
	var sz, Iq, Ir, Is, It, Iu, Iv, Iw, H, Ix, p, Iy, Iz, sA, sB, jm int32
	var sC, L, IA, IB, jn, IC, sD, ID, ei, IE, sE, jo, sF, bH, bI, jp int32
	var IF, sG, jq, IG, sH, ej, sI, sJ, jr, sK, IH, js, sL, sM, sN, jt int32
	var ek, sO, II, sP, sQ, el, ju, IJ, sR, sS, jv, jw, IK, al, jx, IL int32
	var IM, sT, jy, em, sU, sV, en, sW, sX, sY, jz, sZ, s0, s1, aB, s2 int32
	var s3, IN, s4, s5, s6, s7, s8, IO, IP, IQ, IR, IS, k, s9, ta, jA int32
	var jB, bJ, eo, tb, tc, td, te, tf, tg, th, ti, tj, tk, jC, tl, tm int32
	var jD, jE, bK, ep, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, jF, tx int32
	var ty, jG, jH, bL, eq, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, jI int32
	var tJ, tK, jJ, jK, bM, er, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var jL, tV, tW, jM, jN, bN, es, tX, tY, tZ, t0, t1, t2, t3, t4, t5 int32
	var t6, jO, t7, IT, t8, t9, jP, jQ, bO, et, ua, ub, uc, ud, ue, uf int32
	var ug, uh, ui, uj, jR, uk, ul, am, IU, IV, IW, eu, ev, bP, bQ, ew int32
	var IX, jS, um, IY, un, IZ, uo, ex, up, uq, ur, us, ut, bR, I0, jT int32
	var jU, jV, uu, uv, I1, uw, I2, ux, ey, uy, uz, I3, I4, ez, I5, I6 int32
	var I7, I8, uA, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl int32
	var Jm, r, Jn, uB, jW, Q, R, Jo, jX, bS, eA, bT, eB, Jp, uC, Jq int32
	var uD, eC, uE, eD, Jr, Js, uF, jY, eE, uG, uH, eF, uI, uJ, uK, jZ int32
	var uL, uM, uN, aC, uO, uP, Jt, uQ, uR, uS, uT, uU, Ju, bU, Jv, Jw int32
	var Jx, Jy, Jz, eG, eH, bV, bW, eI, JA, j0, uV, JB, uW, JC, uX, eJ int32
	var uY, uZ, u0, u1, u2, bX, JD, j1, j2, j3, u3, u4, JE, u5, JF, u6 int32
	var eK, u7, u8, JG, JH, eL, u9, eM, va, j4, eN, j5, vb, j6, vc, JI int32
	var vd, JJ, aD, j7, JK, j8, ve, an, vf, JL, j9, vg, eO, vh, ka, Y int32
	var kb, kc, eP, eQ, vi, JM, vj, JN, JO, JP, JQ, eR, eS, bY, bZ, eT int32
	var JR, kd, vk, JS, vl, JT, vm, eU, vn, vo, vp, vq, vr, b0, JU, ke int32
	var kf, kg, vs, vt, JV, vu, JW, vv, eV, vw, vx, JX, JY, eW, JZ, J0 int32
	var J1, eX, eY, b1, b2, eZ, J2, kh, vy, J3, vz, J4, vA, e0, vB, vC int32
	var vD, vE, vF, b3, J5, ki, kj, kk, vG, vH, J6, vI, J7, vJ, e1, vK int32
	var vL, J8, J9, S, Ka, s, Kb, kl, Kc, e2, vM, vN, vO, Kd, vP, Ke int32
	var vQ, km, Kf, kn, vR, vS, Kg, vT, Kh, Ki, vU, Kj, vV, Kk, Kl, Km int32
	var vW, Kn, Ko, Kp, Kq, Kr, Ks, Kt, ko, t, Ku, kp, Kv, e3, vX, vY int32
	var vZ, v0, Kw, v1, Kx, v2, kq, Ky, v3, v4, Kz, KA, v5, KB, kr, v6 int32
	var KC, KD, KE, v7, KF, KG, KH, KI, KJ, e4, e5, b4, b5, e6, KK, ks int32
	var v8, KL, v9, KM, wa, e7, wb, wc, wd, we, wf, b6, KN, kt, ku, kv int32
	var wg, wh, KO, wi, KP, wj, e8, wk, wl, KQ, KR, KS, KT, KU, KV, KW int32
	var KX, KY, u, KZ, kw, K0, e9, wm, wn, wo, K1, wp, K2, wq, kx, K3 int32
	var ky, wr, ws, K4, wt, K5, K6, wu, K7, wv, K8, K9, La, aE, ww, wx int32
	var Lb, Lc, Ld, wy, Le, Lf, Lg, Lh, aF, kz, Li, wz, fa, wA, Lj, kA int32
	var kB, Lk, fb, kC, wB, wC, wD, wE, wF, wG, Z, kD, Ll, Lm, wH, Ln int32
	var wI, wJ, wK, Lo, wL, fc, kE, Lp, Lq, wM, wN, Lr, Ls, Lt, fd, wO int32
	var Lu, Lv, v, Lw, kF, Lx, fe, wP, wQ, wR, Ly, wS, Lz, wT, kG, LA int32
	var kH, wU, wV, LB, wW, LC, LD, wX, LE, LF, wY, LG, LH, LI, wZ, LJ int32
	var kI, w0, LK, w1, kJ, w2, kK, kL, LL, LM, w3, LN, LO, LP, w, LQ int32
	var kM, LR, ff, w4, w5, w6, LS, w7, LT, w8, kN, LU, kO, w9, xa, LV int32
	var xb, LW, LX, xc, LY, xd, LZ, L0, L2, kP, x, L4, kQ, L6, fg, xe int32
	var xf, xg, xh, L8, xi, Ma, xj, kR, Mb, xk, xl, Mc, Md, xm, Me, kS int32
	var xn, Mf, Mg, Mh, kT, y, Mi, kU, Mj, fh, xo, xp, xq, xr, Mk, xs int32
	var Ml, xt, kV, Mm, xu, xv, Mn, Mo, xw, Mp, kW, xx, Mq, Mr, Ms, xy int32
	var fi, Mt, Mu, kX, Mv, Mw, Mx, kY, f, My, kZ, Mz, fj, xz, xA, xB int32
	var xC, MA, xD, MB, xE, k0, MC, xF, xG, MD, ME, xH, MF, k1, xI, MG int32
	var MH, MI, T, MJ, k2, MK, fk, xJ, xK, xL, xM, ML, xN, MM, xO, k3 int32
	var MN, xP, xQ, MO, MP, xR, MQ, k4, xS, MR, MS, MT, MU, k5, MV, fl int32
	var xT, xU, xV, xW, MW, xX, MX, xY, k6, MY, xZ, x0, MZ, M0, x1, M1 int32
	var k7, x2, M2, M3, M4, M5, k8, M6, fm, x3, x4, x5, x6, M7, x7, M8 int32
	var x8, k9, M9, x9, ya, Na, Nb, yb, Nc, la, yc, Nd, Ne, Nf, lb, z int32
	var Ng, lc, Nh, fn, yd, ye, yf, yg, Ni, yh, Nj, yi, ld, Nk, yj, yk int32
	var Nl, Nm, yl, Nn, le, ym, No, Np, Nq, ao, lf, Nr, Ns, yn, fo, b7 int32
	var fp, yo, Nt, Nu, yp, yq, yr, Nv, ys, Nw, fq, Nx, lg, g, Ny, lh int32
	var Nz, fr, yt, yu, yv, yw, NA, yx, NB, yy, li, NC, yz, yA, ND, NE int32
	var yB, NF, lj, yC, NG, NH, NI, U, NJ, lk, NK, fs, yD, yE, yF, yG int32
	var NL, yH, NM, yI, ll, NN, yJ, yK, NO, NP, yL, NQ, lm, yM, NR, NS int32
	var NT, NU, ln, NV, ft, yN, yO, yP, yQ, NW, yR, NX, yS, lo, NY, yT int32
	var yU, NZ, N0, yV, N1, lp, yW, N2, N3, N4, N5, lq, N6, fu, yX, yY int32
	var yZ, y0, N7, y1, N8, y2, lr, N9, y3, y4, Oa, Ob, y5, Oc, ls, y6 int32
	var Od, Oe, Of, lt, b8, Og, y7, lu, lv, A, Oh, lw, Oi, fv, y8, y9 int32
	var za, zb, Oj, zc, Ok, zd, lx, Ol, ze, zf, Om, On, zg, Oo, ly, zh int32
	var Op, Oq, Or, zi, Os, aG, zj, zk, Ot, Ou, Ov, zl, lz, B, Ow, lA int32
	var Ox, fw, zm, zn, zo, zp, Oy, zq, Oz, zr, lB, OA, zs, zt, OB, OC int32
	var zu, OD, lC, zv, OE, OF, OG, zw, OH, aH, zx, zy, OI, OJ, OK, zz int32
	var lD, C, OL, lE, OM, fx, zA, zB, zC, zD, ON, zE, OO, zF, lF, OP int32
	var zG, zH, OQ, OR, zI, OS, lG, zJ, OT, OU, OV, zK, OW, aI, zL, zM int32
	var OX, OY, OZ, zN, lH, D, O0, lI, O1, fy, zO, zP, zQ, zR, O2, zS int32
	var O3, zT, lJ, O4, zU, zV, O5, O6, zW, O7, lK, zX, O8, O9, Pa, Pb int32
	var Pc, zY, Pd, Pe, Pf, fz, fA, b9, ca, fB, Pg, lL, zZ, Ph, z0, Pi int32
	var z1, fC, z2, z3, z4, z5, z6, cb, Pj, lM, lN, lO, z7, z8, Pk, z9 int32
	var Pl, Aa, fD, Ab, Ac, Pm, Pn, lP, E, Po, lQ, Pp, fE, Ad, Ae, Af int32
	var Ag, Pq, Ah, Pr, Ai, lR, Ps, Aj, Ak, Pt, Pu, Al, Pv, lS, Am, Pw int32
	var Px, Py, fF, Pz, An, PA, PB, PC, PD, PE, PF, PG, PH, PI, PJ, PK int32
	var fG, fH, cc, cd, fI, PL, lT, Ao, PM, Ap, PN, Aq, fJ, Ar, As, At int32
	var Au, Av, ce, PO, lU, lV, lW, Aw, Ax, PP, Ay, PQ, Az, fK, AA, AB int32
	var PR, PS, PT, lX, PU, lY, PV, aa, AC, PW, PX, PY, aJ, PZ, AD, AE int32
	var P0, AF, P1, AG, AH, lZ, fL, P2, AI, P3, P4, fM, fN, cf, cg, fO int32
	var P5, l3, AJ, P6, AK, P7, AL, fP, AM, AN, AO, AP, AQ, ch, P8, l4 int32
	var l5, l6, AR, AS, P9, AT, Qa, AU, fQ, AV, AW, Qb, Qc, Qd, Qe, Qf int32
	var AX, AY, Qg, Qh, Qi, Qj, Qk, Ql, Qm, fR, fS, ci, cj, fT, Qn, l7 int32
	var AZ, Qo, A0, Qp, A1, fU, A2, A3, A4, A5, A6, ck, Qq, l8, l9, ma int32
	var A7, A8, Qr, A9, Qs, Ba, fV, Bb, Bc, Qt, Qu, mb, Qv, Qw, fW, fX int32
	var cl, cm, fY, Qx, mc, Bd, Qy, Be, Qz, Bf, fZ, Bg, Bh, Bi, Bj, Bk int32
	var cn, QA, md, me, mf, Bl, Bm, QB, Bn, QC, Bo, f0, Bp, Bq, QD, QE int32
	var QF, QG, QH, Br, mg, QI, QJ, QK, QL, QM, QN, f1, f2, co, cp, f3 int32
	var QO, mh, Bs, QP, Bt, QQ, Bu, f4, Bv, Bw, Bx, By, Bz, cq, QR, mi int32
	var mj, mk, BA, BB, QS, BC, QT, BD, f5, BE, BF, QU, QV, QW, QX, QY int32
	var QZ, BG, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, f6, f7 int32
	var cr, cs, f8, Rc, ml, BH, Rd, BI, Re, BJ, f9, BK, BL, BM, BN, BO int32
	var ct, Rf, mm, mn, mo, BP, BQ, Rg, BR, Rh, BS, ga, BT, BU, Ri, Rj int32
	var Rk, Rl, ab, ac, Rm, Rn, mp, BV, mq, mr, Ro, ms, mt int32
	var mu, Rp int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CR, CV, C1, Db, Dh, Dq, Dw, DM, DO, D5, Ek, E4, E6, E8, FG, G1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G3, Hl, Hn, Ir, Iu, IO, IQ, Ji, Jk, Jv, Kk, Kr, KC, KS, KU, KW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K8, Le, Lp, LG, LN, LZ, Mf, Mq, Mv, MG, MR, M2, Nd, No, NG, NR
	_, _, _, _, _, _, _, _, _, _, _, _ = N2, Od, Op, OE, OT, O8, Pw, PB, Q0, Q5, Q7, Rk
	mv = 0
	BW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mv < BW {
		goto l
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mw
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	BX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gb < mw {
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
	ge = mv
	mx = gc
	my = gb
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ge) < uint32(mx) {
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
	mA = gg
b6:
	if mA != 0 {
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
	HE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < HE {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8447830
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	HF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if HF == 0 {
		goto l
	}
	HG = m.G0
	d4 = HG - 16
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
	Rm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 0 < Rm {
		goto l
	}
	Rn = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	mp = ab
	BV = ac
	mq = Rn
cg:
	mr = *(*int32)(unsafe.Add(a, uint32(mp)+8))
	Ro = *(*int32)(unsafe.Add(a, uint32(mr)+8))
	ms = int32(*(*int16)(unsafe.Add(a, uint32(mr)+4)))
	if ms < 0 {
		goto ch
	}
	mt = ms >> 5
ci:
	if mq < mt {
		c = mp
		gd = mr
		e = BV
		ge = mq
		mx = mt
		my = ms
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
	if my&2 != 0 {
		goto cj
	}
	mz = BY
ck:
	BZ = int32(*(*uint16)(unsafe.Add(a, uint32(ge<<1+mz))))
	V = BZ
	goto b4
cj:
	mz = gd + 6
	goto ck
b5:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[121]))))
	mA = int32(uint32(B0)>>2) & 1
	goto b6
b7:
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mB = B1 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mB
	mp = c
	BV = e
	mq = mB
	goto cg
cd:
	HU = m.G0
	d = HU - 768
	m.G0 = d
	HV = *(*int32)(unsafe.Add(a, uint32(e)))
	if HV <= 0 {
		goto cl
	}
cm:
	m.G0 = d + 768
	ab = c
	ac = e
	goto g
cc:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r1 = 2048
	r2 = 0
	HQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if HQ <= r2 {
		goto cn
	}
r:
	HT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = HT + 1
	ab = c
	ac = e
	goto g
b8:
	HP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = HP + 1
	ab = c
	ac = e
	goto g
ca:
	rH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	iX = rH + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	HC = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	iY = int32(*(*int16)(unsafe.Add(a, uint32(d1)+4)))
	if iY < 0 {
		goto co
	}
	bz = iY >> 5
cp:
	if iX < bz {
		goto cq
	}
	rM = iX
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rM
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
	mC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gh = mC + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B4 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	gi = int32(*(*int16)(unsafe.Add(a, uint32(cu)+4)))
	if gi < 0 {
		goto ct
	}
	gj = gi >> 5
cu:
	if gj <= gh {
		q = gh
		aq = cu
		goto Z
	}
	cv = gh
	gk = cu
	mD = gj
	gl = mC<<1 + 2
	mE = gi
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cv) < uint32(mD) {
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
	mG = gn
cz:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mG == 0 {
		q = cv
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
		mD = gr
		gl = gl + 2
		mE = gq
		goto cv
	}
	q = gp
	aq = aK
Z:
	ar = 7
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if mH&1 != 0 {
		aM = 255
		goto s
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gs = base.I32_extend16_s(mH)
	if gs < 0 {
		goto cC
	}
	cw = gs >> 5
cD:
	if q < cw {
		goto cE
	}
	mI = cw
cF:
	mJ = 0
	if mJ <= q {
		goto cG
	}
	gt = mJ
cH:
	mK = cw - gt
	if ar < mK {
		goto cI
	}
	aL = mK
cJ:
	Ca = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	mL = 57600448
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
	mM = Ca
cN:
	mN = gt<<1 + mM
	if mN == mL {
		aM = gu
		goto s
	}
	gw = mN
	mO = gv + 1
	gx = mL
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(gw))))
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(gx))))
	if mP == mQ {
		goto cP
	}
	aM = int32(uint32(mP-mQ)>>15) | 1
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = 15
	if base.I32_extend8_s(aM) != 0 {
		F = q
		I = as
		W = at
		goto h
	}
	gy = q + 7
	Cc = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gz = int32(*(*int16)(unsafe.Add(a, uint32(as)+4)))
	if gz < 0 {
		goto cQ
	}
	gA = gz >> 5
cR:
	if gA <= gy {
		F = q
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
	mV = gC
cV:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mV == 0 {
		F = q
		I = aN
		W = at
		goto h
	}
	gD = q + 8
	mW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(aN)+4)))
	mX = cx >> 5
	if cx < 0 {
		goto cW
	}
	gE = mX
cX:
	if gE <= gD {
		ae = aN
		gL = mW
		aw = gD
		cA = cx
		gM = mX
		goto ac
	}
	gF = aN
	cy = gD
	mY = gE
	mZ = cx
	gG = q<<1 + 16
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cy) < uint32(mY) {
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
	m1 = gI
c2:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if m1 == 0 {
		goto c3
	}
	gJ = cy + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	m4 = cz >> 5
	if cz < 0 {
		goto c4
	}
	gK = m4
c5:
	if gJ < gK {
		gF = ad
		cy = gJ
		mY = gK
		mZ = cz
		gG = gG + 2
		goto cY
	}
	ae = ad
	gL = m3
	aw = gJ
	cA = cz
	gM = m4
ac:
	gN = aw + 1
	if cA < 0 {
		goto c6
	}
	cB = gM
c7:
	if base.B2i32(cB <= gN)|base.B2i32(uint32(cB) <= uint32(aw))|base.B2i32(uint32(cB) <= uint32(gN)) != 0 {
		F = q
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
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(gO+aw<<1))))
	if 2 < uint32((m5-49)&65535) {
		F = q
		I = ae
		W = at
		goto h
	}
	Cl = int32(*(*uint16)(unsafe.Add(a, uint32(gO+gN<<1))))
	if Cl != 93 {
		F = q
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
	m6 = gQ
	gT = cC << 1
	m7 = gR
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cD) < uint32(m7) {
		goto dd
	}
	m9 = 65535
de:
	m.StepsLeft = b - 1
	Cp = Fn22150(m, m9)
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
		m6 = gW
		gT = gT + 2
		m7 = gX
		goto dc
	}
	gY = gU
ae:
	Cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = gY
	I = Cr
	W = m5 - 49
h:
	na = *(*int32)(unsafe.Add(a, uint32(I)+8))
	nb = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if nb < 0 {
		goto dh
	}
	nc = nb >> 5
di:
	if nc <= F {
		goto dj
	}
	CD = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(CD)
	*(*int32)(unsafe.Add(a, uint32(K))) = 25677816
	g3 = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if g3 < 0 {
		goto dk
	}
	nr = g3 >> 5
dl:
	if uint32(nr) <= uint32(F) {
		goto af
	}
	CE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g3&2 != 0 {
		goto dm
	}
	ns = CE
dn:
	CF = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+ns))))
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
	oc = g4
dp:
	m.G0 = i + 144
	od = oc
dq:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+28))
	DS = *(*int32)(unsafe.Add(a, uint32(oe)))
	DT = *(*int32)(unsafe.Add(a, uint32(DS)+12))
	m.StepsLeft = b - 1
	m.T0[DT].(func(*base.Module, int32, int32, int32, int32, int32))(m, oe, W, K, c+24, e)
	a = m.M
	b = m.StepsLeft
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	DV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < DV {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = od
	m.StepsLeft = b - 1
	D5 = Fn23021(m, K)
	a = m.M
	b = m.StepsLeft
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	af = W
t:
	m.G0 = K - -64
	m.StepsLeft = b - 1
	D7 = Fn24996(m, c, e)
	a = m.M
	b = m.StepsLeft
	D8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < D8 {
		goto f
	}
	aX = D7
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8597621
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ed != 0 {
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
	if mE&2 != 0 {
		goto dw
	}
	mF = B5
dx:
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(mF+gl))))
	ap = B6
	goto cx
dw:
	mF = gk + 6
	goto dx
cy:
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[121]))))
	mG = int32(uint32(B7)>>2) & 1
	goto cz
cA:
	gr = B8
	goto cB
cC:
	cw = B9
	goto cD
cE:
	mI = q
	goto cF
cG:
	gt = mI
	goto cH
cI:
	aL = ar
	goto cJ
cK:
	gv = aL
	goto cL
cM:
	mM = aq + 6
	goto cN
cP:
	mR = 2
	mS = 1
	mT = mO - mS
	if mS < mT {
		gw = gw + mR
		mO = mT
		gx = gx + mR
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
	mU = Cd
dz:
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1+mU))))
	au = Ce
	goto cT
dy:
	mU = as + 6
	goto dz
cU:
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[121]))))
	mV = int32(uint32(Cf)>>2) & 1
	goto cV
cW:
	gE = mW
	goto cX
cZ:
	Cg = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	if mZ&2 != 0 {
		goto dA
	}
	m0 = Cg
dB:
	Ch = int32(*(*uint16)(unsafe.Add(a, uint32(m0+gG))))
	av = Ch
	goto c0
dA:
	m0 = gF + 6
	goto dB
c1:
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[121]))))
	m1 = int32(uint32(Ci)>>2) & 1
	goto c2
c3:
	m2 = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	Cj = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = ad
	gL = Cj
	aw = cy
	cA = m2
	gM = m2 >> 5
	goto ac
c4:
	gK = m3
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
	if m6&2 != 0 {
		goto dC
	}
	m8 = Cn
dD:
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(m8+gT))))
	m9 = Co
	goto de
dC:
	m8 = gS + 6
	goto dD
df:
	gX = Cq
	goto dg
dh:
	nc = na
	goto di
dj:
	Cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Cs {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8586283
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
	nd = gZ >> 5
dJ:
	if uint32(nd) <= uint32(cG) {
		cH = cG
		goto ag
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if gZ&2 != 0 {
		goto dK
	}
	ne = Cw
dL:
	Cx = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1+ne))))
	if Cx&64512 == 56320 {
		goto dM
	}
	nf = cG
dN:
	cH = nf
ag:
	ng = aO - cH
	nh = 8
	ni = cF + nh
	m.StepsLeft = b - 1
	Fn23042(m, aP, cH, ng, ni)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nk = 0
	*(*uint16)(unsafe.Add(a, uint32(nj+ng<<1+nh))) = uint16(nk)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Cy = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	g0 = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if g0 < nk {
		goto dO
	}
	g1 = g0 >> 5
dP:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nl = g1 - g2
	if nl < 16 {
		cI = nl
		goto ah
	}
	nm = g2 + 14
	if uint32(g1) <= uint32(nm) {
		cI = 15
		goto ah
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if g0&2 != 0 {
		goto dQ
	}
	nn = Cz
dR:
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(nm<<1+nn))))
	if CA&64512 == 55296 {
		goto dS
	}
	no = 15
dT:
	cI = no
ah:
	np = 40
	nq = nj + np
	m.StepsLeft = b - 1
	Fn23042(m, aQ, g2, cI, nq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = nq
	CB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	CC = 0
	*(*uint16)(unsafe.Add(a, uint32(CB+cI<<1+np))) = uint16(CC)
	goto dH
dI:
	nd = Cv
	goto dJ
dK:
	ne = aP + 6
	goto dL
dM:
	nf = aO - 14
	goto dN
dO:
	g1 = Cy
	goto dP
dQ:
	nn = aQ + 6
	goto dR
dS:
	no = 14
	goto dT
af:
	m.StepsLeft = b - 1
	DQ = Fn25000(m, c, F, K, e)
	a = m.M
	b = m.StepsLeft
	DR = m.ExcPending
	if DR != 0 {
		goto a
	}
	od = DQ
	goto dq
dk:
	nr = na
	goto dl
dm:
	ns = I + 6
	goto dn
do:
	CI = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(CI)
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = 25677816
	m.StepsLeft = b - 1
	cJ = Fn24997(m, c, F+1, i+80)
	a = m.M
	b = m.StepsLeft
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	if cJ <= F {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	CK = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	g5 = int32(*(*int16)(unsafe.Add(a, uint32(cK)+4)))
	if g5 < 0 {
		goto dU
	}
	nt = g5 >> 5
dV:
	if uint32(nt) <= uint32(cJ) {
		goto m
	}
	CL = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	if g5&2 != 0 {
		goto dW
	}
	nu = CL
dX:
	CM = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1+nu))))
	if CM != 93 {
		goto m
	}
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if uint32(CN) < 32 {
		goto m
	}
	g6 = cJ + 1
	g7 = 57600464
	g8 = g4
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CO = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.StepsLeft = b - 1
	g9 = Fn23013(m, i+16, CO, -1)
	a = m.M
	b = m.StepsLeft
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if nv&1 != 0 {
		goto dZ
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	if nw&1 == 0 {
		goto d0
	}
d1:
	m.StepsLeft = b - 1
	CV = Fn23021(m, g9)
	a = m.M
	b = m.StepsLeft
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
ai:
	nC = g8 + 1
	if nC != 14 {
		g7 = g7 + 4
		g8 = nC
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 57600520
	hc = i + 80
	l = i + 16
	C3 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(C3)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25677816
	hd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if hd == 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	cL = Fn23270(m, hd)
	a = m.M
	b = m.StepsLeft
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if cL <= 1023 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cL
	nE = nD | -32
d4:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = hd
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cL + 1
d5:
	nF = 0
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(hc)+4)))
	if nG&1 != 0 {
		goto d6
	}
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if nH&1 != 0 {
		hf = nF
		goto aj
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	nI = base.I32_extend16_s(nG)
	if nI < 0 {
		goto d7
	}
	he = nI >> 5
d8:
	C7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	nJ = base.I32_extend16_s(nH)
	if nJ < 0 {
		goto d9
	}
	nK = nJ >> 5
ea:
	if he != nK {
		hf = nF
		goto aj
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C9 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if C9&2 != 0 {
		goto eb
	}
	nL = C8
ec:
	m.StepsLeft = b - 1
	Da = Fn23033(m, hc, nL, he)
	a = m.M
	b = m.StepsLeft
	hf = base.B2i32(Da != 0)
aj:
	nM = hf
ed:
	m.StepsLeft = b - 1
	Db = Fn23021(m, l)
	a = m.M
	b = m.StepsLeft
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Dd
	if nM != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 57600528
	hg = i + 80
	n = i + 16
	nN = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(nN)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25677816
	hh = *(*int32)(unsafe.Add(a, uint32(i+nN)))
	if hh == 0 {
		goto ef
	}
	m.StepsLeft = b - 1
	cM = Fn23270(m, hh)
	a = m.M
	b = m.StepsLeft
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if cM <= 1023 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cM
	nP = nO | -32
eh:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = hh
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(nP)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cM + 1
ei:
	nQ = 0
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(hg)+4)))
	if nR&1 != 0 {
		goto ej
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if nS&1 != 0 {
		hj = nQ
		goto ak
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	nT = base.I32_extend16_s(nR)
	if nT < 0 {
		goto ek
	}
	hi = nT >> 5
el:
	Dm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	nU = base.I32_extend16_s(nS)
	if nU < 0 {
		goto em
	}
	nV = nU >> 5
en:
	if hi != nV {
		hj = nQ
		goto ak
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Do = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if Do&2 != 0 {
		goto eo
	}
	nW = Dn
ep:
	m.StepsLeft = b - 1
	Dp = Fn23033(m, hg, nW, hi)
	a = m.M
	b = m.StepsLeft
	hj = base.B2i32(Dp != 0)
ak:
	nX = hj
eq:
	m.StepsLeft = b - 1
	Dq = Fn23021(m, n)
	a = m.M
	b = m.StepsLeft
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = Ds
	if nX == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Dt = Fn25002(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	Du = m.ExcPending
	if Du != 0 {
		goto a
	}
	Dv = 10247
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Dv)
	m.StepsLeft = b - 1
	Dw = Fn23002(m, Dt, n, 0, 1)
	a = m.M
	b = m.StepsLeft
	Dx = m.ExcPending
	if Dx != 0 {
		goto a
	}
	cS = g6
J:
	m.StepsLeft = b - 1
	DO = Fn23021(m, i+80)
	a = m.M
	b = m.StepsLeft
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	oc = cS
	goto dp
al:
	m.StepsLeft = b - 1
	DJ = Fn25002(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	DL = g8 | 10240
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(DL)
	m.StepsLeft = b - 1
	DM = Fn23002(m, DJ, i+16, 0, 1)
	a = m.M
	b = m.StepsLeft
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	cS = g6
	goto J
m:
	Dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Dy {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8586358
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Dz == 0 {
		goto am
	}
	DA = m.G0
	cN = DA - 16
	m.G0 = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cO != 0 {
		goto er
	}
es:
	m.G0 = cN + 16
am:
	cS = F
	goto J
a:
	m.StepsLeft = b
	return
dU:
	nt = CK
	goto dV
dW:
	nu = cK + 6
	goto dX
dZ:
	CQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	m.StepsLeft = b - 1
	CR = Fn23021(m, g9)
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
	nz = i + 80
	CX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if hb&2 != 0 {
		goto eu
	}
	nA = CX
ev:
	CY = *(*int32)(unsafe.Add(a, uint32(nz)+16))
	CZ = int32(*(*uint16)(unsafe.Add(a, uint32(nz)+4)))
	if CZ&2 != 0 {
		goto ew
	}
	nB = CY
ex:
	m.StepsLeft = b - 1
	C0 = Fn26273(m, nB, nA, ha<<1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C1 = Fn23021(m, g9)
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
	nx = base.I32_extend16_s(nv)
	if nx < 0 {
		goto ey
	}
	ha = nx >> 5
ez:
	CU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hb = base.I32_extend16_s(nw)
	if hb < 0 {
		goto eA
	}
	ny = hb >> 5
eB:
	if ha == ny {
		goto et
	}
	goto d1
ey:
	ha = CT
	goto ez
eA:
	ny = CU
	goto eB
eu:
	nA = i + 22
	goto ev
ew:
	nB = i + 86
	goto ex
d2:
	C4 = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(C4)
	goto d5
d3:
	nE = nD&31 | cL<<5
	goto d4
d6:
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	nM = C5 & 1
	goto ed
d7:
	he = C6
	goto d8
d9:
	nK = C7
	goto ea
eb:
	nL = i + 22
	goto ec
ee:
	m.StepsLeft = b - 1
	De = Fn25002(m, K, 65534)
	a = m.M
	b = m.StepsLeft
	Df = m.ExcPending
	if Df != 0 {
		goto a
	}
	Dg = 10249
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(Dg)
	m.StepsLeft = b - 1
	Dh = Fn23002(m, De, l, 0, 1)
	a = m.M
	b = m.StepsLeft
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	cS = g6
	goto J
ef:
	Dj = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(Dj)
	goto ei
eg:
	nP = nO&31 | cM<<5
	goto eh
ej:
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	nX = Dk & 1
	goto eq
ek:
	hi = Dl
	goto el
em:
	nV = Dm
	goto en
eo:
	nW = i + 22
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
	DB = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hk = int32(*(*int16)(unsafe.Add(a, uint32(aS)+4)))
	if hk < 0 {
		goto eC
	}
	nY = hk >> 5
eD:
	if uint32(nY) <= uint32(cP) {
		cQ = cP
		goto an
	}
	DC = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if hk&2 != 0 {
		goto eE
	}
	nZ = DC
eF:
	DD = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1+nZ))))
	if DD&64512 == 56320 {
		goto eG
	}
	n0 = cP
eH:
	cQ = n0
an:
	n1 = aR - cQ
	n2 = 8
	n3 = cO + n2
	m.StepsLeft = b - 1
	Fn23042(m, aS, cQ, n1, n3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n5 = 0
	*(*uint16)(unsafe.Add(a, uint32(n4+n1<<1+n2))) = uint16(n5)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	DE = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hl = int32(*(*int16)(unsafe.Add(a, uint32(aT)+4)))
	if hl < n5 {
		goto eI
	}
	hm = hl >> 5
eJ:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n6 = hm - hn
	if n6 < 16 {
		cR = n6
		goto ao
	}
	n7 = hn + 14
	if uint32(hm) <= uint32(n7) {
		cR = 15
		goto ao
	}
	DF = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if hl&2 != 0 {
		goto eK
	}
	n8 = DF
eL:
	DG = int32(*(*uint16)(unsafe.Add(a, uint32(n7<<1+n8))))
	if DG&64512 == 55296 {
		goto eM
	}
	n9 = 15
eN:
	cR = n9
ao:
	oa = 40
	ob = n4 + oa
	m.StepsLeft = b - 1
	Fn23042(m, aT, hn, cR, ob)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = ob
	DH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	DI = 0
	*(*uint16)(unsafe.Add(a, uint32(DH+cR<<1+oa))) = uint16(DI)
	goto es
eC:
	nY = DB
	goto eD
eE:
	nZ = aS + 6
	goto eF
eG:
	n0 = aR - 14
	goto eH
eI:
	hm = DE
	goto eJ
eK:
	n8 = aT + 6
	goto eL
eM:
	n9 = 14
	goto eN
dr:
	DW = m.G0
	cT = DW - 16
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
	DX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ho = int32(*(*int16)(unsafe.Add(a, uint32(aV)+4)))
	if ho < 0 {
		goto eQ
	}
	of = ho >> 5
eR:
	if uint32(of) <= uint32(cV) {
		cW = cV
		goto ap
	}
	DY = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if ho&2 != 0 {
		goto eS
	}
	og = DY
eT:
	DZ = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1+og))))
	if DZ&64512 == 56320 {
		goto eU
	}
	oh = cV
eV:
	cW = oh
ap:
	oi = aU - cW
	oj = 8
	ok = cU + oj
	m.StepsLeft = b - 1
	Fn23042(m, aV, cW, oi, ok)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(c)+20))
	om = 0
	*(*uint16)(unsafe.Add(a, uint32(ol+oi<<1+oj))) = uint16(om)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D0 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hp = int32(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if hp < om {
		goto eW
	}
	hq = hp >> 5
eX:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	on = hq - hr
	if on < 16 {
		cX = on
		goto aq
	}
	oo = hr + 14
	if uint32(hq) <= uint32(oo) {
		cX = 15
		goto aq
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if hp&2 != 0 {
		goto eY
	}
	op = D1
eZ:
	D2 = int32(*(*uint16)(unsafe.Add(a, uint32(oo<<1+op))))
	if D2&64512 == 55296 {
		goto e0
	}
	oq = 15
e1:
	cX = oq
aq:
	or = 40
	os = ol + or
	m.StepsLeft = b - 1
	Fn23042(m, aW, hr, cX, os)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = os
	D3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D4 = 0
	*(*uint16)(unsafe.Add(a, uint32(D3+cX<<1+or))) = uint16(D4)
	goto eP
eQ:
	of = DX
	goto eR
eS:
	og = aV + 6
	goto eT
eU:
	oh = aU - 14
	goto eV
eW:
	hq = D0
	goto eX
eY:
	op = aW + 6
	goto eZ
e0:
	oq = 14
	goto e1
I:
	Ht = m.G0
	dW = Ht - 16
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8597675
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Hs == 0 {
		goto f
	}
	goto I
ar:
	goto e4
K:
	m.StepsLeft = b - 1
	Hq = Fn24996(m, c, e)
	a = m.M
	b = m.StepsLeft
	Hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if Hr <= 0 {
		aX = Hq
		aY = iS
		goto dt
	}
	goto f
du:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D9 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	hs = int32(*(*int16)(unsafe.Add(a, uint32(cZ)+4)))
	if hs < 0 {
		goto e5
	}
	ag = hs >> 5
e6:
	if base.B2i32(ag <= cY)|base.B2i32(uint32(ag) <= uint32(cY)) != 0 {
		goto ar
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	if hs&2 != 0 {
		goto e7
	}
	ot = Ea
e8:
	ou = cY<<1 + ot
	Eb = int32(*(*uint16)(unsafe.Add(a, uint32(ou))))
	if Eb != 35 {
		goto ar
	}
	ht = cY + 1
	if ht < ag {
		goto e9
	}
	ox = ht
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ox
	iS = aY
	goto K
e5:
	ag = D9
	goto e6
e7:
	ot = cZ + 6
	goto e8
e9:
	c0 = ht
	hu = ou + 2
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c0) < uint32(ag) {
		goto fc
	}
fd:
	ow = c0 + 1
	if ag != ow {
		c0 = ow
		hu = hu + 2
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	iS = aY
	goto K
fe:
	ox = c0 + 1
	goto fa
fc:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	if int32(1)<<(uint(c1)%32)&13312 != 0 {
		goto ff
	}
	ov = 0
fg:
	if ov|(base.B2i32(c1 == 133)|base.B2i32(uint32(c1-8232) < 2)) != 0 {
		goto fe
	}
	goto fd
ff:
	ov = base.B2i32(uint32(c1) <= 13)
	goto fg
H:
	Ee = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = Ee + int32(uint32(aX)>>8)
	if aX&16 == 0 {
		goto fh
	}
	Fa = m.G0
	h = Fa - 192
	m.G0 = h
	pd = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+132)) = uint16(pd)
	pe = 25677816
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = pe
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(pd)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = pe
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fb = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	hT = int32(*(*int16)(unsafe.Add(a, uint32(hS)+4)))
	if hT < 0 {
		goto fi
	}
	hU = hT >> 5
fj:
	if hU <= a0 {
		h3 = a0
		goto as
	}
	hV = a0 << 1
	pf = hU
	dg = a0
	hW = hS
	pg = hT
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dg) < uint32(pf) {
		goto fl
	}
	ay = 65535
fm:
	hX = 0
	if ay < hX {
		hY = hX
		goto at
	}
	if uint32(ay) <= 255 {
		goto fn
	}
	if 27 < uint32(ay-8206) {
		hY = hX
		goto at
	}
	hY = base.B2i32(uint32(ay-8232) < 4294967272)
at:
	pi = hY
fo:
	if pi == 0 {
		h3 = dg
		goto as
	}
	hZ = dg + 1
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ff = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	h1 = int32(*(*int16)(unsafe.Add(a, uint32(h0)+4)))
	if h1 < 0 {
		goto fp
	}
	h2 = h1 >> 5
fq:
	if hZ < h2 {
		hV = hV + 2
		pf = h2
		dg = hZ
		hW = h0
		pg = h1
		goto fk
	}
	h3 = hZ
as:
	m.StepsLeft = b - 1
	Fg = Fn25001(m, c, h3, h - -64, e)
	a = m.M
	b = m.StepsLeft
	Fh = m.ExcPending
	if Fh != 0 {
		goto a
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Fi {
		goto b
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if 32 <= uint32(pj) {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8661663
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Hb == 0 {
		goto b
	}
	Hc = m.G0
	dR = Hc - 16
	m.G0 = dR
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dS != 0 {
		goto fs
	}
ft:
	m.G0 = dR + 16
b:
	m.StepsLeft = b - 1
	Hl = Fn23021(m, h - -64)
	a = m.M
	b = m.StepsLeft
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Hn = Fn23021(m, h+128)
	a = m.M
	b = m.StepsLeft
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	m.G0 = h + 192
fu:
	rs = 0
	Hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if rs < Hp {
		goto f
	}
	iS = rs
	goto K
dv:
	if aZ == af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8597567
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ec = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ec == 0 {
		goto f
	}
	goto I
fh:
	Ef = m.G0
	j = Ef - 192
	m.G0 = j
	hv = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+132)) = uint16(hv)
	hw = 25677816
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = hw
	*(*uint16)(unsafe.Add(a, uint32(j)+68)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = hw
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(j))) = hw
	hx = j - -64
	m.StepsLeft = b - 1
	ax = Fn25000(m, c, a0, hx, e)
	a = m.M
	b = m.StepsLeft
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Eh {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ei = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	hy = int32(*(*int16)(unsafe.Add(a, uint32(c2)+4)))
	if hy < 0 {
		goto fv
	}
	hz = hy >> 5
fw:
	if base.B2i32(hz <= ax)|base.B2i32(uint32(hz) <= uint32(ax)) != 0 {
		c4 = ax
		goto L
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if hy&2 != 0 {
		goto fx
	}
	oy = Ej
fy:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1+oy))))
	if oz == 124 {
		goto fz
	}
	hC = ax
	oB = oz
fA:
	if oB&65535 != 47 {
		c4 = hC
		goto L
	}
	m.StepsLeft = b - 1
	Er = Fn25000(m, c, hC+1, j, e)
	a = m.M
	b = m.StepsLeft
	Es = m.ExcPending
	if Es != 0 {
		goto a
	}
	c4 = Er
L:
	Et = int32(*(*uint16)(unsafe.Add(a, uint32(j)+132)))
	if uint32(Et) < 32 {
		goto au
	}
	hD = j + 128
	oC = 0
	Eu = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	hE = int32(*(*int16)(unsafe.Add(a, uint32(hD)+4)))
	if hE < oC {
		goto fB
	}
	hF = hE >> 5
fC:
	if uint32(hF) <= uint32(oC) {
		a2 = 65535
		goto u
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(hD)+16))
	if hE&2 != 0 {
		goto fD
	}
	hG = Ev
fE:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(hG+0))))
	if ah&63488 != 55296 {
		a2 = ah
		goto u
	}
	if ah&1024 == 0 {
		goto fF
	}
	a2 = ah
u:
	oE = a2
fG:
	c5 = j - -64
	oF = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	hH = int32(*(*int16)(unsafe.Add(a, uint32(c5)+4)))
	if hH < oF {
		goto fH
	}
	hI = hH >> 5
fI:
	if uint32(hI) <= uint32(oF) {
		a3 = 65535
		goto v
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	if hH&2 != 0 {
		goto fJ
	}
	hJ = Ex
fK:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(hJ+0))))
	if ai&63488 != 55296 {
		a3 = ai
		goto v
	}
	if ai&1024 == 0 {
		goto fL
	}
	a3 = ai
v:
	oH = a3
fM:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ey = *(*int32)(unsafe.Add(a, uint32(oI)))
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+60))
	m.StepsLeft = b - 1
	EA = m.T0[Ez].(func(*base.Module, int32, int32) int32)(m, oI, oE)
	a = m.M
	b = m.StepsLeft
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	if EA != 0 {
		goto fN
	}
fO:
	EG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < EG {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8398649
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	EH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if EH == 0 {
		goto n
	}
	EI = m.G0
	c6 = EI - 16
	m.G0 = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c7 != 0 {
		goto fP
	}
fQ:
	m.G0 = c6 + 16
n:
	m.StepsLeft = b - 1
	E4 = Fn23021(m, j)
	a = m.M
	b = m.StepsLeft
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E6 = Fn23021(m, j - -64)
	a = m.M
	b = m.StepsLeft
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E8 = Fn23021(m, j+128)
	a = m.M
	b = m.StepsLeft
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	m.G0 = j + 192
	goto fu
fv:
	hz = Ei
	goto fw
fx:
	oy = c2 + 6
	goto fy
fz:
	m.StepsLeft = b - 1
	Ek = Fn23027(m, j+128, hx)
	a = m.M
	b = m.StepsLeft
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn25000(m, c, ax+1, hx, e)
	a = m.M
	b = m.StepsLeft
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	En = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < En {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	hA = int32(*(*int16)(unsafe.Add(a, uint32(c3)+4)))
	if hA < 0 {
		goto fR
	}
	hB = hA >> 5
fS:
	if base.B2i32(hB <= a1)|base.B2i32(uint32(hB) <= uint32(a1)) != 0 {
		c4 = a1
		goto L
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if hA&2 != 0 {
		goto fT
	}
	oA = Ep
fU:
	Eq = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1+oA))))
	hC = a1
	oB = Eq
	goto fA
fR:
	hB = Eo
	goto fS
fT:
	oA = c3 + 6
	goto fU
au:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ER = *(*int32)(unsafe.Add(a, uint32(oY)))
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+16))
	m.StepsLeft = b - 1
	m.T0[ES].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, oY, aZ, j+128, j - -64, j, c+24, e)
	a = m.M
	b = m.StepsLeft
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	EU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < EU {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c4
	goto n
fB:
	hF = Eu
	goto fC
fD:
	hG = j + 134
	goto fE
fF:
	if 1 == hF {
		a2 = ah
		goto u
	}
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(hG+2))))
	if oD&64512 != 56320 {
		a2 = ah
		goto u
	}
	oE = ah<<10 + oD - 56613888
	goto fG
fH:
	hI = Ew
	goto fI
fJ:
	hJ = c5 + 6
	goto fK
fL:
	if 1 == hI {
		a3 = ai
		goto v
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(hJ+2))))
	if oG&64512 != 56320 {
		a3 = ai
		goto v
	}
	oH = ai<<10 + oG - 56613888
	goto fM
fN:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EC = *(*int32)(unsafe.Add(a, uint32(oJ)))
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+60))
	m.StepsLeft = b - 1
	EE = m.T0[ED].(func(*base.Module, int32, int32) int32)(m, oJ, oH)
	a = m.M
	b = m.StepsLeft
	EF = m.ExcPending
	if EF != 0 {
		goto a
	}
	if EE != 0 {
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
	EJ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hK = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if hK < 0 {
		goto fX
	}
	oK = hK >> 5
fY:
	if uint32(oK) <= uint32(c8) {
		c9 = c8
		goto av
	}
	EK = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if hK&2 != 0 {
		goto fZ
	}
	oL = EK
f0:
	EL = int32(*(*uint16)(unsafe.Add(a, uint32(c8<<1+oL))))
	if EL&64512 == 56320 {
		goto f1
	}
	oM = c8
f2:
	c9 = oM
av:
	oN = a4 - c9
	oO = 8
	oP = c7 + oO
	m.StepsLeft = b - 1
	Fn23042(m, a5, c9, oN, oP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oR = 0
	*(*uint16)(unsafe.Add(a, uint32(oQ+oN<<1+oO))) = uint16(oR)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EM = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hL = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if hL < oR {
		goto f3
	}
	hM = hL >> 5
f4:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oS = hM - hN
	if oS < 16 {
		da = oS
		goto aw
	}
	oT = hN + 14
	if uint32(hM) <= uint32(oT) {
		da = 15
		goto aw
	}
	EN = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if hL&2 != 0 {
		goto f5
	}
	oU = EN
f6:
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(oT<<1+oU))))
	if EO&64512 == 55296 {
		goto f7
	}
	oV = 15
f8:
	da = oV
aw:
	oW = 40
	oX = oQ + oW
	m.StepsLeft = b - 1
	Fn23042(m, a6, hN, da, oX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = oX
	EP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	EQ = 0
	*(*uint16)(unsafe.Add(a, uint32(EP+da<<1+oW))) = uint16(EQ)
	goto fQ
fX:
	oK = EJ
	goto fY
fZ:
	oL = a5 + 6
	goto f0
f1:
	oM = a4 - 14
	goto f2
f3:
	hM = EM
	goto f4
f5:
	oU = a6 + 6
	goto f6
f7:
	oV = 14
	goto f8
fV:
	EV = m.G0
	db = EV - 16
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
	EW = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	hO = int32(*(*int16)(unsafe.Add(a, uint32(a8)+4)))
	if hO < 0 {
		goto gb
	}
	oZ = hO >> 5
gc:
	if uint32(oZ) <= uint32(dd) {
		de = dd
		goto ax
	}
	EX = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if hO&2 != 0 {
		goto gd
	}
	o0 = EX
ge:
	EY = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1+o0))))
	if EY&64512 == 56320 {
		goto gf
	}
	o1 = dd
gg:
	de = o1
ax:
	o2 = a7 - de
	o3 = 8
	o4 = dc + o3
	m.StepsLeft = b - 1
	Fn23042(m, a8, de, o2, o4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o6 = 0
	*(*uint16)(unsafe.Add(a, uint32(o5+o2<<1+o3))) = uint16(o6)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EZ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hP = int32(*(*int16)(unsafe.Add(a, uint32(a9)+4)))
	if hP < o6 {
		goto gh
	}
	hQ = hP >> 5
gi:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	o7 = hQ - hR
	if o7 < 16 {
		df = o7
		goto ay
	}
	o8 = hR + 14
	if uint32(hQ) <= uint32(o8) {
		df = 15
		goto ay
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if hP&2 != 0 {
		goto gj
	}
	o9 = E0
gk:
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(o8<<1+o9))))
	if E1&64512 == 55296 {
		goto gl
	}
	pa = 15
gm:
	df = pa
ay:
	pb = 40
	pc = o5 + pb
	m.StepsLeft = b - 1
	Fn23042(m, a9, hR, df, pc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = pc
	E2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E3 = 0
	*(*uint16)(unsafe.Add(a, uint32(E2+df<<1+pb))) = uint16(E3)
	goto ga
gb:
	oZ = EW
	goto gc
gd:
	o0 = a8 + 6
	goto ge
gf:
	o1 = a7 - 14
	goto gg
gh:
	hQ = EZ
	goto gi
gj:
	o9 = a9 + 6
	goto gk
gl:
	pa = 14
	goto gm
fi:
	hU = Fb
	goto fj
fl:
	Fc = *(*int32)(unsafe.Add(a, uint32(hW)+16))
	if pg&2 != 0 {
		goto gn
	}
	ph = Fc
gp:
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(ph+hV))))
	ay = Fd
	goto fm
gn:
	ph = hW + 6
	goto gp
fn:
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[121]))))
	pi = int32(uint32(Fe)>>2) & 1
	goto fo
fp:
	h2 = Ff
	goto fq
fr:
	pk = c + 24
	N = Fg
	h4 = 0
	pl = pj
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(h)+72))
	pm = base.I32_extend16_s(pl)
	if pm < 0 {
		goto gr
	}
	pn = pm >> 5
gs:
	if h4 < pn {
		goto gt
	}
	ds = -1
gu:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FT = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	ih = int32(*(*int16)(unsafe.Add(a, uint32(dt)+4)))
	if ih < 0 {
		goto gv
	}
	ii = ih >> 5
gw:
	if base.B2i32(ii <= N)|base.B2i32(uint32(ii) <= uint32(N)) != 0 {
		goto az
	}
	FU = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	if ih&2 != 0 {
		goto gx
	}
	p4 = FU
gy:
	FV = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1+p4))))
	if FV != 45 {
		goto az
	}
	if ds < 0 {
		goto gz
	}
	m.StepsLeft = b - 1
	F7 = Fn25001(m, c, N+1, h - -64, e)
	a = m.M
	b = m.StepsLeft
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
	F9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < F9 {
		goto b
	}
	Ga = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	if uint32(Ga) <= 31 {
		goto gA
	}
	dE = h - -64
	qx = 0
	Gl = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	ir = int32(*(*int16)(unsafe.Add(a, uint32(dE)+4)))
	if ir < qx {
		goto gB
	}
	is = ir >> 5
gC:
	if uint32(is) <= uint32(qx) {
		bm = 65535
		goto w
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	if ir&2 != 0 {
		goto gD
	}
	it = Gm
gE:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(it+0))))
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
	Gy = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(Gy)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677816
	iy = ds
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF == iy {
		goto gJ
	}
	qN = *(*int32)(unsafe.Add(a, uint32(c)))
	iz = iy + 1
	Gz = *(*int32)(unsafe.Add(a, uint32(qN)))
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+68))
	m.StepsLeft = b - 1
	GB = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, qN, iz)
	a = m.M
	b = m.StepsLeft
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	if GB == 0 {
		goto gK
	}
	if iz&2147481600 == 55296 {
		goto gL
	}
	qO = iz - 65533
	if uint32(qO) <= 2 {
		goto gM
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if GJ&1 != 0 {
		goto gN
	}
gO:
	qP = 0
	GL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	qQ = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if qQ < qP {
		goto gP
	}
	qR = qQ >> 5
gQ:
	qS = qO + 65533
	m.StepsLeft = b - 1
	Fn23056(m, h, qP, qR, qS)
	a = m.M
	b = m.StepsLeft
	GM = m.ExcPending
	if GM != 0 {
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qU = h + 128
	GN = *(*int32)(unsafe.Add(a, uint32(qT)))
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+16))
	m.StepsLeft = b - 1
	m.T0[GO].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, qT, aZ, qU, h, qU, pk, e)
	a = m.M
	b = m.StepsLeft
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	GQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if GQ <= 0 {
		iy = qS
		goto gI
	}
M:
	GR = m.G0
	dL = GR - 16
	m.G0 = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dM != 0 {
		goto gR
	}
gS:
	m.G0 = dL + 16
i:
	m.StepsLeft = b - 1
	G1 = Fn23021(m, h)
	a = m.M
	b = m.StepsLeft
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
	goto b
gT:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G6 = *(*int32)(unsafe.Add(a, uint32(iE)+8))
	iF = int32(*(*int16)(unsafe.Add(a, uint32(iE)+4)))
	if iF < 0 {
		goto gU
	}
	iG = iF >> 5
gV:
	if iG <= N {
		iN = N
		goto aA
	}
	dQ = N
	iH = iE
	ra = iF
	iI = N << 1
	rb = iG
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dQ) < uint32(rb) {
		goto gX
	}
	rd = 65535
gY:
	m.StepsLeft = b - 1
	G9 = Fn22150(m, rd)
	a = m.M
	b = m.StepsLeft
	if G9 == 0 {
		iN = dQ
		goto aA
	}
	iJ = dQ + 1
	iK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ha = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iL = int32(*(*int16)(unsafe.Add(a, uint32(iK)+4)))
	if iL < 0 {
		goto gZ
	}
	iM = iL >> 5
g0:
	if iJ < iM {
		dQ = iJ
		iH = iK
		ra = iL
		iI = iI + 2
		rb = iM
		goto gW
	}
	iN = iJ
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iN
	goto b
gr:
	pn = Fj
	goto gs
gt:
	az = h4
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = h - -64
	Fk = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	h5 = int32(*(*int16)(unsafe.Add(a, uint32(dh)+4)))
	if h5 < 0 {
		goto g2
	}
	h6 = h5 >> 5
g3:
	if uint32(h6) <= uint32(az) {
		aj = 65535
		goto j
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	if h5&2 != 0 {
		goto g4
	}
	h7 = Fl
g5:
	po = h7 + az<<1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(po))))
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
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(po-2))))
	if pr&64512 != 55296 {
		aj = O
		goto j
	}
	aj = O + pr<<10 - 56613888
j:
	P = aj
g7:
	ps = *(*int32)(unsafe.Add(a, uint32(c)))
	Fm = *(*int32)(unsafe.Add(a, uint32(ps)))
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+68))
	m.StepsLeft = b - 1
	Fo = m.T0[Fn].(func(*base.Module, int32, int32) int32)(m, ps, P)
	a = m.M
	b = m.StepsLeft
	Fp = m.ExcPending
	if Fp != 0 {
		goto a
	}
	if Fo == 0 {
		goto g8
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pI = h + 128
	FB = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(FB)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25677816
	if uint32(P) <= 65535 {
		goto g9
	}
	if 1114111 < uint32(P) {
		goto ha
	}
	FC = int32(uint32(P)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(FC)
	pJ = P&1023 | -9216
	pK = 8
	pL = 66
hb:
	*(*uint16)(unsafe.Add(a, uint32(h+pK))) = uint16(pJ)
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(pL)
ha:
	FD = *(*int32)(unsafe.Add(a, uint32(pH)))
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+16))
	m.StepsLeft = b - 1
	m.T0[FE].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, pH, aZ, pI, h, pI, pk, e)
	a = m.M
	b = m.StepsLeft
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	FG = Fn23021(m, h)
	a = m.M
	b = m.StepsLeft
	FH = m.ExcPending
	if FH != 0 {
		goto a
	}
	FI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < FI {
		goto hc
	}
	if uint32(P) < 65536 {
		goto hd
	}
	p0 = 2
he:
	p1 = p0 + az
	FS = *(*int32)(unsafe.Add(a, uint32(h)+72))
	p2 = int32(*(*int16)(unsafe.Add(a, uint32(h)+68)))
	if p2 < 0 {
		goto hf
	}
	p3 = p2 >> 5
hg:
	if p1 < p3 {
		az = p1
		goto g1
	}
	ds = P
	goto gu
g2:
	h6 = Fk
	goto g3
g4:
	h7 = dh + 6
	goto g5
g6:
	pp = az + 1
	if pp == h6 {
		aj = O
		goto j
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(h7+pp<<1))))
	if pq&64512 != 56320 {
		aj = O
		goto j
	}
	P = O<<10 + pq - 56613888
	goto g7
g8:
	Fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Fq {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8435601
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Fr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Fr == 0 {
		goto b
	}
	Fs = m.G0
	di = Fs - 16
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
	Ft = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	h8 = int32(*(*int16)(unsafe.Add(a, uint32(bb)+4)))
	if h8 < 0 {
		goto hj
	}
	pt = h8 >> 5
hk:
	if uint32(pt) <= uint32(dk) {
		dl = dk
		goto aB
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if h8&2 != 0 {
		goto hl
	}
	pu = Fu
hm:
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1+pu))))
	if Fv&64512 == 56320 {
		goto hn
	}
	pv = dk
ho:
	dl = pv
aB:
	pw = ba - dl
	px = 8
	py = dj + px
	m.StepsLeft = b - 1
	Fn23042(m, bb, dl, pw, py)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pA = 0
	*(*uint16)(unsafe.Add(a, uint32(pz+pw<<1+px))) = uint16(pA)
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	h9 = int32(*(*int16)(unsafe.Add(a, uint32(bc)+4)))
	if h9 < pA {
		goto hp
	}
	ia = h9 >> 5
hq:
	ib = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pB = ia - ib
	if pB < 16 {
		dm = pB
		goto aC
	}
	pC = ib + 14
	if uint32(ia) <= uint32(pC) {
		dm = 15
		goto aC
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if h9&2 != 0 {
		goto hr
	}
	pD = Fx
hs:
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(pC<<1+pD))))
	if Fy&64512 == 55296 {
		goto ht
	}
	pE = 15
hu:
	dm = pE
aC:
	pF = 40
	pG = pz + pF
	m.StepsLeft = b - 1
	Fn23042(m, bc, ib, dm, pG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = pG
	Fz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	FA = 0
	*(*uint16)(unsafe.Add(a, uint32(Fz+dm<<1+pF))) = uint16(FA)
	goto hi
hj:
	pt = Ft
	goto hk
hl:
	pu = bb + 6
	goto hm
hn:
	pv = ba - 14
	goto ho
hp:
	ia = Fw
	goto hq
hr:
	pD = bc + 6
	goto hs
ht:
	pE = 14
	goto hu
g9:
	pJ = P
	pK = 6
	pL = 34
	goto hb
hc:
	FJ = m.G0
	dn = FJ - 16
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
	FK = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ic = int32(*(*int16)(unsafe.Add(a, uint32(be)+4)))
	if ic < 0 {
		goto hx
	}
	pM = ic >> 5
hy:
	if uint32(pM) <= uint32(dp) {
		dq = dp
		goto aD
	}
	FL = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if ic&2 != 0 {
		goto hz
	}
	pN = FL
hA:
	FM = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1+pN))))
	if FM&64512 == 56320 {
		goto hB
	}
	pO = dp
hC:
	dq = pO
aD:
	pP = bd - dq
	pQ = 8
	pR = do + pQ
	m.StepsLeft = b - 1
	Fn23042(m, be, dq, pP, pR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pT = 0
	*(*uint16)(unsafe.Add(a, uint32(pS+pP<<1+pQ))) = uint16(pT)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	FN = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	id = int32(*(*int16)(unsafe.Add(a, uint32(bf)+4)))
	if id < pT {
		goto hD
	}
	ie = id >> 5
hE:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pU = ie - ig
	if pU < 16 {
		dr = pU
		goto aE
	}
	pV = ig + 14
	if uint32(ie) <= uint32(pV) {
		dr = 15
		goto aE
	}
	FO = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if id&2 != 0 {
		goto hF
	}
	pW = FO
hG:
	FP = int32(*(*uint16)(unsafe.Add(a, uint32(pV<<1+pW))))
	if FP&64512 == 55296 {
		goto hH
	}
	pX = 15
hI:
	dr = pX
aE:
	pY = 40
	pZ = pS + pY
	m.StepsLeft = b - 1
	Fn23042(m, bf, ig, dr, pZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = pZ
	FQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	FR = 0
	*(*uint16)(unsafe.Add(a, uint32(FQ+dr<<1+pY))) = uint16(FR)
	goto hw
hx:
	pM = FK
	goto hy
hz:
	pN = be + 6
	goto hA
hB:
	pO = bd - 14
	goto hC
hD:
	ie = FN
	goto hE
hF:
	pW = bf + 6
	goto hG
hH:
	pX = 14
	goto hI
hd:
	p0 = 1
	goto he
hf:
	p3 = FS
	goto hg
az:
	goto gT
gv:
	ii = FT
	goto gw
gx:
	p4 = dt + 6
	goto gy
gz:
	FW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < FW {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8661515
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	FX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if FX == 0 {
		goto b
	}
	FY = m.G0
	du = FY - 16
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
	FZ = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ij = int32(*(*int16)(unsafe.Add(a, uint32(bh)+4)))
	if ij < 0 {
		goto hL
	}
	p5 = ij >> 5
hM:
	if uint32(p5) <= uint32(dw) {
		dx = dw
		goto aF
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if ij&2 != 0 {
		goto hN
	}
	p6 = F0
hO:
	F1 = int32(*(*uint16)(unsafe.Add(a, uint32(dw<<1+p6))))
	if F1&64512 == 56320 {
		goto hP
	}
	p7 = dw
hQ:
	dx = p7
aF:
	p8 = bg - dx
	p9 = 8
	qa = dv + p9
	m.StepsLeft = b - 1
	Fn23042(m, bh, dx, p8, qa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qc = 0
	*(*uint16)(unsafe.Add(a, uint32(qb+p8<<1+p9))) = uint16(qc)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ik = int32(*(*int16)(unsafe.Add(a, uint32(bi)+4)))
	if ik < qc {
		goto hR
	}
	il = ik >> 5
hS:
	im = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qd = il - im
	if qd < 16 {
		dy = qd
		goto aG
	}
	qe = im + 14
	if uint32(il) <= uint32(qe) {
		dy = 15
		goto aG
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if ik&2 != 0 {
		goto hT
	}
	qf = F3
hU:
	F4 = int32(*(*uint16)(unsafe.Add(a, uint32(qe<<1+qf))))
	if F4&64512 == 55296 {
		goto hV
	}
	qg = 15
hW:
	dy = qg
aG:
	qh = 40
	qi = qb + qh
	m.StepsLeft = b - 1
	Fn23042(m, bi, im, dy, qi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = qi
	F5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F6 = 0
	*(*uint16)(unsafe.Add(a, uint32(F5+dy<<1+qh))) = uint16(F6)
	goto hK
hL:
	p5 = FZ
	goto hM
hN:
	p6 = bh + 6
	goto hO
hP:
	p7 = bg - 14
	goto hQ
hR:
	il = F2
	goto hS
hT:
	qf = bi + 6
	goto hU
hV:
	qg = 14
	goto hW
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8661562
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Gb == 0 {
		goto b
	}
	Gc = m.G0
	dz = Gc - 16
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
	Gd = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	in = int32(*(*int16)(unsafe.Add(a, uint32(bk)+4)))
	if in < 0 {
		goto hZ
	}
	qj = in >> 5
h0:
	if uint32(qj) <= uint32(dB) {
		dC = dB
		goto aH
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if in&2 != 0 {
		goto h1
	}
	qk = Ge
h2:
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1+qk))))
	if Gf&64512 == 56320 {
		goto h3
	}
	ql = dB
h4:
	dC = ql
aH:
	qm = bj - dC
	qn = 8
	qo = dA + qn
	m.StepsLeft = b - 1
	Fn23042(m, bk, dC, qm, qo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qq = 0
	*(*uint16)(unsafe.Add(a, uint32(qp+qm<<1+qn))) = uint16(qq)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gg = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	io = int32(*(*int16)(unsafe.Add(a, uint32(bl)+4)))
	if io < qq {
		goto h5
	}
	ip = io >> 5
h6:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qr = ip - iq
	if qr < 16 {
		dD = qr
		goto aI
	}
	qs = iq + 14
	if uint32(ip) <= uint32(qs) {
		dD = 15
		goto aI
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if io&2 != 0 {
		goto h7
	}
	qt = Gh
h8:
	Gi = int32(*(*uint16)(unsafe.Add(a, uint32(qs<<1+qt))))
	if Gi&64512 == 55296 {
		goto h9
	}
	qu = 15
ia:
	dD = qu
aI:
	qv = 40
	qw = qp + qv
	m.StepsLeft = b - 1
	Fn23042(m, bl, iq, dD, qw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = qw
	Gj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gk = 0
	*(*uint16)(unsafe.Add(a, uint32(Gj+dD<<1+qv))) = uint16(Gk)
	goto hY
hZ:
	qj = Gd
	goto h0
h1:
	qk = bk + 6
	goto h2
h3:
	ql = bj - 14
	goto h4
h5:
	ip = Gg
	goto h6
h7:
	qt = bl + 6
	goto h8
h9:
	qu = 14
	goto ia
gB:
	is = Gl
	goto gC
gD:
	it = dE + 6
	goto gE
gF:
	if 1 == is {
		bm = ak
		goto w
	}
	qy = int32(*(*uint16)(unsafe.Add(a, uint32(it+2))))
	if qy&64512 != 56320 {
		bm = ak
		goto w
	}
	dF = ak<<10 + qy - 56613888
	goto gG
gH:
	Gn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Gn {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8661607
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Go = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Go == 0 {
		goto b
	}
	Gp = m.G0
	dG = Gp - 16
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
	Gq = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	iu = int32(*(*int16)(unsafe.Add(a, uint32(bo)+4)))
	if iu < 0 {
		goto id
	}
	qz = iu >> 5
ie:
	if uint32(qz) <= uint32(dI) {
		dJ = dI
		goto aJ
	}
	Gr = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if iu&2 != 0 {
		goto ig
	}
	qA = Gr
ih:
	Gs = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1+qA))))
	if Gs&64512 == 56320 {
		goto ii
	}
	qB = dI
ij:
	dJ = qB
aJ:
	qC = bn - dJ
	qD = 8
	qE = dH + qD
	m.StepsLeft = b - 1
	Fn23042(m, bo, dJ, qC, qE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qG = 0
	*(*uint16)(unsafe.Add(a, uint32(qF+qC<<1+qD))) = uint16(qG)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Gt = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	iv = int32(*(*int16)(unsafe.Add(a, uint32(bp)+4)))
	if iv < qG {
		goto ik
	}
	iw = iv >> 5
il:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qH = iw - ix
	if qH < 16 {
		dK = qH
		goto aK
	}
	qI = ix + 14
	if uint32(iw) <= uint32(qI) {
		dK = 15
		goto aK
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if iv&2 != 0 {
		goto im
	}
	qJ = Gu
in:
	Gv = int32(*(*uint16)(unsafe.Add(a, uint32(qI<<1+qJ))))
	if Gv&64512 == 55296 {
		goto io
	}
	qK = 15
ip:
	dK = qK
aK:
	qL = 40
	qM = qF + qL
	m.StepsLeft = b - 1
	Fn23042(m, bp, ix, dK, qM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = qM
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gx = 0
	*(*uint16)(unsafe.Add(a, uint32(Gw+dK<<1+qL))) = uint16(Gx)
	goto ic
id:
	qz = Gq
	goto ie
ig:
	qA = bo + 6
	goto ih
ii:
	qB = bn - 14
	goto ij
ik:
	iw = Gt
	goto il
im:
	qJ = bp + 6
	goto in
io:
	qK = 14
	goto ip
gJ:
	if uint32(dF) < 65536 {
		goto iq
	}
	q9 = 2
ir:
	m.StepsLeft = b - 1
	G3 = Fn23021(m, h)
	a = m.M
	b = m.StepsLeft
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	G5 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+68)))
	N = F7
	h4 = q9
	pl = G5
	goto gq
gK:
	GD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GD {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8435646
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GE != 0 {
		goto M
	}
	goto i
gL:
	GF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GF {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8688405
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GG != 0 {
		goto M
	}
	goto i
gM:
	GH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < GH {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8904644
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	GI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if GI != 0 {
		goto M
	}
	goto i
gN:
	GK = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(GK)
	goto gO
gP:
	qR = GL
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
	GS = *(*int32)(unsafe.Add(a, uint32(br)+8))
	iA = int32(*(*int16)(unsafe.Add(a, uint32(br)+4)))
	if iA < 0 {
		goto is
	}
	qV = iA >> 5
it:
	if uint32(qV) <= uint32(dN) {
		dO = dN
		goto aL
	}
	GT = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if iA&2 != 0 {
		goto iu
	}
	qW = GT
iv:
	GU = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1+qW))))
	if GU&64512 == 56320 {
		goto iw
	}
	qX = dN
ix:
	dO = qX
aL:
	qY = bq - dO
	qZ = 8
	q0 = dM + qZ
	m.StepsLeft = b - 1
	Fn23042(m, br, dO, qY, q0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q2 = 0
	*(*uint16)(unsafe.Add(a, uint32(q1+qY<<1+qZ))) = uint16(q2)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	iB = int32(*(*int16)(unsafe.Add(a, uint32(bs)+4)))
	if iB < q2 {
		goto iy
	}
	iC = iB >> 5
iz:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q3 = iC - iD
	if q3 < 16 {
		dP = q3
		goto aM
	}
	q4 = iD + 14
	if uint32(iC) <= uint32(q4) {
		dP = 15
		goto aM
	}
	GW = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if iB&2 != 0 {
		goto iA
	}
	q5 = GW
iB:
	GX = int32(*(*uint16)(unsafe.Add(a, uint32(q4<<1+q5))))
	if GX&64512 == 55296 {
		goto iC
	}
	q6 = 15
iD:
	dP = q6
aM:
	q7 = 40
	q8 = q1 + q7
	m.StepsLeft = b - 1
	Fn23042(m, bs, iD, dP, q8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = q8
	GY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	GZ = 0
	*(*uint16)(unsafe.Add(a, uint32(GY+dP<<1+q7))) = uint16(GZ)
	goto gS
is:
	qV = GS
	goto it
iu:
	qW = br + 6
	goto iv
iw:
	qX = bq - 14
	goto ix
iy:
	iC = GV
	goto iz
iA:
	q5 = bs + 6
	goto iB
iC:
	q6 = 14
	goto iD
iq:
	q9 = 1
	goto ir
gU:
	iG = G6
	goto gV
gX:
	G7 = *(*int32)(unsafe.Add(a, uint32(iH)+16))
	if ra&2 != 0 {
		goto iE
	}
	rc = G7
iF:
	G8 = int32(*(*uint16)(unsafe.Add(a, uint32(rc+iI))))
	rd = G8
	goto gY
iE:
	rc = iH + 6
	goto iF
gZ:
	iM = Ha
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
	Hd = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	iO = int32(*(*int16)(unsafe.Add(a, uint32(bu)+4)))
	if iO < 0 {
		goto iG
	}
	re = iO >> 5
iH:
	if uint32(re) <= uint32(dT) {
		dU = dT
		goto aN
	}
	He = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if iO&2 != 0 {
		goto iI
	}
	rf = He
iJ:
	Hf = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<1+rf))))
	if Hf&64512 == 56320 {
		goto iK
	}
	rg = dT
iL:
	dU = rg
aN:
	rh = bt - dU
	ri = 8
	rj = dS + ri
	m.StepsLeft = b - 1
	Fn23042(m, bu, dU, rh, rj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rl = 0
	*(*uint16)(unsafe.Add(a, uint32(rk+rh<<1+ri))) = uint16(rl)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Hg = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	iP = int32(*(*int16)(unsafe.Add(a, uint32(bv)+4)))
	if iP < rl {
		goto iM
	}
	iQ = iP >> 5
iN:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rm = iQ - iR
	if rm < 16 {
		dV = rm
		goto aO
	}
	rn = iR + 14
	if uint32(iQ) <= uint32(rn) {
		dV = 15
		goto aO
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if iP&2 != 0 {
		goto iO
	}
	ro = Hh
iP:
	Hi = int32(*(*uint16)(unsafe.Add(a, uint32(rn<<1+ro))))
	if Hi&64512 == 55296 {
		goto iQ
	}
	rp = 15
iR:
	dV = rp
aO:
	rq = 40
	rr = rk + rq
	m.StepsLeft = b - 1
	Fn23042(m, bv, iR, dV, rr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = rr
	Hj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Hk = 0
	*(*uint16)(unsafe.Add(a, uint32(Hj+dV<<1+rq))) = uint16(Hk)
	goto ft
iG:
	re = Hd
	goto iH
iI:
	rf = bu + 6
	goto iJ
iK:
	rg = bt - 14
	goto iL
iM:
	iQ = Hg
	goto iN
iO:
	ro = bv + 6
	goto iP
iQ:
	rp = 14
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
	Hu = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iT = int32(*(*int16)(unsafe.Add(a, uint32(bx)+4)))
	if iT < 0 {
		goto iS
	}
	rt = iT >> 5
iT:
	if uint32(rt) <= uint32(dY) {
		dZ = dY
		goto aP
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if iT&2 != 0 {
		goto iU
	}
	ru = Hv
iV:
	Hw = int32(*(*uint16)(unsafe.Add(a, uint32(dY<<1+ru))))
	if Hw&64512 == 56320 {
		goto iW
	}
	rv = dY
iX:
	dZ = rv
aP:
	rw = bw - dZ
	rx = 8
	ry = dX + rx
	m.StepsLeft = b - 1
	Fn23042(m, bx, dZ, rw, ry)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rA = 0
	*(*uint16)(unsafe.Add(a, uint32(rz+rw<<1+rx))) = uint16(rA)
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Hx = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iU = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if iU < rA {
		goto iY
	}
	iV = iU >> 5
iZ:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rB = iV - iW
	if rB < 16 {
		d0 = rB
		goto aQ
	}
	rC = iW + 14
	if uint32(iV) <= uint32(rC) {
		d0 = 15
		goto aQ
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if iU&2 != 0 {
		goto i0
	}
	rD = Hy
i1:
	Hz = int32(*(*uint16)(unsafe.Add(a, uint32(rC<<1+rD))))
	if Hz&64512 == 55296 {
		goto i2
	}
	rE = 15
i3:
	d0 = rE
aQ:
	rF = 40
	rG = rz + rF
	m.StepsLeft = b - 1
	Fn23042(m, by, iW, d0, rG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = rG
	HA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HB = 0
	*(*uint16)(unsafe.Add(a, uint32(HA+d0<<1+rF))) = uint16(HB)
	goto e3
iS:
	rt = Hu
	goto iT
iU:
	ru = bx + 6
	goto iV
iW:
	rv = bw - 14
	goto iX
iY:
	iV = Hx
	goto iZ
i0:
	rD = by + 6
	goto i1
i2:
	rE = 14
	goto i3
co:
	bz = HC
	goto cp
cq:
	rI = 2
	iZ = rH<<1 + rI
	d2 = iX
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d2) < uint32(bz) {
		goto i5
	}
i6:
	rL = d2 + 1
	if bz != rL {
		iZ = iZ + 2
		d2 = rL
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bz
	ab = c
	ac = e
	goto g
i7:
	rM = d2 + 1
	goto cr
i5:
	HD = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	if iY&rI != 0 {
		goto i8
	}
	rJ = HD
i9:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(rJ+iZ))))
	if int32(1)<<(uint(d3)%32)&13312 != 0 {
		goto ja
	}
	rK = 0
jb:
	if rK|(base.B2i32(d3 == 133)|base.B2i32(uint32(d3-8232) < 2)) != 0 {
		goto i7
	}
	goto i6
i8:
	rJ = d1 + 6
	goto i9
ja:
	rK = base.B2i32(uint32(d3) <= 13)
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
	HH = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	i0 = int32(*(*int16)(unsafe.Add(a, uint32(bB)+4)))
	if i0 < 0 {
		goto jc
	}
	rN = i0 >> 5
jd:
	if uint32(rN) <= uint32(d6) {
		d7 = d6
		goto aR
	}
	HI = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if i0&2 != 0 {
		goto je
	}
	rO = HI
jf:
	HJ = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1+rO))))
	if HJ&64512 == 56320 {
		goto jg
	}
	rP = d6
jh:
	d7 = rP
aR:
	rQ = bA - d7
	rR = 8
	rS = d5 + rR
	m.StepsLeft = b - 1
	Fn23042(m, bB, d7, rQ, rS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rU = 0
	*(*uint16)(unsafe.Add(a, uint32(rT+rQ<<1+rR))) = uint16(rU)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	HK = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	i1 = int32(*(*int16)(unsafe.Add(a, uint32(bC)+4)))
	if i1 < rU {
		goto ji
	}
	i2 = i1 >> 5
jj:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rV = i2 - i3
	if rV < 16 {
		d8 = rV
		goto aS
	}
	rW = i3 + 14
	if uint32(i2) <= uint32(rW) {
		d8 = 15
		goto aS
	}
	HL = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if i1&2 != 0 {
		goto jk
	}
	rX = HL
jl:
	HM = int32(*(*uint16)(unsafe.Add(a, uint32(rW<<1+rX))))
	if HM&64512 == 55296 {
		goto jm
	}
	rY = 15
jn:
	d8 = rY
aS:
	rZ = 40
	r0 = rT + rZ
	m.StepsLeft = b - 1
	Fn23042(m, bC, i3, d8, r0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = r0
	HN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	HO = 0
	*(*uint16)(unsafe.Add(a, uint32(HN+d8<<1+rZ))) = uint16(HO)
	goto cf
jc:
	rN = HH
	goto jd
je:
	rO = bB + 6
	goto jf
jg:
	rP = bA - 14
	goto jh
ji:
	i2 = HK
	goto jj
jk:
	rX = bC + 6
	goto jl
jm:
	rY = 14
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
	r3 = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = (r2^r3)&r1 ^ r3
	goto r
jp:
	HS = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = HS & -2049
	goto r
jq:
	HR = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = HR | r1
	goto r
cl:
	HW = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(HW)
	*(*int32)(unsafe.Add(a, uint32(d)+704)) = 25677816
	HX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r4 = HX + 1
	m.StepsLeft = b - 1
	G = Fn24997(m, c, r4, d+704)
	a = m.M
	b = m.StepsLeft
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	if r4 < G {
		goto jr
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < H1 {
		goto x
	}
js:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9038218
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	H2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H2 == 0 {
		goto x
	}
	H3 = m.G0
	d9 = H3 - 16
	m.G0 = d9
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ea != 0 {
		goto jt
	}
ju:
	m.G0 = d9 + 16
x:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ic = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	i8 = int32(*(*int16)(unsafe.Add(a, uint32(ee)+4)))
	if i8 < 0 {
		goto jv
	}
	sj = i8 >> 5
jw:
	if uint32(sj) <= uint32(G) {
		goto N
	}
	Id = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	if i8&2 != 0 {
		goto jx
	}
	sk = Id
jy:
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1+sk))))
	switch Ie - 91 {
	case 0:
		goto jz
	default:
	case 2:
		goto jA
	}
N:
	Q9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Q9 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8583839
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ra = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ra == 0 {
		goto k
	}
	Rb = m.G0
	f6 = Rb - 16
	m.G0 = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f7 != 0 {
		goto jB
	}
jC:
	m.G0 = f6 + 16
k:
	m.StepsLeft = b - 1
	Rk = Fn23021(m, d+704)
	a = m.M
	b = m.StepsLeft
	Rl = m.ExcPending
	if Rl != 0 {
		goto a
	}
	goto cm
jr:
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if 31 < uint32(HZ) {
		goto x
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if H0 <= 0 {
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
	H4 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(bE)+4)))
	if i4 < 0 {
		goto jD
	}
	r5 = i4 >> 5
jE:
	if uint32(r5) <= uint32(eb) {
		ec = eb
		goto aT
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if i4&2 != 0 {
		goto jF
	}
	r6 = H5
jG:
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1+r6))))
	if H6&64512 == 56320 {
		goto jH
	}
	r7 = eb
jI:
	ec = r7
aT:
	r8 = bD - ec
	r9 = 8
	sa = ea + r9
	m.StepsLeft = b - 1
	Fn23042(m, bE, ec, r8, sa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sc = 0
	*(*uint16)(unsafe.Add(a, uint32(sb+r8<<1+r9))) = uint16(sc)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H7 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	i5 = int32(*(*int16)(unsafe.Add(a, uint32(bF)+4)))
	if i5 < sc {
		goto jJ
	}
	i6 = i5 >> 5
jK:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	sd = i6 - i7
	if sd < 16 {
		ed = sd
		goto aU
	}
	se = i7 + 14
	if uint32(i6) <= uint32(se) {
		ed = 15
		goto aU
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if i5&2 != 0 {
		goto jL
	}
	sf = H8
jM:
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(se<<1+sf))))
	if H9&64512 == 55296 {
		goto jN
	}
	sg = 15
jO:
	ed = sg
aU:
	sh = 40
	si = sb + sh
	m.StepsLeft = b - 1
	Fn23042(m, bF, i7, ed, si)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = si
	Ia = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ib = 0
	*(*uint16)(unsafe.Add(a, uint32(Ia+ed<<1+sh))) = uint16(Ib)
	goto ju
jD:
	r5 = H4
	goto jE
jF:
	r6 = bE + 6
	goto jG
jH:
	r7 = bD - 14
	goto jI
jJ:
	i6 = H7
	goto jK
jL:
	sf = bF + 6
	goto jM
jN:
	sg = 14
	goto jO
jv:
	sj = Ic
	goto jw
O:
	*(*int32)(unsafe.Add(a, uint32(d)+696)) = 57600570
	u = d + 272
	KZ = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(KZ)
	*(*int32)(unsafe.Add(a, uint32(u))) = 25677816
	kw = *(*int32)(unsafe.Add(a, uint32(d+696)))
	if kw == 0 {
		goto jP
	}
	m.StepsLeft = b - 1
	e9 = Fn23270(m, kw)
	a = m.M
	b = m.StepsLeft
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if e9 <= 1023 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e9
	wn = wm | -32
jR:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = kw
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(wn)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e9 + 1
jS:
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if wo&1 != 0 {
		goto jT
	}
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if wp&1 != 0 {
		goto aV
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wq = base.I32_extend16_s(wo)
	if wq < 0 {
		goto jU
	}
	kx = wq >> 5
jV:
	K3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ky = base.I32_extend16_s(wp)
	if ky < 0 {
		goto jW
	}
	wr = ky >> 5
jX:
	if kx != wr {
		goto aV
	}
	ws = d + 704
	K4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ky&2 != 0 {
		goto jY
	}
	wt = K4
jZ:
	K5 = *(*int32)(unsafe.Add(a, uint32(ws)+16))
	K6 = int32(*(*uint16)(unsafe.Add(a, uint32(ws)+4)))
	if K6&2 != 0 {
		goto j0
	}
	wu = K5
j1:
	m.StepsLeft = b - 1
	K7 = Fn26273(m, wu, wt, kx<<1)
	a = m.M
	b = m.StepsLeft
	wv = base.B2i32(base.B2i32(K7 == 0) != 0)
j2:
	m.StepsLeft = b - 1
	K8 = Fn23021(m, u)
	a = m.M
	b = m.StepsLeft
	K9 = m.ExcPending
	if K9 != 0 {
		goto a
	}
	La = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = La
	if wv == 0 {
		goto aW
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ww = 2048
	wx = 0
	Lb = *(*int32)(unsafe.Add(a, uint32(e)))
	if Lb <= wx {
		goto j3
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto k
P:
	m.StepsLeft = b - 1
	KW = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	KY = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = KY
	goto O
jz:
	r = d + 272
	mu = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mu
	Jn = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(Jn)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(r))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mu
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = mu
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d + 324
	uB = 0
	jW = m.G0
	Q = jW + -64
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Jo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jX = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	if jX < uB {
		goto j4
	}
	bS = jX >> 5
j5:
	if G == bS {
		eW = G
		goto j6
	}
	eA = G << 1
	bT = 0
	eB = uB
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bS) <= uint32(G+eB) {
		eC = bT
		goto Q
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if jX&2 != 0 {
		goto j8
	}
	uC = Jp
j9:
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(uC+eA))))
	switch Jq - 91 {
	case 0:
		goto ka
	default:
		eC = bT
	case 2:
		goto kb
	}
Q:
	uE = eB + 1
	if G-bS+uE != 0 {
		eA = eA + 2
		bT = eC
		eB = uE
		goto j7
	}
	eW = bS
j6:
	JZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < JZ {
		S = eW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8480779
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J0 == 0 {
		S = eW
		goto d
	}
	J1 = m.G0
	eX = J1 - 16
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
	Ka = *(*int32)(unsafe.Add(a, uint32(e)))
	if Ka <= 0 {
		goto ke
	}
kf:
	m.StepsLeft = b - 1
	KU = Fn22907(m, r)
	a = m.M
	b = m.StepsLeft
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
	goto k
jA:
	*(*int32)(unsafe.Add(a, uint32(d)+700)) = 57600554
	o = d + 272
	If = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(If)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25677816
	i9 = *(*int32)(unsafe.Add(a, uint32(d+700)))
	if i9 == 0 {
		goto kg
	}
	m.StepsLeft = b - 1
	ef = Fn23270(m, i9)
	a = m.M
	b = m.StepsLeft
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if ef <= 1023 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ef
	sm = sl | -32
ki:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i9
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(sm)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ef + 1
kj:
	ja = 1
	J = G + ja
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	sn = Ih & ja
	so = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if so&ja != 0 {
		goto kk
	}
	if sn != 0 {
		goto P
	}
	jb = d + 704
	jc = 0
	Ii = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jd = base.I32_extend16_s(so)
	if jd < jc {
		goto kl
	}
	X = jd >> 5
km:
	Ij = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if jd&2 != 0 {
		goto kn
	}
	je = Ij
ko:
	sp = 0
	if sp < X {
		goto kp
	}
	jf = sp
kq:
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(jb)+4)))
	if sq&1 != 0 {
		goto kr
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	jg = base.I32_extend16_s(sq)
	if jg < 0 {
		goto ks
	}
	eg = jg >> 5
kt:
	if jc < eg {
		goto ku
	}
	jh = eg
kv:
	sr = eg - jh
	if X < sr {
		goto kw
	}
	ss = sr
kx:
	st = 0
	if st <= X {
		goto ky
	}
	bG = st
kz:
	if je == 0 {
		goto kA
	}
	Il = *(*int32)(unsafe.Add(a, uint32(jb)+16))
	su = X & (X >> 31) << 1
	ji = je + su
	if jf < 0 {
		goto kB
	}
	sv = jf
kC:
	if sv != bG {
		goto kD
	}
	sw = 1
	if bG == 0 {
		jj = sw
		goto aX
	}
	if jg&2 != 0 {
		goto kE
	}
	sx = Il
kF:
	sy = jh<<1 + sx
	if sy == ji {
		jj = sw
		goto aX
	}
	m.StepsLeft = b - 1
	In = Fn23281(m, sy, ji, bG)
	a = m.M
	b = m.StepsLeft
	jj = base.B2i32(In == 0)
aX:
	eh = jj
R:
	if eh == 0 {
		goto P
	}
kG:
	Io = *(*int32)(unsafe.Add(a, uint32(d)+712))
	jk = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if jk < 0 {
		goto kH
	}
	jl = jk >> 5
kI:
	if jl != 7 {
		goto kJ
	}
	m.StepsLeft = b - 1
	Iu = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = Iw
kK:
	H = d + 704
	Ix = m.G0
	p = Ix - 144
	m.G0 = p
	Iy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Iy {
		goto aY
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sA = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if sA < 0 {
		goto kL
	}
	sB = sA >> 5
kM:
	if sB == 7 {
		goto kN
	}
	m.StepsLeft = b - 1
	L = Fn23393(m, p+124, e)
	a = m.M
	b = m.StepsLeft
	IA = m.ExcPending
	if IA != 0 {
		goto a
	}
	IB = *(*int32)(unsafe.Add(a, uint32(e)))
	if IB <= 0 {
		goto kO
	}
kP:
	m.StepsLeft = b - 1
	Ji = Fn23395(m, L)
	a = m.M
	b = m.StepsLeft
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
aY:
	m.G0 = p + 144
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto k
jx:
	sk = ee + 6
	goto jy
kg:
	Ig = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(Ig)
	goto kj
kh:
	sm = sl&31 | ef<<5
	goto ki
kk:
	if sn != 0 {
		goto kG
	}
	goto P
kl:
	X = Ii
	goto km
kn:
	je = d + 278
	goto ko
kp:
	jf = X
	goto kq
kr:
	eh = 0
	goto R
ks:
	eg = Ik
	goto kt
ku:
	jh = jc
	goto kv
kw:
	ss = X
	goto kx
ky:
	bG = ss
	goto kz
kA:
	eh = base.B2i32(bG == 0)
	goto R
kB:
	m.StepsLeft = b - 1
	Im = Fn23270(m, ji+su)
	a = m.M
	b = m.StepsLeft
	sv = Im
	goto kC
kD:
	eh = 0
	goto R
kE:
	sx = d + 710
	goto kF
kQ:
	m.StepsLeft = b - 1
	Jk = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = Jm
	goto O
kH:
	jl = Io
	goto kI
kJ:
	if uint32(jl) < 8 {
		goto kQ
	}
	Ip = *(*int32)(unsafe.Add(a, uint32(d)+720))
	if jk&2 != 0 {
		goto kR
	}
	sz = Ip + 14
kS:
	Iq = int32(*(*uint16)(unsafe.Add(a, uint32(sz))))
	m.StepsLeft = b - 1
	Ir = Fn23021(m, o)
	a = m.M
	b = m.StepsLeft
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	It = *(*int32)(unsafe.Add(a, uint32(d)+700))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = It
	if Iq == 32 {
		goto kK
	}
	goto O
kR:
	sz = d + 724
	goto kS
kL:
	sB = Iz
	goto kM
kN:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sC = 0
	*(*int32)(unsafe.Add(a, uint32(jm)+44)) = sC
	*(*int32)(unsafe.Add(a, uint32(jm)+36)) = sC
	*(*int64)(unsafe.Add(a, uint32(jm)+24)) = 0
	goto aY
kO:
	jn = p + 68
	IC = 0
	*(*uint8)(unsafe.Add(a, uint32(jn)+8)) = uint8(IC)
	*(*int32)(unsafe.Add(a, uint32(jn)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(jn))) = p + 77
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(p)+120)) = sD
	ID = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*uint8)(unsafe.Add(a, uint32(ID))) = uint8(sD)
	ei = 7
kT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sE = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if sE < 0 {
		goto kU
	}
	jo = sE >> 5
kV:
	if ei < jo {
		goto kW
	}
	Jc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Je = *(*int32)(unsafe.Add(a, uint32(L)+16))
	Jf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	Fn24949(m, Jc, Jd, Je, Jf, e)
	a = m.M
	b = m.StepsLeft
	Jg = m.ExcPending
	if Jg != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn21834(m, p+68)
	a = m.M
	b = m.StepsLeft
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	goto kP
kU:
	jo = IE
	goto kV
kW:
	sF = 32
	bH = ei + 1
	if -1 <= ei {
		goto kX
	}
	bI = 0
kY:
	jp = jo - bI
	IF = *(*int32)(unsafe.Add(a, uint32(H)+16))
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if sG&2 != 0 {
		goto kZ
	}
	jq = IF
k0:
	IG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sH = base.I32_extend16_s(sG)
	if sH < 0 {
		goto k1
	}
	ej = sH >> 5
k2:
	if bI < ej {
		goto k3
	}
	sI = ej
k4:
	sJ = 0
	if sJ <= bI {
		goto k5
	}
	jr = sJ
k6:
	sK = 0
	IH = m.G0
	js = IH - 16
	m.G0 = js
	*(*uint16)(unsafe.Add(a, uint32(js)+14)) = uint16(sF)
	sL = ej - jr
	if jp < sL {
		goto k7
	}
	sM = sL
k8:
	sN = 0
	if sN <= jp {
		goto k9
	}
	jt = sN
la:
	if jt <= 0 {
		el = sK
		goto aZ
	}
	ek = jq + jr<<1
	sO = jt << 1
lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	II = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if sF == II {
		goto lc
	}
	sP = 2
	sQ = sO - sP
	if sQ != 0 {
		ek = ek + sP
		sO = sQ
		goto lb
	}
	el = sK
aZ:
	m.G0 = js + 16
	if el != 0 {
		goto ld
	}
	ju = -1
le:
	if ju < 0 {
		goto lf
	}
	jv = ju
lg:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+120)) = jw
	IK = *(*int32)(unsafe.Add(a, uint32(p)+68))
	*(*uint8)(unsafe.Add(a, uint32(IK))) = uint8(jw)
	al = p + 4
	jx = jv - bH
	IL = m.G0
	IM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	jy = base.I32_extend16_s(sT)
	if jy < jw {
		goto lh
	}
	em = jy >> 5
li:
	if bH < em {
		goto lj
	}
	sU = em
lk:
	sV = 0
	if sV <= bH {
		goto ll
	}
	en = sV
lm:
	if sT&17 == 0 {
		goto ln
	}
lo:
	*(*int32)(unsafe.Add(a, uint32(al))) = 25677816
	s2 = p + 8
	s3 = H + en<<1 + 6
lp:
	IN = 1
	*(*uint16)(unsafe.Add(a, uint32(s2))) = uint16(IN)
	s4 = 0
	s6 = s4
	s7 = s4
	s8 = s3
lq:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = s6
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s7
	*(*int32)(unsafe.Add(a, uint32(IL-16)+12)) = s8
	m.StepsLeft = b - 1
	IO = Fn21880(m, p+68, al, e)
	a = m.M
	b = m.StepsLeft
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	IQ = Fn23021(m, al)
	a = m.M
	b = m.StepsLeft
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	IS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < IS {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if k == 0 {
		goto lr
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ta != 0 {
		goto ls
	}
	ti = s9
lt:
	if ti&255 != 0 {
		goto lu
	}
	tj = 0
lv:
	tk = tj
lw:
	jC = tk
a0:
	if jC == 0 {
		am = 4096
		goto p
	}
	if k == 0 {
		goto lx
	}
	tl = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tm != 0 {
		goto ly
	}
	tu = tl
lz:
	if tu&255 != 0 {
		goto lA
	}
	tv = 0
lB:
	tw = tv
lC:
	jF = tw
a1:
	if jF == 0 {
		am = 4097
		goto p
	}
	if k == 0 {
		goto lD
	}
	tx = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ty != 0 {
		goto lE
	}
	tG = tx
lF:
	if tG&255 != 0 {
		goto lG
	}
	tH = 0
lH:
	tI = tH
lI:
	jI = tI
a2:
	if jI == 0 {
		am = 4098
		goto p
	}
	if k == 0 {
		goto lJ
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tK != 0 {
		goto lK
	}
	tS = tJ
lL:
	if tS&255 != 0 {
		goto lM
	}
	tT = 0
lN:
	tU = tT
lO:
	jL = tU
a3:
	if jL == 0 {
		am = 4099
		goto p
	}
	if k == 0 {
		goto lP
	}
	tV = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if tW != 0 {
		goto lQ
	}
	t4 = tV
lR:
	if t4&255 != 0 {
		goto lS
	}
	t5 = 0
lT:
	t6 = t5
lU:
	jO = t6
a4:
	if jO == 0 {
		am = 4100
		goto p
	}
	m.StepsLeft = b - 1
	t7 = Fn22158(m, 4106, k)
	a = m.M
	b = m.StepsLeft
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	if t7 < 0 {
		goto lV
	}
	ul = t7
lW:
	am = ul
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
	I6 = Fn23401(m, L, ez+1, e)
	a = m.M
	b = m.StepsLeft
	I7 = m.ExcPending
	if I7 != 0 {
		goto a
	}
	if I6 == 0 {
		goto l0
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	uA = I8
l1:
	I9 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(I9+uA<<2))) = am
	Ja = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = Ja + 1
l0:
	Jb = *(*int32)(unsafe.Add(a, uint32(e)))
	if Jb <= 0 {
		ei = jv
		goto kT
	}
	goto o
kX:
	bI = bH
	goto kY
kZ:
	jq = d + 710
	goto k0
k1:
	ej = IG
	goto k2
k3:
	sI = bI
	goto k4
k5:
	jr = sI
	goto k6
k7:
	sM = jp
	goto k8
k9:
	jt = sM
	goto la
lc:
	el = ek
	goto aZ
ld:
	ju = (el - jq) >> 1
	goto le
lf:
	IJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	sR = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if sR < 0 {
		goto l2
	}
	sS = sR >> 5
l3:
	jv = sS
	goto lg
l2:
	sS = IJ
	goto l3
lh:
	em = IM
	goto li
lj:
	sU = bH
	goto lk
ll:
	en = sU
	goto lm
l4:
	if uint32(aB) <= 1023 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aB
	s5 = 65512
l6:
	*(*uint16)(unsafe.Add(a, uint32(sY))) = uint16(s5)
	s6 = aB
	s7 = jz
	s8 = jz
	goto lq
a5:
	*(*int32)(unsafe.Add(a, uint32(al))) = 25677816
	sY = p + 8
	jz = sX + en<<1
	sZ = em - en
	if jx < sZ {
		goto l7
	}
	s0 = sZ
l8:
	s1 = 0
	if s1 <= jx {
		goto l9
	}
	aB = s1
ma:
	if 0 <= aB {
		goto l4
	}
	s2 = sY
	s3 = jz
	goto lp
ln:
	if jy&2 != 0 {
		goto mb
	}
	sW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if sW != 0 {
		sX = sW
		goto a5
	}
	goto lo
mb:
	sX = d + 710
	goto a5
l7:
	s0 = jx
	goto l8
l9:
	aB = s0
	goto ma
l5:
	s5 = aB<<5 | 8
	goto l6
lr:
	jC = -1
	goto a0
ls:
	jA = k + 1
	jB = 8754067
	bJ = s9
	eo = ta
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
	tb = eo
mf:
	tc = 255
	if uint32((bJ-65)&tc) < 26 {
		goto mg
	}
	td = bJ
mh:
	te = tb&tc - td&255
	if te != 0 {
		tk = te
		goto lw
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	th = 1
	if tg != 0 {
		jA = jA + th
		jB = jB + th
		bJ = tf
		eo = tg
		goto mc
	}
	ti = tf
	goto lt
md:
	jC = 1
	goto a0
me:
	tb = eo | 32
	goto mf
mg:
	td = bJ | 32
	goto mh
lu:
	tj = -1
	goto lv
lx:
	jF = -1
	goto a1
ly:
	jD = k + 1
	jE = 8463620
	bK = tl
	ep = tm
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
	tn = ep
ml:
	to = 255
	if uint32((bK-65)&to) < 26 {
		goto mm
	}
	tp = bK
mn:
	tq = tn&to - tp&255
	if tq != 0 {
		tw = tq
		goto lC
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	tt = 1
	if ts != 0 {
		jD = jD + tt
		jE = jE + tt
		bK = tr
		ep = ts
		goto mi
	}
	tu = tr
	goto lz
mj:
	jF = 1
	goto a1
mk:
	tn = ep | 32
	goto ml
mm:
	tp = bK | 32
	goto mn
lA:
	tv = -1
	goto lB
lD:
	jI = -1
	goto a2
lE:
	jG = k + 1
	jH = 8629884
	bL = tx
	eq = ty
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
	tz = eq
mr:
	tA = 255
	if uint32((bL-65)&tA) < 26 {
		goto ms
	}
	tB = bL
mt:
	tC = tz&tA - tB&255
	if tC != 0 {
		tI = tC
		goto lI
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	tF = 1
	if tE != 0 {
		jG = jG + tF
		jH = jH + tF
		bL = tD
		eq = tE
		goto mo
	}
	tG = tD
	goto lF
mp:
	jI = 1
	goto a2
mq:
	tz = eq | 32
	goto mr
ms:
	tB = bL | 32
	goto mt
lG:
	tH = -1
	goto lH
lJ:
	jL = -1
	goto a3
lK:
	jJ = k + 1
	jK = 8407912
	bM = tJ
	er = tK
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
	tL = er
mx:
	tM = 255
	if uint32((bM-65)&tM) < 26 {
		goto my
	}
	tN = bM
mz:
	tO = tL&tM - tN&255
	if tO != 0 {
		tU = tO
		goto lO
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	tR = 1
	if tQ != 0 {
		jJ = jJ + tR
		jK = jK + tR
		bM = tP
		er = tQ
		goto mu
	}
	tS = tP
	goto lL
mv:
	jL = 1
	goto a3
mw:
	tL = er | 32
	goto mx
my:
	tN = bM | 32
	goto mz
lM:
	tT = -1
	goto lN
lP:
	jO = -1
	goto a4
lQ:
	jM = k + 1
	jN = 8455540
	bN = tV
	es = tW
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
	tX = es
mD:
	tY = 255
	if uint32((bN-65)&tY) < 26 {
		goto mE
	}
	tZ = bN
mF:
	t0 = tX&tY - tZ&255
	if t0 != 0 {
		t6 = t0
		goto lU
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	t3 = 1
	if t2 != 0 {
		jM = jM + t3
		jN = jN + t3
		bN = t1
		es = t2
		goto mA
	}
	t4 = t1
	goto lR
mB:
	jO = 1
	goto a4
mC:
	tX = es | 32
	goto mD
mE:
	tZ = bN | 32
	goto mF
lS:
	t5 = -1
	goto lT
lV:
	if k == 0 {
		goto mG
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t9 != 0 {
		goto mH
	}
	uh = t8
mI:
	if uh&255 != 0 {
		goto mJ
	}
	ui = 0
mK:
	uj = ui
mL:
	jR = uj
a6:
	if jR != 0 {
		goto mM
	}
	uk = 103
mN:
	ul = uk
	goto lW
mG:
	jR = -1
	goto a6
mH:
	jP = k + 1
	jQ = 8490631
	bO = t8
	et = t9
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
	ua = et
mR:
	ub = 255
	if uint32((bO-65)&ub) < 26 {
		goto mS
	}
	uc = bO
mT:
	ud = ua&ub - uc&255
	if ud != 0 {
		uj = ud
		goto mL
	}
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	ug = 1
	if uf != 0 {
		jP = jP + ug
		jQ = jQ + ug
		bO = ue
		et = uf
		goto mO
	}
	uh = ue
	goto mI
mP:
	jR = 1
	goto a6
mQ:
	ua = et | 32
	goto mR
mS:
	uc = bO | 32
	goto mT
mJ:
	ui = -1
	goto mK
mM:
	uk = -1
	goto mN
lX:
	IU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < IU {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8746997
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	IV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if IV == 0 {
		goto o
	}
	IW = m.G0
	eu = IW - 16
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
	IX = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	jS = int32(*(*int16)(unsafe.Add(a, uint32(bQ)+4)))
	if jS < 0 {
		goto mW
	}
	um = jS >> 5
mX:
	if uint32(um) <= uint32(ew) {
		ex = ew
		goto a7
	}
	IY = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if jS&2 != 0 {
		goto mY
	}
	un = IY
mZ:
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(ew<<1+un))))
	if IZ&64512 == 56320 {
		goto m0
	}
	uo = ew
m1:
	ex = uo
a7:
	up = bP - ex
	uq = 8
	ur = ev + uq
	m.StepsLeft = b - 1
	Fn23042(m, bQ, ex, up, ur)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ut = 0
	*(*uint16)(unsafe.Add(a, uint32(us+up<<1+uq))) = uint16(ut)
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jT = int32(*(*int16)(unsafe.Add(a, uint32(bR)+4)))
	if jT < ut {
		goto m2
	}
	jU = jT >> 5
m3:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	uu = jU - jV
	if uu < 16 {
		ey = uu
		goto a8
	}
	uv = jV + 14
	if uint32(jU) <= uint32(uv) {
		ey = 15
		goto a8
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if jT&2 != 0 {
		goto m4
	}
	uw = I1
m5:
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(uv<<1+uw))))
	if I2&64512 == 55296 {
		goto m6
	}
	ux = 15
m7:
	ey = ux
a8:
	uy = 40
	uz = us + uy
	m.StepsLeft = b - 1
	Fn23042(m, bR, jV, ey, uz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eu)+8)) = uz
	I3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I4 = 0
	*(*uint16)(unsafe.Add(a, uint32(I3+ey<<1+uy))) = uint16(I4)
	goto mV
mW:
	um = IX
	goto mX
mY:
	un = bQ + 6
	goto mZ
m0:
	uo = bP - 14
	goto m1
m2:
	jU = I0
	goto m3
m4:
	uw = bR + 6
	goto m5
m6:
	ux = 14
	goto m7
lY:
	I5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ez < I5 {
		uA = ez
		goto l1
	}
	goto lZ
j4:
	bS = Jo
	goto j5
m8:
	eD = eB + 1
	Jr = m.G0
	Js = *(*int32)(unsafe.Add(a, uint32(R)+8))
	uF = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	jY = base.I32_extend16_s(uF)
	if jY < 0 {
		goto m9
	}
	eE = jY >> 5
na:
	if G < eE {
		goto nb
	}
	uG = eE
nc:
	uH = 0
	if uH <= G {
		goto nd
	}
	eF = uH
ne:
	if uF&17 == 0 {
		goto nf
	}
ng:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25677816
	uO = jW + -60
	uP = R + eF<<1 + 6
nh:
	Jt = 1
	*(*uint16)(unsafe.Add(a, uint32(uO))) = uint16(Jt)
	uQ = 0
	uS = uQ
	uT = uQ
	uU = uP
ni:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = uS
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = uT
	*(*int32)(unsafe.Add(a, uint32(Jr-16)+12)) = uU
	m.StepsLeft = b - 1
	Fn22982(m, r, Q, e)
	a = m.M
	b = m.StepsLeft
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	bU = G + eD
	m.StepsLeft = b - 1
	Jv = Fn23021(m, Q)
	a = m.M
	b = m.StepsLeft
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Jx {
		goto nj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u9 = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(eL)+4)))
	va = eM >> 5
	if eM < 0 {
		goto nk
	}
	j4 = va
nl:
	if j4 <= bU {
		Y = bU
		kb = va
		kc = u9
		eP = eL
		eQ = eM
		goto a9
	}
	eN = bU
	j5 = eA + 2
	vb = j4
	j6 = eL
	vc = eM
nm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eN) < uint32(vb) {
		goto nn
	}
	aD = 65535
no:
	j7 = 0
	if aD < j7 {
		j8 = j7
		goto ba
	}
	if uint32(aD) <= 255 {
		goto np
	}
	if 27 < uint32(aD-8206) {
		j8 = j7
		goto ba
	}
	j8 = base.B2i32(uint32(aD-8232) < 4294967272)
ba:
	ve = j8
nq:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ve == 0 {
		goto nr
	}
	j9 = eN + 1
	vg = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eO = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	vh = eO >> 5
	if eO < 0 {
		goto ns
	}
	ka = vh
nt:
	if j9 < ka {
		eN = j9
		j5 = j5 + 2
		vb = ka
		j6 = an
		vc = eO
		goto nm
	}
	Y = j9
	kb = vh
	kc = vg
	eP = an
	eQ = eO
a9:
	if eQ < 0 {
		goto nu
	}
	vi = kb
nv:
	if uint32(Y) < uint32(vi) {
		goto nw
	}
nx:
	JO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < JO {
		S = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8581081
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	JP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if JP == 0 {
		S = Y
		goto d
	}
	JQ = m.G0
	eR = JQ - 16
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
	uD = bT - 1
	if uD == 0 {
		goto m8
	}
	eC = uD
	goto Q
ka:
	eC = bT + 1
	goto Q
j8:
	uC = R + 6
	goto j9
m9:
	eE = Js
	goto na
nb:
	uG = G
	goto nc
nd:
	eF = uG
	goto ne
nA:
	if uint32(aC) <= 1023 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	uR = 65512
nC:
	*(*uint16)(unsafe.Add(a, uint32(uK))) = uint16(uR)
	uS = aC
	uT = jZ
	uU = jZ
	goto ni
bb:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25677816
	uK = jW + -60
	jZ = uJ + eF<<1
	uL = eE - eF
	if eD < uL {
		goto nD
	}
	uM = uL
nE:
	uN = 0
	if uN <= eD {
		goto nF
	}
	aC = uN
nG:
	if 0 <= aC {
		goto nA
	}
	uO = uK
	uP = jZ
	goto nh
nf:
	if jY&2 != 0 {
		goto nH
	}
	uI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uI != 0 {
		uJ = uI
		goto bb
	}
	goto ng
nH:
	uJ = R + 6
	goto bb
nD:
	uM = eD
	goto nE
nF:
	aC = uM
	goto nG
nB:
	uR = aC<<5 | 8
	goto nC
nj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8581137
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Jy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Jy == 0 {
		S = bU
		goto d
	}
	Jz = m.G0
	eG = Jz - 16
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
	JA = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	j0 = int32(*(*int16)(unsafe.Add(a, uint32(bW)+4)))
	if j0 < 0 {
		goto nK
	}
	uV = j0 >> 5
nL:
	if uint32(uV) <= uint32(eI) {
		eJ = eI
		goto bc
	}
	JB = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	if j0&2 != 0 {
		goto nM
	}
	uW = JB
nN:
	JC = int32(*(*uint16)(unsafe.Add(a, uint32(eI<<1+uW))))
	if JC&64512 == 56320 {
		goto nO
	}
	uX = eI
nP:
	eJ = uX
bc:
	uY = bV - eJ
	uZ = 8
	u0 = eH + uZ
	m.StepsLeft = b - 1
	Fn23042(m, bW, eJ, uY, u0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = u0
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u2 = 0
	*(*uint16)(unsafe.Add(a, uint32(u1+uY<<1+uZ))) = uint16(u2)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JD = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	j1 = int32(*(*int16)(unsafe.Add(a, uint32(bX)+4)))
	if j1 < u2 {
		goto nQ
	}
	j2 = j1 >> 5
nR:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u3 = j2 - j3
	if u3 < 16 {
		eK = u3
		goto bd
	}
	u4 = j3 + 14
	if uint32(j2) <= uint32(u4) {
		eK = 15
		goto bd
	}
	JE = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if j1&2 != 0 {
		goto nS
	}
	u5 = JE
nT:
	JF = int32(*(*uint16)(unsafe.Add(a, uint32(u4<<1+u5))))
	if JF&64512 == 55296 {
		goto nU
	}
	u6 = 15
nV:
	eK = u6
bd:
	u7 = 40
	u8 = u1 + u7
	m.StepsLeft = b - 1
	Fn23042(m, bX, j3, eK, u8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eG)+8)) = u8
	JG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	JH = 0
	*(*uint16)(unsafe.Add(a, uint32(JG+eK<<1+u7))) = uint16(JH)
	goto nJ
nK:
	uV = JA
	goto nL
nM:
	uW = bW + 6
	goto nN
nO:
	uX = bV - 14
	goto nP
nQ:
	j2 = JD
	goto nR
nS:
	u5 = bX + 6
	goto nT
nU:
	u6 = 14
	goto nV
nk:
	j4 = u9
	goto nl
nn:
	JI = *(*int32)(unsafe.Add(a, uint32(j6)+16))
	if vc&2 != 0 {
		goto nW
	}
	vd = JI
nX:
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(vd+j5))))
	aD = JJ
	goto no
nW:
	vd = j6 + 6
	goto nX
np:
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[121]))))
	ve = int32(uint32(JK)>>2) & 1
	goto nq
nr:
	vf = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	JL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Y = eN
	kb = vf >> 5
	kc = JL
	eP = an
	eQ = vf
	goto a9
ns:
	ka = vg
	goto nt
nY:
	S = Y + 1
	goto d
nu:
	vi = kc
	goto nv
nw:
	JM = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if eQ&2 != 0 {
		goto nZ
	}
	vj = JM
n0:
	JN = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1+vj))))
	if JN == 93 {
		goto nY
	}
	goto nx
nZ:
	vj = eP + 6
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
	JR = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	kd = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if kd < 0 {
		goto n1
	}
	vk = kd >> 5
n2:
	if uint32(vk) <= uint32(eT) {
		eU = eT
		goto be
	}
	JS = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if kd&2 != 0 {
		goto n3
	}
	vl = JS
n4:
	JT = int32(*(*uint16)(unsafe.Add(a, uint32(eT<<1+vl))))
	if JT&64512 == 56320 {
		goto n5
	}
	vm = eT
n6:
	eU = vm
be:
	vn = bY - eU
	vo = 8
	vp = eS + vo
	m.StepsLeft = b - 1
	Fn23042(m, bZ, eU, vn, vp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vr = 0
	*(*uint16)(unsafe.Add(a, uint32(vq+vn<<1+vo))) = uint16(vr)
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	JU = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	ke = int32(*(*int16)(unsafe.Add(a, uint32(b0)+4)))
	if ke < vr {
		goto n7
	}
	kf = ke >> 5
n8:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vs = kf - kg
	if vs < 16 {
		eV = vs
		goto bf
	}
	vt = kg + 14
	if uint32(kf) <= uint32(vt) {
		eV = 15
		goto bf
	}
	JV = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if ke&2 != 0 {
		goto n9
	}
	vu = JV
oa:
	JW = int32(*(*uint16)(unsafe.Add(a, uint32(vt<<1+vu))))
	if JW&64512 == 55296 {
		goto ob
	}
	vv = 15
oc:
	eV = vv
bf:
	vw = 40
	vx = vq + vw
	m.StepsLeft = b - 1
	Fn23042(m, b0, kg, eV, vx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = vx
	JX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	JY = 0
	*(*uint16)(unsafe.Add(a, uint32(JX+eV<<1+vw))) = uint16(JY)
	goto nz
n1:
	vk = JR
	goto n2
n3:
	vl = bZ + 6
	goto n4
n5:
	vm = bY - 14
	goto n6
n7:
	kf = JU
	goto n8
n9:
	vu = b0 + 6
	goto oa
ob:
	vv = 14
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
	J2 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	kh = int32(*(*int16)(unsafe.Add(a, uint32(b2)+4)))
	if kh < 0 {
		goto od
	}
	vy = kh >> 5
oe:
	if uint32(vy) <= uint32(eZ) {
		e0 = eZ
		goto bg
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	if kh&2 != 0 {
		goto of
	}
	vz = J3
og:
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1+vz))))
	if J4&64512 == 56320 {
		goto oh
	}
	vA = eZ
oi:
	e0 = vA
bg:
	vB = b1 - e0
	vC = 8
	vD = eY + vC
	m.StepsLeft = b - 1
	Fn23042(m, b2, e0, vB, vD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = vD
	vE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vF = 0
	*(*uint16)(unsafe.Add(a, uint32(vE+vB<<1+vC))) = uint16(vF)
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J5 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ki = int32(*(*int16)(unsafe.Add(a, uint32(b3)+4)))
	if ki < vF {
		goto oj
	}
	kj = ki >> 5
ok:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	vG = kj - kk
	if vG < 16 {
		e1 = vG
		goto bh
	}
	vH = kk + 14
	if uint32(kj) <= uint32(vH) {
		e1 = 15
		goto bh
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if ki&2 != 0 {
		goto ol
	}
	vI = J6
om:
	J7 = int32(*(*uint16)(unsafe.Add(a, uint32(vH<<1+vI))))
	if J7&64512 == 55296 {
		goto on
	}
	vJ = 15
oo:
	e1 = vJ
bh:
	vK = 40
	vL = vE + vK
	m.StepsLeft = b - 1
	Fn23042(m, b3, kk, e1, vL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = vL
	J8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J9 = 0
	*(*uint16)(unsafe.Add(a, uint32(J8+e1<<1+vK))) = uint16(J9)
	goto kd
od:
	vy = J2
	goto oe
of:
	vz = b2 + 6
	goto og
oh:
	vA = b1 - 14
	goto oi
oj:
	kj = J5
	goto ok
ol:
	vI = b3 + 6
	goto om
on:
	vJ = 14
	goto oo
ke:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 57600922
	s = d + 632
	Kb = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(Kb)
	*(*int32)(unsafe.Add(a, uint32(s))) = 25677816
	kl = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if kl == 0 {
		goto op
	}
	m.StepsLeft = b - 1
	e2 = Fn23270(m, kl)
	a = m.M
	b = m.StepsLeft
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if e2 <= 1023 {
		goto oq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e2
	vN = vM | -32
or:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = kl
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(vN)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e2 + 1
os:
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if vO&1 != 0 {
		goto ot
	}
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if vP&1 != 0 {
		goto bi
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(d)+712))
	vQ = base.I32_extend16_s(vO)
	if vQ < 0 {
		goto ou
	}
	km = vQ >> 5
ov:
	Kf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	kn = base.I32_extend16_s(vP)
	if kn < 0 {
		goto ow
	}
	vR = kn >> 5
ox:
	if km != vR {
		goto bi
	}
	vS = d + 704
	Kg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if kn&2 != 0 {
		goto oy
	}
	vT = Kg
oz:
	Kh = *(*int32)(unsafe.Add(a, uint32(vS)+16))
	Ki = int32(*(*uint16)(unsafe.Add(a, uint32(vS)+4)))
	if Ki&2 != 0 {
		goto oA
	}
	vU = Kh
oB:
	m.StepsLeft = b - 1
	Kj = Fn26273(m, vU, vT, km<<1)
	a = m.M
	b = m.StepsLeft
	vV = base.B2i32(base.B2i32(Kj == 0) != 0)
oC:
	m.StepsLeft = b - 1
	Kk = Fn23021(m, s)
	a = m.M
	b = m.StepsLeft
	Kl = m.ExcPending
	if Kl != 0 {
		goto a
	}
	Km = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = Km
	if vV == 0 {
		goto bj
	}
	vW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Kn = *(*int32)(unsafe.Add(a, uint32(vW)))
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+24))
	m.StepsLeft = b - 1
	m.T0[Ko].(func(*base.Module, int32, int32, int32, int32))(m, vW, r, c+24, e)
	a = m.M
	b = m.StepsLeft
	Kp = m.ExcPending
	if Kp != 0 {
		goto a
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Kq {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	goto kf
op:
	Kc = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(Kc)
	goto os
oq:
	vN = vM&31 | e2<<5
	goto or
oD:
	m.StepsLeft = b - 1
	KS = Fn22907(m, r)
	a = m.M
	b = m.StepsLeft
	KT = m.ExcPending
	if KT != 0 {
		goto a
	}
	goto N
bk:
	KJ = m.G0
	e4 = KJ - 16
	m.G0 = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e5 != 0 {
		goto oE
	}
oF:
	m.G0 = e4 + 16
	goto bl
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 57600940
	ko = d + 704
	t = d + 632
	Ku = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Ku)
	*(*int32)(unsafe.Add(a, uint32(t))) = 25677816
	kp = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if kp == 0 {
		goto oG
	}
	m.StepsLeft = b - 1
	e3 = Fn23270(m, kp)
	a = m.M
	b = m.StepsLeft
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if e3 <= 1023 {
		goto oH
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e3
	vY = vX | -32
oI:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = kp
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(vY)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e3 + 1
oJ:
	vZ = 0
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(ko)+4)))
	if v0&1 != 0 {
		goto oK
	}
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if v1&1 != 0 {
		kr = vZ
		goto bm
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	v2 = base.I32_extend16_s(v0)
	if v2 < 0 {
		goto oL
	}
	kq = v2 >> 5
oM:
	Ky = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v3 = base.I32_extend16_s(v1)
	if v3 < 0 {
		goto oN
	}
	v4 = v3 >> 5
oO:
	if kq != v4 {
		kr = vZ
		goto bm
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	KA = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if KA&2 != 0 {
		goto oP
	}
	v5 = Kz
oQ:
	m.StepsLeft = b - 1
	KB = Fn23033(m, ko, v5, kq)
	a = m.M
	b = m.StepsLeft
	kr = base.B2i32(KB != 0)
bm:
	v6 = kr
oR:
	m.StepsLeft = b - 1
	KC = Fn23021(m, t)
	a = m.M
	b = m.StepsLeft
	KD = m.ExcPending
	if KD != 0 {
		goto a
	}
	KE = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = KE
	if v6 == 0 {
		goto oD
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	KF = *(*int32)(unsafe.Add(a, uint32(v7)))
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+20))
	m.StepsLeft = b - 1
	m.T0[KG].(func(*base.Module, int32, int32, int32, int32))(m, v7, r, c+24, e)
	a = m.M
	b = m.StepsLeft
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	KI = *(*int32)(unsafe.Add(a, uint32(e)))
	if KI <= 0 {
		goto bl
	}
	goto bk
bi:
	m.StepsLeft = b - 1
	Kr = Fn23021(m, s)
	a = m.M
	b = m.StepsLeft
	Ks = m.ExcPending
	if Ks != 0 {
		goto a
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = Kt
	goto bj
ot:
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	vV = Kd & 1
	goto oC
ou:
	km = Ke
	goto ov
ow:
	vR = Kf
	goto ox
oy:
	vT = d + 638
	goto oz
oA:
	vU = d + 710
	goto oB
oG:
	Kv = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(Kv)
	goto oJ
oH:
	vY = vX&31 | e3<<5
	goto oI
oK:
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	v6 = Kw & 1
	goto oR
oL:
	kq = Kx
	goto oM
oN:
	v4 = Ky
	goto oO
oP:
	v5 = d + 638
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
	KK = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ks = int32(*(*int16)(unsafe.Add(a, uint32(b5)+4)))
	if ks < 0 {
		goto oS
	}
	v8 = ks >> 5
oT:
	if uint32(v8) <= uint32(e6) {
		e7 = e6
		goto bn
	}
	KL = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if ks&2 != 0 {
		goto oU
	}
	v9 = KL
oV:
	KM = int32(*(*uint16)(unsafe.Add(a, uint32(e6<<1+v9))))
	if KM&64512 == 56320 {
		goto oW
	}
	wa = e6
oX:
	e7 = wa
bn:
	wb = b4 - e7
	wc = 8
	wd = e5 + wc
	m.StepsLeft = b - 1
	Fn23042(m, b5, e7, wb, wd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e4)+12)) = wd
	we = *(*int32)(unsafe.Add(a, uint32(c)+20))
	wf = 0
	*(*uint16)(unsafe.Add(a, uint32(we+wb<<1+wc))) = uint16(wf)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	KN = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	kt = int32(*(*int16)(unsafe.Add(a, uint32(b6)+4)))
	if kt < wf {
		goto oY
	}
	ku = kt >> 5
oZ:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	wg = ku - kv
	if wg < 16 {
		e8 = wg
		goto bo
	}
	wh = kv + 14
	if uint32(ku) <= uint32(wh) {
		e8 = 15
		goto bo
	}
	KO = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if kt&2 != 0 {
		goto o0
	}
	wi = KO
o1:
	KP = int32(*(*uint16)(unsafe.Add(a, uint32(wh<<1+wi))))
	if KP&64512 == 55296 {
		goto o2
	}
	wj = 15
o3:
	e8 = wj
bo:
	wk = 40
	wl = we + wk
	m.StepsLeft = b - 1
	Fn23042(m, b6, kv, e8, wl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = wl
	KQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	KR = 0
	*(*uint16)(unsafe.Add(a, uint32(KQ+e8<<1+wk))) = uint16(KR)
	goto oF
oS:
	v8 = KK
	goto oT
oU:
	v9 = b5 + 6
	goto oV
oW:
	wa = b4 - 14
	goto oX
oY:
	ku = KN
	goto oZ
o0:
	wi = b6 + 6
	goto o1
o2:
	wj = 14
	goto o3
jP:
	K0 = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(K0)
	goto jS
jQ:
	wn = wm&31 | e9<<5
	goto jR
aW:
	Lh = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+636)) = uint16(Lh)
	*(*int32)(unsafe.Add(a, uint32(d)+632)) = 25677816
	aF = d + 704
	kz = 0
	Li = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wz = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if wz < kz {
		goto o4
	}
	fa = wz >> 5
o5:
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+4)))
	if wA&1 != 0 {
		goto o6
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kA = base.I32_extend16_s(wA)
	if kA&2 != 0 {
		goto o7
	}
	kB = Lj
o8:
	Lk = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if kA < 0 {
		goto o9
	}
	fb = kA >> 5
pa:
	if kz < fb {
		goto pb
	}
	kC = fb
pc:
	wB = fb - kC
	if fa < wB {
		goto pd
	}
	wC = wB
pe:
	wD = 0
	if wD <= fa {
		goto pf
	}
	wE = wD
pg:
	m.StepsLeft = b - 1
	wF = Fn23273(m, kB+kC<<1, 32, wE)
	a = m.M
	b = m.StepsLeft
	if wF != 0 {
		goto ph
	}
	wG = -1
pi:
	Z = wG
pj:
	if Z < 0 {
		goto z
	}
	kD = d + 632
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+4)))
	if Ll&1 != 0 {
		goto pk
	}
pl:
	wH = 0
	Ln = *(*int32)(unsafe.Add(a, uint32(d)+640))
	wI = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	if wI < wH {
		goto pm
	}
	wJ = wI >> 5
pn:
	wK = Z + 1
	Lo = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wL = int32(*(*int16)(unsafe.Add(a, uint32(d)+708)))
	if wL < 0 {
		goto po
	}
	fc = wL >> 5
pp:
	if wK < fc {
		goto pq
	}
	kE = fc
pr:
	m.StepsLeft = b - 1
	Lp = Fn23057(m, kD, wH, wJ, aF, kE, fc-kE)
	a = m.M
	b = m.StepsLeft
	Lq = m.ExcPending
	if Lq != 0 {
		goto a
	}
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	wN = 0
	if Z|base.B2i32(wM&1 == wN) == wN {
		goto ps
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(d)+712))
	fd = base.I32_extend16_s(wM)
	if fd < 0 {
		goto pt
	}
	wO = fd >> 5
pu:
	if uint32(wO) <= uint32(Z) {
		goto z
	}
	if uint32(Z) <= 1023 {
		goto pv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+712)) = Z
	Lv = fd | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(Lv)
z:
	*(*int32)(unsafe.Add(a, uint32(d)+628)) = 57600594
	v = d + 272
	Lw = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(Lw)
	*(*int32)(unsafe.Add(a, uint32(v))) = 25677816
	kF = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if kF == 0 {
		goto pw
	}
	m.StepsLeft = b - 1
	fe = Fn23270(m, kF)
	a = m.M
	b = m.StepsLeft
	wP = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if fe <= 1023 {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = fe
	wQ = wP | -32
py:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = kF
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(wQ)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fe + 1
pz:
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if wR&1 != 0 {
		goto pA
	}
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if wS&1 != 0 {
		goto A
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(d)+712))
	wT = base.I32_extend16_s(wR)
	if wT < 0 {
		goto pB
	}
	kG = wT >> 5
pC:
	LA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	kH = base.I32_extend16_s(wS)
	if kH < 0 {
		goto pD
	}
	wU = kH >> 5
pE:
	if kG != wU {
		goto A
	}
	wV = d + 704
	LB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if kH&2 != 0 {
		goto pF
	}
	wW = LB
pG:
	LC = *(*int32)(unsafe.Add(a, uint32(wV)+16))
	LD = int32(*(*uint16)(unsafe.Add(a, uint32(wV)+4)))
	if LD&2 != 0 {
		goto pH
	}
	wX = LC
pI:
	m.StepsLeft = b - 1
	LE = Fn26273(m, wX, wW, kG<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(LE == 0) == 0 {
		goto A
	}
pJ:
	LF = *(*int32)(unsafe.Add(a, uint32(d)+640))
	wY = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	m.StepsLeft = b - 1
	LG = Fn23021(m, v)
	a = m.M
	b = m.StepsLeft
	LH = m.ExcPending
	if LH != 0 {
		goto a
	}
	LI = *(*int32)(unsafe.Add(a, uint32(d)+628))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = LI
	if wY < 0 {
		goto pK
	}
	wZ = wY >> 5
pL:
	if wZ != 1 {
		goto bp
	}
	LJ = *(*int32)(unsafe.Add(a, uint32(d)+640))
	kI = int32(*(*int16)(unsafe.Add(a, uint32(d)+636)))
	if kI < 0 {
		goto pM
	}
	w0 = kI >> 5
pN:
	if w0 == 0 {
		goto c
	}
	LK = *(*int32)(unsafe.Add(a, uint32(d)+648))
	if kI&2 != 0 {
		goto pO
	}
	w1 = LK
pP:
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(w1))))
	if kJ != 73 {
		goto pQ
	}
	kK = 15
pR:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	LL = *(*int32)(unsafe.Add(a, uint32(e)))
	if LL <= 0 {
		goto pS
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
e:
	m.StepsLeft = b - 1
	Q5 = Fn23021(m, d+632)
	a = m.M
	b = m.StepsLeft
	Q6 = m.ExcPending
	if Q6 != 0 {
		goto a
	}
	goto k
aV:
	m.StepsLeft = b - 1
	Le = Fn23021(m, u)
	a = m.M
	b = m.StepsLeft
	Lf = m.ExcPending
	if Lf != 0 {
		goto a
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(d)+696))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = Lg
	goto aW
jT:
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	wv = K1 & 1
	goto j2
jU:
	kx = K2
	goto jV
jW:
	wr = K3
	goto jX
jY:
	wt = d + 278
	goto jZ
j0:
	wu = d + 710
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
	wy = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = (wx^wy)&ww ^ wy
	goto y
pU:
	Ld = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = Ld & -2049
	goto y
pV:
	Lc = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = Lc | ww
	goto y
o4:
	fa = Li
	goto o5
o6:
	Z = -1
	goto pj
o7:
	kB = d + 710
	goto o8
o9:
	fb = Lk
	goto pa
pb:
	kC = kz
	goto pc
pd:
	wC = fa
	goto pe
pf:
	wE = wC
	goto pg
ph:
	wG = (wF - kB) >> 1
	goto pi
pk:
	Lm = 2
	*(*uint16)(unsafe.Add(a, uint32(kD)+4)) = uint16(Lm)
	goto pl
pm:
	wJ = Ln
	goto pn
po:
	fc = Lo
	goto pp
pq:
	kE = wK
	goto pr
ps:
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if Lr&1 != 0 {
		goto pW
	}
pX:
	goto z
pW:
	Ls = 2
	*(*uint16)(unsafe.Add(a, uint32(aF)+4)) = uint16(Ls)
	goto pX
pt:
	wO = Lt
	goto pu
pv:
	Lu = fd&31 | Z<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+708)) = uint16(Lu)
	goto z
pw:
	Lx = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(Lx)
	goto pz
px:
	wQ = wP&31 | fe<<5
	goto py
c:
	m.StepsLeft = b - 1
	Q7 = Fn23021(m, d+632)
	a = m.M
	b = m.StepsLeft
	Q8 = m.ExcPending
	if Q8 != 0 {
		goto a
	}
	goto N
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+624)) = 57600612
	w = d + 272
	LQ = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(LQ)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25677816
	kM = *(*int32)(unsafe.Add(a, uint32(d+624)))
	if kM == 0 {
		goto pY
	}
	m.StepsLeft = b - 1
	ff = Fn23270(m, kM)
	a = m.M
	b = m.StepsLeft
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if ff <= 1023 {
		goto pZ
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ff
	w5 = w4 | -32
p0:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = kM
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(w5)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ff + 1
p1:
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+708)))
	if w6&1 != 0 {
		goto p2
	}
	w7 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if w7&1 != 0 {
		goto bq
	}
	LT = *(*int32)(unsafe.Add(a, uint32(d)+712))
	w8 = base.I32_extend16_s(w6)
	if w8 < 0 {
		goto p3
	}
	kN = w8 >> 5
p4:
	LU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kO = base.I32_extend16_s(w7)
	if kO < 0 {
		goto p5
	}
	w9 = kO >> 5
p6:
	if kN != w9 {
		goto bq
	}
	xa = d + 704
	LV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if kO&2 != 0 {
		goto p7
	}
	xb = LV
p8:
	LW = *(*int32)(unsafe.Add(a, uint32(xa)+16))
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(xa)+4)))
	if LX&2 != 0 {
		goto p9
	}
	xc = LW
qa:
	m.StepsLeft = b - 1
	LY = Fn26273(m, xc, xb, kN<<1)
	a = m.M
	b = m.StepsLeft
	xd = base.B2i32(base.B2i32(LY == 0) != 0)
qb:
	m.StepsLeft = b - 1
	LZ = Fn23021(m, w)
	a = m.M
	b = m.StepsLeft
	L0 = m.ExcPending
	if L0 != 0 {
		goto a
	}
	L2 = *(*int32)(unsafe.Add(a, uint32(d)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = L2
	if xd == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d)+620)) = 57600632
	kP = d + 632
	x = d + 272
	L4 = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(L4)
	*(*int32)(unsafe.Add(a, uint32(x))) = 25677816
	kQ = *(*int32)(unsafe.Add(a, uint32(d+620)))
	if kQ == 0 {
		goto qc
	}
	m.StepsLeft = b - 1
	fg = Fn23270(m, kQ)
	a = m.M
	b = m.StepsLeft
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if fg <= 1023 {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fg
	xf = xe | -32
qe:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = kQ
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(xf)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fg + 1
qf:
	xg = 0
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(kP)+4)))
	if xh&1 != 0 {
		goto qg
	}
	xi = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if xi&1 != 0 {
		kS = xg
		goto bs
	}
	Ma = *(*int32)(unsafe.Add(a, uint32(kP)+8))
	xj = base.I32_extend16_s(xh)
	if xj < 0 {
		goto qh
	}
	kR = xj >> 5
qi:
	Mb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	xk = base.I32_extend16_s(xi)
	if xk < 0 {
		goto qj
	}
	xl = xk >> 5
qk:
	if kR != xl {
		kS = xg
		goto bs
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if Md&2 != 0 {
		goto ql
	}
	xm = Mc
qm:
	m.StepsLeft = b - 1
	Me = Fn23033(m, kP, xm, kR)
	a = m.M
	b = m.StepsLeft
	kS = base.B2i32(Me != 0)
bs:
	xn = kS
qn:
	m.StepsLeft = b - 1
	Mf = Fn23021(m, x)
	a = m.M
	b = m.StepsLeft
	Mg = m.ExcPending
	if Mg != 0 {
		goto a
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(d)+620))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Mh
	if xn != 0 {
		goto qo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+616)) = 57600660
	kT = d + 632
	y = d + 272
	Mi = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(Mi)
	*(*int32)(unsafe.Add(a, uint32(y))) = 25677816
	kU = *(*int32)(unsafe.Add(a, uint32(d+616)))
	if kU == 0 {
		goto qp
	}
	m.StepsLeft = b - 1
	fh = Fn23270(m, kU)
	a = m.M
	b = m.StepsLeft
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if fh <= 1023 {
		goto qq
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fh
	xp = xo | -32
qr:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = kU
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(xp)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fh + 1
qs:
	xq = 0
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(kT)+4)))
	if xr&1 != 0 {
		goto qt
	}
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if xs&1 != 0 {
		kW = xq
		goto bt
	}
	Ml = *(*int32)(unsafe.Add(a, uint32(kT)+8))
	xt = base.I32_extend16_s(xr)
	if xt < 0 {
		goto qu
	}
	kV = xt >> 5
qv:
	Mm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	xu = base.I32_extend16_s(xs)
	if xu < 0 {
		goto qw
	}
	xv = xu >> 5
qx:
	if kV != xv {
		kW = xq
		goto bt
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Mo = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if Mo&2 != 0 {
		goto qy
	}
	xw = Mn
qz:
	m.StepsLeft = b - 1
	Mp = Fn23033(m, kT, xw, kV)
	a = m.M
	b = m.StepsLeft
	kW = base.B2i32(Mp != 0)
bt:
	xx = kW
qA:
	m.StepsLeft = b - 1
	Mq = Fn23021(m, y)
	a = m.M
	b = m.StepsLeft
	Mr = m.ExcPending
	if Mr != 0 {
		goto a
	}
	Ms = *(*int32)(unsafe.Add(a, uint32(d)+616))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Ms
	if xx == 0 {
		goto c
	}
	xy = 20
qB:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Mt = *(*int32)(unsafe.Add(a, uint32(e)))
	if Mt <= 0 {
		goto qC
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
A:
	m.StepsLeft = b - 1
	LN = Fn23021(m, v)
	a = m.M
	b = m.StepsLeft
	LO = m.ExcPending
	if LO != 0 {
		goto a
	}
	LP = *(*int32)(unsafe.Add(a, uint32(d)+628))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = LP
	goto bp
pA:
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if Ly&1 != 0 {
		goto pJ
	}
	goto A
pB:
	kG = Lz
	goto pC
pD:
	wU = LA
	goto pE
pF:
	wW = d + 278
	goto pG
pH:
	wX = d + 710
	goto pI
pK:
	wZ = LF
	goto pL
pM:
	w0 = LJ
	goto pN
pO:
	w1 = d + 638
	goto pP
pQ:
	if uint32((kJ-53)&65535) < 65532 {
		goto c
	}
	w2 = kJ - 49
	if w2 == -1 {
		goto c
	}
	kK = w2
	goto pR
pS:
	LM = *(*int32)(unsafe.Add(a, uint32(kL)+16))
	w3 = LM & -61441
	switch kK + 1 {
	case 0:
		goto qD
	case 1, 2, 3, 4, 16:
		goto qE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto S
qD:
	*(*int32)(unsafe.Add(a, uint32(kL)+16)) = w3 | 0
	goto S
qE:
	*(*int32)(unsafe.Add(a, uint32(kL)+16)) = w3 | kK<<12
	goto S
pY:
	LR = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(LR)
	goto p1
pZ:
	w5 = w4&31 | ff<<5
	goto p0
br:
	*(*int32)(unsafe.Add(a, uint32(d)+612)) = 57600676
	kY = d + 704
	f = d + 272
	My = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(My)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	kZ = *(*int32)(unsafe.Add(a, uint32(d+612)))
	if kZ == 0 {
		goto qF
	}
	m.StepsLeft = b - 1
	fj = Fn23270(m, kZ)
	a = m.M
	b = m.StepsLeft
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fj <= 1023 {
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fj
	xA = xz | -32
qH:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kZ
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(xA)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fj + 1
qI:
	xB = 0
	xC = int32(*(*uint16)(unsafe.Add(a, uint32(kY)+4)))
	if xC&1 != 0 {
		goto qJ
	}
	xD = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if xD&1 != 0 {
		k1 = xB
		goto bu
	}
	MB = *(*int32)(unsafe.Add(a, uint32(kY)+8))
	xE = base.I32_extend16_s(xC)
	if xE < 0 {
		goto qK
	}
	k0 = xE >> 5
qL:
	MC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xF = base.I32_extend16_s(xD)
	if xF < 0 {
		goto qM
	}
	xG = xF >> 5
qN:
	if k0 != xG {
		k1 = xB
		goto bu
	}
	MD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ME = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ME&2 != 0 {
		goto qO
	}
	xH = MD
qP:
	m.StepsLeft = b - 1
	MF = Fn23033(m, kY, xH, k0)
	a = m.M
	b = m.StepsLeft
	k1 = base.B2i32(MF != 0)
bu:
	xI = k1
qQ:
	m.StepsLeft = b - 1
	MG = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	MH = m.ExcPending
	if MH != 0 {
		goto a
	}
	MI = *(*int32)(unsafe.Add(a, uint32(d)+612))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = MI
	if xI != 0 {
		goto qR
	}
	*(*int32)(unsafe.Add(a, uint32(d)+592)) = 57600756
	lg = d + 704
	g = d + 272
	Ny = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Ny)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	lh = *(*int32)(unsafe.Add(a, uint32(d+592)))
	if lh == 0 {
		goto qS
	}
	m.StepsLeft = b - 1
	fr = Fn23270(m, lh)
	a = m.M
	b = m.StepsLeft
	yt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fr <= 1023 {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fr
	yu = yt | -32
qU:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lh
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yu)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fr + 1
qV:
	yv = 0
	yw = int32(*(*uint16)(unsafe.Add(a, uint32(lg)+4)))
	if yw&1 != 0 {
		goto qW
	}
	yx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yx&1 != 0 {
		lj = yv
		goto bv
	}
	NB = *(*int32)(unsafe.Add(a, uint32(lg)+8))
	yy = base.I32_extend16_s(yw)
	if yy < 0 {
		goto qX
	}
	li = yy >> 5
qY:
	NC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	yz = base.I32_extend16_s(yx)
	if yz < 0 {
		goto qZ
	}
	yA = yz >> 5
q0:
	if li != yA {
		lj = yv
		goto bv
	}
	ND = *(*int32)(unsafe.Add(a, uint32(g)+16))
	NE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if NE&2 != 0 {
		goto q1
	}
	yB = ND
q2:
	m.StepsLeft = b - 1
	NF = Fn23033(m, lg, yB, li)
	a = m.M
	b = m.StepsLeft
	lj = base.B2i32(NF != 0)
bv:
	yC = lj
q3:
	m.StepsLeft = b - 1
	NG = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	NH = m.ExcPending
	if NH != 0 {
		goto a
	}
	NI = *(*int32)(unsafe.Add(a, uint32(d)+592))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = NI
	if yC != 0 {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+576)) = 57600808
	lv = d + 704
	A = d + 272
	Oh = 8
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(Oh)
	*(*int32)(unsafe.Add(a, uint32(A))) = 25677816
	lw = *(*int32)(unsafe.Add(a, uint32(d+576)))
	if lw == 0 {
		goto q5
	}
	m.StepsLeft = b - 1
	fv = Fn23270(m, lw)
	a = m.M
	b = m.StepsLeft
	y8 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if fv <= 1023 {
		goto q6
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fv
	y9 = y8 | -32
q7:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = lw
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(y9)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fv + 1
q8:
	za = 0
	zb = int32(*(*uint16)(unsafe.Add(a, uint32(lv)+4)))
	if zb&1 != 0 {
		goto q9
	}
	zc = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if zc&1 != 0 {
		ly = za
		goto bw
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	zd = base.I32_extend16_s(zb)
	if zd < 0 {
		goto ra
	}
	lx = zd >> 5
rb:
	Ol = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ze = base.I32_extend16_s(zc)
	if ze < 0 {
		goto rc
	}
	zf = ze >> 5
rd:
	if lx != zf {
		ly = za
		goto bw
	}
	Om = *(*int32)(unsafe.Add(a, uint32(A)+16))
	On = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if On&2 != 0 {
		goto re
	}
	zg = Om
rf:
	m.StepsLeft = b - 1
	Oo = Fn23033(m, lv, zg, lx)
	a = m.M
	b = m.StepsLeft
	ly = base.B2i32(Oo != 0)
bw:
	zh = ly
rg:
	m.StepsLeft = b - 1
	Op = Fn23021(m, A)
	a = m.M
	b = m.StepsLeft
	Oq = m.ExcPending
	if Oq != 0 {
		goto a
	}
	Or = *(*int32)(unsafe.Add(a, uint32(d)+576))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Or
	if zh != 0 {
		goto rh
	}
	*(*int32)(unsafe.Add(a, uint32(d)+572)) = 57600828
	lz = d + 704
	B = d + 272
	Ow = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Ow)
	*(*int32)(unsafe.Add(a, uint32(B))) = 25677816
	lA = *(*int32)(unsafe.Add(a, uint32(d+572)))
	if lA == 0 {
		goto ri
	}
	m.StepsLeft = b - 1
	fw = Fn23270(m, lA)
	a = m.M
	b = m.StepsLeft
	zm = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if fw <= 1023 {
		goto rj
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fw
	zn = zm | -32
rk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = lA
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(zn)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fw + 1
rl:
	zo = 0
	zp = int32(*(*uint16)(unsafe.Add(a, uint32(lz)+4)))
	if zp&1 != 0 {
		goto rm
	}
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if zq&1 != 0 {
		lC = zo
		goto bx
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	zr = base.I32_extend16_s(zp)
	if zr < 0 {
		goto rn
	}
	lB = zr >> 5
ro:
	OA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	zs = base.I32_extend16_s(zq)
	if zs < 0 {
		goto rp
	}
	zt = zs >> 5
rq:
	if lB != zt {
		lC = zo
		goto bx
	}
	OB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	OC = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if OC&2 != 0 {
		goto rr
	}
	zu = OB
rs:
	m.StepsLeft = b - 1
	OD = Fn23033(m, lz, zu, lB)
	a = m.M
	b = m.StepsLeft
	lC = base.B2i32(OD != 0)
bx:
	zv = lC
rt:
	m.StepsLeft = b - 1
	OE = Fn23021(m, B)
	a = m.M
	b = m.StepsLeft
	OF = m.ExcPending
	if OF != 0 {
		goto a
	}
	OG = *(*int32)(unsafe.Add(a, uint32(d)+572))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = OG
	if zv != 0 {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(d)+568)) = 57600856
	lD = d + 704
	C = d + 272
	OL = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(OL)
	*(*int32)(unsafe.Add(a, uint32(C))) = 25677816
	lE = *(*int32)(unsafe.Add(a, uint32(d+568)))
	if lE == 0 {
		goto rv
	}
	m.StepsLeft = b - 1
	fx = Fn23270(m, lE)
	a = m.M
	b = m.StepsLeft
	zA = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if fx <= 1023 {
		goto rw
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fx
	zB = zA | -32
rx:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = lE
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(zB)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fx + 1
ry:
	zC = 0
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(lD)+4)))
	if zD&1 != 0 {
		goto rz
	}
	zE = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if zE&1 != 0 {
		lG = zC
		goto by
	}
	OO = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	zF = base.I32_extend16_s(zD)
	if zF < 0 {
		goto rA
	}
	lF = zF >> 5
rB:
	OP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	zG = base.I32_extend16_s(zE)
	if zG < 0 {
		goto rC
	}
	zH = zG >> 5
rD:
	if lF != zH {
		lG = zC
		goto by
	}
	OQ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	OR = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if OR&2 != 0 {
		goto rE
	}
	zI = OQ
rF:
	m.StepsLeft = b - 1
	OS = Fn23033(m, lD, zI, lF)
	a = m.M
	b = m.StepsLeft
	lG = base.B2i32(OS != 0)
by:
	zJ = lG
rG:
	m.StepsLeft = b - 1
	OT = Fn23021(m, C)
	a = m.M
	b = m.StepsLeft
	OU = m.ExcPending
	if OU != 0 {
		goto a
	}
	OV = *(*int32)(unsafe.Add(a, uint32(d)+568))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = OV
	if zJ != 0 {
		goto rH
	}
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = 57600888
	lH = d + 704
	D = d + 272
	O0 = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(O0)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25677816
	lI = *(*int32)(unsafe.Add(a, uint32(d+564)))
	if lI == 0 {
		goto rI
	}
	m.StepsLeft = b - 1
	fy = Fn23270(m, lI)
	a = m.M
	b = m.StepsLeft
	zO = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if fy <= 1023 {
		goto rJ
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fy
	zP = zO | -32
rK:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = lI
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(zP)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = fy + 1
rL:
	zQ = 0
	zR = int32(*(*uint16)(unsafe.Add(a, uint32(lH)+4)))
	if zR&1 != 0 {
		goto rM
	}
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if zS&1 != 0 {
		lK = zQ
		goto bz
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	zT = base.I32_extend16_s(zR)
	if zT < 0 {
		goto rN
	}
	lJ = zT >> 5
rO:
	O4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	zU = base.I32_extend16_s(zS)
	if zU < 0 {
		goto rP
	}
	zV = zU >> 5
rQ:
	if lJ != zV {
		lK = zQ
		goto bz
	}
	O5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	O6 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if O6&2 != 0 {
		goto rR
	}
	zW = O5
rS:
	m.StepsLeft = b - 1
	O7 = Fn23033(m, lH, zW, lJ)
	a = m.M
	b = m.StepsLeft
	lK = base.B2i32(O7 != 0)
bz:
	zX = lK
rT:
	m.StepsLeft = b - 1
	O8 = Fn23021(m, D)
	a = m.M
	b = m.StepsLeft
	O9 = m.ExcPending
	if O9 != 0 {
		goto a
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(d)+564))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = Pa
	if zX != 0 {
		goto rU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+560)) = 57600908
	lP = d + 704
	E = d + 272
	Po = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(Po)
	*(*int32)(unsafe.Add(a, uint32(E))) = 25677816
	lQ = *(*int32)(unsafe.Add(a, uint32(d+560)))
	if lQ == 0 {
		goto rV
	}
	m.StepsLeft = b - 1
	fE = Fn23270(m, lQ)
	a = m.M
	b = m.StepsLeft
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if fE <= 1023 {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fE
	Ae = Ad | -32
rX:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = lQ
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(Ae)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fE + 1
rY:
	Af = 0
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(lP)+4)))
	if Ag&1 != 0 {
		goto rZ
	}
	Ah = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if Ah&1 != 0 {
		lS = Af
		goto bA
	}
	Pr = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	Ai = base.I32_extend16_s(Ag)
	if Ai < 0 {
		goto r0
	}
	lR = Ai >> 5
r1:
	Ps = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Aj = base.I32_extend16_s(Ah)
	if Aj < 0 {
		goto r2
	}
	Ak = Aj >> 5
r3:
	if lR != Ak {
		lS = Af
		goto bA
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Pu = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if Pu&2 != 0 {
		goto r4
	}
	Al = Pt
r5:
	m.StepsLeft = b - 1
	Pv = Fn23033(m, lP, Al, lR)
	a = m.M
	b = m.StepsLeft
	lS = base.B2i32(Pv != 0)
bA:
	Am = lS
r6:
	m.StepsLeft = b - 1
	Pw = Fn23021(m, E)
	a = m.M
	b = m.StepsLeft
	Px = m.ExcPending
	if Px != 0 {
		goto a
	}
	Py = *(*int32)(unsafe.Add(a, uint32(d)+560))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Py
	if Am == 0 {
		goto c
	}
	fF = d + 504
	Pz = 0
	*(*uint8)(unsafe.Add(a, uint32(fF)+8)) = uint8(Pz)
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(fF))) = d + 513
	An = 0
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = An
	PA = *(*int32)(unsafe.Add(a, uint32(d)+504))
	*(*uint8)(unsafe.Add(a, uint32(PA))) = uint8(An)
	m.StepsLeft = b - 1
	PB = Fn21880(m, fF, d+632, e)
	a = m.M
	b = m.StepsLeft
	PC = m.ExcPending
	if PC != 0 {
		goto a
	}
	PD = *(*int32)(unsafe.Add(a, uint32(e)))
	if PD != 7 {
		goto r7
	}
r8:
	m.StepsLeft = b - 1
	Fn21834(m, d+504)
	a = m.M
	b = m.StepsLeft
	Q4 = m.ExcPending
	if Q4 != 0 {
		goto a
	}
	goto e
bq:
	m.StepsLeft = b - 1
	Mv = Fn23021(m, w)
	a = m.M
	b = m.StepsLeft
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	Mx = *(*int32)(unsafe.Add(a, uint32(d)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = Mx
	goto br
p2:
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	xd = LS & 1
	goto qb
p3:
	kN = LT
	goto p4
p5:
	w9 = LU
	goto p6
p7:
	xb = d + 278
	goto p8
p9:
	xc = d + 710
	goto qa
qc:
	L6 = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(L6)
	goto qf
qd:
	xf = xe&31 | fg<<5
	goto qe
qg:
	L8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	xn = L8 & 1
	goto qn
qh:
	kR = Ma
	goto qi
qj:
	xl = Mb
	goto qk
ql:
	xm = d + 278
	goto qm
qo:
	xy = 21
	goto qB
qp:
	Mj = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(Mj)
	goto qs
qq:
	xp = xo&31 | fh<<5
	goto qr
qt:
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	xx = Mk & 1
	goto qA
qu:
	kV = Ml
	goto qv
qw:
	xv = Mm
	goto qx
qy:
	xw = d + 278
	goto qz
qC:
	Mu = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	kX = Mu & -13
	switch xy + 1 {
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
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = kX | 0
	goto B
sa:
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = kX | 4
	goto B
sb:
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = kX
	goto B
qF:
	Mz = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Mz)
	goto qI
qG:
	xA = xz&31 | fj<<5
	goto qH
qJ:
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	xI = MA & 1
	goto qQ
qK:
	k0 = MB
	goto qL
qM:
	xG = MC
	goto qN
qO:
	xH = d + 278
	goto qP
qR:
	*(*int32)(unsafe.Add(a, uint32(d)+608)) = 57600700
	T = d + 632
	MJ = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MJ)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	k2 = *(*int32)(unsafe.Add(a, uint32(d+608)))
	if k2 == 0 {
		goto sc
	}
	m.StepsLeft = b - 1
	fk = Fn23270(m, k2)
	a = m.M
	b = m.StepsLeft
	xJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fk <= 1023 {
		goto sd
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fk
	xK = xJ | -32
se:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(xK)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fk + 1
sf:
	xL = 0
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if xM&1 != 0 {
		goto sg
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if xN&1 != 0 {
		k4 = xL
		goto bB
	}
	MM = *(*int32)(unsafe.Add(a, uint32(T)+8))
	xO = base.I32_extend16_s(xM)
	if xO < 0 {
		goto sh
	}
	k3 = xO >> 5
si:
	MN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xP = base.I32_extend16_s(xN)
	if xP < 0 {
		goto sj
	}
	xQ = xP >> 5
sk:
	if k3 != xQ {
		k4 = xL
		goto bB
	}
	MO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	MP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if MP&2 != 0 {
		goto sl
	}
	xR = MO
sm:
	m.StepsLeft = b - 1
	MQ = Fn23033(m, T, xR, k3)
	a = m.M
	b = m.StepsLeft
	k4 = base.B2i32(MQ != 0)
bB:
	xS = k4
sn:
	m.StepsLeft = b - 1
	MR = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	MS = m.ExcPending
	if MS != 0 {
		goto a
	}
	MT = *(*int32)(unsafe.Add(a, uint32(d)+608))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = MT
	if xS != 0 {
		ao = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+604)) = 57600712
	MU = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MU)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	k5 = *(*int32)(unsafe.Add(a, uint32(d+604)))
	if k5 == 0 {
		goto so
	}
	m.StepsLeft = b - 1
	fl = Fn23270(m, k5)
	a = m.M
	b = m.StepsLeft
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fl <= 1023 {
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fl
	xU = xT | -32
sq:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k5
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(xU)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fl + 1
sr:
	xV = 0
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if xW&1 != 0 {
		goto ss
	}
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if xX&1 != 0 {
		k7 = xV
		goto bC
	}
	MX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	xY = base.I32_extend16_s(xW)
	if xY < 0 {
		goto st
	}
	k6 = xY >> 5
su:
	MY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xZ = base.I32_extend16_s(xX)
	if xZ < 0 {
		goto sv
	}
	x0 = xZ >> 5
sw:
	if k6 != x0 {
		k7 = xV
		goto bC
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	M0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if M0&2 != 0 {
		goto sx
	}
	x1 = MZ
sy:
	m.StepsLeft = b - 1
	M1 = Fn23033(m, T, x1, k6)
	a = m.M
	b = m.StepsLeft
	k7 = base.B2i32(M1 != 0)
bC:
	x2 = k7
sz:
	m.StepsLeft = b - 1
	M2 = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	M3 = m.ExcPending
	if M3 != 0 {
		goto a
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(d)+604))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = M4
	if x2 != 0 {
		ao = 1
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+600)) = 57600724
	M5 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(M5)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	k8 = *(*int32)(unsafe.Add(a, uint32(d+600)))
	if k8 == 0 {
		goto sA
	}
	m.StepsLeft = b - 1
	fm = Fn23270(m, k8)
	a = m.M
	b = m.StepsLeft
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fm <= 1023 {
		goto sB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fm
	x4 = x3 | -32
sC:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(x4)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fm + 1
sD:
	x5 = 0
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if x6&1 != 0 {
		goto sE
	}
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if x7&1 != 0 {
		la = x5
		goto bD
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	x8 = base.I32_extend16_s(x6)
	if x8 < 0 {
		goto sF
	}
	k9 = x8 >> 5
sG:
	M9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x9 = base.I32_extend16_s(x7)
	if x9 < 0 {
		goto sH
	}
	ya = x9 >> 5
sI:
	if k9 != ya {
		la = x5
		goto bD
	}
	Na = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Nb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if Nb&2 != 0 {
		goto sJ
	}
	yb = Na
sK:
	m.StepsLeft = b - 1
	Nc = Fn23033(m, T, yb, k9)
	a = m.M
	b = m.StepsLeft
	la = base.B2i32(Nc != 0)
bD:
	yc = la
sL:
	m.StepsLeft = b - 1
	Nd = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	Nf = *(*int32)(unsafe.Add(a, uint32(d)+600))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Nf
	if yc != 0 {
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+596)) = 57600738
	lb = d + 632
	z = d + 272
	Ng = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Ng)
	*(*int32)(unsafe.Add(a, uint32(z))) = 25677816
	lc = *(*int32)(unsafe.Add(a, uint32(d+596)))
	if lc == 0 {
		goto sN
	}
	m.StepsLeft = b - 1
	fn = Fn23270(m, lc)
	a = m.M
	b = m.StepsLeft
	yd = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if fn <= 1023 {
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fn
	ye = yd | -32
sP:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = lc
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(ye)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fn + 1
sQ:
	yf = 0
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(lb)+4)))
	if yg&1 != 0 {
		goto sR
	}
	yh = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if yh&1 != 0 {
		le = yf
		goto bE
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(lb)+8))
	yi = base.I32_extend16_s(yg)
	if yi < 0 {
		goto sS
	}
	ld = yi >> 5
sT:
	Nk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	yj = base.I32_extend16_s(yh)
	if yj < 0 {
		goto sU
	}
	yk = yj >> 5
sV:
	if ld != yk {
		le = yf
		goto bE
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Nm = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if Nm&2 != 0 {
		goto sW
	}
	yl = Nl
sX:
	m.StepsLeft = b - 1
	Nn = Fn23033(m, lb, yl, ld)
	a = m.M
	b = m.StepsLeft
	le = base.B2i32(Nn != 0)
bE:
	ym = le
sY:
	m.StepsLeft = b - 1
	No = Fn23021(m, z)
	a = m.M
	b = m.StepsLeft
	Np = m.ExcPending
	if Np != 0 {
		goto a
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(d)+596))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Nq
	if ym == 0 {
		goto c
	}
	ao = 3
T:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Nr = *(*int32)(unsafe.Add(a, uint32(e)))
	if Nr <= 0 {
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
	yo = *(*int32)(unsafe.Add(a, uint32(fo)+60))
	if b7 < yo {
		goto s0
	}
	if b7&2147483640 != 4096 {
		fq = fp
		goto V
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(fo)+64))
	yp = 1
	yq = Nu + yo<<(uint(yp)%32) + b7<<(uint(yp)%32) + -8192
s1:
	yr = int32(*(*uint16)(unsafe.Add(a, uint32(yq))))
	if yr == 0 {
		fq = fp
		goto V
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(fo)+68))
	ys = 1
	Nw = int32(*(*uint16)(unsafe.Add(a, uint32(Nv+yr<<(uint(ys)%32))+2)))
	fq = Nw<<16 - ys
V:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(Nx)+20)) = fq
	goto e
sc:
	MK = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MK)
	goto sf
sd:
	xK = xJ&31 | fk<<5
	goto se
sg:
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	xS = ML & 1
	goto sn
sh:
	k3 = MM
	goto si
sj:
	xQ = MN
	goto sk
sl:
	xR = d + 278
	goto sm
so:
	MV = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(MV)
	goto sr
sp:
	xU = xT&31 | fl<<5
	goto sq
ss:
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	x2 = MW & 1
	goto sz
st:
	k6 = MX
	goto su
sv:
	x0 = MY
	goto sw
sx:
	x1 = d + 278
	goto sy
sA:
	M6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(M6)
	goto sD
sB:
	x4 = x3&31 | fm<<5
	goto sC
sE:
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	yc = M7 & 1
	goto sL
sF:
	k9 = M8
	goto sG
sH:
	ya = M9
	goto sI
sJ:
	yb = d + 278
	goto sK
sM:
	ao = 2
	goto T
sN:
	Nh = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(Nh)
	goto sQ
sO:
	ye = yd&31 | fn<<5
	goto sP
sR:
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	ym = Ni & 1
	goto sY
sS:
	ld = Nj
	goto sT
sU:
	yk = Nk
	goto sV
sW:
	yl = d + 278
	goto sX
s2:
	*(*int32)(unsafe.Add(a, uint32(lf)+16)) = yn | ao<<4
	goto U
sZ:
	Ns = *(*int32)(unsafe.Add(a, uint32(lf)+16))
	yn = Ns & -113
	if uint32(ao) < 4 {
		goto s2
	}
	if ao != -1 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 1
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(lf)+16)) = yn | 0
	goto U
s0:
	Nt = *(*int32)(unsafe.Add(a, uint32(fo)+64))
	yq = Nt + b7<<1
	goto s1
qS:
	Nz = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Nz)
	goto qV
qT:
	yu = yt&31 | fr<<5
	goto qU
qW:
	NA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	yC = NA & 1
	goto q3
qX:
	li = NB
	goto qY
qZ:
	yA = NC
	goto q0
q1:
	yB = d + 278
	goto q2
q4:
	*(*int32)(unsafe.Add(a, uint32(d)+588)) = 57600776
	U = d + 632
	NJ = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NJ)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	lk = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if lk == 0 {
		goto s3
	}
	m.StepsLeft = b - 1
	fs = Fn23270(m, lk)
	a = m.M
	b = m.StepsLeft
	yD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fs <= 1023 {
		goto s4
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fs
	yE = yD | -32
s5:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lk
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yE)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fs + 1
s6:
	yF = 0
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if yG&1 != 0 {
		goto s7
	}
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yH&1 != 0 {
		lm = yF
		goto bF
	}
	NM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	yI = base.I32_extend16_s(yG)
	if yI < 0 {
		goto s8
	}
	ll = yI >> 5
s9:
	NN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	yJ = base.I32_extend16_s(yH)
	if yJ < 0 {
		goto ta
	}
	yK = yJ >> 5
tb:
	if ll != yK {
		lm = yF
		goto bF
	}
	NO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	NP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if NP&2 != 0 {
		goto tc
	}
	yL = NO
td:
	m.StepsLeft = b - 1
	NQ = Fn23033(m, U, yL, ll)
	a = m.M
	b = m.StepsLeft
	lm = base.B2i32(NQ != 0)
bF:
	yM = lm
te:
	m.StepsLeft = b - 1
	NR = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	NS = m.ExcPending
	if NS != 0 {
		goto a
	}
	NT = *(*int32)(unsafe.Add(a, uint32(d)+588))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = NT
	if yM != 0 {
		lt = 16
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+584)) = 57600784
	NU = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NU)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	ln = *(*int32)(unsafe.Add(a, uint32(d+584)))
	if ln == 0 {
		goto tf
	}
	m.StepsLeft = b - 1
	ft = Fn23270(m, ln)
	a = m.M
	b = m.StepsLeft
	yN = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ft <= 1023 {
		goto tg
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ft
	yO = yN | -32
th:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ln
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yO)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ft + 1
ti:
	yP = 0
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if yQ&1 != 0 {
		goto tj
	}
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if yR&1 != 0 {
		lp = yP
		goto bH
	}
	NX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	yS = base.I32_extend16_s(yQ)
	if yS < 0 {
		goto tk
	}
	lo = yS >> 5
tl:
	NY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	yT = base.I32_extend16_s(yR)
	if yT < 0 {
		goto tm
	}
	yU = yT >> 5
tn:
	if lo != yU {
		lp = yP
		goto bH
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	N0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if N0&2 != 0 {
		goto to
	}
	yV = NZ
tp:
	m.StepsLeft = b - 1
	N1 = Fn23033(m, U, yV, lo)
	a = m.M
	b = m.StepsLeft
	lp = base.B2i32(N1 != 0)
bH:
	yW = lp
tq:
	m.StepsLeft = b - 1
	N2 = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(d)+584))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N4
	if yW != 0 {
		lt = 24
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+580)) = 57600796
	N5 = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(N5)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	lq = *(*int32)(unsafe.Add(a, uint32(d+580)))
	if lq == 0 {
		goto tr
	}
	m.StepsLeft = b - 1
	fu = Fn23270(m, lq)
	a = m.M
	b = m.StepsLeft
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if fu <= 1023 {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fu
	yY = yX | -32
tt:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lq
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(yY)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fu + 1
tu:
	yZ = 0
	y0 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if y0&1 != 0 {
		goto tv
	}
	y1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if y1&1 != 0 {
		ls = yZ
		goto bI
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y2 = base.I32_extend16_s(y0)
	if y2 < 0 {
		goto tw
	}
	lr = y2 >> 5
tx:
	N9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y3 = base.I32_extend16_s(y1)
	if y3 < 0 {
		goto ty
	}
	y4 = y3 >> 5
tz:
	if lr != y4 {
		ls = yZ
		goto bI
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Ob = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if Ob&2 != 0 {
		goto tA
	}
	y5 = Oa
tB:
	m.StepsLeft = b - 1
	Oc = Fn23033(m, U, y5, lr)
	a = m.M
	b = m.StepsLeft
	ls = base.B2i32(Oc != 0)
bI:
	y6 = ls
tC:
	m.StepsLeft = b - 1
	Od = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	Oe = m.ExcPending
	if Oe != 0 {
		goto a
	}
	Of = *(*int32)(unsafe.Add(a, uint32(d)+580))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Of
	if y6 == 0 {
		goto c
	}
	lt = 25
bG:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Og = *(*int32)(unsafe.Add(a, uint32(e)))
	if Og <= 0 {
		goto tD
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
s3:
	NK = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NK)
	goto s6
s4:
	yE = yD&31 | fs<<5
	goto s5
s7:
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	yM = NL & 1
	goto te
s8:
	ll = NM
	goto s9
ta:
	yK = NN
	goto tb
tc:
	yL = d + 278
	goto td
tf:
	NV = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(NV)
	goto ti
tg:
	yO = yN&31 | ft<<5
	goto th
tj:
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	yW = NW & 1
	goto tq
tk:
	lo = NX
	goto tl
tm:
	yU = NY
	goto tn
to:
	yV = d + 278
	goto tp
tr:
	N6 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(N6)
	goto tu
ts:
	yY = yX&31 | fu<<5
	goto tt
tv:
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	y6 = N7 & 1
	goto tC
tw:
	lr = N8
	goto tx
ty:
	y4 = N9
	goto tz
tA:
	y5 = d + 278
	goto tB
tD:
	y7 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	lu = y7 & -769
	switch lt + 1 {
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
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lu | 0
	goto q
tH:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = y7 | 768
	goto q
tG:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lu | 512
	goto q
tF:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = lu
	goto q
q5:
	Oi = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(Oi)
	goto q8
q6:
	y9 = y8&31 | fv<<5
	goto q7
q9:
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	zh = Oj & 1
	goto rg
ra:
	lx = Ok
	goto rb
rc:
	zf = Ol
	goto rd
re:
	zg = d + 278
	goto rf
rh:
	m.StepsLeft = b - 1
	zi = Fn24998(m, d+632)
	a = m.M
	b = m.StepsLeft
	Os = m.ExcPending
	if Os != 0 {
		goto a
	}
	if zi == -1 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zj = 1024
	zk = 0
	Ot = *(*int32)(unsafe.Add(a, uint32(e)))
	if Ot <= zk {
		goto tI
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tI:
	switch zi + 1 {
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
	zl = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = (zk^zl)&zj ^ zl
	goto C
tK:
	Ov = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = Ov & -1025
	goto C
tL:
	Ou = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = Ou | zj
	goto C
ri:
	Ox = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(Ox)
	goto rl
rj:
	zn = zm&31 | fw<<5
	goto rk
rm:
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	zv = Oy & 1
	goto rt
rn:
	lB = Oz
	goto ro
rp:
	zt = OA
	goto rq
rr:
	zu = d + 278
	goto rs
ru:
	m.StepsLeft = b - 1
	zw = Fn24998(m, d+632)
	a = m.M
	b = m.StepsLeft
	OH = m.ExcPending
	if OH != 0 {
		goto a
	}
	if zw == -1 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zx = 1
	zy = 0
	OI = *(*int32)(unsafe.Add(a, uint32(e)))
	if OI <= zy {
		goto tM
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tM:
	switch zw + 1 {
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
	zz = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = (zy^zz)&zx ^ zz
	goto D
tO:
	OK = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = OK & -2
	goto D
tP:
	OJ = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = OJ | zx
	goto D
rv:
	OM = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(OM)
	goto ry
rw:
	zB = zA&31 | fx<<5
	goto rx
rz:
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	zJ = ON & 1
	goto rG
rA:
	lF = OO
	goto rB
rC:
	zH = OP
	goto rD
rE:
	zI = d + 278
	goto rF
rH:
	m.StepsLeft = b - 1
	zK = Fn24998(m, d+632)
	a = m.M
	b = m.StepsLeft
	OW = m.ExcPending
	if OW != 0 {
		goto a
	}
	if zK == -1 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zL = 2
	zM = 0
	OX = *(*int32)(unsafe.Add(a, uint32(e)))
	if OX <= zM {
		goto tQ
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	goto e
tQ:
	switch zK + 1 {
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
	zN = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = (zM^zN)&zL ^ zN
	goto E
tS:
	OZ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = OZ & -3
	goto E
tT:
	OY = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = OY | zL
	goto E
rI:
	O1 = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(O1)
	goto rL
rJ:
	zP = zO&31 | fy<<5
	goto rK
rM:
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	zX = O2 & 1
	goto rT
rN:
	lJ = O3
	goto rO
rP:
	zV = O4
	goto rQ
rR:
	zW = d + 278
	goto rS
rU:
	m.StepsLeft = b - 1
	Pb = Fn24998(m, d+632)
	a = m.M
	b = m.StepsLeft
	Pc = m.ExcPending
	if Pc != 0 {
		goto a
	}
	zY = Pb + 1
	if zY == 0 {
		goto c
	}
	if zY != 18 {
		goto W
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Pd {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8774824
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Pe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Pe == 0 {
		goto W
	}
	Pf = m.G0
	fz = Pf - 16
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
	Pg = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	lL = int32(*(*int16)(unsafe.Add(a, uint32(ca)+4)))
	if lL < 0 {
		goto tW
	}
	zZ = lL >> 5
tX:
	if uint32(zZ) <= uint32(fB) {
		fC = fB
		goto bJ
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if lL&2 != 0 {
		goto tY
	}
	z0 = Ph
tZ:
	Pi = int32(*(*uint16)(unsafe.Add(a, uint32(fB<<1+z0))))
	if Pi&64512 == 56320 {
		goto t0
	}
	z1 = fB
t1:
	fC = z1
bJ:
	z2 = b9 - fC
	z3 = 8
	z4 = fA + z3
	m.StepsLeft = b - 1
	Fn23042(m, ca, fC, z2, z4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z6 = 0
	*(*uint16)(unsafe.Add(a, uint32(z5+z2<<1+z3))) = uint16(z6)
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Pj = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	lM = int32(*(*int16)(unsafe.Add(a, uint32(cb)+4)))
	if lM < z6 {
		goto t2
	}
	lN = lM >> 5
t3:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z7 = lN - lO
	if z7 < 16 {
		fD = z7
		goto bK
	}
	z8 = lO + 14
	if uint32(lN) <= uint32(z8) {
		fD = 15
		goto bK
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if lM&2 != 0 {
		goto t4
	}
	z9 = Pk
t5:
	Pl = int32(*(*uint16)(unsafe.Add(a, uint32(z8<<1+z9))))
	if Pl&64512 == 55296 {
		goto t6
	}
	Aa = 15
t7:
	fD = Aa
bK:
	Ab = 40
	Ac = z5 + Ab
	m.StepsLeft = b - 1
	Fn23042(m, cb, lO, fD, Ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = Ac
	Pm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Pn = 0
	*(*uint16)(unsafe.Add(a, uint32(Pm+fD<<1+Ab))) = uint16(Pn)
	goto tV
tW:
	zZ = Pg
	goto tX
tY:
	z0 = ca + 6
	goto tZ
t0:
	z1 = b9 - 14
	goto t1
t2:
	lN = Pj
	goto t3
t4:
	z9 = cb + 6
	goto t5
t6:
	Aa = 14
	goto t7
rV:
	Pp = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(Pp)
	goto rY
rW:
	Ae = Ad&31 | fE<<5
	goto rX
rZ:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	Am = Pq & 1
	goto r6
r0:
	lR = Pr
	goto r1
r2:
	Ak = Ps
	goto r3
r4:
	Al = d + 278
	goto r5
r7:
	PE = *(*int32)(unsafe.Add(a, uint32(d)+504))
	m.StepsLeft = b - 1
	Fn22859(m, d+444, PE, -1, d+500, e)
	a = m.M
	b = m.StepsLeft
	PF = m.ExcPending
	if PF != 0 {
		goto a
	}
	PG = *(*int32)(unsafe.Add(a, uint32(e)))
	if PG <= 0 {
		goto t8
	}
t9:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8838524
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	PJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if PJ == 0 {
		goto F
	}
	PK = m.G0
	fG = PK - 16
	m.G0 = fG
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fH != 0 {
		goto ua
	}
ub:
	m.G0 = fG + 16
F:
	m.StepsLeft = b - 1
	Fn21834(m, d+444)
	a = m.M
	b = m.StepsLeft
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	goto r8
uc:
	PT = *(*int32)(unsafe.Add(a, uint32(d)+444))
	lX = 0
	PU = m.G0
	lY = PU - 32
	m.G0 = lY
	PV = *(*int32)(unsafe.Add(a, uint32(e)))
	if PV <= lX {
		goto ud
	}
	fL = lX
ue:
	m.G0 = lY + 32
	P2 = *(*int32)(unsafe.Add(a, uint32(e)))
	AI = 0
	if base.B2i32(fL < 96)&base.B2i32(P2 <= AI) == AI {
		goto uf
	}
	if fL == 0 {
		goto ug
	}
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if Qf != 95 {
		goto bL
	}
	AX = fL + 1
	if AX != 0 {
		goto uh
	}
ui:
	Qg = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(d)+274)) = uint8(Qg)
	Qh = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	*(*uint16)(unsafe.Add(a, uint32(d)+272)) = uint16(Qh)
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 9
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 8597507
	Rp = *(*int64)(unsafe.Add(a, uint32(d)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Rp
	Qi = *(*int32)(unsafe.Add(a, uint32(d)+444))
	m.StepsLeft = b - 1
	Fn22815(m, d+216, Qi, d+48, e)
	a = m.M
	b = m.StepsLeft
	Qj = m.ExcPending
	if Qj != 0 {
		goto a
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < Qk {
		goto uj
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if mb == 0 {
		goto uk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 25677816
	QF = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(QF)
	QG = *(*int32)(unsafe.Add(a, uint32(d)+216))
	QH = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if QH != 0 {
		goto ul
	}
	Br = 8756603
um:
	mg = c + 24
	QI = *(*int32)(unsafe.Add(a, uint32(mb)))
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+12))
	m.StepsLeft = b - 1
	m.T0[QJ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, mb, d+272, Br, d+144, mg, e)
	a = m.M
	b = m.StepsLeft
	QK = m.ExcPending
	if QK != 0 {
		goto a
	}
	QL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < QL {
		goto un
	}
	QW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	QX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn24994(m, c, d+144, e)
	a = m.M
	b = m.StepsLeft
	QY = m.ExcPending
	if QY != 0 {
		goto a
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if QZ <= 0 {
		goto bM
	}
	BG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if BG == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(BG)+4)) = QW
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = QX
uo:
	m.StepsLeft = b - 1
	Q0 = Fn23021(m, d+144)
	a = m.M
	b = m.StepsLeft
	Q1 = m.ExcPending
	if Q1 != 0 {
		goto a
	}
G:
	m.StepsLeft = b - 1
	Fn21834(m, d+216)
	a = m.M
	b = m.StepsLeft
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	goto F
t8:
	PH = *(*int32)(unsafe.Add(a, uint32(d)+500))
	PI = *(*int32)(unsafe.Add(a, uint32(d)+556))
	if PH == PI {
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
	PL = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	lT = int32(*(*int16)(unsafe.Add(a, uint32(cd)+4)))
	if lT < 0 {
		goto up
	}
	Ao = lT >> 5
uq:
	if uint32(Ao) <= uint32(fI) {
		fJ = fI
		goto bN
	}
	PM = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	if lT&2 != 0 {
		goto ur
	}
	Ap = PM
us:
	PN = int32(*(*uint16)(unsafe.Add(a, uint32(fI<<1+Ap))))
	if PN&64512 == 56320 {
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
	Fn23042(m, cd, fJ, Ar, At)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = At
	Au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Av = 0
	*(*uint16)(unsafe.Add(a, uint32(Au+Ar<<1+As))) = uint16(Av)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	PO = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	lU = int32(*(*int16)(unsafe.Add(a, uint32(ce)+4)))
	if lU < Av {
		goto uv
	}
	lV = lU >> 5
uw:
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Aw = lV - lW
	if Aw < 16 {
		fK = Aw
		goto bO
	}
	Ax = lW + 14
	if uint32(lV) <= uint32(Ax) {
		fK = 15
		goto bO
	}
	PP = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	if lU&2 != 0 {
		goto ux
	}
	Ay = PP
uy:
	PQ = int32(*(*uint16)(unsafe.Add(a, uint32(Ax<<1+Ay))))
	if PQ&64512 == 55296 {
		goto uz
	}
	Az = 15
uA:
	fK = Az
bO:
	AA = 40
	AB = Au + AA
	m.StepsLeft = b - 1
	Fn23042(m, ce, lW, fK, AB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = AB
	PR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	PS = 0
	*(*uint16)(unsafe.Add(a, uint32(PR+fK<<1+AA))) = uint16(PS)
	goto ub
up:
	Ao = PL
	goto uq
ur:
	Ap = cd + 6
	goto us
ut:
	Aq = cc - 14
	goto uu
uv:
	lV = PO
	goto uw
ux:
	Ay = ce + 6
	goto uy
uz:
	Az = 14
	goto uA
ud:
	aa = lY + 8
	AC = d + 272
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = AC
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25347284
	PW = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+20)) = uint8(PW)
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 157
	m.StepsLeft = b - 1
	Fn22828(m, PT, aa, 2, e)
	a = m.M
	b = m.StepsLeft
	PX = m.ExcPending
	if PX != 0 {
		goto a
	}
	PY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < PY {
		lZ = lX
		goto bP
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+20)))
	if PZ != 0 {
		goto uB
	}
	AD = 157
	AE = 0
	if base.B2i32(e == AE)|base.B2i32(aJ < AE) != 0 {
		goto X
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < P0 {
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
	lZ = aJ
bP:
	fL = lZ
	goto ue
uB:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	lZ = aJ
	goto bP
uC:
	AF = 0
	*(*uint8)(unsafe.Add(a, uint32(AC+aJ))) = uint8(AF)
	P1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if P1 == -124 {
		AH = AF
		goto uF
	}
	goto X
uD:
	AG = -124
	goto uE
uf:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8838524
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P3 == 0 {
		goto F
	}
	P4 = m.G0
	fM = P4 - 16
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
	P5 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	l3 = int32(*(*int16)(unsafe.Add(a, uint32(cg)+4)))
	if l3 < 0 {
		goto uI
	}
	AJ = l3 >> 5
uJ:
	if uint32(AJ) <= uint32(fO) {
		fP = fO
		goto bQ
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if l3&2 != 0 {
		goto uK
	}
	AK = P6
uL:
	P7 = int32(*(*uint16)(unsafe.Add(a, uint32(fO<<1+AK))))
	if P7&64512 == 56320 {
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
	Fn23042(m, cg, fP, AM, AO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM)+12)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	AQ = 0
	*(*uint16)(unsafe.Add(a, uint32(AP+AM<<1+AN))) = uint16(AQ)
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P8 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	l4 = int32(*(*int16)(unsafe.Add(a, uint32(ch)+4)))
	if l4 < AQ {
		goto uO
	}
	l5 = l4 >> 5
uP:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	AR = l5 - l6
	if AR < 16 {
		fQ = AR
		goto bR
	}
	AS = l6 + 14
	if uint32(l5) <= uint32(AS) {
		fQ = 15
		goto bR
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if l4&2 != 0 {
		goto uQ
	}
	AT = P9
uR:
	Qa = int32(*(*uint16)(unsafe.Add(a, uint32(AS<<1+AT))))
	if Qa&64512 == 55296 {
		goto uS
	}
	AU = 15
uT:
	fQ = AU
bR:
	AV = 40
	AW = AP + AV
	m.StepsLeft = b - 1
	Fn23042(m, ch, l6, fQ, AW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fM)+8)) = AW
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Qc = 0
	*(*uint16)(unsafe.Add(a, uint32(Qb+fQ<<1+AV))) = uint16(Qc)
	goto uH
uI:
	AJ = P5
	goto uJ
uK:
	AK = cg + 6
	goto uL
uM:
	AL = cf - 14
	goto uN
uO:
	l5 = P8
	goto uP
uQ:
	AT = ch + 6
	goto uR
uS:
	AU = 14
	goto uT
ug:
	Qd = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(d)+276)) = uint8(Qd)
	Qe = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = Qe
	goto bL
uh:
	AY = d + 272
	base.MemoryCopy(m, AY|3, AY, AX)
	goto ui
uj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8838524
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Ql = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Ql == 0 {
		goto G
	}
	Qm = m.G0
	fR = Qm - 16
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
	Qn = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	l7 = int32(*(*int16)(unsafe.Add(a, uint32(cj)+4)))
	if l7 < 0 {
		goto uW
	}
	AZ = l7 >> 5
uX:
	if uint32(AZ) <= uint32(fT) {
		fU = fT
		goto bS
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if l7&2 != 0 {
		goto uY
	}
	A0 = Qo
uZ:
	Qp = int32(*(*uint16)(unsafe.Add(a, uint32(fT<<1+A0))))
	if Qp&64512 == 56320 {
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
	Fn23042(m, cj, fU, A2, A4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fR)+12)) = A4
	A5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A6 = 0
	*(*uint16)(unsafe.Add(a, uint32(A5+A2<<1+A3))) = uint16(A6)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Qq = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	l8 = int32(*(*int16)(unsafe.Add(a, uint32(ck)+4)))
	if l8 < A6 {
		goto u2
	}
	l9 = l8 >> 5
u3:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A7 = l9 - ma
	if A7 < 16 {
		fV = A7
		goto bT
	}
	A8 = ma + 14
	if uint32(l9) <= uint32(A8) {
		fV = 15
		goto bT
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	if l8&2 != 0 {
		goto u4
	}
	A9 = Qr
u5:
	Qs = int32(*(*uint16)(unsafe.Add(a, uint32(A8<<1+A9))))
	if Qs&64512 == 55296 {
		goto u6
	}
	Ba = 15
u7:
	fV = Ba
bT:
	Bb = 40
	Bc = A5 + Bb
	m.StepsLeft = b - 1
	Fn23042(m, ck, ma, fV, Bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = Bc
	Qt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Qu = 0
	*(*uint16)(unsafe.Add(a, uint32(Qt+fV<<1+Bb))) = uint16(Qu)
	goto uV
uW:
	AZ = Qn
	goto uX
uY:
	A0 = cj + 6
	goto uZ
u0:
	A1 = ci - 14
	goto u1
u2:
	l9 = Qq
	goto u3
u4:
	A9 = ck + 6
	goto u5
u6:
	Ba = 14
	goto u7
uk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8774856
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Qv == 0 {
		goto G
	}
	Qw = m.G0
	fW = Qw - 16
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
	Qx = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	mc = int32(*(*int16)(unsafe.Add(a, uint32(cm)+4)))
	if mc < 0 {
		goto va
	}
	Bd = mc >> 5
vb:
	if uint32(Bd) <= uint32(fY) {
		fZ = fY
		goto bU
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if mc&2 != 0 {
		goto vc
	}
	Be = Qy
vd:
	Qz = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1+Be))))
	if Qz&64512 == 56320 {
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
	Fn23042(m, cm, fZ, Bg, Bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Bk = 0
	*(*uint16)(unsafe.Add(a, uint32(Bj+Bg<<1+Bh))) = uint16(Bk)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QA = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	md = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if md < Bk {
		goto vg
	}
	me = md >> 5
vh:
	mf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Bl = me - mf
	if Bl < 16 {
		f0 = Bl
		goto bV
	}
	Bm = mf + 14
	if uint32(me) <= uint32(Bm) {
		f0 = 15
		goto bV
	}
	QB = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if md&2 != 0 {
		goto vi
	}
	Bn = QB
vj:
	QC = int32(*(*uint16)(unsafe.Add(a, uint32(Bm<<1+Bn))))
	if QC&64512 == 55296 {
		goto vk
	}
	Bo = 15
vl:
	f0 = Bo
bV:
	Bp = 40
	Bq = Bj + Bp
	m.StepsLeft = b - 1
	Fn23042(m, cn, mf, f0, Bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fW)+8)) = Bq
	QD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	QE = 0
	*(*uint16)(unsafe.Add(a, uint32(QD+f0<<1+Bp))) = uint16(QE)
	goto u9
va:
	Bd = Qx
	goto vb
vc:
	Be = cm + 6
	goto vd
ve:
	Bf = cl - 14
	goto vf
vg:
	me = QA
	goto vh
vi:
	Bn = cn + 6
	goto vj
vk:
	Bo = 14
	goto vl
ul:
	Br = QG
	goto um
un:
	QM = *(*int32)(unsafe.Add(a, uint32(mg)))
	if QM == 0 {
		goto vm
	}
vn:
	QN = m.G0
	f1 = QN - 16
	m.G0 = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f2 != 0 {
		goto vo
	}
vp:
	m.G0 = f1 + 16
	goto uo
vm:
	*(*int32)(unsafe.Add(a, uint32(mg))) = 8796362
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
	QO = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	mh = int32(*(*int16)(unsafe.Add(a, uint32(cp)+4)))
	if mh < 0 {
		goto vq
	}
	Bs = mh >> 5
vr:
	if uint32(Bs) <= uint32(f3) {
		f4 = f3
		goto bW
	}
	QP = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if mh&2 != 0 {
		goto vs
	}
	Bt = QP
vt:
	QQ = int32(*(*uint16)(unsafe.Add(a, uint32(f3<<1+Bt))))
	if QQ&64512 == 56320 {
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
	Fn23042(m, cp, f4, Bv, Bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Bz = 0
	*(*uint16)(unsafe.Add(a, uint32(By+Bv<<1+Bw))) = uint16(Bz)
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	QR = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	mi = int32(*(*int16)(unsafe.Add(a, uint32(cq)+4)))
	if mi < Bz {
		goto vw
	}
	mj = mi >> 5
vx:
	mk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	BA = mj - mk
	if BA < 16 {
		f5 = BA
		goto bX
	}
	BB = mk + 14
	if uint32(mj) <= uint32(BB) {
		f5 = 15
		goto bX
	}
	QS = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if mi&2 != 0 {
		goto vy
	}
	BC = QS
vz:
	QT = int32(*(*uint16)(unsafe.Add(a, uint32(BB<<1+BC))))
	if QT&64512 == 55296 {
		goto vA
	}
	BD = 15
vB:
	f5 = BD
bX:
	BE = 40
	BF = By + BE
	m.StepsLeft = b - 1
	Fn23042(m, cq, mk, f5, BF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = BF
	QU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	QV = 0
	*(*uint16)(unsafe.Add(a, uint32(QU+f5<<1+BE))) = uint16(QV)
	goto vp
vq:
	Bs = QO
	goto vr
vs:
	Bt = cp + 6
	goto vt
vu:
	Bu = co - 14
	goto vv
vw:
	mj = QR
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
	Rc = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ml = int32(*(*int16)(unsafe.Add(a, uint32(cs)+4)))
	if ml < 0 {
		goto vC
	}
	BH = ml >> 5
vD:
	if uint32(BH) <= uint32(f8) {
		f9 = f8
		goto bY
	}
	Rd = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if ml&2 != 0 {
		goto vE
	}
	BI = Rd
vF:
	Re = int32(*(*uint16)(unsafe.Add(a, uint32(f8<<1+BI))))
	if Re&64512 == 56320 {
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
	Fn23042(m, cs, f9, BK, BM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	BO = 0
	*(*uint16)(unsafe.Add(a, uint32(BN+BK<<1+BL))) = uint16(BO)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Rf = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	mm = int32(*(*int16)(unsafe.Add(a, uint32(ct)+4)))
	if mm < BO {
		goto vI
	}
	mn = mm >> 5
vJ:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	BP = mn - mo
	if BP < 16 {
		ga = BP
		goto bZ
	}
	BQ = mo + 14
	if uint32(mn) <= uint32(BQ) {
		ga = 15
		goto bZ
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if mm&2 != 0 {
		goto vK
	}
	BR = Rg
vL:
	Rh = int32(*(*uint16)(unsafe.Add(a, uint32(BQ<<1+BR))))
	if Rh&64512 == 55296 {
		goto vM
	}
	BS = 15
vN:
	ga = BS
bZ:
	BT = 40
	BU = BN + BT
	m.StepsLeft = b - 1
	Fn23042(m, ct, mo, ga, BU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = BU
	Ri = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Rj = 0
	*(*uint16)(unsafe.Add(a, uint32(Ri+ga<<1+BT))) = uint16(Rj)
	goto jC
vC:
	BH = Rc
	goto vD
vE:
	BI = cs + 6
	goto vF
vG:
	BJ = cr - 14
	goto vH
vI:
	mn = Rf
	goto vJ
vK:
	BR = ct + 6
	goto vL
vM:
	BS = 14
	goto vN
ch:
	mt = Ro
	goto ci
}
